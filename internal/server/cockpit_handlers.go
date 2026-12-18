package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
	"github.com/DecapodLabs/darkmatter/internal/scene"
	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const maxCockpitGovernanceBytes = 2 * 1024 * 1024

func serveCockpitV1(w http.ResponseWriter, r *http.Request, provider SnapshotProvider) {
	w.Header().Set("Cache-Control", "no-store")
	repoID := strings.TrimSpace(r.URL.Query().Get("repo"))
	if repoID != "" && !safeRepoIDPattern.MatchString(repoID) {
		writeJSONError(w, http.StatusBadRequest, "invalid_repository_id", "Invalid repository identifier.")
		return
	}

	var snap snapshot.Snapshot
	if mp, ok := provider.(MultiRepoProvider); ok {
		s, found, err := mp.ReadRepositorySnapshot(r.Context(), repoID)
		if !found {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		if err != nil && s.SchemaVersion == "" {
			s = snapshot.DisconnectedSnapshot(repoID, "Read-only snapshot temporarily unavailable.")
		}
		snap = s
	} else {
		if !isDefaultRepository(repoID) {
			writeJSONError(w, http.StatusNotFound, "repository_not_found", "Requested repository was not discovered.")
			return
		}
		if provider == nil {
			snap = snapshot.DisconnectedSnapshot("unconnected", "")
		} else {
			s, err := provider.ReadSnapshot(r.Context())
			if err != nil && s.SchemaVersion == "" {
				s = snapshot.DisconnectedSnapshot("unconnected", "Read-only snapshot temporarily unavailable.")
			}
			snap = s
		}
	}

	snap.Source.ReadOnly = true
	if snap.CockpitOverview == nil {
		snap.BuildCockpitOverview()
	}
	ov := *snap.CockpitOverview
	ov.ReadOnly = true

	if provider != nil && provider.Mode() != "fixture" {
		if resolver, ok := provider.(ManifoldRepoResolver); ok {
			if repoRoot, found := resolver.ResolveRepoRoot(repoID); found && repoRoot != "" {
				enrichCockpitWithLocalGovernance(&ov, repoRoot)
			}
		}
	}

	ov.RecomputeSummary()
	ov.EnsureNonNilSlices()

	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		return
	}
	writeJSON(w, http.StatusOK, ov)
}

func serveSceneCockpitV1(w http.ResponseWriter, r *http.Request, provider SnapshotProvider, manifoldEngine *manifold.Engine, sceneCache *sceneObservationCache) {
	w.Header().Set("Cache-Control", "no-store")
	_, sc, status, errCode, errMsg := readSceneForRequest(r.Context(), r, provider, manifoldEngine, sceneCache)
	if status != http.StatusOK {
		writeJSONError(w, status, errCode, errMsg)
		return
	}

	var ov snapshot.CockpitOverview
	if sc.CockpitOverview != nil {
		ov = *sc.CockpitOverview
	} else {
		ov = scene.BuildCockpitOverview(sc)
	}
	ov.ReadOnly = true
	ov.EnsureNonNilSlices()

	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		return
	}
	writeJSON(w, http.StatusOK, ov)
}

func enrichCockpitWithLocalGovernance(ov *snapshot.CockpitOverview, repoRoot string) {
	if ov == nil || strings.TrimSpace(repoRoot) == "" {
		return
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return
	}
	defer root.Close()

	f, err := root.Open(filepath.Join(".decapod", "governance.json"))
	if err != nil {
		return
	}
	defer f.Close()

	raw, err := io.ReadAll(io.LimitReader(f, maxCockpitGovernanceBytes+1))
	if err != nil || len(raw) == 0 || len(raw) > maxCockpitGovernanceBytes {
		return
	}
	var doc map[string]any
	if json.Unmarshal(raw, &doc) != nil {
		return
	}

	candSHA := extractNestedString(doc, "candidate_sha", "head_sha", "commit_sha")
	treeSHA := extractNestedString(doc, "tree_sha")
	baseSHA := extractNestedString(doc, "base_sha", "accepted_base_sha", "base_commit", "accepted_commit")
	valStatus := extractNestedString(doc, "validation_status", "verdict")
	receiptID := extractNestedString(doc, "receipt_id", "validation_id")

	if valObj, ok := doc["validation"].(map[string]any); ok {
		if v := mapString(valObj, "candidate_sha", "commit_sha"); v != "" {
			candSHA = v
		}
		if v := mapString(valObj, "tree_sha"); v != "" {
			treeSHA = v
		}
		if v := mapString(valObj, "base_sha"); v != "" {
			baseSHA = v
		}
		if v := mapString(valObj, "status", "verdict", "result"); v != "" {
			valStatus = v
		}
		if v := mapString(valObj, "receipt_id", "validation_id"); v != "" {
			receiptID = v
		}
	}
	if changeObj, ok := doc["change"].(map[string]any); ok {
		if baseSHA == "" {
			baseSHA = mapString(changeObj, "base_commit", "base_sha")
		}
		if ov.PRReadiness.RecordedHead.BaseRef == "" {
			ov.PRReadiness.RecordedHead.BaseRef = mapString(changeObj, "target_base")
			if ov.Observation.BaseRef == "" {
				ov.Observation.BaseRef = ov.PRReadiness.RecordedHead.BaseRef
			}
		}
	}

	ov.PRReadiness.GovernedVerdictSource = "governance.json"
	if valStatus != "" {
		ov.PRReadiness.GovernedVerdictRaw = valStatus
	} else {
		ov.PRReadiness.GovernedVerdictRaw = "unrecorded"
	}
	if candSHA != "" {
		ov.PRReadiness.RecordedHead.HeadSHA = candSHA
	}
	if treeSHA != "" {
		ov.PRReadiness.RecordedHead.TreeSHA = treeSHA
	}
	if baseSHA != "" {
		ov.PRReadiness.RecordedHead.BaseSHA = baseSHA
		if ov.Observation.BaseSHA == "" {
			ov.Observation.BaseSHA = baseSHA
		}
	}
	if receiptID != "" {
		ov.PRReadiness.RecordedHead.ReceiptID = receiptID
	}

	headSHA := strings.TrimSpace(ov.Observation.ObservedHeadSHA)
	var matchesHead *bool
	if headSHA != "" && candSHA != "" {
		m := strings.EqualFold(headSHA, candSHA) ||
			(len(headSHA) >= 7 && len(candSHA) >= 7 && (strings.HasPrefix(strings.ToLower(headSHA), strings.ToLower(candSHA)) || strings.HasPrefix(strings.ToLower(candSHA), strings.ToLower(headSHA))))
		matchesHead = &m
		ov.PRReadiness.RecordedHead.MatchesObservedHead = matchesHead
	}

	statusLow := strings.ToLower(strings.TrimSpace(valStatus))
	isFailed := statusLow == "fail" || statusLow == "failed" || statusLow == "error" || statusLow == "blocked"
	isPassed := statusLow == "pass" || statusLow == "passed" || statusLow == "verified" || statusLow == "ok" || statusLow == "green"

	checkID := "governance_validation:" + receiptID
	if receiptID == "" {
		checkID = "governance_validation:governance.json"
	}
	chk := snapshot.CockpitValidationCheck{
		CheckID:         checkID,
		Name:            "Tracked .decapod/governance.json validation verdict",
		Kind:            "governance_validation",
		Category:        "required",
		Status:          "unknown",
		Freshness:       "unknown",
		Applicability:   "unknown_binding",
		TargetRef:       ".decapod/governance.json",
		CandidateSHA:    candSHA,
		ObservedHeadSHA: headSHA,
		ReceiptID:       receiptID,
		AssuranceClass:  "governed_validation_receipt",
		Summary:         fmt.Sprintf("governance.json validation_status=%s", ov.PRReadiness.GovernedVerdictRaw),
		ProvenanceRef:   ".decapod/governance.json",
	}

	if isFailed {
		chk.Status = "failed"
		chk.Freshness = "current"
		chk.Applicability = "failed"
		ov.ValidationPipeline.RequiredChecks = append(ov.ValidationPipeline.RequiredChecks, chk)
		ov.ValidationPipeline.EvidenceFreshness.FailedCount++
		ov.ValidationPipeline.EvidenceFreshness.OverallState = "failed"
		ov.PRReadiness.Blockers = append(ov.PRReadiness.Blockers, snapshot.CockpitReadinessBlocker{
			BlockerID:                "gov:validation_failed",
			Kind:                     "failed_validation",
			Severity:                 "critical",
			RequiresHumanAction:      false,
			AutonomousRepairPossible: true,
			Title:                    "Governed validation failed in .decapod/governance.json",
			Detail:                   fmt.Sprintf("Recorded validation_status=%q (receipt=%s).", valStatus, receiptID),
			SubjectID:                ".decapod/governance.json",
			ProvenanceRefs:           []string{".decapod/governance.json"},
		})
		ov.PRReadiness.Verdict = "failed"
		ov.PRReadiness.PublicationStatus = "blocked"
	} else if matchesHead != nil && !*matchesHead {
		chk.Status = "stale"
		chk.Freshness = "stale"
		chk.Applicability = "historical_stale_head"
		ov.ValidationPipeline.RequiredChecks = append(ov.ValidationPipeline.RequiredChecks, chk)
		ov.ValidationPipeline.StaleChecks = append(ov.ValidationPipeline.StaleChecks, chk)
		ov.ValidationPipeline.EvidenceFreshness.StaleCount++
		if ov.ValidationPipeline.EvidenceFreshness.OverallState != "failed" {
			ov.ValidationPipeline.EvidenceFreshness.OverallState = "stale"
		}
		ov.PRReadiness.Blockers = append(ov.PRReadiness.Blockers, snapshot.CockpitReadinessBlocker{
			BlockerID:                "gov:candidate_mismatch",
			Kind:                     "stale_check",
			Severity:                 "high",
			RequiresHumanAction:      false,
			AutonomousRepairPossible: true,
			Title:                    "Governed validation receipt is stale against observed HEAD",
			Detail:                   fmt.Sprintf("governance.json candidate_sha=%s does not match observed HEAD=%s.", candSHA, headSHA),
			SubjectID:                ".decapod/governance.json",
			ProvenanceRefs:           []string{".decapod/governance.json"},
		})
		if ov.PRReadiness.Verdict != "failed" {
			ov.PRReadiness.Verdict = "stale"
			ov.PRReadiness.PublicationStatus = "blocked"
		}
	} else if isPassed && matchesHead != nil && *matchesHead {
		chk.Status = "verified"
		chk.Freshness = "current"
		chk.Applicability = "current_verified"
		ov.ValidationPipeline.RequiredChecks = append(ov.ValidationPipeline.RequiredChecks, chk)
		ov.ValidationPipeline.EvidenceFreshness.VerifiedCount++
		if len(ov.PRReadiness.Blockers) == 0 && ov.Observation.Freshness == "live" && ov.PRReadiness.Verdict != "published" {
			ov.PRReadiness.Verdict = "ready"
		}
	}

	if valStatus != "" {
		filtered := make([]snapshot.CockpitUnknownDisclosure, 0, len(ov.Unknowns))
		for _, u := range ov.Unknowns {
			if u.Code != "governed_pr_verdict_unrecorded" {
				filtered = append(filtered, u)
			}
		}
		ov.Unknowns = filtered
	}
}

func mapString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if raw, ok := m[k]; ok {
			if s, ok := raw.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func extractNestedString(doc map[string]any, keys ...string) string {
	if s := mapString(doc, keys...); s != "" {
		return s
	}
	for _, nestedKey := range []string{"validation", "change", "baseline", "sections"} {
		if sub, ok := doc[nestedKey].(map[string]any); ok {
			if s := mapString(sub, keys...); s != "" {
				return s
			}
		}
	}
	return ""
}
