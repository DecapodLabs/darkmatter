package investigations

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

const (
	SchemaVersion       = "darkmatter.investigation.v1"
	ReopenSchemaVersion = "darkmatter.investigation_reopen.v1"
	AuthorityBoundary   = "Darkmatter investigation snapshot is read-only observation memory; Decapod alone adjudicates governance."

	MaxInvestigations   = 256
	MaxRecordBytes      = 64 * 1024
	MaxIDLength         = 96
	MaxTitleChars       = 160
	MaxNotesChars       = 1000
	MaxActiveDimensions = 16
	MaxDimensionChars   = 64
	MaxLensChars        = 64
	MaxRevisionHistory  = 16
	MaxEngineVerChars   = 96
)

var (
	ErrNotFound             = errors.New("investigation not found")
	ErrInvalidID            = errors.New("invalid investigation id")
	ErrInvalidInvestigation = errors.New("invalid investigation")
	ErrCapacityExceeded     = errors.New("saved investigation limit reached")
	ErrRecordTooLarge       = errors.New("investigation record exceeds 64 KiB limit")
)

var (
	safeIDPattern      = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,96}$`)
	safeRepoPattern    = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,128}$`)
	fullHexSHAPattern  = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)
	shortHexSHAPattern = regexp.MustCompile(`^[0-9a-fA-F]{7,40}$`)
	sha256HexPattern   = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
)

var validPerspectives = map[string]bool{
	"codebase":   true,
	"governance": true,
	"unified":    true,
}

var validStrata = map[string]bool{
	"code_graph": true,
	"full_graph": true,
}

var validScaleLevels = map[string]bool{
	"ecosystem":  true,
	"repository": true,
	"region":     true,
	"module":     true,
	"file":       true,
	"symbol":     true,
}

type CameraPose struct {
	Yaw   float64 `json:"yaw"`
	Pitch float64 `json:"pitch"`
	Dist  float64 `json:"dist"`
	Tx    float64 `json:"tx"`
	Ty    float64 `json:"ty"`
	Tz    float64 `json:"tz"`
}

type RevisionSnapshot struct {
	Version              int    `json:"version"`
	UpdatedAt            string `json:"updated_at"`
	Rev                  string `json:"rev"`
	TreeSHA              string `json:"tree_sha"`
	CompareRev           string `json:"compare_rev,omitempty"`
	ExprDigest           string `json:"expr_digest"`
	RecordedResultDigest string `json:"recorded_result_digest"`
	RecordedResultCount  int    `json:"recorded_result_count"`
	HeadRevAtSave        string `json:"head_rev_at_save,omitempty"`
}

type Investigation struct {
	SchemaVersion              string                                  `json:"schema_version"`
	InvestigationID            string                                  `json:"investigation_id"`
	Version                    int                                     `json:"version,omitempty"`
	ParentInvestigationID      string                                  `json:"parent_investigation_id,omitempty"`
	ParentVersion              int                                     `json:"parent_version,omitempty"`
	EngineVersion              string                                  `json:"engine_version,omitempty"`
	Title                      string                                  `json:"title"`
	Notes                      string                                  `json:"notes,omitempty"`
	CreatedAt                  string                                  `json:"created_at"`
	UpdatedAt                  string                                  `json:"updated_at"`
	Repository                 string                                  `json:"repository"`
	Rev                        string                                  `json:"rev"`
	TreeSHA                    string                                  `json:"tree_sha"`
	HeadRevAtSave              string                                  `json:"head_rev_at_save,omitempty"`
	CompareRev                 string                                  `json:"compare_rev,omitempty"`
	Perspective                string                                  `json:"perspective"`
	Stratum                    string                                  `json:"stratum"`
	ScaleLevel                 string                                  `json:"scale_level"`
	ActiveDimensions           []string                                `json:"active_dimensions"`
	ActiveLens                 string                                  `json:"active_lens,omitempty"`
	CameraPose                 *CameraPose                             `json:"camera_pose,omitempty"`
	Expr                       manifold.ReasoningExpr                  `json:"expr"`
	ExprDigest                 string                                  `json:"expr_digest"`
	RecordedResultDigest       string                                  `json:"recorded_result_digest"`
	RecordedResultCount        int                                     `json:"recorded_result_count"`
	RecordedTotalUniverseCount int                                     `json:"recorded_total_universe_count"`
	RecordedInducedMetrics     *manifold.ReasoningInducedMetrics       `json:"recorded_induced_metrics,omitempty"`
	RecordedFourReality        *manifold.ReasoningFourRealityBreakdown `json:"recorded_four_reality,omitempty"`
	RecordedAmnionQuestion     string                                  `json:"recorded_amnion_question"`
	RecordedAmnionSummary      string                                  `json:"recorded_amnion_summary"`
	RevisionHistory            []RevisionSnapshot                      `json:"revision_history,omitempty"`
	Workspace                  *WorkspaceView                          `json:"workspace,omitempty"`
	AuthorityBoundary          string                                  `json:"authority_boundary"`
}

type canonicalResultDigestPayload struct {
	TreeSHA           string   `json:"tree_sha"`
	Stratum           string   `json:"stratum"`
	ExprDigest        string   `json:"expr_digest"`
	ResultIDs         []string `json:"result_ids"`
	InducedEdgesCount int      `json:"induced_edges_count"`
	Beta0             int      `json:"beta0"`
	Beta1             int      `json:"beta1"`
	SCCCount          int      `json:"scc_count"`
}

func ComputeResultDigest(res manifold.ReasoningResult) string {
	ids := make([]string, len(res.ResultIDs))
	copy(ids, res.ResultIDs)
	sort.Strings(ids)
	payload := canonicalResultDigestPayload{
		TreeSHA:           strings.TrimSpace(res.TreeSHA),
		Stratum:           strings.ToLower(strings.TrimSpace(res.Stratum)),
		ExprDigest:        strings.ToLower(strings.TrimSpace(res.ExprDigest)),
		ResultIDs:         ids,
		InducedEdgesCount: len(res.InducedEdges),
		Beta0:             res.InducedMetrics.Beta0,
		Beta1:             res.InducedMetrics.Beta1,
		SCCCount:          res.InducedMetrics.SCCsCount,
	}
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func ResolveStateDir() string {
	if env := strings.TrimSpace(os.Getenv("DARKMATTER_STATE_DIR")); env != "" {
		return filepath.Join(filepath.Clean(env), "investigations")
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && strings.TrimSpace(cfgDir) != "" {
		return filepath.Join(filepath.Clean(cfgDir), "darkmatter", "investigations")
	}
	return filepath.Join(os.TempDir(), "darkmatter-investigations")
}

func ValidateID(id string) error {
	if id == "" || len(id) > MaxIDLength {
		return fmt.Errorf("%w: length must be between 1 and %d", ErrInvalidID, MaxIDLength)
	}
	if id == "." || strings.HasPrefix(id, ".") || strings.Contains(id, "..") || strings.ContainsAny(id, `/\`) || strings.HasPrefix(id, "-") {
		return fmt.Errorf("%w: contains forbidden path or flag characters", ErrInvalidID)
	}
	for _, r := range id {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("%w: contains control characters", ErrInvalidID)
		}
	}
	if !safeIDPattern.MatchString(id) {
		return fmt.Errorf("%w: must match ^[a-zA-Z0-9._-]{1,96}$", ErrInvalidID)
	}
	return nil
}

func GenerateID(title string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(title)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
		if b.Len() >= 48 {
			break
		}
	}
	slug := strings.Trim(b.String(), "-")
	if slug == "" {
		slug = "inv"
	}
	var rnd [6]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		h := sha256.Sum256([]byte(fmt.Sprintf("%s:%d", title, time.Now().UnixNano())))
		copy(rnd[:], h[:6])
	}
	return slug + "-" + hex.EncodeToString(rnd[:])
}

func IsValidPerspective(p string) bool {
	return validPerspectives[strings.ToLower(strings.TrimSpace(p))]
}

func IsValidStratum(s string) bool {
	return validStrata[strings.ToLower(strings.TrimSpace(s))]
}

func IsValidScaleLevel(s string) bool {
	return validScaleLevels[strings.ToLower(strings.TrimSpace(s))]
}

func ValidateInvestigation(inv *Investigation) error {
	if inv == nil {
		return fmt.Errorf("%w: nil investigation", ErrInvalidInvestigation)
	}
	if inv.Workspace != nil {
		if err := validateWorkspaceView(inv.Workspace); err != nil {
			return err
		}
	}
	inv.SchemaVersion = SchemaVersion
	inv.AuthorityBoundary = AuthorityBoundary

	if err := ValidateID(inv.InvestigationID); err != nil {
		return err
	}
	if inv.Version < 0 {
		return fmt.Errorf("%w: version must be non-negative", ErrInvalidInvestigation)
	}
	inv.ParentInvestigationID = strings.TrimSpace(inv.ParentInvestigationID)
	if inv.ParentInvestigationID != "" {
		if err := ValidateID(inv.ParentInvestigationID); err != nil {
			return fmt.Errorf("%w: invalid parent_investigation_id: %v", ErrInvalidInvestigation, err)
		}
		if inv.ParentInvestigationID == inv.InvestigationID {
			return fmt.Errorf("%w: parent_investigation_id must not equal investigation_id", ErrInvalidInvestigation)
		}
	}
	if inv.ParentVersion < 0 {
		return fmt.Errorf("%w: parent_version must be non-negative", ErrInvalidInvestigation)
	}
	inv.EngineVersion = strings.TrimSpace(inv.EngineVersion)
	if inv.EngineVersion == "" {
		inv.EngineVersion = manifold.ReasoningResultSchemaVersion
	}
	if utf8.RuneCountInString(inv.EngineVersion) > MaxEngineVerChars || containsDisallowedControl(inv.EngineVersion, false) {
		return fmt.Errorf("%w: invalid engine_version", ErrInvalidInvestigation)
	}
	inv.HeadRevAtSave = strings.TrimSpace(inv.HeadRevAtSave)
	if inv.HeadRevAtSave != "" && !fullHexSHAPattern.MatchString(inv.HeadRevAtSave) {
		return fmt.Errorf("%w: head_rev_at_save must be a 40-character Git commit SHA", ErrInvalidInvestigation)
	}
	if len(inv.RevisionHistory) > MaxRevisionHistory {
		inv.RevisionHistory = append([]RevisionSnapshot(nil), inv.RevisionHistory[len(inv.RevisionHistory)-MaxRevisionHistory:]...)
	}
	inv.Title = strings.TrimSpace(inv.Title)
	if inv.Title == "" || utf8.RuneCountInString(inv.Title) > MaxTitleChars {
		return fmt.Errorf("%w: title is required and must be <= %d characters", ErrInvalidInvestigation, MaxTitleChars)
	}
	if containsDisallowedControl(inv.Title, false) {
		return fmt.Errorf("%w: title contains control characters", ErrInvalidInvestigation)
	}

	inv.Notes = strings.TrimSpace(inv.Notes)
	if utf8.RuneCountInString(inv.Notes) > MaxNotesChars {
		return fmt.Errorf("%w: notes must be <= %d characters", ErrInvalidInvestigation, MaxNotesChars)
	}
	if containsDisallowedControl(inv.Notes, true) {
		return fmt.Errorf("%w: notes contain disallowed control characters", ErrInvalidInvestigation)
	}

	inv.Repository = strings.TrimSpace(inv.Repository)
	if inv.Repository == "" || !safeRepoPattern.MatchString(inv.Repository) {
		return fmt.Errorf("%w: valid repository identifier is required", ErrInvalidInvestigation)
	}

	inv.Rev = strings.TrimSpace(inv.Rev)
	if !fullHexSHAPattern.MatchString(inv.Rev) {
		return fmt.Errorf("%w: rev must be a pinned 40-character Git commit SHA", ErrInvalidInvestigation)
	}

	inv.TreeSHA = strings.TrimSpace(inv.TreeSHA)
	if !shortHexSHAPattern.MatchString(inv.TreeSHA) {
		return fmt.Errorf("%w: tree_sha must be a pinned Git tree SHA", ErrInvalidInvestigation)
	}

	inv.CompareRev = strings.TrimSpace(inv.CompareRev)
	if inv.CompareRev != "" && !shortHexSHAPattern.MatchString(inv.CompareRev) {
		return fmt.Errorf("%w: compare_rev must be a valid Git commit SHA", ErrInvalidInvestigation)
	}

	inv.Perspective = strings.ToLower(strings.TrimSpace(inv.Perspective))
	if !validPerspectives[inv.Perspective] {
		return fmt.Errorf("%w: perspective must be codebase, governance, or unified", ErrInvalidInvestigation)
	}

	inv.Stratum = strings.ToLower(strings.TrimSpace(inv.Stratum))
	if !validStrata[inv.Stratum] {
		return fmt.Errorf("%w: stratum must be code_graph or full_graph", ErrInvalidInvestigation)
	}

	inv.ScaleLevel = strings.ToLower(strings.TrimSpace(inv.ScaleLevel))
	if !validScaleLevels[inv.ScaleLevel] {
		return fmt.Errorf("%w: scale_level must be ecosystem, repository, region, module, file, or symbol", ErrInvalidInvestigation)
	}

	dims := make([]string, 0, len(inv.ActiveDimensions))
	seenDim := make(map[string]bool, len(inv.ActiveDimensions))
	for _, rawDim := range inv.ActiveDimensions {
		d := strings.TrimSpace(rawDim)
		if d == "" {
			continue
		}
		if utf8.RuneCountInString(d) > MaxDimensionChars || containsDisallowedControl(d, false) {
			return fmt.Errorf("%w: invalid active_dimensions entry", ErrInvalidInvestigation)
		}
		if !seenDim[d] {
			seenDim[d] = true
			dims = append(dims, d)
		}
	}
	if len(dims) > MaxActiveDimensions {
		return fmt.Errorf("%w: active_dimensions exceeds limit of %d", ErrInvalidInvestigation, MaxActiveDimensions)
	}
	inv.ActiveDimensions = dims

	inv.ActiveLens = strings.TrimSpace(inv.ActiveLens)
	if utf8.RuneCountInString(inv.ActiveLens) > MaxLensChars || containsDisallowedControl(inv.ActiveLens, false) {
		return fmt.Errorf("%w: active_lens must be <= %d characters", ErrInvalidInvestigation, MaxLensChars)
	}

	if inv.CameraPose != nil {
		cp := inv.CameraPose
		for _, v := range []float64{cp.Yaw, cp.Pitch, cp.Dist, cp.Tx, cp.Ty, cp.Tz} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("%w: camera_pose contains non-finite coordinates", ErrInvalidInvestigation)
			}
		}
	}

	inv.Expr = manifold.NormalizeReasoningExpr(inv.Expr)
	if _, _, err := manifold.ValidateReasoningExpr(inv.Expr); err != nil {
		return fmt.Errorf("%w: invalid expr: %v", ErrInvalidInvestigation, err)
	}

	inv.ExprDigest = strings.ToLower(strings.TrimSpace(inv.ExprDigest))
	if !sha256HexPattern.MatchString(inv.ExprDigest) {
		return fmt.Errorf("%w: expr_digest must be a 64-character SHA-256 hex digest", ErrInvalidInvestigation)
	}

	inv.RecordedResultDigest = strings.ToLower(strings.TrimSpace(inv.RecordedResultDigest))
	if !sha256HexPattern.MatchString(inv.RecordedResultDigest) {
		return fmt.Errorf("%w: recorded_result_digest must be a 64-character SHA-256 hex digest", ErrInvalidInvestigation)
	}

	if inv.RecordedResultCount < 0 || inv.RecordedTotalUniverseCount < 0 {
		return fmt.Errorf("%w: recorded counts must be non-negative", ErrInvalidInvestigation)
	}
	return nil
}

func containsDisallowedControl(s string, allowNewline bool) bool {
	for _, r := range s {
		if r == 0x7f {
			return true
		}
		if r < 0x20 {
			if allowNewline && (r == '\n' || r == '\r' || r == '\t') {
				continue
			}
			return true
		}
	}
	return false
}

type Store struct {
	mu  sync.RWMutex
	dir string
}

func NewStore(dir string) (*Store, error) {
	resolved := strings.TrimSpace(dir)
	if resolved == "" {
		resolved = ResolveStateDir()
	}
	resolved = filepath.Clean(resolved)
	if resolved == "" || resolved == "." || resolved == string(filepath.Separator) {
		return nil, fmt.Errorf("invalid investigations state directory %q", dir)
	}
	return &Store{dir: resolved}, nil
}

func NewDefaultStore() (*Store, error) {
	return NewStore(ResolveStateDir())
}

func (s *Store) Dir() string {
	return s.dir
}

func (s *Store) recordPath(id string) (string, error) {
	if err := ValidateID(id); err != nil {
		return "", err
	}
	fileName := id + ".json"
	full := filepath.Join(s.dir, fileName)
	if filepath.Dir(full) != s.dir || filepath.Base(full) != fileName {
		return "", ErrInvalidID
	}
	return full, nil
}

func (s *Store) Save(inv Investigation) (Investigation, bool, error) {
	if err := ValidateInvestigation(&inv); err != nil {
		return Investigation{}, false, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	finalPath, err := s.recordPath(inv.InvestigationID)
	if err != nil {
		return Investigation{}, false, err
	}

	created := true
	if existing, gErr := s.readRecordLocked(finalPath); gErr == nil {
		created = false
		if existing.CreatedAt != "" {
			inv.CreatedAt = existing.CreatedAt
		}
		if inv.ParentInvestigationID == "" && existing.ParentInvestigationID != "" {
			inv.ParentInvestigationID = existing.ParentInvestigationID
		}
		if inv.ParentVersion == 0 && existing.ParentVersion > 0 {
			inv.ParentVersion = existing.ParentVersion
		}
		prevVersion := existing.Version
		if prevVersion < 1 {
			prevVersion = 1
		}
		inv.Version = prevVersion + 1
		history := make([]RevisionSnapshot, 0, len(existing.RevisionHistory)+1)
		history = append(history, existing.RevisionHistory...)
		history = append(history, RevisionSnapshot{
			Version:              prevVersion,
			UpdatedAt:            existing.UpdatedAt,
			Rev:                  existing.Rev,
			TreeSHA:              existing.TreeSHA,
			CompareRev:           existing.CompareRev,
			ExprDigest:           existing.ExprDigest,
			RecordedResultDigest: existing.RecordedResultDigest,
			RecordedResultCount:  existing.RecordedResultCount,
			HeadRevAtSave:        existing.HeadRevAtSave,
		})
		if len(history) > MaxRevisionHistory {
			history = history[len(history)-MaxRevisionHistory:]
		}
		inv.RevisionHistory = history
	} else if !errors.Is(gErr, ErrNotFound) && !errors.Is(gErr, os.ErrNotExist) {

		if _, statErr := os.Lstat(finalPath); statErr == nil {
			created = false
		}
	}
	if created && inv.Version < 1 {
		inv.Version = 1
	}

	if created {
		count, cErr := s.countRecordsLocked()
		if cErr != nil {
			return Investigation{}, false, cErr
		}
		if count >= MaxInvestigations {
			return Investigation{}, false, ErrCapacityExceeded
		}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if created || strings.TrimSpace(inv.CreatedAt) == "" {
		inv.CreatedAt = now
	}
	inv.UpdatedAt = now

	encoded, err := json.MarshalIndent(inv, "", "  ")
	if err != nil {
		return Investigation{}, false, fmt.Errorf("marshal investigation: %w", err)
	}
	encoded = append(encoded, '\n')
	if len(encoded) > MaxRecordBytes {
		return Investigation{}, false, ErrRecordTooLarge
	}

	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return Investigation{}, false, fmt.Errorf("create investigations state dir: %w", err)
	}
	if err := os.Chmod(s.dir, 0o700); err != nil {
		return Investigation{}, false, fmt.Errorf("chmod investigations state dir: %w", err)
	}

	tmp, err := os.CreateTemp(s.dir, ".inv-*.tmp")
	if err != nil {
		return Investigation{}, false, fmt.Errorf("create temp investigation file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(encoded); err != nil {
		_ = tmp.Close()
		return Investigation{}, false, fmt.Errorf("write temp investigation file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return Investigation{}, false, fmt.Errorf("sync temp investigation file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return Investigation{}, false, fmt.Errorf("close temp investigation file: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return Investigation{}, false, fmt.Errorf("chmod temp investigation file: %w", err)
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return Investigation{}, false, fmt.Errorf("commit investigation file: %w", err)
	}
	cleanup = false
	return inv, created, nil
}

func (s *Store) Get(id string) (Investigation, error) {
	finalPath, err := s.recordPath(id)
	if err != nil {
		return Investigation{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.readRecordLocked(finalPath)
}

func (s *Store) List(repoFilter string) ([]Investigation, error) {
	repoFilter = strings.TrimSpace(repoFilter)

	s.mu.RLock()
	defer s.mu.RUnlock()

	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Investigation{}, nil
		}
		return nil, fmt.Errorf("list investigations dir: %w", err)
	}

	out := make([]Investigation, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".json") || strings.HasPrefix(name, ".") {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		if ValidateID(id) != nil {
			continue
		}
		full, pErr := s.recordPath(id)
		if pErr != nil {
			continue
		}
		inv, rErr := s.readRecordLocked(full)
		if rErr != nil {
			continue
		}
		if repoFilter != "" && inv.Repository != repoFilter {
			continue
		}
		out = append(out, inv)
	}

	sort.Slice(out, func(i, j int) bool {
		ti, okI := parseTimestamp(out[i].UpdatedAt)
		tj, okJ := parseTimestamp(out[j].UpdatedAt)
		if okI && okJ && !ti.Equal(tj) {
			return ti.After(tj)
		}
		if out[i].UpdatedAt != out[j].UpdatedAt {
			return out[i].UpdatedAt > out[j].UpdatedAt
		}
		return out[i].InvestigationID < out[j].InvestigationID
	})

	return out, nil
}

func (s *Store) Delete(id string) error {
	finalPath, err := s.recordPath(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.Remove(finalPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return fmt.Errorf("delete investigation: %w", err)
	}
	return nil
}

func (s *Store) countRecordsLocked() (int, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, fmt.Errorf("read investigations dir: %w", err)
	}
	count := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".json") || strings.HasPrefix(name, ".") {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		if ValidateID(id) == nil {
			count++
		}
	}
	return count, nil
}

func (s *Store) readRecordLocked(path string) (Investigation, error) {
	info, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Investigation{}, ErrNotFound
		}
		return Investigation{}, fmt.Errorf("stat investigation: %w", err)
	}
	if !info.Mode().IsRegular() {
		return Investigation{}, ErrInvalidInvestigation
	}
	if info.Size() > MaxRecordBytes {
		return Investigation{}, ErrRecordTooLarge
	}

	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Investigation{}, ErrNotFound
		}
		return Investigation{}, fmt.Errorf("open investigation: %w", err)
	}
	defer f.Close()

	raw, err := io.ReadAll(io.LimitReader(f, MaxRecordBytes+1))
	if err != nil {
		return Investigation{}, fmt.Errorf("read investigation: %w", err)
	}
	if len(raw) > MaxRecordBytes {
		return Investigation{}, ErrRecordTooLarge
	}

	var inv Investigation
	if err := json.Unmarshal(raw, &inv); err != nil {
		return Investigation{}, fmt.Errorf("decode investigation: %w", err)
	}
	if inv.SchemaVersion == "" {
		inv.SchemaVersion = SchemaVersion
	}
	if inv.Version < 1 {
		inv.Version = 1
	}
	if inv.EngineVersion == "" {
		inv.EngineVersion = manifold.ReasoningResultSchemaVersion
	}
	if inv.AuthorityBoundary == "" {
		inv.AuthorityBoundary = AuthorityBoundary
	}
	if inv.ActiveDimensions == nil {
		inv.ActiveDimensions = []string{}
	}
	return inv, nil
}

func parseTimestamp(s string) (time.Time, bool) {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, true
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	return time.Time{}, false
}
