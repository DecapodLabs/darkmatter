package server

import (
	"bufio"
	"bytes"
	"context"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/delivery"
	"github.com/DecapodLabs/darkmatter/internal/localgit"
	"github.com/DecapodLabs/darkmatter/internal/sdlc"
	"github.com/DecapodLabs/darkmatter/internal/sdlc/connectors"
)

const (

	DiscoveryIlluminationSchemaVersion = "darkmatter.discovery_illumination.v1"

	DiscoveryAuthorityBoundary = "Darkmatter Day-0 illumination is a zero-egress, zero-write read-only discovery summary (grants_readiness=false); Decapod alone adjudicates governance readiness."
)

type DiscoveryLanguage struct {
	Language  string `json:"language"`
	FileCount int    `json:"file_count"`
	Bytes     int64  `json:"bytes"`
}

type DiscoveryIaCStack struct {
	Kind        string   `json:"kind"`
	Label       string   `json:"label"`
	Category    string   `json:"category"`
	Count       int      `json:"count"`
	SamplePaths []string `json:"sample_paths"`
}

type DiscoveryCIPipelineSummary struct {
	WorkflowCount        int      `json:"workflow_count"`
	Workflows            []string `json:"workflows"`
	ExactHeadReceipts    int      `json:"exact_head_receipts"`
	StaleBehindHeadCount int      `json:"stale_behind_head_count"`
	Status               string   `json:"status"`
}

type DiscoveryCBOMPosture struct {
	Status           string   `json:"status"`
	Algorithms       []string `json:"algorithms"`
	WeakFindings     int      `json:"weak_findings"`
	QuantumSafeCount int      `json:"quantum_safe_count"`
	TotalSignals     int      `json:"total_signals"`
}

type DiscoveryGovernancePosture struct {
	Initialized       bool   `json:"initialized"`
	HasConfigToml     bool   `json:"has_config_toml"`
	HasGovernanceJSON bool   `json:"has_governance_json"`
	HasLivingSpecs    bool   `json:"has_living_specs"`
	SpecCount         int    `json:"spec_count"`
	HasSQLiteStore    bool   `json:"has_sqlite_store"`
	ReadinessStatus   string `json:"readiness_status"`
	CLIHandoff        string `json:"cli_handoff"`
	Explanation       string `json:"explanation"`
}

type DiscoveryConnectorRecommendation struct {
	ConnectorID      string           `json:"connector_id"`
	DisplayName      string           `json:"display_name"`
	Category         string           `json:"category"`
	Reason           string           `json:"reason"`
	DetectedEvidence []string         `json:"detected_evidence"`
	Health           sdlc.HealthState `json:"health"`
	Configured       bool             `json:"configured"`
	Enabled          bool             `json:"enabled"`
	CredentialSlots  []string         `json:"credential_slots"`
	ZeroSecretValues bool             `json:"zero_secret_values"`
	GrantsReadiness  bool             `json:"grants_readiness"`
}

type DiscoveryDeliverySummary struct {
	EffectiveMode    delivery.DeliveryMode `json:"effective_mode"`
	MutationsAllowed bool                  `json:"mutations_allowed"`
	HooksAllowed     bool                  `json:"hooks_allowed"`
	AdapterCount     int                   `json:"adapter_count"`
}

type DiscoveryIlluminationResponse struct {
	SchemaVersion         string                             `json:"schema_version"`
	ReadOnly              bool                               `json:"read_only"`
	GrantsReadiness       bool                               `json:"grants_readiness"`
	ZeroEgress            bool                               `json:"zero_egress"`
	ZeroYAMLRequired      bool                               `json:"zero_yaml_required"`
	RemoteViewReadOnly    bool                               `json:"remote_view_read_only"`
	AuthorityBoundary     string                             `json:"authority_boundary"`
	ObservedAt            string                             `json:"observed_at"`
	ComputeMs             float64                            `json:"compute_ms"`
	Repository            string                             `json:"repository"`
	Anchor                sdlc.Anchor                        `json:"anchor"`
	TotalCommittedFiles   int                                `json:"total_committed_files"`
	Languages             []DiscoveryLanguage                `json:"languages"`
	IaCStacks             []DiscoveryIaCStack                `json:"iac_stacks"`
	CIPipelines           DiscoveryCIPipelineSummary         `json:"ci_pipelines"`
	MigrationCount        int                                `json:"migration_count"`
	MigrationSamples      []string                           `json:"migration_samples"`
	CBOMPosture           DiscoveryCBOMPosture               `json:"cbom_posture"`
	SecretKeyReferences   []string                           `json:"secret_key_references"`
	DecapodGovernance     DiscoveryGovernancePosture         `json:"decapod_governance"`
	RecommendedConnectors []DiscoveryConnectorRecommendation `json:"recommended_connectors"`
	DeliveryPolicy        DiscoveryDeliverySummary           `json:"delivery_policy"`
}

func serveDiscoveryIlluminate(
	w http.ResponseWriter,
	r *http.Request,
	provider SnapshotProvider,
	host *sdlc.Host,
	connectorReg *connectors.Registry,
	deliveryPlane *delivery.Plane,
	remoteViewActive bool,
) {
	started := time.Now()
	target, isFixture, status, code, msg := resolveSDLCTarget(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, code, msg)
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, buildFixtureIllumination(started, connectorReg, deliveryPlane, remoteViewActive))
		return
	}

	anchor := sdlc.ResolveAnchor(r.Context(), target)
	totalFiles, langs, treePaths := scanCommittedLanguages(r.Context(), target.RepoRoot, anchor.CommitSHA)

	var iacAgg sdlc.AggregatedObservation
	if host != nil {
		if agg, err := host.Observe(r.Context(), sdlc.ObserveRequest{
			RepoID:      target.RepoID,
			RepoRoot:    target.RepoRoot,
			ExtensionID: "builtin.local_iac",
		}); err == nil {
			iacAgg = agg
		}
	}
	var receiptAgg sdlc.AggregatedObservation
	if host != nil {
		if agg, err := host.Observe(r.Context(), sdlc.ObserveRequest{
			RepoID:      target.RepoID,
			RepoRoot:    target.RepoRoot,
			ExtensionID: "builtin.local_receipts",
		}); err == nil {
			receiptAgg = agg
		}
	}

	iacStacks, ciWorkflows, migrations := summarizeIaCStacks(iacAgg.IaCLocations)
	cbomAlgos := iacAgg.Summary.CBOMAlgorithms
	if cbomAlgos == nil {
		cbomAlgos = []string{}
	}
	cbomSignals := 0
	for _, sig := range iacAgg.TelemetrySignals {
		if sig.Kind == "cbom_algorithm" || sig.Kind == "tls_policy" || sig.Kind == "crypto_weakness" {
			cbomSignals++
		}
	}
	cbomStatus := "none_detected"
	if cbomSignals > 0 || len(cbomAlgos) > 0 {
		cbomStatus = "observed"
	}

	ciStatus := "unconfigured"
	if len(ciWorkflows) > 0 || receiptAgg.Summary.ExactHeadReceipts > 0 || receiptAgg.Summary.StaleBehindHeadCount > 0 {
		ciStatus = "observed"
	}

	govPosture := inspectDecapodGovernanceReadOnly(target.RepoRoot)
	secretRefs := collectSecretKeySlotReferences(iacAgg.IaCLocations, treePaths)
	recs := recommendConnectorsFromDiscovery(r.Context(), iacAgg.IaCLocations, treePaths, &anchor, connectorReg)

	delivSummary := DiscoveryDeliverySummary{
		EffectiveMode:    delivery.ModeObserveOnly,
		MutationsAllowed: false,
		HooksAllowed:     false,
	}
	if deliveryPlane != nil {
		pol := deliveryPlane.GetPolicy(target.RepoID, "")
		adapters := deliveryPlane.ListAdapters()
		delivSummary = DiscoveryDeliverySummary{
			EffectiveMode:    pol.EffectiveMode,
			MutationsAllowed: !remoteViewActive && pol.MutationsAllowed,
			HooksAllowed:     !remoteViewActive && pol.HooksAllowed,
			AdapterCount:     adapters.Total,
		}
	}

	resp := DiscoveryIlluminationResponse{
		SchemaVersion:       DiscoveryIlluminationSchemaVersion,
		ReadOnly:            true,
		GrantsReadiness:     false,
		ZeroEgress:          true,
		ZeroYAMLRequired:    true,
		RemoteViewReadOnly:  remoteViewActive,
		AuthorityBoundary:   DiscoveryAuthorityBoundary,
		ObservedAt:          time.Now().UTC().Format(time.RFC3339),
		ComputeMs:           float64(time.Since(started).Microseconds()) / 1000.0,
		Repository:          target.RepoID,
		Anchor:              anchor,
		TotalCommittedFiles: totalFiles,
		Languages:           langs,
		IaCStacks:           iacStacks,
		CIPipelines: DiscoveryCIPipelineSummary{
			WorkflowCount:        len(ciWorkflows),
			Workflows:            ciWorkflows,
			ExactHeadReceipts:    receiptAgg.Summary.ExactHeadReceipts,
			StaleBehindHeadCount: receiptAgg.Summary.StaleBehindHeadCount,
			Status:               ciStatus,
		},
		MigrationCount:   len(migrations),
		MigrationSamples: capStrings(migrations, 8),
		CBOMPosture: DiscoveryCBOMPosture{
			Status:           cbomStatus,
			Algorithms:       cbomAlgos,
			WeakFindings:     iacAgg.Summary.WeakCryptoFindings,
			QuantumSafeCount: iacAgg.Summary.QuantumSafeFindings,
			TotalSignals:     cbomSignals,
		},
		SecretKeyReferences:   secretRefs,
		DecapodGovernance:     govPosture,
		RecommendedConnectors: recs,
		DeliveryPolicy:        delivSummary,
	}
	writeJSON(w, http.StatusOK, resp)
}

func buildFixtureIllumination(started time.Time, connectorReg *connectors.Registry, deliveryPlane *delivery.Plane, remoteViewActive bool) DiscoveryIlluminationResponse {
	anchor := sdlc.Anchor{
		RepoID:    "fixture",
		CommitSHA: "22222222bbbbbbbb22222222bbbbbbbb22222222",
		HashAlg:   "sha1",
		Branch:    "main",
	}
	deliv := DiscoveryDeliverySummary{
		EffectiveMode:    delivery.ModeObserveOnly,
		MutationsAllowed: false,
		HooksAllowed:     false,
	}
	if deliveryPlane != nil {
		deliv.AdapterCount = deliveryPlane.ListAdapters().Total
	}
	recs := []DiscoveryConnectorRecommendation{}
	if connectorReg != nil {
		list := connectorReg.List(context.Background(), &anchor)
		for _, c := range list.Connectors {
			if c.ID == "github_actions" || c.ID == "kubernetes" {
				recs = append(recs, DiscoveryConnectorRecommendation{
					ConnectorID:      c.ID,
					DisplayName:      c.DisplayName,
					Category:         string(c.Category),
					Reason:           "Fixture reference stack recommendation.",
					DetectedEvidence: []string{"fixture"},
					Health:           c.Health,
					Configured:       c.Configured,
					Enabled:          c.Enabled,
					CredentialSlots:  c.CredentialSlots,
					ZeroSecretValues: true,
					GrantsReadiness:  false,
				})
			}
		}
	}
	return DiscoveryIlluminationResponse{
		SchemaVersion:       DiscoveryIlluminationSchemaVersion,
		ReadOnly:            true,
		GrantsReadiness:     false,
		ZeroEgress:          true,
		ZeroYAMLRequired:    true,
		RemoteViewReadOnly:  remoteViewActive,
		AuthorityBoundary:   DiscoveryAuthorityBoundary,
		ObservedAt:          time.Now().UTC().Format(time.RFC3339),
		ComputeMs:           float64(time.Since(started).Microseconds()) / 1000.0,
		Repository:          "fixture",
		Anchor:              anchor,
		TotalCommittedFiles: 15,
		Languages: []DiscoveryLanguage{
			{Language: "Go", FileCount: 12, Bytes: 38200},
			{Language: "YAML", FileCount: 3, Bytes: 6300},
		},
		IaCStacks: []DiscoveryIaCStack{
			{Kind: "github_actions", Label: "GitHub Actions", Category: "ci", Count: 1, SamplePaths: []string{".github/workflows/ci.yml"}},
		},
		CIPipelines: DiscoveryCIPipelineSummary{
			WorkflowCount:        1,
			Workflows:            []string{".github/workflows/ci.yml"},
			ExactHeadReceipts:    0,
			StaleBehindHeadCount: 0,
			Status:               "observed",
		},
		MigrationCount:   0,
		MigrationSamples: []string{},
		CBOMPosture: DiscoveryCBOMPosture{
			Status:           "none_detected",
			Algorithms:       []string{},
			WeakFindings:     0,
			QuantumSafeCount: 0,
			TotalSignals:     0,
		},
		SecretKeyReferences: []string{},
		DecapodGovernance: DiscoveryGovernancePosture{
			Initialized:       true,
			HasConfigToml:     true,
			HasGovernanceJSON: true,
			HasLivingSpecs:    true,
			SpecCount:         4,
			HasSQLiteStore:    false,
			ReadinessStatus:   "initialized",
			CLIHandoff:        "decapod validate",
			Explanation:       "Fixture demonstration repository with Decapod metadata.",
		},
		RecommendedConnectors: recs,
		DeliveryPolicy:        deliv,
	}
}

func scanCommittedLanguages(ctx context.Context, repoRoot, commitSHA string) (int, []DiscoveryLanguage, []string) {
	paths, err := localgit.Resolve(repoRoot)
	if err != nil {
		return 0, []DiscoveryLanguage{}, nil
	}
	rev := strings.TrimSpace(commitSHA)
	if rev == "" {
		rev = "HEAD"
	}
	runCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	args := []string{"--no-pager", "-C", repoRoot, "-c", "core.fsmonitor=false", "--git-dir=" + paths.GitDir}
	if !paths.Bare {
		args = append(args, "--work-tree="+repoRoot)
	}
	args = append(args, "ls-tree", "-r", "-l", "--full-tree", rev)
	cmd := exec.CommandContext(runCtx, "git", args...)
	env := slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
		k, _, _ := strings.Cut(entry, "=")
		return strings.HasPrefix(k, "GIT_")
	})
	cmd.Env = append(env, "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.Output()
	if err != nil {
		return 0, []DiscoveryLanguage{}, nil
	}

	type langStat struct {
		files int
		bytes int64
	}
	byLang := map[string]*langStat{}
	totalFiles := 0
	var treePaths []string

	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		meta, filePath, ok := strings.Cut(line, "\t")
		if !ok || filePath == "" {
			continue
		}
		fields := strings.Fields(meta)
		if len(fields) < 4 || fields[1] != "blob" {
			continue
		}
		totalFiles++
		if len(treePaths) < 4096 {
			treePaths = append(treePaths, filePath)
		}
		size, _ := strconv.ParseInt(fields[3], 10, 64)
		lang := classifyFileLanguage(filePath)
		if lang == "" {
			continue
		}
		st := byLang[lang]
		if st == nil {
			st = &langStat{}
			byLang[lang] = st
		}
		st.files++
		st.bytes += size
	}

	langs := make([]DiscoveryLanguage, 0, len(byLang))
	for k, v := range byLang {
		langs = append(langs, DiscoveryLanguage{
			Language:  k,
			FileCount: v.files,
			Bytes:     v.bytes,
		})
	}
	sort.Slice(langs, func(i, j int) bool {
		if langs[i].FileCount != langs[j].FileCount {
			return langs[i].FileCount > langs[j].FileCount
		}
		if langs[i].Bytes != langs[j].Bytes {
			return langs[i].Bytes > langs[j].Bytes
		}
		return langs[i].Language < langs[j].Language
	})
	if len(langs) > 16 {
		langs = langs[:16]
	}
	return totalFiles, langs, treePaths
}

func classifyFileLanguage(filePath string) string {
	low := strings.ToLower(filePath)
	base := path.Base(low)
	if strings.HasPrefix(base, "dockerfile") {
		return "Docker"
	}
	switch path.Ext(low) {
	case ".go":
		return "Go"
	case ".rs":
		return "Rust"
	case ".ts", ".tsx", ".mts", ".cts":
		return "TypeScript"
	case ".js", ".jsx", ".mjs", ".cjs":
		return "JavaScript"
	case ".py":
		return "Python"
	case ".tf", ".tofu", ".hcl":
		return "HCL / Terraform"
	case ".sql":
		return "SQL"
	case ".java":
		return "Java"
	case ".kt", ".kts":
		return "Kotlin"
	case ".rb":
		return "Ruby"
	case ".cs":
		return "C#"
	case ".c", ".h":
		return "C"
	case ".cc", ".cpp", ".cxx", ".hpp":
		return "C++"
	case ".swift":
		return "Swift"
	case ".sh", ".bash", ".zsh":
		return "Shell"
	case ".css", ".scss":
		return "CSS"
	case ".html", ".htm":
		return "HTML"
	case ".yml", ".yaml":
		return "YAML"
	case ".toml":
		return "TOML"
	case ".json", ".jsonc":
		return "JSON"
	case ".md":
		return "Markdown"
	case ".proto":
		return "Protobuf"
	default:
		return ""
	}
}

func summarizeIaCStacks(locs []sdlc.IaCLocation) (stacks []DiscoveryIaCStack, workflows []string, migrations []string) {
	type bucket struct {
		kind  string
		count int
		paths map[string]bool
	}
	byKind := map[string]*bucket{}
	wfSeen := map[string]bool{}
	migSeen := map[string]bool{}

	for _, loc := range locs {
		kind := strings.TrimSpace(loc.Kind)
		if kind == "" {
			continue
		}
		b := byKind[kind]
		if b == nil {
			b = &bucket{kind: kind, paths: map[string]bool{}}
			byKind[kind] = b
		}
		b.count++
		if loc.Path != "" {
			b.paths[loc.Path] = true
		}
		switch kind {
		case "github_actions", "buildkite", "gitlab_ci":
			if loc.Path != "" && !wfSeen[loc.Path] {
				wfSeen[loc.Path] = true
				workflows = append(workflows, loc.Path)
			}
		case "sql_migration":
			if loc.Path != "" && !migSeen[loc.Path] {
				migSeen[loc.Path] = true
				migrations = append(migrations, loc.Path)
			}
		}
	}

	sort.Strings(workflows)
	sort.Strings(migrations)

	stacks = make([]DiscoveryIaCStack, 0, len(byKind))
	for _, b := range byKind {
		sample := make([]string, 0, len(b.paths))
		for p := range b.paths {
			sample = append(sample, p)
		}
		sort.Strings(sample)
		if len(sample) > 5 {
			sample = sample[:5]
		}
		label, cat := iacKindMeta(b.kind)
		stacks = append(stacks, DiscoveryIaCStack{
			Kind:        b.kind,
			Label:       label,
			Category:    cat,
			Count:       b.count,
			SamplePaths: sample,
		})
	}
	sort.Slice(stacks, func(i, j int) bool {
		if stacks[i].Count != stacks[j].Count {
			return stacks[i].Count > stacks[j].Count
		}
		return stacks[i].Kind < stacks[j].Kind
	})
	if workflows == nil {
		workflows = []string{}
	}
	if migrations == nil {
		migrations = []string{}
	}
	return stacks, workflows, migrations
}

func iacKindMeta(kind string) (label, category string) {
	switch kind {
	case "terraform":
		return "Terraform", "iac"
	case "opentofu":
		return "OpenTofu", "iac"
	case "pulumi":
		return "Pulumi", "iac"
	case "cloudformation":
		return "AWS CloudFormation", "iac"
	case "cdk":
		return "AWS CDK", "iac"
	case "kubernetes":
		return "Kubernetes", "container"
	case "helm":
		return "Helm Charts", "container"
	case "kustomize":
		return "Kustomize", "container"
	case "docker":
		return "Dockerfiles", "container"
	case "docker_compose":
		return "Docker Compose", "container"
	case "github_actions":
		return "GitHub Actions", "ci"
	case "buildkite":
		return "Buildkite", "ci"
	case "gitlab_ci":
		return "GitLab CI", "ci"
	case "sql_migration":
		return "SQL Migrations", "migration"
	case "edge_wrangler":
		return "Cloudflare Workers (Wrangler)", "edge"
	case "edge_vercel":
		return "Vercel Edge / Deploy", "edge"
	case "edge_fly":
		return "Fly.io", "edge"
	case "supabase":
		return "Supabase Stack", "edge"
	default:
		return kind, "iac"
	}
}

func inspectDecapodGovernanceReadOnly(repoRoot string) DiscoveryGovernancePosture {
	statRegular := func(rel string) bool {
		info, err := os.Stat(filepath.Join(repoRoot, rel))
		return err == nil && !info.IsDir()
	}
	hasConfig := statRegular(filepath.Join(".decapod", "config.toml"))
	hasGovJSON := statRegular(filepath.Join(".decapod", "governance.json"))
	hasSQLite := statRegular(filepath.Join(".decapod", "data", "decapod.db"))

	specCount := 0
	if entries, err := os.ReadDir(filepath.Join(repoRoot, ".decapod", "managed", "specs")); err == nil {
		for _, ent := range entries {
			if !ent.IsDir() && strings.HasSuffix(ent.Name(), ".md") {
				specCount++
			}
		}
	}
	hasSpecs := specCount > 0
	initialized := hasConfig

	status := "uninitialized"
	handoff := "decapod init"
	explanation := "This repository has no .decapod/ governance configuration yet. Darkmatter illuminated its committed architecture and IaC immediately; run `decapod init` once to bind agent plans, claims, trajectories, and proofs automatically as agents work."
	if initialized && hasGovJSON && hasSpecs {
		status = "initialized"
		handoff = "decapod validate"
		explanation = "Decapod governance is active in this repository. Agent sessions update plans, living specs, trajectories, and validation receipts automatically."
	} else if initialized || hasGovJSON || hasSpecs || hasSQLite {
		status = "partial"
		handoff = "decapod validate"
		explanation = "Partial Decapod governance state detected. Run `decapod validate` in a worktree to refresh projections and verify candidate readiness."
	}

	return DiscoveryGovernancePosture{
		Initialized:       initialized,
		HasConfigToml:     hasConfig,
		HasGovernanceJSON: hasGovJSON,
		HasLivingSpecs:    hasSpecs,
		SpecCount:         specCount,
		HasSQLiteStore:    hasSQLite,
		ReadinessStatus:   status,
		CLIHandoff:        handoff,
		Explanation:       explanation,
	}
}

func collectSecretKeySlotReferences(locs []sdlc.IaCLocation, treePaths []string) []string {
	refs := map[string]bool{}
	for _, p := range treePaths {
		low := strings.ToLower(p)
		base := path.Base(low)
		switch {
		case base == ".env.example" || base == ".env.sample" || base == ".env.template":
			refs["env_template:"+p] = true
		case strings.Contains(low, "vault") && (strings.HasSuffix(low, ".hcl") || strings.HasSuffix(low, ".yaml") || strings.HasSuffix(low, ".yml")):
			refs["vault_config:"+p] = true
		case strings.Contains(low, "sops") && (strings.HasSuffix(low, ".yaml") || strings.HasSuffix(low, ".yml")):
			refs["sops_config:"+p] = true
		}
	}
	for _, loc := range locs {
		if loc.Provider != "" && (loc.Kind == "terraform" || loc.Kind == "opentofu" || loc.Kind == "kubernetes") {
			if strings.Contains(strings.ToLower(loc.ResourceType), "secret") || strings.Contains(strings.ToLower(loc.ResourceType), "kms") {
				refs["iac_secret_ref:"+loc.ResourceType+"@"+loc.Path] = true
			}
		}
	}
	out := make([]string, 0, len(refs))
	for k := range refs {
		out = append(out, k)
	}
	sort.Strings(out)
	if len(out) > 24 {
		out = out[:24]
	}
	return out
}

func recommendConnectorsFromDiscovery(
	ctx context.Context,
	locs []sdlc.IaCLocation,
	treePaths []string,
	anchor *sdlc.Anchor,
	reg *connectors.Registry,
) []DiscoveryConnectorRecommendation {
	if reg == nil {
		return []DiscoveryConnectorRecommendation{}
	}
	evidenceByConnector := map[string]map[string]bool{}
	reasonByConnector := map[string]string{}
	addMatch := func(connID, reason, ev string) {
		if evidenceByConnector[connID] == nil {
			evidenceByConnector[connID] = map[string]bool{}
		}
		if ev != "" {
			evidenceByConnector[connID][ev] = true
		}
		if reasonByConnector[connID] == "" {
			reasonByConnector[connID] = reason
		}
	}

	for _, loc := range locs {
		prov := strings.ToLower(loc.Provider)
		resType := strings.ToLower(loc.ResourceType)
		switch loc.Kind {
		case "github_actions":
			addMatch("github_actions", "GitHub Actions workflows detected in committed tree.", loc.Path)
		case "buildkite":
			addMatch("buildkite", "Buildkite pipeline files detected in committed tree.", loc.Path)
		case "kubernetes", "helm", "kustomize":
			addMatch("kubernetes", "Kubernetes / Helm / Kustomize manifests detected.", loc.Path)
		case "edge_wrangler":
			addMatch("cloudflare", "Wrangler edge configuration detected.", loc.Path)
		case "edge_vercel":
			addMatch("vercel", "Vercel deployment configuration detected.", loc.Path)
		case "supabase":
			addMatch("supabase", "Supabase project configuration detected.", loc.Path)
		case "cloudformation", "cdk":
			addMatch("aws", "AWS IaC templates detected.", loc.Path)
		case "terraform", "opentofu", "pulumi":
			switch {
			case strings.Contains(prov, "aws") || strings.HasPrefix(resType, "aws_"):
				addMatch("aws", "AWS infrastructure resources detected in IaC.", loc.Path)
				if strings.Contains(resType, "secretsmanager") {
					addMatch("aws_secrets_manager", "AWS Secrets Manager resources referenced in IaC.", loc.Path)
				}
				if strings.Contains(resType, "cloudwatch") {
					addMatch("aws_cloudwatch", "AWS CloudWatch alarms/metrics referenced in IaC.", loc.Path)
				}
			case strings.Contains(prov, "google") || strings.HasPrefix(resType, "google_"):
				addMatch("gcp", "Google Cloud resources detected in IaC.", loc.Path)
				if strings.Contains(resType, "secret_manager") {
					addMatch("gcp_secret_manager", "GCP Secret Manager resources referenced in IaC.", loc.Path)
				}
			case strings.Contains(prov, "azure") || strings.HasPrefix(resType, "azurerm_"):
				addMatch("azure", "Azure resources detected in IaC.", loc.Path)
				if strings.Contains(resType, "key_vault") {
					addMatch("azure_key_vault", "Azure Key Vault resources referenced in IaC.", loc.Path)
				}
			case strings.Contains(prov, "datadog") || strings.HasPrefix(resType, "datadog_"):
				addMatch("datadog", "Datadog resources detected in IaC.", loc.Path)
			case strings.Contains(prov, "vault") || strings.HasPrefix(resType, "vault_"):
				addMatch("vault", "Vault / OpenBao resources detected in IaC.", loc.Path)
			case strings.Contains(prov, "cloudflare") || strings.HasPrefix(resType, "cloudflare_"):
				addMatch("cloudflare", "Cloudflare resources detected in IaC.", loc.Path)
			}
		}
	}

	for _, p := range treePaths {
		low := strings.ToLower(p)
		base := path.Base(low)
		switch {
		case base == "jenkinsfile" || strings.HasPrefix(base, "jenkinsfile."):
			addMatch("jenkins", "Jenkinsfile pipeline detected in repository.", p)
		case base == "procfile" || base == "app.json":
			addMatch("heroku", "Heroku Procfile / app manifest detected.", p)
		case strings.Contains(low, "datadog") && (strings.HasSuffix(low, ".yaml") || strings.HasSuffix(low, ".yml") || strings.HasSuffix(low, ".json")):
			addMatch("datadog", "Datadog monitoring configuration detected.", p)
		case strings.Contains(low, "prometheus") && (strings.HasSuffix(low, ".yaml") || strings.HasSuffix(low, ".yml")):
			addMatch("prometheus", "Prometheus scrape/alert configuration detected.", p)
		case strings.Contains(low, "spinnaker") && (strings.HasSuffix(low, ".json") || strings.HasSuffix(low, ".yml") || strings.HasSuffix(low, ".yaml")):
			addMatch("spinnaker", "Spinnaker pipeline specification detected.", p)
		case strings.Contains(low, "vault") && (strings.HasSuffix(low, ".hcl") || strings.HasSuffix(low, ".yaml") || strings.HasSuffix(low, ".yml")):
			addMatch("vault", "Vault / OpenBao configuration detected.", p)
		}
	}

	listed := reg.List(ctx, anchor)
	descByID := make(map[string]connectors.ConnectorDescriptor, len(listed.Connectors))
	for _, d := range listed.Connectors {
		descByID[d.ID] = d
	}

	ids := make([]string, 0, len(evidenceByConnector))
	for id := range evidenceByConnector {
		if _, ok := descByID[id]; ok {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)

	out := make([]DiscoveryConnectorRecommendation, 0, len(ids))
	for _, id := range ids {
		d := descByID[id]
		evMap := evidenceByConnector[id]
		evList := make([]string, 0, len(evMap))
		for e := range evMap {
			evList = append(evList, e)
		}
		sort.Strings(evList)
		if len(evList) > 4 {
			evList = evList[:4]
		}
		slots := d.CredentialSlots
		if slots == nil {
			slots = []string{}
		}
		out = append(out, DiscoveryConnectorRecommendation{
			ConnectorID:      d.ID,
			DisplayName:      d.DisplayName,
			Category:         string(d.Category),
			Reason:           reasonByConnector[id],
			DetectedEvidence: evList,
			Health:           d.Health,
			Configured:       d.Configured,
			Enabled:          d.Enabled,
			CredentialSlots:  slots,
			ZeroSecretValues: true,
			GrantsReadiness:  false,
		})
	}
	return out
}

func capStrings(in []string, maxLen int) []string {
	if len(in) == 0 {
		return []string{}
	}
	if len(in) <= maxLen {
		return in
	}
	return in[:maxLen]
}
