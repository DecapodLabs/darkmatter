package server

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (
	SpatialQueryAnswerSchemaVersion = "darkmatter.spatial_query_answer.v1"
	SpatialInterpretationBoundary   = "deterministic_read_only_observation"
)

type SpatialMeasuredFact struct {
	ID             string   `json:"id"`
	Label          string   `json:"label"`
	Value          any      `json:"value"`
	Unit           string   `json:"unit"`
	FormulaOrBasis string   `json:"formula_or_basis"`
	HighlightIDs   []string `json:"highlight_ids"`
}

type SpatialCoverageUnknown struct {
	Kind   string `json:"kind"`
	Scope  string `json:"scope"`
	Detail string `json:"detail"`
}

type SpatialQueryAnswerResponse struct {
	SchemaVersion          string                   `json:"schema_version"`
	ReadOnly               bool                     `json:"read_only"`
	QuestionID             string                   `json:"question_id"`
	QuestionKey            string                   `json:"question_key"`
	QuestionLabel          string                   `json:"question_label"`
	SubjectRef             string                   `json:"subject_ref"`
	RepoScope              string                   `json:"repo_scope"`
	Rev                    string                   `json:"rev"`
	TreeSHA                string                   `json:"tree_sha"`
	Stratum                string                   `json:"stratum"`
	MeasuredFacts          []SpatialMeasuredFact    `json:"measured_facts"`
	CoverageAndUnknowns    []SpatialCoverageUnknown `json:"coverage_and_unknowns"`
	InterpretationBoundary string                   `json:"interpretation_boundary"`
	ReproducibleQueryURI   string                   `json:"reproducible_query_uri"`
	ComputeMs              float64                  `json:"compute_ms"`
}

type spatialQuestionDef struct {
	ID    string
	Key   string
	Label string
}

var spatialQuestionCatalog = []spatialQuestionDef{
	{ID: "Q1", Key: "emergence", Label: "Emergence & Architectural Birth"},
	{ID: "Q2", Key: "dependents", Label: "Direct & Transitive Dependents"},
	{ID: "Q3", Key: "governing_work", Label: "Governing Work & Active Intents"},
	{ID: "Q4", Key: "unresolved_obligations", Label: "Unresolved Obligations & Blockers"},
	{ID: "Q5", Key: "material_changes", Label: "Material Structural Changes (A/B)"},
	{ID: "Q6", Key: "proof_support", Label: "Proof Support & Verification Coverage"},
	{ID: "Q7", Key: "knowledge_boundary", Label: "Knowledge Boundary & Explicit Unknowns"},
	{ID: "Q8", Key: "acceptance_requirements", Label: "Acceptance & Verification Readiness Requirements"},
}

func resolveSpatialQuestion(raw string) (spatialQuestionDef, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	for _, def := range spatialQuestionCatalog {
		if strings.ToLower(def.ID) == s || def.Key == s {
			return def, true
		}
	}
	return spatialQuestionDef{}, false
}

func serveCodebaseMetrics(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}
	q := r.URL.Query()
	rev := strings.TrimSpace(q.Get("rev"))
	compare := strings.TrimSpace(q.Get("compare"))
	pinnedHead := strings.TrimSpace(q.Get("pinned_head"))
	if !validateOptionalCodebaseRev(rev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.")
		return
	}
	if !validateOptionalCodebaseRev(compare) {
		writeJSONError(w, http.StatusBadRequest, "invalid_compare", "Invalid compare parameter.")
		return
	}
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}
	if isFixture {
		writeJSON(w, http.StatusOK, fixtureCodebaseMetrics(rev, compare))
		return
	}
	resp, err := manifold.BuildCodebaseMetrics(r.Context(), manifold.CodebaseMetricsOptions{
		RepoRoot:      repoRoot,
		Rev:           rev,
		CompareRev:    compare,
		PinnedHeadSHA: pinnedHead,
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "codebase_metrics_error", "Unable to compute quantitative codebase metrics for the requested revision.")
		return
	}
	writeJSONForRequest(w, r, http.StatusOK, resp)
}

func fixtureCodebaseMetrics(rev, compare string) manifold.QuantitativeMetricsResponse {
	mesh := fixtureCodebaseMesh(rev, compare)
	var compareMesh *manifold.CodebaseMeshResponse
	if strings.TrimSpace(compare) != "" {
		cm := fixtureCodebaseMesh(compare, "")
		compareMesh = &cm
	}
	overlay := &manifold.CodebaseOverlayResponse{
		SchemaVersion: manifold.CodebaseOverlaySchemaVersion,
		Repository:    mesh.Repository,
		RevisionSHA:   mesh.Revision.SHA,
		IsCurrentHead: mesh.Revision.IsHead,
		Status:        "current",
		Disclosure:    "Fixture revision-bound governance overlay.",
		Bindings: []manifold.CodebaseGovernanceBinding{
			{
				ComponentID:   "src/core",
				Status:        "current",
				RevisionSHA:   mesh.Revision.SHA,
				IntentSummary: "Core architectural kernel verified under fixture proof plan.",
				ProofStatus:   "verified",
				ClaimsCount:   2,
				LinkedSpecs:   []string{".decapod/managed/specs/ARCHITECTURE.md"},
			},
			{
				ComponentID:   "src/api",
				Status:        "stale",
				RevisionSHA:   "11111111aaaaaaaa11111111aaaaaaaa11111111",
				IntentSummary: "API surface proof recorded on prior baseline revision.",
				ProofStatus:   "verified",
				ClaimsCount:   1,
			},
		},
	}
	return manifold.ComputeQuantitativeMetrics(mesh, compareMesh, overlay)
}

func serveSpatialAmnionQuery(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	t0 := time.Now()

	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(r, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	q := r.URL.Query()
	qDef, qOK := resolveSpatialQuestion(q.Get("q"))
	if !qOK {
		writeJSONError(w, http.StatusBadRequest, "invalid_question", "Parameter q must be Q1..Q8 or one of emergence, dependents, governing_work, unresolved_obligations, material_changes, proof_support, knowledge_boundary, acceptance_requirements.")
		return
	}
	stratum := strings.ToLower(strings.TrimSpace(q.Get("stratum")))
	if stratum == "" {
		stratum = "code_graph"
	}
	if stratum != "code_graph" && stratum != "full_graph" {
		writeJSONError(w, http.StatusBadRequest, "invalid_stratum", "Parameter stratum must be code_graph or full_graph.")
		return
	}

	rev := strings.TrimSpace(q.Get("rev"))
	compare := strings.TrimSpace(q.Get("compare"))
	pinnedHead := strings.TrimSpace(q.Get("pinned_head"))
	comp := strings.TrimSpace(q.Get("component"))
	repoID := strings.TrimSpace(q.Get("repo"))

	if !validateOptionalCodebaseRev(rev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.")
		return
	}
	if !validateOptionalCodebaseRev(compare) {
		writeJSONError(w, http.StatusBadRequest, "invalid_compare", "Invalid compare parameter.")
		return
	}
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}
	if comp != "" && !manifold.ValidateComponentParam(comp) {
		writeJSONError(w, http.StatusBadRequest, "invalid_component", "Invalid component parameter.")
		return
	}

	var (
		mesh    manifold.CodebaseMeshResponse
		metrics manifold.QuantitativeMetricsResponse
		overlay *manifold.CodebaseOverlayResponse
		compH   *manifold.ComponentHistoryResponse
		govSnap *snapshot.Snapshot
	)

	if isFixture {
		mesh = fixtureCodebaseMesh(rev, compare)
		metrics = fixtureCodebaseMetrics(rev, compare)
		s := snapshot.FixtureSnapshot()
		govSnap = &s
		ov := manifold.CodebaseOverlayResponse{
			SchemaVersion: manifold.CodebaseOverlaySchemaVersion,
			Repository:    mesh.Repository,
			RevisionSHA:   mesh.Revision.SHA,
			IsCurrentHead: mesh.Revision.IsHead,
			Status:        "current",
			Disclosure:    "Fixture demonstration overlay.",
			Bindings: []manifold.CodebaseGovernanceBinding{
				{ComponentID: "src/core", Status: "current", RevisionSHA: mesh.Revision.SHA, IntentSummary: "Core fixture verification", ProofStatus: "verified", ClaimsCount: 2, LinkedTasks: []string{"todo_fixture_core"}},
				{ComponentID: "src/api", Status: "stale", RevisionSHA: "11111111aaaaaaaa11111111aaaaaaaa11111111", IntentSummary: "API contract update", ProofStatus: "verified", ClaimsCount: 1, LinkedTasks: []string{"todo_fixture_api"}},
			},
		}
		overlay = &ov
		if comp != "" {
			h := fixtureCodebaseHistory()
			c0, c1 := h.Commits[0], h.Commits[len(h.Commits)-1]
			compH = &manifold.ComponentHistoryResponse{
				Repository:          h.Repository,
				ComponentID:         comp,
				AnchorSHA:           h.Anchor.AnchorSHA,
				PinnedHeadSHA:       h.PinnedHeadSHA,
				IntroducedRev:       &c0,
				LastTransformedRev:  &c1,
				TransformCount:      2,
				HistoryCompleteness: "complete",
			}
		}
	} else {
		var err error
		mesh, err = manifold.BuildCodebaseMesh(r.Context(), manifold.CodebaseMeshOptions{
			RepoRoot:      repoRoot,
			Rev:           rev,
			CompareRev:    compare,
			PinnedHeadSHA: pinnedHead,
		})
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "spatial_query_mesh_error", "Unable to read committed codebase mesh for spatial query.")
			return
		}
		var compareMesh *manifold.CodebaseMeshResponse
		if compare != "" {
			if cm, cerr := manifold.BuildCodebaseMesh(r.Context(), manifold.CodebaseMeshOptions{
				RepoRoot:      repoRoot,
				Rev:           compare,
				PinnedHeadSHA: pinnedHead,
			}); cerr == nil {
				compareMesh = &cm
			}
		}
		if ov, oerr := manifold.BuildCodebaseGovernanceOverlay(r.Context(), repoRoot, mesh.Revision.SHA, pinnedHead); oerr == nil {
			overlay = &ov
		}
		metrics = manifold.ComputeQuantitativeMetrics(mesh, compareMesh, overlay)

		if comp != "" && qDef.ID == "Q1" {
			if ch, herr := manifold.BuildComponentHistory(r.Context(), manifold.ComponentHistoryOptions{
				RepoRoot:      repoRoot,
				ComponentID:   comp,
				PinnedHeadSHA: pinnedHead,
			}); herr == nil {
				compH = &ch
			}
		}
		if mp, ok := provider.(MultiRepoProvider); ok {
			if snap, found, serr := mp.ReadRepositorySnapshot(r.Context(), repoID); found && serr == nil {
				govSnap = &snap
			}
		} else if provider != nil {
			if snap, serr := provider.ReadSnapshot(r.Context()); serr == nil {
				govSnap = &snap
			}
		}
	}

	activeStratum := metrics.CodeGraph
	if stratum == "full_graph" {
		activeStratum = metrics.FullGraph
	}

	canonicalByID := make(map[string]string, len(mesh.Components))
	for _, c := range mesh.Components {
		cid := c.CanonicalID
		if cid == "" {
			cid = c.ID
		}
		canonicalByID[c.ID] = cid
	}
	toCanonical := func(ids ...string) []string {
		seen := map[string]bool{}
		out := make([]string, 0, len(ids))
		for _, id := range ids {
			if id == "" {
				continue
			}
			c := id
			if mapped, ok := canonicalByID[id]; ok {
				c = mapped
			}
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
		sort.Strings(out)
		return out
	}

	unknowns := collectCoverageUnknowns(mesh, overlay, govSnap)
	facts := make([]SpatialMeasuredFact, 0, 8)
	subjectRef := mesh.RepoScope
	if comp != "" {
		subjectRef = mesh.RepoScope + "::" + comp
	}

	switch qDef.ID {
	case "Q1":
		if comp != "" && compH != nil {
			introSHA := "unobserved"
			introDate := ""
			if compH.IntroducedRev != nil {
				introSHA = compH.IntroducedRev.ShortSHA
				introDate = compH.IntroducedRev.Timestamp
			}
			lastSHA := "unobserved"
			if compH.LastTransformedRev != nil {
				lastSHA = compH.LastTransformedRev.ShortSHA
			}
			facts = append(facts,
				SpatialMeasuredFact{
					ID: "component_introduced_rev", Label: "Earliest Observed Component Commit",
					Value: introSHA, Unit: "git_sha",
					FormulaOrBasis: "First-parent Git history scan bounded by Decapod anchor (" + introDate + ")",
					HighlightIDs:   toCanonical(comp),
				},
				SpatialMeasuredFact{
					ID: "component_last_transform", Label: "Latest Component Transformation",
					Value: lastSHA, Unit: "git_sha",
					FormulaOrBasis: fmt.Sprintf("%d recorded first-parent commits touching %s", compH.TransformCount, comp),
					HighlightIDs:   toCanonical(comp),
				},
			)
		}
		facts = append(facts,
			SpatialMeasuredFact{
				ID: "governed_anchor", Label: "Earliest Verifiable Decapod Anchor",
				Value: mesh.Anchor.AnchorShortSHA, Unit: "git_sha",
				FormulaOrBasis: fmt.Sprintf("Basis=%s, confidence=%s, governed_commits=%d", mesh.Anchor.Basis, mesh.Anchor.Confidence, mesh.Anchor.GovernedCommitCount),
				HighlightIDs:   toCanonical(comp),
			},
			SpatialMeasuredFact{
				ID: "stratum_scale", Label: "Committed Architectural Scale",
				Value: fmt.Sprintf("%d modules, %d edges (%s)", activeStratum.V, activeStratum.EUndir, stratum), Unit: "topology",
				FormulaOrBasis: fmt.Sprintf("beta_0=%d, beta_1=%d, triangles=%d (cyclic=%d)", activeStratum.Beta0, activeStratum.Beta1, activeStratum.TrianglesTotal, activeStratum.TrianglesCyclic),
				HighlightIDs:   topBetweennessHighlights(activeStratum, 4),
			},
		)

	case "Q2":
		includeSpec := stratum == "full_graph"
		if comp != "" {
			directIn := make([]string, 0)
			directOut := make([]string, 0)
			for _, e := range mesh.Edges {
				if strings.EqualFold(e.ChangeKind, "removed") {
					continue
				}
				if !includeSpec && strings.EqualFold(e.EdgeKind, "spec_ref") {
					continue
				}
				if e.To == comp {
					directIn = append(directIn, e.From)
				}
				if e.From == comp {
					directOut = append(directOut, e.To)
				}
			}
			sort.Strings(directIn)
			sort.Strings(directOut)

			transDep := bfsUpstreamDependents(mesh.Edges, comp, includeSpec)
			var modStats *manifold.ModuleQuantitativeMetrics
			for i := range activeStratum.Modules {
				if activeStratum.Modules[i].ID == comp {
					modStats = &activeStratum.Modules[i]
					break
				}
			}
			facts = append(facts,
				SpatialMeasuredFact{
					ID: "direct_dependents", Label: "Direct Dependents (Ca)",
					Value: len(directIn), Unit: "modules",
					FormulaOrBasis: fmt.Sprintf("Recorded incoming %s edges into %s", stratum, comp),
					HighlightIDs:   toCanonical(append([]string{comp}, directIn...)...),
				},
				SpatialMeasuredFact{
					ID: "transitive_dependents", Label: "Transitive Upstream Dependents",
					Value: len(transDep), Unit: "modules",
					FormulaOrBasis: "Directed reverse BFS over static recorded edges (potential blast radius, not causal proof)",
					HighlightIDs:   toCanonical(append([]string{comp}, transDep...)...),
				},
				SpatialMeasuredFact{
					ID: "direct_dependencies", Label: "Direct Dependencies (Ce)",
					Value: len(directOut), Unit: "modules",
					FormulaOrBasis: fmt.Sprintf("Recorded outgoing %s edges from %s", stratum, comp),
					HighlightIDs:   toCanonical(append([]string{comp}, directOut...)...),
				},
			)
			if modStats != nil {
				var instVal any = nil
				if modStats.Instability != nil {
					instVal = *modStats.Instability
				}
				facts = append(facts,
					SpatialMeasuredFact{
						ID: "brandes_and_instability", Label: "Brandes Centrality & Martin Instability",
						Value: map[string]any{"cb_dir": modStats.CBDir, "cb_undir": modStats.CBUndir, "instability": instVal, "in_scc": modStats.InSCC},
						Unit:  "normalized [0,1]",
						FormulaOrBasis: "Exact directed/undirected Brandes betweenness and I = Ce/(Ca+Ce) (null when Ca+Ce=0)",
						HighlightIDs:   toCanonical(comp),
					},
				)
			}
		} else {

			topMods := sortedByBetweenness(activeStratum.Modules, 5)
			topIDs := make([]string, 0, len(topMods))
			topLabels := make([]string, 0, len(topMods))
			for _, m := range topMods {
				topIDs = append(topIDs, m.ID)
				topLabels = append(topLabels, fmt.Sprintf("%s (cb_dir=%.3f, Ca=%d)", m.ID, m.CBDir, m.Ca))
			}
			sdpHighlights := make([]string, 0)
			for _, s := range activeStratum.SDPViolations {
				sdpHighlights = append(sdpHighlights, s.From, s.To)
			}
			facts = append(facts,
				SpatialMeasuredFact{
					ID: "top_choke_points", Label: "Primary Architectural Bottlenecks",
					Value: strings.Join(topLabels, "; "), Unit: "cb_dir rank",
					FormulaOrBasis: fmt.Sprintf("Top modules by exact directed Brandes betweenness in %s", stratum),
					HighlightIDs:   toCanonical(topIDs...),
				},
				SpatialMeasuredFact{
					ID: "sdp_violations_count", Label: "Stable Dependencies Principle Violations",
					Value: len(activeStratum.SDPViolations), Unit: "edges",
					FormulaOrBasis: "Directed edges u -> v where I(u) < I(v)",
					HighlightIDs:   toCanonical(sdpHighlights...),
				},
				SpatialMeasuredFact{
					ID: "scc_clusters", Label: "Strongly Connected Dependency Cycles",
					Value: len(activeStratum.SCCs), Unit: "sccs",
					FormulaOrBasis: fmt.Sprintf("Tarjan SCCs (|C|>=2); mutual_2_cycles=%d", len(activeStratum.MutualTwoCycles)),
					HighlightIDs:   flattenSCCs(activeStratum.SCCs, toCanonical),
				},
			)
		}

	case "Q3":
		boundComps := make([]string, 0)
		linkedTasks := make([]string, 0)
		if overlay != nil {
			for _, b := range overlay.Bindings {
				if comp != "" && b.ComponentID != comp {
					continue
				}
				boundComps = append(boundComps, b.ComponentID)
				linkedTasks = append(linkedTasks, b.LinkedTasks...)
			}
		}
		facts = append(facts,
			SpatialMeasuredFact{
				ID: "revision_governance_bindings", Label: "Revision-Bound Governance Bindings",
				Value: len(boundComps), Unit: "bindings",
				FormulaOrBasis: fmt.Sprintf("Committed governance records linked to revision %s", mesh.Revision.ShortSHA),
				HighlightIDs:   toCanonical(boundComps...),
			},
		)
		if govSnap != nil {
			facts = append(facts,
				SpatialMeasuredFact{
					ID: "active_tasks_summary", Label: "Observed Local Governance Tasks",
					Value: map[string]int{
						"open":          govSnap.Summary.TasksOpen,
						"in_progress":   govSnap.Summary.TasksInProgress,
						"active_leased": govSnap.Summary.TasksActiveLeased,
						"verified_done": govSnap.Summary.TasksVerifiedDone,
					},
					Unit:           "tasks",
					FormulaOrBasis: "Read-only SQLite/fixture governance store summary (separate from committed Git tree)",
					HighlightIDs:   toCanonical(boundComps...),
				},
			)
		}
		if len(linkedTasks) > 0 {
			sort.Strings(linkedTasks)
			facts = append(facts, SpatialMeasuredFact{
				ID: "linked_task_ids", Label: "Linked Task Identifiers",
				Value: linkedTasks, Unit: "task_ids",
				FormulaOrBasis: "Explicit task links recorded in revision-bound governance overlay",
				HighlightIDs:   toCanonical(boundComps...),
			})
		}

	case "Q4":
		fr := metrics.FourReality
		facts = append(facts,
			SpatialMeasuredFact{
				ID: "observed_unproven_count", Label: "Observed Committed Modules Awaiting Proof",
				Value: fr.ObservedUnproven.Count, Unit: "modules",
				FormulaOrBasis: fr.ObservedUnproven.Basis,
				HighlightIDs:   limitStrings(fr.ObservedUnproven.EntityIDs, 12),
			},
			SpatialMeasuredFact{
				ID: "proven_stale_count", Label: "Stale / Superseded Governance Proofs",
				Value: fr.ProvenStale.Count, Unit: "modules",
				FormulaOrBasis: fr.ProvenStale.Basis,
				HighlightIDs:   limitStrings(fr.ProvenStale.EntityIDs, 12),
			},
			SpatialMeasuredFact{
				ID: "intended_unobserved_count", Label: "Intended Unobserved Governance Targets",
				Value: fr.IntendedUnobserved.Count, Unit: "targets",
				FormulaOrBasis: fr.IntendedUnobserved.Basis,
				HighlightIDs:   limitStrings(fr.IntendedUnobserved.EntityIDs, 12),
			},
		)
		if govSnap != nil {
			facts = append(facts, SpatialMeasuredFact{
				ID: "blocked_and_claimed_unverified", Label: "Blocked & Claimed-Unverified Governance Items",
				Value: map[string]int{
					"tasks_blocked":      govSnap.Summary.TasksBlocked,
					"tasks_claimed_done": govSnap.Summary.TasksClaimedDone,
					"tasks_stale_leased": govSnap.Summary.TasksStaleLeased,
					"attention_items":    len(govSnap.Attention),
				},
				Unit:           "items",
				FormulaOrBasis: "Observed read-only Decapod governance store counters",
				HighlightIDs:   limitStrings(fr.ObservedUnproven.EntityIDs, 6),
			})
		}

	case "Q5":
		if metrics.StructuralDiff != nil {
			d := metrics.StructuralDiff
			if stratum == "full_graph" && metrics.FullStructuralDiff != nil {
				d = metrics.FullStructuralDiff
			}
			addedModIDs := make([]string, 0)
			modifiedModIDs := make([]string, 0)
			for _, c := range mesh.Components {
				if c.ChangeKind == "added" {
					addedModIDs = append(addedModIDs, c.ID)
				} else if c.ChangeKind == "modified" {
					modifiedModIDs = append(modifiedModIDs, c.ID)
				}
			}
			facts = append(facts,
				SpatialMeasuredFact{
					ID: "structural_diff_topology", Label: "Topological Differential (Compare A -> B)",
					Value: map[string]any{
						"delta_v":         d.DeltaV,
						"delta_e_undir":   d.DeltaEUndir,
						"delta_beta_0":    d.DeltaBeta0,
						"delta_beta_1":    d.DeltaBeta1,
						"delta_triangles": d.DeltaTriangles,
						"delta_euler_chi": d.DeltaEulerChi,
					},
					Unit:           "integer delta",
					FormulaOrBasis: fmt.Sprintf("%s exact diff %s -> %s", d.Stratum, shortSHA(d.BaseRevSHA), shortSHA(d.TargetRevSHA)),
					HighlightIDs:   toCanonical(append(addedModIDs, modifiedModIDs...)...),
				},
				SpatialMeasuredFact{
					ID: "structural_diff_coupling", Label: "Modularity, Entropy & SDP Differential",
					Value: map[string]any{
						"delta_q_layer":  d.DeltaQLayer,
						"delta_q_opt":    d.DeltaQOpt,
						"delta_h_struct": d.DeltaHStruct,
						"delta_hhi_in":   d.DeltaHHIIn,
						"delta_sdp":      d.DeltaSDP,
						"added_sccs":     len(d.AddedSCCs),
						"removed_sccs":   len(d.RemovedSCCs),
					},
					Unit:           "metric delta (null_never_zero)",
					FormulaOrBasis: "Exact difference of target minus base stratum invariants",
					HighlightIDs:   flattenSCCs(d.AddedSCCs, toCanonical),
				},
			)
		} else {
			changed := make([]string, 0)
			for _, c := range mesh.Components {
				if c.ChangeKind != "" && c.ChangeKind != "unchanged" && c.ChangeKind != "baseline" {
					changed = append(changed, c.ID)
				}
			}
			facts = append(facts,
				SpatialMeasuredFact{
					ID: "no_compare_rev_supplied", Label: "Revision Scope (No Compare Baseline Selected)",
					Value: len(changed), Unit: "changed modules",
					FormulaOrBasis: "Supply compare=<shaA> to compute full A/B structural differential; showing current revision delta markers.",
					HighlightIDs:   toCanonical(changed...),
				},
			)
		}

	case "Q6":
		fr := metrics.FourReality
		facts = append(facts,
			SpatialMeasuredFact{
				ID: "verified_current_modules", Label: "Verified Current Proof Coverage",
				Value: fr.VerifiedCurrent.Count, Unit: "modules",
				FormulaOrBasis: fr.VerifiedCurrent.Basis,
				HighlightIDs:   limitStrings(fr.VerifiedCurrent.EntityIDs, 12),
			},
			SpatialMeasuredFact{
				ID: "unproven_vs_stale", Label: "Unproven vs Stale Proof Split",
				Value: map[string]int{
					"observed_unproven": fr.ObservedUnproven.Count,
					"proven_stale":      fr.ProvenStale.Count,
					"verified_current":  fr.VerifiedCurrent.Count,
				},
				Unit:           "modules",
				FormulaOrBasis: "Exact 4-Reality set partition without fabricated health grades",
				HighlightIDs:   limitStrings(append(append([]string{}, fr.VerifiedCurrent.EntityIDs...), fr.ProvenStale.EntityIDs...), 12),
			},
		)
		if govSnap != nil {
			facts = append(facts, SpatialMeasuredFact{
				ID: "store_proof_records", Label: "Recorded Proof Artifacts in Local Store",
				Value: govSnap.Summary.ProofCount, Unit: "proof records",
				FormulaOrBasis: fmt.Sprintf("tasks_verified_done=%d, tasks_claimed_done=%d", govSnap.Summary.TasksVerifiedDone, govSnap.Summary.TasksClaimedDone),
				HighlightIDs:   limitStrings(fr.VerifiedCurrent.EntityIDs, 8),
			})
		}

	case "Q7":
		fr := metrics.FourReality
		facts = append(facts,
			SpatialMeasuredFact{
				ID: "knowledge_boundary_items", Label: "Explicit Knowledge Boundary Disclosures",
				Value: fr.UnobservedKnowledgeBoundary.Count, Unit: "boundary records",
				FormulaOrBasis: fr.UnobservedKnowledgeBoundary.Basis,
				HighlightIDs:   limitStrings(fr.UnobservedKnowledgeBoundary.EntityIDs, 12),
			},
			SpatialMeasuredFact{
				ID: "extraction_scope", Label: "Static Tree Extraction Coverage",
				Value: map[string]any{
					"total_tree_entries":       mesh.Coverage.TotalTreeEntries,
					"analyzed_source_files":    mesh.Coverage.AnalyzedSourceFiles,
					"excluded_binary_files":    mesh.Coverage.ExcludedBinaryFiles,
					"excluded_vendor_files":    mesh.Coverage.ExcludedVendorFiles,
					"excluded_generated_files": mesh.Coverage.ExcludedGeneratedFiles,
					"supported_languages":      mesh.Coverage.SupportedLanguages,
					"unsupported_languages":    mesh.Coverage.UnsupportedLanguages,
					"edge_status":              mesh.Coverage.EdgeStatus,
				},
				Unit:           "files and languages",
				FormulaOrBasis: "Direct committed Git tree inventory; unsupported languages are explicitly disclosed, never assumed zero-edge",
				HighlightIDs:   toCanonical(comp),
			},
		)

	case "Q8":
		fr := metrics.FourReality
		reqHighlights := make([]string, 0)
		reqHighlights = append(reqHighlights, limitStrings(fr.ObservedUnproven.EntityIDs, 6)...)
		reqHighlights = append(reqHighlights, limitStrings(fr.ProvenStale.EntityIDs, 6)...)
		sdpHighlights := make([]string, 0)
		for _, s := range activeStratum.SDPViolations {
			sdpHighlights = append(sdpHighlights, s.From, s.To)
		}
		facts = append(facts,
			SpatialMeasuredFact{
				ID: "proof_gaps_before_acceptance", Label: "Unproven & Stale Modules Requiring Proof Refresh",
				Value: map[string]int{
					"observed_unproven": fr.ObservedUnproven.Count,
					"proven_stale":      fr.ProvenStale.Count,
				},
				Unit:           "modules",
				FormulaOrBasis: "Decapod alone adjudicates acceptance; Darkmatter reports observed proof gaps strictly read-only",
				HighlightIDs:   reqHighlights,
			},
			SpatialMeasuredFact{
				ID: "structural_hazards_for_review", Label: "Circular Dependencies & SDP Violations to Review",
				Value: map[string]int{
					"sccs":           len(activeStratum.SCCs),
					"sdp_violations": len(activeStratum.SDPViolations),
					"potential_untouched": fr.PotentialUntouched.Count,
				},
				Unit:           "structural indicators",
				FormulaOrBasis: fmt.Sprintf("Measured over %s; review potential blast radius before final adjudication", stratum),
				HighlightIDs:   toCanonical(sdpHighlights...),
			},
		)
	}

	repro := url.Values{}
	repro.Set("q", qDef.ID)
	if repoID != "" && repoID != "default" {
		repro.Set("repo", repoID)
	}
	if comp != "" {
		repro.Set("component", comp)
	}
	if mesh.Revision.SHA != "" {
		repro.Set("rev", mesh.Revision.SHA)
	} else if rev != "" {
		repro.Set("rev", rev)
	}
	if compare != "" {
		repro.Set("compare", compare)
	}
	repro.Set("stratum", stratum)

	resp := SpatialQueryAnswerResponse{
		SchemaVersion:          SpatialQueryAnswerSchemaVersion,
		ReadOnly:               true,
		QuestionID:             qDef.ID,
		QuestionKey:            qDef.Key,
		QuestionLabel:          qDef.Label,
		SubjectRef:             subjectRef,
		RepoScope:              mesh.RepoScope,
		Rev:                    mesh.Revision.SHA,
		TreeSHA:                mesh.Revision.TreeSHA,
		Stratum:                stratum,
		MeasuredFacts:          facts,
		CoverageAndUnknowns:    unknowns,
		InterpretationBoundary: SpatialInterpretationBoundary,
		ReproducibleQueryURI:   "/api/amnion/v1/spatial-query?" + repro.Encode(),
		ComputeMs:              math.Round(float64(time.Since(t0).Microseconds())/10.0) / 100.0,
	}
	writeJSON(w, http.StatusOK, resp)
}

func collectCoverageUnknowns(mesh manifold.CodebaseMeshResponse, overlay *manifold.CodebaseOverlayResponse, govSnap *snapshot.Snapshot) []SpatialCoverageUnknown {
	out := make([]SpatialCoverageUnknown, 0, 6)
	if len(mesh.Coverage.UnsupportedLanguages) > 0 {
		out = append(out, SpatialCoverageUnknown{
			Kind:   "unsupported_languages",
			Scope:  "static_edge_extraction",
			Detail: "Static dependency parser does not cover: " + strings.Join(mesh.Coverage.UnsupportedLanguages, ", "),
		})
	}
	if mesh.Coverage.ExcludedBinaryFiles > 0 || mesh.Coverage.ExcludedVendorFiles > 0 || mesh.Coverage.ExcludedGeneratedFiles > 0 {
		out = append(out, SpatialCoverageUnknown{
			Kind:   "excluded_tree_entries",
			Scope:  "committed_git_tree",
			Detail: fmt.Sprintf("Excluded %d binary, %d vendor, and %d generated files from static module topology.", mesh.Coverage.ExcludedBinaryFiles, mesh.Coverage.ExcludedVendorFiles, mesh.Coverage.ExcludedGeneratedFiles),
		})
	}
	if mesh.Anchor.IsShallow || strings.EqualFold(mesh.Anchor.HistoryCompleteness, "shallow") {
		out = append(out, SpatialCoverageUnknown{
			Kind:   "shallow_git_history",
			Scope:  "temporal_anchor",
			Detail: "Repository history is shallow; earliest observable commit may post-date true architectural birth.",
		})
	}
	if overlay == nil || len(overlay.Bindings) == 0 {
		out = append(out, SpatialCoverageUnknown{
			Kind:   "governance_overlay_sparse",
			Scope:  "revision_governance_binding",
			Detail: "No revision-bound governance bindings recorded for this commit; committed modules remain observed_unproven.",
		})
	}
	if govSnap != nil {
		if govSnap.Window != nil && govSnap.Window.Bounded {
			out = append(out, SpatialCoverageUnknown{
				Kind:   "bounded_event_stream",
				Scope:  "governance_events",
				Detail: fmt.Sprintf("Event stream observation is bounded (%d observed of %d total events).", govSnap.Window.ObservedEvents, govSnap.Window.TotalEvents),
			})
		}
		if govSnap.EventCoverage != nil && govSnap.EventCoverage.HasUnresolvedHistory() {
			out = append(out, SpatialCoverageUnknown{
				Kind:   "event_stream_gaps",
				Scope:  "governance_events",
				Detail: fmt.Sprintf("Event audit recorded %d sequence gaps and %d unusable rows.", govSnap.EventCoverage.GapCount, govSnap.EventCoverage.UnusableRows),
			})
		}
		if govSnap.Source.Mode == "cloud" {
			out = append(out, SpatialCoverageUnknown{
				Kind:   "cloud_projection_boundary",
				Scope:  "hosted_boundary",
				Detail: "Hosted Cloud projection reflects published snapshots only; unpublished local worktrees are unobserved.",
			})
		}
	}
	if len(out) == 0 {
		out = append(out, SpatialCoverageUnknown{
			Kind:   "static_analysis_boundary",
			Scope:  "runtime_dispatch",
			Detail: "Static committed tree projection observes explicit imports and contracts; dynamic runtime dispatch is outside static scope.",
		})
	}
	return out
}

func bfsUpstreamDependents(edges []manifold.CodebaseDependencyEdge, target string, includeSpec bool) []string {
	revAdj := make(map[string][]string)
	for _, e := range edges {
		if strings.EqualFold(e.ChangeKind, "removed") {
			continue
		}
		if !includeSpec && strings.EqualFold(e.EdgeKind, "spec_ref") {
			continue
		}
		revAdj[e.To] = append(revAdj[e.To], e.From)
	}
	visited := map[string]bool{target: true}
	queue := []string{target}
	out := make([]string, 0)
	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		for _, dep := range revAdj[cur] {
			if !visited[dep] {
				visited[dep] = true
				queue = append(queue, dep)
				out = append(out, dep)
			}
		}
	}
	sort.Strings(out)
	return out
}

func sortedByBetweenness(mods []manifold.ModuleQuantitativeMetrics, limit int) []manifold.ModuleQuantitativeMetrics {
	cp := make([]manifold.ModuleQuantitativeMetrics, len(mods))
	copy(cp, mods)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].CBDir != cp[j].CBDir {
			return cp[i].CBDir > cp[j].CBDir
		}
		if cp[i].Ca != cp[j].Ca {
			return cp[i].Ca > cp[j].Ca
		}
		return cp[i].ID < cp[j].ID
	})
	if len(cp) > limit {
		cp = cp[:limit]
	}
	return cp
}

func topBetweennessHighlights(sm manifold.StratumMetrics, limit int) []string {
	top := sortedByBetweenness(sm.Modules, limit)
	out := make([]string, 0, len(top))
	for _, m := range top {
		if m.CanonicalID != "" {
			out = append(out, m.CanonicalID)
		} else {
			out = append(out, m.ID)
		}
	}
	return out
}

func flattenSCCs(sccs [][]string, toCanonical func(...string) []string) []string {
	raw := make([]string, 0)
	for _, c := range sccs {
		raw = append(raw, c...)
	}
	return toCanonical(raw...)
}

func limitStrings(in []string, max int) []string {
	if len(in) <= max {
		out := make([]string, len(in))
		copy(out, in)
		return out
	}
	out := make([]string, max)
	copy(out, in[:max])
	return out
}

func shortSHA(sha string) string {
	if len(sha) > 8 {
		return sha[:8]
	}
	return sha
}

type codebaseReasonRequest struct {
	Repo       string                 `json:"repo,omitempty"`
	Rev        string                 `json:"rev,omitempty"`
	Compare    string                 `json:"compare,omitempty"`
	CompareRev string                 `json:"compare_rev,omitempty"`
	PinnedHead string                 `json:"pinned_head,omitempty"`
	Stratum    string                 `json:"stratum,omitempty"`
	Expr       manifold.ReasoningExpr `json:"expr"`
}

const maxReasoningRequestBytes = 64 * 1024

func serveCodebaseReason(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	mediaType, _, ctErr := mime.ParseMediaType(strings.TrimSpace(r.Header.Get("Content-Type")))
	if ctErr != nil || !strings.EqualFold(mediaType, "application/json") {
		writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json.")
		return
	}
	if r.Body == nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "JSON request body with expr is required.")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxReasoningRequestBytes+1))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Unable to read reasoning request body.")
		return
	}
	if len(raw) == 0 || len(raw) > maxReasoningRequestBytes {
		writeJSONError(w, http.StatusBadRequest, "invalid_request_body", "Reasoning request body must be non-empty and <= 64 KiB.")
		return
	}

	var req codebaseReasonRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "Malformed JSON reasoning expression payload.")
		return
	}
	if _, _, err := manifold.ValidateReasoningExpr(req.Expr); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_reasoning_expr", err.Error())
		return
	}

	q := r.URL.Query()
	queryRepo := strings.TrimSpace(q.Get("repo"))
	bodyRepo := strings.TrimSpace(req.Repo)
	if queryRepo != "" && bodyRepo != "" && queryRepo != bodyRepo {
		writeJSONError(w, http.StatusBadRequest, "conflicting_repository", "Query parameter repo and JSON body repo must match when both are provided.")
		return
	}
	reqWithRepo := r
	if queryRepo == "" && bodyRepo != "" {
		clone := r.Clone(r.Context())
		cq := clone.URL.Query()
		cq.Set("repo", bodyRepo)
		clone.URL.RawQuery = cq.Encode()
		reqWithRepo = clone
	}
	repoRoot, isFixture, status, errCode, errMsg := resolveCodebaseRepoRoot(reqWithRepo, provider)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	rev := strings.TrimSpace(req.Rev)
	if rev == "" {
		rev = strings.TrimSpace(q.Get("rev"))
	}
	compare := strings.TrimSpace(req.CompareRev)
	if compare == "" {
		compare = strings.TrimSpace(req.Compare)
	}
	if compare == "" {
		compare = strings.TrimSpace(q.Get("compare"))
	}
	pinnedHead := strings.TrimSpace(req.PinnedHead)
	if pinnedHead == "" {
		pinnedHead = strings.TrimSpace(q.Get("pinned_head"))
	}
	stratum := strings.ToLower(strings.TrimSpace(req.Stratum))
	if stratum == "" {
		stratum = strings.ToLower(strings.TrimSpace(q.Get("stratum")))
	}
	if stratum == "" {
		stratum = "code_graph"
	}
	if stratum != "code_graph" && stratum != "full_graph" {
		writeJSONError(w, http.StatusBadRequest, "invalid_stratum", "Parameter stratum must be code_graph or full_graph.")
		return
	}
	if !validateOptionalCodebaseRev(rev) {
		writeJSONError(w, http.StatusBadRequest, "invalid_rev", "Invalid rev parameter.")
		return
	}
	if !validateOptionalCodebaseRev(compare) {
		writeJSONError(w, http.StatusBadRequest, "invalid_compare", "Invalid compare parameter.")
		return
	}
	if pinnedHead != "" && !manifold.ValidateRevParam(pinnedHead) {
		writeJSONError(w, http.StatusBadRequest, "invalid_pinned_head", "Invalid pinned_head parameter.")
		return
	}

	if isFixture {
		mesh := fixtureCodebaseMesh(rev, compare)
		metrics := fixtureCodebaseMetrics(rev, compare)
		ov := &manifold.CodebaseOverlayResponse{
			SchemaVersion: manifold.CodebaseOverlaySchemaVersion,
			Repository:    mesh.Repository,
			RevisionSHA:   mesh.Revision.SHA,
			IsCurrentHead: mesh.Revision.IsHead,
			Status:        "current",
			Disclosure:    "Fixture revision-bound governance overlay.",
			Bindings: []manifold.CodebaseGovernanceBinding{
				{
					ComponentID:   "src/core",
					Status:        "current",
					RevisionSHA:   mesh.Revision.SHA,
					IntentSummary: "Core architectural kernel verified under fixture proof plan.",
					ProofStatus:   "verified",
					ClaimsCount:   2,
					LinkedSpecs:   []string{".decapod/managed/specs/ARCHITECTURE.md"},
					LinkedTasks:   []string{"todo_fixture_core"},
				},
				{
					ComponentID:   "src/api",
					Status:        "stale",
					RevisionSHA:   "11111111aaaaaaaa11111111aaaaaaaa11111111",
					IntentSummary: "API surface proof recorded on prior baseline revision.",
					ProofStatus:   "verified",
					ClaimsCount:   1,
					LinkedTasks:   []string{"todo_fixture_api"},
				},
			},
		}
		res, evalErr := manifold.EvaluateReasoningExpr(mesh, metrics, ov, req.Expr, stratum)
		if evalErr != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_reasoning_expr", evalErr.Error())
			return
		}
		writeJSON(w, http.StatusOK, res)
		return
	}

	res, evalErr := manifold.BuildCodebaseReasoning(r.Context(), manifold.CodebaseReasoningOptions{
		RepoRoot:      repoRoot,
		Rev:           rev,
		CompareRev:    compare,
		PinnedHeadSHA: pinnedHead,
		Stratum:       stratum,
		Expr:          req.Expr,
	})
	if evalErr != nil {
		writeJSONError(w, http.StatusInternalServerError, "codebase_reason_error", "Unable to evaluate bounded spatial reasoning expression for the requested revision.")
		return
	}
	writeJSON(w, http.StatusOK, res)
}
