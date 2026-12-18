package scene

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

const (
	GovernanceTrajectorySchemaVersion = "darkmatter.governance_trajectory.v1"
	maxGovernanceMilestones           = 96
)

type GovernanceMilestone struct {
	StreamSeq            int64    `json:"stream_seq"`
	EventID              string   `json:"event_id,omitempty"`
	EventTS              string   `json:"event_ts,omitempty"`
	OrdinalIndex         int      `json:"ordinal_index"`
	Stage                string   `json:"stage"`
	EventType            string   `json:"event_type,omitempty"`
	Actor                string   `json:"actor,omitempty"`
	WorkspaceID          string   `json:"workspace_id,omitempty"`
	CandidateSHA         string   `json:"candidate_sha,omitempty"`
	ProofApplicability   string   `json:"proof_applicability,omitempty"`
	Continuity           string   `json:"continuity"`
	LinkedCodeComponents []string `json:"linked_code_components"`
	Summary              string   `json:"summary"`
	SourceCarrier        string   `json:"source_carrier,omitempty"`
}

type GovernanceCustodyBinding struct {
	BindingCanonicalID string `json:"binding_canonical_id"`
	WorkspaceID        string `json:"workspace_id,omitempty"`
	Branch             string `json:"branch,omitempty"`
	AgentID            string `json:"agent_id,omitempty"`
	Role               string `json:"role"`
	Status             string `json:"status"`
	LeaseGeneration    *int64 `json:"lease_generation,omitempty"`
	UpdatedAt          string `json:"updated_at,omitempty"`
}

type GovernanceBlockingLink struct {
	Direction      string            `json:"direction"`
	CanonicalID    string            `json:"canonical_id"`
	EntityKind     string            `json:"entity_kind"`
	Label          string            `json:"label"`
	EpistemicState string            `json:"epistemic_state"`
	EdgeKind       string            `json:"edge_kind"`
	Basis          RelationshipBasis `json:"basis"`
	Resolved       bool              `json:"resolved"`
}

type GovernanceCodeIntersection struct {
	ComponentID          string            `json:"component_id"`
	ComponentCanonicalID string            `json:"component_canonical_id,omitempty"`
	CandidateSHA         string            `json:"candidate_sha,omitempty"`
	RelationKind         string            `json:"relation_kind"`
	Basis                RelationshipBasis `json:"basis"`
	Applicability        string            `json:"applicability"`
	EvidenceRefs         []string          `json:"evidence_refs,omitempty"`
}

type GovernanceTrajectoryCoverage struct {
	TotalEventsObserved int    `json:"total_events_observed"`
	StreamName          string `json:"stream_name,omitempty"`
	Truncated           bool   `json:"truncated"`
	UnavailableReason   string `json:"unavailable_reason,omitempty"`
}

type GovernanceTrajectoryResponse struct {
	SchemaVersion      string                       `json:"schema_version"`
	ReadOnly           bool                         `json:"read_only"`
	GeneratedAt        string                       `json:"generated_at"`
	SubjectCanonicalID string                       `json:"subject_canonical_id"`
	SubjectKind        string                       `json:"subject_kind"`
	SubjectLabel       string                       `json:"subject_label"`
	RepoScope          string                       `json:"repo_scope"`
	Authority          AuthorityClass               `json:"authority"`
	EpistemicState     string                       `json:"epistemic_state"`
	Milestones         []GovernanceMilestone        `json:"milestones"`
	CustodyBindings    []GovernanceCustodyBinding   `json:"custody_bindings"`
	BlockingChain      []GovernanceBlockingLink     `json:"blocking_chain"`
	CodeIntersections  []GovernanceCodeIntersection `json:"code_intersections"`
	Coverage           GovernanceTrajectoryCoverage `json:"coverage"`
}

type GovernanceTrajectoryOptions struct {
	SubjectCanonicalID string
	Overlay            *manifold.CodebaseOverlayResponse
	Now                time.Time
}

func BuildGovernanceTrajectory(sc Scene, opts GovernanceTrajectoryOptions) (GovernanceTrajectoryResponse, bool) {
	targetID := strings.TrimSpace(opts.SubjectCanonicalID)
	if targetID == "" {
		return GovernanceTrajectoryResponse{}, false
	}

	entityByCID := make(map[string]SceneEntity, len(sc.Entities))
	sourceComponentsByID := make(map[string]SceneEntity)
	for _, e := range sc.Entities {
		entityByCID[e.CanonicalID] = e
		if e.Key.Kind == "source_component" {
			sourceComponentsByID[e.Key.ID] = e
		}
	}

	subject, ok := entityByCID[targetID]
	if !ok {

		var matched []SceneEntity
		for _, e := range sc.Entities {
			if e.Key.ID == targetID && e.Key.Kind != "source_component" {
				matched = append(matched, e)
			}
		}
		if len(matched) == 1 {
			subject = matched[0]
			targetID = subject.CanonicalID
			ok = true
		}
	}
	if !ok {
		return GovernanceTrajectoryResponse{}, false
	}

	now := opts.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}

	repoScope := subject.Key.RepoScope
	if repoScope == "" {
		repoScope = sc.Source.RepoScope
	}
	headSHA := strings.TrimSpace(sc.Source.ObservedHeadSHA)

	relatedEntityIDs := map[string]bool{
		subject.CanonicalID: true,
	}
	relatedRawIDs := map[string]bool{
		subject.Key.ID: true,
	}

	custodyBindings := collectCustodyBindings(sc, subject, entityByCID, relatedEntityIDs, relatedRawIDs)
	blockingChain := collectBlockingChain(sc, subject, entityByCID)
	codeIntersections := collectCodeIntersections(sc, subject, entityByCID, sourceComponentsByID, opts.Overlay, headSHA)

	linkedCompIDs := make([]string, 0, len(codeIntersections))
	seenComp := make(map[string]bool, len(codeIntersections))
	for _, ci := range codeIntersections {
		if ci.ComponentID != "" && !seenComp[ci.ComponentID] {
			seenComp[ci.ComponentID] = true
			linkedCompIDs = append(linkedCompIDs, ci.ComponentID)
		}
	}
	sort.Strings(linkedCompIDs)

	milestones, coverage := collectGovernanceMilestones(
		sc,
		subject,
		entityByCID,
		relatedEntityIDs,
		relatedRawIDs,
		custodyBindings,
		blockingChain,
		linkedCompIDs,
		headSHA,
	)

	return GovernanceTrajectoryResponse{
		SchemaVersion:      GovernanceTrajectorySchemaVersion,
		ReadOnly:           true,
		GeneratedAt:        now.UTC().Format(time.RFC3339),
		SubjectCanonicalID: subject.CanonicalID,
		SubjectKind:        subject.Key.Kind,
		SubjectLabel:       fallbackStr(subject.Label, subject.Key.ID),
		RepoScope:          repoScope,
		Authority:          subject.Authority,
		EpistemicState:     fallbackStr(subject.EpistemicState, string(subject.Coverage)),
		Milestones:         milestones,
		CustodyBindings:    custodyBindings,
		BlockingChain:      blockingChain,
		CodeIntersections:  codeIntersections,
		Coverage:           coverage,
	}, true
}

func collectCustodyBindings(
	sc Scene,
	subject SceneEntity,
	entityByCID map[string]SceneEntity,
	relatedEntityIDs map[string]bool,
	relatedRawIDs map[string]bool,
) []GovernanceCustodyBinding {
	out := make([]GovernanceCustodyBinding, 0)
	seen := make(map[string]bool)

	add := func(b GovernanceCustodyBinding) {
		k := fmt.Sprintf("%s|%s|%s|%s", b.BindingCanonicalID, b.Role, b.AgentID, b.WorkspaceID)
		if seen[k] {
			return
		}
		seen[k] = true
		out = append(out, b)
	}

	if subject.TaskCustody != nil {
		if pc := strings.TrimSpace(subject.TaskCustody.PrimaryCustody); pc != "" {
			status := fallbackStr(subject.TaskCustody.LeaseLifecycle, "active")
			if strings.EqualFold(subject.EpistemicState, "done") || strings.EqualFold(subject.EpistemicState, "completed") {
				if status == "" || status == "active" {
					status = "historical"
				}
			}
			add(GovernanceCustodyBinding{
				BindingCanonicalID: RecordKey{Kind: "agent", RepoScope: subject.Key.RepoScope, ID: pc}.CanonicalID(),
				AgentID:            pc,
				Role:               "primary_custody",
				Status:             status,
				LeaseGeneration:    subject.LeaseGeneration,
				UpdatedAt:          subject.UpdatedAt,
			})
			relatedRawIDs[pc] = true
		}
		for _, sec := range subject.TaskCustody.SecondaryOwners {
			if strings.TrimSpace(sec.AgentID) == "" {
				continue
			}
			add(GovernanceCustodyBinding{
				BindingCanonicalID: RecordKey{Kind: "agent", RepoScope: subject.Key.RepoScope, ID: sec.AgentID}.CanonicalID(),
				AgentID:            sec.AgentID,
				Role:               fallbackStr(sec.ClaimType, "secondary_owner"),
				Status:             "recorded",
				UpdatedAt:          sec.ClaimedAt,
			})
		}
	}

	if subject.Key.Kind == "authoring_binding" {
		wtID := subject.Key.ID
		agentID, _ := subject.Fields["agent_id"].(string)
		branch, _ := subject.Fields["branch"].(string)
		add(GovernanceCustodyBinding{
			BindingCanonicalID: subject.CanonicalID,
			WorkspaceID:        wtID,
			Branch:             branch,
			AgentID:            agentID,
			Role:               "authoring_binding",
			Status:             fallbackStr(subject.EpistemicState, "active"),
			LeaseGeneration:    subject.LeaseGeneration,
			UpdatedAt:          subject.UpdatedAt,
		})
	}

	for _, ed := range sc.Edges {
		if ed.FromCanonicalID != subject.CanonicalID && ed.ToCanonicalID != subject.CanonicalID {
			continue
		}
		otherCID := ed.FromCanonicalID
		if otherCID == subject.CanonicalID {
			otherCID = ed.ToCanonicalID
		}
		other, exists := entityByCID[otherCID]
		if !exists {
			continue
		}
		switch {
		case other.Key.Kind == "authoring_binding" || ed.EdgeKind == "binds_task_custody":
			relatedEntityIDs[other.CanonicalID] = true
			relatedRawIDs[other.Key.ID] = true
			agentID, _ := other.Fields["agent_id"].(string)
			branch, _ := other.Fields["branch"].(string)
			add(GovernanceCustodyBinding{
				BindingCanonicalID: other.CanonicalID,
				WorkspaceID:        other.Key.ID,
				Branch:             branch,
				AgentID:            agentID,
				Role:               "authoring_binding",
				Status:             fallbackStr(other.EpistemicState, "active"),
				LeaseGeneration:    other.LeaseGeneration,
				UpdatedAt:          other.UpdatedAt,
			})
		case other.Key.Kind == "agent" && (ed.EdgeKind == "primary_custody" || ed.EdgeKind == "secondary_owner" || ed.EdgeKind == "claimed_by"):
			relatedEntityIDs[other.CanonicalID] = true
			relatedRawIDs[other.Key.ID] = true
			add(GovernanceCustodyBinding{
				BindingCanonicalID: other.CanonicalID,
				AgentID:            other.Key.ID,
				Role:               ed.EdgeKind,
				Status:             fallbackStr(other.EpistemicState, "active"),
				LeaseGeneration:    subject.LeaseGeneration,
				UpdatedAt:          other.UpdatedAt,
			})
		case other.Key.Kind == "task_verification" || other.Key.Kind == "claim" || other.Key.Kind == "proof_event" || other.Key.Kind == "approval" || other.Key.Kind == "decision":
			relatedEntityIDs[other.CanonicalID] = true
			relatedRawIDs[other.Key.ID] = true
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Role != out[j].Role {
			return out[i].Role < out[j].Role
		}
		if out[i].BindingCanonicalID != out[j].BindingCanonicalID {
			return out[i].BindingCanonicalID < out[j].BindingCanonicalID
		}
		return out[i].WorkspaceID < out[j].WorkspaceID
	})
	return out
}

func collectBlockingChain(
	sc Scene,
	subject SceneEntity,
	entityByCID map[string]SceneEntity,
) []GovernanceBlockingLink {
	out := make([]GovernanceBlockingLink, 0)
	seen := make(map[string]bool)

	add := func(link GovernanceBlockingLink) {
		key := fmt.Sprintf("%s|%s|%s", link.Direction, link.CanonicalID, link.EdgeKind)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, link)
	}

	for _, ed := range sc.Edges {
		if ed.FromCanonicalID != subject.CanonicalID && ed.ToCanonicalID != subject.CanonicalID {
			continue
		}
		ek := strings.ToLower(strings.TrimSpace(ed.EdgeKind))
		switch ek {
		case "depends_on", "blocked_by", "requires_decision", "requires_approval", "obligation_depends_on":
			if ed.FromCanonicalID == subject.CanonicalID {

				other := entityByCID[ed.ToCanonicalID]
				add(GovernanceBlockingLink{
					Direction:      "upstream_blocker",
					CanonicalID:    ed.ToCanonicalID,
					EntityKind:     fallbackStr(other.Key.Kind, ed.ToKey.Kind),
					Label:          fallbackStr(other.Label, ed.ToKey.ID),
					EpistemicState: fallbackStr(other.EpistemicState, "unknown"),
					EdgeKind:       ed.EdgeKind,
					Basis:          ed.Basis,
					Resolved:       ed.Resolved,
				})
			} else {

				other := entityByCID[ed.FromCanonicalID]
				add(GovernanceBlockingLink{
					Direction:      "downstream_blocked",
					CanonicalID:    ed.FromCanonicalID,
					EntityKind:     fallbackStr(other.Key.Kind, ed.FromKey.Kind),
					Label:          fallbackStr(other.Label, ed.FromKey.ID),
					EpistemicState: fallbackStr(other.EpistemicState, "unknown"),
					EdgeKind:       ed.EdgeKind,
					Basis:          ed.Basis,
					Resolved:       ed.Resolved,
				})
			}
		case "blocks", "gates":
			if ed.FromCanonicalID == subject.CanonicalID {
				other := entityByCID[ed.ToCanonicalID]
				add(GovernanceBlockingLink{
					Direction:      "downstream_blocked",
					CanonicalID:    ed.ToCanonicalID,
					EntityKind:     fallbackStr(other.Key.Kind, ed.ToKey.Kind),
					Label:          fallbackStr(other.Label, ed.ToKey.ID),
					EpistemicState: fallbackStr(other.EpistemicState, "unknown"),
					EdgeKind:       ed.EdgeKind,
					Basis:          ed.Basis,
					Resolved:       ed.Resolved,
				})
			} else {
				other := entityByCID[ed.FromCanonicalID]
				add(GovernanceBlockingLink{
					Direction:      "upstream_blocker",
					CanonicalID:    ed.FromCanonicalID,
					EntityKind:     fallbackStr(other.Key.Kind, ed.FromKey.Kind),
					Label:          fallbackStr(other.Label, ed.FromKey.ID),
					EpistemicState: fallbackStr(other.EpistemicState, "unknown"),
					EdgeKind:       ed.EdgeKind,
					Basis:          ed.Basis,
					Resolved:       ed.Resolved,
				})
			}
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Direction != out[j].Direction {
			return out[i].Direction < out[j].Direction
		}
		return out[i].CanonicalID < out[j].CanonicalID
	})
	return out
}

func collectCodeIntersections(
	sc Scene,
	subject SceneEntity,
	entityByCID map[string]SceneEntity,
	sourceComponentsByID map[string]SceneEntity,
	overlay *manifold.CodebaseOverlayResponse,
	headSHA string,
) []GovernanceCodeIntersection {
	out := make([]GovernanceCodeIntersection, 0)
	seen := make(map[string]bool)

	add := func(ci GovernanceCodeIntersection) {
		key := fmt.Sprintf("%s|%s|%s", ci.ComponentID, ci.RelationKind, ci.CandidateSHA)
		if ci.ComponentID == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, ci)
	}

	subjectCandidateSHA := ""
	if subject.CandidateBinding != nil {
		subjectCandidateSHA = strings.TrimSpace(subject.CandidateBinding.CandidateSHA)
	}
	defaultApplicability := deriveProofApplicability(subject, headSHA)

	for _, ed := range sc.Edges {
		if ed.FromCanonicalID != subject.CanonicalID && ed.ToCanonicalID != subject.CanonicalID {
			continue
		}
		otherCID := ed.ToCanonicalID
		if otherCID == subject.CanonicalID {
			otherCID = ed.FromCanonicalID
		}
		other, exists := entityByCID[otherCID]
		if !exists || other.Key.Kind != "source_component" {
			continue
		}
		if other.Key.RepoScope != subject.Key.RepoScope {
			continue
		}

		if ed.Basis == BasisInferredRef && len(ed.EvidenceRefs) == 0 {
			continue
		}
		candSHA := subjectCandidateSHA
		if candSHA == "" {
			if rev, ok := other.Fields["selected_rev"].(string); ok {
				candSHA = strings.TrimSpace(rev)
			}
		}
		add(GovernanceCodeIntersection{
			ComponentID:          other.Key.ID,
			ComponentCanonicalID: other.CanonicalID,
			CandidateSHA:         candSHA,
			RelationKind:         fallbackStr(ed.EdgeKind, "governs_component"),
			Basis:                ed.Basis,
			Applicability:        defaultApplicability,
			EvidenceRefs:         append([]string(nil), ed.EvidenceRefs...),
		})
	}

	if overlay != nil && len(overlay.Bindings) > 0 {
		ovRev := strings.TrimSpace(overlay.RevisionSHA)
		subjID := strings.TrimSpace(subject.Key.ID)
		subjLoc := strings.ToLower(strings.TrimSpace(subject.Provenance.SourceLocation))
		for _, b := range overlay.Bindings {
			if strings.TrimSpace(b.ComponentID) == "" {
				continue
			}
			matched := false
			relation := ""
			evidence := []string{}
			for _, tid := range b.LinkedTasks {
				if strings.TrimSpace(tid) == subjID {
					matched = true
					relation = "task_governs_component"
					evidence = append(evidence, "task:"+tid)
					break
				}
			}
			if !matched && (subject.Key.Kind == "spec_doc" || subject.Key.Kind == "living_spec" || subject.Key.Kind == "governance_artifact") {
				for _, sp := range b.LinkedSpecs {
					spLow := strings.ToLower(strings.TrimSpace(sp))
					if spLow != "" && (spLow == strings.ToLower(subjID) || (subjLoc != "" && (spLow == subjLoc || strings.HasSuffix(subjLoc, "/"+spLow) || strings.HasSuffix(spLow, "/"+subjLoc)))) {
						matched = true
						relation = "spec_governs_component"
						evidence = append(evidence, sp)
						break
					}
				}
			}
			if !matched {
				continue
			}
			bRev := fallbackStr(strings.TrimSpace(b.RevisionSHA), ovRev)
			app := "unverified"
			ps := strings.ToLower(strings.TrimSpace(b.ProofStatus))
			if ps == "verified" || ps == "passed" {
				if headSHA != "" && bRev != "" && !shaMatches(bRev, headSHA) {
					app = "stale_candidate"
				} else {
					app = "current_verified"
				}
			} else if ps == "failed" || ps == "blocked" {
				app = "failed"
			} else if bRev != "" && headSHA != "" && !shaMatches(bRev, headSHA) {
				app = "historical_only"
			} else if bRev != "" {
				app = "current_bound"
			}
			compCID := ""
			if compEnt, ok := sourceComponentsByID[b.ComponentID]; ok {
				compCID = compEnt.CanonicalID
			}
			add(GovernanceCodeIntersection{
				ComponentID:          b.ComponentID,
				ComponentCanonicalID: compCID,
				CandidateSHA:         bRev,
				RelationKind:         relation,
				Basis:                BasisValidatedRef,
				Applicability:        app,
				EvidenceRefs:         evidence,
			})
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].ComponentID != out[j].ComponentID {
			return out[i].ComponentID < out[j].ComponentID
		}
		return out[i].RelationKind < out[j].RelationKind
	})
	return out
}

func collectGovernanceMilestones(
	sc Scene,
	subject SceneEntity,
	entityByCID map[string]SceneEntity,
	relatedEntityIDs map[string]bool,
	relatedRawIDs map[string]bool,
	custodyBindings []GovernanceCustodyBinding,
	blockingChain []GovernanceBlockingLink,
	linkedCompIDs []string,
	headSHA string,
) ([]GovernanceMilestone, GovernanceTrajectoryCoverage) {

	streamMeta := make(map[string]EventStreamMeta, len(sc.EventStreams))
	anyStreamTruncated := false
	anyStreamGapped := false
	for _, sm := range sc.EventStreams {
		streamMeta[sm.Stream] = sm
		if sm.Truncated {
			anyStreamTruncated = true
		}
		if sm.GappedRowIDs {
			anyStreamGapped = true
		}
	}

	matchedEvents := make([]EventRecord, 0)
	streamCounts := make(map[string]int)
	for _, ev := range sc.Events {
		if ev.RepoScope != "" && subject.Key.RepoScope != "" && ev.RepoScope != subject.Key.RepoScope {
			continue
		}
		if eventMatchesSubject(ev, subject, relatedRawIDs) {
			matchedEvents = append(matchedEvents, ev)
			if ev.Stream != "" {
				streamCounts[ev.Stream]++
			}
		}
	}

	sort.Slice(matchedEvents, func(i, j int) bool {
		if matchedEvents[i].Seq != matchedEvents[j].Seq {
			return matchedEvents[i].Seq < matchedEvents[j].Seq
		}
		if matchedEvents[i].TS != matchedEvents[j].TS {
			return matchedEvents[i].TS < matchedEvents[j].TS
		}
		return matchedEvents[i].EventID < matchedEvents[j].EventID
	})

	dominantStream := ""
	dominantCount := 0
	for st, c := range streamCounts {
		if c > dominantCount || (c == dominantCount && st < dominantStream) {
			dominantStream = st
			dominantCount = c
		}
	}
	if dominantStream == "" && len(sc.EventStreams) == 1 {
		dominantStream = sc.EventStreams[0].Stream
	}

	streamTruncated := anyStreamTruncated
	streamGapped := anyStreamGapped
	if sm, ok := streamMeta[dominantStream]; ok {
		streamTruncated = sm.Truncated
		streamGapped = sm.GappedRowIDs
	}

	milestones := make([]GovernanceMilestone, 0, len(matchedEvents)+4)
	observedStages := make(map[string]bool)

	var prevSeq int64 = -1
	var prevStream string
	for _, ev := range matchedEvents {
		stage := classifyEventStage(ev)
		observedStages[stage] = true
		continuity := "verified_sequence"
		if streamGapped || (prevSeq >= 0 && ev.Stream == prevStream && ev.Seq > prevSeq+1 && streamTruncated) {
			continuity = "missing_event_gap"
		}
		prevSeq = ev.Seq
		prevStream = ev.Stream

		wsID := firstStr(ev.Payload, "worktree_id", "workspace_id", "binding_id")
		candSHA := firstStr(ev.Payload, "candidate_sha", "commit_sha", "head_sha", "sha")
		if candSHA == "" && ev.SubjectKind == "commit" {
			candSHA = ev.SubjectID
		}
		proofApp := ""
		if stage == "proof_verified" {
			if candSHA != "" && headSHA != "" && !shaMatches(candSHA, headSHA) {
				stage = "proof_stale_or_failed"
				proofApp = "stale_candidate"
			} else if candSHA != "" {
				proofApp = "currently_applicable"
			} else {
				proofApp = "unverified"
			}
		} else if stage == "proof_stale_or_failed" {
			proofApp = "failed"
		}

		summary := buildEventSummary(ev, stage)
		milestones = append(milestones, GovernanceMilestone{
			StreamSeq:            ev.Seq,
			EventID:              ev.EventID,
			EventTS:              ev.TS,
			Stage:                stage,
			EventType:            ev.EventType,
			Actor:                ev.Actor,
			WorkspaceID:          wsID,
			CandidateSHA:         candSHA,
			ProofApplicability:   proofApp,
			Continuity:           continuity,
			LinkedCodeComponents: append([]string(nil), linkedCompIDs...),
			Summary:              summary,
			SourceCarrier:        "event_stream",
		})
	}

	missingEvents := len(matchedEvents) == 0
	stateContinuity := "verified_sequence"
	if missingEvents || streamTruncated || streamGapped {
		stateContinuity = "missing_event_gap"
	}

	if subject.CreatedAt != "" && !observedStages["task_created"] && !observedStages["intent_seeded"] {
		stage := "task_created"
		if subject.Key.Kind == "spec_doc" || subject.Key.Kind == "living_spec" || subject.Key.Kind == "obligation" {
			stage = "intent_seeded"
		} else if subject.Key.Kind == "decision" || subject.Key.Kind == "decision_session" || subject.Key.Kind == "approval" {
			stage = "decision_gate"
		}
		milestones = append(milestones, GovernanceMilestone{
			StreamSeq:            0,
			EventTS:              subject.CreatedAt,
			Stage:                stage,
			EventType:            fmt.Sprintf("%s.state_observed", subject.Key.Kind),
			Actor:                extractSubjectActor(subject),
			Continuity:           stateContinuity,
			LinkedCodeComponents: append([]string(nil), linkedCompIDs...),
			Summary:              fmt.Sprintf("Observed %s record (%s)", subject.Key.Kind, fallbackStr(subject.Label, subject.Key.ID)),
			SourceCarrier:        "sqlite_state",
		})
	}

	if len(custodyBindings) > 0 && !observedStages["claimed_custody"] {
		cb := custodyBindings[0]
		milestones = append(milestones, GovernanceMilestone{
			StreamSeq:            0,
			EventTS:              fallbackStr(cb.UpdatedAt, subject.UpdatedAt),
			Stage:                "claimed_custody",
			EventType:            "custody.binding_observed",
			Actor:                cb.AgentID,
			WorkspaceID:          cb.WorkspaceID,
			Continuity:           stateContinuity,
			LinkedCodeComponents: append([]string(nil), linkedCompIDs...),
			Summary:              fmt.Sprintf("Custody bound (%s · %s)", cb.Role, fallbackStr(cb.AgentID, cb.WorkspaceID)),
			SourceCarrier:        "sqlite_state",
		})
	}

	hasUpstreamOpenBlocker := false
	for _, blk := range blockingChain {
		if blk.Direction == "upstream_blocker" && !isTerminalDoneState(blk.EpistemicState) {
			hasUpstreamOpenBlocker = true
			break
		}
	}
	if (hasUpstreamOpenBlocker || strings.EqualFold(subject.EpistemicState, "blocked")) && !observedStages["blocked"] {
		milestones = append(milestones, GovernanceMilestone{
			StreamSeq:            0,
			EventTS:              subject.UpdatedAt,
			Stage:                "blocked",
			EventType:            "governance.blocker_observed",
			Continuity:           stateContinuity,
			LinkedCodeComponents: append([]string(nil), linkedCompIDs...),
			Summary:              fmt.Sprintf("Blocked by %d upstream governance dependency", countDirection(blockingChain, "upstream_blocker")),
			SourceCarrier:        "sqlite_state",
		})
	}

	for cid := range relatedEntityIDs {
		ent, ok := entityByCID[cid]
		if !ok {
			continue
		}
		if ent.Key.Kind == "task_verification" || ent.Key.Kind == "proof_event" {
			app := deriveProofApplicability(ent, headSHA)
			stage := "proof_stale_or_failed"
			if app == "currently_applicable" {
				stage = "proof_verified"
			}
			if observedStages[stage] {
				continue
			}
			candSHA := ""
			if ent.CandidateBinding != nil {
				candSHA = ent.CandidateBinding.CandidateSHA
			}
			milestones = append(milestones, GovernanceMilestone{
				StreamSeq:            0,
				EventTS:              fallbackStr(ent.UpdatedAt, ent.CreatedAt),
				Stage:                stage,
				EventType:            fmt.Sprintf("%s.%s", ent.Key.Kind, ent.EpistemicState),
				CandidateSHA:         candSHA,
				ProofApplicability:   app,
				Continuity:           stateContinuity,
				LinkedCodeComponents: append([]string(nil), linkedCompIDs...),
				Summary:              fmt.Sprintf("Verification %s (%s)", fallbackStr(ent.EpistemicState, "observed"), app),
				SourceCarrier:        "sqlite_state",
			})
			observedStages[stage] = true
		} else if (ent.Key.Kind == "decision" || ent.Key.Kind == "approval") && ent.CanonicalID != subject.CanonicalID && !observedStages["decision_gate"] {
			milestones = append(milestones, GovernanceMilestone{
				StreamSeq:            0,
				EventTS:              fallbackStr(ent.UpdatedAt, ent.CreatedAt),
				Stage:                "decision_gate",
				EventType:            fmt.Sprintf("%s.recorded", ent.Key.Kind),
				Continuity:           stateContinuity,
				LinkedCodeComponents: append([]string(nil), linkedCompIDs...),
				Summary:              fmt.Sprintf("%s: %s", ent.Key.Kind, fallbackStr(ent.Label, ent.Key.ID)),
				SourceCarrier:        "sqlite_state",
			})
			observedStages["decision_gate"] = true
		}
	}

	if isTerminalDoneState(subject.EpistemicState) && !observedStages["completed"] {
		candSHA := ""
		if subject.CandidateBinding != nil {
			candSHA = subject.CandidateBinding.CandidateSHA
		}
		milestones = append(milestones, GovernanceMilestone{
			StreamSeq:            0,
			EventTS:              fallbackStr(subject.UpdatedAt, subject.CreatedAt),
			Stage:                "completed",
			EventType:            "task.completed_state_observed",
			Actor:                extractSubjectActor(subject),
			CandidateSHA:         candSHA,
			ProofApplicability:   deriveProofApplicability(subject, headSHA),
			Continuity:           stateContinuity,
			LinkedCodeComponents: append([]string(nil), linkedCompIDs...),
			Summary:              fmt.Sprintf("Recorded state: %s", subject.EpistemicState),
			SourceCarrier:        "sqlite_state",
		})
	}

	if len(milestones) == 0 {
		milestones = append(milestones, GovernanceMilestone{
			StreamSeq:            0,
			EventTS:              fallbackStr(subject.UpdatedAt, subject.CreatedAt),
			Stage:                defaultStageForEntity(subject),
			EventType:            fmt.Sprintf("%s.snapshot_observed", subject.Key.Kind),
			Actor:                extractSubjectActor(subject),
			ProofApplicability:   deriveProofApplicability(subject, headSHA),
			Continuity:           "missing_event_gap",
			LinkedCodeComponents: append([]string(nil), linkedCompIDs...),
			Summary:              fmt.Sprintf("Snapshot state only (%s): no event stream rows recorded for this subject", fallbackStr(subject.EpistemicState, "observed")),
			SourceCarrier:        "sqlite_state",
		})
	}

	sort.SliceStable(milestones, func(i, j int) bool {
		a, b := milestones[i], milestones[j]
		if a.StreamSeq > 0 && b.StreamSeq > 0 && a.StreamSeq != b.StreamSeq {
			return a.StreamSeq < b.StreamSeq
		}
		if a.EventTS != "" && b.EventTS != "" && a.EventTS != b.EventTS {
			return a.EventTS < b.EventTS
		}
		return stageOrderRank(a.Stage) < stageOrderRank(b.Stage)
	})

	truncated := streamTruncated
	if len(milestones) > maxGovernanceMilestones {
		milestones = milestones[len(milestones)-maxGovernanceMilestones:]
		truncated = true
	}
	for i := range milestones {
		milestones[i].OrdinalIndex = i
		if milestones[i].LinkedCodeComponents == nil {
			milestones[i].LinkedCodeComponents = []string{}
		}
	}

	unavailableReason := ""
	switch {
	case len(sc.Events) == 0:
		unavailableReason = "No Decapod event stream rows observed in this repository snapshot; showing state-anchored milestones with explicit event-gap markers."
	case len(matchedEvents) == 0:
		unavailableReason = "No stream events matched this subject directly; showing current authoritative state milestones with explicit missing_event_gap markers."
	case truncated:
		unavailableReason = "Event stream is bounded/truncated; earlier governance milestones may lie outside the retained window."
	case streamGapped:
		unavailableReason = "Event stream rowids contain gaps; continuity between milestones is marked missing_event_gap."
	}

	coverage := GovernanceTrajectoryCoverage{
		TotalEventsObserved: len(matchedEvents),
		StreamName:          dominantStream,
		Truncated:           truncated,
		UnavailableReason:   unavailableReason,
	}
	return milestones, coverage
}

func eventMatchesSubject(ev EventRecord, subject SceneEntity, relatedRawIDs map[string]bool) bool {
	if ev.SubjectID != "" {
		if ev.SubjectID == subject.Key.ID || relatedRawIDs[ev.SubjectID] {
			return true
		}
	}
	if len(ev.Payload) > 0 {
		for _, k := range []string{"task_id", "todo_id", "worktree_id", "workspace_id", "decision_id", "approval_id", "claim_id", "obligation_id", "agent_id", "subject_id", "id"} {
			if v, ok := ev.Payload[k].(string); ok && v != "" {
				if v == subject.Key.ID || relatedRawIDs[v] {
					return true
				}
			}
		}
	}
	if subject.Key.Kind == "agent" && ev.Actor != "" && ev.Actor == subject.Key.ID {
		return true
	}
	return false
}

func classifyEventStage(ev EventRecord) string {
	et := strings.ToLower(strings.TrimSpace(ev.EventType))
	switch {
	case strings.Contains(et, "intent") || strings.Contains(et, "spec.seed") || strings.Contains(et, "obligation.create"):
		return "intent_seeded"
	case strings.Contains(et, "create") || strings.Contains(et, "add") || strings.Contains(et, "open"):
		return "task_created"
	case strings.Contains(et, "claim") || strings.Contains(et, "assign") || strings.Contains(et, "lease") || strings.Contains(et, "authoring.bind") || strings.Contains(et, "workspace.ensure"):
		return "claimed_custody"
	case strings.Contains(et, "checkpoint") || strings.Contains(et, "commit") || strings.Contains(et, "artifact"):
		return "checkpoint_recorded"
	case strings.Contains(et, "decision") || strings.Contains(et, "approval") || strings.Contains(et, "escalat") || strings.Contains(et, "gate"):
		return "decision_gate"
	case strings.Contains(et, "block") || strings.Contains(et, "conflict") || strings.Contains(et, "revoke") || strings.Contains(et, "deny"):
		return "blocked"
	case strings.Contains(et, "fail") || strings.Contains(et, "stale") || strings.Contains(et, "mismatch") || strings.Contains(et, "contradict"):
		return "proof_stale_or_failed"
	case strings.Contains(et, "verif") || strings.Contains(et, "proof") || strings.Contains(et, "validate") || strings.Contains(et, "pass"):
		return "proof_verified"
	case strings.Contains(et, "done") || strings.Contains(et, "complete") || strings.Contains(et, "close") || strings.Contains(et, "release"):
		return "completed"
	default:
		return "checkpoint_recorded"
	}
}

func buildEventSummary(ev EventRecord, stage string) string {
	if msg := firstStr(ev.Payload, "summary", "title", "reason", "notes", "message"); msg != "" {
		return msg
	}
	if ev.Actor != "" {
		return fmt.Sprintf("%s by %s (seq %d)", fallbackStr(ev.EventType, stage), ev.Actor, ev.Seq)
	}
	return fmt.Sprintf("%s (seq %d)", fallbackStr(ev.EventType, stage), ev.Seq)
}

func deriveProofApplicability(ent SceneEntity, headSHA string) string {
	st := strings.ToLower(strings.TrimSpace(ent.EpistemicState))
	for _, fl := range ent.EpistemicFlags {
		switch fl {
		case "contradictory", "revoked", "mismatched_fence":
			return "failed"
		case "candidate_sha_mismatch":
			return "stale_candidate"
		}
	}
	if st == "failed" || st == "denied" || st == "contradictory" || st == "mismatched_fence" {
		return "failed"
	}
	if st == "stale" || st == "expired" {
		return "stale_candidate"
	}
	if st == "verified" {
		if ent.CandidateBinding != nil && ent.CandidateBinding.CandidateSHA != "" && headSHA != "" {
			if !shaMatches(ent.CandidateBinding.CandidateSHA, headSHA) {
				return "stale_candidate"
			}
		}
		return "currently_applicable"
	}
	if ent.CandidateBinding != nil && ent.CandidateBinding.CandidateSHA != "" && headSHA != "" {
		if !shaMatches(ent.CandidateBinding.CandidateSHA, headSHA) {
			return "historical_only"
		}
	}
	return "unverified"
}

func shaMatches(a, b string) bool {
	sa := strings.ToLower(strings.TrimSpace(a))
	sb := strings.ToLower(strings.TrimSpace(b))
	if sa == "" || sb == "" {
		return false
	}
	return sa == sb || strings.HasPrefix(sa, sb) || strings.HasPrefix(sb, sa)
}

func extractSubjectActor(ent SceneEntity) string {
	if ent.TaskCustody != nil && ent.TaskCustody.PrimaryCustody != "" {
		return ent.TaskCustody.PrimaryCustody
	}
	if a, ok := ent.Fields["agent_id"].(string); ok && a != "" {
		return a
	}
	if a, ok := ent.Fields["actor"].(string); ok && a != "" {
		return a
	}
	return ""
}

func isTerminalDoneState(state string) bool {
	s := strings.ToLower(strings.TrimSpace(state))
	return s == "done" || s == "completed" || s == "closed" || s == "retired"
}

func defaultStageForEntity(ent SceneEntity) string {
	switch ent.Key.Kind {
	case "spec_doc", "living_spec", "obligation", "risk_zone":
		return "intent_seeded"
	case "decision", "decision_session", "approval":
		return "decision_gate"
	case "authoring_binding", "agent":
		return "claimed_custody"
	case "task_verification", "proof_event":
		if strings.EqualFold(ent.EpistemicState, "verified") {
			return "proof_verified"
		}
		return "proof_stale_or_failed"
	default:
		if strings.EqualFold(ent.EpistemicState, "blocked") {
			return "blocked"
		}
		if isTerminalDoneState(ent.EpistemicState) {
			return "completed"
		}
		return "task_created"
	}
}

func stageOrderRank(stage string) int {
	switch stage {
	case "intent_seeded":
		return 1
	case "task_created":
		return 2
	case "claimed_custody":
		return 3
	case "checkpoint_recorded":
		return 4
	case "decision_gate":
		return 5
	case "blocked":
		return 6
	case "proof_stale_or_failed":
		return 7
	case "proof_verified":
		return 8
	case "completed":
		return 9
	default:
		return 10
	}
}

func countDirection(links []GovernanceBlockingLink, dir string) int {
	n := 0
	for _, l := range links {
		if l.Direction == dir {
			n++
		}
	}
	return n
}
