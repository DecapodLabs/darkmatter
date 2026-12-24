package controlplane

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
)

const (
	ActionIssueGoldenKey        = "issue_golden_key"
	ActionRotateGoldenKey       = "rotate_golden_key"
	ActionRevokeGoldenKey       = "revoke_golden_key"
	ActionVerifyGoldenKeyTarget = "verify_golden_key_target"

	GoldenKeyStateNotConfigured             = "not_configured"
	GoldenKeyStatePendingTargetVerification = "pending_target_verification"
	GoldenKeyStateProtected                 = "protected"
	GoldenKeyStateRevoked                   = "revoked"
	GoldenKeyStateSuspended                 = "suspended"

	GoldenKeySigAlgEd25519         = "ed25519"
	GoldenKeySigAlgECDSAP256SHA256 = "ecdsa_p256_sha256"
	GoldenKeySigAlgEd25519MLDSA65  = "ed25519+ml-dsa-65"

	ErrCodeEpochConflict               = "EPOCH_CONFLICT"
	ErrCodeIdempotencyConflict         = "idempotency_conflict"
	ErrCodeGoldenKeyRevoked            = "GOLDEN_KEY_REVOKED"
	ErrCodeGoldenKeySuspended          = "GOLDEN_KEY_SUSPENDED"
	ErrCodeGoldenKeyAlgorithmDowngrade = "GOLDEN_KEY_ALGORITHM_DOWNGRADE"
	ErrCodeTargetVerificationFailed    = "TARGET_VERIFICATION_FAILED"
	ErrCodeUnsupportedInAirGap         = "unsupported_in_air_gap"
)

// GoldenKeyEpochRecord preserves immutable non-secret metadata for a single key epoch.
type GoldenKeyEpochRecord struct {
	Epoch                int    `json:"epoch"`
	KeyID                string `json:"key_id"`
	SigAlg               string `json:"sig_alg"`
	PublicKeyFingerprint string `json:"public_key_fingerprint"`
	PublicKeyB64         string `json:"public_key_b64"`
	Status               string `json:"status"`
	IssuedAt             string `json:"issued_at"`
	IssuedBy             string `json:"issued_by,omitempty"`
	TargetVerifiedAt     string `json:"target_verified_at,omitempty"`
	SupersededAt         string `json:"superseded_at,omitempty"`
	RevokedAt            string `json:"revoked_at,omitempty"`
	RevokedBy            string `json:"revoked_by,omitempty"`
	RevokeReason         string `json:"revoke_reason,omitempty"`
}

// GoldenKeyAdmissionRecord captures the most recent verified non-secret admission observation.
type GoldenKeyAdmissionRecord struct {
	Epoch                          int    `json:"epoch"`
	KeyID                          string `json:"key_id"`
	SigAlg                         string `json:"sig_alg"`
	PublicKeyFingerprint           string `json:"public_key_fingerprint"`
	VerifiedAt                     string `json:"verified_at"`
	VerifiedBy                     string `json:"verified_by,omitempty"`
	UnauthorizedCandidatesRejected bool   `json:"unauthorized_candidates_rejected"`
	ProbeRef                       string `json:"probe_ref,omitempty"`
	TargetRef                      string `json:"target_ref,omitempty"`
	CandidateSHA                   string `json:"candidate_sha,omitempty"`
}

// GoldenKeyStatus is the strictly non-secret golden-key lifecycle state and readback model.
type GoldenKeyStatus struct {
	ScopeID               string                    `json:"scope_id"`
	RepositoryKey         string                    `json:"repository_key"`
	ProtectionState       string                    `json:"protection_state"`
	ActiveEpoch           int                       `json:"active_epoch"`
	KeyID                 string                    `json:"key_id"`
	SigAlg                string                    `json:"sig_alg"`
	PublicKeyFingerprint  string                    `json:"public_key_fingerprint"`
	PublicKeyB64          string                    `json:"public_key_b64"`
	TargetVerifiedAt      string                    `json:"target_verified_at"`
	EpochHistory          []GoldenKeyEpochRecord    `json:"epoch_history"`
	LastVerifiedAdmission *GoldenKeyAdmissionRecord `json:"last_verified_admission"`
}

type goldenKeyIdempotencyEntry struct {
	ActionID              string
	PayloadDigest         string
	DelegationMode        string
	HostedOnlyUnavailable bool
	HostedSyncStatus      string
	Receipt               AuditReceipt
}

func IsGoldenKeyAction(actionID string) bool {
	switch strings.TrimSpace(actionID) {
	case ActionIssueGoldenKey, ActionRotateGoldenKey, ActionRevokeGoldenKey, ActionVerifyGoldenKeyTarget:
		return true
	default:
		return false
	}
}

func ParseGoldenKeySigAlg(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case GoldenKeySigAlgEd25519:
		return GoldenKeySigAlgEd25519, true
	case GoldenKeySigAlgECDSAP256SHA256:
		return GoldenKeySigAlgECDSAP256SHA256, true
	case GoldenKeySigAlgEd25519MLDSA65:
		return GoldenKeySigAlgEd25519MLDSA65, true
	default:
		return "", false
	}
}

func goldenKeySigAlgRank(alg string) int {
	switch alg {
	case GoldenKeySigAlgECDSAP256SHA256:
		return 1
	case GoldenKeySigAlgEd25519:
		return 2
	case GoldenKeySigAlgEd25519MLDSA65:
		return 3
	default:
		return 0
	}
}

func effectiveGoldenKeyRepoKey(c CallerContext) string {
	return nonEmpty(c.RepositoryKey, nonEmpty(c.RepoID, "default"))
}

func goldenKeyScopeID(orgID, repoKey string) string {
	org := nonEmpty(orgID, "local-workspace")
	repo := nonEmpty(repoKey, "default")
	sum := sha256.Sum256([]byte(org + "\x00" + repo))
	return "gk_scope_" + hex.EncodeToString(sum[:8])
}

func goldenKeyStoreKey(orgID, repoKey string) string {
	return nonEmpty(orgID, "local-workspace") + "\x00" + nonEmpty(repoKey, "default")
}

func goldenKeyIdempotencyStoreKey(orgID, repoKey, idempotencyKey string) string {
	return goldenKeyStoreKey(orgID, repoKey) + "\x00" + strings.TrimSpace(idempotencyKey)
}

func defaultGoldenKeyStatus(orgID, repoKey string) GoldenKeyStatus {
	repo := nonEmpty(repoKey, "default")
	return GoldenKeyStatus{
		ScopeID:               goldenKeyScopeID(orgID, repo),
		RepositoryKey:         repo,
		ProtectionState:       GoldenKeyStateNotConfigured,
		ActiveEpoch:           0,
		KeyID:                 "",
		SigAlg:                "",
		PublicKeyFingerprint:  "",
		PublicKeyB64:          "",
		TargetVerifiedAt:      "",
		EpochHistory:          []GoldenKeyEpochRecord{},
		LastVerifiedAdmission: nil,
	}
}

func cloneGoldenKeyStatus(src *GoldenKeyStatus) GoldenKeyStatus {
	if src == nil {
		return GoldenKeyStatus{EpochHistory: []GoldenKeyEpochRecord{}}
	}
	cp := *src
	cp.EpochHistory = make([]GoldenKeyEpochRecord, len(src.EpochHistory))
	copy(cp.EpochHistory, src.EpochHistory)
	if src.LastVerifiedAdmission != nil {
		adm := *src.LastVerifiedAdmission
		cp.LastVerifiedAdmission = &adm
	}
	return cp
}

// GetGoldenKeyStatus returns a deep-copied, strictly non-secret golden-key status readback.
func (s *Store) GetGoldenKeyStatus(orgID, repositoryKey string) GoldenKeyStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if cur, ok := s.goldenKeys[goldenKeyStoreKey(orgID, repositoryKey)]; ok && cur != nil {
		return cloneGoldenKeyStatus(cur)
	}
	return defaultGoldenKeyStatus(orgID, repositoryKey)
}

// SuspendGoldenKey marks an existing non-revoked golden key as suspended (fail-closed against rotation).
func (s *Store) SuspendGoldenKey(orgID, repositoryKey, reason string) *PolicyError {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := goldenKeyStoreKey(orgID, repositoryKey)
	cur, ok := s.goldenKeys[key]
	if !ok || cur == nil || cur.ActiveEpoch == 0 {
		return &PolicyError{
			HTTPStatus:      http.StatusConflict,
			Code:            ErrCodeEpochConflict,
			Message:         "Cannot suspend golden key when repository is not_configured.",
			GrantsReadiness: false,
		}
	}
	if cur.ProtectionState == GoldenKeyStateRevoked {
		return &PolicyError{
			HTTPStatus:      http.StatusConflict,
			Code:            ErrCodeGoldenKeyRevoked,
			Message:         "Cannot suspend a revoked golden key.",
			GrantsReadiness: false,
		}
	}
	cur.ProtectionState = GoldenKeyStateSuspended
	_ = strings.TrimSpace(reason)
	return nil
}

func generateNonSecretGoldenKeyMaterial(sigAlg, scopeID string, epoch int) (keyID, fingerprint, pubB64 string, err error) {
	var pubBytes []byte
	switch sigAlg {
	case GoldenKeySigAlgEd25519:
		pub, priv, genErr := ed25519.GenerateKey(rand.Reader)
		if genErr != nil {
			return "", "", "", genErr
		}
		clear(priv)
		pubBytes = append([]byte(nil), pub...)
	case GoldenKeySigAlgECDSAP256SHA256:
		priv, genErr := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if genErr != nil {
			return "", "", "", genErr
		}
		der, marshalErr := x509.MarshalPKIXPublicKey(&priv.PublicKey)
		priv.D = nil
		if marshalErr != nil {
			return "", "", "", marshalErr
		}
		pubBytes = der
	case GoldenKeySigAlgEd25519MLDSA65:
		pub, priv, genErr := ed25519.GenerateKey(rand.Reader)
		if genErr != nil {
			return "", "", "", genErr
		}
		clear(priv)
		pqPublicTail := make([]byte, 64)
		if _, rErr := rand.Read(pqPublicTail); rErr != nil {
			return "", "", "", rErr
		}
		prefix := []byte("dm-pk-ed25519-mldsa65-v1:")
		pubBytes = make([]byte, 0, len(prefix)+len(pub)+len(pqPublicTail))
		pubBytes = append(pubBytes, prefix...)
		pubBytes = append(pubBytes, pub...)
		pubBytes = append(pubBytes, pqPublicTail...)
	default:
		return "", "", "", fmt.Errorf("unsupported signature algorithm %q", sigAlg)
	}

	sum := sha256.Sum256(pubBytes)
	fpHex := hex.EncodeToString(sum[:])
	fingerprint = "sha256:" + fpHex
	pubB64 = base64.StdEncoding.EncodeToString(pubBytes)
	shortScope := strings.TrimPrefix(scopeID, "gk_scope_")
	if len(shortScope) > 8 {
		shortScope = shortScope[:8]
	}
	keyID = fmt.Sprintf("gk_%s_e%d_%s", shortScope, epoch, fpHex[:12])
	return keyID, fingerprint, pubB64, nil
}

func parseRequiredNonNegativeInt(params map[string]any, key string) (int, bool) {
	if params == nil {
		return 0, false
	}
	raw, exists := params[key]
	if !exists || raw == nil {
		return 0, false
	}
	switch v := raw.(type) {
	case int:
		if v < 0 {
			return 0, false
		}
		return v, true
	case int64:
		if v < 0 || v > math.MaxInt32 {
			return 0, false
		}
		return int(v), true
	case uint64:
		if v > math.MaxInt32 {
			return 0, false
		}
		return int(v), true
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > math.MaxInt32 || math.Trunc(v) != v {
			return 0, false
		}
		return int(v), true
	case json.Number:
		iv, err := v.Int64()
		if err != nil || iv < 0 || iv > math.MaxInt32 {
			return 0, false
		}
		return int(iv), true
	default:
		return 0, false
	}
}

func computeGoldenKeyPayloadDigest(actionID, repoKey string, expectedEpoch int, sigAlg, reason string, hasNegCtrl, negCtrlVal bool, probeRef, targetRef, candidateSHA string) string {
	payload := map[string]any{
		"action":                           actionID,
		"repository_key":                   repoKey,
		"expected_epoch":                   expectedEpoch,
		"sig_alg":                          sigAlg,
		"reason":                           reason,
		"has_unauthorized_rejected":        hasNegCtrl,
		"unauthorized_candidates_rejected": negCtrlVal,
		"probe_ref":                        probeRef,
		"target_ref":                       targetRef,
		"candidate_sha":                    candidateSHA,
	}
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func (s *Store) executeGoldenKeyMutation(
	ctx context.Context,
	in BuildInput,
	req MutationRequest,
	actionDesc *ActionDescriptor,
	paramDigest string,
) (MutationResponse, *PolicyError) {
	caller := in.Caller
	actionID := actionDesc.ActionID
	params := req.Parameters
	if params == nil {
		params = map[string]any{}
	}

	repoKey := stringParam(params, "repository_key")
	if repoKey == "" || !safeIdentifierRe.MatchString(repoKey) {
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusBadRequest,
			Code:            ErrCodeInvalidRequest,
			Message:         "A valid non-empty repository_key parameter is required for golden-key lifecycle actions.",
			GrantsReadiness: false,
		}
	}
	idempotencyKey := stringParam(params, "idempotency_key")
	if idempotencyKey == "" || !safeIdentifierRe.MatchString(idempotencyKey) {
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusBadRequest,
			Code:            ErrCodeInvalidRequest,
			Message:         "A valid non-empty idempotency_key parameter is required for golden-key lifecycle actions.",
			GrantsReadiness: false,
		}
	}
	expectedEpoch, hasExpectedEpoch := parseRequiredNonNegativeInt(params, "expected_epoch")
	if !hasExpectedEpoch {
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusBadRequest,
			Code:            ErrCodeInvalidRequest,
			Message:         "A non-negative integer expected_epoch parameter is required for golden-key CAS enforcement.",
			GrantsReadiness: false,
		}
	}

	rawSigAlg := stringParam(params, "sig_alg")
	normalizedSigAlg := ""
	if actionID == ActionIssueGoldenKey {
		if rawSigAlg == "" {
			normalizedSigAlg = GoldenKeySigAlgEd25519
		} else {
			parsed, ok := ParseGoldenKeySigAlg(rawSigAlg)
			if !ok {
				return MutationResponse{}, &PolicyError{
					HTTPStatus:      http.StatusBadRequest,
					Code:            ErrCodeGoldenKeyAlgorithmDowngrade,
					Message:         fmt.Sprintf("Unsupported or downgraded signature algorithm %q; allowed values are ed25519, ecdsa_p256_sha256, or ed25519+ml-dsa-65.", rawSigAlg),
					GrantsReadiness: false,
				}
			}
			normalizedSigAlg = parsed
		}
	} else if actionID == ActionRotateGoldenKey && rawSigAlg != "" {
		parsed, ok := ParseGoldenKeySigAlg(rawSigAlg)
		if !ok {
			return MutationResponse{}, &PolicyError{
				HTTPStatus:      http.StatusBadRequest,
				Code:            ErrCodeGoldenKeyAlgorithmDowngrade,
				Message:         fmt.Sprintf("Unsupported or downgraded signature algorithm %q; allowed values are ed25519, ecdsa_p256_sha256, or ed25519+ml-dsa-65.", rawSigAlg),
				GrantsReadiness: false,
			}
		}
		normalizedSigAlg = parsed
	}

	reason := nonEmpty(stringParam(params, "reason"), strings.TrimSpace(req.Reason))
	if actionID == ActionRevokeGoldenKey && reason == "" {
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusBadRequest,
			Code:            ErrCodeInvalidRequest,
			Message:         "A non-empty reason is required to revoke a golden key.",
			GrantsReadiness: false,
		}
	}

	var hasNegCtrl, negCtrlVal bool
	if rawNeg, exists := params["unauthorized_candidates_rejected"]; exists {
		if b, ok := rawNeg.(bool); ok {
			hasNegCtrl = true
			negCtrlVal = b
		}
	}
	probeRef := stringParam(params, "probe_ref")
	targetRef := stringParam(params, "target_ref")
	candidateSHA := stringParam(params, "candidate_sha")

	payloadDigest := computeGoldenKeyPayloadDigest(
		actionID, repoKey, expectedEpoch, normalizedSigAlg, reason,
		hasNegCtrl, negCtrlVal, probeRef, targetRef, candidateSHA,
	)

	idemKey := goldenKeyIdempotencyStoreKey(caller.OrgID, repoKey, idempotencyKey)
	storeKey := goldenKeyStoreKey(caller.OrgID, repoKey)

	// Fast-path idempotency check and precondition validation before any hosted delegation I/O.
	s.mu.Lock()
	if existing, exists := s.goldenKeyIdempotency[idemKey]; exists {
		if existing.ActionID == actionID && existing.PayloadDigest == payloadDigest {
			s.mu.Unlock()
			in.Caller.RepositoryKey = repoKey
			updatedProj := s.buildDomainProjection(ctx, DomainCloudKMSPQ, in)
			return MutationResponse{
				SchemaVersion:           MutationResultSchemaVersion,
				Status:                  "ok",
				DomainID:                DomainCloudKMSPQ,
				ActionID:                actionID,
				DelegationMode:          existing.DelegationMode,
				HostedOnlyUnavailable:   existing.HostedOnlyUnavailable,
				HostedSyncStatus:        existing.HostedSyncStatus,
				GrantsReadiness:         false,
				BypassesDecapodValidate: false,
				ZeroRepoWrites:          true,
				MutatesDecapodDir:       false,
				AuthorityBoundary:       AuthorityBoundary,
				Receipt:                 existing.Receipt,
				UpdatedDomain:           updatedProj,
			}, nil
		}
		rcpt := s.appendReceiptLocked(AuditReceipt{
			DomainID:               DomainCloudKMSPQ,
			ActionID:               actionID,
			ActorPrincipal:         caller.Principal,
			ActorRole:              caller.Role,
			ActorAAL:               caller.AAL,
			OrgID:                  caller.OrgID,
			RepoID:                 repoKey,
			Environment:            caller.Environment,
			Decision:               "denied",
			ErrorCode:              ErrCodeIdempotencyConflict,
			DelegationMode:         "denied",
			HostedSyncStatus:       "not_applicable",
			Summary:                fmt.Sprintf("Refused %s on %s: idempotency_key reused with differing payload.", actionID, repoKey),
			ParametersDigestSHA256: paramDigest,
		})
		s.mu.Unlock()
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusConflict,
			Code:            ErrCodeIdempotencyConflict,
			Message:         "Idempotency key was already committed with a different golden-key request payload.",
			GrantsReadiness: false,
			Receipt:         &rcpt,
		}
	}

	cur := s.goldenKeys[storeKey]
	if cur == nil {
		def := defaultGoldenKeyStatus(caller.OrgID, repoKey)
		cur = &def
	}
	if pe := s.validateGoldenKeyPreconditionsLocked(cur, actionID, expectedEpoch, normalizedSigAlg, hasNegCtrl, negCtrlVal); pe != nil {
		rcpt := s.appendReceiptLocked(AuditReceipt{
			DomainID:               DomainCloudKMSPQ,
			ActionID:               actionID,
			ActorPrincipal:         caller.Principal,
			ActorRole:              caller.Role,
			ActorAAL:               caller.AAL,
			OrgID:                  caller.OrgID,
			RepoID:                 repoKey,
			Environment:            caller.Environment,
			Decision:               "denied",
			ErrorCode:              pe.Code,
			DelegationMode:         "denied",
			HostedSyncStatus:       "not_applicable",
			Summary:                pe.Message,
			ParametersDigestSHA256: paramDigest,
		})
		s.mu.Unlock()
		pe.Receipt = &rcpt
		return MutationResponse{}, pe
	}

	// Pre-generate non-secret key material before locking commit when issuing or rotating.
	nextAlg := normalizedSigAlg
	if actionID == ActionRotateGoldenKey && nextAlg == "" {
		nextAlg = cur.SigAlg
	}
	nextEpoch := cur.ActiveEpoch + 1
	scopeID := cur.ScopeID
	s.mu.Unlock()

	var genKeyID, genFP, genPubB64 string
	if actionID == ActionIssueGoldenKey || actionID == ActionRotateGoldenKey {
		var genErr error
		genKeyID, genFP, genPubB64, genErr = generateNonSecretGoldenKeyMaterial(nextAlg, scopeID, nextEpoch)
		if genErr != nil {
			return MutationResponse{}, &PolicyError{
				HTTPStatus:      http.StatusInternalServerError,
				Code:            ErrCodeInvalidRequest,
				Message:         "Failed to generate non-secret golden-key public material.",
				GrantsReadiness: false,
			}
		}
	}

	delegationMode := "hosted_delegation_pending"
	hostedSyncStatus := AvailabilityHostedOnlyUnavailable
	hostedUnavailable := true
	summary := ""

	if s.hostedDelegator != nil && caller.HostedConnected {
		delSummary, err := s.hostedDelegator(ctx, DomainCloudKMSPQ, caller, req)
		if err != nil {
			rcpt := s.appendReceipt(AuditReceipt{
				DomainID:               DomainCloudKMSPQ,
				ActionID:               actionID,
				ActorPrincipal:         caller.Principal,
				ActorRole:              caller.Role,
				ActorAAL:               caller.AAL,
				OrgID:                  caller.OrgID,
				RepoID:                 repoKey,
				Environment:            caller.Environment,
				Decision:               "denied",
				ErrorCode:              ErrCodeHostedDelegationFailed,
				DelegationMode:         "hosted_control_plane_aal2",
				HostedSyncStatus:       "failed",
				Summary:                "Hosted golden-key AAL2 delegation failed.",
				ParametersDigestSHA256: paramDigest,
			})
			return MutationResponse{}, &PolicyError{
				HTTPStatus:      http.StatusBadGateway,
				Code:            ErrCodeHostedDelegationFailed,
				Message:         "Hosted control-plane AAL2 delegation failed.",
				GrantsReadiness: false,
				Receipt:         &rcpt,
			}
		}
		delegationMode = "hosted_control_plane_aal2"
		hostedSyncStatus = "delegated"
		hostedUnavailable = false
		summary = strings.TrimSpace(delSummary)
	}

	// Atomic commit under lock (re-checks idempotency and CAS to prevent concurrent races).
	s.mu.Lock()
	if existing, exists := s.goldenKeyIdempotency[idemKey]; exists {
		if existing.ActionID == actionID && existing.PayloadDigest == payloadDigest {
			s.mu.Unlock()
			in.Caller.RepositoryKey = repoKey
			updatedProj := s.buildDomainProjection(ctx, DomainCloudKMSPQ, in)
			return MutationResponse{
				SchemaVersion:           MutationResultSchemaVersion,
				Status:                  "ok",
				DomainID:                DomainCloudKMSPQ,
				ActionID:                actionID,
				DelegationMode:          existing.DelegationMode,
				HostedOnlyUnavailable:   existing.HostedOnlyUnavailable,
				HostedSyncStatus:        existing.HostedSyncStatus,
				GrantsReadiness:         false,
				BypassesDecapodValidate: false,
				ZeroRepoWrites:          true,
				MutatesDecapodDir:       false,
				AuthorityBoundary:       AuthorityBoundary,
				Receipt:                 existing.Receipt,
				UpdatedDomain:           updatedProj,
			}, nil
		}
		rcpt := s.appendReceiptLocked(AuditReceipt{
			DomainID:               DomainCloudKMSPQ,
			ActionID:               actionID,
			ActorPrincipal:         caller.Principal,
			ActorRole:              caller.Role,
			ActorAAL:               caller.AAL,
			OrgID:                  caller.OrgID,
			RepoID:                 repoKey,
			Environment:            caller.Environment,
			Decision:               "denied",
			ErrorCode:              ErrCodeIdempotencyConflict,
			DelegationMode:         "denied",
			HostedSyncStatus:       "not_applicable",
			Summary:                fmt.Sprintf("Refused %s on %s: idempotency_key reused with differing payload.", actionID, repoKey),
			ParametersDigestSHA256: paramDigest,
		})
		s.mu.Unlock()
		return MutationResponse{}, &PolicyError{
			HTTPStatus:      http.StatusConflict,
			Code:            ErrCodeIdempotencyConflict,
			Message:         "Idempotency key was already committed with a different golden-key request payload.",
			GrantsReadiness: false,
			Receipt:         &rcpt,
		}
	}

	cur = s.goldenKeys[storeKey]
	if cur == nil {
		def := defaultGoldenKeyStatus(caller.OrgID, repoKey)
		cur = &def
		s.goldenKeys[storeKey] = cur
	}
	if pe := s.validateGoldenKeyPreconditionsLocked(cur, actionID, expectedEpoch, normalizedSigAlg, hasNegCtrl, negCtrlVal); pe != nil {
		rcpt := s.appendReceiptLocked(AuditReceipt{
			DomainID:               DomainCloudKMSPQ,
			ActionID:               actionID,
			ActorPrincipal:         caller.Principal,
			ActorRole:              caller.Role,
			ActorAAL:               caller.AAL,
			OrgID:                  caller.OrgID,
			RepoID:                 repoKey,
			Environment:            caller.Environment,
			Decision:               "denied",
			ErrorCode:              pe.Code,
			DelegationMode:         "denied",
			HostedSyncStatus:       "not_applicable",
			Summary:                pe.Message,
			ParametersDigestSHA256: paramDigest,
		})
		s.mu.Unlock()
		pe.Receipt = &rcpt
		return MutationResponse{}, pe
	}

	nowISO := s.nowFn().UTC().Format(time.RFC3339)
	switch actionID {
	case ActionIssueGoldenKey:
		s.applyIssueGoldenKeyLocked(cur, caller, nextAlg, genKeyID, genFP, genPubB64, nowISO)
		if summary == "" {
			summary = fmt.Sprintf("Issued golden key epoch %d (%s) for %s; state is pending_target_verification.", cur.ActiveEpoch, cur.SigAlg, repoKey)
		}
	case ActionVerifyGoldenKeyTarget:
		s.applyVerifyGoldenKeyTargetLocked(cur, caller, probeRef, targetRef, candidateSHA, nowISO)
		if summary == "" {
			summary = fmt.Sprintf("Verified negative-control rejection for %s epoch %d; state transitioned to protected.", repoKey, cur.ActiveEpoch)
		}
	case ActionRotateGoldenKey:
		s.applyRotateGoldenKeyLocked(cur, caller, nextAlg, genKeyID, genFP, genPubB64, nowISO)
		if summary == "" {
			summary = fmt.Sprintf("Rotated golden key for %s to epoch %d (%s); prior epoch preserved as superseded.", repoKey, cur.ActiveEpoch, cur.SigAlg)
		}
	case ActionRevokeGoldenKey:
		s.applyRevokeGoldenKeyLocked(cur, caller, reason, nowISO)
		if summary == "" {
			summary = fmt.Sprintf("Revoked golden key epoch %d for %s (reason: %s).", cur.ActiveEpoch, repoKey, reason)
		}
	}

	rcpt := s.appendReceiptLocked(AuditReceipt{
		DomainID:               DomainCloudKMSPQ,
		ActionID:               actionID,
		ActorPrincipal:         caller.Principal,
		ActorRole:              caller.Role,
		ActorAAL:               caller.AAL,
		OrgID:                  caller.OrgID,
		RepoID:                 repoKey,
		Environment:            caller.Environment,
		Decision:               "allowed",
		DelegationMode:         delegationMode,
		HostedSyncStatus:       hostedSyncStatus,
		Summary:                summary,
		ParametersDigestSHA256: paramDigest,
	})

	s.goldenKeyIdempotency[idemKey] = goldenKeyIdempotencyEntry{
		ActionID:              actionID,
		PayloadDigest:         payloadDigest,
		DelegationMode:        delegationMode,
		HostedOnlyUnavailable: hostedUnavailable,
		HostedSyncStatus:      hostedSyncStatus,
		Receipt:               rcpt,
	}
	s.mu.Unlock()

	in.Caller.RepositoryKey = repoKey
	updatedProj := s.buildDomainProjection(ctx, DomainCloudKMSPQ, in)
	return MutationResponse{
		SchemaVersion:           MutationResultSchemaVersion,
		Status:                  "ok",
		DomainID:                DomainCloudKMSPQ,
		ActionID:                actionID,
		DelegationMode:          delegationMode,
		HostedOnlyUnavailable:   hostedUnavailable,
		HostedSyncStatus:        hostedSyncStatus,
		GrantsReadiness:         false,
		BypassesDecapodValidate: false,
		ZeroRepoWrites:          true,
		MutatesDecapodDir:       false,
		AuthorityBoundary:       AuthorityBoundary,
		Receipt:                 rcpt,
		UpdatedDomain:           updatedProj,
	}, nil
}

func (s *Store) validateGoldenKeyPreconditionsLocked(
	cur *GoldenKeyStatus,
	actionID string,
	expectedEpoch int,
	requestedAlg string,
	hasNegCtrl bool,
	negCtrlVal bool,
) *PolicyError {
	minPolicyAlg := ""
	if ov := s.domainOverrides[DomainCloudKMSPQ]; ov != nil {
		if rawFloor, ok := ov["min_sig_alg"].(string); ok {
			if parsed, valid := ParseGoldenKeySigAlg(rawFloor); valid {
				minPolicyAlg = parsed
			}
		}
	}

	switch actionID {
	case ActionIssueGoldenKey:
		if cur.ProtectionState == GoldenKeyStateRevoked {
			return &PolicyError{
				HTTPStatus:      http.StatusConflict,
				Code:            ErrCodeGoldenKeyRevoked,
				Message:         "Golden key for this repository is revoked and cannot be re-issued at epoch 0.",
				GrantsReadiness: false,
			}
		}
		if cur.ProtectionState == GoldenKeyStateSuspended {
			return &PolicyError{
				HTTPStatus:      http.StatusConflict,
				Code:            ErrCodeGoldenKeySuspended,
				Message:         "Golden key for this repository is suspended.",
				GrantsReadiness: false,
			}
		}
		if expectedEpoch != 0 || cur.ActiveEpoch != 0 || cur.ProtectionState != GoldenKeyStateNotConfigured {
			return &PolicyError{
				HTTPStatus:      http.StatusConflict,
				Code:            ErrCodeEpochConflict,
				Message:         fmt.Sprintf("CAS epoch mismatch: issue_golden_key requires expected_epoch=0 on not_configured state (got expected_epoch=%d, active_epoch=%d, state=%s).", expectedEpoch, cur.ActiveEpoch, cur.ProtectionState),
				GrantsReadiness: false,
			}
		}
		if minPolicyAlg != "" && goldenKeySigAlgRank(requestedAlg) < goldenKeySigAlgRank(minPolicyAlg) {
			return &PolicyError{
				HTTPStatus:      http.StatusBadRequest,
				Code:            ErrCodeGoldenKeyAlgorithmDowngrade,
				Message:         fmt.Sprintf("Signature algorithm %q downgrades below configured domain minimum %q.", requestedAlg, minPolicyAlg),
				GrantsReadiness: false,
			}
		}
		return nil

	case ActionRotateGoldenKey:
		if cur.ProtectionState == GoldenKeyStateRevoked {
			return &PolicyError{
				HTTPStatus:      http.StatusConflict,
				Code:            ErrCodeGoldenKeyRevoked,
				Message:         "Cannot rotate a revoked golden key.",
				GrantsReadiness: false,
			}
		}
		if cur.ProtectionState == GoldenKeyStateSuspended {
			return &PolicyError{
				HTTPStatus:      http.StatusConflict,
				Code:            ErrCodeGoldenKeySuspended,
				Message:         "Cannot rotate a suspended golden key.",
				GrantsReadiness: false,
			}
		}
		if cur.ActiveEpoch == 0 || cur.ProtectionState == GoldenKeyStateNotConfigured || expectedEpoch != cur.ActiveEpoch {
			return &PolicyError{
				HTTPStatus:      http.StatusConflict,
				Code:            ErrCodeEpochConflict,
				Message:         fmt.Sprintf("CAS epoch mismatch: expected_epoch=%d does not match active_epoch=%d.", expectedEpoch, cur.ActiveEpoch),
				GrantsReadiness: false,
			}
		}
		effectiveNextAlg := requestedAlg
		if effectiveNextAlg == "" {
			effectiveNextAlg = cur.SigAlg
		}
		if goldenKeySigAlgRank(effectiveNextAlg) < goldenKeySigAlgRank(cur.SigAlg) {
			return &PolicyError{
				HTTPStatus:      http.StatusBadRequest,
				Code:            ErrCodeGoldenKeyAlgorithmDowngrade,
				Message:         fmt.Sprintf("Refused signature algorithm downgrade from %q to %q during key rotation.", cur.SigAlg, effectiveNextAlg),
				GrantsReadiness: false,
			}
		}
		if minPolicyAlg != "" && goldenKeySigAlgRank(effectiveNextAlg) < goldenKeySigAlgRank(minPolicyAlg) {
			return &PolicyError{
				HTTPStatus:      http.StatusBadRequest,
				Code:            ErrCodeGoldenKeyAlgorithmDowngrade,
				Message:         fmt.Sprintf("Signature algorithm %q downgrades below configured domain minimum %q.", effectiveNextAlg, minPolicyAlg),
				GrantsReadiness: false,
			}
		}
		return nil

	case ActionRevokeGoldenKey:
		if cur.ProtectionState == GoldenKeyStateRevoked {
			return &PolicyError{
				HTTPStatus:      http.StatusConflict,
				Code:            ErrCodeGoldenKeyRevoked,
				Message:         "Golden key is already revoked.",
				GrantsReadiness: false,
			}
		}
		if cur.ActiveEpoch == 0 || cur.ProtectionState == GoldenKeyStateNotConfigured || expectedEpoch != cur.ActiveEpoch {
			return &PolicyError{
				HTTPStatus:      http.StatusConflict,
				Code:            ErrCodeEpochConflict,
				Message:         fmt.Sprintf("CAS epoch mismatch: expected_epoch=%d does not match active_epoch=%d.", expectedEpoch, cur.ActiveEpoch),
				GrantsReadiness: false,
			}
		}
		return nil

	case ActionVerifyGoldenKeyTarget:
		if cur.ProtectionState == GoldenKeyStateRevoked {
			return &PolicyError{
				HTTPStatus:      http.StatusConflict,
				Code:            ErrCodeGoldenKeyRevoked,
				Message:         "Cannot verify target for a revoked golden key.",
				GrantsReadiness: false,
			}
		}
		if cur.ProtectionState == GoldenKeyStateSuspended {
			return &PolicyError{
				HTTPStatus:      http.StatusConflict,
				Code:            ErrCodeGoldenKeySuspended,
				Message:         "Cannot verify target for a suspended golden key.",
				GrantsReadiness: false,
			}
		}
		if cur.ActiveEpoch == 0 || cur.ProtectionState == GoldenKeyStateNotConfigured || expectedEpoch != cur.ActiveEpoch {
			return &PolicyError{
				HTTPStatus:      http.StatusConflict,
				Code:            ErrCodeEpochConflict,
				Message:         fmt.Sprintf("CAS epoch mismatch: expected_epoch=%d does not match active_epoch=%d.", expectedEpoch, cur.ActiveEpoch),
				GrantsReadiness: false,
			}
		}
		if cur.ProtectionState != GoldenKeyStatePendingTargetVerification {
			return &PolicyError{
				HTTPStatus:      http.StatusConflict,
				Code:            ErrCodeTargetVerificationFailed,
				Message:         fmt.Sprintf("Target verification requires pending_target_verification state (current state is %q).", cur.ProtectionState),
				GrantsReadiness: false,
			}
		}
		if !hasNegCtrl || !negCtrlVal {
			return &PolicyError{
				HTTPStatus:      http.StatusPreconditionFailed,
				Code:            ErrCodeTargetVerificationFailed,
				Message:         "Observed negative-control verification did not report unauthorized candidates rejected (unauthorized_candidates_rejected must be true); repository remains pending_target_verification.",
				GrantsReadiness: false,
			}
		}
		return nil
	}

	return &PolicyError{
		HTTPStatus:      http.StatusBadRequest,
		Code:            ErrCodeUnknownAction,
		Message:         fmt.Sprintf("Unsupported golden-key action %q.", actionID),
		GrantsReadiness: false,
	}
}

func (s *Store) applyIssueGoldenKeyLocked(cur *GoldenKeyStatus, caller CallerContext, sigAlg, keyID, fp, pubB64, nowISO string) {
	cur.ActiveEpoch = 1
	cur.ProtectionState = GoldenKeyStatePendingTargetVerification
	cur.KeyID = keyID
	cur.SigAlg = sigAlg
	cur.PublicKeyFingerprint = fp
	cur.PublicKeyB64 = pubB64
	cur.TargetVerifiedAt = ""
	cur.LastVerifiedAdmission = nil
	cur.EpochHistory = append(cur.EpochHistory, GoldenKeyEpochRecord{
		Epoch:                1,
		KeyID:                keyID,
		SigAlg:               sigAlg,
		PublicKeyFingerprint: fp,
		PublicKeyB64:         pubB64,
		Status:               "active",
		IssuedAt:             nowISO,
		IssuedBy:             caller.Principal,
	})
}

func (s *Store) applyVerifyGoldenKeyTargetLocked(cur *GoldenKeyStatus, caller CallerContext, probeRef, targetRef, candidateSHA, nowISO string) {
	cur.ProtectionState = GoldenKeyStateProtected
	cur.TargetVerifiedAt = nowISO
	cur.LastVerifiedAdmission = &GoldenKeyAdmissionRecord{
		Epoch:                          cur.ActiveEpoch,
		KeyID:                          cur.KeyID,
		SigAlg:                         cur.SigAlg,
		PublicKeyFingerprint:           cur.PublicKeyFingerprint,
		VerifiedAt:                     nowISO,
		VerifiedBy:                     caller.Principal,
		UnauthorizedCandidatesRejected: true,
		ProbeRef:                       probeRef,
		TargetRef:                      targetRef,
		CandidateSHA:                   candidateSHA,
	}
	for i := range cur.EpochHistory {
		if cur.EpochHistory[i].Epoch == cur.ActiveEpoch {
			cur.EpochHistory[i].TargetVerifiedAt = nowISO
		}
	}
}

func (s *Store) applyRotateGoldenKeyLocked(cur *GoldenKeyStatus, caller CallerContext, sigAlg, keyID, fp, pubB64, nowISO string) {
	for i := range cur.EpochHistory {
		if cur.EpochHistory[i].Epoch == cur.ActiveEpoch && cur.EpochHistory[i].Status == "active" {
			cur.EpochHistory[i].Status = "superseded"
			cur.EpochHistory[i].SupersededAt = nowISO
		}
	}
	nextEpoch := cur.ActiveEpoch + 1
	cur.ActiveEpoch = nextEpoch
	cur.KeyID = keyID
	cur.SigAlg = sigAlg
	cur.PublicKeyFingerprint = fp
	cur.PublicKeyB64 = pubB64
	cur.EpochHistory = append(cur.EpochHistory, GoldenKeyEpochRecord{
		Epoch:                nextEpoch,
		KeyID:                keyID,
		SigAlg:               sigAlg,
		PublicKeyFingerprint: fp,
		PublicKeyB64:         pubB64,
		Status:               "active",
		IssuedAt:             nowISO,
		IssuedBy:             caller.Principal,
	})
}

func (s *Store) applyRevokeGoldenKeyLocked(cur *GoldenKeyStatus, caller CallerContext, reason, nowISO string) {
	cur.ProtectionState = GoldenKeyStateRevoked
	for i := range cur.EpochHistory {
		if cur.EpochHistory[i].Epoch == cur.ActiveEpoch && cur.EpochHistory[i].Status == "active" {
			cur.EpochHistory[i].Status = "revoked"
			cur.EpochHistory[i].RevokedAt = nowISO
			cur.EpochHistory[i].RevokedBy = caller.Principal
			cur.EpochHistory[i].RevokeReason = reason
		}
	}
}
