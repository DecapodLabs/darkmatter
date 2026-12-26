import {
  computeNormalizedLaplacianSpectral3D,
  computeCondensationDAGPotential,
  alignLayoutProcrustes,
} from './topology_layout.js';








export const SUBSTRATE_SUBJECT_CONTRACT = 'darkmatter.substrate_subject.v1';

export function canonicalSubjectIdentity(input) {
  const raw = input && typeof input === 'object' ? input : {};
  const repo = String(raw.repo || raw.repoKey || '').trim();
  const kind = String(raw.kind || 'component').trim().toLowerCase();
  const id = String(raw.id || raw.primitive_id || '').trim();
  const sourceRev = String(raw.source_rev || raw.commit_sha || raw.rev || '').trim().toLowerCase();
  const treeSha = String(raw.tree_sha || '').trim().toLowerCase();
  const govWatermark = String(raw.governance_watermark || '').trim();
  const hypothetical = Boolean(raw.hypothetical);
  const key = [repo, kind, id, sourceRev || 'unpinned', hypothetical ? 'hypothetical' : 'observed'].join('::');
  return Object.freeze({
    schema_version: SUBSTRATE_SUBJECT_CONTRACT,
    key,
    repo,
    kind,
    id,
    source_rev: sourceRev,
    tree_sha: treeSha,
    governance_watermark: govWatermark,
    hypothetical,
    authoritative_proof: false,
  });
}

export function subjectsEqual(a, b) {
  const left = canonicalSubjectIdentity(a);
  const right = canonicalSubjectIdentity(b);
  return left.key === right.key && left.tree_sha === right.tree_sha;
}

export function buildTypedSpatialQueryEnvelope({ subject, queryKind, representation = 'mesh', sliceId = '' } = {}) {
  const canonical = canonicalSubjectIdentity(subject);
  return Object.freeze({
    schema_version: 'darkmatter.spatial_query_envelope.v1',
    query_kind: String(queryKind || 'inspect').trim().toLowerCase(),
    representation: String(representation || 'mesh').trim().toLowerCase(),
    slice_id: String(sliceId || '').trim(),
    subject: canonical,
    mutates_repository: false,
    governance_authority: 'none',
  });
}




export function computeSliceMembershipDelta(beforeIds, afterIds) {
  const before = new Set(Array.isArray(beforeIds) ? beforeIds.map(String) : []);
  const after = new Set(Array.isArray(afterIds) ? afterIds.map(String) : []);
  const added = [];
  const removed = [];
  const retained = [];
  for (const id of after) {
    if (before.has(id)) retained.push(id);
    else added.push(id);
  }
  for (const id of before) {
    if (!after.has(id)) removed.push(id);
  }
  added.sort();
  removed.sort();
  retained.sort();
  return Object.freeze({
    schema_version: 'darkmatter.slice_delta.v1',
    added: Object.freeze(added),
    removed: Object.freeze(removed),
    retained: Object.freeze(retained),
    conserved: added.length + retained.length === after.size && removed.length + retained.length === before.size,
  });
}

export function reconcileCoordinatedSelection({ selectedId, canonicalMemberIds, visibleInViewportIds } = {}) {
  const id = String(selectedId || '').trim();
  const members = new Set(Array.isArray(canonicalMemberIds) ? canonicalMemberIds.map(String) : []);
  const visible = new Set(Array.isArray(visibleInViewportIds) ? visibleInViewportIds.map(String) : []);
  if (!id || !members.has(id)) {
    return Object.freeze({ selected_id: '', in_canonical_slice: false, visible_in_viewport: false, preserved: false });
  }
  return Object.freeze({
    selected_id: id,
    in_canonical_slice: true,
    visible_in_viewport: visible.has(id),
    preserved: true,
  });
}




export function reconcileHistoricalTopologyEnvelope({
  sourceRev = '',
  treeSha = '',
  headRev = '',
  governanceWatermark = '',
  observedEdges = null,
} = {}) {
  const rev = String(sourceRev || '').trim().toLowerCase();
  const head = String(headRev || '').trim().toLowerCase();
  const isHistorical = Boolean(rev && head && rev !== head);
  const hasObservedEdges = Array.isArray(observedEdges);
  return Object.freeze({
    schema_version: 'darkmatter.historical_topology.v1',
    source_rev: rev,
    tree_sha: String(treeSha || '').trim().toLowerCase(),
    head_rev: head,
    is_historical: isHistorical,
    governance_watermark: String(governanceWatermark || '').trim(),
    clocks_independent: true,
    topology_status: hasObservedEdges ? 'observed' : 'unavailable',
    edges: hasObservedEdges ? Object.freeze(observedEdges.slice()) : Object.freeze([]),
    proof_applicability: isHistorical ? 'historical_non_current' : 'requires_canonical_receipt',
  });
}









export const OBSERVATION_INTEGRITY_CONTRACT = 'darkmatter.observation_integrity.v1';

export const FORBIDDEN_PRIVATE_SUMMARY_KEYS = Object.freeze([
  'raw_source',
  'source_code',
  'patch_text',
  'diff_body',
  'raw_diff',
  'private_notes',
  'symbol_body',
  'secret_token',
  'credentials',
]);

const FORBIDDEN_SUMMARY_KEY_SET = new Set(FORBIDDEN_PRIVATE_SUMMARY_KEYS);

export function verifySourceFreeStructuralSummary(payload) {
  const violations = [];
  const walk = (node, path) => {
    if (!node || typeof node !== 'object') return;
    if (Array.isArray(node)) {
      for (let i = 0; i < node.length; i++) walk(node[i], `${path}[${i}]`);
      return;
    }
    for (const [k, v] of Object.entries(node)) {
      const norm = String(k || '').trim().toLowerCase();
      const nextPath = path ? `${path}.${k}` : k;
      if (FORBIDDEN_SUMMARY_KEY_SET.has(norm)) {
        violations.push(nextPath);
      }
      walk(v, nextPath);
    }
  };
  walk(payload, '');
  return Object.freeze({
    schema_version: 'darkmatter.source_free_check.v1',
    ok: violations.length === 0,
    violations: Object.freeze(violations),
  });
}

export function rejectMixedRevisionGeneration(expectedRevisionSha, candidateRevisionSha) {
  const expected = String(expectedRevisionSha || '').trim().toLowerCase();
  const candidate = String(candidateRevisionSha || '').trim().toLowerCase();
  if (!expected || !candidate) {
    return Object.freeze({ ok: true, mixed: false, expected_revision_sha: expected || null, candidate_revision_sha: candidate || null });
  }
  if (expected !== candidate) {
    return Object.freeze({
      ok: false,
      mixed: true,
      reason: 'mixed_revision_generation',
      expected_revision_sha: expected,
      candidate_revision_sha: candidate,
    });
  }
  return Object.freeze({ ok: true, mixed: false, expected_revision_sha: expected, candidate_revision_sha: candidate });
}

const EVIDENCE_REF_RESOLUTION_STATES = Object.freeze([
  'resolved',
  'unresolved',
  'stale',
  'inaccessible',
  'denied',
  'unavailable',
  'missing',
  'contradicted',
]);

function sanitizeNonEmptyString(value) {
  if (typeof value !== 'string') return '';
  const trimmed = value.trim();
  return trimmed.length > 0 ? trimmed : '';
}

function sanitizeNonEmptyStringList(values) {
  if (!Array.isArray(values)) return [];
  const seen = new Set();
  const out = [];
  for (const item of values) {
    const clean = sanitizeNonEmptyString(item);
    if (!clean || seen.has(clean)) continue;
    seen.add(clean);
    out.push(clean);
  }
  return out;
}

function normalizeVerificationResultToken(value, explicitVerified = undefined) {
  const raw = sanitizeNonEmptyString(value).toLowerCase();
  if (raw === 'pass' || raw === 'passed' || raw === 'verified' || raw === 'known_good') return 'passed';
  if (raw === 'fail' || raw === 'failed') return 'failed';
  if (raw === 'contradicted') return 'contradicted';
  if (raw === 'inconclusive') return 'inconclusive';
  if (raw === 'error') return 'error';
  if (raw === 'not_run') return 'not_run';
  if (raw === 'not_executed' || raw === 'skipped') return 'not_executed';
  if (raw === 'incomplete' || raw === 'partial' || raw === 'truncated') return 'incomplete';
  if (raw === 'conditional') return 'conditional';
  if (raw === 'bounded_observed') return 'bounded_observed';
  if (raw === 'unsupported') return 'unsupported';
  if (raw === 'missing') return 'missing';
  if (raw === 'unverified') return 'unverified';
  if (!raw) {
    if (explicitVerified === true) return 'passed';
    if (explicitVerified === false) return 'unverified';
  }
  return 'unknown';
}

function sanitizeSafeLimitation(item) {
  if (typeof item === 'string') {
    const clean = item.trim();
    return clean.length > 0 ? clean : '';
  }
  if (!item || typeof item !== 'object' || Array.isArray(item)) return '';
  const code = sanitizeNonEmptyString(item.code);
  const restricted = Boolean(item.restricted === true || item.sensitive === true || item.confidential === true);
  if (restricted) {
    return code || 'restricted_limitation_redacted';
  }
  const message = sanitizeNonEmptyString(item.message);
  if (code && message) return `${code}: ${message}`;
  return message || code || '';
}

export function normalizeEvidenceReference(raw, { activeRevision = '', activeRepo = '', activeAttempt = '' } = {}) {
  if (raw === null || raw === undefined) {
    return Object.freeze({ ok: false, reason: 'invalid_type' });
  }
  const cleanActiveRev = sanitizeNonEmptyString(activeRevision);
  const cleanActiveRepo = sanitizeNonEmptyString(activeRepo);
  const cleanActiveAttempt = sanitizeNonEmptyString(activeAttempt);
  if (typeof raw === 'string') {
    const ref = raw.trim();
    if (!ref) {
      return Object.freeze({ ok: false, reason: 'empty_or_whitespace' });
    }
    return Object.freeze({
      ok: true,
      entry: Object.freeze({
        ref,
        kind: 'string_ref',
        resolution_status: 'unresolved',
        result_status: 'unknown',
        evidence_revision: '',
        revision_match: null,
        repo_id: '',
        repo_match: null,
        attempt_id: '',
        attempt_match: null,
        scope_match: true,
        authorized_version: null,
        accessible: null,
        verified_current: false,
        limitation: null,
      }),
    });
  }
  if (typeof raw !== 'object' || Array.isArray(raw)) {
    return Object.freeze({ ok: false, reason: 'invalid_type' });
  }

  const locatorCandidates = [raw.ref, raw.id, raw.source_ref, raw.uri];
  let ref = '';
  for (const candidate of locatorCandidates) {
    const clean = sanitizeNonEmptyString(candidate);
    if (clean) {
      ref = clean;
      break;
    }
  }
  if (!ref) {
    return Object.freeze({ ok: false, reason: 'malformed_object' });
  }

  const rawKindInput = raw.kind !== undefined ? raw.kind : raw.type;
  if (rawKindInput !== undefined && rawKindInput !== null) {
    if (typeof rawKindInput !== 'string' || !rawKindInput.trim()) {
      return Object.freeze({ ok: false, reason: 'malformed_object' });
    }
  }
  const kind = sanitizeNonEmptyString(rawKindInput) || 'typed_ref';

  const evidenceRevision = sanitizeNonEmptyString(
    raw.revision_sha !== undefined
      ? raw.revision_sha
      : (raw.evidence_revision !== undefined ? raw.evidence_revision : raw.revision)
  );
  const revisionMatch = evidenceRevision && cleanActiveRev ? evidenceRevision === cleanActiveRev : null;

  const repoId = sanitizeNonEmptyString(
    raw.repo_id !== undefined
      ? raw.repo_id
      : (raw.repository !== undefined ? raw.repository : raw.repo)
  );
  const repoMatch = repoId && cleanActiveRepo ? repoId === cleanActiveRepo : null;

  const attemptId = sanitizeNonEmptyString(
    raw.attempt_id !== undefined ? raw.attempt_id : raw.attempt
  );
  const attemptMatch = attemptId && cleanActiveAttempt ? attemptId === cleanActiveAttempt : null;
  const scopeMatch = repoMatch !== false && attemptMatch !== false;

  const explicitAuthOrder = Boolean(
    raw.authorized_version !== undefined
    || raw.authorized_order === true
    || sanitizeNonEmptyString(raw.version_authority).toLowerCase() === 'authorized'
  );
  const rawAuthVersion = raw.authorized_version !== undefined
    ? raw.authorized_version
    : (explicitAuthOrder ? (raw.version_order !== undefined ? raw.version_order : raw.version) : null);
  const authorizedVersion = (Number.isSafeInteger(rawAuthVersion) && rawAuthVersion > 0) ? rawAuthVersion : null;

  let accessible = null;
  if (raw.accessible === false || raw.inaccessible === true || raw.denied === true || raw.restricted === true) {
    accessible = false;
  } else if (raw.accessible === true) {
    accessible = true;
  }

  const rawRes = sanitizeNonEmptyString(
    raw.resolution_status !== undefined ? raw.resolution_status : raw.resolution
  ).toLowerCase();
  const resultStatus = normalizeVerificationResultToken(
    raw.result_status !== undefined
      ? raw.result_status
      : (raw.result !== undefined ? raw.result : raw.status),
    raw.verified
  );

  const isStaleFreshness = sanitizeNonEmptyString(raw.freshness).toLowerCase();
  const explicitStale = Boolean(
    raw.stale === true
    || rawRes === 'stale'
    || isStaleFreshness === 'stale'
    || isStaleFreshness === 'stale_behind_head'
    || isStaleFreshness === 'historical_selection'
  );

  let resolutionStatus = 'unresolved';
  let limitation = null;
  if (accessible === false || rawRes === 'inaccessible' || rawRes === 'denied' || rawRes === 'restricted' || rawRes === 'unauthorized') {
    resolutionStatus = (rawRes === 'denied' || raw.denied === true) ? 'denied' : 'inaccessible';
    accessible = false;
    limitation = resolutionStatus === 'denied' ? 'denied_evidence_reference' : 'inaccessible_evidence_reference';
  } else if (rawRes === 'contradicted' || resultStatus === 'contradicted') {
    resolutionStatus = 'contradicted';
    limitation = 'contradicted_evidence_reference';
  } else if (rawRes === 'missing' || rawRes === 'not_found') {
    resolutionStatus = 'missing';
    limitation = 'missing_evidence_reference';
  } else if (rawRes === 'unavailable') {
    resolutionStatus = 'unavailable';
    limitation = 'unavailable_evidence_reference';
  } else if (rawRes === 'unresolved' || raw.resolved === false) {
    resolutionStatus = 'unresolved';
  } else if (explicitStale || revisionMatch === false) {
    resolutionStatus = 'stale';
    limitation = 'stale_evidence_reference';
  } else if (!scopeMatch) {
    resolutionStatus = 'unresolved';
    limitation = repoMatch === false ? 'foreign_repository_evidence' : 'foreign_attempt_evidence';
  } else if (rawRes === 'resolved' || raw.resolved === true) {
    resolutionStatus = 'resolved';
    if (accessible === null) accessible = true;
  } else if (EVIDENCE_REF_RESOLUTION_STATES.includes(rawRes)) {
    resolutionStatus = rawRes;
  } else {
    resolutionStatus = 'unresolved';
  }

  const safeResultStatus = accessible === false ? 'unknown' : resultStatus;
  const verifiedCurrent = Boolean(
    resolutionStatus === 'resolved'
    && accessible !== false
    && scopeMatch
    && safeResultStatus === 'passed'
    && cleanActiveRev
    && evidenceRevision
    && revisionMatch === true
  );

  return Object.freeze({
    ok: true,
    entry: Object.freeze({
      ref,
      kind,
      resolution_status: resolutionStatus,
      result_status: safeResultStatus,
      evidence_revision: accessible === false ? '' : evidenceRevision,
      revision_match: accessible === false ? null : revisionMatch,
      repo_id: accessible === false ? '' : repoId,
      repo_match: accessible === false ? null : repoMatch,
      attempt_id: accessible === false ? '' : attemptId,
      attempt_match: accessible === false ? null : attemptMatch,
      scope_match: scopeMatch,
      authorized_version: authorizedVersion,
      accessible,
      verified_current: verifiedCurrent,
      limitation,
    }),
  });
}

function mergeDuplicateEvidenceGroup(entries, cleanActiveRev) {
  if (entries.length === 1) return entries[0];

  // Respect explicit authorized version order when every record in the group carries one.
  let candidates = entries;
  if (entries.every((e) => Number.isSafeInteger(e.authorized_version) && e.authorized_version > 0)) {
    let maxVersion = 0;
    for (const e of entries) {
      if (e.authorized_version > maxVersion) maxVersion = e.authorized_version;
    }
    candidates = entries.filter((e) => e.authorized_version === maxVersion);
    if (candidates.length === 1) return candidates[0];
  }

  const resSet = new Set(candidates.map((e) => e.resolution_status));
  const nonUnknownResults = new Set(candidates.map((e) => e.result_status).filter((r) => r !== 'unknown'));
  const revs = new Set(candidates.map((e) => e.evidence_revision).filter(Boolean));
  const repos = new Set(candidates.map((e) => e.repo_id).filter(Boolean));
  const attempts = new Set(candidates.map((e) => e.attempt_id).filter(Boolean));

  const anyDenied = resSet.has('denied');
  const anyInaccessible = anyDenied || resSet.has('inaccessible') || candidates.some((e) => e.accessible === false);
  const conflictingResults = nonUnknownResults.size > 1 || candidates.some((e) => e.result_status === 'contradicted');
  const conflictingRevisions = revs.size > 1;
  const conflictingRepos = repos.size > 1;
  const conflictingAttempts = attempts.size > 1;
  const hasScopeConflict = conflictingRevisions || conflictingRepos || conflictingAttempts;

  const nonStringKinds = [...new Set(candidates.map((e) => e.kind).filter((k) => k !== 'string_ref'))].sort();
  const mergedKind = nonStringKinds[0] || 'string_ref';
  const sortedRevs = [...revs].sort();
  const mergedRev = revs.size === 1 ? sortedRevs[0] : '';
  const mergedRevMatch = mergedRev && cleanActiveRev ? mergedRev === cleanActiveRev : null;
  const sortedRepos = [...repos].sort();
  const mergedRepo = repos.size === 1 ? sortedRepos[0] : '';
  const mergedRepoMatch = candidates.some((e) => e.repo_match === false) ? false : (candidates.some((e) => e.repo_match === true) ? true : null);
  const sortedAttempts = [...attempts].sort();
  const mergedAttempt = attempts.size === 1 ? sortedAttempts[0] : '';
  const mergedAttemptMatch = candidates.some((e) => e.attempt_match === false) ? false : (candidates.some((e) => e.attempt_match === true) ? true : null);
  const mergedScopeMatch = !hasScopeConflict && candidates.every((e) => e.scope_match !== false);
  const authVersions = new Set(candidates.map((e) => e.authorized_version).filter((v) => v !== null));
  const mergedAuthVersion = authVersions.size === 1 && candidates.every((e) => e.authorized_version !== null)
    ? [...authVersions][0]
    : null;

  let mergedRes;
  let mergedResult;
  let mergedAccessible;
  let mergedVerified = false;
  let mergedLimitation = null;

  if (anyInaccessible) {
    mergedRes = anyDenied ? 'denied' : 'inaccessible';
    mergedResult = 'unknown';
    mergedAccessible = false;
    mergedVerified = false;
    mergedLimitation = anyDenied ? 'denied_evidence_reference' : 'inaccessible_evidence_reference';
  } else if (
    resSet.has('contradicted')
    || conflictingResults
    || hasScopeConflict
    || (resSet.size > 1 && resSet.has('resolved'))
  ) {
    mergedRes = 'contradicted';
    mergedResult = 'contradicted';
    mergedAccessible = candidates.every((e) => e.accessible === true) ? true : null;
    mergedVerified = false;
    mergedLimitation = 'contradicted_evidence_reference';
  } else if (resSet.size > 1) {
    if (resSet.has('missing')) {
      mergedRes = 'missing';
      mergedLimitation = 'missing_evidence_reference';
    } else if (resSet.has('unavailable')) {
      mergedRes = 'unavailable';
      mergedLimitation = 'unavailable_evidence_reference';
    } else if (resSet.has('stale')) {
      mergedRes = 'stale';
      mergedLimitation = 'stale_evidence_reference';
    } else {
      mergedRes = 'unresolved';
      mergedLimitation = [...new Set(candidates.map((e) => e.limitation).filter(Boolean))].sort()[0] || null;
    }
    mergedResult = nonUnknownResults.size === 1 ? [...nonUnknownResults][0] : 'unknown';
    mergedAccessible = candidates.some((e) => e.accessible === true) ? true : null;
    mergedVerified = false;
  } else {
    mergedRes = [...resSet][0];
    mergedResult = nonUnknownResults.size === 1 ? [...nonUnknownResults][0] : 'unknown';
    mergedAccessible = candidates.some((e) => e.accessible === true) ? true : null;
    mergedVerified = Boolean(
      mergedRes === 'resolved'
      && mergedAccessible !== false
      && mergedScopeMatch
      && mergedResult === 'passed'
      && cleanActiveRev
      && mergedRev
      && mergedRevMatch === true
    );
    mergedLimitation = [...new Set(candidates.map((e) => e.limitation).filter(Boolean))].sort()[0] || null;
  }

  return Object.freeze({
    ref: candidates[0].ref,
    kind: mergedKind,
    resolution_status: mergedRes,
    result_status: mergedResult,
    evidence_revision: mergedAccessible === false ? '' : mergedRev,
    revision_match: mergedAccessible === false ? null : mergedRevMatch,
    repo_id: mergedAccessible === false ? '' : mergedRepo,
    repo_match: mergedAccessible === false ? null : mergedRepoMatch,
    attempt_id: mergedAccessible === false ? '' : mergedAttempt,
    attempt_match: mergedAccessible === false ? null : mergedAttemptMatch,
    scope_match: mergedScopeMatch,
    authorized_version: mergedAuthVersion,
    accessible: mergedAccessible,
    verified_current: mergedVerified,
    limitation: mergedLimitation,
  });
}

export function normalizeEvidenceReferences(evidenceRefs = [], { activeRevision = '', activeRepo = '', activeAttempt = '' } = {}) {
  const cleanActiveRev = sanitizeNonEmptyString(activeRevision);
  const groups = new Map();
  const order = [];
  const rejectedReasons = [];
  let rejectedCount = 0;
  let duplicateCount = 0;

  if (Array.isArray(evidenceRefs)) {
    for (const raw of evidenceRefs) {
      const parsed = normalizeEvidenceReference(raw, {
        activeRevision: cleanActiveRev,
        activeRepo,
        activeAttempt,
      });
      if (!parsed.ok) {
        rejectedCount += 1;
        rejectedReasons.push(parsed.reason);
        continue;
      }
      const next = parsed.entry;
      if (!groups.has(next.ref)) {
        groups.set(next.ref, [next]);
        order.push(next.ref);
      } else {
        duplicateCount += 1;
        groups.get(next.ref).push(next);
      }
    }
  }

  const suppliedRefs = order.map((k) => mergeDuplicateEvidenceGroup(groups.get(k), cleanActiveRev));
  const refIds = suppliedRefs.map((e) => e.ref);
  const resolvedRefs = suppliedRefs.filter((e) => e.resolution_status === 'resolved');
  const verifiedRefs = suppliedRefs.filter((e) => e.verified_current === true);
  const staleRefs = suppliedRefs.filter((e) => e.resolution_status === 'stale');
  const inaccessibleRefs = suppliedRefs.filter((e) => e.resolution_status === 'inaccessible' || e.resolution_status === 'denied');
  const contradictedRefs = suppliedRefs.filter((e) => e.resolution_status === 'contradicted');
  const missingRefs = suppliedRefs.filter((e) => e.resolution_status === 'missing');
  const unresolvedRefs = suppliedRefs.filter((e) => (
    e.resolution_status === 'unresolved'
    || e.resolution_status === 'missing'
    || e.resolution_status === 'unavailable'
  ));

  return Object.freeze({
    supplied_refs: Object.freeze(suppliedRefs),
    ref_ids: Object.freeze(refIds),
    resolved_refs: Object.freeze(resolvedRefs),
    verified_refs: Object.freeze(verifiedRefs),
    stale_refs: Object.freeze(staleRefs),
    inaccessible_refs: Object.freeze(inaccessibleRefs),
    contradicted_refs: Object.freeze(contradictedRefs),
    missing_refs: Object.freeze(missingRefs),
    unresolved_refs: Object.freeze(unresolvedRefs),
    rejected_count: rejectedCount,
    rejected_reasons: Object.freeze(rejectedReasons),
    duplicate_count: duplicateCount,
  });
}

export function reconcileObservationIntegrityState({
  observedHeadSha = '',
  lastProjectedRevisionSha = '',
  selectedRevisionSha = '',
  sourceWatermark = '',
  governanceWatermark = '',
  publicationStatus = '',
  transportStatus = 'ok',
  transportErrorCode = '',
  historyCompleteness = 'complete',
  isShallow = false,
  taskCount = null,
  edgeCount = null,
  pagination = null,
  evidenceRefs = [],
  representation = 'mesh',
} = {}) {
  const observedHead = String(observedHeadSha || '').trim().toLowerCase() || null;
  const lastProjected = String(lastProjectedRevisionSha || '').trim().toLowerCase() || null;
  const selectedRev = String(selectedRevisionSha || '').trim().toLowerCase() || null;
  const srcWatermark = String(sourceWatermark || '').trim() || null;
  const govWatermark = String(governanceWatermark || '').trim() || null;

  const normTransport = String(transportStatus || 'ok').trim().toLowerCase();
  const normPub = String(publicationStatus || (lastProjected ? 'published' : 'missing')).trim().toLowerCase();
  const normHistory = String(historyCompleteness || (isShallow ? 'partial' : 'complete')).trim().toLowerCase();

  const rawLoaded = pagination && typeof pagination.loaded_count === 'number' && Number.isFinite(pagination.loaded_count)
    ? Math.max(0, Math.trunc(pagination.loaded_count))
    : null;
  const rawTotal = pagination && typeof pagination.total_count === 'number' && Number.isFinite(pagination.total_count)
    ? Math.max(0, Math.trunc(pagination.total_count))
    : null;
  const hasMore = Boolean(pagination?.has_more || (rawLoaded !== null && rawTotal !== null && rawLoaded < rawTotal));
  const nextCursor = String(pagination?.next_cursor || '').trim() || null;

  const normalizedTaskCount = typeof taskCount === 'number' && Number.isFinite(taskCount) ? Math.max(0, Math.trunc(taskCount)) : null;
  const normalizedEdgeCount = typeof edgeCount === 'number' && Number.isFinite(edgeCount) ? Math.max(0, Math.trunc(edgeCount)) : null;

  const isHistoricalSelection = Boolean(selectedRev && observedHead && selectedRev !== observedHead);
  const isStaleBehindHead = Boolean(observedHead && lastProjected && observedHead !== lastProjected);
  const isPartialHistory = Boolean(isShallow || normHistory === 'partial' || hasMore);

  let status = 'current';
  let notice = '';
  let retryPolicy = Object.freeze({ retryable: false, kind: 'none', action_label: '' });

  if (normTransport === 'denied' || normTransport === 'revoked' || normTransport === 'unauthorized') {
    status = 'denied_transport';
    notice = transportErrorCode ? `Authorized transport denied (${transportErrorCode}).` : 'Authorized transport denied.';
    retryPolicy = Object.freeze({ retryable: false, kind: 'auth_denied', action_label: 'Sign in again' });
  } else if (normTransport === 'unavailable' || normTransport === 'error' || normTransport === 'offline') {
    status = 'unavailable_transport';
    notice = transportErrorCode ? `Observation transport unavailable (${transportErrorCode}).` : 'Observation transport unavailable.';
    retryPolicy = Object.freeze({ retryable: true, kind: 'transient_transport', action_label: 'Retry observation' });
  } else if (normPub === 'missing' || normPub === 'not_published' || !lastProjected) {
    status = 'missing_publication';
    notice = observedHead
      ? `Observed HEAD ${observedHead.slice(0, 7)} has no published structural projection yet.`
      : 'No published structural projection available yet.';
    retryPolicy = Object.freeze({ retryable: true, kind: 'missing_publication', action_label: 'Check publication status' });
  } else if (isHistoricalSelection) {
    status = 'historical_selection';
    notice = `Viewing historical revision ${selectedRev.slice(0, 7)} (observed HEAD ${observedHead.slice(0, 7)}).`;
    retryPolicy = Object.freeze({ retryable: false, kind: 'none', action_label: '' });
  } else if (isStaleBehindHead) {
    status = 'stale_behind_head';
    notice = `Last projected revision ${lastProjected.slice(0, 7)} lags observed HEAD ${observedHead.slice(0, 7)}.`;
    retryPolicy = Object.freeze({ retryable: true, kind: 'stale_projection', action_label: 'Refresh projection' });
  } else if (isPartialHistory) {
    status = 'partial_history';
    notice = rawLoaded !== null && rawTotal !== null
      ? `Partial observation: loaded ${rawLoaded} of ${rawTotal}.`
      : 'Partial revision history observed (bounded or shallow coverage).';
    retryPolicy = Object.freeze({ retryable: true, kind: 'partial_history', action_label: 'Load more history' });
  }

  const normalizedEvidence = normalizeEvidenceReferences(evidenceRefs, {
    activeRevision: observedHead || '',
  });
  const cleanRefs = Array.from(new Set(normalizedEvidence.ref_ids)).sort();

  return Object.freeze({
    schema_version: OBSERVATION_INTEGRITY_CONTRACT,
    representation: String(representation || 'mesh').trim().toLowerCase(),
    observed_head_sha: observedHead,
    last_projected_revision_sha: lastProjected,
    selected_revision_sha: selectedRev,
    source_watermark: srcWatermark,
    governance_watermark: govWatermark,
    watermarks_independent: true,
    publication_status: normPub,
    transport_status: normTransport,
    history_completeness: isPartialHistory ? 'partial' : normHistory,
    status,
    is_current: status === 'current',
    notice,
    null_never_zero: true,
    task_count: normalizedTaskCount,
    task_count_status: normalizedTaskCount === null ? 'unavailable' : 'observed',
    edge_count: normalizedEdgeCount,
    edge_count_status: normalizedEdgeCount === null ? 'unavailable' : 'observed',
    pagination: Object.freeze({
      loaded_count: rawLoaded,
      total_count: rawTotal,
      has_more: hasMore,
      next_cursor: nextCursor,
      is_bounded_partial: hasMore,
    }),
    retry_policy: retryPolicy,
    evidence_refs: Object.freeze(cleanRefs),
    rejected_evidence_count: normalizedEvidence.rejected_count,
  });
}



export function computeDifferentialScalarField({ fieldId = 'metric', baselineValues = {}, variantValues = {} } = {}) {
  const keys = Array.from(new Set([...Object.keys(baselineValues || {}), ...Object.keys(variantValues || {})])).sort();
  const entries = {};
  let observedCount = 0;
  let missingCount = 0;
  for (const k of keys) {
    const b = baselineValues?.[k];
    const v = variantValues?.[k];
    const bOk = typeof b === 'number' && Number.isFinite(b);
    const vOk = typeof v === 'number' && Number.isFinite(v);
    if (bOk && vOk) {
      observedCount++;
      entries[k] = Object.freeze({ baseline: b, variant: v, delta: Number((v - b).toFixed(6)), status: 'observed' });
    } else {
      missingCount++;
      entries[k] = Object.freeze({ baseline: bOk ? b : null, variant: vOk ? v : null, delta: null, status: 'unavailable' });
    }
  }
  return Object.freeze({
    schema_version: 'darkmatter.differential_field.v1',
    field_id: String(fieldId || 'metric'),
    null_never_zero: true,
    observed_count: observedCount,
    missing_count: missingCount,
    entries: Object.freeze(entries),
  });
}



export const SPATIAL_GESTURE_ACTIONS = Object.freeze([
  'select',
  'extract_slice',
  'expand_neighbors',
  'focus_interior',
  'sever_hypothetical',
]);

export function compileGestureToSpatialQuery({
  gesture = 'select',
  targetIds = [],
  sliceId = '',
  representation = 'mesh',
} = {}) {
  const action = String(gesture || 'select').trim().toLowerCase();
  const normalizedTargets = Array.from(new Set((Array.isArray(targetIds) ? targetIds : [targetIds]).map((v) => String(v || '').trim()).filter(Boolean))).sort();
  if (!SPATIAL_GESTURE_ACTIONS.includes(action) || normalizedTargets.length === 0) {
    return Object.freeze({
      schema_version: 'darkmatter.gesture_query.v1',
      valid: false,
      action,
      targets: Object.freeze(normalizedTargets),
      reason: !SPATIAL_GESTURE_ACTIONS.includes(action) ? 'unsupported_gesture' : 'missing_target',
      mutates_repository: false,
    });
  }
  return Object.freeze({
    schema_version: 'darkmatter.gesture_query.v1',
    valid: true,
    action,
    targets: Object.freeze(normalizedTargets),
    slice_id: String(sliceId || '').trim(),
    representation: String(representation || 'mesh').trim().toLowerCase(),
    reversible: true,
    hypothetical: action === 'sever_hypothetical',
    mutates_repository: false,
    governance_authority: 'none',
  });
}

export const REPRESENTATIONS = Object.freeze([
  Object.freeze({
    id: 'mesh',
    label: '3D Mesh',
    shortLabel: 'Mesh',
    dim: '3D',
    engine: 'webgl2',
    description: '3D interactive architecture topology',
  }),
  Object.freeze({
    id: 'matrix',
    label: 'Dependency Matrix',
    shortLabel: 'Matrix',
    dim: '3D',
    engine: 'webgl2',
    description: '3D rotatable dependency matrix plane on the mesh',
  }),
  Object.freeze({
    id: 'spacetime',
    label: 'Spacetime',
    shortLabel: 'Spacetime',
    dim: '3D',
    engine: 'webgl2',
    description: '3D stacked epoch strata and evolutionary worldlines',
  }),
  Object.freeze({
    id: 'field',
    label: 'Metrics Field',
    shortLabel: 'Metrics',
    dim: '3D',
    engine: 'webgl2',
    description: '3D sculpted architectural metric plane and iso-contours',
  }),
  Object.freeze({
    id: 'governance',
    label: 'Custody & Verification',
    shortLabel: 'Custody',
    dim: '3D',
    engine: 'webgl2',
    description: '3D epistemic custody plane, bindings, and verification rings',
  }),
  Object.freeze({
    id: 'source',
    label: 'Source & Symbols',
    shortLabel: 'Source',
    dim: '2D',
    engine: 'dom',
    description: 'Files, symbols, source code, and diffs',
  }),
]);

export const REPRESENTATION_BY_ID = Object.freeze(
  Object.fromEntries(REPRESENTATIONS.map((r) => [r.id, r])),
);

export const SCALAR_FIELDS = Object.freeze([
  Object.freeze({
    id: 'four_reality',
    label: 'Proof Posture',
    shortLabel: 'Proof',
    title: 'Four-Reality Epistemic Posture',
    unit: 'state',
    derivation: 'Direct classification from live metrics.four_reality entity buckets at HEAD revision.',
    is_computed_representation: false,
    limits: 'Distinguishes observed_unproven from verified_current; absence of verified receipts is never rendered as proven.',
  }),
  Object.freeze({
    id: 'betweenness_cb',
    label: 'Betweenness C_B',
    shortLabel: 'Betweenness',
    title: 'Directed Brandes Betweenness Centrality (C_B)',
    unit: 'score',
    derivation: 'Brandes shortest-path centrality cb_dir over code_graph from live metrics.code_graph.modules.',
    is_computed_representation: true,
    limits: 'Static import/contract/schema graph centrality only; does not measure runtime call frequency or traffic.',
  }),
  Object.freeze({
    id: 'sdp_instability',
    label: 'Instability I',
    shortLabel: 'Instability',
    title: 'Martin Instability I = Ce / (Ca + Ce)',
    unit: 'ratio',
    derivation: 'Efferent coupling Ce divided by total coupling (Ca + Ce) from live metrics.code_graph.modules.',
    is_computed_representation: true,
    limits: 'Null for isolated modules with Ca + Ce = 0; rendered neutrally without imputing zero instability.',
  }),
  Object.freeze({
    id: 'observed_churn',
    label: 'Observed Churn',
    shortLabel: 'Churn',
    title: 'Observed Active-Window Contribution Churn',
    unit: 'units',
    derivation: 'Count of resolved Git contributions touching each component in the active temporal epoch or recent window.',
    is_computed_representation: true,
    limits: 'Reflects the currently loaded epoch/window; zero churn denotes pre_window_baseline or untouched in active epoch.',
  }),
]);

export const SCALAR_FIELD_BY_ID = Object.freeze(
  Object.fromEntries(SCALAR_FIELDS.map((f) => [f.id, f])),
);

export const PRIMITIVE_KINDS = Object.freeze([
  'formation_domain',
  'component_node',
  'file_record',
  'symbol_record',
  'dependency_edge',
  'dependency_bundle',
  'scc_cycle',
  'sdp_violation',
  'matrix_cell',
  'epoch_stratum',
  'contribution_record',
  'architectural_delta',
  'scalar_field_locus',
  'governance_binding',
  'verification_channel',
  'hypothetical_cut',
  'genesis_anchor',
  'governance_plan',
  'governance_claim',
  'governance_decision',
  'governance_lease',
  'governance_worktree',
  'sdlc_iac',
  'sdlc_ci',
  'sdlc_runtime',
  'sdlc_alert',
  'sdlc_drift_ring',
  'delivery_arc_node',
]);

export const DEFAULT_SDLC_OVERLAYS = Object.freeze({
  iac: false,
  ci: false,
  runtime: false,
  alerts: false,
  secrets: false,
});

export const SDLC_OVERLAY_DEFS = Object.freeze([
  Object.freeze({ id: 'iac', label: 'IaC', description: 'Infrastructure-as-code collars and provisioning links' }),
  Object.freeze({ id: 'ci', label: 'CI', description: 'Pipeline runs and commit-anchored validation receipts' }),
  Object.freeze({ id: 'runtime', label: 'Runtime', description: 'Orbital environment beacons and runtime coupling arcs' }),
  Object.freeze({ id: 'alerts', label: 'Alerts', description: 'Telemetry anomalies, CBOM weaknesses, and governance findings' }),
  Object.freeze({ id: 'secrets', label: 'Secrets', description: 'Metadata-only credential slot and CBOM posture indicators' }),
]);

const PRIMITIVE_KIND_SET = new Set(PRIMITIVE_KINDS);
const COMPUTED_ONLY_KINDS = new Set([
  'formation_domain',
  'dependency_bundle',
  'scalar_field_locus',
]);





function cmpAscii(a, b) {
  const sa = String(a ?? '');
  const sb = String(b ?? '');
  return sa < sb ? -1 : (sa > sb ? 1 : 0);
}

function fnv1a32(str) {
  let h = 2166136261;
  const s = String(str ?? '');
  for (let i = 0; i < s.length; i++) {
    h ^= s.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return h >>> 0;
}

function hashUnit(str) {
  return fnv1a32(str) / 4294967295;
}

export function stripCanonicalPrefix(id) {
  const s = String(id || '').trim();
  const marker = '::codebase_component::';
  const idx = s.indexOf(marker);
  return idx >= 0 ? s.slice(idx + marker.length) : s;
}

export function isTestModuleId(id) {
  const raw = String(id || '').trim().toLowerCase();
  if (!raw) return false;
  return (
    /(^|\/)(tests?|__tests__|test_utils|fixtures?|mocks?|benches?)(\/|$)/.test(raw) ||
    /(^|\/)test_[^/]+$/.test(raw) ||
    /_test(\.[^/]+)?$/.test(raw) ||
    /\.test\.[^/]+$/.test(raw) ||
    /\.spec\.[^/]+$/.test(raw)
  );
}

export const LABEL_MODES = Object.freeze(['full', 'compact', 'hover', 'hidden']);

export function normalizeLabelMode(mode, fallback = 'full') {
  const m = String(mode || '').trim().toLowerCase();
  return LABEL_MODES.includes(m) ? m : fallback;
}

export const DEFAULT_VIEW_FILTERS = Object.freeze({
  mesh: Object.freeze({
    showShells: true,
    showLabels: true,
    labelMode: 'full',
    showCycleHalos: true,
    showGovArches: true,
    showEdges: true,
    showIntraGroupEdges: true,
    showCrossGroupEdges: true,
    showHealthyEdges: true,
    showRiskEdges: true,
    edgesHoverOnly: false,
    hideTests: false,
    hideIsolated: false,
    onlyCycles: false,
    onlyTracked: false,
  }),
  matrix: Object.freeze({
    showDiagonal: true,
    showHealthyCells: true,
    showCycleCells: true,
    showFragileCells: true,
    showLabels: true,
    labelMode: 'full',
    showHoverArcs: true,
    hideTests: false,
  }),
  spacetime: Object.freeze({
    showStrataDiscs: true,
    showWorldlines: true,
    showChangeBursts: true,
    showHeadArcs: true,
    showLabels: true,
    labelMode: 'full',
    onlyChanged: false,
  }),
  field: Object.freeze({
    showSurface: true,
    showContours: true,
    showSpires: true,
    showEdges: true,
    showLabels: true,
    labelMode: 'full',
    hideTests: false,
    onlyHotspots: false,
  }),
  governance: Object.freeze({
    showVaultRings: true,
    showVerified: true,
    showObserved: true,
    showAttention: true,
    showGovMarkers: true,
    showBindings: true,
    showLabels: true,
    labelMode: 'full',
  }),
  galaxy: Object.freeze({
    showSpiralDust: true,
    showOrbitalRings: true,
    showLivePulses: true,
    showLabels: true,
    labelMode: 'full',
    onlyLive: false,
  }),
  source: Object.freeze({
    hideTests: false,
    syntaxHighlight: true,
    showSymbols: true,
    showLineNumbers: true,
  }),
});

export function normalizeViewFilterKey(viewKey) {
  const k = String(viewKey || '').trim().toLowerCase();
  if (k === 'metrics') return 'field';
  if (k === 'custody') return 'governance';
  if (Object.prototype.hasOwnProperty.call(DEFAULT_VIEW_FILTERS, k)) return k;
  return 'mesh';
}

function slugify(str) {
  return String(str || '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '_')
    .replace(/^_+|_+$/g, '')
    .slice(0, 40) || 'group';
}

const IMPORT_POLICY = 'imports.v1: edge_kind == "import"';

function relationshipKind(raw) {
  return typeof raw === 'string' && raw.trim() ? raw : 'unclassified';
}

function mergeRelationship(edge, raw) {
  edge.weight += Number(raw.weight || 1);
  if (Array.isArray(raw.evidence_refs)) edge.evidenceRefs.push(...raw.evidence_refs);
}

function makeEdgeKey(from, to, edgeKind) {
  return `${from}->${to}:${relationshipKind(edgeKind)}`;
}





export class SemanticRegistry {
  constructor() {
    this._byPickId = new Map();
    this._byPrimitiveId = new Map();
    this._byKind = new Map();
    this._byPane = new Map();
    this._renderedPickIds = new Set();
    this._nextPickId = 1;
    this._schemaViolations = [];
  }

  clear() {
    this._byPickId.clear();
    this._byPrimitiveId.clear();
    this._byKind.clear();
    this._byPane.clear();
    this._renderedPickIds.clear();
    this._nextPickId = 1;
    this._schemaViolations = [];
  }

  clearPane(paneId) {
    const pKey = String(paneId || '');
    const ids = this._byPane.get(pKey);
    if (!ids) return;
    for (const pickId of ids) {
      const rec = this._byPickId.get(pickId);
      if (!rec) continue;
      this._byPickId.delete(pickId);
      this._byPrimitiveId.delete(rec.primitive_id);
      this._renderedPickIds.delete(pickId);
      const bucket = this._byKind.get(rec.primitive_kind);
      if (bucket) {
        const idx = bucket.indexOf(rec);
        if (idx >= 0) bucket.splice(idx, 1);
      }
    }
    this._byPane.delete(pKey);
  }

  register(record) {
    if (!record || typeof record !== 'object') {
      throw new Error('SemanticRegistry.register requires a record object');
    }
    const missing = [];
    if (typeof record.primitive_id !== 'string' || !record.primitive_id.trim()) {
      missing.push('primitive_id');
    }
    if (!PRIMITIVE_KIND_SET.has(record.primitive_kind)) {
      missing.push(`primitive_kind(${String(record.primitive_kind)})`);
    }
    if (typeof record.title !== 'string' || !record.title.trim()) {
      missing.push('title');
    }
    if (
      !Array.isArray(record.subject_refs) ||
      record.subject_refs.length === 0 ||
      record.subject_refs.some((s) => typeof s !== 'string' || !s.trim())
    ) {
      missing.push('subject_refs[]');
    }
    if (
      !record.revision_clock ||
      typeof record.revision_clock !== 'object' ||
      typeof record.revision_clock.source_rev !== 'string' ||
      !record.revision_clock.source_rev.trim()
    ) {
      missing.push('revision_clock.source_rev');
    }
    if (
      !record.derivation ||
      typeof record.derivation !== 'object' ||
      typeof record.derivation.formula_or_method !== 'string' ||
      !record.derivation.formula_or_method.trim()
    ) {
      missing.push('derivation.formula_or_method');
    }
    if (typeof record.epistemic_class !== 'string' || !record.epistemic_class.trim()) {
      missing.push('epistemic_class');
    }
    if (typeof record.coverage_and_limits !== 'string' || !record.coverage_and_limits.trim()) {
      missing.push('coverage_and_limits');
    }
    if (
      !Array.isArray(record.summary_facts) ||
      record.summary_facts.length === 0 ||
      record.summary_facts.some((f) => typeof f !== 'string' || !f.trim())
    ) {
      missing.push('summary_facts[]');
    }
    if (typeof record.representation !== 'string' || !record.representation.trim()) {
      missing.push('representation');
    }
    if (typeof record.pane_id !== 'string' || !record.pane_id.trim()) {
      missing.push('pane_id');
    }

    if (missing.length > 0) {
      this._schemaViolations.push({
        primitive_id: record.primitive_id || 'unknown',
        missing,
      });
      throw new Error(
        `SemanticRegistry schema violation for ${record.primitive_id || 'unknown'}: missing ${missing.join(', ')}`,
      );
    }

    const existing = this._byPrimitiveId.get(record.primitive_id.trim());
    if (existing && (existing.revision_clock.source_rev === record.revision_clock.source_rev.trim() ||
        existing.pane_id !== record.pane_id.trim() || existing.primitive_kind !== record.primitive_kind)) {
      return existing.pickId;
    }



    const pickId = existing?.pickId ?? this._nextPickId++;
    if (pickId > 0xffffff) {
      throw new Error('SemanticRegistry exceeded 24-bit pickId address space');
    }

    const normalized = Object.freeze({
      pickId,
      primitive_id: record.primitive_id.trim(),
      primitive_kind: record.primitive_kind,
      title: record.title.trim(),
      subtitle: typeof record.subtitle === 'string' ? record.subtitle : '',
      subject_refs: Object.freeze(record.subject_refs.map((s) => s.trim())),
      revision_clock: Object.freeze({
        source_rev: record.revision_clock.source_rev.trim(),
        governance_rev: record.revision_clock.governance_rev ?? null,
        source_clock: record.revision_clock.source_clock ?? null,
        governance_clock: record.revision_clock.governance_clock ?? null,
      }),
      derivation: Object.freeze({
        formula_or_method: record.derivation.formula_or_method.trim(),
        parameters: record.derivation.parameters ?? {},
        is_computed_representation: Boolean(record.derivation.is_computed_representation),
      }),
      epistemic_class: record.epistemic_class.trim(),
      coverage_and_limits: record.coverage_and_limits.trim(),
      summary_facts: Object.freeze(record.summary_facts.map((f) => f.trim())),
      representation: record.representation.trim(),
      pane_id: record.pane_id.trim(),
      drilldown_available: record.drilldown_available ?? {},
      metadata: record.metadata ?? {},
    });

    this._byPickId.set(pickId, normalized);
    this._byPrimitiveId.set(normalized.primitive_id, normalized);

    if (!this._byKind.has(normalized.primitive_kind)) {
      this._byKind.set(normalized.primitive_kind, []);
    }
    const records = this._byKind.get(normalized.primitive_kind);
    if (existing) records[records.indexOf(existing)] = normalized;
    else records.push(normalized);

    if (!this._byPane.has(normalized.pane_id)) {
      this._byPane.set(normalized.pane_id, new Set());
    }
    this._byPane.get(normalized.pane_id).add(pickId);

    return pickId;
  }

  resolve(pickId) {
    const id = Number(pickId);
    if (!Number.isInteger(id) || id <= 0) return null;
    return this._byPickId.get(id) || null;
  }

  resolveById(primitiveId) {
    if (typeof primitiveId !== 'string') return null;
    return this._byPrimitiveId.get(primitiveId) || null;
  }

  resolveBySubject(kind, subjectId, preferredPaneId = null) {
    const target = String(subjectId || '').trim();
    if (!target) return null;
    const all = kind && PRIMITIVE_KIND_SET.has(kind) ? this.listByKind(kind) : this.listAll();
    let fallback = null;
    for (const rec of all) {
      const match =
        rec.primitive_id === target ||
        rec.metadata?.shortId === target ||
        rec.metadata?.componentId === target ||
        rec.metadata?.edgeKey === target ||
        rec.metadata?.epochId === target ||
        rec.metadata?.communityId === target ||
        rec.metadata?.filePath === target ||
        rec.subject_refs.some((ref) => ref === target || ref.endsWith(`:${target}`));
      if (match) {
        if (!preferredPaneId || rec.pane_id === preferredPaneId) return rec;
        if (!fallback) fallback = rec;
      }
    }
    return fallback;
  }

  listByKind(kind) {
    return [...(this._byKind.get(kind) || [])];
  }

  listByPane(paneId) {
    const ids = this._byPane.get(String(paneId || ''));
    if (!ids) return [];
    const out = [];
    for (const pickId of ids) {
      const rec = this._byPickId.get(pickId);
      if (rec) out.push(rec);
    }
    return out;
  }

  listAll() {
    return Array.from(this._byPickId.values());
  }

  markRendered(pickId) {
    const id = Number(pickId);
    if (Number.isInteger(id) && id > 0) {
      this._renderedPickIds.add(id);
    }
  }

  resetRenderedSet() {
    this._renderedPickIds.clear();
  }

  runConformanceAudit() {
    const all = this.listAll();
    const kindsSummary = {};
    for (const k of PRIMITIVE_KINDS) kindsSummary[k] = 0;
    const representationsSummary = {};
    for (const r of REPRESENTATIONS) representationsSummary[r.id] = 0;

    let addressable = 0;
    let unaddressable = 0;
    let unsupportedAttributions = 0;
    const issues = [];

    for (const rec of all) {
      kindsSummary[rec.primitive_kind] = (kindsSummary[rec.primitive_kind] || 0) + 1;
      representationsSummary[rec.representation] = (representationsSummary[rec.representation] || 0) + 1;

      if (Number.isInteger(rec.pickId) && rec.pickId >= 1 && this._byPickId.get(rec.pickId) === rec) {
        addressable++;
      } else {
        unaddressable++;
        issues.push(`unaddressable:${rec.primitive_id}`);
      }


      if (rec.epistemic_class === 'unlinked_observed') {
        const hasTaskRef = rec.subject_refs.some((s) => /^task:/i.test(s));
        if (hasTaskRef || rec.metadata?.attributed_task) {
          unsupportedAttributions++;
          issues.push(`unlinked_attributed_to_task:${rec.primitive_id}`);
        }
      }


      if (rec.epistemic_class === 'pre_window_baseline') {
        const hasAgentRef = rec.subject_refs.some((s) => /^agent:/i.test(s));
        if (hasAgentRef || rec.metadata?.attributed_agent) {
          unsupportedAttributions++;
          issues.push(`baseline_attributed_to_agent:${rec.primitive_id}`);
        }
      }


      if (COMPUTED_ONLY_KINDS.has(rec.primitive_kind) && !rec.derivation.is_computed_representation) {
        unsupportedAttributions++;
        issues.push(`computed_primitive_missing_flag:${rec.primitive_id}`);
      }


      if (rec.primitive_kind === 'hypothetical_cut') {
        if (rec.metadata?.mutates_repository === true || rec.epistemic_class === 'verified_current') {
          unsupportedAttributions++;
          issues.push(`hypothetical_cut_invalid_claim:${rec.primitive_id}`);
        }
      }
    }

    for (const rId of this._renderedPickIds) {
      if (!this._byPickId.has(rId)) {
        unaddressable++;
        issues.push(`dangling_rendered_pick_id:${rId}`);
      }
    }

    const passed =
      all.length > 0 &&
      unaddressable === 0 &&
      unsupportedAttributions === 0 &&
      this._schemaViolations.length === 0;

    return {
      schema_version: 'darkmatter.workspace.conformance.v1',
      total_primitives: all.length,
      addressable_primitives: addressable,
      unaddressable_primitives: unaddressable,
      unsupported_attributions: unsupportedAttributions,
      schema_violations: this._schemaViolations.length,
      rendered_semantic_pick_ids: this._renderedPickIds.size,
      kinds_summary: kindsSummary,
      representations_summary: representationsSummary,
      issues,
      passed,
    };
  }
}





export function computeIterativeTarjanSCCs(sortedIds, outAdj) {
  let index = 0;
  const indices = new Map();
  const lowlink = new Map();
  const onStack = new Set();
  const stack = [];
  const sccs = [];

  for (const root of sortedIds) {
    if (indices.has(root)) continue;
    const callStack = [{ v: root, edgeIdx: 0 }];
    indices.set(root, index);
    lowlink.set(root, index);
    index++;
    stack.push(root);
    onStack.add(root);

    while (callStack.length > 0) {
      const frame = callStack[callStack.length - 1];
      const v = frame.v;
      const neighbors = outAdj.get(v) || [];
      if (frame.edgeIdx < neighbors.length) {
        const w = neighbors[frame.edgeIdx++];
        if (!indices.has(w)) {
          indices.set(w, index);
          lowlink.set(w, index);
          index++;
          stack.push(w);
          onStack.add(w);
          callStack.push({ v: w, edgeIdx: 0 });
        } else if (onStack.has(w)) {
          lowlink.set(v, Math.min(lowlink.get(v), indices.get(w)));
        }
      } else {
        callStack.pop();
        if (callStack.length > 0) {
          const parent = callStack[callStack.length - 1].v;
          lowlink.set(parent, Math.min(lowlink.get(parent), lowlink.get(v)));
        }
        if (lowlink.get(v) === indices.get(v)) {
          const comp = [];
          while (true) {
            const w = stack.pop();
            onStack.delete(w);
            comp.push(w);
            if (w === v) break;
          }
          comp.sort(cmpAscii);
          const hasSelfLoop = comp.length === 1 && (outAdj.get(comp[0]) || []).includes(comp[0]);
          if (comp.length >= 2 || hasSelfLoop) {
            sccs.push({
              id: `scc:${comp[0]}`,
              members: comp,
            });
          }
        }
      }
    }
  }
  sccs.sort((a, b) => (b.members.length - a.members.length) || cmpAscii(a.id, b.id));
  return sccs;
}

function computeGraphTopologyStats(componentIds, directedEdges) {
  const sortedIds = [...new Set(componentIds)].sort(cmpAscii);
  const idSet = new Set(sortedIds);
  const outSet = new Map(sortedIds.map((id) => [id, new Set()]));
  const inSet = new Map(sortedIds.map((id) => [id, new Set()]));
  const undirSet = new Map(sortedIds.map((id) => [id, new Set()]));
  const keptEdges = [];

  for (const e of directedEdges) {
    if (!idSet.has(e.from) || !idSet.has(e.to)) continue;
    keptEdges.push(e);
    if (e.from !== e.to) {
      outSet.get(e.from).add(e.to);
      inSet.get(e.to).add(e.from);
      undirSet.get(e.from).add(e.to);
      undirSet.get(e.to).add(e.from);
    } else {
      outSet.get(e.from).add(e.to);
      inSet.get(e.to).add(e.from);
    }
  }

  const outAdj = new Map(sortedIds.map((id) => [id, [...outSet.get(id)].sort(cmpAscii)]));
  const inAdj = new Map(sortedIds.map((id) => [id, [...inSet.get(id)].sort(cmpAscii)]));
  const sccs = computeIterativeTarjanSCCs(sortedIds, outAdj);


  let beta0 = 0;
  const visited = new Set();
  for (const id of sortedIds) {
    if (visited.has(id)) continue;
    beta0++;
    const q = [id];
    visited.add(id);
    while (q.length > 0) {
      const cur = q.shift();
      for (const nb of undirSet.get(cur) || []) {
        if (!visited.has(nb)) {
          visited.add(nb);
          q.push(nb);
        }
      }
    }
  }

  let eDir = 0;
  let undirDouble = 0;
  for (const id of sortedIds) {
    eDir += outSet.get(id).size;
    undirDouble += undirSet.get(id).size;
  }
  const eUndir = Math.floor(undirDouble / 2);
  const beta1 = Math.max(0, eUndir - sortedIds.length + beta0);


  const instability = new Map();
  for (const id of sortedIds) {
    const ca = inSet.get(id).size;
    const ce = outSet.get(id).size;
    instability.set(id, ca + ce > 0 ? ce / (ca + ce) : null);
  }

  const sdpViolations = [];
  const seenSdp = new Set();
  for (const e of keptEdges) {
    if (e.from === e.to) continue;
    const pairKey = `${e.from}->${e.to}`;
    if (seenSdp.has(pairKey)) continue;
    const iFrom = instability.get(e.from);
    const iTo = instability.get(e.to);
    if (iFrom !== null && iTo !== null && iTo - iFrom > 1e-6) {
      seenSdp.add(pairKey);
      sdpViolations.push({
        from: e.from,
        to: e.to,
        edge_kind: e.edgeKind || e.edge_kind || 'import',
        i_from: Number(iFrom.toFixed(6)),
        i_to: Number(iTo.toFixed(6)),
        delta_i: Number((iTo - iFrom).toFixed(6)),
      });
    }
  }


  const cbDir = new Map(sortedIds.map((id) => [id, 0]));
  for (const s of sortedIds) {
    const stack = [];
    const pred = new Map(sortedIds.map((id) => [id, []]));
    const sigma = new Map(sortedIds.map((id) => [id, 0]));
    const dist = new Map(sortedIds.map((id) => [id, -1]));
    sigma.set(s, 1);
    dist.set(s, 0);
    const queue = [s];
    let head = 0;
    while (head < queue.length) {
      const v = queue[head++];
      stack.push(v);
      const dv = dist.get(v);
      for (const w of outAdj.get(v) || []) {
        if (dist.get(w) < 0) {
          queue.push(w);
          dist.set(w, dv + 1);
        }
        if (dist.get(w) === dv + 1) {
          sigma.set(w, sigma.get(w) + sigma.get(v));
          pred.get(w).push(v);
        }
      }
    }
    const delta = new Map(sortedIds.map((id) => [id, 0]));
    while (stack.length > 0) {
      const w = stack.pop();
      const sw = sigma.get(w) || 1;
      for (const v of pred.get(w)) {
        delta.set(v, delta.get(v) + (sigma.get(v) / sw) * (1 + delta.get(w)));
      }
      if (w !== s) cbDir.set(w, cbDir.get(w) + delta.get(w));
    }
  }
  const n = sortedIds.length;
  const norm = n > 2 ? (n - 1) * (n - 2) : 1;
  for (const id of sortedIds) {
    cbDir.set(id, Number((cbDir.get(id) / norm).toFixed(6)));
  }

  const sccNodeSet = new Set();
  for (const s of sccs) for (const m of s.members) sccNodeSet.add(m);

  return {
    v: n,
    e_dir: eDir,
    e_undir: eUndir,
    beta_0: beta0,
    beta_1: beta1,
    sccs,
    scc_count: sccs.length,
    scc_nodes: sccNodeSet.size,
    sdp_violations: sdpViolations,
    sdp_count: sdpViolations.length,
    instability,
    cbDir,
    outAdj,
    inAdj,
  };
}





function deriveFormationBucket(comp) {
  const p = String(comp.path || comp.shortId || '');
  const layer = String(comp.layer || '').toLowerCase();
  if (p.startsWith('.decapod')) return { key: 'gov_specs', label: 'Governance & Specs', layer: 'governance' };
  if (p.startsWith('.github') || p.startsWith('scripts') || p === 'repo/root' || p.startsWith('ci')) {
    return { key: 'delivery_root', label: 'Delivery & Root', layer: 'tooling' };
  }
  if (p.startsWith('docs')) return { key: 'documentation', label: 'Documentation', layer: 'docs' };
  if (p.startsWith('tests') || p.startsWith('examples') || p.startsWith('benches')) {
    return { key: 'verification_examples', label: 'Tests & Examples', layer: 'test' };
  }
  const parts = p.split('/').filter(Boolean);
  if (parts.length >= 2) {
    if (parts[0] === 'src') {
      return { key: `src_${parts[1]}`, label: `src/${parts[1]}`, layer: layer || 'core' };
    }
    return { key: `${parts[0]}_${parts[1]}`, label: `${parts[0]}/${parts[1]}`, layer: layer || 'core' };
  }
  return { key: layer || parts[0] || 'core', label: parts[0] || layer || 'Core Architecture', layer: layer || 'core' };
}

function formatSegmentTitle(seg) {
  return String(seg || '')
    .split(/[_-]+/)
    .filter(Boolean)
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
    .join(' ');
}

function labelFormationMembers(memberIds, compById, usedLabels = new Set()) {
  const members = memberIds.map((id) => compById.get(id)).filter(Boolean);
  if (members.length === 0) return 'Formation';

  const pickUnused = (candidates) => {
    for (const raw of candidates) {
      const c = String(raw || '').trim();
      if (c && !usedLabels.has(c)) return c;
    }
    return null;
  };

  if (members.every((m) => m.shortId.startsWith('.decapod'))) {
    const pick = pickUnused(['Governance & Specs', 'Decapod Control']);
    if (pick) return pick;
  }
  if (members.every((m) => m.shortId.startsWith('docs'))) {
    const pick = pickUnused(['Documentation', 'Architecture Docs']);
    if (pick) return pick;
  }
  if (
    members.every(
      (m) => m.shortId.startsWith('tests') || m.shortId.startsWith('examples') || m.shortId.startsWith('benches'),
    )
  ) {
    const pick = pickUnused(['Tests & Examples', 'Verification Suite']);
    if (pick) return pick;
  }


  const sorted = [...members].sort(
    (a, b) => (b.totalDegree - a.totalDegree) || (b.sourceBytes - a.sourceBytes) || cmpAscii(a.shortId, b.shortId),
  );
  const hub = sorted[0];
  const second = sorted[1];

  const candidates = [];


  for (const depth of [3, 2]) {
    const prefixCounts = new Map();
    for (const m of members) {
      const parts = m.shortId.split('/').filter(Boolean);
      if (parts.length >= depth) {
        const pref = parts.slice(0, depth).join('/');
        prefixCounts.set(pref, (prefixCounts.get(pref) || 0) + 1);
      }
    }
    const top = [...prefixCounts.entries()].sort((a, b) => (b[1] - a[1]) || cmpAscii(a[0], b[0]))[0];
    if (top && top[1] >= Math.max(2, Math.ceil(members.length * 0.5))) {
      candidates.push(top[0].startsWith('.decapod') ? 'Governance & Specs' : top[0]);
    }
  }


  if (hub) {
    const parts = hub.shortId.split('/').filter(Boolean);
    const tail = parts[parts.length - 1] || hub.shortId;
    const titleTail = formatSegmentTitle(tail);
    if (members.length === 1) {
      candidates.push(hub.name && hub.name !== hub.shortId ? hub.name : hub.shortId);
      candidates.push(hub.shortId);
    } else {
      if (parts[0] === 'src' && parts.length >= 2) {
        const sub = parts.slice(1).join('/');
        const segTitle = formatSegmentTitle(parts[parts.length - 1]);
        candidates.push(segTitle.toLowerCase() === 'core' ? 'Core Runtime' : `${segTitle} Subsystem`);
        candidates.push(`src/${sub}`);
      }
      if (hub.name && hub.name !== hub.shortId) {
        candidates.push(hub.name);
      }
      candidates.push(titleTail);
      if (second) {
        const sParts = second.shortId.split('/').filter(Boolean);
        const sTail = formatSegmentTitle(sParts[sParts.length - 1] || second.shortId);
        if (sTail && sTail !== titleTail) {
          candidates.push(`${titleTail} & ${sTail}`);
        }
      }
      candidates.push(hub.shortId);
    }
  }

  const chosen = pickUnused(candidates);
  if (chosen) return chosen;

  const base = candidates[0] || hub?.shortId || 'Formation';
  let suffix = 2;
  while (usedLabels.has(`${base} (${suffix})`)) suffix++;
  return `${base} (${suffix})`;
}

function buildArchitecturalFormations(components, edges, rawCorpus) {
  const compById = new Map(components.map((c) => [c.shortId, c]));
  const allIds = components.map((c) => c.shortId).sort(cmpAscii);
  if (allIds.length === 0) return [];


  const pairWeight = new Map();
  for (const e of edges) {
    if (e.from === e.to) continue;
    const k1 = `${e.from}|${e.to}`;
    const k2 = `${e.to}|${e.from}`;
    pairWeight.set(k1, (pairWeight.get(k1) || 0) + e.weight);
    pairWeight.set(k2, (pairWeight.get(k2) || 0) + e.weight);
  }

  const cg = rawCorpus?.metrics?.code_graph || {};
  const rawComms =
    (Array.isArray(cg.modularity?.communities) && cg.modularity.communities.length > 0
      ? cg.modularity.communities
      : null) ||
    (Array.isArray(cg.opt_communities) && cg.opt_communities.length > 0 ? cg.opt_communities : null);

  let clusters = [];
  const assigned = new Set();

  if (rawComms) {

    for (const rawC of rawComms) {
      const list = Array.isArray(rawC) ? rawC : Array.isArray(rawC?.members) ? rawC.members : [];
      const clean = list
        .map((id) => stripCanonicalPrefix(id))
        .filter((id) => compById.has(id) && !assigned.has(id));
      if (clean.length >= 2) {
        for (const id of clean) assigned.add(id);
        clusters.push(clean);
      }
    }
  }


  const buckets = new Map();
  for (const id of allIds) {
    if (assigned.has(id)) continue;
    const b = deriveFormationBucket(compById.get(id));
    if (!buckets.has(b.key)) buckets.set(b.key, []);
    buckets.get(b.key).push(id);
    assigned.add(id);
  }
  for (const [, list] of [...buckets.entries()].sort((a, b) => cmpAscii(a[0], b[0]))) {
    clusters.push(list);
  }

  const targetMax = Math.min(8, Math.max(4, allIds.length));
  const targetMin = Math.min(4, allIds.length);


  while (clusters.length < targetMin) {
    clusters.sort((a, b) => b.length - a.length || cmpAscii(a[0], b[0]));
    const biggest = clusters[0];
    if (!biggest || biggest.length < 2) break;

    const subBuckets = new Map();
    for (const id of biggest) {
      const b = deriveFormationBucket(compById.get(id));
      if (!subBuckets.has(b.key)) subBuckets.set(b.key, []);
      subBuckets.get(b.key).push(id);
    }
    if (subBuckets.size >= 2) {
      clusters.shift();
      const parts = [...subBuckets.values()].sort((a, b) => b.length - a.length || cmpAscii(a[0], b[0]));
      clusters.push(parts[0]);
      clusters.push(parts.slice(1).flat());
    } else {
      const mid = Math.ceil(biggest.length / 2);
      clusters.shift();
      clusters.push(biggest.slice(0, mid));
      clusters.push(biggest.slice(mid));
    }
  }


  const clusterAffinity = (a, b) => {
    let score = 0;
    for (const u of a) {
      for (const v of b) {
        score += pairWeight.get(`${u}|${v}`) || 0;
      }
    }

    const la = compById.get(a[0])?.layer || '';
    const lb = compById.get(b[0])?.layer || '';
    if (la && la === lb) score += 0.35;
    const pa = (a[0] || '').split('/')[0];
    const pb = (b[0] || '').split('/')[0];
    if (pa && pa === pb) score += 0.2;

    score -= b.length * 0.015;
    return score;
  };

  while (clusters.length > targetMax) {
    clusters.sort((a, b) => a.length - b.length || cmpAscii(a[0], b[0]));
    const smallest = clusters.shift();
    let bestIdx = 0;
    let bestScore = -Infinity;
    for (let i = 0; i < clusters.length; i++) {
      const sc = clusterAffinity(smallest, clusters[i]);
      if (sc > bestScore) {
        bestScore = sc;
        bestIdx = i;
      }
    }
    clusters[bestIdx] = [...clusters[bestIdx], ...smallest];
  }


  clusters = clusters
    .map((c) => [...new Set(c)].sort(cmpAscii))
    .filter((c) => c.length > 0)
    .sort((a, b) => b.length - a.length || cmpAscii(a[0], b[0]));

  const usedLabels = new Set();
  return clusters.map((memberIds, idx) => {
    const label = labelFormationMembers(memberIds, compById, usedLabels);
    usedLabels.add(label);

    const layerCounts = new Map();
    let totalFiles = 0;
    let totalBytes = 0;
    let governedCount = 0;
    let sccMembers = 0;
    for (const id of memberIds) {
      const c = compById.get(id);
      if (!c) continue;
      layerCounts.set(c.layer, (layerCounts.get(c.layer) || 0) + 1);
      totalFiles += c.fileCount;
      totalBytes += c.sourceBytes;
      if (c.isGoverned) governedCount++;
      if (c.inScc) sccMembers++;
    }
    const dominantLayer =
      [...layerCounts.entries()].sort((a, b) => (b[1] - a[1]) || cmpAscii(a[0], b[0]))[0]?.[0] || 'core';

    return {
      id: `form_${idx}_${slugify(label)}`,
      index: idx,
      label,
      layer: dominantLayer,
      colorIndex: idx % 8,
      componentIds: memberIds,
      memberCount: memberIds.length,
      totalFiles,
      totalBytes,
      governedCount,
      sccMemberCount: sccMembers,
      centroid: [0, 0, 0],
      radius: 2.0,
      hull2D: [],
    };
  });
}





function computePaddedHull2D(points, pad = 1.15) {
  if (!points || points.length === 0) return [];
  if (points.length === 1) {
    const [cx, cz] = points[0];
    const ring = [];
    for (let i = 0; i < 12; i++) {
      const a = (i / 12) * Math.PI * 2;
      ring.push([Number((cx + Math.cos(a) * pad).toFixed(4)), Number((cz + Math.sin(a) * pad).toFixed(4))]);
    }
    return ring;
  }

  const pts = [...points].sort((a, b) => (a[0] - b[0]) || (a[1] - b[1]));
  const cross = (o, a, b) => (a[0] - o[0]) * (b[1] - o[1]) - (a[1] - o[1]) * (b[0] - o[0]);
  const lower = [];
  for (const p of pts) {
    while (lower.length >= 2 && cross(lower[lower.length - 2], lower[lower.length - 1], p) <= 0) lower.pop();
    lower.push(p);
  }
  const upper = [];
  for (let i = pts.length - 1; i >= 0; i--) {
    const p = pts[i];
    while (upper.length >= 2 && cross(upper[upper.length - 2], upper[upper.length - 1], p) <= 0) upper.pop();
    upper.push(p);
  }
  lower.pop();
  upper.pop();
  let hull = [...lower, ...upper];
  if (hull.length < 3) {

    const [a, b] = [pts[0], pts[pts.length - 1]];
    const cx = (a[0] + b[0]) * 0.5;
    const cz = (a[1] + b[1]) * 0.5;
    const dx = b[0] - a[0];
    const dz = b[1] - a[1];
    const len = Math.hypot(dx, dz) || 1;
    const nx = (-dz / len) * pad;
    const nz = (dx / len) * pad;
    const tx = (dx / len) * pad;
    const tz = (dz / len) * pad;
    return [
      [Number((a[0] - tx + nx).toFixed(4)), Number((a[1] - tz + nz).toFixed(4))],
      [Number((b[0] + tx + nx).toFixed(4)), Number((b[1] + tz + nz).toFixed(4))],
      [Number((b[0] + tx - nx).toFixed(4)), Number((b[1] + tz - nz).toFixed(4))],
      [Number((a[0] - tx - nx).toFixed(4)), Number((a[1] - tz - nz).toFixed(4))],
    ];
  }

  let cx = 0;
  let cz = 0;
  for (const p of hull) {
    cx += p[0];
    cz += p[1];
  }
  cx /= hull.length;
  cz /= hull.length;
  return hull.map(([x, z]) => {
    const dx = x - cx;
    const dz = z - cz;
    const d = Math.hypot(dx, dz) || 1;
    return [Number((x + (dx / d) * pad).toFixed(4)), Number((z + (dz / d) * pad).toFixed(4))];
  });
}

function layoutGraph3D({
  sortedIds,
  edges,
  communityByComp,
  radiusByComp,
  seedKey,
  spreadScale = 1.0,
  yScale = 3.8,
  minNodeGap = 1.75,
}) {
  const n = sortedIds.length;
  const positions = new Map();
  const rawSpectral = new Map();
  const potentials = new Map();
  if (n === 0) {
    return {
      positions,
      rawSpectral,
      potentials,
      sccs: [],
      condensationLayers: 1,
      communityGeometry: new Map(),
      bounds: { min: [0, 0, 0], max: [0, 0, 0], center: [0, 0, 0], radius: 1 },
    };
  }

  const idSet = new Set(sortedIds);
  const weightedAdj = new Map(sortedIds.map((id) => [id, []]));
  const outSet = new Map(sortedIds.map((id) => [id, new Set()]));
  const inSet = new Map(sortedIds.map((id) => [id, new Set()]));

  for (const e of edges) {
    if (!idSet.has(e.from) || !idSet.has(e.to) || e.from === e.to) continue;
    const w = Math.max(0.25, Number(e.weight || 1));
    weightedAdj.get(e.from).push({ to: e.to, w });
    weightedAdj.get(e.to).push({ to: e.from, w });
    outSet.get(e.from).add(e.to);
    inSet.get(e.to).add(e.from);
  }
  const outAdj = new Map(sortedIds.map((id) => [id, [...outSet.get(id)].sort(cmpAscii)]));
  const inAdj = new Map(sortedIds.map((id) => [id, [...inSet.get(id)].sort(cmpAscii)]));

  const sccs = computeIterativeTarjanSCCs(sortedIds, outAdj);
  const spectral = computeNormalizedLaplacianSpectral3D(sortedIds, weightedAdj, seedKey);
  const dagResult = computeCondensationDAGPotential(sortedIds, outAdj, inAdj, sccs);

  for (const id of sortedIds) {
    const sp = spectral.get(id) || [0, 0, 0];
    rawSpectral.set(id, sp);
    potentials.set(id, dagResult.potentials.get(id) ?? 0);
  }


  const commMembers = new Map();
  for (const id of sortedIds) {
    const cid = communityByComp.get(id) || 'form_0';
    if (!commMembers.has(cid)) commMembers.set(cid, []);
    commMembers.get(cid).push(id);
  }
  const commIds = [...commMembers.keys()].sort(cmpAscii);


  const commAnchor = new Map();
  const commTargetRadius = new Map();
  const baseRingR = Math.max(4.5, Math.sqrt(n) * 1.45) * spreadScale;
  commIds.forEach((cid, idx) => {
    const members = commMembers.get(cid);
    let sx = 0;
    let sz = 0;
    let nonZero = 0;
    for (const id of members) {
      const sp = rawSpectral.get(id) || [0, 0, 0];
      if (Math.hypot(sp[0], sp[2]) > 1e-4) {
        sx += sp[0];
        sz += sp[2];
        nonZero++;
      }
    }
    const angle = (idx / Math.max(1, commIds.length)) * Math.PI * 2 + 0.35;
    let ax;
    let az;
    if (nonZero > 0) {
      sx /= nonZero;
      sz /= nonZero;
      const mag = Math.hypot(sx, sz) || 1;
      ax = (sx / mag) * baseRingR * (0.65 + 0.35 * Math.min(1.5, mag));
      az = (sz / mag) * baseRingR * (0.65 + 0.35 * Math.min(1.5, mag));
    } else {
      ax = Math.cos(angle) * baseRingR;
      az = Math.sin(angle) * baseRingR;
    }
    const rFootprint = Math.max(1.8, Math.sqrt(members.length) * 1.38) * spreadScale;
    commAnchor.set(cid, [ax, az]);
    commTargetRadius.set(cid, rFootprint);
  });


  for (let iter = 0; iter < 48; iter++) {
    for (let i = 0; i < commIds.length; i++) {
      for (let j = i + 1; j < commIds.length; j++) {
        const ci = commIds[i];
        const cj = commIds[j];
        const ai = commAnchor.get(ci);
        const aj = commAnchor.get(cj);
        let dx = aj[0] - ai[0];
        let dz = aj[1] - ai[1];
        let d = Math.hypot(dx, dz);
        const minDist = commTargetRadius.get(ci) + commTargetRadius.get(cj) + 2.2 * spreadScale;
        if (d < 1e-4) {
          const ang = hashUnit(`${seedKey}:${ci}:${cj}`) * Math.PI * 2;
          dx = Math.cos(ang);
          dz = Math.sin(ang);
          d = 1e-4;
        }
        if (d < minDist) {
          const push = (minDist - d) * 0.42;
          const nx = dx / d;
          const nz = dz / d;
          ai[0] -= nx * push;
          ai[1] -= nz * push;
          aj[0] += nx * push;
          aj[1] += nz * push;
        }
      }
    }
  }


  const sccIndexMap = new Map();
  for (const s of sccs) {
    s.members.forEach((m, k) => sccIndexMap.set(m, { k, len: s.members.length }));
  }

  for (const cid of commIds) {
    const members = commMembers.get(cid);
    const [ax, az] = commAnchor.get(cid);
    const localR = commTargetRadius.get(cid);

    let msx = 0;
    let msz = 0;
    for (const id of members) {
      const sp = rawSpectral.get(id) || [0, 0, 0];
      msx += sp[0];
      msz += sp[2];
    }
    msx /= Math.max(1, members.length);
    msz /= Math.max(1, members.length);

    members.forEach((id, idx) => {
      const sp = rawSpectral.get(id) || [0, 0, 0];
      let lx = (sp[0] - msx) * 2.4 * spreadScale;
      let lz = (sp[2] - msz) * 2.4 * spreadScale;


      const goldenAngle = idx * 2.399963229728653;
      const spiralR = members.length === 1 ? 0 : Math.sqrt((idx + 0.5) / members.length) * localR * 0.85;
      if (Math.hypot(lx, lz) < 0.25) {
        lx = Math.cos(goldenAngle) * spiralR;
        lz = Math.sin(goldenAngle) * spiralR;
      } else {
        lx = lx * 0.6 + Math.cos(goldenAngle) * spiralR * 0.45;
        lz = lz * 0.6 + Math.sin(goldenAngle) * spiralR * 0.45;
      }


      const sccInfo = sccIndexMap.get(id);
      if (sccInfo && sccInfo.len >= 2) {
        const ringA = (sccInfo.k / sccInfo.len) * Math.PI * 2;
        lx += Math.cos(ringA) * 0.55 * spreadScale;
        lz += Math.sin(ringA) * 0.55 * spreadScale;
      }

      const phi = potentials.get(id) ?? 0;
      const y = phi * yScale;
      positions.set(id, [ax + lx, y, az + lz]);
    });
  }


  for (let iter = 0; iter < 56; iter++) {
    let moved = false;
    for (let i = 0; i < n; i++) {
      const idA = sortedIds[i];
      const pA = positions.get(idA);
      const rA = radiusByComp?.get(idA) ?? 0.65;
      const cA = communityByComp.get(idA);
      for (let j = i + 1; j < n; j++) {
        const idB = sortedIds[j];
        const pB = positions.get(idB);
        const rB = radiusByComp?.get(idB) ?? 0.65;
        const cB = communityByComp.get(idB);
        let dx = pB[0] - pA[0];
        let dz = pB[2] - pA[2];
        let d = Math.hypot(dx, dz);
        const desired = (rA + rB + minNodeGap * (cA === cB ? 0.72 : 1.15)) * spreadScale;
        if (d < 1e-4) {
          const ang = hashUnit(`${seedKey}:sep:${idA}:${idB}`) * Math.PI * 2;
          dx = Math.cos(ang);
          dz = Math.sin(ang);
          d = 1e-4;
        }
        if (d < desired) {
          const push = (desired - d) * 0.45;
          const nx = dx / d;
          const nz = dz / d;
          pA[0] -= nx * push;
          pA[2] -= nz * push;
          pB[0] += nx * push;
          pB[2] += nz * push;
          moved = true;
        }
      }
    }
    if (!moved) break;
  }


  let meanX = 0;
  let meanZ = 0;
  for (const p of positions.values()) {
    meanX += p[0];
    meanZ += p[2];
  }
  meanX /= n;
  meanZ /= n;
  for (const [id, p] of positions.entries()) {
    positions.set(id, [
      Number((p[0] - meanX).toFixed(4)),
      Number(p[1].toFixed(4)),
      Number((p[2] - meanZ).toFixed(4)),
    ]);
  }


  const communityGeometry = new Map();
  for (const cid of commIds) {
    const members = commMembers.get(cid);
    let cx = 0;
    let cy = 0;
    let cz = 0;
    const pts2D = [];
    for (const id of members) {
      const p = positions.get(id);
      cx += p[0];
      cy += p[1];
      cz += p[2];
      pts2D.push([p[0], p[2]]);
    }
    cx /= members.length;
    cy /= members.length;
    cz /= members.length;
    let maxR = 1.4;
    for (const id of members) {
      const p = positions.get(id);
      const rComp = radiusByComp?.get(id) ?? 0.65;
      maxR = Math.max(maxR, Math.hypot(p[0] - cx, p[2] - cz) + rComp + 0.8);
    }
    communityGeometry.set(cid, {
      componentIds: members,
      centroid: [Number(cx.toFixed(4)), Number(cy.toFixed(4)), Number(cz.toFixed(4))],
      radius: Number(maxR.toFixed(4)),
      hull2D: computePaddedHull2D(pts2D, 1.25 * spreadScale),
    });
  }

  const min = [Infinity, Infinity, Infinity];
  const max = [-Infinity, -Infinity, -Infinity];
  for (const p of positions.values()) {
    for (let k = 0; k < 3; k++) {
      if (p[k] < min[k]) min[k] = p[k];
      if (p[k] > max[k]) max[k] = p[k];
    }
  }
  const center = [
    Number(((min[0] + max[0]) * 0.5).toFixed(4)),
    Number(((min[1] + max[1]) * 0.5).toFixed(4)),
    Number(((min[2] + max[2]) * 0.5).toFixed(4)),
  ];
  const radius = Math.max(
    2.5,
    Number((Math.hypot(max[0] - min[0], max[1] - min[1], max[2] - min[2]) * 0.5).toFixed(4)),
  );

  return {
    positions,
    rawSpectral,
    potentials,
    sccs,
    condensationLayers: dagResult.condensationLayers,
    communityGeometry,
    bounds: { min, max, center, radius },
  };
}





const EPOCH_AVAILABILITY = new Set(['observed', 'partial', 'not_published', 'unpublished_revision', 'transport_unavailable', 'unavailable']);

function workspaceEpochCoverage(epochs, sourceFree) {
  const declared = epochs?.coverage;
  const bounded = sourceFree || epochs?.source_free === true || declared?.source_free === true;
  const status = EPOCH_AVAILABILITY.has(declared?.status) ? declared.status
    : !Array.isArray(epochs?.epochs) || epochs.unavailable ? 'unavailable'
      : bounded ? (epochs.epochs.length ? 'partial' : 'unavailable') : 'observed';
  return {
    status,
    source_free: bounded,
    contribution_status: ['observed', 'unavailable'].includes(declared?.contribution_status) ? declared.contribution_status
      : bounded || !Array.isArray(epochs?.epochs) || epochs.unavailable ? 'unavailable' : 'observed',
    ...(typeof declared?.disclosure === 'string' && declared.disclosure ? { disclosure: declared.disclosure } : {}),
    ...(Array.isArray(declared?.missing_predecessors) && declared.missing_predecessors.length
      ? { missing_predecessors: [...declared.missing_predecessors] } : {}),
  };
}

function normalizeGovernanceTruth(rawCorpus, headSha, compById) {
  const scene = rawCorpus.governance_scene && typeof rawCorpus.governance_scene === 'object' ? rawCorpus.governance_scene : null;
  const activity = rawCorpus.live_activity && typeof rawCorpus.live_activity === 'object' ? rawCorpus.live_activity : null;
  const explorer = rawCorpus.workspace_explorer && typeof rawCorpus.workspace_explorer === 'object' ? rawCorpus.workspace_explorer : null;
  const reentry = rawCorpus.supervisory_reentry && typeof rawCorpus.supervisory_reentry === 'object' ? rawCorpus.supervisory_reentry : null;
  const normHead = String(headSha || '').toLowerCase();
  const source = scene?.source || {};
  const observed = String(source.observed_head_sha || '').toLowerCase();
  const tree = rawCorpus.mesh?.revision?.tree_sha;
  const selectedRepo = rawCorpus.repo_id || rawCorpus.repo_key;
  const scope = rawCorpus.mesh?.repo_scope || rawCorpus.repository || selectedRepo;
  function applicable(binding, sha, ent) {
    if (!FULL_SHA.test(normHead) || sha !== normHead || !binding?.receipt_id) return false;
    if ([source.repo_id, binding.repo_id].some(id => id != null && id !== selectedRepo)) return false;
    if (typeof binding.receipt_id !== 'string' || !binding.receipt_id.trim() ||
        binding.binding_source === 'none' || ['retired','revoked','expired','superseded'].includes(binding.custody_state)) return false;
    if (observed === normHead && source.observed_tree_sha && source.observed_tree_sha !== tree) return false;
    if ([source.repo_scope, ent.key?.repo_scope, binding.repo_scope].some(id => id && id !== scope)) return false;
    if (source.repository_name && source.repository_name !== rawCorpus.repository) return false;
    if (binding.observed_head_sha && binding.observed_head_sha !== observed) return false;
    if (binding.observed_tree_sha && observed === normHead && binding.observed_tree_sha !== tree) return false;
    if (binding.disposition && binding.disposition !== 'current_verified') return false;
    if (binding.synthetic_receipt || binding.custody_retired ||
        Object.keys(binding).some(k => k.endsWith('_mismatch') && binding[k])) return false;
    if (ent.coverage && ent.coverage !== 'observed') return false;
    if (binding.tree_sha && binding.tree_sha !== tree) return false;
    if (binding.matches_head_sha != null && observed && binding.matches_head_sha !== (sha === observed)) return false;
    if (binding.matches_head_sha === false && !observed) return false;
    if (binding.revoked || binding.superseded || binding.expired ||
        ent.epistemic_flags?.some?.(f => ['revoked','superseded','expired','contradictory','stale'].includes(f))) return false;
    return ['policy_id','attempt_id','obligation_id','watermark'].every(key =>
      source[key] == null || binding[key] === source[key]);
  }

  const entities = Array.isArray(scene?.entities) ? scene.entities : [];
  const findings = Array.isArray(scene?.findings) ? scene.findings : [];
  const plans = [];
  const claims = [];
  const claimIds = new Set();
  const trajectories = [];
  const decisions = [];
  const knowledge = [];
  const riskZones = [];
  const actionWitnesses = [];
  const requestDedupes = [];
  const ruleRecords = Array.isArray(scene?.rules) ? [...scene.rules] : (Array.isArray(scene?.rule_versions) ? [...scene.rule_versions] : []);
  const ruleObligations = Array.isArray(scene?.rule_obligations) ? [...scene.rule_obligations] : [];
  const freshChecks = Array.isArray(scene?.fresh_checks) ? [...scene.fresh_checks] : (Array.isArray(scene?.rechecks) ? [...scene.rechecks] : []);
  const leases = [];
  const livingSpecs = [];
  const tasks = [];
  const verifications = [];
  let proofContract = null;
  const receipts = [];

  for (const ent of entities) {
    const kind = String(ent?.key?.kind || ent?.kind || '').trim().toLowerCase();
    const id = String(ent?.key?.id || ent?.id || ent?.canonical_id || '');
    const fields = ent?.fields && typeof ent.fields === 'object' ? ent.fields : {};

    if (kind === 'governance_artifact' && id === 'governance.json') {
      const candSha = String(ent?.candidate_binding?.candidate_sha || fields.candidate_sha || '').trim().toLowerCase();
      const valStatus = String(fields.validation_status || ent?.epistemic_state || 'unobserved').trim().toLowerCase();
      const matchesHead = applicable(ent.candidate_binding || fields, candSha, ent);
      receipts.push({
        receipt_id: String(ent?.candidate_binding?.receipt_id || fields.receipt_id || ''),
        candidate_sha: candSha,
        observed_head_sha: observed,
        matches_head: matchesHead,
        status: valStatus,
        epistemic_state: String(ent?.epistemic_state || 'observed'),
        flags: Array.isArray(ent?.epistemic_flags) ? [...ent.epistemic_flags] : [],
      });
      if (fields.plan && typeof fields.plan === 'object') {
        plans.push({
          id: `plan:${id}`,
          title: String(fields.plan.title || 'Active Governed Plan'),
          state: String(fields.plan.state || 'DRAFT'),
          intent: String(fields.plan.intent || ''),
          todo_ids: Array.isArray(fields.plan.todo_ids) ? [...fields.plan.todo_ids] : [],
          proof_hooks: Array.isArray(fields.plan.proof_hooks) ? [...fields.plan.proof_hooks] : [],
          unknowns: Array.isArray(fields.plan.unknowns) ? [...fields.plan.unknowns] : [],
          contradictions: Array.isArray(fields.plan.contradictions) ? [...fields.plan.contradictions] : [],
          updated_at: String(fields.plan.updated_at || ''),
          source: 'governance.json',
        });
      }
      if (Array.isArray(fields.claims)) {
        for (const c of fields.claims) {
          const cid = String(c?.id || '');
          if (!cid || claimIds.has(cid)) continue;
          claimIds.add(cid);
          claims.push({
            id: cid,
            statement: String(c?.statement || ''),
            falsifier: String(c?.falsifier || ''),
            status: String(c?.status || 'open'),
            proof_refs: Array.isArray(c?.proof_refs) ? [...c.proof_refs] : [],
            source: String(c?.source || 'governance.json'),
            contradicted: String(c?.status || '').toLowerCase() === 'contradicted',
          });
        }
      }
      if (fields.trajectory && typeof fields.trajectory === 'object') {
        trajectories.push({
          run_id: String(fields.trajectory.run_id || 'current'),
          task_id: String(fields.trajectory.task_id || ''),
          original_intent: String(fields.trajectory.original_intent || ''),
          derived_intent: String(fields.trajectory.derived_intent || ''),
          proof_status: String(fields.trajectory.proof_status || 'no_checks_run'),
          current_phase: String(fields.trajectory.current_phase || ''),
          inspected_files: Array.isArray(fields.trajectory.inspected_files) ? [...fields.trajectory.inspected_files] : [],
          modified_files: Array.isArray(fields.trajectory.modified_files) ? [...fields.trajectory.modified_files] : [],
          checks: Array.isArray(fields.trajectory.checks) ? fields.trajectory.checks.map((ck) => ({
            name: String(ck?.name || 'check'),
            status: String(ck?.status || 'no_checks_run'),
          })) : [],
          loops: Array.isArray(fields.trajectory.loops) ? [...fields.trajectory.loops] : [],
          unresolved_assumptions: Array.isArray(fields.trajectory.unresolved_assumptions) ? [...fields.trajectory.unresolved_assumptions] : [],
          shortcut_risk_signals: Array.isArray(fields.trajectory.shortcut_risk_signals) ? [...fields.trajectory.shortcut_risk_signals] : [],
        });
      }
    } else if (kind === 'governance_artifact' && id === 'config.toml') {
      proofContract = {
        required_profile_id: String(fields.proof_contract?.required_profile_id || ''),
        reviewed_commands_digest: String(fields.proof_contract?.reviewed_commands_digest || ''),
        source_coverage_count: Number(fields.proof_contract?.source_coverage_count || 0),
        proof_commands: Array.isArray(fields.proof_commands) ? fields.proof_commands.map((cmd) => ({
          name: String(cmd?.name || ''),
          command: String(cmd?.command || ''),
          description: String(cmd?.description || ''),
          required: cmd?.required !== false,
        })) : [],
      };
    } else if (kind === 'living_spec') {
      livingSpecs.push({
        id,
        path: String(fields.path || ent?.subtitle || id),
        spec_material_hash: String(fields.spec_material_hash || ''),
        manifest_content_hash: String(fields.manifest_content_hash || ''),
        stale: Boolean(fields.stale || ent?.epistemic_state === 'stale'),
        staleness_reason: String(fields.staleness_reason || ''),
      });
    } else if (kind === 'claim') {
      if (!claimIds.has(id)) {
        claimIds.add(id);
        const flags = Array.isArray(ent?.epistemic_flags) ? ent.epistemic_flags : [];
        claims.push({
          id,
          statement: String(ent?.label || fields.statement || id),
          falsifier: String(fields.falsifier || fields.disproof || ''),
          status: String(ent?.epistemic_state || fields.status || 'open'),
          proof_refs: Array.isArray(fields.proof_refs) ? [...fields.proof_refs] : [],
          source: String(ent?.provenance?.source_location || 'claims'),
          contradicted: ent?.epistemic_state === 'contradictory' || flags.includes('contradictory'),
        });
      }
    } else if (kind === 'decision') {
      const flags = Array.isArray(ent?.epistemic_flags) ? ent.epistemic_flags : [];
      decisions.push({
        id,
        question: String(ent?.label || id),
        chosen: String(fields.chosen_label || ''),
        rationale: String(fields.rationale || ''),
        actor: String(fields.actor || ''),
        state: String(ent?.epistemic_state || 'recorded'),
        revoked: ent?.epistemic_state === 'revoked' || flags.includes('revoked'),
        created_at: String(ent?.created_at || ''),
      });
    } else if (kind === 'knowledge' || kind === 'federation_node') {
      knowledge.push({
        id,
        title: String(ent?.label || id),
        state: String(ent?.epistemic_state || 'active'),
        authority: String(ent?.authority || 'advisory_knowledge'),
        source: String(ent?.provenance?.source_location || kind),
      });
    } else if (kind === 'risk_zone') {
      riskZones.push({
        id,
        label: String(ent?.label || id),
        subtitle: String(ent?.subtitle || ''),
        state: String(ent?.epistemic_state || 'active'),
      });
    } else if (kind === 'action_witness' || kind === 'request_dedupe') {
      const isDedupeAck = Boolean(
        kind === 'request_dedupe'
        || fields.is_request_dedupe === true
        || fields.acknowledgement_only === true
        || String(fields.record_kind || '').trim().toLowerCase() === 'request_dedupe'
        || String(fields.witness_authority || '').trim().toLowerCase() === 'request_dedupe_acknowledgement'
      );
      if (isDedupeAck) {
        requestDedupes.push({
          id,
          kind: 'request_dedupe',
          authorized_witness: false,
          label: String(ent?.label || id),
          action: String(fields.action || 'acknowledgement'),
          status: String(fields.status || ent?.epistemic_state || 'acknowledged'),
          receipt_id: String(fields.receipt_id || ''),
          provenance: String(ent?.provenance?.source_location || 'request_dedupe'),
        });
      } else {
        actionWitnesses.push({
          id,
          kind: 'action_witness',
          authorized_witness: true,
          label: String(ent?.label || id),
          action: String(fields.action || 'action'),
          status: String(fields.status || ent?.epistemic_state || 'observed'),
          receipt_id: String(fields.receipt_id || ''),
          provenance: String(ent?.provenance?.source_location || 'action_witness'),
        });
      }
    } else if (kind === 'rule' || kind === 'policy_rule') {
      ruleRecords.push({
        rule_id: id,
        domain: fields.domain || fields.scope || '',
        version: fields.adopted_version ?? fields.active_version ?? fields.version ?? '',
        rule_hash: fields.rule_hash || fields.digest || '',
        status: fields.status || ent?.epistemic_state || 'adopted',
        proposed_version: fields.proposed_version,
        rolled_back_from: fields.rolled_back_from,
        accessible: fields.accessible,
        inaccessible: fields.inaccessible,
        restricted: fields.restricted,
        redacted: fields.redacted,
      });
    } else if (kind === 'authoring_binding') {
      const flags = Array.isArray(ent?.epistemic_flags) ? ent.epistemic_flags : [];
      const st = String(ent?.epistemic_state || 'active').toLowerCase();
      leases.push({
        id,
        kind: 'worktree_binding',
        branch: String(fields.branch || ent?.label || id),
        task_id: String(fields.task_id || ''),
        agent_id: String(fields.agent_id || ''),
        lease_generation: ent?.lease_generation ?? null,
        status: st,
        active: st === 'active',
        expired: st === 'retired' || st === 'expired',
        mismatched_fence: flags.includes('lease_fence_mismatch') || flags.includes('mismatched_fence'),
        primary_custody: String(fields.agent_id || ''),
        secondary_owners: [],
        resolved_deps: [],
        unresolved_deps: [],
      });
    } else if (kind === 'task') {
      const custody = ent?.task_custody || null;
      const leaseState = String(custody?.lease_lifecycle || ent?.epistemic_state || '').toLowerCase();
      tasks.push({
        id,
        label: String(ent?.label || id),
        status: String(fields.status || ent?.epistemic_state || 'open'),
        epistemic_state: String(ent?.epistemic_state || 'observed'),
        component_id: String(fields.component_id || ''),
        primary_custody: String(custody?.primary_custody || ''),
        secondary_owners: Array.isArray(custody?.secondary_owners) ? [...custody.secondary_owners] : [],
        resolved_deps: Array.isArray(custody?.resolved_dependencies) ? [...custody.resolved_dependencies] : [],
        unresolved_deps: Array.isArray(custody?.unresolved_authored_dependencies) ? [...custody.unresolved_authored_dependencies] : [],
        lease_lifecycle: leaseState,
        lease_expires_at: String(custody?.lease_expires_at || ''),
      });
      if (custody && (custody.primary_custody || custody.lease_lifecycle)) {
        leases.push({
          id: `task_lease:${id}`,
          kind: 'task_lease',
          branch: '',
          task_id: id,
          agent_id: String(custody.primary_custody || ''),
          lease_generation: ent?.lease_generation ?? null,
          status: leaseState || 'observed',
          active: leaseState === 'active',
          expired: leaseState === 'expired' || leaseState === 'retired',
          mismatched_fence: Array.isArray(ent?.epistemic_flags) && ent.epistemic_flags.includes('lease_fence_mismatch'),
          primary_custody: String(custody.primary_custody || ''),
          secondary_owners: Array.isArray(custody.secondary_owners) ? [...custody.secondary_owners] : [],
          resolved_deps: Array.isArray(custody.resolved_dependencies) ? [...custody.resolved_dependencies] : [],
          unresolved_deps: Array.isArray(custody.unresolved_authored_dependencies) ? [...custody.unresolved_authored_dependencies] : [],
          lease_expires_at: String(custody.lease_expires_at || ''),
        });
      }
    } else if (kind === 'task_verification' || kind === 'verification') {
      const cb = ent?.candidate_binding || null;
      const candSha = String(cb?.candidate_sha || '').trim().toLowerCase();
      verifications.push({
        id,
        label: String(ent?.label || id),
        epistemic_state: String(ent?.epistemic_state || 'unobserved'),
        candidate_sha: candSha,
        observed_head_sha: observed,
        matches_head: applicable(cb, candSha, ent),
        required: cb?.required !== false,
        policy_id: cb?.policy_revision ?? cb?.policy_id,
        receipt_id: String(cb?.receipt_id || ''),
        component_id: String(fields.component_id || ''),
        flags: Array.isArray(ent?.epistemic_flags) ? [...ent.epistemic_flags] : [],
      });
    }
  }


  const vcSum = scene?.validation_constellation?.summary || null;
  let applicableVerified = null;
  let applicableTotal = null;
  let staleCount = 0;
  let contradictoryCount = 0;
  let unboundCount = 0;
  let pendingCount = 0;



  const relevantReceipts = receipts.filter(v => v.candidate_sha === normHead);
  const govReceipt = relevantReceipts.length === 1 ? relevantReceipts[0] :
    receipts.length === 1 ? receipts[0] : null;
  const required = verifications.filter(v => v.required);
  const selected = required.filter(v => v.candidate_sha === normHead);
  const stale = v => v.epistemic_state === 'stale' || (v.candidate_sha && v.candidate_sha !== normHead);
  staleCount = required.filter(stale).length;
  unboundCount = required.filter(v => !FULL_SHA.test(v.candidate_sha)).length;
  contradictoryCount = selected.filter(v => v.epistemic_state === 'contradictory' || v.flags.includes('contradictory')).length;
  if (relevantReceipts.length > 1) {
    const states = new Set(relevantReceipts.map(v => JSON.stringify([v.epistemic_state,v.status,v.matches_head])));
    if (states.size > 1) contradictoryCount++;
  }
  pendingCount = selected.filter(v => v.epistemic_state === 'pending').length;
  const scoped = vcSum && observed === normHead && (!vcSum.candidate_sha || vcSum.candidate_sha === normHead);
  if (required.length) {
    applicableTotal = selected.length;
    applicableVerified = selected.filter(v => v.matches_head && v.epistemic_state === 'verified').length;
  } else if (scoped) {
    const count = vcSum.applicable_verified ?? vcSum.verified;
    const total = vcSum.applicable_total ?? vcSum.total;
    if (Number.isSafeInteger(total) && Number.isSafeInteger(count) && total >= count && count >= 0) {
      applicableTotal = total;
      applicableVerified = count;
    }
  }
  const collections = Array.isArray(scene?.collections)
    ? scene.collections.filter(c => c?.table === 'task_verification') : [];
  const incomplete = (source.coverage && source.coverage !== 'observed' && source.coverage !== 'complete') ||
    relevantReceipts.length > 1 || receipts.some(v => !FULL_SHA.test(v.candidate_sha)) ||
    selected.some(v => !v.id) || new Set(selected.map(v => v.id)).size !== selected.length ||
    collections.length > 1 || collections.some(c => (c.repo_scope && c.repo_scope !== scope) ||
      c.truncated || c.offset > 0 || c.next_cursor || c.coverage !== 'observed' ||
      c.total_rows !== c.returned_rows || c.returned_rows !== verifications.length) ||
    source.has_more || scene?.has_more || unboundCount || new Set(selected.map(v => v.policy_id)).size > 1 ||
    (vcSum && (!scoped || vcSum.applicable_total !== selected.length ||
      vcSum.applicable_verified !== applicableVerified || vcSum.pending_count || vcSum.unbound_count ||
      vcSum.contradictory_count || vcSum.stale_count || vcSum.partial));
  let proofPosture = 'unobserved';
  if (scene) {
    if (contradictoryCount || govReceipt?.epistemic_state === 'contradictory') proofPosture = 'contradictory';
    else if (selected.some(v => v.epistemic_state === 'failed') ||
        (govReceipt?.candidate_sha === normHead && [govReceipt.status, govReceipt.epistemic_state].includes('failed'))) proofPosture = 'failed';
    else if ((govReceipt && stale(govReceipt)) || (staleCount && !selected.length)) proofPosture = 'stale_behind_head';
    else if (!incomplete && selected.length && applicableVerified === selected.length &&
        (!govReceipt || (govReceipt.matches_head && govReceipt.epistemic_state === 'verified'))) proofPosture = 'exact_head_verified';
    else proofPosture = required.length || vcSum || receipts.length ? 'partial_or_unverified' : 'missing_receipt';
  }


  const uncommittedWorktrees = [];
  const rawWts = Array.isArray(explorer?.worktrees) ? explorer.worktrees : [];
  for (const wt of rawWts) {
    const wtFiles = Array.isArray(wt?.files) ? wt.files : [];
    const dirtyFiles = wtFiles.filter((f) => String(f?.state || '').toLowerCase() !== 'clean');
    const overlapping = new Set();
    for (const f of dirtyFiles) {
      const cid = stripCanonicalPrefix(f?.component_id || '');
      if (cid && compById.has(cid)) overlapping.add(cid);
    }
    if (dirtyFiles.length > 0 || wt?.clean === false) {
      uncommittedWorktrees.push({
        worktree_id: String(wt?.worktree_id || wt?.id || 'worktree'),
        branch: String(wt?.branch || ''),
        epistemic_label: 'working_tree_uncommitted',
        dirty_count: Number(wt?.dirty_count ?? dirtyFiles.length),
        overlapping_components: [...overlapping].sort(cmpAscii),
        files: dirtyFiles.slice(0, 24).map((f) => ({
          path: String(f?.path || ''),
          component_id: stripCanonicalPrefix(f?.component_id || ''),
          state: String(f?.state || 'modified'),
          epistemic_label: 'working_tree_uncommitted',
        })),
      });
    }
  }

  const blockers = findings
    .filter((f) => String(f?.severity || '').toLowerCase() === 'critical' || String(f?.kind || '').includes('mismatch') || String(f?.kind || '').includes('contradict'))
    .map((f) => ({
      id: String(f?.finding_id || ''),
      kind: String(f?.kind || 'finding'),
      severity: String(f?.severity || 'warning'),
      title: String(f?.title || ''),
      detail: String(f?.detail || ''),
    }));

  const recentActivity = Array.isArray(activity?.events)
    ? activity.events.slice(0, 20)
    : (Array.isArray(scene?.events) ? scene.events.slice(-12) : []);

  const decisionImpact = (ruleRecords.length > 0 || ruleObligations.length > 0)
    ? projectRuleChangeReassessment({
      rules: ruleRecords,
      decisions: ruleObligations.length > 0 ? [] : decisions.filter((d) => Array.isArray(d.rule_dependencies)),
      obligations: ruleObligations,
      freshChecks,
      activeRevision: normHead || observed || '',
    })
    : projectRuleChangeReassessment({ activeRevision: normHead || observed || '' });

  return {
    available: Boolean(scene),
    coverage: String(scene?.source?.coverage || (scene ? 'observed' : 'unobserved')),
    sourceMode: String(scene?.source?.mode || 'unavailable'),
    observedHeadSha: observed,
    isExactHead: proofPosture === 'exact_head_verified',
    proofSummary: {
      posture: proofPosture,
      applicable_verified: applicableVerified,
      applicable_total: applicableTotal,
      stale_count: staleCount,
      contradictory_count: contradictoryCount,
      unbound_count: unboundCount,
      pending_count: pendingCount,
      receipt_id: govReceipt?.receipt_id || '',
      candidate_sha: govReceipt?.candidate_sha || '',
      observed_head_sha: observed,
      selected_sha: normHead,
      matches_head: govReceipt?.matches_head ?? null,
      blockers,
      proof_contract: proofContract,
    },
    plans,
    claims,
    trajectories,
    decisions,
    decisionImpact,
    knowledge,
    riskZones,
    actionWitnesses,
    requestDedupes,
    leases,
    livingSpecs,
    tasks,
    verifications,
    uncommittedWorktrees,
    contradictionsAndUnknowns: findings.map((f) => ({
      id: String(f?.finding_id || ''),
      kind: String(f?.kind || ''),
      severity: String(f?.severity || 'info'),
      title: String(f?.title || ''),
      detail: String(f?.detail || ''),
    })),
    reentryPosture: reentry?.display_posture || null,
    recentActivity,
  };
}

function normalizeSDLCObservation(rawCorpus, headSha, epochs, compById, governanceTruth) {
  const statusDoc = rawCorpus.sdlc_status && typeof rawCorpus.sdlc_status === 'object' ? rawCorpus.sdlc_status : null;
  const obsDoc = rawCorpus.sdlc_observation && typeof rawCorpus.sdlc_observation === 'object' ? rawCorpus.sdlc_observation : null;
  const cbomDoc = rawCorpus.infra_cbom && typeof rawCorpus.infra_cbom === 'object' ? rawCorpus.infra_cbom : null;
  const secretsDoc = rawCorpus.secrets_status && typeof rawCorpus.secrets_status === 'object' ? rawCorpus.secrets_status : null;
  const connectorsDoc = rawCorpus.sdlc_connectors && typeof rawCorpus.sdlc_connectors === 'object' ? rawCorpus.sdlc_connectors : null;
  const policyDoc = rawCorpus.delivery_policy && typeof rawCorpus.delivery_policy === 'object' ? rawCorpus.delivery_policy : null;
  const adaptersDoc = rawCorpus.delivery_adapters && typeof rawCorpus.delivery_adapters === 'object' ? rawCorpus.delivery_adapters : null;
  const receiptsDoc = rawCorpus.delivery_receipts && typeof rawCorpus.delivery_receipts === 'object' ? rawCorpus.delivery_receipts : null;

  const normHead = String(headSha || obsDoc?.anchor?.commit_sha || statusDoc?.anchor?.commit_sha || '').trim().toLowerCase();
  const iacLocations = Array.isArray(obsDoc?.iac_locations) ? obsDoc.iac_locations : [];
  const ciRuns = Array.isArray(obsDoc?.ci_runs) ? obsDoc.ci_runs : [];
  const runtimeDeployments = Array.isArray(obsDoc?.runtime_deployments) ? obsDoc.runtime_deployments : [];
  const telemetrySignals = Array.isArray(obsDoc?.telemetry_signals) ? obsDoc.telemetry_signals : [];
  const correlations = Array.isArray(obsDoc?.correlations) ? obsDoc.correlations : [];

  const byComponent = new Map();
  const bucketFor = (cid) => {
    const clean = stripCanonicalPrefix(cid);
    if (!clean) return null;
    if (!byComponent.has(clean)) {
      byComponent.set(clean, { iac: [], ci: [], runtime: [], alerts: [], cbom: [], correlations: [] });
    }
    return byComponent.get(clean);
  };

  for (const loc of iacLocations) {
    const b = bucketFor(loc?.component_id);
    if (b) b.iac.push(loc);
    if (Array.isArray(loc?.target_components)) {
      for (const tc of loc.target_components) {
        const tb = bucketFor(tc);
        if (tb && tb !== b) tb.iac.push(loc);
      }
    }
  }
  for (const run of ciRuns) {
    const b = bucketFor(run?.component_id);
    if (b) b.ci.push(run);
  }
  for (const dep of runtimeDeployments) {
    const b = bucketFor(dep?.component_id);
    if (b) b.runtime.push(dep);
  }
  for (const sig of telemetrySignals) {
    const b = bucketFor(sig?.component_id);
    if (!b) continue;
    if (sig?.kind === 'cbom_algorithm' || sig?.kind === 'tls_policy' || sig?.kind === 'crypto_weakness') {
      b.cbom.push(sig);
      if (sig?.kind === 'crypto_weakness' || sig?.severity === 'critical' || sig?.severity === 'high') {
        b.alerts.push(sig);
      }
    } else {
      b.alerts.push(sig);
    }
  }
  for (const link of correlations) {
    const bf = bucketFor(link?.from_component);
    if (bf) bf.correlations.push(link);
    const bt = bucketFor(link?.to_component);
    if (bt && bt !== bf) bt.correlations.push(link);
  }


  const epochList = Array.isArray(epochs) ? epochs : [];
  const driftRings = [];
  for (const dep of runtimeDeployments) {
    const depSha = String(dep?.commit_sha || dep?.anchor?.commit_sha || '').trim().toLowerCase();
    const envName = String(dep?.namespace || dep?.context || dep?.name || 'runtime').trim();
    const branch = String(dep?.anchor?.branch || obsDoc?.anchor?.branch || '').trim();
    const tag = String(dep?.anchor?.tag || '').trim();
    const hashAlg = String(dep?.anchor?.hash_alg || (depSha.length === 64 ? 'sha256' : depSha.length === 40 ? 'sha1' : '')).trim();
    let alignment = 'sha_unavailable';
    let epochIndex = -1;
    let epochId = '';
    let commitsBehind = null;

    if (depSha) {
      if (normHead && depSha === normHead) {
        alignment = 'aligned_head';
        epochIndex = Math.max(0, epochList.length - 1);
        epochId = epochList[epochIndex]?.epoch_id || 'head';
        commitsBehind = 0;
      } else {
        const matchIdx = epochList.findIndex(
          (e) => String(e?.to_sha || '').toLowerCase() === depSha || String(e?.from_sha || '').toLowerCase() === depSha,
        );
        alignment = 'stale_behind_head';
        if (matchIdx >= 0) {
          epochIndex = matchIdx;
          epochId = epochList[matchIdx].epoch_id;
          let lag = 0;
          for (let k = matchIdx + 1; k < epochList.length; k++) {
            lag += Math.max(1, Number(epochList[k]?.commit_count || 1));
          }
          commitsBehind = Math.max(1, lag);
        }
      }
    }

    driftRings.push({
      id: String(dep?.id || `drift:${envName}`),
      environment: envName,
      name: String(dep?.name || envName),
      runtime: String(dep?.runtime || 'runtime'),
      state: String(dep?.state || 'unknown'),
      component_id: stripCanonicalPrefix(dep?.component_id || ''),
      repo_id: String(dep?.anchor?.repo_id || obsDoc?.anchor?.repo_id || rawCorpus.repo_id || ''),
      commit_sha: depSha,
      short_sha: depSha ? depSha.slice(0, 8) : '',
      hash_alg: hashAlg,
      branch,
      tag,
      alignment,
      epoch_index: epochIndex,
      epoch_id: epochId,
      commits_behind: commitsBehind,
      label: alignment === 'sha_unavailable'
        ? `${envName} · sha_unavailable`
        : alignment === 'aligned_head'
          ? `${envName} · HEAD${tag ? ` @ ${tag}` : ''}`
          : `${envName} · ${commitsBehind !== null ? `${commitsBehind} behind` : 'stale'}${branch ? ` ${branch}` : ''}${tag ? ` @ ${tag}` : ''}`,
      grants_readiness: false,
    });
  }


  const effectiveMode = String(policyDoc?.effective_mode || policyDoc?.delivery_mode || 'observe_only');
  const hasIntent = Boolean(governanceTruth?.plans?.length > 0);
  const hasTodo = Boolean(governanceTruth?.tasks?.length > 0 || (governanceTruth?.plans?.[0]?.todo_ids?.length > 0));
  const hasCommit = Boolean(normHead && normHead !== 'unknown');
  const hasCheckpoint = Boolean((rawCorpus.contributions || []).some((u) => Number(u?.checkpoint_count || 0) > 0) || Boolean(governanceTruth?.proofSummary?.receipt_id));
  const valPassed = governanceTruth?.proofSummary?.posture === 'exact_head_verified';
  const valStale = governanceTruth?.proofSummary?.posture === 'stale_behind_head';
  const hasArtifact = iacLocations.length > 0 || ciRuns.length > 0;
  const hasTargetEnv = runtimeDeployments.length > 0;
  const anyDrift = driftRings.some((r) => r.alignment !== 'aligned_head');

  const custodyArc = [
    { stage: 'intent', label: 'Intent', status: hasIntent ? 'present' : 'missing', detail: hasIntent ? governanceTruth.plans[0].title : 'No active governed plan observed', external: false },
    { stage: 'todo', label: 'Todo', status: hasTodo ? 'present' : 'missing', detail: hasTodo ? `${Math.max(governanceTruth.tasks.length, governanceTruth.plans?.[0]?.todo_ids?.length || 0)} tracked` : 'No claimed task observed', external: false },
    { stage: 'commit', label: 'Commit', status: hasCommit ? 'present' : 'missing', detail: hasCommit ? normHead.slice(0, 8) : 'Unobserved HEAD', external: false },
    { stage: 'checkpoint', label: 'Checkpoint', status: hasCheckpoint ? 'present' : 'missing', detail: hasCheckpoint ? 'Checkpoint recorded' : 'No checkpoint trailer observed', external: false },
    {
      stage: 'validation',
      label: 'Validation',
      status: valPassed ? 'verified' : valStale ? 'stale' : 'missing',
      detail: valPassed
        ? `Verified at ${normHead.slice(0, 8)}`
        : valStale
          ? 'Evidence does not qualify the selected revision'
          : 'No exact proof for selected revision',
      external: false,
    },
    { stage: 'artifact', label: 'Artifact / CI', status: hasArtifact ? 'observed' : 'missing', detail: hasArtifact ? `${ciRuns.length} CI · ${iacLocations.length} IaC` : 'No CI/IaC artifacts observed', external: true },
    {
      stage: 'target_env',
      label: 'Target Env',
      status: !hasTargetEnv ? 'missing' : anyDrift ? 'stale' : 'observed',
      detail: hasTargetEnv ? `${runtimeDeployments.length} env${runtimeDeployments.length === 1 ? '' : 's'} (${effectiveMode})` : `No runtime observed (${effectiveMode})`,
      external: true,
    },
  ];


  const rawConnectors = Array.isArray(connectorsDoc?.connectors) ? connectorsDoc.connectors : [];
  const safeConnectors = rawConnectors.map((c) => ({
    id: String(c?.id || ''),
    display_name: String(c?.display_name || c?.id || ''),
    category: String(c?.category || 'cloud_infra'),
    credential_slots: Array.isArray(c?.credential_slots) ? c.credential_slots.map(String) : [],
    enabled: Boolean(c?.enabled),
    configured: Boolean(c?.configured),
    read_only: true,
    grants_readiness: false,
    zero_secret_values: true,
    health: String(c?.health || 'disabled'),
    auth_status: String(c?.auth_status || 'unconfigured'),
    reason: String(c?.reason || ''),
  }));

  const rawProviders = Array.isArray(secretsDoc?.providers) ? secretsDoc.providers : [];
  const safeProviders = rawProviders.map((p) => ({
    provider: String(p?.provider || ''),
    display_name: String(p?.display_name || p?.provider || ''),
    auth_status: String(p?.auth_status || 'unconfigured'),
    principal: String(p?.principal || ''),
    account_id: String(p?.account_id || ''),
    context: String(p?.context || ''),
    detail: String(p?.detail || ''),
    in_memory_only: true,
    secrets_hidden: true,
  }));

  const cbomSignals = Array.isArray(cbomDoc?.cbom_signals)
    ? cbomDoc.cbom_signals
    : telemetrySignals.filter((s) => s?.kind === 'cbom_algorithm' || s?.kind === 'tls_policy' || s?.kind === 'crypto_weakness');

  const alertSignals = telemetrySignals.filter(
    (s) => s?.kind === 'crypto_weakness' || s?.kind === 'slo_burn' || s?.kind === 'error_rate' || s?.kind === 'latency' || s?.severity === 'critical' || s?.severity === 'high',
  );

  return {
    available: Boolean(statusDoc || obsDoc || connectorsDoc || policyDoc),
    read_only: true,
    grants_readiness: false,
    authority_boundary: 'External observation · Does not establish Decapod proof',
    anchor: {
      repo_id: String(obsDoc?.anchor?.repo_id || statusDoc?.anchor?.repo_id || rawCorpus.repo_id || ''),
      commit_sha: normHead,
      hash_alg: String(obsDoc?.anchor?.hash_alg || (normHead.length === 64 ? 'sha256' : normHead.length === 40 ? 'sha1' : '')),
      branch: String(obsDoc?.anchor?.branch || statusDoc?.anchor?.branch || rawCorpus.mesh?.default_branch || ''),
      tag: String(obsDoc?.anchor?.tag || statusDoc?.anchor?.tag || ''),
    },
    extensions: Array.isArray(statusDoc?.extensions) ? statusDoc.extensions : (Array.isArray(obsDoc?.extensions) ? obsDoc.extensions : []),
    observation: {
      health: String(obsDoc?.health || 'unconfigured'),
      observed_at: String(obsDoc?.observed_at || ''),
      stale: false,
      refresh_error: '',
      refresh_error_code: '',
      retryable: false,
      failed_extension_id: '',
      iac_locations: iacLocations,
      ci_runs: ciRuns,
      runtime_deployments: runtimeDeployments,
      telemetry_signals: telemetrySignals,
      alert_signals: alertSignals,
      correlations,
      summary: obsDoc?.summary || {
        iac_count: iacLocations.length,
        ci_run_count: ciRuns.length,
        runtime_count: runtimeDeployments.length,
        telemetry_count: telemetrySignals.length,
        correlation_count: correlations.length,
      },
    },
    cbom: {
      status: cbomSignals.length > 0 || (cbomDoc?.algorithms?.length > 0) ? 'observed' : 'none_detected',
      algorithms: Array.isArray(cbomDoc?.algorithms) ? [...cbomDoc.algorithms] : (Array.isArray(obsDoc?.summary?.cbom_algorithms) ? [...obsDoc.summary.cbom_algorithms] : []),
      weak_findings: Number(cbomDoc?.weak_findings ?? obsDoc?.summary?.weak_crypto_findings ?? 0),
      quantum_safe_count: Number(cbomDoc?.quantum_safe_count ?? obsDoc?.summary?.quantum_safe_findings ?? 0),
      signals: cbomSignals,
    },
    byComponent,
    driftRings,
    connectors: safeConnectors,
    vaultBridge: {
      enabled: Boolean(secretsDoc?.enabled),
      unavailable_in_remote_view: Boolean(secretsDoc?.unavailable_in_remote_view),
      in_memory_only: true,
      zero_disk_writes: true,
      providers: safeProviders,
    },
    delivery: {
      policy: policyDoc?.policy || null,
      effective_mode: effectiveMode,
      mutations_allowed: Boolean(policyDoc?.mutations_allowed),
      hooks_allowed: Boolean(policyDoc?.hooks_allowed),
      kill_switch_active: Boolean(policyDoc?.policy?.kill_switch_active || policyDoc?.emergency_stop),
      hooks_paused: Boolean(policyDoc?.policy?.hooks_paused),
      adapters: Array.isArray(adaptersDoc?.adapters) ? adaptersDoc.adapters : [],
      receipts: Array.isArray(receiptsDoc?.receipts) ? receiptsDoc.receipts : [],
      chain_valid: receiptsDoc?.chain_valid ?? true,
      custody_arc: custodyArc,
    },
  };
}

function normalizeDiscoveryIllumination(rawCorpus, components, governanceTruth, sdlcModel, remoteReadOnly) {
  const doc = rawCorpus.discovery_illumination && typeof rawCorpus.discovery_illumination === 'object'
    ? rawCorpus.discovery_illumination
    : null;
  if (doc) {
    return {
      ...doc,
      _synthesized: false,
      read_only: true,
      grants_readiness: false,
      zero_yaml_required: true,
      remote_view_read_only: Boolean(remoteReadOnly || doc.remote_view_read_only),
      languages: Array.isArray(doc.languages) ? doc.languages : [],
      iac_stacks: Array.isArray(doc.iac_stacks) ? doc.iac_stacks : [],
      secret_key_references: Array.isArray(doc.secret_key_references) ? doc.secret_key_references : [],
      recommended_connectors: Array.isArray(doc.recommended_connectors) ? doc.recommended_connectors : [],
    };
  }

  const byLang = new Map();
  let totalFiles = 0;
  for (const c of components) {
    const lang = String(c.language || 'unknown');
    totalFiles += Number(c.fileCount || 0);
    if (lang && lang !== 'unknown') {
      const prev = byLang.get(lang) || { language: lang, file_count: 0, bytes: 0 };
      prev.file_count += Number(c.fileCount || 0);
      prev.bytes += Number(c.sourceBytes || 0);
      byLang.set(lang, prev);
    }
  }
  const languages = [...byLang.values()].sort((a, b) => b.file_count - a.file_count);
  const byStack = new Map();
  for (const loc of sdlcModel?.observation?.iac_locations || []) {
    const k = String(loc?.kind || 'iac');
    const prev = byStack.get(k) || { kind: k, label: k, category: 'iac', count: 0, sample_paths: [] };
    prev.count += 1;
    if (loc?.path && prev.sample_paths.length < 4 && !prev.sample_paths.includes(loc.path)) {
      prev.sample_paths.push(loc.path);
    }
    byStack.set(k, prev);
  }
  return {
    schema_version: 'darkmatter.discovery_illumination.v1',
    _synthesized: true,
    read_only: true,
    grants_readiness: false,
    zero_egress: true,
    zero_yaml_required: true,
    remote_view_read_only: Boolean(remoteReadOnly),
    authority_boundary: 'Client-side read-only synthesis. Does not establish Decapod proof.',
    observed_at: new Date().toISOString(),
    compute_ms: 0,
    repository: String(rawCorpus.repository || rawCorpus.repo_key || ''),
    anchor: sdlcModel?.anchor || { repo_id: String(rawCorpus.repo_id || ''), commit_sha: String(rawCorpus.head_sha || '') },
    total_committed_files: totalFiles,
    languages,
    iac_stacks: [...byStack.values()],
    ci_pipelines: {
      workflow_count: (sdlcModel?.observation?.iac_locations || []).filter((l) => l.relation_kind === 'ci_validates').length,
      workflows: [],
      exact_head_receipts: Number(sdlcModel?.observation?.summary?.exact_head_receipts || 0),
      stale_behind_head_count: Number(sdlcModel?.observation?.summary?.stale_behind_head_count || 0),
      status: (sdlcModel?.observation?.ci_runs?.length || 0) > 0 ? 'observed' : 'unconfigured',
    },
    migration_count: (sdlcModel?.observation?.iac_locations || []).filter((l) => l.kind === 'sql_migration').length,
    migration_samples: [],
    cbom_posture: {
      status: sdlcModel?.cbom?.status || 'none_detected',
      algorithms: sdlcModel?.cbom?.algorithms || [],
      weak_findings: Number(sdlcModel?.cbom?.weak_findings || 0),
      quantum_safe_count: Number(sdlcModel?.cbom?.quantum_safe_count || 0),
      total_signals: (sdlcModel?.cbom?.signals || []).length,
    },
    secret_key_references: [],
    decapod_governance: {
      initialized: Boolean(governanceTruth?.available),
      has_config_toml: Boolean(governanceTruth?.proofSummary?.proof_contract),
      has_governance_json: Boolean(governanceTruth?.plans?.length > 0 || governanceTruth?.proofSummary?.receipt_id),
      has_living_specs: Boolean(governanceTruth?.livingSpecs?.length > 0),
      spec_count: governanceTruth?.livingSpecs?.length || 0,
      has_sqlite_store: Boolean(governanceTruth?.available && governanceTruth?.sourceMode === 'local_sqlite'),
      readiness_status: governanceTruth?.available ? 'initialized' : 'uninitialized',
      cli_handoff: '',
      explanation: governanceTruth?.available
        ? 'Governed repository metadata observed.'
        : 'Structural preview active without governance metadata.',
    },
    recommended_connectors: [],
    delivery_policy: {
      effective_mode: sdlcModel?.delivery?.effective_mode || 'observe_only',
      mutations_allowed: false,
      hooks_allowed: false,
      adapter_count: (sdlcModel?.delivery?.adapters || []).length,
    },
  };
}

function activityCount(value) {
  return Number.isSafeInteger(value) && value >= 0 ? value : null;
}


function sumActivity(total, value) {
  return total === null || activityCount(value) === null ? null : activityCount(total + value);
}

export function contributionActivity(unit) {
  const delta = `+${activityCount(unit.additions) ?? '?'}/-${activityCount(unit.deletions) ?? '?'}`;
  const listed = Array.isArray(unit.files_changed) ? unit.files_changed.length : 0;
  const files = activityCount(unit.files_changed_count);
  if (files !== null && files < listed) return { delta, files: null, scope: 'file count conflict' };
  const scope = files !== null ? `${files} files`
    : listed ? `${listed} paths listed, total unknown` : 'file count unavailable';
  return { delta, files, scope };
}

export function normalizeCorpus(rawCorpus) {
  if (!rawCorpus || typeof rawCorpus !== 'object') {
    throw new Error('normalizeCorpus requires a valid corpus payload');
  }
  const repoKey = String(rawCorpus.repo_key || 'unknown');
  const repoId = String(rawCorpus.repo_id || repoKey);
  const repository = String(rawCorpus.repository || repoKey);
  const headSha = String(rawCorpus.head_sha || 'unknown');
  const headShort = String(rawCorpus.head_short || headSha.slice(0, 8));

  const rawComponents = Array.isArray(rawCorpus.mesh?.components) ? rawCorpus.mesh.components : [];
  const rawEdges = Array.isArray(rawCorpus.mesh?.edges) ? rawCorpus.mesh.edges : [];

  const supplied = rawCorpus.metrics?.code_graph;
  const cg = supplied?.edge_filter_rule === IMPORT_POLICY ? supplied : {};
  const fourReality = rawCorpus.metrics?.four_reality || {};
  const rawBindings = Array.isArray(rawCorpus.overlay?.bindings) ? rawCorpus.overlay.bindings : [];
  const contributions = Array.isArray(rawCorpus.contributions) ? rawCorpus.contributions : [];
  const fileDetails = rawCorpus.file_details || {};


  const modMetricByShort = new Map();
  for (const m of Array.isArray(cg.modules) ? cg.modules : []) {
    const sid = stripCanonicalPrefix(m.id || m.canonical_id);
    if (sid) modMetricByShort.set(sid, m);
  }


  const postureByShort = new Map();
  for (const stateKey of ['verified_current', 'proven_stale', 'intended_unobserved', 'observed_unproven']) {
    const bucket = fourReality[stateKey];
    const ids = Array.isArray(bucket?.entity_ids) ? bucket.entity_ids : [];
    for (const eid of ids) {
      postureByShort.set(stripCanonicalPrefix(eid), stateKey);
    }
  }


  const bindingByShort = new Map();
  for (const b of rawBindings) {
    const sid = stripCanonicalPrefix(b.component_id);
    if (sid) bindingByShort.set(sid, b);
  }


  const churnByShort = new Map();
  for (const u of contributions) {
    for (const rawCid of u.component_ids || []) {
      const sid = stripCanonicalPrefix(rawCid);
      const ex = churnByShort.get(sid) || {
        count: 0,
        checkpoints: 0,
        unlinked: 0,
        additions: 0,
        deletions: 0,
        lastRev: null,
        lastClock: null,
        contributionIds: [],
      };
      ex.count++;
      if (u.checkpoint_count > 0) ex.checkpoints += u.checkpoint_count;
      else ex.unlinked++;
      ex.additions = sumActivity(ex.additions, u.additions);
      ex.deletions = sumActivity(ex.deletions, u.deletions);
      ex.lastRev = u.source_short || u.source_rev;
      ex.lastClock = u.source_clock;
      ex.contributionIds.push(u.id);
      churnByShort.set(sid, ex);
    }
  }


  const compById = new Map();
  const endpointIds = new Map();
  const components = [];
  for (const raw of rawComponents) {
    const shortId = stripCanonicalPrefix(raw.id || raw.canonical_id);
    if (!shortId || compById.has(shortId)) continue;
    const canonicalId = raw.canonical_id || `${repository}::codebase_component::${shortId}`;
    const files = Array.isArray(raw.files) ? [...raw.files].sort(cmpAscii) : [];
    const fileCount = Math.max(files.length, Number(raw.file_count) || 0);
    const sourceBytes = Number(raw.source_bytes || 0);
    const metric = modMetricByShort.get(shortId) || null;
    const binding = bindingByShort.get(shortId) || null;
    const churn = churnByShort.get(shortId) || null;
    const posture = postureByShort.get(shortId) || 'observed_unproven';

    const topSymbols = [];
    for (const fp of files) {
      const fd = fileDetails[fp];
      if (fd && Array.isArray(fd.symbols)) {
        for (const sym of fd.symbols.slice(0, 4)) {
          if (topSymbols.length < 12) {
            topSymbols.push({ ...sym, file: fp });
          }
        }
      }
    }

    const comp = {
      shortId,
      canonicalId,
      path: raw.path || shortId,
      name: raw.name || shortId,
      layer: raw.layer || 'core',
      language: raw.language || 'unknown',
      files,
      fileCount,
      sourceBytes,
      radius: Number((0.46 + Math.min(0.72, Math.log10(Math.max(100, sourceBytes)) * 0.12)).toFixed(4)),
      communityId: '',
      communityIndex: 0,
      ca: metric?.ca ?? 0,
      ce: metric?.ce ?? 0,
      instability: metric?.instability ?? null,
      cb_dir: Number(metric?.cb_dir ?? 0),
      cb_undir: Number(metric?.cb_undir ?? 0),
      inScc: Boolean(metric?.in_scc),
      sccId: null,
      sccMembers: [],
      inDegree: 0,
      outDegree: 0,
      totalDegree: 0,
      inNeighbors: [],
      outNeighbors: [],
      fourRealityPosture: posture,
      binding,
      isGoverned: Boolean(binding),
      linkedTasks: Array.isArray(binding?.linked_tasks) ? [...binding.linked_tasks] : [],
      linkedSpecs: Array.isArray(binding?.linked_specs) ? [...binding.linked_specs] : [],
      churnCount: churn?.count ?? 0,
      churnCheckpoints: churn?.checkpoints ?? 0,
      churnAdditions: churn?.additions ?? null,
      churnDeletions: churn?.deletions ?? null,
      lastTouchedRev: churn?.lastRev ?? null,
      lastTouchedClock: churn?.lastClock ?? null,
      contributionIds: churn?.contributionIds ?? [],
      isBaseline: !churn || churn.count === 0,
      topSymbols,
      pos: [0, 0, 0],
      rawSpectral: [0, 0, 0],
      phi: 0,
      dagLayer: 0,
    };
    compById.set(shortId, comp);
    for (const id of [shortId, raw.id, canonicalId]) {
      if (typeof id !== 'string' || !id) continue;
      endpointIds.set(id, endpointIds.has(id) && endpointIds.get(id) !== shortId ? null : shortId);
    }
    components.push(comp);
  }
  components.sort((a, b) => cmpAscii(a.shortId, b.shortId));


  const sdpByPair = new Map();
  for (const v of Array.isArray(cg.sdp_violations) ? cg.sdp_violations : []) {
    const f = stripCanonicalPrefix(v.from);
    const t = stripCanonicalPrefix(v.to);
    if (f && t) sdpByPair.set(`${f}->${t}`, v);
  }


  const edgeByKey = new Map();
  const edges = [];
  function resolveEndpoint(short, canonical) {
    const shortId = endpointIds.get(short);
    const canonicalId = endpointIds.get(canonical);
    if (short && canonical && shortId !== canonicalId) return null;
    return canonicalId || shortId || null;
  }
  for (const raw of rawEdges) {
    const from = resolveEndpoint(raw.from, raw.from_canonical_id);
    const to = resolveEndpoint(raw.to, raw.to_canonical_id);
    if (!from || !to || !compById.has(from) || !compById.has(to)) continue;
    const edgeKind = relationshipKind(raw.edge_kind);
    const key = makeEdgeKey(from, to, edgeKind);
    if (edgeByKey.has(key)) {
      mergeRelationship(edgeByKey.get(key),raw);
      continue;
    }
    const isCodeEdge = edgeKind === 'import';
    const sdpEntry = isCodeEdge && sdpByPair.get(`${from}->${to}`) || null;
    const edge = {
      key,
      edgeId: raw.edge_id || `cb:${key}`,
      from,
      to,
      fromCanonical: compById.get(from).canonicalId,
      toCanonical: compById.get(to).canonicalId,
      edgeKind,
      basis: String(raw.basis || 'observed'),
      weight: Number(raw.weight || 1),
      evidenceRefs: Array.isArray(raw.evidence_refs) ? [...raw.evidence_refs] : [],
      isCodeEdge,
      isSccEdge: false,
      sccId: null,
      isSdpViolation: Boolean(sdpEntry),
      deltaI: sdpEntry?.delta_i ?? null,
      iFrom: sdpEntry?.i_from ?? compById.get(from).instability,
      iTo: sdpEntry?.i_to ?? compById.get(to).instability,
      fromCommunity: '',
      toCommunity: '',
      isInterCommunity: false,
    };
    edgeByKey.set(key, edge);
    edges.push(edge);
  }
  edges.sort((a, b) => cmpAscii(a.key, b.key));


  const inNbrMap = new Map(components.map((c) => [c.shortId, new Set()]));
  const outNbrMap = new Map(components.map((c) => [c.shortId, new Set()]));
  for (const e of edges) {
    if (e.isCodeEdge && e.from !== e.to) {
      outNbrMap.get(e.from).add(e.to);
      inNbrMap.get(e.to).add(e.from);
    }
  }
  for (const c of components) {
    c.inNeighbors = [...inNbrMap.get(c.shortId)].sort(cmpAscii);
    c.outNeighbors = [...outNbrMap.get(c.shortId)].sort(cmpAscii);
    c.inDegree = c.inNeighbors.length;
    c.outDegree = c.outNeighbors.length;
    c.totalDegree = c.inDegree + c.outDegree;
  }


  const codeEdges = edges.filter((e) => e.isCodeEdge);
  const topoStats = computeGraphTopologyStats(
    components.map((c) => c.shortId),
    codeEdges,
  );


  const sccs = topoStats.sccs.map((s, idx) => ({
    id: s.id,
    index: idx,
    members: s.members,
    size: s.members.length,
    edgeKeys: [],
  }));
  const sccByComp = new Map();
  for (const s of sccs) {
    for (const m of s.members) sccByComp.set(m, s);
  }
  for (const c of components) {
    const s = sccByComp.get(c.shortId) || null;
    c.inScc = Boolean(s);
    c.sccId = s ? s.id : null;
    c.sccMembers = s ? [...s.members] : [];

    if (!modMetricByShort.has(c.shortId)) {
      c.ca = c.inDegree;
      c.ce = c.outDegree;
      c.instability = topoStats.instability.get(c.shortId) ?? null;
      c.cb_dir = topoStats.cbDir.get(c.shortId) ?? 0;
    } else {
      const m = modMetricByShort.get(c.shortId);
      const zeroOrMissing = !m || (
        (m.ca === undefined && m.ce === undefined) ||
        (Number(m.ca) === 0 && Number(m.ce) === 0)
      );
      if (zeroOrMissing && c.totalDegree > 0) {
        c.ca = c.inDegree;
        c.ce = c.outDegree;
        if (c.instability === null || c.instability === undefined) {
          c.instability = topoStats.instability.get(c.shortId) ?? null;
        }
      }
    }
  }
  for (const e of edges) {
    const sf = sccByComp.get(e.from);
    const st = sccByComp.get(e.to);
    if (sf && st && sf.id === st.id && e.isCodeEdge) {
      e.isSccEdge = true;
      e.sccId = sf.id;
      sf.edgeKeys.push(e.key);
    }
    if (!e.isSdpViolation && e.isCodeEdge && e.from !== e.to) {
      const cf = compById.get(e.from);
      const ct = compById.get(e.to);
      if (cf.instability !== null && ct.instability !== null && ct.instability - cf.instability > 1e-6) {
        e.isSdpViolation = true;
        e.deltaI = Number((ct.instability - cf.instability).toFixed(6));
      }
    }
  }


  const communities = buildArchitecturalFormations(components, edges, rawCorpus);
  const communityById = new Map(communities.map((cm) => [cm.id, cm]));
  const communityByComp = new Map();
  for (const cm of communities) {
    for (const cid of cm.componentIds) {
      const c = compById.get(cid);
      if (c) {
        c.communityId = cm.id;
        c.communityIndex = cm.index;
      }
      communityByComp.set(cid, cm.id);
    }
  }


  const bundleMap = new Map();
  for (const e of edges) {
    e.fromCommunity = communityByComp.get(e.from) || '';
    e.toCommunity = communityByComp.get(e.to) || '';
    e.isInterCommunity = Boolean(e.fromCommunity && e.toCommunity && e.fromCommunity !== e.toCommunity);
    if (e.isInterCommunity) {
      const bKey = `${e.fromCommunity}->${e.toCommunity}`;
      const ex = bundleMap.get(bKey) || {
        key: bKey,
        fromCommunity: e.fromCommunity,
        toCommunity: e.toCommunity,
        edgeKeys: [],
        weight: 0,
        sccCount: 0,
        sdpCount: 0,
      };
      ex.edgeKeys.push(e.key);
      ex.weight += e.weight;
      if (e.isSccEdge) ex.sccCount++;
      if (e.isSdpViolation) ex.sdpCount++;
      bundleMap.set(bKey, ex);
    }
  }
  const bundles = [...bundleMap.values()].sort((a, b) => cmpAscii(a.key, b.key));


  const radiusByComp = new Map(components.map((c) => [c.shortId, c.radius]));
  const fullLayout = layoutGraph3D({
    sortedIds: components.map((c) => c.shortId),
    edges,
    communityByComp,
    radiusByComp,
    seedKey: `dm:${repoKey}:${headShort}`,
    spreadScale: 1.0,
    yScale: 3.8,
    minNodeGap: 1.75,
  });


  const fullOrder = computeTarjanOrderFromParts(
    components.map((c) => c.shortId),
    edges,
    compById,
  );

  for (const c of components) {
    c.pos = fullLayout.positions.get(c.shortId) || [0, 0, 0];
    c.rawSpectral = fullLayout.rawSpectral.get(c.shortId) || [0, 0, 0];
    c.phi = fullLayout.potentials.get(c.shortId) ?? 0;
    c.dagLayer = fullOrder.layerOfId.get(c.shortId) ?? 0;
  }
  for (const cm of communities) {
    const geom = fullLayout.communityGeometry.get(cm.id);
    if (geom) {
      cm.centroid = geom.centroid;
      cm.radius = geom.radius;
      cm.hull2D = geom.hull2D;
    }
    cm.sccCount = sccs.filter((s) => s.members.some((m) => communityByComp.get(m) === cm.id)).length;
    cm.sdpCount = edges.filter((e) => e.isSdpViolation && e.fromCommunity === cm.id).length;
  }


  const historyEpochs = rawCorpus.history_epochs || {
    epoch_count: 0,
    total_governed_commits_exact: null,
    total_indexed_commits: null,
    coverage_ratio: null,
    epochs: [],
  };
  const epochCoverage = workspaceEpochCoverage(rawCorpus.history_epochs, rawCorpus.source_free === true);
  const sourceFree = epochCoverage.source_free;
  const epochs = Array.isArray(historyEpochs.epochs) ? historyEpochs.epochs : [];

  const scalarRanges = {
    betweenness_cb: {
      min: 0,
      max: Math.max(1e-6, ...components.map((c) => c.cb_dir || 0)),
    },
    sdp_instability: { min: 0, max: 1 },
    observed_churn: {
      min: 0,
      max: Math.max(1, ...components.map((c) => c.churnCount || 0)),
    },
  };

  return {
    repoKey,
    repoId,
    repository,
    ref: rawCorpus.ref || 'HEAD',
    headSha,
    headShort,
    treeSha: rawCorpus.mesh?.revision?.tree_sha || '',
    repoScope: rawCorpus.mesh?.repo_scope || '',
    headDependencies: exactDependencyGraph(rawCorpus.mesh, repository, rawCorpus.mesh?.repo_scope, headSha, rawCorpus.mesh?.revision?.tree_sha),
    extractedAt: rawCorpus.extracted_at || null,
    anchor: sourceFree ? null : rawCorpus.anchor || null,
    components,
    compById,
    edges,
    edgeByKey,
    bundles,
    communities,
    communityById,
    sccs,
    sdpViolations: edges.filter((e) => e.isSdpViolation),
    overlay: rawCorpus.overlay || { status: 'unavailable', bindings: [] },
    sourceFree,
    metrics: rawCorpus.metrics || {},
    codeGraph: {
      ...cg,
      edge_filter_rule: IMPORT_POLICY,
      v: components.length,
      e_dir: cg.e_dir ?? topoStats.e_dir,
      e_undir: cg.e_undir ?? topoStats.e_undir,
      beta_0: cg.beta_0 ?? topoStats.beta_0,
      beta_1: cg.beta_1 ?? topoStats.beta_1,
      scc_count: sccs.length,
      sdp_count: edges.filter((e) => e.isSdpViolation).length,
    },
    fourReality: {
      intended_unobserved: fourReality.intended_unobserved || { count: 0, entity_ids: [] },
      observed_unproven: fourReality.observed_unproven || { count: components.length, entity_ids: [] },
      proven_stale: fourReality.proven_stale || { count: 0, entity_ids: [] },
      verified_current: fourReality.verified_current || { count: 0, entity_ids: [] },
    },
    contributions,
    historyEpochs: { ...historyEpochs, coverage: epochCoverage },
    epochs,
    fileDetails,
    verificationStatus: rawCorpus.verification_status || {
      validation: { channel: 'validation', status: 'observed', note: 'Validation channel.' },
      formal_anneal: { channel: 'formal_anneal', status: 'provider_not_configured', note: 'Formal Anneal provider not configured.' },
      bounded_anomaly_tear: { channel: 'bounded_anomaly_tear', status: 'provider_not_configured', note: 'Anomaly Tear provider not configured.' },
    },
    coverage: rawCorpus.coverage || {},
    scalarRanges,
    layout: fullLayout,
    bounds: fullLayout.bounds,
    ...(() => {
      const remoteReadOnly = Boolean(
        rawCorpus.remote_read_only ||
        rawCorpus.health?.remote_view_enabled ||
        rawCorpus.discovery_illumination?.remote_view_read_only,
      );
      const governanceTruth = normalizeGovernanceTruth(rawCorpus, headSha, compById);
      const sdlc = normalizeSDLCObservation(rawCorpus, headSha, epochs, compById, governanceTruth);
      const discovery = normalizeDiscoveryIllumination(rawCorpus, components, governanceTruth, sdlc, remoteReadOnly);
      return {
        remoteReadOnly,
        governanceTruth,
        sdlc,
        discovery,
        tasks: governanceTruth.tasks,
      };
    })(),
    raw: rawCorpus,
  };
}

export function computeSliceLayout(model, componentIds, options = {}) {
  const sortedIds = [...new Set(componentIds)]
    .filter((id) => model.compById.has(id))
    .sort(cmpAscii);

  if (sortedIds.length === 0) {
    return {
      positions: new Map(),
      rawSpectral: new Map(),
      potentials: new Map(),
      sccs: [],
      condensationLayers: 1,
      communities: new Map(),
      bounds: { min: [0, 0, 0], max: [0, 0, 0], center: [0, 0, 0], radius: 2 },
      procrustes: null,
    };
  }


  const cutSet = new Set(options.cutEdgeKeys || []);
  if (sortedIds.length === model.components.length && cutSet.size === 0 && !options.forceRecompute) {
    return {
      positions: new Map(model.components.map((c) => [c.shortId, [...c.pos]])),
      rawSpectral: new Map(model.components.map((c) => [c.shortId, [...c.rawSpectral]])),
      potentials: new Map(model.components.map((c) => [c.shortId, c.phi])),
      sccs: model.sccs,
      condensationLayers: model.layout.condensationLayers,
      communities: model.layout.communityGeometry,
      bounds: model.bounds,
      procrustes: null,
    };
  }

  const idSet = new Set(sortedIds);
  const sliceEdges = model.edges.filter(
    (e) => idSet.has(e.from) && idSet.has(e.to) && !cutSet.has(e.key),
  );
  const communityByComp = new Map(sortedIds.map((id) => [id, model.compById.get(id).communityId]));
  const radiusByComp = new Map(sortedIds.map((id) => [id, model.compById.get(id).radius]));


  const local = layoutGraph3D({
    sortedIds,
    edges: sliceEdges,
    communityByComp,
    radiusByComp,
    seedKey: `slice:${model.repoKey}:${sortedIds.join(',')}:${cutSet.size}`,
    spreadScale: sortedIds.length <= 12 ? 1.25 : 1.08,
    yScale: 3.2,
    minNodeGap: 2.05,
  });



  let procrustes = null;
  if (options.alignToParent !== false && sortedIds.length >= 3) {
    const parentPos = new Map(sortedIds.map((id) => [id, model.compById.get(id).pos]));
    procrustes = alignLayoutProcrustes(parentPos, local.positions, sortedIds);

    let mx = 0;
    let mz = 0;
    for (const id of sortedIds) {
      const a = procrustes.alignedPositions.get(id) || local.positions.get(id);
      mx += a[0];
      mz += a[2];
    }
    mx /= sortedIds.length;
    mz /= sortedIds.length;
    for (const id of sortedIds) {
      const a = procrustes.alignedPositions.get(id) || local.positions.get(id);
      const origY = local.positions.get(id)[1];
      local.positions.set(id, [
        Number((a[0] - mx).toFixed(4)),
        origY,
        Number((a[2] - mz).toFixed(4)),
      ]);
    }

    const byComm = new Map();
    for (const id of sortedIds) {
      const cm = communityByComp.get(id);
      if (!byComm.has(cm)) byComm.set(cm, []);
      byComm.get(cm).push(id);
    }
    local.communityGeometry.clear();
    for (const [cm, members] of byComm.entries()) {
      let cx = 0;
      let cy = 0;
      let cz = 0;
      const pts2D = [];
      for (const id of members) {
        const p = local.positions.get(id);
        cx += p[0];
        cy += p[1];
        cz += p[2];
        pts2D.push([p[0], p[2]]);
      }
      cx /= members.length;
      cy /= members.length;
      cz /= members.length;
      let maxR = 1.5;
      for (const id of members) {
        const p = local.positions.get(id);
        maxR = Math.max(maxR, Math.hypot(p[0] - cx, p[2] - cz) + (radiusByComp.get(id) ?? 0.65) + 0.85);
      }
      local.communityGeometry.set(cm, {
        componentIds: members,
        centroid: [Number(cx.toFixed(4)), Number(cy.toFixed(4)), Number(cz.toFixed(4))],
        radius: Number(maxR.toFixed(4)),
        hull2D: computePaddedHull2D(pts2D, 1.3),
      });
    }
    const min = [Infinity, Infinity, Infinity];
    const max = [-Infinity, -Infinity, -Infinity];
    for (const p of local.positions.values()) {
      for (let k = 0; k < 3; k++) {
        if (p[k] < min[k]) min[k] = p[k];
        if (p[k] > max[k]) max[k] = p[k];
      }
    }
    local.bounds = {
      min,
      max,
      center: [
        Number(((min[0] + max[0]) * 0.5).toFixed(4)),
        Number(((min[1] + max[1]) * 0.5).toFixed(4)),
        Number(((min[2] + max[2]) * 0.5).toFixed(4)),
      ],
      radius: Math.max(
        2.5,
        Number((Math.hypot(max[0] - min[0], max[1] - min[1], max[2] - min[2]) * 0.5).toFixed(4)),
      ),
    };
  }

  return {
    positions: local.positions,
    rawSpectral: local.rawSpectral,
    potentials: local.potentials,
    sccs: local.sccs,
    condensationLayers: local.condensationLayers,
    communities: local.communityGeometry,
    bounds: local.bounds,
    procrustes,
  };
}

function computeTarjanOrderFromParts(componentIds, sliceEdges, compById) {
  const sortedIds = [...new Set(componentIds)].sort(cmpAscii);
  const idSet = new Set(sortedIds);


  const outSet = new Map(sortedIds.map((id) => [id, new Set()]));
  const inSet = new Map(sortedIds.map((id) => [id, new Set()]));
  for (const e of sliceEdges) {
    if (e.edgeKind !== 'import' || !idSet.has(e.from) || !idSet.has(e.to)) continue;
    outSet.get(e.from).add(e.to);
    inSet.get(e.to).add(e.from);
  }
  const outAdj = new Map(sortedIds.map((id) => [id, [...outSet.get(id)].sort(cmpAscii)]));
  const sccs = computeIterativeTarjanSCCs(sortedIds, outAdj);


  const superOf = new Map();
  const membersOf = new Map();
  for (const s of sccs) {
    membersOf.set(s.id, [...s.members]);
    for (const m of s.members) superOf.set(m, s.id);
  }
  for (const id of sortedIds) {
    if (!superOf.has(id)) {
      const sid = `node:${id}`;
      superOf.set(id, sid);
      membersOf.set(sid, [id]);
    }
  }

  const dagNodes = [...membersOf.keys()].sort(cmpAscii);




  const provToCons = new Map(dagNodes.map((u) => [u, new Set()]));
  const depCount = new Map(dagNodes.map((u) => [u, 0]));
  const depPairs = new Set();

  for (const u of sortedIds) {
    const su = superOf.get(u);
    for (const v of outAdj.get(u) || []) {
      const sv = superOf.get(v);
      if (sv && sv !== su) {
        const pk = `${sv}=>${su}`;
        if (!depPairs.has(pk)) {
          depPairs.add(pk);
          provToCons.get(sv).add(su);
          depCount.set(su, (depCount.get(su) || 0) + 1);
        }
      }
    }
  }


  const layerOfSuper = new Map(dagNodes.map((u) => [u, 0]));
  const remaining = new Map(depCount);
  const ready = dagNodes.filter((u) => (remaining.get(u) || 0) === 0);

  const superSortKey = (su) => {
    const ms = membersOf.get(su) || [];
    const c = compById.get(ms[0]);
    const commIdx = c?.communityIndex ?? 99;
    const inst = c?.instability ?? 0.5;
    return { layer: layerOfSuper.get(su) || 0, isScc: ms.length > 1 ? 0 : 1, commIdx, inst, id: su };
  };
  const cmpSuper = (a, b) => {
    const ka = superSortKey(a);
    const kb = superSortKey(b);
    return (
      (ka.layer - kb.layer) ||
      (ka.commIdx - kb.commIdx) ||
      (ka.isScc - kb.isScc) ||
      (ka.inst - kb.inst) ||
      cmpAscii(ka.id, kb.id)
    );
  };

  const topoSupers = [];
  const visitedSuper = new Set();
  while (ready.length > 0) {
    ready.sort(cmpSuper);
    const cur = ready.shift();
    if (visitedSuper.has(cur)) continue;
    visitedSuper.add(cur);
    topoSupers.push(cur);
    const curLayer = layerOfSuper.get(cur) || 0;
    for (const next of provToCons.get(cur) || []) {
      if ((layerOfSuper.get(next) || 0) < curLayer + 1) {
        layerOfSuper.set(next, curLayer + 1);
      }
      const nd = (remaining.get(next) || 0) - 1;
      remaining.set(next, nd);
      if (nd <= 0 && !visitedSuper.has(next)) {
        ready.push(next);
      }
    }
  }
  for (const su of dagNodes) {
    if (!visitedSuper.has(su)) topoSupers.push(su);
  }

  const orderedIds = [];
  const layerOfId = new Map();
  const sccBlocks = [];
  for (const su of topoSupers) {
    const ms = [...(membersOf.get(su) || [])];

    ms.sort((a, b) => {
      const ia = compById.get(a)?.instability ?? 0.5;
      const ib = compById.get(b)?.instability ?? 0.5;
      return (ia - ib) || cmpAscii(a, b);
    });
    const startIdx = orderedIds.length;
    for (const m of ms) {
      orderedIds.push(m);
      layerOfId.set(m, layerOfSuper.get(su) || 0);
    }
    if (ms.length >= 2) {
      sccBlocks.push({
        id: su,
        members: ms,
        startIndex: startIdx,
        endIndex: orderedIds.length - 1,
        size: ms.length,
        layer: layerOfSuper.get(su) || 0,
      });
    }
  }

  const indexById = new Map(orderedIds.map((id, i) => [id, i]));


  const cellMap = new Map();
  for (const e of sliceEdges) {
    const row = indexById.get(e.from);
    const col = indexById.get(e.to);
    if (row === undefined || col === undefined) continue;
    const ck = `${row}:${col}`;
    const isAboveDiagonal = row < col;
    const ex = cellMap.get(ck) || {
      key: ck,
      row,
      col,
      from: e.from,
      to: e.to,
      edgeKeys: [],
      edgeKinds: [],
      weight: 0,
      isScc: false,
      isSdp: false,
      isAboveDiagonal,
      isDiagonal: row === col,
      deltaI: null,
    };
    ex.edgeKeys.push(e.key);
    if (!ex.edgeKinds.includes(e.edgeKind)) ex.edgeKinds.push(e.edgeKind);
    ex.weight += e.weight;
    if (e.edgeKind === 'import' && (e.from === e.to || (superOf.get(e.from) === superOf.get(e.to) && (membersOf.get(superOf.get(e.from))?.length || 0) >= 2))) {
      ex.isScc = true;
    }
    if (e.isSdpViolation) {
      ex.isSdp = true;
      ex.deltaI = Math.max(ex.deltaI ?? 0, e.deltaI ?? 0);
    }
    cellMap.set(ck, ex);
  }

  const cells = [...cellMap.values()].sort((a, b) => (a.row - b.row) || (a.col - b.col));
  let aboveDiagonalCount = 0;
  let belowDiagonalCount = 0;
  for (const c of cells) {
    if (c.isAboveDiagonal) aboveDiagonalCount++;
    else if (c.row > c.col) belowDiagonalCount++;
  }

  const cycleCellCount = cells.filter(cell => cell.isScc).length;
  const importCells = cells.filter(cell => cell.edgeKinds.includes('import')).length;

  return {
    orderedIds,
    indexById,
    sccs,
    sccBlocks,
    layerOfId,
    cells,
    aboveDiagonalCount,
    belowDiagonalCount,
    cycleCellCount,
    feedbackRatio: importCells ? Number((cycleCellCount / importCells).toFixed(4)) : 0,
  };
}

export function matrixCellPresentation(cell, edgeByKey) {
  const edges = cell.edgeKeys.map(key => edgeByKey.get(key)).filter(Boolean);
  const importKey = edges.find(edge => edge.edgeKind === 'import')?.key || null;
  const evidence = [...new Set(edges.flatMap(edge => edge.evidenceRefs || []))];
  const cycle = Boolean(importKey && cell.isScc);
  return { importKey, evidence, cycle };
}

export function matrixCellRecord(cell, model, paneId) {
  const { importKey, evidence, cycle } = matrixCellPresentation(cell, model.edgeByKey);
  const { from, to, row, col, weight, isSdp, isAboveDiagonal, deltaI } = cell;
  const kinds = cell.edgeKinds.join(', ');
  return {
    primitive_id: 'matrix_cell:'+paneId+':'+from+'->'+to,
    primitive_kind: 'matrix_cell',
    title: from+' -> '+to,
    subtitle: kinds+' · weight '+weight+(cycle ? ' · import cycle' : isSdp ? ' · SDP violation' : ''),
    subject_refs: [...cell.edgeKeys.slice(0,61).map(key=>'edge:'+key), 'component:'+from, 'component:'+to, 'rev:'+model.headShort],
    revision_clock: { source_rev:model.headSha, governance_rev:null, source_clock:model.extractedAt, governance_clock:null },
    derivation: {
      formula_or_method: 'Tarjan ordering on static imports. Cells retain all recorded relationship kinds.',
      parameters: { row, col, weight, is_above_diagonal:isAboveDiagonal, is_scc:cycle, is_sdp:isSdp, delta_i:deltaI },
      is_computed_representation: true,
    },
    epistemic_class: 'observed_unproven',
    coverage_and_limits: 'Static references only. Import removal is hypothetical and preserves other relationships.',
    summary_facts: [
      'Row '+(row+1)+' · Column '+(col+1)+' · '+kinds,
      ...evidence.slice(0,2).map(ref=>'Evidence: '+ref),
    ],
    representation:'matrix', pane_id:paneId,
    drilldown_available: { simulate_sever:Boolean(importKey), isolate_endpoints:true, amnion:true },
    metadata: { edgeKey:importKey || cell.edgeKeys[0], from, to, row, col, weight, isScc:cycle, isSdp, isAboveDiagonal, deltaI },
  };
}

export function computeTarjanOrder(model, componentIds, edgeKeys = null) {
  const idSet = new Set(componentIds.filter((id) => model.compById.has(id)));
  let sliceEdges;
  if (Array.isArray(edgeKeys)) {
    const eSet = new Set(edgeKeys);
    sliceEdges = model.edges.filter((e) => eSet.has(e.key) && idSet.has(e.from) && idSet.has(e.to));
  } else {
    sliceEdges = model.edges.filter((e) => idSet.has(e.from) && idSet.has(e.to));
  }
  return computeTarjanOrderFromParts([...idSet], sliceEdges, model.compById);
}





function finalizeSlice(model, {
  id,
  name,
  kind,
  expression,
  recipe,
  componentIds,
  cutEdges = [],
  isHypothetical = false,
  counterfactual = null,
  epochId = null,
}) {
  const cleanComps = [...new Set(componentIds)]
    .filter((cid) => model.compById.has(cid))
    .sort(cmpAscii);
  const compSet = new Set(cleanComps);

  const cutPairSet = new Set(cutEdges.map((ce) => `${stripCanonicalPrefix(ce.from)}->${stripCanonicalPrefix(ce.to)}`));
  const cutKeySet = new Set(cutEdges.map((ce) => ce.edgeKey).filter(Boolean));

  const sliceEdges = model.edges.filter((e) => {
    if (!compSet.has(e.from) || !compSet.has(e.to)) return false;
    if (e.isCodeEdge && (cutKeySet.has(e.key) || cutPairSet.has(`${e.from}->${e.to}`))) return false;
    return true;
  });
  const edgeKeys = sliceEdges.map((e) => e.key).sort(cmpAscii);

  const commSet = new Set();
  let fileCount = 0;
  let bytesTotal = 0;
  let governedCount = 0;
  let unprovenCount = 0;
  for (const cid of cleanComps) {
    const c = model.compById.get(cid);
    if (!c) continue;
    if (c.communityId) commSet.add(c.communityId);
    fileCount += c.fileCount;
    bytesTotal += c.sourceBytes;
    if (c.isGoverned) governedCount++;
    if (c.fourRealityPosture === 'observed_unproven') unprovenCount++;
  }

  const codeEdges = sliceEdges.filter((e) => e.isCodeEdge);
  const stats = computeGraphTopologyStats(cleanComps, codeEdges);

  const subjectRefs = [
    `repo:${model.repository}`,
    `rev:${model.headShort}`,
    `slice:${id}`,
    ...cleanComps.slice(0, 12).map((cid) => `component:${cid}`),
  ];
  if (epochId) subjectRefs.push(`epoch:${epochId}`);
  if (isHypothetical) {
    for (const ce of cutEdges.slice(0, 6)) {
      subjectRefs.push(`hypothetical_cut:${ce.from}->${ce.to}`);
    }
  }

  return Object.freeze({
    id,
    name,
    kind,
    expression,
    recipe,
    componentIds: Object.freeze(cleanComps),
    edgeKeys: Object.freeze(edgeKeys),
    communityIds: Object.freeze([...commSet].sort(cmpAscii)),
    fileCount,
    bytesTotal,
    sccCount: stats.scc_count,
    sdpCount: stats.sdp_count,
    governedCount,
    unprovenCount,
    is_hypothetical: Boolean(isHypothetical),
    mutates_repository: false,
    cutEdges: Object.freeze(cutEdges.map((ce) => ({
      from: stripCanonicalPrefix(ce.from),
      to: stripCanonicalPrefix(ce.to),
      edgeKey: ce.edgeKey || null,
    }))),
    counterfactual: counterfactual || null,
    epochId: epochId || null,
    subject_refs: Object.freeze(subjectRefs),
    createdAt: new Date().toISOString(),
  });
}

export const SliceEngine = Object.freeze({
  createRepositorySlice(model) {
    return finalizeSlice(model, {
      id: 'slice_repo',
      name: 'Full Architecture',
      kind: 'repository',
      expression: `repo(${model.repoKey})`,
      recipe: { op: 'repository' },
      componentIds: model.components.map((c) => c.shortId),
    });
  },

  createCommunitySlice(model, commId) {
    const comm =
      model.communityById.get(commId) ||
      model.communities.find((cm) => cm.label.toLowerCase() === String(commId || '').toLowerCase()) ||
      model.communities[0];
    if (!comm) return SliceEngine.createRepositorySlice(model);
    return finalizeSlice(model, {
      id: `slice_comm_${slugify(comm.id)}`,
      name: `Formation: ${comm.label}`,
      kind: 'community',
      expression: `formation(${comm.label})`,
      recipe: { op: 'community', commId: comm.id },
      componentIds: comm.componentIds,
    });
  },

  createNeighborhoodSlice(model, compId, depth = 1, direction = 'both') {
    const seed = stripCanonicalPrefix(compId);
    const d = Math.max(1, Math.min(3, Number(depth) || 1));
    const dir = direction === 'in' || direction === 'out' ? direction : 'both';
    if (!model.compById.has(seed)) {
      return finalizeSlice(model, {
        id: `slice_nb_${slugify(seed)}_d${d}_${dir}`,
        name: `Neighborhood: ${seed} (empty)`,
        kind: 'neighborhood',
        expression: `neighborhood(${seed}, d=${d}, dir=${dir})`,
        recipe: { op: 'neighborhood', compId: seed, depth: d, direction: dir },
        componentIds: [],
      });
    }

    const visited = new Set([seed]);
    let frontier = [seed];
    for (let step = 0; step < d; step++) {
      const next = [];
      for (const cur of frontier) {
        const comp = model.compById.get(cur);
        if (!comp) continue;
        const nbrs =
          dir === 'in'
            ? comp.inNeighbors
            : dir === 'out'
              ? comp.outNeighbors
              : [...comp.inNeighbors, ...comp.outNeighbors];
        for (const nb of nbrs) {
          if (!visited.has(nb)) {
            visited.add(nb);
            next.push(nb);
          }
        }
      }
      frontier = next;
      if (frontier.length === 0) break;
    }

    const dirTag = dir === 'both' ? '' : `, ${dir}`;
    return finalizeSlice(model, {
      id: `slice_nb_${slugify(seed)}_d${d}_${dir}`,
      name: `${seed} (${d}-hop${dirTag})`,
      kind: 'neighborhood',
      expression: `neighborhood(${seed}, d=${d}${dirTag})`,
      recipe: { op: 'neighborhood', compId: seed, depth: d, direction: dir },
      componentIds: [...visited],
    });
  },

  createSccSlice(model) {
    const members = [];
    for (const s of model.sccs) {
      for (const m of s.members) members.push(m);
    }
    return finalizeSlice(model, {
      id: 'slice_scc_closure',
      name: 'Tarjan SCC Cycles',
      kind: 'scc',
      expression: 'scc_closure()',
      recipe: { op: 'scc' },
      componentIds: members,
    });
  },

  createSdpSlice(model) {
    const members = new Set();
    for (const e of model.sdpViolations) {
      members.add(e.from);
      members.add(e.to);
    }
    return finalizeSlice(model, {
      id: 'slice_sdp_frontier',
      name: 'SDP Instability Frontier',
      kind: 'sdp',
      expression: 'sdp_frontier()',
      recipe: { op: 'sdp' },
      componentIds: [...members],
    });
  },

  createGovernanceSlice(model) {
    const members = model.components.filter((c) => c.isGoverned).map((c) => c.shortId);
    return finalizeSlice(model, {
      id: 'slice_governance_scope',
      name: 'Governance-Bound Scope',
      kind: 'governance',
      expression: 'governance_bound()',
      recipe: { op: 'governance' },
      componentIds: members,
    });
  },

  createEpochTransformedSlice(model, epochDetail) {
    const arch = epochDetail?.architecture_transformation || null;
    const states = arch?.component_states || {};
    const members = [];
    for (const [shortId, st] of Object.entries(states)) {
      if (st.status === 'born_in_epoch' || st.status === 'transformed_in_epoch') {
        members.push(shortId);
      }
    }
    const label = epochDetail?.label || epochDetail?.epoch_id || 'Epoch';
    const shortTag = String(label).split(' ')[0] || 'E';
    const epochId = epochDetail?.epoch_id || 'epoch';
    return finalizeSlice(model, {
      id: `slice_epoch_${slugify(epochId)}`,
      name: `Born & Transformed @ ${shortTag}`,
      kind: 'epoch_transformed',
      expression: `epoch_delta(${shortTag})`,
      recipe: { op: 'epoch_transformed', epochId },
      componentIds: members,
      epochId,
    });
  },

  composeSlices(model, op, sliceA, sliceB, customName = null) {
    const normOp = op === 'union' || op === 'intersect' || op === 'subtract' ? op : 'intersect';
    const setA = new Set(sliceA?.componentIds || []);
    const setB = new Set(sliceB?.componentIds || []);
    let resultIds = [];
    let symbol = '∩';
    if (normOp === 'union') {
      symbol = '∪';
      resultIds = [...new Set([...setA, ...setB])];
    } else if (normOp === 'intersect') {
      symbol = '∩';
      resultIds = [...setA].filter((x) => setB.has(x));
    } else {
      symbol = '\\';
      resultIds = [...setA].filter((x) => !setB.has(x));
    }
    const exprA = sliceA?.expression || '∅';
    const exprB = sliceB?.expression || '∅';
    const expression = `${exprA} ${symbol} ${exprB}`;
    const defaultName =
      customName ||
      `${sliceA?.name || 'A'} ${symbol} ${sliceB?.name || 'B'}`;
    const idHash = fnv1a32(`${normOp}:${expression}`).toString(36).slice(0, 6);
    return finalizeSlice(model, {
      id: `slice_${normOp}_${idHash}`,
      name: defaultName,
      kind: 'composed',
      expression,
      recipe: {
        op: normOp,
        left: sliceA?.recipe || { op: 'repository' },
        right: sliceB?.recipe || { op: 'repository' },
        customName: customName || null,
      },
      componentIds: resultIds,
    });
  },

  createCounterfactualSlice(model, parentSlice, cutEdges, counterfactualResult, epochId = null) {
    const base = parentSlice || SliceEngine.createRepositorySlice(model);
    const cleanCuts = (Array.isArray(cutEdges) ? cutEdges : []).map((ce) => ({
      from: stripCanonicalPrefix(ce.from),
      to: stripCanonicalPrefix(ce.to),
      edgeKey: ce.edgeKey || null,
    }));
    const cutLabel = cleanCuts.map((c) => `${c.from}->${c.to}`).join(', ');
    const identity = epochId ? JSON.stringify([model.headSha, base.id, cleanCuts]) : `${base.id}:${cutLabel}`;
    const hash = fnv1a32(identity).toString(36).slice(0, 6);
    const expression = `sever(${base.expression}, [${cutLabel}])`;
    const shortCut = cleanCuts.length === 1
      ? `${cleanCuts[0].from} -/-> ${cleanCuts[0].to}`
      : `${cleanCuts.length} edges severed`;

    return finalizeSlice(model, {
      id: `slice_cf_${hash}`,
      name: `Hypothetical: ${shortCut}`,
      kind: 'counterfactual',
      expression,
      recipe: {
        op: 'counterfactual',
        parent: base.recipe,
        cutEdges: cleanCuts,
        ...(epochId ? { epochId, revision: model.headSha } : {}),
      },
      epochId,
      componentIds: base.componentIds,
      cutEdges: cleanCuts,
      isHypothetical: true,
      counterfactual: counterfactualResult
        ? { ...counterfactualResult, is_hypothetical: true, mutates_repository: false }
        : { is_hypothetical: true, mutates_repository: false },
    });
  },

  rehydrateSlice(model, serialized, extraContext = {}) {
    if (!serialized) return SliceEngine.createRepositorySlice(model);


    if (typeof serialized === 'string') {
      const expr = serialized.trim();
      if (!expr || expr.startsWith('repo(')) return SliceEngine.createRepositorySlice(model);
      if (expr === 'scc_closure()') return SliceEngine.createSccSlice(model);
      if (expr === 'sdp_frontier()') return SliceEngine.createSdpSlice(model);
      if (expr === 'governance_bound()') return SliceEngine.createGovernanceSlice(model);
      const nbM = expr.match(/^neighborhood\(([^,)]+)(?:,\s*d=(\d+))?(?:,\s*(?:dir=)?(in|out|both))?\)$/);
      if (nbM) {
        return SliceEngine.createNeighborhoodSlice(model, nbM[1].trim(), Number(nbM[2] || 1), nbM[3] || 'both');
      }
      const formM = expr.match(/^formation\((.+)\)$/);
      if (formM) {
        return SliceEngine.createCommunitySlice(model, formM[1].trim());
      }
      for (const [sym, op] of [[' ∩ ', 'intersect'], [' ∪ ', 'union'], [' \\ ', 'subtract']]) {
        const idx = expr.indexOf(sym);
        if (idx > 0) {
          const left = SliceEngine.rehydrateSlice(model, expr.slice(0, idx), extraContext);
          const right = SliceEngine.rehydrateSlice(model, expr.slice(idx + sym.length), extraContext);
          return SliceEngine.composeSlices(model, op, left, right);
        }
      }
      return SliceEngine.createRepositorySlice(model);
    }

    const recipe = serialized.recipe || serialized;
    const op = recipe.op || serialized.kind || 'repository';
    if (op === 'repository') return SliceEngine.createRepositorySlice(model);
    if (op === 'community') return SliceEngine.createCommunitySlice(model, recipe.commId);
    if (op === 'neighborhood') {
      return SliceEngine.createNeighborhoodSlice(model, recipe.compId, recipe.depth || 1, recipe.direction || 'both');
    }
    if (op === 'scc') return SliceEngine.createSccSlice(model);
    if (op === 'sdp') return SliceEngine.createSdpSlice(model);
    if (op === 'governance') return SliceEngine.createGovernanceSlice(model);
    if (op === 'epoch_transformed') {
      const epochDetail = extraContext.epochCache?.get(`${model.repoKey}:${recipe.epochId}`) || serialized.epochDetail;
      if (epochDetail) return SliceEngine.createEpochTransformedSlice(model, epochDetail);

      if (Array.isArray(serialized.componentIds)) {
        return finalizeSlice(model, {
          id: serialized.id || `slice_epoch_${slugify(recipe.epochId)}`,
          name: serialized.name || `Born & Transformed @ ${recipe.epochId}`,
          kind: 'epoch_transformed',
          expression: serialized.expression || `epoch_delta(${recipe.epochId})`,
          recipe,
          componentIds: serialized.componentIds,
          epochId: recipe.epochId,
        });
      }
      return SliceEngine.createRepositorySlice(model);
    }
    if (op === 'union' || op === 'intersect' || op === 'subtract') {
      const left = SliceEngine.rehydrateSlice(model, recipe.left, extraContext);
      const right = SliceEngine.rehydrateSlice(model, recipe.right, extraContext);
      return SliceEngine.composeSlices(model, op, left, right, recipe.customName || serialized.name);
    }
    if (op === 'counterfactual') {
      const parent = SliceEngine.rehydrateSlice(model, recipe.parent, extraContext);
      if (recipe.epochId) {
        const detail = extraContext.epochCache?.get(`${model.repoKey}:${recipe.epochId}`);
        return historicalCounterfactualSlice(model, detail, parent, recipe.cutEdges, recipe.epochId, recipe.revision);
      }
      return SliceEngine.createCounterfactualSlice(
        model,
        parent,
        recipe.cutEdges || serialized.cutEdges || [],
        serialized.counterfactual || null,
      );
    }
    return SliceEngine.createRepositorySlice(model);
  },

  serializeSlice(slice) {
    return {
      id: slice.id,
      name: slice.name,
      kind: slice.kind,
      expression: slice.expression,
      recipe: slice.recipe,
      componentIds: [...slice.componentIds],
      cutEdges: [...slice.cutEdges],
      is_hypothetical: slice.is_hypothetical,
      counterfactual: slice.is_hypothetical && slice.epochId ? null : slice.counterfactual,
      epochId: slice.epochId,
    };
  },
});






function incomingDependencies(edges) {
  const incoming = new Map();
  for (const edge of edges) {
    if (!incoming.has(edge.to)) incoming.set(edge.to, []);
    incoming.get(edge.to).push(edge);
  }
  for (const edges of incoming.values()) {
    edges.sort((a, b) => cmpAscii(a.from, b.from) || cmpAscii(a.key, b.key));
  }
  return incoming;
}



function routesToDependency(target, incoming) {
  const next = new Map([[target, null]]);
  const queue = [target];
  for (let cursor = 0; cursor < queue.length; cursor++) {
    for (const edge of incoming.get(queue[cursor]) || []) {
      if (next.has(edge.from)) continue;
      next.set(edge.from, edge);
      queue.push(edge.from);
    }
  }
  return next;
}

function modeledDependencyRoutes(beforeEdges, afterEdges, cutEdges) {
  const before = incomingDependencies(beforeEdges);
  const after = incomingDependencies(afterEdges);
  const byTarget = new Map();
  const seen = new Set();
  const impacts = [];
  for (const { from, to } of cutEdges) {
    const pair = JSON.stringify([from, to]);
    if (seen.has(pair)) continue;
    seen.add(pair);
    if (!byTarget.has(to)) {
      const observed = routesToDependency(to, before);
      const modeled = routesToDependency(to, after);
      const lost = [...observed.keys()].filter((id) => !modeled.has(id)).sort(cmpAscii);
      byTarget.set(to, { modeled, lost });
    }
    const { modeled, lost } = byTarget.get(to);
    const alternate = [];
    for (let edge = modeled.get(from); edge; edge = modeled.get(edge.to)) {
      alternate.push({ from: edge.from, to: edge.to, edgeKind: edge.edgeKind, evidenceRefs: edge.evidenceRefs });
    }
    impacts.push({ from, to, alternate, lost });
  }
  return impacts;
}

function evaluateLocalCounterfactual(model, cutEdges, historical = false) {
  const allIds = model.components.map((c) => c.shortId);
  const codeEdges = model.edges.filter((e) => e.isCodeEdge);
  const cutPairs = new Set(cutEdges.map((ce) => `${ce.from}->${ce.to}`));
  const removedEdges = codeEdges.filter((e) => cutPairs.has(`${e.from}->${e.to}`));
  const remainingEdges = codeEdges.filter((e) => !cutPairs.has(`${e.from}->${e.to}`));

  const before = computeGraphTopologyStats(allIds, codeEdges);
  const after = computeGraphTopologyStats(allIds, remainingEdges);

  const affected = new Set();
  for (const ce of cutEdges) {
    affected.add(ce.from);
    affected.add(ce.to);
  }
  for (const id of allIds) {
    if (Math.abs((after.cbDir.get(id) || 0) - (before.cbDir.get(id) || 0)) > 1e-5) {
      affected.add(id);
    }
  }

  return {
    schema_version: 'darkmatter.counterfactual.local_fallback.v1',
    evaluator: 'local_graph_evaluator',
    epistemic_class: 'hypothetical_structural_perturbation_copy',
    is_hypothetical: true,
    mutates_repository: false,
    implies_runtime_causality: false,
    governance_authority: 'none',
    repository: model.repository,
    rev: model.headSha,
    removed_edges: removedEdges.map((e) => ({ from: e.from, to: e.to, edge_kind: e.edgeKind, weight: e.weight })),
    ...(historical ? { modeled_routes: modeledDependencyRoutes(codeEdges, remainingEdges, cutEdges) } : {}),
    before: {
      v: before.v,
      e_dir: before.e_dir,
      e_undir: before.e_undir,
      beta_0: before.beta_0,
      beta_1: before.beta_1,
      scc_count: before.scc_count,
      scc_nodes: before.scc_nodes,
      sdp_count: before.sdp_count,
    },
    after: {
      v: after.v,
      e_dir: after.e_dir,
      e_undir: after.e_undir,
      beta_0: after.beta_0,
      beta_1: after.beta_1,
      scc_count: after.scc_count,
      scc_nodes: after.scc_nodes,
      sdp_count: after.sdp_count,
    },
    delta: {
      delta_beta_0: after.beta_0 - before.beta_0,
      delta_beta_1: after.beta_1 - before.beta_1,
      delta_scc_count: after.scc_count - before.scc_count,
      delta_scc_nodes: after.scc_nodes - before.scc_nodes,
      delta_sdp_net: after.sdp_count - before.sdp_count,
    },
    delta_beta1: after.beta_1 - before.beta_1,
    delta_scc_count: after.scc_count - before.scc_count,
    delta_sdp_count: after.sdp_count - before.sdp_count,
    affected_modules: [...affected].sort(cmpAscii),
    remaining_sccs: after.sccs.map((s) => s.members),
    disclosure:
      historical
        ? 'Deterministic static topology of the observed historical slice. Runtime behavior and governance are outside this model.'
        : 'Deterministic read-only fallback using the current static graph.',
  };
}

function normalizeCounterfactualResponse(raw, cutEdges) {
  const d = raw?.delta || {};
  return {
    ...raw,
    evaluator: raw?.evaluator || 'host_adapter_counterfactual',
    is_hypothetical: true,
    mutates_repository: false,
    cut_edges: cutEdges,
    delta_beta1: d.delta_beta_1 ?? raw?.delta_beta1 ?? 0,
    delta_scc_count: d.delta_scc_count ?? raw?.delta_scc_count ?? 0,
    delta_sdp_count: d.delta_sdp_net ?? raw?.delta_sdp_count ?? 0,
    affected_modules: Array.isArray(raw?.affected_modules) ? raw.affected_modules : [],
    remaining_sccs: Array.isArray(raw?.remaining_sccs) ? raw.remaining_sccs : [],
  };
}

function exactDependencyGraph(mesh, repository, scope, revision, expectedTree) {
  const unavailable = { status: 'unavailable', revision, edges: [] };
  if (!FULL_SHA.test(revision || '') || mesh?.revision?.sha !== revision || mesh.repository !== repository ||
      (scope && mesh.repo_scope !== scope) || !Array.isArray(mesh.components) || !Array.isArray(mesh.edges)) return unavailable;
  const coverage = mesh.coverage?.edge_status;
  if (coverage === 'source_free_cloud_projection') {

    if (mesh.coverage.edge_inventory_complete !== true || !FULL_SHA.test(expectedTree ?? '') ||
        mesh.revision.tree_sha !== expectedTree) return unavailable;
  } else if ((coverage !== 'recorded' && coverage !== 'none_recorded') ||
      (coverage === 'none_recorded') !== (mesh.edges.length === 0)) return unavailable;

  const identities = new Map();
  const seen = new Set();
  for (const component of mesh.components) {
    if (!component?.id || !component.canonical_id || identities.has(component.id) ||
        seen.has(component.canonical_id)) return unavailable;
    identities.set(component.id, component.canonical_id);
    seen.add(component.canonical_id);
  }
  const byKey = new Map();
  for (const row of mesh.edges) {
    if (!row?.from || !row.to || !row.from_canonical_id || !row.to_canonical_id || !row.basis ||
        identities.get(row.from) !== row.from_canonical_id || identities.get(row.to) !== row.to_canonical_id) return unavailable;
    const weight = Number(row.weight);
    if (!Number.isFinite(weight) || weight < 1) return unavailable;
    const edgeKind = relationshipKind(row.edge_kind);
    const key = makeEdgeKey(row.from, row.to, edgeKind);
    if (byKey.has(key)) {
      mergeRelationship(byKey.get(key), row);
      continue;
    }
    byKey.set(key, {
      key,
      from: row.from,
      to: row.to,
      fromCanonical: row.from_canonical_id,
      toCanonical: row.to_canonical_id,
      edgeKind,
      basis: row.basis,
      weight,
      evidenceRefs: Array.isArray(row.evidence_refs) ? [...row.evidence_refs] : [],
      isSccEdge: Boolean(row.in_cycle),
      isSdpViolation: false,
    });
  }
  return { status: 'observed', revision, edges: [...byKey.values()], identities };
}

function historicalSliceGraph(model, detail, slice) {
  const graph = detail?.historicalDependencies;
  if (!graph || !slice) return { status: 'unavailable', edges: [] };
  if (graph.status !== 'observed') return graph;
  const states = detail.architecture_transformation?.component_states;
  const full = slice.kind === 'repository';
  const pinnedCut = slice.is_hypothetical && slice.recipe?.revision === graph.revision;
  const componentIds = (full ? [...graph.identities.keys()] : slice.componentIds).filter(id => {
    const state = states?.[id];
    const identity = graph.identities.get(id);
    return identity && (full || pinnedCut || identity === model.compById.get(id)?.canonicalId) &&
      (!state || (state.canonical_id === identity && state.status !== 'absent_at_epoch' && state.files_at_epoch > 0));
  });
  const selected = new Set(componentIds);
  const edges = graph.edges.filter(edge => selected.has(edge.from) && selected.has(edge.to));
  return { ...graph, edges, componentIds };
}

function historicalCounterfactualSlice(model, detail, parent, cuts, epochId, revision) {
  const graph = historicalSliceGraph(model, detail, parent);
  if (parent?.is_hypothetical || graph.status !== 'observed' || graph.revision !== revision || !FULL_SHA.test(revision)) {
    throw new Error('The exact dependency topology for this historical pane is unavailable.');
  }
  const edges = graph.edges.map((edge) => ({ ...edge, isCodeEdge: edge.edgeKind === 'import' }));

  const imports = new Set(edges.filter(edge => edge.isCodeEdge).map(edge => edge.key));
  if (!Array.isArray(cuts) || !cuts.length || cuts.some(cut => {
    if (!cut?.from || !cut.to) return true;
    const key = makeEdgeKey(cut.from, cut.to, 'import');
    return !imports.has(key) || (cut.edgeKey && cut.edgeKey !== key);
  })) throw new Error('An observed code dependency between the selected endpoints is required.');
  const historical = {
    ...model,
    headSha: revision,
    headShort: revision.slice(0, 8),
    compById: graph.snapshot.compById,
    components: graph.componentIds.map((id) => graph.snapshot.compById.get(id)),
    edges,
  };
  return SliceEngine.createCounterfactualSlice(historical, { ...parent, componentIds: graph.componentIds },
    cuts, evaluateLocalCounterfactual(historical, cuts, true), epochId);
}





const EXPERIMENT_ORIGIN_KINDS = new Set(['matrix_cell', 'dependency_edge', 'scc_cycle', 'component_node']);
const MAX_INSPECTION_FRAMES = 16;
const MAX_INSPECTION_OFFSET = 96;

function sameInspectionBasis(left, right) {
  return Boolean(left && right && left.repoKey === right.repoKey &&
    left.revision === right.revision && left.sliceId === right.sliceId);
}

function normalizeInspectionFrame(frame) {
  if (!frame || typeof frame.repoKey !== 'string' || typeof frame.sliceId !== 'string' ||
      typeof frame.componentId !== 'string' || !/^(?:[a-f0-9]{40}|[a-f0-9]{64})$/.test(frame.revision ?? '') ||
      !Array.isArray(frame.offset) || frame.offset.length !== 3 ||
      !frame.offset.every(Number.isFinite) || !Number.isFinite(frame.yaw) ||
      Math.hypot(...frame.offset) > MAX_INSPECTION_OFFSET) return null;
  return {
    componentId: frame.componentId,
    repoKey: frame.repoKey,
    revision: frame.revision,
    sliceId: frame.sliceId,
    offset: [...frame.offset],
    yaw: Math.abs(frame.yaw) <= Math.PI ? frame.yaw : Math.atan2(Math.sin(frame.yaw), Math.cos(frame.yaw)),
  };
}

function restoreInspectionFrames(frames) {
  if (!Array.isArray(frames)) return [];
  const restored = [];
  for (const input of frames.slice(0, MAX_INSPECTION_FRAMES)) {
    const frame = normalizeInspectionFrame(input);
    if (frame && !restored.some((prior) => prior.componentId === frame.componentId && sameInspectionBasis(prior, frame))) {
      restored.push(frame);
    }
  }
  return restored;
}

const WORKSPACE_INVESTIGATION_SCHEMA = 'darkmatter.workspace.investigation.v1';
const FULL_SHA = /^[a-f0-9]{40}$/;
const compareRefs = (a, b) => JSON.stringify([...a].sort()) === JSON.stringify([...b].sort());

function workspaceInvestigationRecord(row) {
  return {
    id: row.investigation_id,
    name: row.title,
    repo_key: row.repository,
    head_short: row.rev.slice(0, 8),
    saved_at: row.updated_at,
    state: row.workspace,
    anchor: { revision: row.rev, tree: row.tree_sha },
  };
}


function comparisonPath(path) {
  return typeof path === 'string' && path.length > 0 && new TextEncoder().encode(path).length <= 1024 &&
    !/^[\/:-]|\\|\.\.|\p{Cc}/u.test(path);
}


function validInventoryPage(page, after) {
  if (page?.inventory !== true || (page.after ?? '') !== after ||
      !Array.isArray(page.files) || page.files.length > 128) return false;
  const encoder = new TextEncoder();
  let previous = encoder.encode(after);
  for (const row of page.files) {
    if (!comparisonPath(row?.file_path)) return false;
    const next = encoder.encode(row.file_path);
    let i = 0;
    while (i < previous.length && previous[i] === next[i]) i++;
    if (i === next.length || (i < previous.length && previous[i] > next[i])) return false;
    previous = next;
  }
  return !page.next_path || page.next_path === page.files.at(-1)?.file_path;
}

const HUNK_HEADER_RE = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@/;

export function comparisonAnchor({sha,treeSha,parentSha,path,offset,side,number,file,repo,hunk}) {
  if (!FULL_SHA.test(sha) || !FULL_SHA.test(treeSha) || sha === parentSha ||
      !(parentSha === '' || FULL_SHA.test(parentSha)) || !Number.isSafeInteger(offset) ||
      offset < 0 || offset > 4 * 1024 * 1024 || offset%200 || !['old','new'].includes(side) ||
      !Number.isSafeInteger(number) || number < 1 || number > 10000000 ||
      (path !== '' && !comparisonPath(path)) || !comparisonPath(file)) throw Error('Invalid saved comparison.');
  const anchor = {sha,treeSha,parentSha,path,offset,side,number,file};
  if (repo !== undefined) {
    const cleanRepo = sanitizeNonEmptyString(repo);
    if (!cleanRepo) throw Error('Invalid saved comparison.');
    anchor.repo = cleanRepo;
  }
  if (hunk !== undefined) {
    const cleanHunk = sanitizeNonEmptyString(hunk);
    if (!cleanHunk || !HUNK_HEADER_RE.test(cleanHunk)) throw Error('Invalid saved comparison.');
    anchor.hunk = cleanHunk;
  }
  return anchor;
}

export function resolveCustodyNavigationTarget({
  repo = '',
  sha = '',
  parentSha = '',
  treeSha = '',
  path = '',
  file = '',
  hunk = '',
  side = '',
  number = null,
  title = '',
  contributor = '',
} = {}) {
  const cleanRepo = sanitizeNonEmptyString(repo);
  const cleanSha = sanitizeNonEmptyString(sha).toLowerCase();
  const cleanParent = typeof parentSha === 'string' ? parentSha.trim().toLowerCase() : null;
  const cleanTree = sanitizeNonEmptyString(treeSha).toLowerCase();
  const cleanPath = sanitizeNonEmptyString(path);
  const cleanFile = sanitizeNonEmptyString(file) || cleanPath;
  const cleanHunk = sanitizeNonEmptyString(hunk);

  if (!cleanRepo) {
    return Object.freeze({ ok: false, reason: 'missing_repository', error: 'Repository identity must be resolved before switching views.' });
  }
  if (!FULL_SHA.test(cleanSha)) {
    return Object.freeze({ ok: false, reason: 'missing_full_commit', error: 'Full 40-character commit SHA is required before switching views.' });
  }
  if (cleanParent === null || cleanParent === cleanSha || !(cleanParent === '' || FULL_SHA.test(cleanParent))) {
    return Object.freeze({ ok: false, reason: 'invalid_parent_commit', error: 'Parent commit identity must be resolved before switching views.' });
  }
  if (!cleanFile || !comparisonPath(cleanFile) || (cleanPath && !comparisonPath(cleanPath))) {
    return Object.freeze({ ok: false, reason: 'missing_or_invalid_path', error: 'File path must be resolved before switching views.' });
  }
  if (!cleanHunk || !HUNK_HEADER_RE.test(cleanHunk)) {
    return Object.freeze({ ok: false, reason: 'missing_hunk', error: 'Exact diff hunk header must be resolved before switching views.' });
  }
  if (cleanTree && !FULL_SHA.test(cleanTree)) {
    return Object.freeze({ ok: false, reason: 'invalid_tree_sha', error: 'Tree SHA must be a full 40-character hash when supplied.' });
  }
  return Object.freeze({
    ok: true,
    matched_by_title_or_contributor_only: false,
    target: Object.freeze({
      repo: cleanRepo,
      sha: cleanSha,
      parentSha: cleanParent,
      treeSha: cleanTree,
      path: cleanPath || cleanFile,
      file: cleanFile,
      hunk: cleanHunk,
      side: ['old', 'new'].includes(side) ? side : '',
      number: Number.isSafeInteger(number) && number > 0 ? number : null,
      title: sanitizeNonEmptyString(title),
      contributor: sanitizeNonEmptyString(contributor),
    }),
  });
}

const SWAPPED_HUNK_HEADER_RE = /^@@ \+\d+(?:,\d+)? -\d+(?:,\d+)? @@/;

function isDiffFileOrMetaLine(line) {
  return line.startsWith('diff --git ')
    || line.startsWith('@@ ')
    || line.startsWith('index ')
    || line.startsWith('--- ')
    || line.startsWith('+++ ')
    || line.startsWith('rename ')
    || line.startsWith('copy ')
    || line.startsWith('similarity ')
    || line.startsWith('dissimilarity ')
    || line.startsWith('old mode ')
    || line.startsWith('new mode ')
    || line.startsWith('deleted file ')
    || line.startsWith('new file ')
    || line.startsWith('Binary files ');
}

export function parseComparison(data) {
  if (!data || typeof data !== 'object') return [];
  if (data.old_line != null && (!Number.isSafeInteger(data.old_line) || data.old_line < 0)) {
    throw new Error('Invalid comparison old_line continuation.');
  }
  if (data.new_line != null && (!Number.isSafeInteger(data.new_line) || data.new_line < 0)) {
    throw new Error('Invalid comparison new_line continuation.');
  }
  let old = data.old_line || 0, next = data.new_line || 0;
  let oldPath = data.old_path || '', newPath = data.new_path || '';
  let hunk = Boolean(old || next);
  let currentHunk = sanitizeNonEmptyString(data.hunk || '');
  let hunkIndex = currentHunk ? 0 : -1;
  if (!data.diff) return [];
  const rawLines = data.diff.split('\n');
  if ((data.offset || 0) > 0 && rawLines.length > 0 && !isDiffFileOrMetaLine(rawLines[0])) {
    if (!hunk || (!oldPath && !newPath)) {
      throw new Error('Missing comparison continuation metadata for paged diff.');
    }
  }
  return rawLines.map(line => {
    const header = line.match(HUNK_HEADER_RE);
    let style = '', gutter = '', side = '', number = 0;
    if (line.startsWith('@@@')) throw new Error('Combined comparisons are unsupported. Select one parent.');
    if (SWAPPED_HUNK_HEADER_RE.test(line)) throw new Error('Swapped comparison hunk sides rejected.');
    if (line.startsWith('diff --git ')) {
      hunk = false;
      currentHunk = '';
      oldPath = newPath = '';
      old = next = 0;
      style = 'diff-file';
    } else if (header) {
      old = Number(header[1]); next = Number(header[2]);
      hunk = true;
      currentHunk = header[0];
      hunkIndex += 1;
      style = 'diff-hunk'; gutter = '@@';
    } else if (!hunk) {
      if (line.startsWith('--- b/') || line.startsWith('+++ a/')) {
        throw new Error('Swapped comparison file headers rejected.');
      }
      if (line.startsWith('rename from ')) oldPath = line.slice(12).trim();
      else if (line.startsWith('rename to ')) newPath = line.slice(10).trim();
      else if (line.startsWith('--- /dev/null')) oldPath = '';
      else if (line.startsWith('+++ /dev/null')) newPath = '';
      else if (line.startsWith('--- a/')) oldPath = line.slice(6).split('\t')[0];
      else if (line.startsWith('+++ b/')) newPath = line.slice(6).split('\t')[0];
    } else if (line.startsWith('+')) {
      if (next < 1) throw new Error('Swapped or misaligned comparison addition coordinate.');
      side = 'new'; number = next++; style = 'diff-add'; gutter = '+' + number;
    } else if (line.startsWith('-')) {
      if (old < 1) throw new Error('Swapped or misaligned comparison deletion coordinate.');
      side = 'old'; number = old++; style = 'diff-del'; gutter = '-' + number;
    } else if (line.startsWith(' ')) {
      if (old < 1 || next < 1) throw new Error('Swapped or misaligned comparison context coordinate.');
      old++; gutter = String(next++);
    }
    return {line, style, gutter, side, number, oldPath, newPath, hunk: currentHunk, hunkIndex};
  });
}

function sourceBasis(model, repoKey, pane, slice, epoch) {
  if (!model || model.repoKey !== repoKey || !pane || !slice || slice.is_hypothetical) return null;
  const revision = pane.epochId ? epoch?.architecture_transformation?.revision_sha : model.headSha;
  if (!FULL_SHA.test(revision || '')) return null;
  if (epoch?.historicalDependencies?.status === 'observed') {
    const graph = historicalSliceGraph(model, epoch, slice);
    slice = {...slice, componentIds: graph.componentIds};
  }
  return { repoKey, repository: model.repository, revision, epoch, epochId: pane.epochId, slice };
}

export function matchesWorkspaceSourceRead(result, path, basis) {
  return Boolean(result && basis && result.repository === basis.repository &&
    result.revision === basis.revision && result.path === path && !result.error);
}

export function workspaceSourceRecord({ paneId, basis, componentId, path, line = 1, symbol = null, sourceClock }) {
  const revision = basis.revision;
  const kind = symbol ? 'symbol_record' : 'file_record';
  const symbolId = symbol ? `:${line}:${symbol.name}` : '';
  const refs = [`file:${path}`];
  if (symbol) refs.push(`symbol:${symbol.name}`);
  refs.push(`component:${componentId}`, `rev:${revision}`);
  return {
    primitive_id: `${kind}:${paneId}:${revision}:${path}${symbolId}`,
    primitive_kind: kind,
    title: symbol ? `${symbol.kind} ${symbol.name}` : path.split('/').pop(),
    subtitle: symbol ? `${path}:${line}` : path,
    subject_refs: refs,
    revision_clock: { source_rev: revision, governance_rev: null, source_clock: sourceClock },
    derivation: {
      formula_or_method: symbol ? 'Line-indexed static declaration from committed source' : 'Committed Git tree file',
      parameters: { componentId, path, line },
      is_computed_representation: false,
    },
    epistemic_class: 'observed_unproven',
    coverage_and_limits: 'Read-only committed source observation. No runtime or proof claim.',
    summary_facts: [`Component: ${componentId}`, `Path: ${path}:${line}`],
    representation: 'source',
    pane_id: paneId,
    drilldown_available: { open_source_line: true, amnion: true },
    metadata: {
      filePath: path, componentId, shortId: componentId, line,
      ...(symbol ? { symbolName: symbol.name, symbolKind: symbol.kind } : {}),
    },
  };
}



function contradictsExecution(row, scope, decision) {
  const expected = {...scope, task_id:decision.task_id, task_revision:decision.task_revision,
    fencing_generation:decision.fencing_generation, attempt_id:decision.attempt_id,
    candidate_commit:scope.revision_sha, candidate_tree:scope.tree_sha};
  return Object.keys(expected).some(key => Object.hasOwn(row,key) && row[key] !== expected[key]);
}



export function verificationFact(check) {
  const run = typeof check.proof_run_id === 'string' ? check.proof_run_id.trim() : '';
  const label = check.proof_input_scope === 'set' ? 'Input set' :
    check.proof_input_scope === 'individual' && run ? 'Input' : 'Input (scope unknown)';
  const value = check.proof_outcome;
  const outcome = value === false ? 'failed' : value === true ? 'passed' : value || 'unknown';
  const detail = [outcome, check.proof_applicability || 'unresolved'];
  if (run) detail.push('run ' + run);
  return [label + ' ' + check.proof_input_digest, detail.join(' · ')];
}

function executionInputs(milestones, scope, decision) {
  if (!Array.isArray(milestones)) return {checks:[], checks_status:'incomplete'};
  const grouped = new Map();
  const problems = new Set();
  const present = v => typeof v === 'string' && v.trim().length > 0;
  const compareKeys = ['proof_input_digest','proof_input_scope','proof_run_id','proof_output_hash',
    'proof_outcome','proof_applicability','proof_state'];

  for (const m of milestones) {
    if (!m || m.attestation_id !== decision.attestation_id) continue;
    const isDenied = Boolean(m.denied === true);
    const isWithheld = Boolean(m.redacted || m.withheld);
    if (!isDenied && !isWithheld) {
      if (!m.proof_candidate || !m.proof_attempt) {
        problems.add('incomplete');
        if (present(m.event_id)) {
          if (!grouped.has(m.event_id)) grouped.set(m.event_id, { rows: [], problems: new Set() });
          grouped.get(m.event_id).problems.add('incomplete');
        }
        continue;
      }
      if (m.proof_candidate !== scope.revision_sha || m.proof_attempt !== decision.attempt_id) continue;
      if (!present(m.event_id) || !present(m.proof_input_digest)) {
        problems.add('incomplete');
        if (present(m.event_id)) {
          if (!grouped.has(m.event_id)) grouped.set(m.event_id, { rows: [], problems: new Set() });
          grouped.get(m.event_id).problems.add('incomplete');
        }
        continue;
      }
    }
    const key = present(m.event_id) ? m.event_id : `__missing_event_${grouped.size}`;
    if (!grouped.has(key)) grouped.set(key, { rows: [], problems: new Set() });
    const bucket = grouped.get(key);
    if (isDenied) {
      bucket.problems.add('denied');
    } else if (isWithheld) {
      bucket.problems.add('withheld');
    } else if (contradictsExecution(m, scope, decision)) {
      bucket.problems.add('conflicting');
    } else {
      bucket.rows.push(m);
    }
  }

  const checks = [];
  for (const bucket of grouped.values()) {
    if (bucket.rows.length > 1) {
      const first = bucket.rows[0];
      for (let i = 1; i < bucket.rows.length; i++) {
        if (compareKeys.some(k => first[k] !== bucket.rows[i][k])) {
          bucket.problems.add('conflicting');
          break;
        }
      }
    }
    if (bucket.problems.size > 0) {
      for (const p of bucket.problems) problems.add(p);
    } else if (bucket.rows.length > 0) {
      checks.push(bucket.rows[0]);
    }
  }

  const limits = [...problems].sort();
  const status = limits.length > 1 ? 'partial' : limits[0] || (checks.length ? 'observed' : 'unobserved');
  return {checks, checks_status:status, checks_limits:limits};
}

export const SOURCE_READ_CLASSIFICATIONS = Object.freeze([
  'unavailable',
  'inaccessible',
  'not_found',
  'invalid_input',
  'partial',
]);

let _sourceDiagFallbackSeq = 0;

function redactSourceDiagToken(raw, maxLen = 128) {
  let s = String(raw ?? '').trim();
  if (!s) return '';
  s = s.replace(/Bearer\s+[A-Za-z0-9._~+/=-]+/gi, 'Bearer [REDACTED]');
  s = s.replace(/(?:ghp|gho|ghu|ghs|ghr|github_pat)_[A-Za-z0-9_]+/g, '[REDACTED]');
  s = s.replace(/([?&](?:token|access_token|api_key|key|secret|password)=)[^&#\s]+/gi, '$1[REDACTED]');
  if (s.includes('..') || s.startsWith('/') || s.startsWith('\\') || /[\x00\r\n]/.test(s)) {
    return '[redacted]';
  }
  return s.length > maxLen ? s.slice(0, maxLen) : s;
}

function nextClientCorrelationId() {
  _sourceDiagFallbackSeq += 1;
  return `dm-src-cli-${String(_sourceDiagFallbackSeq).padStart(4, '0')}`;
}

export function classifySourceReadError(errOrPayload, context = {}) {
  const ctx = context && typeof context === 'object' ? context : {};
  const payload = errOrPayload && typeof errOrPayload === 'object' ? errOrPayload : {};
  const serverDiag = payload.diagnostic && typeof payload.diagnostic === 'object' ? payload.diagnostic : null;

  const status = Number(payload.status ?? serverDiag?.http_status ?? 0) || 0;
  const code = String(payload.code ?? (typeof payload.error === 'string' && /^[a-z0-9_]+$/.test(payload.error) ? payload.error : '') ?? '').toLowerCase();
  const rawMessage = String(payload.message ?? (typeof payload.error === 'string' ? payload.error : '') ?? '').trim();
  const pathMode = ctx.pathMode === 'hosted' ? 'hosted' : 'local';
  const requestClass = String(serverDiag?.request_class || ctx.requestClass || 'source_file');
  const correlationId = redactSourceDiagToken(
    serverDiag?.correlation_id || payload.correlationId || payload.correlation_id || ctx.correlationId || nextClientCorrelationId(),
    64,
  );
  const isTimeout = Boolean(
    status === 408
    || status === 504
    || code === 'source_read_timeout'
    || code === 'timeout'
    || payload.code === 'ETIMEDOUT'
    || (payload.name === 'TimeoutError')
    || /\b(timed?\s*out|deadline exceeded)\b/i.test(rawMessage)
  );
  const isRateLimited = status === 429 || code === 'rate_limited';
  const isInaccessible = status === 401
    || status === 403
    || [
      'unauthorized',
      'forbidden',
      'repository_forbidden',
      'missing_token',
      'invalid_token',
      'token_revoked',
      'auth_expired',
      'permission_denied',
      'remote_view_unauthorized',
      'remote_view_forbidden',
      'sensitive_path_excluded',
    ].includes(code);
  const isInvalidInput = status === 400
    || status === 409
    || status === 422
    || code.startsWith('invalid_')
    || code.startsWith('unprocessable_')
    || code === 'ambiguous_revision'
    || code === 'path_not_a_file'
    || code === 'path_not_a_tree';
  const isNotFound = status === 404 && !code.includes('unavailable');
  const isPartial = Boolean(payload.partial === true || code === 'partial_observation' || serverDiag?.classification === 'partial');

  let classification = 'unavailable';
  let retryable = false;
  let autoRetryEligible = false;
  let recoveryAction = 'return_to_pinned';
  let existenceRedacted = Boolean(serverDiag?.existence_redacted);
  let reasonCode = code || 'source_read_failed';
  let message = '';

  if (isInaccessible) {
    classification = 'inaccessible';
    retryable = false;
    autoRetryEligible = false;
    recoveryAction = 'recover_access';
    existenceRedacted = true;
    reasonCode = status === 401 ? 'auth_revoked' : 'access_denied';
    message = 'Access to the selected source is not authorized or was revoked. Your pinned location is preserved; authorize explicitly to retry.';
  } else if (isInvalidInput) {
    classification = 'invalid_input';
    retryable = false;
    autoRetryEligible = false;
    recoveryAction = 'inspect_pinned_target';
    reasonCode = code || (status === 422 ? 'unprocessable_source_request' : 'invalid_input');
    message = rawMessage
      ? redactSourceDiagToken(rawMessage, 220)
      : (status === 422
        ? 'The requested revision or source path could not be processed (HTTP 422). Your pinned location is preserved.'
        : 'The source request parameters are invalid. Your pinned location is preserved.');
  } else if (isNotFound) {
    classification = 'not_found';
    retryable = false;
    autoRetryEligible = false;
    recoveryAction = 'return_to_pinned';
    existenceRedacted = existenceRedacted || (pathMode === 'hosted' && Boolean(ctx.privateScope));
    reasonCode = code || 'not_found';
    message = existenceRedacted
      ? 'The requested revision or resource could not be resolved in the authorized scope. Your pinned location is preserved.'
      : (rawMessage
        ? redactSourceDiagToken(rawMessage, 220)
        : 'The requested revision or source resource was not found. Your pinned location is preserved.');
  } else if (isPartial) {
    classification = 'partial';
    retryable = true;
    autoRetryEligible = false;
    recoveryAction = 'retry';
    reasonCode = code || 'partial_observation';
    message = rawMessage
      ? redactSourceDiagToken(rawMessage, 220)
      : 'Only partial source data was returned. Retry to complete the read.';
  } else if (isRateLimited) {
    classification = 'unavailable';
    retryable = true;
    autoRetryEligible = true;
    recoveryAction = 'retry';
    reasonCode = 'rate_limited';
    message = 'Source read was rate limited (HTTP 429). Retry after the cooldown window; pinned state is preserved.';
  } else if (isTimeout) {
    classification = 'unavailable';
    retryable = true;
    autoRetryEligible = true;
    recoveryAction = 'retry';
    reasonCode = 'timeout';
    message = 'Source read timed out before completing. Retry when available; pinned state is preserved.';
  } else {
    classification = 'unavailable';
    const transientStatus = status === 0 || status === 502 || status === 503 || status === 504 || status >= 500;
    retryable = transientStatus && !code.includes('unsupported');
    autoRetryEligible = status === 0 || status === 502 || status === 503 || status === 504;
    recoveryAction = retryable ? 'retry' : 'return_to_pinned';
    reasonCode = code || (status >= 500 ? 'service_unavailable' : 'transport_unavailable');
    message = rawMessage
      ? redactSourceDiagToken(rawMessage, 220)
      : 'Source read is currently unavailable. Retry when available; pinned state is preserved.';
  }

  const safeRepo = existenceRedacted ? '' : redactSourceDiagToken(serverDiag?.repo || ctx.repo || '', 96);
  const safeRef = existenceRedacted ? '' : redactSourceDiagToken(serverDiag?.ref || ctx.ref || '', 64);
  const safeResource = existenceRedacted ? '' : redactSourceDiagToken(serverDiag?.resource || ctx.resource || '', 160);

  return Object.freeze({
    classification,
    request_class: requestClass,
    repo: safeRepo,
    ref: safeRef,
    resource: safeResource,
    http_status: status,
    code: reasonCode,
    correlation_id: correlationId,
    retryable,
    auto_retry_eligible: autoRetryEligible,
    existence_redacted: existenceRedacted,
    path_mode: pathMode,
    recovery_action: recoveryAction,
    retry_after_ms: Number(payload.retryAfterMs || 0) || 0,
    message,
    pinned_context: Object.freeze({
      repo: redactSourceDiagToken(ctx.repo || '', 96),
      ref: redactSourceDiagToken(ctx.ref || '', 64),
      component_id: redactSourceDiagToken(ctx.componentId || '', 120),
      resource: redactSourceDiagToken(ctx.resource || '', 160),
      line: Number.isInteger(ctx.line) && ctx.line > 0 ? ctx.line : 1,
      return_path: redactSourceDiagToken(ctx.returnPath || '', 160),
    }),
  });
}

function cancellableDelay(ms, signal) {
  const wait = Math.max(0, Number(ms) || 0);
  if (wait <= 0) return Promise.resolve();
  return new Promise((resolve, reject) => {
    if (signal?.aborted) {
      const abortErr = new Error('Source read aborted.');
      abortErr.name = 'AbortError';
      reject(abortErr);
      return;
    }
    const timer = setTimeout(() => {
      signal?.removeEventListener?.('abort', onAbort);
      resolve();
    }, wait);
    const onAbort = () => {
      clearTimeout(timer);
      const abortErr = new Error('Source read aborted.');
      abortErr.name = 'AbortError';
      reject(abortErr);
    };
    signal?.addEventListener?.('abort', onAbort, { once: true });
  });
}

export async function executeBoundedSourceRead(fn, options = {}) {
  const maxAttempts = Math.max(1, Math.min(3, Number(options.maxAttempts) || 2));
  const baseDelayMs = Math.max(0, Math.min(2000, Number(options.baseDelayMs ?? 15)));
  const maxDelayMs = Math.max(baseDelayMs, Math.min(5000, Number(options.maxDelayMs ?? 250)));
  const signal = options.signal;
  const isStillCurrent = typeof options.isStillCurrent === 'function' ? options.isStillCurrent : () => true;
  const context = options.context && typeof options.context === 'object' ? options.context : {};

  let attempts = 0;
  let lastDiag = null;
  while (attempts < maxAttempts) {
    if (signal?.aborted || !isStillCurrent()) {
      return { ok: false, data: null, attempts, superseded: true, diagnostic: null };
    }
    attempts += 1;
    try {
      const data = await fn({ attempt: attempts, signal });
      if (signal?.aborted || !isStillCurrent()) {
        return { ok: false, data: null, attempts, superseded: true, diagnostic: null };
      }
      if (data && typeof data === 'object' && data.error) {
        const diag = classifySourceReadError(data, context);
        lastDiag = diag;
        if (!diag.auto_retry_eligible || attempts >= maxAttempts) {
          return { ok: false, data, attempts, superseded: false, diagnostic: diag };
        }
        const delayMs = Math.min(maxDelayMs, Math.max(baseDelayMs * attempts, diag.retry_after_ms || 0));
        await cancellableDelay(delayMs, signal);
        continue;
      }
      return { ok: true, data, attempts, superseded: false, diagnostic: null };
    } catch (err) {
      if (signal?.aborted || err?.name === 'AbortError' || !isStillCurrent()) {
        if (err?.name === 'TimeoutError' || /\b(timed?\s*out|deadline exceeded)\b/i.test(String(err?.message || ''))) {
          // Treat explicit timeout errors as transient unavailability unless caller cancelled.
          if (signal?.aborted || !isStillCurrent()) {
            return { ok: false, data: null, attempts, superseded: true, diagnostic: null };
          }
        } else {
          return { ok: false, data: null, attempts, superseded: true, diagnostic: null };
        }
      }
      const diag = classifySourceReadError(err, context);
      lastDiag = diag;
      if (!diag.auto_retry_eligible || attempts >= maxAttempts) {
        return { ok: false, data: null, attempts, superseded: false, diagnostic: diag };
      }
      const delayMs = Math.min(maxDelayMs, Math.max(baseDelayMs * attempts, diag.retry_after_ms || 0));
      try {
        await cancellableDelay(delayMs, signal);
      } catch (_) {
        return { ok: false, data: null, attempts, superseded: true, diagnostic: null };
      }
    }
  }
  return { ok: false, data: null, attempts, superseded: false, diagnostic: lastDiag };
}

export class WorkspaceStore {
  constructor(options = {}) {
    this.adapter = options.adapter && typeof options.adapter === 'object' ? options.adapter : {};
    this.estate = [];
    this.discovery = null;
    this.repoKey = String(options.initialRepo || '');
    this._sourceScopeSeq = 0;
    this._accountScope = String(options.accountScope || '');
    this.scaleMode = options.initialView === 'galaxy' ? 'galaxy' : 'repo';
    this.constellation = {
      organizations: [],
      repos: [],
      updatedAt: null,
      livePulses: new Map(),
      _fingerprintByRepo: new Map(),
    };
    this.constellationFilter = {
      orgIds: new Set(),
      repoKeys: new Set(),
      query: '',
      onlyLive: false,
      onlyOpenTasks: false,
    };
    this.model = null;
    this.loading = false;
    this.loadingRepoKey = null;
    this.error = null;
    this.theme = options.theme === 'light' ? 'light' : 'dark';
    this.themePreference = options.themePreference === 'system'
      ? 'system'
      : (options.themePreference === 'light' || options.themePreference === 'dark' ? options.themePreference : this.theme);
    this.slices = [];
    this._custodyVisits = new Map();
    this._custodyVisitSeq = 0;
    this.panes = [
      {
        paneId: 'pane_1',
        sliceId: 'slice_repo',
        representation: 'mesh',
        epochId: null,
        fieldId: 'four_reality',
      },
    ];
    this.activePaneId = 'pane_1';
    this.hoveredSubject = null;
    this.selectedRecord = null;
    this.selectedSubject = null;
    this.epochCache = new Map();
    this._epochRequests = new WeakMap();
    this.sourceCache = new Map();
    this._sourceVisits = new Map();
    this._sourceRevisionFocus = new Map();
    this._experimentVisits = new Map();
    this._sourceReplay = null;
    this.diffCache = new Map();
    this.trackedContextCache = new Map();
    this.symbolCache = new Map();
    this.savedInvestigations = [];
    this.amnionHistory = [];
    this._sessionInvestigations = [];
    this.registry = new SemanticRegistry();
    this._layoutCache = new Map();
    this._tarjanCache = new Map();
    this._cacheLimits = Object.freeze({
      epochCache: 24,
      sourceCache: 64,
      symbolCache: 64,
      diffCache: 8,
      trackedContextCache: 16,
      layoutCache: 32,
      tarjanCache: 32,
    });
    this._cacheEvictions = {
      epochCache: 0,
      sourceCache: 0,
      symbolCache: 0,
      diffCache: 0,
      trackedContextCache: 0,
      layoutCache: 0,
      tarjanCache: 0,
    };
    this.viewUpdates = new Map();
    this.viewFilters = Object.fromEntries(
      Object.entries(DEFAULT_VIEW_FILTERS).map(([k, defaults]) => [k, { ...defaults }]),
    );
    this.sdlcOverlays = { ...DEFAULT_SDLC_OVERLAYS };
    this.illuminationDismissed = false;
    this.activeRolePerspective = 'engineer';
    this.savedPerspectives = [];
    this.prWorkbench = null;
    this.fleetConstellation = null;
    this.activeFleetOverlay = 'validation_readiness';
    this.activeFleetGroup = '';
    this.securityLens = null;
    this.inquisitionCockpit = null;
    this.steeringOverview = null;
    this.identityCockpit = null;
    this.warRoomSessions = null;
    this.warRoomActiveSession = null;
    this.scorecardsOverview = null;
    this.scorecardsBriefing = null;
    this.marketplaceCatalog = null;
    this.marketplaceWizard = null;
    this.sandboxOverview = null;
    this.sandboxReport = null;
    this.diligenceRoom = null;
    this.diligenceAirGap = null;
    this.diligencePartnerView = null;
    this.formalStrata = null;
    this.formalPQGraph = null;
    this.formalOutcomes = null;
    this.controlPlaneManifest = null;
    this.controlPlaneDomain = null;
    this.controlPlaneAgentConfig = null;
    this.controlPlaneLastReceipt = null;
    this.controlPlaneRole = 'org_admin';
    this.controlPlaneAAL = 'aal1';
    this._listeners = new Set();
  }

  getActiveRolePerspective() {
    return ROLE_PERSPECTIVE_BY_ID[this.activeRolePerspective] || ROLE_PERSPECTIVES[0];
  }

  applyRolePerspective(roleId) {
    const id = String(roleId || '').trim().toLowerCase();
    const spec = ROLE_PERSPECTIVE_BY_ID[id];
    if (!spec) return null;
    this.activeRolePerspective = spec.id;


    const nextOverlays = { ...DEFAULT_SDLC_OVERLAYS, ...(spec.default_sdlc_overlays || {}) };
    this.sdlcOverlays = nextOverlays;

    if (spec.default_fleet_overlay) {
      this.activeFleetOverlay = spec.default_fleet_overlay;
    }

    if (spec.default_scale === 'galaxy') {
      if (this.canEnterGalaxyView() || this.fleetConstellation?.repos?.length > 0) {
        this.scaleMode = 'galaxy';
        this.hoveredSubject = null;
      }
    } else {
      if (this.scaleMode === 'galaxy' && this.model) {
        this.scaleMode = 'repo';
      }
      const ap = this.getActivePane();
      if (ap && spec.default_representation && REPRESENTATION_BY_ID[spec.default_representation]) {
        ap.representation = spec.default_representation;
      }
    }

    this._emit('role_perspective_changed', {
      roleId: spec.id,
      role: spec,
      overlays: this.getSDLCOverlays(),
      scaleMode: this.scaleMode,
    });
    return spec;
  }

  getCurrentPerspectiveState() {
    const pane = this.getActivePane();
    const overlays = this.getSDLCOverlays();
    const activeOv = Object.entries(overlays)
      .filter(([, on]) => Boolean(on))
      .map(([k]) => k)
      .sort();
    if (this.scaleMode === 'galaxy' && this.activeFleetOverlay) {
      activeOv.push(this.activeFleetOverlay);
    }
    const anchor = this.model?.discovery?.anchor || this.model?.sdlc?.observation?.anchor || {};
    const rev = this.model?.headSha && this.model.headSha !== 'unknown' ? this.model.headSha : '';
    return {
      v: '1',
      role: this.activeRolePerspective || 'engineer',
      scale: this.scaleMode || 'repo',
      repr: pane?.representation || 'mesh',
      slice: pane?.sliceId || 'slice_repo',
      overlays: activeOv,
      focus: this.selectedSubject?.id || '',
      repo: this.repoKey || '',
      rev,
      branch: String(anchor.branch || this.model?.raw?.mesh?.default_branch || '').trim(),
      tag: String(anchor.tag || '').trim(),
      group: this.activeFleetGroup || '',
    };
  }

  buildCurrentPermalink(overrides = {}) {
    return serializePerspectivePermalink({ ...this.getCurrentPerspectiveState(), ...(overrides || {}) });
  }

  applyPerspectivePermalink(rawHashOrQuery) {
    const parsed = deserializePerspectivePermalink(rawHashOrQuery);
    if (!parsed.ok) return parsed;
    const st = parsed.state;
    if (st.role && ROLE_PERSPECTIVE_BY_ID[st.role]) {
      this.activeRolePerspective = st.role;
    }
    if (st.group) {
      this.activeFleetGroup = st.group;
    }
    if (Array.isArray(st.overlays)) {
      const nextOv = { ...DEFAULT_SDLC_OVERLAYS };
      for (const ov of st.overlays) {
        if (Object.prototype.hasOwnProperty.call(DEFAULT_SDLC_OVERLAYS, ov)) {
          nextOv[ov] = true;
        } else if (FLEET_OVERLAY_ID_SET.has(ov)) {
          this.activeFleetOverlay = ov;
        }
      }
      this.sdlcOverlays = nextOv;
    }
    if (st.scale === 'galaxy' && (this.canEnterGalaxyView() || this.fleetConstellation?.repos?.length > 0)) {
      this.scaleMode = 'galaxy';
    } else if (st.scale === 'repo') {
      this.scaleMode = 'repo';
    }
    const ap = this.getActivePane();
    if (ap && st.repr && REPRESENTATION_BY_ID[st.repr]) {
      ap.representation = st.repr;
    }
    if (ap && st.slice && this.slices.some((s) => s.id === st.slice)) {
      ap.sliceId = st.slice;
    }
    if (st.focus && this.model?.compById?.has(st.focus)) {
      this.selectSubject('component_node', st.focus, ap?.paneId || this.activePaneId);
    }
    this._emit('perspective_permalink_applied', { state: st, canonical_hash: parsed.canonical_hash });
    return parsed;
  }

  saveCustomPerspective(name) {
    const cleanName = String(name || '').trim().slice(0, 80) || `${this.getActiveRolePerspective().label} Perspective`;
    const state = this.getCurrentPerspectiveState();
    const permalink = serializePerspectivePermalink(state);
    const entry = {
      id: `persp_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 6)}`,
      name: cleanName,
      saved_at: new Date().toISOString(),
      scope: 'session_memory',
      permalink: permalink.canonical_hash,
      state: permalink.state,
    };
    this.savedPerspectives = [entry, ...this.savedPerspectives].slice(0, 24);
    this._emit('perspectives_changed', { savedPerspectives: this.savedPerspectives });
    return entry;
  }

  async loadPRWorkbench({ base = '', candidate = '', disposition = '' } = {}) {
    const fn = this._adapterMethod('fetchPRWorkbench');
    if (!fn) {
      this.prWorkbench = null;
      return null;
    }
    try {
      const data = await fn({
        repoId: this.repoKey,
        base,
        candidate,
        disposition,
      });
      if (data && typeof data === 'object') {
        this.prWorkbench = data;
        this._emit('pr_workbench_loaded', { workbench: data });
        return data;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadSecurityLens({ purl = '', cve = '' } = {}) {
    const fn = this._adapterMethod('fetchSecurityLens');
    if (!fn) {
      this.securityLens = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey, purl, cve });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.securityLens = clean;
        this._emit('security_lens_loaded', { securityLens: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadInquisitionCockpit({ alert = '' } = {}) {
    const fn = this._adapterMethod('fetchInquisitionCockpit');
    if (!fn) {
      this.inquisitionCockpit = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey, alert });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.inquisitionCockpit = clean;
        this._emit('inquisition_cockpit_loaded', { inquisitionCockpit: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadSteeringOverview({ env = '', framework = '' } = {}) {
    const fn = this._adapterMethod('fetchSteeringOverview');
    if (!fn) {
      this.steeringOverview = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey, env, framework });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.steeringOverview = clean;
        this._emit('steering_overview_loaded', { steeringOverview: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadIdentityCockpit({ env = '', principal = '', ou = '' } = {}) {
    const fn = this._adapterMethod('fetchIdentityCockpit');
    if (!fn) {
      this.identityCockpit = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey, env, principal, ou });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.identityCockpit = clean;
        this._emit('identity_cockpit_loaded', { identityCockpit: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }


  async loadWarRoomSessions() {
    const fn = this._adapterMethod('fetchWarRoomSessions');
    if (!fn) {
      this.warRoomSessions = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.warRoomSessions = clean;
        this._emit('warroom_sessions_loaded', { warRoomSessions: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadWarRoomSession({ sessionId = '', sinceSeq = 0 } = {}) {
    const fn = this._adapterMethod('fetchWarRoomSession');
    if (!fn) {
      this.warRoomActiveSession = null;
      return null;
    }
    try {
      const sid = sessionId || this.warRoomActiveSession?.session_id || this.warRoomSessions?.sessions?.[0]?.session_id || '';
      const raw = await fn({ sessionId: sid, repoId: this.repoKey, sinceSeq });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.warRoomActiveSession = clean;
        this._emit('warroom_session_loaded', { warRoomSession: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async appendWarRoomEvent(payload = {}) {
    if (this.isRemoteReadOnly?.()) {
      return { ok: false, error: 'remote_read_only', message: 'War-Room mutations are disabled in remote read-only view.' };
    }
    for (const v of Object.values(payload || {})) {
      if (typeof v === 'string' && detectClientPlaintextSecret(v)) {
        return { ok: false, error: 'secret_input_rejected', message: 'Plaintext secret pattern detected and blocked before leaving browser.' };
      }
    }
    const fn = this._adapterMethod('postWarRoomEvent');
    if (!fn) {
      return { ok: false, error: 'capability_unavailable', message: 'War-Room event authoring is unavailable on this host adapter.' };
    }
    const res = await fn({
      sessionId: payload.sessionId || this.warRoomActiveSession?.session_id || '',
      ...payload,
    });
    if (res && res.ok && res.session) {
      this.warRoomActiveSession = stripForbiddenSecretFields(res.session);
      this._emit('warroom_session_loaded', { warRoomSession: this.warRoomActiveSession });
    }
    return res;
  }

  async loadScorecardsOverview({ group = '', env = '' } = {}) {
    const fn = this._adapterMethod('fetchScorecardsOverview');
    if (!fn) {
      this.scorecardsOverview = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey, group, env });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.scorecardsOverview = clean;
        this._emit('scorecards_loaded', { scorecardsOverview: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadScorecardsBriefing({ group = '', audience = 'boardroom', title = '' } = {}) {
    const fn = this._adapterMethod('fetchScorecardsBriefing');
    if (!fn) {
      this.scorecardsBriefing = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey, group, audience, title });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.scorecardsBriefing = clean;
        this._emit('scorecards_briefing_loaded', { scorecardsBriefing: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadMarketplaceCatalog({ category = '', posture = '', badge = '', q = '' } = {}) {
    const fn = this._adapterMethod('fetchMarketplaceCatalog');
    if (!fn) {
      this.marketplaceCatalog = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey, category, posture, badge, q });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.marketplaceCatalog = clean;
        this._emit('marketplace_catalog_loaded', { marketplaceCatalog: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadMarketplaceWizard({ extensionId = '', org = '', env = '', trackerProject = '', mirrorStatus = false } = {}) {
    for (const v of [org, env, trackerProject]) {
      if (detectClientPlaintextSecret(v)) {
        return {
          ok: false,
          error: 'plaintext_secret_rejected',
          message: 'Plaintext static secret rejected fail-closed in browser wizard; use decapod.secret.ref.v1 or OIDC instead.',
        };
      }
    }
    const fn = this._adapterMethod('fetchMarketplaceWizard');
    if (!fn) {
      this.marketplaceWizard = null;
      return null;
    }
    try {
      const raw = await fn({ extensionId, org, repoId: this.repoKey, env, trackerProject, mirrorStatus });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.marketplaceWizard = clean;
        this._emit('marketplace_wizard_loaded', { marketplaceWizard: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }


  async loadSandboxOverview() {
    const fn = this._adapterMethod('fetchSandboxOverview');
    if (!fn) {
      this.sandboxOverview = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.sandboxOverview = clean;
        if (!this.sandboxReport && clean.default_preview_report) {
          this.sandboxReport = stripForbiddenSecretFields(clean.default_preview_report);
        }
        this._emit('sandbox_overview_loaded', { sandboxOverview: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async runSandboxSimulation({ scenarioId = '', title = '', mutations = [], includeScorecard = true } = {}) {
    if (detectClientPlaintextSecret(title) || detectClientPlaintextSecret(scenarioId)) {
      return { ok: false, error: 'secret_input_rejected', message: 'Plaintext secret pattern blocked fail-closed before simulation.' };
    }
    for (const m of Array.isArray(mutations) ? mutations : []) {
      for (const v of Object.values(m || {})) {
        if (typeof v === 'string' && detectClientPlaintextSecret(v)) {
          return { ok: false, error: 'secret_input_rejected', message: 'Plaintext secret pattern blocked fail-closed in candidate mutation.' };
        }
      }
    }
    const fn = this._adapterMethod('runSandboxSimulation');
    if (!fn) {
      return { ok: false, error: 'capability_unavailable', message: 'Counterfactual simulation adapter is unavailable on this host.' };
    }
    try {
      const res = await fn({ repoId: this.repoKey, scenarioId, title, mutations, includeScorecard });
      if (res && res.ok && res.report) {
        const clean = stripForbiddenSecretFields(res.report);
        this.sandboxReport = clean;
        this._emit('sandbox_report_loaded', { sandboxReport: clean });
        return { ...res, report: clean };
      }
      return res;
    } catch {
      return { ok: false, error: 'simulation_error', message: 'Counterfactual simulation failed.' };
    }
  }

  async loadDiligenceRoom() {
    const fn = this._adapterMethod('fetchDiligenceRoom');
    if (!fn) {
      this.diligenceRoom = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.diligenceRoom = clean;
        this._emit('diligence_room_loaded', { diligenceRoom: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadDiligenceAirGap({ verifyDigest = '' } = {}) {
    const fn = this._adapterMethod('fetchDiligenceAirGap');
    if (!fn) {
      this.diligenceAirGap = null;
      return null;
    }
    try {
      const raw = await fn({ verifyDigest });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.diligenceAirGap = clean;
        this._emit('diligence_airgap_loaded', { diligenceAirGap: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadDiligencePartnerView({ partnerId = '', slices = [], viewerOrg = '' } = {}) {
    for (const s of Array.isArray(slices) ? slices : []) {
      if (!PARTNER_ALLOWED_SLICES.includes(String(s || ''))) {
        return { ok: false, error: 'forbidden_partner_slice', message: `Slice "${s}" is outside the fail-closed partner allowlist.` };
      }
    }
    const fn = this._adapterMethod('fetchDiligencePartnerView');
    if (!fn) {
      this.diligencePartnerView = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey, partnerId, slices, viewerOrg });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.diligencePartnerView = clean;
        this._emit('diligence_partner_loaded', { diligencePartnerView: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadFormalStrata({ prover = '', verdict = '' } = {}) {
    const fn = this._adapterMethod('fetchFormalStrata');
    if (!fn) {
      this.formalStrata = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey, prover, verdict });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.formalStrata = clean;
        this._emit('formal_strata_loaded', { formalStrata: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadFormalPQGraph({ fips = '', weakOnly = false } = {}) {
    const fn = this._adapterMethod('fetchFormalPQGraph');
    if (!fn) {
      this.formalPQGraph = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey, fips, weakOnly });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.formalPQGraph = clean;
        this._emit('formal_pq_graph_loaded', { formalPQGraph: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadFormalOutcomes({ horizon = '', initiative = '' } = {}) {
    const fn = this._adapterMethod('fetchFormalOutcomes');
    if (!fn) {
      this.formalOutcomes = null;
      return null;
    }
    try {
      const raw = await fn({ repoId: this.repoKey, horizon, initiative });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.formalOutcomes = clean;
        this._emit('formal_outcomes_loaded', { formalOutcomes: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }


  async loadControlPlaneManifest({ role = '', aal = '' } = {}) {
    const fn = this._adapterMethod('fetchControlPlaneManifest');
    if (!fn) {
      this.controlPlaneManifest = null;
      return null;
    }
    const nextRole = CONTROL_PLANE_ROLES.includes(String(role || '').trim())
      ? String(role).trim()
      : this.controlPlaneRole;
    const nextAAL = CONTROL_PLANE_AAL_LEVELS.includes(String(aal || '').trim())
      ? String(aal).trim()
      : this.controlPlaneAAL;
    try {
      const raw = await fn({ repoId: this.repoKey, role: nextRole, aal: nextAAL });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.controlPlaneManifest = clean;
        if (clean.principal?.role && CONTROL_PLANE_ROLES.includes(clean.principal.role)) {
          this.controlPlaneRole = clean.principal.role;
        } else {
          this.controlPlaneRole = nextRole;
        }
        if (clean.principal?.aal && CONTROL_PLANE_AAL_LEVELS.includes(clean.principal.aal)) {
          this.controlPlaneAAL = clean.principal.aal;
        } else {
          this.controlPlaneAAL = nextAAL;
        }
        this._emit('control_plane_manifest_loaded', { controlPlaneManifest: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadControlPlaneDomain(domainId, { role = '', aal = '' } = {}) {
    const dom = String(domainId || '').trim();
    if (!CONTROL_PLANE_DOMAINS.includes(dom)) {
      return null;
    }
    const fn = this._adapterMethod('fetchControlPlaneDomain');
    if (!fn) {
      this.controlPlaneDomain = null;
      return null;
    }
    const effRole = CONTROL_PLANE_ROLES.includes(String(role || '').trim()) ? String(role).trim() : this.controlPlaneRole;
    const effAAL = CONTROL_PLANE_AAL_LEVELS.includes(String(aal || '').trim()) ? String(aal).trim() : this.controlPlaneAAL;
    try {
      const raw = await fn({ repoId: this.repoKey, domainId: dom, role: effRole, aal: effAAL });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.controlPlaneDomain = clean;
        this._emit('control_plane_domain_loaded', { controlPlaneDomain: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async loadControlPlaneAgentConfig({ role = '', aal = '' } = {}) {
    const fn = this._adapterMethod('fetchControlPlaneAgentConfig');
    if (!fn) {
      this.controlPlaneAgentConfig = null;
      return null;
    }
    const effRole = CONTROL_PLANE_ROLES.includes(String(role || '').trim()) ? String(role).trim() : this.controlPlaneRole;
    const effAAL = CONTROL_PLANE_AAL_LEVELS.includes(String(aal || '').trim()) ? String(aal).trim() : this.controlPlaneAAL;
    try {
      const raw = await fn({ repoId: this.repoKey, role: effRole, aal: effAAL });
      if (raw && typeof raw === 'object') {
        const clean = stripForbiddenSecretFields(raw);
        this.controlPlaneAgentConfig = clean;
        this._emit('control_plane_agent_config_loaded', { controlPlaneAgentConfig: clean });
        return clean;
      }
      return null;
    } catch {
      return null;
    }
  }

  async submitControlPlaneAction({ domainId = '', action = '', reason = '', parameters = {}, role = '', aal = '' } = {}) {
    const dom = String(domainId || '').trim();
    const act = String(action || '').trim();
    const effRole = this.controlPlaneManifest?.remote_view_read_only
      ? 'overseer'
      : (CONTROL_PLANE_ROLES.includes(String(role || '').trim()) ? String(role).trim() : this.controlPlaneRole);
    const effAAL = CONTROL_PLANE_AAL_LEVELS.includes(String(aal || '').trim()) ? String(aal).trim() : this.controlPlaneAAL;

    if (effRole === 'overseer' || this.controlPlaneManifest?.remote_view_read_only) {
      return {
        ok: false,
        status: 403,
        error: 'CONTROL_PLANE_READ_ONLY',
        message: 'Control-plane mutations are strictly forbidden in Observer (overseer) or remote read-only mode.',
      };
    }


    const scanValues = (obj, depth = 0) => {
      if (depth > 10 || obj === null || obj === undefined) return false;
      if (typeof obj === 'string') return detectClientPlaintextSecret(obj);
      if (Array.isArray(obj)) return obj.some((it) => scanValues(it, depth + 1));
      if (typeof obj === 'object') {
        for (const [k, v] of Object.entries(obj)) {
          if (FORBIDDEN_BROWSER_SECRET_KEYS.has(String(k).toLowerCase().trim())) return true;
          if (detectClientPlaintextSecret(k) || scanValues(v, depth + 1)) return true;
        }
      }
      return false;
    };
    if (scanValues({ action: act, reason, parameters })) {
      return {
        ok: false,
        status: 400,
        error: 'PLAINTEXT_SECRET_FORBIDDEN',
        message: 'Plaintext secrets, tokens, PEM keys, or credential DSNs are blocked fail-closed before transmission.',
      };
    }

    const fn = this._adapterMethod('postControlPlaneDomainAction');
    if (!fn) {
      return {
        ok: false,
        status: 501,
        error: 'CONTROL_PLANE_UNAVAILABLE',
        message: 'Control-plane mutation adapter is unavailable on this host.',
      };
    }
    try {
      const res = await fn({
        repoId: this.repoKey,
        domainId: dom,
        action: act,
        reason,
        parameters,
        role: effRole,
        aal: effAAL,
      });
      if (res && res.ok) {
        const clean = stripForbiddenSecretFields(res);
        if (clean.receipt) this.controlPlaneLastReceipt = clean.receipt;
        if (clean.updated_domain) {
          this.controlPlaneDomain = {
            ...(this.controlPlaneDomain || {}),
            domain: clean.updated_domain,
          };
          if (this.controlPlaneManifest && Array.isArray(this.controlPlaneManifest.domains)) {
            this.controlPlaneManifest = {
              ...this.controlPlaneManifest,
              domains: this.controlPlaneManifest.domains.map((d) => (d.domain_id === dom ? clean.updated_domain : d)),
              recent_receipts: clean.receipt
                ? [clean.receipt, ...(this.controlPlaneManifest.recent_receipts || []).slice(0, 24)]
                : (this.controlPlaneManifest.recent_receipts || []),
            };
          }
        }
        this._emit('control_plane_mutation_applied', { result: clean });
        return clean;
      }
      return stripForbiddenSecretFields(res || { ok: false, error: 'CONTROL_PLANE_ERROR', message: 'Action failed.' });
    } catch {
      return { ok: false, error: 'CONTROL_PLANE_ERROR', message: 'Control-plane action failed.' };
    }
  }

  highlightPRBlastRadiusOnMesh() {
    if (!this.model || !this.prWorkbench?.blast_radius) return null;
    const br = this.prWorkbench.blast_radius;
    const ids = new Set();
    for (const c of [...(br.touched_components || []), ...(br.transitive_callers || []), ...(br.transitive_callees || [])]) {
      const clean = stripCanonicalPrefix(c);
      if (this.model.compById.has(clean)) ids.add(clean);
    }
    if (ids.size === 0) return null;
    const compIds = [...ids].sort(cmpAscii);
    const candShort = String(this.prWorkbench.candidate_anchor?.commit_sha || 'head').slice(0, 8);
    const slice = finalizeSlice(this.model, {
      id: `slice_pr_blast_${candShort}`,
      name: `PR Blast Radius (${compIds.length}m)`,
      kind: 'pr_blast_radius',
      expression: `pr_blast_radius(${candShort})`,
      componentIds: compIds,
      cutEdges: [],
      isHypothetical: false,
      recipe: {
        op: 'pr_blast_radius',
        candidate_sha: this.prWorkbench.candidate_anchor?.commit_sha || '',
        base_sha: this.prWorkbench.base_anchor?.commit_sha || '',
      },
    });
    this.addSlice(slice, { openInActivePane: true, representation: this.getActivePane()?.representation || 'mesh' });
    return slice;
  }

  async loadFleetConstellation({ group = '', repos = [] } = {}) {
    const fn = this._adapterMethod('fetchFleetConstellation');
    if (!fn) return null;
    try {
      const data = await fn({ group: group || this.activeFleetGroup, repos });
      if (data && typeof data === 'object') {
        this.fleetConstellation = data;
        if (Array.isArray(data.repos) && data.repos.length > 0 && this.constellation.repos.length < data.repos.length) {
          this.updateConstellation({
            repositories: data.repos.map((r) => ({
              id: r.repo_id,
              repo_key: r.repo_id,
              name: r.name || r.repo_id,
              organization_id: r.org_id || 'workspace',
              organization_slug: r.org_id || 'workspace',
              organization_name: r.org_id || 'Workspace',
              head_short: String(r.anchor?.commit_sha || '').slice(0, 8),
              branch: r.anchor?.branch || 'main',
              posture: r.validation_tier || 'unobserved',
              freshness: r.freshness || 'unobserved',
              active_agent_count: Number(r.active_agent_count || 0),
              tasks_open: Number(r.open_tasks_count || 0),
            })),
          }, { silent: true });
        }
        this._emit('fleet_constellation_loaded', { fleet: data });
        return data;
      }
      return null;
    } catch {
      return null;
    }
  }

  setActiveFleetOverlay(overlayId) {
    const id = String(overlayId || '').trim().toLowerCase();
    if (!FLEET_OVERLAY_ID_SET.has(id)) return this.activeFleetOverlay;
    if (this.activeFleetOverlay !== id) {
      this.activeFleetOverlay = id;
      this._emit('fleet_overlay_changed', { overlayId: id });
    }
    return this.activeFleetOverlay;
  }

  setActiveFleetGroup(groupId) {
    const id = String(groupId || '').trim();
    if (this.activeFleetGroup !== id) {
      this.activeFleetGroup = id;
      this._emit('fleet_group_changed', { groupId: id });
    }
    return this.activeFleetGroup;
  }

  canSubmitIntentIntake() {
    return !this.isRemoteReadOnly() && this.canAuthorDecapodTodos();
  }

  async submitIntentIntake({ title = '', description = '', sourceProvider = 'amnion', externalRef = '', priority = 'medium' } = {}) {
    if (this.isRemoteReadOnly()) {
      return {
        ok: false,
        error: 'remote_read_only',
        message: 'Intent intake submission is disabled in remote read-only view mode.',
      };
    }
    const cleanTitle = String(title || '').trim();
    if (!cleanTitle) {
      return { ok: false, error: 'missing_title', message: 'Provide a concise engineering intent title.' };
    }
    if (!this.canAuthorDecapodTodos()) {
      return {
        ok: false,
        error: 'capability_unavailable',
        message: 'Local Decapod task submission requires local loopback mode with session token authentication.',
      };
    }
    const providerTag = INTENT_INTAKE_PROVIDER_IDS.has(String(sourceProvider || '').toLowerCase())
      ? String(sourceProvider).toLowerCase()
      : 'manual';
    const refNote = String(externalRef || '').trim();
    const descParts = [String(description || '').trim()];
    descParts.push(`intake_schema=decapod.intent.intake.v1 source=${providerTag}${refNote ? ` external_ref=${refNote}` : ''}`);
    const payload = {
      title: cleanTitle.slice(0, 240),
      description: descParts.filter(Boolean).join('\n'),
      priority: ['critical', 'high', 'medium', 'low'].includes(String(priority || '').toLowerCase()) ? String(priority).toLowerCase() : 'medium',
      tags: `intent-intake,${providerTag}`,
    };
    const res = await this.createDecapodTodo(payload);
    if (!res || res.error || res.ok === false) {
      return { ok: false, error: res?.error || 'intent_submission_failed', message: res?.message || res?.error || 'Unable to submit intent.' };
    }
    this._emit('intent_submitted', { receipt: res, sourceProvider: providerTag, externalRef: refNote });
    return { ok: true, receipt: res, source_provider: providerTag, external_ref: refNote };
  }

  getSDLCOverlays() {
    return { ...DEFAULT_SDLC_OVERLAYS, ...(this.sdlcOverlays || {}) };
  }

  toggleSDLCOverlay(key) {
    const k = String(key || '').trim().toLowerCase();
    if (!Object.prototype.hasOwnProperty.call(DEFAULT_SDLC_OVERLAYS, k)) return this.getSDLCOverlays();
    this.sdlcOverlays = { ...this.getSDLCOverlays(), [k]: !Boolean(this.sdlcOverlays?.[k]) };
    this._emit('sdlc_overlays_changed', { overlays: this.getSDLCOverlays(), toggled: k });
    return this.getSDLCOverlays();
  }

  setSDLCOverlays(patch = {}) {
    if (!patch || typeof patch !== 'object') return this.getSDLCOverlays();
    const cur = this.getSDLCOverlays();
    let changed = false;
    for (const [k, v] of Object.entries(patch)) {
      if (!Object.prototype.hasOwnProperty.call(DEFAULT_SDLC_OVERLAYS, k)) continue;
      const b = Boolean(v);
      if (cur[k] !== b) {
        cur[k] = b;
        changed = true;
      }
    }
    if (changed) {
      this.sdlcOverlays = cur;
      this._emit('sdlc_overlays_changed', { overlays: this.getSDLCOverlays() });
    }
    return this.getSDLCOverlays();
  }

  getActiveSDLCOverlayCount() {
    const cur = this.getSDLCOverlays();
    let count = 0;
    for (const v of Object.values(cur)) if (v) count += 1;
    return count;
  }

  isRemoteReadOnly() {
    const caps = typeof this.adapter?.getCapabilities === 'function' ? this.adapter.getCapabilities() : null;
    const disc = typeof this.adapter?.getCapabilityDisclosure === 'function' ? this.adapter.getCapabilityDisclosure() : null;
    if (this.model?.remoteReadOnly) return true;
    if (caps?.remoteReadOnly || caps?.read_only_remote || caps?.remote_view || caps?.read_only === true) return true;
    if (disc?.read_only_remote || disc?.remote_view) return true;
    const surf = String(this.adapter?.surface || caps?.surface || '').toLowerCase();
    return surf === 'hosted_cloud' || surf === 'cloud_hosted' || surf === 'signed_out_preview' || surf === 'remote_view';
  }

  canMutateSDLC() {
    return !this.isRemoteReadOnly() && Boolean(this._adapterMethod('refreshSDLCExtension'));
  }

  dismissIllumination(dismissed = true) {
    const next = Boolean(dismissed);
    if (this.illuminationDismissed !== next) {
      this.illuminationDismissed = next;
      this._emit('illumination_changed', { dismissed: next });
    }
  }

  async fetchGovernanceTrajectory(subjectId, basis = null) {
    const fn = this._adapterMethod('fetchGovernanceTrajectory');
    if (!basis) {
      if (!fn || !subjectId) return null;
      try { return await fn({ repoId:this.repoKey, subject:subjectId, canonicalId:subjectId }); }
      catch { return null; }
    }
    const repoId = this.repoKey;
    const generation = this._loadSequence;
    const adapter = this.adapter;
    const {source_rev:rev, tree_sha:treeSha, parent_sha:parentSha, governance_watermark:watermark,
      organization_id:organizationId, signal} = basis;
    if (!fn) return {status:'unsupported'};
    if (signal?.aborted || this.loading) return {status:'stale'};
    if (!FULL_SHA.test(rev) || !FULL_SHA.test(treeSha) || !/^task::.+/.test(subjectId) ||
        !organizationId || !watermark || !(parentSha === '' || FULL_SHA.test(parentSha))) return {status:'incomplete'};
    const scope = {repo_id:repoId, organization_id:organizationId, revision_sha:rev, tree_sha:treeSha,
      parent_sha:parentSha, object_id:rev, watermark};
    const matches = record => Object.entries(scope).every(([k,v]) => record?.[k] === v);
    try {
      const result = await fn({repoId, subject:subjectId, canonicalId:subjectId, rev, treeSha,
        parentSha, objectId:rev, watermark, signal});
      if (signal?.aborted || generation !== this._loadSequence || repoId !== this.repoKey ||
          adapter !== this.adapter || this.loading) return {status:'stale'};
      if (!result) return {status:'unobserved'};
      if (result.denied) return {status:'denied'};
      if (result.withheld || result.redacted) return {status:'withheld'};
      if (result.error === 'observation_mismatch') return {status:'mismatched'};
      if (!result.revision_sha) return {status:result.decision_coverage === 'unavailable' ? 'unavailable' : 'unsupported'};


      if (result.subject_canonical_id !== subjectId || Object.entries(scope).some(([key,value]) =>
          result[key] !== value && !(result[key] == null && ['object_id','parent_sha'].includes(key)))) {
        return {status:'mismatched'};
      }
      const decisions = result.decision_trail;
      if (!Array.isArray(decisions) || result.decision_coverage !== 'observed') {
        return {status:['withheld','denied','ambiguous','partial','unavailable','unresolved','conflicting','missing_instruction'].includes(result.decision_coverage)
          ? result.decision_coverage : 'incomplete'};
      }
      if (!matches(result)) return {status:'incomplete'};
      if (!decisions.length) return {status:'unobserved'};
      if (decisions.length > 1) return {status:'ambiguous'};
      const d = decisions[0];
      if (!matches(d) || 'task::'+d.task_id !== subjectId) return {status:'mismatched'};
      const eligibility = d.eligibility;
      if (d.denied || eligibility?.denied) return {status:'denied'};
      if (d.redacted || d.withheld || eligibility?.redacted || eligibility?.withheld) return {status:'withheld'};
      if (d.instruction_missing === true) return {status:'missing_instruction'};
      const issued = Date.parse(d.issued_at);
      const executed = Date.parse(d.executed_at);
      const active = (end, at) => end == null || Date.parse(end) > at;
      const assigned = eligibility?.role === 'contributor' && eligibility.issuer_id === d.issuer_id &&
        eligibility.organization_id === organizationId && eligibility.repo_id === repoId &&
        Date.parse(eligibility.starts_at) <= issued && active(eligibility.ends_at,issued);
      if (!assigned || d.decision !== 'granted' || !(issued <= executed) || !active(d.expires_at,executed) ||
          !active(d.revoked_at,executed) || !active(d.superseded_at,executed)) return {status:'inapplicable'};
      const ids = [d.decision_id,d.issuer_id,d.instruction_ref,d.operation,d.resource,d.agent_id,d.attempt_id,d.attestation_id];
      const versions = [d.task_revision,d.instruction_version,d.fencing_generation];
      if (!ids.every(v => typeof v === 'string' && v.trim()) || d.assignee_id !== d.agent_id ||
          !versions.every(v => Number.isSafeInteger(v) && v > 0) ||
          !/^sha256:[0-9a-f]{64}$/.test(d.instruction_digest)) return {status:'incomplete'};

      if ('candidate_attestations' in result) {
        const linked = Array.isArray(result.candidate_attestations)
          ? result.candidate_attestations.filter(a => a?.attestation_id === d.attestation_id) : [];
        if (linked.length !== 1 || contradictsExecution(linked[0], scope, d) || linked[0].task_revision !== d.task_revision ||
            linked[0].fencing_generation !== d.fencing_generation || linked[0].producer !== d.agent_id) {
          return {status:'conflicting'};
        }
        if (linked[0].denied) return {status:'denied'};
        if (linked[0].withheld || linked[0].redacted) return {status:'withheld'};
      }
      if (d.instruction_text != null) {
        if (typeof d.instruction_text !== 'string' || !globalThis.crypto?.subtle) return {status:'unavailable'};
        const hash = await crypto.subtle.digest('SHA-256',new TextEncoder().encode(d.instruction_text));
        if (signal?.aborted || generation !== this._loadSequence || repoId !== this.repoKey ||
            adapter !== this.adapter || this.loading) return {status:'stale'};
        const hex = Array.from(new Uint8Array(hash), byte => byte.toString(16).padStart(2,'0')).join('');
        if ('sha256:'+hex !== d.instruction_digest) return {status:'conflicting'};
      }
      const custodySections = Object.freeze({
        task_revision: Object.freeze({
          task_id: d.task_id,
          task_revision: d.task_revision,
          fencing_generation: d.fencing_generation,
        }),
        original_intent: Object.freeze({
          instruction_ref: d.instruction_ref,
          instruction_version: d.instruction_version,
          instruction_digest: d.instruction_digest,
          instruction_text: d.instruction_text ?? null,
          status: d.instruction_text != null ? 'observed' : 'text_withheld',
        }),
        execution: Object.freeze({
          decision_id: d.decision_id,
          issuer_id: d.issuer_id,
          agent_id: d.agent_id,
          assignee_id: d.assignee_id,
          attempt_id: d.attempt_id,
          attestation_id: d.attestation_id,
          executed_at: d.executed_at,
          operation: d.operation,
          resource: d.resource,
        }),
      });
      return {status:'observed', decision:d, custody_sections:custodySections, ...executionInputs(result.milestones, scope, d)};
    } catch (e) {
      return {status:signal?.aborted ? 'stale' : [401,403].includes(e.status) ? 'withheld' : 'retryable'};
    }
  }

  async fetchSDLCComponentDetail(compId) {
    const fn = this._adapterMethod('fetchSDLCComponentDetail');
    if (!fn || !compId) return null;
    try {
      return await fn({ repoId: this.repoKey, compId });
    } catch {
      return null;
    }
  }

  async refreshSDLCExtension(extensionId = '') {
    if (this.isRemoteReadOnly()) {
      return {
        ok: false,
        code: 'remote_read_only',
        error: 'remote_read_only',
        message: 'Read-only remote view disables loopback refresh actions (observe_only).',
        retryable: false,
      };
    }
    const fn = this._adapterMethod('refreshSDLCExtension');
    if (!fn) {
      return {
        ok: false,
        code: 'capability_unavailable',
        error: 'capability_unavailable',
        message: 'Extension refresh is available only in local Desktop mode.',
        retryable: false,
      };
    }

    const markStaleFailure = (failure) => {
      const prevObs = this.model?.sdlc?.observation || null;
      const prevObservedAt = String(prevObs?.observed_at || '');
      const errMsg = String(failure?.error || failure?.message || 'Observation refresh failed.');
      const errCode = String(failure?.code || 'refresh_failed');
      const retryable = failure?.retryable !== false;
      if (this.model?.sdlc?.observation) {
        this.model.sdlc.observation = {
          ...this.model.sdlc.observation,
          stale: true,
          health: 'stale',
          observed_at: prevObservedAt,
          refresh_error: errMsg,
          refresh_error_code: errCode,
          retryable,
          failed_extension_id: String(extensionId || ''),
        };
      }
      if (extensionId && Array.isArray(this.model?.sdlc?.extensions)) {
        this.model.sdlc.extensions = this.model.sdlc.extensions.map((ext) => (
          ext && ext.id === extensionId
            ? { ...ext, health: 'stale', reason: errMsg }
            : ext
        ));
      }
      this._emit('sdlc_refresh_failed', { extensionId, error: errMsg, code: errCode, retryable, observed_at: prevObservedAt });
      return {
        ...failure,
        ok: false,
        stale: true,
        retryable,
        code: errCode,
        error: errMsg,
        observed_at: prevObservedAt,
      };
    };

    let res;
    try {
      res = await fn({ repoId: this.repoKey, extension: extensionId });
    } catch (err) {
      return markStaleFailure({
        code: 'refresh_transport_error',
        error: err?.message || 'Observation refresh failed.',
        message: 'Retaining last known observation as stale. Retry refresh.',
        retryable: true,
      });
    }

    if (!res || res.ok === false) {
      return markStaleFailure(res || { code: 'refresh_failed', error: 'Observation refresh failed.' });
    }

    if (this.model && Object.prototype.hasOwnProperty.call(res, 'observation')) {
      const refreshedObs = res.observation;
      const validObs = Boolean(
        refreshedObs
        && typeof refreshedObs === 'object'
        && !Array.isArray(refreshedObs)
        && refreshedObs.read_only !== false
        && refreshedObs.grants_readiness !== true
        && typeof refreshedObs.observed_at === 'string'
        && refreshedObs.observed_at.trim() !== ''
        && Number.isFinite(Date.parse(refreshedObs.observed_at))
        && Array.isArray(refreshedObs.iac_locations)
        && Array.isArray(refreshedObs.ci_runs)
        && Array.isArray(refreshedObs.runtime_deployments)
        && Array.isArray(refreshedObs.telemetry_signals)
        && Array.isArray(refreshedObs.correlations)
      );
      if (!validObs) {
        return markStaleFailure({
          code: 'invalid_observation_contract',
          error: 'Observation refresh returned an invalid observation payload.',
          message: 'Retaining last known observation as stale. Retry refresh.',
          retryable: true,
        });
      }
      const nextRaw = { ...this.model.raw, sdlc_observation: refreshedObs };
      const nextSdlc = normalizeSDLCObservation(nextRaw, this.model.headSha, this.model.epochs, this.model.compById, this.model.governanceTruth);
      if (Array.isArray(refreshedObs.extensions) && refreshedObs.extensions.length > 0) {
        nextSdlc.extensions = refreshedObs.extensions;
      }
      this.model.sdlc = nextSdlc;
      this.model.raw = nextRaw;
      this._emit('sdlc_refreshed', { extensionId, observed_at: nextSdlc.observation.observed_at });
    }
    return res;
  }

  getActiveViewKey() {
    if (this.scaleMode === 'galaxy') return 'galaxy';
    return this.getActivePane()?.representation || 'mesh';
  }

  getViewFilters(viewKey = null) {
    const key = normalizeViewFilterKey(viewKey || this.getActiveViewKey());
    const defaults = DEFAULT_VIEW_FILTERS[key] || DEFAULT_VIEW_FILTERS.mesh;
    return { ...defaults, ...(this.viewFilters[key] || {}) };
  }

  setViewFilter(viewKey, patch = {}) {
    const key = normalizeViewFilterKey(viewKey || this.getActiveViewKey());
    const defaults = DEFAULT_VIEW_FILTERS[key];
    if (!defaults || !patch || typeof patch !== 'object') return this.getViewFilters(key);
    const current = this.viewFilters[key] || { ...defaults };
    const next = { ...current };
    let changed = false;
    const hasLabelMode = Object.prototype.hasOwnProperty.call(defaults, 'labelMode');
    const explicitLabelMode = hasLabelMode && Object.prototype.hasOwnProperty.call(patch, 'labelMode');
    const explicitShowLabels = hasLabelMode && Object.prototype.hasOwnProperty.call(patch, 'showLabels');

    for (const [field, val] of Object.entries(patch)) {
      if (!Object.prototype.hasOwnProperty.call(defaults, field)) continue;
      if (field === 'labelMode') {
        const modeVal = normalizeLabelMode(val, defaults.labelMode);
        if (next.labelMode !== modeVal) {
          next.labelMode = modeVal;
          changed = true;
        }
        continue;
      }
      const boolVal = Boolean(val);
      if (next[field] !== boolVal) {
        next[field] = boolVal;
        changed = true;
      }
    }

    if (hasLabelMode) {
      if (explicitLabelMode) {
        const syncedShow = next.labelMode !== 'hidden';
        if (next.showLabels !== syncedShow) {
          next.showLabels = syncedShow;
          changed = true;
        }
      } else if (explicitShowLabels) {
        const syncedMode = next.showLabels
          ? (next.labelMode === 'hidden' ? 'full' : next.labelMode)
          : 'hidden';
        if (next.labelMode !== syncedMode) {
          next.labelMode = syncedMode;
          changed = true;
        }
      }
    }

    if (!changed) return { ...next };
    this.viewFilters[key] = next;
    this._emit('view_filters_changed', { viewKey: key, filters: { ...next } });
    return { ...next };
  }

  cycleLabelMode(viewKey = null) {
    const key = normalizeViewFilterKey(viewKey || this.getActiveViewKey());
    const defaults = DEFAULT_VIEW_FILTERS[key];
    if (!defaults || !Object.prototype.hasOwnProperty.call(defaults, 'labelMode')) return null;
    const cur = this.getViewFilters(key);
    const curMode = normalizeLabelMode(cur.labelMode, cur.showLabels === false ? 'hidden' : 'full');
    const idx = LABEL_MODES.indexOf(curMode);
    const nextMode = LABEL_MODES[(idx + 1) % LABEL_MODES.length];
    this.setViewFilter(key, { labelMode: nextMode });
    return nextMode;
  }

  resetViewFilters(viewKey = null) {
    const key = normalizeViewFilterKey(viewKey || this.getActiveViewKey());
    const defaults = DEFAULT_VIEW_FILTERS[key];
    if (!defaults) return this.getViewFilters(key);
    const current = this.viewFilters[key] || {};
    let changed = false;
    for (const [field, defVal] of Object.entries(defaults)) {
      if (current[field] !== defVal) {
        changed = true;
        break;
      }
    }
    this.viewFilters[key] = { ...defaults };
    if (changed) {
      this._emit('view_filters_changed', { viewKey: key, filters: { ...defaults }, reset: true });
    }
    return { ...defaults };
  }

  getActiveFilterCount(viewKey = null) {
    const key = normalizeViewFilterKey(viewKey || this.getActiveViewKey());
    const defaults = DEFAULT_VIEW_FILTERS[key];
    if (!defaults) return 0;
    const current = this.viewFilters[key] || defaults;
    const hasLabelMode = Object.prototype.hasOwnProperty.call(defaults, 'labelMode');
    let count = 0;
    for (const [field, defVal] of Object.entries(defaults)) {
      if (hasLabelMode && field === 'showLabels') continue;
      if (current[field] !== defVal) count++;
    }
    return count;
  }

  getViewFilterSignature(viewKey = null) {
    const key = normalizeViewFilterKey(viewKey || this.getActiveViewKey());
    const defaults = DEFAULT_VIEW_FILTERS[key];
    if (!defaults) return '';
    const current = this.viewFilters[key] || defaults;
    return `${key}:${Object.keys(defaults).map((f) => (typeof defaults[f] === 'string' ? String(current[f] ?? defaults[f]) : (current[f] ? '1' : '0'))).join('')}`;
  }

  recordViewUpdate(viewKey, summary, { kind = 'update', beacon = true, silent = false } = {}) {
    const key = String(viewKey || '').trim().toLowerCase();
    const text = String(summary || '').trim();
    if (!key || !text) return null;
    const now = Date.now();
    const existing = this.viewUpdates.get(key) || {
      unread: false,
      count: 0,
      latestText: '',
      updatedAt: 0,
      items: [],
    };
    const items = [{ text, kind, ts: now }, ...existing.items.filter((it) => it.text !== text)].slice(0, 6);
    const next = {
      unread: beacon ? true : existing.unread,
      count: beacon ? existing.count + 1 : existing.count,
      latestText: text,
      updatedAt: now,
      items,
    };
    this.viewUpdates.set(key, next);
    if (!silent) this._emit('view_update', { viewKey: key, summary: text, kind, beacon });
    return next;
  }

  triggerViewUpdateBeacon(viewKey, summary, opts = {}) {
    const key = viewKey || this.getActiveViewKey();
    return this.recordViewUpdate(key, summary, { ...opts, beacon: true });
  }

  acknowledgeViewUpdates(viewKey) {
    const key = String(viewKey || '').trim().toLowerCase();
    const existing = this.viewUpdates.get(key);
    if (!existing || !existing.unread) return false;
    this.viewUpdates.set(key, { ...existing, unread: false, count: 0 });
    this._emit('view_update', { viewKey: key, acknowledged: true });
    return true;
  }

  getViewUpdateState(viewKey) {
    const key = String(viewKey || '').trim().toLowerCase();
    const entry = this.viewUpdates.get(key);
    if (!entry) return { unread: false, count: 0, latestText: '', updatedAt: 0, items: [] };
    return {
      unread: Boolean(entry.unread),
      count: Number(entry.count || 0),
      latestText: entry.latestText || '',
      updatedAt: Number(entry.updatedAt || 0),
      items: entry.items.map((it) => ({ ...it })),
    };
  }

  subscribe(listener) {
    if (typeof listener !== 'function') return () => {};
    this._listeners.add(listener);
    return () => this._listeners.delete(listener);
  }

  _emit(type, detail = {}) {
    const snap = this.getState();
    const meta = { type, ...detail };
    for (const fn of this._listeners) {
      try {
        fn(snap, meta);
      } catch (err) {
        console.error('[WorkspaceStore subscriber error]', err);
      }
    }
  }

  getActivePane() {
    return this.panes.find((p) => p.paneId === this.activePaneId) || this.panes[0] || null;
  }

  getPane(paneId) {
    return this.panes.find((p) => p.paneId === paneId) || null;
  }

  getSlice(sliceId) {
    return this.slices.find((s) => s.id === sliceId) || this.slices[0] || null;
  }

  getActiveSlice() {
    const pane = this.getActivePane();
    return pane ? this.getSlice(pane.sliceId) : this.slices[0] || null;
  }

  getInspectionBasis(paneId) {
    const pane = this.getPane(paneId);
    if (!pane || this.loading || this.model?.repoKey !== this.repoKey || !this.getSlice(pane.sliceId)) return null;
    const revision = pane.epochId
      ? this.getEpochDetail(pane.epochId)?.architecture_transformation?.revision_sha
      : this.model.headSha;
    if (!/^(?:[a-f0-9]{40}|[a-f0-9]{64})$/i.test(revision ?? '')) return null;
    return { repoKey: this.repoKey, revision, sliceId: pane.sliceId };
  }

  getInspectionFrames(paneId) {
    const pane = this.getPane(paneId);
    const basis = this.getInspectionBasis(paneId);
    const slice = basis ? this.getSlice(basis.sliceId) : null;
    if (!pane || !slice) return [];
    return (pane.inspectionFrames || []).filter((frame) =>
      sameInspectionBasis(frame, basis) && slice.componentIds.includes(frame.componentId));
  }

  setInspectionFrame(paneId, componentId, pose, expectedBasis) {
    const pane = this.getPane(paneId);
    const basis = this.getInspectionBasis(paneId);
    if (!pane || !sameInspectionBasis(basis, expectedBasis) ||
        !this.getSlice(basis.sliceId)?.componentIds.includes(componentId)) return false;
    const prior = pane.inspectionFrames || [];
    const frames = prior.filter((frame) => frame.componentId !== componentId || !sameInspectionBasis(frame, basis));
    if (pose !== null) {
      const frame = normalizeInspectionFrame({ ...basis, componentId, offset: pose?.offset, yaw: pose?.yaw });
      if (!frame || frames.length >= MAX_INSPECTION_FRAMES) return false;
      frames.push(frame);
    } else if (frames.length === prior.length) {
      return false;
    }
    pane.inspectionFrames = frames;
    this._emit('inspection_frames_changed', { paneId, componentId });
    return true;
  }

  getEpochDetail(epochId) {
    if (!epochId || !this.repoKey) return null;
    return this.epochCache.get(`${this.repoKey}:${epochId}`) || null;
  }

  getPaneHistoricalDependencies(paneId) {
    const pane = this.getPane(paneId);
    if (!pane?.epochId) return null;
    if (this.loading || this._epochRequests.has(pane)) return { status: 'loading', edges: [] };
    const slice = this.getSlice(pane.sliceId);
    const detail = this.getEpochDetail(pane.epochId);
    if (!slice?.is_hypothetical) {
      const { identities, componentIds, snapshot, ...graph } = historicalSliceGraph(this.model, detail, slice);
      return graph;
    }
    if (slice.epochId !== pane.epochId || slice.recipe.revision !== detail?.historicalDependencies?.revision) {
      return { status: 'unavailable', edges: [] };
    }
    const { identities, ...graph } = historicalSliceGraph(this.model, detail, slice);
    const retained = new Set(slice.edgeKeys);
    return { ...graph, hypothetical: true, edges: graph.edges.filter((edge) => retained.has(edge.key)) };
  }

  getPaneHistoricalMatrix(paneId) {
    const graph = this.getPaneHistoricalDependencies(paneId);
    if (graph?.status !== 'observed') return graph;
    const pane = this.getPane(paneId);
    const slice = this.getSlice(pane.sliceId);
    const detail = this.getEpochDetail(pane.epochId);
    const key = JSON.stringify(['historical_matrix', this.repoKey, this.model.headSha, slice.id, pane.epochId, graph.revision]);
    if (this._tarjanCache.has(key)) return this._tarjanCache.get(key);

    const components = new Map();
    for (const id of historicalSliceGraph(this.model, detail, slice).componentIds) {
      const state = detail.architecture_transformation?.component_states?.[id];
      components.set(id, { fileCount: detail.historicalDependencies?.snapshot?.compById.get(id)?.fileCount ?? state?.files_at_epoch ?? null });
    }
    const edges = graph.edges.filter(({ from, to }) => components.has(from) && components.has(to));

    const inputs = edges.map((edge) => ({ ...edge, isSccEdge: edge.from === edge.to }));
    const order = computeTarjanOrderFromParts([...components.keys()], inputs, components);
    const cellById = new Map();
    const cycleComponents = new Set();
    for (const cell of order.cells) {
      cell.historicalId = JSON.stringify([cell.from, cell.to]);
      cellById.set(cell.historicalId, cell);
      if (cell.isScc) {
        cycleComponents.add(cell.from);
        cycleComponents.add(cell.to);
      }
    }
    const projection = {
      status: 'observed',
      hypothetical: Boolean(graph.hypothetical),
      revision: graph.revision,
      sourceClock: detail.date_end || null,
      components,
      cellById,
      cycleComponents,
      edgeByKey: new Map(edges.map((edge) => [edge.key, edge])),
      order,
    };
    this._putBoundedCache(this._tarjanCache, 'tarjanCache', key, projection);
    return projection;
  }

  historicalMatrixRecord(paneId, kind, id, projection = this.getPaneHistoricalMatrix(paneId)) {
    if (projection?.status !== 'observed') return null;
    const { revision, sourceClock, components, cellById, edgeByKey, order, hypothetical } = projection;
    const base = {
      primitive_id: `historical_matrix:${paneId}:${revision}:${kind}:${id}`,
      primitive_kind: kind,
      representation: 'matrix',
      pane_id: paneId,
      revision_clock: { source_rev: revision, governance_rev: null, source_clock: sourceClock, governance_clock: null },
      epistemic_class: hypothetical ? 'hypothetical_structural_perturbation_copy' : 'observed_unproven',
      coverage_and_limits: hypothetical
        ? 'Static topology projected from a historical slice after a hypothetical cut. Runtime behavior and proof applicability are unavailable here.'
        : 'Static recorded relationships in the selected committed slice. SDP, runtime behavior and proof applicability are unavailable here.',
    };
    if (kind === 'component_node') {
      const component = components.get(id);
      if (!component) return null;
      const layer = order.layerOfId.get(id);
      return {
        ...base,
        title: id,
        subtitle: `Layer ${layer} · ${component.fileCount} files at this revision`,
        subject_refs: [`component:${id}`, `repo:${this.model.repository}`, `rev:${revision}`],
        derivation: {
          formula_or_method: 'Tarjan ordering of the selected observed historical slice',
          parameters: { dag_layer: layer, dsm_index: order.indexById.get(id) },
          is_computed_representation: true,
        },
        summary_facts: [`Observed files: ${component.fileCount}`],
        metadata: { shortId: id, componentId: id, historicalEvidenceRefs: [] },
      };
    }
    if (kind !== 'matrix_cell') return null;
    const cell = cellById.get(id);
    if (!cell) return null;
    const { evidence, importKey } = matrixCellPresentation(cell, edgeByKey);

    const subjectRefs = [`component:${cell.from}`, `component:${cell.to}`, `rev:${revision}`];
    const edgeRefs = cell.edgeKeys.map((key) => `edge:${key}`);
    return {
      ...base,
      title: `${cell.from} -> ${cell.to}`,
      subtitle: `${cell.edgeKinds.join(', ')} · weight ${cell.weight}`,
      subject_refs: [...subjectRefs, ...edgeRefs.slice(0, 64 - subjectRefs.length)],
      derivation: {
        formula_or_method: 'Tarjan-ordered cell aggregating recorded links with the same directed endpoints',
        parameters: { row: cell.row, col: cell.col, weight: cell.weight, is_scc: cell.isScc },
        is_computed_representation: true,
      },
      summary_facts: [
        `${cell.edgeKeys.length} recorded links · ${cell.isScc ? 'inside a cycle' : 'outside a cycle'} in this slice`,
        ...evidence.slice(0, 2).map((ref) => `Source: ${ref}`),
        ...(evidence.length > 64 || edgeRefs.length > 64 - subjectRefs.length ? ['Saved references are bounded.'] : []),
      ],
      metadata: { matrixCellId: id, edgeKey: importKey || cell.edgeKeys[0], from: cell.from, to: cell.to, historicalEvidenceRefs: evidence.slice(0, 64) },
    };
  }

  historicalDependencyRecord(paneId, edge, graph) {
    const pane = this.getPane(paneId);
    if (!pane?.epochId || !graph?.revision || !edge) return null;
    return {
      primitive_id: `historical_dependency:${paneId}:${graph.revision}:${edge.key}`,
      primitive_kind: edge.isSccEdge ? 'scc_cycle' : 'dependency_edge',
      title: `${edge.from} -> ${edge.to}`,
      subtitle: `${edge.edgeKind} at ${graph.revision.slice(0, 8)}`,
      subject_refs: [`edge:${edge.key}`, `component:${edge.from}`, `component:${edge.to}`, `rev:${graph.revision}`],
      revision_clock: {
        source_rev: graph.revision,
        governance_rev: null,
        source_clock: this.getEpochDetail(pane.epochId)?.date_end || null,
        governance_clock: null,
      },
      derivation: {
        formula_or_method: 'Static dependency observed in the selected committed tree',
        parameters: { weight: edge.weight, basis: edge.basis },
        is_computed_representation: false,
      },
      epistemic_class: 'observed_unproven',
      coverage_and_limits: 'The committed source analysis supplies this relationship. Runtime behavior and proof applicability are unavailable.',
      summary_facts: [`Basis: ${edge.basis}`, ...edge.evidenceRefs.slice(0, 2).map((ref) => `Source: ${ref}`)],
      representation: pane.representation,
      pane_id: paneId,
      metadata: { edgeKey: edge.key, from: edge.from, to: edge.to, historicalEvidenceRefs: [...edge.evidenceRefs] },
    };
  }

  _getBoundedCache(cacheMap, key) {
    if (!cacheMap || !cacheMap.has(key)) return undefined;
    const val = cacheMap.get(key);
    cacheMap.delete(key);
    cacheMap.set(key, val);
    return val;
  }

  _putBoundedCache(cacheMap, name, key, value) {
    if (!cacheMap) return;
    const maxEntries = this._cacheLimits?.[name] || 32;
    if (cacheMap.has(key)) {
      cacheMap.delete(key);
    } else {
      while (cacheMap.size >= maxEntries) {
        const oldestKey = cacheMap.keys().next().value;
        if (oldestKey === undefined) break;
        cacheMap.delete(oldestKey);
        if (this._cacheEvictions && name in this._cacheEvictions) {
          this._cacheEvictions[name] += 1;
        }
      }
    }
    cacheMap.set(key, value);
  }

  getDerivedCacheStats() {
    return {
      epochCache: { entries: this.epochCache.size, max: this._cacheLimits.epochCache, evictions: this._cacheEvictions.epochCache },
      sourceCache: { entries: this.sourceCache.size, max: this._cacheLimits.sourceCache, evictions: this._cacheEvictions.sourceCache },
      symbolCache: { entries: this.symbolCache.size, max: this._cacheLimits.symbolCache, evictions: this._cacheEvictions.symbolCache },
      diffCache: { entries: this.diffCache.size, max: this._cacheLimits.diffCache, evictions: this._cacheEvictions.diffCache },
      trackedContextCache: { entries: this.trackedContextCache.size, max: this._cacheLimits.trackedContextCache, evictions: this._cacheEvictions.trackedContextCache },
      layoutCache: { entries: this._layoutCache.size, max: this._cacheLimits.layoutCache, evictions: this._cacheEvictions.layoutCache },
      tarjanCache: { entries: this._tarjanCache.size, max: this._cacheLimits.tarjanCache, evictions: this._cacheEvictions.tarjanCache },
      totalEntries:
        this.epochCache.size +
        this.sourceCache.size +
        this.symbolCache.size +
        this.diffCache.size +
        this.trackedContextCache.size +
        this._layoutCache.size +
        this._tarjanCache.size,
      totalEvictions: Object.values(this._cacheEvictions).reduce((acc, n) => acc + n, 0),
    };
  }

  reclaimDerivedCaches({ preserveActive = true } = {}) {
    const before = this.getDerivedCacheStats().totalEntries;
    const activeEpochKeys = new Set();
    if (preserveActive && this.repoKey) {
      for (const pane of this.panes || []) {
        if (pane?.epochId) activeEpochKeys.add(`${this.repoKey}:${pane.epochId}`);
      }
    }
    for (const key of [...this.epochCache.keys()]) {
      if (!activeEpochKeys.has(key)) this.epochCache.delete(key);
    }
    this.sourceCache.clear();
    this.symbolCache.clear();
    this.diffCache.clear();
    this.trackedContextCache.clear();
    if (!preserveActive) {
      this._layoutCache.clear();
      this._tarjanCache.clear();
    } else {
      const activePrefix = this.repoKey && this.model?.headShort ? `${this.repoKey}:${this.model.headShort}:` : '';
      for (const key of [...this._layoutCache.keys()]) {
        if (!activePrefix || !String(key).startsWith(activePrefix)) this._layoutCache.delete(key);
      }
      for (const key of [...this._tarjanCache.keys()]) {
        if (!activePrefix || !String(key).startsWith(activePrefix)) this._tarjanCache.delete(key);
      }
    }
    const after = this.getDerivedCacheStats().totalEntries;
    return {
      beforeEntries: before,
      afterEntries: after,
      reclaimedEntries: Math.max(0, before - after),
      preserveActive: Boolean(preserveActive),
    };
  }

  getHistoricalLayout(snapshot, slice) {
    const key = JSON.stringify([this.repoKey,snapshot.headSha,slice.id,slice.componentIds]);
    const hit = this._getBoundedCache(this._layoutCache, key);
    if (hit !== undefined) return hit;
    const computed = computeSliceLayout(snapshot,slice.componentIds);
    this._putBoundedCache(this._layoutCache, 'layoutCache', key, computed);
    return computed;
  }

  getSliceLayout(sliceId) {
    if (!this.model) return null;
    const slice = this.getSlice(sliceId);
    if (!slice) return null;
    const cacheKey = `${this.repoKey}:${this.model.headShort}:${slice.id}`;
    const hit = this._getBoundedCache(this._layoutCache, cacheKey);
    if (hit !== undefined) return hit;
    const cutKeys = slice.cutEdges
      .map((ce) => ce.edgeKey || makeEdgeKey(ce.from,ce.to,'import'))
      .filter(Boolean);
    const layout = computeSliceLayout(this.model, slice.componentIds, {
      alignToParent: true,
      cutEdgeKeys: cutKeys,
    });
    this._putBoundedCache(this._layoutCache, 'layoutCache', cacheKey, layout);
    return layout;
  }

  getTarjanOrder(sliceId) {
    if (!this.model) return null;
    const slice = this.getSlice(sliceId);
    if (!slice) return null;
    const cacheKey = `${this.repoKey}:${this.model.headShort}:${slice.id}`;
    const hit = this._getBoundedCache(this._tarjanCache, cacheKey);
    if (hit !== undefined) return hit;
    const order = computeTarjanOrder(this.model, slice.componentIds, [...slice.edgeKeys]);
    this._putBoundedCache(this._tarjanCache, 'tarjanCache', cacheKey, order);
    return order;
  }

  getState() {
    const activePane = this.getActivePane();
    const activeSlice = this.getActiveSlice();
    return {
      estate: this.estate,
      repoKey: this.repoKey,
      scaleMode: this.scaleMode,
      constellation: this.constellation,
      constellationFilter: this.constellationFilter,
      model: this.model,
      loading: this.loading,
      loadingRepoKey: this.loadingRepoKey,
      error: this.error,
      theme: this.theme,
      slices: this.slices,
      panes: this.panes,
      activePaneId: this.activePaneId,
      activePane,
      activeSlice,
      activeEpochDetail: activePane?.epochId ? this.getEpochDetail(activePane.epochId) : null,
      hoveredSubject: this.hoveredSubject,
      selectedRecord: this.selectedRecord,
      selectedSubject: this.selectedSubject,
      epochCache: this.epochCache,
      sourceCache: this.sourceCache,
      diffCache: this.diffCache,
      symbolCache: this.symbolCache,
      savedInvestigations: this.savedInvestigations,
      amnionHistory: this.amnionHistory,
      viewFilters: this.viewFilters,
      registry: this.registry,
    };
  }

  setTheme(theme) {
    const next = theme === 'light' ? 'light' : 'dark';
    const prefChanged = this.themePreference !== next;
    this.themePreference = next;
    if (next === this.theme && !prefChanged) return;
    this.theme = next;
    this._emit('theme_changed', { theme: next, themePreference: this.themePreference });
  }

  setThemePreference(preference, systemTheme = 'dark') {
    const norm = preference === 'light' || preference === 'dark' || preference === 'system' ? preference : 'dark';
    const next = norm === 'system' ? (systemTheme === 'light' ? 'light' : 'dark') : norm;
    if (norm === this.themePreference && next === this.theme) return;
    this.themePreference = norm;
    this.theme = next;
    this._emit('theme_changed', { theme: next, themePreference: norm });
  }

  applySystemTheme(systemTheme) {
    if (this.themePreference !== 'system') return;
    const next = systemTheme === 'light' ? 'light' : 'dark';
    if (next === this.theme) return;
    this.theme = next;
    this._emit('theme_changed', { theme: next, themePreference: 'system' });
  }

  toggleTheme() {
    this.setTheme(this.theme === 'dark' ? 'light' : 'dark');
  }








  _adapterMethod(name) {
    const a = this.adapter;
    if (!a || typeof a[name] !== 'function') return null;
    return (...args) => a[name](...args);
  }

  _investigationMethod(flatName) {


    return this._adapterMethod(flatName);
  }

  _desktopInvestigations() {
    const store = this.adapter?.investigations;
    return store?.mode === 'local_durable' ? store : null;
  }

  _isSourceFree() {
    const a = this.adapter || {};
    if (a.sourceFree === true) return true;
    try {
      const caps = typeof a.getCapabilities === 'function' ? a.getCapabilities() || {} : {};
      return caps.sourceFree === true;
    } catch {
      return false;
    }
  }

  _hasBrowserSource() {
    const a = this.adapter || {};
    if (a.browserSourceAvailable === true) return true;
    try {
      const caps = typeof a.getCapabilities === 'function' ? a.getCapabilities() || {} : {};
      return caps.browserSourceAvailable === true || caps.browser_source_available === true;
    } catch {
      return false;
    }
  }

  canReadSource() {
    return Boolean(this._adapterMethod('fetchFileSource')) && (!this._isSourceFree() || this._hasBrowserSource());
  }

  canAuthorizeSource() {
    return Boolean(this._adapterMethod('requestSourceAuthorization'));
  }

  requestSourceAuthorization() {
    const fn = this._adapterMethod('requestSourceAuthorization');
    if (!fn) return Promise.resolve({ error: 'Source authorization is unavailable on this host.' });
    return Promise.resolve().then(() => fn({ repoId: this.repoKey }));
  }

  getCapabilityDisclosure() {
    const sourceFree = this._isSourceFree();
    const browserSource = sourceFree && this._hasBrowserSource();
    const sourceReadable = !sourceFree || browserSource;
    const has = (n) => Boolean(this._adapterMethod(n));
    const surfaceLabel = (() => {
      try {
        const caps = typeof this.adapter?.getCapabilities === 'function' ? this.adapter.getCapabilities() || {} : {};
        return String(caps.label || caps.surface || this.adapter?.surface || 'host');
      } catch {
        return 'host';
      }
    })();
    const entry = (id, label, available, detail) => ({ id, label, available: Boolean(available), detail });
    const sourceBlocked = 'Source-free host surface: file contents, patches, and symbols are never transmitted.';
    return {
      surface: surfaceLabel,
      source_free: sourceFree,
      browser_source_available: browserSource,
      capabilities: [
        entry('mesh', 'Architecture mesh', has('fetchCodebaseMesh'),
          has('fetchCodebaseMesh') ? 'Observed component mesh via host adapter.' : 'Host adapter does not provide fetchCodebaseMesh.'),
        entry('history', 'Governance anchor', has('fetchCodebaseHistory'),
          has('fetchCodebaseHistory') ? 'Earliest verifiable anchor via host adapter.' : 'No history method; anchor shown as unavailable.'),
        entry('epochs', 'Full-history epochs', has('fetchEpochIndex'),
          has('fetchEpochIndex') ? 'Bounded progressive epochs via host adapter.' : 'Host does not expose epoch indexing; spacetime shows HEAD only.'),
        entry('epoch_detail', 'Epoch resolution', has('fetchEpochDetail'),
          has('fetchEpochDetail') ? 'On-demand epoch resolution via host adapter.' : 'Host does not resolve individual epochs.'),
        entry('source', 'Source reader', sourceReadable && has('fetchFileSource'),
          !sourceReadable ? sourceBlocked : browserSource ? 'Browser-direct read-only source reader (never stored or proxied by hosted backend).' : has('fetchFileSource') ? 'Read-only file reader via host adapter.' : 'Host does not expose file source.'),
        entry('diff', 'Commit patches', sourceReadable && has('fetchCommitDiff'),
          !sourceReadable ? sourceBlocked : browserSource ? 'Browser-direct read-only commit patches (never stored or proxied by hosted backend).' : has('fetchCommitDiff') ? 'Read-only unified patches via host adapter.' : 'Host does not expose commit patches.'),
        entry('symbols', 'Symbol index', sourceReadable && has('fetchFileSymbols'),
          !sourceReadable ? sourceBlocked : browserSource ? 'Browser-direct client-side symbol index (never stored or proxied by hosted backend).' : has('fetchFileSymbols') ? 'Line-indexed symbols via host adapter.' : 'Host does not expose symbols.'),
        entry('counterfactual', 'Counterfactual evaluator', has('runCounterfactual') || has('evaluateCounterfactual'),
          has('runCounterfactual') || has('evaluateCounterfactual')
            ? 'Host-evaluated strictly subtractive counterfactuals.'
            : 'Host evaluator absent; a bounded local structural evaluator is used and labelled as such.'),
        entry('investigations', 'Durable investigations', Boolean(this._desktopInvestigations() || this._investigationMethod('listInvestigations')),
          (this._desktopInvestigations() || this._investigationMethod('listInvestigations'))
            ? 'Investigations persisted by the host adapter.'
            : 'Host has no durable investigation store; investigations last for this session only.'),
        entry('amnion', 'Amnion context', has('askAmnion'),
          has('askAmnion') ? 'Host Amnion context packets.' : 'Host Amnion unavailable; replies are local bounded summaries.'),
        entry('decapod_todos', 'Decapod todo authoring', has('createDecapodTodo'),
          has('createDecapodTodo')
            ? 'Direct local Decapod task authoring to the repository\'s elected backend.'
            : 'Read-only observation surface; task authoring requires local Darkmatter.'),
      ],
    };
  }

  _capabilityError(id) {
    const disc = this.getCapabilityDisclosure();
    const cap = disc.capabilities.find((c) => c.id === id);
    return {
      error: `Capability unavailable on ${disc.surface}: ${cap ? cap.detail : id}`,
      capability_unavailable: true,
      capability: id,
    };
  }

  _normalizeEstateEntry(r) {
    const rawName = String(r?.repository || r?.name || r?.full_name || r?.label || r?.checkout_name || r?.id || 'repository').trim();
    const slashIdx = rawName.indexOf('/');
    const inferredOrg = slashIdx > 0 ? rawName.slice(0, slashIdx).trim() : '';
    const orgSlug = String(r?.organization_slug || r?.org_slug || r?.scm_owner_slug || inferredOrg || 'workspace').trim();
    const orgName = String(r?.organization_name || r?.org_name || orgSlug || 'Workspace').trim();
    const orgId = String(r?.organization_id || r?.org_id || orgSlug).trim();
    const repoKey = String(r?.repo_key || r?.id || r?.repo_id || r?.checkout_name || rawName || 'default').trim();
    return {
      repo_key: repoKey,
      repo_id: String(r?.id || r?.repo_id || repoKey).trim(),
      repository: rawName,
      organization_id: orgId,
      organization_slug: orgSlug,
      organization_name: orgName,
      head_short: String(r?.head_short || r?.latest_head_short || '').trim(),
      branch: String(r?.branch || r?.default_branch || 'main').trim(),
      posture: String(r?.posture || r?.health_posture || 'observed').trim(),
      freshness: String(r?.freshness || 'local').trim(),
      module_count: Number.isFinite(Number(r?.module_count ?? r?.component_count)) ? Number(r?.module_count ?? r?.component_count) : null,
      tasks_open: r?.tasks_open ?? null,
      tasks_done: r?.tasks_done ?? null,
      tasks_verified_done: r?.tasks_verified_done ?? 0,
      gravity_mass: r?.gravity_mass ?? null,
      updated_at: String(r?.updated_at || r?.last_activity_at || r?.last_projected_at || '').trim(),
      watermark: String(r?.watermark || r?.projection_watermark || '').trim(),
      active_agent_count: Number.isFinite(Number(r?.active_agent_count)) ? Number(r.active_agent_count) : 0,
      has_projection: r?.has_projection !== undefined ? Boolean(r.has_projection) : true,
      available: r?.available !== false,
    };
  }

  getConstellationRepos() {
    return this.constellation.repos.length > 0 ? this.constellation.repos : this.estate;
  }

  isConstellationFiltered() {
    const f = this.constellationFilter;
    return Boolean(
      f.orgIds.size > 0 ||
      f.repoKeys.size > 0 ||
      String(f.query || '').trim().length > 0 ||
      f.onlyLive ||
      f.onlyOpenTasks,
    );
  }

  getConstellationFilterSignature() {
    const f = this.constellationFilter;
    return [
      [...f.orgIds].sort().join(','),
      [...f.repoKeys].sort().join(','),
      String(f.query || '').trim().toLowerCase(),
      f.onlyLive ? '1' : '0',
      f.onlyOpenTasks ? '1' : '0',
    ].join('|');
  }

  getFilteredConstellationRepos() {
    const all = this.getConstellationRepos();
    if (!this.isConstellationFiltered()) return all;
    const f = this.constellationFilter;
    const hasExplicitSelection = f.orgIds.size > 0 || f.repoKeys.size > 0;
    const terms = String(f.query || '').trim().toLowerCase().split(/[\s,]+/).filter(Boolean);
    const nowMs = Date.now();
    const pulses = this.constellation.livePulses;

    return all.filter((r) => {
      if (hasExplicitSelection) {
        const orgMatch = f.orgIds.has(r.organization_id) || f.orgIds.has(r.organization_slug);
        const repoMatch = f.repoKeys.has(r.repo_key);
        if (!orgMatch && !repoMatch) return false;
      }
      if (f.onlyLive) {
        const updatedMs = r.updated_at ? Date.parse(r.updated_at) : NaN;
        const recentClock = Number.isFinite(updatedMs) && nowMs - updatedMs >= 0 && nowMs - updatedMs <= 15 * 60 * 1000;
        const isLive = Boolean(pulses.has(r.repo_key) || Number(r.active_agent_count || 0) > 0 || recentClock);
        if (!isLive) return false;
      }
      if (f.onlyOpenTasks && !(Number(r.tasks_open || 0) > 0)) {
        return false;
      }
      if (terms.length > 0) {
        const hay = `${r.repository || ''} ${r.organization_name || ''} ${r.organization_slug || ''} ${r.repo_key || ''}`.toLowerCase();
        if (!terms.every((term) => hay.includes(term))) return false;
      }
      return true;
    });
  }

  toggleConstellationOrgFilter(orgId) {
    const id = String(orgId || '').trim();
    if (!id) return;
    if (this.constellationFilter.orgIds.has(id)) {
      this.constellationFilter.orgIds.delete(id);
    } else {
      this.constellationFilter.orgIds.add(id);
    }
    this._emit('constellation_filter_changed', { signature: this.getConstellationFilterSignature() });
  }

  toggleConstellationRepoFilter(repoKey) {
    const key = String(repoKey || '').trim();
    if (!key) return;
    if (this.constellationFilter.repoKeys.has(key)) {
      this.constellationFilter.repoKeys.delete(key);
    } else {
      this.constellationFilter.repoKeys.add(key);
    }
    this._emit('constellation_filter_changed', { signature: this.getConstellationFilterSignature() });
  }

  setConstellationFilter(patch = {}) {
    if (!patch || typeof patch !== 'object') return;
    if ('orgIds' in patch) {
      this.constellationFilter.orgIds = new Set(Array.isArray(patch.orgIds) ? patch.orgIds.map(String).filter(Boolean) : []);
    }
    if ('repoKeys' in patch) {
      this.constellationFilter.repoKeys = new Set(Array.isArray(patch.repoKeys) ? patch.repoKeys.map(String).filter(Boolean) : []);
    }
    if ('query' in patch) {
      this.constellationFilter.query = String(patch.query || '');
    }
    if ('onlyLive' in patch) {
      this.constellationFilter.onlyLive = Boolean(patch.onlyLive);
    }
    if ('onlyOpenTasks' in patch) {
      this.constellationFilter.onlyOpenTasks = Boolean(patch.onlyOpenTasks);
    }
    this._emit('constellation_filter_changed', { signature: this.getConstellationFilterSignature() });
  }

  clearConstellationFilter() {
    if (!this.isConstellationFiltered()) return;
    this.constellationFilter.orgIds.clear();
    this.constellationFilter.repoKeys.clear();
    this.constellationFilter.query = '';
    this.constellationFilter.onlyLive = false;
    this.constellationFilter.onlyOpenTasks = false;
    this._emit('constellation_filter_changed', { signature: '' });
  }

  canEnterGalaxyView() {
    return this.getConstellationRepos().length >= 1 || Boolean(this.fleetConstellation?.repos?.length >= 1) || this.scaleMode === 'galaxy';
  }

  abortInFlightRequests() {
    for (const pane of this.panes) {
      try { this._epochRequests.get(pane)?.abort(); } catch {}
    }
    if (this._secondaryAbortController) {
      try { this._secondaryAbortController.abort(); } catch {}
      this._secondaryAbortController = null;
    }
    if (this._estateAbortController) {
      try { this._estateAbortController.abort(); } catch {}
      this._estateAbortController = null;
    }
    this._secondaryHydrationPromise = null;
  }

  setScaleMode(mode) {
    const next = mode === 'galaxy' ? 'galaxy' : 'repo';
    if (next === 'galaxy' && !this.canEnterGalaxyView()) return false;
    if (this.scaleMode === next) return true;
    this.scaleMode = next;
    if (next === 'galaxy') {
      if (this.loading) {
        this._loadSequence = (this._loadSequence || 0) + 1;
        this.abortInFlightRequests();
        this.loading = false;
      }
      this.hoveredSubject = null;
      this.selectedRecord = null;
      this.selectedSubject = null;
    }
    this._emit('scale_mode_changed', { scaleMode: next });
    return true;
  }

  updateConstellation(payload, { silent = false } = {}) {
    const rawList = Array.isArray(payload)
      ? payload
      : Array.isArray(payload?.repositories)
        ? payload.repositories
        : Array.isArray(payload?.repos)
          ? payload.repos
          : Array.isArray(payload?.items)
            ? payload.items
            : [];
    const normalized = rawList.map((r) => this._normalizeEstateEntry(r));
    const nowMs = Date.now();
    const prevFp = this.constellation._fingerprintByRepo;
    const nextFp = new Map();
    const hadPrior = prevFp.size > 0;
    let pulsedCount = 0;

    for (const entry of normalized) {
      const fp = [
        entry.head_short,
        entry.updated_at,
        entry.watermark,
        entry.tasks_open ?? '',
        entry.tasks_done ?? '',
        entry.module_count ?? '',
        entry.active_agent_count,
      ].join('|');
      nextFp.set(entry.repo_key, fp);
      if (hadPrior && prevFp.has(entry.repo_key) && prevFp.get(entry.repo_key) !== fp) {
        this.constellation.livePulses.set(entry.repo_key, { at: nowMs, reason: 'live_update' });
        pulsedCount++;
      } else if (entry.updated_at) {
        const parsedMs = Date.parse(entry.updated_at);
        if (Number.isFinite(parsedMs) && nowMs - parsedMs >= 0 && nowMs - parsedMs <= 15 * 60 * 1000) {
          if (!this.constellation.livePulses.has(entry.repo_key)) {
            this.constellation.livePulses.set(entry.repo_key, { at: parsedMs, reason: 'recent_activity' });
          }
        }
      }
    }

    for (const [key, info] of this.constellation.livePulses.entries()) {
      if (!nextFp.has(key) || nowMs - (info?.at || 0) > 20 * 60 * 1000) {
        this.constellation.livePulses.delete(key);
      }
    }

    const orgById = new Map();
    const rawOrgs = Array.isArray(payload?.organizations) ? payload.organizations : [];
    for (const o of rawOrgs) {
      const oid = String(o?.id || o?.organization_id || o?.slug || '').trim();
      if (!oid) continue;
      orgById.set(oid, {
        id: oid,
        slug: String(o?.slug || o?.scm_owner_slug || o?.name || oid).trim(),
        name: String(o?.name || o?.display_name || o?.slug || oid).trim(),
      });
    }
    for (const entry of normalized) {
      if (!orgById.has(entry.organization_id)) {
        orgById.set(entry.organization_id, {
          id: entry.organization_id,
          slug: entry.organization_slug,
          name: entry.organization_name,
        });
      }
    }

    this.constellation.organizations = [...orgById.values()];
    this.constellation.repos = normalized;
    this.constellation.updatedAt = new Date(nowMs).toISOString();
    if (pulsedCount > 0) {
      const msg = pulsedCount === 1
        ? '1 repository received a live update'
        : `${pulsedCount} repositories received live updates`;
      this.recordViewUpdate('galaxy', msg, { kind: 'live', beacon: true, silent: true });
      if (this.repoKey && this.constellation.livePulses.has(this.repoKey)) {
        const activeView = this.getActiveViewKey();
        if (activeView !== 'galaxy') {
          this.recordViewUpdate(activeView, `Active repository updated (${this.model?.headShort || 'live'})`, { kind: 'live', beacon: true, silent: true });
        }
      }
    }
    this.constellation._fingerprintByRepo = nextFp;


    if (normalized.length > this.estate.length) {
      this.estate = normalized;
    }
    if (!silent) {
      this._emit('constellation_updated', {
        count: normalized.length,
        orgCount: this.constellation.organizations.length,
        pulsedCount,
      });
    }
    return this.constellation;
  }

  async loadConstellation() {
    try {
      const fetchEco = this._adapterMethod('fetchEcosystem');
      if (fetchEco) {
        const eco = await fetchEco({});
        if (eco && eco.discovery && typeof eco.discovery === 'object') {
          this.discovery = eco.discovery;
        }
        if (eco && (Array.isArray(eco) || Array.isArray(eco.repositories) || Array.isArray(eco.repos) || Array.isArray(eco.items))) {
          return this.updateConstellation(eco);
        }
      }
      if (this.estate.length > 0) {
        return this.updateConstellation({ repositories: this.estate });
      }
      return this.constellation;
    } catch {
      if (this.estate.length > 0 && this.constellation.repos.length === 0) {
        return this.updateConstellation({ repositories: this.estate });
      }
      return this.constellation;
    }
  }

  async loadEstate() {
    try {
      if (this._estateAbortController) {
        try { this._estateAbortController.abort(); } catch {}
      }
      const estateAbort = typeof AbortController === 'function' ? new AbortController() : null;
      this._estateAbortController = estateAbort;
      const fetchRepos = this._adapterMethod('fetchRepositories');
      let repos = [];
      if (fetchRepos) {
        const j = await fetchRepos(estateAbort ? { signal: estateAbort.signal } : {});
        if (estateAbort?.signal?.aborted) return this.estate;
        if (j && j.discovery && typeof j.discovery === 'object') {
          this.discovery = j.discovery;
        }
        repos = Array.isArray(j?.repositories) ? j.repositories : Array.isArray(j) ? j : [];
      }
      this.estate = repos.map((r) => this._normalizeEstateEntry(r));
      if (this.estate.length > 0 && this.constellation.repos.length === 0) {
        this.updateConstellation({ repositories: this.estate }, { silent: true });
      }
      if (!this.repoKey && this.estate.length > 0) this.repoKey = this.estate[0].repo_key;
      await this.loadInvestigations();
      this._emit('estate_loaded', { count: this.estate.length, discovery: this.discovery });
      return this.estate;
    } catch (err) {
      this.error = String(err);
      this._emit('error', { error: this.error });
      return [];
    }
  }

  async loadInvestigations() {
    const durable = this._desktopInvestigations();
    const list = this._investigationMethod('listInvestigations');
    if (!durable && !list) {
      this.savedInvestigations = [...this._sessionInvestigations];
      this._emit('investigations_loaded', { count: this.savedInvestigations.length, scope: 'session' });
      return this.savedInvestigations;
    }
    try {
      const j = durable ? await durable.list() : await list({ repoId: this.repoKey });
      const items = Array.isArray(j?.investigations) ? j.investigations : Array.isArray(j) ? j : [];
      this.savedInvestigations = durable
        ? items.filter((row) => row?.workspace?.schemaVersion === WORKSPACE_INVESTIGATION_SCHEMA &&
          FULL_SHA.test(row.rev) && FULL_SHA.test(row.tree_sha) &&
          this.estate.some((entry) => entry.repo_key === row.repository)).map(workspaceInvestigationRecord)
        : items.filter((x) => x && typeof x === 'object' && x.id);
      this._emit('investigations_loaded', { count: this.savedInvestigations.length, scope: 'host' });
    } catch {}
    return this.savedInvestigations;
  }

  _buildRawCorpus(key, anchor, parts) {
    const {
      rev,
      history = null,
      mesh = null,
      overlay = null,
      metrics = null,
      epochs = null,
      health = null,
      govScene = null,
      liveActivity = null,
      wsExplorer = null,
      reentryDelta = null,
      sdlcStatus = null,
      sdlcObservation = null,
      infraCbom = null,
      secretsStatus = null,
      sdlcConnectors = null,
      deliveryPolicy = null,
      deliveryAdapters = null,
      deliveryReceipts = null,
      discoveryIllum = null,
      epochsPending = false,
    } = parts || {};

    if (!mesh || !Array.isArray(mesh.components)) {
      throw new Error(`Host adapter returned no architecture mesh for ${key}`);
    }
    if (anchor && (mesh?.revision?.sha !== anchor.revision || mesh?.revision?.tree_sha !== anchor.tree ||
        (epochs && epochs.head_sha !== anchor.revision))) {
      throw new Error('The exact saved commit and tree are unavailable.');
    }
    const estateEntry = this.estate.find((e) => e.repo_key === key) || null;
    const headSha = String(mesh?.revision?.sha || epochs?.head_sha || mesh?.head_sha || '');
    const aligned = (record, sha) => record &&
      (!record.repository || record.repository === mesh.repository) &&
      (!record.repo_scope || record.repo_scope === mesh.repo_scope) &&
      (!record.revision?.tree_sha || record.revision.tree_sha === mesh.revision?.tree_sha) &&
      (sha ? sha === headSha : !anchor);
    const selectedOverlay = aligned(overlay, overlay?.revision_sha || overlay?.revision?.sha)
      ? overlay : { status: 'unavailable', bindings: [] };
    const epochCoverage = workspaceEpochCoverage(epochs, this._isSourceFree());
    const unavailableEpochs = !['partial', 'observed'].includes(epochCoverage.status);
    const count = (value) => !unavailableEpochs && Number.isSafeInteger(value) && value >= 0 ? value : null;
    const ratio = epochs?.coverage_ratio;
    const epochList = !unavailableEpochs && Array.isArray(epochs?.epochs) ? epochs.epochs : [];
    const contributions = Array.isArray(epochs?.contributions) ? epochs.contributions : [];
    const governanceAnchor = epochCoverage.source_free ? null : history?.anchor || epochs?.anchor || null;
    const caps = typeof this.adapter?.getCapabilities === 'function' ? this.adapter.getCapabilities() : null;
    const surf = String(this.adapter?.surface || caps?.surface || '').toLowerCase();
    const remoteReadOnly = Boolean(
      health?.remote_view_enabled ||
      discoveryIllum?.remote_view_read_only ||
      caps?.remoteReadOnly ||
      caps?.read_only === true ||
      surf === 'hosted_cloud' ||
      surf === 'cloud_hosted' ||
      surf === 'signed_out_preview' ||
      surf === 'remote_view',
    );
    return {
      schema_version: 'darkmatter.workspace.corpus.v1',
      repo_key: key,
      repo_id: estateEntry?.repo_id || key,
      repository: String(mesh.repository || estateEntry?.repository || key),
      ref: rev,
      head_sha: headSha || 'unknown',
      head_short: headSha ? headSha.slice(0, 8) : String(mesh?.revision?.short_sha || 'HEAD').slice(0, 8),
      extracted_at: new Date().toISOString(),
      anchor: governanceAnchor,
      history: history || null,
      mesh,
      overlay: selectedOverlay,
      source_free: epochCoverage.source_free,
      remote_read_only: remoteReadOnly,
      health: health || null,
      governance_scene: govScene || null,
      live_activity: liveActivity || null,
      workspace_explorer: wsExplorer || null,
      supervisory_reentry: reentryDelta || null,
      sdlc_status: sdlcStatus || null,
      sdlc_observation: sdlcObservation || null,
      infra_cbom: infraCbom || null,
      secrets_status: secretsStatus || null,
      sdlc_connectors: sdlcConnectors || null,
      delivery_policy: deliveryPolicy || null,
      delivery_adapters: deliveryAdapters || null,
      delivery_receipts: deliveryReceipts || null,
      discovery_illumination: discoveryIllum || null,
      metrics: aligned(metrics, metrics?.revision?.sha || metrics?.revision_sha) ? metrics : {},
      contributions,
      history_epochs: {
        epoch_count: epochList.length,
        total_governed_commits_exact: count(epochs?.total_governed_commits_exact),
        total_indexed_commits: count(epochs?.total_indexed_commits),
        coverage_ratio: !unavailableEpochs && Number.isFinite(ratio) && ratio >= 0 && ratio <= 1 ? ratio : null,
        anchor_included: Boolean(epochs?.anchor_included),
        coverage: epochCoverage,
        epochs: epochList,
        retained_observations: !unavailableEpochs && Array.isArray(epochs?.retained_observations) ? epochs.retained_observations : [],
        hydrating: Boolean(epochsPending),
      },
      file_details: epochs?.file_details && typeof epochs.file_details === 'object' ? epochs.file_details : {},
      verification_status: {
        validation: {
          channel: 'validation',
          status: selectedOverlay.status || 'unavailable',
          note: 'Validation (tests, CI, validation gates) is distinct from formal verification and bounded execution exploration.',
        },
        formal_anneal: {
          channel: 'formal_anneal',
          status: 'provider_not_configured',
          note: 'No qualified formal theorem receipts are attached for this revision. No proof crown or soundness is implied.',
        },
        bounded_anomaly_tear: {
          channel: 'bounded_anomaly_tear',
          status: 'provider_not_configured',
          note: 'No qualified bounded simulation receipts are attached for this revision. Absence of receipts is never treated as clean.',
        },
      },
      coverage: {
        sampled_commits: contributions.reduce((s, u) => s + Number(u.commit_count || 0), 0),
        contribution_units: contributions.length,
        indexed_epoch_commits: count(epochs?.total_indexed_commits),
        epoch_count: epochList.length,
        full_history_progressively_accessible: !epochCoverage.source_free && epochCoverage.status === 'observed' &&
          Boolean(this._adapterMethod('fetchEpochDetail')) && epochList.length > 0,
        total_governed_commits: governanceAnchor?.governed_commit_count ?? count(epochs?.total_governed_commits_exact),
        pre_decapod_commit_count: governanceAnchor?.pre_decapod_commit_count ?? null,
        disclosure: epochCoverage.source_free
          ? 'Hosted history contains only the authorized published structural projections.'
          : epochList.length > 0
            ? 'Git history from the earliest anchor through HEAD is partitioned into bounded progressive epochs resolved on demand. Custody and governance time require separate evidence.'
            : epochsPending
              ? 'Loading bounded commit epoch index in the background.'
              : 'Full history is unavailable in this observation.',
      },
    };
  }

  _safeAdapterCall(name, args) {
    const fn = this._adapterMethod(name);
    if (!fn) return Promise.resolve(null);
    return Promise.resolve()
      .then(() => fn(args))
      .catch(() => null);
  }

  async _assembleCoreCorpus(key, anchor = null, { includeEpochs = false, signal = undefined } = {}) {
    const repoId = key;
    const pinnedHead = anchor?.revision || '';
    const rev = pinnedHead || 'HEAD';
    const [
      history,
      mesh,
      overlay,
      metrics,
      health,
      epochs,
    ] = await Promise.all([
      this._safeAdapterCall('fetchCodebaseHistory', { repoId, limit: 48, pinnedHead, ...(signal ? { signal } : {}) }),
      this._safeAdapterCall('fetchCodebaseMesh', { repoId, rev, pinnedHead, ...(signal ? { signal } : {}) }),
      this._safeAdapterCall('fetchCodebaseOverlay', { repoId, rev, pinnedHead, ...(signal ? { signal } : {}) }),
      this._safeAdapterCall('fetchCodebaseMetrics', { repoId, rev, pinnedHead, ...(signal ? { signal } : {}) }),
      this._safeAdapterCall('fetchHealth', signal ? { signal } : {}),
      includeEpochs
        ? this._safeAdapterCall('fetchEpochIndex', { repoId, pinnedHead, ...(signal ? { signal } : {}) })
        : Promise.resolve(null),
    ]);
    const parts = {
      rev,
      history,
      mesh,
      overlay,
      metrics,
      epochs,
      health,
      epochsPending: !includeEpochs && Boolean(this._adapterMethod('fetchEpochIndex')),
    };
    return {
      raw: this._buildRawCorpus(key, anchor, parts),
      parts,
    };
  }

  _applySecondaryHydration(key, anchor, load, state, patch, groupName) {
    if (load !== this._loadSequence || !this.model || !this.model.raw) return false;
    Object.assign(state.parts, patch);
    if (patch.epochs !== undefined) {
      state.parts.epochsPending = false;
    }
    const nextRaw = this._buildRawCorpus(key, anchor, state.parts);
    const m = this.model;
    m.raw = nextRaw;

    if (patch.epochs !== undefined) {
      const historyEpochs = nextRaw.history_epochs || {
        epoch_count: 0,
        total_governed_commits_exact: null,
        total_indexed_commits: null,
        coverage_ratio: null,
        epochs: [],
      };
      const epochCoverage = workspaceEpochCoverage(nextRaw.history_epochs, nextRaw.source_free === true);
      const sourceFree = epochCoverage.source_free;
      const epochs = Array.isArray(historyEpochs.epochs) ? historyEpochs.epochs : [];
      const contributions = Array.isArray(nextRaw.contributions) ? nextRaw.contributions : [];
      const fileDetails = nextRaw.file_details || {};

      const churnByShort = new Map();
      for (const u of contributions) {
        for (const rawCid of u.component_ids || []) {
          const sid = stripCanonicalPrefix(rawCid);
          const ex = churnByShort.get(sid) || {
            count: 0,
            checkpoints: 0,
            unlinked: 0,
            additions: 0,
            deletions: 0,
            lastRev: null,
            lastClock: null,
            contributionIds: [],
          };
          ex.count++;
          if (u.checkpoint_count > 0) ex.checkpoints += u.checkpoint_count;
          else ex.unlinked++;
          ex.additions = sumActivity(ex.additions, u.additions);
          ex.deletions = sumActivity(ex.deletions, u.deletions);
          ex.lastRev = u.source_short || u.source_rev;
          ex.lastClock = u.source_clock;
          ex.contributionIds.push(u.id);
          churnByShort.set(sid, ex);
        }
      }
      for (const comp of m.components) {
        const churn = churnByShort.get(comp.shortId) || null;
        comp.churnCount = churn?.count ?? 0;
        comp.churnCheckpoints = churn?.checkpoints ?? 0;
        comp.churnAdditions = churn?.additions ?? null;
        comp.churnDeletions = churn?.deletions ?? null;
        comp.lastTouchedRev = churn?.lastRev ?? null;
        comp.lastTouchedClock = churn?.lastClock ?? null;
        if (Object.keys(fileDetails).length > 0) {
          const topSymbols = [];
          for (const fp of comp.files || []) {
            const fd = fileDetails[fp];
            if (fd && Array.isArray(fd.symbols)) {
              for (const sym of fd.symbols.slice(0, 4)) {
                if (topSymbols.length < 12) topSymbols.push({ ...sym, file: fp });
              }
            }
          }
          comp.topSymbols = topSymbols;
        }
      }

      m.sourceFree = sourceFree;
      m.anchor = sourceFree ? null : nextRaw.anchor || null;
      m.contributions = contributions;
      m.historyEpochs = { ...historyEpochs, coverage: epochCoverage };
      m.epochs = epochs;
      m.fileDetails = fileDetails;
      m.coverage = nextRaw.coverage || {};
      if (m.scalarRanges) {
        m.scalarRanges.observed_churn = {
          min: 0,
          max: Math.max(1, ...m.components.map((c) => c.churnCount || 0)),
        };
      }
      if (epochs.length > 0) {
        const latestEpoch = epochs[epochs.length - 1];
        const latestMs = Date.parse(latestEpoch?.timestamp || '');
        const isFresh = Number.isFinite(latestMs) && (Date.now() - latestMs) <= 24 * 60 * 60 * 1000;
        this.recordViewUpdate('spacetime', `${epochs.length} commit strata synced through ${m.headShort || 'HEAD'}`, {
          kind: isFresh ? 'live' : 'sync',
          beacon: isFresh,
          silent: true,
        });
      }
    }

    const remoteReadOnly = Boolean(
      nextRaw.remote_read_only ||
      nextRaw.health?.remote_view_enabled ||
      nextRaw.discovery_illumination?.remote_view_read_only,
    );
    const governanceTruth = normalizeGovernanceTruth(nextRaw, m.headSha, m.compById);
    const sdlc = normalizeSDLCObservation(nextRaw, m.headSha, m.epochs, m.compById, governanceTruth);
    const discovery = normalizeDiscoveryIllumination(nextRaw, m.components, governanceTruth, sdlc, remoteReadOnly);
    m.remoteReadOnly = remoteReadOnly;
    m.governanceTruth = governanceTruth;
    m.sdlc = sdlc;
    m.discovery = discovery;
    m.tasks = governanceTruth.tasks;

    this._registerBaseWorkspacePrimitives();

    const taskCount = (m.tasks || []).length;
    const contribCount = (m.contributions || []).length;
    if (taskCount > 0 || contribCount > 0) {
      this.recordViewUpdate('custody', `${contribCount} contributions · ${taskCount} linked task${taskCount === 1 ? '' : 's'} observed`, {
        kind: 'sync',
        beacon: taskCount > 0,
        silent: true,
      });
    }

    this._emit('repo_hydrated', { repoKey: key, headShort: m.headShort, group: groupName });
    return true;
  }

  _startSecondaryHydration(key, anchor, load, coreState, { includeEpochs = true, signal = undefined } = {}) {
    const repoId = key;
    const pinnedHead = anchor?.revision || '';
    const sig = signal ? { signal } : {};
    const state = { parts: { ...coreState.parts } };

    // Group 2A: Governance scene, epochs, live activity, explorer, reentry, Day-0 discovery.
    const group2A = Promise.all([
      includeEpochs
        ? this._safeAdapterCall('fetchEpochIndex', { repoId, pinnedHead, ...sig })
        : Promise.resolve(undefined),
      this._safeAdapterCall('fetchGovernanceScene', { repoId, pinnedHead, tree: anchor?.tree, generation: load, ...sig }),
      this._safeAdapterCall('fetchLiveActivity', { repoId, limit: 32, ...sig }),
      this._safeAdapterCall('fetchWorkspaceExplorer', { repoId, ...sig }),
      this._safeAdapterCall('fetchSupervisoryReentry', { repoId, ...sig }),
      this._safeAdapterCall('fetchDiscoveryIllumination', { repoId, ...sig }),
    ]).then(([epochs, govScene, liveActivity, wsExplorer, reentryDelta, discoveryIllum]) => {
      if (load !== this._loadSequence || signal?.aborted) return;
      const patch = {
        govScene,
        liveActivity,
        wsExplorer,
        reentryDelta,
        discoveryIllum,
      };
      if (includeEpochs) patch.epochs = epochs;
      this._applySecondaryHydration(key, anchor, load, state, patch, 'governance');
    });

    // Group 2B: SDLC status/observation, CBOM, VaultBridge secrets, connectors, delivery plane.
    const group2B = Promise.all([
      this._safeAdapterCall('fetchSDLCStatus', { repoId, ...sig }),
      this._safeAdapterCall('fetchSDLCObservation', { repoId, ...sig }),
      this._safeAdapterCall('fetchInfraCBOM', { repoId, ...sig }),
      this._safeAdapterCall('fetchSecretsStatus', { ...sig }),
      this._safeAdapterCall('fetchSDLCConnectors', { repoId, ...sig }),
      this._safeAdapterCall('fetchDeliveryPolicy', { repoId, ...sig }),
      this._safeAdapterCall('fetchDeliveryAdapters', { ...sig }),
      this._safeAdapterCall('fetchDeliveryReceipts', { repoId, ...sig }),
    ]).then(([
      sdlcStatus,
      sdlcObservation,
      infraCbom,
      secretsStatus,
      sdlcConnectors,
      deliveryPolicy,
      deliveryAdapters,
      deliveryReceipts,
    ]) => {
      if (load !== this._loadSequence || signal?.aborted) return;
      this._applySecondaryHydration(key, anchor, load, state, {
        sdlcStatus,
        sdlcObservation,
        infraCbom,
        secretsStatus,
        sdlcConnectors,
        deliveryPolicy,
        deliveryAdapters,
        deliveryReceipts,
      }, 'sdlc');
    });

    return Promise.all([group2A, group2B]).then(() => undefined);
  }

  async _assembleCorpus(key, anchor = null) {
    const repoId = key;
    const pinnedHead = anchor?.revision || '';
    const rev = pinnedHead || 'HEAD';
    const [
      history,
      mesh,
      overlay,
      metrics,
      epochs,
      health,
      govScene,
      liveActivity,
      wsExplorer,
      reentryDelta,
      sdlcStatus,
      sdlcObservation,
      infraCbom,
      secretsStatus,
      sdlcConnectors,
      deliveryPolicy,
      deliveryAdapters,
      deliveryReceipts,
      discoveryIllum,
    ] = await Promise.all([
      this._safeAdapterCall('fetchCodebaseHistory', { repoId, limit: 48, pinnedHead }),
      this._safeAdapterCall('fetchCodebaseMesh', { repoId, rev, pinnedHead }),
      this._safeAdapterCall('fetchCodebaseOverlay', { repoId, rev, pinnedHead }),
      this._safeAdapterCall('fetchCodebaseMetrics', { repoId, rev, pinnedHead }),
      this._safeAdapterCall('fetchEpochIndex', { repoId, pinnedHead }),
      this._safeAdapterCall('fetchHealth', {}),
      this._safeAdapterCall('fetchGovernanceScene', { repoId, pinnedHead, tree: anchor?.tree, generation: this._loadSequence }),
      this._safeAdapterCall('fetchLiveActivity', { repoId, limit: 32 }),
      this._safeAdapterCall('fetchWorkspaceExplorer', { repoId }),
      this._safeAdapterCall('fetchSupervisoryReentry', { repoId }),
      this._safeAdapterCall('fetchSDLCStatus', { repoId }),
      this._safeAdapterCall('fetchSDLCObservation', { repoId }),
      this._safeAdapterCall('fetchInfraCBOM', { repoId }),
      this._safeAdapterCall('fetchSecretsStatus', {}),
      this._safeAdapterCall('fetchSDLCConnectors', { repoId }),
      this._safeAdapterCall('fetchDeliveryPolicy', { repoId }),
      this._safeAdapterCall('fetchDeliveryAdapters', {}),
      this._safeAdapterCall('fetchDeliveryReceipts', { repoId }),
      this._safeAdapterCall('fetchDiscoveryIllumination', { repoId }),
    ]);
    return this._buildRawCorpus(key, anchor, {
      rev,
      history,
      mesh,
      overlay,
      metrics,
      epochs,
      health,
      govScene,
      liveActivity,
      wsExplorer,
      reentryDelta,
      sdlcStatus,
      sdlcObservation,
      infraCbom,
      secretsStatus,
      sdlcConnectors,
      deliveryPolicy,
      deliveryAdapters,
      deliveryReceipts,
      discoveryIllum,
    });
  }

  _registerBaseWorkspacePrimitives() {
    if (!this.model) return;
    const m = this.model;
    const paneId = this.activePaneId || 'pane_1';


    if (m.anchor) {
      this.registry.register({
        primitive_id: `genesis_anchor:${m.repoKey}`,
        primitive_kind: 'genesis_anchor',
        title: `Decapod Genesis Anchor (${m.anchor.anchor_short_sha || 'root'})`,
        subtitle: m.anchor.anchor_date ? m.anchor.anchor_date.slice(0, 10) : '',
        subject_refs: [
          `repo:${m.repository}`,
          `commit:${m.anchor.anchor_short_sha || m.headShort}`,
        ],
        revision_clock: {
          source_rev: m.anchor.anchor_sha || m.headSha,
          governance_rev: null,
          source_clock: m.anchor.anchor_date || null,
          governance_clock: null,
        },
        derivation: {
          formula_or_method: `Earliest verifiable Decapod anchor via ${m.anchor.basis || 'decapod_config_toml'}`,
          parameters: { confidence: m.anchor.confidence || 'verifiable_init' },
          is_computed_representation: false,
        },
        epistemic_class: 'historical_anchor_boundary',
        coverage_and_limits:
          m.anchor.disclosure ||
          'Earliest verifiable Decapod commit; pre-Decapod commits remain pre_window_baseline.',
        summary_facts: [
          `Anchor commit: ${m.anchor.anchor_short_sha || 'unknown'} (${m.anchor.anchor_subject || 'init'})`,
          `Git commits from anchor: ${m.anchor.governed_commit_count ?? m.historyEpochs.total_governed_commits_exact ?? 'unknown'}`,
          `Pre-Decapod commits: ${m.anchor.pre_decapod_commit_count ?? 0}`,
        ],
        representation: 'spacetime',
        pane_id: paneId,
        metadata: { anchor: m.anchor },
      });
    }


    for (const [key, ch] of Object.entries(m.verificationStatus || {})) {
      this.registry.register({
        primitive_id: `verification_channel:${m.repoKey}:${key}`,
        primitive_kind: 'verification_channel',
        title:
          key === 'formal_anneal'
            ? 'Formal Verification (Anneal)'
            : key === 'bounded_anomaly_tear'
              ? 'Bounded Simulation (Anomaly Tear)'
              : 'Validation (Tests & Gate)',
        subtitle: ch.status || 'observed',
        subject_refs: [`repo:${m.repository}`, `rev:${m.headShort}`, `channel:${key}`],
        revision_clock: {
          source_rev: m.headSha,
          governance_rev: m.headShort,
          source_clock: m.extractedAt,
          governance_clock: m.extractedAt,
        },
        derivation: {
          formula_or_method: 'Direct telemetry from the host-adapter corpus verification_status',
          parameters: { channel: key, status: ch.status },
          is_computed_representation: false,
        },
        epistemic_class: ch.status === 'provider_not_configured' ? 'observed_unproven' : 'governance_binding_overlay',
        coverage_and_limits:
          ch.note || 'Verification channels remain strictly distinct; absence of receipts is never treated as proven.',
        summary_facts: [
          `Channel: ${key}`,
          `Status: ${ch.status}`,
          `Four-Reality verified_current: ${m.fourReality.verified_current.count}/${m.components.length}`,
        ],
        representation: 'governance',
        pane_id: paneId,
        metadata: { channel: key, status: ch.status },
      });
    }
  }

  async loadRepo(repoKey, restoreState = null, anchor = null) {
    const key = String(repoKey || this.repoKey || 'default');


    const previous = !anchor && !restoreState && this.scaleMode === 'galaxy' && key === this.repoKey
      ? this.model : null;
    const load = (this._loadSequence || 0) + 1;
    for (const pane of this.panes) this._epochRequests.get(pane)?.abort();
    if (this._secondaryAbortController) {
      try { this._secondaryAbortController.abort(); } catch {}
      this._secondaryAbortController = null;
    }
    this._secondaryHydrationPromise = null;
    this._loadSequence = load;
    this._sourceScopeSeq = (this._sourceScopeSeq || 0) + 1;
    this.loading = true;
    this.loadingRepoKey = key;
    this.error = null;
    this._emit('repo_loading', { repoKey: key });

    try {
      const hasCustomAssemble = this._assembleCorpus !== WorkspaceStore.prototype._assembleCorpus;
      const savedHasEpoch = Boolean(
        restoreState && [...(restoreState.panes || []), ...(restoreState.slices || [])].some((item) => Boolean(item?.epochId)),
      );
      const prevHasEpoch = Boolean(
        previous && [...(this.panes || []), ...(this.slices || [])].some((item) => Boolean(item?.epochId)),
      );
      const needsPhase1Epochs = Boolean(anchor || savedHasEpoch || prevHasEpoch);
      const secondaryAbort = typeof AbortController === 'function' ? new AbortController() : null;
      this._secondaryAbortController = secondaryAbort;

      let coreState = null;
      let rawCorpus;
      if (hasCustomAssemble) {
        rawCorpus = await this._assembleCorpus(key, anchor);
      } else {
        coreState = await this._assembleCoreCorpus(key, anchor, {
          includeEpochs: needsPhase1Epochs,
          signal: secondaryAbort?.signal,
        });
        rawCorpus = coreState.raw;
      }
      const model = normalizeCorpus(rawCorpus);
      const prevOrgId = previous?.raw?.governance_scene?.source?.organization_id;
      const nextOrgId = model?.raw?.governance_scene?.source?.organization_id;
      const orgMatches = prevOrgId === nextOrgId || (!hasCustomAssemble && nextOrgId === undefined);
      if (previous && previous === this.model && FULL_SHA.test(previous.headSha) &&
          orgMatches &&
          ['repoKey', 'repoId', 'repository', 'repoScope', 'headSha', 'treeSha', 'sourceFree'].every(k => previous[k] === model[k])) {
        restoreState = {
          activePaneId: this.activePaneId,
          panes: this.panes,
          slices: this.slices.map(slice => SliceEngine.serializeSlice(slice)),
        };
      }
      const repoSlice = SliceEngine.createRepositorySlice(model);
      const slices = [repoSlice];
      const epochCache = new Map();
      const knownEpoch = new Set(model.epochs.map((epoch) => epoch.epoch_id));
      let panes = [{ paneId: 'pane_1', sliceId: repoSlice.id, representation: 'mesh', epochId: null, fieldId: 'four_reality' }];
      const sourceVisits = new Map();
      const experimentVisits = new Map();
      let sourceReplay = null;

      if (restoreState) {
        const savedPanes = restoreState.panes || [];
        const savedSlices = restoreState.slices || [];
        const epochs = new Set([...savedPanes, ...savedSlices].map(({epochId}) => epochId).filter(Boolean));
        await Promise.all([...epochs].map(async (epochId) => {
          if (anchor && !knownEpoch.has(epochId)) throw new Error(`Saved epoch ${epochId} is unavailable.`);
          const detail = await this._readEpoch(key, epochId, model);
          epochCache.set(`${key}:${epochId}`, detail);
        }));

        const seen = new Set([repoSlice.id]);
        for (const snapshot of savedSlices) {
          const slice = snapshot.id === repoSlice.id ? repoSlice : SliceEngine.rehydrateSlice(model, snapshot, { epochCache });
          if (anchor && (slice.id !== snapshot.id || !compareRefs(slice.componentIds, snapshot.componentIds || []) ||
              !compareRefs(slice.edgeKeys, snapshot.edgeKeys || []))) {
            throw new Error('Saved slice cannot be reproduced at the pinned observation.');
          }
          if (!seen.has(slice.id)) {
            seen.add(slice.id);
            slices.push(slice);
          }
        }
        if (savedPanes.length > 0) {
          panes = savedPanes.slice(0, 3).map((pane, idx) => {
            const slice = slices.find(({ id }) => id === pane.sliceId);
            if (slice?.is_hypothetical && slice.epochId &&
                (pane.epochId !== slice.epochId || pane.representation !== 'matrix')) {
              throw new Error('Saved historical experiment pane cannot be reproduced.');
            }
            if (anchor && (!seen.has(pane.sliceId) || !REPRESENTATION_BY_ID[pane.representation] ||
                !SCALAR_FIELD_BY_ID[pane.fieldId])) throw new Error('Saved pane cannot be reproduced.');
            return {
              paneId: pane.paneId || `pane_${idx + 1}`,
              sliceId: seen.has(pane.sliceId) ? pane.sliceId : repoSlice.id,
              representation: REPRESENTATION_BY_ID[pane.representation] ? pane.representation : 'mesh',
              epochId: pane.epochId || null,
              fieldId: SCALAR_FIELD_BY_ID[pane.fieldId] ? pane.fieldId : 'four_reality',
              ...(pane.camera ? { camera: pane.camera } : {}),
              inspectionFrames: restoreInspectionFrames(pane.inspectionFrames),
              ...(pane.comparison && pane.representation === "source" ? {comparison:comparisonAnchor(pane.comparison)} : {}),
            };
          });
        }
        const paneBasis = (pane) => sourceBasis(model, key, pane,
          slices.find(({ id }) => id === pane?.sliceId), epochCache.get(`${key}:${pane?.epochId}`));
        const savedSubject = restoreState.selectedSubject;
        if (savedSubject && (savedSubject.kind === 'file_record' || savedSubject.kind === 'symbol_record')) {
          const pane = panes.find(({ paneId }) => paneId === savedSubject.paneId);
          if (pane?.representation !== 'source') throw new Error('The saved source pane is unavailable.');
          sourceReplay = await this._readSavedSource(model, paneBasis(pane), pane.paneId, savedSubject);
        }
        for (const { paneId, experimentReturn } of savedPanes) {
          if (!experimentReturn) continue;
          const child = panes.find((pane) => pane.paneId === paneId);
          const modelSlice = child && slices.find(({ id }) => id === child.sliceId);
          const parent = panes.find((pane) => pane.paneId === experimentReturn.paneId);
          const basis = paneBasis(parent);
          if (modelSlice?.is_hypothetical && child.epochId === modelSlice.epochId && basis &&
              parent.paneId !== paneId && parent.epochId === child.epochId && basis.revision === experimentReturn.revision &&
              basis.slice.id === experimentReturn.sliceId && modelSlice.recipe.revision === basis.revision) {
            experimentVisits.set(paneId, { modelSliceId: child.sliceId, origin: experimentReturn });
          }
        }
        for (const { paneId, sourceReturn } of savedPanes) {
          if (!sourceReturn) continue;
          const child = panes.find((pane) => pane.paneId === paneId);
          const parent = panes.find((pane) => pane.paneId === sourceReturn.paneId);
          const returnBasis = paneBasis(parent);
          if (child?.representation !== 'source' || !returnBasis || parent.representation === 'source' ||
              returnBasis.revision !== sourceReturn.revision || returnBasis.slice.id !== sourceReturn.sliceId) {
            throw new Error('The saved spatial source return path is unavailable.');
          }
          sourceVisits.set(paneId, {
            parentPaneId: parent.paneId,
            componentId: paneId === sourceReplay?.record.pane_id ? sourceReplay.anchor.componentId : null,
            recordId: sourceReturn.recordId,
            revision: returnBasis.revision,
            sliceId: returnBasis.slice.id,
          });
        }
      }
      if (load !== this._loadSequence) throw new Error('Investigation load was superseded.');

      this.repoKey = key;
      this.scaleMode = 'repo';
      this.model = model;
      this.pinnedRevision = anchor?.revision || '';
      this.epochCache = epochCache;
      this.registry.clear();
      this._layoutCache.clear();
      this._tarjanCache.clear();
      this.sourceCache.clear();
      this.symbolCache.clear();
      this.diffCache.clear();
      this.trackedContextCache.clear();
      this._sourceRevisionFocus.clear();
      this.hoveredSubject = null;
      this.selectedRecord = null;
      this.selectedSubject = null;
      this.prWorkbench = null;
      this.securityLens = null;
      this.inquisitionCockpit = null;
      this.steeringOverview = null;
      this.identityCockpit = null;
      this.warRoomSessions = null;
      this.warRoomActiveSession = null;
      this.scorecardsOverview = null;
      this.scorecardsBriefing = null;
      this.marketplaceCatalog = null;
      this.marketplaceWizard = null;
      this.sandboxOverview = null;
      this.sandboxReport = null;
      this.diligenceRoom = null;
      this.diligenceAirGap = null;
      this.diligencePartnerView = null;
      this.formalStrata = null;
      this.formalPQGraph = null;
      this.formalOutcomes = null;
      this.controlPlaneManifest = null;
      this.controlPlaneDomain = null;
      this.controlPlaneAgentConfig = null;
      this.controlPlaneLastReceipt = null;
      this.slices = slices;
      this.panes = panes;
      this._sourceReplay = sourceReplay;
      this._sourceVisits = sourceVisits;
      this._experimentVisits = experimentVisits;
      if (sourceReplay) {
        const { anchor: saved, source, symbols, revision } = sourceReplay;
        this.sourceCache.set(`${key}:${revision}:${saved.path}:${saved.line}`, source);
        if (symbols) this.symbolCache.set(`${key}:${revision}:${saved.path}`, symbols);
      }
      this.activePaneId = panes.some((p) => p.paneId === restoreState?.activePaneId) ? restoreState.activePaneId : panes[0].paneId;
      if (restoreState?.theme === 'light' || restoreState?.theme === 'dark') this.theme = restoreState.theme;

      this._registerBaseWorkspacePrimitives();
      this.loading = false;
      this.loadingRepoKey = null;

      const headShort = model.headShort || '';
      const sccCount = (model.sccs || []).length;
      const epochCount = (model.epochs || []).length;
      const contribCount = (model.contributions || []).length;
      const taskCount = (model.tasks || []).length;
      if (headShort) {
        this.recordViewUpdate('mesh', sccCount > 0
          ? `Head ${headShort} loaded · ${model.components.length} modules · ${sccCount} cycle${sccCount === 1 ? '' : 's'} detected`
          : `Head ${headShort} loaded · ${model.components.length} modules · acyclic`, {
          kind: sccCount > 0 ? 'attention' : 'sync',
          beacon: sccCount > 0,
          silent: true,
        });
        this.recordViewUpdate('matrix', sccCount > 0
          ? `${model.components.length}x${model.components.length} matrix · ${sccCount} cycle cluster${sccCount === 1 ? '' : 's'} highlighted`
          : `${model.components.length}x${model.components.length} matrix synced at ${headShort}`, {
          kind: sccCount > 0 ? 'attention' : 'sync',
          beacon: false,
          silent: true,
        });
      }
      if (epochCount > 0) {
        const latestEpoch = model.epochs[model.epochs.length - 1];
        const latestMs = Date.parse(latestEpoch?.timestamp || '');
        const isFresh = Number.isFinite(latestMs) && (Date.now() - latestMs) <= 24 * 60 * 60 * 1000;
        this.recordViewUpdate('spacetime', `${epochCount} commit strata synced through ${headShort || 'HEAD'}`, {
          kind: isFresh ? 'live' : 'sync',
          beacon: isFresh,
          silent: true,
        });
      }
      if (taskCount > 0 || contribCount > 0) {
        this.recordViewUpdate('custody', `${contribCount} contributions · ${taskCount} linked task${taskCount === 1 ? '' : 's'} observed`, {
          kind: 'sync',
          beacon: taskCount > 0,
          silent: true,
        });
      }
      this._emit('repo_loaded', { repoKey: key, headShort: model.headShort });

      if (coreState) {
        const hydrationPromise = this._startSecondaryHydration(key, anchor, load, coreState, {
          includeEpochs: !needsPhase1Epochs,
          signal: secondaryAbort?.signal,
        });
        this._secondaryHydrationPromise = hydrationPromise;
        let timer = null;
        await Promise.race([
          hydrationPromise,
          new Promise((resolve) => {
            timer = setTimeout(resolve, 0);
          }),
        ]).finally(() => {
          if (timer !== null) clearTimeout(timer);
        });
      }

      const selected = restoreState?.selectedSubject;
      if (selected) {
        if (sourceReplay) this.registry.register(sourceReplay.record);
        const restored = this.selectSubject(selected.kind, selected.id, selected.paneId);
        if (anchor && (!restored || !compareRefs(restored.subject_refs, selected.subjectRefs || []) ||
            restored.revision_clock.source_rev !== selected.sourceRev ||
            (restored.revision_clock.governance_rev || '') !== (selected.governanceRev || '') ||
            !compareRefs(this._selectionEvidenceRefs(restored), selected.evidenceRefs || []))) {
          this.selectRecord(null);
          throw new Error('The saved subject or its evidence references are unavailable at the pinned observation.');
        }
      }
      return model;
    } catch (err) {
      if (load === this._loadSequence) {
        this.loading = false;
        this.loadingRepoKey = null;
        this.error = String(err);
        this._emit('error', { error: this.error });
      }
      throw err;
    }
  }

  setHover(subject) {
    const prev = this.hoveredSubject;
    if (!subject && !prev) return;
    if (
      subject &&
      prev &&
      subject.kind === prev.kind &&
      subject.id === prev.id &&
      subject.fromPaneId === prev.fromPaneId
    ) {
      return;
    }
    this.hoveredSubject = subject
      ? {
          kind: subject.kind,
          id: subject.id,
          label: subject.label || subject.id,
          fromPaneId: subject.fromPaneId || this.activePaneId,
          primitiveId: subject.primitiveId || null,
        }
      : null;
    this._emit('hover', { hoveredSubject: this.hoveredSubject });
  }

  selectRecord(record) {
    this.selectedRecord = record || null;
    if (record) {
      this.selectedSubject = {
        kind: record.primitive_kind,
        id: record.primitive_kind === 'file_record' || record.primitive_kind === 'symbol_record'
          ? record.primitive_id
          : record.metadata?.shortId ||
          record.metadata?.matrixCellId ||
          record.metadata?.edgeKey ||
          record.metadata?.epochId ||
          record.metadata?.communityId ||
          record.metadata?.filePath ||
          record.primitive_id,
        label: record.title,
      };
    } else {
      this.selectedSubject = null;
    }
    this._emit('select', { selectedRecord: this.selectedRecord, selectedSubject: this.selectedSubject });
  }

  selectSubject(kind, id, paneId = null) {
    if (!id) {
      this.selectRecord(null);
      return null;
    }
    const selectedPaneId = paneId || this.activePaneId;
    const pane = this.getPane(selectedPaneId);
    const slice = pane && this.getSlice(pane.sliceId);
    if (kind === 'hypothetical_cut' && slice?.is_hypothetical && slice.epochId &&
        id === `hypothetical_cut:${this.repoKey}:${slice.id}`) {
      return this._selectHistoricalExperiment(pane, slice);
    }
    if (pane?.epochId && pane.representation === 'matrix' && (kind === 'component_node' || kind === 'matrix_cell')) {
      const record = this.historicalMatrixRecord(selectedPaneId, kind, id);
      if (record) this.selectRecord(record);
      return record;
    }
    const existing = this.registry.resolveBySubject(kind, id, selectedPaneId);
    const historical = this.getPaneHistoricalDependencies(selectedPaneId);
    const existingEdge = existing?.metadata?.edgeKey;
    if (existing && (!historical || !existingEdge ||
        (existing.revision_clock?.source_rev === historical.revision &&
          historical.edges.some((edge) => edge.key === existingEdge)))) {
      this.selectRecord(existing);
      return existing;
    }
    const synthesized = this._synthesizeInspectableRecord(kind, id, paneId || this.activePaneId);
    if (synthesized) {
      const pickId = this.registry.register(synthesized);
      const rec = this.registry.resolve(pickId);
      this.selectRecord(rec);
      return rec;
    }
    return null;
  }

  _synthesizeInspectableRecord(kind, id, paneId) {
    if (!this.model) return null;
    const m = this.model;
    const pane = this.getPane(paneId) || this.getActivePane();
    const repr = pane?.representation || 'mesh';

    if (kind === 'component_node' || m.compById.has(id)) {
      const c = m.compById.get(stripCanonicalPrefix(id));
      if (!c) return null;
      return {
        primitive_id: `component_node:${m.repoKey}:${c.shortId}`,
        primitive_kind: 'component_node',
        title: c.shortId,
        subtitle: `${c.layer} | ${c.fileCount} files`,
        subject_refs: [
          `component:${c.shortId}`,
          `repo:${m.repository}`,
          `rev:${m.headShort}`,
          ...c.linkedTasks.map((t) => `task:${t}`),
        ],
        revision_clock: {
          source_rev: m.headSha,
          governance_rev: c.binding?.revision_sha || null,
          source_clock: c.lastTouchedClock || m.extractedAt,
          governance_clock: c.binding ? m.extractedAt : null,
        },
        derivation: {
          formula_or_method: 'Canonical codebase component at HEAD with spectral L_sym + Condensation-DAG embedding',
          parameters: { ca: c.ca, ce: c.ce, instability: c.instability, cb_dir: c.cb_dir },
          is_computed_representation: false,
        },
        epistemic_class: c.fourRealityPosture,
        coverage_and_limits:
          'Static module boundary from committed Git tree; static metrics do not establish runtime behavior.',
        summary_facts: [
          `Files: ${c.fileCount} | Size: ${(c.sourceBytes / 1024).toFixed(1)} KB | Layer: ${c.layer}`,
          `Coupling: Ca=${c.ca}, Ce=${c.ce}, I=${c.instability === null ? 'n/a' : c.instability.toFixed(2)}, C_B=${c.cb_dir.toFixed(4)}`,
          `Posture: ${c.fourRealityPosture} | SCC: ${c.inScc ? c.sccMembers.join(', ') : 'acyclic'}`,
        ],
        representation: repr,
        pane_id: paneId,
        drilldown_available: { isolate_neighborhood: true, open_source: true, amnion: true },
        metadata: { shortId: c.shortId, componentId: c.shortId, communityId: c.communityId },
      };
    }

    if (kind === 'dependency_edge' || kind === 'scc_cycle' || kind === 'sdp_violation' || m.edgeByKey.has(id)) {
      if (this.getPane(paneId)?.epochId) {
        const graph = this.getPaneHistoricalDependencies(paneId);
        return this.historicalDependencyRecord(paneId, graph?.edges.find((edge) => edge.key === id), graph);
      }
      const e = m.edgeByKey.get(id) || m.edges.find((x) => `${x.from}->${x.to}` === id);
      if (!e) return null;
      const pKind = e.isSccEdge ? 'scc_cycle' : e.isSdpViolation ? 'sdp_violation' : 'dependency_edge';
      return {
        primitive_id: `${pKind}:${m.repoKey}:${e.key}`,
        primitive_kind: pKind,
        title: `${e.from} -> ${e.to}`,
        subtitle: `${e.edgeKind} (w=${e.weight})`,
        subject_refs: [
          `edge:${e.key}`,
          `component:${e.from}`,
          `component:${e.to}`,
          `rev:${m.headShort}`,
        ],
        revision_clock: {
          source_rev: m.headSha,
          governance_rev: null,
          source_clock: m.extractedAt,
          governance_clock: null,
        },
        derivation: {
          formula_or_method: e.isSccEdge
            ? 'Tarjan Strongly Connected Component mutual cycle edge'
            : e.isSdpViolation
              ? 'Stable Dependencies Principle violation: delta_I = I(to) - I(from) > 0'
              : `Static ${e.edgeKind} reference from live corpus.mesh.edges`,
          parameters: { weight: e.weight, delta_i: e.deltaI, is_scc: e.isSccEdge },
          is_computed_representation: false,
        },
        epistemic_class: 'observed_unproven',
        coverage_and_limits:
          'Static dependency edge only; does not measure runtime invocation rate. Counterfactual severing is strictly hypothetical.',
        summary_facts: [
          `Direction: ${e.from} -> ${e.to} (${e.edgeKind}, basis=${e.basis})`,
          `Tarjan SCC: ${e.isSccEdge ? 'YES (mutual cycle)' : 'no'} | SDP violation: ${e.isSdpViolation ? `YES (+${(e.deltaI || 0).toFixed(3)})` : 'no'}`,
          `Evidence refs: ${e.evidenceRefs.length > 0 ? e.evidenceRefs.slice(0, 2).join('; ') : 'static graph edge'}`,
        ],
        representation: repr,
        pane_id: paneId,
        drilldown_available: { simulate_sever: true, amnion: true },
        metadata: { edgeKey: e.key, from: e.from, to: e.to, isScc: e.isSccEdge, isSdp: e.isSdpViolation },
      };
    }

    if (kind === 'formation_domain' || m.communityById.has(id)) {
      const cm = m.communityById.get(id);
      if (!cm) return null;
      return {
        primitive_id: `formation_domain:${m.repoKey}:${cm.id}`,
        primitive_kind: 'formation_domain',
        title: `Formation: ${cm.label}`,
        subtitle: `${cm.memberCount} components | ${cm.totalFiles} files`,
        subject_refs: [
          `formation:${cm.id}`,
          `repo:${m.repository}`,
          ...cm.componentIds.slice(0, 8).map((cid) => `component:${cid}`),
        ],
        revision_clock: {
          source_rev: m.headSha,
          governance_rev: null,
          source_clock: m.extractedAt,
          governance_clock: null,
        },
        derivation: {
          formula_or_method: 'Modularity community partition coalesced with architectural layer affinity',
          parameters: { member_count: cm.memberCount, layer: cm.layer },
          is_computed_representation: true,
        },
        epistemic_class: 'computed_structural_representation',
        coverage_and_limits:
          'Computed topological aggregate over recorded components; interpolated boundary does not represent unobserved files.',
        summary_facts: [
          `Members: ${cm.memberCount} components (${cm.totalFiles} files, ${(cm.totalBytes / 1024).toFixed(1)} KB)`,
          `Governance-bound members: ${cm.governedCount} | SCC members: ${cm.sccMemberCount}`,
          `Representative: ${cm.componentIds.slice(0, 4).join(', ')}`,
        ],
        representation: repr,
        pane_id: paneId,
        drilldown_available: { isolate_community: true, amnion: true },
        metadata: { communityId: cm.id },
      };
    }

    if (kind === 'epoch_stratum') {
      const ep = m.epochs.find((x) => x.epoch_id === id);
      if (!ep) return null;
      return {
        primitive_id: `epoch_stratum:${m.repoKey}:${ep.epoch_id}`,
        primitive_kind: 'epoch_stratum',
        title: ep.label,
        subtitle: `${ep.from_short}..${ep.to_short} (${ep.commit_count} commits)`,
        subject_refs: [
          `epoch:${ep.epoch_id}`,
          `commit:${ep.from_short}`,
          `commit:${ep.to_short}`,
        ],
        revision_clock: {
          source_rev: ep.to_sha,
          governance_rev: null,
          source_clock: ep.date_end,
          governance_clock: null,
        },
        derivation: {
          formula_or_method: 'Full-history chronological partition from Decapod Genesis Anchor to HEAD',
          parameters: { commit_count: ep.commit_count, checkpoints: ep.checkpoint_count },
          is_computed_representation: false,
        },
        epistemic_class: ep.epistemic_class === 'unlinked_observed' ? 'unlinked_observed' : 'historical_epoch_stratum',
        coverage_and_limits:
          'Chronological epoch stratum; click to resolve exact git ls-tree architectural transformation on demand.',
        summary_facts: [
          `Span: ${ep.source_clock_span} (${ep.from_short}..${ep.to_short})`,
          `Commits: ${ep.commit_count} (checkpoint trailers=${ep.checkpoint_count}, pr_linked=${ep.pr_linked_count}, unlinked=${ep.unlinked_count})`,
          `Headline: ${ep.headline}`,
        ],
        representation: repr,
        pane_id: paneId,
        drilldown_available: { resolve_epoch: true, amnion: true },
        metadata: { epochId: ep.epoch_id },
      };
    }

    return null;
  }

  addSlice(slice, { openInActivePane = true, openInComparePane = false, representation = null, epochId = undefined } = {}) {
    if (!slice) return null;
    const idx = this.slices.findIndex((s) => s.id === slice.id);
    if (idx >= 0) {
      this.slices = [...this.slices.slice(0, idx), slice, ...this.slices.slice(idx + 1)];
    } else {
      this.slices = [...this.slices, slice];
    }

    if (openInComparePane) {
      this.hoveredSubject = null;
      this.splitCompare({
        sliceId: slice.id,
        representation: representation || this.getActivePane()?.representation || 'mesh',
        epochId: epochId !== undefined ? epochId : this.getActivePane()?.epochId ?? null,
      });
    } else if (openInActivePane) {
      this.hoveredSubject = null;
      const ap = this.getActivePane();
      if (ap) {
        if (ap.sliceId !== slice.id) this._experimentVisits.delete(ap.paneId);
        ap.sliceId = slice.id;
        if (representation && REPRESENTATION_BY_ID[representation]) {
          ap.representation = representation;
        }
        if (epochId !== undefined) {
          ap.epochId = epochId;
        }
      }
      this._emit('slice_added', { slice, paneId: this.activePaneId });
    } else {
      this._emit('slice_added', { slice });
    }
    return slice;
  }

  removeSlice(sliceId) {
    if (sliceId === 'slice_repo') return false;
    const before = this.slices.length;
    this.slices = this.slices.filter((s) => s.id !== sliceId);
    if (this.slices.length === before) return false;
    for (const p of this.panes) {
      if (p.sliceId === sliceId) {
        this._experimentVisits.delete(p.paneId);
        p.sliceId = 'slice_repo';
      }
    }
    this._emit('slice_removed', { sliceId });
    return true;
  }

  reintegrate(representation = null) {
    const primary = this.panes[0] || {
      paneId: 'pane_1',
      sliceId: 'slice_repo',
      representation: 'mesh',
      epochId: null,
      fieldId: 'four_reality',
    };
    const nextPane = {
      ...primary,
      paneId: 'pane_1',
      sliceId: 'slice_repo',
      epochId: null,
      representation:
        representation && REPRESENTATION_BY_ID[representation]
          ? representation
          : primary.representation || 'mesh',
    };
    for (const p of this.panes.slice(1)) {
      this.registry.clearPane(p.paneId);
    }
    this.panes = [nextPane];
    this._sourceVisits.clear();
    this._experimentVisits.clear();
    this.activePaneId = 'pane_1';
    this.hoveredSubject = null;
    this._emit('reintegrated', { paneId: 'pane_1' });
  }

  setActivePane(paneId) {
    if (!this.panes.some((p) => p.paneId === paneId)) return;
    if (this.activePaneId === paneId) return;
    this.activePaneId = paneId;
    this._emit('pane_activated', { paneId });
  }

  setPaneRepresentation(paneId, repr) {
    if (!REPRESENTATION_BY_ID[repr]) return;
    const pane = this.getPane(paneId || this.activePaneId);
    if (!pane) return;
    const slice = this.getSlice(pane.sliceId);
    if (slice?.is_hypothetical && slice.epochId && repr !== 'matrix') return;
    if (repr !== 'source') this._sourceVisits.delete(pane.paneId);
    pane.representation = repr;
    this._emit('pane_updated', { paneId: pane.paneId, field: 'representation', value: repr });
  }

  setPaneSlice(paneId, sliceId) {
    const pane = this.getPane(paneId || this.activePaneId);
    const target = this.slices.find((s) => s.id === sliceId);
    if (!pane || !target) return;
    if (target.is_hypothetical && target.epochId) {
      this._epochRequests.get(pane)?.abort();
      this._epochRequests.delete(pane);
      pane.epochId = target.epochId;
      pane.representation = 'matrix';
    }
    if (this.selectedRecord?.pane_id === pane.paneId &&
        this.getSlice(pane.sliceId)?.is_hypothetical) this.selectRecord(null);
    if (pane.sliceId !== sliceId) this._experimentVisits.delete(pane.paneId);
    pane.sliceId = sliceId;
    this.hoveredSubject = null;
    this._emit('pane_updated', { paneId: pane.paneId, field: 'sliceId', value: sliceId });
  }

  setPaneField(paneId, fieldId) {
    if (!SCALAR_FIELD_BY_ID[fieldId]) return;
    const pane = this.getPane(paneId || this.activePaneId);
    if (!pane) return;
    pane.fieldId = fieldId;
    this._emit('pane_updated', { paneId: pane.paneId, field: 'fieldId', value: fieldId });
  }

  async _readEpoch(repoKey, epochId, model, signal) {
    const fetchDetail = this._adapterMethod('fetchEpochDetail');
    if (!fetchDetail) throw new Error(this._capabilityError('epoch_detail').error);
    const expected = model.epochs.find((epoch) => epoch.epoch_id === epochId)
      || (model.historyEpochs?.retained_observations || []).find((obs) => obs.epoch_id === epochId);
    const pinnedHead = model.headSha;
    const detail = await fetchDetail({ repoId: repoKey, epochId, pinnedHead, signal });
    const revision = detail?.architecture_transformation?.revision_sha;
    const expectedSha = expected?.to_sha || expected?.sha;
    if (!expected || !detail || detail.error || detail.epoch_id !== epochId ||
        revision !== expectedSha || !FULL_SHA.test(revision ?? '')) {
      throw new Error(`Epoch ${epochId} is unavailable at the pinned revision.`);
    }
    if (expected.tree_sha != null && expected.tree_sha !== detail.tree_sha) {
      throw new Error(`Epoch ${epochId} has a conflicting tree identity.`);
    }
    const historicalDependencies = await this._readHistoricalDependencies(repoKey, model, revision, detail.tree_sha, signal);
    return { ...detail, historicalDependencies };
  }

  async _readHistoricalDependencies(repoKey, model, revision, tree, signal) {
    const unavailable = { status: 'unavailable', revision, edges: [] };
    const fetchMesh = this._adapterMethod('fetchCodebaseMesh');
    if (signal?.aborted || !fetchMesh || !FULL_SHA.test(model.headSha ?? '')) return unavailable;
    let mesh;
    try {
      mesh = await fetchMesh({ repoId: repoKey, rev: revision, pinnedHead: model.headSha, signal });
    } catch {
      return unavailable;
    }
    const graph = exactDependencyGraph(mesh, model.repository, model.repoScope, revision, tree);
    if (graph.status === 'observed') graph.snapshot = normalizeCorpus({
      repo_key:repoKey, repository:model.repository, head_sha:revision, mesh,
    });
    return graph;
  }

  async setPaneEpoch(paneId, epochId) {
    const pane = this.getPane(paneId || this.activePaneId);
    if (!pane) return null;
    const slice = this.getSlice(pane.sliceId);
    if (slice?.is_hypothetical && slice.epochId && epochId !== slice.epochId) return null;
    this._epochRequests.get(pane)?.abort();
    this._epochRequests.delete(pane);
    delete pane.comparison;
    pane.epochId = epochId || null;
    const selectedKind = this.selectedRecord?.primitive_kind;
    if (this.selectedRecord?.pane_id === pane.paneId &&
        (['dependency_edge', 'dependency_bundle', 'scc_cycle', 'sdp_violation', 'matrix_cell', 'hypothetical_cut']
          .includes(selectedKind) || (pane.representation === 'matrix' && selectedKind === 'component_node'))) {
      this.selectRecord(null);
    }
    if (!epochId) {
      this._emit('pane_updated', { paneId: pane.paneId, field: 'epochId', value: null });
      return null;
    }

    const repoKey = this.repoKey;
    const model = this.model;
    const load = this._loadSequence;
    const cacheKey = `${repoKey}:${epochId}`;
    const cached = this.epochCache.get(cacheKey);
    if (cached?.historicalDependencies?.status === 'observed') {
      this.recordViewUpdate(pane.representation || 'spacetime', `Viewing historical epoch ${epochId}`, { kind: 'epoch', beacon: true, silent: true });
      this._emit('epoch_loaded', { paneId: pane.paneId, epochId, detail: cached });
      return cached;
    }
    if (!model || this.loading) return null;

    const controller = new AbortController();
    this._epochRequests.set(pane, controller);
    this._emit('epoch_loading', { paneId: pane.paneId, epochId });
    let detail = null;
    try {
      detail = await this._readEpoch(repoKey, epochId, model, controller.signal);
    } catch {

    }
    const latest = this._epochRequests.get(pane) === controller;
    if (latest) this._epochRequests.delete(pane);
    if (!latest || load !== this._loadSequence || model !== this.model || repoKey !== this.repoKey ||
        pane !== this.getPane(pane.paneId) || pane.epochId !== epochId) return null;

    if (detail) this._putBoundedCache(this.epochCache, 'epochCache', cacheKey, detail);
    this._emit(detail ? 'epoch_loaded' : 'epoch_unavailable', { paneId: pane.paneId, epochId, detail });
    return detail;
  }

  splitCompare({ sliceId = null, representation = null, epochId = undefined, fieldId = null } = {}) {
    const p1 = this.panes[0];
    const targetSlice = sliceId && this.slices.some((s) => s.id === sliceId)
      ? sliceId
      : p1?.sliceId || 'slice_repo';
    const slice = this.getSlice(targetSlice);
    const historicalExperiment = slice?.is_hypothetical && slice.epochId;
    const defaultRepr = p1?.representation === 'mesh' ? 'matrix' : 'mesh';
    const targetRepr = historicalExperiment ? 'matrix' : (REPRESENTATION_BY_ID[representation] ? representation : defaultRepr);
    const targetField = fieldId && SCALAR_FIELD_BY_ID[fieldId] ? fieldId : p1?.fieldId || 'four_reality';
    const targetEpoch = historicalExperiment || (epochId !== undefined ? epochId : p1?.epochId ?? null);

    if (this.panes.length >= 2) {
      const p2 = this.panes[1];
      if (p2.sliceId !== targetSlice) this._experimentVisits.delete(p2.paneId);
      p2.sliceId = targetSlice;
      p2.representation = targetRepr;
      p2.fieldId = targetField;
      p2.epochId = targetEpoch;
      this.activePaneId = p2.paneId;
    } else {
      const p2 = {
        paneId: 'pane_2',
        sliceId: targetSlice,
        representation: targetRepr,
        epochId: targetEpoch,
        fieldId: targetField,
      };
      this.panes = [...this.panes, p2];
      this.activePaneId = 'pane_2';
    }
    this._emit('pane_split', { paneId: 'pane_2' });
    return this.getPane('pane_2');
  }

  closePane(paneId) {
    if (this.panes.length <= 1) return false;
    const idx = this.panes.findIndex((p) => p.paneId === paneId);
    if (idx < 0) return false;
    const visit = this.getSourceVisit(paneId);
    const closing = this.panes[idx];
    const closingSlice = this.getSlice(closing.sliceId);
    const origin = this._exactExperimentOrigin(closing);
    this._sourceVisits.delete(paneId);
    this._experimentVisits.delete(paneId);
    this.registry.clearPane(paneId);
    this.panes = this.panes.filter((p) => p.paneId !== paneId);
    const wasActive = this.activePaneId === paneId;
    if (wasActive) {
      this.activePaneId = this.getPane(visit?.parentPaneId || origin?.paneId)?.paneId || this.panes[0].paneId;
    }
    this._emit('pane_closed', { paneId });
    if (visit && wasActive) {
      const basis = this.getPaneSourceBasis(visit.parentPaneId);
      const original = this.registry.resolveById(visit.recordId);
      const exact = basis?.slice.id === visit.sliceId && basis.revision === visit.revision &&
        original?.pane_id === visit.parentPaneId && original.revision_clock?.source_rev === visit.revision;
      this.selectRecord(exact ? original : null);
    } else if (wasActive && closingSlice?.is_hypothetical && closingSlice.epochId) {
      this.selectRecord(origin ? this._resolveExperimentOrigin(origin) : null);
    }
    return true;
  }

  async runCounterfactual(paneId, cutEdges, { openInComparePane = true, representation = null, expectedRevision = null } = {}) {
    const model = this.model;
    const repoKey = this.repoKey;
    const pane = paneId ? this.getPane(paneId) : this.getActivePane();
    const parentSlice = pane ? this.getSlice(pane.sliceId) : null;
    const epochId = pane?.epochId || null;
    if (this.loading || !model || model.repoKey !== repoKey || !pane || !parentSlice) {
      throw new Error('The workspace graph is unavailable.');
    }
    const revision = epochId ? this.getEpochDetail(epochId)?.architecture_transformation?.revision_sha : model.headSha;
    if (!/^(?:[a-f0-9]{40}|[a-f0-9]{64})$/.test(revision ?? '')) {
      throw new Error('The exact dependency topology for this historical pane is unavailable.');
    }
    if (expectedRevision && expectedRevision !== revision) {
      throw new Error('The selected relationship belongs to a different revision.');
    }
    const cleanCuts = (Array.isArray(cutEdges) ? cutEdges : [])
      .map((ce) => ({
        from: stripCanonicalPrefix(ce.from),
        to: stripCanonicalPrefix(ce.to),
        edgeKey: ce.edgeKey || null,
      }))
      .filter((ce) => ce.from && ce.to);

    if (cleanCuts.length === 0) {
      throw new Error('runCounterfactual requires at least one edge { from, to }');
    }

    if (epochId) {
      if (parentSlice.is_hypothetical) throw new Error('Select the observed historical pane to start another experiment.');
      const slice = historicalCounterfactualSlice(model, this.getEpochDetail(epochId), parentSlice, cleanCuts, epochId, revision);
      const existing = this.panes.find((entry) => entry.sliceId === slice.id);
      const paneId = existing?.paneId || ['pane_1', 'pane_2', 'pane_3'].find((id) => !this.getPane(id));
      if (!paneId) throw new Error('Close a pane to compare the historical experiment.');
      if (!existing) {
        const record = this.selectedRecord;
        const subject = this.selectedSubject;
        const origin = { paneId: pane.paneId, sliceId: parentSlice.id, revision };
        if (record?.pane_id === pane.paneId && record.revision_clock?.source_rev === revision &&
            record.representation === pane.representation && subject?.id && EXPERIMENT_ORIGIN_KINDS.has(record.primitive_kind)) {
          Object.assign(origin, { recordId: record.primitive_id, subjectKind: record.primitive_kind, subjectId: subject.id });
        }
        this.addSlice(slice, { openInActivePane: false });
        this.panes = [...this.panes, { paneId, sliceId: slice.id, representation: 'matrix', epochId, fieldId: pane.fieldId }];
        this._experimentVisits.set(paneId, { modelSliceId: slice.id, origin });
        this.activePaneId = paneId;
        this._emit('pane_split', { paneId });
      } else {
        this.setActivePane(paneId);
      }
      this._selectHistoricalExperiment(this.getPane(paneId), slice);
      return { slice, result: slice.counterfactual };
    }

    const componentIds = new Set(parentSlice.componentIds);
    const visibleEdges = model.edges.filter((edge) => edge.isCodeEdge &&
      componentIds.has(edge.from) && componentIds.has(edge.to));
    if (cleanCuts.some((cut) => !visibleEdges.some((edge) => edge.from === cut.from && edge.to === cut.to &&
        (!cut.edgeKey || edge.key === cut.edgeKey)))) {
      throw new Error('An observed code dependency between the selected endpoints is unavailable.');
    }
    const perturbation =
      cleanCuts.length === 1
        ? { op: 'omit_edge', from: cleanCuts[0].from, to: cleanCuts[0].to, stratum: 'code_graph' }
        : {
            op: 'sever_cut_set',
            edges: cleanCuts.map(({ from, to }) => ({ from, to })),
            stratum: 'code_graph',
          };

    let cfResult;
    try {
      const evaluate = this._adapterMethod('runCounterfactual') || this._adapterMethod('evaluateCounterfactual');
      if (!evaluate) throw new Error('host_counterfactual_unavailable');
      const raw = await evaluate({ repoId: repoKey, rev: revision, pinnedHead: revision, perturbation });
      if (!raw || raw.error || raw.rev !== revision || raw.mutates_repository !== false) {
        throw new Error('host_counterfactual_revision_unverified');
      }
      cfResult = normalizeCounterfactualResponse(raw, cleanCuts);
    } catch {
      cfResult = evaluateLocalCounterfactual(model, cleanCuts);
    }
    if (this.loading || this.model !== model || this.repoKey !== repoKey || this.getPane(pane.paneId) !== pane ||
        this.getSlice(pane.sliceId) !== parentSlice || (pane.epochId || null) !== epochId) {
      throw new Error('The workspace changed while the experiment was being evaluated.');
    }
    const cfSlice = SliceEngine.createCounterfactualSlice(model, parentSlice, cleanCuts, cfResult);

    this.addSlice(cfSlice, {
      openInActivePane: !openInComparePane,
      openInComparePane,
      representation: representation || pane?.representation || 'mesh',
    });

    const targetPaneId = openInComparePane ? 'pane_2' : (pane?.paneId || this.activePaneId);
    const cutLabel = cleanCuts.map((c) => `${c.from} -> ${c.to}`).join(', ');
    const pickId = this.registry.register({
      primitive_id: `hypothetical_cut:${repoKey}:${cfSlice.id}`,
      primitive_kind: 'hypothetical_cut',
      title: `Hypothetical Cut: ${cutLabel}`,
      subtitle: `HYPOTHETICAL · DOES NOT MUTATE REPO (${cfResult.evaluator})`,
      subject_refs: [
        `repo:${model.repository}`,
        `rev:${revision}`,
        ...cleanCuts.map((c) => `hypothetical_cut:${c.from}->${c.to}`),
      ],
      revision_clock: {
        source_rev: revision,
        governance_rev: null,
        source_clock: model.extractedAt,
        governance_clock: null,
      },
      derivation: {
        formula_or_method: `Strictly subtractive counterfactual (${perturbation.op}) via ${cfResult.evaluator}`,
        parameters: {
          perturbation,
          delta_beta1: cfResult.delta_beta1,
          delta_scc_count: cfResult.delta_scc_count,
          delta_sdp_count: cfResult.delta_sdp_count,
        },
        is_computed_representation: true,
      },
      epistemic_class: 'hypothetical_structural_perturbation_copy',
      coverage_and_limits:
        'HYPOTHETICAL · DOES NOT MUTATE REPO. Evaluates static structural graph delta only; implies no runtime causality or governance approval.',
      summary_facts: [
        `Severed: ${cutLabel} (mutates_repository=false)`,
        `Delta: dBeta1=${cfResult.delta_beta1}, dSCC=${cfResult.delta_scc_count}, dSDP=${cfResult.delta_sdp_count}`,
        `Affected modules: ${cfResult.affected_modules.length} | Evaluator: ${cfResult.evaluator}`,
      ],
      representation: representation || pane?.representation || 'mesh',
      pane_id: targetPaneId,
      metadata: {
        sliceId: cfSlice.id,
        cutEdges: cleanCuts,
        mutates_repository: false,
        counterfactual: cfResult,
      },
    });
    this.selectRecord(this.registry.resolve(pickId));
    this._emit('counterfactual_evaluated', { slice: cfSlice, result: cfResult });
    return { slice: cfSlice, result: cfResult };
  }

  getHistoricalExperimentComparisons(paneId) {
    const pane = this.getPane(paneId);
    const slice = pane && this.getSlice(pane.sliceId);
    if (this.loading || !slice?.is_hypothetical || !slice.epochId || pane.epochId !== slice.epochId) return [];

    const baseline = historicalSliceGraph(this.model, this.getEpochDetail(slice.epochId), slice);
    if (baseline.status !== 'observed' || baseline.revision !== slice.recipe.revision) return [];
    const modeledKeys = new Set(slice.edgeKeys);

    return this.panes.flatMap((peer) => {
      if (peer.paneId === paneId) return [];
      const peerSlice = this.getSlice(peer.sliceId);
      if (peerSlice?.is_hypothetical) return [];

      const detail = this.getEpochDetail(peer.epochId);
      const revision = peer.epochId
        ? this.model.epochs.find(({ epoch_id }) => epoch_id === peer.epochId)?.to_sha
        : this.model.headSha;
      if (!FULL_SHA.test(revision || '') || revision === baseline.revision) return [];
      const target = { paneId: peer.paneId, revision };
      if (this._epochRequests.has(peer)) return [{ ...target, status: 'loading' }];

      const observed = peer.epochId
        ? historicalSliceGraph(this.model, detail, peerSlice)
        : this.model.headDependencies;
      if (observed.status !== 'observed' || observed.revision !== revision) {
        return [{ ...target, status: 'unavailable' }];
      }

      const peerComponents = new Set(observed.componentIds || peerSlice.componentIds);
      const common = new Set(baseline.componentIds.filter((id) =>
        peerComponents.has(id) && observed.identities.get(id) === baseline.identities.get(id)));
      const inScope = (edge) => common.has(edge.from) && common.has(edge.to);
      const predicted = new Map(baseline.edges.filter((edge) => modeledKeys.has(edge.key) && inScope(edge))
        .map((edge) => [edge.key, edge]));
      const actual = new Map(observed.edges.filter(inScope).map((edge) => [edge.key, edge]));
      const actualPairs = new Set([...actual.values()].map(({ from, to }) => JSON.stringify([from, to])));
      return [{
        ...target,
        status: 'observed',
        matchedComponents: common.size,
        modeledComponentsOutsideComparison: slice.componentIds.filter((id) => !common.has(id)),
        expectedOnly: [...predicted.values()].filter((edge) => !actual.has(edge.key)).sort((a, b) => cmpAscii(a.key, b.key)),
        observedOnly: [...actual.values()].filter((edge) => !predicted.has(edge.key)).sort((a, b) => cmpAscii(a.key, b.key)),
        matchingEdges: [...predicted.keys()].filter((key) => actual.has(key)).length,
        cuts: slice.cutEdges.map(({ from, to }) => ({
          from,
          to,
          importStatus: !common.has(from) || !common.has(to) ? 'unresolved'
            : actual.has(makeEdgeKey(from,to,'import')) ? 'present' : 'absent',
          status: !common.has(from) || !common.has(to)
            ? 'unresolved'
            : actualPairs.has(JSON.stringify([from, to])) ? 'present' : 'absent',
        })),
      }];
    });
  }

  _exactExperimentOrigin(pane) {
    const visit = this._experimentVisits.get(pane.paneId);
    const slice = this.getSlice(pane.sliceId);
    if (visit?.modelSliceId !== pane.sliceId || !slice?.is_hypothetical || !slice.epochId) return null;
    const { origin } = visit;
    const parent = this.getPaneSourceBasis(origin.paneId);
    return parent?.revision === origin.revision && parent.epochId === pane.epochId && parent.slice.id === origin.sliceId
      ? origin
      : null;
  }

  _resolveExperimentOrigin(origin) {
    if (!origin.recordId) return null;
    const parent = this.getPane(origin.paneId);
    let record;
    if (parent.representation === 'matrix') {
      record = this.historicalMatrixRecord(parent.paneId, origin.subjectKind, origin.subjectId);
    } else if (origin.subjectKind === 'dependency_edge' || origin.subjectKind === 'scc_cycle') {
      const graph = this.getPaneHistoricalDependencies(parent.paneId);
      const edge = graph?.edges.find(({ key }) => key === origin.subjectId);
      record = edge && this.historicalDependencyRecord(parent.paneId, edge, graph);
    } else {
      record = this.registry.resolveById(origin.recordId);
    }
    return record?.primitive_id === origin.recordId && record.primitive_kind === origin.subjectKind &&
      record.pane_id === parent.paneId && record.representation === parent.representation &&
      record.revision_clock?.source_rev === origin.revision ? record : null;
  }

  _selectHistoricalExperiment(pane, slice) {
    const result = slice.counterfactual;
    const revision = slice.recipe.revision;
    const operands = slice.cutEdges.map(({ from, to }) => `${from} -> ${to}`);
    const pick = this.registry.register({
      primitive_id: `hypothetical_cut:${this.repoKey}:${slice.id}`,
      primitive_kind: 'hypothetical_cut',
      pane_id: pane.paneId,
      representation: 'matrix',
      title: `Hypothetical Cut: ${operands.join(', ')}`,
      subject_refs: [`repo:${this.model.repository}`, `rev:${revision}`, ...operands.map((edge) => `hypothetical_cut:${edge}`)],
      revision_clock: { source_rev: revision, governance_rev: null },
      derivation: { formula_or_method: 'Static topology of the observed historical slice after removing the selected dependency', is_computed_representation: true },
      epistemic_class: 'hypothetical_structural_perturbation_copy',
      coverage_and_limits: result.disclosure,
      summary_facts: [
        `Modeled revision: ${revision.slice(0, 12)}`,
        `Directed links: ${result.before.e_dir} → ${result.after.e_dir}`,
        `Cycle groups: ${result.before.scc_count} → ${result.after.scc_count}`,
        `Affected modules: ${result.affected_modules.join(', ')}`,
      ],
      metadata: { sliceId: slice.id, cutEdges: slice.cutEdges, mutates_repository: false, counterfactual: result },
    });
    const record = this.registry.resolve(pick);
    this.selectRecord(record);
    return record;
  }

  discardCounterfactual(sliceId) {
    const slice = this.slices.find((entry) => entry.id === sliceId);
    if (!slice?.is_hypothetical) return false;
    if (slice.epochId) {
      for (const pane of this.panes.filter((entry) => entry.sliceId === sliceId)) this.closePane(pane.paneId);
    }
    this.removeSlice(sliceId);
    if (this.selectedRecord?.metadata?.sliceId === sliceId) this.selectRecord(null);
    return true;
  }

  openSourceVisit(record) {
    const parent = this.getPane(record?.pane_id);
    const basis = this.getPaneSourceBasis(parent?.paneId);
    const componentId = record?.metadata?.shortId || record?.metadata?.componentId;
    if (!basis || !componentId || !basis.slice.componentIds.includes(componentId) ||
        record.revision_clock?.source_rev !== basis.revision) {
      return { error: 'The selected component is unavailable at the observed revision.' };
    }
    if (parent.representation === 'source') return { paneId: parent.paneId, componentId };
    const paneId = ['pane_1', 'pane_2', 'pane_3'].find((id) => !this.getPane(id));
    if (!paneId) return { error: 'Close a pane to open source alongside the current view.' };
    this._sourceVisits.set(paneId, {
      parentPaneId: parent.paneId,
      componentId,
      recordId: record.primitive_id,
      revision: basis.revision,
      sliceId: basis.slice.id,
    });
    this.panes = [...this.panes, {
      paneId,
      sliceId: parent.sliceId,
      epochId: parent.epochId,
      fieldId: parent.fieldId,
      representation: 'source',
    }];
    this.activePaneId = paneId;
    this._emit('pane_split', { paneId });
    return { paneId, componentId, visit: true };
  }

  getSourceVisit(paneId) {
    if (this.getPane(paneId)?.representation !== 'source') return null;
    return this._sourceVisits.get(paneId) || null;
  }

  openSourceRevision({ rev = '', branch = '', path = '', line = 1, parentSha = '', fromPaneId = null, mode = '' } = {}) {
    if (!this.model) return { error: 'No repository loaded.' };
    const cleanRev = String(rev || '').trim();
    const cleanBranch = String(branch || '').trim();
    const cleanPath = String(path || '').trim();
    const cleanParent = String(parentSha || '').trim();
    const cleanLine = Math.max(1, Number(line) || 1);
    const originPane = this.getPane(fromPaneId || this.activePaneId) || this.panes[0];
    if (!originPane) return { error: 'No active workspace pane.' };

    const existingSource = this.panes.find((p) => p.representation === 'source');
    let targetPaneId = existingSource?.paneId || null;
    let openedNew = false;

    if (!targetPaneId) {
      const freeId = ['pane_1', 'pane_2', 'pane_3'].find((id) => !this.getPane(id));
      if (freeId) {
        targetPaneId = freeId;
        this.panes = [...this.panes, {
          paneId: freeId,
          sliceId: originPane.sliceId,
          epochId: originPane.epochId,
          fieldId: originPane.fieldId,
          representation: 'source',
        }];
        openedNew = true;
      } else {
        targetPaneId = originPane.paneId;
        this.setPaneRepresentation(targetPaneId, 'source');
      }
    }

    const focus = {
      rev: cleanRev || this.getPaneSourceBasis(targetPaneId)?.revision || this.model.headSha || '',
      branch: cleanBranch || this.model.defaultBranch || '',
      path: cleanPath,
      line: cleanLine,
      parentSha: cleanParent,
      mode: mode || (cleanPath ? 'files' : 'diffs'),
      ts: Date.now(),
    };
    this._sourceRevisionFocus.set(targetPaneId, focus);
    this.activePaneId = targetPaneId;
    if (openedNew) this._emit('pane_split', { paneId: targetPaneId });
    this._emit('source_revision_focus', { paneId: targetPaneId, focus });
    return { paneId: targetPaneId, focus, openedNew };
  }

  getSourceRevisionFocus(paneId) {
    return this._sourceRevisionFocus.get(paneId) || null;
  }

  clearSourceRevisionFocus(paneId) {
    this._sourceRevisionFocus.delete(paneId);
  }

  setAccountScope(scope = '') {
    const next = String(scope || '').trim();
    if (next !== this._accountScope) {
      this._accountScope = next;
      this._sourceScopeSeq = (this._sourceScopeSeq || 0) + 1;
      this.sourceCache?.clear?.();
      this.diffCache?.clear?.();
      this.trackedContextCache?.clear?.();
    }
    return this._sourceScopeSeq;
  }

  bumpSourceScope() {
    this._sourceScopeSeq = (this._sourceScopeSeq || 0) + 1;
    return this._sourceScopeSeq;
  }

  _sourcePathMode() {
    if (this._hasBrowserSource() || this._isSourceFree() || this.adapter?.surface === 'hosted' || this.adapter?.surface === 'remote_view') {
      return 'hosted';
    }
    return 'local';
  }

  captureSourceScopeToken({ repoId = this.repoKey, rev = '', paneId = '' } = {}) {
    return Object.freeze({
      scopeSeq: this._sourceScopeSeq || 0,
      loadSequence: this._loadSequence || 0,
      accountScope: this._accountScope || '',
      repoKey: String(repoId || ''),
      adapter: this.adapter,
      browserSource: this._hasBrowserSource(),
      pinnedRevision: String(this.pinnedRevision || ''),
      requestedRev: String(rev || ''),
      paneId: String(paneId || ''),
    });
  }

  isSourceScopeCurrent(token, { signal } = {}) {
    if (!token || signal?.aborted) return false;
    if ((this._sourceScopeSeq || 0) !== token.scopeSeq) return false;
    if ((this._loadSequence || 0) !== token.loadSequence) return false;
    if ((this._accountScope || '') !== token.accountScope) return false;
    if (String(this.repoKey || '') !== token.repoKey) return false;
    if (this.adapter !== token.adapter) return false;
    if (this._hasBrowserSource() !== token.browserSource) return false;
    if (token.pinnedRevision && this.pinnedRevision && this.pinnedRevision !== token.pinnedRevision) return false;
    return true;
  }

  _formatSourceReadFailure(diag, fallbackMsg = 'Source read unavailable.') {
    if (!diag) return { error: fallbackMsg };
    return {
      error: diag.message || fallbackMsg,
      code: diag.code || '',
      status: diag.http_status || 0,
      retryable: Boolean(diag.retryable),
      auth_required: diag.classification === 'inaccessible',
      correlation_id: diag.correlation_id || '',
      diagnostic: diag,
    };
  }

  async fetchGitRefs({ signal } = {}) {
    const repoId = this.repoKey;
    const token = this.captureSourceScopeToken({ repoId });
    const fn = this._adapterMethod('fetchGitRefs');
    if (this.loading || !fn) return { error: 'Git ref browsing is unavailable for this workspace.' };
    const outcome = await executeBoundedSourceRead(
      ({ signal: s }) => fn({ repoId, signal: s }),
      {
        signal,
        isStillCurrent: () => this.isSourceScopeCurrent(token, { signal }),
        context: { requestClass: 'git_refs', repo: repoId, pathMode: this._sourcePathMode() },
      },
    );
    if (outcome.superseded) return { error: 'Ref list superseded.', superseded: true };
    if (!outcome.ok) return this._formatSourceReadFailure(outcome.diagnostic, 'Unable to load Git refs.');
    return outcome.data || { error: 'Git refs unavailable.' };
  }

  async fetchRepoHead({ signal } = {}) {
    const repoId = this.repoKey;
    const token = this.captureSourceScopeToken({ repoId });
    const fn = this._adapterMethod('fetchRepoHead');
    if (this.loading || !fn) return { error: 'Live head refresh is unavailable for this workspace.' };
    const outcome = await executeBoundedSourceRead(
      ({ signal: s }) => fn({ repoId, signal: s }),
      {
        signal,
        isStillCurrent: () => this.isSourceScopeCurrent(token, { signal }),
        context: { requestClass: 'git_refs', repo: repoId, pathMode: this._sourcePathMode() },
      },
    );
    if (outcome.superseded) return { error: 'Head refresh superseded.', superseded: true };
    if (!outcome.ok) return this._formatSourceReadFailure(outcome.diagnostic, 'Unable to refresh repository head.');
    return outcome.data || { error: 'Live head unavailable.' };
  }

  async fetchGitCommits({ ref = '', page = 1, perPage = 25, signal } = {}) {
    const repoId = this.repoKey;
    const token = this.captureSourceScopeToken({ repoId, rev: ref });
    const fn = this._adapterMethod('fetchGitCommits');
    if (this.loading || !fn) return { error: 'Git commit history is unavailable for this workspace.' };
    const outcome = await executeBoundedSourceRead(
      ({ signal: s }) => fn({ repoId, ref, page, perPage, signal: s }),
      {
        signal,
        isStillCurrent: () => this.isSourceScopeCurrent(token, { signal }),
        context: { requestClass: 'git_commits', repo: repoId, ref, pathMode: this._sourcePathMode() },
      },
    );
    if (outcome.superseded) return { error: 'Commit list superseded.', superseded: true };
    if (!outcome.ok) return this._formatSourceReadFailure(outcome.diagnostic, 'Unable to load Git commits.');
    return outcome.data || { error: 'Commit history unavailable.' };
  }

  async fetchGitCommit({ ref = '', signal } = {}) {
    const repoId = this.repoKey;
    const cleanRef = String(ref || '').trim();
    if (!cleanRef) return { error: 'Enter a commit SHA, branch, or tag to inspect.' };
    const token = this.captureSourceScopeToken({ repoId, rev: cleanRef });
    const fn = this._adapterMethod('fetchGitCommit');
    if (this.loading || !fn) return { error: 'Commit lookup is unavailable for this workspace.' };
    const outcome = await executeBoundedSourceRead(
      ({ signal: s }) => fn({ repoId, ref: cleanRef, signal: s }),
      {
        signal,
        isStillCurrent: () => this.isSourceScopeCurrent(token, { signal }),
        context: { requestClass: 'git_commit', repo: repoId, ref: cleanRef, pathMode: this._sourcePathMode() },
      },
    );
    if (outcome.superseded) return { error: 'Commit lookup superseded.', superseded: true };
    if (!outcome.ok) return this._formatSourceReadFailure(outcome.diagnostic, 'Unable to resolve requested revision.');
    const data = outcome.data;
    if (!data?.sha || !FULL_SHA.test(data.sha)) {
      return { error: 'Requested revision could not be resolved to an exact commit.' };
    }
    return data;
  }

  async fetchGitTree({ rev = '', path = '', signal } = {}) {
    const repoId = this.repoKey;
    const token = this.captureSourceScopeToken({ repoId, rev });
    const fn = this._adapterMethod('fetchGitTree');
    if (this.loading || !fn) return { error: 'Tree browsing is unavailable for this workspace.' };
    const outcome = await executeBoundedSourceRead(
      ({ signal: s }) => fn({ repoId, rev, path, signal: s }),
      {
        signal,
        isStillCurrent: () => this.isSourceScopeCurrent(token, { signal }),
        context: { requestClass: 'source_tree', repo: repoId, ref: rev, resource: path, pathMode: this._sourcePathMode() },
      },
    );
    if (outcome.superseded) return { error: 'Tree listing superseded.', superseded: true };
    if (!outcome.ok) return this._formatSourceReadFailure(outcome.diagnostic, 'Unable to load repository tree.');
    return outcome.data || { error: 'Tree listing unavailable.' };
  }

  async resetGitAccess() {
    this._sourceScopeSeq = (this._sourceScopeSeq || 0) + 1;
    this.sourceCache.clear();
    this.diffCache.clear();
    this.trackedContextCache.clear();
    const fn = this._adapterMethod('resetGitAccess');
    if (!fn) return { ok: false, error: 'Access recovery is unavailable in this workspace.' };
    try {
      const res = await fn({ repoId: this.repoKey });
      this._emit('git_access_reset', { repoId: this.repoKey });
      return res || { ok: true };
    } catch (err) {
      return { ok: false, error: err?.message || 'Unable to reset Git access.' };
    }
  }

  async fetchTrackedContext(rev = '', { parentSha = '', signal } = {}) {
    const repoId = this.repoKey;
    const sequence = this._loadSequence;
    const targetRev = String(rev || this.pinnedRevision || this.model?.headSha || '').trim();
    const cleanParent = String(parentSha || '').trim();
    const fn = this._adapterMethod('fetchTrackedContext');
    if (this.loading || !fn) {
      return {
        unavailable: true,
        error: 'Tracked historical context is unavailable in this workspace.',
        untracked_db_excluded: true,
        authoritative_for_authorization: false,
      };
    }
    const key = `${repoId}:${sequence}:${targetRev}:${cleanParent}`;
    if (this.trackedContextCache.has(key)) return this._getBoundedCache(this.trackedContextCache, key);
    try {
      const data = await fn({ repoId, rev: targetRev, parentSha: cleanParent, signal });
      if (signal?.aborted || sequence !== this._loadSequence || this.repoKey !== repoId) {
        return { error: 'Tracked context superseded.' };
      }
      if (!data || data.error) return data || { error: 'Unable to load tracked context.' };
      const normalized = Object.freeze({
        ...data,
        untracked_db_excluded: data.untracked_db_excluded !== false,
        authoritative_for_authorization: false,
      });
      this._putBoundedCache(this.trackedContextCache, 'trackedContextCache', key, normalized);
      return normalized;
    } catch (err) {
      return { error: err?.message || 'Unable to load tracked context.' };
    }
  }

  beginCustodyVisit({
    paneId = this.activePaneId,
    repo = this.repoKey,
    sha = '',
    parentSha = '',
    treeSha = '',
    path = '',
    file = '',
    hunk = '',
    side = 'new',
    number = 1,
    offset = 0,
    selection = null,
    viewport = null,
    focusId = '',
    title = '',
    contributor = '',
    switchView = true,
  } = {}) {
    const pane = this.getPane(paneId);
    if (!pane) return { ok: false, reason: 'missing_pane', error: 'Selected pane is unavailable.' };
    const resolved = resolveCustodyNavigationTarget({
      repo,
      sha,
      parentSha,
      treeSha,
      path,
      file,
      hunk,
      side,
      number,
      title,
      contributor,
    });
    if (!resolved.ok) return resolved;

    const prior = this._custodyVisits.get(pane.paneId);
    if (prior?.abortController) {
      prior.abortController.abort();
    }
    const visitToken = ++this._custodyVisitSeq;
    const abortController = new AbortController();
    const safeViewport = viewport && typeof viewport === 'object'
      ? Object.freeze({
        scrollTop: Number.isFinite(viewport.scrollTop) ? viewport.scrollTop : 0,
        scrollLeft: Number.isFinite(viewport.scrollLeft) ? viewport.scrollLeft : 0,
      })
      : Object.freeze({ scrollTop: 0, scrollLeft: 0 });
    const anchor = resolved.target.treeSha
      ? comparisonAnchor({
        sha: resolved.target.sha,
        treeSha: resolved.target.treeSha,
        parentSha: resolved.target.parentSha,
        path: sanitizeNonEmptyString(path),
        offset: Number.isSafeInteger(offset) ? offset : 0,
        side: ['old', 'new'].includes(side) ? side : 'new',
        number: Number.isSafeInteger(number) && number > 0 ? number : 1,
        file: resolved.target.file,
        repo: resolved.target.repo,
        hunk: resolved.target.hunk,
      })
      : null;

    const visit = {
      paneId: pane.paneId,
      fromRepresentation: pane.representation,
      target: resolved.target,
      anchor,
      selection: selection || this.selectedRecord || null,
      viewport: safeViewport,
      focusId: sanitizeNonEmptyString(focusId),
      visitToken,
      abortController,
      active: true,
    };
    this._custodyVisits.set(pane.paneId, visit);
    if (anchor) pane.comparison = anchor;
    if (switchView) {
      pane.representation = 'governance';
      this.activePaneId = pane.paneId;
      this._emit('pane_representation_changed', { paneId: pane.paneId, representation: 'governance', custodyVisit: true });
    }
    return {
      ok: true,
      paneId: pane.paneId,
      visitToken,
      signal: abortController.signal,
      target: resolved.target,
    };
  }

  getCustodyVisit(paneId = this.activePaneId) {
    return this._custodyVisits.get(paneId) || null;
  }

  returnFromCustodyVisit(paneId = this.activePaneId) {
    const pane = this.getPane(paneId);
    const visit = this._custodyVisits.get(paneId);
    if (!pane || !visit) {
      return { ok: false, restored: false, reason: 'no_active_custody_visit' };
    }
    if (visit.abortController) {
      visit.abortController.abort();
    }
    visit.active = false;
    this._custodyVisitSeq += 1;
    this._custodyVisits.delete(paneId);

    pane.representation = visit.fromRepresentation || 'source';
    if (visit.anchor) {
      pane.comparison = visit.anchor;
    }
    this.activePaneId = pane.paneId;
    if (visit.selection) {
      this.selectedRecord = visit.selection;
    }
    this._emit('pane_representation_changed', {
      paneId: pane.paneId,
      representation: pane.representation,
      custodyReturn: true,
      restoredTarget: visit.target,
      viewport: visit.viewport,
      focusId: visit.focusId,
    });
    return {
      ok: true,
      restored: true,
      paneId: pane.paneId,
      representation: pane.representation,
      file: visit.target.file,
      path: visit.target.path,
      hunk: visit.target.hunk,
      side: visit.target.side,
      number: visit.target.number,
      sha: visit.target.sha,
      parentSha: visit.target.parentSha,
      selection: visit.selection,
      viewport: visit.viewport,
      focusId: visit.focusId,
      cancelledVisitToken: visit.visitToken,
    };
  }

  getPaneSourceBasis(paneId) {
    if (this.loading) return null;
    const pane = this.getPane(paneId);
    const slice = this.slices.find(({ id }) => id === pane?.sliceId);
    return sourceBasis(this.model, this.repoKey, pane, slice, this.getEpochDetail(pane?.epochId));
  }

  async fetchSourceComponent(paneId, componentId, options={}) {
    const basis = this.getPaneSourceBasis(paneId);
    if (!basis || !basis.slice.componentIds.includes(componentId)) {
      return { error: 'Component is outside the observed source slice.' };
    }
    if (!options.detail && !options.inventory && !basis.epoch && !this._hasBrowserSource()) {
      const files = this.model?.compById?.get(componentId)?.files;
      if (Array.isArray(files) && files.length > 0 && files.length === this.model.compById.get(componentId).fileCount) {
        return {
          repository: basis.repository,
          revision: { sha: basis.revision },
          component_id: componentId,
          files: files.map((file_path) => ({ file_path })),
        };
      }
    }
    const model = this.model;
    const response = await this._readSourceComponent(model, basis, componentId,
      options.inventory ? {inventory:true, after:options.after || ''} : {});
    if (model !== this.model || this.getPaneSourceBasis(paneId)?.revision !== basis.revision || !this.canReadSource())
      return {error:'Component selection changed.'};
    return response;
  }

  async _readSourceComponent(model, basis, componentId, options={}) {
    const snapshot = basis.epoch?.historicalDependencies?.snapshot || model;
    const component = snapshot.compById.get(componentId);
    if (basis.epoch) {
      const observed = basis.epoch.architecture_transformation?.component_states?.[componentId];
      if (!observed || observed.status === 'absent_at_epoch' || !(observed.files_at_epoch > 0) ||
          observed.canonical_id !== component?.canonicalId) {
        return { error: 'Component files are unavailable at this revision.' };
      }
    } else if (!component) {
      return { error: 'Component files are unavailable at this revision.' };
    }
    const request = this._adapterMethod('fetchComponentDetail');
    if (!this.canReadSource() || !request) return this._capabilityError('source');
    const repoScope = model.repoScope || model.raw?.mesh?.repo_scope;
    const result = await request({
      repoId: basis.repoKey,
      compId: componentId,
      ...options,
      rev: basis.revision,
      pinnedHead: model.headSha,
    });
    if (result?.error) return result;
    const tree = snapshot.raw.mesh?.revision?.tree_sha;
    if ((tree && result?.revision?.tree_sha && result.revision.tree_sha !== tree) ||
        (options.inventory && (!validInventoryPage(result, options.after || '') || (tree && result.revision?.tree_sha !== tree))) ||
        result?.repository !== basis.repository || result?.revision?.sha !== basis.revision ||
        (repoScope && result?.repo_scope !== repoScope) ||
        result?.component_id !== componentId || !Array.isArray(result.files)) {
      return { error: 'Component file inventory does not match the observed revision.' };
    }
    return result;
  }

  getSourceReplay(paneId) {
    const replay = this._sourceReplay;
    const basis = this.getPaneSourceBasis(paneId);
    return replay?.record.pane_id === paneId && replay.revision === basis?.revision &&
      replay.sliceId === basis?.slice.id ? replay : null;
  }

  async _readSavedSource(model, basis, paneId, saved) {
    const anchor = saved.source;
    const unavailable = () => new Error('The saved file or symbol cannot be reobserved exactly.');
    if (!basis || !anchor || basis.revision !== saved.sourceRev || !basis.slice.componentIds.includes(anchor.componentId) ||
        !Number.isInteger(anchor.line) || anchor.line < 1) throw unavailable();
    const sourceReader = this._adapterMethod('fetchFileSource');
    const symbolsReader = this._adapterMethod('fetchFileSymbols');
    if (!this.canReadSource() || !sourceReader || (saved.kind === 'symbol_record' && !symbolsReader)) throw unavailable();

    const staticFiles = !basis.epoch ? model.compById.get(anchor.componentId)?.files : null;
    let componentFiles = (basis.epoch || !staticFiles?.includes(anchor.path))
      ? (await this._readSourceComponent(model, basis, anchor.componentId))?.files?.map(({ file_path }) => file_path)
      : staticFiles;
    if (!componentFiles?.includes(anchor.path)) {
      const page = await this._readSourceComponent(model,basis,anchor.componentId,{inventory:true,exactPath:anchor.path});
      if (!page.files?.some(f => f.file_path === anchor.path)) throw unavailable();
      componentFiles = [...(componentFiles || []),anchor.path];
    }
    const opts = { repoId: basis.repoKey, path: anchor.path, rev: basis.revision };
    const [source, symbols] = await Promise.all([
      sourceReader({ ...opts, line: anchor.line }),
      symbolsReader?.(opts),
    ]);
    if (!matchesWorkspaceSourceRead(source, anchor.path, basis) || source.focus_line !== anchor.line ||
        !Number.isInteger(source.total_lines) || source.total_lines < anchor.line) throw unavailable();
    const declarations = matchesWorkspaceSourceRead(symbols, anchor.path, basis) && Array.isArray(symbols.symbols)
      ? symbols : null;
    const symbol = saved.kind === 'symbol_record'
      ? declarations?.symbols.find((entry) =>
        entry.line === anchor.line && entry.kind === anchor.symbolKind && entry.name === anchor.symbolName)
      : null;
    if (saved.kind === 'symbol_record' && !symbol) throw unavailable();
    const record = workspaceSourceRecord({
      paneId, basis, path: anchor.path, componentId: anchor.componentId, line: anchor.line,
      sourceClock: basis.epoch?.date_end || model.extractedAt, symbol,
    });
    if (record.primitive_kind !== saved.kind || record.primitive_id !== saved.id ||
        !compareRefs(record.subject_refs, saved.subjectRefs || []) || saved.governanceRev || saved.evidenceRefs?.length) {
      throw unavailable();
    }
    return {
      anchor, record, componentFiles, source, symbols: declarations, revision: basis.revision, sliceId: basis.slice.id,
    };
  }

  async fetchSource(filePath, rev = '', line = 1, options = {}) {
    if (!rev || rev === 'HEAD') rev = this.pinnedRevision || rev;
    const repoId = this.repoKey;
    const cleanPath = String(filePath || '');
    const cleanRev = rev ? String(rev) : '';
    const focusLine = Math.max(1, Number(line) || 1);
    const signal = options?.signal;
    const bypassCache = Boolean(options?.bypassCache);
    const key = `${this._accountScope || ''}:${repoId}:${cleanRev || 'HEAD'}:${cleanPath}:${focusLine}`;
    if (!this.canReadSource()) return this._capabilityError('source');
    if (!bypassCache && !this._hasBrowserSource() && this.sourceCache.has(key)) {
      return this._getBoundedCache(this.sourceCache, key);
    }
    const token = this.captureSourceScopeToken({ repoId, rev: cleanRev });
    const fn = this._adapterMethod('fetchFileSource');
    if (!this.canReadSource() || !fn) return this._capabilityError('source');
    const outcome = await executeBoundedSourceRead(
      ({ signal: s }) => fn({
        repoId,
        path: cleanPath,
        rev: cleanRev,
        line: focusLine,
        signal: s,
      }),
      {
        signal,
        maxAttempts: options?.maxAttempts,
        baseDelayMs: options?.baseDelayMs,
        isStillCurrent: () => this.isSourceScopeCurrent(token, { signal }) && this.canReadSource(),
        context: {
          requestClass: 'source_file',
          repo: repoId,
          ref: cleanRev || 'HEAD',
          resource: cleanPath,
          componentId: options?.componentId || '',
          line: focusLine,
          returnPath: options?.returnPath || '',
          pathMode: this._sourcePathMode(),
        },
      },
    );
    if (outcome.superseded) return { error: 'Source superseded.', superseded: true };
    if (!outcome.ok) return this._formatSourceReadFailure(outcome.diagnostic, 'Source unavailable at this revision.');
    const data = outcome.data;
    if (data && !data.error && !this._hasBrowserSource()) {
      this._putBoundedCache(this.sourceCache, 'sourceCache', key, data);
    }
    return data || { error: 'Source unavailable at this revision.' };
  }

  async fetchDiff(sha, {parentSha, treeSha, path='', offset=0, signal, paneId} = {}) {
    const repoId = this.repoKey;
    const sequence = this._loadSequence;
    const accountScope = this._accountScope || '';
    const pane = paneId && this.getPane(paneId);
    const epoch = pane?.epochId;
    const allowed = () => this._hasBrowserSource() || !this._isSourceFree();
    const fn = this._adapterMethod('fetchCommitDiff');
    if (this.loading || !allowed() || !fn) return this._capabilityError('diff');
    if (!FULL_SHA.test(sha) || !Number.isSafeInteger(offset) || offset < 0 || offset > 4 * 1024 * 1024 || offset % 200) {
      return {error:'Select a full commit and valid comparison window.'};
    }
    if (parentSha !== undefined && parentSha !== '' && (!FULL_SHA.test(parentSha) || parentSha === sha)) {
      return {error:'Select a full comparison parent or explicit root commit.'};
    }
    if (treeSha !== undefined && treeSha !== '' && !FULL_SHA.test(treeSha)) {
      return {error:'Comparison tree identity must be a full 40-character hash.'};
    }
    if (path !== '' && !comparisonPath(path)) {
      return {error:'Invalid comparison path.'};
    }
    const tip = this.model?.raw?.mesh?.revision;
    const adapter = this.adapter;
    const browser = this._hasBrowserSource();
    const hostId = String(adapter?.id || this._sourcePathMode() || 'local');
    const indexed = [...(this.model?.contributions || []), ...(paneId ? this.getPaneSourceBasis(paneId)?.epoch?.contributions || [] : [])]
      .filter(c => c.source_rev === sha);
    if (tip?.sha === sha) indexed.push(tip);
    const indexedParents = new Set(indexed.map(c => c.parent_sha).filter(v => v != null));
    const indexedAllParents = new Set(indexed.flatMap(c => Array.isArray(c.parents) ? c.parents : []).filter(v => FULL_SHA.test(v)));
    let parent;
    if (parentSha !== undefined) {
      if (indexedAllParents.size > 0) {
        if (parentSha === '' || !indexedAllParents.has(parentSha)) {
          return {error:'Selected comparison parent is unavailable for this commit.'};
        }
      }
      parent = parentSha;
    } else {
      if (indexedParents.size > 1) return {error:'Conflicting comparison identity. Reload history.'};
      [parent] = indexedParents;
    }
    const trees = new Set([treeSha, ...indexed.map(c => c.tree_sha)].filter(v => v != null && v !== ''));
    if (trees.size > 1) return {error:'Conflicting comparison identity. Reload history.'};
    const [tree] = trees;
    const key = JSON.stringify([hostId, accountScope, repoId, sequence, sha, parent ?? null, tree ?? null, path, offset, paneId || '', epoch || '']);
    if (this.diffCacheAdapter !== adapter || browser) this.diffCache.clear();
    this.diffCacheAdapter = adapter;
    const token = this.captureSourceScopeToken({ repoId, rev: sha, paneId });
    const stillCurrent = () => this.isSourceScopeCurrent(token, { signal })
      && allowed()
      && adapter === this.adapter
      && browser === this._hasBrowserSource()
      && sequence === this._loadSequence
      && this.repoKey === repoId
      && (this._accountScope || '') === accountScope
      && (!paneId || (this.getPane(paneId) === pane && pane?.epochId === epoch));
    let data = this.diffCache.get(key);
    let fromCache = Boolean(data);
    if (!data) {
      const outcome = await executeBoundedSourceRead(
        ({ signal: s }) => fn({ repoId, sha, path, offset, parentSha: parent, signal: s }),
        {
          signal,
          isStillCurrent: stillCurrent,
          context: {
            requestClass: 'revision_compare',
            repo: repoId,
            ref: sha,
            resource: path,
            pathMode: this._sourcePathMode(),
          },
        },
      );
      if (outcome.superseded || !stillCurrent()) {
        return { error: 'Comparison superseded. Select the change again.', superseded: true };
      }
      if (!outcome.ok) {
        return this._formatSourceReadFailure(outcome.diagnostic, 'Unable to load revision comparison.');
      }
      data = outcome.data;
    }
    if (!stillCurrent()) {
      if (fromCache) this.diffCache.delete(key);
      return { error: 'Comparison superseded. Select the change again.', superseded: true };
    }
    if (data?.error) return { error: data.error, diagnostic: data.diagnostic };
    const root = data?.comparison === 'root' && data.parent_sha === '';
    const first = (data?.comparison === 'first_parent' || data?.comparison === 'selected_parent') && FULL_SHA.test(data.parent_sha) && data.parent_sha !== sha;
    const parentsValid = !Array.isArray(data?.parents)
      || (root ? data.parents.length === 0 : data.parents.includes(data.parent_sha));
    const hostValid = !data?.host || data.host === hostId;
    if (data?.sha !== sha || data.repo_id !== repoId || !hostValid || (!root && !first) || !parentsValid ||
        (data.repository && this.model?.repository && data.repository !== this.model.repository) ||
        !FULL_SHA.test(data.tree_sha) || (tree != null && data.tree_sha !== tree) ||
        (data.next_offset != null && data.next_offset !== offset + 200) ||
        (parent === '' && !root) ||
        (parent != null && parent !== '' && (root || data.parent_sha !== parent)) ||
        (data.offset ?? 0) !== offset ||
        (data.path ?? '') !== path || typeof data.diff !== 'string') {
      this.diffCache.delete(key);
      return {error:'Comparison identity unavailable or mismatched. Retry the selected revision.'};
    }
    try {
      const hasPaginationEnvelope = 'total_lines' in data || 'old_line' in data || 'new_line' in data || 'old_path' in data || 'new_path' in data || 'truncated' in data || 'hunk' in data;
      parseComparison(hasPaginationEnvelope ? data : { ...data, offset: 0 });
    } catch (parseErr) {
      this.diffCache.delete(key);
      return {error: parseErr?.message || 'Comparison continuation or side mismatch.'};
    }

    if (!this._hasBrowserSource() && data.diff.length <= 524288) {
      this._putBoundedCache(this.diffCache, 'diffCache', key, Object.freeze({...data}));
    }
    return data;
  }

  async fetchSymbols(filePath, rev = '') {
    if (!rev || rev === 'HEAD') rev = this.pinnedRevision || rev;
    const key = `${this.repoKey}:${rev || 'HEAD'}:${filePath}`;
    if (!this.canReadSource()) return this._capabilityError('symbols');
    if (!this._hasBrowserSource() && this.symbolCache.has(key)) {
      return this._getBoundedCache(this.symbolCache, key);
    }
    const generation = this._loadSequence;
    const fn = this._adapterMethod('fetchFileSymbols');
    if (!this.canReadSource() || !fn) return this._capabilityError('symbols');
    const data = await fn({ repoId: this.repoKey, path: String(filePath || ''), rev: rev ? String(rev) : '' });
    if (generation !== this._loadSequence || !this.canReadSource()) return {error:'Symbols superseded.'};
    if (data && !data.error && !this._hasBrowserSource()) {
      this._putBoundedCache(this.symbolCache, 'symbolCache', key, data);
    }
    return data || { error: 'Symbols unavailable at this revision.' };
  }

  async askAmnion(payload) {
    const fn = this._adapterMethod('askAmnion');
    if (!fn) return null;
    try {
      const data = await fn({ repoId: this.repoKey, ...payload });
      return data && typeof data === 'object' && !data.error ? data : null;
    } catch {
      return null;
    }
  }

  canAuthorDecapodTodos() {
    return Boolean(this._adapterMethod('createDecapodTodo'));
  }

  async listDecapodTodos({ status = '', signal } = {}) {
    const fn = this._adapterMethod('listDecapodTodos');
    if (!fn) return this._capabilityError('decapod_todos');
    return fn({ repoId: this.repoKey, status, signal });
  }

  async createDecapodTodo(payload = {}, { signal } = {}) {
    const fn = this._adapterMethod('createDecapodTodo');
    if (!fn) return this._capabilityError('decapod_todos');
    return fn({ repoId: this.repoKey, ...payload, signal });
  }

  _selectionEvidenceRefs(record) {
    if (Array.isArray(record.metadata?.historicalEvidenceRefs)) return [...record.metadata.historicalEvidenceRefs];
    const edge = this.model?.edgeByKey.get(record.metadata?.edgeKey);
    return [...(edge?.evidenceRefs || [])];
  }

  async saveInvestigation(name, cameraByPane = {}) {
    if (!this.model) throw new Error('No repository loaded');
    const cleanName =
      String(name || '').trim() ||
      `${this.model.repository} · ${this.getActiveSlice()?.name || 'Investigation'}`;
    const durable = this._desktopInvestigations();
    const selected = this.selectedRecord;
    let sourceAnchor = null;
    if (selected && !this.getPane(selected.pane_id)?.comparison && (selected.primitive_kind === 'file_record' || selected.primitive_kind === 'symbol_record')) {
      const basis = this.getPaneSourceBasis(selected.pane_id);
      const { filePath, componentId, line, symbolName, symbolKind } = selected.metadata || {};
      const source = basis && this.sourceCache.get(`${basis.repoKey}:${basis.revision}:${filePath}:${line}`);
      const symbols = basis && this.symbolCache.get(`${basis.repoKey}:${basis.revision}:${filePath}`);
      const symbolObserved = selected.primitive_kind === 'file_record' ||
        (matchesWorkspaceSourceRead(symbols, filePath, basis || {}) &&
          symbols.symbols?.some((row) => row.name === symbolName && row.kind === symbolKind && row.line === line));
      if (!basis || selected.revision_clock.source_rev !== basis.revision || !basis.slice.componentIds.includes(componentId) ||
          !matchesWorkspaceSourceRead(source, filePath, basis) || source.focus_line !== line || !symbolObserved) {
        throw new Error('Wait for the exact selected source line before saving.');
      }
      sourceAnchor = { componentId, path: filePath, line, ...(symbolName ? { symbolName, symbolKind } : {}) };
    }
    const statePayload = {
      schemaVersion: WORKSPACE_INVESTIGATION_SCHEMA,
      theme: this.theme,
      activePaneId: this.activePaneId,
      panes: this.panes.map((p) => {
        const visit = this.getSourceVisit(p.paneId);
        const experimentReturn = this._exactExperimentOrigin(p);
        const parent = visit && this.getPaneSourceBasis(visit.parentPaneId);
        const returnAvailable = parent?.revision === visit?.revision && parent?.slice.id === visit?.sliceId && visit?.recordId;
        return {
          ...p, camera: cameraByPane[p.paneId] || p.camera,
          ...(p.comparison ? {comparison:comparisonAnchor(p.comparison)} : {}),
          ...(experimentReturn ? { experimentReturn } : {}),
          ...(returnAvailable ? { sourceReturn: {
            paneId: visit.parentPaneId, sliceId: visit.sliceId, revision: visit.revision, recordId: visit.recordId,
          } } : {}),
        };
      }),
      slices: this.slices.map((slice) => ({ ...SliceEngine.serializeSlice(slice), edgeKeys: [...slice.edgeKeys] })),
      selectedSubject: selected && !this.getPane(selected.pane_id)?.comparison ? {
        kind: this.selectedSubject.kind,
        id: this.selectedSubject.id,
        paneId: selected.pane_id,
        sourceRev: selected.revision_clock.source_rev,
        governanceRev: selected.revision_clock.governance_rev || '',
        subjectRefs: selected.subject_refs,
        evidenceRefs: this._selectionEvidenceRefs(selected),
        ...(sourceAnchor ? { source: sourceAnchor } : {}),
      } : null,
    };
    const record = {
      name: cleanName.slice(0, 96),
      repo_key: this.repoKey,
      head_short: this.model.headShort,
      state: statePayload,
    };
    const save = this._investigationMethod('saveInvestigation');
    let saved;
    if (durable) {
      if (!FULL_SHA.test(this.model.headSha) || !FULL_SHA.test(this.model.treeSha)) {
        throw new Error('The current observation has no exact commit and tree to save.');
      }
      const j = await durable.save({
        repository: this.repoKey,
        title: record.name,
        rev: this.model.headSha,
        workspace_tree: this.model.treeSha,
        expr: { op: 'metric_filter', metric: 'bytes', cmp: '>=', value: 0 },
        workspace: statePayload,
      });
      if (!j?.investigation?.workspace) throw new Error(j?.error || 'Desktop investigation save failed.');
      saved = workspaceInvestigationRecord(j.investigation);
    } else if (save) {
      const j = await save({ repoId: this.repoKey, investigation: record });
      if (!j || j.error || j.ok === false) throw new Error(j?.error || 'Investigation save failed');
      saved = j.investigation || { ...record, id: j.id };
    } else {
      saved = {
        ...record,
        id: `inv_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 6)}`,
        saved_at: new Date().toISOString(),
        scope: 'session_only',
      };
      this._sessionInvestigations = [saved, ...this._sessionInvestigations].slice(0, 40);
    }
    await this.loadInvestigations();
    this._emit('investigation_saved', { investigation: saved });
    return saved;
  }

  async deleteInvestigation(id) {
    const durable = this._desktopInvestigations();
    const del = this._investigationMethod('deleteInvestigation');
    if (durable) {
      if (!this.savedInvestigations.some((inv) => inv.id === id) || !(await durable.remove(id)).ok) return false;
    } else if (del) {
      const j = await del({ repoId: this.repoKey, id: String(id || '') });
      if (!j || j.ok === false || j.error) return false;
    } else {
      this._sessionInvestigations = this._sessionInvestigations.filter((x) => x.id !== id);
    }
    await this.loadInvestigations();
    this._emit('investigation_deleted', { id });
    return true;
  }

  async restoreInvestigation(id) {
    const request = this._restoreRequest = Symbol();
    const generation = this._loadSequence;
    const adapter = this.adapter;
    const assertCurrent = () => {
      if (request !== this._restoreRequest || generation !== this._loadSequence || adapter !== this.adapter) {
        throw new Error('Investigation restore was superseded.');
      }
    };
    if (this.savedInvestigations.length === 0) {
      await this.loadInvestigations();
      assertCurrent();
    }
    const inv = this.savedInvestigations.find((x) => x.id === id);
    if (!inv) throw new Error(`Investigation not found: ${id}`);
    const durable = this._desktopInvestigations();
    if (durable) {
      const result = await durable.reopen(inv.id, {mode: 'pinned'});
      assertCurrent();
      const row = result?.investigation;
      if (!result?.reproduced || row?.investigation_id !== inv.id || row?.repository !== inv.repo_key || row?.rev !== inv.anchor.revision ||
          row?.tree_sha !== inv.anchor.tree || result.verified_rev !== inv.anchor.revision ||
          result.verified_tree_sha !== inv.anchor.tree || row.workspace?.schemaVersion !== WORKSPACE_INVESTIGATION_SCHEMA) {
        throw new Error(result?.drift_reasons?.[0] || 'The exact saved investigation is unavailable.');
      }
      await this.loadRepo(row.repository, row.workspace, inv.anchor);
    } else {
      await this.loadRepo(inv.repo_key || this.repoKey, inv.state || {});
    }
    this._emit('investigation_restored', { investigation: inv });
    return inv;
  }

  recordAmnionExchange(input, reply) {
    const entry = {
      id: `amn_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 5)}`,
      timestamp: new Date().toISOString(),
      input: String(input || ''),
      reply,
    };
    this.amnionHistory = [entry, ...this.amnionHistory].slice(0, 24);
    this._emit('amnion_reply', { entry });
    return entry;
  }
}







export const VERIFICATION_CHANNEL_KINDS = Object.freeze([
  'validation',
  'formal_verification',
  'bounded_exploration',
  'runtime_evidence',
]);

export const VERIFICATION_OBSERVATION_STATUSES = Object.freeze([
  'observed',
  'provider_not_configured',
  'not_configured',
  'unavailable',
  'not_run',
  'not_executed',
  'missing',
  'incomplete',
  'unsupported',
  'stale',
  'unknown',
]);

export const VERIFICATION_RESULT_KINDS = Object.freeze([
  'passed',
  'failed',
  'inconclusive',
  'error',
  'contradicted',
  'not_run',
  'not_executed',
  'incomplete',
  'conditional',
  'bounded_observed',
  'unsupported',
  'missing',
  'unknown',
]);

function normalizeObservationStatus(raw) {
  if (typeof raw !== 'string') return 'unknown';
  const norm = raw.trim().toLowerCase();
  if (!norm) return 'unknown';
  if (VERIFICATION_OBSERVATION_STATUSES.includes(norm)) return norm;
  if (norm === 'skipped' || norm === 'pending' || norm === 'queued') return 'not_run';
  if (norm === 'partial' || norm === 'truncated') return 'incomplete';
  return 'unknown';
}

function normalizeStringListField(list, fallbackSingle = '') {
  const out = [];
  const seen = new Set();
  const push = (v) => {
    const clean = sanitizeNonEmptyString(v);
    if (!clean || seen.has(clean)) return;
    seen.add(clean);
    out.push(clean);
  };
  if (Array.isArray(list)) {
    for (const item of list) push(item);
  }
  push(fallbackSingle);
  return Object.freeze(out);
}

export function evaluateVerificationApplicability({
  providerStatus,
  observationStatus,
  evidenceRevision = '',
  activeRevision = '',
  channel = '',
  propertyId = '',
  sourceId = '',
  subjectRef = '',
  result = '',
  freshness = '',
  stale = false,
  assuranceClass = '',
  coverageScope = '',
  conditions = [],
  assumptions = [],
  limitations = [],
  uncertainty = [],
  incomplete = false,
  revoked = false,
} = {}) {
  const rawObsInput = observationStatus !== undefined
    ? observationStatus
    : (providerStatus !== undefined ? providerStatus : 'provider_not_configured');
  const normObservation = normalizeObservationStatus(rawObsInput);

  const rawChannel = sanitizeNonEmptyString(channel).toLowerCase();
  const channelKnown = VERIFICATION_CHANNEL_KINDS.includes(rawChannel);
  const normalizedChannel = channelKnown ? rawChannel : 'unknown';
  const reportedChannel = rawChannel || null;

  const normalizedResult = normalizeVerificationResultToken(result);
  const propId = sanitizeNonEmptyString(propertyId);
  const srcId = sanitizeNonEmptyString(sourceId);
  const subjRef = sanitizeNonEmptyString(subjectRef);
  const evRev = sanitizeNonEmptyString(evidenceRevision);
  const actRev = sanitizeNonEmptyString(activeRevision);
  const cleanAssuranceClass = sanitizeNonEmptyString(assuranceClass).toLowerCase();
  const cleanCoverageScope = sanitizeNonEmptyString(coverageScope);
  const normalizedConditions = normalizeStringListField([
    ...(Array.isArray(conditions) ? conditions : []),
    ...(Array.isArray(assumptions) ? assumptions : []),
  ]);
  const normalizedLimitations = normalizeStringListField([
    ...(Array.isArray(limitations) ? limitations : []),
    ...(Array.isArray(uncertainty) ? uncertainty : []),
  ]);

  const revisionMatch = Boolean(evRev && actRev && evRev === actRev);
  const revisionStatus = (!evRev && !actRev)
    ? 'missing_revisions'
    : (!evRev ? 'missing_evidence_revision'
      : (!actRev ? 'missing_active_revision'
        : (revisionMatch ? 'exact_match' : 'mismatch')));

  const normFreshness = sanitizeNonEmptyString(freshness).toLowerCase();
  const staleSignal = Boolean(
    stale === true
    || normObservation === 'stale'
    || normFreshness === 'stale'
    || normFreshness === 'stale_behind_head'
    || normFreshness === 'historical_selection'
  );
  const incompleteSignal = Boolean(
    incomplete === true
    || normObservation === 'incomplete'
    || normalizedResult === 'incomplete'
    || normalizedResult === 'inconclusive'
  );
  const boundedSignal = Boolean(
    normalizedChannel === 'bounded_exploration'
    || cleanAssuranceClass === 'bounded_observed'
    || cleanAssuranceClass === 'bounded_exploration'
    || cleanAssuranceClass === 'bounded_simulation'
    || normalizedResult === 'bounded_observed'
  );
  const conditionalSignal = Boolean(
    cleanAssuranceClass === 'conditional'
    || normalizedResult === 'conditional'
    || normalizedConditions.length > 0
  );

  let applicable = false;
  let status = 'unknown';

  if (revoked === true) {
    applicable = false;
    status = 'revoked';
  } else if (normObservation !== 'observed') {
    applicable = false;
    status = normObservation;
  } else if (normalizedResult === 'contradicted') {
    applicable = false;
    status = 'contradicted';
  } else if (staleSignal) {
    applicable = false;
    status = 'stale';
  } else if (!evRev || !actRev) {
    applicable = false;
    status = 'missing_revision';
  } else if (!revisionMatch) {
    applicable = false;
    status = 'stale_revision_mismatch';
  } else if (!channelKnown) {
    applicable = false;
    status = 'unknown_channel';
  } else if (incompleteSignal) {
    applicable = false;
    status = 'incomplete';
  } else if (normalizedResult === 'not_executed' || normalizedResult === 'not_run') {
    applicable = false;
    status = normalizedResult;
  } else if (normalizedResult === 'unsupported') {
    applicable = false;
    status = 'unsupported';
  } else if (normalizedResult === 'missing') {
    applicable = false;
    status = 'missing';
  } else {
    applicable = true;
    status = 'applicable_exact_revision';
  }

  let assuranceState = 'missing';
  if (revoked === true || normalizedResult === 'failed' || normalizedResult === 'error' || normalizedResult === 'contradicted') {
    assuranceState = 'failed';
  } else if (status === 'stale' || status === 'stale_revision_mismatch') {
    assuranceState = 'stale';
  } else if (status === 'not_executed' || status === 'not_run') {
    assuranceState = 'not_executed';
  } else if (status === 'unsupported' || status === 'provider_not_configured' || status === 'not_configured') {
    assuranceState = 'unsupported';
  } else if (status === 'incomplete') {
    assuranceState = 'incomplete';
  } else if (!applicable || status === 'missing' || status === 'missing_revision' || status === 'unavailable' || status === 'unknown' || status === 'unknown_channel') {
    assuranceState = 'missing';
  } else if (conditionalSignal) {
    assuranceState = 'conditional';
  } else if (boundedSignal) {
    assuranceState = 'bounded_observed';
  } else if (normalizedResult === 'passed') {
    assuranceState = 'known_good';
  }

  const verified = Boolean(applicable && assuranceState === 'known_good');
  const universalProof = verified;

  return Object.freeze({
    property_id: propId,
    source_id: srcId,
    subject_ref: subjRef,
    observation_status: normObservation,
    channel: normalizedChannel,
    channel_known: channelKnown,
    reported_channel: reportedChannel,
    result: normalizedResult,
    applicable,
    verified,
    universal_proof: universalProof,
    assurance_state: assuranceState,
    assurance_class: cleanAssuranceClass || null,
    coverage_scope: cleanCoverageScope || null,
    conditions: normalizedConditions,
    limitations: normalizedLimitations,
    coverage_percent: assuranceState === 'incomplete' ? null : undefined,
    status,
    evidence_revision: evRev,
    active_revision: actRev,
    revision_match: revisionMatch,
    revision_status: revisionStatus,
    freshness: normFreshness || null,
    governance_authority: 'none',
  });
}

export function projectFormalPropertyRecords(records = [], activeRevision = '') {
  if (!Array.isArray(records)) return Object.freeze([]);
  const evaluated = records.map((rec) => {
    const safeRec = rec && typeof rec === 'object' && !Array.isArray(rec) ? rec : {};
    const rawStatus = safeRec.provider_status !== undefined
      ? safeRec.provider_status
      : (safeRec.observation_status !== undefined ? safeRec.observation_status : 'unknown');
    const applicability = evaluateVerificationApplicability({
      providerStatus: rawStatus,
      evidenceRevision: safeRec.evidence_revision ?? '',
      activeRevision,
      channel: safeRec.channel ?? '',
      propertyId: safeRec.property_id ?? '',
      sourceId: safeRec.source_id ?? '',
      subjectRef: safeRec.subject_ref ?? '',
      result: safeRec.result ?? '',
      freshness: safeRec.freshness ?? '',
      stale: Boolean(safeRec.stale),
      assuranceClass: safeRec.assurance_class ?? '',
      coverageScope: safeRec.coverage_scope ?? '',
      conditions: safeRec.conditions ?? [],
      assumptions: safeRec.assumptions ?? [],
      limitations: safeRec.limitations ?? [],
      uncertainty: safeRec.uncertainty ?? [],
      incomplete: Boolean(safeRec.incomplete),
      revoked: Boolean(safeRec.revoked),
    });
    return {
      property_id: sanitizeNonEmptyString(safeRec.property_id),
      source_id: sanitizeNonEmptyString(safeRec.source_id),
      subject_ref: sanitizeNonEmptyString(safeRec.subject_ref),
      applicability,
    };
  });


  const resultsByKey = new Map();
  for (const item of evaluated) {
    const app = item.applicability;
    if (!app.applicable || (app.result !== 'passed' && app.result !== 'failed')) continue;
    const key = `${item.property_id}\0${item.subject_ref}\0${app.channel}\0${app.evidence_revision}`;
    if (!resultsByKey.has(key)) resultsByKey.set(key, new Set());
    resultsByKey.get(key).add(app.result);
  }

  return Object.freeze(evaluated.map((item) => {
    const app = item.applicability;
    const key = `${item.property_id}\0${item.subject_ref}\0${app.channel}\0${app.evidence_revision}`;
    const seenResults = resultsByKey.get(key);
    const contradicted = Boolean(seenResults && seenResults.has('passed') && seenResults.has('failed'));
    const finalApplicability = contradicted
      ? Object.freeze({
        ...app,
        result: 'contradicted',
        applicable: false,
        verified: false,
        status: 'contradicted',
      })
      : app;
    return Object.freeze({
      property_id: item.property_id,
      source_id: item.source_id,
      subject_ref: item.subject_ref,
      contradicted,
      applicability: finalApplicability,
    });
  }));
}






export const OUTCOME_REVIEW_SCHEMA = 'darkmatter.outcome.review.v1';

export function projectEvidenceAddressableOutcome({
  intentId = '',
  revisionSha = '',
  baselineSha = '',
  repoId = '',
  attemptId = '',
  affectedComponents = [],
  evidenceRefs = [],
  unresolvedLimitations = [],
  tradeoffs = [],
} = {}) {
  const cleanIntentId = sanitizeNonEmptyString(intentId);
  const cleanRevisionSha = sanitizeNonEmptyString(revisionSha);
  const cleanBaselineSha = sanitizeNonEmptyString(baselineSha);
  const cleanRepoId = sanitizeNonEmptyString(repoId);
  const cleanAttemptId = sanitizeNonEmptyString(attemptId);
  const components = sanitizeNonEmptyStringList(affectedComponents);
  const normalizedEvidence = normalizeEvidenceReferences(evidenceRefs, {
    activeRevision: cleanRevisionSha,
    activeRepo: cleanRepoId,
    activeAttempt: cleanAttemptId,
  });

  const limitationSet = new Set();
  const limitations = [];
  if (Array.isArray(unresolvedLimitations)) {
    for (const item of unresolvedLimitations) {
      const clean = sanitizeSafeLimitation(item);
      if (clean && !limitationSet.has(clean)) {
        limitationSet.add(clean);
        limitations.push(clean);
      }
    }
  }
  for (const entry of normalizedEvidence.supplied_refs) {
    if (entry.limitation && !limitationSet.has(entry.limitation)) {
      limitationSet.add(entry.limitation);
      limitations.push(entry.limitation);
    }
  }

  const notes = sanitizeNonEmptyStringList(tradeoffs);
  const hasContradictions = normalizedEvidence.contradicted_refs.length > 0;
  const hasFailedResolved = normalizedEvidence.resolved_refs.some((e) => e.result_status === 'failed');
  const currentVerifiedProof = Boolean(
    normalizedEvidence.verified_refs.length > 0
    && !hasContradictions
    && !hasFailedResolved
  );

  let evidenceStatus = 'no_evidence';
  if (normalizedEvidence.supplied_refs.length === 0) {
    evidenceStatus = 'no_evidence';
  } else if (hasContradictions) {
    evidenceStatus = 'contradicted';
  } else if (hasFailedResolved) {
    evidenceStatus = 'failed_evidence';
  } else if (currentVerifiedProof) {
    evidenceStatus = 'current_verified';
  } else if (normalizedEvidence.resolved_refs.length > 0) {
    evidenceStatus = 'resolved_unverified';
  } else if (normalizedEvidence.inaccessible_refs.length > 0 && normalizedEvidence.unresolved_refs.length === 0 && normalizedEvidence.stale_refs.length === 0) {
    evidenceStatus = 'inaccessible_evidence';
  } else if (normalizedEvidence.stale_refs.length > 0 && normalizedEvidence.unresolved_refs.length === 0 && normalizedEvidence.inaccessible_refs.length === 0) {
    evidenceStatus = 'stale_evidence';
  } else if (normalizedEvidence.missing_refs.length > 0 && normalizedEvidence.missing_refs.length === normalizedEvidence.supplied_refs.length) {
    evidenceStatus = 'missing_evidence';
  } else {
    evidenceStatus = 'unresolved_references';
  }

  return Object.freeze({
    schema: OUTCOME_REVIEW_SCHEMA,
    intent_id: cleanIntentId,
    revision_sha: cleanRevisionSha,
    baseline_sha: cleanBaselineSha,
    repo_id: cleanRepoId,
    attempt_id: cleanAttemptId,
    affected_components: Object.freeze(components),
    evidence_refs: normalizedEvidence.ref_ids,
    supplied_evidence_refs: normalizedEvidence.supplied_refs,
    resolved_evidence_refs: normalizedEvidence.resolved_refs,
    verified_evidence_refs: normalizedEvidence.verified_refs,
    unresolved_evidence_refs: normalizedEvidence.unresolved_refs,
    stale_evidence_refs: normalizedEvidence.stale_refs,
    inaccessible_evidence_refs: normalizedEvidence.inaccessible_refs,
    contradicted_evidence_refs: normalizedEvidence.contradicted_refs,
    missing_evidence_refs: normalizedEvidence.missing_refs,
    rejected_evidence_count: normalizedEvidence.rejected_count,
    rejected_evidence_reasons: normalizedEvidence.rejected_reasons,
    duplicate_evidence_count: normalizedEvidence.duplicate_count,
    unresolved_limitations: Object.freeze(limitations),
    tradeoffs: Object.freeze(notes),
    comparative_ready: Boolean(cleanRevisionSha && cleanBaselineSha && cleanRevisionSha !== cleanBaselineSha),
    evidence_bound: normalizedEvidence.supplied_refs.length > 0,
    resolved_evidence_bound: normalizedEvidence.resolved_refs.length > 0,
    current_verified_proof: currentVerifiedProof,
    has_contradictions: hasContradictions,
    evidence_status: evidenceStatus,
    governance_authority: 'read_only_observation',
  });
}



export const KNOWLEDGE_ARTIFACT_KINDS = Object.freeze([
  'advisory_technique',
  'task_correction',
  'reusable_lesson',
  'architectural_decision',
  'approved_convention',
  'binding_policy',
]);

export function projectInstitutionalLearningApplicability(entries = [], {
  componentId = '',
  activeRevision = '',
  repoId = '',
  attemptId = '',
} = {}) {
  if (!Array.isArray(entries)) return Object.freeze([]);
  const cleanComponentId = sanitizeNonEmptyString(componentId);
  const cleanActiveRevision = sanitizeNonEmptyString(activeRevision);
  const cleanRepoId = sanitizeNonEmptyString(repoId);
  const cleanAttemptId = sanitizeNonEmptyString(attemptId);
  return Object.freeze(entries.map((entry) => {
    const safeEntry = entry && typeof entry === 'object' && !Array.isArray(entry) ? entry : {};
    const id = sanitizeNonEmptyString(safeEntry.id);
    const rawKind = sanitizeNonEmptyString(safeEntry.kind);
    const kind = KNOWLEDGE_ARTIFACT_KINDS.includes(rawKind) ? rawKind : 'unknown';
    const supersededBy = sanitizeNonEmptyString(safeEntry.superseded_by) || null;
    const superseded = Boolean(supersededBy);
    const scopeComponents = sanitizeNonEmptyStringList(safeEntry.scope_components);
    const scopeMatches = !cleanComponentId || scopeComponents.length === 0 || scopeComponents.includes(cleanComponentId);
    const supportOutcome = projectEvidenceAddressableOutcome({
      intentId: id,
      revisionSha: cleanActiveRevision,
      repoId: cleanRepoId,
      attemptId: cleanAttemptId,
      evidenceRefs: safeEntry.evidence_refs,
    });
    const contradictions = sanitizeNonEmptyStringList(safeEntry.contradictions);
    const relevanceStatus = superseded
      ? 'superseded'
      : !scopeMatches
        ? 'out_of_scope'
        : 'applicable';
    const status = superseded
      ? 'superseded'
      : !scopeMatches
        ? 'out_of_scope'
        : contradictions.length > 0 || supportOutcome.contradicted_evidence_refs.length > 0
          ? 'contradicted'
          : 'applicable';
    return Object.freeze({
      id,
      kind,
      canonical_authority: sanitizeNonEmptyString(safeEntry.authority) || 'advisory',
      origin_revision: sanitizeNonEmptyString(safeEntry.origin_revision),
      active_revision: cleanActiveRevision,
      evidence_refs: supportOutcome.evidence_refs,
      rejected_evidence_count: supportOutcome.rejected_evidence_count,
      superseded_by: supersededBy,
      contradictions: Object.freeze(contradictions),
      relevance_status: relevanceStatus,
      support_status: supportOutcome.evidence_status,
      current_verified_support: supportOutcome.current_verified_proof,
      support_limitations: supportOutcome.unresolved_limitations,
      support_outcome: supportOutcome,
      applicability_status: status,
      inferred_from_prominence: false,
    });
  }));
}

export const RULE_CHANGE_REASSESSMENT_SCHEMA = 'darkmatter.rule_change_reassessment.v1';

function isRestrictedRecord(rec) {
  if (!rec || typeof rec !== 'object') return false;
  return Boolean(
    rec.accessible === false
    || rec.inaccessible === true
    || rec.restricted === true
    || rec.redacted === true
    || rec.denied === true
  );
}

function normalizeRuleVersionToken(val) {
  if (typeof val === 'number' && Number.isFinite(val)) return String(val);
  return sanitizeNonEmptyString(val);
}

export function projectRuleChangeReassessment({
  rules = [],
  decisions = [],
  obligations = [],
  freshChecks = [],
  activeRevision = '',
} = {}) {
  const cleanActiveRev = sanitizeNonEmptyString(activeRevision);
  const adoptedByRuleId = new Map();
  const proposalsByRuleId = new Map();

  if (Array.isArray(rules)) {
    for (const raw of rules) {
      if (!raw || typeof raw !== 'object' || Array.isArray(raw)) continue;
      const ruleId = sanitizeNonEmptyString(raw.rule_id !== undefined ? raw.rule_id : raw.id);
      if (!ruleId) continue;
      const status = sanitizeNonEmptyString(raw.status || 'adopted').toLowerCase();
      const restricted = isRestrictedRecord(raw);
      const version = restricted ? '' : normalizeRuleVersionToken(
        raw.adopted_version !== undefined
          ? raw.adopted_version
          : (raw.active_version !== undefined ? raw.active_version : raw.version)
      );
      const ruleHash = restricted ? '' : sanitizeNonEmptyString(raw.rule_hash !== undefined ? raw.rule_hash : raw.digest);
      const domain = restricted ? '' : sanitizeNonEmptyString(raw.domain !== undefined ? raw.domain : raw.scope);
      const rolledBackFrom = restricted ? '' : normalizeRuleVersionToken(raw.rolled_back_from);

      if (status === 'proposed' || status === 'draft' || status === 'candidate') {
        const list = proposalsByRuleId.get(ruleId) || [];
        list.push(Object.freeze({
          rule_id: ruleId,
          proposed_version: restricted ? '' : normalizeRuleVersionToken(raw.proposed_version !== undefined ? raw.proposed_version : raw.version),
          status,
          restricted,
          affects_active_decision: false,
        }));
        proposalsByRuleId.set(ruleId, list);
        continue;
      }

      adoptedByRuleId.set(ruleId, Object.freeze({
        rule_id: ruleId,
        domain,
        version,
        rule_hash: ruleHash,
        status: status || 'adopted',
        rolled_back: status === 'rolled_back' || Boolean(rolledBackFrom),
        rolled_back_from: rolledBackFrom,
        restricted,
      }));

      if (raw.proposed_version !== undefined && raw.proposed_version !== null && String(raw.proposed_version).trim() !== '') {
        const list = proposalsByRuleId.get(ruleId) || [];
        list.push(Object.freeze({
          rule_id: ruleId,
          proposed_version: restricted ? '' : normalizeRuleVersionToken(raw.proposed_version),
          status: 'proposed',
          restricted,
          affects_active_decision: false,
        }));
        proposalsByRuleId.set(ruleId, list);
      }
    }
  }

  const freshByDecisionId = new Map();
  if (Array.isArray(freshChecks)) {
    for (const fc of freshChecks) {
      if (!fc || typeof fc !== 'object' || Array.isArray(fc)) continue;
      const did = sanitizeNonEmptyString(fc.decision_id !== undefined ? fc.decision_id : fc.obligation_id);
      if (!did) continue;
      const restricted = isRestrictedRecord(fc);
      const rev = sanitizeNonEmptyString(fc.revision_sha !== undefined ? fc.revision_sha : fc.export_sha);
      const checkId = sanitizeNonEmptyString(fc.check_id !== undefined ? fc.check_id : fc.id);
      const result = restricted ? 'unknown' : normalizeVerificationResultToken(
        fc.result !== undefined ? fc.result : fc.status
      );
      const ruleVersions = {};
      if (!restricted && fc.rule_versions && typeof fc.rule_versions === 'object' && !Array.isArray(fc.rule_versions)) {
        for (const [rk, rv] of Object.entries(fc.rule_versions)) {
          const cleanRk = sanitizeNonEmptyString(rk);
          const cleanRv = normalizeRuleVersionToken(rv);
          if (cleanRk && cleanRv) ruleVersions[cleanRk] = cleanRv;
        }
      }
      if (!restricted && sanitizeNonEmptyString(fc.rule_id) && normalizeRuleVersionToken(fc.rule_version)) {
        ruleVersions[sanitizeNonEmptyString(fc.rule_id)] = normalizeRuleVersionToken(fc.rule_version);
      }
      const normEvidence = restricted
        ? normalizeEvidenceReferences([], { activeRevision: rev || cleanActiveRev })
        : normalizeEvidenceReferences(fc.evidence_refs, { activeRevision: rev || cleanActiveRev });
      const list = freshByDecisionId.get(did) || [];
      list.push(Object.freeze({
        check_id: checkId,
        decision_id: did,
        revision_sha: rev,
        result,
        recorded_at: sanitizeNonEmptyString(fc.recorded_at),
        rule_versions: Object.freeze(ruleVersions),
        evidence_refs: normEvidence.ref_ids,
        restricted,
      }));
      freshByDecisionId.set(did, list);
    }
  }

  const combined = [
    ...(Array.isArray(decisions) ? decisions : []),
    ...(Array.isArray(obligations) ? obligations : []),
  ];

  const items = [];
  let affectedCount = 0;
  let unaffectedCount = 0;
  let recheckedCount = 0;
  let unknownCount = 0;
  let inaccessibleCount = 0;

  for (const raw of combined) {
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) continue;
    const id = sanitizeNonEmptyString(
      raw.id !== undefined ? raw.id : (raw.decision_id !== undefined ? raw.decision_id : raw.obligation_id)
    );
    if (!id) continue;
    const decisionRestricted = isRestrictedRecord(raw);
    const label = decisionRestricted ? '' : sanitizeNonEmptyString(
      raw.label !== undefined ? raw.label : (raw.title !== undefined ? raw.title : raw.question)
    );
    const origRev = sanitizeNonEmptyString(
      raw.revision_sha !== undefined ? raw.revision_sha : (raw.export_sha !== undefined ? raw.export_sha : cleanActiveRev)
    );
    const origResult = decisionRestricted ? 'unknown' : (
      sanitizeNonEmptyString(
        raw.original_result !== undefined
          ? raw.original_result
          : (raw.result !== undefined ? raw.result : (raw.decision !== undefined ? raw.decision : raw.status))
      ) || 'recorded'
    );
    const normOrigEvidence = decisionRestricted
      ? normalizeEvidenceReferences([], { activeRevision: origRev })
      : normalizeEvidenceReferences(raw.evidence_refs, { activeRevision: origRev });

    const rawDeps = raw.rule_dependencies !== undefined
      ? raw.rule_dependencies
      : (raw.depends_on_rules !== undefined ? raw.depends_on_rules : raw.rule_refs);
    const depCompleteness = sanitizeNonEmptyString(raw.dependency_completeness).toLowerCase();
    const explicitIncomplete = Boolean(
      raw.dependencies_incomplete === true
      || depCompleteness === 'incomplete'
      || depCompleteness === 'partial'
      || depCompleteness === 'unknown'
    );

    const parsedDeps = [];
    let hasMalformedOrMissingDep = explicitIncomplete || !Array.isArray(rawDeps) || rawDeps.length === 0;
    let depRestricted = decisionRestricted;
    const changedRules = [];
    const adoptedRulesSnapshot = [];
    const pendingProposals = [];

    if (Array.isArray(rawDeps)) {
      for (const dep of rawDeps) {
        if (!dep || typeof dep !== 'object' || Array.isArray(dep)) {
          hasMalformedOrMissingDep = true;
          continue;
        }
        const depRuleId = sanitizeNonEmptyString(dep.rule_id !== undefined ? dep.rule_id : dep.id);
        const depRuleVer = normalizeRuleVersionToken(dep.rule_version !== undefined ? dep.rule_version : dep.version);
        const depRuleHash = sanitizeNonEmptyString(dep.rule_hash !== undefined ? dep.rule_hash : dep.digest);
        if (isRestrictedRecord(dep)) depRestricted = true;
        if (!depRuleId || !depRuleVer) {
          hasMalformedOrMissingDep = true;
          continue;
        }
        parsedDeps.push(Object.freeze({
          rule_id: depRuleId,
          rule_version: depRestricted ? '' : depRuleVer,
          rule_hash: depRestricted ? '' : depRuleHash,
        }));

        const adopted = adoptedByRuleId.get(depRuleId);
        const proposals = proposalsByRuleId.get(depRuleId) || [];
        for (const p of proposals) pendingProposals.push(p);

        if (!adopted) {
          hasMalformedOrMissingDep = true;
          continue;
        }
        if (adopted.restricted) {
          depRestricted = true;
          adoptedRulesSnapshot.push(Object.freeze({
            rule_id: adopted.rule_id,
            version: '',
            status: 'restricted',
            restricted: true,
          }));
          continue;
        }
        adoptedRulesSnapshot.push(adopted);

        const versionChanged = adopted.version !== depRuleVer;
        const hashChanged = Boolean(depRuleHash && adopted.rule_hash && depRuleHash !== adopted.rule_hash);
        if (versionChanged || hashChanged) {
          changedRules.push(Object.freeze({
            rule_id: depRuleId,
            domain: adopted.domain,
            original_version: depRuleVer,
            adopted_version: adopted.version,
            original_hash: depRuleHash,
            adopted_hash: adopted.rule_hash,
          }));
        }
      }
    }

    const matchingFreshChecks = (freshByDecisionId.get(id) || []).filter((fc) => (
      !fc.restricted
      && (!origRev || !fc.revision_sha || fc.revision_sha === origRev)
    ));
    const currentRecheck = changedRules.length > 0
      ? matchingFreshChecks.find((fc) => changedRules.every((cr) => fc.rule_versions[cr.rule_id] === cr.adopted_version)) || null
      : null;

    let reassessmentStatus = 'valid_under_adopted_rule';
    let needsReassessment = false;
    let reason = 'adopted_rule_matches_original_decision';

    if (depRestricted) {
      reassessmentStatus = 'inaccessible';
      needsReassessment = true;
      reason = 'inaccessible_decision_or_rule_details';
      inaccessibleCount += 1;
    } else if (hasMalformedOrMissingDep) {
      reassessmentStatus = 'unknown';
      needsReassessment = true;
      reason = 'incomplete_rule_dependency_relationship';
      unknownCount += 1;
    } else if (changedRules.length > 0 && currentRecheck) {
      reassessmentStatus = 'rechecked_under_adopted_rule';
      needsReassessment = false;
      reason = 'fresh_check_recorded_for_adopted_rule';
      recheckedCount += 1;
    } else if (changedRules.length > 0) {
      reassessmentStatus = 'needs_recheck_changed_requirement';
      needsReassessment = true;
      reason = 'adopted_rule_changed_since_original_decision';
      affectedCount += 1;
    } else {
      reassessmentStatus = 'valid_under_adopted_rule';
      needsReassessment = false;
      reason = pendingProposals.length > 0
        ? 'proposal_only_active_decision_unchanged'
        : 'adopted_rule_matches_original_decision';
      unaffectedCount += 1;
    }

    items.push(Object.freeze({
      id,
      label: depRestricted ? '' : label,
      original_decision: Object.freeze({
        id,
        result: depRestricted ? 'unknown' : origResult,
        revision_sha: depRestricted ? '' : origRev,
        evidence_refs: depRestricted ? Object.freeze([]) : normOrigEvidence.ref_ids,
        evidence_status: depRestricted ? 'inaccessible_evidence' : (normOrigEvidence.verified_refs.length > 0 ? 'current_verified' : (normOrigEvidence.supplied_refs.length > 0 ? 'supplied' : 'no_evidence')),
        rule_dependencies: Object.freeze(parsedDeps),
      }),
      adopted_rules: Object.freeze(adoptedRulesSnapshot),
      pending_proposals: Object.freeze(pendingProposals),
      changed_rules: depRestricted ? Object.freeze([]) : Object.freeze(changedRules),
      fresh_checks: depRestricted ? Object.freeze([]) : Object.freeze(matchingFreshChecks),
      latest_recheck: depRestricted ? null : currentRecheck,
      original_result_preserved: true,
      historical_result_still_describes_original_rule: !depRestricted,
      reassessment_status: reassessmentStatus,
      needs_reassessment: needsReassessment,
      reason,
      restricted: depRestricted,
    }));
  }

  const totalProposals = [...proposalsByRuleId.values()].reduce((acc, list) => acc + list.length, 0);

  return Object.freeze({
    schema: RULE_CHANGE_REASSESSMENT_SCHEMA,
    active_revision: cleanActiveRev,
    affected_count: affectedCount,
    unaffected_count: unaffectedCount,
    rechecked_count: recheckedCount,
    unknown_count: unknownCount,
    inaccessible_count: inaccessibleCount,
    pending_proposal_count: totalProposals,
    proposal_only: totalProposals > 0 && affectedCount === 0,
    items: Object.freeze(items),
    governance_authority: 'read_only_observation',
  });
}








export const ROLE_PERSPECTIVES = Object.freeze([
  Object.freeze({
    id: 'engineer',
    label: 'Engineer',
    shortLabel: 'Eng',
    summary: 'Spatial architecture mesh, active worktrees, PR review workbench, and local/CI proof bindings.',
    default_scale: 'repo',
    default_representation: 'mesh',
    default_sdlc_overlays: Object.freeze({ iac: false, ci: true, runtime: false, alerts: false, secrets: false }),
    default_fleet_overlay: 'validation_readiness',
    recommended_panels: Object.freeze(['pr_workbench', 'intent_plane']),
    hides_source_code: false,
    grants_readiness: false,
  }),
  Object.freeze({
    id: 'sre_oncall',
    label: 'SRE / On-Call',
    shortLabel: 'SRE',
    summary: 'Runtime topology, deployment drift rings, operational alerts, and governed delivery posture.',
    default_scale: 'repo',
    default_representation: 'mesh',
    default_sdlc_overlays: Object.freeze({ iac: true, ci: false, runtime: true, alerts: true, secrets: false }),
    default_fleet_overlay: 'runtime_alert_heat',
    recommended_panels: Object.freeze(['extensions', 'intent_plane']),
    hides_source_code: false,
    grants_readiness: false,
  }),
  Object.freeze({
    id: 'security',
    label: 'Security / CISO',
    shortLabel: 'CISO',
    summary: 'Metadata-only secret slots, cryptographic posture (CBOM), IaC trust boundaries, and alert exposure.',
    default_scale: 'repo',
    default_representation: 'mesh',
    default_sdlc_overlays: Object.freeze({ iac: true, ci: false, runtime: false, alerts: true, secrets: true }),
    default_fleet_overlay: 'secret_cbom_hygiene',
    recommended_panels: Object.freeze(['extensions', 'pr_workbench']),
    hides_source_code: false,
    grants_readiness: false,
  }),
  Object.freeze({
    id: 'release_manager',
    label: 'Product & Release',
    shortLabel: 'Prod',
    summary: 'Cross-repo release convergence matrix, contract boundaries, and delivery readiness across repositories.',
    default_scale: 'galaxy',
    default_representation: 'mesh',
    default_sdlc_overlays: Object.freeze({ iac: true, ci: true, runtime: false, alerts: false, secrets: false }),
    default_fleet_overlay: 'iac_deploy_drift',
    recommended_panels: Object.freeze(['company_matrix', 'extensions']),
    hides_source_code: false,
    grants_readiness: false,
  }),
  Object.freeze({
    id: 'executive',
    label: 'Executive / CTO',
    shortLabel: 'CTO',
    summary: 'Estate-wide engineering constellation, verified delivery denominators, and risk blind spots without source noise.',
    default_scale: 'galaxy',
    default_representation: 'governance',
    default_sdlc_overlays: Object.freeze({ iac: false, ci: false, runtime: false, alerts: false, secrets: false }),
    default_fleet_overlay: 'blind_spot_null_never_zero',
    recommended_panels: Object.freeze(['company_matrix', 'intent_plane']),
    hides_source_code: true,
    zero_surveillance: true,
    grants_readiness: false,
  }),
]);

export const ROLE_PERSPECTIVE_BY_ID = Object.freeze(
  Object.fromEntries(ROLE_PERSPECTIVES.map((r) => [r.id, r])),
);

export const SAVED_PERSPECTIVE_PRESETS = Object.freeze([
  Object.freeze({
    id: 'prod_drift',
    label: 'Prod Drift',
    description: 'Runtime deployment drift rings against accepted HEAD.',
    state: Object.freeze({ v: '1', preset: 'prod_drift', role: 'sre_oncall', scale: 'repo', repr: 'mesh', overlays: Object.freeze(['iac', 'runtime']) }),
  }),
  Object.freeze({
    id: 'oncall_triage',
    label: 'On-Call Triage',
    description: 'Active alerts, runtime health, and governed delivery posture.',
    state: Object.freeze({ v: '1', preset: 'oncall_triage', role: 'sre_oncall', scale: 'repo', repr: 'mesh', overlays: Object.freeze(['runtime', 'alerts']) }),
  }),
  Object.freeze({
    id: 'security_blind_spots',
    label: 'Security Blind Spots',
    description: 'Weak CBOM crypto posture, key slot inventory, and IaC surfaces.',
    state: Object.freeze({ v: '1', preset: 'security_blind_spots', role: 'security', scale: 'repo', repr: 'mesh', overlays: Object.freeze(['secrets', 'alerts', 'iac']) }),
  }),
  Object.freeze({
    id: 'release_train',
    label: 'Release Train',
    description: 'Cross-repo Release-Train Convergence Matrix and dependency ribbons.',
    state: Object.freeze({ v: '1', preset: 'release_train', role: 'release_manager', scale: 'galaxy', repr: 'mesh', overlays: Object.freeze(['iac_deploy_drift']) }),
  }),
  Object.freeze({
    id: 'executive_brief',
    label: 'Executive Brief',
    description: 'Verified delivery outcomes and blind-spot ceilings across repo groups.',
    state: Object.freeze({ v: '1', preset: 'executive_brief', role: 'executive', scale: 'galaxy', repr: 'governance', overlays: Object.freeze(['blind_spot_null_never_zero']) }),
  }),
]);

export const INTENT_INTAKE_PROVIDERS = Object.freeze([
  Object.freeze({ id: 'amnion', label: 'Amnion Direct Prompt', schema: 'decapod.intent.intake.v1' }),
  Object.freeze({ id: 'github_issues', label: 'GitHub Issues', schema: 'decapod.intent.intake.v1' }),
  Object.freeze({ id: 'jira', label: 'Atlassian Jira', schema: 'decapod.intent.intake.v1' }),
  Object.freeze({ id: 'linear', label: 'Linear', schema: 'decapod.intent.intake.v1' }),
  Object.freeze({ id: 'gitlab', label: 'GitLab Issues', schema: 'decapod.intent.intake.v1' }),
  Object.freeze({ id: 'shortcut', label: 'Shortcut', schema: 'decapod.intent.intake.v1' }),
  Object.freeze({ id: 'manual', label: 'Manual Operator Intake', schema: 'decapod.intent.intake.v1' }),
]);

const INTENT_INTAKE_PROVIDER_IDS = new Set(INTENT_INTAKE_PROVIDERS.map((p) => p.id));

const FLEET_OVERLAY_ID_SET = new Set([
  'validation_readiness',
  'iac_deploy_drift',
  'runtime_alert_heat',
  'secret_cbom_hygiene',
  'blind_spot_null_never_zero',
]);

export const PERSPECTIVE_PERMALINK_CONTRACT = 'darkmatter.perspective_permalink.v1';

const PERMALINK_MAX_BYTES = 2048;
const PERMALINK_MAX_VALUE_LEN = 160;
const PERMALINK_ALLOWED_KEYS = new Set([
  'v', 'preset', 'role', 'scale', 'repr', 'slice', 'overlays',
  'focus', 'repo', 'rev', 'branch', 'tag', 'group', 'workbench',
]);
const PERMALINK_ALLOWED_OVERLAYS = new Set([
  'iac', 'ci', 'runtime', 'alerts', 'secrets',
  'validation_readiness', 'iac_deploy_drift', 'runtime_alert_heat',
  'secret_cbom_hygiene', 'blind_spot_null_never_zero',
]);
const PERMALINK_FORBIDDEN_KEY_PARTS = [
  'secret', 'token', 'password', 'passwd', 'api_key', 'apikey',
  'auth', 'bearer', 'cookie', 'credential', 'dsn', 'key', 'jwt', 'session',
];
const PERMALINK_SECRET_VALUE_PATTERNS = [
  /-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----/,
  /\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b/,
  /\bgithub_pat_[A-Za-z0-9_]{20,}\b/,
  /\b(?:AKIA|ASIA|AIDA|AROA)[0-9A-Z]{16}\b/,
  /\bsk-(?:ant-|proj-|live-|test-)?[A-Za-z0-9_-]{20,}\b/,
  /\bxox[baprs]-[A-Za-z0-9-]{10,}\b/,
  /\bAIza[0-9A-Za-z_-]{35}\b/,
  /\bhvs\.[A-Za-z0-9_-]{20,}\b/,
  /\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b/,
  /\bBearer\s+[A-Za-z0-9._~+/=-]{16,}/i,
  /DARKMATTER_SECRET_CANARY_[A-Za-z0-9_-]+/,
];
const SAFE_PERMALINK_TOKEN_RE = /^[a-zA-Z0-9._:/,@-]{1,160}$/;
const SAFE_PERMALINK_REV_RE = /^(?:HEAD|[0-9a-fA-F]{7,64})$/;

function hasSecretPattern(text) {
  const s = String(text || '');
  return PERMALINK_SECRET_VALUE_PATTERNS.some((re) => re.test(s));
}

export function serializePerspectivePermalink(rawState = {}) {
  const src = rawState && typeof rawState === 'object' ? rawState : {};
  const clean = {
    v: '1',
    preset: '',
    role: '',
    scale: '',
    repr: '',
    slice: '',
    overlays: [],
    focus: '',
    repo: '',
    rev: '',
    branch: '',
    tag: '',
    group: '',
    workbench: false,
  };
  const role = String(src.role || '').trim().toLowerCase();
  if (ROLE_PERSPECTIVE_BY_ID[role]) clean.role = role;
  const scale = String(src.scale || '').trim().toLowerCase();
  if (scale === 'repo' || scale === 'galaxy') clean.scale = scale;
  const repr = String(src.repr || '').trim().toLowerCase();
  if (REPRESENTATION_BY_ID[repr]) clean.repr = repr;

  const copyToken = (val) => {
    const s = String(val || '').trim();
    if (!s || s.length > PERMALINK_MAX_VALUE_LEN || s.includes('..') || hasSecretPattern(s)) return '';
    return SAFE_PERMALINK_TOKEN_RE.test(s) ? s : '';
  };
  clean.preset = copyToken(src.preset);
  clean.slice = copyToken(src.slice);
  clean.focus = copyToken(src.focus);
  clean.repo = copyToken(src.repo);
  clean.branch = copyToken(src.branch);
  clean.tag = copyToken(src.tag);
  clean.group = copyToken(src.group);
  const rev = String(src.rev || '').trim();
  if (SAFE_PERMALINK_REV_RE.test(rev) && !hasSecretPattern(rev)) clean.rev = rev;
  clean.workbench = Boolean(src.workbench);

  const ovInput = Array.isArray(src.overlays)
    ? src.overlays
    : (typeof src.overlays === 'string' ? src.overlays.split(',') : []);
  const ovSeen = new Set();
  for (const item of ovInput) {
    const k = String(item || '').trim().toLowerCase();
    if (PERMALINK_ALLOWED_OVERLAYS.has(k) && !ovSeen.has(k)) {
      ovSeen.add(k);
      clean.overlays.push(k);
    }
  }
  clean.overlays.sort();

  const qp = new URLSearchParams();
  qp.set('v', '1');
  if (clean.preset) qp.set('preset', clean.preset);
  if (clean.role) qp.set('role', clean.role);
  if (clean.scale) qp.set('scale', clean.scale);
  if (clean.repr) qp.set('repr', clean.repr);
  if (clean.slice) qp.set('slice', clean.slice);
  if (clean.overlays.length > 0) qp.set('overlays', clean.overlays.join(','));
  if (clean.focus) qp.set('focus', clean.focus);
  if (clean.repo) qp.set('repo', clean.repo);
  if (clean.rev) qp.set('rev', clean.rev);
  if (clean.branch) qp.set('branch', clean.branch);
  if (clean.tag) qp.set('tag', clean.tag);
  if (clean.group) qp.set('group', clean.group);
  if (clean.workbench) qp.set('workbench', '1');

  const canonicalHash = `#dm=${encodeURIComponent(qp.toString())}`;
  return Object.freeze({
    schema_version: PERSPECTIVE_PERMALINK_CONTRACT,
    ok: true,
    secret_free: true,
    canonical_hash: canonicalHash,
    state: Object.freeze({ ...clean, overlays: Object.freeze([...clean.overlays]) }),
  });
}

export function deserializePerspectivePermalink(rawInput) {
  const reject = (reason) => Object.freeze({
    schema_version: PERSPECTIVE_PERMALINK_CONTRACT,
    ok: false,
    secret_free: false,
    error: 'invalid_perspective_permalink',
    reason,
  });

  if (typeof rawInput !== 'string') return reject('non_string_input');
  const raw = rawInput.trim();
  if (!raw || raw.length > PERMALINK_MAX_BYTES) return reject('empty_or_oversized');
  for (let i = 0; i < raw.length; i++) {
    const code = raw.charCodeAt(i);
    if (code < 0x20 || code === 0x7f) return reject('control_characters');
  }
  if (hasSecretPattern(raw)) return reject('secret_pattern_detected');

  let inner = raw.replace(/^[#?]+/, '');
  if (inner.startsWith('dm=')) {
    try {
      inner = decodeURIComponent(inner.slice(3));
    } catch {
      return reject('malformed_encoding');
    }
    if (!inner || inner.length > PERMALINK_MAX_BYTES || hasSecretPattern(inner)) {
      return reject('decoded_secret_or_oversized');
    }
  }

  let params;
  try {
    params = new URLSearchParams(inner);
  } catch {
    return reject('malformed_query');
  }

  const seenKeys = new Set();
  const entries = [...params.entries()];
  if (entries.length === 0) return reject('empty_params');

  for (const [k, v] of entries) {
    const lowK = String(k || '').trim().toLowerCase();
    if (PERMALINK_FORBIDDEN_KEY_PARTS.some((part) => lowK.includes(part))) {
      return reject(`forbidden_secret_key:${lowK}`);
    }
    if (!PERMALINK_ALLOWED_KEYS.has(lowK)) return reject(`unknown_param:${lowK}`);
    if (seenKeys.has(lowK)) return reject(`duplicate_param:${lowK}`);
    seenKeys.add(lowK);
    const val = String(v || '').trim();
    if (val.length > PERMALINK_MAX_VALUE_LEN) return reject(`oversized_param:${lowK}`);
    if (val.includes('..') || hasSecretPattern(val)) return reject(`unsafe_value:${lowK}`);
  }

  const ver = String(params.get('v') || '1').trim();
  if (ver !== '1') return reject('unsupported_version');

  const role = String(params.get('role') || '').trim().toLowerCase();
  if (role && !ROLE_PERSPECTIVE_BY_ID[role]) return reject('invalid_role');

  const scale = String(params.get('scale') || '').trim().toLowerCase();
  if (scale && scale !== 'repo' && scale !== 'galaxy') return reject('invalid_scale');

  const repr = String(params.get('repr') || '').trim().toLowerCase();
  if (repr && !REPRESENTATION_BY_ID[repr]) return reject('invalid_repr');

  const rev = String(params.get('rev') || '').trim();
  if (rev && !SAFE_PERMALINK_REV_RE.test(rev)) return reject('invalid_rev');

  const overlays = [];
  const rawOv = String(params.get('overlays') || '').trim();
  if (rawOv) {
    for (const part of rawOv.split(',')) {
      const k = part.trim().toLowerCase();
      if (!k) continue;
      if (!PERMALINK_ALLOWED_OVERLAYS.has(k)) return reject(`invalid_overlay:${k}`);
      if (!overlays.includes(k)) overlays.push(k);
    }
  }

  const wbRaw = String(params.get('workbench') || '').trim().toLowerCase();
  if (wbRaw && !['0', '1', 'true', 'false'].includes(wbRaw)) return reject('invalid_workbench_flag');

  for (const field of ['preset', 'slice', 'focus', 'repo', 'branch', 'tag', 'group']) {
    const val = String(params.get(field) || '').trim();
    if (val && !SAFE_PERMALINK_TOKEN_RE.test(val)) return reject(`invalid_${field}`);
  }

  return serializePerspectivePermalink({
    v: '1',
    preset: params.get('preset') || '',
    role,
    scale,
    repr,
    slice: params.get('slice') || '',
    overlays,
    focus: params.get('focus') || '',
    repo: params.get('repo') || '',
    rev,
    branch: params.get('branch') || '',
    tag: params.get('tag') || '',
    group: params.get('group') || '',
    workbench: wbRaw === '1' || wbRaw === 'true',
  });
}

export function buildPipelineIntentRecords(model) {
  if (!model) {
    return Object.freeze({
      schema_version: 'decapod.intent.intake.v1',
      status: 'unobserved',
      grants_readiness: false,
      items: Object.freeze([]),
    });
  }
  const gt = model.governanceTruth || {};
  const ps = gt.proofSummary || {};
  const proofDenom = ps.applicable_total !== null && ps.applicable_total !== undefined
    ? `${ps.applicable_verified}/${ps.applicable_total}`
    : 'unobserved';
  const leases = Array.isArray(gt.leases) ? gt.leases : [];
  const specs = Array.isArray(gt.livingSpecs) ? gt.livingSpecs : [];
  const items = [];

  for (const plan of gt.plans || []) {
    const todoIds = Array.isArray(plan.todo_ids) ? plan.todo_ids : [];
    const activeLease = leases.find((l) => l.active && (!todoIds.length || todoIds.includes(l.task_id))) || null;
    items.push(Object.freeze({
      id: plan.id || 'plan_active',
      source_provider: plan.external_source || 'amnion',
      external_ref: plan.external_ref || '',
      title: plan.title || plan.intent || 'Governed Plan Intent',
      intent_summary: plan.intent || '',
      todo_ids: Object.freeze(todoIds),
      execution_state: activeLease ? `active_lease:${activeLease.branch || activeLease.agent_id}` : 'no_active_lease',
      spec_state: specs.length > 0 ? `${specs.length} living specs (${specs.filter((s) => s.stale).length} stale)` : 'unobserved',
      proof_denominator: proofDenom,
      proof_posture: ps.posture || 'unobserved',
      stage: ps.posture === 'exact_head_verified' ? 'verified' : (activeLease ? 'executing' : 'planned'),
      observed: true,
    }));
  }

  for (const task of model.tasks || []) {
    const tid = String(task.id || '').trim();
    if (!tid || items.some((it) => it.todo_ids.includes(tid))) continue;
    const activeLease = leases.find((l) => l.active && l.task_id === tid) || null;
    const rawDesc = String(task.description || '');
    const srcMatch = rawDesc.match(/source=([a-z_]+)/i);
    const refMatch = rawDesc.match(/external_ref=([^\s]+)/i);
    items.push(Object.freeze({
      id: tid,
      source_provider: srcMatch ? srcMatch[1].toLowerCase() : 'manual',
      external_ref: refMatch ? refMatch[1] : '',
      title: task.title || tid,
      intent_summary: rawDesc.slice(0, 160),
      todo_ids: Object.freeze([tid]),
      execution_state: activeLease ? `active_lease:${activeLease.branch || activeLease.agent_id}` : String(task.status || 'open'),
      spec_state: specs.length > 0 ? `${specs.length} living specs` : 'unobserved',
      proof_denominator: proofDenom,
      proof_posture: ps.posture || 'unobserved',
      stage: task.status === 'done' ? 'completed' : (activeLease ? 'executing' : 'queued'),
      observed: true,
    }));
  }

  return Object.freeze({
    schema_version: 'decapod.intent.intake.v1',
    status: items.length > 0 ? 'observed' : 'unobserved',
    grants_readiness: false,
    anchor: Object.freeze({
      repo_id: model.repoKey || '',
      commit_sha: model.headSha || '',
      branch: String(model.discovery?.anchor?.branch || model.raw?.mesh?.default_branch || ''),
    }),
    items: Object.freeze(items),
  });
}


export function searchWorkspaceUniverse(store, rawQuery = '') {
  const q = String(rawQuery || '').trim().toLowerCase();
  const results = [];
  const model = store?.model || null;
  const fleet = store?.fleetConstellation || null;

  const scoreMatch = (haystack, title, base = 0) => {
    if (!q) return base + 10;
    const lowHay = String(haystack || '').toLowerCase();
    const lowTitle = String(title || '').toLowerCase();
    if (lowTitle === q) return base + 1000;
    if (lowTitle.startsWith(q)) return base + 700;
    const idx = lowHay.indexOf(q);
    if (idx >= 0) return base + 400 - Math.min(idx, 200);

    let qi = 0;
    for (let i = 0; i < lowHay.length && qi < q.length; i++) {
      if (lowHay[i] === q[qi]) qi++;
    }
    if (qi === q.length && q.length >= 2) return base + 120;
    return -1;
  };


  for (const rp of ROLE_PERSPECTIVES) {
    const s = scoreMatch(`${rp.id} ${rp.label} ${rp.summary} role perspective`, rp.label, 40);
    if (s >= 0) {
      results.push({
        id: `role:${rp.id}`,
        kind: 'role_perspective',
        category: 'Role Perspective',
        title: rp.label,
        subtitle: rp.summary,
        badge: rp.shortLabel,
        score: s,
        action: { type: 'apply_role', roleId: rp.id },
      });
    }
  }
  for (const sp of SAVED_PERSPECTIVE_PRESETS) {
    const s = scoreMatch(`${sp.id} ${sp.label} ${sp.description} saved perspective`, sp.label, 35);
    if (s >= 0) {
      results.push({
        id: `preset:${sp.id}`,
        kind: 'saved_perspective',
        category: 'Saved Perspective',
        title: sp.label,
        subtitle: sp.description,
        badge: 'Preset',
        score: s,
        action: { type: 'apply_permalink', permalink: serializePerspectivePermalink(sp.state).canonical_hash },
      });
    }
  }


  for (const c of model?.components || []) {
    const hay = `${c.shortId} ${c.name || ''} ${c.layer || ''} ${c.language || ''} component module`;
    const s = scoreMatch(hay, c.shortId, 50);
    if (s >= 0) {
      results.push({
        id: `component:${c.shortId}`,
        kind: 'component',
        category: 'Component',
        title: c.shortId,
        subtitle: `${c.layer || 'module'} · ${c.fileCount || 0} files`,
        badge: c.inScc ? 'Cycle' : (c.isGoverned ? 'Tracked' : 'Module'),
        score: s,
        action: { type: 'select_component', componentId: c.shortId },
      });
    }
  }


  const anchor = model?.discovery?.anchor || model?.sdlc?.observation?.anchor || {};
  if (model?.headSha && model.headSha !== 'unknown') {
    const hay = `${model.headSha} ${model.headShort} ${anchor.branch || ''} ${anchor.tag || ''} head commit branch tag`;
    const s = scoreMatch(hay, model.headShort, 30);
    if (s >= 0) {
      results.push({
        id: `commit:${model.headSha}`,
        kind: 'revision',
        category: 'Commit / Ref',
        title: `${model.headShort}${anchor.branch ? ` (${anchor.branch})` : ''}`,
        subtitle: anchor.tag ? `Tag ${anchor.tag} · ${model.headSha}` : model.headSha,
        badge: anchor.tag || 'HEAD',
        score: s,
        action: { type: 'open_pr_workbench' },
      });
    }
  }
  for (const ep of model?.epochs || []) {
    const hay = `${ep.epoch_id} ${ep.label} ${ep.to_sha} ${ep.to_short} ${ep.headline || ''} commit epoch`;
    const s = scoreMatch(hay, ep.label, 20);
    if (s >= 0) {
      results.push({
        id: `epoch:${ep.epoch_id}`,
        kind: 'epoch',
        category: 'Commit Epoch',
        title: `${ep.label} (${ep.to_short || ''})`,
        subtitle: ep.headline || ep.source_clock_span || '',
        badge: `${ep.commit_count || 0}c`,
        score: s,
        action: { type: 'select_epoch', epochId: ep.epoch_id },
      });
    }
  }


  const gt = model?.governanceTruth || {};
  for (const cl of gt.claims || []) {
    const hay = `${cl.id} ${cl.statement} ${cl.falsifier || ''} ${cl.status || ''} claim proof`;
    const s = scoreMatch(hay, cl.statement || cl.id, 30);
    if (s >= 0) {
      results.push({
        id: `claim:${cl.id}`,
        kind: 'claim',
        category: 'Governance Claim',
        title: cl.statement || cl.id,
        subtitle: `Status: ${cl.status || 'unobserved'}`,
        badge: cl.status || 'claim',
        score: s,
        action: { type: 'open_governance' },
      });
    }
  }
  for (const sp of gt.livingSpecs || []) {
    const hay = `${sp.id} ${sp.path || ''} living spec`;
    const s = scoreMatch(hay, sp.id || sp.path, 25);
    if (s >= 0) {
      results.push({
        id: `spec:${sp.id}`,
        kind: 'living_spec',
        category: 'Living Spec',
        title: sp.path || sp.id,
        subtitle: sp.stale ? 'Stale living spec' : 'Observed living spec',
        badge: sp.stale ? 'Stale' : 'Spec',
        score: s,
        action: { type: 'open_pr_workbench' },
      });
    }
  }


  const obs = model?.sdlc?.observation || {};
  for (const iac of obs.iac_locations || []) {
    const hay = `${iac.kind} ${iac.path} ${iac.component_id || ''} ${iac.resource_name || ''} iac infra`;
    const s = scoreMatch(hay, iac.path || iac.id, 28);
    if (s >= 0) {
      results.push({
        id: `iac:${iac.id || iac.path}`,
        kind: 'iac',
        category: 'IaC Resource',
        title: iac.path || iac.id,
        subtitle: `${iac.kind || 'iac'} -> ${iac.component_id || 'repo'}`,
        badge: iac.kind || 'IaC',
        score: s,
        action: { type: 'toggle_overlay_and_focus', overlay: 'iac', componentId: iac.component_id || '' },
      });
    }
  }
  for (const rt of obs.runtime_deployments || []) {
    const hay = `${rt.name} ${rt.namespace || ''} ${rt.state || ''} ${rt.component_id || ''} runtime service prod`;
    const s = scoreMatch(hay, rt.name || rt.id, 30);
    if (s >= 0) {
      results.push({
        id: `runtime:${rt.id || rt.name}`,
        kind: 'runtime',
        category: 'Runtime Service',
        title: rt.name || rt.id,
        subtitle: `${rt.namespace || 'default'} · ${rt.state || 'unknown'}`,
        badge: rt.state || 'runtime',
        score: s,
        action: { type: 'toggle_overlay_and_focus', overlay: 'runtime', componentId: rt.component_id || '' },
      });
    }
  }
  for (const sig of [...(obs.alert_signals || []), ...(model?.sdlc?.cbom?.signals || [])]) {
    const hay = `${sig.title || ''} ${sig.kind || ''} ${sig.algorithm || ''} ${sig.severity || ''} ${sig.component_id || ''} alert cbom crypto cve`;
    const s = scoreMatch(hay, sig.title || sig.algorithm || sig.id, 32);
    if (s >= 0) {
      results.push({
        id: `signal:${sig.id || sig.title}`,
        kind: 'signal',
        category: sig.algorithm ? 'CBOM Finding' : 'Alert Signal',
        title: sig.title || sig.algorithm || sig.id,
        subtitle: `${sig.severity || 'info'} · ${sig.component_id || 'repo'}`,
        badge: sig.severity || 'signal',
        score: s,
        action: { type: 'toggle_overlay_and_focus', overlay: sig.algorithm ? 'secrets' : 'alerts', componentId: sig.component_id || '' },
      });
    }
  }
  for (const slot of model?.discovery?.secret_key_references || []) {
    const hay = `${slot} secret ref slot key`;
    const s = scoreMatch(hay, slot, 26);
    if (s >= 0) {
      results.push({
        id: `slot:${slot}`,
        kind: 'secret_slot',
        category: 'Secret Key Ref (Name Only)',
        title: String(slot),
        subtitle: 'Metadata-only key slot reference (zero secret values)',
        badge: 'Slot',
        score: s,
        action: { type: 'toggle_overlay_and_focus', overlay: 'secrets', componentId: '' },
      });
    }
  }


  for (const c of model?.sdlc?.connectors || []) {
    const hay = `${c.id} ${c.display_name} ${c.category || ''} ${c.health || ''} connector`;
    const s = scoreMatch(hay, c.display_name || c.id, 22);
    if (s >= 0) {
      results.push({
        id: `connector:${c.id}`,
        kind: 'connector',
        category: 'Connector',
        title: c.display_name || c.id,
        subtitle: `${c.category || 'connector'} · ${c.health || 'unconfigured'}`,
        badge: c.health || 'unconfigured',
        score: s,
        action: { type: 'open_extensions' },
      });
    }
  }
  for (const ad of model?.sdlc?.delivery?.adapters || []) {
    const hay = `${ad.id} ${ad.display_name} ${ad.category || ''} delivery adapter pipeline`;
    const s = scoreMatch(hay, ad.display_name || ad.id, 20);
    if (s >= 0) {
      results.push({
        id: `adapter:${ad.id}`,
        kind: 'delivery_adapter',
        category: 'Delivery Adapter',
        title: ad.display_name || ad.id,
        subtitle: `Policy mode: ${model?.sdlc?.delivery?.effective_mode || 'observe_only'}`,
        badge: 'BYO',
        score: s,
        action: { type: 'open_extensions' },
      });
    }
  }


  for (const fr of fleet?.repos || []) {
    const hay = `${fr.repo_id} ${fr.name} ${fr.org_id || ''} ${fr.anchor?.branch || ''} ${fr.anchor?.tag || ''} ${fr.anchor?.commit_sha || ''} constellation repo`;
    const s = scoreMatch(hay, fr.name || fr.repo_id, 28);
    if (s >= 0) {
      results.push({
        id: `fleet_repo:${fr.repo_id}`,
        kind: 'fleet_repo',
        category: 'Constellation Repo',
        title: fr.name || fr.repo_id,
        subtitle: `${fr.anchor?.tag || fr.anchor?.branch || 'main'} · ${fr.validation_tier || 'unobserved'}`,
        badge: fr.convergence_ceiling || 'unobserved',
        score: s,
        action: { type: 'enter_constellation', repoId: fr.repo_id },
      });
    }
  }

  results.sort((a, b) => b.score - a.score || a.title.localeCompare(b.title));
  return results.slice(0, 24);
}



export function parseInquisitionQuery(rawQuery, store) {
  const query = String(rawQuery || '').trim();
  const low = query.toLowerCase();
  const model = store?.model || null;
  const fleet = store?.fleetConstellation || null;
  const anchor = {
    repo_id: model?.repoKey || '',
    commit_sha: model?.headSha || '',
    branch: String(model?.discovery?.anchor?.branch || model?.raw?.mesh?.default_branch || ''),
    tag: String(model?.discovery?.anchor?.tag || ''),
  };

  const baseDisclosure = 'Deterministic read-only inquisition plan (grants_readiness=false). Missing domains remain explicitly unobserved.';

  if (!query) {
    return Object.freeze({
      schema_version: 'darkmatter.inquisition_plan.v1',
      op: 'inquisition.idle',
      intent_kind: 'empty',
      query,
      query_plan: 'noop()',
      filters: Object.freeze({}),
      target_anchor: Object.freeze(anchor),
      sources_inspected: Object.freeze([]),
      status: 'no_match',
      matches: Object.freeze([]),
      summary: 'Enter a natural-language question or filter token to compile a deterministic inquisition plan.',
      disclosure: baseDisclosure,
      grants_readiness: false,
    });
  }


  const sinceMatch = low.match(/(?:changed|drift|deployed).*(?:prod|staging|runtime|since)\s*(v?[0-9a-z._-]+)?/i)
    || low.match(/\bprod\s+drift\b/i);
  if (sinceMatch) {
    const sinceRef = (sinceMatch[1] && !['in', 'prod', 'staging', 'runtime', 'since'].includes(sinceMatch[1]))
      ? sinceMatch[1]
      : (anchor.tag || 'HEAD');
    const rings = model?.sdlc?.driftRings || [];
    const runtimeDeps = model?.sdlc?.observation?.runtime_deployments || [];
    const observed = rings.length > 0 || runtimeDeps.length > 0;
    const matches = rings.map((r) => ({
      id: `drift:${r.environment}`,
      title: `${r.environment} (${r.alignment})`,
      detail: r.commits_behind > 0 ? `${r.commits_behind} commits behind HEAD` : (r.commit_sha ? `anchored ${r.commit_sha.slice(0, 8)}` : 'sha_unavailable'),
    }));
    const status = !observed ? 'unobserved' : (matches.length > 0 ? 'matched' : 'no_match');
    return Object.freeze({
      schema_version: 'darkmatter.inquisition_plan.v1',
      op: 'inquisition.runtime_drift',
      intent_kind: 'prod_drift',
      query,
      query_plan: `inquisition.runtime_drift(repo="${anchor.repo_id}", since="${sinceRef}", compare_head="${String(anchor.commit_sha).slice(0, 8)}")`,
      filters: Object.freeze({ since: sinceRef, domain: 'runtime_deployments' }),
      target_anchor: Object.freeze(anchor),
      sources_inspected: Object.freeze(['sdlc.observation.runtime_deployments', 'sdlc.driftRings', 'git.epochs']),
      status,
      matches: Object.freeze(matches),
      summary: status === 'unobserved'
        ? `Runtime deployment telemetry is unobserved for ${anchor.repo_id || 'this repo'} (cannot verify what changed in prod since ${sinceRef}).`
        : `Observed ${matches.length} deployment environment ring(s) relative to HEAD (${String(anchor.commit_sha).slice(0, 8)}).`,
      disclosure: baseDisclosure,
      grants_readiness: false,
    });
  }


  const cryptoMatch = low.match(/\b(?:cbom|crypto|cipher|tls|sha-?1|md5|rsa|openssl|cve|vulnerab|quantum|secret\s+slot)\b/i);
  if (cryptoMatch) {
    const term = cryptoMatch[0].toLowerCase();
    const cbomSignals = model?.sdlc?.cbom?.signals || [];
    const cbomAlgos = model?.discovery?.cbom_posture?.algorithms || [];
    const keySlots = model?.discovery?.secret_key_references || [];
    const observed = cbomSignals.length > 0 || cbomAlgos.length > 0 || keySlots.length > 0 || Boolean(model?.discovery?.cbom_posture);
    const isCveOrPkg = /\b(cve|openssl|vulnerab)\b/i.test(low);
    const filtered = cbomSignals.filter((s) =>
      !isCveOrPkg || `${s.title || ''} ${s.algorithm || ''} ${s.summary || ''}`.toLowerCase().includes(term),
    );
    const matches = [
      ...filtered.map((s) => ({
        id: `cbom:${s.id || s.algorithm}`,
        title: s.title || s.algorithm || 'CBOM signal',
        detail: `${s.severity || 'info'} · ${s.component_id || s.path || 'repo'}`,
      })),
      ...(!isCveOrPkg ? keySlots.map((slot) => ({
        id: `slot:${slot}`,
        title: String(slot),
        detail: 'metadata-only key slot (zero values)',
      })) : []),
    ];
    const status = (isCveOrPkg && filtered.length === 0)
      ? 'unobserved'
      : (!observed ? 'unobserved' : (matches.length > 0 ? 'matched' : 'no_match'));
    return Object.freeze({
      schema_version: 'darkmatter.inquisition_plan.v1',
      op: 'inquisition.security_cbom',
      intent_kind: 'security_cbom',
      query,
      query_plan: `inquisition.security_cbom(repo="${anchor.repo_id}", filter="${term}", metadata_only=true)`,
      filters: Object.freeze({ term, metadata_only: true }),
      target_anchor: Object.freeze(anchor),
      sources_inspected: Object.freeze(['sdlc.cbom.signals', 'discovery.cbom_posture', 'discovery.secret_key_references']),
      status,
      matches: Object.freeze(matches),
      summary: status === 'unobserved'
        ? `No external CVE or package SBOM scanner is observed for "${term}" in ${anchor.repo_id || 'this repo'}.`
        : (matches.length > 0
          ? `Found ${matches.length} metadata-only cryptographic/key-slot observation(s).`
          : `Observed CBOM posture reports 0 matching findings for "${term}".`),
      disclosure: baseDisclosure,
      grants_readiness: false,
    });
  }


  if (/\b(p99|p95|latency|spike|alert|slo|incident|error\s*rate|outage)\b/i.test(low)) {
    const alerts = model?.sdlc?.observation?.alert_signals || [];
    const runtime = model?.sdlc?.observation?.runtime_deployments || [];
    const observed = alerts.length > 0 || runtime.length > 0;
    const matches = alerts.map((a) => ({
      id: `alert:${a.id || a.title}`,
      title: a.title || a.kind || 'Alert',
      detail: `${a.severity || 'info'} · ${a.component_id || 'repo'}`,
    }));
    const status = !observed ? 'unobserved' : (matches.length > 0 ? 'matched' : 'no_match');
    return Object.freeze({
      schema_version: 'darkmatter.inquisition_plan.v1',
      op: 'inquisition.runtime_alerts',
      intent_kind: 'alert_triage',
      query,
      query_plan: `inquisition.runtime_alerts(repo="${anchor.repo_id}", signal_kinds=["latency","error_rate","slo_burn"])`,
      filters: Object.freeze({ domain: 'alert_signals' }),
      target_anchor: Object.freeze(anchor),
      sources_inspected: Object.freeze(['sdlc.observation.alert_signals', 'sdlc.observation.runtime_deployments']),
      status,
      matches: Object.freeze(matches),
      summary: status === 'unobserved'
        ? 'Runtime latency/alert observability connectors are unobserved in this workspace; cannot attribute latency spikes without telemetry.'
        : (matches.length > 0
          ? `Observed ${matches.length} runtime alert signal(s) correlated to components.`
          : 'Runtime deployment observed with 0 active alert signals.'),
      disclosure: baseDisclosure,
      grants_readiness: false,
    });
  }


  if (/\b(proof|stale|blocker|claim|verified|readiness|governance|spec)\b/i.test(low)) {
    const gt = model?.governanceTruth || {};
    const ps = gt.proofSummary || {};
    const hasDenom = ps.applicable_total !== null && ps.applicable_total !== undefined;
    const matches = [];
    if (hasDenom) {
      matches.push({
        id: 'proof:summary',
        title: `Proof denominator: ${ps.applicable_verified}/${ps.applicable_total} (${ps.posture || 'unobserved'})`,
        detail: ps.receipt_id ? `receipt ${ps.receipt_id}` : 'no exact-head receipt',
      });
    }
    for (const cl of gt.claims || []) {
      matches.push({
        id: `claim:${cl.id}`,
        title: cl.statement || cl.id,
        detail: `status=${cl.status || 'unobserved'}`,
      });
    }
    const status = !hasDenom && matches.length === 0 ? 'unobserved' : (matches.length > 0 ? 'matched' : 'no_match');
    return Object.freeze({
      schema_version: 'darkmatter.inquisition_plan.v1',
      op: 'inquisition.governance_proofs',
      intent_kind: 'governance_proofs',
      query,
      query_plan: `inquisition.governance_proofs(repo="${anchor.repo_id}", candidate_sha="${String(anchor.commit_sha).slice(0, 8)}")`,
      filters: Object.freeze({ domain: 'governance_truth' }),
      target_anchor: Object.freeze(anchor),
      sources_inspected: Object.freeze(['governanceTruth.proofSummary', 'governanceTruth.claims', 'governanceTruth.livingSpecs']),
      status,
      matches: Object.freeze(matches),
      summary: status === 'unobserved'
        ? 'No candidate-bound governance proof denominators are observed for this repository.'
        : `Observed ${matches.length} governance proof/claim record(s) (posture: ${ps.posture || 'unobserved'}).`,
      disclosure: baseDisclosure,
      grants_readiness: false,
    });
  }


  if (/\b(release\s*train|constellation|cross-?repo|fleet|group|ribbon|convergence|blind\s*spot)\b/i.test(low)) {
    const repos = fleet?.repos || [];
    const ribbons = fleet?.ribbons || [];
    const observed = Boolean(fleet && repos.length > 0);
    const matches = [
      ...ribbons.map((r) => ({
        id: `ribbon:${r.ribbon_id}`,
        title: `${r.from_repo_id} -> ${r.to_repo_id} (${r.contract_name})`,
        detail: `${r.convergence_state} · ${r.drift_summary || r.kind}`,
      })),
      ...repos.filter((r) => r.blind_spot_count > 0).map((r) => ({
        id: `blindspot:${r.repo_id}`,
        title: `${r.name} (${r.blind_spot_count} blind spots)`,
        detail: (r.blind_spots || []).join(', '),
      })),
    ];
    const status = !observed ? 'unobserved' : (matches.length > 0 ? 'matched' : 'no_match');
    return Object.freeze({
      schema_version: 'darkmatter.inquisition_plan.v1',
      op: 'inquisition.fleet_constellation',
      intent_kind: 'release_train',
      query,
      query_plan: `inquisition.fleet_constellation(group="${fleet?.active_group_id || 'all'}", atomic_global_snapshot=false)`,
      filters: Object.freeze({ domain: 'fleet_constellation' }),
      target_anchor: Object.freeze(anchor),
      sources_inspected: Object.freeze(['fleetConstellation.repos', 'fleetConstellation.ribbons', 'fleetConstellation.release_train_matrix']),
      status,
      matches: Object.freeze(matches),
      summary: status === 'unobserved'
        ? 'Company constellation snapshot is not loaded yet; enter Constellation mode to observe multi-repo convergence.'
        : `Observed ${repos.length} repo(s), ${ribbons.length} cross-repo ribbon(s), overall ceiling: ${fleet.summary?.overall_ceiling_state || 'unobserved'}.`,
      disclosure: baseDisclosure,
      grants_readiness: false,
    });
  }


  const hits = searchWorkspaceUniverse(store, query);
  const status = !model && !fleet ? 'unobserved' : (hits.length > 0 ? 'matched' : 'no_match');
  return Object.freeze({
    schema_version: 'darkmatter.inquisition_plan.v1',
    op: 'inquisition.universe_search',
    intent_kind: 'structured_search',
    query,
    query_plan: `inquisition.universe_search(repo="${anchor.repo_id}", q=${JSON.stringify(query)})`,
    filters: Object.freeze({ q: query }),
    target_anchor: Object.freeze(anchor),
    sources_inspected: Object.freeze(['components', 'epochs', 'governanceTruth', 'sdlc', 'connectors', 'delivery', 'fleetConstellation']),
    status,
    matches: Object.freeze(hits.slice(0, 8).map((h) => ({
      id: h.id,
      title: h.title,
      detail: `${h.category} · ${h.subtitle}`,
      action: h.action,
    }))),
    summary: status === 'matched'
      ? `Matched ${hits.length} observed entity/perspective record(s) for "${query}".`
      : (status === 'unobserved'
        ? `Workspace observations are unavailable; cannot evaluate "${query}".`
        : `No observed components, commits, governance claims, SDLC signals, or perspectives matched "${query}".`),
    disclosure: baseDisclosure,
    grants_readiness: false,
  });
}





export const WAVE3B_COCKPIT_IDS = Object.freeze([
  'security_lens',
  'inquisition_cockpit',
  'steering_cockpit',
  'identity_cockpit',
]);

export const COMPLIANCE_VERDICT_STATES = Object.freeze([
  'Satisfied',
  'Partial',
  'Unsatisfied',
  'Unobserved',
  'NotApplicable',
]);

const FORBIDDEN_BROWSER_SECRET_KEYS = new Set([
  'secret',
  'secret_value',
  'plaintext',
  'plaintext_secret',
  'private_key',
  'kms_key_ref',
  'kms_arn',
  'signing_secret',
  'access_token',
  'refresh_token',
  'id_token',
  'api_key',
  'apikey',
  'password',
  'passwd',
  'dsn',
  'connection_string',
  'client_secret',
  'bearer_token',
  'raw_token',
  'vault_token',
  'bao_token',
  'credentials',
]);

export function stripForbiddenSecretFields(value, depth = 0) {
  if (depth > 16 || value === null || value === undefined || typeof value !== 'object') {
    return value;
  }
  if (Array.isArray(value)) {
    return value.map((item) => stripForbiddenSecretFields(item, depth + 1));
  }
  const out = {};
  for (const [k, v] of Object.entries(value)) {
    if (FORBIDDEN_BROWSER_SECRET_KEYS.has(String(k).toLowerCase().trim())) {
      continue;
    }
    out[k] = stripForbiddenSecretFields(v, depth + 1);
  }
  return out;
}





export const WAVE4A_DRAWER_IDS = Object.freeze([
  'warroom',
  'scorecards',
  'marketplace',
]);

export const MATURITY_TIERS = Object.freeze([
  'failing',
  'unobserved',
  'bronze',
  'silver',
  'gold',
  'platinum',
]);

export const MARKETPLACE_TRUST_BADGES = Object.freeze([
  'VerifiedDigest',
  'ZeroStaticSecret',
  'ReadOnlyObserved',
  'SandboxedWasmOrStdio',
  'DefaultDenyEgress',
  'Unverified',
]);

const CLIENT_PLAINTEXT_SECRET_PATTERNS = Object.freeze([
  /-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----/,
  /\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b/,
  /\bgithub_pat_[A-Za-z0-9_]{20,}\b/,
  /\b(?:AKIA|ASIA|AIDA|AROA)[0-9A-Z]{16}\b/,
  /\bsk-ant-[A-Za-z0-9_-]{20,}\b/,
  /\bsk-(?:proj-|live-|test-)?[A-Za-z0-9_-]{24,}\b/,
  /\bhvs\.[A-Za-z0-9_-]{20,}\b/,
  /\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b/,
  /\barn:aws[a-z0-9-]*:kms:[^\s"']+/i,
  /DARKMATTER_SECRET_CANARY_[A-Za-z0-9_-]+/,
]);

export function detectClientPlaintextSecret(raw) {
  const s = String(raw ?? '');
  if (!s) return false;
  return CLIENT_PLAINTEXT_SECRET_PATTERNS.some((re) => re.test(s));
}





export const WAVE4B_DRAWER_IDS = Object.freeze([
  'sandbox',
  'diligence',
  'formal',
]);

export const FORMAL_PROOF_VERDICTS = Object.freeze([
  'Unproven',
  'CounterexampleFound',
  'ProofObligationDischarged',
  'SolverTimeout',
  'SolverUnavailable',
]);

export const FORMAL_PROVER_FAMILIES = Object.freeze([
  'Kani',
  'TLA+',
  'Verus',
  'Lean',
  'PropertySymbolic',
]);

export const PARTNER_ALLOWED_SLICES = Object.freeze([
  'architecture_summary',
  'maturity_tier',
  'compliance_merkle',
  'pq_cbom_summary',
  'interface_contracts',
]);

export function isFormalProofDischarged(obligation) {
  if (!obligation || typeof obligation !== 'object') return false;
  if (obligation.invalidated_by_digest_drift === true) return false;
  const eff = String(obligation.effective_verdict || '');
  if (eff !== 'ProofObligationDischarged') return false;
  const files = Array.isArray(obligation.guarded_files) ? obligation.guarded_files : [];
  if (files.some((f) => f && f.digest_matched === false)) return false;
  return true;
}





export const CONTROL_PLANE_MANIFEST_SCHEMA = 'darkmatter.control_plane_manifest.v1';
export const AGENT_EFFECTIVE_CONFIG_SCHEMA = 'decapod.effective-config.v1';

export const CONTROL_PLANE_ROLES = Object.freeze([
  'org_admin',
  'contributor',
  'overseer',
]);

export const CONTROL_PLANE_AAL_LEVELS = Object.freeze([
  'aal1',
  'aal2',
  'aal3',
]);

export const CONTROL_PLANE_DOMAINS = Object.freeze([
  'org_seats',
  'repos_enrollment',
  'sdlc_connectors',
  'cloud_kms_pq',
  'repo_groups',
  'delivery_policy',
  'notifications_bridge',
  'finops_compliance',
  'inbound_iam',
  'outbound_broker',
  'warroom_marketplace',
  'topologies_residency',
]);

export const GOLDEN_KEY_PROTECTION_STATES = Object.freeze([
  'not_configured',
  'pending_target_verification',
  'protected',
  'revoked',
  'suspended',
]);

export const GOLDEN_KEY_SIG_ALGS = Object.freeze([
  'ed25519',
  'ecdsa_p256_sha256',
  'ed25519+ml-dsa-65',
]);

export const GOLDEN_KEY_ACTIONS = Object.freeze([
  'issue_golden_key',
  'verify_golden_key_target',
  'rotate_golden_key',
  'revoke_golden_key',
]);

export const TRAJECTORY_REPLAY_SCHEMA = 'darkmatter.trajectory_replay.v1';

export const TRAJECTORY_LINK_KINDS = Object.freeze([
  'recorded_observation',
  'inferred_link',
]);

export const TRAJECTORY_EVIDENCE_STATES = Object.freeze([
  'supported',
  'missing',
  'disputed',
  'partial',
  'withheld',
]);

function normalizeReplayLinkKind(raw) {
  const token = sanitizeNonEmptyString(raw).toLowerCase();
  if (token === 'recorded_observation' || token === 'recorded' || token === 'explicit_fk' || token === 'witnessed_effect') {
    return 'recorded_observation';
  }
  return 'inferred_link';
}

function normalizeReplayEvidenceState(raw) {
  const token = sanitizeNonEmptyString(raw).toLowerCase();
  if (token === 'supported' || token === 'verified' || token === 'observed') return 'supported';
  if (token === 'missing' || token === 'absent' || token === 'none' || token === 'unavailable') return 'missing';
  if (token === 'disputed' || token === 'conflicting' || token === 'contradictory') return 'disputed';
  if (token === 'partial' || token === 'incomplete' || token === 'truncated') return 'partial';
  if (token === 'withheld' || token === 'restricted' || token === 'redacted' || token === 'denied' || token === 'inaccessible') return 'withheld';
  return 'missing';
}

function uncertaintyNoteForEvidenceState(state) {
  switch (state) {
    case 'missing':
      return 'Uncertain: supporting evidence is missing.';
    case 'disputed':
      return 'Uncertain: supporting evidence is disputed and unresolved.';
    case 'partial':
      return 'Uncertain: supporting evidence coverage is partial.';
    case 'withheld':
      return 'Restricted details unavailable.';
    default:
      return '';
  }
}

export function createSyntheticEvidenceChangeFixture() {
  const originalRev = 'a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2';
  const originalTree = '1111111111111111111111111111111111111111';
  const currentRev = 'f6e5d4c3b2a1f6e5d4c3b2a1f6e5d4c3b2a1f6e5';
  const currentTree = '2222222222222222222222222222222222222222';

  return Object.freeze({
    schema: TRAJECTORY_REPLAY_SCHEMA,
    fixture_id: 'synthetic-evidence-change-v1',
    offline: true,
    read_only: true,
    repository: 'synthetic/transport-service',
    revisions: Object.freeze({
      original: Object.freeze({
        key: 'original',
        label: 'Original revision',
        revision_sha: originalRev,
        tree_sha: originalTree,
        fork_id: 'main',
        generation: 1,
      }),
      current: Object.freeze({
        key: 'current',
        label: 'Current revision',
        revision_sha: currentRev,
        tree_sha: currentTree,
        fork_id: 'main',
        generation: 2,
      }),
    }),
    assumptions: Object.freeze([
      Object.freeze({
        id: 'asm-stream-cap',
        statement: 'Upstream HTTP transport caps concurrent streams at 4.',
        recorded_at_revision: 'original',
        revision_sha: originalRev,
        evidence_status: 'supported',
        evidence_refs: Object.freeze(['ev:transport-spec-r1']),
        correction: Object.freeze({
          id: 'corr-stream-cap-r2',
          revision_key: 'current',
          revision_sha: currentRev,
          fork_id: 'main',
          corrected_statement: 'Upstream HTTP transport v2 supports 32 concurrent streams.',
          recorded_reason: 'Transport v2 benchmark verified 32 concurrent streams with zero pool stalls.',
          evidence_status: 'supported',
          evidence_refs: Object.freeze(['ev:transport-v2-bench-r2']),
        }),
      }),
    ]),
    events: Object.freeze([
      Object.freeze({
        id: 'evt-obs-stream-cap',
        step: 0,
        kind: 'signed_observation',
        title: 'Observe upstream stream cap at 4',
        link_kind: 'recorded_observation',
        revision_key: 'original',
        revision_sha: originalRev,
        tree_sha: originalTree,
        affected_modules: Object.freeze(['src/http_pool']),
        recorded_reason: 'Recorded load-test observation showing stream saturation at 4 concurrent streams.',
        evidence_status: 'supported',
        evidence_refs: Object.freeze(['ev:transport-spec-r1']),
        signed: true,
        signature: 'sig:ed25519:synthetic-obs-01',
        signer: 'observer-ci',
        is_authorization: false,
        assumption_links: Object.freeze([]),
      }),
      Object.freeze({
        id: 'evt-dec-batch-workaround',
        step: 1,
        kind: 'decision',
        title: 'Add 4-stream batching queue workaround',
        link_kind: 'recorded_observation',
        revision_key: 'original',
        revision_sha: originalRev,
        tree_sha: originalTree,
        affected_modules: Object.freeze(['src/http_pool', 'src/batch_queue']),
        recorded_reason: 'Queue outbound requests in batches of 4 because upstream transport caps concurrent streams at 4.',
        evidence_status: 'supported',
        evidence_refs: Object.freeze(['ev:transport-spec-r1', 'ev:dec-batch-workaround']),
        signed: false,
        recorded_action: Object.freeze({
          action: 'apply_batch_cap',
          command: 'configure-pool --max-streams 4',
          executable: false,
        }),
        assumption_links: Object.freeze([
          Object.freeze({
            assumption_id: 'asm-stream-cap',
            relation: 'explicit_dependency',
            link_kind: 'recorded_observation',
            evidence_ref: 'ev:transport-spec-r1',
          }),
        ]),
      }),
      Object.freeze({
        id: 'evt-dec-telemetry-note',
        step: 2,
        kind: 'decision',
        title: 'Emit stream concurrency histogram',
        link_kind: 'inferred_link',
        revision_key: 'original',
        revision_sha: originalRev,
        tree_sha: originalTree,
        affected_modules: Object.freeze(['src/telemetry']),
        recorded_reason: 'Record active stream concurrency histogram for dashboards; cites stream cap note for background context only.',
        evidence_status: 'supported',
        evidence_refs: Object.freeze(['ev:telemetry-design-r1']),
        signed: false,
        assumption_links: Object.freeze([
          Object.freeze({
            assumption_id: 'asm-stream-cap',
            relation: 'informational_citation',
            link_kind: 'inferred_link',
            evidence_ref: 'ev:transport-spec-r1',
          }),
        ]),
      }),
      Object.freeze({
        id: 'evt-corr-stream-cap',
        step: 3,
        kind: 'assumption_correction',
        title: 'Correct stream cap assumption to 32 streams',
        link_kind: 'recorded_observation',
        revision_key: 'current',
        revision_sha: currentRev,
        tree_sha: currentTree,
        affected_modules: Object.freeze(['src/http_pool']),
        recorded_reason: 'Transport v2 benchmark verified 32 concurrent streams with zero pool stalls.',
        evidence_status: 'supported',
        evidence_refs: Object.freeze(['ev:transport-v2-bench-r2']),
        signed: true,
        signature: 'sig:ed25519:synthetic-obs-02',
        signer: 'observer-bench',
        is_authorization: false,
        assumption_id: 'asm-stream-cap',
        assumption_links: Object.freeze([]),
      }),
    ]),
  });
}

export function evaluateDecisionEvidenceReview(rawEvent, {
  assumptions = [],
  activeRevisionKey = 'original',
  activeRevisionSha = '',
  activeForkId = 'main',
} = {}) {
  const event = rawEvent && typeof rawEvent === 'object' ? rawEvent : {};
  const restricted = isRestrictedRecord(event);
  const linkKind = normalizeReplayLinkKind(event.link_kind || event.basis);
  const isSignedObservation = Boolean(
    event.signed === true
    || sanitizeNonEmptyString(event.signature)
    || sanitizeNonEmptyString(event.kind).toLowerCase() === 'signed_observation'
  );

  if (restricted) {
    return Object.freeze({
      event_id: '',
      restricted: true,
      has_restricted_details: true,
      link_kind: linkKind,
      review_suggested: false,
      review_label: '',
      status: 'withheld',
      evidence_status: 'withheld',
      uncertainty: true,
      uncertainty_note: 'Restricted details unavailable.',
      is_authorization: false,
      authorization_status: isSignedObservation ? 'not_authorization' : 'unproven',
      observation_badge: isSignedObservation ? 'Signed observation (not authorization)' : '',
      recorded_reason: '',
      correction_reason: '',
      affected_assumptions: Object.freeze([]),
      has_recorded_action: false,
      action_executed: false,
    });
  }

  const assumptionById = new Map();
  if (Array.isArray(assumptions)) {
    for (const asm of assumptions) {
      if (!asm || typeof asm !== 'object') continue;
      const aid = sanitizeNonEmptyString(asm.id);
      if (aid) assumptionById.set(aid, asm);
    }
  }

  const eventEvidenceState = normalizeReplayEvidenceState(event.evidence_status || (Array.isArray(event.evidence_refs) && event.evidence_refs.length > 0 ? 'supported' : 'missing'));
  const rawLinks = Array.isArray(event.assumption_links) ? event.assumption_links : [];
  let hasRestrictedDetails = false;
  let reviewSuggested = false;
  let correctionReason = '';
  let worstEvidenceState = eventEvidenceState;
  const affectedAssumptions = [];

  const severity = { supported: 0, partial: 1, missing: 2, disputed: 3, withheld: 4 };
  const bumpEvidenceState = (nextState) => {
    if ((severity[nextState] ?? 0) > (severity[worstEvidenceState] ?? 0)) {
      worstEvidenceState = nextState;
    }
  };

  for (const link of rawLinks) {
    if (!link || typeof link !== 'object') continue;
    if (isRestrictedRecord(link)) {
      hasRestrictedDetails = true;
      bumpEvidenceState('withheld');
      continue;
    }
    const aid = sanitizeNonEmptyString(link.assumption_id);
    const relation = sanitizeNonEmptyString(link.relation).toLowerCase();
    const isExplicitDep = relation === 'explicit_dependency' || relation === 'depends_on';
    const asm = aid ? assumptionById.get(aid) : null;
    if (!asm) {
      if (isExplicitDep) bumpEvidenceState('missing');
      continue;
    }
    if (isRestrictedRecord(asm)) {
      hasRestrictedDetails = true;
      bumpEvidenceState('withheld');
      continue;
    }
    const asmEvidenceState = normalizeReplayEvidenceState(asm.evidence_status || 'supported');
    if (isExplicitDep) bumpEvidenceState(asmEvidenceState);

    const corr = asm.correction && typeof asm.correction === 'object' ? asm.correction : null;
    if (corr && isRestrictedRecord(corr)) {
      hasRestrictedDetails = true;
      if (isExplicitDep) bumpEvidenceState('withheld');
      continue;
    }

    const corrRevKey = sanitizeNonEmptyString(corr?.revision_key || 'current');
    const corrRevSha = sanitizeNonEmptyString(corr?.revision_sha);
    const corrFork = sanitizeNonEmptyString(corr?.fork_id || 'main');
    const forkMatches = !activeForkId || !corrFork || corrFork === activeForkId;
    const revisionApplies = Boolean(
      corr
      && forkMatches
      && activeRevisionKey !== 'original'
      && (activeRevisionKey === corrRevKey || (activeRevisionSha && corrRevSha && activeRevisionSha === corrRevSha))
    );

    if (revisionApplies && isExplicitDep) {
      const corrEvidenceState = normalizeReplayEvidenceState(corr.evidence_status || 'supported');
      bumpEvidenceState(corrEvidenceState);
      reviewSuggested = true;
      if (!correctionReason) {
        correctionReason = sanitizeNonEmptyString(corr.recorded_reason || corr.corrected_statement);
      }
      affectedAssumptions.push(Object.freeze({
        assumption_id: aid,
        relation: 'explicit_dependency',
        original_statement: sanitizeNonEmptyString(asm.statement),
        corrected_statement: sanitizeNonEmptyString(corr.corrected_statement),
        correction_reason: sanitizeNonEmptyString(corr.recorded_reason),
        evidence_status: corrEvidenceState,
      }));
    }
  }

  const uncertain = worstEvidenceState !== 'supported';
  const reviewLabel = reviewSuggested ? 'review suggested' : '';
  const status = reviewSuggested
    ? 'review_suggested'
    : (uncertain ? worstEvidenceState : 'recorded_at_revision');

  return Object.freeze({
    event_id: sanitizeNonEmptyString(event.id),
    restricted: false,
    has_restricted_details: hasRestrictedDetails,
    link_kind: linkKind,
    review_suggested: reviewSuggested,
    review_label: reviewLabel,
    status,
    evidence_status: worstEvidenceState,
    uncertainty: uncertain,
    uncertainty_note: uncertaintyNoteForEvidenceState(worstEvidenceState),
    is_authorization: false,
    authorization_status: isSignedObservation ? 'not_authorization' : 'unproven',
    observation_badge: isSignedObservation ? 'Signed observation (not authorization)' : '',
    recorded_reason: sanitizeNonEmptyString(event.recorded_reason),
    correction_reason: correctionReason,
    affected_assumptions: Object.freeze(affectedAssumptions),
    has_recorded_action: Boolean(event.recorded_action && typeof event.recorded_action === 'object'),
    action_executed: false,
  });
}

export function createTrajectoryReplayController(rawTrajectory = null, options = {}) {
  const source = rawTrajectory && typeof rawTrajectory === 'object'
    ? rawTrajectory
    : createSyntheticEvidenceChangeFixture();

  const rawRevisions = source.revisions && typeof source.revisions === 'object' ? source.revisions : {};
  const revisions = {};
  for (const [k, rev] of Object.entries(rawRevisions)) {
    if (!rev || typeof rev !== 'object') continue;
    revisions[k] = Object.freeze({
      key: sanitizeNonEmptyString(rev.key || k),
      label: sanitizeNonEmptyString(rev.label || k),
      revision_sha: sanitizeNonEmptyString(rev.revision_sha),
      tree_sha: sanitizeNonEmptyString(rev.tree_sha),
      fork_id: sanitizeNonEmptyString(rev.fork_id || 'main'),
      generation: Number.isFinite(Number(rev.generation)) ? Number(rev.generation) : 0,
    });
  }
  const revisionKeys = Object.keys(revisions);
  const defaultRevKey = revisions.original ? 'original' : (revisionKeys[0] || 'original');
  const rawAssumptions = Array.isArray(source.assumptions) ? source.assumptions : [];
  const rawEvents = Array.isArray(source.events) ? source.events : [];

  const visibleEvents = [];
  let hasRestrictedRecords = false;
  for (let i = 0; i < rawEvents.length; i += 1) {
    const ev = rawEvents[i];
    if (!ev || typeof ev !== 'object') continue;
    if (isRestrictedRecord(ev)) {
      hasRestrictedRecords = true;
      continue;
    }
    const id = sanitizeNonEmptyString(ev.id) || `step-${i}`;
    const affectedModules = Array.isArray(ev.affected_modules)
      ? [...new Set(ev.affected_modules.map((m) => sanitizeNonEmptyString(m)).filter(Boolean))]
      : [];
    visibleEvents.push(Object.freeze({
      ...ev,
      id,
      step: visibleEvents.length,
      title: sanitizeNonEmptyString(ev.title) || id,
      link_kind: normalizeReplayLinkKind(ev.link_kind || ev.basis),
      affected_modules: Object.freeze(affectedModules),
      evidence_refs: Object.freeze(
        Array.isArray(ev.evidence_refs)
          ? ev.evidence_refs.map((r) => sanitizeNonEmptyString(r)).filter(Boolean)
          : []
      ),
      signed: Boolean(ev.signed === true || sanitizeNonEmptyString(ev.signature) || sanitizeNonEmptyString(ev.kind).toLowerCase() === 'signed_observation'),
      is_authorization: false,
    }));
  }

  let stepIndex = 0;
  let activeRevisionKey = revisions[options.initialRevisionKey] ? options.initialRevisionKey : defaultRevKey;
  let selectedEventId = null;
  let selectedModuleId = null;
  let detailsOpen = false;
  let focusTarget = 'replay-list';
  let priorSelection = null;
  const bookmarks = new Map();
  const listeners = new Set();
  const executedActions = 0;

  function activeRevision() {
    return revisions[activeRevisionKey] || Object.freeze({
      key: activeRevisionKey,
      label: activeRevisionKey,
      revision_sha: '',
      tree_sha: '',
      fork_id: 'main',
      generation: 0,
    });
  }

  function snapshotSelection() {
    const rev = activeRevision();
    return Object.freeze({
      stepIndex,
      selectedEventId,
      selectedModuleId,
      revisionKey: rev.key,
      revisionSha: rev.revision_sha,
      treeSha: rev.tree_sha,
      detailsOpen,
      focusTarget,
    });
  }

  function evaluateAllEvents() {
    const rev = activeRevision();
    return visibleEvents.map((ev) => {
      const review = evaluateDecisionEvidenceReview(ev, {
        assumptions: rawAssumptions,
        activeRevisionKey: rev.key,
        activeRevisionSha: rev.revision_sha,
        activeForkId: rev.fork_id,
      });
      return Object.freeze({
        id: ev.id,
        step: ev.step,
        kind: sanitizeNonEmptyString(ev.kind || 'decision'),
        title: ev.title,
        link_kind: review.link_kind,
        revision_key: sanitizeNonEmptyString(ev.revision_key || defaultRevKey),
        revision_sha: sanitizeNonEmptyString(ev.revision_sha),
        affected_modules: ev.affected_modules,
        signed: ev.signed,
        is_authorization: false,
        observation_badge: review.observation_badge,
        review_suggested: review.review_suggested,
        review_label: review.review_label,
        evidence_status: review.evidence_status,
        uncertainty: review.uncertainty,
        uncertainty_note: review.uncertainty_note,
        has_restricted_details: review.has_restricted_details,
        has_recorded_action: review.has_recorded_action,
        action_executed: false,
        recorded_action_label: review.has_recorded_action ? 'Recorded action (read-only, never executed)' : '',
        details: (detailsOpen && selectedEventId === ev.id)
          ? Object.freeze({
            recorded_reason: review.recorded_reason,
            correction_reason: review.correction_reason,
            evidence_refs: ev.evidence_refs,
            affected_assumptions: review.affected_assumptions,
            uncertainty_note: review.uncertainty_note,
            authorization_status: review.authorization_status,
            recorded_action_summary: review.has_recorded_action
              ? sanitizeNonEmptyString(ev.recorded_action?.action || 'recorded_action')
              : '',
          })
          : null,
      });
    });
  }

  function getState() {
    const rev = activeRevision();
    const evaluated = evaluateAllEvents();
    const currentEvent = evaluated[stepIndex] || null;
    const selectedEvent = selectedEventId
      ? evaluated.find((e) => e.id === selectedEventId) || null
      : null;
    const highlightedModules = currentEvent ? currentEvent.affected_modules : Object.freeze([]);
    const hasRestricted = hasRestrictedRecords || evaluated.some((e) => e.has_restricted_details);

    return Object.freeze({
      schema: TRAJECTORY_REPLAY_SCHEMA,
      offline: true,
      read_only: true,
      repository: sanitizeNonEmptyString(source.repository),
      stepIndex,
      stepCount: evaluated.length,
      canStepPrev: stepIndex > 0,
      canStepNext: stepIndex < Math.max(0, evaluated.length - 1),
      activeRevision: rev,
      revisions: Object.freeze({ ...revisions }),
      events: Object.freeze(evaluated),
      currentEvent,
      selectedEventId,
      selectedEvent,
      selectedModuleId,
      detailsOpen,
      focusTarget,
      highlightedModules,
      hasPriorSelection: priorSelection !== null,
      priorSelection,
      hasRestrictedDetails: hasRestricted,
      executedActions,
    });
  }

  function emit() {
    const snap = getState();
    for (const fn of listeners) {
      try { fn(snap); } catch (_) {}
    }
    return snap;
  }

  function clampStep(idx) {
    if (visibleEvents.length === 0) return 0;
    const n = Number(idx);
    if (!Number.isFinite(n)) return 0;
    return Math.max(0, Math.min(visibleEvents.length - 1, Math.trunc(n)));
  }

  function scrubTo(idx, { preserveSelection = false } = {}) {
    const nextIdx = clampStep(idx);
    stepIndex = nextIdx;
    if (!preserveSelection && detailsOpen) {
      selectedEventId = visibleEvents[stepIndex]?.id || null;
    }
    return emit();
  }

  function stepNext() {
    return scrubTo(stepIndex + 1);
  }

  function stepPrev() {
    return scrubTo(stepIndex - 1);
  }

  function scrubToStart() {
    return scrubTo(0);
  }

  function scrubToEnd() {
    return scrubTo(Math.max(0, visibleEvents.length - 1));
  }

  function selectEvent(eventId, { openDetails = true, moduleId = null, focus = null } = {}) {
    const idx = visibleEvents.findIndex((e) => e.id === eventId);
    if (idx === -1) return getState();
    stepIndex = idx;
    selectedEventId = visibleEvents[idx].id;
    detailsOpen = Boolean(openDetails);
    if (moduleId !== null) selectedModuleId = sanitizeNonEmptyString(moduleId) || null;
    if (focus) focusTarget = sanitizeNonEmptyString(focus) || focusTarget;
    return emit();
  }

  function toggleCurrentDetails() {
    const cur = visibleEvents[stepIndex];
    if (!cur) return getState();
    if (detailsOpen && selectedEventId === cur.id) {
      detailsOpen = false;
      selectedEventId = null;
    } else {
      selectedEventId = cur.id;
      detailsOpen = true;
    }
    return emit();
  }

  function selectModule(moduleId) {
    selectedModuleId = sanitizeNonEmptyString(moduleId) || null;
    return emit();
  }

  function saveSelectionBookmark(name = 'prior_selection') {
    const key = sanitizeNonEmptyString(name) || 'prior_selection';
    const snap = snapshotSelection();
    bookmarks.set(key, snap);
    if (key === 'prior_selection') priorSelection = snap;
    return snap;
  }

  function setRevision(revisionKey, { preservePriorSelection = true } = {}) {
    const targetKey = sanitizeNonEmptyString(revisionKey);
    if (!revisions[targetKey]) return getState();
    if (preservePriorSelection && targetKey !== activeRevisionKey) {
      priorSelection = snapshotSelection();
      bookmarks.set('prior_selection', priorSelection);
    }
    activeRevisionKey = targetKey;
    return emit();
  }

  function toggleRevision() {
    if (revisionKeys.length < 2) return getState();
    const nextKey = activeRevisionKey === 'original' && revisions.current
      ? 'current'
      : (activeRevisionKey === 'current' && revisions.original
        ? 'original'
        : revisionKeys[(revisionKeys.indexOf(activeRevisionKey) + 1) % revisionKeys.length]);
    return setRevision(nextKey, { preservePriorSelection: true });
  }

  function returnToPriorSelection(bookmarkName = 'prior_selection') {
    const target = bookmarkName === 'prior_selection'
      ? priorSelection
      : bookmarks.get(sanitizeNonEmptyString(bookmarkName));
    if (!target) return getState();
    stepIndex = clampStep(target.stepIndex);
    selectedEventId = target.selectedEventId;
    selectedModuleId = target.selectedModuleId;
    if (revisions[target.revisionKey]) activeRevisionKey = target.revisionKey;
    detailsOpen = Boolean(target.detailsOpen);
    focusTarget = target.focusTarget || 'replay-list';
    if (bookmarkName === 'prior_selection') {
      priorSelection = null;
      bookmarks.delete('prior_selection');
    }
    return emit();
  }

  function compareRevisions(eventId = null) {
    const targetId = sanitizeNonEmptyString(eventId) || selectedEventId || visibleEvents[stepIndex]?.id || '';
    const ev = visibleEvents.find((e) => e.id === targetId);
    if (!ev) return null;
    const origRev = revisions.original || activeRevision();
    const curRev = revisions.current || activeRevision();
    return Object.freeze({
      event_id: ev.id,
      original: evaluateDecisionEvidenceReview(ev, {
        assumptions: rawAssumptions,
        activeRevisionKey: origRev.key,
        activeRevisionSha: origRev.revision_sha,
        activeForkId: origRev.fork_id,
      }),
      current: evaluateDecisionEvidenceReview(ev, {
        assumptions: rawAssumptions,
        activeRevisionKey: curRev.key,
        activeRevisionSha: curRev.revision_sha,
        activeForkId: curRev.fork_id,
      }),
    });
  }

  function executeRecordedAction() {
    return Object.freeze({
      executed: false,
      blocked: true,
      read_only: true,
      reason: 'read_only_replay_never_executes_recorded_actions',
    });
  }

  function handleKeyDown(event) {
    if (!event || typeof event.key !== 'string') return false;
    const key = event.key;
    if (key === 'ArrowRight' || key === 'ArrowDown') {
      event.preventDefault?.();
      stepNext();
      return true;
    }
    if (key === 'ArrowLeft' || key === 'ArrowUp') {
      event.preventDefault?.();
      stepPrev();
      return true;
    }
    if (key === 'Home') {
      event.preventDefault?.();
      scrubToStart();
      return true;
    }
    if (key === 'End') {
      event.preventDefault?.();
      scrubToEnd();
      return true;
    }
    if (key === 'Enter' || key === ' ') {
      event.preventDefault?.();
      toggleCurrentDetails();
      return true;
    }
    if (key === 'r' || key === 'R') {
      event.preventDefault?.();
      toggleRevision();
      return true;
    }
    if ((key === 'Escape' || key === 'Backspace') && priorSelection !== null) {
      event.preventDefault?.();
      returnToPriorSelection();
      return true;
    }
    return false;
  }

  function clearPrivateState() {
    bookmarks.clear();
    priorSelection = null;
    selectedEventId = null;
    selectedModuleId = null;
    detailsOpen = false;
    stepIndex = 0;
    activeRevisionKey = defaultRevKey;
    return emit();
  }

  function subscribe(fn) {
    if (typeof fn !== 'function') return () => {};
    listeners.add(fn);
    return () => listeners.delete(fn);
  }

  return Object.freeze({
    getState,
    stepNext,
    stepPrev,
    scrubTo,
    scrubToStart,
    scrubToEnd,
    selectEvent,
    toggleCurrentDetails,
    selectModule,
    saveSelectionBookmark,
    setRevision,
    toggleRevision,
    returnToPriorSelection,
    compareRevisions,
    executeRecordedAction,
    handleKeyDown,
    clearPrivateState,
    subscribe,
  });
}

export const KNOWLEDGE_INSPECTION_SCHEMA = 'darkmatter.knowledge_inspection.v1';

export const KNOWLEDGE_LINK_KINDS = Object.freeze([
  'recorded_use',
  'inferred',
]);

export const KNOWLEDGE_COVERAGE_STATES = Object.freeze([
  'complete',
  'partial',
  'stale_cache',
  'sparse',
  'unavailable',
  'revoked',
]);

export const KNOWLEDGE_PATTERN_KINDS = Object.freeze([
  'recurring_mistakes',
  'rediscovered_solutions',
  'evidence_concentration',
  'transferable_lessons',
  'measured_outcomes',
]);

export const KNOWLEDGE_INSPECTION_INTERACTION_LIMITS = Object.freeze({
  defaultVisibleLimit: 8,
  maxVisibleLimit: 24,
});

const KNOWLEDGE_READONLY_GUARD = Object.freeze({
  can_execute: false,
  can_approve: false,
  can_mutate: false,
  mode: 'read_only_inspection',
});

function normalizeKnowledgeLinkKind(raw) {
  const token = sanitizeNonEmptyString(raw).toLowerCase();
  if (token === 'recorded_use' || token === 'recorded' || token === 'explicit' || token === 'recorded_dependency') {
    return 'recorded_use';
  }
  return 'inferred';
}

function normalizeKnowledgeAuthContext(auth = {}) {
  const src = auth && typeof auth === 'object' ? auth : {};
  const mode = sanitizeNonEmptyString(src.mode).toLowerCase() === 'hosted' ? 'hosted' : 'local';
  const accessRevoked = Boolean(
    src.accessRevoked === true
    || src.access_revoked === true
    || src.revoked === true
    || src.authorized === false
  );
  const rawScopes = src.authorizedScopes || src.authorized_scopes;
  const authorizedScopes = rawScopes instanceof Set
    ? new Set(sanitizeNonEmptyStringList([...rawScopes]))
    : (Array.isArray(rawScopes) ? new Set(sanitizeNonEmptyStringList(rawScopes)) : null);
  const rawPerms = src.grantedPermissions || src.granted_permissions;
  const grantedPermissions = rawPerms instanceof Set
    ? new Set(sanitizeNonEmptyStringList([...rawPerms]))
    : (Array.isArray(rawPerms) ? new Set(sanitizeNonEmptyStringList(rawPerms)) : null);
  const enforceScope = Boolean(src.enforceScope === true || mode === 'hosted' || authorizedScopes !== null);
  return {
    mode,
    accessRevoked,
    authorizedScopes,
    grantedPermissions,
    enforceScope,
  };
}

export function isKnowledgeRecordAuthorized(record, auth = {}) {
  if (!record || typeof record !== 'object' || Array.isArray(record)) return false;
  const ctx = normalizeKnowledgeAuthContext(auth);
  if (ctx.accessRevoked) return false;
  if (isRestrictedRecord(record)) return false;
  if (record.access_revoked === true || record.authorized === false) return false;
  const perm = sanitizeNonEmptyString(record.permission || record.access_state).toLowerCase();
  if (perm === 'denied' || perm === 'revoked' || perm === 'forbidden' || perm === 'unauthorized') {
    return false;
  }
  if (ctx.enforceScope && ctx.authorizedScopes !== null) {
    const scopeId = sanitizeNonEmptyString(record.scope_id || record.tenant_id || record.repo_id);
    if (scopeId && !ctx.authorizedScopes.has(scopeId)) {
      return false;
    }
  }
  if (ctx.grantedPermissions !== null) {
    const reqPerm = sanitizeNonEmptyString(record.required_permission);
    if (reqPerm && !ctx.grantedPermissions.has(reqPerm)) {
      return false;
    }
  }
  return true;
}

function clampKnowledgeVisibleLimit(rawLimit) {
  const n = Number(rawLimit);
  if (!Number.isFinite(n) || n < 1) return KNOWLEDGE_INSPECTION_INTERACTION_LIMITS.defaultVisibleLimit;
  return Math.min(Math.floor(n), KNOWLEDGE_INSPECTION_INTERACTION_LIMITS.maxVisibleLimit);
}

function buildEmptyPatternBucket(status, label, missingData = [], uncertainty = '') {
  return Object.freeze({
    status,
    supported: false,
    disclosure_default: 'collapsed',
    items: Object.freeze([]),
    denominator: Object.freeze({
      numerator: 0,
      denominator: null,
      denominator_known: false,
      label: sanitizeNonEmptyString(label) || 'insufficient data',
    }),
    missing_data: Object.freeze(sanitizeNonEmptyStringList(missingData)),
    uncertainty: sanitizeNonEmptyString(uncertainty) || 'Insufficient authorized data to support a pattern claim.',
  });
}

export function projectKnowledgePatterns({
  patternRecords = {},
  sources = [],
  coverage = {},
  auth = {},
} = {}) {
  const ctx = normalizeKnowledgeAuthContext(auth);
  if (ctx.accessRevoked) {
    const msg = 'Unauthorized records are omitted without disclosing counts or identifiers.';
    return Object.freeze({
      recurring_mistakes: buildEmptyPatternBucket('unavailable_revoked', 'revoked scope', ['scope access revoked'], msg),
      rediscovered_solutions: buildEmptyPatternBucket('unavailable_revoked', 'revoked scope', ['scope access revoked'], msg),
      evidence_concentration: buildEmptyPatternBucket('unavailable_revoked', 'revoked scope', ['scope access revoked'], msg),
      transferable_lessons: buildEmptyPatternBucket('unavailable_revoked', 'revoked scope', ['scope access revoked'], msg),
      measured_outcomes: buildEmptyPatternBucket('unavailable_revoked', 'revoked scope', ['scope access revoked'], msg),
    });
  }

  const raw = patternRecords && typeof patternRecords === 'object' ? patternRecords : {};
  const coverageStatus = sanitizeNonEmptyString(coverage?.status).toLowerCase() || 'complete';
  const cacheStale = Boolean(coverage?.cache_stale === true || coverageStatus === 'stale_cache');
  const missingStreams = sanitizeNonEmptyStringList(coverage?.missing_streams || []);
  const baseUncertainty = [];
  if (cacheStale) baseUncertainty.push('cache is stale and may omit recent corrections');
  if (coverageStatus === 'partial' || coverageStatus === 'sparse') baseUncertainty.push(`coverage is ${coverageStatus}`);
  if (missingStreams.length > 0) baseUncertainty.push(`missing streams: ${missingStreams.join(', ')}`);
  const sharedUncertainty = baseUncertainty.length > 0 ? baseUncertainty.join('; ') : 'Bounded to currently authorized observations.';

  // 1. Recurring mistakes (>= 2 distinct authorized records with matching pattern_key)
  const rawMistakes = Array.isArray(raw.mistakes) ? raw.mistakes : [];
  const authMistakes = rawMistakes.filter((item) => isKnowledgeRecordAuthorized(item, ctx));
  const mistakeGroups = new Map();
  for (const m of authMistakes) {
    const key = sanitizeNonEmptyString(m.pattern_key || m.category || m.kind);
    if (!key) continue;
    const list = mistakeGroups.get(key) || [];
    list.push(m);
    mistakeGroups.set(key, list);
  }
  const recurringMistakeItems = [];
  for (const [key, list] of mistakeGroups.entries()) {
    if (list.length >= 2) {
      const sampleIds = list.map((x) => sanitizeNonEmptyString(x.id)).filter(Boolean).slice(0, 6);
      recurringMistakeItems.push(Object.freeze({
        pattern_key: key,
        label: sanitizeNonEmptyString(list[0].label || list[0].summary) || key,
        occurrences: list.length,
        sample_ids: Object.freeze(sampleIds),
        link_kind: list.every((x) => normalizeKnowledgeLinkKind(x.link_kind) === 'recorded_use') ? 'recorded_use' : 'inferred',
        denominator: Object.freeze({
          numerator: list.length,
          denominator: authMistakes.length,
          denominator_known: !cacheStale && coverageStatus === 'complete',
          label: `${list.length} of ${authMistakes.length} authorized mistake records`,
        }),
        missing_data: Object.freeze(missingStreams),
        uncertainty: sharedUncertainty,
      }));
    }
  }
  const recurringMistakes = recurringMistakeItems.length > 0
    ? Object.freeze({
      status: 'supported',
      supported: true,
      disclosure_default: 'collapsed',
      items: Object.freeze(recurringMistakeItems),
      denominator: Object.freeze({
        numerator: recurringMistakeItems.reduce((acc, it) => acc + it.occurrences, 0),
        denominator: authMistakes.length,
        denominator_known: !cacheStale && coverageStatus === 'complete',
        label: `${authMistakes.length} authorized mistake records evaluated (minimum 2 matching required)`,
      }),
      missing_data: Object.freeze(missingStreams),
      uncertainty: sharedUncertainty,
    })
    : buildEmptyPatternBucket(
      'insufficient_data',
      `${authMistakes.length} authorized mistake record(s); minimum 2 matching required`,
      missingStreams.length > 0 ? missingStreams : ['fewer than 2 matching authorized mistake records'],
      sharedUncertainty
    );

  // 2. Rediscovered solutions (>= 2 distinct authorized solution records for same problem_key without recorded reuse)
  const rawSolutions = Array.isArray(raw.solutions) ? raw.solutions : [];
  const authSolutions = rawSolutions.filter((item) => isKnowledgeRecordAuthorized(item, ctx));
  const solutionGroups = new Map();
  for (const s of authSolutions) {
    const key = sanitizeNonEmptyString(s.problem_key || s.category);
    if (!key) continue;
    const list = solutionGroups.get(key) || [];
    list.push(s);
    solutionGroups.set(key, list);
  }
  const rediscoveredItems = [];
  for (const [key, list] of solutionGroups.entries()) {
    const independent = list.filter((x) => x.reused_from_id === undefined || x.reused_from_id === null || sanitizeNonEmptyString(x.reused_from_id) === '');
    if (independent.length >= 2) {
      rediscoveredItems.push(Object.freeze({
        problem_key: key,
        label: sanitizeNonEmptyString(independent[0].label || independent[0].summary) || key,
        independent_count: independent.length,
        sample_ids: Object.freeze(independent.map((x) => sanitizeNonEmptyString(x.id)).filter(Boolean).slice(0, 6)),
        link_kind: independent.every((x) => normalizeKnowledgeLinkKind(x.link_kind) === 'recorded_use') ? 'recorded_use' : 'inferred',
        denominator: Object.freeze({
          numerator: independent.length,
          denominator: authSolutions.length,
          denominator_known: !cacheStale && coverageStatus === 'complete',
          label: `${independent.length} independent solutions out of ${authSolutions.length} authorized solution records`,
        }),
        missing_data: Object.freeze(missingStreams),
        uncertainty: sharedUncertainty,
      }));
    }
  }
  const rediscoveredSolutions = rediscoveredItems.length > 0
    ? Object.freeze({
      status: 'supported',
      supported: true,
      disclosure_default: 'collapsed',
      items: Object.freeze(rediscoveredItems),
      denominator: Object.freeze({
        numerator: rediscoveredItems.reduce((acc, it) => acc + it.independent_count, 0),
        denominator: authSolutions.length,
        denominator_known: !cacheStale && coverageStatus === 'complete',
        label: `${authSolutions.length} authorized solution records evaluated (minimum 2 independent required)`,
      }),
      missing_data: Object.freeze(missingStreams),
      uncertainty: sharedUncertainty,
    })
    : buildEmptyPatternBucket(
      'insufficient_data',
      `${authSolutions.length} authorized solution record(s); minimum 2 independent solutions required`,
      missingStreams.length > 0 ? missingStreams : ['fewer than 2 independent authorized solutions for a shared problem'],
      sharedUncertainty
    );

  // 3. Evidence concentration (>= 2 authorized evidence refs across sources/evidence_refs)
  const rawEvidence = Array.isArray(raw.evidence_refs) ? raw.evidence_refs : [];
  const authEvidence = rawEvidence.filter((item) => isKnowledgeRecordAuthorized(item, ctx));
  const concentrationMap = new Map();
  for (const ev of authEvidence) {
    const sourceKey = sanitizeNonEmptyString(ev.source_id || ev.origin || ev.path);
    if (!sourceKey) continue;
    concentrationMap.set(sourceKey, (concentrationMap.get(sourceKey) || 0) + 1);
  }
  if (concentrationMap.size === 0 && Array.isArray(sources) && sources.length >= 2) {
    for (const s of sources) {
      const sourceKey = sanitizeNonEmptyString(s.source_id || s.id || s.path);
      if (!sourceKey) continue;
      concentrationMap.set(sourceKey, (concentrationMap.get(sourceKey) || 0) + 1);
    }
  }
  const totalEvidenceCount = [...concentrationMap.values()].reduce((a, b) => a + b, 0);
  const sortedConcentration = [...concentrationMap.entries()].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]));
  const concentrationItems = totalEvidenceCount >= 2
    ? sortedConcentration.slice(0, 6).map(([sourceId, count]) => Object.freeze({
      source_id: sourceId,
      reference_count: count,
      share: Number((count / totalEvidenceCount).toFixed(4)),
      link_kind: 'recorded_use',
      denominator: Object.freeze({
        numerator: count,
        denominator: totalEvidenceCount,
        denominator_known: !cacheStale && coverageStatus === 'complete',
        label: `${count} of ${totalEvidenceCount} authorized evidence references`,
      }),
      missing_data: Object.freeze(missingStreams),
      uncertainty: sharedUncertainty,
    }))
    : [];
  const evidenceConcentration = concentrationItems.length > 0
    ? Object.freeze({
      status: 'supported',
      supported: true,
      disclosure_default: 'collapsed',
      items: Object.freeze(concentrationItems),
      denominator: Object.freeze({
        numerator: concentrationItems[0].reference_count,
        denominator: totalEvidenceCount,
        denominator_known: !cacheStale && coverageStatus === 'complete',
        label: `${totalEvidenceCount} authorized evidence references across ${concentrationMap.size} source(s)`,
      }),
      missing_data: Object.freeze(missingStreams),
      uncertainty: sharedUncertainty,
    })
    : buildEmptyPatternBucket(
      'insufficient_data',
      `${totalEvidenceCount} authorized evidence reference(s); minimum 2 required`,
      missingStreams.length > 0 ? missingStreams : ['fewer than 2 authorized evidence references'],
      sharedUncertainty
    );

  // 4. Transferable lessons (authorized lessons with explicit evidence_refs and scope_components)
  const rawLessons = Array.isArray(raw.lessons) ? raw.lessons : [];
  const authLessons = rawLessons.filter((item) => isKnowledgeRecordAuthorized(item, ctx));
  const transferableItems = [];
  for (const lesson of authLessons) {
    const id = sanitizeNonEmptyString(lesson.id);
    const title = sanitizeNonEmptyString(lesson.title || lesson.summary || lesson.label);
    const evRefs = sanitizeNonEmptyStringList(lesson.evidence_refs || []);
    const scopes = sanitizeNonEmptyStringList(lesson.scope_components || lesson.applicable_contexts || []);
    if (!id || !title || evRefs.length === 0 || scopes.length === 0) continue;
    transferableItems.push(Object.freeze({
      id,
      title,
      evidence_refs: Object.freeze(evRefs),
      applicable_contexts: Object.freeze(scopes),
      inferred_from_prominence: false,
      link_kind: normalizeKnowledgeLinkKind(lesson.link_kind || 'recorded_use'),
      denominator: Object.freeze({
        numerator: evRefs.length,
        denominator: authLessons.length,
        denominator_known: !cacheStale && coverageStatus === 'complete',
        label: `${evRefs.length} supporting evidence ref(s) across ${scopes.length} context(s)`,
      }),
      missing_data: Object.freeze(missingStreams),
      uncertainty: sanitizeNonEmptyString(lesson.uncertainty) || sharedUncertainty,
    }));
  }
  const transferableLessons = transferableItems.length > 0
    ? Object.freeze({
      status: 'supported',
      supported: true,
      disclosure_default: 'collapsed',
      items: Object.freeze(transferableItems.slice(0, 8)),
      denominator: Object.freeze({
        numerator: transferableItems.length,
        denominator: authLessons.length,
        denominator_known: !cacheStale && coverageStatus === 'complete',
        label: `${transferableItems.length} of ${authLessons.length} authorized lesson(s) have explicit evidence and scope`,
      }),
      missing_data: Object.freeze(missingStreams),
      uncertainty: sharedUncertainty,
    })
    : buildEmptyPatternBucket(
      'insufficient_data',
      `${authLessons.length} authorized lesson record(s); requires explicit evidence_refs and scope`,
      missingStreams.length > 0 ? missingStreams : ['no authorized lessons with both explicit evidence and scope'],
      sharedUncertainty
    );

  // 5. Measured outcomes (ONLY explicitly measured outcomes with numeric value, unit, and evidence_ref; reject estimated)
  const rawOutcomes = Array.isArray(raw.outcomes) ? raw.outcomes : [];
  const authOutcomes = rawOutcomes.filter((item) => isKnowledgeRecordAuthorized(item, ctx));
  const measuredItems = [];
  let rejectedEstimated = 0;
  for (const out of authOutcomes) {
    if (out.estimated === true || out.measured !== true) {
      rejectedEstimated += 1;
      continue;
    }
    const id = sanitizeNonEmptyString(out.id);
    const metric = sanitizeNonEmptyString(out.metric || out.label);
    const unit = sanitizeNonEmptyString(out.unit);
    const evidenceRef = sanitizeNonEmptyString(out.evidence_ref);
    const hasNumeric = typeof out.value === 'number' && Number.isFinite(out.value);
    const hasDelta = typeof out.before === 'number' && Number.isFinite(out.before) && typeof out.after === 'number' && Number.isFinite(out.after);
    if (!id || !metric || !unit || !evidenceRef || (!hasNumeric && !hasDelta)) continue;
    measuredItems.push(Object.freeze({
      id,
      metric,
      unit,
      value: hasNumeric ? out.value : Number((out.after - out.before).toFixed(4)),
      before: hasDelta ? out.before : null,
      after: hasDelta ? out.after : null,
      evidence_ref: evidenceRef,
      measured: true,
      estimated: false,
      link_kind: 'recorded_use',
      denominator: Object.freeze({
        numerator: typeof out.sample_size === 'number' && Number.isFinite(out.sample_size) ? out.sample_size : 1,
        denominator: typeof out.population_size === 'number' && Number.isFinite(out.population_size) ? out.population_size : null,
        denominator_known: typeof out.population_size === 'number' && Number.isFinite(out.population_size) && !cacheStale,
        label: sanitizeNonEmptyString(out.denominator_label) || 'measured authorized sample',
      }),
      missing_data: Object.freeze(missingStreams),
      uncertainty: sanitizeNonEmptyString(out.uncertainty) || sharedUncertainty,
    }));
  }
  const outcomeMissing = [...missingStreams];
  if (rejectedEstimated > 0) {
    outcomeMissing.push('unmeasured or estimated outcome claims excluded');
  }
  const measuredOutcomes = measuredItems.length > 0
    ? Object.freeze({
      status: 'supported',
      supported: true,
      disclosure_default: 'collapsed',
      items: Object.freeze(measuredItems.slice(0, 8)),
      denominator: Object.freeze({
        numerator: measuredItems.length,
        denominator: authOutcomes.length,
        denominator_known: !cacheStale && coverageStatus === 'complete',
        label: `${measuredItems.length} of ${authOutcomes.length} authorized outcome record(s) backed by direct measurement`,
      }),
      missing_data: Object.freeze(outcomeMissing),
      uncertainty: sharedUncertainty,
    })
    : buildEmptyPatternBucket(
      'insufficient_data',
      `${authOutcomes.length} authorized outcome record(s); requires measured=true, numeric value, unit, and evidence_ref`,
      outcomeMissing.length > 0 ? outcomeMissing : ['no directly measured authorized outcomes recorded'],
      sharedUncertainty
    );

  return Object.freeze({
    recurring_mistakes: recurringMistakes,
    rediscovered_solutions: rediscoveredSolutions,
    evidence_concentration: evidenceConcentration,
    transferable_lessons: transferableLessons,
    measured_outcomes: measuredOutcomes,
  });
}

export function projectDecisionKnowledgeInspection({
  decision = null,
  sources = [],
  source_revisions = null,
  dependencies = [],
  alternatives = [],
  conflicts = [],
  corrections = [],
  subsequent_corrections = null,
  affected_work = [],
  pattern_records = {},
  coverage = {},
  auth = {},
} = {}, options = {}) {
  const ctx = normalizeKnowledgeAuthContext(auth);
  const visibleLimit = clampKnowledgeVisibleLimit(options?.visibleLimit);

  // Fail-closed on revoked access or unauthorized decision: ZERO hidden IDs, counts, labels, topology, search hints, or payloads.
  if (ctx.accessRevoked || !decision || !isKnowledgeRecordAuthorized(decision, ctx)) {
    return Object.freeze({
      schema: KNOWLEDGE_INSPECTION_SCHEMA,
      authorization_scope: 'revoked',
      access_restricted: true,
      access_notice: 'Access revoked or unavailable for this scope. Unauthorized records are omitted.',
      decision: null,
      source_revisions: Object.freeze([]),
      dependencies: Object.freeze([]),
      alternatives: Object.freeze([]),
      conflicts: Object.freeze([]),
      subsequent_corrections: Object.freeze([]),
      affected_work: Object.freeze([]),
      topology_edges: Object.freeze([]),
      search_hints: Object.freeze([]),
      recorded_use_vs_inference: Object.freeze({
        recorded_count: 0,
        inferred_count: 0,
      }),
      observations_vs_permissions: Object.freeze({
        observations_grant_permissions: false,
        signed_observation_count: 0,
        authorization_note: 'Observations and signatures never grant execution or approval permissions.',
      }),
      coverage: Object.freeze({
        status: 'revoked',
        is_observed_zero: false,
        partial_or_missing: true,
        cache_stale: false,
        denominator_known: false,
        missing_streams: Object.freeze([]),
        disclosure: 'Coverage unavailable because access to this scope is revoked; absence is not implied.',
      }),
      patterns: projectKnowledgePatterns({ auth: { ...auth, accessRevoked: true } }),
      readonly_guard: KNOWLEDGE_READONLY_GUARD,
      interaction_budget: Object.freeze({
        initial_visible_limit: visibleLimit,
        max_rendered_rows: 0,
        progressive_disclosure: true,
        total_authorized_items: 0,
        truncated_for_bound: false,
      }),
    });
  }

  const safeDecision = stripForbiddenSecretFields(decision);
  const decisionId = sanitizeNonEmptyString(safeDecision.id) || 'decision_unknown';
  const decisionSummary = Object.freeze({
    id: decisionId,
    title: sanitizeNonEmptyString(safeDecision.title || safeDecision.question) || decisionId,
    chosen: sanitizeNonEmptyString(safeDecision.chosen),
    rationale: sanitizeNonEmptyString(safeDecision.rationale),
    revision_sha: sanitizeNonEmptyString(safeDecision.revision_sha || safeDecision.commit_sha),
    recorded_at: sanitizeNonEmptyString(safeDecision.recorded_at || safeDecision.timestamp),
    signed_observation: Boolean(safeDecision.signed_observation === true),
    permission_effect: 'observation_only_not_permission',
  });

  const authorizedEntityIds = new Set([decisionId]);

  // 1. Source revisions (authorized only)
  const rawSources = Array.isArray(source_revisions) ? source_revisions : (Array.isArray(sources) ? sources : []);
  const authSources = [];
  for (const raw of rawSources) {
    if (!isKnowledgeRecordAuthorized(raw, ctx)) continue;
    const clean = stripForbiddenSecretFields(raw);
    const id = sanitizeNonEmptyString(clean.source_id || clean.id);
    if (!id) continue;
    authorizedEntityIds.add(id);
    const linkKind = normalizeKnowledgeLinkKind(clean.link_kind || clean.relationship);
    const cacheStale = Boolean(clean.cache_stale === true || sanitizeNonEmptyString(clean.observation_status).toLowerCase() === 'stale_cache');
    const obsStatus = sanitizeNonEmptyString(clean.observation_status).toLowerCase() || (cacheStale ? 'stale_cache' : 'observed');
    authSources.push(Object.freeze({
      source_id: id,
      revision_sha: sanitizeNonEmptyString(clean.revision_sha || clean.commit_sha || clean.revision_ref),
      path: sanitizeNonEmptyString(clean.path),
      label: sanitizeNonEmptyString(clean.label || clean.title || clean.path) || id,
      link_kind: linkKind,
      observation_status: obsStatus,
      signed_observation: Boolean(clean.signed_observation === true),
      permission_effect: 'observation_only_not_permission',
      cache_stale: cacheStale,
      cached_at: sanitizeNonEmptyString(clean.cached_at),
      verified_at: sanitizeNonEmptyString(clean.verified_at),
    }));
  }

  // 2. Subsequent corrections (authorized only, collect superseded IDs before dependencies)
  const rawCorrections = Array.isArray(subsequent_corrections) ? subsequent_corrections : (Array.isArray(corrections) ? corrections : []);
  const authCorrections = [];
  const correctedTargetIds = new Set();
  for (const raw of rawCorrections) {
    if (!isKnowledgeRecordAuthorized(raw, ctx)) continue;
    const clean = stripForbiddenSecretFields(raw);
    const id = sanitizeNonEmptyString(clean.id);
    if (!id) continue;
    authorizedEntityIds.add(id);
    const rawSupersedes = sanitizeNonEmptyString(clean.supersedes_id || clean.target_id);
    const supersedesId = rawSupersedes && authorizedEntityIds.has(rawSupersedes) ? rawSupersedes : '';
    if (supersedesId) correctedTargetIds.add(supersedesId);
    const linkKind = normalizeKnowledgeLinkKind(clean.link_kind || 'recorded_use');
    authCorrections.push(Object.freeze({
      id,
      revision_sha: sanitizeNonEmptyString(clean.revision_sha || clean.commit_sha),
      supersedes_id: supersedesId,
      summary: sanitizeNonEmptyString(clean.summary || clean.label) || id,
      recorded_at: sanitizeNonEmptyString(clean.recorded_at || clean.timestamp),
      link_kind: linkKind,
      affects_decision: Boolean(clean.affects_decision === true || (supersedesId && supersedesId === decisionId)),
      signed_observation: Boolean(clean.signed_observation === true),
      permission_effect: 'observation_only_not_permission',
    }));
  }

  // 3. Dependencies (authorized only)
  const rawDeps = Array.isArray(dependencies) ? dependencies : [];
  const authDeps = [];
  for (const raw of rawDeps) {
    if (!isKnowledgeRecordAuthorized(raw, ctx)) continue;
    const clean = stripForbiddenSecretFields(raw);
    const id = sanitizeNonEmptyString(clean.id || clean.target_id);
    if (!id) continue;
    const targetId = sanitizeNonEmptyString(clean.target_id || clean.id);
    authorizedEntityIds.add(id);
    if (targetId) authorizedEntityIds.add(targetId);
    const linkKind = normalizeKnowledgeLinkKind(clean.link_kind || clean.relationship);
    const changedAfter = Boolean(
      clean.changed_after_decision === true
      || correctedTargetIds.has(id)
      || (targetId && correctedTargetIds.has(targetId))
    );
    const status = sanitizeNonEmptyString(clean.status).toLowerCase() || (changedAfter ? 'superseded' : 'satisfied');
    // Review suggested ONLY for explicit recorded dependencies that changed/corrected afterward
    const reviewSuggested = Boolean(linkKind === 'recorded_use' && (changedAfter || status === 'superseded' || status === 'conflicted'));
    authDeps.push(Object.freeze({
      id,
      target_id: targetId,
      label: sanitizeNonEmptyString(clean.label || clean.title) || id,
      revision_sha: sanitizeNonEmptyString(clean.revision_sha || clean.commit_sha),
      link_kind: linkKind,
      status,
      changed_after_decision: changedAfter,
      review_suggested: reviewSuggested,
    }));
  }

  // 4. Alternatives (authorized only)
  const rawAlts = Array.isArray(alternatives) ? alternatives : [];
  const authAlts = [];
  for (const raw of rawAlts) {
    if (!isKnowledgeRecordAuthorized(raw, ctx)) continue;
    const clean = stripForbiddenSecretFields(raw);
    const id = sanitizeNonEmptyString(clean.id);
    if (!id) continue;
    authorizedEntityIds.add(id);
    const dispRaw = sanitizeNonEmptyString(clean.disposition).toLowerCase();
    const disposition = ['chosen', 'rejected', 'deferred', 'unknown'].includes(dispRaw) ? dispRaw : 'unknown';
    authAlts.push(Object.freeze({
      id,
      label: sanitizeNonEmptyString(clean.label || clean.title) || id,
      disposition,
      rationale: sanitizeNonEmptyString(clean.rationale),
      link_kind: normalizeKnowledgeLinkKind(clean.link_kind || 'recorded_use'),
    }));
  }

  // 5. Conflicts (authorized only; preserve unresolved conflicts without silent winner)
  const rawConflicts = Array.isArray(conflicts) ? conflicts : [];
  const authConflicts = [];
  for (const raw of rawConflicts) {
    if (!isKnowledgeRecordAuthorized(raw, ctx)) continue;
    const clean = stripForbiddenSecretFields(raw);
    const id = sanitizeNonEmptyString(clean.id);
    if (!id) continue;
    authorizedEntityIds.add(id);
    const resRaw = sanitizeNonEmptyString(clean.resolution_status || clean.status).toLowerCase();
    const resolutionStatus = ['unresolved', 'resolved_by_correction', 'superseded'].includes(resRaw) ? resRaw : 'unresolved';
    authConflicts.push(Object.freeze({
      id,
      kind: sanitizeNonEmptyString(clean.kind) || 'contradictory_claims',
      claim_a: sanitizeNonEmptyString(clean.claim_a),
      claim_b: sanitizeNonEmptyString(clean.claim_b),
      resolution_status: resolutionStatus,
      silent_winner_picked: false,
      uncertainty_note: sanitizeNonEmptyString(clean.uncertainty_note) || (resolutionStatus === 'unresolved'
        ? 'Conflicting claims remain unresolved; both positions are preserved.'
        : 'Conflict status recorded with explicit correction lineage.'),
      link_kind: normalizeKnowledgeLinkKind(clean.link_kind || 'recorded_use'),
    }));
  }

  // 6. Affected work (authorized only)
  const rawAffected = Array.isArray(affected_work) ? affected_work : [];
  const authAffected = [];
  for (const raw of rawAffected) {
    if (!isKnowledgeRecordAuthorized(raw, ctx)) continue;
    const clean = stripForbiddenSecretFields(raw);
    const id = sanitizeNonEmptyString(clean.id);
    if (!id) continue;
    authorizedEntityIds.add(id);
    const linkKind = normalizeKnowledgeLinkKind(clean.link_kind || clean.relationship);
    const relationship = linkKind === 'recorded_use' ? 'recorded_dependency' : 'inferred_impact';
    const hasCorrection = authCorrections.length > 0 || authDeps.some((d) => d.changed_after_decision);
    const reviewSuggested = Boolean(
      linkKind === 'recorded_use' && (clean.review_suggested === true || hasCorrection)
    );
    authAffected.push(Object.freeze({
      id,
      kind: sanitizeNonEmptyString(clean.kind) || 'work_item',
      label: sanitizeNonEmptyString(clean.label || clean.title) || id,
      relationship,
      link_kind: linkKind,
      revision_sha: sanitizeNonEmptyString(clean.revision_sha || clean.commit_sha),
      review_suggested: reviewSuggested,
    }));
  }

  // Separate recorded_use vs inferred counts across authorized links
  const allLinked = [...authSources, ...authDeps, ...authAlts, ...authConflicts, ...authCorrections, ...authAffected];
  const recordedCount = allLinked.filter((item) => item.link_kind === 'recorded_use').length;
  const inferredCount = allLinked.filter((item) => item.link_kind === 'inferred').length;
  const signedObservationCount = (decisionSummary.signed_observation ? 1 : 0)
    + authSources.filter((s) => s.signed_observation).length
    + authCorrections.filter((c) => c.signed_observation).length;

  // Coverage vs Absence separation
  const cov = coverage && typeof coverage === 'object' ? coverage : {};
  const anyStaleCache = Boolean(cov.cache_stale === true || authSources.some((s) => s.cache_stale));
  const missingStreams = sanitizeNonEmptyStringList(cov.missing_streams || []);
  const rawCovStatus = sanitizeNonEmptyString(cov.status).toLowerCase();
  let covStatus = KNOWLEDGE_COVERAGE_STATES.includes(rawCovStatus) ? rawCovStatus : 'complete';
  if (anyStaleCache && covStatus === 'complete') covStatus = 'stale_cache';
  if (missingStreams.length > 0 && covStatus === 'complete') covStatus = 'partial';
  const totalObservedItems = allLinked.length;
  const isObservedZero = Boolean(
    covStatus === 'complete'
    && !anyStaleCache
    && missingStreams.length === 0
    && totalObservedItems === 0
  );
  const partialOrMissing = covStatus !== 'complete' || anyStaleCache || missingStreams.length > 0;
  let covDisclosure = '';
  if (isObservedZero) {
    covDisclosure = 'Complete coverage observed with zero linked records.';
  } else if (anyStaleCache) {
    covDisclosure = 'Cached inspection data is stale; recent revisions or corrections may not be reflected and absence is not proven.';
  } else if (covStatus === 'partial') {
    covDisclosure = sanitizeNonEmptyString(cov.partial_reason) || 'Partial coverage only; unexamined or missing streams mean absence is not proven.';
  } else if (covStatus === 'sparse') {
    covDisclosure = 'Sparse history observed; pattern claims require minimum data support and are withheld where unsupported.';
  } else if (covStatus === 'unavailable') {
    covDisclosure = 'Inspection coverage is unavailable; absence is not implied.';
  } else {
    covDisclosure = `Complete coverage across ${totalObservedItems} authorized record(s).`;
  }

  // Topology edges (strictly between authorized entities only)
  const topologyEdges = [];
  for (const s of authSources) {
    topologyEdges.push(Object.freeze({
      from: s.source_id,
      to: decisionId,
      kind: 'source_revision',
      link_kind: s.link_kind,
    }));
  }
  for (const d of authDeps) {
    topologyEdges.push(Object.freeze({
      from: decisionId,
      to: d.target_id || d.id,
      kind: 'dependency',
      link_kind: d.link_kind,
    }));
  }
  for (const aw of authAffected) {
    topologyEdges.push(Object.freeze({
      from: decisionId,
      to: aw.id,
      kind: 'affected_work',
      link_kind: aw.link_kind,
    }));
  }

  // Search hints (strictly from authorized visible records only)
  const searchHintsSet = new Set([decisionSummary.id, decisionSummary.title]);
  for (const s of authSources.slice(0, visibleLimit)) {
    searchHintsSet.add(s.source_id);
    if (s.label) searchHintsSet.add(s.label);
  }
  for (const d of authDeps.slice(0, visibleLimit)) {
    searchHintsSet.add(d.id);
    if (d.label) searchHintsSet.add(d.label);
  }
  for (const c of authCorrections.slice(0, visibleLimit)) {
    searchHintsSet.add(c.id);
  }
  const searchHints = Object.freeze([...searchHintsSet].filter(Boolean));

  const patterns = projectKnowledgePatterns({
    patternRecords: pattern_records,
    sources: authSources,
    coverage: {
      status: covStatus,
      cache_stale: anyStaleCache,
      missing_streams: missingStreams,
    },
    auth: ctx,
  });

  const maxSectionLen = Math.max(
    authSources.length,
    authDeps.length,
    authAlts.length,
    authConflicts.length,
    authCorrections.length,
    authAffected.length,
    0
  );

  return Object.freeze({
    schema: KNOWLEDGE_INSPECTION_SCHEMA,
    authorization_scope: ctx.mode === 'hosted' ? 'hosted_authorized' : 'local_readonly',
    access_restricted: false,
    access_notice: '',
    decision: decisionSummary,
    source_revisions: Object.freeze(authSources),
    dependencies: Object.freeze(authDeps),
    alternatives: Object.freeze(authAlts),
    conflicts: Object.freeze(authConflicts),
    subsequent_corrections: Object.freeze(authCorrections),
    affected_work: Object.freeze(authAffected),
    topology_edges: Object.freeze(topologyEdges),
    search_hints: searchHints,
    recorded_use_vs_inference: Object.freeze({
      recorded_count: recordedCount,
      inferred_count: inferredCount,
    }),
    observations_vs_permissions: Object.freeze({
      observations_grant_permissions: false,
      signed_observation_count: signedObservationCount,
      authorization_note: 'Observations and signatures never grant execution or approval permissions.',
    }),
    coverage: Object.freeze({
      status: covStatus,
      is_observed_zero: isObservedZero,
      partial_or_missing: partialOrMissing,
      cache_stale: anyStaleCache,
      denominator_known: !partialOrMissing,
      missing_streams: Object.freeze(missingStreams),
      disclosure: covDisclosure,
    }),
    patterns,
    readonly_guard: KNOWLEDGE_READONLY_GUARD,
    interaction_budget: Object.freeze({
      initial_visible_limit: visibleLimit,
      max_rendered_rows: Math.min(maxSectionLen, visibleLimit),
      progressive_disclosure: true,
      total_authorized_items: totalObservedItems,
      truncated_for_bound: maxSectionLen > visibleLimit,
    }),
  });
}

export function buildAuthorizedKnowledgeSearchHints(projection) {
  if (!projection || typeof projection !== 'object') return Object.freeze([]);
  if (projection.authorization_scope === 'revoked' || projection.access_restricted === true) {
    return Object.freeze([]);
  }
  return Array.isArray(projection.search_hints)
    ? Object.freeze(sanitizeNonEmptyStringList(projection.search_hints))
    : Object.freeze([]);
}

// ---------------------------------------------------------------------------
// #81: Fleet Activity & Coordination Overhead Inspection (incl. 4,000-commit day)
// ---------------------------------------------------------------------------

export const FLEET_ACTIVITY_INSPECTION_SCHEMA = 'darkmatter.fleet_activity_inspection.v1';

export const FLEET_ACTIVITY_CATEGORIES = Object.freeze([
  'productive_execution',
  'coordination',
  'passive_event',
  'retry',
  'verification',
  'unresolved',
]);

export const FLEET_TELEMETRY_QUALITIES = Object.freeze([
  'observed',
  'estimated',
  'missing',
  'cached',
]);

export const FLEET_OUTCOME_STATES = Object.freeze([
  'verified',
  'unresolved',
  'reverted',
  'unknown',
]);

export const FLEET_ACTIVITY_READONLY_GUARD = Object.freeze({
  read_only: true,
  can_execute: false,
  can_approve: false,
  can_mutate: false,
  surveillance_prohibited: true,
  unsupported_savings_claims_prohibited: true,
  commit_volume_is_not_productivity: true,
  mode: 'read_only_inspection',
});

function normalizeFleetAuthContext(auth = {}) {
  const base = normalizeKnowledgeAuthContext(auth);
  const src = auth && typeof auth === 'object' ? auth : {};
  const rawRepos = src.authorizedRepos || src.authorized_repos;
  const authorizedRepos = rawRepos instanceof Set
    ? new Set(sanitizeNonEmptyStringList([...rawRepos]))
    : (Array.isArray(rawRepos) ? new Set(sanitizeNonEmptyStringList(rawRepos)) : null);
  return {
    ...base,
    authorizedRepos,
    enforceRepo: Boolean(authorizedRepos !== null),
  };
}

export function isFleetRecordAuthorized(record, auth = {}) {
  const ctx = normalizeFleetAuthContext(auth);
  if (ctx.accessRevoked) return false;
  if (!record || typeof record !== 'object') return false;
  if (!isKnowledgeRecordAuthorized(record, ctx)) return false;
  if (ctx.enforceRepo) {
    const repoId = sanitizeNonEmptyString(record.repo_id || record.repo || record.repository);
    if (!repoId || !ctx.authorizedRepos.has(repoId)) return false;
  }
  return true;
}

export function classifyFleetActivityCategory(raw) {
  if (!raw || typeof raw !== 'object') return 'unresolved';
  if (raw.is_retry === true || raw.retry === true || raw.action_ledger?.duplicate === true) {
    return 'retry';
  }
  if (raw.action_ledger?.interrupted === true || sanitizeNonEmptyString(raw.action_ledger?.effect_outcome).toLowerCase() === 'unknown') {
    return 'unresolved';
  }
  const tokens = [
    raw.category,
    raw.activity_category,
    raw.activity_kind,
    raw.event_type,
    raw.kind,
  ].map((v) => sanitizeNonEmptyString(v).toLowerCase()).filter(Boolean);

  for (const token of tokens) {
    if (token === 'productive_execution' || token === 'execution' || token === 'implementation' || token === 'code_change' || token === 'action_completed' || token === 'commit_execution') {
      return 'productive_execution';
    }
    if (token === 'retry' || token === 'reattempt' || token === 'duplicate_attempt' || token === 'requeue' || token === 'superseded_attempt') {
      return 'retry';
    }
    if (token === 'verification' || token === 'validation' || token === 'proof' || token === 'test_run' || token === 'check' || token === 'formal_check') {
      return 'verification';
    }
    if (token === 'coordination' || token === 'handoff' || token === 'consultation' || token === 'custody' || token === 'lease' || token === 'merge_coordination' || token === 'objective') {
      return 'coordination';
    }
    if (token === 'passive_event' || token === 'passive' || token === 'heartbeat' || token === 'poll' || token === 'sync' || token === 'system' || token === 'status_ping') {
      return 'passive_event';
    }
    if (token === 'unresolved' || token === 'blocked_transition' || token === 'unknown_outcome' || token === 'interrupted' || token === 'failed' || token === 'denied' || token === 'revert') {
      return 'unresolved';
    }
  }
  return 'unresolved';
}

function normalizeTelemetryQuality(raw) {
  if (!raw || typeof raw !== 'object') return 'missing';
  if (raw.cache_stale === true || raw.from_cache === true || raw.cached === true) return 'cached';
  const token = sanitizeNonEmptyString(raw.telemetry_quality || raw.observation_status || raw.telemetry_status).toLowerCase();
  if (token === 'observed' || token === 'exact' || token === 'verified') return 'observed';
  if (token === 'estimated' || token === 'inferred' || token === 'interpolated') return 'estimated';
  if (token === 'cached' || token === 'stale_cache') return 'cached';
  if (token === 'missing' || token === 'unavailable' || token === 'unknown') return 'missing';
  if (raw.estimated === true) return 'estimated';
  if (raw.telemetry_missing === true) return 'missing';
  return 'observed';
}

function makeEmptyCategoryCounts() {
  return {
    productive_execution: 0,
    coordination: 0,
    passive_event: 0,
    retry: 0,
    verification: 0,
    unresolved: 0,
  };
}

function freezeCategoryCounts(counts) {
  return Object.freeze({
    productive_execution: counts.productive_execution || 0,
    coordination: counts.coordination || 0,
    passive_event: counts.passive_event || 0,
    retry: counts.retry || 0,
    verification: counts.verification || 0,
    unresolved: counts.unresolved || 0,
  });
}

function matchesFleetFilters(record, filters) {
  if (!filters || typeof filters !== 'object') return true;
  if (filters.harness) {
    const h = sanitizeNonEmptyString(record.harness || record.agent_harness || 'unknown').toLowerCase();
    if (h !== String(filters.harness).toLowerCase()) return false;
  }
  if (filters.session_id) {
    const s = sanitizeNonEmptyString(record.session_id || record.session);
    if (s !== String(filters.session_id)) return false;
  }
  if (filters.worktree_id) {
    const w = sanitizeNonEmptyString(record.worktree_id || record.clone_id || record.workspace_id);
    if (w !== String(filters.worktree_id)) return false;
  }
  if (filters.clone_id) {
    const c = sanitizeNonEmptyString(record.clone_id || record.worktree_id);
    if (c !== String(filters.clone_id)) return false;
  }
  if (filters.revision_sha) {
    const r = sanitizeNonEmptyString(record.revision_sha || record.commit_sha || record.sha);
    if (r !== String(filters.revision_sha)) return false;
  }
  if (filters.repo_id) {
    const repo = sanitizeNonEmptyString(record.repo_id || record.repo || record.repository);
    if (repo !== String(filters.repo_id)) return false;
  }
  return true;
}

export function projectFleetActivityInspection({
  events = [],
  commits = [],
  outcomes = [],
  coverage = {},
  auth = {},
  filters = {},
  drilldownLimit = 50,
} = {}) {
  const ctx = normalizeFleetAuthContext(auth);
  const boundedLimit = Math.max(1, Math.min(200, Number.isFinite(Number(drilldownLimit)) ? Math.floor(Number(drilldownLimit)) : 50));

  if (ctx.accessRevoked) {
    return Object.freeze({
      schema: FLEET_ACTIVITY_INSPECTION_SCHEMA,
      authorization_scope: 'revoked',
      access_restricted: true,
      access_notice: 'Access revoked or unauthorized for fleet activity inspection. Private counts, identifiers, and telemetry are omitted.',
      categories: freezeCategoryCounts(makeEmptyCategoryCounts()),
      duration_attribution: Object.freeze({
        observed_ms_by_category: freezeCategoryCounts(makeEmptyCategoryCounts()),
        estimated_ms_by_category: freezeCategoryCounts(makeEmptyCategoryCounts()),
        missing_duration_count: 0,
        observed_total_ms: 0,
        estimated_total_ms: 0,
        blended_estimate_omitted: true,
      }),
      telemetry_quality: Object.freeze({
        observed_count: 0,
        estimated_count: 0,
        missing_count: 0,
        cached_count: 0,
        cache_stale: false,
        cached_at: '',
        estimated_fields: Object.freeze([]),
        missing_streams: Object.freeze([]),
        disclosure: 'Access revoked; telemetry is omitted.',
      }),
      by_harness: Object.freeze([]),
      by_session: Object.freeze([]),
      by_worktree: Object.freeze([]),
      by_revision: Object.freeze([]),
      raw_activity: Object.freeze({
        total_events: 0,
        total_commits: 0,
        merge_commits: 0,
        revert_commits: 0,
        retry_commits: 0,
        multi_commit_outcomes: 0,
      }),
      deduplicated_outcomes: Object.freeze({
        verified_count: 0,
        unresolved_count: 0,
        reverted_count: 0,
        unknown_count: 0,
        total_distinct_outcomes: 0,
        items: Object.freeze([]),
        truncated_for_bound: false,
      }),
      coverage: Object.freeze({
        status: 'revoked',
        unknown_coverage: true,
        denominator_known: false,
        cache_stale: false,
        missing_streams: Object.freeze([]),
        unexamined_ranges: Object.freeze([]),
        disclosure: 'Access revoked; coverage and counts are withheld.',
      }),
      anti_volume_invariants: Object.freeze({
        commit_volume_is_not_productivity: true,
        surveillance_claims_omitted: true,
        unsupported_savings_claims_omitted: true,
        raw_commits_per_verified_outcome: null,
        disclosure: 'Commit volume never implies productivity; surveillance and unsupported savings claims are prohibited.',
      }),
      readonly_guard: FLEET_ACTIVITY_READONLY_GUARD,
      _drilldown_index: Object.freeze({}),
    });
  }

  const rawEvents = Array.isArray(events) ? events : [];
  const rawCommits = Array.isArray(commits) ? commits : [];
  const rawOutcomes = Array.isArray(outcomes) ? outcomes : [];

  const categoryCounts = makeEmptyCategoryCounts();
  const observedMsByCat = makeEmptyCategoryCounts();
  const estimatedMsByCat = makeEmptyCategoryCounts();
  let missingDurationCount = 0;
  let observedTotalMs = 0;
  let estimatedTotalMs = 0;

  let observedCount = 0;
  let estimatedCount = 0;
  let missingCount = 0;
  let cachedCount = 0;
  let anyStaleCache = Boolean(coverage?.cache_stale === true);
  let latestCachedAt = sanitizeNonEmptyString(coverage?.cached_at);

  const harnessMap = new Map();
  const sessionMap = new Map();
  const worktreeMap = new Map();
  const revisionMap = new Map();
  const outcomeMap = new Map();

  function touchBucket(map, key, defaults) {
    let entry = map.get(key);
    if (!entry) {
      entry = { ...defaults, categories: makeEmptyCategoryCounts(), event_count: 0, commit_count: 0, observed_telemetry: 0, estimated_telemetry: 0, missing_telemetry: 0, cached_telemetry: 0 };
      map.set(key, entry);
    }
    return entry;
  }

  function touchOutcome(outcomeId, defaults = {}) {
    let entry = outcomeMap.get(outcomeId);
    if (!entry) {
      entry = {
        outcome_id: outcomeId,
        intent_id: sanitizeNonEmptyString(defaults.intent_id || outcomeId),
        title: sanitizeNonEmptyString(defaults.title) || outcomeId,
        repo_id: sanitizeNonEmptyString(defaults.repo_id),
        revision_sha: sanitizeNonEmptyString(defaults.revision_sha),
        revisions: new Set(),
        harnesses: new Set(),
        sessions: new Set(),
        worktrees: new Set(),
        branches: new Set(),
        commits: [],
        events: [],
        proof_refs: new Set(),
        commit_count: 0,
        retry_count: 0,
        merge_count: 0,
        revert_count: 0,
        verified_evidence: false,
        reverted: false,
        unresolved_signals: 0,
        unknown_telemetry: false,
        has_explicit_attribution: Boolean(defaults.has_explicit_attribution !== false),
      };
      outcomeMap.set(outcomeId, entry);
    }
    if (defaults.title && entry.title === entry.outcome_id) entry.title = sanitizeNonEmptyString(defaults.title);
    if (defaults.repo_id && !entry.repo_id) entry.repo_id = sanitizeNonEmptyString(defaults.repo_id);
    if (defaults.revision_sha) {
      entry.revision_sha = sanitizeNonEmptyString(defaults.revision_sha);
      entry.revisions.add(entry.revision_sha);
    }
    return entry;
  }

  // Seed explicit authorized outcomes first
  for (const rawOut of rawOutcomes) {
    if (!isFleetRecordAuthorized(rawOut, ctx)) continue;
    if (!matchesFleetFilters(rawOut, filters)) continue;
    const clean = stripForbiddenSecretFields(rawOut);
    const outcomeId = sanitizeNonEmptyString(clean.outcome_id || clean.intent_id || clean.id);
    if (!outcomeId) continue;
    const entry = touchOutcome(outcomeId, {
      intent_id: clean.intent_id || outcomeId,
      title: clean.title || clean.label || outcomeId,
      repo_id: clean.repo_id || clean.repo,
      revision_sha: clean.revision_sha || clean.commit_sha,
      has_explicit_attribution: true,
    });
    if (clean.verified === true && sanitizeNonEmptyString(clean.proof_ref)) {
      entry.verified_evidence = true;
      entry.proof_refs.add(sanitizeNonEmptyString(clean.proof_ref));
    }
    if (Array.isArray(clean.proof_refs)) {
      for (const ref of sanitizeNonEmptyStringList(clean.proof_refs)) {
        entry.proof_refs.add(ref);
      }
      if (clean.verified === true && entry.proof_refs.size > 0) entry.verified_evidence = true;
    }
    if (clean.reverted === true || sanitizeNonEmptyString(clean.state).toLowerCase() === 'reverted') {
      entry.reverted = true;
    }
    if (clean.unresolved === true || sanitizeNonEmptyString(clean.state).toLowerCase() === 'unresolved') {
      entry.unresolved_signals += 1;
    }
    if (clean.unknown_telemetry === true || sanitizeNonEmptyString(clean.state).toLowerCase() === 'unknown') {
      entry.unknown_telemetry = true;
    }
  }

  // Process authorized events
  let totalAuthEvents = 0;
  for (const rawEv of rawEvents) {
    if (!isFleetRecordAuthorized(rawEv, ctx)) continue;
    if (!matchesFleetFilters(rawEv, filters)) continue;
    const clean = stripForbiddenSecretFields(rawEv);
    const category = classifyFleetActivityCategory(clean);
    if (filters.category && category !== String(filters.category).toLowerCase()) continue;

    totalAuthEvents += 1;
    categoryCounts[category] += 1;

    const quality = normalizeTelemetryQuality(clean);
    if (quality === 'observed') observedCount += 1;
    else if (quality === 'estimated') estimatedCount += 1;
    else if (quality === 'cached') {
      cachedCount += 1;
      if (clean.cache_stale === true) anyStaleCache = true;
      if (clean.cached_at && (!latestCachedAt || String(clean.cached_at) > latestCachedAt)) {
        latestCachedAt = sanitizeNonEmptyString(clean.cached_at);
      }
    } else {
      missingCount += 1;
    }

    const dur = clean.duration_ms;
    if (typeof dur === 'number' && Number.isFinite(dur) && dur >= 0 && quality !== 'missing') {
      if (quality === 'estimated' || clean.duration_estimated === true) {
        estimatedMsByCat[category] += dur;
        estimatedTotalMs += dur;
      } else {
        observedMsByCat[category] += dur;
        observedTotalMs += dur;
      }
    } else {
      missingDurationCount += 1;
    }

    const harness = sanitizeNonEmptyString(clean.harness || clean.agent_harness) || 'unknown';
    const sessionId = sanitizeNonEmptyString(clean.session_id || clean.session) || 'unknown_session';
    const worktreeId = sanitizeNonEmptyString(clean.worktree_id || clean.clone_id || clean.workspace_id) || 'unknown_worktree';
    const cloneId = sanitizeNonEmptyString(clean.clone_id || clean.worktree_id) || worktreeId;
    const revSha = sanitizeNonEmptyString(clean.revision_sha || clean.commit_sha || clean.sha) || 'unknown_revision';
    const repoId = sanitizeNonEmptyString(clean.repo_id || clean.repo || clean.repository);

    const hBucket = touchBucket(harnessMap, harness, { harness });
    hBucket.event_count += 1;
    hBucket.categories[category] += 1;
    hBucket[`${quality}_telemetry`] += 1;

    const sBucket = touchBucket(sessionMap, sessionId, { session_id: sessionId, harness, worktree_id: worktreeId });
    sBucket.event_count += 1;
    sBucket.categories[category] += 1;
    sBucket[`${quality}_telemetry`] += 1;

    const wBucket = touchBucket(worktreeMap, worktreeId, { worktree_id: worktreeId, clone_id: cloneId, repo_id: repoId });
    wBucket.event_count += 1;
    wBucket.categories[category] += 1;
    wBucket[`${quality}_telemetry`] += 1;

    const rBucket = touchBucket(revisionMap, revSha, { revision_sha: revSha, repo_id: repoId });
    rBucket.event_count += 1;
    rBucket.categories[category] += 1;
    rBucket[`${quality}_telemetry`] += 1;

    const outcomeId = sanitizeNonEmptyString(clean.outcome_id || clean.intent_id || clean.task_id);
    if (outcomeId) {
      const out = touchOutcome(outcomeId, {
        intent_id: clean.intent_id || outcomeId,
        title: clean.outcome_title || clean.summary,
        repo_id: repoId,
        revision_sha: revSha !== 'unknown_revision' ? revSha : '',
      });
      out.harnesses.add(harness);
      out.sessions.add(sessionId);
      out.worktrees.add(worktreeId);
      if (category === 'retry') out.retry_count += 1;
      if (category === 'unresolved') out.unresolved_signals += 1;
      if (quality === 'missing' || quality === 'cached') out.unknown_telemetry = true;
      if (category === 'verification' && clean.verified === true && sanitizeNonEmptyString(clean.proof_ref)) {
        out.verified_evidence = true;
        out.proof_refs.add(sanitizeNonEmptyString(clean.proof_ref));
      }
      if (out.events.length < 25) {
        out.events.push(Object.freeze({
          event_id: sanitizeNonEmptyString(clean.event_id || clean.event_identity || clean.id),
          category,
          telemetry_quality: quality,
          harness,
          session_id: sessionId,
          worktree_id: worktreeId,
          revision_sha: revSha,
          summary: sanitizeNonEmptyString(clean.summary),
        }));
      }
    }
  }

  // Process authorized commits (high-volume 4,000-commit day safe, O(N))
  let totalAuthCommits = 0;
  let mergeCommits = 0;
  let revertCommits = 0;
  let retryCommits = 0;
  const revertedShas = new Set();

  for (const rawCommit of rawCommits) {
    if (!isFleetRecordAuthorized(rawCommit, ctx)) continue;
    if (!matchesFleetFilters(rawCommit, filters)) continue;
    const clean = stripForbiddenSecretFields(rawCommit);
    const sha = sanitizeNonEmptyString(clean.sha || clean.revision_sha || clean.commit_sha);
    if (!sha) continue;

    totalAuthCommits += 1;
    const isMerge = Boolean(clean.is_merge === true);
    const isRevert = Boolean(clean.is_revert === true);
    const isRetry = Boolean(clean.is_retry === true);
    if (isMerge) mergeCommits += 1;
    if (isRevert) {
      revertCommits += 1;
      const targetSha = sanitizeNonEmptyString(clean.reverts_sha);
      if (targetSha) revertedShas.add(targetSha);
    }
    if (isRetry) retryCommits += 1;

    const quality = normalizeTelemetryQuality(clean);
    if (quality === 'observed') observedCount += 1;
    else if (quality === 'estimated') estimatedCount += 1;
    else if (quality === 'cached') {
      cachedCount += 1;
      if (clean.cache_stale === true) anyStaleCache = true;
    } else {
      missingCount += 1;
    }

    const commitCategory = isRevert
      ? 'unresolved'
      : (isRetry ? 'retry' : (isMerge ? 'coordination' : 'productive_execution'));
    categoryCounts[commitCategory] += 1;

    const harness = sanitizeNonEmptyString(clean.harness || clean.agent_harness) || 'unknown';
    const sessionId = sanitizeNonEmptyString(clean.session_id || clean.session) || 'unknown_session';
    const worktreeId = sanitizeNonEmptyString(clean.worktree_id || clean.clone_id || clean.workspace_id) || 'unknown_worktree';
    const cloneId = sanitizeNonEmptyString(clean.clone_id || clean.worktree_id) || worktreeId;
    const repoId = sanitizeNonEmptyString(clean.repo_id || clean.repo || clean.repository);
    const branch = sanitizeNonEmptyString(clean.branch);

    const hBucket = touchBucket(harnessMap, harness, { harness });
    hBucket.commit_count += 1;
    hBucket.categories[commitCategory] += 1;
    hBucket[`${quality}_telemetry`] += 1;

    const sBucket = touchBucket(sessionMap, sessionId, { session_id: sessionId, harness, worktree_id: worktreeId });
    sBucket.commit_count += 1;
    sBucket.categories[commitCategory] += 1;
    sBucket[`${quality}_telemetry`] += 1;

    const wBucket = touchBucket(worktreeMap, worktreeId, { worktree_id: worktreeId, clone_id: cloneId, repo_id: repoId });
    wBucket.commit_count += 1;
    wBucket.categories[commitCategory] += 1;
    wBucket[`${quality}_telemetry`] += 1;

    const rBucket = touchBucket(revisionMap, sha, { revision_sha: sha, repo_id: repoId });
    rBucket.commit_count += 1;
    rBucket.categories[commitCategory] += 1;
    rBucket[`${quality}_telemetry`] += 1;

    const explicitOutcomeId = sanitizeNonEmptyString(clean.outcome_id || clean.intent_id || clean.task_id);
    const outcomeId = explicitOutcomeId || `unattributed:${sha.slice(0, 12)}`;
    const out = touchOutcome(outcomeId, {
      intent_id: clean.intent_id || outcomeId,
      title: clean.outcome_title || clean.subject || outcomeId,
      repo_id: repoId,
      revision_sha: sha,
      has_explicit_attribution: Boolean(explicitOutcomeId),
    });
    out.commit_count += 1;
    if (isMerge) out.merge_count += 1;
    if (isRevert) {
      out.revert_count += 1;
      out.reverted = true;
    }
    if (isRetry) out.retry_count += 1;
    out.harnesses.add(harness);
    out.sessions.add(sessionId);
    out.worktrees.add(worktreeId);
    if (branch) out.branches.add(branch);
    if (quality === 'missing' || quality === 'cached') out.unknown_telemetry = true;

    const proofRef = sanitizeNonEmptyString(clean.proof_ref);
    if (clean.verified === true && proofRef && !isRevert) {
      out.verified_evidence = true;
      out.proof_refs.add(proofRef);
    }
    if (clean.failed_check === true || clean.unresolved === true) {
      out.unresolved_signals += 1;
    }
    if (out.commits.length < 30) {
      out.commits.push(Object.freeze({
        sha,
        branch,
        harness,
        session_id: sessionId,
        worktree_id: worktreeId,
        is_merge: isMerge,
        is_revert: isRevert,
        is_retry: isRetry,
        reverts_sha: sanitizeNonEmptyString(clean.reverts_sha),
        verified: Boolean(clean.verified === true && proofRef),
        proof_ref: proofRef,
        telemetry_quality: quality,
      }));
    }
  }

  // Finalize deduplicated outcomes
  let verifiedCount = 0;
  let unresolvedCount = 0;
  let revertedCount = 0;
  let unknownCount = 0;
  let multiCommitOutcomes = 0;
  const finalizedOutcomes = [];
  const drilldownIndex = {};

  for (const out of outcomeMap.values()) {
    if (out.commit_count > 1) multiCommitOutcomes += 1;
    const anyShaReverted = [...out.revisions].some((sha) => revertedShas.has(sha));
    if (anyShaReverted) out.reverted = true;

    let state = 'unresolved';
    if (out.reverted) {
      state = 'reverted';
      revertedCount += 1;
    } else if (!out.has_explicit_attribution && !out.verified_evidence) {
      state = 'unknown';
      unknownCount += 1;
    } else if (out.verified_evidence && out.unresolved_signals === 0 && out.proof_refs.size > 0) {
      state = 'verified';
      verifiedCount += 1;
    } else if (out.unknown_telemetry && out.unresolved_signals === 0 && !out.verified_evidence) {
      state = 'unknown';
      unknownCount += 1;
    } else {
      state = 'unresolved';
      unresolvedCount += 1;
    }

    const frozenOutcome = Object.freeze({
      outcome_id: out.outcome_id,
      intent_id: out.intent_id,
      title: out.title,
      repo_id: out.repo_id,
      revision_sha: out.revision_sha,
      state,
      commit_count: out.commit_count,
      retry_count: out.retry_count,
      merge_count: out.merge_count,
      revert_count: out.revert_count,
      harnesses: Object.freeze([...out.harnesses].sort()),
      sessions: Object.freeze([...out.sessions].sort()),
      worktrees: Object.freeze([...out.worktrees].sort()),
      branches: Object.freeze([...out.branches].sort()),
      proof_refs: Object.freeze([...out.proof_refs].sort()),
      unknown_telemetry: out.unknown_telemetry,
      sample_commits: Object.freeze(out.commits),
      sample_events: Object.freeze(out.events),
      commits_truncated: out.commit_count > out.commits.length,
    });
    finalizedOutcomes.push(frozenOutcome);
    drilldownIndex[out.outcome_id] = frozenOutcome;
  }

  finalizedOutcomes.sort((a, b) => {
    const order = { unresolved: 0, reverted: 1, unknown: 2, verified: 3 };
    return (order[a.state] - order[b.state]) || (b.commit_count - a.commit_count) || a.outcome_id.localeCompare(b.outcome_id);
  });

  // Coverage & unknown coverage disclosure
  const cov = coverage && typeof coverage === 'object' ? coverage : {};
  const missingStreams = sanitizeNonEmptyStringList(cov.missing_streams || []);
  const unexaminedRanges = sanitizeNonEmptyStringList(cov.unexamined_ranges || []);
  const estimatedFields = sanitizeNonEmptyStringList(cov.estimated_fields || []);
  const rawCovStatus = sanitizeNonEmptyString(cov.status).toLowerCase();
  let covStatus = ['complete', 'partial', 'stale_cache', 'unavailable', 'unknown'].includes(rawCovStatus) ? rawCovStatus : 'complete';
  if (anyStaleCache && covStatus === 'complete') covStatus = 'stale_cache';
  if ((missingStreams.length > 0 || unexaminedRanges.length > 0 || missingCount > 0) && covStatus === 'complete') {
    covStatus = 'partial';
  }
  const unknownCoverage = covStatus !== 'complete' || anyStaleCache || missingStreams.length > 0 || unexaminedRanges.length > 0 || missingCount > 0;
  const denominatorKnown = cov.denominator_known === false ? false : !unknownCoverage;

  const telemetryDisclosureParts = [];
  if (observedCount > 0) telemetryDisclosureParts.push(`${observedCount} observed`);
  if (estimatedCount > 0) telemetryDisclosureParts.push(`${estimatedCount} estimated (not blended with observed)`);
  if (missingCount > 0) telemetryDisclosureParts.push(`${missingCount} missing telemetry`);
  if (cachedCount > 0) telemetryDisclosureParts.push(`${cachedCount} cached${anyStaleCache ? ' (stale cache)' : ''}`);
  const telemetryDisclosure = telemetryDisclosureParts.length > 0
    ? `Telemetry breakdown: ${telemetryDisclosureParts.join(', ')}.`
    : 'No authorized fleet activity telemetry observed.';

  const covDisclosure = unknownCoverage
    ? `Partial or unknown coverage (${covStatus}): ${missingStreams.length > 0 ? `missing streams [${missingStreams.join(', ')}]` : 'missing/cached telemetry present'}; absence is not proven.`
    : `Complete coverage across ${totalAuthEvents} event(s) and ${totalAuthCommits} commit(s).`;

  const freezeBuckets = (map, sortKey) => Object.freeze(
    [...map.values()]
      .sort((a, b) => (b.commit_count + b.event_count) - (a.commit_count + a.event_count) || String(a[sortKey]).localeCompare(String(b[sortKey])))
      .slice(0, boundedLimit)
      .map((entry) => Object.freeze({
        ...entry,
        categories: freezeCategoryCounts(entry.categories),
      }))
  );

  const rawPerVerified = verifiedCount > 0 && totalAuthCommits > 0
    ? Number((totalAuthCommits / verifiedCount).toFixed(2))
    : null;

  return Object.freeze({
    schema: FLEET_ACTIVITY_INSPECTION_SCHEMA,
    authorization_scope: ctx.mode === 'hosted' ? 'hosted_authorized' : 'local_readonly',
    access_restricted: false,
    access_notice: '',
    categories: freezeCategoryCounts(categoryCounts),
    duration_attribution: Object.freeze({
      observed_ms_by_category: freezeCategoryCounts(observedMsByCat),
      estimated_ms_by_category: freezeCategoryCounts(estimatedMsByCat),
      missing_duration_count: missingDurationCount,
      observed_total_ms: observedTotalMs,
      estimated_total_ms: estimatedTotalMs,
      blended_estimate_omitted: true,
    }),
    telemetry_quality: Object.freeze({
      observed_count: observedCount,
      estimated_count: estimatedCount,
      missing_count: missingCount,
      cached_count: cachedCount,
      cache_stale: anyStaleCache,
      cached_at: latestCachedAt,
      estimated_fields: Object.freeze(estimatedFields),
      missing_streams: Object.freeze(missingStreams),
      disclosure: telemetryDisclosure,
    }),
    by_harness: freezeBuckets(harnessMap, 'harness'),
    by_session: freezeBuckets(sessionMap, 'session_id'),
    by_worktree: freezeBuckets(worktreeMap, 'worktree_id'),
    by_revision: freezeBuckets(revisionMap, 'revision_sha'),
    raw_activity: Object.freeze({
      total_events: totalAuthEvents,
      total_commits: totalAuthCommits,
      merge_commits: mergeCommits,
      revert_commits: revertCommits,
      retry_commits: retryCommits,
      multi_commit_outcomes: multiCommitOutcomes,
    }),
    deduplicated_outcomes: Object.freeze({
      verified_count: verifiedCount,
      unresolved_count: unresolvedCount,
      reverted_count: revertedCount,
      unknown_count: unknownCount,
      total_distinct_outcomes: finalizedOutcomes.length,
      items: Object.freeze(finalizedOutcomes.slice(0, boundedLimit)),
      truncated_for_bound: finalizedOutcomes.length > boundedLimit,
    }),
    coverage: Object.freeze({
      status: covStatus,
      unknown_coverage: unknownCoverage,
      denominator_known: denominatorKnown,
      cache_stale: anyStaleCache,
      missing_streams: Object.freeze(missingStreams),
      unexamined_ranges: Object.freeze(unexaminedRanges),
      disclosure: covDisclosure,
    }),
    anti_volume_invariants: Object.freeze({
      commit_volume_is_not_productivity: true,
      surveillance_claims_omitted: true,
      unsupported_savings_claims_omitted: true,
      raw_commits_per_verified_outcome: rawPerVerified,
      disclosure: `Raw activity (${totalAuthCommits} commits, ${totalAuthEvents} events) is shown alongside ${verifiedCount} deduplicated verified outcome(s) and ${unresolvedCount + revertedCount + unknownCount} unresolved/reverted/unknown outcome(s); commit volume never establishes productivity.`,
    }),
    readonly_guard: FLEET_ACTIVITY_READONLY_GUARD,
    _drilldown_index: Object.freeze(drilldownIndex),
  });
}

export function drillDownFleetOutcome(projection, outcomeId) {
  if (!projection || typeof projection !== 'object') return null;
  if (projection.authorization_scope === 'revoked' || projection.access_restricted === true) return null;
  const id = sanitizeNonEmptyString(outcomeId);
  if (!id) return null;
  const index = projection._drilldown_index;
  if (index && Object.prototype.hasOwnProperty.call(index, id)) {
    return index[id];
  }
  const items = projection.deduplicated_outcomes?.items;
  if (Array.isArray(items)) {
    return items.find((item) => item.outcome_id === id) || null;
  }
  return null;
}

export function buildSyntheticHighVolumeFleetFixture({
  commitCount = 4000,
  verifiedOutcomeCount = 18,
  unresolvedOutcomeCount = 7,
  revertedOutcomeCount = 4,
  includeUnauthorizedScope = false,
} = {}) {
  const harnesses = ['codex', 'claude', 'gemini'];
  const sessions = ['sess_alpha', 'sess_beta', 'sess_gamma', 'sess_delta'];
  const worktrees = ['wt_main_01', 'wt_clone_02', 'wt_worktree_03'];
  const repos = ['darkmatter', 'decapod'];

  const commits = [];
  const events = [];
  const totalOutcomes = Math.max(1, verifiedOutcomeCount + unresolvedOutcomeCount + revertedOutcomeCount);

  for (let i = 0; i < commitCount; i += 1) {
    const sha = i.toString(16).padStart(40, 'a');
    const isMerge = i % 11 === 0;
    const isRetry = !isMerge && i % 5 === 0;
    const isUnattributed = i % 250 === 249;
    const outcomeIdx = i % totalOutcomes;

    let outcomeId = '';
    let isVerified = false;
    let isRevert = false;
    let isUnresolved = false;
    let proofRef = '';

    if (!isUnattributed) {
      if (outcomeIdx < verifiedOutcomeCount) {
        outcomeId = `out_verified_${String(outcomeIdx + 1).padStart(2, '0')}`;
        isVerified = true;
        proofRef = `proof:decapod:val_${outcomeId}`;
      } else if (outcomeIdx < verifiedOutcomeCount + unresolvedOutcomeCount) {
        outcomeId = `out_unresolved_${String(outcomeIdx - verifiedOutcomeCount + 1).padStart(2, '0')}`;
        isUnresolved = true;
      } else {
        outcomeId = `out_reverted_${String(outcomeIdx - verifiedOutcomeCount - unresolvedOutcomeCount + 1).padStart(2, '0')}`;
        isRevert = i >= commitCount - totalOutcomes * 2;
      }
    }

    const quality = i % 40 === 0 ? 'missing' : (i % 25 === 0 ? 'estimated' : (i % 30 === 0 ? 'cached' : 'observed'));
    commits.push({
      sha,
      outcome_id: outcomeId,
      intent_id: outcomeId || '',
      outcome_title: outcomeId ? `Outcome ${outcomeId}` : '',
      repo_id: repos[i % repos.length],
      scope_id: 'authorized_scope',
      branch: isRetry ? `agent/retry-${outcomeId || i}` : `agent/${outcomeId || 'misc'}`,
      harness: harnesses[i % harnesses.length],
      session_id: sessions[i % sessions.length],
      worktree_id: worktrees[i % worktrees.length],
      clone_id: worktrees[i % worktrees.length],
      is_merge: isMerge,
      is_revert: isRevert,
      is_retry: isRetry,
      verified: isVerified,
      failed_check: isUnresolved && i % 2 === 0,
      unresolved: isUnresolved,
      proof_ref: proofRef,
      telemetry_quality: quality,
      cache_stale: quality === 'cached',
    });
  }

  // Add representative attributable activity events across all 6 categories
  const eventTemplates = [
    { event_id: 'ev_exec_1', category: 'productive_execution', duration_ms: 4200, telemetry_quality: 'observed', harness: 'codex', session_id: 'sess_alpha', worktree_id: 'wt_main_01', revision_sha: commits[0].sha, repo_id: 'darkmatter', outcome_id: 'out_verified_01', scope_id: 'authorized_scope' },
    { event_id: 'ev_coord_1', category: 'coordination', duration_ms: 1100, telemetry_quality: 'observed', harness: 'claude', session_id: 'sess_beta', worktree_id: 'wt_clone_02', revision_sha: commits[1].sha, repo_id: 'darkmatter', outcome_id: 'out_verified_02', scope_id: 'authorized_scope' },
    { event_id: 'ev_passive_1', category: 'passive_event', duration_ms: 150, telemetry_quality: 'cached', cache_stale: true, cached_at: '2026-12-20T09:00:00Z', harness: 'gemini', session_id: 'sess_gamma', worktree_id: 'wt_worktree_03', revision_sha: commits[2].sha, repo_id: 'decapod', outcome_id: 'out_verified_03', scope_id: 'authorized_scope' },
    { event_id: 'ev_retry_1', category: 'retry', duration_ms: 2800, telemetry_quality: 'estimated', harness: 'codex', session_id: 'sess_delta', worktree_id: 'wt_main_01', revision_sha: commits[3].sha, repo_id: 'darkmatter', outcome_id: 'out_unresolved_01', scope_id: 'authorized_scope' },
    { event_id: 'ev_verify_1', category: 'verification', duration_ms: 3600, telemetry_quality: 'observed', verified: true, proof_ref: 'proof:decapod:val_out_verified_01', harness: 'claude', session_id: 'sess_alpha', worktree_id: 'wt_main_01', revision_sha: commits[0].sha, repo_id: 'darkmatter', outcome_id: 'out_verified_01', scope_id: 'authorized_scope' },
    { event_id: 'ev_unres_1', category: 'unresolved', telemetry_quality: 'missing', harness: 'gemini', session_id: 'sess_beta', worktree_id: 'wt_clone_02', revision_sha: commits[4].sha, repo_id: 'decapod', outcome_id: 'out_unresolved_02', scope_id: 'authorized_scope' },
  ];
  events.push(...eventTemplates);

  if (includeUnauthorizedScope) {
    commits.push({
      sha: 'f'.repeat(40),
      outcome_id: 'secret_private_outcome_999',
      outcome_title: 'Confidential Unreleased Acquisition',
      repo_id: 'secret-repo',
      scope_id: 'restricted_scope',
      branch: 'secret/acquisition',
      harness: 'secret-harness',
      session_id: 'secret_sess',
      worktree_id: 'secret_wt',
      verified: true,
      proof_ref: 'proof:secret:999',
      telemetry_quality: 'observed',
    });
    events.push({
      event_id: 'ev_secret_999',
      category: 'productive_execution',
      duration_ms: 99999,
      telemetry_quality: 'observed',
      harness: 'secret-harness',
      session_id: 'secret_sess',
      worktree_id: 'secret_wt',
      revision_sha: 'f'.repeat(40),
      repo_id: 'secret-repo',
      outcome_id: 'secret_private_outcome_999',
      scope_id: 'restricted_scope',
    });
  }

  return {
    commits,
    events,
    coverage: {
      status: 'partial',
      cache_stale: true,
      cached_at: '2026-12-20T09:00:00Z',
      missing_streams: ['harness:gemini:duration_ms'],
      estimated_fields: ['retry.duration_ms'],
      unexamined_ranges: ['2026-12-19T00:00:00Z..2026-12-19T02:00:00Z'],
    },
  };
}

// ---------------------------------------------------------------------------
// #97: Ask Amnion What Shipped & Inspect the Evidence Behind Each Answer
// ---------------------------------------------------------------------------

export const AMNION_SHIPPED_INSPECTION_SCHEMA = 'darkmatter.amnion_shipped_inspection.v1';

export const DELIVERY_STAGE_STATES = Object.freeze([
  'proposed',
  'pushed',
  'verified',
  'merged',
  'deployed',
  'reverted',
  'unknown',
]);

export const ATTENTION_CLASSES = Object.freeze([
  'human_decision',
  'agent_recoverable',
  'informational',
]);

export const AMNION_SHIPPED_READONLY_GUARD = Object.freeze({
  read_only: true,
  historical_instructions_as_data: true,
  no_implicit_delegation: true,
  no_implicit_approval: true,
  no_implicit_publication: true,
  can_execute: false,
  can_approve: false,
  can_publish: false,
  can_mutate: false,
  mode: 'read_only_inspection',
});

export function wrapHistoricalInstructionAsData(rawText, provenanceRef = '') {
  const text = sanitizeNonEmptyString(rawText);
  if (!text) return null;
  return Object.freeze({
    text,
    provenance_ref: sanitizeNonEmptyString(provenanceRef),
    data_only: true,
    executable: false,
    approval_granted: false,
    delegation_granted: false,
    publication_granted: false,
  });
}

function resolveAuthorizedDeploymentEvidence(rawOutcome, revisionSha, ctx) {
  const dep = rawOutcome?.deployment_evidence;
  if (!dep || typeof dep !== 'object') {
    return {
      status: 'missing',
      verified_for_revision: false,
      record: null,
    };
  }
  if (!isFleetRecordAuthorized(dep, ctx)) {
    return {
      status: 'missing',
      verified_for_revision: false,
      record: null,
    };
  }
  const clean = stripForbiddenSecretFields(dep);
  const depRev = sanitizeNonEmptyString(clean.revision_sha || clean.commit_sha);
  const observed = Boolean(clean.observed === true && sanitizeNonEmptyString(clean.deployment_id || clean.receipt_id || clean.evidence_ref));
  const matchesRevision = Boolean(revisionSha && depRev && depRev === revisionSha);
  const rolledBack = Boolean(clean.rolled_back === true || sanitizeNonEmptyString(clean.status).toLowerCase() === 'rolled_back');

  if (!observed) {
    return {
      status: 'missing',
      verified_for_revision: false,
      record: null,
    };
  }
  if (!matchesRevision || rolledBack) {
    return {
      status: rolledBack ? 'rolled_back' : 'revision_mismatch',
      verified_for_revision: false,
      record: Object.freeze({
        deployment_id: sanitizeNonEmptyString(clean.deployment_id || clean.receipt_id || clean.evidence_ref),
        environment: sanitizeNonEmptyString(clean.environment) || 'unknown',
        revision_sha: depRev,
        deployed_at: sanitizeNonEmptyString(clean.deployed_at || clean.timestamp),
        matches_revision: matchesRevision,
        rolled_back: rolledBack,
      }),
    };
  }
  return {
    status: 'observed',
    verified_for_revision: true,
    record: Object.freeze({
      deployment_id: sanitizeNonEmptyString(clean.deployment_id || clean.receipt_id || clean.evidence_ref),
      environment: sanitizeNonEmptyString(clean.environment) || 'production',
      revision_sha: depRev,
      deployed_at: sanitizeNonEmptyString(clean.deployed_at || clean.timestamp),
      matches_revision: true,
      rolled_back: false,
    }),
  };
}

function classifyDeliveryStage(clean, revisionSha, { hasExactVerifiedProof, hasFailedCheck, deploymentInfo, hasPostMergeRegression }) {
  const rawStage = sanitizeNonEmptyString(clean.stage || clean.delivery_stage).toLowerCase();
  if (clean.reverted === true || rawStage === 'reverted') {
    return 'reverted';
  }
  if (deploymentInfo.verified_for_revision && !hasPostMergeRegression && !hasFailedCheck) {
    return 'deployed';
  }
  if (clean.merged === true || rawStage === 'merged' || (rawStage === 'deployed' && !deploymentInfo.verified_for_revision)) {
    return 'merged';
  }
  if (hasExactVerifiedProof && !hasFailedCheck && (clean.verified === true || rawStage === 'verified' || rawStage === 'pushed' || rawStage === '')) {
    return 'verified';
  }
  if (clean.pushed === true || rawStage === 'pushed') {
    return 'pushed';
  }
  if (clean.proposed === true || rawStage === 'proposed') {
    return 'proposed';
  }
  return 'unknown';
}

export function projectAmnionShippedBriefing({
  question = 'What did we ship yesterday, what remains unverified, and where do you need me?',
  outcomes = [],
  fleetActivity = null,
  knowledgeDecisions = [],
  window = {},
  freshness = {},
  auth = {},
  maxVisiblePerBucket = 25,
} = {}) {
  const ctx = normalizeFleetAuthContext(auth);
  const boundedMax = Math.max(1, Math.min(100, Number.isFinite(Number(maxVisiblePerBucket)) ? Math.floor(Number(maxVisiblePerBucket)) : 25));
  const tz = sanitizeNonEmptyString(window.timezone) || 'UTC';
  const windowLabel = sanitizeNonEmptyString(window.label) || 'yesterday';
  const windowSince = sanitizeNonEmptyString(window.since);
  const windowUntil = sanitizeNonEmptyString(window.until);
  const freshnessCapturedAt = sanitizeNonEmptyString(freshness.captured_at);
  const cacheStale = Boolean(freshness.cache_stale === true);
  const deploymentTelemetryAvailable = freshness.deployment_telemetry_available !== false;
  const missingStreams = sanitizeNonEmptyStringList(freshness.missing_streams || []);

  if (ctx.accessRevoked) {
    return Object.freeze({
      schema: AMNION_SHIPPED_INSPECTION_SCHEMA,
      question: sanitizeNonEmptyString(question),
      authorization_scope: 'revoked',
      access_restricted: true,
      access_notice: 'Access revoked or unauthorized. Shipped outcomes, unverified items, decisions, counts, and hints are withheld.',
      context_metadata: Object.freeze({
        timezone: tz,
        window_label: windowLabel,
        window_since: windowSince,
        window_until: windowUntil,
        scope_label: 'revoked',
        authorized_repo_count: 0,
        freshness_captured_at: freshnessCapturedAt,
        freshness_status: 'revoked',
        cache_stale: false,
        deployment_telemetry_available: false,
        missing_streams: Object.freeze([]),
      }),
      shipped: Object.freeze({ count: 0, deployed_count: 0, merged_verified_count: 0, items: Object.freeze([]) }),
      unverified: Object.freeze({
        count: 0,
        failed_checks_count: 0,
        post_merge_regression_count: 0,
        missing_deployment_evidence_count: 0,
        reverted_count: 0,
        unknown_count: 0,
        items: Object.freeze([]),
      }),
      where_you_need_me: Object.freeze({
        human_decision_count: 0,
        agent_recoverable_count: 0,
        human_decisions: Object.freeze([]),
        agent_recoverable_failures: Object.freeze([]),
      }),
      stage_counts: Object.freeze({
        proposed: 0,
        pushed: 0,
        verified: 0,
        merged: 0,
        deployed: 0,
        reverted: 0,
        unknown: 0,
      }),
      fleet_activity_summary: null,
      search_hints: Object.freeze([]),
      readonly_guard: AMNION_SHIPPED_READONLY_GUARD,
      _outcome_index: Object.freeze({}),
    });
  }

  // Optional #81 fleet activity projection (filtered with identical auth context)
  let fleetProjection = null;
  if (fleetActivity && typeof fleetActivity === 'object') {
    if (fleetActivity.schema === FLEET_ACTIVITY_INSPECTION_SCHEMA) {
      fleetProjection = fleetActivity.access_restricted ? null : fleetActivity;
    } else {
      fleetProjection = projectFleetActivityInspection({
        events: fleetActivity.events || [],
        commits: fleetActivity.commits || [],
        outcomes: fleetActivity.outcomes || [],
        coverage: fleetActivity.coverage || {},
        auth,
      });
    }
  }

  // Index optional #96 knowledge decisions by decision id (strictly authorized)
  const decisionById = new Map();
  if (Array.isArray(knowledgeDecisions)) {
    for (const rawDec of knowledgeDecisions) {
      if (!rawDec || typeof rawDec !== 'object') continue;
      if (rawDec.schema === KNOWLEDGE_INSPECTION_SCHEMA) {
        if (!rawDec.access_restricted && rawDec.decision?.id) {
          decisionById.set(rawDec.decision.id, rawDec);
        }
        continue;
      }
      if (!isFleetRecordAuthorized(rawDec, ctx)) continue;
      const projected = projectDecisionKnowledgeInspection({
        decision: rawDec,
        sources: rawDec.sources || [],
        dependencies: rawDec.dependencies || [],
        conflicts: rawDec.conflicts || [],
        corrections: rawDec.corrections || [],
        auth,
      });
      if (!projected.access_restricted && projected.decision?.id) {
        decisionById.set(projected.decision.id, projected);
      }
    }
  }

  // Group authorized outcomes by (outcome_id, exact revision_sha)
  const grouped = new Map();
  const authorizedRepoSet = new Set();

  for (const rawItem of (Array.isArray(outcomes) ? outcomes : [])) {
    if (!isFleetRecordAuthorized(rawItem, ctx)) continue;
    const clean = stripForbiddenSecretFields(rawItem);
    const outcomeId = sanitizeNonEmptyString(clean.outcome_id || clean.intent_id || clean.id);
    if (!outcomeId) continue;
    const revisionSha = sanitizeNonEmptyString(clean.revision_sha || clean.commit_sha || clean.head_sha);
    const groupKey = `${outcomeId}::${revisionSha || 'unknown_revision'}`;
    const repoId = sanitizeNonEmptyString(clean.repo_id || clean.repo || clean.repository);
    if (repoId) authorizedRepoSet.add(repoId);

    let rec = grouped.get(groupKey);
    if (!rec) {
      rec = {
        group_key: groupKey,
        outcome_id: outcomeId,
        intent_id: sanitizeNonEmptyString(clean.intent_id || outcomeId),
        title: sanitizeNonEmptyString(clean.title || clean.summary) || outcomeId,
        repo_id: repoId,
        component_id: sanitizeNonEmptyString(clean.component_id || clean.component),
        revision_sha: revisionSha,
        branches: new Set(),
        commit_count: 0,
        raw_sources: [],
        proofs: [],
        historical_instructions: [],
        controlling_decision: null,
        deployment_info: { status: 'missing', verified_for_revision: false, record: null },
        claimed_deployed_without_evidence: false,
        has_failed_check: false,
        has_post_merge_regression: false,
        post_merge_regression_detail: '',
        requires_human_decision: false,
        human_decision_reason: '',
        agent_recoverable: false,
        agent_recovery_reason: '',
        updated_at: sanitizeNonEmptyString(clean.updated_at || clean.timestamp),
        raw_flags: {
          proposed: false,
          pushed: false,
          verified: false,
          merged: false,
          reverted: false,
          stage: '',
        },
      };
      grouped.set(groupKey, rec);
    }

    if (clean.branch) rec.branches.add(sanitizeNonEmptyString(clean.branch));
    if (Array.isArray(clean.duplicate_branches)) {
      for (const b of sanitizeNonEmptyStringList(clean.duplicate_branches)) rec.branches.add(b);
    }
    const itemCommits = Number.isFinite(Number(clean.commit_count))
      ? Math.max(0, Math.floor(Number(clean.commit_count)))
      : (Array.isArray(clean.commits) ? clean.commits.length : 1);
    rec.commit_count += itemCommits;

    if (clean.proposed === true) rec.raw_flags.proposed = true;
    if (clean.pushed === true) rec.raw_flags.pushed = true;
    if (clean.verified === true) rec.raw_flags.verified = true;
    if (clean.merged === true) rec.raw_flags.merged = true;
    if (clean.reverted === true) rec.raw_flags.reverted = true;
    if (clean.stage || clean.delivery_stage) {
      rec.raw_flags.stage = sanitizeNonEmptyString(clean.stage || clean.delivery_stage).toLowerCase();
    }

    // Collect authorized proofs
    const rawProofs = Array.isArray(clean.proofs)
      ? clean.proofs
      : (Array.isArray(clean.verification_receipts) ? clean.verification_receipts : []);
    for (const p of rawProofs) {
      if (!isFleetRecordAuthorized(p, ctx)) continue;
      const pc = stripForbiddenSecretFields(p);
      const receiptId = sanitizeNonEmptyString(pc.receipt_id || pc.id || pc.proof_ref);
      if (!receiptId) continue;
      const candSha = sanitizeNonEmptyString(pc.candidate_sha || pc.revision_sha || pc.commit_sha);
      const status = sanitizeNonEmptyString(pc.status || pc.verdict).toLowerCase() || 'unknown';
      const matchesRev = Boolean(revisionSha && candSha && candSha === revisionSha);
      if (status === 'failed' || status === 'error') rec.has_failed_check = true;
      rec.proofs.push(Object.freeze({
        receipt_id: receiptId,
        status,
        candidate_sha: candSha,
        matches_revision: matchesRev,
        provenance_ref: sanitizeNonEmptyString(pc.provenance_ref) || `proof:${receiptId}`,
      }));
    }
    if (clean.failed_checks === true || clean.failed_check === true) {
      rec.has_failed_check = true;
    }

    // Deployment evidence (strictly evidence-backed)
    const depInfo = resolveAuthorizedDeploymentEvidence(clean, revisionSha, ctx);
    if (depInfo.verified_for_revision) {
      rec.deployment_info = depInfo;
    } else if (clean.deployed === true || rec.raw_flags.stage === 'deployed') {
      rec.claimed_deployed_without_evidence = true;
      if (rec.deployment_info.status === 'missing') rec.deployment_info = depInfo;
    }

    // Post-merge regression
    if (clean.post_merge_regression === true || (clean.post_merge_regression && typeof clean.post_merge_regression === 'object')) {
      rec.has_post_merge_regression = true;
      rec.post_merge_regression_detail = sanitizeNonEmptyString(
        typeof clean.post_merge_regression === 'object' ? clean.post_merge_regression.summary : clean.regression_summary
      ) || 'Post-merge regression observed after merge.';
    }

    // Controlling decision (authorized only, reusing #96 projection when present)
    const rawCtrl = clean.controlling_decision;
    if (rawCtrl && typeof rawCtrl === 'object' && isFleetRecordAuthorized(rawCtrl, ctx)) {
      const decId = sanitizeNonEmptyString(rawCtrl.id || rawCtrl.decision_id);
      const existingProj = decId ? decisionById.get(decId) : null;
      if (existingProj) {
        rec.controlling_decision = Object.freeze({
          decision_id: existingProj.decision.id,
          title: existingProj.decision.title,
          revision_sha: existingProj.decision.revision_sha || revisionSha,
          knowledge_schema: KNOWLEDGE_INSPECTION_SCHEMA,
          conflict_count: existingProj.conflicts.length,
          correction_count: existingProj.subsequent_corrections.length,
        });
      } else if (decId) {
        const dc = stripForbiddenSecretFields(rawCtrl);
        rec.controlling_decision = Object.freeze({
          decision_id: decId,
          title: sanitizeNonEmptyString(dc.title || dc.label) || decId,
          revision_sha: sanitizeNonEmptyString(dc.revision_sha || dc.commit_sha) || revisionSha,
          knowledge_schema: KNOWLEDGE_INSPECTION_SCHEMA,
          conflict_count: 0,
          correction_count: 0,
        });
      }
    } else if (typeof rawCtrl === 'string' && decisionById.has(rawCtrl)) {
      const existingProj = decisionById.get(rawCtrl);
      rec.controlling_decision = Object.freeze({
        decision_id: existingProj.decision.id,
        title: existingProj.decision.title,
        revision_sha: existingProj.decision.revision_sha || revisionSha,
        knowledge_schema: KNOWLEDGE_INSPECTION_SCHEMA,
        conflict_count: existingProj.conflicts.length,
        correction_count: existingProj.subsequent_corrections.length,
      });
    }

    // Historical instructions strictly wrapped as inert data
    const histInputs = [];
    if (typeof clean.historical_instruction === 'string') histInputs.push(clean.historical_instruction);
    if (Array.isArray(clean.historical_instructions)) histInputs.push(...clean.historical_instructions);
    for (const h of histInputs) {
      const wrapped = wrapHistoricalInstructionAsData(h, `outcome:${outcomeId}@${revisionSha || 'unknown'}`);
      if (wrapped) rec.historical_instructions.push(wrapped);
    }

    // Human decision vs agent-recoverable separation
    if (clean.requires_human_decision === true) {
      rec.requires_human_decision = true;
      rec.human_decision_reason = sanitizeNonEmptyString(clean.human_decision_reason) || 'Requires human authority or architectural decision.';
    }
    if (clean.recoverable_by_agent === true || clean.agent_recoverable === true) {
      rec.agent_recoverable = true;
      rec.agent_recovery_reason = sanitizeNonEmptyString(clean.agent_recovery_reason || clean.failure_kind) || 'Agent-recoverable failure (retryable check, lint, or rebase).';
    }
  }

  const stageCounts = {
    proposed: 0,
    pushed: 0,
    verified: 0,
    merged: 0,
    deployed: 0,
    reverted: 0,
    unknown: 0,
  };

  const shippedItems = [];
  const unverifiedItems = [];
  const humanDecisions = [];
  const agentRecoverableFailures = [];
  const outcomeIndex = {};
  const searchHintsSet = new Set();

  let deployedCount = 0;
  let mergedVerifiedCount = 0;
  let failedChecksCount = 0;
  let postMergeRegressionCount = 0;
  let missingDeploymentEvidenceCount = 0;
  let revertedCount = 0;
  let unknownCount = 0;

  for (const rec of grouped.values()) {
    const hasExactVerifiedProof = rec.proofs.some((p) => p.status === 'passed' && p.matches_revision);
    const stage = classifyDeliveryStage(
      { ...rec.raw_flags, stage: rec.raw_flags.stage },
      rec.revision_sha,
      {
        hasExactVerifiedProof,
        hasFailedCheck: rec.has_failed_check,
        deploymentInfo: rec.deployment_info,
        hasPostMergeRegression: rec.has_post_merge_regression,
      },
    );
    stageCounts[stage] += 1;

    const attentionClass = rec.requires_human_decision
      ? 'human_decision'
      : ((rec.agent_recoverable || (rec.has_failed_check && !rec.requires_human_decision))
        ? 'agent_recoverable'
        : 'informational');

    const branches = [...rec.branches].sort();
    const frozenItem = Object.freeze({
      outcome_id: rec.outcome_id,
      intent_id: rec.intent_id,
      title: rec.title,
      repo_id: rec.repo_id,
      component_id: rec.component_id,
      revision_sha: rec.revision_sha,
      delivery_stage: stage,
      deployment_evidence_status: rec.deployment_info.status,
      deployment_evidence: rec.deployment_info.record,
      claimed_deployed_without_evidence: rec.claimed_deployed_without_evidence,
      exact_revision_verified: hasExactVerifiedProof && !rec.has_failed_check,
      failed_checks: rec.has_failed_check,
      post_merge_regression: rec.has_post_merge_regression,
      post_merge_regression_detail: rec.post_merge_regression_detail,
      commit_count: rec.commit_count,
      branches: Object.freeze(branches),
      duplicate_branch_count: Math.max(0, branches.length - 1),
      authorized_proofs: Object.freeze(rec.proofs),
      controlling_decision: rec.controlling_decision,
      historical_instructions: Object.freeze(rec.historical_instructions),
      attention_class: attentionClass,
      human_decision_reason: rec.requires_human_decision ? rec.human_decision_reason : '',
      agent_recovery_reason: attentionClass === 'agent_recoverable'
        ? (rec.agent_recovery_reason || 'Agent-recoverable failure; no human approval required.')
        : '',
      estate_focus_target: Object.freeze({
        outcome_id: rec.outcome_id,
        repo_id: rec.repo_id,
        component_id: rec.component_id,
        revision_sha: rec.revision_sha,
        branch: branches[0] || '',
      }),
      updated_at: rec.updated_at,
    });

    outcomeIndex[rec.outcome_id] = frozenItem;
    searchHintsSet.add(rec.outcome_id);
    if (rec.title) searchHintsSet.add(rec.title);
    if (rec.repo_id) searchHintsSet.add(rec.repo_id);

    const isCleanlyShipped = (stage === 'deployed' && rec.deployment_info.verified_for_revision)
      || (stage === 'merged' && hasExactVerifiedProof && !rec.has_failed_check && !rec.has_post_merge_regression);

    if (isCleanlyShipped) {
      shippedItems.push(frozenItem);
      if (stage === 'deployed') deployedCount += 1;
      else mergedVerifiedCount += 1;
    } else {
      unverifiedItems.push(frozenItem);
      if (rec.has_failed_check) failedChecksCount += 1;
      if (rec.has_post_merge_regression) postMergeRegressionCount += 1;
      if (stage === 'reverted') revertedCount += 1;
      if (stage === 'unknown') unknownCount += 1;
    }

    if (rec.claimed_deployed_without_evidence || (stage === 'merged' && !deploymentTelemetryAvailable && !rec.deployment_info.verified_for_revision)) {
      missingDeploymentEvidenceCount += 1;
    }

    if (attentionClass === 'human_decision') {
      humanDecisions.push(frozenItem);
    } else if (attentionClass === 'agent_recoverable') {
      agentRecoverableFailures.push(frozenItem);
    }
  }

  shippedItems.sort((a, b) => (a.delivery_stage === 'deployed' ? -1 : 1) - (b.delivery_stage === 'deployed' ? -1 : 1) || a.outcome_id.localeCompare(b.outcome_id));
  unverifiedItems.sort((a, b) => Number(b.post_merge_regression) - Number(a.post_merge_regression) || Number(b.failed_checks) - Number(a.failed_checks) || a.outcome_id.localeCompare(b.outcome_id));

  const freshnessStatus = cacheStale
    ? 'stale_cache'
    : (missingStreams.length > 0 || !deploymentTelemetryAvailable ? 'partial' : 'fresh');

  const scopeLabel = ctx.mode === 'hosted'
    ? `hosted_authorized (${authorizedRepoSet.size} repo${authorizedRepoSet.size === 1 ? '' : 's'})`
    : `local_readonly (${authorizedRepoSet.size} repo${authorizedRepoSet.size === 1 ? '' : 's'})`;

  return Object.freeze({
    schema: AMNION_SHIPPED_INSPECTION_SCHEMA,
    question: sanitizeNonEmptyString(question),
    authorization_scope: ctx.mode === 'hosted' ? 'hosted_authorized' : 'local_readonly',
    access_restricted: false,
    access_notice: '',
    context_metadata: Object.freeze({
      timezone: tz,
      window_label: windowLabel,
      window_since: windowSince,
      window_until: windowUntil,
      scope_label: scopeLabel,
      authorized_repo_count: authorizedRepoSet.size,
      freshness_captured_at: freshnessCapturedAt,
      freshness_status: freshnessStatus,
      cache_stale: cacheStale,
      deployment_telemetry_available: deploymentTelemetryAvailable,
      missing_streams: Object.freeze(missingStreams),
    }),
    shipped: Object.freeze({
      count: shippedItems.length,
      deployed_count: deployedCount,
      merged_verified_count: mergedVerifiedCount,
      items: Object.freeze(shippedItems.slice(0, boundedMax)),
    }),
    unverified: Object.freeze({
      count: unverifiedItems.length,
      failed_checks_count: failedChecksCount,
      post_merge_regression_count: postMergeRegressionCount,
      missing_deployment_evidence_count: missingDeploymentEvidenceCount,
      reverted_count: revertedCount,
      unknown_count: unknownCount,
      items: Object.freeze(unverifiedItems.slice(0, boundedMax)),
    }),
    where_you_need_me: Object.freeze({
      human_decision_count: humanDecisions.length,
      agent_recoverable_count: agentRecoverableFailures.length,
      human_decisions: Object.freeze(humanDecisions.slice(0, boundedMax)),
      agent_recoverable_failures: Object.freeze(agentRecoverableFailures.slice(0, boundedMax)),
    }),
    stage_counts: Object.freeze(stageCounts),
    fleet_activity_summary: fleetProjection
      ? Object.freeze({
        schema: fleetProjection.schema,
        raw_commits: fleetProjection.raw_activity.total_commits,
        deduplicated_verified_outcomes: fleetProjection.deduplicated_outcomes.verified_count,
        deduplicated_unresolved_outcomes: fleetProjection.deduplicated_outcomes.unresolved_count,
        deduplicated_reverted_outcomes: fleetProjection.deduplicated_outcomes.reverted_count,
        unknown_coverage: fleetProjection.coverage.unknown_coverage,
        commit_volume_is_not_productivity: true,
      })
      : null,
    search_hints: Object.freeze([...searchHintsSet].filter(Boolean)),
    readonly_guard: AMNION_SHIPPED_READONLY_GUARD,
    _outcome_index: Object.freeze(outcomeIndex),
  });
}

export function buildAuthorizedShippedSearchHints(briefing) {
  if (!briefing || typeof briefing !== 'object') return Object.freeze([]);
  if (briefing.authorization_scope === 'revoked' || briefing.access_restricted === true) {
    return Object.freeze([]);
  }
  return Array.isArray(briefing.search_hints)
    ? Object.freeze(sanitizeNonEmptyStringList(briefing.search_hints))
    : Object.freeze([]);
}

export const CROSS_HARNESS_INSPECTION_SCHEMA = 'darkmatter.cross_harness_sessions.v1';

export const CROSS_HARNESS_SPAN_KINDS = Object.freeze([
  'model_call',
  'tool_call',
  'child_run',
  'retry',
  'waiting',
  'context_compaction',
  'handoff',
  'verified_outcome',
]);

export const CROSS_HARNESS_METRIC_QUALITIES = Object.freeze([
  'observed',
  'estimated',
  'unknown',
  'stale',
]);

export const CROSS_HARNESS_COST_BASES = Object.freeze([
  'included_subscription',
  'local_compute',
  'metered_api',
  'list_equivalent_estimate',
  'unknown',
]);

export const CROSS_HARNESS_READONLY_GUARD = Object.freeze({
  read_only: true,
  can_execute: false,
  grants_authority: false,
  external_observations_authorize_work: false,
  raw_conversations_omitted: true,
  hidden_reasoning_omitted: true,
  individual_scoring_prohibited: true,
  implicit_upload_disabled: true,
  activity_equals_verification: false,
  no_always_on_collector: true,
  no_manual_slash_init_required: true,
});

const CROSS_HARNESS_SECRET_PATTERNS = Object.freeze([
  /-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----/g,
  /\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b/g,
  /\bgithub_pat_[A-Za-z0-9_]{20,}\b/g,
  /\b(?:AKIA|ASIA|AIDA|AROA)[0-9A-Z]{16}\b/g,
  /\bsk-ant-[A-Za-z0-9_-]{20,}\b/g,
  /\bsk-(?:proj-|live-|test-)?[A-Za-z0-9_-]{24,}\b/g,
  /\b(?:sk|rk)_live_[A-Za-z0-9]{16,}\b/g,
  /\bxox[baprs]-[A-Za-z0-9-]{10,}\b/g,
  /\bAIza[0-9A-Za-z_-]{35}\b/g,
  /\bhvs\.[A-Za-z0-9_-]{20,}\b/g,
  /\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b/g,
  /\bBearer\s+[A-Za-z0-9._~+/=-]{16,}/gi,
  /\b(?:postgres(?:ql)?|mysql|mongodb(?:\+srv)?|redis|rediss|amqp|amqps|mssql|sqlserver):\/\/[^/\s:@]+:[^@\s]+@/gi,
  /DARKMATTER_SECRET_CANARY_[A-Za-z0-9_-]+/g,
]);

function hashStableRefPrefix(input) {
  let h = 2166136261;
  const s = String(input || '');
  for (let i = 0; i < s.length; i++) {
    h ^= s.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return (h >>> 0).toString(16).padStart(8, '0');
}

function sanitizeCrossHarnessRefSegment(raw, fallback) {
  const cleaned = String(raw || '').trim().replace(/[^a-zA-Z0-9._-]/g, '').slice(0, 48);
  return cleaned || fallback;
}

export function buildRedactedStableRef({ repoId = '', sessionId = '', revisionSha = '', spanId = '' } = {}) {
  const repoDigest = String(repoId || '').trim() ? hashStableRefPrefix(`repo:${String(repoId).trim()}`) : 'unbound';
  const sessSeg = sanitizeCrossHarnessRefSegment(sessionId, 'session');
  const revRaw = String(revisionSha || '').trim().toLowerCase();
  const revSeg = /^[0-9a-f]{7,64}$/.test(revRaw) ? revRaw.slice(0, 12) : 'unbound';
  let ref = `dm-ref:v1:${repoDigest}:${sessSeg}@${revSeg}`;
  if (String(spanId || '').trim()) {
    ref += `#${sanitizeCrossHarnessRefSegment(spanId, 'span')}`;
  }
  return ref;
}

export function scrubCrossHarnessValue(rawText) {
  let text = String(rawText ?? '').trim();
  if (!text) return { text: '', redactedCount: 0 };
  let redactedCount = 0;
  for (const re of CROSS_HARNESS_SECRET_PATTERNS) {
    re.lastIndex = 0;
    if (re.test(text)) {
      re.lastIndex = 0;
      text = text.replace(re, '[redacted]');
      redactedCount += 1;
    }
  }
  if (text.length > 180) text = text.slice(0, 180);
  return { text, redactedCount };
}

function normalizeCrossHarnessSpanKind(raw) {
  const s = String(raw || '').trim().toLowerCase();
  if (s === 'model_call' || s === 'model' || s === 'llm' || s === 'inference') return 'model_call';
  if (s === 'tool_call' || s === 'tool' || s === 'exec' || s === 'command') return 'tool_call';
  if (s === 'child_run' || s === 'subagent' || s === 'subtask' || s === 'child') return 'child_run';
  if (s === 'retry' || s === 'attempt_retry' || s === 'backoff') return 'retry';
  if (s === 'waiting' || s === 'wait' || s === 'blocked_wait' || s === 'approval_wait') return 'waiting';
  if (s === 'context_compaction' || s === 'compaction' || s === 'compact') return 'context_compaction';
  if (s === 'handoff' || s === 'delegation_handoff' || s === 'transfer') return 'handoff';
  if (s === 'verified_outcome' || s === 'verification' || s === 'proof') return 'verified_outcome';
  return 'tool_call';
}

function normalizeCrossHarnessMetricQuality(rawQuality, hasNumericValue, sessionStale) {
  if (!hasNumericValue) return 'unknown';
  if (sessionStale) return 'stale';
  const q = String(rawQuality || '').trim().toLowerCase();
  if (q === 'observed' || q === 'exact' || q === 'measured') return 'observed';
  if (q === 'estimated' || q === 'approx' || q === 'list_equivalent') return 'estimated';
  if (q === 'stale' || q === 'cached_stale') return 'stale';
  if (q === 'unknown' || q === 'missing') return 'unknown';
  return 'observed';
}

function normalizeCrossHarnessCostBasis(rawBasis) {
  const b = String(rawBasis || '').trim().toLowerCase();
  if (b === 'included' || b === 'included_subscription' || b === 'subscription') return 'included_subscription';
  if (b === 'local' || b === 'local_compute') return 'local_compute';
  if (b === 'metered' || b === 'metered_api' || b === 'api') return 'metered_api';
  if (b === 'list_equivalent' || b === 'list_equivalent_estimate') return 'list_equivalent_estimate';
  return 'unknown';
}

function describeCrossHarnessCostBasis(basis) {
  if (basis === 'included_subscription') return 'Included in subscription plan; no metered per-token spend assumed.';
  if (basis === 'local_compute') return 'Executed on local compute; no metered API spend assumed.';
  if (basis === 'metered_api') return 'Metered API usage reported by host adapter; unknown spans remain unknown rather than zero.';
  if (basis === 'list_equivalent_estimate') return 'List-equivalent estimate only (not billed spend).';
  return 'Resource cost basis is unknown; Darkmatter never equates unknown cost with zero.';
}

export function buildCrossHarnessCausalTree(rawSpans = [], {
  sessionId = 'session',
  repoId = '',
  revisionSha = '',
  harness = 'unknown',
  provider = 'unknown',
  model = 'unknown',
  adapterId = 'pincher.observation.v1',
  costBasis = 'unknown',
  sessionStale = false,
  verifiedProofIds = null,
  allowVerifiedOutcome = false,
} = {}) {
  const input = Array.isArray(rawSpans) ? rawSpans : [];
  const byId = new Map();
  const orderedIds = [];
  let deduplicatedCount = 0;
  let secretsRedacted = 0;
  const dupIds = [];

  for (let i = 0; i < input.length; i++) {
    const sp = input[i];
    if (!sp || typeof sp !== 'object') continue;
    const sid = String(sp.span_id || sp.id || `span_${String(i + 1).padStart(6, '0')}`).trim();
    if (byId.has(sid)) {
      byId.get(sid).duplicateCount += 1;
      deduplicatedCount += 1;
      if (dupIds.length < 16) dupIds.push(sid);
      continue;
    }
    byId.set(sid, { raw: sp, spanId: sid, duplicateCount: 0, orderIdx: i });
    orderedIds.push(sid);
  }

  const parentMap = new Map();
  const childrenMap = new Map();
  const hasChildren = new Set();
  const childHasDur = new Set();
  const childHasTok = new Set();
  const childHasCost = new Set();
  for (const sid of orderedIds) {
    const rawSp = byId.get(sid).raw;
    const p = String(rawSp.parent_span_id || '').trim();
    if (p) {
      parentMap.set(sid, p);
      hasChildren.add(p);
      if (rawSp.duration_ms !== null && rawSp.duration_ms !== undefined) childHasDur.add(p);
      if (rawSp.input_tokens != null || rawSp.output_tokens != null || rawSp.cache_read_tokens != null || rawSp.cache_write_tokens != null) childHasTok.add(p);
      if (rawSp.cost_usd !== null && rawSp.cost_usd !== undefined) childHasCost.add(p);
    }
  }

  // Iterative O(N) cycle-safe depth resolver (safe on 25,000+ spans)
  const depthMemo = new Map();
  const cycleBroken = new Set();
  const orphaned = new Set();
  const cycleIds = [];
  const orphanIds = [];

  for (const startId of orderedIds) {
    if (depthMemo.has(startId)) continue;
    const chain = [];
    const inChain = new Map();
    let cur = startId;
    while (true) {
      if (depthMemo.has(cur)) {
        let d = depthMemo.get(cur);
        for (let j = chain.length - 1; j >= 0; j--) {
          d += 1;
          depthMemo.set(chain[j], d);
        }
        break;
      }
      if (inChain.has(cur)) {
        const idx = inChain.get(cur);
        cycleBroken.add(cur);
        if (cycleIds.length < 16) cycleIds.push(cur);
        for (let j = idx; j < chain.length; j++) depthMemo.set(chain[j], j - idx);
        let d = 0;
        for (let j = idx - 1; j >= 0; j--) {
          d += 1;
          depthMemo.set(chain[j], d);
        }
        break;
      }
      inChain.set(cur, chain.length);
      chain.push(cur);
      const p = parentMap.get(cur) || '';
      if (!p) {
        let d = 0;
        for (let j = chain.length - 1; j >= 0; j--) {
          depthMemo.set(chain[j], d);
          d += 1;
        }
        break;
      }
      if (!byId.has(p)) {
        orphaned.add(cur);
        if (orphanIds.length < 16) orphanIds.push(cur);
        let d = 0;
        for (let j = chain.length - 1; j >= 0; j--) {
          depthMemo.set(chain[j], d);
          d += 1;
        }
        break;
      }
      cur = p;
    }
  }

  let maxPrevMs = -Infinity;
  const lateIds = [];
  const spans = [];
  const spanById = new Map();

  let durObservedSum = 0;
  let durObservedCount = 0;
  let durEstimatedSum = 0;
  let durEstimatedCount = 0;
  let durUnknownCount = 0;

  let inTokSum = 0;
  let inTokCount = 0;
  let outTokSum = 0;
  let outTokCount = 0;
  let cacheReadSum = 0;
  let cacheReadCount = 0;
  let cacheWriteSum = 0;
  let cacheWriteCount = 0;
  let tokEstimated = false;

  let costSum = 0;
  let costCount = 0;
  let costEstimated = false;

  const sessionCostBasis = normalizeCrossHarnessCostBasis(costBasis);

  for (const sid of orderedIds) {
    const entry = byId.get(sid);
    const sp = entry.raw;
    const kind = normalizeCrossHarnessSpanKind(sp.kind || sp.type);
    if (sp.raw_prompt || sp.raw_conversation || sp.hidden_reasoning || sp.chain_of_thought || sp.thinking) {
      secretsRedacted += 1;
    }
    const cleanTitle = scrubCrossHarnessValue(sp.title || `${kind} ${sid}`);
    const cleanTool = scrubCrossHarnessValue(sp.tool_name || '');
    secretsRedacted += cleanTitle.redactedCount + cleanTool.redactedCount;

    const startedAt = String(sp.started_at || sp.ts || '').trim();
    const parsedMs = startedAt ? Date.parse(startedAt) : NaN;
    let isLate = sp.late_arrival === true;
    if (Number.isFinite(parsedMs)) {
      if (maxPrevMs !== -Infinity && parsedMs < maxPrevMs) {
        isLate = true;
      } else if (parsedMs > maxPrevMs) {
        maxPrevMs = parsedMs;
      }
    }
    if (isLate && lateIds.length < 16) lateIds.push(sid);

    const rawDur = sp.duration_ms && typeof sp.duration_ms === 'object' ? sp.duration_ms.value : sp.duration_ms;
    const rawDurQual = sp.duration_ms && typeof sp.duration_ms === 'object' ? sp.duration_ms.status : sp.duration_quality;
    const hasDur = rawDur !== null && rawDur !== undefined && Number.isFinite(Number(rawDur));
    const durQual = normalizeCrossHarnessMetricQuality(rawDurQual, hasDur, sessionStale);
    const durVal = hasDur && durQual !== 'unknown' ? Math.max(0, Number(rawDur)) : null;

    const countDur = !childHasDur.has(sid);
    if (countDur) {
      if (durVal !== null) {
        if (durQual === 'estimated') {
          durEstimatedSum += durVal;
          durEstimatedCount += 1;
        } else {
          durObservedSum += durVal;
          durObservedCount += 1;
        }
      } else {
        durUnknownCount += 1;
      }
    }

    const extractIntMetric = (rawVal, rawQual, unit) => {
      const valObj = rawVal && typeof rawVal === 'object' ? rawVal : null;
      const num = valObj ? valObj.value : rawVal;
      const qRaw = valObj ? valObj.status : rawQual;
      const has = num !== null && num !== undefined && Number.isFinite(Number(num));
      const q = normalizeCrossHarnessMetricQuality(qRaw, has, sessionStale);
      return {
        value: has && q !== 'unknown' ? Math.max(0, Math.round(Number(num))) : null,
        unit,
        status: q,
        provenance: String(sp.provenance || adapterId),
      };
    };

    const inTok = extractIntMetric(sp.input_tokens, sp.token_quality, 'tokens');
    const outTok = extractIntMetric(sp.output_tokens, sp.token_quality, 'tokens');
    const cacheRead = extractIntMetric(sp.cache_read_tokens, sp.token_quality, 'tokens');
    const cacheWrite = extractIntMetric(sp.cache_write_tokens, sp.token_quality, 'tokens');

    if (!childHasTok.has(sid)) {
      if (inTok.value !== null) { inTokSum += inTok.value; inTokCount += 1; if (inTok.status === 'estimated') tokEstimated = true; }
      if (outTok.value !== null) { outTokSum += outTok.value; outTokCount += 1; if (outTok.status === 'estimated') tokEstimated = true; }
      if (cacheRead.value !== null) { cacheReadSum += cacheRead.value; cacheReadCount += 1; }
      if (cacheWrite.value !== null) { cacheWriteSum += cacheWrite.value; cacheWriteCount += 1; }
    }

    const spCostBasis = normalizeCrossHarnessCostBasis(sp.cost_basis) !== 'unknown'
      ? normalizeCrossHarnessCostBasis(sp.cost_basis)
      : sessionCostBasis;
    const rawCostObj = sp.cost_usd && typeof sp.cost_usd === 'object' ? sp.cost_usd : null;
    const rawCost = rawCostObj ? rawCostObj.value : sp.cost_usd;
    const rawCostQual = rawCostObj ? rawCostObj.status : sp.cost_quality;
    const hasCost = rawCost !== null && rawCost !== undefined && Number.isFinite(Number(rawCost));
    const costQual = normalizeCrossHarnessMetricQuality(rawCostQual, hasCost, sessionStale);
    const costVal = hasCost && costQual !== 'unknown' ? Math.max(0, Number(rawCost)) : null;
    if (!childHasCost.has(sid) && costVal !== null) {
      costSum += costVal;
      costCount += 1;
      if (costQual === 'estimated' || spCostBasis === 'list_equivalent_estimate') costEstimated = true;
    }

    const proofRef = String(sp.proof_ref || '').trim();
    const indVerified = Boolean(
      allowVerifiedOutcome
      && kind === 'verified_outcome'
      && proofRef
      && verifiedProofIds
      && verifiedProofIds.has(proofRef),
    );

    const parentOut = cycleBroken.has(sid) ? '' : (parentMap.get(sid) || '');
    if (parentOut && byId.has(parentOut)) {
      if (!childrenMap.has(parentOut)) childrenMap.set(parentOut, []);
      childrenMap.get(parentOut).push(sid);
    }

    const normalized = {
      span_id: sid,
      parent_span_id: parentOut,
      kind,
      title: cleanTitle.text || `${kind} ${sid}`,
      started_at: startedAt,
      ended_at: String(sp.ended_at || '').trim(),
      seq: Number.isFinite(Number(sp.seq)) ? Number(sp.seq) : (entry.orderIdx + 1),
      status: sessionStale && (!sp.status || sp.status === 'ok') ? 'stale' : String(sp.status || 'ok').toLowerCase(),
      duration_ms: { value: durVal, unit: 'ms', status: durQual, denominator: '1 span', provenance: String(sp.provenance || adapterId) },
      input_tokens: inTok,
      output_tokens: outTok,
      cache_read_tokens: cacheRead,
      cache_write_tokens: cacheWrite,
      cost_usd: { value: costVal, unit: 'usd', status: costQual, denominator: spCostBasis, provenance: String(sp.provenance || adapterId) },
      cost_basis: spCostBasis,
      harness: String(sp.harness || harness).toLowerCase(),
      provider: String(sp.provider || provider),
      model: String(sp.model || model),
      adapter_id: String(sp.adapter_id || adapterId),
      tool_name: cleanTool.text,
      attempt: Number.isFinite(Number(sp.attempt)) ? Math.max(0, Math.floor(Number(sp.attempt))) : 0,
      depth: depthMemo.get(sid) || 0,
      has_children: hasChildren.has(sid) && !cycleBroken.has(sid),
      orphaned_parent: orphaned.has(sid),
      late_arrival: isLate,
      cycle_broken: cycleBroken.has(sid),
      duplicate_count: entry.duplicateCount,
      independently_verified: indVerified,
      activity_only: !indVerified,
      proof_ref: proofRef,
      stable_ref: buildRedactedStableRef({ repoId, sessionId, revisionSha, spanId: sid }),
    };
    spans.push(normalized);
    spanById.set(sid, normalized);
  }

  // Iterative preorder traversal for causal waterfall ordering
  const waterfallOrder = [];
  const visitedWf = new Set();
  const roots = spans.filter((s) => !s.parent_span_id || !spanById.has(s.parent_span_id));
  for (const r of roots) {
    const stack = [r.span_id];
    while (stack.length > 0) {
      const curId = stack.pop();
      if (visitedWf.has(curId)) continue;
      visitedWf.add(curId);
      const node = spanById.get(curId);
      if (node) waterfallOrder.push(node);
      const kids = childrenMap.get(curId) || [];
      for (let k = kids.length - 1; k >= 0; k--) {
        if (!visitedWf.has(kids[k])) stack.push(kids[k]);
      }
    }
  }
  for (const s of spans) {
    if (!visitedWf.has(s.span_id)) waterfallOrder.push(s);
  }

  const mkSummaryInt = (sum, count, estimated, unit) => {
    if (count === 0) return { value: null, unit, status: 'unknown', denominator: '0 leaf spans', provenance: 'not_observed' };
    return {
      value: Math.round(sum),
      unit,
      status: sessionStale ? 'stale' : (estimated ? 'estimated' : 'observed'),
      denominator: `${count} leaf span(s)`,
      provenance: adapterId,
    };
  };

  let durationSummary = { value: null, unit: 'ms', status: 'unknown', denominator: `0/${spans.length} spans`, provenance: 'not_observed' };
  if (durObservedCount > 0 && durEstimatedCount === 0) {
    durationSummary = {
      value: Math.round(durObservedSum),
      unit: 'ms',
      status: sessionStale ? 'stale' : 'observed',
      denominator: `${durObservedCount} observed leaf span(s), ${durUnknownCount} unknown`,
      provenance: adapterId,
    };
  } else if (durObservedCount > 0 || durEstimatedCount > 0) {
    durationSummary = {
      value: Math.round(durObservedSum + durEstimatedSum),
      unit: 'ms',
      status: sessionStale ? 'stale' : 'estimated',
      denominator: `${durObservedCount} observed + ${durEstimatedCount} estimated leaf span(s)`,
      provenance: adapterId,
    };
  }

  const costSummary = costCount > 0
    ? {
      value: Math.round(costSum * 100000) / 100000,
      unit: 'usd',
      status: sessionStale ? 'stale' : ((costEstimated || sessionCostBasis === 'list_equivalent_estimate') ? 'estimated' : 'observed'),
      denominator: `${costCount} leaf span(s) (${sessionCostBasis})`,
      provenance: adapterId,
    }
    : { value: null, unit: 'usd', status: 'unknown', denominator: sessionCostBasis, provenance: 'not_observed' };

  return {
    chronological: spans,
    waterfall: waterfallOrder,
    childrenByParent: childrenMap,
    usage: {
      duration_ms: durationSummary,
      input_tokens: mkSummaryInt(inTokSum, inTokCount, tokEstimated, 'tokens'),
      output_tokens: mkSummaryInt(outTokSum, outTokCount, tokEstimated, 'tokens'),
      cache_read_tokens: mkSummaryInt(cacheReadSum, cacheReadCount, tokEstimated, 'tokens'),
      cache_write_tokens: mkSummaryInt(cacheWriteSum, cacheWriteCount, tokEstimated, 'tokens'),
      cost_usd: costSummary,
      cost_basis: sessionCostBasis,
      cost_disclosure: describeCrossHarnessCostBasis(sessionCostBasis),
      duplicate_counts_prevented: true,
    },
    anomalies: {
      deduplicated_spans: deduplicatedCount,
      duplicate_span_ids: dupIds,
      orphaned_spans: orphaned.size,
      orphan_span_ids: orphanIds,
      late_spans: lateIds.length,
      late_span_ids: lateIds,
      cyclic_refs_broken: cycleBroken.size,
      cyclic_span_ids: cycleIds,
      secrets_redacted: secretsRedacted,
    },
  };
}

export function projectCrossHarnessExecution({
  sessions = [],
  proofs = [],
  tasks = [],
  selectedRevision = '',
  repoId = '',
  optIn = false,
  snapshotFreshness = 'live',
  auth = {},
  filters = {},
  windowOffset = 0,
  windowLimit = 60,
} = {}) {
  const ctx = normalizeFleetAuthContext(auth);
  const requestedAccount = String(filters.account || auth.requestedAccount || '').trim();
  const wrongAccount = Boolean(
    ctx.mode === 'hosted'
    && requestedAccount
    && auth.principalAccount
    && requestedAccount !== String(auth.principalAccount).trim(),
  );
  const wrongRepo = Boolean(
    ctx.mode === 'hosted'
    && repoId
    && ctx.authorizedRepos
    && !ctx.authorizedRepos.has(String(repoId).trim()),
  );

  if (ctx.accessRevoked || auth.authorized === false || wrongAccount || wrongRepo) {
    return Object.freeze({
      schema: CROSS_HARNESS_INSPECTION_SCHEMA,
      read_only: true,
      opt_in_enabled: false,
      opt_in_required: true,
      authorization_scope: ctx.accessRevoked ? 'revoked' : 'unauthorized',
      access_restricted: true,
      access_notice: 'Access revoked, wrong account, or unauthorized repository scope. Cross-harness sessions, spans, counts, and references are omitted.',
      readonly_guard: CROSS_HARNESS_READONLY_GUARD,
      selected_revision: 'restricted',
      repository: 'restricted',
      source_gaps: Object.freeze([]),
      authority_evidence_gaps: Object.freeze([]),
      total_sessions: 0,
      sessions: Object.freeze([]),
    });
  }

  const selRev = String(selectedRevision || '').trim();
  const snapLive = ['live', 'fixture'].includes(String(snapshotFreshness || 'live').toLowerCase());
  const topSourceGaps = [];
  const topAuthGaps = [];
  if (!optIn) {
    topSourceGaps.push({
      code: 'external_observation_opt_in_disabled',
      severity: 'info',
      summary: 'External host harness observation is opt-in and currently disabled; no always-on collector is active.',
    });
  }
  if (!snapLive) {
    topAuthGaps.push({
      code: 'decapod_snapshot_not_live',
      severity: 'warning',
      summary: `Decapod verification authority freshness is ${snapshotFreshness || 'unknown'}; activity cannot be promoted to current proof.`,
    });
  }

  const rawList = Array.isArray(sessions) ? sessions : [];
  const rawProofs = Array.isArray(proofs) ? proofs : [];
  const rawTasks = Array.isArray(tasks) ? tasks : [];
  const harnessFilter = String(filters.harness || '').trim().toLowerCase();
  const providerFilter = String(filters.provider || '').trim().toLowerCase();
  const modelFilter = String(filters.model || '').trim().toLowerCase();
  const queryFilter = String(filters.q || '').trim().toLowerCase();
  const boundedLimit = Math.max(1, Math.min(200, Math.floor(Number(windowLimit) || 60)));
  const boundedOffset = Math.max(0, Math.floor(Number(windowOffset) || 0));

  const projected = [];

  for (const raw of rawList) {
    if (!raw || typeof raw !== 'object') continue;
    if (raw.external_only === true && !optIn) continue;
    if (!isFleetRecordAuthorized(raw, ctx)) continue;
    if (ctx.mode === 'hosted') {
      const sRepo = String(raw.repo_id || '').trim();
      if (!sRepo || (ctx.authorizedRepos && !ctx.authorizedRepos.has(sRepo))) continue;
      if (raw.account_id && auth.principalAccount && String(raw.account_id).trim() !== String(auth.principalAccount).trim()) continue;
    }

    const sId = sanitizeCrossHarnessRefSegment(raw.session_id || raw.id, 'session');
    const sRepo = String(raw.repo_id || '').trim();
    const sTask = String(raw.task_id || '').trim();
    const obsRev = String(raw.observed_revision || raw.revision_sha || '').trim();
    const sHarness = String(raw.harness || 'unknown').trim().toLowerCase();
    const sProvider = String(raw.provider || 'unknown').trim();
    const sModel = String(raw.model || 'unknown').trim();
    const sAdapter = String(raw.adapter_id || 'pincher.observation.v1').trim();

    let revMatch = 'unknown';
    if (obsRev && selRev) {
      revMatch = obsRev.toLowerCase() === selRev.toLowerCase() ? 'exact' : 'mismatch';
    }
    let bindingState = 'bound_verified';
    if (!sRepo || (!sTask && !obsRev)) bindingState = 'unbound_external';
    else if (revMatch === 'mismatch') bindingState = 'revision_mismatch';

    const freshness = raw.offline === true
      ? 'offline'
      : (raw.stale === true ? 'stale' : String(raw.freshness || 'observed').toLowerCase());
    const sessionStale = freshness === 'stale' || freshness === 'offline';

    // Match canonical Decapod proofs strictly for the exact candidate SHA
    const verifiedProofIds = new Set();
    const verifiedProofs = [];
    const unresolvedChecks = [];
    const authGaps = [];

    for (const p of rawProofs) {
      if (!p || typeof p !== 'object') continue;
      if (!isFleetRecordAuthorized(p, ctx)) continue;
      const targetRef = String(p.target_ref || p.task_id || '').trim();
      if (sTask && targetRef && targetRef !== sTask) continue;
      const st = String(p.status || '').toLowerCase();
      const app = String(p.applicability || '').toLowerCase();
      const cand = String(p.candidate_sha || '').trim();
      const matchesCand = !selRev || !cand || cand.toLowerCase() === selRev.toLowerCase();
      const isValid = snapLive
        && !p.revoked
        && (st === 'verified' || st === 'pass' || st === 'passed' || st === 'ok')
        && app !== 'stale' && app !== 'historical_stale_head' && app !== 'wrong_candidate' && !app.startsWith('mismatched_')
        && matchesCand;
      if (isValid) {
        const pid = String(p.id || p.proof_id || '').trim();
        if (pid) verifiedProofIds.add(pid);
        verifiedProofs.push({
          proof_id: pid || 'proof',
          status: 'verified',
          candidate_sha: cand,
          freshness: String(p.applicability || 'current'),
          provenance: `decapod.proof:${pid || 'proof'}`,
        });
      } else {
        unresolvedChecks.push({
          check_id: String(p.id || p.check_id || 'check'),
          label: String(p.kind || p.label || p.id || 'check'),
          status: st || 'unresolved',
          candidate_sha: cand,
          provenance: `decapod.proof:${String(p.id || 'check')}`,
        });
      }
    }

    if (sTask) {
      for (const t of rawTasks) {
        if (!t || t.id !== sTask) continue;
        if (t.verification_state !== 'verified' && verifiedProofs.length === 0) {
          unresolvedChecks.push({
            check_id: `task:${t.id}:verification`,
            label: `Task verification gate (${t.id})`,
            status: String(t.verification_state || 'unverified'),
            candidate_sha: selRev,
            provenance: `decapod.task:${t.id}`,
          });
        }
      }
    }

    const tree = buildCrossHarnessCausalTree(raw.spans || [], {
      sessionId: sId,
      repoId: sRepo || repoId,
      revisionSha: obsRev,
      harness: sHarness,
      provider: sProvider,
      model: sModel,
      adapterId: sAdapter,
      costBasis: raw.cost_basis || 'unknown',
      sessionStale,
      verifiedProofIds,
      allowVerifiedOutcome: bindingState === 'bound_verified' && revMatch !== 'mismatch' && snapLive,
    });

    const sourceGaps = Array.isArray(raw.source_gaps) ? [...raw.source_gaps] : [];
    if (bindingState === 'unbound_external') {
      sourceGaps.push({ code: 'unbound_external_session', severity: 'warning', summary: 'External session has no verified Decapod repo/task/revision binding.' });
    }
    if (revMatch === 'mismatch') {
      sourceGaps.push({ code: 'revision_mismatch', severity: 'warning', summary: `Observed revision ${obsRev.slice(0, 12)} differs from selected revision ${selRev.slice(0, 12)}.` });
    }
    if (freshness === 'offline') {
      sourceGaps.push({ code: 'source_offline', severity: 'warning', summary: 'External observation source is offline; cached spans are stale.' });
    } else if (freshness === 'stale') {
      sourceGaps.push({ code: 'source_stale', severity: 'warning', summary: 'External observation source is stale.' });
    }
    if (tree.anomalies.deduplicated_spans > 0) {
      sourceGaps.push({ code: 'duplicate_spans_deduplicated', severity: 'info', summary: `Deduplicated ${tree.anomalies.deduplicated_spans} duplicate span(s).`, span_ids: tree.anomalies.duplicate_span_ids });
    }
    if (tree.anomalies.orphaned_spans > 0) {
      sourceGaps.push({ code: 'lost_or_orphaned_spans', severity: 'warning', summary: `${tree.anomalies.orphaned_spans} span(s) reference a missing parent span.`, span_ids: tree.anomalies.orphan_span_ids });
    }
    if (tree.anomalies.late_spans > 0) {
      sourceGaps.push({ code: 'late_spans', severity: 'info', summary: `${tree.anomalies.late_spans} span(s) arrived out of chronological order.`, span_ids: tree.anomalies.late_span_ids });
    }
    if (tree.anomalies.cyclic_refs_broken > 0) {
      sourceGaps.push({ code: 'cyclic_span_refs_broken', severity: 'warning', summary: `Broke ${tree.anomalies.cyclic_refs_broken} cyclic parent_span_id reference(s).`, span_ids: tree.anomalies.cyclic_span_ids });
    }

    let verStatus = 'unverified_activity_only';
    let exactVerified = false;
    let explanation = 'Execution activity observed; no canonical Decapod verification receipt binds this session to the exact eligible candidate.';
    if (bindingState === 'unbound_external') {
      authGaps.push({ code: 'no_decapod_candidate_binding', severity: 'warning', summary: 'Unbound external session never establishes Decapod verification or admission.' });
    } else if (revMatch === 'mismatch') {
      verStatus = 'stale_revision_mismatch';
      authGaps.push({ code: 'candidate_revision_mismatch', severity: 'warning', summary: 'Observed session revision mismatches selected candidate revision.' });
      explanation = 'Revision mismatch: historical trace cannot verify the active candidate.';
    } else if (!snapLive) {
      verStatus = 'unknown';
      authGaps.push({ code: 'verification_authority_stale', severity: 'warning', summary: 'Decapod verification ledger is not live.' });
    } else if (unresolvedChecks.length > 0) {
      const hasFailed = unresolvedChecks.some((c) => c.status === 'fail' || c.status === 'failed' || c.status === 'error');
      verStatus = hasFailed ? 'failed_checks' : 'unresolved_checks';
      explanation = hasFailed
        ? 'Required Decapod verification checks failed; execution activity does not override failed checks.'
        : 'Decapod verification checks remain unresolved; execution activity is not admission or completion.';
      authGaps.push({ code: 'unresolved_decapod_checks', severity: 'warning', summary: `${unresolvedChecks.length} Decapod check(s) remain unresolved.` });
    } else if (verifiedProofs.length > 0 && bindingState === 'bound_verified') {
      verStatus = 'verified_exact_candidate';
      exactVerified = true;
      explanation = 'Independently verified by canonical Decapod proof for the exact eligible candidate.';
    } else {
      authGaps.push({ code: 'missing_canonical_proof', severity: 'info', summary: 'No canonical Decapod proof is linked yet.' });
    }

    if (harnessFilter && sHarness !== harnessFilter) continue;
    if (providerFilter && sProvider.toLowerCase() !== providerFilter) continue;
    if (modelFilter && !sModel.toLowerCase().includes(modelFilter)) continue;

    const totalSpans = tree.chronological.length;
    const sliceStart = Math.min(boundedOffset, totalSpans);
    const sliceEnd = Math.min(totalSpans, sliceStart + boundedLimit);
    const sessionObj = {
      session_id: sId,
      stable_ref: buildRedactedStableRef({ repoId: sRepo || repoId, sessionId: sId, revisionSha: obsRev }),
      harness: sHarness,
      adapter_id: sAdapter,
      adapter_kind: String(raw.adapter_kind || 'pincher_observation'),
      provider: sProvider,
      model: sModel,
      repo_id: sRepo,
      task_id: sTask,
      observed_revision: obsRev,
      selected_revision: selRev,
      revision_match: revMatch,
      binding_state: bindingState,
      freshness,
      authority_boundary: 'read_only_observation_never_authorizes_work',
      started_at: String(raw.started_at || ''),
      updated_at: String(raw.updated_at || ''),
      usage: tree.usage,
      verification: {
        activity_status: totalSpans === 0
          ? 'no_activity_observed'
          : (sessionStale ? 'stale_observation' : (tree.chronological.some((s) => s.kind === 'retry') ? 'retries_observed' : 'spans_completed')),
        decapod_verification_status: verStatus,
        eligible_candidate_sha: selRev,
        exact_candidate_verified: exactVerified,
        activity_never_proves_completion: true,
        unresolved_checks: unresolvedChecks,
        verified_proofs: verifiedProofs,
        authority_evidence_gaps: authGaps,
        explanation,
      },
      source_gaps: sourceGaps,
      span_total: totalSpans,
      deduplicated_spans: tree.anomalies.deduplicated_spans,
      orphaned_spans: tree.anomalies.orphaned_spans,
      late_spans: tree.anomalies.late_spans,
      cyclic_refs_broken: tree.anomalies.cyclic_refs_broken,
      secrets_redacted: tree.anomalies.secrets_redacted + (raw.raw_conversation ? 1 : 0) + (raw.hidden_reasoning ? 1 : 0),
      window: {
        offset: sliceStart,
        limit: boundedLimit,
        returned: sliceEnd - sliceStart,
        total: totalSpans,
        has_more: sliceEnd < totalSpans,
        virtualized_recommended: totalSpans > 100,
      },
      spans: tree.chronological.slice(sliceStart, sliceEnd),
      waterfall_spans: tree.waterfall.slice(sliceStart, sliceEnd),
      _all_chronological: tree.chronological,
      _all_waterfall: tree.waterfall,
    };

    if (queryFilter) {
      const hay = `${sId} ${sHarness} ${sProvider} ${sModel} ${sRepo} ${sTask} ${obsRev} ${bindingState} ${verStatus}`.toLowerCase();
      if (!hay.includes(queryFilter) && !tree.chronological.slice(0, 200).some((sp) => `${sp.title} ${sp.kind} ${sp.tool_name} ${sp.span_id}`.toLowerCase().includes(queryFilter))) {
        continue;
      }
    }
    projected.push(sessionObj);
  }

  return {
    schema: CROSS_HARNESS_INSPECTION_SCHEMA,
    read_only: true,
    opt_in_enabled: Boolean(optIn),
    opt_in_required: true,
    authorization_scope: ctx.mode === 'hosted' ? 'hosted_authorized' : 'local_readonly',
    access_restricted: false,
    readonly_guard: CROSS_HARNESS_READONLY_GUARD,
    repository: String(repoId || ''),
    selected_revision: selRev,
    source_gaps: topSourceGaps,
    authority_evidence_gaps: topAuthGaps,
    total_sessions: projected.length,
    sessions: projected,
  };
}

export function buildSynthetic25kCrossHarnessFixture({
  eventCount = 25000,
  repoId = 'synthetic-org/synthetic-repo',
  headSha = 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
  otherSha = 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',
} = {}) {
  const count = Math.max(100, Math.floor(Number(eventCount) || 25000));
  const spans25k = new Array(count);
  for (let i = 0; i < count; i++) {
    const isRoot = i % 10 === 0;
    const kind = isRoot
      ? 'model_call'
      : (i % 10 === 4 ? 'retry' : (i % 10 === 7 ? 'context_compaction' : (i % 10 === 9 ? 'handoff' : 'tool_call')));
    spans25k[i] = {
      span_id: `sp_25k_${String(i).padStart(5, '0')}`,
      parent_span_id: isRoot ? '' : `sp_25k_${String(Math.floor(i / 10) * 10).padStart(5, '0')}`,
      kind,
      title: `Execution step ${i} (${kind})`,
      started_at: new Date(Date.UTC(2026, 11, 23, 10, 0, 0) + i * 250).toISOString(),
      seq: i + 1,
      status: kind === 'retry' ? 'retry' : 'ok',
      duration_ms: 45,
      duration_quality: 'observed',
      input_tokens: isRoot ? 320 : 120,
      output_tokens: isRoot ? 64 : 24,
      token_quality: 'observed',
      cost_basis: 'included_subscription',
    };
  }
  return {
    repoId,
    headSha,
    proofs: [
      { id: 'proof_25k_pending', target_ref: 'T-130-scale', kind: 'decapod.validate', status: 'pending', applicability: 'pending', candidate_sha: headSha },
      { id: 'proof_codex_exact', target_ref: 'T-130-codex', kind: 'decapod.validate', status: 'verified', applicability: 'current_verified', candidate_sha: headSha },
    ],
    sessions: [
      {
        session_id: 'sess_claude_25k',
        harness: 'claude-code',
        adapter_id: 'pincher.observation.v1',
        adapter_kind: 'pincher_observation',
        provider: 'anthropic',
        model: 'claude-sonnet-4-6',
        repo_id: repoId,
        task_id: 'T-130-scale',
        observed_revision: headSha,
        freshness: 'observed',
        cost_basis: 'included_subscription',
        external_only: true,
        spans: spans25k,
      },
      {
        session_id: 'sess_codex_verified',
        harness: 'codex',
        adapter_id: 'amnion.projection.v1',
        adapter_kind: 'amnion_projection',
        provider: 'openai',
        model: 'gpt-5.4',
        repo_id: repoId,
        task_id: 'T-130-codex',
        observed_revision: headSha,
        freshness: 'observed',
        cost_basis: 'metered_api',
        spans: [
          { span_id: 'cx_r1', kind: 'model_call', title: 'Audit patch', started_at: '2026-12-23T10:00:00Z', seq: 1, duration_ms: 1400, duration_quality: 'observed', input_tokens: 4800, output_tokens: 620, cache_read_tokens: 2100, token_quality: 'observed', cost_usd: 0.019, cost_quality: 'observed', cost_basis: 'metered_api' },
          { span_id: 'cx_v1', parent_span_id: 'cx_r1', kind: 'verified_outcome', title: 'Decapod validate proof', started_at: '2026-12-23T10:01:00Z', seq: 2, duration_ms: 3200, duration_quality: 'observed', proof_ref: 'proof_codex_exact' },
        ],
      },
      {
        session_id: 'sess_mismatch_rev',
        harness: 'codex',
        adapter_id: 'pincher.observation.v1',
        provider: 'openai',
        model: 'gpt-5.4',
        repo_id: repoId,
        task_id: 'T-130-codex',
        observed_revision: otherSha,
        freshness: 'observed',
        external_only: true,
        cost_basis: 'unknown',
        spans: [{ span_id: 'mm_1', kind: 'tool_call', title: 'Stale branch test', started_at: '2026-12-23T09:00:00Z', seq: 1 }],
      },
    ],
  };
}

// ============================================================================
// Experiential Motion Core (Damped Spring Physics, 0Hz Idle) & Machined Copy Bar
// ============================================================================

export const EXPERIENTIAL_MOTION_SCHEMA = 'darkmatter.experiential_motion.v1';

export const SPRING_PRESETS = Object.freeze({
  tactile: Object.freeze({ stiffness: 380, damping: 32, mass: 1, precision: 0.002, velocityPrecision: 0.02 }),
  drawer: Object.freeze({ stiffness: 290, damping: 28, mass: 1, precision: 0.002, velocityPrecision: 0.02 }),
  ambient: Object.freeze({ stiffness: 185, damping: 24, mass: 1, precision: 0.004, velocityPrecision: 0.04 }),
  kinetic: Object.freeze({ stiffness: 230, damping: 26, mass: 1, precision: 0.002, velocityPrecision: 0.02 }),
  snappy: Object.freeze({ stiffness: 460, damping: 34, mass: 1, precision: 0.002, velocityPrecision: 0.02 }),
});

export function prefersReducedMotion(win = globalThis.window) {
  try {
    const targetWin = win || globalThis;
    if (typeof targetWin?.matchMedia === 'function') {
      return Boolean(targetWin.matchMedia('(prefers-reduced-motion: reduce)')?.matches);
    }
  } catch (_) {}
  return false;
}

function safeSetStyleVar(el, prop, value) {
  if (!el || !el.style) return;
  try {
    if (typeof el.style.setProperty === 'function') {
      el.style.setProperty(prop, String(value));
    } else {
      el.style[prop] = String(value);
    }
  } catch (_) {}
}

function safeRemoveStyleVar(el, prop) {
  if (!el || !el.style) return;
  try {
    if (typeof el.style.removeProperty === 'function') {
      el.style.removeProperty(prop);
    } else {
      delete el.style[prop];
    }
  } catch (_) {}
}

function safeAddClass(el, cls) {
  if (!el || !cls) return;
  if (el.classList && typeof el.classList.add === 'function') {
    el.classList.add(cls);
    return;
  }
  const parts = String(el.className || '').split(/\s+/).filter(Boolean);
  if (!parts.includes(cls)) {
    parts.push(cls);
    el.className = parts.join(' ');
  }
}

function safeRemoveClass(el, cls) {
  if (!el || !cls) return;
  if (el.classList && typeof el.classList.remove === 'function') {
    el.classList.remove(cls);
    return;
  }
  const parts = String(el.className || '').split(/\s+/).filter((p) => p && p !== cls);
  el.className = parts.join(' ');
}

function safeHasClass(el, cls) {
  if (!el || !cls) return false;
  if (el.classList && typeof el.classList.contains === 'function') {
    return el.classList.contains(cls);
  }
  return String(el.className || '').split(/\s+/).includes(cls);
}

function safeRemoveAttr(el, name) {
  if (!el || !name) return;
  if (typeof el.removeAttribute === 'function') {
    el.removeAttribute(name);
  } else if (el.attributes && typeof el.attributes.delete === 'function') {
    el.attributes.delete(name);
  }
}

function resolveMotionEnv(env = {}) {
  const win = env.win || globalThis.window || globalThis;
  const raf = typeof env.requestAnimationFrame === 'function'
    ? env.requestAnimationFrame
    : (typeof win?.requestAnimationFrame === 'function' ? (cb) => win.requestAnimationFrame(cb) : null);
  const caf = typeof env.cancelAnimationFrame === 'function'
    ? env.cancelAnimationFrame
    : (typeof win?.cancelAnimationFrame === 'function' ? (id) => win.cancelAnimationFrame(id) : () => {});
  const now = typeof env.now === 'function'
    ? env.now
    : (typeof win?.performance?.now === 'function' ? () => win.performance.now() : () => Date.now());
  const isReducedMotion = () => {
    if (typeof env.reducedMotion === 'function') return Boolean(env.reducedMotion());
    if (typeof env.reducedMotion === 'boolean') return env.reducedMotion;
    return prefersReducedMotion(win);
  };
  return { win, raf, caf, now, isReducedMotion };
}

export function stepSpring(state, dtSeconds, config = {}) {
  const stiffness = Math.max(1, Number(config.stiffness ?? SPRING_PRESETS.tactile.stiffness));
  const damping = Math.max(0.1, Number(config.damping ?? SPRING_PRESETS.tactile.damping));
  const mass = Math.max(0.05, Number(config.mass ?? SPRING_PRESETS.tactile.mass));
  const precision = Math.max(1e-6, Number(config.precision ?? 0.002));
  const velocityPrecision = Math.max(1e-5, Number(config.velocityPrecision ?? precision * 10));

  const target = Number.isFinite(state?.target) ? Number(state.target) : 0;
  let value = Number.isFinite(state?.value) ? Number(state.value) : target;
  let velocity = Number.isFinite(state?.velocity) ? Number(state.velocity) : 0;

  if (Math.abs(target - value) <= precision && Math.abs(velocity) <= velocityPrecision) {
    return { value: target, velocity: 0, target, settled: true };
  }

  const clampedDt = Math.min(0.05, Math.max(0.0001, Number.isFinite(dtSeconds) ? dtSeconds : 1 / 60));
  const maxStep = 1 / 120;
  const steps = Math.max(1, Math.ceil(clampedDt / maxStep));
  const h = clampedDt / steps;

  for (let i = 0; i < steps; i++) {
    const displacement = value - target;
    const force = -stiffness * displacement - damping * velocity;
    const acceleration = force / mass;
    velocity += acceleration * h;
    value += velocity * h;
  }

  if (Math.abs(target - value) <= precision && Math.abs(velocity) <= velocityPrecision) {
    return { value: target, velocity: 0, target, settled: true };
  }
  return { value, velocity, target, settled: false };
}

export function createSpringValue(initialValue = 0, config = {}, env = {}) {
  const cfg = { ...SPRING_PRESETS.tactile, ...(config || {}) };
  const motion = resolveMotionEnv(env);
  const startVal = Number.isFinite(initialValue) ? Number(initialValue) : 0;
  let state = { value: startVal, velocity: 0, target: startVal, settled: true };
  let rafId = 0;
  let lastTs = null;
  let destroyed = false;
  const listeners = new Set();

  function emit() {
    for (const fn of listeners) {
      try {
        fn(state.value, state);
      } catch (_) {}
    }
  }

  function stopLoop() {
    if (rafId) {
      motion.caf(rafId);
      rafId = 0;
    }
    lastTs = null;
  }

  function tick(ts) {
    rafId = 0;
    if (destroyed) return;
    const stamp = Number.isFinite(ts) ? ts : motion.now();
    const dt = lastTs === null ? (1 / 60) : Math.max(0.001, (stamp - lastTs) / 1000);
    lastTs = stamp;
    state = stepSpring(state, dt, cfg);
    emit();
    if (!state.settled && !destroyed && motion.raf) {
      rafId = motion.raf(tick);
    } else {
      lastTs = null;
    }
  }

  function setTarget(nextTarget, { immediate = false } = {}) {
    if (destroyed) return state.value;
    const target = Number.isFinite(nextTarget) ? Number(nextTarget) : state.target;
    if (immediate || motion.isReducedMotion() || !motion.raf) {
      stopLoop();
      state = { value: target, velocity: 0, target, settled: true };
      emit();
      return state.value;
    }
    state = { ...state, target };
    const dist = Math.abs(state.target - state.value);
    const vel = Math.abs(state.velocity);
    if (dist <= cfg.precision && vel <= cfg.velocityPrecision) {
      stopLoop();
      state = { value: target, velocity: 0, target, settled: true };
      emit();
      return state.value;
    }
    state.settled = false;
    if (!rafId) {
      lastTs = null;
      rafId = motion.raf(tick);
    }
    return state.value;
  }

  function jump(nextValue) {
    stopLoop();
    const val = Number.isFinite(nextValue) ? Number(nextValue) : state.value;
    state = { value: val, velocity: 0, target: val, settled: true };
    emit();
    return val;
  }

  function step(dtSeconds = 1 / 60) {
    if (destroyed) return state;
    state = stepSpring(state, dtSeconds, cfg);
    emit();
    if (state.settled) stopLoop();
    return state;
  }

  function subscribe(fn) {
    if (typeof fn !== 'function') return () => {};
    listeners.add(fn);
    return () => { listeners.delete(fn); };
  }

  function destroy() {
    destroyed = true;
    stopLoop();
    listeners.clear();
  }

  return {
    setTarget,
    jump,
    step,
    subscribe,
    destroy,
    get: () => state.value,
    getVelocity: () => state.velocity,
    getTarget: () => state.target,
    isSettled: () => state.settled,
    isRunning: () => rafId !== 0,
  };
}

export function createSpringGroup(initialValues = {}, config = {}, env = {}) {
  const cfg = { ...SPRING_PRESETS.tactile, ...(config || {}) };
  const motion = resolveMotionEnv(env);
  const channels = new Map();
  for (const [k, raw] of Object.entries(initialValues || {})) {
    const v = Number.isFinite(raw) ? Number(raw) : 0;
    channels.set(k, { value: v, velocity: 0, target: v, settled: true });
  }
  let rafId = 0;
  let lastTs = null;
  let destroyed = false;
  const listeners = new Set();

  function snapshotValues() {
    const out = {};
    for (const [k, s] of channels.entries()) out[k] = s.value;
    return out;
  }

  function snapshotTargets() {
    const out = {};
    for (const [k, s] of channels.entries()) out[k] = s.target;
    return out;
  }

  function allSettled() {
    for (const s of channels.values()) {
      if (!s.settled) return false;
    }
    return true;
  }

  function emit() {
    const vals = snapshotValues();
    const settled = allSettled();
    for (const fn of listeners) {
      try {
        fn(vals, settled);
      } catch (_) {}
    }
  }

  function stopLoop() {
    if (rafId) {
      motion.caf(rafId);
      rafId = 0;
    }
    lastTs = null;
  }

  function tick(ts) {
    rafId = 0;
    if (destroyed) return;
    const stamp = Number.isFinite(ts) ? ts : motion.now();
    const dt = lastTs === null ? (1 / 60) : Math.max(0.001, (stamp - lastTs) / 1000);
    lastTs = stamp;
    let settledAll = true;
    for (const [k, s] of channels.entries()) {
      if (s.settled) continue;
      const next = stepSpring(s, dt, cfg);
      channels.set(k, next);
      if (!next.settled) settledAll = false;
    }
    emit();
    if (!settledAll && !destroyed && motion.raf) {
      rafId = motion.raf(tick);
    } else {
      lastTs = null;
    }
  }

  function setTargets(partialTargets = {}, { immediate = false } = {}) {
    if (destroyed) return snapshotValues();
    const instant = immediate || motion.isReducedMotion() || !motion.raf;
    let needsRun = false;
    for (const [k, raw] of Object.entries(partialTargets || {})) {
      if (!Number.isFinite(raw)) continue;
      const target = Number(raw);
      const cur = channels.get(k) || { value: target, velocity: 0, target, settled: true };
      if (instant) {
        channels.set(k, { value: target, velocity: 0, target, settled: true });
      } else {
        const settled = Math.abs(target - cur.value) <= cfg.precision && Math.abs(cur.velocity) <= cfg.velocityPrecision;
        channels.set(k, {
          value: settled ? target : cur.value,
          velocity: settled ? 0 : cur.velocity,
          target,
          settled,
        });
        if (!settled) needsRun = true;
      }
    }
    if (instant || !needsRun) {
      stopLoop();
      emit();
      return snapshotValues();
    }
    if (!rafId) {
      lastTs = null;
      rafId = motion.raf(tick);
    }
    return snapshotValues();
  }

  function jump(partialValues = {}) {
    stopLoop();
    for (const [k, raw] of Object.entries(partialValues || {})) {
      if (!Number.isFinite(raw)) continue;
      const v = Number(raw);
      channels.set(k, { value: v, velocity: 0, target: v, settled: true });
    }
    emit();
    return snapshotValues();
  }

  function step(dtSeconds = 1 / 60) {
    if (destroyed) return snapshotValues();
    let settledAll = true;
    for (const [k, s] of channels.entries()) {
      const next = stepSpring(s, dtSeconds, cfg);
      channels.set(k, next);
      if (!next.settled) settledAll = false;
    }
    emit();
    if (settledAll) stopLoop();
    return snapshotValues();
  }

  function subscribe(fn) {
    if (typeof fn !== 'function') return () => {};
    listeners.add(fn);
    return () => { listeners.delete(fn); };
  }

  function destroy() {
    destroyed = true;
    stopLoop();
    listeners.clear();
  }

  return {
    setTargets,
    jump,
    step,
    subscribe,
    destroy,
    getValues: snapshotValues,
    getTargets: snapshotTargets,
    isSettled: allSettled,
    isRunning: () => rafId !== 0,
  };
}

function measureRelativePillRect(containerEl, activeEl) {
  if (!containerEl || !activeEl) return null;
  const ow = Number(activeEl.offsetWidth || 0);
  const oh = Number(activeEl.offsetHeight || 0);
  if (ow > 0 && oh > 0 && activeEl.offsetParent === containerEl) {
    return {
      x: Number(activeEl.offsetLeft || 0),
      y: Number(activeEl.offsetTop || 0),
      w: ow,
      h: oh,
    };
  }
  if (typeof containerEl.getBoundingClientRect === 'function' && typeof activeEl.getBoundingClientRect === 'function') {
    const cr = containerEl.getBoundingClientRect();
    const ar = activeEl.getBoundingClientRect();
    if (ar && ar.width > 0 && ar.height > 0 && cr) {
      return {
        x: ar.left - cr.left + Number(containerEl.scrollLeft || 0),
        y: ar.top - cr.top + Number(containerEl.scrollTop || 0),
        w: ar.width,
        h: ar.height,
      };
    }
  }
  return null;
}

export function createGlidingPillController(options = {}) {
  const springConfig = { ...SPRING_PRESETS.tactile, ...(options.spring || {}) };
  const motion = resolveMotionEnv(options);
  const memoryByScope = new Map();
  const springsByScope = new Map();
  let destroyed = false;

  function ensureIndicator(containerEl, doc, indicatorClass) {
    if (!containerEl) return null;
    const cls = indicatorClass || 'dl-glide-indicator';
    safeAddClass(containerEl, 'dl-glide-host');
    let pill = null;
    const children = containerEl.children || containerEl.childNodes || [];
    for (let i = 0; i < children.length; i++) {
      const ch = children[i];
      if (safeHasClass(ch, cls) || ch?.getAttribute?.('data-dl-glide-indicator') === 'true') {
        pill = ch;
        break;
      }
    }
    if (!pill) {
      const d = doc || containerEl.ownerDocument || globalThis.document;
      if (!d || typeof d.createElement !== 'function') return null;
      pill = d.createElement('span');
      pill.className = cls;
      pill.setAttribute('aria-hidden', 'true');
      pill.setAttribute('data-dl-glide-indicator', 'true');
      if (typeof containerEl.insertBefore === 'function' && containerEl.firstChild) {
        containerEl.insertBefore(pill, containerEl.firstChild);
      } else if (typeof containerEl.appendChild === 'function') {
        containerEl.appendChild(pill);
      }
    }
    return pill;
  }

  function applyRect(pill, vals) {
    if (!pill) return;
    safeSetStyleVar(pill, '--dl-pill-x', `${vals.x.toFixed(2)}px`);
    safeSetStyleVar(pill, '--dl-pill-y', `${vals.y.toFixed(2)}px`);
    safeSetStyleVar(pill, '--dl-pill-w', `${Math.max(0, vals.w).toFixed(2)}px`);
    safeSetStyleVar(pill, '--dl-pill-h', `${Math.max(0, vals.h).toFixed(2)}px`);
    safeSetStyleVar(pill, '--dl-pill-o', vals.o.toFixed(3));
  }

  function sync(containerEl, activeEl, opts = {}) {
    if (destroyed || !containerEl) return false;
    const scopeKey = String(opts.scopeKey || containerEl.id || 'default');
    const pill = ensureIndicator(containerEl, opts.doc, opts.indicatorClass);
    if (!pill) return false;

    const rect = measureRelativePillRect(containerEl, activeEl);
    if (!rect || rect.w <= 0 || rect.h <= 0) {
      safeSetStyleVar(pill, '--dl-pill-o', '0');
      safeRemoveClass(containerEl, 'dl-glide-ready');
      return false;
    }

    safeAddClass(containerEl, 'dl-glide-ready');
    const prev = memoryByScope.get(scopeKey);
    memoryByScope.set(scopeKey, rect);

    let entry = springsByScope.get(scopeKey);
    if (entry) {
      entry.spring.destroy();
    }

    const startRect = (!opts.immediate && prev && !motion.isReducedMotion()) ? prev : rect;
    const spring = createSpringGroup(
      { x: startRect.x, y: startRect.y, w: startRect.w, h: startRect.h, o: 1 },
      springConfig,
      options,
    );
    entry = { spring, pill, containerEl };
    springsByScope.set(scopeKey, entry);

    applyRect(pill, { x: startRect.x, y: startRect.y, w: startRect.w, h: startRect.h, o: 1 });
    spring.subscribe((vals, settled) => {
      applyRect(pill, vals);
      if (settled) {
        memoryByScope.set(scopeKey, { x: vals.x, y: vals.y, w: vals.w, h: vals.h });
      }
    });

    const moved = Math.abs(rect.x - startRect.x) > 0.25
      || Math.abs(rect.y - startRect.y) > 0.25
      || Math.abs(rect.w - startRect.w) > 0.25
      || Math.abs(rect.h - startRect.h) > 0.25;

    if (moved && !opts.immediate && !motion.isReducedMotion()) {
      spring.setTargets({ x: rect.x, y: rect.y, w: rect.w, h: rect.h, o: 1 });
    } else {
      spring.jump({ x: rect.x, y: rect.y, w: rect.w, h: rect.h, o: 1 });
    }
    return true;
  }

  function isRunning() {
    for (const entry of springsByScope.values()) {
      if (entry.spring.isRunning()) return true;
    }
    return false;
  }

  function destroy() {
    destroyed = true;
    for (const entry of springsByScope.values()) {
      entry.spring.destroy();
    }
    springsByScope.clear();
    memoryByScope.clear();
  }

  return { sync, isRunning, destroy };
}

const DEFAULT_AFFECTIVE_SELECTOR = [
  '.dl-affective',
  '.dl-copybar',
  '.glass-drawer',
  '.gov-card',
  '.gov-four-reality',
  '.cp-action-card',
  '.day0-gov-box',
  '.dm-ch-boundary-card',
  '.dm-settings-card',
  '.dm-load-error-card',
  '.dm-drawer',
  '.dm-empty',
  '.dm-info-card',
  '.dm-pro-modal',
].join(', ');

export function installAffectiveSurfaceDelegation(rootEl, options = {}) {
  if (!rootEl || typeof rootEl.addEventListener !== 'function') {
    return { destroy() {}, isRunning: () => false, getActiveElement: () => null };
  }
  const selector = options.selector || DEFAULT_AFFECTIVE_SELECTOR;
  const motion = resolveMotionEnv(options);
  let activeEl = null;
  let destroyed = false;

  const spring = createSpringGroup({ mx: 50, my: 50, glow: 0 }, SPRING_PRESETS.ambient, options);

  spring.subscribe((vals, settled) => {
    if (!activeEl) return;
    safeSetStyleVar(activeEl, '--dl-mx', `${vals.mx.toFixed(2)}%`);
    safeSetStyleVar(activeEl, '--dl-my', `${vals.my.toFixed(2)}%`);
    safeSetStyleVar(activeEl, '--dl-glow', vals.glow.toFixed(3));
    if (settled && vals.glow <= 0.005) {
      safeRemoveAttr(activeEl, 'data-dl-affective-active');
      safeRemoveStyleVar(activeEl, '--dl-glow');
      activeEl = null;
    }
  });

  function findSurface(target) {
    if (!target || typeof target.closest !== 'function') return null;
    const hit = target.closest(selector);
    if (!hit) return null;
    if (typeof rootEl.contains === 'function' && !rootEl.contains(hit)) return null;
    return hit;
  }

  function clearActiveImmediate(el) {
    if (!el) return;
    safeRemoveAttr(el, 'data-dl-affective-active');
    safeRemoveStyleVar(el, '--dl-glow');
  }

  function onPointerMove(ev) {
    if (destroyed || motion.isReducedMotion()) return;
    const surface = findSurface(ev?.target);
    if (!surface) {
      if (activeEl) {
        spring.setTargets({ glow: 0 });
      }
      return;
    }
    if (typeof surface.getBoundingClientRect !== 'function') return;
    const rect = surface.getBoundingClientRect();
    if (!rect || rect.width <= 1 || rect.height <= 1) return;
    const px = Math.max(0, Math.min(100, ((Number(ev.clientX) - rect.left) / rect.width) * 100));
    const py = Math.max(0, Math.min(100, ((Number(ev.clientY) - rect.top) / rect.height) * 100));

    if (activeEl !== surface) {
      if (activeEl) clearActiveImmediate(activeEl);
      activeEl = surface;
      activeEl.setAttribute?.('data-dl-affective-active', 'true');
      spring.jump({ mx: px, my: py, glow: 0.12 });
    }
    spring.setTargets({ mx: px, my: py, glow: 1 });
  }

  function onPointerLeave() {
    if (destroyed) return;
    if (activeEl) {
      spring.setTargets({ glow: 0 });
    }
  }

  const listenerOpts = options.signal ? { passive: true, signal: options.signal } : { passive: true };
  rootEl.addEventListener('pointermove', onPointerMove, listenerOpts);
  rootEl.addEventListener('pointerleave', onPointerLeave, listenerOpts);
  rootEl.addEventListener('pointercancel', onPointerLeave, listenerOpts);

  function destroy() {
    destroyed = true;
    spring.destroy();
    clearActiveImmediate(activeEl);
    activeEl = null;
    if (!options.signal && typeof rootEl.removeEventListener === 'function') {
      rootEl.removeEventListener('pointermove', onPointerMove);
      rootEl.removeEventListener('pointerleave', onPointerLeave);
      rootEl.removeEventListener('pointercancel', onPointerLeave);
    }
  }

  return {
    destroy,
    isRunning: () => spring.isRunning(),
    getActiveElement: () => activeEl,
  };
}

export function triggerSpringReveal(el, options = {}) {
  if (!el) return { destroy() {}, isRunning: () => false };
  const motion = resolveMotionEnv(options);
  const fromY = Number.isFinite(options.fromY) ? Number(options.fromY) : 10;
  const fromScale = Number.isFinite(options.fromScale) ? Number(options.fromScale) : 0.992;

  if (motion.isReducedMotion() || !motion.raf) {
    safeRemoveClass(el, 'dl-spring-revealing');
    safeRemoveStyleVar(el, '--dl-reveal-y');
    safeRemoveStyleVar(el, '--dl-reveal-s');
    safeRemoveStyleVar(el, '--dl-reveal-o');
    return { destroy() {}, isRunning: () => false };
  }

  safeAddClass(el, 'dl-spring-revealing');
  const spring = createSpringGroup(
    { y: fromY, s: fromScale, o: 0 },
    { ...SPRING_PRESETS.drawer, ...(options.spring || {}) },
    options,
  );
  safeSetStyleVar(el, '--dl-reveal-y', `${fromY}px`);
  safeSetStyleVar(el, '--dl-reveal-s', String(fromScale));
  safeSetStyleVar(el, '--dl-reveal-o', '0');

  spring.subscribe((vals, settled) => {
    if (settled) {
      safeRemoveClass(el, 'dl-spring-revealing');
      safeRemoveStyleVar(el, '--dl-reveal-y');
      safeRemoveStyleVar(el, '--dl-reveal-s');
      safeRemoveStyleVar(el, '--dl-reveal-o');
      return;
    }
    safeSetStyleVar(el, '--dl-reveal-y', `${vals.y.toFixed(2)}px`);
    safeSetStyleVar(el, '--dl-reveal-s', vals.s.toFixed(4));
    safeSetStyleVar(el, '--dl-reveal-o', Math.max(0, Math.min(1, vals.o)).toFixed(3));
  });

  spring.setTargets({ y: 0, s: 1, o: 1 });
  return {
    destroy() {
      spring.destroy();
      safeRemoveClass(el, 'dl-spring-revealing');
      safeRemoveStyleVar(el, '--dl-reveal-y');
      safeRemoveStyleVar(el, '--dl-reveal-s');
      safeRemoveStyleVar(el, '--dl-reveal-o');
    },
    isRunning: () => spring.isRunning(),
  };
}

export function createKineticPulseController(options = {}) {
  const motion = resolveMotionEnv(options);
  const onFrame = typeof options.onFrame === 'function' ? options.onFrame : () => {};
  let rafId = 0;
  let startMs = 0;
  let durationMs = 1350;
  let packetCount = 2;
  let payload = null;
  let active = false;
  let destroyed = false;
  let lastState = Object.freeze({
    active: false,
    progress: 1,
    eased: 1,
    ringScale: 1,
    ringAlpha: 0,
    packets: Object.freeze([]),
    reducedMotion: false,
    payload: null,
  });

  function cancelRaf() {
    if (rafId) {
      motion.caf(rafId);
      rafId = 0;
    }
  }

  function easeOutCubic(t) {
    const u = 1 - Math.max(0, Math.min(1, t));
    return 1 - u * u * u;
  }

  function computeState(progress, isReduced = false) {
    const p = Math.max(0, Math.min(1, progress));
    const eased = easeOutCubic(p);
    const ringScale = 0.85 + eased * 1.35;
    const ringAlpha = p >= 1 ? 0 : Math.pow(1 - p, 1.35);
    const packets = [];
    if (p < 1 && !isReduced) {
      const stagger = 0.24;
      const span = 1 - stagger * Math.max(0, packetCount - 1);
      for (let i = 0; i < packetCount; i++) {
        const local = (p - i * stagger) / Math.max(0.2, span);
        if (local >= 0 && local <= 1) {
          packets.push({
            index: i,
            t: easeOutCubic(local),
            alpha: Math.sin(local * Math.PI),
          });
        }
      }
    }
    return {
      active: p < 1 && !isReduced,
      progress: p,
      eased,
      ringScale,
      ringAlpha,
      packets,
      reducedMotion: isReduced,
      payload,
    };
  }

  function stepFrame(ts) {
    rafId = 0;
    if (destroyed || !active) return;
    const nowMs = Number.isFinite(ts) ? ts : motion.now();
    const elapsed = Math.max(0, nowMs - startMs);
    const progress = durationMs > 0 ? Math.min(1, elapsed / durationMs) : 1;
    lastState = computeState(progress, false);
    if (progress >= 1) {
      active = false;
      onFrame(lastState);
      return;
    }
    onFrame(lastState);
    if (!destroyed && active && motion.raf) {
      rafId = motion.raf(stepFrame);
    }
  }

  function trigger(nextPayload = null, opts = {}) {
    if (destroyed) return lastState;
    cancelRaf();
    payload = nextPayload;
    durationMs = Math.max(120, Number(opts.durationMs ?? options.durationMs ?? 1350));
    packetCount = Math.max(1, Math.min(4, Number(opts.packetCount ?? options.packetCount ?? 2)));

    if (motion.isReducedMotion() || !motion.raf) {
      active = false;
      lastState = computeState(1, true);
      onFrame(lastState);
      return lastState;
    }

    active = true;
    startMs = motion.now();
    lastState = computeState(0, false);
    onFrame(lastState);
    rafId = motion.raf(stepFrame);
    return lastState;
  }

  function stop() {
    cancelRaf();
    const wasActive = active;
    active = false;
    lastState = computeState(1, false);
    if (wasActive && !destroyed) {
      onFrame(lastState);
    }
  }

  function destroy() {
    destroyed = true;
    cancelRaf();
    active = false;
  }

  return {
    trigger,
    stop,
    destroy,
    isRunning: () => rafId !== 0,
    getState: () => lastState,
  };
}

export function tokenizeCopySnippet(text, kind = 'command') {
  const raw = String(text ?? '');
  if (!raw) return [];

  if (kind === 'sha') {
    const colonIdx = raw.indexOf(':');
    if (colonIdx > 0 && colonIdx <= 12) {
      const prefix = raw.slice(0, colonIdx + 1);
      const rest = raw.slice(colonIdx + 1);
      return [
        { type: 'prefix', text: prefix },
        { type: 'sha-head', text: rest.slice(0, 8) },
        ...(rest.length > 8 ? [{ type: 'sha-tail', text: rest.slice(8) }] : []),
      ];
    }
    return [
      { type: 'sha-head', text: raw.slice(0, 8) },
      ...(raw.length > 8 ? [{ type: 'sha-tail', text: raw.slice(8) }] : []),
    ];
  }

  if (kind === 'path') {
    const parts = raw.split('/');
    const tokens = [];
    for (let i = 0; i < parts.length; i++) {
      const seg = parts[i];
      if (seg) {
        tokens.push({ type: i === parts.length - 1 ? 'leaf' : 'dir', text: seg });
      }
      if (i < parts.length - 1) {
        tokens.push({ type: 'sep', text: '/' });
      }
    }
    return tokens;
  }

  if (kind === 'receipt') {
    const m = /^([a-z0-9_-]+:(?:v\d+:)?|rcpt_|sha256:)(.+)$/i.exec(raw);
    if (m) {
      return [
        { type: 'prefix', text: m[1] },
        { type: 'value', text: m[2] },
      ];
    }
    return [{ type: 'value', text: raw }];
  }

  if (kind !== 'command') {
    return [{ type: 'text', text: raw }];
  }

  const tokens = [];
  const pattern = /("[^"]*"|'[^']*'|&&|\|\||[|;]|\s+|[^\s|;&"']+)/g;
  let match;
  let wordIndex = 0;
  while ((match = pattern.exec(raw)) !== null) {
    const tok = match[0];
    if (/^\s+$/.test(tok)) {
      tokens.push({ type: 'ws', text: tok });
      continue;
    }
    if (tok === '&&' || tok === '||' || tok === '|' || tok === ';') {
      tokens.push({ type: 'op', text: tok });
      wordIndex = 0;
      continue;
    }
    if ((tok.startsWith('"') && tok.endsWith('"')) || (tok.startsWith("'") && tok.endsWith("'"))) {
      tokens.push({ type: 'string', text: tok });
      wordIndex += 1;
      continue;
    }
    if (tok.startsWith('-')) {
      tokens.push({ type: 'flag', text: tok });
      wordIndex += 1;
      continue;
    }
    if (wordIndex === 0) {
      tokens.push({ type: 'cmd', text: tok });
    } else if (wordIndex === 1 && !tok.includes('/') && !tok.includes('.')) {
      tokens.push({ type: 'subcmd', text: tok });
    } else {
      tokens.push({ type: 'arg', text: tok });
    }
    wordIndex += 1;
  }
  return tokens;
}

export function copyTextWithFallback(text, env = {}) {
  const payload = String(text ?? '');
  const nav = env.navigator || env.win?.navigator || globalThis.navigator;
  const doc = env.doc || env.document || env.win?.document || globalThis.document;
  const finish = (result) => {
    if (typeof env.onResolved === 'function') {
      try { env.onResolved(result); } catch (_) {}
    }
    return result;
  };
  const tryExecFallback = () => {
    if (doc && typeof doc.createElement === 'function' && typeof doc.execCommand === 'function') {
      let ta = null;
      try {
        ta = doc.createElement('textarea');
        ta.value = payload;
        ta.setAttribute?.('readonly', '');
        ta.setAttribute?.('aria-hidden', 'true');
        ta.className = 'dl-copy-fallback-ta';
        const parent = doc.body || doc.documentElement;
        if (parent && typeof parent.appendChild === 'function') {
          parent.appendChild(ta);
          if (typeof ta.focus === 'function') ta.focus({ preventScroll: true });
          if (typeof ta.select === 'function') ta.select();
          if (typeof ta.setSelectionRange === 'function') ta.setSelectionRange(0, payload.length);
          const copied = Boolean(doc.execCommand('copy'));
          return { ok: copied, method: copied ? 'execCommand' : 'unavailable' };
        }
      } catch (_) {
      } finally {
        try {
          if (ta && ta.parentNode && typeof ta.parentNode.removeChild === 'function') {
            ta.parentNode.removeChild(ta);
          } else if (ta && typeof ta.remove === 'function') {
            ta.remove();
          }
        } catch (_) {}
      }
    }
    return { ok: false, method: 'unavailable' };
  };

  if (nav?.clipboard && typeof nav.clipboard.writeText === 'function') {
    try {
      const pending = nav.clipboard.writeText(payload);
      if (pending && typeof pending.then === 'function') {
        return pending.then(
          () => finish({ ok: true, method: 'clipboard' }),
          () => finish(tryExecFallback()),
        );
      }
      return Promise.resolve(finish({ ok: true, method: 'clipboard' }));
    } catch (_) {}
  }

  return Promise.resolve(finish(tryExecFallback()));
}

function buildCopySvgIcon(doc, iconKind) {
  const SVG_NS = ['http:', '', 'www.w3.org', '2000', 'svg'].join('/');
  if (!doc || typeof doc.createElementNS !== 'function') {
    const fallback = doc.createElement('span');
    fallback.className = iconKind === 'check' ? 'dl-copybar-icon dl-copybar-icon-check' : 'dl-copybar-icon dl-copybar-icon-copy';
    fallback.setAttribute('aria-hidden', 'true');
    return fallback;
  }
  const svg = doc.createElementNS(SVG_NS, 'svg');
  svg.setAttribute('viewBox', '0 0 16 16');
  svg.setAttribute('width', '14');
  svg.setAttribute('height', '14');
  svg.setAttribute('fill', 'none');
  svg.setAttribute('aria-hidden', 'true');
  svg.setAttribute('class', iconKind === 'check' ? 'dl-copybar-icon dl-copybar-icon-check' : 'dl-copybar-icon dl-copybar-icon-copy');

  if (iconKind === 'check') {
    const path = doc.createElementNS(SVG_NS, 'path');
    path.setAttribute('d', 'M3.2 8.4L6.4 11.6L12.8 4.8');
    path.setAttribute('stroke', 'currentColor');
    path.setAttribute('stroke-width', '1.8');
    path.setAttribute('stroke-linecap', 'round');
    path.setAttribute('stroke-linejoin', 'round');
    svg.appendChild(path);
    return svg;
  }

  const rect = doc.createElementNS(SVG_NS, 'rect');
  rect.setAttribute('x', '5.25');
  rect.setAttribute('y', '5.25');
  rect.setAttribute('width', '8');
  rect.setAttribute('height', '8.5');
  rect.setAttribute('rx', '1.75');
  rect.setAttribute('stroke', 'currentColor');
  rect.setAttribute('stroke-width', '1.35');
  svg.appendChild(rect);

  const back = doc.createElementNS(SVG_NS, 'path');
  back.setAttribute('d', 'M3.25 10.5H2.9C2.26 10.5 1.75 9.99 1.75 9.35V2.9C1.75 2.26 2.26 1.75 2.9 1.75H9.1C9.74 1.75 10.25 2.26 10.25 2.9V3.25');
  back.setAttribute('stroke', 'currentColor');
  back.setAttribute('stroke-width', '1.35');
  back.setAttribute('stroke-linecap', 'round');
  svg.appendChild(back);
  return svg;
}

export function createMachinedCopyBar(options = {}) {
  const doc = options.doc || options.win?.document || globalThis.document;
  const win = options.win || globalThis.window || globalThis;
  const kind = String(options.kind || 'command');
  const compact = Boolean(options.compact);
  const multiline = Boolean(options.multiline);
  const buttonLabel = String(options.buttonLabel || 'Copy');
  const copiedLabel = String(options.copiedLabel || 'Copied');
  const resetMs = Math.max(200, Number(options.resetMs ?? 1800));
  const setTimer = typeof options.setTimeout === 'function' ? options.setTimeout : setTimeout;
  const clearTimer = typeof options.clearTimeout === 'function' ? options.clearTimeout : clearTimeout;

  let currentText = String(options.text ?? '');
  let currentDisplay = options.displayText !== undefined && options.displayText !== null
    ? String(options.displayText)
    : currentText;
  let resetTimerId = 0;
  let copiedState = false;

  const root = doc.createElement('div');
  const clsParts = [
    'dl-copybar',
    'dl-affective',
    `dl-copybar--${kind}`,
    compact ? 'dl-copybar--compact' : '',
    multiline ? 'dl-copybar--multiline' : '',
    options.extraClass || '',
  ].filter(Boolean);
  root.className = clsParts.join(' ');
  root.setAttribute('data-dl-copybar', kind);

  const sigilMap = {
    command: '$',
    sha: '#',
    path: '/',
    receipt: '\u25c8',
    prompt: '\u203a',
  };
  const showSigil = options.showSigil !== undefined ? Boolean(options.showSigil) : true;
  if (showSigil && sigilMap[kind]) {
    const sigil = doc.createElement('span');
    sigil.className = `dl-copybar-sigil dl-copybar-sigil--${kind}`;
    sigil.setAttribute('aria-hidden', 'true');
    sigil.textContent = sigilMap[kind];
    root.appendChild(sigil);
  }

  if (options.label) {
    const lbl = doc.createElement('span');
    lbl.className = 'dl-copybar-tag mono';
    lbl.textContent = String(options.label);
    root.appendChild(lbl);
  }

  const track = doc.createElement('div');
  track.className = 'dl-copybar-track';
  const codeEl = doc.createElement('code');
  codeEl.className = ['dl-copybar-code', 'mono', options.codeClass || ''].filter(Boolean).join(' ');
  codeEl.setAttribute('data-dl-copybar-value', 'true');
  track.appendChild(codeEl);
  root.appendChild(track);

  function renderTokens(value) {
    if (typeof codeEl.replaceChildren === 'function') {
      codeEl.replaceChildren();
    } else {
      codeEl.textContent = '';
    }
    const tokens = tokenizeCopySnippet(value, kind);
    if (tokens.length <= 1) {
      codeEl.textContent = String(value ?? '');
      return;
    }
    for (const tok of tokens) {
      const span = doc.createElement('span');
      span.className = `dl-tok dl-tok--${tok.type}`;
      span.textContent = tok.text;
      codeEl.appendChild(span);
    }
  }
  renderTokens(currentDisplay);

  const btn = doc.createElement('button');
  btn.type = 'button';
  btn.className = ['dl-copybar-btn', options.buttonClass || ''].filter(Boolean).join(' ');
  btn.setAttribute('data-dl-copybar-btn', 'true');
  btn.setAttribute('aria-label', options.ariaLabel || `${buttonLabel}: ${currentDisplay.slice(0, 72)}`);
  if (options.buttonId) btn.id = String(options.buttonId);
  if (options.buttonAttrs && typeof options.buttonAttrs === 'object') {
    for (const [k, v] of Object.entries(options.buttonAttrs)) {
      if (v !== undefined && v !== null) btn.setAttribute(k, String(v));
    }
  }
  if (options.buttonDataset && typeof options.buttonDataset === 'object') {
    for (const [k, v] of Object.entries(options.buttonDataset)) {
      if (v !== undefined && v !== null) {
        if (btn.dataset) btn.dataset[k] = String(v);
        const attrName = 'data-' + k.replace(/[A-Z]/g, (m) => `-${m.toLowerCase()}`);
        btn.setAttribute(attrName, String(v));
      }
    }
  }

  const iconStack = doc.createElement('span');
  iconStack.className = 'dl-copybar-icon-stack';
  iconStack.setAttribute('aria-hidden', 'true');
  iconStack.appendChild(buildCopySvgIcon(doc, 'copy'));
  iconStack.appendChild(buildCopySvgIcon(doc, 'check'));
  btn.appendChild(iconStack);

  const labelEl = doc.createElement('span');
  labelEl.className = 'dl-copybar-btn-label';
  labelEl.textContent = buttonLabel;
  btn.appendChild(labelEl);

  const liveEl = doc.createElement('span');
  liveEl.className = 'dl-sr-only';
  liveEl.setAttribute('role', 'status');
  liveEl.setAttribute('aria-live', 'polite');

  root.appendChild(btn);
  root.appendChild(liveEl);

  const checkSpring = createSpringValue(0, SPRING_PRESETS.snappy, {
    win,
    requestAnimationFrame: options.requestAnimationFrame,
    cancelAnimationFrame: options.cancelAnimationFrame,
    now: options.now,
    reducedMotion: options.reducedMotion,
  });
  checkSpring.subscribe((val) => {
    safeSetStyleVar(btn, '--dl-check-p', Math.max(0, Math.min(1, val)).toFixed(3));
  });

  function reset() {
    if (resetTimerId) {
      clearTimer(resetTimerId);
      resetTimerId = 0;
    }
    copiedState = false;
    safeRemoveClass(root, 'is-copied');
    safeRemoveClass(btn, 'is-copied');
    btn.setAttribute('data-copied', 'false');
    labelEl.textContent = buttonLabel;
    liveEl.textContent = '';
    checkSpring.setTarget(0);
  }

  function copy() {
    if (typeof options.canCopy === 'function' && !options.canCopy()) {
      return Promise.resolve({ ok: false, method: 'blocked' });
    }
    const payload = typeof options.getText === 'function' ? String(options.getText() ?? '') : currentText;
    return copyTextWithFallback(payload, {
      doc,
      win,
      navigator: options.navigator,
      onResolved: (result) => {
        if (result.ok || options.showCopiedOnFallback !== false) {
          if (typeof btn.getBoundingClientRect === 'function') {
            try {
              const curW = btn.getBoundingClientRect().width;
              if (curW > 0 && btn.style) {
                btn.style.minWidth = `${Math.ceil(curW)}px`;
              }
            } catch (_) {}
          }
          copiedState = true;
          safeAddClass(root, 'is-copied');
          safeAddClass(btn, 'is-copied');
          btn.setAttribute('data-copied', 'true');
          labelEl.textContent = copiedLabel;
          liveEl.textContent = `${copiedLabel} to clipboard`;
          checkSpring.setTarget(1);
          if (resetTimerId) clearTimer(resetTimerId);
          resetTimerId = setTimer(() => {
            resetTimerId = 0;
            reset();
          }, resetMs);
        }
        if (typeof options.onCopy === 'function') {
          try {
            options.onCopy(result, payload);
          } catch (_) {}
        }
      },
    });
  }

  btn.addEventListener('click', (ev) => {
    if (typeof ev?.stopPropagation === 'function') ev.stopPropagation();
    copy();
  });

  function setText(nextText, nextDisplay = null) {
    currentText = String(nextText ?? '');
    currentDisplay = nextDisplay !== null && nextDisplay !== undefined ? String(nextDisplay) : currentText;
    renderTokens(currentDisplay);
    btn.setAttribute('aria-label', options.ariaLabel || `${buttonLabel}: ${currentDisplay.slice(0, 72)}`);
  }

  function destroy() {
    if (resetTimerId) {
      clearTimer(resetTimerId);
      resetTimerId = 0;
    }
    checkSpring.destroy();
  }

  const controller = {
    element: root,
    button: btn,
    codeEl,
    copy,
    reset,
    setText,
    destroy,
    isCopied: () => copiedState,
    isRunning: () => checkSpring.isRunning(),
  };
  root.dlCopyBar = controller;
  return root;
}
