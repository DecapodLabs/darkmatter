package workstation

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	FrictionSchemaVersion = "darkmatter.dogfood_friction.v1"
	maxFrictionEntries    = 500
)

var (
	ErrFrictionConsentRequired = errors.New("explicit user consent is required before recording a local friction entry")
	secretPattern              = regexp.MustCompile(`(?i)(sk_(live|test)_[A-Za-z0-9]+|gh[pousr]_[A-Za-z0-9]+|AIza[0-9A-Za-z_-]{20,}|Bearer\s+[A-Za-z0-9._-]+|xox[baprs]-[A-Za-z0-9-]+)`)
)

// FrictionRecord captures structured, opt-in local daily-driver friction without
// surveillance, raw prompts, terminal transcripts, private repo data, or credentials.
type FrictionRecord struct {
	SchemaVersion      string `json:"schema_version"`
	RecordedAt         string `json:"recorded_at"`
	Consent            bool   `json:"consent"`
	Category           string `json:"category"` // keyboard | terminal | browser | performance | continuity | proof | packaging | other
	Impact             string `json:"impact"`   // blocker | high | medium | low
	Expected           string `json:"expected"`
	Observed           string `json:"observed"`
	Reproduction       string `json:"reproduction"`
	OwningIssue        string `json:"owning_issue,omitempty"`
	TestedBuild        string `json:"tested_build"`
	WithinProductRemit bool   `json:"within_product_remit"`
	FollowUp           string `json:"follow_up,omitempty"`
}

type FrictionLog struct {
	mu   sync.Mutex
	path string
}

func NewFrictionLog(path string) *FrictionLog {
	p := strings.TrimSpace(path)
	if p == "" {
		if cfg, err := os.UserConfigDir(); err == nil && cfg != "" {
			p = filepath.Join(cfg, "darkmatter", "dogfood-friction.jsonl")
		} else {
			p = filepath.Join(os.TempDir(), "darkmatter-dogfood-friction.jsonl")
		}
	}
	return &FrictionLog{path: p}
}

func redactFrictionText(s string) string {
	clean := strings.TrimSpace(s)
	if len(clean) > 1000 {
		clean = clean[:1000]
	}
	clean = secretPattern.ReplaceAllString(clean, "<redacted-secret>")
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		clean = strings.ReplaceAll(clean, home, "<redacted-home>")
	}
	return clean
}

func (f *FrictionLog) Record(rec FrictionRecord) (FrictionRecord, error) {
	if !rec.Consent {
		return FrictionRecord{}, ErrFrictionConsentRequired
	}
	if strings.TrimSpace(rec.Category) == "" || strings.TrimSpace(rec.Observed) == "" {
		return FrictionRecord{}, errors.New("category and observed fields are required")
	}

	clean := FrictionRecord{
		SchemaVersion:      FrictionSchemaVersion,
		RecordedAt:         time.Now().UTC().Format(time.RFC3339),
		Consent:            true,
		Category:           redactFrictionText(rec.Category),
		Impact:             nonEmpty(redactFrictionText(rec.Impact), "medium"),
		Expected:           redactFrictionText(rec.Expected),
		Observed:           redactFrictionText(rec.Observed),
		Reproduction:       redactFrictionText(rec.Reproduction),
		OwningIssue:        redactFrictionText(rec.OwningIssue),
		TestedBuild:        redactFrictionText(rec.TestedBuild),
		WithinProductRemit: rec.WithinProductRemit,
		FollowUp:           redactFrictionText(rec.FollowUp),
	}

	line, err := json.Marshal(clean)
	if err != nil {
		return FrictionRecord{}, err
	}

	f.mu.Lock()
	defer f.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return FrictionRecord{}, err
	}
	file, err := os.OpenFile(f.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return FrictionRecord{}, err
	}
	_, wErr := file.Write(append(line, '\n'))
	cErr := file.Close()
	if wErr != nil {
		return FrictionRecord{}, wErr
	}
	return clean, cErr
}

func (f *FrictionLog) List() ([]FrictionRecord, error) {
	f.mu.Lock()
	raw, err := os.ReadFile(f.path)
	f.mu.Unlock()
	if err != nil {
		if os.IsNotExist(err) {
			return []FrictionRecord{}, nil
		}
		return nil, err
	}
	var out []FrictionRecord
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		var rec FrictionRecord
		if json.Unmarshal([]byte(trimmed), &rec) == nil {
			out = append(out, rec)
		}
	}
	if len(out) > maxFrictionEntries {
		out = out[len(out)-maxFrictionEntries:]
	}
	return out, nil
}
