package snapshot

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/localgit"
)

const (
	WorkspaceExplorerSchema = "darkmatter.workspace_explorer.v1"

	AuthorityRawObservedSource          = "raw_observed_source"
	AuthorityAgentClaim                 = "agent_claim"
	AuthorityPresentationInterpretation = "presentation_interpretation"
)

type WorkspaceExplorer struct {
	SchemaVersion   string                     `json:"schema_version"`
	ReadOnly        bool                       `json:"read_only"`
	Repository      string                     `json:"repository"`
	CheckoutID      string                     `json:"checkout_id,omitempty"`
	Observation     WorkspaceObservationWindow `json:"observation"`
	AuthorityModel  map[string]string          `json:"authority_model"`
	RawSource       ExplorerRawSource          `json:"raw_source"`
	Interpretations ExplorerInterpretations    `json:"interpretations"`
}

type WorkspaceObservationWindow struct {
	ObservedStartedAt      string   `json:"observed_started_at"`
	ObservedCompletedAt    string   `json:"observed_completed_at"`
	HeadBefore             string   `json:"head_before"`
	HeadAfter              string   `json:"head_after"`
	HeadChangedDuringRead  bool     `json:"head_changed_during_read"`
	FilesChangedDuringRead []string `json:"files_changed_during_read"`
	NonAtomicWarning       bool     `json:"non_atomic_warning"`
	NonAtomicDisclosure    string   `json:"non_atomic_disclosure,omitempty"`
	Bounded                bool     `json:"bounded"`
	MaxLiveChanges         int      `json:"max_live_changes"`
	MaxPreviewBytes        int      `json:"max_preview_bytes"`
	MaxPatchBytes          int      `json:"max_patch_bytes"`
}

type ExplorerRawSource struct {
	Authority               string                    `json:"authority"`
	Baseline                localgit.ObservedBaseline `json:"baseline"`
	Worktrees               []localgit.ObservedWorktree `json:"worktrees"`
	SelectedWorktree        localgit.ObservedWorktree `json:"selected_worktree"`
	LiveChanges             []ExplorerLiveFile        `json:"live_changes"`
	LiveChangesTotal        int                       `json:"live_changes_total"`
	LiveChangesTruncated    bool                      `json:"live_changes_truncated,omitempty"`
	LiveStateCounts         map[string]int            `json:"live_state_counts"`
	CommittedDelta          []ExplorerCommittedDelta  `json:"committed_delta"`
	CommittedDeltaTotal     int                       `json:"committed_delta_total"`
	CommittedDeltaTruncated bool                      `json:"committed_delta_truncated,omitempty"`
	Specs                   []ExplorerSpecFile        `json:"specs"`
	GovernanceFile          ExplorerGovernanceFile    `json:"governance_file"`
	SymbolReferences        []ExplorerSymbolRef       `json:"symbol_references"`
	FileAudit               *ExplorerFileAudit        `json:"file_audit,omitempty"`
}

type ExplorerSourceAnchor struct {
	Path          string `json:"path"`
	WorktreeID    string `json:"worktree_id"`
	HeadSHA       string `json:"head_sha"`
	ContentSHA256 string `json:"content_sha256,omitempty"`
	MTime         string `json:"mtime,omitempty"`
	AnchorStatus  string `json:"anchor_status"`
}

type ExplorerLiveFile struct {
	Authority         string               `json:"authority"`
	Path              string               `json:"path"`
	ChangeState       string               `json:"change_state"`
	StatusXY          string               `json:"status_xy"`
	Staged            bool                 `json:"staged"`
	Unstaged          bool                 `json:"unstaged"`
	SHA256            string               `json:"sha256,omitempty"`
	SizeBytes         int64                `json:"size_bytes"`
	MTime             string               `json:"mtime,omitempty"`
	BaselineBlobSHA   string               `json:"baseline_blob_sha,omitempty"`
	IndexBlobSHA      string               `json:"index_blob_sha,omitempty"`
	DigestTruncated   bool                 `json:"digest_truncated,omitempty"`
	SensitiveRedacted bool                 `json:"sensitive_redacted,omitempty"`
	SourceAnchor      ExplorerSourceAnchor `json:"source_anchor"`
}

type ExplorerCommittedDelta struct {
	Authority       string `json:"authority"`
	Path            string `json:"path"`
	OldPath         string `json:"old_path,omitempty"`
	ChangeKind      string `json:"change_kind"`
	BaselineBlobSHA string `json:"baseline_blob_sha,omitempty"`
	HeadBlobSHA     string `json:"head_blob_sha,omitempty"`
}

type ExplorerSpecFile struct {
	Authority    string               `json:"authority"`
	Path         string               `json:"path"`
	Name         string               `json:"name"`
	SHA256       string               `json:"sha256,omitempty"`
	SizeBytes    int64                `json:"size_bytes"`
	MTime        string               `json:"mtime,omitempty"`
	ChangeState  string               `json:"change_state,omitempty"`
	Headings     []string             `json:"headings"`
	SourceAnchor ExplorerSourceAnchor `json:"source_anchor"`
}

type ExplorerGovernanceFile struct {
	Authority    string               `json:"authority"`
	Path         string               `json:"path"`
	Present      bool                 `json:"present"`
	SHA256       string               `json:"sha256,omitempty"`
	SizeBytes    int64                `json:"size_bytes"`
	MTime        string               `json:"mtime,omitempty"`
	ChangeState  string               `json:"change_state,omitempty"`
	Truncated    bool                 `json:"truncated,omitempty"`
	SourceAnchor ExplorerSourceAnchor `json:"source_anchor"`
}

type ExplorerSymbolRef struct {
	Authority    string `json:"authority"`
	Path         string `json:"path"`
	Symbol       string `json:"symbol"`
	Kind         string `json:"kind"`
	Line         int    `json:"line"`
	Location     string `json:"location"`
	AnchorSHA256 string `json:"anchor_sha256,omitempty"`
	AnchorStatus string `json:"anchor_status"`
}

type ExplorerFileAudit struct {
	Authority         string               `json:"authority"`
	Path              string               `json:"path"`
	ChangeState       string               `json:"change_state"`
	BaselinePresent   bool                 `json:"baseline_present"`
	BaselineSHA256    string               `json:"baseline_sha256,omitempty"`
	BaselineSizeBytes int64                `json:"baseline_size_bytes"`
	BaselineExcerpt   string               `json:"baseline_excerpt,omitempty"`
	BaselineTruncated bool                 `json:"baseline_truncated,omitempty"`
	BaselineBinary    bool                 `json:"baseline_binary,omitempty"`
	LivePresent       bool                 `json:"live_present"`
	LiveSHA256        string               `json:"live_sha256,omitempty"`
	LiveSizeBytes     int64                `json:"live_size_bytes"`
	LiveMTime         string               `json:"live_mtime,omitempty"`
	LiveExcerpt       string               `json:"live_excerpt,omitempty"`
	LiveTruncated     bool                 `json:"live_truncated,omitempty"`
	LiveBinary        bool                 `json:"live_binary,omitempty"`
	PatchIncluded     bool                 `json:"patch_included"`
	PatchExcerpt      string               `json:"patch_excerpt,omitempty"`
	PatchTruncated    bool                 `json:"patch_truncated,omitempty"`
	SourceAnchor      ExplorerSourceAnchor `json:"source_anchor"`
}

type ExplorerInterpretations struct {
	PrimaryNavigationNote string                     `json:"primary_navigation_note"`
	SemanticOutcomes      []ExplorerSemanticOutcome  `json:"semantic_outcomes"`
	GovernanceClaims      []ExplorerGovernanceClaim  `json:"governance_claims"`
	ProofReceipts         []ExplorerProofReceipt     `json:"proof_receipts"`
	WorkspaceBindings     []ExplorerWorkspaceBinding `json:"workspace_bindings"`
}

type ExplorerSemanticOutcome struct {
	Authority    string   `json:"authority"`
	CapsuleID    string   `json:"capsule_id"`
	Title        string   `json:"title"`
	State        string   `json:"state"`
	IntentAnchor string   `json:"intent_anchor,omitempty"`
	TaskIDs      []string `json:"task_ids"`
	WorkspaceIDs []string `json:"workspace_ids"`
	ProofIDs     []string `json:"proof_ids"`
	Components   []string `json:"components"`
}

type ExplorerGovernanceClaim struct {
	Authority      string `json:"authority"`
	ID             string `json:"id"`
	Category       string `json:"category"`
	Status         string `json:"status"`
	Summary        string `json:"summary"`
	SourceLocation string `json:"source_location"`
}

type ExplorerProofReceipt struct {
	Authority      string `json:"authority"`
	ID             string `json:"id"`
	Kind           string `json:"kind"`
	Status         string `json:"status"`
	Applicability  string `json:"applicability,omitempty"`
	CandidateSHA   string `json:"candidate_sha,omitempty"`
	TreeSHA        string `json:"tree_sha,omitempty"`
	ReceiptID      string `json:"receipt_id,omitempty"`
	TargetRef      string `json:"target_ref,omitempty"`
	Summary        string `json:"summary,omitempty"`
	RecordedAt     string `json:"recorded_at,omitempty"`
	SourceLocation string `json:"source_location"`
}

type ExplorerWorkspaceBinding struct {
	Authority      string `json:"authority"`
	WorkspaceID    string `json:"workspace_id"`
	Branch         string `json:"branch,omitempty"`
	Owner          string `json:"owner,omitempty"`
	TaskID         string `json:"task_id,omitempty"`
	Status         string `json:"status"`
	CustodyState   string `json:"custody_state,omitempty"`
	LeaseExpiresAt string `json:"lease_expires_at,omitempty"`
}

func BuildWorkspaceExplorer(ctx context.Context, opts localgit.ObserveWorkspaceOptions, snap *Snapshot) (WorkspaceExplorer, error) {
	obs, err := localgit.ObserveWorkspace(ctx, opts)
	if err != nil {
		return WorkspaceExplorer{}, err
	}
	return ComposeWorkspaceExplorer(obs, snap), nil
}

func ComposeWorkspaceExplorer(obs localgit.WorkspaceObservation, snap *Snapshot) WorkspaceExplorer {
	repoName := obs.SelectedWorktree.DisplayName
	checkoutID := ""
	if snap != nil {
		if snap.Source.Repository != "" {
			repoName = snap.Source.Repository
		}
		checkoutID = snap.Source.CheckoutID
	}

	wtID := obs.SelectedWorktree.ID
	headSHA := obs.SelectedWorktree.HeadSHA
	if headSHA == "" {
		headSHA = obs.HeadBefore
	}

	stateCounts := map[string]int{
		"staged":                   0,
		"unstaged":                 0,
		"untracked":                0,
		"both_staged_and_unstaged": 0,
		"deleted":                  0,
	}
	liveChanges := make([]ExplorerLiveFile, 0, len(obs.LiveChanges))
	for _, lf := range obs.LiveChanges {
		if _, ok := stateCounts[lf.ChangeState]; ok {
			stateCounts[lf.ChangeState]++
		}
		liveChanges = append(liveChanges, ExplorerLiveFile{
			Authority:         AuthorityRawObservedSource,
			Path:              lf.Path,
			ChangeState:       lf.ChangeState,
			StatusXY:          lf.StatusXY,
			Staged:            lf.Staged,
			Unstaged:          lf.Unstaged,
			SHA256:            lf.SHA256,
			SizeBytes:         lf.SizeBytes,
			MTime:             lf.MTime,
			BaselineBlobSHA:   lf.BaselineBlobSHA,
			IndexBlobSHA:      lf.IndexBlobSHA,
			DigestTruncated:   lf.DigestTruncated,
			SensitiveRedacted: lf.SensitiveRedacted,
			SourceAnchor: ExplorerSourceAnchor{
				Path:          lf.Path,
				WorktreeID:    wtID,
				HeadSHA:       headSHA,
				ContentSHA256: lf.SHA256,
				MTime:         lf.MTime,
				AnchorStatus:  lf.AnchorStatus,
			},
		})
	}

	committed := make([]ExplorerCommittedDelta, 0, len(obs.CommittedDelta))
	for _, cd := range obs.CommittedDelta {
		committed = append(committed, ExplorerCommittedDelta{
			Authority:       AuthorityRawObservedSource,
			Path:            cd.Path,
			OldPath:         cd.OldPath,
			ChangeKind:      cd.ChangeKind,
			BaselineBlobSHA: cd.BaselineBlobSHA,
			HeadBlobSHA:     cd.HeadBlobSHA,
		})
	}

	specs := make([]ExplorerSpecFile, 0, len(obs.Specs))
	for _, sp := range obs.Specs {
		headings := sp.Headings
		if headings == nil {
			headings = []string{}
		}
		specs = append(specs, ExplorerSpecFile{
			Authority:   AuthorityRawObservedSource,
			Path:        sp.Path,
			Name:        sp.Name,
			SHA256:      sp.SHA256,
			SizeBytes:   sp.SizeBytes,
			MTime:       sp.MTime,
			ChangeState: sp.ChangeState,
			Headings:    headings,
			SourceAnchor: ExplorerSourceAnchor{
				Path:          sp.Path,
				WorktreeID:    wtID,
				HeadSHA:       headSHA,
				ContentSHA256: sp.SHA256,
				MTime:         sp.MTime,
				AnchorStatus:  sp.AnchorStatus,
			},
		})
	}

	govFile := ExplorerGovernanceFile{
		Authority:   AuthorityRawObservedSource,
		Path:        obs.GovernanceFile.Path,
		Present:     obs.GovernanceFile.Present,
		SHA256:      obs.GovernanceFile.SHA256,
		SizeBytes:   obs.GovernanceFile.SizeBytes,
		MTime:       obs.GovernanceFile.MTime,
		ChangeState: obs.GovernanceFile.ChangeState,
		Truncated:   obs.GovernanceFile.Truncated,
		SourceAnchor: ExplorerSourceAnchor{
			Path:          obs.GovernanceFile.Path,
			WorktreeID:    wtID,
			HeadSHA:       headSHA,
			ContentSHA256: obs.GovernanceFile.SHA256,
			MTime:         obs.GovernanceFile.MTime,
			AnchorStatus:  obs.GovernanceFile.AnchorStatus,
		},
	}

	symbols := make([]ExplorerSymbolRef, 0, len(obs.SymbolReferences))
	for _, sym := range obs.SymbolReferences {
		symbols = append(symbols, ExplorerSymbolRef{
			Authority:    AuthorityRawObservedSource,
			Path:         sym.Path,
			Symbol:       sym.Symbol,
			Kind:         sym.Kind,
			Line:         sym.Line,
			Location:     sym.Location,
			AnchorSHA256: sym.AnchorSHA256,
			AnchorStatus: sym.AnchorStatus,
		})
	}

	var fileAudit *ExplorerFileAudit
	if obs.FileAudit != nil {
		fa := obs.FileAudit
		fileAudit = &ExplorerFileAudit{
			Authority:         AuthorityRawObservedSource,
			Path:              fa.Path,
			ChangeState:       fa.ChangeState,
			BaselinePresent:   fa.BaselinePresent,
			BaselineSHA256:    fa.BaselineSHA256,
			BaselineSizeBytes: fa.BaselineSizeBytes,
			BaselineExcerpt:   fa.BaselineExcerpt,
			BaselineTruncated: fa.BaselineTruncated,
			BaselineBinary:    fa.BaselineBinary,
			LivePresent:       fa.LivePresent,
			LiveSHA256:        fa.LiveSHA256,
			LiveSizeBytes:     fa.LiveSizeBytes,
			LiveMTime:         fa.LiveMTime,
			LiveExcerpt:       fa.LiveExcerpt,
			LiveTruncated:     fa.LiveTruncated,
			LiveBinary:        fa.LiveBinary,
			PatchIncluded:     fa.PatchIncluded,
			PatchExcerpt:      fa.PatchExcerpt,
			PatchTruncated:    fa.PatchTruncated,
			SourceAnchor: ExplorerSourceAnchor{
				Path:          fa.Path,
				WorktreeID:    wtID,
				HeadSHA:       headSHA,
				ContentSHA256: fa.LiveSHA256,
				MTime:         fa.LiveMTime,
				AnchorStatus:  fa.AnchorStatus,
			},
		}
	}

	filesChangedDuring := obs.FilesChangedDuring
	if filesChangedDuring == nil {
		filesChangedDuring = []string{}
	}
	worktrees := obs.Worktrees
	if worktrees == nil {
		worktrees = []localgit.ObservedWorktree{}
	}

	govClaims, govReceipts := parseGovernanceInterpretations(obs.GovernanceFile.RawBytes, obs.GovernanceFile.Path)
	outcomes, snapReceipts, bindings := projectSnapshotInterpretations(snap)
	receipts := append(snapReceipts, govReceipts...)
	if receipts == nil {
		receipts = []ExplorerProofReceipt{}
	}

	return WorkspaceExplorer{
		SchemaVersion: WorkspaceExplorerSchema,
		ReadOnly:      true,
		Repository:    repoName,
		CheckoutID:    checkoutID,
		Observation: WorkspaceObservationWindow{
			ObservedStartedAt:      obs.ObservedStartedAt,
			ObservedCompletedAt:    obs.ObservedCompletedAt,
			HeadBefore:             obs.HeadBefore,
			HeadAfter:              obs.HeadAfter,
			HeadChangedDuringRead:  obs.HeadChangedDuringRead,
			FilesChangedDuringRead: filesChangedDuring,
			NonAtomicWarning:       obs.NonAtomicWarning,
			NonAtomicDisclosure:    obs.NonAtomicDisclosure,
			Bounded:                true,
			MaxLiveChanges:         localgit.MaxExplorerLiveChanges,
			MaxPreviewBytes:        localgit.MaxExplorerPreviewBytes,
			MaxPatchBytes:          localgit.MaxExplorerPatchBytes,
		},
		AuthorityModel: map[string]string{
			AuthorityRawObservedSource:          "Direct read-only Git object store and confined worktree file observations (paths, change states, SHA-256 digests, mtimes, bytes, and static source anchors).",
			AuthorityAgentClaim:                 "Assertions, plans, checkpoints, spec reviews, and recorded receipts authored or emitted by agents/tools; verify against raw source and proof gates.",
			AuthorityPresentationInterpretation: "Derived semantic groupings (Evolution Capsules, outcome summaries, workspace linkage) organized for human navigation; never authoritative over raw source.",
		},
		RawSource: ExplorerRawSource{
			Authority:               AuthorityRawObservedSource,
			Baseline:                obs.Baseline,
			Worktrees:               worktrees,
			SelectedWorktree:        obs.SelectedWorktree,
			LiveChanges:             liveChanges,
			LiveChangesTotal:        obs.LiveChangesTotal,
			LiveChangesTruncated:    obs.LiveChangesTruncated,
			LiveStateCounts:         stateCounts,
			CommittedDelta:          committed,
			CommittedDeltaTotal:     obs.CommittedDeltaTotal,
			CommittedDeltaTruncated: obs.CommittedTruncated,
			Specs:                   specs,
			GovernanceFile:          govFile,
			SymbolReferences:        symbols,
			FileAudit:               fileAudit,
		},
		Interpretations: ExplorerInterpretations{
			PrimaryNavigationNote: "Semantic outcomes and Evolution Capsules are primary navigation. Side-by-side file audit context and patches are optional secondary audit detail.",
			SemanticOutcomes:      outcomes,
			GovernanceClaims:      govClaims,
			ProofReceipts:         receipts,
			WorkspaceBindings:     bindings,
		},
	}
}

func parseGovernanceInterpretations(raw []byte, govPath string) ([]ExplorerGovernanceClaim, []ExplorerProofReceipt) {
	claims := []ExplorerGovernanceClaim{}
	receipts := []ExplorerProofReceipt{}
	if len(raw) == 0 {
		return claims, receipts
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return claims, receipts
	}
	if govPath == "" {
		govPath = ".decapod/governance.json"
	}

	if sections, ok := doc["sections"].(map[string]any); ok {
		if plan, ok := sections["plan"].(map[string]any); ok {
			title := explorerStr(plan["title"])
			intent := explorerStr(plan["intent"])
			state := explorerStr(plan["state"])
			summary := title
			if intent != "" && intent != title {
				if summary != "" {
					summary += ": " + intent
				} else {
					summary = intent
				}
			}
			if summary != "" {
				claims = append(claims, ExplorerGovernanceClaim{
					Authority:      AuthorityAgentClaim,
					ID:             "governance:plan",
					Category:       "plan",
					Status:         firstNonBlank(state, "DRAFT"),
					Summary:        summary,
					SourceLocation: govPath + "#/sections/plan",
				})
			}
			if reviews, ok := plan["spec_reviews"].([]any); ok {
				for idx, r := range reviews {
					rm, ok := r.(map[string]any)
					if !ok {
						continue
					}
					p := explorerStr(rm["path"])
					disp := explorerStr(rm["disposition"])
					reason := explorerStr(rm["reason"])
					claims = append(claims, ExplorerGovernanceClaim{
						Authority:      AuthorityAgentClaim,
						ID:             fmt.Sprintf("governance:spec_review:%d", idx),
						Category:       "spec_review",
						Status:         firstNonBlank(disp, "recorded"),
						Summary:        strings.TrimSpace(p + " " + reason),
						SourceLocation: govPath + "#/sections/plan/spec_reviews",
					})
				}
			}
		}

		if traj, ok := sections["trajectory"].(map[string]any); ok {
			if checks, ok := traj["checks"].([]any); ok {
				for idx, ch := range checks {
					if len(claims) >= 64 {
						break
					}
					switch v := ch.(type) {
					case string:
						claims = append(claims, ExplorerGovernanceClaim{
							Authority:      AuthorityAgentClaim,
							ID:             fmt.Sprintf("governance:check:%d", idx),
							Category:       "check",
							Status:         "recorded",
							Summary:        strings.TrimSpace(v),
							SourceLocation: govPath + "#/sections/trajectory/checks",
						})
					case map[string]any:
						name := firstNonBlank(explorerStr(v["name"]), explorerStr(v["command"]), fmt.Sprintf("check-%d", idx))
						st := firstNonBlank(explorerStr(v["status"]), explorerStr(v["result"]), "recorded")
						claims = append(claims, ExplorerGovernanceClaim{
							Authority:      AuthorityAgentClaim,
							ID:             fmt.Sprintf("governance:check:%d", idx),
							Category:       "check",
							Status:         st,
							Summary:        name,
							SourceLocation: govPath + "#/sections/trajectory/checks",
						})
					}
				}
			}
			if bounds, ok := traj["active_boundaries"].([]any); ok {
				for idx, b := range bounds {
					if s := explorerStr(b); s != "" && len(claims) < 64 {
						claims = append(claims, ExplorerGovernanceClaim{
							Authority:      AuthorityAgentClaim,
							ID:             fmt.Sprintf("governance:boundary:%d", idx),
							Category:       "boundary",
							Status:         "declared",
							Summary:        s,
							SourceLocation: govPath + "#/sections/trajectory/active_boundaries",
						})
					}
				}
			}
		}

		if artifacts, ok := sections["artifacts"].(map[string]any); ok {
			if cps, ok := artifacts["checkpoints"].([]any); ok {
				for idx, cp := range cps {
					cm, ok := cp.(map[string]any)
					if !ok || len(receipts) >= 32 {
						continue
					}
					cpID := firstNonBlank(explorerStr(cm["id"]), fmt.Sprintf("checkpoint-%d", idx))
					summary := explorerStr(cm["summary"])
					recordedAt := firstNonBlank(explorerStr(cm["recorded_at"]), explorerStr(cm["ts"]))
					receipts = append(receipts, ExplorerProofReceipt{
						Authority:      AuthorityAgentClaim,
						ID:             "checkpoint:" + cpID,
						Kind:           "governance_checkpoint",
						Status:         "recorded",
						Applicability:  "checkpoint_receipt",
						CandidateSHA:   explorerStr(cm["candidate_sha"]),
						TreeSHA:        explorerStr(cm["staged_tree_sha"]),
						ReceiptID:      cpID,
						TargetRef:      explorerStr(cm["branch"]),
						Summary:        summary,
						RecordedAt:     recordedAt,
						SourceLocation: govPath + "#/sections/artifacts/checkpoints",
					})
				}
			}
		}
	}

	switch cl := doc["claims"].(type) {
	case map[string]any:
		keys := make([]string, 0, len(cl))
		for k := range cl {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if len(claims) >= 64 {
				break
			}
			cm, _ := cl[k].(map[string]any)
			claims = append(claims, ExplorerGovernanceClaim{
				Authority:      AuthorityAgentClaim,
				ID:             k,
				Category:       "claim",
				Status:         firstNonBlank(explorerStr(cm["status"]), "unverified"),
				Summary:        firstNonBlank(explorerStr(cm["statement"]), explorerStr(cm["summary"]), k),
				SourceLocation: govPath + "#/claims/" + k,
			})
		}
	case []any:
		for idx, item := range cl {
			if len(claims) >= 64 {
				break
			}
			cm, ok := item.(map[string]any)
			if !ok {
				continue
			}
			cid := firstNonBlank(explorerStr(cm["id"]), fmt.Sprintf("claim-%d", idx))
			claims = append(claims, ExplorerGovernanceClaim{
				Authority:      AuthorityAgentClaim,
				ID:             cid,
				Category:       "claim",
				Status:         firstNonBlank(explorerStr(cm["status"]), "unverified"),
				Summary:        firstNonBlank(explorerStr(cm["statement"]), explorerStr(cm["summary"]), cid),
				SourceLocation: govPath + "#/claims",
			})
		}
	}

	return claims, receipts
}

func projectSnapshotInterpretations(snap *Snapshot) ([]ExplorerSemanticOutcome, []ExplorerProofReceipt, []ExplorerWorkspaceBinding) {
	outcomes := []ExplorerSemanticOutcome{}
	receipts := []ExplorerProofReceipt{}
	bindings := []ExplorerWorkspaceBinding{}
	if snap == nil {
		return outcomes, receipts, bindings
	}

	if snap.Capsules != nil {
		for _, c := range snap.Capsules.Items {
			outcomes = append(outcomes, ExplorerSemanticOutcome{
				Authority:    AuthorityPresentationInterpretation,
				CapsuleID:    c.ID,
				Title:        c.Title,
				State:        c.State,
				IntentAnchor: c.IntentAnchor,
				TaskIDs:      nonNilStrings(c.TaskIDs),
				WorkspaceIDs: nonNilStrings(c.WorkspaceIDs),
				ProofIDs:     nonNilStrings(c.ProofIDs),
				Components:   nonNilStrings(c.Components),
			})
		}
	}

	for _, p := range snap.Proofs {
		if len(receipts) >= 64 {
			break
		}
		receipts = append(receipts, ExplorerProofReceipt{
			Authority:      AuthorityAgentClaim,
			ID:             p.ID,
			Kind:           p.Kind,
			Status:         p.Status,
			Applicability:  p.Applicability,
			CandidateSHA:   p.CandidateSHA,
			TreeSHA:        p.TreeSHA,
			ReceiptID:      p.ReceiptID,
			TargetRef:      p.TargetRef,
			Summary:        p.Summary,
			RecordedAt:     p.RecordedAt,
			SourceLocation: "sqlite:proofs:" + p.ID,
		})
	}

	for _, w := range snap.Workspaces {
		if len(bindings) >= 64 {
			break
		}
		bindings = append(bindings, ExplorerWorkspaceBinding{
			Authority:      AuthorityAgentClaim,
			WorkspaceID:    w.ID,
			Branch:         w.Branch,
			Owner:          w.Owner,
			TaskID:         w.TaskID,
			Status:         w.Status,
			CustodyState:   w.CustodyState,
			LeaseExpiresAt: w.LeaseExpiresAt,
		})
	}

	return outcomes, receipts, bindings
}

func FixtureWorkspaceExplorer(worktree, baseline, stateFilter, inspectPath string, includePatch bool) WorkspaceExplorer {
	baseRef := strings.TrimSpace(baseline)
	if baseRef == "" {
		baseRef = "origin/main"
	}
	selWT := strings.TrimSpace(worktree)
	if selWT == "" {
		selWT = "agent-explorer-wt"
	}
	baseSHA := "11111111aaaaaaaa11111111aaaaaaaa11111111"
	headSHA := "22222222bbbbbbbb22222222bbbbbbbb22222222"
	allLive := []ExplorerLiveFile{
		{
			Authority:       AuthorityRawObservedSource,
			Path:            "internal/snapshot/workspace_explorer.go",
			ChangeState:     "staged",
			StatusXY:        "M ",
			Staged:          true,
			Unstaged:        false,
			SHA256:          "a1b2c3d4e5f60718293a4b5c6d7e8f90123456789abcdef0123456789abcdef0",
			SizeBytes:       6420,
			MTime:           "2026-12-11T05:10:00Z",
			BaselineBlobSHA: "aaaa1111bbbb2222cccc3333dddd4444eeee5555",
			IndexBlobSHA:    "bbbb2222cccc3333dddd4444eeee5555ffff6666",
			SourceAnchor: ExplorerSourceAnchor{
				Path:          "internal/snapshot/workspace_explorer.go",
				WorktreeID:    selWT,
				HeadSHA:       headSHA,
				ContentSHA256: "a1b2c3d4e5f60718293a4b5c6d7e8f90123456789abcdef0123456789abcdef0",
				MTime:         "2026-12-11T05:10:00Z",
				AnchorStatus:  "valid",
			},
		},
		{
			Authority:       AuthorityRawObservedSource,
			Path:            "web/darkmatter-ui.js",
			ChangeState:     "unstaged",
			StatusXY:        " M",
			Staged:          false,
			Unstaged:        true,
			SHA256:          "0fedcba9876543210fedcba9876543210fedcba9876543210fedcba987654321",
			SizeBytes:       12840,
			MTime:           "2026-12-11T05:12:00Z",
			BaselineBlobSHA: "cccc3333dddd4444eeee5555ffff6666aaaa1111",
			SourceAnchor: ExplorerSourceAnchor{
				Path:          "web/darkmatter-ui.js",
				WorktreeID:    selWT,
				HeadSHA:       headSHA,
				ContentSHA256: "0fedcba9876543210fedcba9876543210fedcba9876543210fedcba987654321",
				MTime:         "2026-12-11T05:12:00Z",
				AnchorStatus:  "valid",
			},
		},
		{
			Authority:   AuthorityRawObservedSource,
			Path:        "internal/localgit/explorer_draft.go",
			ChangeState: "untracked",
			StatusXY:    "??",
			Staged:      false,
			Unstaged:    true,
			SHA256:      "55556666777788889999aaaabbbbccccddddeeeeffff00001111222233334444",
			SizeBytes:   1840,
			MTime:       "2026-12-11T05:14:00Z",
			SourceAnchor: ExplorerSourceAnchor{
				Path:          "internal/localgit/explorer_draft.go",
				WorktreeID:    selWT,
				HeadSHA:       headSHA,
				ContentSHA256: "55556666777788889999aaaabbbbccccddddeeeeffff00001111222233334444",
				MTime:         "2026-12-11T05:14:00Z",
				AnchorStatus:  "valid",
			},
		},
	}

	filter := strings.TrimSpace(stateFilter)
	if filter == "all" {
		filter = ""
	}
	live := make([]ExplorerLiveFile, 0, len(allLive))
	counts := map[string]int{
		"staged":                   0,
		"unstaged":                 0,
		"untracked":                0,
		"both_staged_and_unstaged": 0,
		"deleted":                  0,
	}
	for _, f := range allLive {
		if filter != "" && f.ChangeState != filter {
			continue
		}
		counts[f.ChangeState]++
		live = append(live, f)
	}

	var audit *ExplorerFileAudit
	if inspectPath != "" {
		audit = &ExplorerFileAudit{
			Authority:         AuthorityRawObservedSource,
			Path:              inspectPath,
			ChangeState:       "staged",
			BaselinePresent:   true,
			BaselineSHA256:    "111122223333444455556666777788889999aaaabbbbccccddddeeeeffff0000",
			BaselineSizeBytes: 64,
			BaselineExcerpt:   "// Baseline source excerpt for " + inspectPath + "\n",
			LivePresent:       true,
			LiveSHA256:        "a1b2c3d4e5f60718293a4b5c6d7e8f90123456789abcdef0123456789abcdef0",
			LiveSizeBytes:     96,
			LiveMTime:         "2026-12-11T05:10:00Z",
			LiveExcerpt:       "// Live workspace excerpt for " + inspectPath + "\n// Uncommitted staged change.\n",
			PatchIncluded:     includePatch,
			SourceAnchor: ExplorerSourceAnchor{
				Path:          inspectPath,
				WorktreeID:    selWT,
				HeadSHA:       headSHA,
				ContentSHA256: "a1b2c3d4e5f60718293a4b5c6d7e8f90123456789abcdef0123456789abcdef0",
				MTime:         "2026-12-11T05:10:00Z",
				AnchorStatus:  "valid",
			},
		}
		if includePatch {
			audit.PatchExcerpt = fmt.Sprintf("--- a/%s\n+++ b/%s\n@@ -1 +1,2 @@\n // Baseline source excerpt\n+// Uncommitted staged change.\n", inspectPath, inspectPath)
		}
	}

	wtList := []localgit.ObservedWorktree{
		{ID: "main", DisplayName: "fixture-demo", Branch: "main", HeadSHA: baseSHA, ShortHead: baseSHA[:12], IsMain: true, IsSelected: selWT == "main"},
		{ID: "agent-explorer-wt", DisplayName: "agent-explorer-wt", Branch: "agent/demo/todo-5-explorer", HeadSHA: headSHA, ShortHead: headSHA[:12], IsMain: false, IsSelected: selWT != "main"},
	}
	selectedWT := wtList[1]
	if selWT == "main" {
		selectedWT = wtList[0]
	}

	return WorkspaceExplorer{
		SchemaVersion: WorkspaceExplorerSchema,
		ReadOnly:      true,
		Repository:    "fixture/demo",
		CheckoutID:    "fixture-checkout",
		Observation: WorkspaceObservationWindow{
			ObservedStartedAt:      "2026-12-11T05:15:00.000000Z",
			ObservedCompletedAt:    "2026-12-11T05:15:00.014000Z",
			HeadBefore:             selectedWT.HeadSHA,
			HeadAfter:              selectedWT.HeadSHA,
			HeadChangedDuringRead:  false,
			FilesChangedDuringRead: []string{},
			NonAtomicWarning:       false,
			Bounded:                true,
			MaxLiveChanges:         localgit.MaxExplorerLiveChanges,
			MaxPreviewBytes:        localgit.MaxExplorerPreviewBytes,
			MaxPatchBytes:          localgit.MaxExplorerPatchBytes,
		},
		AuthorityModel: map[string]string{
			AuthorityRawObservedSource:          "Direct read-only Git object store and confined worktree file observations (paths, change states, SHA-256 digests, mtimes, bytes, and static source anchors).",
			AuthorityAgentClaim:                 "Assertions, plans, checkpoints, spec reviews, and recorded receipts authored or emitted by agents/tools; verify against raw source and proof gates.",
			AuthorityPresentationInterpretation: "Derived semantic groupings (Evolution Capsules, outcome summaries, workspace linkage) organized for human navigation; never authoritative over raw source.",
		},
		RawSource: ExplorerRawSource{
			Authority: AuthorityRawObservedSource,
			Baseline: localgit.ObservedBaseline{
				Ref:             baseRef,
				CommitSHA:       baseSHA,
				ShortSHA:        baseSHA[:12],
				TreeSHA:         "aaaa0001aaaa0001aaaa0001aaaa0001aaaa0001",
				CommitTimestamp: "2026-12-10T00:00:00Z",
				Subject:         "Fixture pinned baseline commit",
				IsDefault:       baseline == "",
				TreeEntryCount:  15,
			},
			Worktrees:            wtList,
			SelectedWorktree:     selectedWT,
			LiveChanges:          live,
			LiveChangesTotal:     len(live),
			LiveStateCounts:      counts,
			CommittedDelta:       []ExplorerCommittedDelta{},
			CommittedDeltaTotal:  0,
			Specs: []ExplorerSpecFile{
				{
					Authority:   AuthorityRawObservedSource,
					Path:        ".decapod/managed/specs/INTERFACES.md",
					Name:        "INTERFACES.md",
					SHA256:      "9999888877776666555544443333222211110000aaaabbbbccccddddeeeeffff",
					SizeBytes:   4200,
					MTime:       "2026-12-11T05:00:00Z",
					ChangeState: "staged",
					Headings:    []string{"Interfaces", "Workspace Explorer API"},
					SourceAnchor: ExplorerSourceAnchor{
						Path:          ".decapod/managed/specs/INTERFACES.md",
						WorktreeID:    selectedWT.ID,
						HeadSHA:       selectedWT.HeadSHA,
						ContentSHA256: "9999888877776666555544443333222211110000aaaabbbbccccddddeeeeffff",
						MTime:         "2026-12-11T05:00:00Z",
						AnchorStatus:  "valid",
					},
				},
			},
			GovernanceFile: ExplorerGovernanceFile{
				Authority:   AuthorityRawObservedSource,
				Path:        ".decapod/governance.json",
				Present:     true,
				SHA256:      "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				SizeBytes:   2048,
				MTime:       "2026-12-11T05:09:00Z",
				ChangeState: "staged",
				SourceAnchor: ExplorerSourceAnchor{
					Path:          ".decapod/governance.json",
					WorktreeID:    selectedWT.ID,
					HeadSHA:       selectedWT.HeadSHA,
					ContentSHA256: "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
					MTime:         "2026-12-11T05:09:00Z",
					AnchorStatus:  "valid",
				},
			},
			SymbolReferences: []ExplorerSymbolRef{
				{
					Authority:    AuthorityRawObservedSource,
					Path:         "internal/snapshot/workspace_explorer.go",
					Symbol:       "BuildWorkspaceExplorer",
					Kind:         "func",
					Line:         184,
					Location:     "internal/snapshot/workspace_explorer.go:184",
					AnchorSHA256: "a1b2c3d4e5f60718293a4b5c6d7e8f90123456789abcdef0123456789abcdef0",
					AnchorStatus: "valid",
				},
			},
			FileAudit: audit,
		},
		Interpretations: ExplorerInterpretations{
			PrimaryNavigationNote: "Semantic outcomes and Evolution Capsules are primary navigation. Side-by-side file audit context and patches are optional secondary audit detail.",
			SemanticOutcomes: []ExplorerSemanticOutcome{
				{
					Authority:    AuthorityPresentationInterpretation,
					CapsuleID:    "capsule:fixture-explorer",
					Title:        "Workspace-aware repository explorer",
					State:        "observed",
					IntentAnchor: "intent:fixture-issue-5",
					TaskIDs:      []string{"todo_fixture_5"},
					WorkspaceIDs: []string{"agent-explorer-wt"},
					ProofIDs:     []string{"proof:fixture-1"},
					Components:   []string{"internal/snapshot", "internal/localgit"},
				},
			},
			GovernanceClaims: []ExplorerGovernanceClaim{
				{
					Authority:      AuthorityAgentClaim,
					ID:             "governance:plan",
					Category:       "plan",
					Status:         "APPROVED",
					Summary:        "Fixture read-only workspace explorer plan",
					SourceLocation: ".decapod/governance.json#/sections/plan",
				},
			},
			ProofReceipts: []ExplorerProofReceipt{
				{
					Authority:      AuthorityAgentClaim,
					ID:             "proof:fixture-1",
					Kind:           "task_verification",
					Status:         "verified",
					Applicability:  "current_verified",
					CandidateSHA:   headSHA,
					TreeSHA:        "bbbb0002bbbb0002bbbb0002bbbb0002bbbb0002",
					ReceiptID:      "rcpt-fixture-1",
					TargetRef:      "todo_fixture_5",
					Summary:        "Fixture verification proof receipt",
					RecordedAt:     "2026-12-11T05:11:00Z",
					SourceLocation: "sqlite:proofs:proof:fixture-1",
				},
			},
			WorkspaceBindings: []ExplorerWorkspaceBinding{
				{
					Authority:    AuthorityAgentClaim,
					WorkspaceID:  "agent-explorer-wt",
					Branch:       "agent/demo/todo-5-explorer",
					Owner:        "agent-demo",
					TaskID:       "todo_fixture_5",
					Status:       "active",
					CustodyState: "matching_lease",
				},
			},
		},
	}
}

func explorerStr(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

func firstNonBlank(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}
