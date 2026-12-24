package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	"github.com/DecapodLabs/darkmatter/internal/sqliteadapter"
)

type ViewID int

const (
	ViewOverview ViewID = iota
	ViewCapsules
	ViewAgents
	ViewBlockers
	ViewSpecs
	ViewProofs
	ViewBriefing
	viewCount
)

type ViewMeta struct {
	ID    ViewID
	Key   string
	Slug  string
	Label string
}

func Views() []ViewMeta {
	return []ViewMeta{
		{ID: ViewOverview, Key: "1", Slug: "overview", Label: "Overview"},
		{ID: ViewCapsules, Key: "2", Slug: "capsules", Label: "Capsules"},
		{ID: ViewAgents, Key: "3", Slug: "agents", Label: "Agents & Custody"},
		{ID: ViewBlockers, Key: "4", Slug: "blockers", Label: "Blockers & Attention"},
		{ID: ViewSpecs, Key: "5", Slug: "specs", Label: "Specs & Obligations"},
		{ID: ViewProofs, Key: "6", Slug: "proofs", Label: "Proofs"},
		{ID: ViewBriefing, Key: "7", Slug: "briefing", Label: "Briefing"},
	}
}

func ParseView(raw string) (ViewID, bool) {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if norm == "" {
		return ViewOverview, true
	}
	for _, v := range Views() {
		if norm == v.Key || norm == v.Slug || norm == strings.ToLower(v.Label) {
			return v.ID, true
		}
	}
	switch norm {
	case "custody", "agents-custody":
		return ViewAgents, true
	case "attention", "blockers-attention":
		return ViewBlockers, true
	case "obligations", "specs-obligations", "knowledge", "context":
		return ViewSpecs, true
	case "return-to-work", "rtw", "return_to_work":
		return ViewBriefing, true
	}
	return ViewOverview, false
}

type SnapshotSource interface {
	ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error)
}

type FixtureSource struct{}

func (FixtureSource) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	return snapshot.FixtureSnapshot(), nil
}

type SQLiteSource struct {
	Reader *sqliteadapter.Reader
}

func NewSQLiteSource(repoRoot string) SQLiteSource {
	return SQLiteSource{Reader: sqliteadapter.New(repoRoot)}
}

func (s SQLiteSource) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	if s.Reader == nil {
		return snapshot.DisconnectedSnapshot("unconnected", "No local repository reader configured."), nil
	}
	return s.Reader.ReadSnapshot(ctx)
}

type StaticSource struct {
	Snapshot snapshot.Snapshot
}

func (s StaticSource) ReadSnapshot(ctx context.Context) (snapshot.Snapshot, error) {
	return s.Snapshot, nil
}

type Row struct {
	ID          string
	Kind        string
	Status      string
	Title       string
	Meta        string
	AnchorTitle string
	AnchorLines []string
}

type Projection struct {
	Snapshot          snapshot.Snapshot
	RepositorySummary snapshot.RepositorySummary
	Dimensions        snapshot.RepositoryDimensions
	Posture           string

	SourceBadge      string
	ObservedHead     string
	UncertaintyNotes []string

	ViewRows [viewCount][]Row
}

func Project(snap snapshot.Snapshot) Projection {

	if err := snap.Validate(); err != nil {
		repo := snap.Source.Repository
		if strings.TrimSpace(repo) == "" {
			repo = "unconnected"
		}
		snap = snapshot.DisconnectedSnapshot(repo, fmt.Sprintf("Snapshot incompatible or unavailable (%v).", err))
	}
	snap.EnsureNonNilSlices()
	if snap.Capsules == nil {
		snap.BuildEvolutionCapsules()
	}

	humanAtt := 0
	for _, a := range snap.Attention {
		if a.RequiresHumanAction && a.Category != "claimed_unverified_gap" {
			humanAtt++
		}
	}

	summary := snapshot.RepositorySummary{
		ID:                     "default",
		Name:                   snap.Source.Repository,
		Label:                  snap.Source.Repository,
		Mode:                   snap.Source.Mode,
		Freshness:              snap.Source.Freshness,
		Replayed:               snap.Source.Replayed,
		ActiveAgents:           snap.Summary.ActiveAgents,
		TasksOpen:              snap.Summary.TasksOpen,
		TasksInProgress:        snap.Summary.TasksInProgress,
		TasksBlocked:           snap.Summary.TasksBlocked,
		TasksDone:              snap.Summary.TasksDone,
		TasksVerifiedDone:      snap.Summary.TasksVerifiedDone,
		TasksClaimedDone:       snap.Summary.TasksClaimedDone,
		TasksActiveLeased:      snap.Summary.TasksActiveLeased,
		TasksStaleLeased:       snap.Summary.TasksStaleLeased,
		GravityMass:            len(snap.GravityWells),
		AttentionCount:         len(snap.Attention),
		HumanAttentionCount:    humanAtt,
		EventCount:             snap.Summary.EventCount,
		EventCountIsLowerBound: snap.Summary.EventCountIsLowerBound,
		Watermark:              snap.Source.Watermark,
	}
	dims := snapshot.ClassifyRepositoryDimensions(summary)
	summary.Dimensions = &dims
	posture := snapshot.ClassifyRepositoryPosture(summary)
	summary.Posture = posture

	observedHead := strings.TrimSpace(snap.Source.HeadCommit)
	if observedHead == "" {
		observedHead = strings.TrimSpace(snap.Source.HeadSHA)
	}

	proj := Projection{
		Snapshot:          snap,
		RepositorySummary: summary,
		Dimensions:        dims,
		Posture:           posture,
		SourceBadge:       sourceBadgeFor(snap.Source),
		ObservedHead:      observedHead,
		UncertaintyNotes:  buildUncertaintyNotes(snap),
	}

	tasksByID := make(map[string]snapshot.Task, len(snap.Tasks))
	for _, t := range snap.Tasks {
		tasksByID[t.ID] = t
	}
	proofsByID := make(map[string]snapshot.Proof, len(snap.Proofs))
	for _, p := range snap.Proofs {
		proofsByID[p.ID] = p
	}
	knowledgeByID := make(map[string]snapshot.KnowledgeItem, len(snap.Knowledge))
	for _, k := range snap.Knowledge {
		knowledgeByID[k.ID] = k
	}
	workspacesByID := make(map[string]snapshot.Workspace, len(snap.Workspaces))
	for _, w := range snap.Workspaces {
		workspacesByID[w.ID] = w
	}

	proj.ViewRows[ViewOverview] = buildOverviewRows(snap, observedHead, tasksByID, proofsByID)
	proj.ViewRows[ViewCapsules] = buildCapsuleRows(snap, observedHead, tasksByID, proofsByID, knowledgeByID, workspacesByID)
	proj.ViewRows[ViewAgents] = buildAgentCustodyRows(snap, tasksByID)
	proj.ViewRows[ViewBlockers] = buildBlockerAttentionRows(snap, tasksByID, proofsByID, knowledgeByID)
	proj.ViewRows[ViewSpecs] = buildSpecObligationRows(snap, proofsByID)
	proj.ViewRows[ViewProofs] = buildProofRows(snap, observedHead)
	proj.ViewRows[ViewBriefing] = buildBriefingRows(snap)

	return proj
}

func buildBriefingRows(snap snapshot.Snapshot) []Row {
	cp := snap
	briefing := scene.BuildReturnToWorkBriefing(scene.BriefingInput{
		RepoID:   snap.Source.Repository,
		Snapshot: &cp,
	})
	rows := make([]Row, 0, 16)
	rows = append(rows, Row{
		ID:     "briefing:summary",
		Kind:   "briefing",
		Status: fmt.Sprintf("%s/%s", briefing.ExecutionState, briefing.Summary.Posture),
		Title:  fmt.Sprintf("Return-to-Work Briefing (%s)", valueOrNA(briefing.Repository)),
		Meta: fmt.Sprintf("auth=%d prereq=%d scope=%d obl=%d fail=%d stale=%d claimed=%d qual=%d pub=%d gaps=%d",
			briefing.Summary.WaitingForAuthorityCount,
			briefing.Summary.TypedExternalPrerequisiteCount,
			briefing.Summary.ChangedMaterialScopeCount,
			briefing.Summary.UnresolvedObligationsCount,
			briefing.Summary.AttemptedFailedChecksCount,
			briefing.Summary.StaleProofCount,
			briefing.Summary.AgentReportedDoneCount,
			briefing.Summary.IndependentlyQualifiedCount,
			briefing.Summary.PublishedCount,
			briefing.Summary.MissingCoverageCount,
		),
		AnchorTitle: "Return-to-Work Briefing Summary (" + briefing.SchemaVersion + ")",
		AnchorLines: []string{
			fmt.Sprintf("Schema Version:           %s", briefing.SchemaVersion),
			fmt.Sprintf("Execution State:          %s", briefing.ExecutionState),
			fmt.Sprintf("Posture:                  %s", briefing.Summary.Posture),
			fmt.Sprintf("Observed HEAD:            %s", valueOrNA(briefing.ObservedHeadSHA)),
			fmt.Sprintf("Grants Authority:         %t | Conversation Summary Used: %t", briefing.GrantsAuthority, briefing.DerivedFromConversationSummary),
			fmt.Sprintf("Waiting for Authority:    %d", briefing.Summary.WaitingForAuthorityCount),
			fmt.Sprintf("External Prerequisites:   %d", briefing.Summary.TypedExternalPrerequisiteCount),
			fmt.Sprintf("Unresolved Obligations:   %d", briefing.Summary.UnresolvedObligationsCount),
			fmt.Sprintf("Attempted/Failed Checks:  %d | Stale Proof: %d", briefing.Summary.AttemptedFailedChecksCount, briefing.Summary.StaleProofCount),
			fmt.Sprintf("Agent-Reported Done:      %d (NEVER treated as verified)", briefing.Summary.AgentReportedDoneCount),
			fmt.Sprintf("Independently Qualified:  %d | Published: %d", briefing.Summary.IndependentlyQualifiedCount, briefing.Summary.PublishedCount),
			fmt.Sprintf("Missing Coverage Gaps:    %d", briefing.Summary.MissingCoverageCount),
		},
	})

	appendItems := func(items []scene.BriefingItem) {
		for _, it := range items {
			rows = append(rows, Row{
				ID:     it.ID,
				Kind:   it.State,
				Status: strings.ToUpper(it.State),
				Title:  it.Title,
				Meta:   fmt.Sprintf("task=%s rev=%s prov=%s", valueOrNA(it.TaskID), shortToken(it.RevisionSHA, 12), valueOrNA(it.Provenance)),
				AnchorTitle: "Briefing Item · " + it.State + " · " + it.ID,
				AnchorLines: []string{
					fmt.Sprintf("State:            %s", it.State),
					fmt.Sprintf("ID / Task:        %s / %s", it.ID, valueOrNA(it.TaskID)),
					fmt.Sprintf("Revision:         %s", valueOrNA(it.RevisionSHA)),
					fmt.Sprintf("Source Ref:       %s", valueOrNA(it.SourceRef)),
					fmt.Sprintf("Provenance:       %s", valueOrNA(it.Provenance)),
					fmt.Sprintf("Actor Required:   %t", it.RequiresActorDecision),
					fmt.Sprintf("Summary:          %s", valueOrNA(it.Summary)),
				},
			})
		}
	}
	appendItems(briefing.WaitingForAuthority)
	appendItems(briefing.TypedExternalPrerequisites)
	appendItems(briefing.ChangedMaterialScope)
	appendItems(briefing.UnresolvedObligations)
	appendItems(briefing.AttemptedFailedChecks)
	appendItems(briefing.StaleProof)
	appendItems(briefing.AgentReportedDone)
	appendItems(briefing.IndependentlyQualified)
	appendItems(briefing.Published)
	appendItems(briefing.ActiveWork)

	for _, gap := range briefing.MissingCoverage {
		rows = append(rows, Row{
			ID:     gap.Code,
			Kind:   scene.BriefingStateMissingCoverage,
			Status: strings.ToUpper(gap.Severity),
			Title:  gap.Summary,
			Meta:   fmt.Sprintf("scope=%s ref=%s", valueOrNA(gap.Scope), valueOrNA(gap.SourceRef)),
			AnchorTitle: "Missing Coverage Disclosure · " + gap.Code,
			AnchorLines: []string{
				fmt.Sprintf("Gap Code:   %s", gap.Code),
				fmt.Sprintf("Scope:      %s", gap.Scope),
				fmt.Sprintf("Severity:   %s", gap.Severity),
				fmt.Sprintf("Source Ref: %s", valueOrNA(gap.SourceRef)),
				fmt.Sprintf("Summary:    %s", gap.Summary),
			},
		})
	}
	return rows
}

func sourceBadgeFor(src snapshot.Source) string {
	switch {
	case src.Mode == "fixture" || src.Freshness == "fixture":
		return "OFFLINE FIXTURE"
	case src.Mode == "disconnected" || src.Freshness == "disconnected":
		return "DISCONNECTED (NO LIVE PROJECTION)"
	case src.Replayed:
		return "REAL PROJECTION (REPLAYED)"
	default:
		return "REAL PROJECTION"
	}
}

func buildUncertaintyNotes(snap snapshot.Snapshot) []string {
	var notes []string
	src := snap.Source

	if src.Mode == "fixture" || src.Freshness == "fixture" {
		base := "Built-in offline demonstration fixture (non-production sample)."
		if src.FixtureBaseline != nil && (src.FixtureBaseline.Ref != "" || src.FixtureBaseline.Commit != "") {
			base += fmt.Sprintf(" Baseline %s @ %s.", valueOrNA(src.FixtureBaseline.Ref), shortToken(src.FixtureBaseline.Commit, 12))
		}
		notes = append(notes, base)
	}
	if src.Replayed {
		notes = append(notes, fmt.Sprintf("Historical replayed capture (current_freshness=%s, captured_freshness=%s); excluded from live verification totals.",
			valueOrNA(src.Freshness), valueOrNA(src.CapturedFreshness)))
	}
	switch src.Freshness {
	case "stale":
		if !src.Replayed {
			notes = append(notes, "Observation freshness is STALE; refresh (r) for a fresh read-only snapshot.")
		}
	case "degraded":
		notes = append(notes, "Observation freshness is DEGRADED; one or more source sections were partial or capped.")
	case "disconnected":
		if src.LocalState != "" {
			notes = append(notes, fmt.Sprintf("Source disconnected (local_state=%s).", src.LocalState))
		} else {
			notes = append(notes, "Source disconnected; no live Decapod observation is loaded.")
		}
	}
	if strings.TrimSpace(src.Notice) != "" {
		notes = append(notes, strings.TrimSpace(src.Notice))
	}
	if snap.Window != nil && snap.Window.Bounded {
		suffix := ""
		if snap.Window.TotalEventsIsLowerBound {
			suffix = "+ (lower bound)"
		}
		notes = append(notes, fmt.Sprintf("Bounded event window: observed %d of %d%s events (seq %d..%d).",
			snap.Window.ObservedEvents, snap.Window.TotalEvents, suffix, snap.Window.MinSeq, snap.Window.MaxSeq))
	}
	if cov := snap.EventCoverage; cov != nil {
		if cov.HasUnresolvedHistory() {
			notes = append(notes, fmt.Sprintf("Event coverage degraded: gaps=%d duplicate_ids=%d duplicate_pos=%d unusable=%d invalid_payloads=%d (sampled=%d).",
				cov.GapCount, cov.DuplicateIDs, cov.DuplicatePositions, cov.UnusableRows, cov.InvalidPayloads, cov.SampledRows))
		} else if cov.OlderRowsUnchecked {
			notes = append(notes, fmt.Sprintf("Event audit sampled %d tail rows; older history unchecked.", cov.SampledRows))
		}
	}
	if snap.Summary.TasksClaimedDone > 0 {
		notes = append(notes, fmt.Sprintf("%d completed task(s) are claimed-only (unverified); independent proof is required before treating delivery as verified.", snap.Summary.TasksClaimedDone))
	}
	return notes
}

func buildOverviewRows(
	snap snapshot.Snapshot,
	observedHead string,
	tasksByID map[string]snapshot.Task,
	proofsByID map[string]snapshot.Proof,
) []Row {
	rows := make([]Row, 0, len(snap.GravityWells)+len(snap.Events))
	for _, w := range snap.GravityWells {
		meta := fmt.Sprintf("phase=%s custody=%s tasks=%d proofs=%d edges=%d",
			valueOrNA(w.VerificationPhase), valueOrNA(w.CustodyState), len(w.TaskIDs), len(w.ProofIDs), w.RecordedEdgeCount)
		anchor := []string{
			fmt.Sprintf("Gravity Well ID:    %s (%s)", w.ID, valueOrNA(w.Kind)),
			fmt.Sprintf("Title:              %s", valueOrNA(w.Title)),
			fmt.Sprintf("Recorded Status:    %s", valueOrNA(w.Status)),
			fmt.Sprintf("Verification Phase: %s", valueOrNA(w.VerificationPhase)),
			fmt.Sprintf("Custody State:      %s", valueOrNA(w.CustodyState)),
			fmt.Sprintf("Observed HEAD:      %s", valueOrNA(observedHead)),
			fmt.Sprintf("Tasks (%d):          %s", len(w.TaskIDs), joinOrDash(w.TaskIDs)),
			fmt.Sprintf("Active Agents (%d):  %s", len(w.ActiveAgentIDs), joinOrDash(w.ActiveAgentIDs)),
			fmt.Sprintf("Workspaces (%d):     %s", len(w.WorkspaceIDs), joinOrDash(w.WorkspaceIDs)),
			fmt.Sprintf("Proofs (%d):         %s", len(w.ProofIDs), joinOrDash(w.ProofIDs)),
			fmt.Sprintf("Decisions (%d):      %s", len(w.DecisionIDs), joinOrDash(w.DecisionIDs)),
			fmt.Sprintf("Updated At:         %s", valueOrNA(w.UpdatedAt)),
		}
		if t, ok := tasksByID[w.ID]; ok {
			if t.IntentAnchor != "" {
				anchor = append(anchor, fmt.Sprintf("Intent Anchor:      %s", t.IntentAnchor))
			}
			if t.Description != "" {
				anchor = append(anchor, fmt.Sprintf("Description:        %s", t.Description))
			}
		}
		for _, pid := range w.ProofIDs {
			if p, ok := proofsByID[pid]; ok {
				anchor = append(anchor, fmt.Sprintf("  Proof %s: status=%s recorded=%s app=%s cand=%s",
					p.ID, valueOrNA(p.Status), valueOrNA(p.RecordedStatus), proofApplicabilityLabel(p), shortToken(p.CandidateSHA, 12)))
			}
		}
		rows = append(rows, Row{
			ID:          w.ID,
			Kind:        "well:" + w.Kind,
			Status:      fmt.Sprintf("%s/%s", valueOrNA(w.Status), valueOrNA(w.VerificationPhase)),
			Title:       w.Title,
			Meta:        meta,
			AnchorTitle: "Overview Anchor · " + w.ID,
			AnchorLines: anchor,
		})
	}
	for _, ev := range snap.Events {
		tier := ev.Tier
		if tier == "" {
			tier = "milestone"
		}
		meta := fmt.Sprintf("seq=%d stream=%s actor=%s task=%s ts=%s",
			ev.Seq, valueOrNA(ev.Stream), valueOrNA(ev.Actor), valueOrNA(ev.TaskID), valueOrNA(ev.TS))
		anchor := []string{
			fmt.Sprintf("Event ID:   %s (seq %d)", ev.EventID, ev.Seq),
			fmt.Sprintf("Stream/Kind:%s / %s (tier=%s)", valueOrNA(ev.Stream), valueOrNA(ev.Kind), tier),
			fmt.Sprintf("Actor:      %s", valueOrNA(ev.Actor)),
			fmt.Sprintf("Task ID:    %s", valueOrNA(ev.TaskID)),
			fmt.Sprintf("Timestamp:  %s", valueOrNA(ev.TS)),
			fmt.Sprintf("Summary:    %s", valueOrNA(ev.Summary)),
		}
		rows = append(rows, Row{
			ID:          ev.EventID,
			Kind:        "event:" + tier,
			Status:      ev.Kind,
			Title:       ev.Summary,
			Meta:        meta,
			AnchorTitle: "Event Anchor · " + ev.EventID,
			AnchorLines: anchor,
		})
	}
	return rows
}

func buildCapsuleRows(
	snap snapshot.Snapshot,
	observedHead string,
	tasksByID map[string]snapshot.Task,
	proofsByID map[string]snapshot.Proof,
	knowledgeByID map[string]snapshot.KnowledgeItem,
	workspacesByID map[string]snapshot.Workspace,
) []Row {
	if snap.Capsules == nil {
		return nil
	}
	obs := snap.Capsules.Observation
	rows := make([]Row, 0, len(snap.Capsules.Items)+2)
	for _, c := range snap.Capsules.Items {
		meta := fmt.Sprintf("tasks=%d(done:%d closed:%d blk:%d) ev=%d prf=%d obl=%d ws=%d",
			len(c.TaskIDs), c.CompletedTasks, c.ClosedTasks, c.BlockedTasks,
			len(c.EventIDs), len(c.ProofIDs), len(c.ObligationIDs), len(c.WorkspaceIDs))
		anchor := []string{
			fmt.Sprintf("Capsule ID:         %s", c.ID),
			fmt.Sprintf("State:              %s", valueOrNA(c.State)),
			fmt.Sprintf("Title:              %s", valueOrNA(c.Title)),
			fmt.Sprintf("Intent Anchor:      %s", valueOrNA(c.IntentAnchor)),
			fmt.Sprintf("Observation Scope:  repo=%s checkout=%s head=%s", valueOrNA(obs.Repository), valueOrNA(obs.CheckoutID), valueOrNA(obs.ObservedHead)),
			fmt.Sprintf("Watermark/Fresh:    %s | %s (observed_at=%s)", valueOrNA(obs.Watermark), valueOrNA(obs.Freshness), valueOrNA(obs.ObservedAt)),
			fmt.Sprintf("Components (%d):     %s", len(c.Components), joinOrDash(c.Components)),
		}
		if len(c.RecordedCaptions) > 0 {
			anchor = append(anchor, fmt.Sprintf("Recorded Captions:  %s", strings.Join(c.RecordedCaptions, " | ")))
		}
		anchor = append(anchor, fmt.Sprintf("Tasks (%d):", len(c.TaskIDs)))
		for _, tid := range c.TaskIDs {
			if t, ok := tasksByID[tid]; ok {
				anchor = append(anchor, fmt.Sprintf("  - %s [%s | ver=%s | lease=%s] %s",
					t.ID, t.Status, valueOrNA(t.VerificationState), valueOrNA(t.LeaseState), t.Title))
			} else {
				anchor = append(anchor, fmt.Sprintf("  - %s (not in bounded snapshot)", tid))
			}
		}
		if len(c.ObligationIDs) > 0 {
			anchor = append(anchor, fmt.Sprintf("Obligations (%d):", len(c.ObligationIDs)))
			for _, oid := range c.ObligationIDs {
				if k, ok := knowledgeByID[oid]; ok {
					anchor = append(anchor, fmt.Sprintf("  - %s [recorded=%s] %s", k.ID, valueOrNA(k.Status), k.Title))
				} else {
					anchor = append(anchor, fmt.Sprintf("  - %s", oid))
				}
			}
		}
		if len(c.ProofIDs) > 0 {
			anchor = append(anchor, fmt.Sprintf("Proofs (%d):", len(c.ProofIDs)))
			for _, pid := range c.ProofIDs {
				if p, ok := proofsByID[pid]; ok {
					anchor = append(anchor, fmt.Sprintf("  - %s [%s | recorded=%s | app=%s | cand=%s vs head=%s]",
						p.ID, valueOrNA(p.Status), valueOrNA(p.RecordedStatus), proofApplicabilityLabel(p),
						shortToken(p.CandidateSHA, 12), shortToken(observedHead, 12)))
				} else {
					anchor = append(anchor, fmt.Sprintf("  - %s", pid))
				}
			}
			anchor = append(anchor, "  Note: Comparing recorded candidate to observed HEAD does not establish current Decapod validation.")
		}
		if len(c.WorkspaceIDs) > 0 {
			anchor = append(anchor, fmt.Sprintf("Workspaces (%d):", len(c.WorkspaceIDs)))
			for _, wid := range c.WorkspaceIDs {
				if w, ok := workspacesByID[wid]; ok {
					anchor = append(anchor, fmt.Sprintf("  - %s [%s | owner=%s | branch=%s]", w.ID, valueOrNA(w.Status), valueOrNA(w.Owner), valueOrNA(w.Branch)))
				} else {
					anchor = append(anchor, fmt.Sprintf("  - %s", wid))
				}
			}
		}
		rows = append(rows, Row{
			ID:          c.ID,
			Kind:        "capsule",
			Status:      c.State,
			Title:       c.Title,
			Meta:        meta,
			AnchorTitle: "Capsule Evidence Anchor · " + c.ID,
			AnchorLines: anchor,
		})
	}
	if len(snap.Capsules.UnclassifiedEvents) > 0 {
		rows = append(rows, Row{
			ID:          "unclassified:events",
			Kind:        "unclassified",
			Status:      "unbound",
			Title:       fmt.Sprintf("%d unclassified event(s) outside typed capsule references", len(snap.Capsules.UnclassifiedEvents)),
			Meta:        joinOrDash(snap.Capsules.UnclassifiedEvents),
			AnchorTitle: "Unclassified Events (Independent Review)",
			AnchorLines: []string{
				fmt.Sprintf("Count: %d", len(snap.Capsules.UnclassifiedEvents)),
				fmt.Sprintf("IDs:   %s", joinOrDash(snap.Capsules.UnclassifiedEvents)),
				"Unbound events remain visible here rather than being coerced into an unrelated capsule.",
			},
		})
	}
	if len(snap.Capsules.UnclassifiedProofs) > 0 {
		rows = append(rows, Row{
			ID:          "unclassified:proofs",
			Kind:        "unclassified",
			Status:      "unbound",
			Title:       fmt.Sprintf("%d unclassified proof/approval record(s) outside typed capsule references", len(snap.Capsules.UnclassifiedProofs)),
			Meta:        joinOrDash(snap.Capsules.UnclassifiedProofs),
			AnchorTitle: "Unclassified Proofs & Approvals (Independent Review)",
			AnchorLines: []string{
				fmt.Sprintf("Count: %d", len(snap.Capsules.UnclassifiedProofs)),
				fmt.Sprintf("IDs:   %s", joinOrDash(snap.Capsules.UnclassifiedProofs)),
				"Approvals and unbound proof records remain separately reviewable in the Proofs view (key 6).",
			},
		})
	}
	return rows
}

func buildAgentCustodyRows(snap snapshot.Snapshot, tasksByID map[string]snapshot.Task) []Row {
	rows := make([]Row, 0, len(snap.Agents)+len(snap.Workspaces))
	for _, a := range snap.Agents {
		title := a.CurrentTaskTitle
		if title == "" {
			if a.CurrentTaskID != "" {
				title = a.CurrentTaskID
			} else {
				title = "(no active task objective)"
			}
		}
		meta := fmt.Sprintf("trust=%s task=%s branch=%s",
			valueOrNA(a.TrustLevel), valueOrNA(a.CurrentTaskID), valueOrNA(a.WorkspaceBranch))
		anchor := []string{
			fmt.Sprintf("Agent ID:        %s", a.AgentID),
			fmt.Sprintf("Status:          %s", valueOrNA(a.Status)),
			fmt.Sprintf("Trust Level:     %s", valueOrNA(a.TrustLevel)),
			fmt.Sprintf("Current Task ID: %s", valueOrNA(a.CurrentTaskID)),
			fmt.Sprintf("Objective:       %s", valueOrNA(a.CurrentTaskTitle)),
			fmt.Sprintf("Workspace Branch:%s", valueOrNA(a.WorkspaceBranch)),
			fmt.Sprintf("Last Seen At:    %s", valueOrNA(a.LastSeenAt)),
			fmt.Sprintf("Lease Expires:   %s", valueOrNA(a.LeaseExpiresAt)),
		}
		if t, ok := tasksByID[a.CurrentTaskID]; ok {
			anchor = append(anchor,
				fmt.Sprintf("Task Status:     %s | lease_state=%s (gen=%d) | ver=%s",
					t.Status, valueOrNA(t.LeaseState), t.LeaseGeneration, valueOrNA(t.VerificationState)),
				fmt.Sprintf("Intent Anchor:   %s", valueOrNA(t.IntentAnchor)),
			)
		}
		anchor = append(anchor, "Custody Note: Read-only observation only; Decapod alone admits authoring leases.")
		rows = append(rows, Row{
			ID:          a.AgentID,
			Kind:        "agent",
			Status:      a.Status,
			Title:       fmt.Sprintf("%s -> %s", a.AgentID, title),
			Meta:        meta,
			AnchorTitle: "Agent Objective & Custody · " + a.AgentID,
			AnchorLines: anchor,
		})
	}
	for _, w := range snap.Workspaces {
		kind := w.RecordKind
		if kind == "" {
			kind = "workspace"
		}
		custody := w.CustodyState
		if custody == "" {
			custody = w.Status
		}
		meta := fmt.Sprintf("owner=%s task=%s custody=%s gen=%d/%d branch=%s",
			valueOrNA(w.Owner), valueOrNA(w.TaskID), valueOrNA(custody),
			w.LeaseGeneration, w.TaskLeaseGeneration, valueOrNA(w.Branch))
		anchor := []string{
			fmt.Sprintf("Workspace ID:         %s (record_kind=%s)", w.ID, kind),
			fmt.Sprintf("Status / Custody:     %s / %s", valueOrNA(w.Status), valueOrNA(w.CustodyState)),
			fmt.Sprintf("Owner:                %s", valueOrNA(w.Owner)),
			fmt.Sprintf("Task ID:              %s", valueOrNA(w.TaskID)),
			fmt.Sprintf("Branch:               %s", valueOrNA(w.Branch)),
			fmt.Sprintf("Lease Generation:     binding=%d task=%d (assignee=%s lifecycle=%s)",
				w.LeaseGeneration, w.TaskLeaseGeneration, valueOrNA(w.TaskLeaseAssignee), valueOrNA(w.TaskLeaseLifecycle)),
			fmt.Sprintf("Lease Expires / Upd:  %s | %s", valueOrNA(w.LeaseExpiresAt), valueOrNA(w.UpdatedAt)),
		}
		if w.WorktreeID != "" || w.ReleaseEventID != "" {
			anchor = append(anchor, fmt.Sprintf("Release Receipt:      worktree=%s event=%s actor=%s",
				valueOrNA(w.WorktreeID), valueOrNA(w.ReleaseEventID), valueOrNA(w.ReleaseActor)))
		}
		if w.SessionTitle != "" || w.SessionStatus != "" {
			anchor = append(anchor, fmt.Sprintf("Session:              %s (%s)", valueOrNA(w.SessionTitle), valueOrNA(w.SessionStatus)))
		}
		anchor = append(anchor, "Custody Note: Read-only binding observation; Decapod alone governs lease admission.")
		rows = append(rows, Row{
			ID:          w.ID,
			Kind:        "custody:" + kind,
			Status:      w.Status,
			Title:       fmt.Sprintf("%s (%s)", w.ID, valueOrNA(w.Branch)),
			Meta:        meta,
			AnchorTitle: "Workspace Custody Binding · " + w.ID,
			AnchorLines: anchor,
		})
	}
	return rows
}

func buildBlockerAttentionRows(
	snap snapshot.Snapshot,
	tasksByID map[string]snapshot.Task,
	proofsByID map[string]snapshot.Proof,
	knowledgeByID map[string]snapshot.KnowledgeItem,
) []Row {
	rows := make([]Row, 0, len(snap.Attention)+snap.Summary.TasksBlocked)
	seenBlockedTasks := map[string]bool{}
	for _, a := range snap.Attention {
		if a.Category == "blocked_chain" && a.OutcomeID != "" {
			seenBlockedTasks[a.OutcomeID] = true
		}
		actionClass := "AUTONOMOUS_REPAIR"
		if a.RequiresHumanAction {
			actionClass = "HUMAN_REQUIRED"
		}
		meta := fmt.Sprintf("sev=%s class=%s outcome=%s prov=%d",
			valueOrNA(a.Severity), actionClass, valueOrNA(a.OutcomeID), len(a.ProvenanceIDs))
		anchor := []string{
			fmt.Sprintf("Attention ID:       %s", a.ID),
			fmt.Sprintf("Category/Severity:  %s / %s", valueOrNA(a.Category), valueOrNA(a.Severity)),
			fmt.Sprintf("Human Required:     %t | Autonomous Repair Eligible: %t", a.RequiresHumanAction, a.AutonomousRepairPossible),
			fmt.Sprintf("Outcome Anchor:     %s", valueOrNA(a.OutcomeID)),
			fmt.Sprintf("Recorded At:        %s", valueOrNA(a.RecordedAt)),
			fmt.Sprintf("Title:              %s", valueOrNA(a.Title)),
			fmt.Sprintf("Explanation:        %s", valueOrNA(a.Explanation)),
			fmt.Sprintf("Provenance IDs (%d): %s", len(a.ProvenanceIDs), joinOrDash(a.ProvenanceIDs)),
		}
		for _, pid := range a.ProvenanceIDs {
			if t, ok := tasksByID[pid]; ok {
				anchor = append(anchor, fmt.Sprintf("  Task %s: status=%s owner=%s lease=%s depends_on=[%s] blocks=[%s]",
					t.ID, t.Status, valueOrNA(t.Owner), valueOrNA(t.LeaseState), strings.Join(t.DependsOn, ","), strings.Join(t.Blocks, ",")))
			} else if p, ok := proofsByID[pid]; ok {
				anchor = append(anchor, fmt.Sprintf("  Proof %s: status=%s target=%s summary=%s", p.ID, p.Status, p.TargetRef, p.Summary))
			} else if k, ok := knowledgeByID[pid]; ok {
				anchor = append(anchor, fmt.Sprintf("  Knowledge %s (%s): status=%s title=%s", k.ID, k.Kind, k.Status, k.Title))
			}
		}
		anchor = append(anchor, "Read-Only Boundary: Darkmatter TUI surfaces blockers and attention items without approvals, commands, or mutations.")
		rows = append(rows, Row{
			ID:          a.ID,
			Kind:        a.Category,
			Status:      strings.ToUpper(valueOrNA(a.Severity)) + "/" + actionClass,
			Title:       a.Title,
			Meta:        meta,
			AnchorTitle: "Attention Evidence Anchor · " + a.ID,
			AnchorLines: anchor,
		})
	}

	for _, t := range snap.Tasks {
		if snapshot.NormalizeTaskStatus(t.Status) != "blocked" || seenBlockedTasks[t.ID] {
			continue
		}
		meta := fmt.Sprintf("owner=%s lease=%s depends_on=%s blocks=%s",
			valueOrNA(t.Owner), valueOrNA(t.LeaseState), joinOrDash(t.DependsOn), joinOrDash(t.Blocks))
		anchor := []string{
			fmt.Sprintf("Blocked Task ID: %s", t.ID),
			fmt.Sprintf("Title:           %s", t.Title),
			fmt.Sprintf("Owner/Assigned:  %s / %s", valueOrNA(t.Owner), valueOrNA(t.AssignedTo)),
			fmt.Sprintf("Lease State:     %s (expires=%s)", valueOrNA(t.LeaseState), valueOrNA(t.LeaseExpiresAt)),
			fmt.Sprintf("Depends On:      %s", joinOrDash(t.DependsOn)),
			fmt.Sprintf("Blocks:          %s", joinOrDash(t.Blocks)),
			fmt.Sprintf("Intent Anchor:   %s", valueOrNA(t.IntentAnchor)),
		}
		rows = append(rows, Row{
			ID:          t.ID,
			Kind:        "blocked_task",
			Status:      "HIGH/HUMAN_REQUIRED",
			Title:       t.Title,
			Meta:        meta,
			AnchorTitle: "Blocked Task Anchor · " + t.ID,
			AnchorLines: anchor,
		})
	}
	return rows
}

func buildSpecObligationRows(snap snapshot.Snapshot, proofsByID map[string]snapshot.Proof) []Row {
	relByID := map[string][]string{}
	for _, r := range snap.Relations {
		relByID[r.FromID] = append(relByID[r.FromID], fmt.Sprintf("%s -> %s (%s)", r.FromID, r.ToID, r.Kind))
		relByID[r.ToID] = append(relByID[r.ToID], fmt.Sprintf("%s -> %s (%s)", r.FromID, r.ToID, r.Kind))
	}

	rows := make([]Row, 0, len(snap.Knowledge))
	for _, k := range snap.Knowledge {
		reqProofMeta := "req_proofs=n/a"
		var reqProofLines []string
		if k.RequiredProofs != nil {
			declared := *k.RequiredProofs
			if len(declared) == 0 {
				reqProofMeta = "req_proofs=0(explicit)"
				reqProofLines = append(reqProofLines, "Declared Required Proofs: none (explicit empty declaration)")
			} else {
				unresolved := 0
				for _, pid := range declared {
					if p, ok := proofsByID[pid]; ok {
						reqProofLines = append(reqProofLines, fmt.Sprintf("  - %s [OBSERVED: status=%s recorded=%s app=%s]",
							pid, valueOrNA(p.Status), valueOrNA(p.RecordedStatus), proofApplicabilityLabel(p)))
					} else {
						unresolved++
						reqProofLines = append(reqProofLines, fmt.Sprintf("  - %s [UNRESOLVED: absent from loaded snapshot]", pid))
					}
				}
				reqProofMeta = fmt.Sprintf("req_proofs=%d(unresolved:%d)", len(declared), unresolved)
			}
		} else if k.Kind == "obligation" {
			reqProofMeta = "req_proofs=unavailable"
			reqProofLines = append(reqProofLines, "Declared Required Proofs: unavailable in source snapshot")
		}

		meta := fmt.Sprintf("recorded_status=%s prov=%s %s", valueOrNA(k.Status), valueOrNA(k.Provenance), reqProofMeta)
		anchor := []string{
			fmt.Sprintf("Record ID:       %s (%s)", k.ID, valueOrNA(k.Kind)),
			fmt.Sprintf("Recorded Status: %s (source metadata; separate from proof verdict)", valueOrNA(k.Status)),
			fmt.Sprintf("Provenance:      %s", valueOrNA(k.Provenance)),
			fmt.Sprintf("Updated At:      %s", valueOrNA(k.UpdatedAt)),
			fmt.Sprintf("Title:           %s", valueOrNA(k.Title)),
			fmt.Sprintf("Content:         %s", valueOrNA(k.Content)),
		}
		anchor = append(anchor, reqProofLines...)
		if rels := relByID[k.ID]; len(rels) > 0 {
			anchor = append(anchor, fmt.Sprintf("Recorded Relations (%d):", len(rels)))
			for _, rel := range rels {
				anchor = append(anchor, "  - "+rel)
			}
		}
		rows = append(rows, Row{
			ID:          k.ID,
			Kind:        k.Kind,
			Status:      "recorded:" + valueOrNA(k.Status),
			Title:       k.Title,
			Meta:        meta,
			AnchorTitle: "Spec / Obligation Anchor · " + k.ID,
			AnchorLines: anchor,
		})
	}
	return rows
}

func buildProofRows(snap snapshot.Snapshot, observedHead string) []Row {
	rows := make([]Row, 0, len(snap.Proofs))
	for _, p := range snap.Proofs {
		app := proofApplicabilityLabel(p)
		cand := shortToken(p.CandidateSHA, 12)
		if cand == "-" {
			cand = "unbound"
		}
		statusLabel := valueOrNA(p.Status)
		if p.RecordedStatus != "" && p.RecordedStatus != p.Status {
			statusLabel = fmt.Sprintf("%s(rec:%s)", statusLabel, p.RecordedStatus)
		}
		meta := fmt.Sprintf("kind=%s target=%s cand=%s app=%s class=%s",
			valueOrNA(p.Kind), valueOrNA(p.TargetRef), cand, app, valueOrNA(p.AssuranceClass))
		anchor := []string{
			fmt.Sprintf("Proof ID:               %s", p.ID),
			fmt.Sprintf("Kind / Assurance Class: %s / %s", valueOrNA(p.Kind), valueOrNA(p.AssuranceClass)),
			fmt.Sprintf("Status:                 %s", valueOrNA(p.Status)),
			fmt.Sprintf("Recorded Status:        %s", valueOrNA(p.RecordedStatus)),
			fmt.Sprintf("Applicability:          %s", app),
			fmt.Sprintf("Canonical Bound:        %t", p.CanonicalBound),
			fmt.Sprintf("Target Ref:             %s", valueOrNA(p.TargetRef)),
			fmt.Sprintf("Candidate SHA:          %s", valueOrNA(p.CandidateSHA)),
			fmt.Sprintf("Observed Checkout HEAD: %s", valueOrNA(observedHead)),
			fmt.Sprintf("Observation Head SHA:   %s", valueOrNA(p.ObservationHeadSHA)),
			fmt.Sprintf("Base / Tree / Receipt:  base=%s tree=%s receipt=%s",
				shortToken(p.BaseSHA, 12), shortToken(p.TreeSHA, 12), valueOrNA(p.ReceiptID)),
			fmt.Sprintf("Recorded / Observed At: %s | %s", valueOrNA(p.RecordedAt), valueOrNA(p.ObservedAt)),
			fmt.Sprintf("Summary:                %s", valueOrNA(p.Summary)),
			"Evidence Scope: Candidate comparison and approval records do not substitute for a canonical Decapod receipt.",
		}
		title := p.ID
		if strings.TrimSpace(p.Summary) != "" {
			title = fmt.Sprintf("%s: %s", p.ID, p.Summary)
		}
		rows = append(rows, Row{
			ID:          p.ID,
			Kind:        p.Kind,
			Status:      statusLabel,
			Title:       title,
			Meta:        meta,
			AnchorTitle: "Proof Provenance Anchor · " + p.ID,
			AnchorLines: anchor,
		})
	}
	return rows
}

func proofApplicabilityLabel(p snapshot.Proof) string {
	if strings.TrimSpace(p.Applicability) != "" {
		return p.Applicability
	}
	if strings.TrimSpace(p.CandidateApplicability) != "" {
		return "candidate:" + p.CandidateApplicability
	}
	if p.CandidateSHA == "" {
		return "unknown"
	}
	return "recorded_candidate"
}

func shortToken(s string, n int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "-"
	}
	if len(s) > n {
		return s[:n]
	}
	return s
}

func valueOrNA(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

func joinOrDash(items []string) string {
	if len(items) == 0 {
		return "-"
	}
	return strings.Join(items, ", ")
}
