package manifold

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	ProjectionBundleSchemaVersion = "darkmatter.structural_projection.bundle.v1"
	ProjectionUnitSchemaVersion   = "darkmatter.structural_projection.v1"
	SDLCSummaryProjectionSchema   = "manifold.sdlc_summary.v1"
	DefaultProducerVersion        = "darkmatter/3.1.0"
	DefaultLayoutRevision         = "manifold-v3.1"
)

var (
	full40HexPattern    = regexp.MustCompile(`^[0-9a-f]{40}$`)
	invalidUnitKeyChars = regexp.MustCompile(`[\x00-\x20\x7f]`)
)

type ExportProjectionOptions struct {
	RepoRoot           string
	Rev                string
	ProducerVersion    string
	LayoutRevision     string
	Limit              int
	IncludeSDLCSummary bool
}

type ProjectionCompleteness struct {
	Status          string `json:"status"`
	PartialCoverage bool   `json:"partial_coverage"`
}

type ProjectionBundleUnitV1 struct {
	SchemaVersion   string                 `json:"schema_version"`
	UnitKind        string                 `json:"unit_kind"`
	CommitSHA       string                 `json:"commit_sha"`
	TreeSHA         string                 `json:"tree_sha"`
	PredecessorSHA  *string                `json:"predecessor_sha"`
	UnitKey         string                 `json:"unit_key"`
	ProducerVersion string                 `json:"producer_version"`
	LayoutRevision  string                 `json:"layout_revision"`
	ContentDigest   string                 `json:"content_digest"`
	Payload         json.RawMessage        `json:"payload"`
	Completeness    ProjectionCompleteness `json:"completeness"`
}

type ProjectionBundleV1 struct {
	SchemaVersion   string                   `json:"schema_version"`
	CommitSHA       string                   `json:"commit_sha"`
	TreeSHA         string                   `json:"tree_sha"`
	PredecessorSHA  *string                  `json:"predecessor_sha"`
	ProducerVersion string                   `json:"producer_version"`
	LayoutRevision  string                   `json:"layout_revision"`
	Units           []ProjectionBundleUnitV1 `json:"units"`
}

func (e *Engine) ExportProjectionBundle(ctx context.Context, opts ExportProjectionOptions) (ProjectionBundleV1, error) {
	repoRoot := strings.TrimSpace(opts.RepoRoot)
	if repoRoot == "" {
		repoRoot = "."
	}
	producerVersion := strings.TrimSpace(opts.ProducerVersion)
	if producerVersion == "" {
		producerVersion = DefaultProducerVersion
	}
	layoutRevision := strings.TrimSpace(opts.LayoutRevision)
	if layoutRevision == "" {
		layoutRevision = DefaultLayoutRevision
	}

	gr := newGitRunner(repoRoot)
	commitSHA, err := resolveAcceptedCommitSHA(ctx, gr, opts.Rev)
	if err != nil {
		return ProjectionBundleV1{}, err
	}
	treeSHA, err := resolveGitObjectHex(ctx, gr, commitSHA+"^{tree}")
	if err != nil {
		return ProjectionBundleV1{}, fmt.Errorf("resolve tree_sha for %s: %w", commitSHA, err)
	}
	var predPtr *string
	if predSHA, err := resolveGitObjectHex(ctx, gr, commitSHA+"^1"); err == nil && predSHA != commitSHA {
		p := predSHA
		predPtr = &p
	}
	declaredParents := commitDeclaredParents(ctx, gr, commitSHA)
	isShallow := isShallowRepository(ctx, gr)

	limit := clampLimit(opts.Limit)
	wc, windowGit, err := e.loadWindow(ctx, repoRoot, commitSHA, limit)
	if err != nil {
		return ProjectionBundleV1{}, err
	}
	if len(wc.revisions) == 0 {
		return ProjectionBundleV1{}, errors.New("no accepted revisions found in observed window")
	}
	targetRev := wc.revisions[len(wc.revisions)-1]
	if targetRev.SHA != commitSHA {
		return ProjectionBundleV1{}, fmt.Errorf("observed window tip %s does not match target commit %s", targetRev.SHA, commitSHA)
	}
	deterministicTS := targetRev.Timestamp

	compareRev := ""
	if predPtr != nil {
		if _, inWindow := wc.revBySHA[*predPtr]; inWindow {
			compareRev = *predPtr
		}
	}

	partialCoverage := isShallow || (len(declaredParents) > 0 && (predPtr == nil || compareRev == ""))
	completeness := ProjectionCompleteness{
		Status:          "complete",
		PartialCoverage: false,
	}
	if partialCoverage {
		completeness = ProjectionCompleteness{
			Status:          "partial",
			PartialCoverage: true,
		}
	}
	mf, err := e.BuildManifold(ctx, ManifoldOptions{
		RepoRoot:   repoRoot,
		Rev:        commitSHA,
		CompareRev: compareRev,
		Cursor:     commitSHA,
		Limit:      limit,
	})
	if err != nil {
		return ProjectionBundleV1{}, fmt.Errorf("build manifold for projection export: %w", err)
	}

	units := make([]ProjectionBundleUnitV1, 0, len(wc.unionIDs)+2)

	ov, _, err := buildOverviewProjectionFromManifold(wc, mf, treeSHA)
	if err != nil {
		return ProjectionBundleV1{}, fmt.Errorf("build overview projection: %w", err)
	}
	ov.GeneratedAt = deterministicTS
	ov.HeadSHA = shortSHA(commitSHA)
	ov.ReadOnly = true

	if revDepth := gr.countFirstParent(ctx, commitSHA); revDepth > 0 {
		ov.Window.TotalRevisions = revDepth
		ov.Window.Bounded = revDepth > ov.Window.ObservedRevisions || ov.Window.NextCursor != ""
	}
	infraSummary, sdlcEdges := buildProjectionInfraSummary(mf)
	if infraSummary != nil {
		ov.InfraSummary = infraSummary
	}
	ovBytes, ovDigest, err := encodeBoundedPayload(&ov, func(n int) { ov.ByteSize = n })
	if err != nil {
		return ProjectionBundleV1{}, fmt.Errorf("encode overview unit: %w", err)
	}
	units = append(units, ProjectionBundleUnitV1{
		SchemaVersion:   ProjectionUnitSchemaVersion,
		UnitKind:        "overview",
		CommitSHA:       commitSHA,
		TreeSHA:         treeSHA,
		PredecessorSHA:  cloneStringPtr(predPtr),
		UnitKey:         "overview",
		ProducerVersion: producerVersion,
		LayoutRevision:  layoutRevision,
		ContentDigest:   ovDigest,
		Payload:         json.RawMessage(ovBytes),
		Completeness:    completeness,
	})

	if compareRev != "" {
		dl, _, err := buildDeltaProjectionFromManifold(wc, mf, commitSHA)
		if err != nil {
			return ProjectionBundleV1{}, fmt.Errorf("build delta projection: %w", err)
		}
		dl.GeneratedAt = deterministicTS
		dl.ReadOnly = true
		dlBytes, dlDigest, err := encodeBoundedPayload(&dl, func(n int) { dl.ByteSize = n })
		if err != nil {
			return ProjectionBundleV1{}, fmt.Errorf("encode delta unit: %w", err)
		}
		deltaKey := (*predPtr)[:7] + ".." + commitSHA[:7]
		units = append(units, ProjectionBundleUnitV1{
			SchemaVersion:   ProjectionUnitSchemaVersion,
			UnitKind:        "delta",
			CommitSHA:       commitSHA,
			TreeSHA:         treeSHA,
			PredecessorSHA:  cloneStringPtr(predPtr),
			UnitKey:         deltaKey,
			ProducerVersion: producerVersion,
			LayoutRevision:  layoutRevision,
			ContentDigest:   dlDigest,
			Payload:         json.RawMessage(dlBytes),
			Completeness:    completeness,
		})
	}

	activeComponentIDs := make([]string, 0, len(mf.Components))
	for _, c := range mf.Components {
		if c.PresentAtRev {
			activeComponentIDs = append(activeComponentIDs, c.ID)
		}
	}
	sort.Strings(activeComponentIDs)

	headSnap, err := wc.getRevSnapshot(ctx, windowGit, targetRev.SHA)
	if err != nil {
		return ProjectionBundleV1{}, fmt.Errorf("load head snapshot for components: %w", err)
	}
	collisionCache := make(map[int]*CollisionAnalysis)

	for _, cid := range activeComponentIDs {
		if cid == "" || len(cid) > 256 || invalidUnitKeyChars.MatchString(cid) {
			return ProjectionBundleV1{}, fmt.Errorf("invalid component unit_key %q", cid)
		}
		lin, err := buildLineageFromManifold(ctx, windowGit, wc, mf, cid, collisionCache)
		if err != nil {
			return ProjectionBundleV1{}, fmt.Errorf("build component lineage %q: %w", cid, err)
		}
		cd, _, err := buildComponentDetailFromLineage(wc, headSnap, lin, "")
		if err != nil {
			return ProjectionBundleV1{}, fmt.Errorf("build component projection %q: %w", cid, err)
		}
		cd.GeneratedAt = deterministicTS
		cd.ReadOnly = true
		cdBytes, cdDigest, err := encodeBoundedPayload(&cd, func(n int) { cd.ByteSize = n })
		if err != nil {
			return ProjectionBundleV1{}, fmt.Errorf("encode component unit %q: %w", cid, err)
		}
		units = append(units, ProjectionBundleUnitV1{
			SchemaVersion:   ProjectionUnitSchemaVersion,
			UnitKind:        "component",
			CommitSHA:       commitSHA,
			TreeSHA:         treeSHA,
			PredecessorSHA:  cloneStringPtr(predPtr),
			UnitKey:         cid,
			ProducerVersion: producerVersion,
			LayoutRevision:  layoutRevision,
			ContentDigest:   cdDigest,
			Payload:         json.RawMessage(cdBytes),
			Completeness:    completeness,
		})
	}

	if opts.IncludeSDLCSummary {
		sumVal := ProjectionInfraSummary{}
		if infraSummary != nil {
			sumVal = *infraSummary
		}
		sdlcUnit := SDLCSummaryProjectionV1{
			SchemaVersion:    SDLCSummaryProjectionSchema,
			Unit:             "sdlc_summary",
			GeneratedAt:      deterministicTS,
			ReadOnly:         true,
			GrantsReadiness:  false,
			RepoDigest:       wc.repoDigest,
			CommitSHA:        commitSHA,
			Summary:          sumVal,
			CorrelationEdges: sdlcEdges,
		}
		if sdlcUnit.CorrelationEdges == nil {
			sdlcUnit.CorrelationEdges = []ProjectionEdge{}
		}
		sdBytes, sdDigest, err := encodeBoundedPayload(&sdlcUnit, func(n int) { sdlcUnit.ByteSize = n })
		if err != nil {
			return ProjectionBundleV1{}, fmt.Errorf("encode sdlc_summary unit: %w", err)
		}
		units = append(units, ProjectionBundleUnitV1{
			SchemaVersion:   ProjectionUnitSchemaVersion,
			UnitKind:        "sdlc_summary",
			CommitSHA:       commitSHA,
			TreeSHA:         treeSHA,
			PredecessorSHA:  cloneStringPtr(predPtr),
			UnitKey:         "sdlc_summary",
			ProducerVersion: producerVersion,
			LayoutRevision:  layoutRevision,
			ContentDigest:   sdDigest,
			Payload:         json.RawMessage(sdBytes),
			Completeness:    completeness,
		})
	}

	return ProjectionBundleV1{
		SchemaVersion:   ProjectionBundleSchemaVersion,
		CommitSHA:       commitSHA,
		TreeSHA:         treeSHA,
		PredecessorSHA:  cloneStringPtr(predPtr),
		ProducerVersion: producerVersion,
		LayoutRevision:  layoutRevision,
		Units:           units,
	}, nil
}

func MarshalProjectionBundle(bundle ProjectionBundleV1) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(bundle); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func ValidateProjectionBundle(raw []byte) (ProjectionBundleV1, error) {
	var bundle ProjectionBundleV1
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&bundle); err != nil {
		return ProjectionBundleV1{}, fmt.Errorf("decode projection bundle: %w", err)
	}
	if bundle.SchemaVersion != ProjectionBundleSchemaVersion {
		return ProjectionBundleV1{}, fmt.Errorf("unsupported projection bundle schema_version %q (want %q)", bundle.SchemaVersion, ProjectionBundleSchemaVersion)
	}
	if !full40HexPattern.MatchString(bundle.CommitSHA) {
		return ProjectionBundleV1{}, fmt.Errorf("invalid bundle commit_sha %q", bundle.CommitSHA)
	}
	if !full40HexPattern.MatchString(bundle.TreeSHA) {
		return ProjectionBundleV1{}, fmt.Errorf("invalid bundle tree_sha %q", bundle.TreeSHA)
	}
	if bundle.PredecessorSHA != nil {
		if !full40HexPattern.MatchString(*bundle.PredecessorSHA) || *bundle.PredecessorSHA == bundle.CommitSHA {
			return ProjectionBundleV1{}, fmt.Errorf("invalid bundle predecessor_sha %q", *bundle.PredecessorSHA)
		}
	}
	if len(bundle.Units) == 0 {
		return ProjectionBundleV1{}, errors.New("projection bundle must contain at least an overview unit")
	}
	if bundle.Units[0].UnitKind != "overview" || bundle.Units[0].UnitKey != "overview" {
		return ProjectionBundleV1{}, fmt.Errorf("first projection unit must be overview/overview, got %s/%s", bundle.Units[0].UnitKind, bundle.Units[0].UnitKey)
	}

	seenKeys := make(map[string]struct{}, len(bundle.Units))
	var prevCompKey string
	for i, u := range bundle.Units {
		if u.SchemaVersion != ProjectionUnitSchemaVersion {
			return ProjectionBundleV1{}, fmt.Errorf("unit[%d] unsupported schema_version %q (want %q)", i, u.SchemaVersion, ProjectionUnitSchemaVersion)
		}
		if u.CommitSHA != bundle.CommitSHA {
			return ProjectionBundleV1{}, fmt.Errorf("unit[%d] commit_sha %q mismatches bundle commit_sha %q (mixed revision generation)", i, u.CommitSHA, bundle.CommitSHA)
		}
		if u.TreeSHA != bundle.TreeSHA {
			return ProjectionBundleV1{}, fmt.Errorf("unit[%d] tree_sha %q mismatches bundle tree_sha %q", i, u.TreeSHA, bundle.TreeSHA)
		}
		if (u.PredecessorSHA == nil) != (bundle.PredecessorSHA == nil) || (u.PredecessorSHA != nil && *u.PredecessorSHA != *bundle.PredecessorSHA) {
			return ProjectionBundleV1{}, fmt.Errorf("unit[%d] predecessor_sha mismatches bundle predecessor_sha", i)
		}
		switch u.UnitKind {
		case "overview", "delta", "component", "sdlc_summary":
		default:
			return ProjectionBundleV1{}, fmt.Errorf("unit[%d] unsupported unit_kind %q", i, u.UnitKind)
		}
		if u.UnitKey == "" || len(u.UnitKey) > 256 || invalidUnitKeyChars.MatchString(u.UnitKey) {
			return ProjectionBundleV1{}, fmt.Errorf("unit[%d] invalid unit_key %q", i, u.UnitKey)
		}
		dedupeKey := u.UnitKind + ":" + u.UnitKey
		if _, dup := seenKeys[dedupeKey]; dup {
			return ProjectionBundleV1{}, fmt.Errorf("unit[%d] duplicate unit %q", i, dedupeKey)
		}
		seenKeys[dedupeKey] = struct{}{}
		if u.UnitKind == "component" {
			if prevCompKey != "" && u.UnitKey < prevCompKey {
				return ProjectionBundleV1{}, fmt.Errorf("unit[%d] component unit_key %q is out of canonical sorted order after %q", i, u.UnitKey, prevCompKey)
			}
			prevCompKey = u.UnitKey
		}
		switch u.Completeness.Status {
		case "complete":
			if u.Completeness.PartialCoverage {
				return ProjectionBundleV1{}, fmt.Errorf("unit[%d] inconsistent completeness: complete with partial_coverage=true", i)
			}
		case "partial":
			if !u.Completeness.PartialCoverage {
				return ProjectionBundleV1{}, fmt.Errorf("unit[%d] inconsistent completeness: partial with partial_coverage=false", i)
			}
		default:
			return ProjectionBundleV1{}, fmt.Errorf("unit[%d] unsupported completeness status %q", i, u.Completeness.Status)
		}
		if len(u.Payload) == 0 || len(u.Payload) > MaxProjectionUnitBytes {
			return ProjectionBundleV1{}, fmt.Errorf("unit[%d] payload bytes=%d out of bounds (1..%d)", i, len(u.Payload), MaxProjectionUnitBytes)
		}
		sum := sha256.Sum256(u.Payload)
		wantDigest := "sha256:" + hex.EncodeToString(sum[:])
		if u.ContentDigest != wantDigest {
			return ProjectionBundleV1{}, fmt.Errorf("unit[%d] content_digest %q mismatches payload sha256 %q", i, u.ContentDigest, wantDigest)
		}
		var payloadObj map[string]any
		if err := json.Unmarshal(u.Payload, &payloadObj); err != nil {
			return ProjectionBundleV1{}, fmt.Errorf("unit[%d] payload is not a JSON object: %w", i, err)
		}
		ro, _ := payloadObj["read_only"].(bool)
		if !ro {
			return ProjectionBundleV1{}, fmt.Errorf("unit[%d] payload read_only must be true", i)
		}
		if badKey, leaked := detectForbiddenSourceKey(payloadObj); leaked {
			return ProjectionBundleV1{}, fmt.Errorf("unit[%d] payload contains forbidden source/secret key %q", i, badKey)
		}
	}
	return bundle, nil
}

var forbiddenProjectionPayloadKeys = map[string]struct{}{
	"raw_source":    {},
	"source_code":   {},
	"patch_text":    {},
	"diff_body":     {},
	"raw_diff":      {},
	"private_notes": {},
	"symbol_body":   {},
	"secret_token":  {},
	"credentials":   {},
}

func detectForbiddenSourceKey(v any) (string, bool) {
	switch cur := v.(type) {
	case map[string]any:
		for k, child := range cur {
			if _, bad := forbiddenProjectionPayloadKeys[strings.ToLower(strings.TrimSpace(k))]; bad {
				return k, true
			}
			if badKey, found := detectForbiddenSourceKey(child); found {
				return badKey, true
			}
		}
	case []any:
		for _, item := range cur {
			if badKey, found := detectForbiddenSourceKey(item); found {
				return badKey, true
			}
		}
	}
	return "", false
}

func isShallowRepository(ctx context.Context, gr *gitRunner) bool {
	out, err := gr.run(ctx, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(string(out)), "true")
}

func commitDeclaredParents(ctx context.Context, gr *gitRunner, commitSHA string) []string {
	out, err := gr.run(ctx, "cat-file", "-p", commitSHA)
	if err != nil {
		return nil
	}
	var parents []string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(line) == "" {
			break
		}
		if strings.HasPrefix(line, "parent ") {
			p := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(line, "parent ")))
			if full40HexPattern.MatchString(p) {
				parents = append(parents, p)
			}
		}
	}
	return parents
}

func resolveAcceptedCommitSHA(ctx context.Context, gr *gitRunner, rev string) (string, error) {
	r := strings.TrimSpace(rev)
	if r == "" || strings.EqualFold(r, "HEAD") {
		_, _, headSHA, err := gr.detectDefaultBranch(ctx)
		if err != nil {
			return "", err
		}
		sha := strings.ToLower(strings.TrimSpace(headSHA))
		if !full40HexPattern.MatchString(sha) {
			return "", fmt.Errorf("resolved default branch HEAD %q is not a valid 40-hex commit SHA", sha)
		}
		return sha, nil
	}
	if !ValidateRevParam(r) {
		return "", fmt.Errorf("invalid revision parameter %q", rev)
	}
	return resolveGitObjectHex(ctx, gr, r+"^{commit}")
}

func resolveGitObjectHex(ctx context.Context, gr *gitRunner, revSpec string) (string, error) {
	out, err := gr.run(ctx, "rev-parse", "--verify", revSpec)
	if err != nil {
		return "", err
	}
	sha := strings.ToLower(strings.TrimSpace(string(out)))
	if !full40HexPattern.MatchString(sha) {
		return "", fmt.Errorf("git object %q resolved to non-40-hex value %q", revSpec, sha)
	}
	return sha, nil
}

func cloneStringPtr(p *string) *string {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func canonicalCompactJSON(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var generic any
	if err := dec.Decode(&generic); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(generic); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func encodeBoundedPayload(v any, setByteSize func(int)) ([]byte, string, error) {
	setByteSize(0)
	first, err := canonicalCompactJSON(v)
	if err != nil {
		return nil, "", err
	}
	setByteSize(len(first))
	finalBytes, err := canonicalCompactJSON(v)
	if err != nil {
		return nil, "", err
	}

	if len(finalBytes) != len(first) {
		setByteSize(len(finalBytes))
		finalBytes, err = canonicalCompactJSON(v)
		if err != nil {
			return nil, "", err
		}
	}
	if len(finalBytes) > MaxProjectionUnitBytes {
		return nil, "", fmt.Errorf("projection unit payload %d bytes exceeds %d byte ceiling", len(finalBytes), MaxProjectionUnitBytes)
	}
	sum := sha256.Sum256(finalBytes)
	return finalBytes, "sha256:" + hex.EncodeToString(sum[:]), nil
}

func buildProjectionInfraSummary(mf ManifoldResponse) (*ProjectionInfraSummary, []ProjectionEdge) {
	byKind := map[string]int{}
	var infraComps []string
	ciCount := 0
	for _, c := range mf.Components {
		if !c.PresentAtRev {
			continue
		}
		low := strings.ToLower(c.ID)
		switch {
		case strings.HasPrefix(low, ".github/workflows"), strings.HasPrefix(low, ".buildkite"):
			ciCount++
			byKind["ci_workflow"]++
			infraComps = append(infraComps, c.ID)
		case strings.HasPrefix(low, "terraform"), strings.HasPrefix(low, "opentofu"), strings.HasPrefix(low, "tofu"):
			byKind["terraform"]++
			infraComps = append(infraComps, c.ID)
		case strings.HasPrefix(low, "k8s"), strings.HasPrefix(low, "kubernetes"), strings.HasPrefix(low, "helm"), strings.HasPrefix(low, "charts"), strings.HasPrefix(low, "kustomize"):
			byKind["kubernetes"]++
			infraComps = append(infraComps, c.ID)
		case strings.HasPrefix(low, "docker"):
			byKind["docker"]++
			infraComps = append(infraComps, c.ID)
		case strings.HasPrefix(low, "infra"), strings.HasPrefix(low, "pulumi"), strings.HasPrefix(low, "cdk"), strings.HasPrefix(low, "cloudformation"), strings.HasPrefix(low, "deploy"), strings.HasPrefix(low, "cloudflare"):
			byKind["infra"]++
			infraComps = append(infraComps, c.ID)
		}
	}
	var corrEdges []ProjectionEdge
	infraEdges := 0
	ciEdges := 0
	for _, e := range mf.Edges {
		if e.Kind == "infra_provisions" || e.Kind == "ci_validates" {
			if e.Kind == "infra_provisions" {
				infraEdges++
			} else {
				ciEdges++
			}
			corrEdges = append(corrEdges, ProjectionEdge{
				From:          e.From,
				To:            e.To,
				Kind:          e.Kind,
				Recorded:      e.Recorded,
				EvidenceCount: e.EvidenceCount,
			})
		}
	}
	if len(infraComps) == 0 && len(corrEdges) == 0 {
		return nil, nil
	}
	sort.Strings(infraComps)
	return &ProjectionInfraSummary{
		IaCComponentCount:    len(infraComps),
		CIWorkflowCount:      ciCount,
		InfraProvisionsEdges: infraEdges,
		CIValidatesEdges:     ciEdges,
		InfraComponents:      infraComps,
		ByKind:               byKind,
	}, corrEdges
}
