package amnionbridge

import (
	"encoding/json"
	"strings"
	"time"
)

const GovernanceModel = "session_native_autonomous"

type AutonomousGovernanceState string

const (

	StateAutonomousRemediation AutonomousGovernanceState = "autonomous_remediation"

	StateEvidencePending AutonomousGovernanceState = "evidence_pending"

	StateRejectedOrBlocked AutonomousGovernanceState = "rejected_or_blocked"

	StateExternalBlocker AutonomousGovernanceState = "external_blocker"

	StateVerifiedCompletion AutonomousGovernanceState = "verified_completion"
)

type GovernanceStateObservation struct {
	State                     AutonomousGovernanceState `json:"state"`
	Label                     string                    `json:"label"`
	Reason                    string                    `json:"reason,omitempty"`
	MandatoryApprovalRequired bool                      `json:"mandatory_approval_required"`
	CeremonySuppressed        bool                      `json:"ceremony_suppressed,omitempty"`
	ExternalPrerequisite      bool                      `json:"external_prerequisite,omitempty"`
	ExternalCategory          string                    `json:"external_category,omitempty"`
	ReceiptVerified           bool                      `json:"receipt_verified"`
	ReceiptID                 string                    `json:"receipt_id,omitempty"`
	CandidateSHA              string                    `json:"candidate_sha,omitempty"`
}

func GovernanceStateLabel(state AutonomousGovernanceState) string {
	switch state {
	case StateAutonomousRemediation:
		return "Autonomous Remediation"
	case StateEvidencePending:
		return "Evidence Pending"
	case StateRejectedOrBlocked:
		return "Rejected / Blocked"
	case StateExternalBlocker:
		return "External Blocker"
	case StateVerifiedCompletion:
		return "Verified Completion"
	default:
		return "Evidence Pending"
	}
}

func ClassifyRunGovernanceState(run map[string]any, now time.Time) GovernanceStateObservation {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if run == nil {
		return GovernanceStateObservation{
			State:                     StateEvidencePending,
			Label:                     GovernanceStateLabel(StateEvidencePending),
			Reason:                    "No runtime observation available yet.",
			MandatoryApprovalRequired: false,
		}
	}

	effective := run
	if summary, ok := run["summary"].(map[string]any); ok && len(summary) > 0 {
		merged := make(map[string]any, len(summary)+len(run))
		for k, v := range summary {
			merged[k] = v
		}
		for k, v := range run {
			merged[k] = v
		}
		effective = merged
	}

	commitSHA := extractRunCommitSHA(effective)
	repoID := firstNonEmptyString(effective, "repo_id", "repo", "repo_path")

	receiptObj := extractCanonicalReceipt(effective)
	if receiptObj != nil {
		verdict, receiptID, candSHA, reason := evaluateCanonicalReceipt(receiptObj, commitSHA, repoID, now)
		switch verdict {
		case receiptVerdictVerified:
			return GovernanceStateObservation{
				State:                     StateVerifiedCompletion,
				Label:                     GovernanceStateLabel(StateVerifiedCompletion),
				Reason:                    "Independently verified exact-candidate canonical Decapod receipt.",
				MandatoryApprovalRequired: false,
				ReceiptVerified:           true,
				ReceiptID:                 receiptID,
				CandidateSHA:              candSHA,
			}
		case receiptVerdictRevokedOrDenied:
			return GovernanceStateObservation{
				State:                     StateRejectedOrBlocked,
				Label:                     GovernanceStateLabel(StateRejectedOrBlocked),
				Reason:                    reason,
				MandatoryApprovalRequired: false,
				ReceiptVerified:           false,
				ReceiptID:                 receiptID,
				CandidateSHA:              candSHA,
			}
		case receiptVerdictStaleOrMismatch:

			return GovernanceStateObservation{
				State:                     StateEvidencePending,
				Label:                     GovernanceStateLabel(StateEvidencePending),
				Reason:                    reason,
				MandatoryApprovalRequired: false,
				ReceiptVerified:           false,
				ReceiptID:                 receiptID,
				CandidateSHA:              candSHA,
			}
		}
	}

	if extCat, extReason, isExternal := detectExternalBlocker(effective); isExternal {
		return GovernanceStateObservation{
			State:                     StateExternalBlocker,
			Label:                     GovernanceStateLabel(StateExternalBlocker),
			Reason:                    extReason,
			MandatoryApprovalRequired: false,
			ExternalPrerequisite:      true,
			ExternalCategory:          extCat,
			CandidateSHA:              commitSHA,
		}
	}

	rawState := normalizeToken(firstNonEmptyString(effective, "governance_state_hint", "autonomous_state", "status", "state"))
	if gsObj, ok := effective["governance_state"].(map[string]any); ok {
		if gsStr := normalizeToken(firstNonEmptyString(gsObj, "state")); gsStr != "" {
			rawState = gsStr
		}
	}

	if isRejectedOrBlockedToken(rawState) {
		reason := firstNonEmptyString(effective, "blocker_reason", "denial_reason", "error_message", "reason")
		if reason == "" {
			reason = "Kernel-adjudicated denial, policy violation, or validation failure."
		}
		return GovernanceStateObservation{
			State:                     StateRejectedOrBlocked,
			Label:                     GovernanceStateLabel(StateRejectedOrBlocked),
			Reason:                    reason,
			MandatoryApprovalRequired: false,
			CandidateSHA:              commitSHA,
		}
	}

	if isSuppressedApprovalCeremony(effective, rawState) {
		return GovernanceStateObservation{
			State:                     StateAutonomousRemediation,
			Label:                     GovernanceStateLabel(StateAutonomousRemediation),
			Reason:                    "Session-native kernel adjudication governs in-scope transitions without mandatory approval or passkey prompts.",
			MandatoryApprovalRequired: false,
			CeremonySuppressed:        true,
			CandidateSHA:              commitSHA,
		}
	}

	if rawState == "verified_completion" || rawState == "verified_delivery" || rawState == "verified" ||
		rawState == "pr_ready" || rawState == "ready" || rawState == "readiness_reported" ||
		rawState == "completed" || rawState == "done" {
		return GovernanceStateObservation{
			State:                     StateEvidencePending,
			Label:                     GovernanceStateLabel(StateEvidencePending),
			Reason:                    "Awaiting independently verified exact-candidate canonical Decapod receipt.",
			MandatoryApprovalRequired: false,
			ReceiptVerified:           false,
			CandidateSHA:              commitSHA,
		}
	}

	if rawState == "evidence_pending" || rawState == "verifying" || rawState == "verification_pending" ||
		rawState == "proof_pending" || rawState == "checks_running" || rawState == "validation_running" ||
		rawState == "created" || rawState == "" {
		return GovernanceStateObservation{
			State:                     StateEvidencePending,
			Label:                     GovernanceStateLabel(StateEvidencePending),
			Reason:                    "Authoritative checks and proofs are in progress.",
			MandatoryApprovalRequired: false,
			CandidateSHA:              commitSHA,
		}
	}

	if isAutonomousRemediationToken(rawState) {
		return GovernanceStateObservation{
			State:                     StateAutonomousRemediation,
			Label:                     GovernanceStateLabel(StateAutonomousRemediation),
			Reason:                    "Agent and Decapod kernel are reconciling in-scope work autonomously under the active session.",
			MandatoryApprovalRequired: false,
			CandidateSHA:              commitSHA,
		}
	}

	return GovernanceStateObservation{
		State:                     StateEvidencePending,
		Label:                     GovernanceStateLabel(StateEvidencePending),
		Reason:                    "Awaiting canonical kernel state and proof readback.",
		MandatoryApprovalRequired: false,
		CandidateSHA:              commitSHA,
	}
}

type receiptVerdict int

const (
	receiptVerdictNone receiptVerdict = iota
	receiptVerdictVerified
	receiptVerdictRevokedOrDenied
	receiptVerdictStaleOrMismatch
)

func extractRunCommitSHA(run map[string]any) string {
	if s := firstNonEmptyString(run, "commit_sha", "head_sha", "candidate_sha"); s != "" {
		return s
	}
	if custody, ok := run["custody"].(map[string]any); ok {
		return firstNonEmptyString(custody, "commit_sha", "head_sha", "candidate_sha")
	}
	return ""
}

func extractCanonicalReceipt(run map[string]any) map[string]any {
	for _, key := range []string{"validation_receipt", "canonical_receipt", "delivery_receipt"} {
		if m, ok := run[key].(map[string]any); ok && len(m) > 0 {
			return m
		}
	}
	if m, ok := run["receipt"].(map[string]any); ok && len(m) > 0 {
		return m
	}
	return nil
}

func evaluateCanonicalReceipt(receipt map[string]any, runCommitSHA, runRepo string, now time.Time) (receiptVerdict, string, string, string) {
	receiptID := firstNonEmptyString(receipt, "receipt_id", "validation_id", "id")
	candSHA := firstNonEmptyString(receipt, "candidate_sha", "head_sha")
	status := normalizeToken(firstNonEmptyString(receipt, "status", "state", "verdict"))
	sourceType := normalizeToken(firstNonEmptyString(receipt, "source_type", "issuer", "authority_source"))
	applicability := normalizeToken(firstNonEmptyString(receipt, "applicability"))
	freshness := normalizeToken(firstNonEmptyString(receipt, "freshness"))

	if boolField(receipt, "revoked") || status == "revoked" || status == "receipt_revoked" {
		return receiptVerdictRevokedOrDenied, receiptID, candSHA, "Canonical receipt was revoked and cannot establish verified completion."
	}
	if boolField(receipt, "denied") || status == "denied" || status == "rejected" || status == "failed" || status == "policy_denied" {
		return receiptVerdictRevokedOrDenied, receiptID, candSHA, "Canonical receipt was denied or failed kernel adjudication."
	}

	if boolField(receipt, "expired") || status == "expired" {
		return receiptVerdictStaleOrMismatch, receiptID, candSHA, "Canonical receipt has expired and requires fresh candidate verification."
	}
	if expStr := firstNonEmptyString(receipt, "expires_at"); expStr != "" {
		expTime, err := time.Parse(time.RFC3339, expStr)
		if err != nil || !expTime.After(now) {
			return receiptVerdictStaleOrMismatch, receiptID, candSHA, "Canonical receipt expiry is invalid or elapsed."
		}
	}

	if boolField(receipt, "stale") || freshness == "stale" || applicability == "historical_stale_head" || applicability == "stale" || applicability == "approval_only" {
		return receiptVerdictStaleOrMismatch, receiptID, candSHA, "Receipt is stale or non-delivery evidence and cannot promote to verified completion."
	}

	recRepo := firstNonEmptyString(receipt, "repo_id", "target_repo", "repo")
	if recRepo != "" && runRepo != "" && !strings.EqualFold(recRepo, runRepo) {
		return receiptVerdictStaleOrMismatch, receiptID, candSHA, "Receipt targets a different repository than the observed run."
	}

	if candSHA != "" && runCommitSHA != "" && !strings.EqualFold(candSHA, runCommitSHA) {
		return receiptVerdictStaleOrMismatch, receiptID, candSHA, "Receipt candidate SHA does not match the current run commit."
	}

	canonicalSource := sourceType == "decapod" || boolField(receipt, "canonical")
	if canonicalSource && boolField(receipt, "verified") && boolField(receipt, "publication_ready") &&
		receiptID != "" && candSHA != "" && runCommitSHA != "" && strings.EqualFold(candSHA, runCommitSHA) {
		return receiptVerdictVerified, receiptID, candSHA, ""
	}

	if receiptID != "" || candSHA != "" || status != "" {
		return receiptVerdictStaleOrMismatch, receiptID, candSHA, "Receipt does not yet satisfy exact-candidate canonical Decapod verification."
	}
	return receiptVerdictNone, "", "", ""
}

func detectExternalBlocker(run map[string]any) (category, reason string, ok bool) {
	if ext, exists := run["external_blocker"].(map[string]any); exists && len(ext) > 0 {
		cat := normalizeToken(firstNonEmptyString(ext, "category", "kind", "code"))
		if cat == "" {
			cat = "external_prerequisite"
		}
		msg := firstNonEmptyString(ext, "message", "reason", "detail", "summary")
		if msg == "" {
			msg = "Blocked on an external prerequisite outside Decapod session authority."
		}
		return cat, msg, true
	}

	if normalizeToken(firstNonEmptyString(run, "blocker_kind", "blocker_type")) == "external" {
		cat := normalizeToken(firstNonEmptyString(run, "blocker_code", "error_code", "code"))
		if cat == "" {
			cat = "external_prerequisite"
		}
		msg := firstNonEmptyString(run, "blocker_reason", "error_message", "reason", "detail")
		if msg == "" {
			msg = "Blocked on an external prerequisite."
		}
		return cat, msg, true
	}

	tokens := []string{
		normalizeToken(firstNonEmptyString(run, "status", "state")),
		normalizeToken(firstNonEmptyString(run, "blocker_code", "error_code", "code", "degraded_code")),
		normalizeToken(firstNonEmptyString(run, "category")),
	}
	for _, tok := range tokens {
		switch tok {
		case "external_blocker", "external_prerequisite", "external_access_denied",
			"missing_credentials", "credentials_missing", "auth_required", "cloud_auth_required",
			"host_service_unavailable", "service_unavailable", "provider_unavailable",
			"runtime_unavailable", "authority_unavailable", "network_unavailable",
			"disconnected", "external_effect_unknown", "quota_exhausted", "rate_limited":
			msg := firstNonEmptyString(run, "blocker_reason", "degraded_reason", "error_message", "reason", "detail")
			if msg == "" {
				msg = externalBlockerDefaultReason(tok)
			}
			return tok, msg, true
		}
	}
	return "", "", false
}

func externalBlockerDefaultReason(code string) string {
	switch code {
	case "missing_credentials", "credentials_missing", "auth_required", "cloud_auth_required":
		return "Missing external credentials required by an external service."
	case "external_access_denied":
		return "External access was denied by the upstream host or provider."
	case "host_service_unavailable", "service_unavailable", "provider_unavailable", "runtime_unavailable", "authority_unavailable", "network_unavailable", "disconnected":
		return "Required external host or runtime service is currently unavailable."
	default:
		return "Blocked on an external prerequisite; no mandatory Decapod approval UI is required."
	}
}

func isRejectedOrBlockedToken(tok string) bool {
	switch tok {
	case "rejected_or_blocked", "rejected", "denied", "blocked", "halted",
		"policy_violation", "policy_denied", "invalid_candidate",
		"validation_failed", "failed", "proof_failed",
		"contract_weakening_rejected", "accepted_base_verifier_failed",
		"revoked", "authority_denied":
		return true
	default:
		return false
	}
}

func isAutonomousRemediationToken(tok string) bool {
	switch tok {
	case "autonomous_remediation", "auto_remediation", "automated_remediation",
		"remediating", "contract_transition", "autonomous_repair",
		"autonomous_work_in_progress", "autonomous_repair_possible",
		"working", "active", "running", "in_progress", "handed_off", "interrupted":
		return true
	default:
		return false
	}
}

func isSuppressedApprovalCeremony(run map[string]any, rawState string) bool {
	switch rawState {
	case "needs_decision", "awaiting_decision", "awaiting_approval",
		"awaiting_cloud_consent", "approval_required", "waiting_human",
		"webauthn_required", "passkey_required", "touch_id_required":
		return true
	}
	for _, key := range []string{"webauthn_challenge", "passkey_prompt", "touch_id_required", "consent_ceremony"} {
		if _, exists := run[key]; exists {
			return true
		}
	}
	if pd, ok := run["pending_decision"].(map[string]any); ok && len(pd) > 0 {
		return true
	}
	if pds, ok := run["pending_decisions"].([]any); ok && len(pds) > 0 {
		return true
	}
	return false
}

func sanitizeRunCeremonyFields(run map[string]any) {
	delete(run, "webauthn_challenge")
	delete(run, "passkey_prompt")
	delete(run, "touch_id_required")
	delete(run, "consent_ceremony")
	delete(run, "mandatory_approval_ui")
}

func EnrichRunJSON(raw []byte, now time.Time) []byte {
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed == nil {
		return raw
	}
	obs := ClassifyRunGovernanceState(parsed, now)
	sanitizeRunCeremonyFields(parsed)
	parsed["governance_model"] = GovernanceModel
	parsed["mandatory_approval_ui"] = false
	parsed["governance_state"] = obs
	out, err := json.Marshal(parsed)
	if err != nil {
		return raw
	}
	return out
}

func EnrichRunsListJSON(raw []byte, now time.Time) []byte {
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed == nil {
		return raw
	}
	if runs, ok := parsed["runs"].([]any); ok {
		for _, item := range runs {
			if runMap, ok := item.(map[string]any); ok && runMap != nil {
				obs := ClassifyRunGovernanceState(runMap, now)
				sanitizeRunCeremonyFields(runMap)
				runMap["governance_model"] = GovernanceModel
				runMap["mandatory_approval_ui"] = false
				runMap["governance_state"] = obs
			}
		}
	}
	parsed["governance_model"] = GovernanceModel
	parsed["mandatory_approval_ui"] = false
	out, err := json.Marshal(parsed)
	if err != nil {
		return raw
	}
	return out
}

func EnrichInboxJSON(raw []byte, now time.Time) []byte {
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed == nil {
		return raw
	}
	for _, key := range []string{"items", "decisions"} {
		if arr, ok := parsed[key].([]any); ok {
			for _, entry := range arr {
				item, ok := entry.(map[string]any)
				if !ok || item == nil {
					continue
				}
				obs := ClassifyRunGovernanceState(item, now)
				sanitizeRunCeremonyFields(item)
				item["governance_state"] = obs
				item["mandatory_approval_required"] = false
			}
		}
	}
	parsed["governance_model"] = GovernanceModel
	parsed["mandatory_approval_ui"] = false
	out, err := json.Marshal(parsed)
	if err != nil {
		return raw
	}
	return out
}

func normalizeToken(s string) string {
	trimmed := strings.ToLower(strings.TrimSpace(s))
	trimmed = strings.ReplaceAll(trimmed, "-", "_")
	trimmed = strings.ReplaceAll(trimmed, " ", "_")
	return trimmed
}

func firstNonEmptyString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok {
			if trimmed := strings.TrimSpace(v); trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}

func boolField(m map[string]any, key string) bool {
	b, ok := m[key].(bool)
	return ok && b
}
