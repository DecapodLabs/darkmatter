package snapshot

import (
	"fmt"
	"strings"
)

type DiscoveryStatus string

const (
	DiscoveryStatusReady          DiscoveryStatus = "ready"
	DiscoveryStatusEmpty          DiscoveryStatus = "empty"
	DiscoveryStatusMissingRoot    DiscoveryStatus = "missing_root"
	DiscoveryStatusUnreadableRoot DiscoveryStatus = "unreadable_root"
	DiscoveryStatusPartialError   DiscoveryStatus = "partial_error"
)

type DiscoveryIssue struct {
	Scope   string `json:"scope"`
	Code    string `json:"code"`
	Path    string `json:"path"`
	Entry   string `json:"entry,omitempty"`
	Message string `json:"message"`
}

type DiscoveryRootStatus struct {
	Path            string `json:"path"`
	Status          string `json:"status"`
	DiscoveredCount int    `json:"discovered_count"`
	IssueCount      int    `json:"issue_count"`
	Message         string `json:"message,omitempty"`
}

type DiscoveryRecovery struct {
	ReadOnly         bool   `json:"read_only"`
	AutoInitialize   bool   `json:"auto_initialize"`
	AutoUpload       bool   `json:"auto_upload"`
	ChooseFolderHint string `json:"choose_folder_hint"`
	ExplicitRepoHint string `json:"explicit_repo_hint"`
	ExplicitRepoCmd  string `json:"explicit_repo_cmd"`
}

type DiscoveryReport struct {
	Status          DiscoveryStatus       `json:"status"`
	ScannedPaths    []string              `json:"scanned_paths"`
	Roots           []DiscoveryRootStatus `json:"roots,omitempty"`
	DiscoveredCount int                   `json:"discovered_count"`
	IssueCount      int                   `json:"issue_count"`
	Issues          []DiscoveryIssue      `json:"issues,omitempty"`
	Summary         string                `json:"summary"`
	Recovery        DiscoveryRecovery     `json:"recovery"`
	ReadOnly        bool                  `json:"read_only"`
}

func DefaultDiscoveryRecovery() DiscoveryRecovery {
	return DiscoveryRecovery{
		ReadOnly:         true,
		AutoInitialize:   false,
		AutoUpload:       false,
		ChooseFolderHint: "Choose folder in the Darkmatter Mac app (Darkmatter -> Choose Project Folder...) to scan a different project directory (read-only; nothing is initialized or uploaded).",
		ExplicitRepoHint: `Or launch Darkmatter for a specific local checkout with darkmatter --repo "/path/to/project" (read-only; nothing is initialized or uploaded).`,
		ExplicitRepoCmd:  `darkmatter --repo "/path/to/project"`,
	}
}

func (r DiscoveryReport) LocalSourceState() LocalSourceState {
	switch r.Status {
	case DiscoveryStatusReady:
		return LocalSourceReady
	case DiscoveryStatusMissingRoot:
		return LocalSourceMissing
	case DiscoveryStatusUnreadableRoot:
		return LocalSourceInaccessible
	case DiscoveryStatusPartialError:
		if r.DiscoveredCount > 0 {
			return LocalSourceReady
		}
		allMissing := len(r.Issues) > 0
		for _, issue := range r.Issues {
			if issue.Code != "missing_root" {
				allMissing = false
				break
			}
		}
		if allMissing {
			return LocalSourceMissing
		}
		return LocalSourceInaccessible
	default:
		return LocalSourceEmptyScan
	}
}

func FormatDiscoverySummary(r DiscoveryReport) string {
	scanned := "configured project directories"
	if len(r.ScannedPaths) > 0 {
		scanned = strings.Join(r.ScannedPaths, ", ")
	}
	switch r.Status {
	case DiscoveryStatusReady:
		return fmt.Sprintf("Scanned %s and discovered %d readable %s (read-only).", scanned, r.DiscoveredCount, pluralRepo(r.DiscoveredCount))
	case DiscoveryStatusMissingRoot:
		return fmt.Sprintf("Scanned %s, but the project directory does not exist. Choose folder or launch with darkmatter --repo \"/path/to/project\" (read-only; nothing is initialized or uploaded).", scanned)
	case DiscoveryStatusUnreadableRoot:
		if len(r.Issues) > 0 && strings.TrimSpace(r.Issues[0].Message) != "" {
			return fmt.Sprintf("Scanned %s: %s Choose folder or launch with darkmatter --repo \"/path/to/project\" (read-only; nothing is initialized or uploaded).", scanned, ensurePeriod(r.Issues[0].Message))
		}
		return fmt.Sprintf("Scanned %s, but the project directory could not be read. Choose folder or launch with darkmatter --repo \"/path/to/project\" (read-only; nothing is initialized or uploaded).", scanned)
	case DiscoveryStatusPartialError:
		if r.DiscoveredCount == 0 {
			return fmt.Sprintf("Scanned %s: 0 readable repositories discovered and %d unreadable or broken %s skipped. Choose folder or launch with darkmatter --repo \"/path/to/project\" (read-only; nothing is initialized or uploaded).", scanned, r.IssueCount, pluralEntry(r.IssueCount))
		}
		return fmt.Sprintf("Scanned %s: discovered %d readable %s while skipping %d unreadable or broken %s. Readable projects remain available; choose folder or pass darkmatter --repo \"/path/to/project\" for a specific checkout (read-only).", scanned, r.DiscoveredCount, pluralRepo(r.DiscoveredCount), r.IssueCount, pluralEntry(r.IssueCount))
	default:
		return fmt.Sprintf("Scanned %s and found 0 repositories with .decapod/data/decapod.db. Choose folder or launch with darkmatter --repo \"/path/to/project\" (read-only; nothing is initialized or uploaded).", scanned)
	}
}

func pluralRepo(n int) string {
	if n == 1 {
		return "repository"
	}
	return "repositories"
}

func pluralEntry(n int) string {
	if n == 1 {
		return "entry"
	}
	return "entries"
}

func ensurePeriod(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return ""
	}
	if strings.HasSuffix(trimmed, ".") || strings.HasSuffix(trimmed, "!") || strings.HasSuffix(trimmed, "?") {
		return trimmed
	}
	return trimmed + "."
}
