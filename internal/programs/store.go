package programs

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	SchemaVersion       = "darkmatter.saved_program.v1"
	ReplaySchemaVersion = "darkmatter.program_replay.v1"
	AuthorityBoundary   = manifold.ProgramAuthorityBoundary

	MaxPrograms   = 256
	MaxRecordBytes = 64 * 1024
	MaxIDLength   = 96
	MaxTitleChars = 160
	MaxNotesChars = 1000
)

var (
	ErrNotFound         = errors.New("saved program not found")
	ErrInvalidID        = errors.New("invalid program id")
	ErrInvalidProgram   = errors.New("invalid saved program record")
	ErrCapacityExceeded = errors.New("saved program limit reached")
	ErrRecordTooLarge   = errors.New("saved program record exceeds 64 KiB limit")
)

var (
	safeIDPattern      = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,96}$`)
	safeRepoPattern    = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,128}$`)
	fullHexSHAPattern  = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)
	shortHexSHAPattern = regexp.MustCompile(`^[0-9a-fA-F]{7,40}$`)
	sha256HexPattern   = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
)

type SavedStageBaseline struct {
	StageID           string   `json:"stage_id"`
	StageResultDigest string   `json:"stage_result_digest"`
	ResultIDs         []string `json:"result_ids"`
	ResultCount       int      `json:"result_count"`
	EpistemicTag      string   `json:"epistemic_tag"`
}

type SavedProgram struct {
	SchemaVersion     string                    `json:"schema_version"`
	ProgramID         string                    `json:"program_id"`
	Title             string                    `json:"title"`
	Notes             string                    `json:"notes,omitempty"`
	CreatedAt         string                    `json:"created_at"`
	UpdatedAt         string                    `json:"updated_at"`
	Repository        string                    `json:"repository"`
	Rev               string                    `json:"rev"`
	TreeSHA           string                    `json:"tree_sha"`
	CompareRev        string                    `json:"compare_rev,omitempty"`
	Stratum           string                    `json:"stratum"`
	Program           manifold.ReasoningProgram `json:"program"`
	ProgramDigest     string                    `json:"program_digest"`
	HasCounterfactual bool                      `json:"has_counterfactual"`
	RecordedStages    []SavedStageBaseline      `json:"recorded_stages"`
	AuthorityBoundary string                    `json:"authority_boundary"`
}

func ResolveStateDir() string {
	if env := strings.TrimSpace(os.Getenv("DARKMATTER_STATE_DIR")); env != "" {
		return filepath.Join(filepath.Clean(env), "programs")
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && strings.TrimSpace(cfgDir) != "" {
		return filepath.Join(filepath.Clean(cfgDir), "darkmatter", "programs")
	}
	return filepath.Join(os.TempDir(), "darkmatter-programs")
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
		slug = "prog"
	}
	var rnd [6]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		h := sha256.Sum256([]byte(fmt.Sprintf("%s:%d", title, time.Now().UnixNano())))
		copy(rnd[:], h[:6])
	}
	return slug + "-" + hex.EncodeToString(rnd[:])
}

func containsDisallowedControl(s string, allowNewline bool) bool {
	for _, r := range s {
		if r == '\n' && allowNewline {
			continue
		}
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func ValidateSavedProgram(rec *SavedProgram) error {
	if rec == nil {
		return fmt.Errorf("%w: nil record", ErrInvalidProgram)
	}
	rec.SchemaVersion = SchemaVersion
	rec.AuthorityBoundary = AuthorityBoundary

	if err := ValidateID(rec.ProgramID); err != nil {
		return err
	}
	rec.Title = strings.TrimSpace(rec.Title)
	if rec.Title == "" || utf8.RuneCountInString(rec.Title) > MaxTitleChars {
		return fmt.Errorf("%w: title is required and must be <= %d characters", ErrInvalidProgram, MaxTitleChars)
	}
	if containsDisallowedControl(rec.Title, false) {
		return fmt.Errorf("%w: title contains control characters", ErrInvalidProgram)
	}
	rec.Notes = strings.TrimSpace(rec.Notes)
	if utf8.RuneCountInString(rec.Notes) > MaxNotesChars {
		return fmt.Errorf("%w: notes must be <= %d characters", ErrInvalidProgram, MaxNotesChars)
	}
	if containsDisallowedControl(rec.Notes, true) {
		return fmt.Errorf("%w: notes contain disallowed control characters", ErrInvalidProgram)
	}

	rec.Repository = strings.TrimSpace(rec.Repository)
	if rec.Repository == "" || !safeRepoPattern.MatchString(rec.Repository) {
		return fmt.Errorf("%w: valid repository identifier is required", ErrInvalidProgram)
	}
	rec.Rev = strings.TrimSpace(rec.Rev)
	if !fullHexSHAPattern.MatchString(rec.Rev) {
		return fmt.Errorf("%w: rev must be a pinned 40-character Git commit SHA", ErrInvalidProgram)
	}
	rec.TreeSHA = strings.TrimSpace(rec.TreeSHA)
	if !shortHexSHAPattern.MatchString(rec.TreeSHA) {
		return fmt.Errorf("%w: tree_sha must be a pinned Git tree SHA", ErrInvalidProgram)
	}
	rec.CompareRev = strings.TrimSpace(rec.CompareRev)
	if rec.CompareRev != "" && !shortHexSHAPattern.MatchString(rec.CompareRev) {
		return fmt.Errorf("%w: compare_rev must be a valid Git commit SHA", ErrInvalidProgram)
	}
	rec.Stratum = strings.ToLower(strings.TrimSpace(rec.Stratum))
	if rec.Stratum == "" {
		rec.Stratum = "code_graph"
	}
	if rec.Stratum != "code_graph" && rec.Stratum != "full_graph" {
		return fmt.Errorf("%w: stratum must be code_graph or full_graph", ErrInvalidProgram)
	}
	plan, err := manifold.ValidateAndTypeCheckProgram(rec.Program)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidProgram, err)
	}
	rec.Program = plan.Normalized

	rec.ProgramDigest = strings.ToLower(strings.TrimSpace(rec.ProgramDigest))
	if !sha256HexPattern.MatchString(rec.ProgramDigest) {
		return fmt.Errorf("%w: program_digest must be a 64-character hex SHA-256", ErrInvalidProgram)
	}
	if len(rec.RecordedStages) != len(rec.Program.Stages) {
		return fmt.Errorf("%w: recorded_stages count must match stage count", ErrInvalidProgram)
	}
	for i := range rec.RecordedStages {
		rec.RecordedStages[i].StageResultDigest = strings.ToLower(strings.TrimSpace(rec.RecordedStages[i].StageResultDigest))
		if !sha256HexPattern.MatchString(rec.RecordedStages[i].StageResultDigest) {
			return fmt.Errorf("%w: stage %q has invalid stage_result_digest", ErrInvalidProgram, rec.RecordedStages[i].StageID)
		}
		if rec.RecordedStages[i].ResultIDs == nil {
			rec.RecordedStages[i].ResultIDs = []string{}
		}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if strings.TrimSpace(rec.CreatedAt) == "" {
		rec.CreatedAt = now
	}
	if strings.TrimSpace(rec.UpdatedAt) == "" {
		rec.UpdatedAt = now
	}
	return nil
}

type Store struct {
	mu  sync.RWMutex
	dir string
}

func NewStore(dir string) (*Store, error) {
	cleaned := filepath.Clean(strings.TrimSpace(dir))
	if cleaned == "" || cleaned == "." {
		return nil, fmt.Errorf("%w: store directory is required", ErrInvalidProgram)
	}
	if err := os.MkdirAll(cleaned, 0o700); err != nil {
		return nil, fmt.Errorf("create programs state dir: %w", err)
	}
	_ = os.Chmod(cleaned, 0o700)
	return &Store{dir: cleaned}, nil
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
	p := filepath.Join(s.dir, id+".json")
	rel, err := filepath.Rel(s.dir, p)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) || strings.Contains(rel, string(filepath.Separator)) {
		return "", ErrInvalidID
	}
	return p, nil
}

func readBoundedRegularFile(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: non-regular or symlink program file rejected", ErrInvalidProgram)
	}
	if info.Size() > MaxRecordBytes {
		return nil, ErrRecordTooLarge
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, MaxRecordBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxRecordBytes {
		return nil, ErrRecordTooLarge
	}
	return raw, nil
}

func (s *Store) Save(rec SavedProgram) (SavedProgram, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return SavedProgram{}, err
	}

	p, err := s.recordPath(rec.ProgramID)
	if err != nil {
		return SavedProgram{}, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	existing := false
	if raw, rErr := readBoundedRegularFile(p); rErr == nil {
		var prev SavedProgram
		if json.Unmarshal(raw, &prev) == nil && strings.TrimSpace(prev.CreatedAt) != "" {
			rec.CreatedAt = prev.CreatedAt
			existing = true
		}
	} else if !errors.Is(rErr, ErrNotFound) {
		return SavedProgram{}, rErr
	}

	if !existing {
		entries, err := os.ReadDir(s.dir)
		if err != nil {
			return SavedProgram{}, err
		}
		count := 0
		for _, ent := range entries {
			if !ent.IsDir() && strings.HasSuffix(ent.Name(), ".json") {
				count++
			}
		}
		if count >= MaxPrograms {
			return SavedProgram{}, fmt.Errorf("%w: maximum %d saved programs", ErrCapacityExceeded, MaxPrograms)
		}
		rec.CreatedAt = now
	}
	rec.UpdatedAt = now

	if err := ValidateSavedProgram(&rec); err != nil {
		return SavedProgram{}, err
	}

	encoded, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return SavedProgram{}, err
	}
	encoded = append(encoded, '\n')
	if len(encoded) > MaxRecordBytes {
		return SavedProgram{}, ErrRecordTooLarge
	}

	tmp, err := os.CreateTemp(s.dir, ".prog-*.tmp")
	if err != nil {
		return SavedProgram{}, err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return SavedProgram{}, err
	}
	if _, err := tmp.Write(encoded); err != nil {
		_ = tmp.Close()
		return SavedProgram{}, err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return SavedProgram{}, err
	}
	if err := tmp.Close(); err != nil {
		return SavedProgram{}, err
	}
	if err := os.Rename(tmpPath, p); err != nil {
		return SavedProgram{}, err
	}
	cleanup = false
	_ = os.Chmod(p, 0o600)
	return rec, nil
}

func (s *Store) Get(id string) (SavedProgram, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, err := s.recordPath(id)
	if err != nil {
		return SavedProgram{}, err
	}
	raw, err := readBoundedRegularFile(p)
	if err != nil {
		return SavedProgram{}, err
	}
	var rec SavedProgram
	if err := json.Unmarshal(raw, &rec); err != nil {
		return SavedProgram{}, fmt.Errorf("%w: corrupt JSON", ErrInvalidProgram)
	}
	if err := ValidateSavedProgram(&rec); err != nil {
		return SavedProgram{}, err
	}
	return rec, nil
}

func (s *Store) List(repoFilter string) ([]SavedProgram, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []SavedProgram{}, nil
		}
		return nil, err
	}
	filter := strings.TrimSpace(repoFilter)
	out := make([]SavedProgram, 0, len(entries))
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(ent.Name(), ".json")
		if ValidateID(id) != nil {
			continue
		}
		raw, err := readBoundedRegularFile(filepath.Join(s.dir, ent.Name()))
		if err != nil {
			continue
		}
		var rec SavedProgram
		if json.Unmarshal(raw, &rec) != nil {
			continue
		}
		if ValidateSavedProgram(&rec) != nil {
			continue
		}
		if filter != "" && rec.Repository != filter {
			continue
		}
		out = append(out, rec)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].UpdatedAt != out[j].UpdatedAt {
			return out[i].UpdatedAt > out[j].UpdatedAt
		}
		return out[i].ProgramID < out[j].ProgramID
	})
	return out, nil
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, err := s.recordPath(id)
	if err != nil {
		return err
	}
	info, err := os.Lstat(p)
	if err != nil {
		if os.IsNotExist(err) {
			return ErrNotFound
		}
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return ErrInvalidID
	}
	return os.Remove(p)
}
