package constellation

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (

	FederationGroupSchemaVersion = "decapod.federation.group.v1"

	maxGroupManifestBytes = 1024 * 1024
	maxGroupCount         = 64
	maxGroupMembers       = 128
	maxGroupEdges         = 512
)

var (

	ErrInvalidGroupManifest = errors.New("invalid federation group manifest")

	ErrSecretInGroupManifest = errors.New("federation group manifest must not contain secret or credential fields")

	safeGroupIDRe = regexp.MustCompile(`^[a-zA-Z0-9._:-]{1,128}$`)
	safeRepoIDRe  = regexp.MustCompile(`^[a-zA-Z0-9._/-]{1,128}$`)

	manifestSecretKeyFragments = []string{
		"secret", "token", "password", "passwd", "api_key", "apikey",
		"private_key", "access_key", "credential", "dsn", "connection_string",
		"client_secret", "bearer", "cookie", "authorization",
	}
)

type GroupManifest struct {
	SchemaVersion string            `json:"schema_version"`
	Company       string            `json:"company,omitempty"`
	OrgID         string            `json:"org_id,omitempty"`
	Groups        []GroupDefinition `json:"groups"`
}

type GroupDefinition struct {
	ID            string              `json:"id"`
	Name          string              `json:"name"`
	Kind          string              `json:"kind,omitempty"`
	OrgID         string              `json:"org_id,omitempty"`
	Description   string              `json:"description,omitempty"`
	ReleaseTrain  string              `json:"release_train,omitempty"`
	RolloutStages []string            `json:"rollout_stages,omitempty"`
	Members       []GroupRepoMember   `json:"members"`
	ContractEdges []GroupContractEdge `json:"contract_edges,omitempty"`
}

type GroupRepoMember struct {
	RepoID       string   `json:"repo_id"`
	Name         string   `json:"name,omitempty"`
	Role         string   `json:"role,omitempty"`
	TargetTag    string   `json:"target_tag,omitempty"`
	ReleaseStage string   `json:"release_stage,omitempty"`
	IaCModules   []string `json:"iac_modules,omitempty"`
}

type GroupContractEdge struct {
	ID                 string `json:"id,omitempty"`
	FromRepoID         string `json:"from_repo_id"`
	ToRepoID           string `json:"to_repo_id"`
	Kind               string `json:"kind"`
	ContractName       string `json:"contract_name"`
	DeclaredConstraint string `json:"declared_constraint,omitempty"`
	LockedVersion      string `json:"locked_version,omitempty"`
	ExpectedVersion    string `json:"expected_version,omitempty"`
	BoundaryComponent  string `json:"boundary_component,omitempty"`
	ProvenanceFile     string `json:"provenance_file,omitempty"`
	ProvenanceLine     int    `json:"provenance_line,omitempty"`
}

func LoadGroupManifestFile(path string) (GroupManifest, error) {
	cleaned := strings.TrimSpace(path)
	if cleaned == "" {
		return GroupManifest{}, fmt.Errorf("%w: path is required", ErrInvalidGroupManifest)
	}
	info, err := os.Stat(cleaned)
	if err != nil {
		return GroupManifest{}, fmt.Errorf("stat federation group manifest: %w", err)
	}
	if !info.Mode().IsRegular() {
		return GroupManifest{}, fmt.Errorf("%w: must be a regular file", ErrInvalidGroupManifest)
	}
	if info.Size() > maxGroupManifestBytes {
		return GroupManifest{}, fmt.Errorf("%w: exceeds %d bytes", ErrInvalidGroupManifest, maxGroupManifestBytes)
	}
	f, err := os.Open(cleaned)
	if err != nil {
		return GroupManifest{}, fmt.Errorf("open federation group manifest: %w", err)
	}
	defer f.Close()

	raw, err := io.ReadAll(io.LimitReader(f, maxGroupManifestBytes+1))
	if err != nil {
		return GroupManifest{}, fmt.Errorf("read federation group manifest: %w", err)
	}
	if len(raw) == 0 || len(raw) > maxGroupManifestBytes {
		return GroupManifest{}, fmt.Errorf("%w: manifest must be non-empty and <= 1 MiB", ErrInvalidGroupManifest)
	}
	return ParseGroupManifest(raw)
}

func ParseGroupManifest(raw []byte) (GroupManifest, error) {
	if len(raw) == 0 || len(raw) > maxGroupManifestBytes {
		return GroupManifest{}, fmt.Errorf("%w: empty or oversized manifest", ErrInvalidGroupManifest)
	}

	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return GroupManifest{}, fmt.Errorf("%w: %v", ErrInvalidGroupManifest, err)
	}
	if badKey, found := findManifestSecretKey(generic); found {
		return GroupManifest{}, fmt.Errorf("%w: forbidden key %q", ErrSecretInGroupManifest, badKey)
	}

	var m GroupManifest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return GroupManifest{}, fmt.Errorf("%w: %v", ErrInvalidGroupManifest, err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return GroupManifest{}, fmt.Errorf("%w: trailing JSON tokens", ErrInvalidGroupManifest)
	}
	if strings.TrimSpace(m.SchemaVersion) != FederationGroupSchemaVersion {
		return GroupManifest{}, fmt.Errorf("%w: unsupported schema_version %q (expected %q)", ErrInvalidGroupManifest, m.SchemaVersion, FederationGroupSchemaVersion)
	}
	if len(m.Groups) > maxGroupCount {
		return GroupManifest{}, fmt.Errorf("%w: exceeds maximum %d groups", ErrInvalidGroupManifest, maxGroupCount)
	}

	seenGroups := make(map[string]struct{}, len(m.Groups))
	for gi := range m.Groups {
		g := &m.Groups[gi]
		g.ID = strings.TrimSpace(g.ID)
		g.Name = strings.TrimSpace(g.Name)
		g.Kind = normalizeGroupKind(g.Kind)
		g.OrgID = strings.TrimSpace(g.OrgID)
		if !safeGroupIDRe.MatchString(g.ID) {
			return GroupManifest{}, fmt.Errorf("%w: group[%d] invalid id %q", ErrInvalidGroupManifest, gi, g.ID)
		}
		if _, dup := seenGroups[g.ID]; dup {
			return GroupManifest{}, fmt.Errorf("%w: duplicate group id %q", ErrInvalidGroupManifest, g.ID)
		}
		seenGroups[g.ID] = struct{}{}
		if g.Name == "" {
			g.Name = g.ID
		}
		if len(g.Members) > maxGroupMembers {
			return GroupManifest{}, fmt.Errorf("%w: group %q exceeds %d members", ErrInvalidGroupManifest, g.ID, maxGroupMembers)
		}
		seenMembers := make(map[string]struct{}, len(g.Members))
		for mi := range g.Members {
			mem := &g.Members[mi]
			mem.RepoID = strings.TrimSpace(mem.RepoID)
			if !safeRepoIDRe.MatchString(mem.RepoID) || strings.Contains(mem.RepoID, "..") {
				return GroupManifest{}, fmt.Errorf("%w: group %q invalid member repo_id %q", ErrInvalidGroupManifest, g.ID, mem.RepoID)
			}
			if _, dup := seenMembers[mem.RepoID]; dup {
				return GroupManifest{}, fmt.Errorf("%w: group %q duplicate member %q", ErrInvalidGroupManifest, g.ID, mem.RepoID)
			}
			seenMembers[mem.RepoID] = struct{}{}
		}
		if len(g.ContractEdges) > maxGroupEdges {
			return GroupManifest{}, fmt.Errorf("%w: group %q exceeds %d contract edges", ErrInvalidGroupManifest, g.ID, maxGroupEdges)
		}
		for ei := range g.ContractEdges {
			edge := &g.ContractEdges[ei]
			edge.FromRepoID = strings.TrimSpace(edge.FromRepoID)
			edge.ToRepoID = strings.TrimSpace(edge.ToRepoID)
			edge.ContractName = strings.TrimSpace(edge.ContractName)
			edge.Kind = normalizeDeclaredEdgeKind(edge.Kind)
			if !safeRepoIDRe.MatchString(edge.FromRepoID) || !safeRepoIDRe.MatchString(edge.ToRepoID) || strings.Contains(edge.FromRepoID, "..") || strings.Contains(edge.ToRepoID, "..") {
				return GroupManifest{}, fmt.Errorf("%w: group %q edge[%d] invalid repo endpoint", ErrInvalidGroupManifest, g.ID, ei)
			}
			if edge.ContractName == "" {
				return GroupManifest{}, fmt.Errorf("%w: group %q edge[%d] contract_name is required", ErrInvalidGroupManifest, g.ID, ei)
			}
			if edge.ProvenanceFile != "" && strings.Contains(edge.ProvenanceFile, "..") {
				return GroupManifest{}, fmt.Errorf("%w: group %q edge[%d] invalid provenance_file", ErrInvalidGroupManifest, g.ID, ei)
			}
		}
	}

	sort.Slice(m.Groups, func(i, j int) bool {
		return m.Groups[i].ID < m.Groups[j].ID
	})
	return m, nil
}

func DiscoverRepoGroupManifest(repoRoot string) (GroupManifest, bool, error) {
	root := strings.TrimSpace(repoRoot)
	if root == "" {
		return GroupManifest{}, false, nil
	}
	candidate := filepath.Join(root, ".decapod", "federation.group.json")
	if _, err := os.Stat(candidate); err != nil {
		if os.IsNotExist(err) {
			return GroupManifest{}, false, nil
		}
		return GroupManifest{}, false, err
	}
	m, err := LoadGroupManifestFile(candidate)
	if err != nil {
		return GroupManifest{}, false, err
	}
	return m, true, nil
}

func FilterGroupManifestByAllowedRepos(m GroupManifest, allowedRepos map[string]struct{}) GroupManifest {
	if len(allowedRepos) == 0 {
		return GroupManifest{
			SchemaVersion: m.SchemaVersion,
			Company:       m.Company,
			OrgID:         m.OrgID,
			Groups:        []GroupDefinition{},
		}
	}
	out := GroupManifest{
		SchemaVersion: m.SchemaVersion,
		Company:       m.Company,
		OrgID:         m.OrgID,
		Groups:        make([]GroupDefinition, 0, len(m.Groups)),
	}
	for _, g := range m.Groups {
		fg := GroupDefinition{
			ID:            g.ID,
			Name:          g.Name,
			Kind:          g.Kind,
			OrgID:         g.OrgID,
			Description:   g.Description,
			ReleaseTrain:  g.ReleaseTrain,
			RolloutStages: append([]string(nil), g.RolloutStages...),
			Members:       make([]GroupRepoMember, 0, len(g.Members)),
			ContractEdges: make([]GroupContractEdge, 0, len(g.ContractEdges)),
		}
		for _, mem := range g.Members {
			if _, ok := allowedRepos[mem.RepoID]; ok {
				fg.Members = append(fg.Members, mem)
			}
		}
		if len(fg.Members) == 0 {
			continue
		}
		for _, edge := range g.ContractEdges {
			_, fromOK := allowedRepos[edge.FromRepoID]
			_, toOK := allowedRepos[edge.ToRepoID]
			if fromOK && toOK {
				fg.ContractEdges = append(fg.ContractEdges, edge)
			}
		}
		out.Groups = append(out.Groups, fg)
	}
	return out
}

func normalizeGroupKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "business_unit", "program", "release_train", "platform":
		return strings.ToLower(strings.TrimSpace(kind))
	default:
		return "program"
	}
}

func normalizeDeclaredEdgeKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "contract", "artifact", "iac", "runtime":
		return strings.ToLower(strings.TrimSpace(kind))
	default:
		return "contract"
	}
}

func findManifestSecretKey(v any) (string, bool) {
	switch cur := v.(type) {
	case map[string]any:
		for k, val := range cur {
			low := strings.ToLower(strings.TrimSpace(k))
			for _, frag := range manifestSecretKeyFragments {
				if strings.Contains(low, frag) {
					return k, true
				}
			}
			if bad, found := findManifestSecretKey(val); found {
				return bad, true
			}
		}
	case []any:
		for _, item := range cur {
			if bad, found := findManifestSecretKey(item); found {
				return bad, true
			}
		}
	}
	return "", false
}
