import { copyTextWithFallback, createMachinedCopyBar } from './morphogenesis/workspace_substrate.js';

const PROVIDER_PRESETS = [
  { id: 'ollama', label: 'Ollama', baseUrl: 'http://127.0.0.1:11434/v1' },
  { id: 'nvidia_nim', label: 'NVIDIA NIM', baseUrl: 'https://integrate.api.nvidia.com/v1' },
  { id: 'openai', label: 'OpenAI', baseUrl: 'https://api.openai.com/v1' },
  { id: 'openrouter', label: 'OpenRouter', baseUrl: 'https://openrouter.ai/api/v1' },
  { id: 'custom', label: 'Custom endpoint', baseUrl: '' },
];
const MODEL_CATALOG_SCHEMA = 'pincher.model_catalog.v1';
const PINCHER_HOST_SCHEMA = 'pincher.host.v1';
export const GOVERNANCE_MODEL = 'session_native_autonomous';
export const AUTONOMOUS_GOVERNANCE_STATES = Object.freeze([
  'autonomous_remediation',
  'evidence_pending',
  'rejected_or_blocked',
  'external_blocker',
  'verified_completion',
]);
const PROVIDER_FAILURES = new Map([
  ['auth_required', 'The provider needs a valid credential.'],
  ['model_unavailable', 'The provider could not list available models.'],
  ['rate_limited', 'The provider is rate limiting model discovery.'],
  ['quota_exhausted', 'The provider reports its quota is exhausted.'],
  ['timeout', 'The provider did not respond in time.'],
  ['capability_mismatch', 'The provider configuration does not support this request.'],
  ['invalid_output', 'The provider returned an invalid catalog.'],
  ['model_catalog_unsupported', 'This Pincher release does not support model discovery.'],
  ['provider_configuration_changed', 'Provider settings changed. Reopen the settings and discover models again.'],
  ['provider_key_replacement_required', 'Enter a credential for the new endpoint or start a Pincher session without the previous credential.'],
]);

function egressLabel(scope) {
  if (scope === 'local_only') return 'Local loopback';
  if (scope === 'hosted') return 'Hosted provider';
  return '';
}

function createEl(doc, tag, className, text) {
  const node = doc.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined && text !== null) node.textContent = String(text);
  return node;
}

function clearNode(node) {
  while (node.firstChild) {
    node.removeChild(node.firstChild);
  }
}

function truncate(str, max) {
  const s = String(str || '');
  return s.length <= max ? s : s.slice(0, max - 1) + '…';
}

function escapeRegExpLiteral(str) {
  return String(str || '').replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

export function redactAmnionSensitiveText(input, { apiKey = '', promptText = '', token = '' } = {}) {
  let out = String(input ?? '');
  if (!out) return '';
  out = out.replace(/<[^>]{1,200}>/g, ' ').replace(/\s+/g, ' ').trim();

  for (const [secret, replacement] of [
    [apiKey, '[REDACTED_CREDENTIAL]'],
    [token, '[REDACTED_TOKEN]'],
    [promptText, '[REDACTED_PROMPT]'],
  ]) {
    const trimmed = String(secret || '').trim();
    if (trimmed.length >= 4) {
      out = out.replace(new RegExp(escapeRegExpLiteral(trimmed), 'gi'), replacement);
    }
  }

  out = out
    .replace(/\b(Bearer|Basic)\s+[A-Za-z0-9._~+/=-]{4,}/gi, '$1 [REDACTED]')
    .replace(/\b(X-Amnion-Token|Authorization)\s*[:=]\s*[^\s,;]+/gi, '$1: [REDACTED]')
    .replace(/\b(?:nvapi|sk-(?:proj-|ant-|or-v1-|live-|test-)?|gh[pousr]_|github_pat_|AIza|xox[baprs]-)[A-Za-z0-9._-]{6,}\b/g, '[REDACTED_KEY]')
    .replace(/\b(api[_-]?key|access[_-]?token|refresh[_-]?token|session[_-]?token|secret|password)\s*[:=]\s*["']?[^\s"',;}{]+["']?/gi, '$1=[REDACTED]')
    .replace(/"(?:prompt|user_prompt|raw_prompt|input_prompt)"\s*:\s*"[^"]*"/gi, '"prompt":"[REDACTED_PROMPT]"');

  return out.length > 260 ? out.slice(0, 257) + '...' : out;
}

function normalizeStatusKey(raw) {
  const s = String(raw || '').toLowerCase().trim().replace(/[\s-]+/g, '_');
  if (s === 'autonomous_remediation' || s === 'auto_remediation' || s === 'automated_remediation' || s === 'remediating' || s === 'contract_transition' || s === 'autonomous_repair' || s === 'autonomous_work_in_progress' || s === 'autonomous_repair_possible') return 'autonomous_remediation';
  if (s === 'needs_decision' || s === 'awaiting_decision' || s === 'awaiting_approval' || s === 'awaiting_cloud_consent' || s === 'approval_required' || s === 'waiting_human' || s === 'webauthn_required' || s === 'passkey_required' || s === 'touch_id_required') return 'autonomous_remediation';
  if (s === 'evidence_pending' || s === 'verification_pending' || s === 'proof_pending' || s === 'checks_running' || s === 'validation_running') return 'evidence_pending';
  if (s === 'external_blocker' || s === 'external_prerequisite' || s === 'external_access_denied' || s === 'missing_credentials' || s === 'credentials_missing' || s === 'auth_required' || s === 'cloud_auth_required' || s === 'host_service_unavailable' || s === 'service_unavailable' || s === 'provider_unavailable' || s === 'runtime_unavailable' || s === 'authority_unavailable' || s === 'network_unavailable' || s === 'disconnected' || s === 'external_effect_unknown' || s === 'quota_exhausted' || s === 'rate_limited') return 'external_blocker';
  if (s === 'rejected_or_blocked' || s === 'rejected' || s === 'denied' || s === 'policy_violation' || s === 'policy_denied' || s === 'invalid_candidate' || s === 'contract_weakening_rejected' || s === 'accepted_base_verifier_failed' || s === 'revoked' || s === 'authority_denied') return 'rejected_or_blocked';
  if (s === 'verified_completion' || s === 'verified_delivery') return 'verified_completion';
  if (s === 'blocked' || s === 'halted') return 'blocked';
  if (s === 'validation_failed' || s === 'failed' || s === 'proof_failed') return 'validation_failed';
  if (s === 'interrupted' || s === 'cancelled' || s === 'canceled' || s === 'paused') return 'interrupted';
  if (s === 'pr_ready' || s === 'ready' || s === 'verified' || s === 'readiness_reported') return 'readiness_reported';
  if (s === 'completed' || s === 'done') return 'completed';
  if (s === 'working' || s === 'active' || s === 'running' || s === 'in_progress') return 'working';
  if (s === 'created' || s === 'verifying' || s === 'handed_off') return s;
  return 'unknown';
}

function isSyntheticReceiptId(id) {
  const s = String(id || '').trim().toLowerCase();
  if (!s) return false;
  for (const bad of ['synthetic', 'fake', 'forged', 'mock', 'placeholder', 'spoof', 'unverified', 'declared_only']) {
    if (s.startsWith(bad) || s.includes(':' + bad) || s.includes('_' + bad) || s.includes('-' + bad)) {
      return true;
    }
  }
  return false;
}

function isRetiredCustodyState(state) {
  const s = String(state || '').trim().toLowerCase();
  return s === 'expired' || s === 'released' || s === 'retired' || s === 'superseded' || s === 'revoked';
}

function isReadinessStatus(raw) {
  const s = String(raw || '').toLowerCase().trim().replace(/[\s-]+/g, '_');
  return s === 'pr_ready' || s === 'ready' || s === 'verified' || s === 'readiness_reported';
}

function isReceiptRevokedOrDenied(vr) {
  if (!vr || typeof vr !== 'object') return false;
  if (vr.revoked === true || vr.denied === true) return true;
  const st = String(vr.status || vr.state || vr.verdict || '').toLowerCase().trim().replace(/[\s-]+/g, '_');
  return ['revoked', 'receipt_revoked', 'denied', 'rejected', 'failed', 'policy_denied'].includes(st);
}



export function isCanonicalVerifiedCompletionReceipt(receipt, run, nowMs = Date.now()) {
  if (!receipt || typeof receipt !== 'object') return false;
  if (receipt.authenticated === false || receipt.spoofed === true) return false;
  if (isReceiptRevokedOrDenied(receipt)) return false;
  if (receipt.stale === true || receipt.expired === true) return false;
  if (receipt.required_checks_passed === false || Number(receipt.failed_required_checks || 0) > 0) return false;
  if (isRetiredCustodyState(receipt.custody_state)) return false;
  const st = String(receipt.status || receipt.state || receipt.verdict || '').toLowerCase().trim().replace(/[\s-]+/g, '_');
  if (['expired', 'stale', 'unconfirmed', 'pending', 'running'].includes(st)) return false;
  const app = String(receipt.applicability || '').toLowerCase().trim();
  if (['historical_stale_head', 'stale', 'approval_only', 'unknown_binding'].includes(app)) return false;
  const freshness = String(receipt.freshness || '').toLowerCase().trim();
  if (freshness === 'stale') return false;
  if (receipt.expires_at) {
    const exp = Date.parse(String(receipt.expires_at));
    if (!Number.isFinite(exp) || exp <= nowMs) return false;
  }
  const src = String(receipt.source_type || receipt.issuer || receipt.authority_source || '').toLowerCase().trim();
  if (src !== 'decapod' && receipt.canonical !== true) return false;
  if (receipt.verified !== true || receipt.publication_ready !== true) return false;
  const receiptId = String(receipt.receipt_id || receipt.validation_id || receipt.id || '').trim();
  const candSha = String(receipt.candidate_sha || receipt.head_sha || '').trim();
  if (!receiptId || isSyntheticReceiptId(receiptId) || !candSha) return false;
  const runSha = String((run && (run.commit_sha || run.head_sha)) || '').trim();
  if (!runSha || candSha.toLowerCase() !== runSha.toLowerCase()) return false;
  const recRepo = String(receipt.repo_id || receipt.target_repo || receipt.repo || '').trim();
  const runRepoId = String((run && run.repo_id) || '').trim();
  const runRepo = String((run && run.repo) || '').trim();
  if (recRepo && (runRepoId || runRepo) &&
      recRepo.toLowerCase() !== runRepoId.toLowerCase() &&
      recRepo.toLowerCase() !== runRepo.toLowerCase()) {
    return false;
  }
  return true;
}



export function isCanonicalPrReadyReceipt(eventObj, payload, run, nowMs = Date.now()) {
  const src = String((eventObj && eventObj.source_type) || '').trim().toLowerCase();
  if (src !== 'decapod') return false;
  if (eventObj?.authenticated === false || eventObj?.spoofed === true) return false;
  const vr = (payload && payload.validation_receipt && typeof payload.validation_receipt === 'object')
    ? payload.validation_receipt
    : (eventObj && eventObj.validation_receipt && typeof eventObj.validation_receipt === 'object' ? eventObj.validation_receipt : null);
  if (!vr) return false;
  if (vr.authenticated === false || vr.spoofed === true) return false;
  if (isReceiptRevokedOrDenied(vr) || vr.stale === true || vr.expired === true) return false;
  if (vr.expires_at) {
    const exp = Date.parse(String(vr.expires_at));
    if (!Number.isFinite(exp) || exp <= nowMs) return false;
  }
  if (vr.verified !== true || vr.publication_ready !== true) return false;
  if (vr.required_checks_passed === false || Number(vr.failed_required_checks || 0) > 0) return false;
  if (isRetiredCustodyState(vr.custody_state)) return false;
  const receiptId = String(vr.receipt_id || vr.validation_id || '').trim();
  const candSha = String(vr.candidate_sha || vr.head_sha || '').trim();
  if (!receiptId || isSyntheticReceiptId(receiptId) || !candSha) return false;
  if (run && typeof run === 'object') {
    const runSha = String(run.commit_sha || '').trim();
    if (!runSha || candSha.toLowerCase() !== runSha.toLowerCase()) return false;
    const vrTree = String(vr.tree_sha || '').trim();
    const runTree = String(run.tree_sha || '').trim();
    if (vrTree && runTree && vrTree.toLowerCase() !== runTree.toLowerCase()) return false;
    const vrBase = String(vr.base_sha || '').trim();
    const runBase = String(run.base_sha || '').trim();
    if (vrBase && runBase && vrBase.toLowerCase() !== runBase.toLowerCase()) return false;
    const vrPolicy = String(vr.policy_revision || '').trim();
    const runPolicy = String(run.policy_revision || '').trim();
    if (vrPolicy && runPolicy && vrPolicy !== runPolicy) return false;
    const vrRepo = String(vr.repo || vr.repo_id || vr.repo_scope || '').trim();
    const runRepo = String(run.repo || run.repo_id || '').trim();
    if (vrRepo && runRepo && vrRepo.toLowerCase() !== runRepo.toLowerCase()) return false;
    const vrTask = String(vr.task_id || vr.todo_id || '').trim();
    const runTask = String(run.task_id || '').trim();
    if (vrTask && runTask && vrTask !== runTask) return false;
  }
  return true;
}



export function isCanonicalDecisionConfirmed(receipt, pendingDecision) {
  if (!receipt) return false;
  if (typeof receipt === 'string') {
    return receipt.trim().toLowerCase() === 'decapod_confirmed';
  }
  if (typeof receipt === 'object') {
    if (receipt.source_type && String(receipt.source_type).trim().toLowerCase() !== 'decapod') return false;
    if (receipt.authenticated === false || receipt.spoofed === true) return false;
    const status = String(receipt.status || receipt.state || receipt.code || '').trim().toLowerCase();
    const receiptId = String(receipt.receipt_id || receipt.id || '').trim();
    if (status !== 'decapod_confirmed' || !receiptId || isSyntheticReceiptId(receiptId)) return false;
    if (pendingDecision) {
      const wantId = String(pendingDecision.decision_id || pendingDecision.id || '').trim();
      const gotId = String(receipt.decision_id || '').trim();
      if (wantId && (!gotId || wantId !== gotId)) return false;
      const wantCand = String(pendingDecision.candidate_sha || '').trim();
      const gotCand = String(receipt.candidate_sha || receipt.subject_rev || '').trim();
      if (wantCand && gotCand && wantCand.toLowerCase() !== gotCand.toLowerCase()) return false;
      const wantRepo = String(pendingDecision.target_repo || '').trim();
      const gotRepo = String(receipt.target_repo || receipt.repo || '').trim();
      if (wantRepo && gotRepo && wantRepo.toLowerCase() !== gotRepo.toLowerCase()) return false;
    }
    return true;
  }
  return false;
}

export function governanceStateMeta(stateKey) {
  switch (String(stateKey || '').toLowerCase().trim()) {
    case 'autonomous_remediation':
      return {
        key: 'autonomous_remediation',
        label: 'Autonomous Remediation',
        cue: '↻',
        tone: 'sky',
        attention: '',
        description: 'Active Decapod session is reconciling in-scope engineering or contract transitions autonomously without mandatory approval prompts.',
      };
    case 'evidence_pending':
      return {
        key: 'evidence_pending',
        label: 'Evidence Pending',
        cue: '◇',
        tone: 'sky',
        attention: '',
        description: 'Authoritative checks and proofs are in progress; completion waits on an independently verified exact-candidate canonical receipt.',
      };
    case 'rejected_or_blocked':
      return {
        key: 'rejected_or_blocked',
        label: 'Rejected / Blocked',
        cue: '✕',
        tone: 'rose',
        attention: 'rose',
        description: 'Kernel-adjudicated denial, policy violation, validation failure, or invalid candidate.',
      };
    case 'external_blocker':
      return {
        key: 'external_blocker',
        label: 'External Blocker',
        cue: '⊘',
        tone: 'amber',
        attention: 'amber',
        description: 'Genuine external prerequisite (missing credentials, external access denial, or unavailable host service). Observed truthfully without mandatory Decapod approval UI.',
      };
    case 'verified_completion':
      return {
        key: 'verified_completion',
        label: 'Verified Completion',
        cue: '✓',
        tone: 'emerald',
        attention: '',
        description: 'Independently verified exact-candidate canonical Decapod receipt readback.',
      };
    default:
      return {
        key: 'evidence_pending',
        label: 'Evidence Pending',
        cue: '◇',
        tone: 'sky',
        attention: '',
        description: 'Awaiting canonical kernel observation and proof readback.',
      };
  }
}

function detectExternalBlockerInfo(run) {
  if (!run || typeof run !== 'object') return null;
  if (run.external_blocker && typeof run.external_blocker === 'object') {
    const ext = run.external_blocker;
    const category = String(ext.category || ext.kind || ext.code || 'external_prerequisite').toLowerCase().trim().replace(/[\s-]+/g, '_');
    const reason = String(ext.message || ext.reason || ext.detail || ext.summary || 'Blocked on a genuine external prerequisite outside Decapod session authority.');
    return { category, reason, host: String(ext.host || ext.service || '') };
  }
  const blockerKind = String(run.blocker_kind || run.blocker_type || '').toLowerCase().trim();
  const tokens = [
    String(run.status || run.state || ''),
    String(run.blocker_code || run.error_code || run.code || run.degraded_code || ''),
    String(run.category || ''),
  ].map((t) => t.toLowerCase().trim().replace(/[\s-]+/g, '_'));
  const extSet = new Set([
    'external_blocker', 'external_prerequisite', 'external_access_denied',
    'missing_credentials', 'credentials_missing', 'auth_required', 'cloud_auth_required',
    'host_service_unavailable', 'service_unavailable', 'provider_unavailable',
    'runtime_unavailable', 'authority_unavailable', 'network_unavailable',
    'disconnected', 'external_effect_unknown', 'quota_exhausted', 'rate_limited',
  ]);
  const hit = tokens.find((t) => extSet.has(t));
  if (blockerKind === 'external' || hit) {
    const category = hit || String(run.blocker_code || run.code || 'external_prerequisite').toLowerCase().trim();
    const fallback = category.includes('credential') || category.includes('auth')
      ? 'Missing external credentials required by an external host or service.'
      : (category.includes('access_denied')
        ? 'External access was denied by the upstream host or provider.'
        : 'Required external host or runtime service is currently unavailable.');
    return {
      category,
      reason: String(run.blocker_reason || run.degraded_reason || run.error_message || run.reason || fallback),
      host: String(run.external_host || run.service || ''),
    };
  }
  return null;
}

export function classifyRunGovernanceState(run, nowMs = Date.now()) {
  if (!run || typeof run !== 'object') {
    return {
      state: 'evidence_pending',
      label: governanceStateMeta('evidence_pending').label,
      reason: 'No runtime observation available yet.',
      mandatory_approval_required: false,
      ceremony_suppressed: false,
      external_prerequisite: false,
      external_category: '',
      receipt_verified: false,
      receipt_id: '',
      candidate_sha: '',
    };
  }

  const commitSha = String(run.commit_sha || run.head_sha || '').trim();
  const receiptObj = (run.validation_receipt && typeof run.validation_receipt === 'object')
    ? run.validation_receipt
    : ((run.canonical_receipt && typeof run.canonical_receipt === 'object')
      ? run.canonical_receipt
      : ((run.delivery_receipt && typeof run.delivery_receipt === 'object') ? run.delivery_receipt : null));


  if (receiptObj) {
    const receiptId = String(receiptObj.receipt_id || receiptObj.validation_id || receiptObj.id || '').trim();
    const candSha = String(receiptObj.candidate_sha || receiptObj.head_sha || '').trim();
    if (isReceiptRevokedOrDenied(receiptObj)) {
      return {
        state: 'rejected_or_blocked',
        label: governanceStateMeta('rejected_or_blocked').label,
        reason: String(receiptObj.reason || 'Canonical receipt was revoked or denied by Decapod kernel adjudication.'),
        mandatory_approval_required: false,
        ceremony_suppressed: false,
        external_prerequisite: false,
        external_category: '',
        receipt_verified: false,
        receipt_id: receiptId,
        candidate_sha: candSha || commitSha,
      };
    }
    if (isCanonicalVerifiedCompletionReceipt(receiptObj, run, nowMs)) {
      return {
        state: 'verified_completion',
        label: governanceStateMeta('verified_completion').label,
        reason: 'Independently verified exact-candidate canonical Decapod receipt.',
        mandatory_approval_required: false,
        ceremony_suppressed: false,
        external_prerequisite: false,
        external_category: '',
        receipt_verified: true,
        receipt_id: receiptId,
        candidate_sha: candSha,
        authority_basis: String(receiptObj.authority_basis || 'decapod_canonical_validation'),
        canonical_ack_sha256: String(receiptObj.canonical_ack_sha256 || receiptObj.receipt_sha256 || ''),
      };
    }
    const mismatchReason = (candSha && commitSha && candSha.toLowerCase() !== commitSha.toLowerCase())
      ? 'Observed receipt targets a different candidate SHA; awaiting verification for the current candidate.'
      : (receiptObj.stale === true || String(receiptObj.freshness || '').toLowerCase() === 'stale' || String(receiptObj.applicability || '').toLowerCase() === 'historical_stale_head')
        ? 'Observed receipt is stale and cannot promote to verified completion.'
        : (receiptObj.expired === true || (receiptObj.expires_at && (!Number.isFinite(Date.parse(String(receiptObj.expires_at))) || Date.parse(String(receiptObj.expires_at)) <= nowMs)))
          ? 'Observed receipt has expired and requires fresh candidate verification.'
          : 'Observed receipt does not yet satisfy exact-candidate canonical Decapod verification.';
    return {
      state: 'evidence_pending',
      label: governanceStateMeta('evidence_pending').label,
      reason: mismatchReason,
      mandatory_approval_required: false,
      ceremony_suppressed: false,
      external_prerequisite: false,
      external_category: '',
      receipt_verified: false,
      receipt_id: receiptId,
      candidate_sha: candSha || commitSha,
    };
  }


  const ext = detectExternalBlockerInfo(run);
  if (ext) {
    return {
      state: 'external_blocker',
      label: governanceStateMeta('external_blocker').label,
      reason: ext.reason,
      mandatory_approval_required: false,
      ceremony_suppressed: false,
      external_prerequisite: true,
      external_category: ext.category,
      external_host: ext.host,
      receipt_verified: false,
      receipt_id: '',
      candidate_sha: commitSha,
    };
  }

  const bridgeState = (run.governance_state && typeof run.governance_state === 'object') ? run.governance_state : null;
  const rawToken = String((bridgeState && bridgeState.state) || run.governance_state_hint || run.autonomous_state || run.status || run.state || '')
    .toLowerCase().trim().replace(/[\s-]+/g, '_');


  if (['rejected_or_blocked', 'rejected', 'denied', 'blocked', 'halted', 'policy_violation', 'policy_denied', 'invalid_candidate', 'validation_failed', 'failed', 'proof_failed', 'contract_weakening_rejected', 'accepted_base_verifier_failed', 'revoked', 'authority_denied'].includes(rawToken)) {
    return {
      state: 'rejected_or_blocked',
      label: governanceStateMeta('rejected_or_blocked').label,
      reason: String((bridgeState && bridgeState.reason) || run.blocker_reason || run.denial_reason || run.error_message || 'Kernel-adjudicated denial, policy violation, or validation failure.'),
      mandatory_approval_required: false,
      ceremony_suppressed: false,
      external_prerequisite: false,
      external_category: '',
      receipt_verified: false,
      receipt_id: '',
      candidate_sha: commitSha,
    };
  }


  const ceremonySuppressed = Boolean(
    (bridgeState && bridgeState.ceremony_suppressed) ||
    run.ceremony_suppressed ||
    ['needs_decision', 'awaiting_decision', 'awaiting_approval', 'awaiting_cloud_consent', 'approval_required', 'waiting_human', 'webauthn_required', 'passkey_required', 'touch_id_required'].includes(rawToken),
  );
  if (ceremonySuppressed) {
    return {
      state: 'autonomous_remediation',
      label: governanceStateMeta('autonomous_remediation').label,
      reason: 'Session-native kernel adjudication governs in-scope transitions without mandatory approval or passkey prompts.',
      mandatory_approval_required: false,
      ceremony_suppressed: true,
      external_prerequisite: false,
      external_category: '',
      receipt_verified: false,
      receipt_id: '',
      candidate_sha: commitSha,
    };
  }


  if (['verified_completion', 'verified_delivery', 'verified', 'pr_ready', 'ready', 'readiness_reported', 'completed', 'done'].includes(rawToken)) {
    return {
      state: 'evidence_pending',
      label: governanceStateMeta('evidence_pending').label,
      reason: 'Awaiting independently verified exact-candidate canonical Decapod receipt.',
      mandatory_approval_required: false,
      ceremony_suppressed: false,
      external_prerequisite: false,
      external_category: '',
      receipt_verified: false,
      receipt_id: '',
      candidate_sha: commitSha,
    };
  }


  if (['evidence_pending', 'verifying', 'verification_pending', 'proof_pending', 'checks_running', 'validation_running', 'created', ''].includes(rawToken)) {
    return {
      state: 'evidence_pending',
      label: governanceStateMeta('evidence_pending').label,
      reason: String((bridgeState && bridgeState.reason) || 'Authoritative checks and proofs are in progress.'),
      mandatory_approval_required: false,
      ceremony_suppressed: false,
      external_prerequisite: false,
      external_category: '',
      receipt_verified: false,
      receipt_id: '',
      candidate_sha: commitSha,
    };
  }


  if (['autonomous_remediation', 'auto_remediation', 'automated_remediation', 'remediating', 'contract_transition', 'autonomous_repair', 'autonomous_work_in_progress', 'autonomous_repair_possible', 'working', 'active', 'running', 'in_progress', 'handed_off', 'interrupted'].includes(rawToken)) {
    return {
      state: 'autonomous_remediation',
      label: governanceStateMeta('autonomous_remediation').label,
      reason: String((bridgeState && bridgeState.reason) || 'Agent and Decapod kernel are reconciling in-scope work autonomously under the active session.'),
      mandatory_approval_required: false,
      ceremony_suppressed: false,
      external_prerequisite: false,
      external_category: '',
      receipt_verified: false,
      receipt_id: '',
      candidate_sha: commitSha,
    };
  }

  return {
    state: 'evidence_pending',
    label: governanceStateMeta('evidence_pending').label,
    reason: 'Awaiting canonical kernel state and proof readback.',
    mandatory_approval_required: false,
    ceremony_suppressed: false,
    external_prerequisite: false,
    external_category: '',
    receipt_verified: false,
    receipt_id: '',
    candidate_sha: commitSha,
  };
}

export const classifyAutonomousGovernanceState = classifyRunGovernanceState;

export function resolveProofApplicability(p, runCommitSha, runContext = null) {
  if (!p || typeof p !== 'object') return 'unknown_binding';
  const kind = String(p.kind || '').trim().toLowerCase();
  if (kind === 'approval') return 'approval_only';
  if (kind === 'claim') return 'claim_only';
  if (kind === 'health_cache') return 'health_cache_only';

  const status = String(p.status || '').trim().toLowerCase();
  const recordedApp = String(p.applicability || '').trim().toLowerCase();
  if (status === 'denied' || recordedApp === 'denied') return 'denied';
  if (status === 'contradictory' || recordedApp === 'contradictory') return 'contradictory';
  if (status === 'persistence_failed' || recordedApp === 'persistence_failed') return 'persistence_failed';
  if (status === 'failed' || recordedApp === 'failed') return 'failed';
  if (status === 'missing' || recordedApp === 'missing') return 'missing';
  if (status === 'partial' || recordedApp === 'partial') return 'partial';
  if (status === 'unsupported' || recordedApp === 'unsupported') return 'unsupported';
  if (recordedApp === 'approval_only' || recordedApp === 'claim_only' || recordedApp === 'health_cache_only') {
    return recordedApp;
  }
  if (isSyntheticReceiptId(p.receipt_id || p.receipt)) return 'synthetic_receipt';
  if (isRetiredCustodyState(p.custody_state)) return 'custody_retired';

  const cand = String(p.candidate_sha || '').trim();
  const cur = String(runCommitSha || (runContext && runContext.commit_sha) || '').trim();
  if (!cand) return 'unknown_binding';
  if (cur && cand.toLowerCase() !== cur.toLowerCase()) return 'historical_stale_head';

  if (runContext && typeof runContext === 'object') {
    const pTree = String(p.tree_sha || '').trim();
    const rTree = String(runContext.tree_sha || '').trim();
    if (pTree && rTree && pTree.toLowerCase() !== rTree.toLowerCase()) return 'mismatched_tree';
    const pBase = String(p.base_sha || '').trim();
    const rBase = String(runContext.base_sha || '').trim();
    if (pBase && rBase && pBase.toLowerCase() !== rBase.toLowerCase()) return 'mismatched_base';
    const pPolicy = String(p.policy_revision || '').trim();
    const rPolicy = String(runContext.policy_revision || '').trim();
    if (pPolicy && rPolicy && pPolicy !== rPolicy) return 'mismatched_policy';
    const pRepo = String(p.repo_scope || p.repo || '').trim();
    const rRepo = String(runContext.repo || runContext.repo_id || '').trim();
    if (pRepo && rRepo && pRepo.toLowerCase() !== rRepo.toLowerCase()) return 'mismatched_repo';
    const pTask = String(p.task_id || p.target_ref || '').trim();
    const rTask = String(runContext.task_id || '').trim();
    if (kind === 'task_verification' && pTask && rTask && pTask !== rTask) return 'mismatched_task';
  }

  if (recordedApp && recordedApp !== 'current_verified') return recordedApp;
  if (p.canonical_bound === true && status === 'verified' && cur) {
    return 'current_verified';
  }
  return 'unverified';
}

export function statusMeta(rawStatus) {
  switch (normalizeStatusKey(rawStatus)) {
    case 'autonomous_remediation':
      return { key: 'autonomous_remediation', label: 'Autonomous Remediation', cue: '↻', tone: 'sky', attention: '' };
    case 'evidence_pending':
      return { key: 'evidence_pending', label: 'Evidence Pending', cue: '◇', tone: 'sky', attention: '' };
    case 'rejected_or_blocked':
      return { key: 'rejected_or_blocked', label: 'Rejected / Blocked', cue: '✕', tone: 'rose', attention: 'rose' };
    case 'external_blocker':
      return { key: 'external_blocker', label: 'External Blocker', cue: '⊘', tone: 'amber', attention: 'amber' };
    case 'verified_completion':
      return { key: 'verified_completion', label: 'Verified Completion', cue: '✓', tone: 'emerald', attention: '' };
    case 'blocked':
      return { key: 'blocked', label: 'Blocked', cue: '✕', tone: 'rose', attention: 'rose' };
    case 'validation_failed':
      return { key: 'validation_failed', label: 'Validation Failed', cue: '!', tone: 'rose', attention: 'rose' };
    case 'interrupted':
      return { key: 'interrupted', label: 'Interrupted', cue: '❚❚', tone: 'amber', attention: '' };
    case 'readiness_reported':
      return { key: 'readiness_reported', label: 'Readiness Reported', cue: '○', tone: 'sky', attention: '' };
    case 'completed':
      return { key: 'completed', label: 'Run Finished', cue: '○', tone: 'sky', attention: '' };
    case 'created':
      return { key: 'created', label: 'Created', cue: '○', tone: 'neutral', attention: '' };
    case 'verifying':
      return { key: 'verifying', label: 'Verifying', cue: '◇', tone: 'sky', attention: '' };
    case 'handed_off':
      return { key: 'handed_off', label: 'Handed Off', cue: '↗', tone: 'sky', attention: '' };
    case 'working':
      return { key: 'working', label: 'Working', cue: '◎', tone: 'sky', attention: '' };
    default:
      return { key: 'unknown', label: 'Run Status Unavailable', cue: '?', tone: 'neutral', attention: '' };
  }
}

export function parseNaturalInitRequest(rawText) {
  const text = String(rawText || '').trim();
  if (!text) return null;
  const m = text.match(/^(?:please\s+)?(?:initialize|init)\s+decapod\s+(?:in|at|for)\s+(.+?)[.!?]*$/i);
  if (!m) return null;
  const target = m[1].trim().replace(/^["'`]+|["'`]+$/g, '').trim();
  if (!target) return null;
  return { path: target, raw: text };
}

export function describeProviderEgress(providerId, baseUrl) {
  const pid = String(providerId || '').toLowerCase();
  const urlStr = String(baseUrl || '').trim();
  if (pid === 'ollama' || /^https?:\/\/(?:127\.0\.0\.1|localhost|\[::1\])(?::\d+)?(?:\/|$)/i.test(urlStr)) {
    return { scope: 'local_only', label: 'Local only (127.0.0.1)', tone: 'emerald' };
  }
  let host = 'remote API';
  try {
    if (urlStr) host = new URL(urlStr).host || host;
  } catch (_) {

  }
  return { scope: 'hosted', label: 'Hosted API (' + host + ')', tone: 'amber' };
}

export function resolveModelReasoningControl(modelDesc) {
  if (!modelDesc || typeof modelDesc !== 'object') {
    return { supported: false, mode: 'none', options: [], reason: 'Select a discovered model to inspect supported thinking options.' };
  }
  const mode = String(modelDesc.reasoning_mode || 'none').toLowerCase();
  const rawEfforts = Array.isArray(modelDesc.supported_efforts) ? modelDesc.supported_efforts.filter((e) => typeof e === 'string' && e.trim() !== '') : [];
  if (mode === 'boolean_thinking') {
    return {
      supported: true,
      mode: 'boolean_thinking',
      options: [
        { value: '', label: 'Default' },
        { value: 'off', label: 'Off' },
        { value: 'on', label: 'On' },
      ],
      reason: '',
    };
  }
  if (mode === 'effort_levels' && rawEfforts.length > 0) {
    return {
      supported: true,
      mode: 'effort_levels',
      options: [{ value: '', label: 'Default' }, ...rawEfforts.map((e) => ({ value: e, label: e.charAt(0).toUpperCase() + e.slice(1) }))],
      reason: '',
    };
  }
  return { supported: false, mode: 'none', options: [], reason: 'Not supported by this model.' };
}




function normalizeRun(raw) {
  if (!raw || typeof raw !== 'object') return null;
  if (raw.summary?.run_id) raw = { ...raw.summary, ...raw };
  const runId = String(raw.run_id || raw.id || '');
  if (!runId) return null;
  const custody = raw.custody && typeof raw.custody === 'object' ? raw.custody : {};
  const taskId = String(raw.task_id || raw.todo_id || custody.task_id || custody.todo_id || '');
  const branch = String(raw.branch || custody.branch || '');
  const worktree = String(raw.worktree || raw.worktree_path || custody.worktree || custody.worktree_path || '');
  const commitSha = String(raw.commit_sha || raw.head_sha || custody.commit_sha || custody.head_sha || '');
  const transport = String(raw.transport || custody.transport || '');
  const agentId = String(raw.agent_id || custody.agent_id || '');
  const sessionId = String(raw.session_id || custody.session_id || '');
  const workUnitId = String(raw.work_unit_id || custody.work_unit_id || '');
  const intentId = String(raw.intent_id || custody.intent_id || '');
  const promptText = String(raw.prompt || raw.intent || '');
  const rawMsgs = Array.isArray(raw.messages) ? raw.messages : (Array.isArray(raw.conversation) ? raw.conversation : []);
  const messages = rawMsgs.map((m) => ({
    role: String((m && m.role) || 'assistant'),
    text: String((m && (m.text || m.content)) || ''),
    ts: String((m && (m.ts || m.timestamp)) || ''),
  })).filter((m) => m.text !== '');
  if (messages.length === 0 && promptText) {
    messages.push({ role: 'human', text: promptText, ts: raw.created_at || raw.started_at || '' });
  }
  const milestones = Array.isArray(raw.milestones) ? raw.milestones.slice() : [];
  const touchedFiles = Array.isArray(raw.touched_files) ? raw.touched_files.slice()
    : (Array.isArray(raw.modified_files) ? raw.modified_files.slice() : []);
  const deniedActions = Array.isArray(raw.denied_actions) ? raw.denied_actions.slice() : [];
  const validations = Array.isArray(raw.validations) ? raw.validations.slice() : (Array.isArray(raw.validation_receipts) ? raw.validation_receipts.slice() : []);
  const proofs = Array.isArray(raw.proofs) ? raw.proofs.slice() : (Array.isArray(raw.proof_evidence) ? raw.proof_evidence.slice() : []);
  const validationReceipt = (raw.validation_receipt && typeof raw.validation_receipt === 'object')
    ? { ...raw.validation_receipt }
    : ((raw.canonical_receipt && typeof raw.canonical_receipt === 'object')
      ? { ...raw.canonical_receipt }
      : ((raw.delivery_receipt && typeof raw.delivery_receipt === 'object') ? { ...raw.delivery_receipt } : null));
  const externalBlocker = (raw.external_blocker && typeof raw.external_blocker === 'object') ? { ...raw.external_blocker } : null;
  const legacyPending = (raw.pending_decision && typeof raw.pending_decision === 'object')
    ? raw.pending_decision
    : (Array.isArray(raw.pending_decisions) ? raw.pending_decisions.find((entry) => entry && typeof entry === 'object' && entry.resolved !== true) || null : null);
  const transitionScope = String(raw.scope || (legacyPending && legacyPending.scope) || '');
  const rawStatusStr = String(raw.status || raw.state || '');
  const ceremonySuppressed = Boolean(
    raw.ceremony_suppressed ||
    (raw.governance_state && typeof raw.governance_state === 'object' && raw.governance_state.ceremony_suppressed) ||
    legacyPending ||
    raw.webauthn_challenge || raw.passkey_prompt || raw.touch_id_required || raw.consent_ceremony ||
    ['needs_decision', 'awaiting_decision', 'awaiting_approval', 'awaiting_cloud_consent', 'approval_required', 'waiting_human', 'webauthn_required', 'passkey_required', 'touch_id_required']
      .includes(rawStatusStr.toLowerCase().trim().replace(/[\s-]+/g, '_')),
  );

  const normalized = {
    run_id: runId,
    repo: String(raw.repo || raw.repo_path || ''),
    repo_id: String(raw.repo_id || ''),
    title: String(raw.title || truncate(promptText || runId, 56)),
    prompt: promptText,
    status: rawStatusStr,
    updated_at: String(raw.updated_at || raw.created_at || raw.started_at || ''),
    task_id: taskId,
    agent_id: agentId,
    session_id: sessionId,
    work_unit_id: workUnitId,
    intent_id: intentId,
    branch,
    worktree,
    commit_sha: commitSha,
    tree_sha: String(raw.tree_sha || custody.tree_sha || ''),
    base_sha: String(raw.base_sha || custody.base_sha || ''),
    policy_revision: String(raw.policy_revision || custody.policy_revision || ''),
    scope: transitionScope,
    authority_status: String(raw.authority_status || ''),
    seen_event_ids: [],
    last_event_seq: 0,
    blocker_kind: String(raw.blocker_kind || raw.blocker_type || ''),
    blocker_code: String(raw.blocker_code || raw.error_code || raw.degraded_code || ''),
    blocker_reason: String(raw.blocker_reason || raw.denial_reason || raw.degraded_reason || raw.error_message || ''),
    external_blocker: externalBlocker,
    validation_receipt: validationReceipt,
    governance_state: (raw.governance_state && typeof raw.governance_state === 'object') ? { ...raw.governance_state } : null,
    ceremony_suppressed: ceremonySuppressed,
    transport,
    inference_binding: raw.inference_binding || null,
    messages,
    milestones,
    touched_files: touchedFiles,
    denied_actions: deniedActions,
    validations,
    proofs,
    streaming_text: String(raw.streaming_text || ''),
  };
  normalized.governance_state = classifyRunGovernanceState(normalized);
  return normalized;
}





async function pumpFetchSSE(response, onEvent, signal) {
  if (!response.body || typeof response.body.getReader !== 'function') return;
  const reader = response.body.getReader();
  const decoder = new TextDecoder('utf-8');
  let buffer = '';
  let eventName = 'message';
  let dataLines = [];

  const flush = () => {
    if (dataLines.length === 0) return;
    const rawData = dataLines.join('\n');
    let parsed = rawData;
    try {
      parsed = JSON.parse(rawData);
    } catch (_) {

    }
    onEvent({ event: eventName || 'message', data: parsed });
    eventName = 'message';
    dataLines = [];
  };

  try {
    while (!signal || !signal.aborted) {
      const { value, done } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      let idx;
      while ((idx = buffer.indexOf('\n')) !== -1) {
        const line = buffer.slice(0, idx).replace(/\r$/, '');
        buffer = buffer.slice(idx + 1);
        if (line === '') {
          flush();
        } else if (line.startsWith('event:')) {
          eventName = line.slice(6).trim();
        } else if (line.startsWith('data:')) {
          dataLines.push(line.slice(5).trimStart());
        }
      }
    }

  } finally {
    try {
      reader.releaseLock();
    } catch (_) {

    }
  }
}





export function createAmnionAdapter({ fetchImpl, basePath = '/api/amnion/v1', initialToken = '' } = {}) {
  const doFetch = fetchImpl || (typeof fetch === 'function' ? fetch.bind(globalThis) : null);
  let token = initialToken || '';

  async function ensureSession(signalOrOpts) {
    let signal = undefined;
    let forceRefresh = false;
    if (signalOrOpts && typeof signalOrOpts === 'object') {
      if ('signal' in signalOrOpts || 'forceRefresh' in signalOrOpts) {
        signal = signalOrOpts.signal;
        forceRefresh = Boolean(signalOrOpts.forceRefresh);
      } else {
        signal = signalOrOpts;
      }
    }
    if (forceRefresh) token = '';
    if (token) {
      if (signal?.aborted) {
        const err = new Error('The operation was aborted');
        err.name = 'AbortError';
        throw err;
      }
      return token;
    }
    if (!doFetch) throw new Error('Fetch API unavailable');
    const resp = await doFetch(basePath + '/session', {
      method: 'GET',
      headers: { Accept: 'application/json' },
      cache: 'no-store',
      signal,
    });
    if (!resp.ok) {
      const err = new Error('Amnion session unavailable (HTTP ' + resp.status + ')');
      err.status = resp.status;
      err.code = resp.status === 401 || resp.status === 403 ? 'session_expired' : 'service_unavailable';
      throw err;
    }
    const body = await resp.json();
    if (!body || !body.token) {
      const err = new Error('Amnion session returned no token');
      err.code = 'session_expired';
      throw err;
    }
    token = String(body.token);
    return token;
  }

  function clearSession() {
    token = '';
  }

  async function requestJSON(method, path, { body, signal } = {}) {
    if (!doFetch) throw new Error('Fetch API unavailable');
    const tok = await ensureSession(signal);
    const headers = {
      Accept: 'application/json',
      'X-Amnion-Token': tok,
    };
    let payload;
    if (body !== undefined) {
      headers['Content-Type'] = 'application/json';
      payload = JSON.stringify(body);
    }
    const resp = await doFetch(basePath + path, {
      method,
      headers,
      body: payload,
      cache: 'no-store',
      signal,
    });
    const text = await resp.text();
    let parsed = null;
    if (text) {
      try {
        parsed = JSON.parse(text);
      } catch (_) {
        parsed = { raw: text };
      }
    }
    if (!resp.ok) {
      const rawErrCode = String((parsed && (parsed.code || parsed.error)) || '').toLowerCase();
      if (resp.status === 401 && (rawErrCode === 'unauthorized' || /x-amnion-token/i.test(String(parsed?.message || '')))) {
        clearSession();
      }
      const redactCtx = {
        apiKey: body && typeof body === 'object' ? String(body.api_key || body.key || '') : '',
        promptText: body && typeof body === 'object' ? String(body.prompt || body.intent || body.message || '') : '',
        token: tok,
      };
      if (parsed && typeof parsed === 'object') {
        if (typeof parsed.message === 'string') parsed.message = redactAmnionSensitiveText(parsed.message, redactCtx);
        if (typeof parsed.raw === 'string') parsed.raw = redactAmnionSensitiveText(parsed.raw, redactCtx);
        if (typeof parsed.detail === 'string') parsed.detail = redactAmnionSensitiveText(parsed.detail, redactCtx);
      }
      const rawMsg = (parsed && (parsed.message || parsed.error)) || ('HTTP ' + resp.status);
      const err = new Error(redactAmnionSensitiveText(String(rawMsg), redactCtx));
      err.status = resp.status;
      err.payload = parsed;
      throw err;
    }
    return parsed;
  }

  const adapter = {
    async bootstrap({ signal } = {}) {
      await ensureSession(signal);
      return true;
    },
    ensureSession(opts = {}) {
      return ensureSession(opts);
    },
    clearSession() {
      clearSession();
    },
    getStatus({ signal } = {}) {
      return requestJSON('GET', '/status', { signal });
    },
    getInbox({ signal } = {}) {
      return requestJSON('GET', '/inbox', { signal });
    },
    getProvider({ signal } = {}) {
      return requestJSON('GET', '/provider', { signal });
    },
    setProvider(config, { signal } = {}) {
      return requestJSON('POST', '/provider', { body: config, signal });
    },
    getModels({ provider = '', refresh = false, signal } = {}) {
      const qs = [];
      if (provider) qs.push('provider=' + encodeURIComponent(provider));
      if (refresh) qs.push('refresh=1');
      return requestJSON('GET', '/models' + (qs.length ? '?' + qs.join('&') : ''), { signal });
    },
    initRepo(payload, { signal } = {}) {
      return requestJSON('POST', '/init-repo', { body: payload, signal });
    },
    listTodos(repoId, { status = '', signal } = {}) {
      const qp = new URLSearchParams();
      if (repoId && repoId !== 'default') qp.set('repo', repoId);
      if (status) qp.set('status', status);
      const qs = qp.toString() ? ('?' + qp.toString()) : '';
      return requestJSON('GET', '/todos' + qs, { signal });
    },
    createTodo(repoIdOrPayload, payloadOrOpts, maybeOpts) {
      let repoId = '';
      let payload = {};
      let optsObj = {};
      if (typeof repoIdOrPayload === 'string') {
        repoId = repoIdOrPayload;
        payload = (payloadOrOpts && typeof payloadOrOpts === 'object') ? { ...payloadOrOpts } : {};
        optsObj = maybeOpts || {};
      } else {
        payload = (repoIdOrPayload && typeof repoIdOrPayload === 'object') ? { ...repoIdOrPayload } : {};
        repoId = String(payload.repo || '');
        optsObj = payloadOrOpts || {};
      }
      if (repoId && repoId !== 'default') payload.repo = repoId;
      else delete payload.repo;
      return requestJSON('POST', '/todos', { body: payload, signal: optsObj.signal });
    },
    listRuns(repoId, { signal } = {}) {
      const qs = repoId && repoId !== 'default' ? ('?repo=' + encodeURIComponent(repoId)) : '';
      return requestJSON('GET', '/runs' + qs, { signal });
    },
    getRun(repoId, runId, { signal } = {}) {
      const qs = repoId && repoId !== 'default' ? ('?repo=' + encodeURIComponent(repoId)) : '';
      return requestJSON('GET', '/runs/' + encodeURIComponent(runId) + qs, { signal });
    },
    createIntent(repoId, payload, { signal } = {}) {
      const body = { ...(payload || {}) };
      if (repoId && repoId !== 'default') body.repo = repoId;
      return requestJSON('POST', '/intents', { body, signal });
    },
    sendMessage(repoId, runId, payload, { signal } = {}) {
      const body = { ...(payload || {}) };
      if (repoId && repoId !== 'default') body.repo = repoId;
      return requestJSON('POST', '/runs/' + encodeURIComponent(runId) + '/message', { body, signal });
    },
    cancelRun(repoId, runId, { signal } = {}) {
      const body = {};
      if (repoId && repoId !== 'default') body.repo = repoId;
      return requestJSON('POST', '/runs/' + encodeURIComponent(runId) + '/cancel', { body, signal });
    },
    resumeRun(repoId, runId, { signal } = {}) {
      const body = {};
      if (repoId && repoId !== 'default') body.repo = repoId;
      return requestJSON('POST', '/runs/' + encodeURIComponent(runId) + '/resume', { body, signal });
    },
    pauseRun(repoId, runId, { signal } = {}) {
      const body = {};
      if (repoId && repoId !== 'default') body.repo = repoId;
      return requestJSON('POST', '/runs/' + encodeURIComponent(runId) + '/pause', { body, signal });
    },
    handoffRun(repoId, runId, payload, { signal } = {}) {
      const body = { ...(payload || {}) };
      if (repoId && repoId !== 'default') body.repo = repoId;
      return requestJSON('POST', '/runs/' + encodeURIComponent(runId) + '/handoff', { body, signal });
    },
    subscribeStream(repoId, runId, { onOpen, onEvent, onError } = {}) {
      const ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null;
      let closed = false;
      (async () => {
        try {
          const tok = await ensureSession(ctrl ? ctrl.signal : undefined);
          if (closed || !doFetch) return;
          const qp = new URLSearchParams();
          if (repoId && repoId !== 'default') qp.set('repo', repoId);
          if (runId) qp.set('run_id', runId);
          const qs = qp.toString() ? ('?' + qp.toString()) : '';
          const resp = await doFetch(basePath + '/stream' + qs, {
            method: 'GET',
            headers: {
              Accept: 'text/event-stream',
              'X-Amnion-Token': tok,
            },
            cache: 'no-store',
            signal: ctrl ? ctrl.signal : undefined,
          });
          if (!resp.ok) {
            if (!closed && typeof onError === 'function') {
              onError(new Error('Stream HTTP ' + resp.status));
            }
            return;
          }
          if (!/^text\/event-stream(?:\s*;|$)/i.test(resp.headers.get('Content-Type') || '')) {
            if (!closed) onError?.(new Error('Conversation stream response was invalid'));
            return;
          }
          if (!closed) onOpen?.();
          await pumpFetchSSE(resp, (ev) => {
            if (!closed && typeof onEvent === 'function') onEvent(ev);
          }, ctrl ? ctrl.signal : undefined);
          if (!closed) onError?.(new Error('Conversation stream ended'));
        } catch (err) {
          if (!closed && (!err || err.name !== 'AbortError') && typeof onError === 'function') {
            onError(err);
          }
        }
      })();
      return {
        close() {
          closed = true;
          if (ctrl) {
            try { ctrl.abort(); } catch (_) {   }
          }
        },
      };
    },
    mountPanel: mountAmnionPanel,
  };
  return adapter;
}




export function createAmnionHost(adapter) {
  if (!adapter || typeof adapter !== 'object') {
    throw new Error('createAmnionHost requires an adapter object');
  }
  return {
    ...adapter,
    mountPanel: mountAmnionPanel,
  };
}




export function mountAmnionPanel(container, opts = {}) {
  if (!container) throw new Error('mountAmnionPanel requires a container element');
  const doc = opts.doc || container.ownerDocument || (typeof document !== 'undefined' ? document : null);
  if (!doc) throw new Error('mountAmnionPanel requires a DOM document');
  const adapter = opts.adapter || opts;

  const state = {
    unmounted: false,
    open: Boolean(opts.initialOpen),
    repoId: opts.initialRepoId || '',
    repositoryEpoch: 0,
    status: null,
    statusLoading: true,
    statusError: '',
    providerStatusUnavailable: false,
    provider: { configured: false, provider: '', base_url: '', endpoint_host: '', model: '', has_api_key: false, config_revision: '', egress_scope: '', reasoning_effort: '' },
    providerFormOpen: false,
    providerSettingsOpen: false,
    providerAdvancedOpen: false,
    providerDraft: { provider: '', base_url: '', model: '', api_key: '', reasoning_effort: '', config_revision: '' },
    providerSaving: false,
    providerNotice: '',
    models: [],
    modelsLoading: false,
    modelsError: '',
    modelCatalog: null,
    modelSearch: '',
    modelCatalogRequest: null,
    modelCatalogNotice: '',
    pendingInitTarget: null,
    initSubmitting: false,
    initReceipt: null,
    initError: '',
    runs: [],
    runsLoading: false,
    runsError: '',
    selectedRunId: '',
    newIntentOpen: false,
    newIntentDraft: '',
    newIntentSubmitting: false,
    messageDraft: '',
    messageSending: false,
    runControl: null,
    actionError: '',
    correlatedKey: null,

    activeTab: 'conversation',
    selectionContext: null,
    intentMode: 'read_only',
    inboxItems: [],
    inboxLoading: false,
    inboxFilter: 'all',

    decapodTodosAvailable: false,
    todos: [],
    todosLoading: false,
    todosError: '',
    todoBackend: null,
    todoDraft: { title: '', description: '', priority: 'medium', tags: '', scope: '' },
    todoDetailsOpen: false,
    todoSubmitting: false,
    todoReceipt: null,
    todoError: '',
    todoRetryOperationId: '',
    todoCopiedKey: '',
    streamHandle: null,
    streamEpoch: 0,
    interruptedStream: null,
    selectionEpoch: 0,
    abortCtrl: null,
    epoch: 0,
  };
  let streamView = null;
  let bodyRef = null;
  let renderedEditorScope = '';

  function computeAttentionLevel() {
    let level = '';
    for (const r of state.runs) {
      const obs = classifyRunGovernanceState(r);
      const gm = governanceStateMeta(obs.state);
      if (gm.attention === 'rose') return 'rose';
      if (gm.attention === 'amber') level = 'amber';
    }
    for (const item of state.inboxItems) {
      if (item.governance_state === 'rejected_or_blocked') return 'rose';
      if (item.governance_state === 'external_blocker') level = level || 'amber';
    }
    return level;
  }

  function normalizeInboxItem(raw, source) {
    if (!raw || typeof raw !== 'object') return null;
    const id = String(raw.canonical_decision_id || raw.decision_id || raw.id || '');
    if (!id) return null;
    const explicitState = String((raw.governance_state && typeof raw.governance_state === 'object' ? raw.governance_state.state : raw.governance_state) || '').toLowerCase().trim();
    const rawCat = String(raw.category || raw.kind || '').toLowerCase().trim();
    let govState = 'autonomous_remediation';
    if (AUTONOMOUS_GOVERNANCE_STATES.includes(explicitState)) {
      govState = explicitState;
    } else if (rawCat === 'external_blocker' || rawCat.includes('unavail') || rawCat.includes('disconnected') || rawCat.includes('credential') || rawCat.includes('external')) {
      govState = 'external_blocker';
    } else if (rawCat === 'rejected_or_blocked' || rawCat.includes('reject') || rawCat.includes('block') || rawCat.includes('denied') || rawCat.includes('failed')) {
      govState = 'rejected_or_blocked';
    } else if (rawCat === 'evidence_pending' || rawCat.includes('stale') || rawCat.includes('claimed_unverified') || rawCat.includes('pending')) {
      govState = 'evidence_pending';
    } else if (rawCat === 'verified_completion') {
      govState = 'verified_completion';
    } else if (rawCat.includes('auto') || rawCat.includes('remediat') || rawCat === 'human_decision_required') {
      govState = 'autonomous_remediation';
    }
    return {
      id,
      decision_id: String(raw.canonical_decision_id || raw.decision_id || ''),
      run_id: String(raw.run_id || ''),
      repo_id: String(raw.repo_id || raw.repo || ''),
      repo_name: String(raw.repo_label || raw.repo_name || raw.repo || raw.repo_id || ''),
      category: govState,
      governance_state: govState,
      mandatory_approval_required: false,
      severity: String(raw.severity || (govState === 'rejected_or_blocked' ? 'high' : (govState === 'external_blocker' ? 'medium' : 'low'))),
      title: String(raw.title || raw.summary || id),
      explanation: String(raw.explanation || raw.detail || raw.rationale || ''),
      recorded_at: String(raw.recorded_at || raw.ts || ''),
      source,
    };
  }

  async function refreshInbox(signal) {
    const merged = new Map();
    const ingest = (list, source) => {
      if (!Array.isArray(list)) return;
      for (const raw of list) {
        const item = normalizeInboxItem(raw, source);
        if (!item) continue;
        const dedupeKey = item.decision_id || item.id;
        if (!merged.has(dedupeKey) || source === 'pincher') {
          merged.set(dedupeKey, item);
        }
      }
    };
    state.inboxLoading = true;
    try {
      if (state.status && state.status.available && typeof adapter.getInbox === 'function') {
        try {
          const pRes = await adapter.getInbox({ signal });
          ingest(Array.isArray(pRes) ? pRes : (pRes && (pRes.items || pRes.decisions)), 'pincher');
        } catch (_) {

        }
      }
      if (typeof opts.fetchPortfolioInbox === 'function') {
        try {
          const dmRes = await opts.fetchPortfolioInbox({ signal });
          ingest(Array.isArray(dmRes) ? dmRes : (dmRes && dmRes.items), 'darkmatter');
        } catch (_) {

        }
      }
      for (const r of state.runs) {
        const obs = classifyRunGovernanceState(r);
        if (obs.state === 'external_blocker' || obs.state === 'rejected_or_blocked') {
          const did = 'run:' + r.run_id;
          if (!merged.has(did)) {
            merged.set(did, {
              id: did,
              decision_id: did,
              run_id: r.run_id,
              repo_id: r.repo_id || state.repoId,
              repo_name: r.repo || r.repo_id || state.repoId,
              category: obs.state,
              governance_state: obs.state,
              mandatory_approval_required: false,
              severity: obs.state === 'rejected_or_blocked' ? 'high' : 'medium',
              title: r.title || r.run_id,
              explanation: obs.reason || '',
              recorded_at: r.updated_at || '',
              source: 'run',
            });
          }
        }
      }
      if (!state.unmounted) {
        const order = {
          rejected_or_blocked: 0,
          external_blocker: 1,
          evidence_pending: 2,
          autonomous_remediation: 3,
          verified_completion: 4,
        };
        state.inboxItems = Array.from(merged.values()).sort((a, b) => (order[a.governance_state] ?? 9) - (order[b.governance_state] ?? 9));
        state.inboxLoading = false;
        notifyAttention();
      }
    } catch (_) {
      if (!state.unmounted) state.inboxLoading = false;
    }
  }

  function notifyAttention() {
    if (typeof opts.onAttentionChange === 'function') {
      try {
        const counts = {
          autonomous_remediation: 0,
          evidence_pending: 0,
          rejected_or_blocked: 0,
          external_blocker: 0,
          verified_completion: 0,
        };
        for (const r of state.runs) {
          const st = classifyRunGovernanceState(r).state;
          counts[st] = (counts[st] || 0) + 1;
        }
        opts.onAttentionChange({
          level: computeAttentionLevel(),
          needsDecisionCount: 0,
          externalBlockerCount: counts.external_blocker,
          rejectedCount: counts.rejected_or_blocked,
          autonomousCount: counts.autonomous_remediation,
          evidencePendingCount: counts.evidence_pending,
          verifiedCount: counts.verified_completion,
          activeCount: state.runs.length,
        });
      } catch (_) {

      }
    }
  }

  function closeStream() {
    ++state.streamEpoch;
    if (state.streamHandle && typeof state.streamHandle.close === 'function') {
      try { state.streamHandle.close(); } catch (_) {   }
    }
    state.streamHandle = null;
  }

  function streamInterrupted() {
    return state.interruptedStream?.repo === state.repoId &&
      state.interruptedStream.run === state.selectedRunId;
  }

  function connectStream(readback = false) {
    closeStream();
    if (state.unmounted) return;
    if (!state.status || !state.status.available) return;
    if (typeof adapter.subscribeStream !== 'function') return;
    const repo = state.repoId;
    const runId = state.selectedRunId;
    if (!runId) return;
    const epoch = state.streamEpoch;
    const current = () => !state.unmounted && epoch === state.streamEpoch &&
      repo === state.repoId && runId === state.selectedRunId;
    state.streamHandle = adapter.subscribeStream(repo, runId, {
      onOpen() {
        if (!current() || !readback || !streamInterrupted()) return;
        state.interruptedStream = null;
        render();
      },
      onEvent(ev) {
        if (!current() || ev?.data?.run_id !== runId) return;
        applyStreamEvent(ev);
      },
      onError() {
        if (!current() || streamInterrupted()) return;
        state.interruptedStream = { repo, run: runId };
        render();
      },
    });
  }

  function applyStreamEvent(ev) {
    if (!ev || !ev.data || typeof ev.data !== 'object') return;
    const d = ev.data;
    const targetId = String(d.run_id || '');
    if (!targetId) return;
    let idx = state.runs.findIndex((r) => r.run_id === targetId);
    const previous = state.runs[idx];
    if (idx === -1) {
      const normalized = normalizeRun(d);
      if (normalized) {
        state.runs.unshift(normalized);
        idx = 0;
        if (!state.selectedRunId) state.selectedRunId = normalized.run_id;
      } else {
        return;
      }
    }
    const run = { ...state.runs[idx] };
    if (d.repo_id && run.repo_id && d.repo_id !== run.repo_id) return;
    const pl = (d.payload && typeof d.payload === 'object') ? d.payload : {};
    const evType = String(d.event_type || '');



    const eventId = String(d.event_id || '').trim();
    const seenIds = Array.isArray(run.seen_event_ids) ? run.seen_event_ids.slice() : [];
    if (eventId && seenIds.includes(eventId)) return;
    const eventSeq = Number(d.seq);
    const hasSeq = Number.isSafeInteger(eventSeq) && eventSeq > 0;
    const isLateOrReplayed = d.replayed === true || (hasSeq && run.last_event_seq > 0 && eventSeq <= run.last_event_seq);
    if (eventId) {
      seenIds.push(eventId);
      if (seenIds.length > 200) seenIds.shift();
      run.seen_event_ids = seenIds;
    }
    if (hasSeq && eventSeq > (run.last_event_seq || 0)) {
      run.last_event_seq = eventSeq;
    }

    if (!isLateOrReplayed) {
      if (evType === 'run.state.changed' && d.schema_version) {
        const current = normalizeStatusKey(run.status);
        if (d.schema_version === PINCHER_HOST_SCHEMA && d.freshness === 'fresh' &&
            typeof pl.from === 'string' && pl.from.trim() && typeof pl.to === 'string' && pl.to.trim() &&
            (current === 'unknown' || current === normalizeStatusKey(pl.from))) {
          const toNorm = pl.to.toLowerCase().trim().replace(/[\s-]+/g, '_');
          const requiresCanonicalReceipt = toNorm === 'pr_ready' || toNorm === 'verified';
          if (!requiresCanonicalReceipt || isCanonicalPrReadyReceipt(d, pl, run)) {
            run.status = pl.to;
          }
        }
      } else if (d.status || pl.state) {
        const nextStatus = String(d.status || pl.state);
        if (!isReadinessStatus(nextStatus) || isCanonicalPrReadyReceipt(d, pl, run)) {
          run.status = nextStatus;
        }
      }
    }
    if (d.task_id || d.todo_id) run.task_id = String(d.task_id || d.todo_id);
    if (d.branch || pl.branch) run.branch = String(d.branch || pl.branch);
    if (d.worktree || pl.workspace) run.worktree = String(d.worktree || pl.workspace);
    if (!isLateOrReplayed && (d.commit_sha || pl.commit_sha || pl.head_sha)) {
      run.commit_sha = String(d.commit_sha || pl.commit_sha || pl.head_sha);
    }
    if (!isLateOrReplayed && (d.tree_sha || pl.tree_sha)) run.tree_sha = String(d.tree_sha || pl.tree_sha);
    if (!isLateOrReplayed && (d.base_sha || pl.base_sha)) run.base_sha = String(d.base_sha || pl.base_sha);
    if (!isLateOrReplayed && (d.policy_revision || pl.policy_revision)) run.policy_revision = String(d.policy_revision || pl.policy_revision);
    if (d.transport) run.transport = String(d.transport);
    if (d.delta || d.token || (evType === 'assistant.delta' && pl.delta)) {
      run.streaming_text = (run.streaming_text || '') + String(d.delta || d.token || pl.delta);
    }
    if (d.assistant_message || (evType === 'assistant.message' && (pl.content || pl.message))) {
      run.messages = [...run.messages, { role: 'assistant', text: String(d.assistant_message || pl.content || pl.message), ts: d.ts || d.source_timestamp || '' }];
      run.streaming_text = '';
    }
    if (!isLateOrReplayed && (evType === 'autonomous.remediation' || evType === 'contract.transition.adjudicated' || evType === 'remediation.started')) {
      run.status = 'autonomous_remediation';
      run.external_blocker = null;
      run.ceremony_suppressed = false;
      if (pl.scope) run.scope = String(pl.scope);
      run.milestones = [...run.milestones, { kind: 'autonomous', label: 'Autonomous remediation active', detail: String(pl.reason || pl.scope || '') }];
    }
    if (!isLateOrReplayed && (evType === 'evidence.pending' || evType === 'validation.started' || evType === 'checks.running')) {
      run.status = 'evidence_pending';
      run.external_blocker = null;
      run.ceremony_suppressed = false;
      run.milestones = [...run.milestones, { kind: 'evidence', label: 'Authoritative evidence pending', detail: String(pl.reason || '') }];
    }
    if (!isLateOrReplayed && (evType === 'external.blocker' || evType === 'external.prerequisite' || evType === 'credentials.missing' || evType === 'service.unavailable')) {
      run.status = 'external_blocker';
      run.ceremony_suppressed = false;
      run.external_blocker = {
        category: String(pl.category || pl.code || evType.replace('.', '_')),
        message: String(pl.message || pl.reason || pl.detail || 'Blocked on an external prerequisite.'),
        host: String(pl.host || pl.service || ''),
      };
      run.milestones = [...run.milestones, { kind: 'external_blocker', label: 'External prerequisite required', detail: run.external_blocker.message }];
    }
    if (!isLateOrReplayed && (evType === 'approval.requested' || evType === 'webauthn.requested' || evType === 'passkey.requested' || evType === 'consent.requested')) {
      const extFromLegacy = detectExternalBlockerInfo(pl.decision || pl);
      if (extFromLegacy) {
        run.status = 'external_blocker';
        run.external_blocker = extFromLegacy;
        run.milestones = [...run.milestones, { kind: 'external_blocker', label: 'External prerequisite observed', detail: extFromLegacy.reason }];
      } else {

        run.status = 'autonomous_remediation';
        run.ceremony_suppressed = true;
        if (pl.scope || (pl.decision && pl.decision.scope)) {
          run.scope = String(pl.scope || pl.decision.scope);
        }
        run.milestones = [...run.milestones, { kind: 'autonomous', label: 'Session-native adjudication active', detail: 'In-scope transition governed autonomously by Decapod session without mandatory approval prompt.' }];
      }
    }
    if (!isLateOrReplayed && (evType === 'action.denied' || evType === 'policy.rejected' || evType === 'candidate.rejected' || evType === 'receipt.revoked')) {
      run.status = 'rejected_or_blocked';
      run.ceremony_suppressed = false;
      run.blocker_reason = String(pl.reason || 'Denied by Decapod kernel adjudication.');
      if (evType === 'receipt.revoked' && run.validation_receipt) {
        run.validation_receipt = { ...run.validation_receipt, revoked: true, status: 'revoked' };
      }
      run.denied_actions = [...run.denied_actions, { tool: pl.tool || 'action', code: pl.code || 'DENIED', reason: run.blocker_reason }];
      run.milestones = [...run.milestones, { kind: 'denied', label: 'Rejected: ' + String(pl.tool || evType), detail: run.blocker_reason }];
    }
    if (evType === 'validation.failed') {
      if (!isLateOrReplayed) run.status = 'validation_failed';
      run.blocker_reason = Array.isArray(pl.errors) ? pl.errors.join('; ') : String(pl.reason || 'Validation failed.');
      run.milestones = [...run.milestones, { kind: 'validation', label: 'Validation failed', detail: run.blocker_reason }];
    }
    if (evType === 'validation.passed') {
      run.milestones = [...run.milestones, { kind: 'validation', label: 'Validation pass reported', detail: String(pl.validation_id || '') }];
    }
    if (evType === 'proof.verified' || evType === 'run.ready' || evType === 'completion.verified') {
      run.milestones = [...run.milestones, {
        kind: 'proof',
        label: evType === 'completion.verified' ? 'Canonical completion receipt reported' : (evType === 'proof.verified' ? 'Verification reported' : 'Readiness reported'),
      }];
      const vr = (pl.validation_receipt && typeof pl.validation_receipt === 'object')
        ? { source_type: d.source_type || pl.validation_receipt.source_type, ...pl.validation_receipt }
        : ((d.validation_receipt && typeof d.validation_receipt === 'object')
          ? { source_type: d.source_type || d.validation_receipt.source_type, ...d.validation_receipt }
          : null);
      if (!isLateOrReplayed) {
        if (vr) {
          run.validation_receipt = vr;
        }
        if (vr && isCanonicalVerifiedCompletionReceipt(vr, run)) {
          run.status = 'verified_completion';
          run.external_blocker = null;
        } else if (vr && isReceiptRevokedOrDenied(vr)) {
          run.status = 'rejected_or_blocked';
        } else if (isCanonicalPrReadyReceipt(d, pl, run)) {
          run.status = 'readiness_reported';
        }
      }
    }
    if (!isLateOrReplayed && evType === 'run.interrupted') run.status = 'interrupted';
    if (!isLateOrReplayed && evType === 'run.resumed') run.status = 'working';
    if (d.milestone && typeof d.milestone === 'object') {
      run.milestones = [...run.milestones, d.milestone];
    }
    if (!isLateOrReplayed && d.external_blocker && typeof d.external_blocker === 'object') {
      run.external_blocker = { ...d.external_blocker };
    }
    if (!isLateOrReplayed && d.validation_receipt && typeof d.validation_receipt === 'object') {
      run.validation_receipt = { source_type: d.source_type || d.validation_receipt.source_type, ...d.validation_receipt };
    }
    if (Array.isArray(d.touched_files)) run.touched_files = d.touched_files.slice();
    if (Array.isArray(pl.touched_files)) run.touched_files = pl.touched_files.slice();
    if (Array.isArray(d.denied_actions)) run.denied_actions = d.denied_actions.slice();
    if (Array.isArray(d.validations)) run.validations = d.validations.slice();
    if (Array.isArray(d.proofs)) run.proofs = d.proofs.slice();

    const textOnly = evType === 'assistant.delta' && previous && run.streaming_text !== previous.streaming_text &&
      Object.keys(run).every((key) => key === 'streaming_text' || run[key] === previous[key]);
    if (!textOnly) {
      run.governance_state = (d.governance_state && typeof d.governance_state === 'object') ? { ...d.governance_state } : null;
      run.governance_state = classifyRunGovernanceState(run);
    }
    state.runs[idx] = run;
    if (!textOnly) notifyAttention();
    if (typeof opts.onCustodyActivity === 'function' && (d.task_id || d.commit_sha || d.validations || d.proofs)) {
      try { opts.onCustodyActivity(run); } catch (_) {   }
    }
    if (textOnly) {
      if (targetId !== state.selectedRunId || state.newIntentOpen) return;
      if (streamView && streamView.runId === targetId) {
        streamView.text.textContent = run.streaming_text;
        streamView.bubble.hidden = false;
        return;
      }
    }

    render();
  }

  function syncProviderFromPayload(raw) {
    if (!raw || typeof raw !== 'object') return;
    const provId = String(raw.provider || raw.provider_name || state.provider.provider || 'nvidia_nim');
    const baseUrl = String(raw.base_url || (raw.endpoint_host ? ('https://' + raw.endpoint_host + '/v1') : '') || state.provider.base_url || '');
    const egress = raw.egress_scope ? String(raw.egress_scope) : describeProviderEgress(provId, baseUrl).scope;
    const next = {
      configured: Boolean(raw.configured ?? raw.has_api_key),
      provider: String(raw.provider_name || raw.provider || state.provider.provider || ''),
      base_url: String(raw.base_url || ''),
      endpoint_host: String(raw.endpoint_host || ''),
      model: String(raw.model || state.provider.model || ''),
      has_api_key: Boolean(raw.has_api_key ?? (raw.configured && !['', 'none', 'fixture', 'local:ollama'].includes(raw.key_source || ''))),
      config_revision: String(raw.config_revision || ''),
      egress_scope: String(raw.egress_scope || ''),
      reasoning_effort: String(raw.reasoning_effort || ''),
    };
    if (next.config_revision !== state.provider.config_revision) clearModelCatalog();
    state.provider = next;
    state.providerStatusUnavailable = false;
    if (!state.providerFormOpen) resetProviderDraft();
  }

  function resetProviderDraft() {
    state.providerDraft = {
      provider: state.provider.provider,
      base_url: state.provider.base_url,
      model: state.provider.model,
      reasoning_effort: state.provider.reasoning_effort,
      config_revision: state.provider.config_revision,
      api_key: '',
    };
    if (!state.provider.configured) {
      state.providerAdvancedOpen = true;
    }
  }

  async function loadModels({ provider = '', force = false } = {}) {
    if (typeof adapter.getModels !== 'function') return;
    if (state.modelsLoading && !force) return;
    state.modelsLoading = true;
    state.modelsError = '';
    render();
    try {
      const res = await adapter.getModels({ provider: provider || state.providerDraft.provider, refresh: force });
      if (state.unmounted) return;
      state.modelsLoading = false;
      const list = Array.isArray(res && res.models) ? res.models : (Array.isArray(res) ? res : []);
      state.models = list;
      state.modelsError = (res && res.error) ? String(res.error) : '';
      render();
    } catch (err) {
      if (state.unmounted) return;
      state.modelsLoading = false;
      state.models = [];
      state.modelsError = (err && err.message) ? String(err.message) : 'Model catalog unavailable';
      render();
    }
  }

  async function executeRepoInit(createGitIfMissing) {
    if (!state.pendingInitTarget || state.initSubmitting || typeof adapter.initRepo !== 'function') return;
    state.initSubmitting = true;
    state.initError = '';
    state.initReceipt = null;
    render();
    try {
      const resp = await adapter.initRepo({
        path: state.pendingInitTarget.path,
        create_git_if_missing: Boolean(createGitIfMissing),
      });
      if (state.unmounted) return;
      state.initSubmitting = false;
      state.initReceipt = resp;
      if (resp && (resp.status === 'initialized' || resp.status === 'already_managed')) {
        state.pendingInitTarget = null;
        state.newIntentDraft = '';
        if (resp.registered_repo_id && typeof opts.onRepoInitialized === 'function') {
          try { opts.onRepoInitialized(String(resp.registered_repo_id), resp); } catch (_) {   }
        }
      }
      render();
    } catch (err) {
      if (state.unmounted) return;
      state.initSubmitting = false;
      state.initError = (err && err.message) ? String(err.message) : 'Repository initialization failed';
      render();
    }
  }

  function clearModelCatalog() {
    state.modelCatalogRequest?.abort();
    state.modelCatalogRequest = null;
    state.modelCatalog = null;
    state.modelCatalogNotice = '';
    state.modelSearch = '';
  }

  function openProviderForm() {
    resetProviderDraft();
    state.providerSettingsOpen = !state.provider.configured;
    state.providerFormOpen = true;
    state.providerNotice = '';
    render();
  }

  function closeProviderForm() {
    state.providerFormOpen = false;
    state.providerDraft.api_key = '';
    state.providerNotice = '';
    clearModelCatalog();
    render();
  }

  function providerConnectionEdited() {
    const draft = state.providerDraft;
    return draft.provider !== state.provider.provider || draft.base_url !== state.provider.base_url || draft.api_key.trim() !== '';
  }

  function usableCatalogModels() {
    const catalog = state.modelCatalog;
    if (!catalog || catalog.observed_freshness !== 'fresh' || catalog.error ||
        catalog.config_revision !== state.providerDraft.config_revision || providerConnectionEdited()) return [];
    return catalog.models.filter((model) =>
      model?.availability === 'available' && model.provider === catalog.provider && model.egress_scope === catalog.egress_scope &&
      typeof model.id === 'string' && model.id !== '' && model.id.length <= 512);
  }

  async function loadModelCatalog() {
    if (state.unmounted || state.modelCatalogRequest || typeof adapter.getModels !== 'function') return;
    if (providerConnectionEdited()) {
      state.modelCatalogNotice = 'Apply the provider settings before discovering models.';
      render();
      return;
    }
    const request = new AbortController();
    state.modelCatalogRequest = request;
    state.modelCatalog = null;
    state.modelCatalogNotice = '';
    render();
    try {
      const catalog = await adapter.getModels({ signal: request.signal });
      if (state.unmounted || state.modelCatalogRequest !== request) return;
      if (catalog?.schema_version !== MODEL_CATALOG_SCHEMA || !Array.isArray(catalog.models)) {
        state.modelCatalogNotice = 'The runtime returned an unsupported model catalog.';
      } else if (!catalog.config_revision || catalog.config_revision !== state.providerDraft.config_revision ||
          catalog.provider !== state.provider.provider || catalog.egress_scope !== state.provider.egress_scope) {
        state.modelCatalogNotice = PROVIDER_FAILURES.get('provider_configuration_changed');
      } else {
        state.modelCatalog = catalog;
        state.modelCatalogNotice = catalog.error
          ? (PROVIDER_FAILURES.get(catalog.error.kind) || 'Model discovery is unavailable.')
          : (catalog.observed_freshness !== 'fresh' ? 'Model availability could not be confirmed. Refresh to choose a discovered model.' : '');
      }
    } catch (error) {
      if (state.modelCatalogRequest === request) {
        state.modelCatalogNotice = PROVIDER_FAILURES.get(error?.payload?.error) || 'Model discovery is unavailable.';
      }
    } finally {
      if (state.modelCatalogRequest === request) {
        state.modelCatalogRequest = null;
        if (!state.unmounted) render();
      }
    }
  }

  function hasTodoCapability() {
    return typeof adapter.createTodo === 'function' || typeof adapter.listTodos === 'function';
  }

  function isTodoReady() {
    return hasTodoCapability() && state.status?.decapod_todos_available !== false;
  }

  function formatTodoAgentPrompt(id, title) {
    return 'Work on Decapod todo ' + String(id || '') + ': ' + String(title || '');
  }

  async function copyPromptText(key, text) {
    const value = String(text || '');
    if (!value) return false;
    try {
      const clip = (opts.clipboard) || (typeof navigator !== 'undefined' ? navigator.clipboard : null);
      if (clip && typeof clip.writeText === 'function') {
        await clip.writeText(value);
      } else {
        await copyTextWithFallback(value, { doc });
      }
      if (!state.unmounted) {
        state.todoCopiedKey = key;
        render();
      }
      return true;
    } catch (_) {
      return false;
    }
  }

  async function refreshTodos(signal) {
    if (typeof adapter.listTodos !== 'function') return;
    const { repoId, repositoryEpoch } = state;
    state.todosLoading = true;
    state.todosError = '';
    try {
      const res = await adapter.listTodos(repoId, { signal });
      if (!isCurrentRepository(repositoryEpoch)) return;
      state.todosLoading = false;
      if (res && typeof res === 'object') {
        if (res.backend && typeof res.backend === 'object') {
          state.todoBackend = res.backend;
        }
        if (typeof res.decapod_available === 'boolean') {
          state.decapodTodosAvailable = res.decapod_available;
        }
        state.todos = Array.isArray(res.todos) ? res.todos : [];
        state.todosError = res.ok === false ? String(res.message || res.error || 'Unable to load Decapod todos.') : '';
      } else {
        state.todos = [];
      }
    } catch (err) {
      if (!isCurrentRepository(repositoryEpoch)) return;
      if (err && err.name === 'AbortError') return;
      state.todosLoading = false;
      const pl = err && err.payload && typeof err.payload === 'object' ? err.payload : null;
      if (pl && pl.backend && typeof pl.backend === 'object') {
        state.todoBackend = pl.backend;
      }
      if (pl && typeof pl.decapod_available === 'boolean') {
        state.decapodTodosAvailable = pl.decapod_available;
      }
      state.todosError = (err && err.message) ? String(err.message) : 'Unable to load Decapod todos.';
    }
  }

  async function submitDecapodTodo() {
    if (state.todoSubmitting || typeof adapter.createTodo !== 'function') return;
    const title = String(state.todoDraft.title || '').trim();
    if (!title) {
      state.todoError = 'Write what you want to change before queuing a todo.';
      render();
      return;
    }
    const { repoId, repositoryEpoch } = state;
    state.todoSubmitting = true;
    state.todoError = '';
    render();
    try {
      const payload = {
        title,
        priority: state.todoDraft.priority || 'medium',
      };
      const desc = String(state.todoDraft.description || '').trim();
      const tags = String(state.todoDraft.tags || '').trim();
      const scope = String(state.todoDraft.scope || '').trim();
      if (desc) payload.description = desc;
      if (tags) payload.tags = tags;
      if (scope) payload.scope = scope;
      if (state.todoRetryOperationId) payload.operation_id = state.todoRetryOperationId;
      if (state.selectionContext) payload.selection_context = state.selectionContext;

      const created = await adapter.createTodo(repoId, payload);
      if (!isCurrentRepository(repositoryEpoch)) return;
      state.todoSubmitting = false;
      state.todoRetryOperationId = '';
      state.todoReceipt = created;
      if (created && created.backend && typeof created.backend === 'object') {
        state.todoBackend = created.backend;
      }
      state.todoDraft = { title: '', description: '', priority: state.todoDraft.priority || 'medium', tags: '', scope: '' };
      const item = (created && created.todo && typeof created.todo === 'object')
        ? created.todo
        : { id: created?.id || '', title: created?.title || title, status: 'open', priority: payload.priority };
      if (item.id) {
        state.todos = [item, ...state.todos.filter((t) => String(t?.id || '') !== String(item.id))];
      }
      if (typeof opts.onTodoCreated === 'function') {
        try { opts.onTodoCreated(created); } catch (_) {   }
      }
      if (typeof opts.onCustodyActivity === 'function' && item.id) {
        try { opts.onCustodyActivity({ task_id: item.id, repo_id: repoId }); } catch (_) {   }
      }
      render();
    } catch (err) {
      if (!isCurrentRepository(repositoryEpoch)) return;
      state.todoSubmitting = false;
      const pl = err && err.payload && typeof err.payload === 'object' ? err.payload : null;
      if (pl && pl.backend && typeof pl.backend === 'object') {
        state.todoBackend = pl.backend;
      }
      if (pl && pl.operation_id) {
        state.todoRetryOperationId = String(pl.operation_id);
      }
      state.todoError = (err && err.message) ? String(err.message) : 'Failed to queue Decapod todo.';
      render();
    }
  }

  async function refresh() {
    if (state.unmounted) return;
    if (state.abortCtrl) {
      try { state.abortCtrl.abort(); } catch (_) {   }
    }
    const ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null;
    state.abortCtrl = ctrl;
    const epoch = ++state.epoch;

    state.statusLoading = true;
    state.runsError = '';
    render();

    try {
      if (typeof adapter.getStatus === 'function') {
        const st = await adapter.getStatus({ signal: ctrl ? ctrl.signal : undefined });
        if (state.unmounted || epoch !== state.epoch) return;
        state.status = st;
        state.statusLoading = false;
        state.statusError = '';
        state.decapodTodosAvailable = Boolean(st?.decapod_todos_available ?? hasTodoCapability());
        state.providerStatusUnavailable = st?.available !== true || st.provider_status === 'unavailable';
        if (st?.provider && !state.providerStatusUnavailable) {
          syncProviderFromPayload(st.provider);
        }
        notifyStatus();
      } else {
        state.status = { available: true, decapod_todos_available: hasTodoCapability() };
        state.decapodTodosAvailable = hasTodoCapability();
        state.statusLoading = false;
        notifyStatus();
      }

      if (state.status && state.status.available && typeof adapter.listRuns === 'function') {
        state.runsLoading = true;
        render();
        const res = await adapter.listRuns(state.repoId, { signal: ctrl ? ctrl.signal : undefined });
        if (state.unmounted || epoch !== state.epoch) return;
        const list = Array.isArray(res) ? res : (Array.isArray(res && res.runs) ? res.runs : []);
        state.runs = list.map(normalizeRun).filter(Boolean);
        state.runsLoading = false;
        if (state.runs.length > 0 && !state.runs.some((r) => r.run_id === state.selectedRunId)) {
          state.selectedRunId = state.runs[0].run_id;
        } else if (state.runs.length === 0) {
          state.selectedRunId = '';
        }
        notifyAttention();
        connectStream(true);
      } else {
        state.runs = [];
        state.runsLoading = false;
        closeStream();
        notifyAttention();
      }
      await Promise.all([
        refreshInbox(ctrl ? ctrl.signal : undefined),
        refreshTodos(ctrl ? ctrl.signal : undefined),
      ]);
      render();
    } catch (err) {
      if (state.unmounted || epoch !== state.epoch) return;
      if (err && err.name === 'AbortError') return;
      const message = (err && err.message) ? String(err.message) : 'Unable to reach Amnion runtime';
      if (state.statusLoading) {
        state.status = null;
        state.statusError = message;
        state.providerStatusUnavailable = true;
        closeStream();
      } else {
        state.runsError = message;
      }
      state.statusLoading = false;
      state.runsLoading = false;
      notifyStatus();
      render();
    }
  }

  function notifyStatus() {
    if (typeof opts.onStatusChange === 'function') {
      try {
        const avail = !state.statusLoading && state.status?.available === true;
        opts.onStatusChange({
          available: avail,
          loading: Boolean(state.statusLoading),
          reason: (state.status && state.status.degraded_reason) || state.statusError || '',
        });
      } catch (_) {

      }
    }
  }

  function reconcileRunDetail(runId, detail) {
    const run = normalizeRun(detail);
    if (!run || run.run_id !== runId) return false;
    const idx = state.runs.findIndex((record) => record.run_id === runId);
    const prior = state.runs[idx];
    if (prior?.repo && run.repo && prior.repo !== run.repo) return false;
    const merged = prior ? { ...prior, ...run } : run;
    merged.governance_state = classifyRunGovernanceState(merged);
    if (prior) state.runs[idx] = merged;
    else state.runs.unshift(merged);
    return true;
  }

  async function selectRun(runId, readback = false) {
    const repo = state.repoId;
    const epoch = ++state.selectionEpoch;
    const refreshEpoch = state.epoch;
    const current = () => !state.unmounted && epoch === state.selectionEpoch
      && refreshEpoch === state.epoch && repo === state.repoId && state.selectedRunId === runId;
    closeStream();
    state.selectedRunId = runId;
    state.newIntentOpen = false;
    state.actionError = '';
    render();
    if (typeof adapter.getRun === 'function' && state.status && state.status.available) {
      try {
        const detail = await adapter.getRun(repo, runId);
        if (current() && reconcileRunDetail(runId, detail)) {
          readback = true;
          notifyAttention();
          render();
        }
      } catch (_) {

      }
    }
    if (current()) connectStream(readback);
  }

  function isRunCorrelated(run) {
    const c = state.correlatedKey;
    if (!c || !run) return false;
    if (c.taskId && run.task_id && c.taskId === run.task_id) return true;
    if (c.branch && run.branch && c.branch === run.branch) return true;
    if (c.agentId && run.agent_id && c.agentId === run.agent_id) return true;
    return false;
  }

  function selectedRun() {
    return state.runs.find((r) => r.run_id === state.selectedRunId) || null;
  }

  function isCurrentRepository(epoch) {
    return !state.unmounted && state.repositoryEpoch === epoch;
  }

  async function submitNewIntent() {
    const draft = state.newIntentDraft;
    const prompt = draft.trim();
    if (!prompt || state.newIntentSubmitting) return;
    const initReq = parseNaturalInitRequest(prompt);
    if (initReq && typeof adapter.initRepo === 'function') {
      state.pendingInitTarget = { path: initReq.path, raw: initReq.raw, create_git_if_missing: false };
      state.initReceipt = null;
      state.initError = '';
      state.actionError = '';
      render();
      return;
    }
    if (typeof adapter.createIntent !== 'function') return;
    const { repoId, repositoryEpoch } = state;
    state.newIntentSubmitting = true;
    state.actionError = '';
    render();
    try {
      const payload = {
        prompt,
        mode: state.intentMode || 'read_only',
      };
      if (state.provider.reasoning_effort) {
        payload.reasoning_effort = state.provider.reasoning_effort;
      }
      if (state.selectionContext) {
        payload.selection_context = state.selectionContext;
      }
      const created = await adapter.createIntent(repoId, payload);
      if (!isCurrentRepository(repositoryEpoch)) return;
      state.newIntentSubmitting = false;
      if (state.newIntentDraft === draft) {
        state.newIntentDraft = '';
        state.newIntentOpen = false;
      }
      const norm = normalizeRun(created);
      if (norm) {
        if (norm.messages.length === 0) {
          norm.messages = [{ role: 'human', text: prompt, ts: new Date().toISOString() }];
        }
        state.runs = [norm, ...state.runs.filter((r) => r.run_id !== norm.run_id)];
        state.selectedRunId = norm.run_id;
      }
      notifyAttention();
      connectStream();
      render();
    } catch (err) {
      if (!isCurrentRepository(repositoryEpoch)) return;
      state.newIntentSubmitting = false;
      state.actionError = (err && err.message)
        ? redactAmnionSensitiveText(err.message, { promptText: prompt })
        : 'Failed to create intent';
      render();
    }
  }

  async function handleSendMessage(run) {
    const draft = state.messageDraft;
    const text = draft.trim();
    if (!run || !text || state.messageSending || typeof adapter.sendMessage !== 'function') return;
    const { repoId, repositoryEpoch } = state;
    state.messageSending = true;
    state.actionError = '';
    render();
    try {
      const payload = {
        message: text,
        mode: state.intentMode || 'read_only',
      };
      if (state.selectionContext) {
        payload.selection_context = state.selectionContext;
      }
      const resp = await adapter.sendMessage(repoId, run.run_id, payload);
      if (!isCurrentRepository(repositoryEpoch)) return;
      state.messageSending = false;
      if (state.selectedRunId === run.run_id && state.messageDraft === draft) state.messageDraft = '';
      const curIdx = state.runs.findIndex((r) => r.run_id === run.run_id);
      if (curIdx !== -1) {
        const nextRun = { ...state.runs[curIdx] };
        nextRun.messages = [...nextRun.messages, { role: 'human', text, ts: new Date().toISOString() }];
        if (resp && resp.status && !isReadinessStatus(resp.status)) nextRun.status = String(resp.status);
        state.runs[curIdx] = nextRun;
      }
      render();
    } catch (err) {
      if (!isCurrentRepository(repositoryEpoch)) return;
      state.messageSending = false;
      state.actionError = (err && err.message)
        ? redactAmnionSensitiveText(err.message, { promptText: text })
        : 'Failed to send message';
      render();
    }
  }

  async function handleRunControl(run, action) {
    if (!run || (state.runControl?.runId === run.run_id && state.runControl.pending)) return;
    const fn = action === 'cancel' ? adapter.cancelRun : (action === 'pause' ? adapter.pauseRun : adapter.resumeRun);
    if (typeof fn !== 'function') return;
    const { repoId, repositoryEpoch } = state;
    const runId = run.run_id;
    const control = { runId, pending: true, notice: '' };
    const current = () => isCurrentRepository(repositoryEpoch) && state.runControl === control;
    state.runControl = control;
    state.actionError = '';
    render();
    try {
      await fn(repoId, runId);
    } catch (err) {
      if (current()) {
        state.runControl = null;
        if (state.selectedRunId === runId) {
          state.actionError = (err && err.message)
            ? redactAmnionSensitiveText(err.message)
            : ('Failed to ' + action + ' run');
        }
        render();
      }
      return;
    }
    if (!current()) return;

    control.notice = 'Request acknowledged. Reading runtime state.';
    render();
    const prior = state.runs.find((record) => record.run_id === runId);
    let detail;
    try {
      detail = await adapter.getRun?.(repoId, runId);
    } catch (_) {

    }
    if (!current()) return;
    const latest = state.runs.find((record) => record.run_id === runId);
    const summary = detail?.summary || detail;
    const observedStatus = summary?.state || summary?.status;
    if (prior && prior === latest && summary?.freshness === 'fresh' &&
        typeof observedStatus === 'string' && observedStatus.trim() &&
        reconcileRunDetail(runId, { ...detail, status: observedStatus })) {
      state.runControl = null;
      notifyAttention();
    } else {
      control.pending = false;
      control.notice = prior?.status !== latest?.status ? '' : 'Request acknowledged. Runtime state could not be read.';
    }
    render();
  }

  async function handleSaveProvider() {
    if (state.providerSaving || typeof adapter.setProvider !== 'function') return;
    const draft = state.providerDraft;
    if (draft.provider !== state.provider.provider && !draft.base_url.trim()) {
      state.providerNotice = 'Enter the provider endpoint before applying settings.';
      render();
      return;
    }
    state.providerSaving = true;
    state.providerNotice = '';
    render();
    try {
      const body = {};
      if (draft.config_revision) {
        if (draft.provider !== state.provider.provider) body.provider = draft.provider;
        if (draft.base_url.trim() && draft.base_url.trim() !== state.provider.base_url) body.base_url = draft.base_url.trim();
        if (draft.model.trim()) body.model = draft.model.trim();
        if (draft.api_key.trim()) body.api_key = draft.api_key.trim();
        body.expected_config_revision = draft.config_revision;
        body.reasoning_effort = draft.reasoning_effort;
        if (!providerConnectionEdited() && state.provider.egress_scope) body.egress_scope = state.provider.egress_scope;
      } else {
        if (draft.provider) body.provider = draft.provider;
        if (draft.base_url.trim()) body.base_url = draft.base_url.trim();
        if (draft.model.trim()) body.model = draft.model.trim();
        if (draft.reasoning_effort) body.reasoning_effort = draft.reasoning_effort;
        if (draft.api_key.trim()) body.api_key = draft.api_key.trim();
      }
      const res = await adapter.setProvider(body);
      if (state.unmounted) return;
      state.providerSaving = false;
      state.providerFormOpen = false;
      state.providerAdvancedOpen = false;
      clearModelCatalog();
      syncProviderFromPayload(res || body);
      state.providerNotice = 'Provider settings applied for this Pincher session.';
      render();
    } catch (err) {
      if (state.unmounted) return;
      state.providerSaving = false;
      state.providerNotice = PROVIDER_FAILURES.get(err?.payload?.error) || 'Pincher could not update the provider settings.';
      render();
    }
  }

  function renderHeader() {
    const head = createEl(doc, 'div', 'dm-amnion-head');

    const titleRow = createEl(doc, 'div', 'dm-amnion-head-row');
    const titleGroup = createEl(doc, 'div', 'dm-subbar-group');
    titleGroup.appendChild(createEl(doc, 'span', 'dm-amnion-title', 'Amnion'));
    titleGroup.appendChild(createEl(doc, 'span', 'dm-mono-id', state.repoId || 'local'));
    titleRow.appendChild(titleGroup);

    const headActions = createEl(doc, 'div', 'dm-subbar-group');
    const connecting = state.statusLoading;
    const newBtn = createEl(doc, 'button', 'dm-btn dm-amnion-new-btn', '+ New');
    newBtn.type = 'button';
    newBtn.disabled = connecting;
    newBtn.setAttribute('data-amnion-action', 'new-intent');
    newBtn.addEventListener('click', () => {
      state.activeTab = 'conversation';
      state.newIntentOpen = !state.newIntentOpen;
      state.actionError = '';
      render();
    });
    headActions.appendChild(newBtn);

    if (state.status?.available === true && state.runs.length === 0) {
      const refreshBtn = createEl(doc, 'button', 'dm-btn', 'Refresh intents');
      refreshBtn.type = 'button';
      refreshBtn.disabled = connecting || state.runsLoading;
      refreshBtn.setAttribute('data-amnion-action', 'refresh-intents');
      refreshBtn.addEventListener('click', refresh);
      headActions.appendChild(refreshBtn);
    }

    const closeBtn = createEl(doc, 'button', 'dm-btn dm-btn--icon', '✕');
    closeBtn.type = 'button';
    closeBtn.setAttribute('data-amnion-action', 'close-panel');
    closeBtn.setAttribute('aria-label', 'Collapse Amnion panel');
    closeBtn.addEventListener('click', () => {
      if (typeof opts.onClose === 'function') opts.onClose();
    });
    headActions.appendChild(closeBtn);

    titleRow.appendChild(headActions);
    head.appendChild(titleRow);


    const attentionInboxCount = state.inboxItems.filter((i) => i.governance_state === 'rejected_or_blocked' || i.governance_state === 'external_blocker').length;
    const viewRow = createEl(doc, 'div', 'dm-amnion-view-tabs');
    const tabDefs = [
      { id: 'conversation', label: 'Conversation' },
    ];
    if (hasTodoCapability()) {
      tabDefs.push({ id: 'todos', label: state.todos.length > 0 ? `Todos (${state.todos.length})` : 'Todos' });
    }
    tabDefs.push({ id: 'inbox', label: attentionInboxCount > 0 ? `Inbox (${attentionInboxCount})` : 'Inbox' });
    for (const t of tabDefs) {
      const tb = createEl(doc, 'button', 'dm-pill-btn' + (state.activeTab === t.id ? ' dm-pill-btn--active' : ''), t.label);
      tb.type = 'button';
      tb.setAttribute('data-amnion-tab', t.id);
      tb.addEventListener('click', () => {
        state.activeTab = t.id;
        render();
        if (t.id === 'inbox') refreshInbox().then(() => render());
        if (t.id === 'todos') refreshTodos().then(() => render());
      });
      viewRow.appendChild(tb);
    }
    head.appendChild(viewRow);


    const st = state.status;
    const pincher = (st && st.pincher) || {};
    const decVer = pincher.embedded_decapod_version || (st && st.bundle && st.bundle.components && st.bundle.components.pincher && st.bundle.components.pincher.embedded_decapod) || '';
    const runtimeAvailable = !connecting && st?.available === true;
    const runtimeLabel = runtimeAvailable
      ? ('Pincher + Decapod ' + (decVer ? ('v' + decVer.replace(/^v/, '')) : 'native') + ' native')
      : (state.statusLoading ? 'Connecting runtime…' : 'Pincher runtime unavailable');

    const pillRow = createEl(doc, 'div', 'dm-amnion-runtime-row');
    const runtimePill = createEl(doc, 'span', 'dm-badge ' + (runtimeAvailable ? 'dm-badge--emerald' : 'dm-badge--amber'));
    runtimePill.setAttribute('data-amnion-runtime', runtimeAvailable ? 'available' : 'degraded');
    runtimePill.textContent = runtimeLabel;
    pillRow.appendChild(runtimePill);

    const provBtn = createEl(doc, 'button', 'dm-pill-btn');
    provBtn.type = 'button';
    provBtn.setAttribute('data-amnion-action', 'toggle-provider');
    const effortSuffix = state.provider.reasoning_effort ? (' · ' + state.provider.reasoning_effort) : '';
    const provLabel = connecting ? 'Checking provider…'
      : state.providerStatusUnavailable ? 'Provider status unavailable'
      : state.provider.configured
      ? ((state.provider.provider ? (state.provider.provider + ' · ') : '') + truncate(state.provider.model || 'model', 22) + effortSuffix)
      : 'Select Model & Provider';
    provBtn.textContent = provLabel;
    provBtn.disabled = connecting || state.providerSaving;
    provBtn.addEventListener('click', () => {
      if (state.providerFormOpen) {
        closeProviderForm();
      } else {
        openProviderForm();
        if (!state.provider.config_revision && state.models.length === 0) {
          loadModels({ provider: state.providerDraft.provider });
        }
      }
    });
    pillRow.appendChild(provBtn);
    head.appendChild(pillRow);
    if (streamInterrupted()) {
      const notice = createEl(doc, 'div', 'dm-amnion-callout dm-amnion-callout--amber');
      notice.setAttribute('role', 'status');
      notice.appendChild(createEl(doc, 'span', '', 'Conversation updates interrupted. '));
      const retry = createEl(doc, 'button', 'dm-link-inline', 'Refresh conversation');
      retry.type = 'button';
      retry.disabled = connecting || state.runsLoading;
      retry.setAttribute('data-amnion-action', 'refresh-conversation');
      retry.addEventListener('click', refresh);
      notice.appendChild(retry);
      head.appendChild(notice);
    }

    if (state.providerFormOpen) {
      head.appendChild(renderProviderForm());
    }
    if (state.providerNotice && !state.providerFormOpen) {
      head.appendChild(createEl(doc, 'div', 'dm-amnion-note', state.providerNotice));
    }

    return head;
  }

  function renderProviderForm() {
    const form = createEl(doc, 'div', 'dm-amnion-provider-form');
    form.setAttribute('data-amnion-provider-form', 'true');
    const draft = state.providerDraft;
    const scope = egressLabel(state.provider.egress_scope);
    if (scope) {
      const destination = ['Current provider', scope, state.provider.endpoint_host, state.provider.egress_scope === 'hosted' ? 'Cost unknown' : ''].filter(Boolean);
      form.appendChild(createEl(doc, 'div', 'dm-amnion-note', destination.join(' · ')));
    }
    if (typeof adapter.getModels === 'function') {
      const discover = createEl(doc, 'button', 'dm-btn', state.modelCatalogRequest ? 'Discovering…' : 'Discover models');
      discover.type = 'button';
      discover.disabled = Boolean(state.modelCatalogRequest || state.providerSaving);
      discover.setAttribute('data-amnion-action', 'discover-models');
      discover.addEventListener('click', loadModelCatalog);
      form.appendChild(discover);
    }
    const models = usableCatalogModels();
    let modelSelect;
    let effortSelect;
    if (models.length > 0) {
      const search = createEl(doc, 'input', 'dm-input dm-amnion-field');
      search.type = 'search';
      search.setAttribute('aria-label', 'Search discovered models');
      search.placeholder = 'Search available models';
      search.value = state.modelSearch;
      form.appendChild(search);

      modelSelect = createEl(doc, 'select', 'dm-input dm-amnion-field');
      modelSelect.setAttribute('aria-label', 'Available model');
      modelSelect.setAttribute('data-amnion-field', 'available-model');
      const showMatchingModels = () => {
        clearNode(modelSelect);
        const placeholder = createEl(doc, 'option', '', 'Choose an available model');
        placeholder.value = '';
        modelSelect.appendChild(placeholder);
        const query = state.modelSearch.trim().toLowerCase();
        for (const model of models) {
          const label = String(model.display_label || model.id);
          if (!(label + ' ' + model.id).toLowerCase().includes(query)) continue;
          const option = createEl(doc, 'option', '', label === model.id ? model.id : label + ' · ' + model.id);
          option.value = model.id;
          option.selected = model.id === draft.model;
          modelSelect.appendChild(option);
        }
      };
      search.addEventListener('input', (e) => {
        state.modelSearch = e.target.value;
        showMatchingModels();
      });
      modelSelect.addEventListener('change', (e) => {
        const model = usableCatalogModels().find((item) => item.id === e.target.value);
        if (!model) return;
        if (draft.model !== model.id) draft.reasoning_effort = '';
        draft.model = model.id;
        render();
        container.querySelector?.('[data-amnion-field="available-model"]')?.focus();
      });
      showMatchingModels();
      form.appendChild(modelSelect);

      const chosen = models.find((model) => model.id === draft.model);
      const efforts = ['effort_levels', 'boolean_thinking'].includes(chosen?.reasoning_mode) &&
        Array.isArray(chosen.supported_efforts) ? chosen.supported_efforts.filter((effort) => typeof effort === 'string' && effort !== '') : [];
      if (efforts.length > 0) {
        effortSelect = createEl(doc, 'select', 'dm-input dm-amnion-field');
        effortSelect.setAttribute('aria-label', chosen.reasoning_mode === 'boolean_thinking' ? 'Thinking' : 'Reasoning effort');
        const defaultEffort = createEl(doc, 'option', '', 'Provider default');
        defaultEffort.value = '';
        effortSelect.appendChild(defaultEffort);
        for (const effort of efforts) {
          const option = createEl(doc, 'option', '', effort);
          option.value = effort;
          option.selected = effort === draft.reasoning_effort;
          effortSelect.appendChild(option);
        }
        effortSelect.addEventListener('change', (e) => {
          draft.reasoning_effort = efforts.includes(e.target.value) ? e.target.value : '';
        });
        form.appendChild(effortSelect);
      }
    } else if (state.modelCatalog && !state.modelCatalogNotice) {
      form.appendChild(createEl(doc, 'div', 'dm-amnion-note', 'The provider listed no available models.'));
    } else if (!state.provider.config_revision && state.models.length > 0) {
      const searchInput = createEl(doc, 'input', 'dm-input dm-amnion-field');
      searchInput.type = 'search';
      searchInput.placeholder = 'Search discovered models (' + state.models.length + ')…';
      searchInput.value = state.modelSearch;
      searchInput.setAttribute('aria-label', 'Search discovered models');
      searchInput.setAttribute('data-amnion-model-search', 'true');
      searchInput.addEventListener('input', (e) => {
        state.modelSearch = e.target.value;
        render();
      });
      form.appendChild(searchInput);

      const q = state.modelSearch.trim().toLowerCase();
      const filtered = state.models.filter((m) => !q || String(m.id || '').toLowerCase().includes(q) || String(m.display_label || '').toLowerCase().includes(q)).slice(0, 12);
      const list = createEl(doc, 'div', 'dm-amnion-preset-row');
      list.setAttribute('data-amnion-model-catalog', 'true');
      for (const m of filtered) {
        const active = draft.model === m.id;
        const mBtn = createEl(doc, 'button', 'dm-pill-btn' + (active ? ' dm-pill-btn--active' : ''), truncate(m.display_label || m.id, 30));
        mBtn.type = 'button';
        mBtn.setAttribute('data-model-option', m.id);
        mBtn.addEventListener('click', () => {
          draft.model = m.id;
          const rc = resolveModelReasoningControl(m);
          if (!rc.supported) draft.reasoning_effort = '';
          render();
        });
        list.appendChild(mBtn);
      }
      form.appendChild(list);

      const activeModelDesc = state.models.find((m) => m.id === draft.model) || null;
      const rc = resolveModelReasoningControl(activeModelDesc);
      const effortWrap = createEl(doc, 'div', 'dm-amnion-runtime-row');
      effortWrap.setAttribute('data-amnion-reasoning-control', rc.supported ? rc.mode : 'unsupported');
      effortWrap.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Thinking:'));
      if (rc.supported) {
        for (const opt of rc.options) {
          const eb = createEl(doc, 'button', 'dm-pill-btn' + (draft.reasoning_effort === opt.value ? ' dm-pill-btn--active' : ''), opt.label);
          eb.type = 'button';
          eb.setAttribute('data-reasoning-effort', opt.value || 'default');
          eb.addEventListener('click', () => {
            draft.reasoning_effort = opt.value;
            render();
          });
          effortWrap.appendChild(eb);
        }
      } else {
        const disBtn = createEl(doc, 'button', 'dm-pill-btn', 'Unavailable');
        disBtn.type = 'button';
        disBtn.disabled = true;
        disBtn.setAttribute('data-reasoning-disabled', 'true');
        effortWrap.appendChild(disBtn);
        effortWrap.appendChild(createEl(doc, 'span', 'dm-amnion-note', rc.reason));
      }
      form.appendChild(effortWrap);
    }
    if (state.modelCatalogNotice) {
      const notice = createEl(doc, 'div', 'dm-amnion-note', state.modelCatalogNotice);
      notice.setAttribute('role', 'status');
      form.appendChild(notice);
    }

    const invalidateConnection = () => {
      draft.reasoning_effort = '';
      clearModelCatalog();
      if (modelSelect) modelSelect.disabled = true;
      if (effortSelect) effortSelect.disabled = true;
    };
    const settings = createEl(doc, 'details', 'dm-amnion-provider-settings');
    settings.open = state.providerSettingsOpen;
    settings.addEventListener('toggle', () => { state.providerSettingsOpen = settings.open; });
    settings.appendChild(createEl(doc, 'summary', '', 'Provider settings'));
    const fields = createEl(doc, 'div', 'dm-amnion-provider-fields');
    const presetRow = createEl(doc, 'div', 'dm-amnion-preset-row');
    for (const preset of PROVIDER_PRESETS) {
      const btn = createEl(doc, 'button', 'dm-pill-btn' + (draft.provider === preset.id ? ' dm-pill-btn--active' : ''), preset.label);
      btn.type = 'button';
      btn.setAttribute('data-provider-preset', preset.id);
      btn.addEventListener('click', () => {
        if (draft.provider !== preset.id) {
          draft.provider = preset.id;
          draft.base_url = preset.baseUrl;
          invalidateConnection();
          render();
          if (!state.provider.config_revision) {
            loadModels({ provider: preset.id, force: true });
          }
        }
      });
      presetRow.appendChild(btn);
    }
    fields.appendChild(presetRow);

    const urlInput = createEl(doc, 'input', 'dm-input dm-amnion-field');
    urlInput.type = 'url';
    urlInput.placeholder = state.provider.endpoint_host ? 'Leave blank to keep the configured endpoint' : 'Provider base URL';
    urlInput.value = draft.base_url;
    urlInput.setAttribute('aria-label', 'Provider base URL');
    urlInput.addEventListener('input', (e) => { draft.base_url = e.target.value; invalidateConnection(); });
    fields.appendChild(urlInput);

    if (!state.modelCatalog || state.modelCatalog.manual_override_allowed) {
      const modelInput = createEl(doc, 'input', 'dm-input dm-amnion-field');
      modelInput.type = 'text';
      modelInput.placeholder = 'Manual model identifier';
      modelInput.value = draft.model;
      modelInput.setAttribute('aria-label', 'Manual model identifier');
      modelInput.addEventListener('input', (e) => {
        draft.model = e.target.value;
        draft.reasoning_effort = '';
        if (modelSelect) modelSelect.value = draft.model;
        if (effortSelect) effortSelect.disabled = true;
      });
      fields.appendChild(modelInput);
    }

    const keyInput = createEl(doc, 'input', 'dm-input dm-amnion-field');
    keyInput.type = 'password';
    keyInput.placeholder = state.provider.has_api_key ? 'Leave blank to keep the configured key' : 'Session API key';
    keyInput.value = draft.api_key;
    keyInput.setAttribute('aria-label', 'Provider API key');
    keyInput.addEventListener('input', (e) => { draft.api_key = e.target.value; invalidateConnection(); });
    fields.appendChild(keyInput);
    settings.appendChild(fields);
    form.appendChild(settings);

    const actions = createEl(doc, 'div', 'dm-amnion-form-actions');
    const saveBtn = createEl(doc, 'button', 'dm-btn dm-btn--active', state.providerSaving ? 'Saving…' : 'Apply Session Provider');
    saveBtn.type = 'button';
    saveBtn.disabled = state.providerSaving;
    saveBtn.setAttribute('data-amnion-action', 'save-provider');
    saveBtn.addEventListener('click', () => handleSaveProvider());
    actions.appendChild(saveBtn);

    const cancelBtn = createEl(doc, 'button', 'dm-btn', 'Cancel');
    cancelBtn.type = 'button';
    cancelBtn.disabled = state.providerSaving;
    cancelBtn.addEventListener('click', closeProviderForm);
    actions.appendChild(cancelBtn);
    form.appendChild(actions);

    if (state.providerNotice) {
      const notice = createEl(doc, 'div', 'dm-amnion-note', state.providerNotice);
      notice.setAttribute('role', 'status');
      form.appendChild(notice);
    }
    return form;
  }

  function renderDecapodTodoSection() {
    const sec = createEl(doc, 'div', 'dm-amnion-todo-section');
    sec.setAttribute('data-amnion-todo-section', 'true');

    const headRow = createEl(doc, 'div', 'dm-amnion-spine-head');
    headRow.appendChild(createEl(doc, 'span', 'dm-panel-heading', 'Queue Todo to Decapod'));
    const backend = state.todoBackend;
    const isCloud = Boolean(backend && backend.is_cloud);
    const backendLabel = backend ? String(backend.label || (isCloud ? 'Decapod Cloud' : 'Local SQLite')) : 'Decapod CLI';
    const backendBadge = createEl(doc, 'span', 'dm-badge ' + (isCloud ? 'dm-badge--sky' : 'dm-badge--emerald'), backendLabel);
    backendBadge.setAttribute('data-amnion-todo-backend', backend ? (isCloud ? 'cloud' : 'local') : 'unknown');
    headRow.appendChild(backendBadge);
    sec.appendChild(headRow);

    sec.appendChild(createEl(doc, 'div', 'dm-amnion-note', 'Writes directly to this repository\'s elected Decapod backend with no LLM provider required.'));

    const chip = renderSelectionContextChip();
    if (chip) sec.appendChild(chip);

    if (typeof adapter.createTodo === 'function') {
      const titleInput = createEl(doc, 'input', 'dm-input dm-amnion-field');
      titleInput.type = 'text';
      titleInput.placeholder = 'Write what you want to change...';
      titleInput.value = state.todoDraft.title;
      titleInput.setAttribute('aria-label', 'Decapod todo title');
      titleInput.setAttribute('data-amnion-todo-field', 'title');
      titleInput.setAttribute('data-amnion-editor', 'todo-title');
      titleInput.addEventListener('input', (e) => { state.todoDraft.title = e.target.value; });
      titleInput.addEventListener('keydown', (e) => {
        if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
          e.preventDefault();
          submitDecapodTodo();
        }
      });
      sec.appendChild(titleInput);

      const metaRow = createEl(doc, 'div', 'dm-amnion-todo-meta-row');
      const prioSelect = createEl(doc, 'select', 'dm-input dm-amnion-todo-priority');
      prioSelect.setAttribute('aria-label', 'Todo priority');
      prioSelect.setAttribute('data-amnion-todo-field', 'priority');
      for (const p of [
        { value: 'medium', label: 'Priority: medium' },
        { value: 'high', label: 'Priority: high' },
        { value: 'critical', label: 'Priority: critical' },
        { value: 'low', label: 'Priority: low' },
      ]) {
        const opt = createEl(doc, 'option', '', p.label);
        opt.value = p.value;
        opt.selected = (state.todoDraft.priority || 'medium') === p.value;
        prioSelect.appendChild(opt);
      }
      prioSelect.addEventListener('change', (e) => { state.todoDraft.priority = e.target.value; });
      metaRow.appendChild(prioSelect);

      const detailsBtn = createEl(doc, 'button', 'dm-pill-btn', state.todoDetailsOpen ? 'Hide details' : 'Details / Tags');
      detailsBtn.type = 'button';
      detailsBtn.setAttribute('data-amnion-action', 'toggle-todo-details');
      detailsBtn.addEventListener('click', () => {
        state.todoDetailsOpen = !state.todoDetailsOpen;
        render();
      });
      metaRow.appendChild(detailsBtn);
      sec.appendChild(metaRow);

      if (state.todoDetailsOpen || state.todoDraft.description || state.todoDraft.tags || state.todoDraft.scope) {
        const descTa = createEl(doc, 'textarea', 'dm-amnion-textarea dm-amnion-todo-desc');
        descTa.placeholder = 'Optional details, constraints, or acceptance criteria...';
        descTa.value = state.todoDraft.description;
        descTa.setAttribute('aria-label', 'Decapod todo details');
        descTa.setAttribute('data-amnion-todo-field', 'description');
        descTa.setAttribute('data-amnion-editor', 'todo-description');
        descTa.addEventListener('input', (e) => { state.todoDraft.description = e.target.value; });
        sec.appendChild(descTa);

        const tagsInput = createEl(doc, 'input', 'dm-input dm-amnion-field');
        tagsInput.type = 'text';
        tagsInput.placeholder = 'Optional tags (comma-separated)';
        tagsInput.value = state.todoDraft.tags;
        tagsInput.setAttribute('aria-label', 'Decapod todo tags');
        tagsInput.setAttribute('data-amnion-todo-field', 'tags');
        tagsInput.addEventListener('input', (e) => { state.todoDraft.tags = e.target.value; });
        sec.appendChild(tagsInput);

        const scopeInput = createEl(doc, 'input', 'dm-input dm-amnion-field');
        scopeInput.type = 'text';
        scopeInput.placeholder = 'Optional scope (paths or components)';
        scopeInput.value = state.todoDraft.scope;
        scopeInput.setAttribute('aria-label', 'Decapod todo scope');
        scopeInput.setAttribute('data-amnion-todo-field', 'scope');
        scopeInput.addEventListener('input', (e) => { state.todoDraft.scope = e.target.value; });
        sec.appendChild(scopeInput);
      }

      const actRow = createEl(doc, 'div', 'dm-amnion-form-actions');
      const submitBtn = createEl(doc, 'button', 'dm-btn dm-btn--active', state.todoSubmitting ? 'Queuing…' : 'Queue Todo to Decapod');
      submitBtn.type = 'button';
      submitBtn.disabled = state.todoSubmitting;
      submitBtn.setAttribute('data-amnion-action', 'create-todo');
      submitBtn.addEventListener('click', () => submitDecapodTodo());
      actRow.appendChild(submitBtn);
      sec.appendChild(actRow);
    }

    if (state.todoError) {
      const errBox = createEl(doc, 'div', 'dm-amnion-callout dm-amnion-callout--rose');
      errBox.setAttribute('data-amnion-todo-error', 'true');
      errBox.appendChild(createEl(doc, 'div', '', state.todoError));
      if (state.todoRetryOperationId) {
        errBox.appendChild(createEl(doc, 'div', 'dm-mono-id', 'Resumable operation_id: ' + state.todoRetryOperationId));
      }
      sec.appendChild(errBox);
    }

    if (state.todoReceipt && state.todoReceipt.id) {
      const r = state.todoReceipt;
      const rBackend = r.backend && r.backend.label ? r.backend.label : backendLabel;
      const promptText = String(r.agent_prompt || formatTodoAgentPrompt(r.id, r.title));
      const receiptCard = createEl(doc, 'div', 'dm-amnion-callout dm-amnion-callout--emerald dm-amnion-todo-receipt');
      receiptCard.setAttribute('data-amnion-todo-receipt', r.id);
      const top = createEl(doc, 'div', 'dm-amnion-spine-head');
      top.appendChild(createEl(doc, 'span', 'dm-panel-heading', 'Queued ' + r.id));
      top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--emerald', rBackend));
      receiptCard.appendChild(top);
      const copyKey = 'receipt:' + r.id;
      receiptCard.appendChild(createMachinedCopyBar({
        doc,
        text: promptText,
        kind: 'prompt',
        multiline: true,
        codeClass: 'dm-mono-id dm-amnion-todo-prompt',
        buttonLabel: state.todoCopiedKey === copyKey ? 'Copied Agent Prompt' : 'Copy Agent Prompt',
        copiedLabel: 'Copied Agent Prompt',
        buttonAttrs: {
          'data-amnion-action': 'copy-todo-prompt',
          'data-todo-id': r.id,
        },
        navigator: opts.clipboard ? { clipboard: opts.clipboard } : undefined,
        onCopy: () => {
          if (!state.unmounted) {
            state.todoCopiedKey = copyKey;
            render();
          }
        },
      }));
      if (r.handoff_command) {
        receiptCard.appendChild(createMachinedCopyBar({
          doc,
          text: String(r.handoff_command),
          kind: 'command',
          compact: true,
          label: 'INSPECT',
          ariaLabel: 'Copy handoff inspect command',
        }));
      }
      sec.appendChild(receiptCard);
    }

    if (typeof adapter.listTodos === 'function') {
      const listWrap = createEl(doc, 'div', 'dm-amnion-todo-list');
      listWrap.setAttribute('data-amnion-todo-list', 'true');
      const listHead = createEl(doc, 'div', 'dm-amnion-spine-head');
      listHead.appendChild(createEl(doc, 'span', 'dm-panel-heading', 'Recent Decapod Todos'));
      const refBtn = createEl(doc, 'button', 'dm-pill-btn', state.todosLoading ? 'Loading…' : 'Refresh');
      refBtn.type = 'button';
      refBtn.disabled = state.todosLoading;
      refBtn.setAttribute('data-amnion-action', 'refresh-todos');
      refBtn.addEventListener('click', () => refreshTodos().then(() => render()));
      listHead.appendChild(refBtn);
      listWrap.appendChild(listHead);

      if (state.todosError) {
        const listErr = createEl(doc, 'div', 'dm-amnion-callout dm-amnion-callout--amber', state.todosError);
        listErr.setAttribute('data-amnion-todo-list-error', 'true');
        listWrap.appendChild(listErr);
      } else if (state.todos.length === 0) {
        listWrap.appendChild(createEl(doc, 'div', 'dm-amnion-note', state.todosLoading ? 'Loading Decapod todos…' : 'No open Decapod todos for this repository.'));
      } else {
        for (const t of state.todos.slice(0, 8)) {
          if (!t || typeof t !== 'object') continue;
          const tid = String(t.id || '');
          const tTitle = String(t.title || tid);
          const tPrio = String(t.priority || 'medium');
          const tStatus = String(t.status || 'open');
          const promptText = formatTodoAgentPrompt(tid, tTitle);
          const item = createEl(doc, 'div', 'dm-record-item dm-amnion-todo-item');
          item.setAttribute('data-amnion-todo-item', tid);
          const row = createEl(doc, 'div', 'dm-event-head');
          row.appendChild(createEl(doc, 'span', 'dm-badge ' + (tPrio === 'critical' || tPrio === 'high' ? 'dm-badge--amber' : 'dm-badge--neutral'), tPrio));
          row.appendChild(createEl(doc, 'span', 'dm-mono-id', truncate(tid, 24)));
          row.appendChild(createEl(doc, 'span', 'dm-badge', tStatus));
          item.appendChild(row);
          item.appendChild(createEl(doc, 'div', 'dm-agent-name', truncate(tTitle, 110)));
          const cKey = 'item:' + tid;
          const act = createEl(doc, 'div', 'dm-amnion-form-actions');
          const cpBtn = createEl(doc, 'button', 'dm-pill-btn', state.todoCopiedKey === cKey ? 'Copied' : 'Copy Agent Prompt');
          cpBtn.type = 'button';
          cpBtn.setAttribute('data-amnion-action', 'copy-todo-prompt');
          cpBtn.setAttribute('data-todo-id', tid);
          cpBtn.addEventListener('click', () => copyPromptText(cKey, promptText));
          act.appendChild(cpBtn);
          item.appendChild(act);
          listWrap.appendChild(item);
        }
      }
      sec.appendChild(listWrap);
    }

    return sec;
  }

  function renderDegradedState() {
    const box = createEl(doc, 'div', 'dm-amnion-degraded');
    box.setAttribute('data-amnion-degraded', 'true');
    const reason = (state.status && state.status.degraded_reason) || state.statusError || 'Local Pincher runtime is unavailable.';
    box.appendChild(createEl(doc, 'div', 'dm-amnion-degraded-title', 'Local Pincher runtime unavailable'));
    box.appendChild(createEl(doc, 'div', 'dm-amnion-note', reason));
    box.appendChild(createEl(doc, 'div', 'dm-amnion-note', 'Darkmatter read-only observation remains fully operational.'));
    const retryBtn = createEl(doc, 'button', 'dm-btn', 'Retry Runtime Check');
    retryBtn.type = 'button';
    retryBtn.addEventListener('click', () => refresh());
    box.appendChild(retryBtn);
    return box;
  }

  function renderIntentTabs() {
    const strip = createEl(doc, 'div', 'dm-amnion-tabs');
    strip.setAttribute('role', 'tablist');
    strip.setAttribute('aria-label', 'Repository intents');

    if (state.runs.length === 0) {
      strip.appendChild(createEl(doc, 'div', 'dm-amnion-note', state.runsLoading ? 'Loading repository intents…' : 'No active intents for this repository yet.'));
      return strip;
    }

    for (const run of state.runs) {
      const meta = statusMeta(run.status);
      const govObs = classifyRunGovernanceState(run);
      const correlated = isRunCorrelated(run);
      const selected = run.run_id === state.selectedRunId && !state.newIntentOpen;
      const tab = createEl(
        doc,
        'button',
        'dm-amnion-tab' + (selected ? ' dm-amnion-tab--active' : '') + (correlated ? ' dm-amnion-tab--correlated' : ''),
      );
      tab.type = 'button';
      tab.setAttribute('role', 'tab');
      tab.setAttribute('aria-selected', String(selected));
      tab.setAttribute('data-amnion-run', run.run_id);
      tab.setAttribute('data-amnion-status', meta.key);
      tab.setAttribute('data-governance-state', govObs.state);
      if (correlated) tab.setAttribute('data-amnion-correlated', 'true');

      const top = createEl(doc, 'div', 'dm-amnion-tab-top');
      top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + meta.tone, meta.cue + ' ' + meta.label));
      if (correlated) {
        top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--sky', 'Linked'));
      }
      tab.appendChild(top);
      tab.appendChild(createEl(doc, 'div', 'dm-amnion-tab-title', truncate(run.title, 44)));
      tab.addEventListener('click', () => selectRun(run.run_id));
      strip.appendChild(tab);
    }
    return strip;
  }

  function renderSelectionContextChip() {
    const ctx = state.selectionContext;
    if (!ctx) return null;
    const chip = createEl(doc, 'div', 'dm-amnion-context-chip');
    chip.setAttribute('data-amnion-context-chip', 'true');
    const left = createEl(doc, 'div', 'dm-amnion-context-chip-text');
    const kindLbl = String(ctx.entity_kind || 'entity').replace(/_/g, ' ');
    if (ctx.hypothetical_boundary) {
      const hyp = createEl(doc, 'span', 'dm-badge dm-badge--warn', 'HYPOTHETICAL');
      hyp.setAttribute('data-amnion-hypothetical', 'true');
      left.appendChild(hyp);
    }
    left.appendChild(createEl(doc, 'span', 'dm-badge', kindLbl));
    left.appendChild(createEl(doc, 'span', 'dm-mono-id', truncate(ctx.label || ctx.entity_id || ctx.repo_id, 30)));
    if (ctx.accepted_rev) {
      left.appendChild(createEl(doc, 'span', 'dm-mono-id', '@' + String(ctx.accepted_rev).slice(0, 7)));
    }
    chip.appendChild(left);
    const clearBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle dm-btn--icon', '×');
    clearBtn.type = 'button';
    clearBtn.setAttribute('data-amnion-action', 'clear-context');
    clearBtn.setAttribute('aria-label', 'Clear selection context');
    clearBtn.addEventListener('click', () => {
      state.selectionContext = null;
      render();
    });
    chip.appendChild(clearBtn);
    return chip;
  }

  function renderModeToggle() {
    const row = createEl(doc, 'div', 'dm-amnion-mode-row');
    row.setAttribute('data-amnion-mode', state.intentMode);
    for (const m of [
      { id: 'read_only', label: 'Ask (Read-Only)' },
      { id: 'governed_change', label: 'Change (Governed)' },
    ]) {
      const btn = createEl(doc, 'button', 'dm-pill-btn' + (state.intentMode === m.id ? ' dm-pill-btn--active' : ''), m.label);
      btn.type = 'button';
      btn.setAttribute('data-amnion-mode-btn', m.id);
      btn.addEventListener('click', () => {
        state.intentMode = m.id;
        render();
      });
      row.appendChild(btn);
    }
    return row;
  }

  function renderInboxView() {
    const wrap = createEl(doc, 'div', 'dm-amnion-inbox');
    wrap.setAttribute('data-amnion-inbox', 'true');
    wrap.setAttribute('data-mandatory-approval-ui', 'false');

    const filterRow = createEl(doc, 'div', 'dm-amnion-preset-row');
    const counts = {
      all: state.inboxItems.length,
      rejected_or_blocked: state.inboxItems.filter((i) => i.governance_state === 'rejected_or_blocked').length,
      external_blocker: state.inboxItems.filter((i) => i.governance_state === 'external_blocker').length,
      evidence_pending: state.inboxItems.filter((i) => i.governance_state === 'evidence_pending').length,
      autonomous_remediation: state.inboxItems.filter((i) => i.governance_state === 'autonomous_remediation').length,
      verified_completion: state.inboxItems.filter((i) => i.governance_state === 'verified_completion').length,
    };
    for (const f of [
      { id: 'all', label: `All (${counts.all})` },
      { id: 'rejected_or_blocked', label: `Rejected / Blocked (${counts.rejected_or_blocked})` },
      { id: 'external_blocker', label: `External (${counts.external_blocker})` },
      { id: 'evidence_pending', label: `Evidence Pending (${counts.evidence_pending})` },
      { id: 'autonomous_remediation', label: `Autonomous (${counts.autonomous_remediation})` },
      { id: 'verified_completion', label: `Verified (${counts.verified_completion})` },
    ]) {
      const b = createEl(doc, 'button', 'dm-pill-btn' + (state.inboxFilter === f.id ? ' dm-pill-btn--active' : ''), f.label);
      b.type = 'button';
      b.setAttribute('data-inbox-filter', f.id);
      b.addEventListener('click', () => { state.inboxFilter = f.id; render(); });
      filterRow.appendChild(b);
    }
    wrap.appendChild(filterRow);

    const visible = state.inboxItems.filter((i) => {
      if (state.inboxFilter === 'all') return true;
      return i.governance_state === state.inboxFilter;
    });

    if (visible.length === 0) {
      wrap.appendChild(createEl(doc, 'div', 'dm-amnion-note', state.inboxLoading ? 'Loading portfolio inbox…' : 'No items in this governance state.'));
      return wrap;
    }

    for (const item of visible) {
      const gm = governanceStateMeta(item.governance_state);
      const card = createEl(doc, 'div', 'dm-record-item dm-amnion-inbox-item');
      card.setAttribute('data-inbox-item', item.id);
      card.setAttribute('data-inbox-category', item.governance_state);
      card.setAttribute('data-governance-state', item.governance_state);
      const top = createEl(doc, 'div', 'dm-event-head');
      top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + gm.tone, gm.cue + ' ' + gm.label));
      if (item.repo_name) top.appendChild(createEl(doc, 'span', 'dm-mono-id', truncate(item.repo_name, 22)));
      card.appendChild(top);
      card.appendChild(createEl(doc, 'div', 'dm-agent-name', item.title));
      if (item.explanation) {
        card.appendChild(createEl(doc, 'div', 'dm-agent-task', truncate(item.explanation, 160)));
      }
      if (item.run_id) {
        const actRow = createEl(doc, 'div', 'dm-amnion-form-actions');
        const openBtn = createEl(doc, 'button', 'dm-btn', 'Open Run');
        openBtn.type = 'button';
        openBtn.addEventListener('click', () => {
          state.activeTab = 'conversation';
          state.selectedRunId = item.run_id;
          selectRun(item.run_id);
        });
        actRow.appendChild(openBtn);
        card.appendChild(actRow);
      }
      wrap.appendChild(card);
    }
    return wrap;
  }

  function renderNewIntentComposer() {
    const box = createEl(doc, 'div', 'dm-amnion-new-box');
    box.setAttribute('data-amnion-new-intent', 'true');
    const isReadOnly = state.intentMode === 'read_only';
    box.appendChild(createEl(doc, 'div', 'dm-panel-heading', isReadOnly ? 'Contextual Read-Only Inquiry' : 'New Governed Intent'));
    const chip = renderSelectionContextChip();
    if (chip) box.appendChild(chip);
    box.appendChild(renderModeToggle());
    if (isReadOnly) {
      box.appendChild(createEl(doc, 'div', 'dm-amnion-note', 'Read-only inquiry: investigates architecture and evidence without repository mutations.'));
    }
    if (!state.provider.configured && !state.providerStatusUnavailable) {
      box.appendChild(createEl(doc, 'div', 'dm-amnion-callout dm-amnion-callout--amber', 'No provider key configured yet. Configure a session provider above before dispatching an intent.'));
    }
    const ta = createEl(doc, 'textarea', 'dm-amnion-textarea');
    ta.placeholder = isReadOnly
      ? ('Ask a read-only question about ' + ((state.selectionContext && state.selectionContext.label) || state.repoId || 'this repository') + '…')
      : ('Describe the governed change, constraints, and proof expectations for ' + (state.repoId || 'this repository') + '…');
    ta.value = state.newIntentDraft;
    ta.setAttribute('aria-label', 'New intent prompt');
    ta.setAttribute('data-amnion-editor', 'new-intent');
    ta.addEventListener('input', (e) => { state.newIntentDraft = e.target.value; });
    ta.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
        e.preventDefault();
        submitNewIntent();
      }
    });
    box.appendChild(ta);

    if (state.pendingInitTarget) {
      const card = createEl(doc, 'div', 'dm-amnion-callout dm-amnion-callout--sky');
      card.setAttribute('data-amnion-init-confirm', 'true');
      card.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Confirm Decapod Local Initialization'));
      card.appendChild(createEl(doc, 'div', 'dm-mono-id', 'Target: ' + state.pendingInitTarget.path));
      card.appendChild(createEl(doc, 'div', 'dm-amnion-note', 'Runs canonical Decapod init locally (account-free, zero Cloud conversion). Does not silently run git init.'));
      const iActs = createEl(doc, 'div', 'dm-amnion-form-actions');
      const goBtn = createEl(doc, 'button', 'dm-btn dm-btn--active', state.initSubmitting ? 'Initializing…' : 'Initialize Decapod');
      goBtn.type = 'button';
      goBtn.setAttribute('data-amnion-action', 'confirm-init-repo');
      goBtn.addEventListener('click', () => executeRepoInit(false));
      iActs.appendChild(goBtn);
      const cancelInit = createEl(doc, 'button', 'dm-btn', 'Cancel');
      cancelInit.type = 'button';
      cancelInit.addEventListener('click', () => { state.pendingInitTarget = null; state.initError = ''; render(); });
      iActs.appendChild(cancelInit);
      card.appendChild(iActs);
      if (state.initError) {
        card.appendChild(createEl(doc, 'div', 'dm-amnion-note', state.initError));
      }
      box.appendChild(card);
    }
    if (state.initReceipt) {
      const rCard = createEl(doc, 'div', 'dm-amnion-callout dm-amnion-callout--emerald');
      rCard.setAttribute('data-amnion-init-receipt', String(state.initReceipt.status || 'ok'));
      rCard.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Decapod Initialization: ' + String(state.initReceipt.status || 'ok')));
      if (state.initReceipt.canonical_path) {
        rCard.appendChild(createEl(doc, 'div', 'dm-mono-id', state.initReceipt.canonical_path));
      }
      if (state.initReceipt.message) {
        rCard.appendChild(createEl(doc, 'div', 'dm-amnion-note', String(state.initReceipt.message)));
      }
      if (Array.isArray(state.initReceipt.entrypoints_verified) && state.initReceipt.entrypoints_verified.length > 0) {
        rCard.appendChild(createEl(doc, 'div', 'dm-mono-id', 'Verified: ' + state.initReceipt.entrypoints_verified.join(', ')));
      }
      if (state.initReceipt.external_agent_handoff) {
        const handoff = state.initReceipt.external_agent_handoff;
        const handoffText = typeof handoff === 'string'
          ? handoff
          : (handoff && typeof handoff.guidance === 'string' ? handoff.guidance : '');
        if (handoffText) {
          rCard.appendChild(createEl(doc, 'div', 'dm-amnion-note', handoffText));
        }
      }
      box.appendChild(rCard);
    }

    const actions = createEl(doc, 'div', 'dm-amnion-form-actions');
    const submitBtn = createEl(
      doc,
      'button',
      'dm-btn dm-btn--active',
      state.newIntentSubmitting ? 'Dispatching…' : (isReadOnly ? 'Ask (Read-Only)' : 'Start Governed Intent'),
    );
    submitBtn.type = 'button';
    submitBtn.setAttribute('data-amnion-action', 'submit-intent');
    submitBtn.addEventListener('click', () => submitNewIntent());
    actions.appendChild(submitBtn);
    box.appendChild(actions);
    return box;
  }

  function renderCustodySpine(run) {
    const spine = createEl(doc, 'div', 'dm-amnion-spine');
    spine.setAttribute('data-amnion-custody-spine', 'true');

    const head = createEl(doc, 'div', 'dm-amnion-spine-head');
    head.appendChild(createEl(doc, 'span', 'dm-panel-heading', 'Custody Spine'));
    const meta = statusMeta(run.status);
    head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + meta.tone, meta.cue + ' ' + meta.label));
    spine.appendChild(head);

    const kv = createEl(doc, 'div', 'dm-kv-grid');
    const fields = [
      ['Task ID', run.task_id],
      ['Branch', run.branch],
      ['Worktree', run.worktree],
      ['Commit', run.commit_sha ? run.commit_sha.slice(0, 10) : ''],
      ['Transport', run.transport],
      ['Provider', run.inference_binding?.provider],
      ['Model', run.inference_binding?.model],
      ['Reasoning effort', run.inference_binding?.reasoning_effort],
      ['Inference', egressLabel(run.inference_binding?.egress_scope)],
    ];
    for (const [k, v] of fields) {
      if (!v) continue;
      kv.appendChild(createEl(doc, 'div', 'dm-kv-key', k));
      kv.appendChild(createEl(doc, 'div', 'dm-kv-val dm-mono-id', v));
    }
    if (kv.children.length > 0) {
      spine.appendChild(kv);
    } else {
      spine.appendChild(createEl(doc, 'div', 'dm-amnion-note', 'Awaiting Decapod custody binding…'));
    }


    const jumpRow = createEl(doc, 'div', 'dm-amnion-jumps');
    const lenses = [
      { id: 'work', label: 'Work' },
      { id: 'topology', label: 'Topology' },
      { id: 'proofs', label: 'Proofs' },
      { id: 'manifold', label: 'Manifold' },
      { id: 'evolution', label: 'Evolution' },
    ];
    for (const l of lenses) {
      const chip = createEl(doc, 'button', 'dm-pill-btn', l.label);
      chip.type = 'button';
      chip.setAttribute('data-amnion-jump', l.id);
      chip.addEventListener('click', () => {
        if (typeof opts.onJumpToDarkmatter === 'function') {
          opts.onJumpToDarkmatter({
            lens: l.id,
            taskId: run.task_id,
            branch: run.branch,
            commitSha: run.commit_sha,
            agentId: run.agent_id,
          });
        }
      });
      jumpRow.appendChild(chip);
    }
    spine.appendChild(jumpRow);

    return spine;
  }

  function renderGovernanceStateCard(run) {
    const obs = classifyRunGovernanceState(run);
    const gm = governanceStateMeta(obs.state);

    const card = createEl(doc, 'div', 'dm-amnion-governance-card dm-amnion-governance-card--' + obs.state);
    card.setAttribute('data-amnion-governance-card', 'true');
    card.setAttribute('data-governance-state', obs.state);
    card.setAttribute('data-mandatory-approval-ui', 'false');
    if (obs.ceremony_suppressed) card.setAttribute('data-ceremony-suppressed', 'true');
    if (obs.external_prerequisite) card.setAttribute('data-external-blocker', 'true');

    const head = createEl(doc, 'div', 'dm-amnion-spine-head');
    const stateBadge = createEl(doc, 'span', 'dm-badge dm-badge--' + gm.tone, gm.cue + ' ' + gm.label);
    stateBadge.setAttribute('data-governance-state-badge', obs.state);
    head.appendChild(stateBadge);
    head.appendChild(createEl(doc, 'span', 'dm-mono-id', 'session-native'));
    card.appendChild(head);

    card.appendChild(createEl(doc, 'div', 'dm-amnion-note', obs.reason || gm.description));

    const target = run.repo || run.repo_id;
    const context = [
      target && ('Repository ' + target),
      run.scope && ('Scope ' + run.scope),
      (obs.candidate_sha || run.commit_sha) && ('Candidate ' + String(obs.candidate_sha || run.commit_sha).slice(0, 12)),
      obs.external_category && ('Prerequisite ' + obs.external_category),
      obs.external_host && ('External service ' + obs.external_host),
    ].filter(Boolean);
    if (context.length > 0) {
      const metaList = createEl(doc, 'ul', 'dm-amnion-note');
      metaList.setAttribute('data-amnion-governance-meta', 'true');
      for (const line of context) metaList.appendChild(createEl(doc, 'li', '', line));
      card.appendChild(metaList);
    }

    if (obs.ceremony_suppressed) {
      card.appendChild(createEl(
        doc,
        'div',
        'dm-amnion-note',
        'Session-native autonomous adjudication active: zero mandatory approval, consent, or passkey prompt required.',
      ));
    }

    if (obs.state === 'external_blocker') {
      card.appendChild(createEl(
        doc,
        'div',
        'dm-amnion-note',
        'Genuine external prerequisite observed truthfully without synthetic approval or Decapod approval UI.',
      ));
      const actRow = createEl(doc, 'div', 'dm-amnion-form-actions');
      const refreshBtn = createEl(doc, 'button', 'dm-btn', 'Refresh Status');
      refreshBtn.type = 'button';
      refreshBtn.setAttribute('data-amnion-action', 'refresh-external-blocker');
      refreshBtn.addEventListener('click', () => refresh());
      actRow.appendChild(refreshBtn);
      card.appendChild(actRow);
    }

    if (obs.state === 'verified_completion' && obs.receipt_verified) {
      const kv = createEl(doc, 'div', 'dm-kv-grid');
      kv.setAttribute('data-amnion-verified-receipt', 'true');
      const proofRows = [
        ['Receipt ID', obs.receipt_id],
        ['Candidate SHA', obs.candidate_sha ? obs.candidate_sha.slice(0, 12) : ''],
        ['Authority Basis', obs.authority_basis || 'decapod_canonical_validation'],
        ['Receipt Digest', obs.canonical_ack_sha256 ? obs.canonical_ack_sha256.slice(0, 16) : ''],
      ].filter(([, val]) => Boolean(val));
      for (const [k, v] of proofRows) {
        kv.appendChild(createEl(doc, 'div', 'dm-kv-key', k));
        kv.appendChild(createEl(doc, 'div', 'dm-kv-val dm-mono-id', v));
      }
      card.appendChild(kv);
    }

    return card;
  }

  function renderThreadAndMilestones(run) {
    const thread = createEl(doc, 'div', 'dm-amnion-thread');
    thread.setAttribute('data-amnion-thread', 'true');

    for (const msg of run.messages) {
      const role = String(msg.role || 'assistant').toLowerCase();
      const bubble = createEl(doc, 'div', 'dm-amnion-msg dm-amnion-msg--' + (role === 'human' || role === 'user' ? 'human' : 'assistant'));
      bubble.appendChild(createEl(doc, 'div', 'dm-amnion-msg-role', role === 'human' || role === 'user' ? 'Human' : 'Pincher'));
      bubble.appendChild(createEl(doc, 'div', 'dm-amnion-msg-text', String(msg.text || msg.content || '')));
      thread.appendChild(bubble);
    }

    const live = createEl(doc, 'div', 'dm-amnion-msg dm-amnion-msg--assistant dm-amnion-msg--streaming');
    live.hidden = !run.streaming_text;
    live.appendChild(createEl(doc, 'div', 'dm-amnion-msg-role', streamInterrupted() ? 'Pincher · interrupted' : 'Pincher · streaming'));
    const streamingText = createEl(doc, 'div', 'dm-amnion-msg-text', run.streaming_text || '');
    live.appendChild(streamingText);
    thread.appendChild(live);
    streamView = { runId: run.run_id, bubble: live, text: streamingText };


    if (run.milestones.length > 0) {
      const msWrap = createEl(doc, 'div', 'dm-amnion-milestones');
      for (const ms of run.milestones) {
        const det = createEl(doc, 'details', 'dm-raw-details dm-amnion-milestone');
        const kind = String(ms.kind || 'milestone');
        const sum = createEl(doc, 'summary', 'dm-raw-summary', '[' + kind + '] ' + String(ms.title || ms.label || ms.summary || 'Event'));
        det.appendChild(sum);
        if (ms.detail || ms.log) {
          det.appendChild(createEl(doc, 'pre', 'dm-json-pre', String(ms.detail || ms.log)));
        }
        msWrap.appendChild(det);
      }
      thread.appendChild(msWrap);
    }

    return thread;
  }

  function renderEvidenceSection(run) {
    const sec = createEl(doc, 'div', 'dm-amnion-evidence');
    sec.setAttribute('data-amnion-evidence', 'true');

    const hasAny = run.touched_files.length > 0 || run.denied_actions.length > 0 || run.validations.length > 0 || run.proofs.length > 0;
    if (hasAny) {
      const det = createEl(doc, 'details', 'dm-raw-details');
      det.appendChild(createEl(
        doc,
        'summary',
        'dm-raw-summary',
        `Evidence (${run.touched_files.length} files · ${run.denied_actions.length} denied · ${run.validations.length} checks · ${run.proofs.length} proofs)`,
      ));

      if (run.touched_files.length > 0) {
        det.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Touched Files'));
        const fList = createEl(doc, 'div', 'dm-mono-list');
        for (const f of run.touched_files) {
          fList.appendChild(createEl(doc, 'div', 'dm-mono-id', String(f)));
        }
        det.appendChild(fList);
      }

      if (run.denied_actions.length > 0) {
        det.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Denied Actions'));
        for (const d of run.denied_actions) {
          const item = createEl(doc, 'div', 'dm-record-item');
          const txt = typeof d === 'string' ? d : (String(d.action || d.tool || 'denied') + (d.reason ? ': ' + d.reason : ''));
          item.appendChild(createEl(doc, 'div', 'dm-agent-name', txt));
          det.appendChild(item);
        }
      }

      if (run.validations.length > 0) {
        det.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Runtime Validation Reports'));
        for (const v of run.validations) {
          const item = createEl(doc, 'div', 'dm-record-item');
          const vStatus = String(v.status || 'unknown');
          const tone = vStatus === 'failed' ? 'rose' : 'sky';
          const row = createEl(doc, 'div', 'dm-event-head');
          row.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + tone, vStatus));
          row.appendChild(createEl(doc, 'span', 'dm-agent-name', String(v.name || v.gate || 'validation')));
          item.appendChild(row);
          if (v.cause || v.summary) {
            item.appendChild(createEl(doc, 'div', 'dm-agent-task', String(v.cause || v.summary)));
          }
          det.appendChild(item);
        }
      }

      if (run.proofs.length > 0) {
        det.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Runtime Proof Reports'));
        const liveRead = !state.statusLoading && !state.runsLoading && !streamInterrupted();
        for (const p of run.proofs) {
          const item = createEl(doc, 'div', 'dm-record-item');
          const row = createEl(doc, 'div', 'dm-event-head');
          const app = resolveProofApplicability(p, run.commit_sha, run);
          let appTone = 'neutral';
          let appLabel = app;
          if (app === 'current_verified') {
            appTone = liveRead ? 'emerald' : 'amber';
            appLabel = liveRead ? 'Current Verified' : 'Verified (reconnecting)';
          } else if (app === 'failed' || app === 'denied' || app === 'contradictory' || app === 'persistence_failed' || app === 'synthetic_receipt') {
            appTone = 'rose';
          } else if (app === 'historical_stale_head' || app === 'custody_retired' || app === 'stale' || app === 'partial' || app === 'missing' || app === 'unsupported' || app.startsWith('mismatched_')) {
            appTone = 'amber';
          }
          const badge = createEl(doc, 'span', 'dm-badge dm-badge--' + appTone, appLabel);
          badge.setAttribute('data-amnion-proof-applicability', app);
          row.appendChild(badge);
          row.appendChild(createEl(doc, 'span', 'dm-mono-id', String((p && (p.id || p.receipt_id || p.receipt)) || p)));
          item.appendChild(row);
          if (p && p.summary) item.appendChild(createEl(doc, 'div', 'dm-agent-task', String(p.summary)));
          det.appendChild(item);
        }
      }

      sec.appendChild(det);
    }


    const ctrlRow = createEl(doc, 'div', 'dm-amnion-controls');
    const control = state.runControl?.runId === run.run_id ? state.runControl : null;
    const stKey = statusMeta(run.status).key;
    if (['working', 'created', 'verifying', 'autonomous_remediation', 'evidence_pending'].includes(stKey)) {
      const cancelBtn = createEl(doc, 'button', 'dm-btn', 'Cancel Run');
      cancelBtn.type = 'button';
      cancelBtn.disabled = Boolean(control?.pending);
      cancelBtn.setAttribute('data-amnion-action', 'cancel-run');
      cancelBtn.addEventListener('click', () => handleRunControl(run, 'cancel'));
      ctrlRow.appendChild(cancelBtn);
      if (typeof adapter.pauseRun === 'function') {
        const pauseBtn = createEl(doc, 'button', 'dm-btn', 'Pause Run');
        pauseBtn.type = 'button';
        pauseBtn.disabled = Boolean(control?.pending);
        pauseBtn.setAttribute('data-amnion-action', 'pause-run');
        pauseBtn.addEventListener('click', () => handleRunControl(run, 'pause'));
        ctrlRow.appendChild(pauseBtn);
      }
    }
    if (['interrupted', 'blocked', 'rejected_or_blocked', 'validation_failed', 'external_blocker'].includes(stKey)) {
      const resumeBtn = createEl(doc, 'button', 'dm-btn dm-btn--active', 'Resume Run');
      resumeBtn.type = 'button';
      resumeBtn.disabled = Boolean(control?.pending);
      resumeBtn.setAttribute('data-amnion-action', 'resume-run');
      resumeBtn.addEventListener('click', () => handleRunControl(run, 'resume'));
      ctrlRow.appendChild(resumeBtn);
    }
    if (ctrlRow.children.length > 0) {
      sec.appendChild(ctrlRow);
    }
    if (control?.notice) {
      const notice = createEl(doc, 'div', 'dm-amnion-note', control.notice);
      notice.setAttribute('role', 'status');
      sec.appendChild(notice);
    }
    return sec;
  }

  function renderFollowupComposer(run) {
    const bar = createEl(doc, 'div', 'dm-amnion-composer');
    const input = createEl(doc, 'input', 'dm-input dm-amnion-composer-input');
    input.type = 'text';
    input.placeholder = 'Send follow-up guidance to ' + run.run_id + '…';
    input.value = state.messageDraft;
    input.setAttribute('aria-label', 'Follow-up message');
    input.setAttribute('data-amnion-editor', 'follow-up');
    input.addEventListener('input', (e) => { state.messageDraft = e.target.value; });
    input.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
        e.preventDefault();
        handleSendMessage(run);
      }
    });
    bar.appendChild(input);

    const sendBtn = createEl(doc, 'button', 'dm-btn dm-btn--active', state.messageSending ? '…' : 'Send');
    sendBtn.type = 'button';
    sendBtn.setAttribute('data-amnion-action', 'send-message');
    sendBtn.addEventListener('click', () => handleSendMessage(run));
    bar.appendChild(sendBtn);
    return bar;
  }

  function render() {
    if (state.unmounted) return;
    const active = selectedRun();
    const editorScope = JSON.stringify([state.repoId, state.newIntentOpen || !active, active?.run_id || '']);
    const sameScope = renderedEditorScope === editorScope;
    const activeElement = doc.activeElement;
    const editorKey = sameScope && container.contains?.(activeElement) ? activeElement?.getAttribute('data-amnion-editor') : '';
    const selection = editorKey ? [activeElement.selectionStart, activeElement.selectionEnd, activeElement.selectionDirection] : null;
    const scrollTop = sameScope ? bodyRef?.scrollTop : undefined;
    renderedEditorScope = editorScope;
    streamView = null;
    clearNode(container);

    container.appendChild(renderHeader());

    const body = createEl(doc, 'div', 'dm-amnion-body');
    bodyRef = body;
    container.appendChild(body);
    if (state.actionError) {
      body.appendChild(createEl(doc, 'div', 'dm-amnion-callout dm-amnion-callout--rose', state.actionError));
    }

    if (state.statusLoading && !state.status) return;

    if (!state.statusLoading && (!state.status || !state.status.available)) {
      body.appendChild(renderDegradedState());
      if (isTodoReady()) {
        body.appendChild(renderDecapodTodoSection());
      }
      return;
    }

    if (state.activeTab === 'todos' && hasTodoCapability()) {
      body.appendChild(renderDecapodTodoSection());
      return;
    }

    if (state.providerStatusUnavailable) {
      body.appendChild(createEl(doc, 'div', 'dm-amnion-callout dm-amnion-callout--amber',
        'Refresh to check provider status.'));
    } else if (!state.provider.configured && !state.providerFormOpen) {
      const hint = createEl(doc, 'div', 'dm-amnion-callout dm-amnion-callout--amber');
      hint.appendChild(createEl(doc, 'span', '', 'Provider not configured. '));
      const cfgBtn = createEl(doc, 'button', 'dm-link-inline', 'Configure provider');
      cfgBtn.type = 'button';
      cfgBtn.addEventListener('click', openProviderForm);
      hint.appendChild(cfgBtn);
      if (isTodoReady()) {
        hint.appendChild(createEl(doc, 'span', '', ' Or '));
        const todoLink = createEl(doc, 'button', 'dm-link-inline', 'Queue Todo to Decapod');
        todoLink.type = 'button';
        todoLink.setAttribute('data-amnion-action', 'open-todos-tab');
        todoLink.addEventListener('click', () => {
          state.activeTab = 'todos';
          render();
          refreshTodos().then(() => render());
        });
        hint.appendChild(todoLink);
      }
      body.appendChild(hint);
    }

    if (state.activeTab === 'inbox') {
      body.appendChild(renderInboxView());
      return;
    }

    const chipTop = !state.newIntentOpen ? renderSelectionContextChip() : null;
    if (chipTop) body.appendChild(chipTop);

    body.appendChild(renderIntentTabs());

    if (state.newIntentOpen || !active) {
      body.appendChild(renderNewIntentComposer());
    } else {
      body.appendChild(renderCustodySpine(active));
      body.appendChild(renderGovernanceStateCard(active));
      body.appendChild(renderThreadAndMilestones(active));
      body.appendChild(renderEvidenceSection(active));
      container.appendChild(renderFollowupComposer(active));
    }

    if (editorKey) {
      const replacement = Array.from(container.querySelectorAll('[data-amnion-editor]')).find((editor) => editor.getAttribute('data-amnion-editor') === editorKey);
      if (replacement) {
        replacement.focus({ preventScroll: true });
        if (selection[0] !== null) replacement.setSelectionRange(...selection);
      }
    }
    if (scrollTop !== undefined) body.scrollTop = scrollTop;
  }

  render();
  refresh();

  return {
    setRepository(repoId) {
      if (state.unmounted) return;
      const next = repoId || '';
      if (next === state.repoId) return;
      ++state.repositoryEpoch;
      ++state.selectionEpoch;
      state.repoId = next;
      state.interruptedStream = null;
      clearModelCatalog();
      state.selectedRunId = '';
      state.runs = [];
      state.correlatedKey = null;
      state.newIntentOpen = false;
      state.newIntentDraft = '';
      state.newIntentSubmitting = false;
      state.messageDraft = '';
      state.messageSending = false;
      state.runControl = null;
      state.actionError = '';
      state.todos = [];
      state.todosError = '';
      state.todoBackend = null;
      state.todoReceipt = null;
      state.todoError = '';
      state.todoRetryOperationId = '';
      state.todoCopiedKey = '';
      closeStream();
      refresh();
    },
    highlightCorrelation(corr) {
      if (state.unmounted) return;
      state.correlatedKey = corr || null;
      if (corr) {
        const match = state.runs.find((r) => isRunCorrelated(r));
        if (match && match.run_id !== state.selectedRunId) {
          selectRun(match.run_id);
          return;
        }
      }
      render();
    },
    setSelectionContext(ctx, { openComposer = false, mode } = {}) {
      if (state.unmounted) return;
      state.selectionContext = ctx ? { schema_version: 'selection.context.v1', ...ctx } : null;
      if (mode === 'read_only' || mode === 'governed_change') {
        state.intentMode = mode;
      }
      if (openComposer) {
        state.activeTab = 'conversation';
        state.newIntentOpen = true;
      }
      render();
    },
    setOpen(open) {
      state.open = Boolean(open);
      if (!state.open && state.modelCatalogRequest) {
        clearModelCatalog();
        render();
      }
    },
    refresh,
    getState() {
      return {
        repoId: state.repoId,
        available: !state.statusLoading && state.status?.available === true,
        providerConfigured: !state.statusLoading && !state.providerStatusUnavailable && Boolean(state.provider.configured),
        runsCount: state.runs.length,
        selectedRunId: state.selectedRunId,
        attentionLevel: computeAttentionLevel(),
        correlatedKey: state.correlatedKey,
        selectionContext: state.selectionContext,
        intentMode: state.intentMode,
        activeTab: state.activeTab,
        inboxCount: state.inboxItems.length,
        decapodTodosAvailable: state.decapodTodosAvailable,
        todosCount: state.todos.length,
        todoBackend: state.todoBackend,
      };
    },
    unmount() {
      state.unmounted = true;
      clearModelCatalog();
      closeStream();
      streamView = null;
      bodyRef = null;
      if (state.abortCtrl) {
        try { state.abortCtrl.abort(); } catch (_) {   }
        state.abortCtrl = null;
      }
      clearNode(container);
    },
  };
}
