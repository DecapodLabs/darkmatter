import {
  EXPERIENTIAL_MOTION_SCHEMA,
  SPRING_PRESETS,
  prefersReducedMotion,
  stepSpring,
  createSpringValue,
  createSpringGroup,
  createGlidingPillController,
  installAffectiveSurfaceDelegation,
  triggerSpringReveal,
  createKineticPulseController,
  tokenizeCopySnippet,
  copyTextWithFallback,
  createMachinedCopyBar,
  SOURCE_READ_CLASSIFICATIONS,
  classifySourceReadError,
  executeBoundedSourceRead,
  WorkspaceStore,
} from './morphogenesis/workspace_substrate.js';

export {
  EXPERIENTIAL_MOTION_SCHEMA,
  SPRING_PRESETS,
  prefersReducedMotion,
  stepSpring,
  createSpringValue,
  createSpringGroup,
  createGlidingPillController,
  installAffectiveSurfaceDelegation,
  triggerSpringReveal,
  createKineticPulseController,
  tokenizeCopySnippet,
  copyTextWithFallback,
  createMachinedCopyBar,
  SOURCE_READ_CLASSIFICATIONS,
  classifySourceReadError,
  executeBoundedSourceRead,
  WorkspaceStore,
};

export const VERSION = '4.0.0';
export const VIRTUAL_LIST_DEFAULT_WINDOW = 60;
export const VIRTUAL_LIST_MAX_WINDOW = 100;






export function computeVirtualWindow({
  totalCount = 0,
  scrollTop = 0,
  viewportHeight = 600,
  rowHeight = 64,
  overscan = 8,
  maxWindow = VIRTUAL_LIST_DEFAULT_WINDOW,
  offsetIndex = null,
} = {}) {
  const total = Math.max(0, Number.isFinite(totalCount) ? Math.floor(totalCount) : 0);
  const safeRowHeight = Math.max(16, Number.isFinite(rowHeight) ? Math.floor(rowHeight) : 64);
  const safeViewport = Math.max(safeRowHeight, Number.isFinite(viewportHeight) ? Math.floor(viewportHeight) : 600);
  const safeOverscan = Math.max(0, Math.min(24, Number.isFinite(overscan) ? Math.floor(overscan) : 8));
  const effectiveMax = Math.max(1, Math.min(VIRTUAL_LIST_MAX_WINDOW, Number.isFinite(maxWindow) ? Math.floor(maxWindow) : VIRTUAL_LIST_DEFAULT_WINDOW));

  if (total === 0) {
    return {
      totalCount: 0,
      start: 0,
      end: 0,
      visibleCount: 0,
      topSpacerPx: 0,
      bottomSpacerPx: 0,
      virtualized: false,
      rowHeight: safeRowHeight,
      maxWindow: effectiveMax,
    };
  }
  if (total <= effectiveMax) {
    return {
      totalCount: total,
      start: 0,
      end: total,
      visibleCount: total,
      topSpacerPx: 0,
      bottomSpacerPx: 0,
      virtualized: false,
      rowHeight: safeRowHeight,
      maxWindow: effectiveMax,
    };
  }

  let start;
  if (typeof offsetIndex === 'number' && Number.isFinite(offsetIndex)) {
    start = Math.max(0, Math.floor(offsetIndex));
  } else {
    const safeScroll = Math.max(0, Number.isFinite(scrollTop) ? scrollTop : 0);
    const firstVisible = Math.floor(safeScroll / safeRowHeight);
    start = Math.max(0, firstVisible - safeOverscan);
  }
  const desiredCount = Math.min(
    effectiveMax,
    Math.max(1, Math.ceil(safeViewport / safeRowHeight) + safeOverscan * 2),
  );
  const windowSize = typeof offsetIndex === 'number' && Number.isFinite(offsetIndex) ? effectiveMax : desiredCount;
  const maxStart = Math.max(0, total - windowSize);
  if (start > maxStart) start = maxStart;
  const end = Math.min(total, start + windowSize);

  return {
    totalCount: total,
    start,
    end,
    visibleCount: end - start,
    topSpacerPx: start * safeRowHeight,
    bottomSpacerPx: Math.max(0, total - end) * safeRowHeight,
    virtualized: true,
    rowHeight: safeRowHeight,
    maxWindow: effectiveMax,
  };
}

function renderVirtualWindowBar(doc, kindId, kindLabel, win, onStep) {
  const bar = createEl(doc, 'div', 'dm-subbar dm-virtual-window-bar');
  bar.setAttribute('data-virtual-window', kindId);
  bar.setAttribute('role', 'status');

  const summary = createEl(
    doc,
    'span',
    'dm-mono-id',
    `Showing ${win.start + 1}-${win.end} of ${win.totalCount} ${kindLabel} (bounded window)`,
  );
  bar.appendChild(summary);

  const nav = createEl(doc, 'div', 'dm-subbar-group');
  const pageSize = win.maxWindow;
  const maxStart = Math.max(0, win.totalCount - pageSize);
  const controls = [
    { id: 'first', label: 'First', target: 0, disabled: win.start <= 0 },
    { id: 'prev', label: 'Prev', target: Math.max(0, win.start - pageSize), disabled: win.start <= 0 },
    { id: 'next', label: 'Next', target: Math.min(maxStart, win.start + pageSize), disabled: win.end >= win.totalCount },
    { id: 'last', label: 'Last', target: maxStart, disabled: win.end >= win.totalCount },
  ];
  for (const ctrl of controls) {
    const btn = createEl(doc, 'button', 'dm-pill-btn', ctrl.label);
    btn.type = 'button';
    btn.disabled = ctrl.disabled;
    btn.setAttribute('data-virtual-nav', ctrl.id);
    btn.setAttribute('aria-label', `${ctrl.label} ${kindLabel} window`);
    btn.addEventListener('click', () => {
      if (!ctrl.disabled) onStep(ctrl.target);
    });
    nav.appendChild(btn);
  }
  bar.appendChild(nav);
  return bar;
}

export const SEMANTIC_STATUS_TOKENS = Object.freeze({
  proven: Object.freeze({
    id: 'proven',
    label: 'Proven',
    glyph: '✓',
    shape: 'circle_check',
    tone: 'emerald',
    cssPrefix: '--dm-status-proven',
  }),
  failed: Object.freeze({
    id: 'failed',
    label: 'Failed',
    glyph: '✕',
    shape: 'diamond_cross',
    tone: 'rose',
    cssPrefix: '--dm-status-failed',
  }),
  not_proven: Object.freeze({
    id: 'not_proven',
    label: 'Not Proven',
    glyph: '○',
    shape: 'hollow_circle',
    tone: 'sky',
    cssPrefix: '--dm-status-not-proven',
  }),
  stale: Object.freeze({
    id: 'stale',
    label: 'Stale',
    glyph: '◌',
    shape: 'dashed_ring',
    tone: 'amber',
    cssPrefix: '--dm-status-stale',
  }),
  unknown: Object.freeze({
    id: 'unknown',
    label: 'Unknown',
    glyph: '?',
    shape: 'question_square',
    tone: 'neutral',
    cssPrefix: '--dm-status-unknown',
  }),
});

export const ICON_GLYPH_LANGUAGE = Object.freeze({
  proven: '✓',
  failed: '✕',
  not_proven: '○',
  stale: '◌',
  unknown: '?',
  loading: '⋯',
  empty: '∅',
  search: '/',
  theme_dark: '☾',
  theme_light: '☀',
  density_comfortable: '☰',
  density_compact: '≡',
});

export const NAVIGATION_ONLY_PALETTE_CONTRACT = Object.freeze({
  navigation_only: true,
  allows_mutations: false,
  shortcuts: Object.freeze(['Cmd+K', 'Ctrl+K', '/']),
  allowed_kinds: Object.freeze([
    'zoom',
    'repo',
    'lens',
    'component',
    'well',
    'task',
    'agent',
    'obligation',
    'evolution_capsule',
    'proof',
    'filter',
    'decision',
    'commitment',
    'observation',
    'risk_zone',
    'knowledge',
  ]),
});

export const DESIGN_SYSTEM_CONTRACT = Object.freeze({
  version: VERSION,
  themes: Object.freeze(['dark', 'light']),
  densities: Object.freeze(['comfortable', 'compact']),
  semanticStatuses: SEMANTIC_STATUS_TOKENS,
  typographyScale: Object.freeze({ xs: 12, sm: 13, md: 14, lg: 16, xl: 20, minLegiblePx: 12 }),
  spacingScale: Object.freeze([4, 8, 12, 16, 20, 24]),
  iconGlyphs: ICON_GLYPH_LANGUAGE,
  commandPalette: NAVIGATION_ONLY_PALETTE_CONTRACT,
});

const ALLOWED_PALETTE_KINDS = new Set(NAVIGATION_ONLY_PALETTE_CONTRACT.allowed_kinds);
const FORBIDDEN_PALETTE_MUTATION_RE = /\b(approve|reject|delete|remove|mutate|exec|execute|run_agent|run-agent|merge|deploy|write|grant|revoke|terminate|kill)\b/i;
const THEME_STORAGE_KEY = 'darkmatter.ui.theme.v1';
const DENSITY_STORAGE_KEY = 'darkmatter.ui.density.v1';

export function classifySemanticStatus(rawStatus, options = {}) {
  const current = options.current !== false;
  const historical = options.historical === true;
  if (String(options.applicability || '').toLowerCase() === 'unknown') {
    return 'unknown';
  }
  const normalized = String(rawStatus || '').trim().toLowerCase();
  if (!normalized || normalized === 'unknown' || normalized === 'unavailable' || normalized === 'unconfirmed') {
    return 'unknown';
  }
  switch (normalized) {
    case 'failed':
    case 'fail':
    case 'blocked':
    case 'error':
    case 'denied':
    case 'rejected':
    case 'disconnected':
    case 'attention_required':
      return 'failed';
    case 'stale':
    case 'stale_proof':
    case 'stale_lease':
    case 'proven_stale':
    case 'degraded':
    case 'historical':
    case 'frozen':
    case 'replayed':
    case 'expired':
    case 'superseded':
      return 'stale';
    case 'proven':
    case 'verified':
    case 'verified_current':
    case 'met':
    case 'quiet_verified':
    case 'active_verified':
      return (historical || !current) ? 'stale' : 'proven';
    case 'not_proven':
    case 'unverified':
    case 'claimed_unverified':
    case 'busy_unproven':
    case 'observed_unproven':
    case 'pending':
    case 'open':
    case 'in_progress':
    case 'idle':
    case 'idle_unproven':
    case 'partial':
    case 'risk_zone':
    case 'active':
    case 'active_lease':
    case 'accepted':
    case 'enforced':
    case 'live':
      return 'not_proven';
    default:
      return 'unknown';
  }
}

export function createSemanticBadge(doc, rawStatus, options = {}) {
  const statusId = classifySemanticStatus(rawStatus, options);
  const token = SEMANTIC_STATUS_TOKENS[statusId] || SEMANTIC_STATUS_TOKENS.unknown;
  const badge = createEl(doc, 'span', 'dm-badge dm-status-badge dm-status-badge--' + statusId);
  badge.setAttribute('data-semantic-status', statusId);
  badge.setAttribute('data-status-shape', token.shape);
  if (options.role) badge.setAttribute('role', String(options.role));
  const glyph = createEl(doc, 'span', 'dm-status-glyph', token.glyph);
  glyph.setAttribute('aria-hidden', 'true');
  badge.appendChild(glyph);
  badge.appendChild(createEl(doc, 'span', 'dm-status-label', options.label || token.label));
  return badge;
}

export function isNavigationOnlyPaletteEntry(entry) {
  if (!entry || typeof entry !== 'object') return false;
  if (entry.navigation_only !== true || entry.mutating === true) return false;
  if (!ALLOWED_PALETTE_KINDS.has(entry.kind)) return false;
  if (FORBIDDEN_PALETTE_MUTATION_RE.test(String(entry.key || ''))) return false;
  if (FORBIDDEN_PALETTE_MUTATION_RE.test(String(entry.actionKind || ''))) return false;
  return true;
}

export function filterNavigationPaletteEntries(entries, query = '') {
  const q = String(query || '').trim().toLowerCase();
  const safe = Array.isArray(entries) ? entries.filter(isNavigationOnlyPaletteEntry) : [];
  return safe.filter(({ label, kind, badge, fields = [] }) =>
    !q || [label, kind, badge, ...fields].some((value) => String(value || '').toLowerCase().includes(q)),
  ).slice(0, 24);
}

export function renderStatePanel(doc, options = {}) {
  const kind = ['error', 'empty', 'stale', 'loading'].includes(options.kind) ? options.kind : 'empty';
  const defaultStatus = kind === 'error' ? 'failed' : (kind === 'stale' ? 'stale' : (kind === 'loading' ? 'unknown' : 'not_proven'));
  const defaultBadge = kind === 'error' ? 'Error' : (kind === 'stale' ? 'Stale' : (kind === 'loading' ? 'Loading' : 'Empty'));
  const statusId = classifySemanticStatus(options.status || defaultStatus, { current: false });
  const panel = createEl(doc, 'div', 'dm-empty dm-state-panel dm-state-panel--' + kind);
  panel.setAttribute('data-ui-state', kind);
  panel.setAttribute('data-semantic-status', statusId);
  panel.setAttribute('role', kind === 'error' ? 'alert' : 'status');
  if (kind === 'loading') {
    panel.setAttribute('aria-live', 'polite');
    panel.setAttribute('aria-busy', 'true');
  }
  panel.appendChild(createSemanticBadge(doc, statusId, {
    current: false,
    label: options.badgeLabel || defaultBadge,
  }));
  if (options.title) {
    panel.appendChild(createEl(doc, 'div', 'dm-empty-title', options.title));
  }
  if (options.detail) {
    panel.appendChild(createEl(doc, 'div', 'dm-state-detail', options.detail));
  }
  if (kind === 'loading') {
    const progress = createEl(doc, 'div', 'dm-state-progress');
    progress.setAttribute('aria-hidden', 'true');
    progress.appendChild(createEl(doc, 'div', 'dm-state-progress-bar'));
    panel.appendChild(progress);
  }
  if (options.actionLabel && typeof options.onAction === 'function') {
    const actions = createEl(doc, 'div', 'dm-state-actions');
    const btn = createEl(doc, 'button', 'dm-btn', options.actionLabel);
    btn.type = 'button';
    btn.setAttribute('data-state-action', kind);
    btn.addEventListener('click', options.onAction);
    actions.appendChild(btn);
    panel.appendChild(actions);
  }
  return panel;
}

const SVG_NS = 'http://www.w3.org/2000/svg';
const HORIZON_OPTION_VALUE = '__horizon__';
const HORIZON_ASSEMBLY_REPO_LIMIT = 16;
const FULL_GIT_OBJECT_ID = /^(?:[0-9a-f]{40}|[0-9a-f]{64})$/i;
const PROOF_SCOPE_LABELS = {
  all: 'All records',
  different: 'Different candidate',
  matched: 'Matching SHA',
  unknown: 'Candidate applicability unknown',
  historical: 'Historical observation',
};
const PROOF_RECORD_LABELS = new Map([
  ['approval', 'Action approval'],
  ['proof_event', 'Check execution'],
  ['task_verification', 'Task verification record'],
  ['claim', 'Recorded claim'],
]);
const DISCOVERY_STATUS_META = new Map([
  ['empty', { kind: 'empty', badge: 'Empty folder' }],
  ['missing_root', { kind: 'error', badge: 'Directory missing' }],
  ['unreadable_root', { kind: 'error', badge: 'Unreadable directory' }],
  ['partial_error', { kind: 'warning', badge: 'Partial discovery' }],
]);

function normalizeDiscoveryReport(raw) {
  if (!raw || typeof raw !== 'object') return null;
  const status = typeof raw.status === 'string' ? raw.status.trim() : '';
  if (!['ready', 'empty', 'missing_root', 'unreadable_root', 'partial_error'].includes(status)) return null;
  const scannedPaths = Array.isArray(raw.scanned_paths)
    ? raw.scanned_paths.filter((p) => typeof p === 'string' && p.trim()).map((p) => p.trim()).slice(0, 16)
    : [];
  const issues = Array.isArray(raw.issues)
    ? raw.issues.filter((it) => it && typeof it === 'object').slice(0, 16).map((it) => ({
      scope: typeof it.scope === 'string' ? it.scope : 'entry',
      code: typeof it.code === 'string' ? it.code : 'unreadable_entry',
      path: typeof it.path === 'string' ? it.path : '',
      entry: typeof it.entry === 'string' ? it.entry : '',
      message: typeof it.message === 'string' ? it.message : '',
    }))
    : [];
  const rec = raw.recovery && typeof raw.recovery === 'object' ? raw.recovery : {};
  return {
    status,
    scanned_paths: scannedPaths,
    discovered_count: Number.isSafeInteger(raw.discovered_count) && raw.discovered_count >= 0 ? raw.discovered_count : 0,
    issue_count: Number.isSafeInteger(raw.issue_count) && raw.issue_count >= 0 ? raw.issue_count : issues.length,
    issues,
    summary: typeof raw.summary === 'string' ? raw.summary : '',
    read_only: raw.read_only !== false,
    recovery: {
      read_only: rec.read_only !== false,
      auto_initialize: false,
      auto_upload: false,
      choose_folder_hint: typeof rec.choose_folder_hint === 'string' ? rec.choose_folder_hint : '',
      explicit_repo_hint: typeof rec.explicit_repo_hint === 'string' ? rec.explicit_repo_hint : '',
      explicit_repo_cmd: typeof rec.explicit_repo_cmd === 'string' && rec.explicit_repo_cmd.trim()
        ? rec.explicit_repo_cmd.trim()
        : 'darkmatter --repo "/path/to/project"',
    },
  };
}

const LOCAL_SETUP_TITLES = new Map([
  ['no_repositories', 'Open a local repository'],
  ['directory_missing', 'Repository directory is missing'],
  ['directory_required', 'Select a repository directory'],
  ['directory_unavailable', 'Repository directory is inaccessible'],
  ['no_git_checkout', 'Select a Git checkout'],
  ['no_local_store', 'This checkout needs Decapod setup'],
  ['configured_source_unavailable', 'Local observations are unavailable'],
  ['local_store_unavailable', 'The local store could not be read'],
  ['local_store_schema_unsupported', 'The local store schema is unsupported'],
]);
const SNAPSHOT_SCHEMA_VERSION = 'darkmatter.snapshot.v1';
const CONSTELLATION_SCHEMA_VERSION = 'darkmatter.validation_constellation.v1';
const CONSTELLATION_APPLICABILITY_LABELS = {
  all: 'All bindings',
  applicable: 'Applicable',
  wrong_candidate: 'Wrong candidate',
  stale: 'Stale',
  missing_binding: 'Missing binding',
  contradicted: 'Contradicted',
  pending: 'Pending',
  skipped: 'Skipped',
  unrelated: 'Unrelated',
};
const CONSTELLATION_STAGE_LABELS = {
  required: 'Required',
  planned: 'Planned',
  running: 'Running',
  result: 'Result',
  proof_binding: 'Proof binding',
};
const CONSTELLATION_READINESS_LABELS = {
  verified_current: 'Verified current',
  blocked_contradicted: 'Blocked: contradicted',
  blocked_missing_proof: 'Blocked: missing proof',
  stale_head_drift: 'Stale / HEAD drift',
  pending_checks: 'Pending checks',
  incomplete_observation: 'Incomplete observation',
  no_required_bindings: 'No required bindings',
};

const CAPSULE_CAPTION_SCHEMA = 'darkmatter.capsule_caption.v1';
const DISALLOWED_CONFIDENT_VERB_RE = /\b(fixed|verified|proven|complete|completed)\b/i;
const EPISTEMIC_CAPTION_TIERS = Object.freeze({
  planned: { glyph: '○', label: 'Planned', cls: 'dm-epistemic-tier--planned' },
  claimed: { glyph: '◇', label: 'Claimed (unproven)', cls: 'dm-epistemic-tier--claimed' },
  observed: { glyph: '◎', label: 'Observed', cls: 'dm-epistemic-tier--observed' },
  kernel_proven: { glyph: '✓', label: 'Kernel-proven', cls: 'dm-epistemic-tier--kernel-proven' },
  contradicted: { glyph: '⚡', label: 'Contradicted', cls: 'dm-epistemic-tier--contradicted' },
  unobserved: { glyph: '∅', label: 'Unobserved', cls: 'dm-epistemic-tier--unobserved' },
});

const INTENT_COVERAGE_SCHEMA_VERSION = 'darkmatter.intent_coverage.v1';
const INTENT_COVERAGE_STATE_META = {
  proven: { label: 'Proven', tone: 'emerald', glyph: '✓' },
  claimed_unproven: { label: 'Claimed Unproven', tone: 'amber', glyph: '!' },
  missing_implementation: { label: 'Missing Implementation', tone: 'rose', glyph: '✕' },
  missing_proof: { label: 'Missing Proof', tone: 'amber', glyph: '◌' },
  overlapping: { label: 'Overlapping', tone: 'amber', glyph: '◎' },
  contradicted: { label: 'Contradicted', tone: 'rose', glyph: '⚡' },
  orphaned: { label: 'Orphaned', tone: 'rose', glyph: '⊘' },
  stale: { label: 'Stale', tone: 'amber', glyph: '⏱' },
  unresolved_reference: { label: 'Unresolved Ref', tone: 'rose', glyph: '?' },
};

const EXPLORER_SCHEMA_VERSION = 'darkmatter.workspace_explorer.v1';
const EXPLORER_STATES = [
  { id: 'all', label: 'All live changes' },
  { id: 'staged', label: 'Staged' },
  { id: 'unstaged', label: 'Unstaged' },
  { id: 'untracked', label: 'Untracked' },
  { id: 'both_staged_and_unstaged', label: 'Staged + Unstaged' },
  { id: 'deleted', label: 'Deleted' },
];
const COCKPIT_OVERVIEW_SCHEMA_VERSION = 'darkmatter.cockpit_overview.v1';
const EVOLUTION_MAP_SCHEMA_VERSION = 'darkmatter.evolution_map.v1';
const EVOLUTION_MAP_RELATION_KINDS = ['architecture', 'behavior', 'dependency', 'ownership', 'requirement', 'evidence'];
const EVOLUTION_MAP_PROVENANCE_LABELS = {
  direct_source: 'Direct source',
  recorded_governance: 'Recorded governance',
  observed_receipt: 'Observed receipt',
  unverified_claim: 'Unverified claim (not asserted as fact)',
};

const STRATA_META = [
  { id: 'surface', num: '01', label: 'SURFACE', desc: 'CLI, Web UI, Entrypoints' },
  { id: 'interface', num: '02', label: 'INTERFACE', desc: 'APIs, Contracts, Routing' },
  { id: 'domain', num: '03', label: 'DOMAIN', desc: 'Core Engines & Logic' },
  { id: 'data', num: '04', label: 'DATA', desc: 'Storage, Schemas, Migrations' },
  { id: 'governance', num: '05', label: 'GOVERNANCE', desc: 'Specs, Policies, Proof Rules' },
  { id: 'verification', num: '06', label: 'VERIFICATION', desc: 'Tests, Harnesses, Audits' },
];

const LENSES = [
  { id: 'manifold', label: 'Manifold', subtitle: 'Spatially continuous software architecture, temporal transformation, and 4-layer causal ramifications' },
  { id: 'evolution', label: 'Evolution', subtitle: 'Semantic-zoom Evolution Canvas: gravity wells, custody tethers, proof phases, and causal ribbons' },
  { id: 'cockpit', label: 'Cockpit', subtitle: 'Authoritative 5-panel delivery overview: objectives, active agents, change rollup, validation pipeline, and PR readiness' },
  { id: 'work', label: 'Work', subtitle: '4-column empirical board (Open, Active Lease, Claimed / Blocked, Verified Done) and dense list' },
  { id: 'pulse', label: 'Pulse', subtitle: '3-tier evolution stream, velocity sparkline, and sequence time-travel scrubber' },
  { id: 'topology', label: 'Topology', subtitle: 'Repository base, workspace custody bindings, task DAG, and proof gates' },
  { id: 'proofs', label: 'Proofs', subtitle: 'Verified vs claimed-only validation artifacts and assurance classes' },
  { id: 'context', label: 'Context', subtitle: 'Institutional memory constellation: commitments, decisions, observations, and obligations' },
  { id: 'coverage', label: 'Coverage', subtitle: 'Intent coverage map: directed requirement -> capsule -> artifact -> check/receipt graph and gap matrix' },
  { id: 'explorer', label: 'Explorer', subtitle: 'Read-only workspace explorer: pinned baseline, live changes, source anchors, and evidence' },
];

function createEl(doc, tag, className, text) {
  const node = doc.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined && text !== null) node.textContent = String(text);
  return node;
}

function createSvg(doc, tag, attrs = {}, text) {
  const node = doc.createElementNS(SVG_NS, tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v !== undefined && v !== null) node.setAttribute(k, String(v));
  }
  if (text !== undefined && text !== null) node.textContent = String(text);
  return node;
}

function clearNode(node) {
  while (node.firstChild) {
    node.removeChild(node.firstChild);
  }
}

function initialsOf(name) {
  const clean = String(name || 'DM').replace(/^agent[-_]/i, '').trim();
  const base = clean.includes('/') ? clean.split('/').pop() : clean;
  const parts = base.split(/[-_.\s]+/).filter(Boolean);
  if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase();
  return base.slice(0, 2).toUpperCase() || 'DM';
}

function formatSpan(secs) {
  if (secs < 3600) return Math.floor(secs / 60) + 'm';
  if (secs < 86400) return Math.floor(secs / 3600) + 'h';
  return Math.floor(secs / 86400) + 'd';
}

function formatRelTime(iso) {
  if (!iso) return '-';
  const t = Date.parse(iso);
  if (Number.isNaN(t)) return String(iso);
  const diffSec = Math.round((Date.now() - t) / 1000);
  if (diffSec < 0) return 'in ' + formatSpan(-diffSec);
  if (diffSec < 60) return diffSec + 's ago';
  return formatSpan(diffSec) + ' ago';
}

function createAgeLabel(doc, tag, className, timestamp, before = '', after = '') {
  const node = createEl(doc, tag, className, before + formatRelTime(timestamp) + after);
  if (timestamp) {
    node.setAttribute('data-observation-age', String(timestamp));
    if (before) node.setAttribute('data-age-before', before);
    if (after) node.setAttribute('data-age-after', after);
  }
  return node;
}

function updateAgeLabels(root) {
  for (const node of root.querySelectorAll?.('[data-observation-age]') || []) {
    const label = (node.getAttribute('data-age-before') || '') +
      formatRelTime(node.getAttribute('data-observation-age')) + (node.getAttribute('data-age-after') || '');
    if (node.textContent !== label) node.textContent = label;
  }
}

function observationRenderKey(payload) {
  if (!payload || typeof payload !== 'object' || Array.isArray(payload)) return null;
  try {
    const presentation = { ...payload };
    if (payload.source?.replayed !== true) {
      delete presentation.generated_at;
      const capsules = payload.evolution_capsules;
      if (typeof payload.generated_at === 'string' && capsules?.observation?.observed_at === payload.generated_at) {
        const { observed_at, ...observation } = capsules.observation;
        presentation.evolution_capsules = { ...capsules, observation };
      }
      const delivery = payload.prospective_delivery;
      if (typeof payload.generated_at === 'string' && delivery?.observation?.observed_at === payload.generated_at) {
        const { observed_at, ...observation } = delivery.observation;
        presentation.prospective_delivery = { ...delivery, observation };
      }
      const coverage = payload.intent_coverage;
      if (typeof payload.generated_at === 'string' && coverage?.observation?.observed_at === payload.generated_at) {
        const { observed_at, ...observation } = coverage.observation;
        presentation.intent_coverage = { ...coverage, observation };
      }
      const cockpitOv = payload.cockpit_overview;
      if (cockpitOv && typeof cockpitOv === 'object') {
        const nextCockpit = { ...cockpitOv };
        delete nextCockpit.generated_at;
        if (cockpitOv.observation && typeof cockpitOv.observation === 'object') {
          const { observed_at: _coObs, ...coRest } = cockpitOv.observation;
          nextCockpit.observation = coRest;
        }
        if (cockpitOv.validation_pipeline_panel?.evidence_freshness) {
          const { snapshot_age_basis: _ageBasis, ...efRest } = cockpitOv.validation_pipeline_panel.evidence_freshness;
          nextCockpit.validation_pipeline_panel = {
            ...cockpitOv.validation_pipeline_panel,
            evidence_freshness: efRest,
          };
        }
        presentation.cockpit_overview = nextCockpit;
      }
      const evoMap = payload.evolution_map;
      if (typeof payload.generated_at === 'string' && evoMap && typeof evoMap === 'object') {
        const nextMap = { ...evoMap };
        if (nextMap.generated_at === payload.generated_at) delete nextMap.generated_at;
        if (nextMap.observation?.observed_at === payload.generated_at) {
          const { observed_at, ...observation } = nextMap.observation;
          nextMap.observation = observation;
        }
        presentation.evolution_map = nextMap;
      }
    }
    const key = JSON.stringify(presentation);
    return typeof key === 'string' ? key : null;
  } catch (_) {
    return null;
  }
}

function truncateText(s, max) {
  const str = String(s || '');
  return str.length <= max ? str : str.slice(0, max - 1) + '…';
}

function formatCountShort(n) {
  const num = Number(n || 0);
  if (num >= 1000000) return (num / 1000000).toFixed(1) + 'M';
  if (num >= 10000) return Math.round(num / 1000) + 'k';
  if (num >= 1000) return (num / 1000).toFixed(1) + 'k';
  return String(num);
}


function statusTone(status) {
  switch (String(status || '').toLowerCase()) {
    case 'verified':
    case 'current_verified':
    case 'active':
    case 'active_lease':
    case 'live':
    case 'accepted':
    case 'enforced':
    case 'quiet_verified':
    case 'active_verified':
    case 'verified_completion':
    case 'met':
      return 'emerald';
    case 'autonomous_remediation':
    case 'evidence_pending':
      return 'sky';
    case 'claimed_unverified':
    case 'busy_unproven':
    case 'pending':
    case 'stale':
    case 'stale_lease':
    case 'stale_proof':
    case 'historical_stale_head':
    case 'custody_retired':
    case 'mismatched_tree':
    case 'mismatched_base':
    case 'mismatched_policy':
    case 'mismatched_repo':
    case 'mismatched_task':
    case 'partial':
    case 'unsupported':
    case 'missing':
    case 'degraded':
    case 'idle':
    case 'external_blocker':
    case 'risk_zone':
      return 'amber';
    case 'blocked':
    case 'rejected_or_blocked':
    case 'failed':
    case 'denied':
    case 'contradictory':
    case 'persistence_failed':
    case 'synthetic_receipt':
    case 'disconnected':
    case 'attention_required':
      return 'rose';
    default:
      return 'neutral';
  }
}

function isNonProofEvidence(record) {
  if (!record || typeof record !== 'object') return false;
  const kind = String(record.kind || '').toLowerCase();
  const app = String(record.applicability || '').toLowerCase();
  return kind === 'approval' || kind === 'claim' || kind === 'health_cache' ||
    app === 'approval_only' || app === 'claim_only' || app === 'health_cache_only';
}

export const VERIFICATION_EVIDENCE_PROJECTION_SCHEMA = 'darkmatter.verification_evidence_projection.v1';

export const VERIFICATION_EVIDENCE_STATES = Object.freeze([
  'known_good',
  'bounded_observed',
  'conditional',
  'failed',
  'missing',
  'stale',
  'not_executed',
  'unsupported',
  'incomplete',
]);

export const VERIFICATION_EVIDENCE_STATE_META = Object.freeze({
  known_good: Object.freeze({
    id: 'known_good',
    label: 'Known good (verified at revision)',
    shortLabel: 'Verified',
    tone: 'emerald',
    verifiedCurrent: true,
    universalProof: true,
  }),
  bounded_observed: Object.freeze({
    id: 'bounded_observed',
    label: 'Bounded observed (not universal proof)',
    shortLabel: 'Bounded observed',
    tone: 'sky',
    verifiedCurrent: false,
    universalProof: false,
  }),
  conditional: Object.freeze({
    id: 'conditional',
    label: 'Conditional (assumptions apply)',
    shortLabel: 'Conditional',
    tone: 'amber',
    verifiedCurrent: false,
    universalProof: false,
  }),
  failed: Object.freeze({
    id: 'failed',
    label: 'Failed verification',
    shortLabel: 'Failed',
    tone: 'rose',
    verifiedCurrent: false,
    universalProof: false,
  }),
  missing: Object.freeze({
    id: 'missing',
    label: 'Missing or unbound evidence',
    shortLabel: 'Missing',
    tone: 'amber',
    verifiedCurrent: false,
    universalProof: false,
  }),
  stale: Object.freeze({
    id: 'stale',
    label: 'Stale (revision mismatch / inapplicable)',
    shortLabel: 'Stale',
    tone: 'amber',
    verifiedCurrent: false,
    universalProof: false,
  }),
  not_executed: Object.freeze({
    id: 'not_executed',
    label: 'Not executed (distinct from pass/fail)',
    shortLabel: 'Not executed',
    tone: 'amber',
    verifiedCurrent: false,
    universalProof: false,
  }),
  unsupported: Object.freeze({
    id: 'unsupported',
    label: 'Unsupported verification target',
    shortLabel: 'Unsupported',
    tone: 'amber',
    verifiedCurrent: false,
    universalProof: false,
  }),
  incomplete: Object.freeze({
    id: 'incomplete',
    label: 'Incomplete observation (partial)',
    shortLabel: 'Incomplete',
    tone: 'amber',
    verifiedCurrent: false,
    universalProof: false,
  }),
});

const EVIDENCE_FAILED_TOKENS = new Set([
  'fail', 'failed', 'error', 'denied', 'rejected', 'contradictory',
  'contradicted', 'persistence_failed', 'synthetic_receipt', 'revoked',
  'counterexample_found',
]);
const EVIDENCE_STALE_TOKENS = new Set([
  'stale', 'stale_proof', 'stale_behind_head', 'stale_revision_mismatch',
  'historical_stale_head', 'custody_retired', 'wrong_candidate',
]);
const EVIDENCE_NOT_EXECUTED_TOKENS = new Set([
  'not_executed', 'not_run', 'skipped', 'unexecuted', 'pending', 'queued',
]);
const EVIDENCE_UNSUPPORTED_TOKENS = new Set([
  'unsupported', 'provider_not_configured', 'not_configured',
  'solver_unavailable', 'unsupported_target', 'unsupported_environment',
]);
const EVIDENCE_INCOMPLETE_TOKENS = new Set([
  'incomplete', 'partial', 'truncated', 'solver_timeout', 'inconclusive',
]);
const EVIDENCE_MISSING_TOKENS = new Set([
  'missing', 'missing_binding', 'missing_receipt', 'missing_proof',
  'unobserved', 'unavailable', 'unverified', 'claimed_unverified',
  'unknown', 'unknown_binding',
]);
const EVIDENCE_BOUNDED_TOKENS = new Set([
  'bounded_observed', 'bounded_exploration', 'bounded_simulation',
  'bounded_check', 'observed_bounded', 'sampling_tested',
]);
const EVIDENCE_PASSING_TOKENS = new Set([
  'pass', 'passed', 'verified', 'ok', 'known_good',
  'current_verified', 'applicable', 'proof_obligation_discharged',
]);

function normalizeEvidenceStringList(values, singleFallback = '') {
  const out = [];
  const seen = new Set();
  const add = (item) => {
    if (typeof item !== 'string') return;
    const clean = item.trim();
    if (!clean || seen.has(clean)) return;
    seen.add(clean);
    out.push(clean);
  };
  if (Array.isArray(values)) {
    for (const v of values) add(v);
  }
  add(singleFallback);
  return Object.freeze(out);
}

export function projectVerificationEvidenceRecord(record, source = {}, options = {}) {
  const rec = (record && typeof record === 'object') ? record : null;
  const src = (source && typeof source === 'object') ? source : {};
  const frozen = Boolean(options.frozen);

  const headCandidate = options.activeRevision || src.head_commit || src.head_sha || '';
  const observedHead = typeof headCandidate === 'string' && FULL_GIT_OBJECT_ID.test(headCandidate.trim())
    ? headCandidate.trim().toLowerCase()
    : '';

  if (!rec) {
    const meta = VERIFICATION_EVIDENCE_STATE_META.missing;
    return Object.freeze({
      schema_version: VERIFICATION_EVIDENCE_PROJECTION_SCHEMA,
      record_id: '',
      state: 'missing',
      label: meta.label,
      short_label: meta.shortLabel,
      tone: meta.tone,
      verified_current: false,
      universal_proof: false,
      applicable_to_active_revision: false,
      exact_revision_match: false,
      complete: false,
      executed: false,
      coverage_percent: null,
      candidate_sha: '',
      observed_head_sha: observedHead,
      assurance_class: '',
      coverage_scope: '',
      conditions: Object.freeze([]),
      limitations: Object.freeze(['No verification receipt record present.']),
      revoked: false,
      canonical_bound: false,
      read_only: true,
      grants_readiness: false,
    });
  }

  const nonProof = isNonProofEvidence(rec);
  const candidateSha = typeof rec.candidate_sha === 'string' && FULL_GIT_OBJECT_ID.test(rec.candidate_sha.trim())
    ? rec.candidate_sha.trim().toLowerCase()
    : '';
  const statusTok = String(rec.status || '').trim().toLowerCase();
  const recordedTok = String(rec.recorded_status || '').trim().toLowerCase();
  const appTok = String(rec.applicability || '').trim().toLowerCase();
  const dispTok = String(rec.disposition || '').trim().toLowerCase();
  const freshTok = String(rec.freshness || '').trim().toLowerCase();
  const classTok = String(rec.assurance_class || '').trim().toLowerCase();
  const channelTok = String(rec.channel || '').trim().toLowerCase();
  const completenessTok = String(rec.completeness || '').trim().toLowerCase();
  const execTok = String(rec.execution_status || '').trim().toLowerCase();

  const tokens = [recordedTok, statusTok, dispTok, appTok, freshTok, completenessTok, execTok].filter(Boolean);
  const hasToken = (set) => tokens.some((t) => set.has(t));
  const hasPrefix = (prefix) => tokens.some((t) => t.startsWith(prefix));

  const conditions = normalizeEvidenceStringList(
    [
      ...(Array.isArray(rec.conditions) ? rec.conditions : []),
      ...(Array.isArray(rec.assumptions) ? rec.assumptions : []),
    ],
    typeof rec.condition === 'string' ? rec.condition : '',
  );
  const limitations = normalizeEvidenceStringList(
    [
      ...(Array.isArray(rec.limitations) ? rec.limitations : []),
      ...(Array.isArray(rec.uncertainty) ? rec.uncertainty : []),
    ],
    typeof rec.uncertainty === 'string' ? rec.uncertainty : '',
  );
  const coverageScope = String(rec.coverage_scope || rec.scope_bound || '').trim();
  const exactRevisionMatch = Boolean(
    candidateSha
    && observedHead
    && candidateSha === observedHead
    && rec.candidate_applicability !== 'unknown'
  );
  const revisionMismatch = Boolean(
    (candidateSha && observedHead && candidateSha !== observedHead)
    || rec.historical_head === true
    || rec.revision_mismatch === true
    || rec.lease_mismatch === true
    || rec.policy_expired === true
    || hasToken(EVIDENCE_STALE_TOKENS)
    || hasPrefix('mismatched_')
  );
  const historicalObservation = Boolean(
    frozen || src.replayed === true || (src.freshness && src.freshness !== 'live')
  );
  const incompleteSignal = Boolean(
    rec.incomplete === true
    || rec.partial === true
    || rec.truncated === true
    || rec.coverage_complete === false
    || hasToken(EVIDENCE_INCOMPLETE_TOKENS)
  );
  const boundedSignal = Boolean(
    rec.bounded === true
    || EVIDENCE_BOUNDED_TOKENS.has(classTok)
    || EVIDENCE_BOUNDED_TOKENS.has(channelTok)
    || hasToken(EVIDENCE_BOUNDED_TOKENS)
  );
  const conditionalSignal = Boolean(
    classTok === 'conditional'
    || tokens.includes('conditional')
    || conditions.length > 0
  );
  const revoked = Boolean(rec.revoked === true);
  const canonicalBound = Boolean(rec.canonical_bound === true);

  let state = 'missing';
  if (revoked || hasToken(EVIDENCE_FAILED_TOKENS)) {
    state = 'failed';
  } else if (revisionMismatch || historicalObservation) {
    state = 'stale';
  } else if (hasToken(EVIDENCE_NOT_EXECUTED_TOKENS)) {
    state = 'not_executed';
  } else if (hasToken(EVIDENCE_UNSUPPORTED_TOKENS) || EVIDENCE_UNSUPPORTED_TOKENS.has(classTok)) {
    state = 'unsupported';
  } else if (incompleteSignal) {
    state = 'incomplete';
  } else if (
    nonProof
    || !candidateSha
    || !exactRevisionMatch
    || rec.candidate_applicability === 'unknown'
    || hasToken(EVIDENCE_MISSING_TOKENS)
  ) {
    state = 'missing';
  } else if (conditionalSignal) {
    state = 'conditional';
  } else if (boundedSignal) {
    state = 'bounded_observed';
  } else if (
    (EVIDENCE_PASSING_TOKENS.has(recordedTok) || (!recordedTok && EVIDENCE_PASSING_TOKENS.has(statusTok)))
    && (canonicalBound || appTok === 'current_verified' || appTok === 'applicable')
    && src.mode !== 'fixture'
  ) {
    state = 'known_good';
  } else {
    state = 'missing';
  }

  const meta = VERIFICATION_EVIDENCE_STATE_META[state] || VERIFICATION_EVIDENCE_STATE_META.missing;
  const verifiedCurrent = Boolean(state === 'known_good' && canonicalBound && exactRevisionMatch && !historicalObservation);

  return Object.freeze({
    schema_version: VERIFICATION_EVIDENCE_PROJECTION_SCHEMA,
    record_id: String(rec.id || ''),
    state,
    label: meta.label,
    short_label: meta.shortLabel,
    tone: meta.tone,
    verified_current: verifiedCurrent,
    universal_proof: verifiedCurrent,
    applicable_to_active_revision: Boolean(exactRevisionMatch && !revisionMismatch && !historicalObservation && !revoked),
    exact_revision_match: exactRevisionMatch,
    complete: Boolean(state !== 'incomplete' && state !== 'missing' && state !== 'not_executed' && state !== 'unsupported'),
    executed: Boolean(state !== 'not_executed' && state !== 'missing' && state !== 'unsupported'),
    coverage_percent: null,
    candidate_sha: candidateSha,
    observed_head_sha: observedHead,
    assurance_class: String(rec.assurance_class || ''),
    coverage_scope: coverageScope,
    conditions,
    limitations,
    revoked,
    canonical_bound: canonicalBound,
    read_only: true,
    grants_readiness: false,
  });
}

export function projectVerificationEvidenceBatch(records = [], source = {}, options = {}) {
  const list = Array.isArray(records) ? records : [];
  const counts = Object.fromEntries(VERIFICATION_EVIDENCE_STATES.map((s) => [s, 0]));
  const items = list.map((rec) => {
    const projected = projectVerificationEvidenceRecord(rec, source, options);
    counts[projected.state] = (counts[projected.state] || 0) + 1;
    return projected;
  });
  return Object.freeze({
    schema_version: VERIFICATION_EVIDENCE_PROJECTION_SCHEMA,
    total: items.length,
    counts_by_state: Object.freeze(counts),
    has_incomplete_or_unknown: Boolean(
      counts.incomplete > 0 || counts.missing > 0 || counts.stale > 0 || counts.not_executed > 0 || counts.unsupported > 0
    ),
    coverage_percent: null,
    items: Object.freeze(items),
    read_only: true,
    grants_readiness: false,
  });
}

function describeRecordedEvidence(record, source, frozen) {
  const result = record.recorded_status || record.status || 'unavailable';
  const nonProof = isNonProofEvidence(record);
  const candidate = typeof record.candidate_sha === 'string' && FULL_GIT_OBJECT_ID.test(record.candidate_sha) ? record.candidate_sha : '';
  const head = source.head_commit || source.head_sha;
  const observed = typeof head === 'string' && FULL_GIT_OBJECT_ID.test(head) ? head : '';
  const disposition = String(record.disposition || record.applicability || record.status || '').toLowerCase();
  let scope = 'unknown';
  if (candidate && observed && record.candidate_applicability !== 'unknown') {
    scope = candidate.toLowerCase() === observed.toLowerCase() ? (nonProof ? 'unknown' : 'matched') : 'different';
  }
  if (disposition === 'historical_stale_head' || disposition === 'custody_retired' || disposition.startsWith('mismatched_')) {
    scope = 'different';
  }
  if (scope !== 'different' && (frozen || source.replayed || source.freshness !== 'live')) scope = 'historical';
  const projection = projectVerificationEvidenceRecord(record, source, { frozen });
  const failedTokens = ['fail', 'failed', 'error', 'denied', 'rejected', 'contradictory', 'contradicted', 'persistence_failed', 'synthetic_receipt', 'revoked'];
  const warnTokens = [
    'stale', 'historical_stale_head', 'custody_retired', 'partial', 'incomplete', 'truncated',
    'unsupported', 'missing', 'not_executed', 'not_run', 'skipped', 'conditional',
    'mismatched_tree', 'mismatched_base', 'mismatched_policy', 'mismatched_repo', 'mismatched_task',
  ];
  const failed = projection.state === 'failed'
    || failedTokens.includes(String(result).toLowerCase())
    || failedTokens.includes(String(record.status || '').toLowerCase())
    || failedTokens.includes(disposition);
  const warned = !failed && (
    scope === 'different'
    || projection.state === 'stale'
    || projection.state === 'incomplete'
    || projection.state === 'not_executed'
    || projection.state === 'unsupported'
    || projection.state === 'conditional'
    || warnTokens.includes(String(result).toLowerCase())
    || warnTokens.includes(String(record.status || '').toLowerCase())
    || warnTokens.includes(disposition)
  );
  const tone = failed
    ? 'rose'
    : (projection.state === 'bounded_observed'
      ? 'sky'
      : (warned ? 'amber' : 'neutral'));
  return {
    result,
    kind: PROOF_RECORD_LABELS.get(record.kind) || 'Evidence record',
    candidate,
    observed,
    scope,
    disposition: disposition || (nonProof ? (record.kind + '_only') : 'unknown_binding'),
    nonProof,
    tone,
    projection,
  };
}

const ATLAS_SCOPES = [
  ['repository', 'Repository'],
  ['task', 'Task'],
  ['agent', 'Agent'],
  ['workspace', 'Workspace'],
  ['prospective_pr', 'Prospective PR'],
];

const ATLAS_CUSTODY_LABELS = {
  admitted_current_holder: 'Admitted holder',
  conflicting_bindings: 'Conflicting bindings',
  superseded_fence: 'Superseded fence',
  expired_custody: 'Expired custody',
  abandoned_worktree: 'Abandoned worktree',
  duplicate_claim: 'Duplicate claim',
  retired_released: 'Retired / released',
  unbound_secondary_only: 'Secondary owners only',
  advisory_metadata_only: 'Advisory metadata only',
  session_only_non_custodial: 'Decision session (non-custodial)',
  unconfirmed_custody: 'Custody unconfirmed',
};

function normalizeAtlasScope(raw) {
  const s = String(raw || '').trim().toLowerCase();
  return ATLAS_SCOPES.some(([k]) => k === s) ? s : 'repository';
}

function atlasCustodyLabel(stateName) {
  return ATLAS_CUSTODY_LABELS[stateName] || 'Custody unconfirmed';
}

function deriveLocalAtlasFromSnapshot(snap, scopeKind, scopeId, retainedIntents = [], retainedEvidence = []) {
  const source = snap?.source || {};
  const repoScope = source.repository || 'repository';
  const headSha = source.head_commit || source.head_sha || '';
  const observedAt = snap?.generated_at || '';
  const tasks = Array.isArray(snap?.tasks) ? snap.tasks : [];
  const workspaces = Array.isArray(snap?.workspaces) ? snap.workspaces : [];
  const agents = Array.isArray(snap?.agents) ? snap.agents : [];
  const proofs = Array.isArray(snap?.proofs) ? snap.proofs : [];
  const events = Array.isArray(snap?.events) ? snap.events : [];
  const taskMap = new Map(tasks.map((t) => [t.id, t]));
  const proofsByTask = new Map();
  for (const p of proofs) {
    if (!p.target_ref) continue;
    if (!proofsByTask.has(p.target_ref)) proofsByTask.set(p.target_ref, []);
    proofsByTask.get(p.target_ref).push(p);
  }

  const mapCustodyState = (w) => {
    switch (w.custody_state) {
      case 'matching_lease': return 'admitted_current_holder';
      case 'conflicting_bindings': return 'conflicting_bindings';
      case 'superseded': return 'superseded_fence';
      case 'expired': return 'expired_custody';
      case 'retired': return 'abandoned_worktree';
      case 'released': return 'retired_released';
      case 'session_only': return 'session_only_non_custodial';
      default: return 'unconfirmed_custody';
    }
  };

  const lanes = [];
  const blockers = [];
  const boundTasks = new Set();
  for (const w of workspaces) {
    const task = w.task_id ? taskMap.get(w.task_id) : null;
    if (task) boundTasks.add(task.id);
    const cState = mapCustodyState(w);
    const grantsExclusive = cState === 'admitted_current_holder' && w.record_kind === 'authoring_binding';
    const taskProofs = task ? (proofsByTask.get(task.id) || []) : [];
    const hasVerified = task && task.verification_state === 'verified';
    const evStatus = hasVerified ? 'verified_current'
      : taskProofs.some((p) => p.status === 'failed') ? 'failed_or_contradictory'
      : taskProofs.some((p) => p.status === 'stale') ? 'stale_candidate'
      : taskProofs.length > 0 ? 'claimed_unverified' : 'missing_evidence';
    const hygiene = [];
    if (cState === 'conflicting_bindings') hygiene.push('conflicting_bindings', 'duplicate_claim');
    if (cState === 'expired_custody') hygiene.push('expired_custody');
    if (cState === 'abandoned_worktree') hygiene.push('abandoned_worktree');
    if (cState === 'session_only_non_custodial' && ['expired', 'stale', 'outdated'].includes(String(w.session_status || '').toLowerCase())) {
      hygiene.push('outdated_session');
    }
    const laneId = `${repoScope}::lane::${w.id}::${w.owner || 'unbound'}::g${w.lease_generation || 0}`;
    const surfaces = [];
    if (task && task.component) {
      surfaces.push({
        component_id: task.component,
        label: task.component,
        basis: 'recorded_task_component',
        grants_exclusive_custody: grantsExclusive,
        provenance: { carrier: 'sqlite_table', source_location: 'tasks', primary_key: task.id },
      });
    }
    lanes.push({
      lane_id: laneId,
      record_kind: w.record_kind || 'authoring_binding',
      repo_scope: repoScope,
      workspace_id: w.record_kind === 'session' ? '' : (w.worktree_id || w.id),
      worktree_id: w.worktree_id || (w.record_kind === 'session' ? '' : w.id),
      branch: w.branch || '',
      actor_id: w.owner || '',
      task_id: w.task_id || '',
      task_title: task ? (task.title || task.id) : '',
      task_status: task ? task.status : '',
      active_objective: w.session_title || (task ? (task.title || task.id) : (w.branch || w.id)),
      intent_anchor: task ? (task.intent_anchor || '') : '',
      lease_generation: w.lease_generation || null,
      task_lease_generation: w.task_lease_generation || null,
      custody_state: cState,
      grants_exclusive_custody: grantsExclusive,
      state_class: grantsExclusive || cState === 'conflicting_bindings' ? 'live' : (cState === 'session_only_non_custodial' ? 'proposed' : 'historical'),
      owned_surfaces: surfaces,
      secondary_participants: w.release_actor ? [{ actor_id: w.release_actor, role: 'release_actor', grants_exclusive_custody: false }] : [],
      admission_effects: [],
      evidence_readiness: {
        status: evStatus,
        proof_refs: taskProofs.map((p) => p.id),
        disclosure: taskProofs.length ? 'Derived from snapshot proof records.' : 'No verification record observed for this scope.',
      },
      hygiene_markers: hygiene,
      freshness: source.freshness || 'unknown',
      source_revision: headSha,
      observed_at: observedAt,
    });
    if (cState === 'conflicting_bindings') {
      blockers.push({
        blocker_id: `blocker:conflict:${w.id}`,
        kind: 'duplicate_claim',
        severity: 'critical',
        affected_lane_ids: [laneId],
        affected_task_ids: w.task_id ? [w.task_id] : [],
        affected_actor_ids: w.owner ? [w.owner] : [],
        affected_workspace_ids: [w.id],
        fact_summary: `Conflicting active bindings recorded on task ${w.task_id || w.id}; exclusive custody fails closed.`,
        evidence_refs: [w.id],
      });
    } else if (cState === 'expired_custody') {
      blockers.push({
        blocker_id: `blocker:expired:${w.id}`,
        kind: 'expired_custody',
        severity: 'warning',
        affected_lane_ids: [laneId],
        affected_task_ids: w.task_id ? [w.task_id] : [],
        affected_actor_ids: w.owner ? [w.owner] : [],
        affected_workspace_ids: [w.id],
        fact_summary: `Recorded lease for workspace ${w.id} is expired.`,
        evidence_refs: [w.id],
      });
    } else if (hygiene.includes('outdated_session')) {
      blockers.push({
        blocker_id: `blocker:session:${w.id}`,
        kind: 'outdated_session',
        severity: 'info',
        affected_lane_ids: [laneId],
        affected_task_ids: [],
        affected_actor_ids: w.owner ? [w.owner] : [],
        affected_workspace_ids: [],
        fact_summary: `Decision session ${w.session_title || w.id} is marked ${w.session_status}; non-custodial history.`,
        evidence_refs: [w.id],
      });
    }
  }

  for (const t of tasks) {
    if (boundTasks.has(t.id)) continue;
    const hasPrimary = Boolean(t.assigned_to);
    const hasAdvisory = !hasPrimary && Boolean(t.owner);
    const cState = hasAdvisory ? 'advisory_metadata_only' : 'unconfirmed_custody';
    const laneId = `${repoScope}::task_lane::${t.id}`;
    const taskProofs = proofsByTask.get(t.id) || [];
    lanes.push({
      lane_id: laneId,
      record_kind: 'task_custody_only',
      repo_scope: repoScope,
      workspace_id: '',
      branch: '',
      actor_id: t.assigned_to || '',
      task_id: t.id,
      task_title: t.title || t.id,
      task_status: t.status || '',
      active_objective: t.title || t.id,
      intent_anchor: t.intent_anchor || '',
      lease_generation: null,
      task_lease_generation: t.lease_generation || null,
      custody_state: cState,
      grants_exclusive_custody: false,
      state_class: ['done', 'closed'].includes(String(t.status || '').toLowerCase()) ? 'accepted' : 'proposed',
      owned_surfaces: t.component ? [{ component_id: t.component, label: t.component, basis: 'recorded_task_component', grants_exclusive_custody: false }] : [],
      secondary_participants: hasAdvisory ? [{ actor_id: t.owner, role: 'authored_owner_advisory', grants_exclusive_custody: false }] : [],
      admission_effects: [],
      evidence_readiness: {
        status: t.verification_state === 'verified' ? 'verified_current' : (taskProofs.length ? 'claimed_unverified' : 'missing_evidence'),
        proof_refs: taskProofs.map((p) => p.id),
        disclosure: 'Derived from snapshot task verification state.',
      },
      hygiene_markers: [],
      freshness: source.freshness || 'unknown',
      source_revision: headSha,
      observed_at: observedAt,
    });
  }


  const compMap = new Map();
  for (const lane of lanes) {
    for (const s of lane.owned_surfaces) {
      if (!compMap.has(s.component_id)) {
        compMap.set(s.component_id, { component_id: s.component_id, label: s.label, occupants: [] });
      }
      compMap.get(s.component_id).occupants.push({
        lane_id: lane.lane_id,
        actor_id: lane.actor_id,
        workspace_id: lane.workspace_id,
        branch: lane.branch,
        task_id: lane.task_id,
        lease_generation: lane.lease_generation,
        custody_state: lane.custody_state,
        grants_exclusive_custody: lane.grants_exclusive_custody,
        basis: s.basis,
        state_class: lane.state_class,
      });
    }
  }
  const components = [];
  const dependencies = [];
  for (const c of compMap.values()) {
    const actors = new Set(c.occupants.map((o) => o.actor_id).filter(Boolean));
    const wts = new Set(c.occupants.map((o) => o.workspace_id).filter(Boolean));
    const liveTasks = new Set(c.occupants.filter((o) => o.state_class === 'live' || o.state_class === 'proposed').map((o) => o.task_id).filter(Boolean));
    const hasConflict = c.occupants.some((o) => o.custody_state === 'conflicting_bindings' || o.custody_state === 'duplicate_claim');
    const overlap = hasConflict ? 'custody_conflict'
      : liveTasks.size > 1 ? 'concurrent_component_overlap'
      : c.occupants.some((o) => o.grants_exclusive_custody) ? 'disjoint_single_holder'
      : 'advisory_overlap_only';
    components.push({
      ...c,
      distinct_actors: actors.size,
      distinct_worktrees: wts.size,
      overlap_classification: overlap,
      disclosure: overlap === 'concurrent_component_overlap'
        ? `${liveTasks.size} concurrent tasks reference ${c.component_id}; each agent, worktree, and lease generation stays distinct.`
        : `Observed surface classification: ${overlap}.`,
    });
    if (overlap === 'concurrent_component_overlap') {
      const list = Array.from(liveTasks).sort();
      for (let i = 0; i < list.length; i += 1) {
        for (let j = i + 1; j < list.length; j += 1) {
          dependencies.push({
            relation_id: `advisory_overlap:${c.component_id}:${list[i]}:${list[j]}`,
            kind: 'advisory_overlap',
            from_task_id: list[i],
            to_task_id: list[j],
            shared_target_id: c.component_id,
            shared_target_kind: 'component',
            is_conflict: false,
            enforced_exclusive: false,
            summary: `Concurrent tasks ${list[i]} and ${list[j]} target component ${c.component_id} without an enforced exclusive lock.`,
            evidence_refs: [c.component_id],
          });
        }
      }
    }
  }


  const depsByUp = new Map();
  for (const t of tasks) {
    for (const up of (t.depends_on || [])) {
      if (!depsByUp.has(up)) depsByUp.set(up, []);
      depsByUp.get(up).push(t.id);
    }
  }
  for (const [up, children] of depsByUp.entries()) {
    if (children.length >= 2) {
      const sorted = children.slice().sort();
      for (let i = 0; i < sorted.length; i += 1) {
        for (let j = i + 1; j < sorted.length; j += 1) {
          dependencies.push({
            relation_id: `shared_dep:${up}:${sorted[i]}:${sorted[j]}`,
            kind: 'clean_shared_dependency',
            from_task_id: sorted[i],
            to_task_id: sorted[j],
            shared_target_id: up,
            shared_target_kind: 'task',
            is_conflict: false,
            enforced_exclusive: false,
            summary: `Tasks ${sorted[i]} and ${sorted[j]} cleanly share upstream dependency ${up}.`,
            evidence_refs: [up],
          });
        }
      }
    }
  }


  const prsByBranch = new Map();
  for (const lane of lanes) {
    if (!lane.branch || lane.record_kind !== 'authoring_binding' || lane.custody_state === 'retired_released') continue;
    const prId = 'pr:' + lane.branch;
    if (!prsByBranch.has(prId)) {
      prsByBranch.set(prId, {
        pr_id: prId,
        branch: lane.branch,
        candidate_sha: headSha,
        state_class: 'proposed',
        task_ids: [],
        lane_ids: [],
        intent_refs: [],
        blocker_ids: [],
        evidence_readiness: lane.evidence_readiness,
        disclosure: `Proposed branch ${lane.branch} (not yet accepted).`,
      });
    }
    const pr = prsByBranch.get(prId);
    pr.lane_ids.push(lane.lane_id);
    if (lane.task_id && !pr.task_ids.includes(lane.task_id)) pr.task_ids.push(lane.task_id);
    if (lane.intent_anchor && !pr.intent_refs.includes(lane.intent_anchor)) pr.intent_refs.push(lane.intent_anchor);
  }
  const prospectivePRs = Array.from(prsByBranch.values());

  const availableScopes = {
    tasks: tasks.map((t) => ({ id: t.id, label: t.title || t.id, detail: t.status })),
    agents: Array.from(new Set([...agents.map((a) => a.agent_id), ...lanes.map((l) => l.actor_id)].filter(Boolean))).sort().map((id) => ({ id, label: id })),
    workspaces: lanes.filter((l) => l.workspace_id).map((l) => ({ id: l.workspace_id, label: l.branch || l.workspace_id, detail: atlasCustodyLabel(l.custody_state) })),
    prospective_prs: prospectivePRs.map((pr) => ({ id: pr.pr_id, label: pr.branch || pr.pr_id, detail: pr.evidence_readiness.status })),
  };

  const normScope = normalizeAtlasScope(scopeKind);
  const sid = String(scopeId || '').trim();
  const matchLane = (l) => {
    if (normScope === 'repository' || !sid) return true;
    if (normScope === 'task') return l.task_id === sid;
    if (normScope === 'agent') return l.actor_id === sid || (l.secondary_participants || []).some((p) => p.actor_id === sid);
    if (normScope === 'workspace') return l.workspace_id === sid || l.worktree_id === sid || l.branch === sid;
    if (normScope === 'prospective_pr') {
      const pr = prospectivePRs.find((p) => p.pr_id === sid || p.branch === sid);
      return Boolean(pr && (pr.lane_ids.includes(l.lane_id) || pr.task_ids.includes(l.task_id)));
    }
    return true;
  };
  const fLanes = lanes.filter(matchLane);
  const fLaneIds = new Set(fLanes.map((l) => l.lane_id));
  const fTaskIds = new Set(fLanes.map((l) => l.task_id).filter(Boolean));
  const fComps = normScope === 'repository' || !sid
    ? components
    : components.filter((c) => c.occupants.some((o) => fLaneIds.has(o.lane_id) || fTaskIds.has(o.task_id)));
  const fDeps = normScope === 'repository' || !sid
    ? dependencies
    : dependencies.filter((d) => fTaskIds.has(d.from_task_id) || fTaskIds.has(d.to_task_id) || fTaskIds.has(d.shared_target_id));
  const fBlockers = normScope === 'repository' || !sid
    ? blockers
    : blockers.filter((b) => (b.affected_lane_ids || []).some((id) => fLaneIds.has(id)) || (b.affected_task_ids || []).some((id) => fTaskIds.has(id)));
  const fPRs = normScope === 'prospective_pr' && sid
    ? prospectivePRs.filter((p) => p.pr_id === sid || p.branch === sid)
    : (normScope === 'repository' || !sid ? prospectivePRs : prospectivePRs.filter((p) => p.lane_ids.some((id) => fLaneIds.has(id))));

  const intents = new Set(retainedIntents.filter(Boolean));
  const evRefs = new Set(retainedEvidence.filter(Boolean));
  for (const l of fLanes) {
    if (l.intent_anchor) intents.add(l.intent_anchor);
    for (const ref of (l.evidence_readiness?.proof_refs || [])) evRefs.add(ref);
  }
  const edges = [];
  for (const ev of events) {
    const kind = String(ev.kind || '').toLowerCase();
    if (kind.includes('consult')) {
      edges.push({
        edge_id: 'consult:' + ev.event_id,
        kind: 'consultation',
        from_id: ev.actor || ev.event_id,
        to_id: ev.task_id || ev.event_id,
        from_actor: ev.actor || '',
        summary: ev.summary || `${ev.actor || 'agent'} consulted ${ev.task_id || 'context'}`,
        evidence_refs: [ev.event_id],
      });
    }
  }

  return {
    schema_version: 'darkmatter.agent_atlas.v1',
    generated_at: observedAt,
    observed_at: observedAt,
    read_only: true,
    authority_boundary: 'decapod_sole_authority_read_only_projection',
    scope: {
      kind: normScope,
      scope_id: sid,
      label: sid || repoScope,
      matched: normScope === 'repository' || !sid || fLanes.length > 0 || fPRs.length > 0,
      retained_intent_refs: Array.from(intents).sort(),
      retained_evidence_refs: Array.from(evRefs).sort(),
    },
    available_scopes: availableScopes,
    source: {
      mode: source.mode || 'local_sqlite',
      repo_scope: repoScope,
      repository_name: repoScope,
      branch: source.branch || '',
      observed_head_sha: headSha,
      freshness: source.freshness || 'unknown',
      observed_at: observedAt,
      notice: source.notice || '',
    },
    summary: {
      total_lanes: fLanes.length,
      admitted_exclusive_lanes: fLanes.filter((l) => l.grants_exclusive_custody).length,
      active_worktrees: fLanes.filter((l) => l.record_kind === 'authoring_binding' && l.state_class === 'live').length,
      concurrent_agents: new Set(fLanes.filter((l) => l.actor_id && (l.state_class === 'live' || l.state_class === 'proposed')).map((l) => l.actor_id)).size,
      concurrent_components: fComps.filter((c) => c.overlap_classification === 'concurrent_component_overlap' || c.overlap_classification === 'custody_conflict').length,
      custody_conflicts: fDeps.filter((d) => d.is_conflict).length,
      advisory_overlaps: fDeps.filter((d) => d.kind === 'advisory_overlap').length,
      clean_shared_dependencies: fDeps.filter((d) => d.kind === 'clean_shared_dependency').length,
      outdated_sessions: fLanes.filter((l) => (l.hygiene_markers || []).includes('outdated_session')).length,
      abandoned_worktrees: fLanes.filter((l) => (l.hygiene_markers || []).includes('abandoned_worktree')).length,
      duplicate_claims: fLanes.filter((l) => (l.hygiene_markers || []).includes('duplicate_claim')).length,
      resource_contentions: 0,
      handoff_edges: edges.filter((e) => e.kind === 'fenced_handoff' || e.kind === 'custody_supersession').length,
      consultation_edges: edges.filter((e) => e.kind === 'consultation').length,
      convergence_blockers: fBlockers.length,
      evidence_ready_lanes: fLanes.filter((l) => l.evidence_readiness?.status === 'verified_current').length,
      evidence_incomplete_lanes: fLanes.filter((l) => l.evidence_readiness?.status !== 'verified_current').length,
      productivity_inferred: false,
    },
    lanes: fLanes,
    components: fComps,
    dependencies: fDeps,
    resources: [],
    edges,
    convergence_blockers: fBlockers,
    prospective_prs: fPRs,
    unknowns: [],
  };
}

function workspaceCustodyLabel(workspace) {
  switch (workspace.custody_state) {
    case 'matching_lease': return 'Recorded lease match';
    case 'conflicting_bindings': return 'Conflicting bindings';
    case 'superseded': return 'Superseded binding';
    case 'expired': return 'Expired lease';
    case 'retired': return 'Retired binding';
    case 'released': return 'Recorded release';
    case 'session_only': return 'Decision session';
    case 'unconfirmed': return 'Custody unconfirmed';
    default: return 'Legacy workspace record';
  }
}

function workspaceTitle(workspace) {
  return workspace.session_title || workspace.branch || workspace.worktree_id || workspace.id;
}

function describeUnboundProof(proof) {
  if (proof.candidate_applicability !== 'unknown') return '';
  if (!proof.recorded_status) return 'Candidate applicability unknown';
  const label = proof.kind === 'claim' ? 'Cached state' : 'Recorded status';
  return label + ': ' + proof.recorded_status + ' · candidate applicability unknown';
}

function governanceForManifoldRevision(revision) {
  const governance = revision?.governance_summary;
  return governance && (!governance.source_commit || governance.source_commit === revision.sha) ? governance : null;
}

function recordedGovernanceResults(governance) {
  if (!governance) return [];
  const results = [];
  for (const [label, counts, description] of [
    ['Recorded checks', governance.recorded_checks, 'passed'],
    ['Recorded claims', governance.recorded_claims, 'marked successful'],
  ]) {
    if (!counts || ![counts.total, counts.passed, counts.failed, counts.other]
      .every((count) => Number.isSafeInteger(count) && count >= 0)) continue;
    if (!counts.total || counts.passed + counts.failed + counts.other !== counts.total) continue;
    const summary = `${counts.passed}/${counts.total} ${description}`;
    results.push({ label, summary, detail: `${summary} · ${counts.failed} failed · ${counts.other} other` });
  }
  if (!results.length && typeof governance.proof_status === 'string' &&
      governance.proof_status && governance.proof_status !== 'unverified') {
    const summary = truncateText(governance.proof_status, 48);
    results.push({ label: 'Recorded status', summary, detail: summary });
  }
  return results;
}

function stableHash(str) {
  let h = 2166136261;
  const s = String(str || '');
  for (let i = 0; i < s.length; i++) {
    h ^= s.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return (h >>> 0);
}

function observationCount(value) {
  return Number.isSafeInteger(value) && value >= 0 ? value : null;
}

function revisionFiles(revision) {
  const count = observationCount(revision.files_changed);
  return count === null ? 'file count unavailable' : `${count} files`;
}

function revisionMetric(value, format = String) {
  return observationCount(value) === null ? '?' : format(value);
}

export function describeHorizonRepository(r) {
  const dims = deriveRepoDimensions(r);
  if (!r || typeof r !== 'object') {
    return {
      active: false,
      attention: false,
      attentionRequired: false,
      humanAttentionCount: 0,
      hygieneAttention: false,
      completionConflict: false,
      hasVerifiedOutcomes: false,
      live: false,
      posture: 'disconnected',
      dims,
    };
  }
  const live = !r.replayed && r.freshness === 'live';
  const disconnected = r.freshness === 'disconnected';
  const done = observationCount(r.tasks_done);
  const verified = observationCount(r.tasks_verified_done);
  const claimed = observationCount(r.tasks_claimed_done);
  const completionConflict = done !== null &&
    ((verified ?? 0) > done || (claimed ?? 0) > done - (verified ?? 0));
  const hasVerifiedOutcomes = live && verified > 0 && done !== null && !completionConflict;
  const active = live && [r.tasks_in_progress, r.tasks_active_leased, r.active_agents].some((value) => observationCount(value) > 0);
  const humanAttnRaw = observationCount(r.human_attention_count) ?? 0;
  const blockedRaw = observationCount(r.tasks_blocked) ?? 0;
  const humanAttentionCount = (!r.replayed && !disconnected) ? Math.max(humanAttnRaw, blockedRaw) : 0;
  const attention = !r.replayed && !disconnected &&
    [r.attention_count, r.human_attention_count, r.tasks_blocked].some((value) => observationCount(value) > 0);
  const fullyVerified = hasVerifiedOutcomes && verified === done;
  let posture = 'idle_unproven';
  if (disconnected) posture = 'disconnected';
  else if (r.replayed) posture = 'historical_observation';
  else if (!live) posture = 'observation_incomplete';
  else if (humanAttentionCount > 0) posture = 'attention_required';
  else if (active) posture = fullyVerified ? 'active_verified' : 'busy_unproven';
  else if (fullyVerified) posture = 'quiet_verified';
  else if (claimed > 0) posture = 'busy_unproven';
  const attentionRequired = posture === 'attention_required';
  const hygieneAttention = !r.replayed && !disconnected && dims.attention === 'hygiene';
  return {
    active,
    attention,
    attentionRequired,
    humanAttentionCount,
    hygieneAttention,
    completionConflict,
    hasVerifiedOutcomes,
    live,
    posture,
    dims,
  };
}

export function classifyRepoPosture(r) {
  return describeHorizonRepository(r).posture;
}

export function deriveRepoDimensions(r) {
  if (!r || typeof r !== 'object') {
    return {
      activity: 'unknown',
      work_activity: 'unknown',
      assurance: 'unknown',
      evidence_coverage: 'unknown',
      attention: 'unknown',
      freshness: 'disconnected',
    };
  }
  const fresh = (typeof r.freshness === 'string' && r.freshness.trim()) ? r.freshness.trim() : 'unknown';
  if (fresh === 'disconnected') {
    return {
      activity: 'unknown',
      work_activity: 'unknown',
      assurance: 'unknown',
      evidence_coverage: 'unknown',
      attention: 'unknown',
      freshness: 'disconnected',
    };
  }
  const done = observationCount(r.tasks_done);
  const verified = observationCount(r.tasks_verified_done);
  const claimed = observationCount(r.tasks_claimed_done);
  const inProg = observationCount(r.tasks_in_progress) ?? 0;
  const activeLeased = observationCount(r.tasks_active_leased) ?? 0;
  const activeAgents = observationCount(r.active_agents) ?? 0;
  const openTasks = observationCount(r.tasks_open) ?? 0;
  const blocked = observationCount(r.tasks_blocked) ?? 0;
  const events = observationCount(r.event_count) ?? 0;
  const staleLeased = observationCount(r.tasks_stale_leased) ?? 0;
  const staleProofs = observationCount(r.proofs_stale_count) ?? 0;
  const hasNegProof = ((observationCount(r.proofs_failed_count) ?? 0) > 0) || ((observationCount(r.proofs_contradictory_count) ?? 0) > 0);
  const humanAttn = observationCount(r.human_attention_count) ?? 0;
  const totalAttn = observationCount(r.attention_count) ?? 0;

  const live = !r.replayed && fresh === 'live';
  const completionConflict = done !== null &&
    ((verified ?? 0) > done || (claimed ?? 0) > done - (verified ?? 0));

  let activity = 'idle';
  if (activeLeased > 0 || activeAgents > 0 || inProg > 0) activity = 'active';
  else if ((done ?? 0) > 0 || openTasks > 0 || blocked > 0 || events > 0) activity = 'quiet';

  let assurance = 'unproven';
  if (!live || completionConflict) {
    assurance = 'unknown';
  } else if (done === null && (verified ?? 0) > 0) {
    assurance = 'unknown';
  } else if (!hasNegProof && (verified ?? 0) > 0 && (claimed ?? 0) === 0 && verified === done) {
    assurance = 'verified';
  } else if ((verified ?? 0) > 0) {
    assurance = 'mixed';
  } else if ((claimed ?? 0) > 0) {
    assurance = 'claimed_only';
  }

  let attention = 'clear';
  if (humanAttn > 0 || blocked > 0 || hasNegProof) attention = 'human_required';
  else if (staleLeased > 0 || staleProofs > 0 || (claimed ?? 0) > 0 || totalAttn > 0) attention = 'hygiene';

  return {
    activity,
    work_activity: activity,
    assurance,
    evidence_coverage: assurance,
    attention,
    freshness: fresh,
  };
}

function postureMeta(posture) {
  switch (posture) {
    case 'quiet_verified':
      return { label: 'Idle · verification reported', tone: 'sky' };
    case 'active_verified':
      return { label: 'Active · verification reported', tone: 'sky' };
    case 'busy_unproven':
      return { label: '⚠ Busy Unproven', tone: 'amber' };
    case 'attention_required':
      return { label: '✕ Attention Required', tone: 'rose' };
    case 'historical_observation':
      return { label: 'Saved observation', tone: 'amber' };
    case 'disconnected':
      return { label: '⊘ Disconnected', tone: 'rose' };
    case 'observation_incomplete':
      return { label: 'No live observation', tone: 'amber' };
    default:
      return { label: '○ Idle Unproven', tone: 'neutral' };
  }
}

function isRecordedKnowledgeWell(well) {
  return well.kind === 'commitment' || well.kind === 'obligation';
}

function phaseMeta(well, current) {
  if (isRecordedKnowledgeWell(well)) {
    return { label: 'Recorded status · ' + formatFieldLabel(well.status || 'unknown'), tone: 'neutral', shape: 'hollow_circle' };
  }
  switch (well.verification_phase) {
    case 'verified':
      return current
        ? { label: '✓ Verified', tone: 'emerald', shape: 'circle_check' }
        : { label: 'Verified in snapshot', tone: 'amber', shape: 'double_slate' };
    case 'claimed_unverified':
      return { label: '! Claimed-Only', tone: 'amber', shape: 'hexagon_warn' };
    case 'stale_proof':
      return { label: '◌ Stale Proof', tone: 'amber', shape: 'double_slate' };
    case 'failed':
      return { label: '✕ Failed / Blocked', tone: 'rose', shape: 'diamond_cross' };
    default:
      if (well.status === 'in_progress') {
        return { label: '◎ In Progress', tone: 'neutral', shape: 'double_active' };
      }
      return { label: '○ Open', tone: 'neutral', shape: 'hollow_circle' };
  }
}

function isSeatRequiredPayload(raw) {
  if (!raw || typeof raw !== 'object') return false;
  const code = String(raw.error || raw.code || (raw.source && raw.source.freshness) || '').toLowerCase();
  return code === 'seat_required' || code === 'contributor_seat_required' || code === 'payment_required';
}

function isSeatRequiredError(err) {
  if (!err) return false;
  const code = String(err.code || err.error || '').toLowerCase();
  const msg = String(err.message || '').toLowerCase();
  return err.status === 402 || code === 'seat_required' || code === 'contributor_seat_required' || msg.includes('seat_required') || msg.includes('contributor_seat_required');
}

function normalizeRemoteViewOption(raw) {
  if (!raw || typeof raw !== 'object' || raw.enabled !== true) return null;
  const orgId = typeof raw.org_id === 'string' ? raw.org_id.trim() : (typeof raw.orgId === 'string' ? raw.orgId.trim() : '');
  const principal = typeof raw.principal === 'string' ? raw.principal.trim() : '';
  const allowedRepos = Array.isArray(raw.allowed_repos)
    ? raw.allowed_repos.map((r) => String(r || '').trim()).filter(Boolean)
    : (Array.isArray(raw.allowedRepos) ? raw.allowedRepos.map((r) => String(r || '').trim()).filter(Boolean) : []);

  return {
    schemaVersion: 'darkmatter.remote_view.v1',
    enabled: true,
    readOnly: true,
    orgId,
    principal,
    allowedRepos,
  };
}

function classifyRemoteViewError(err) {
  if (!err || typeof err !== 'object') return null;
  const status = Number(err.status || 0);
  const code = String(err.code || err.error || '').toLowerCase();
  if (status === 401 || code === 'missing_token' || code === 'invalid_token' || code === 'token_expired' || code === 'token_revoked') {
    const label = code === 'token_revoked'
      ? 'Remote view token has been revoked.'
      : code === 'token_expired'
        ? 'Remote view token has expired.'
        : 'Remote view requires a valid scoped read-only bearer token.';
    return { status: status || 401, code: code || 'unauthorized', message: label };
  }
  if (status === 403 && (code === 'repository_forbidden' || code === 'tenant_forbidden' || code === 'host_forbidden' || code === 'remote_action_forbidden' || !isSeatRequiredError(err))) {
    const label = code === 'tenant_forbidden'
      ? 'Remote view token is not authorized for the requested organization.'
      : 'Requested repository is outside this remote view token scope.';
    return { status: 403, code: code || 'forbidden', message: label };
  }
  return null;
}

function synthesizeClientEvolution(tasks, knowledge, proofs, workspaces, relations, summary, generatedAt) {
  const neighbors = new Map();
  const edgeCount = new Map();
  const addEdge = (a, b) => {
    if (!a || !b) return;
    if (!neighbors.has(a)) neighbors.set(a, []);
    if (!neighbors.has(b)) neighbors.set(b, []);
    neighbors.get(a).push(b);
    neighbors.get(b).push(a);
    edgeCount.set(a, (edgeCount.get(a) || 0) + 1);
    edgeCount.set(b, (edgeCount.get(b) || 0) + 1);
  };
  for (const r of relations) addEdge(r.from_id, r.to_id);

  const knowledgeById = new Map(knowledge.map((k) => [k.id, k]));
  const proofsByTarget = new Map();
  for (const p of proofs) {
    if (!p.target_ref) continue;
    if (!proofsByTarget.has(p.target_ref)) proofsByTarget.set(p.target_ref, []);
    proofsByTarget.get(p.target_ref).push(p);
  }
  const wsByTask = new Map();
  for (const w of workspaces) {
    if (!w.task_id) continue;
    if (!wsByTask.has(w.task_id)) wsByTask.set(w.task_id, []);
    wsByTask.get(w.task_id).push(w);
  }
  const childrenByParent = new Map();
  for (const t of tasks) {
    if (t.parent_task_id) {
      if (!childrenByParent.has(t.parent_task_id)) childrenByParent.set(t.parent_task_id, []);
      childrenByParent.get(t.parent_task_id).push(t);
    }
  }

  const wells = [];
  const seen = new Set();
  for (const t of tasks) {
    if (wells.length >= 16) break;
    if (t.parent_task_id && tasks.length > 6) continue;
    if (seen.has(t.id)) continue;
    seen.add(t.id);

    const children = childrenByParent.get(t.id) || [];
    const taskIds = [t.id, ...children.map((c) => c.id)];
    const decIds = [];
    const obsIds = [];
    for (const nb of (neighbors.get(t.id) || [])) {
      const k = knowledgeById.get(nb);
      if (k) {
        if (k.kind === 'decision') decIds.push(k.id);
        else if (k.kind === 'observation' || k.kind === 'knowledge') obsIds.push(k.id);
      }
    }
    const taskProofs = proofsByTarget.get(t.id) || [];
    let phase = t.verification_state || 'unverified';
    let hasFailedProof = phase === 'failed' || phase === 'denied' || phase === 'persistence_failed';
    let hasContradictoryProof = phase === 'contradictory';
    let hasStaleProof = phase === 'stale_proof' || phase === 'stale';
    for (const p of taskProofs) {
      if (isNonProofEvidence(p)) continue;
      const ps = String(p.status || '').toLowerCase();
      const pa = String(p.applicability || '').toLowerCase();
      if (ps === 'failed' || ps === 'denied' || ps === 'persistence_failed' || pa === 'synthetic_receipt') hasFailedProof = true;
      else if (ps === 'contradictory' || pa === 'contradictory') hasContradictoryProof = true;
      else if (ps === 'stale' || pa === 'historical_stale_head' || pa === 'custody_retired' || pa.startsWith('mismatched_')) hasStaleProof = true;
    }
    if (hasFailedProof) phase = 'failed';
    else if (hasContradictoryProof) phase = 'contradictory';
    else if (hasStaleProof) phase = 'stale_proof';
    if (phase !== 'verified' && phase !== 'failed' && phase !== 'contradictory' && phase !== 'stale_proof' && (t.status === 'done' || t.status === 'closed')) phase = 'claimed_unverified';
    if (t.status === 'blocked' && phase === 'unverified') phase = 'failed';

    const taskWs = wsByTask.get(t.id) || [];
    let custody = 'unclaimed';
    if (t.lease_state === 'active') custody = 'active_lease';
    else if (t.lease_state === 'stale') custody = 'stale_lease';
    else if (taskWs.some((w) => w.status === 'active')) custody = 'active_lease';
    else if (taskWs.some((w) => w.status === 'retired')) custody = 'retired_custody';

    const activeAgents = taskWs.filter((w) => w.status === 'active' && w.owner).map((w) => w.owner);
    if (activeAgents.length === 0 && t.lease_state === 'active' && t.assigned_to) {
      activeAgents.push(t.assigned_to);
    }

    wells.push({
      id: t.id,
      kind: 'root_task',
      title: t.title,
      status: t.status,
      verification_phase: phase,
      custody_state: custody,
      task_ids: taskIds,
      decision_ids: decIds,
      observation_ids: obsIds,
      proof_ids: taskProofs.map((p) => p.id),
      active_agent_ids: activeAgents,
      workspace_ids: taskWs.map((w) => w.id),
      recorded_edge_count: (edgeCount.get(t.id) || 0) + (t.depends_on ? t.depends_on.length : 0) + (t.blocks ? t.blocks.length : 0),
      child_count: children.length,
      updated_at: t.updated_at || '',
    });
  }

  for (const k of knowledge) {
    if (wells.length >= 20) break;
    if (k.kind !== 'commitment' && k.kind !== 'obligation') continue;
    if (seen.has(k.id)) continue;
    seen.add(k.id);
    wells.push({
      id: k.id,
      kind: k.kind,
      title: k.title,
      status: k.status || 'active',
      verification_phase: 'unverified',
      custody_state: 'unclaimed',
      task_ids: [],
      decision_ids: [],
      observation_ids: [],
      proof_ids: [],
      active_agent_ids: [],
      workspace_ids: [],
      recorded_edge_count: edgeCount.get(k.id) || 0,
      child_count: 0,
      updated_at: k.updated_at || '',
    });
  }

  const attention = [];
  for (const t of tasks) {
    if (t.status === 'blocked') {
      attention.push({
        id: 'att:blocked:' + t.id,
        category: 'blocked_chain',
        governance_state: 'rejected_or_blocked',
        severity: 'high',
        requires_human_action: true,
        autonomous_repair_possible: false,
        title: 'Blocked work item: ' + t.title,
        explanation: 'Task is blocked awaiting dependency resolution or kernel-adjudicated reconciliation.',
        outcome_id: t.id,
        provenance_ids: [t.id, ...(t.depends_on || [])],
        recorded_at: t.updated_at || generatedAt,
      });
    }
  }
  if ((summary.tasks_claimed_done || 0) > 0) {
    const sample = tasks.filter((t) => (t.status === 'done' || t.status === 'closed') && t.verification_state !== 'verified').slice(0, 8).map((t) => t.id);
    attention.push({
      id: 'att:claimed_unverified_gap',
      category: 'claimed_unverified_gap',
      governance_state: 'evidence_pending',
      severity: 'high',
      requires_human_action: true,
      autonomous_repair_possible: true,
      title: `${summary.tasks_claimed_done} completed tasks are claimed-only (unverified)`,
      explanation: 'Completed tasks without passing verification proof are never displayed as verified.',
      outcome_id: sample[0] || '',
      provenance_ids: sample,
      recorded_at: generatedAt,
    });
  }
  if ((summary.tasks_stale_leased || 0) > 0) {
    const sample = tasks.filter((t) => t.lease_state === 'stale').slice(0, 8).map((t) => t.id);
    attention.push({
      id: 'att:stale_leases',
      category: 'stale_lease',
      governance_state: 'autonomous_remediation',
      severity: 'medium',
      requires_human_action: false,
      autonomous_repair_possible: true,
      title: `${summary.tasks_stale_leased} open tasks hold expired leases`,
      explanation: 'Expired leases can be reclaimed autonomously without human escalation.',
      outcome_id: sample[0] || '',
      provenance_ids: sample,
      recorded_at: generatedAt,
    });
  }
  return { wells, attention };
}

function indexObligationEvidence(snapshot) {
  const refs = new Map();
  const claims = new Map();
  const proofEvents = new Map();
  const edges = new Map();
  const reverse = new Map();

  function append(index, key, value) {
    if (typeof key !== 'string' || !key) return;
    if (!index.has(key)) index.set(key, []);
    index.get(key).push(value);
  }

  for (const [kind, records] of [
    ['task', snapshot.tasks], ['workspace', snapshot.workspaces],
    ['knowledge', snapshot.knowledge], ['obligation_evidence', snapshot.proofs],
  ]) {
    for (const data of records) {
      if (!data || typeof data.id !== 'string' || !data.id) continue;
      const ref = { kind: kind === 'knowledge' ? data.kind || kind : kind, data };
      append(refs, data.id, ref);
      if (kind === 'obligation_evidence' && data.kind === 'claim') {
        append(claims, data.id.startsWith('claim:') ? data.id.slice(6) : data.id, ref);
      } else if (kind === 'obligation_evidence' && data.kind === 'proof_event') {
        append(proofEvents, data.target_ref, ref);
      }
    }
  }
  for (const data of snapshot.gravity_wells) {

    if (data?.id && !refs.has(data.id)) append(refs, data.id, { kind: 'gravity_well', data });
  }
  for (const edge of snapshot.relations) {
    if (!edge || !edge.from_id || !edge.to_id) continue;
    append(edges, edge.from_id, { id: edge.to_id, kind: edge.kind, direction: 'to' });
    if (edge.from_id !== edge.to_id) {
      append(edges, edge.to_id, { id: edge.from_id, kind: edge.kind, direction: 'from' });
    }
  }

  for (const capsule of snapshot.evolution_capsules?.items || []) {
    append(refs, capsule.id, { kind: 'evolution_capsule', data: capsule });
    for (const obligation of new Set(capsule.obligation_ids || [])) {
      append(edges, obligation, { id: capsule.id, kind: 'recorded capsule link', direction: 'from' });
    }
  }

  const rows = new Map();
  for (const record of snapshot.knowledge) {
    if (!record || record.kind !== 'obligation' || typeof record.id !== 'string' || !record.id || rows.has(record.id)) continue;
    const declared = record.required_proofs;
    const names = Array.isArray(declared) && declared.length <= 150 &&
      declared.every((ref) => typeof ref === 'string' && ref.trim() && ref.length <= 512)
      ? [...new Set(declared)] : null;

    const requirements = names?.map((name) => {
      const acceptedClaims = claims.get(name) || [];
      const events = proofEvents.get(name) || [];
      const records = [...acceptedClaims, ...events];
      const uniqueRecords = new Map();
      let conflict = false;
      for (const entry of records) {
        if (uniqueRecords.has(entry.data.id)) continue;
        const sameID = refs.get(entry.data.id).filter((ref) => ref.kind === 'obligation_evidence');
        if (sameID.some((ref) => ['kind', 'target_ref', 'recorded_at', 'recorded_status', 'status', 'candidate_sha', 'summary']
          .some((key) => ref.data[key] !== entry.data[key]))) conflict = true;
        uniqueRecords.set(entry.data.id, entry);
      }
      const unique = [...uniqueRecords.values()];
      const claimCount = unique.filter((entry) => entry.data.kind === 'claim').length;
      const eventCount = unique.length - claimCount;
      const ambiguous = conflict || claimCount > 1;
      let label = 'No proof event in this snapshot';
      if (ambiguous) label = 'Ambiguous evidence identity';
      else if (claimCount === 0) label = 'Required reference unresolved in this snapshot';
      else if (eventCount > 0) label = `${eventCount} recorded proof event${eventCount === 1 ? '' : 's'}`;
      return { name, label, hasLinkedProofEvents: !ambiguous && claimCount === 1 && eventCount > 0, records: ambiguous ? [] : unique };
    }) || null;

    const links = [];
    const seen = new Set();
    for (const edge of edges.get(record.id) || []) {
      const key = JSON.stringify([edge.id, edge.kind, edge.direction]);
      if (seen.has(key)) continue;
      seen.add(key);
      const candidates = refs.get(edge.id) || [];
      links.push({ ...edge, ref: candidates.length === 1 ? candidates[0] : null, ambiguous: candidates.length > 1 });
    }
    const ambiguous = refs.get(record.id).filter((entry) => entry.kind === 'obligation').length > 1;
    const row = { record, links: ambiguous ? [] : links, requirements: ambiguous ? null : requirements, ambiguous };
    rows.set(record.id, row);
    for (const ref of [
      ...row.links.map((link) => link.ref).filter(Boolean),
      ...(row.requirements || []).flatMap((requirement) => requirement.records),
    ]) {
      const key = JSON.stringify([ref.kind, ref.data.id]);
      if (!reverse.has(key)) reverse.set(key, new Set());
      reverse.get(key).add(row);
    }
  }
  return { rows, reverse };
}

function isStringList(value) {
  return Array.isArray(value) && value.every((id) => typeof id === 'string');
}

const CAPSULE_CONTRACT_SCHEMA = 'darkmatter.evolution_capsule_contract.v1';
const CAPSULE_LIFECYCLE_STATES = new Set([
  'draft_proposed',
  'observed',
  'evidence_pending',
  'proven',
  'contradicted',
  'stale',
  'superseded',
]);

function isValidCapsuleContract(contract) {
  if (contract === undefined || contract === null) return true;
  return typeof contract === 'object'
    && contract.schema_version === CAPSULE_CONTRACT_SCHEMA
    && typeof contract.capsule_id === 'string'
    && contract.capsule_id.startsWith('capsule:')
    && contract.presentation_only === true
    && contract.governs_acceptance === false
    && CAPSULE_LIFECYCLE_STATES.has(contract.lifecycle_state)
    && Array.isArray(contract.unknown_fields)
    && Array.isArray(contract.label_traces);
}

function isCapsuleProjection(projection) {
  return projection?.schema_version === 'darkmatter.evolution_capsules.v1'
    && (projection.contract_version === undefined || projection.contract_version === CAPSULE_CONTRACT_SCHEMA)
    && isStringList(projection.unclassified_event_ids) && isStringList(projection.unclassified_proof_ids)
    && (projection.ungrouped_files === undefined || isStringList(projection.ungrouped_files))
    && (projection.ungrouped_events === undefined || isStringList(projection.ungrouped_events))
    && (projection.anomalies === undefined || Array.isArray(projection.anomalies))
    && Array.isArray(projection.items) && projection.items.every((capsule) => capsule && typeof capsule.id === 'string'
      && capsule.id.startsWith('capsule:') && isStringList(capsule.task_ids)
      && isValidCapsuleContract(capsule.contract)
      && ['event_ids', 'proof_ids', 'obligation_ids', 'workspace_ids', 'components', 'recorded_captions',
        'grouping_basis', 'affected_behavior', 'contracts', 'files', 'symbols']
        .every((key) => capsule[key] === undefined || isStringList(capsule[key]))
      && ['supporting_anchors', 'caption_claims', 'semantic_anomalies', 'contradictions', 'unknown_effects']
        .every((key) => capsule[key] === undefined || Array.isArray(capsule[key])));
}

const PROSPECTIVE_DELIVERY_SCHEMA = 'darkmatter.prospective_delivery.v1';

const DELIVERY_STATUS_LABELS = Object.freeze({
  no_pr: 'No PR exists',
  plan_only: 'Recorded plan only (unpublished)',
  pr_opened: 'PR opened (aligned)',
  head_changed_after_validation: 'Drift: Head changed after validation',
  base_moved: 'Drift: Base moved',
  pr_superseded: 'Drift: PR superseded',
  scope_drift: 'Drift: Scope diverged from plan',
});

const DELIVERY_STATUS_TONES = Object.freeze({
  no_pr: 'neutral',
  plan_only: 'amber',
  pr_opened: 'ok',
  head_changed_after_validation: 'err',
  base_moved: 'err',
  pr_superseded: 'err',
  scope_drift: 'err',
});

const DRIFT_FLAG_LABELS = Object.freeze({
  head_changed_after_validation: 'Head changed after validation',
  base_moved: 'Base moved',
  pr_superseded: 'PR superseded',
  scope_drift: 'Scope diverged from plan',
  uncommitted_work_omitted: 'Uncommitted work omitted',
});

function isProspectiveDeliveryProjection(projection) {
  if (!projection || typeof projection !== 'object' || Array.isArray(projection)) return false;
  if (projection.schema_version !== PROSPECTIVE_DELIVERY_SCHEMA) return false;
  if (!Object.hasOwn(DELIVERY_STATUS_LABELS, projection.delivery_status)) return false;
  if (!projection.observation || typeof projection.observation !== 'object' || projection.observation.read_only === false) return false;
  if (!isStringList(projection.drift_flags)) return false;
  if (!Array.isArray(projection.capsule_sequence)) return false;
  if (!Array.isArray(projection.remaining_obligations)) return false;
  if (!Array.isArray(projection.required_evidence)) return false;
  if (!Array.isArray(projection.exceptions)) return false;
  if (!projection.unclassified_changes || typeof projection.unclassified_changes !== 'object') return false;
  return true;
}

function isValidCapsuleCaption(caption) {
  if (!caption || typeof caption !== 'object') return false;
  if (caption.schema_version !== CAPSULE_CAPTION_SCHEMA) return false;
  if (typeof caption.short_text !== 'string' || typeof caption.long_text !== 'string') return false;
  const dims = caption.dimensions;
  if (!dims || typeof dims !== 'object') return false;
  for (const key of ['what_is_different', 'why', 'impact', 'current_certainty', 'remaining_work']) {
    if (typeof dims[key] !== 'string') return false;
  }
  const cert = caption.certainty;
  return Boolean(cert && typeof cert === 'object' && Object.hasOwn(EPISTEMIC_CAPTION_TIERS, cert.tier));
}

function shortCaptionRev(rev) {
  const s = String(rev || '').trim();
  if (!s) return 'unavailable';
  return s.length > 12 ? s.slice(0, 12) : s;
}

function neutralizeCaptionClause(text) {
  return String(text || '')
    .replace(/\u2014/g, '-')
    .replace(/\b(fixed|verified|proven|complete|completed)\b/gi, 'recorded');
}

function qualifyCaptionForView(caption, observation, viewIsCurrent) {
  if (!isValidCapsuleCaption(caption)) return null;
  const freshness = String(observation?.freshness || caption.certainty?.freshness || 'disconnected');
  const shouldDowngrade = caption.certainty.tier === 'kernel_proven' && (!viewIsCurrent || freshness !== 'live');
  if (!shouldDowngrade) return caption;

  const rev = shortCaptionRev(observation?.observed_head || caption.certainty.source_revision);
  const reason = !viewIsCurrent
    ? 'view is frozen, replayed, or awaiting a fresh live observation'
    : 'observation freshness is ' + freshness + ' rather than live';
  const nextTier = freshness === 'disconnected' ? 'unobserved' : 'claimed';
  const meta = EPISTEMIC_CAPTION_TIERS[nextTier];
  const dims = {
    what_is_different: neutralizeCaptionClause(caption.dimensions.what_is_different),
    why: neutralizeCaptionClause(caption.dimensions.why),
    impact: neutralizeCaptionClause(caption.dimensions.impact),
    current_certainty: `${meta.label} at rev ${rev} (${freshness} observation): ${reason}`,
    remaining_work: `Obtain fresh live observation and current-candidate proof at rev ${rev}`,
  };
  const downgrades = [...new Set([...(caption.certainty.downgrade_reasons || []), reason])];
  return {
    ...caption,
    short_text: `[${meta.label}] ${dims.what_is_different} | Why: ${dims.why} | Remaining: ${dims.remaining_work} (rev ${rev}, ${freshness})`,
    long_text: [
      'What is different: ' + dims.what_is_different,
      'Why: ' + dims.why,
      'Impact: ' + dims.impact,
      'Current certainty: ' + dims.current_certainty,
      'Remaining work: ' + dims.remaining_work,
    ].join('\n'),
    dimensions: dims,
    certainty: {
      ...caption.certainty,
      tier: nextTier,
      label: meta.label,
      confident_verbs_admitted: false,
      freshness,
      stale_or_mismatched: true,
      downgrade_reasons: downgrades,
    },
  };
}

function synthesizeFallbackCapsuleCaption(capsule, snapshot, observation, viewIsCurrent) {
  const rev = shortCaptionRev(observation?.observed_head || snapshot?.source?.head_commit || snapshot?.source?.head_sha);
  const freshness = String(observation?.freshness || snapshot?.source?.freshness || 'disconnected');
  const tasks = (capsule.task_ids || []).map((id) => snapshot.tasks.find((t) => t.id === id)).filter(Boolean);
  const proofs = (capsule.proof_ids || []).map((id) => snapshot.proofs.find((p) => p.id === id)).filter(Boolean);
  const obligations = (capsule.obligation_ids || []).map((id) => snapshot.knowledge.find((k) => k.id === id && k.kind === 'obligation')).filter(Boolean);
  const failedProofs = proofs.filter((p) => String(p.status || '').toLowerCase() === 'failed');
  const passingProofs = proofs.filter((p) => String(p.status || '').toLowerCase() === 'verified' || String(p.recorded_status || '').toLowerCase() === 'pass');
  const matchedKernelProofs = proofs.filter((p) => {
    const kind = String(p.kind || '').toLowerCase();
    const sha = String(p.candidate_sha || '').trim();
    const head = String(observation?.observed_head || '').trim();
    return (kind === 'task_verification' || kind === 'proof_event')
      && String(p.status || '').toLowerCase() === 'verified'
      && String(p.candidate_applicability || '').toLowerCase() !== 'unknown'
      && sha !== '' && head !== '' && sha.toLowerCase() === head.toLowerCase();
  });

  const contradictions = [];
  if (failedProofs.length > 0 && passingProofs.length > 0) {
    contradictions.push({
      code: 'proof_conflict',
      severity: 'high',
      summary: `Conflicting proof records: ${passingProofs.length} passing and ${failedProofs.length} failing`,
      evidence_ids: [...passingProofs, ...failedProofs].map((p) => p.id),
    });
  } else if (failedProofs.length > 0) {
    contradictions.push({
      code: 'proof_failed',
      severity: 'high',
      summary: `${failedProofs.length} linked proof record(s) reported failure`,
      evidence_ids: failedProofs.map((p) => p.id),
    });
  }
  if ((capsule.recorded_captions?.length || 0) > 1) {
    contradictions.push({
      code: 'caption_conflict',
      severity: 'medium',
      summary: `${capsule.recorded_captions.length} competing recorded intent captions exist for ${capsule.intent_anchor || capsule.id}`,
      evidence_ids: capsule.intent_anchor ? [capsule.intent_anchor] : [],
    });
  }

  const openObls = obligations.filter((o) => !['met', 'satisfied', 'closed', 'waived'].includes(String(o.status || '').toLowerCase()));
  const blockedCount = capsule.blocked_tasks || tasks.filter((t) => t.status === 'blocked').length;
  const doneCount = capsule.completed_tasks || tasks.filter((t) => t.status === 'done').length;
  const closedCount = capsule.closed_tasks || tasks.filter((t) => t.status === 'closed').length;
  const allTerminal = (capsule.task_ids?.length || 0) > 0 && (doneCount + closedCount) >= capsule.task_ids.length;
  const liveOk = viewIsCurrent && freshness === 'live' && !snapshot?.source?.replayed;

  let tier = 'planned';
  if (freshness === 'disconnected') tier = 'unobserved';
  else if (contradictions.length > 0) tier = 'contradicted';
  else if (liveOk && matchedKernelProofs.length > 0 && allTerminal && openObls.length === 0) tier = 'kernel_proven';
  else if (doneCount > 0 || proofs.some((p) => p.kind === 'claim')) tier = 'claimed';
  else if ((capsule.event_ids?.length || 0) > 0 || (capsule.workspace_ids?.length || 0) > 0 || proofs.length > 0 || blockedCount > 0 || closedCount > 0) tier = 'observed';

  const admitConfident = tier === 'kernel_proven';
  const meta = EPISTEMIC_CAPTION_TIERS[tier];
  const scope = capsule.components?.length ? capsule.components.join(', ') : 'unclassified component scope';
  const downgrades = [];
  if (!admitConfident) {
    if (!liveOk) downgrades.push(`observation freshness is ${freshness} rather than live`);
    if (matchedKernelProofs.length === 0) downgrades.push('no current-candidate kernel proof matched observed HEAD');
    if (openObls.length > 0) downgrades.push(`${openObls.length} open obligation(s) remain`);
  }

  const dims = {
    what_is_different: admitConfident
      ? `Verified delta across ${scope}: ${capsule.task_ids.length} task(s) complete with exact current-candidate proof`
      : `Recorded activity across ${scope}: ${capsule.task_ids?.length || 0} task(s), ${capsule.event_ids?.length || 0} event(s), ${capsule.proof_ids?.length || 0} proof record(s)`,
    why: capsule.intent_anchor
      ? (capsule.recorded_captions?.length > 1
        ? `Intent ${capsule.intent_anchor} has ${capsule.recorded_captions.length} competing recorded captions`
        : `Intent ${capsule.intent_anchor}`)
      : 'Unclassified causality (no recorded intent anchor in snapshot)',
    impact: capsule.components?.length
      ? `components: ${capsule.components.join(', ')}`
      : 'Unclassified impact boundary (no recorded component link)',
    current_certainty: admitConfident
      ? `${meta.label} at rev ${rev} (live observation; exact candidate match)`
      : `${meta.label} at rev ${rev} (${freshness} observation): ${downgrades[0] || 'unproven observation'}`,
    remaining_work: admitConfident
      ? `Zero remaining obligations (proven at current candidate rev ${rev})`
      : (blockedCount > 0
        ? `unblock ${blockedCount} task(s); obtain current-candidate proof for rev ${rev}`
        : `obtain current-candidate proof for rev ${rev}`),
  };

  const unclassified = [];
  if (!capsule.components?.length) {
    unclassified.push({
      label: 'unclassified_component_scope',
      summary: 'No component path is recorded on linked tasks; affected module boundary is unclassified',
      record_ids: capsule.task_ids || [],
    });
  }
  if (!capsule.intent_anchor) {
    unclassified.push({
      label: 'unclassified_intent_provenance',
      summary: 'No intent anchor is linked; causality provenance is unclassified',
      record_ids: capsule.task_ids || [],
    });
  }
  const locators = [
    ...tasks.map((t) => ({ id: t.id, kind: 'task', label: t.title || t.id, source_ref: 'task:' + t.id, applicability: t.status || 'unknown' })),
    ...obligations.map((o) => ({ id: o.id, kind: 'obligation', label: o.title || o.id, source_ref: 'obligation:' + o.id, applicability: o.status || 'open' })),
    ...proofs.map((p) => ({ id: p.id, kind: 'proof', label: p.summary || p.id, source_ref: 'proof:' + p.id, revision: shortCaptionRev(p.candidate_sha), applicability: p.status || 'unverified' })),
  ];
  return {
    schema_version: CAPSULE_CAPTION_SCHEMA,
    capsule_id: capsule.id,
    short_text: `[${meta.label}] ${dims.what_is_different} | Why: ${dims.why} | Remaining: ${dims.remaining_work} (rev ${rev}, ${freshness})`,
    long_text: [
      'What is different: ' + dims.what_is_different,
      'Why: ' + dims.why,
      'Impact: ' + dims.impact,
      'Current certainty: ' + dims.current_certainty,
      'Remaining work: ' + dims.remaining_work,
    ].join('\n'),
    dimensions: dims,
    certainty: {
      tier,
      label: meta.label,
      confident_verbs_admitted: admitConfident,
      source_revision: rev,
      freshness,
      observed_at: observation?.observed_at || '',
      candidate_matched: matchedKernelProofs.length > 0,
      stale_or_mismatched: !liveOk || proofs.some((p) => p.candidate_applicability === 'unknown' || (p.candidate_sha && observation?.observed_head && p.candidate_sha.toLowerCase() !== observation.observed_head.toLowerCase())),
      downgrade_reasons: downgrades,
      provenance_note: `repo=${observation?.repository || ''} rev=${rev} freshness=${freshness}`,
    },
    contradictions,
    risks: blockedCount > 0 ? [`${blockedCount} blocked task(s)`] : [],
    unclassified_outcomes: unclassified,
    evidence_locators: locators,
  };
}

function isIntentCoverageProjection(projection) {
  return projection?.schema_version === INTENT_COVERAGE_SCHEMA_VERSION
    && projection.read_only !== false
    && projection.observation && typeof projection.observation === 'object'
    && projection.summary && typeof projection.summary === 'object'
    && projection.graph && typeof projection.graph === 'object'
    && Array.isArray(projection.obligations);
}

function isCockpitOverview(overview) {
  return Boolean(
    overview && typeof overview === 'object' && !Array.isArray(overview)
    && overview.schema_version === COCKPIT_OVERVIEW_SCHEMA_VERSION
    && overview.read_only === true
    && overview.observation && typeof overview.observation === 'object'
    && overview.objectives_panel && typeof overview.objectives_panel === 'object'
    && overview.agents_panel && typeof overview.agents_panel === 'object'
    && overview.change_rollup_panel && typeof overview.change_rollup_panel === 'object'
    && overview.validation_pipeline_panel && typeof overview.validation_pipeline_panel === 'object'
    && overview.pr_readiness_panel && typeof overview.pr_readiness_panel === 'object'
  );
}

function isEvolutionMapProjection(projection) {
  if (!projection || typeof projection !== 'object') return false;
  if (projection.schema_version !== EVOLUTION_MAP_SCHEMA_VERSION) return false;
  if (projection.read_only === false) return false;
  if (!Array.isArray(projection.capsules) || !Array.isArray(projection.nodes) || !Array.isArray(projection.edges)) {
    return false;
  }
  const validFactAnchor = (item) => {
    if (!item || typeof item !== 'object' || typeof item.id !== 'string') return false;
    if (item.asserted_as_fact === true) {
      return isStringList(item.source_anchors) && item.source_anchors.length > 0
        && ['direct_source', 'recorded_governance', 'observed_receipt'].includes(item.provenance_kind);
    }
    return true;
  };
  return projection.nodes.every(validFactAnchor) && projection.edges.every(validFactAnchor);
}

function normalizeSnapshot(raw) {
  const schemaVersion = raw?.schema_version ?? '';
  if (schemaVersion !== '' && schemaVersion !== SNAPSHOT_SCHEMA_VERSION) {
    raw = { source: { notice: 'Unsupported snapshot schema version. Expected ' + SNAPSHOT_SCHEMA_VERSION + '.' } };
  }
  const src = (raw && typeof raw === 'object' && raw.source) ? raw.source : {};
  const tasks = Array.isArray(raw && raw.tasks) ? raw.tasks : [];
  const events = Array.isArray(raw && raw.events) ? raw.events : [];
  const agents = Array.isArray(raw && raw.agents) ? raw.agents : [];
  const workspaces = Array.isArray(raw && raw.workspaces) ? raw.workspaces : [];
  const proofs = Array.isArray(raw && raw.proofs) ? raw.proofs : [];
  const knowledge = Array.isArray(raw && raw.knowledge) ? raw.knowledge : [];
  const relations = Array.isArray(raw && raw.relations) ? raw.relations : [];
  const doneTasks = tasks.filter((t) => t.status === 'done' || t.status === 'closed');
  const rawSummary = (raw && typeof raw === 'object' && raw.summary) ? raw.summary : {};
  const nonProofRecords = proofs.filter((p) => isNonProofEvidence(p));
  const independentProofs = proofs.filter((p) => !isNonProofEvidence(p));
  const applicableProofs = independentProofs.filter((p) => Boolean(p.candidate_sha) && p.applicability !== 'unknown_binding' && p.candidate_applicability !== 'unknown');
  const currentVerifiedProofs = applicableProofs.filter((p) => p.canonical_bound === true && p.status === 'verified' && p.applicability === 'current_verified');
  const contradictoryProofs = independentProofs.filter((p) => p.status === 'contradictory' || p.applicability === 'contradictory' || p.disposition === 'contradictory');
  const failedProofs = independentProofs.filter((p) => ['failed', 'denied', 'persistence_failed'].includes(String(p.status || '').toLowerCase()) || p.applicability === 'synthetic_receipt');
  const staleProofs = independentProofs.filter((p) => p.status === 'stale' || p.applicability === 'historical_stale_head' || p.applicability === 'custody_retired' || String(p.applicability || '').startsWith('mismatched_'));
  const summary = {
    tasks_total: rawSummary.tasks_total ?? tasks.length,
    tasks_open: rawSummary.tasks_open ?? tasks.filter((t) => t.status === 'open').length,
    tasks_in_progress: rawSummary.tasks_in_progress ?? tasks.filter((t) => t.status === 'in_progress').length,
    tasks_blocked: rawSummary.tasks_blocked ?? tasks.filter((t) => t.status === 'blocked').length,
    tasks_done: rawSummary.tasks_done ?? doneTasks.length,
    tasks_verified_done: rawSummary.tasks_verified_done ?? doneTasks.filter((t) => t.verification_state === 'verified').length,
    tasks_claimed_done: rawSummary.tasks_claimed_done ?? doneTasks.filter((t) => t.verification_state !== 'verified').length,
    tasks_active_leased: rawSummary.tasks_active_leased ?? tasks.filter((t) => t.lease_state === 'active').length,
    tasks_stale_leased: rawSummary.tasks_stale_leased ?? tasks.filter((t) => t.lease_state === 'stale').length,
    active_agents: rawSummary.active_agents ?? agents.filter((a) => a.status === 'active').length,
    active_workspaces: rawSummary.active_workspaces ?? workspaces.filter((w) => w.status === 'active').length,
    proof_count: rawSummary.proof_count ?? proofs.length,
    proofs_applicable_count: rawSummary.proofs_applicable_count ?? applicableProofs.length,
    proofs_current_verified_count: rawSummary.proofs_current_verified_count ?? currentVerifiedProofs.length,
    proofs_stale_count: rawSummary.proofs_stale_count ?? staleProofs.length,
    proofs_failed_count: rawSummary.proofs_failed_count ?? failedProofs.length,
    proofs_contradictory_count: rawSummary.proofs_contradictory_count ?? contradictoryProofs.length,
    proofs_unknown_binding_count: rawSummary.proofs_unknown_binding_count ?? (independentProofs.length - applicableProofs.length),
    proofs_non_proof_records_count: rawSummary.proofs_non_proof_records_count ?? nonProofRecords.length,
    knowledge_count: rawSummary.knowledge_count ?? knowledge.length,
    event_count: rawSummary.event_count ?? events.length,
    event_count_is_lower_bound: rawSummary.event_count_is_lower_bound === true,
    milestones_count: rawSummary.milestones_count ?? events.filter((e) => !e.tier || e.tier === 'milestone').length,
    activity_buckets: Array.isArray(rawSummary.activity_buckets) ? rawSummary.activity_buckets : [],
  };
  const generatedAt = (raw && raw.generated_at) || (src.replayed === true ? '' : new Date().toISOString());
  const declaredCapsules = raw?.evolution_capsules;
  const scope = declaredCapsules?.observation;
  const checkoutId = typeof src.checkout_id === 'string' ? src.checkout_id : '';
  const expectedFreshness = src.replayed ? (src.captured_freshness || src.freshness) : src.freshness;
  const expectedHead = src.head_commit || src.head_sha || '';
  const capsules = isCapsuleProjection(declaredCapsules) && scope
    && typeof scope.observed_at === 'string' && scope.repository === src.repository
    && (scope.checkout_id ?? '') === checkoutId
    && scope.watermark === src.watermark && scope.observed_at === raw.generated_at
    && scope.freshness === expectedFreshness && (scope.observed_head || '') === expectedHead
    ? declaredCapsules : null;
  const declaredDelivery = raw?.prospective_delivery;
  const delScope = declaredDelivery?.observation;
  const prospectiveDelivery = isProspectiveDeliveryProjection(declaredDelivery) && delScope
    && typeof delScope.observed_at === 'string' && delScope.repository === src.repository
    && (delScope.checkout_id ?? '') === checkoutId
    && delScope.watermark === src.watermark && delScope.observed_at === raw.generated_at
    && delScope.freshness === expectedFreshness && (delScope.observed_head || '') === expectedHead
    ? declaredDelivery : null;
  const declaredEvoMap = raw?.evolution_map;
  const evoMapScope = declaredEvoMap?.observation;
  const evolutionMap = isEvolutionMapProjection(declaredEvoMap) && evoMapScope
    && typeof evoMapScope.observed_at === 'string' && evoMapScope.repository === src.repository
    && (evoMapScope.checkout_id ?? '') === checkoutId
    && evoMapScope.watermark === src.watermark && evoMapScope.observed_at === raw.generated_at
    && evoMapScope.freshness === (src.replayed ? (src.captured_freshness || src.freshness) : src.freshness)
    && (evoMapScope.observed_head || '') === (src.head_commit || src.head_sha || '')
    ? declaredEvoMap : null;

  let windowBounds = raw && raw.window && typeof raw.window === 'object' ? raw.window : null;
  if (!windowBounds) {
    const seqs = events.map((e) => Number(e.seq || 0)).filter((n) => n > 0);
    windowBounds = {
      observed_events: events.length,
      total_events: Math.max(events.length, summary.event_count || 0),
      total_events_is_lower_bound: summary.event_count_is_lower_bound,
      min_seq: seqs.length ? Math.min(...seqs) : 0,
      max_seq: seqs.length ? Math.max(...seqs) : 0,
      bounded: summary.event_count_is_lower_bound || (summary.event_count || 0) > events.length,
    };
  }

  let gravityWells = Array.isArray(raw && raw.gravity_wells) ? raw.gravity_wells : null;
  let attention = Array.isArray(raw && raw.attention) ? raw.attention : null;
  if (gravityWells === null || attention === null) {
    const synth = synthesizeClientEvolution(tasks, knowledge, proofs, workspaces, relations, summary, generatedAt);
    if (gravityWells === null) gravityWells = synth.wells;
    if (attention === null) attention = synth.attention;
  }

  const declaredCockpit = raw?.cockpit_overview;
  const cockpitObs = declaredCockpit?.observation;
  const expectedCockpitFreshness = src.replayed ? (src.captured_freshness || src.freshness) : src.freshness;
  const cockpitOverview = isCockpitOverview(declaredCockpit) && cockpitObs
    && (!src.repository || !cockpitObs.repository || cockpitObs.repository === src.repository)
    && ((cockpitObs.checkout_id ?? '') === checkoutId || !checkoutId || !cockpitObs.checkout_id)
    && (!src.watermark || !cockpitObs.watermark || cockpitObs.watermark === src.watermark)
    && (!expectedCockpitFreshness || !cockpitObs.freshness || cockpitObs.freshness === expectedCockpitFreshness)
    ? declaredCockpit : null;

  return {
    schema_version: SNAPSHOT_SCHEMA_VERSION,
    generated_at: generatedAt,
    event_coverage: raw && raw.event_coverage && typeof raw.event_coverage === 'object' ? raw.event_coverage : null,
    source: {
      mode: src.mode || 'disconnected',
      repository: src.repository || 'unconnected',
      checkout_id: checkoutId,
      branch: src.branch || '',
      head_sha: src.head_sha || '',
      local_state: src.local_state || '',
      discovery: normalizeDiscoveryReport(src.discovery),
      fixture_baseline: src.mode === 'fixture' && typeof src.fixture_baseline?.ref === 'string'
        && typeof src.fixture_baseline.commit === 'string' && FULL_GIT_OBJECT_ID.test(src.fixture_baseline.commit) ? src.fixture_baseline : null,
      head_commit: src.head_commit || '',
      last_projected_revision_sha: typeof src.last_projected_revision_sha === 'string' ? src.last_projected_revision_sha : '',
      publication_status: typeof src.publication_status === 'string' ? src.publication_status : '',
      pagination: src.pagination && typeof src.pagination === 'object' ? {
        loaded_count: typeof src.pagination.loaded_count === 'number' && Number.isFinite(src.pagination.loaded_count) ? src.pagination.loaded_count : null,
        total_count: typeof src.pagination.total_count === 'number' && Number.isFinite(src.pagination.total_count) ? src.pagination.total_count : null,
        has_more: Boolean(src.pagination.has_more),
        next_cursor: typeof src.pagination.next_cursor === 'string' ? src.pagination.next_cursor : '',
      } : null,
      freshness: src.replayed === true && src.freshness === 'live' ? 'stale' : (src.freshness || 'disconnected'),
      replayed: src.replayed === true,
      captured_freshness: src.captured_freshness || '',
      watermark: src.watermark || '0',
      read_only: src.read_only !== false,
      notice: src.notice || '',
      viewer_role: src.viewer_role || '',
    },
    summary,
    reported_completion: {
      tasks_done: rawSummary.tasks_done,
      tasks_verified_done: rawSummary.tasks_verified_done,
      tasks_claimed_done: rawSummary.tasks_claimed_done,
    },
    window: windowBounds,
    tasks,
    events,
    agents,
    workspaces,
    proofs,
    knowledge,
    relations,
    gravity_wells: gravityWells,
    attention,
    evolution_capsules: capsules,
    validation_constellation: normalizeConstellationPayload(raw && raw.validation_constellation),
    prospective_delivery: prospectiveDelivery,
    intent_coverage: isIntentCoverageProjection(raw?.intent_coverage) ? raw.intent_coverage : null,
    cockpit_overview: cockpitOverview,
    evolution_map: evolutionMap,
  };
}

function normalizeConstellationPayload(raw) {
  if (!raw || typeof raw !== 'object') return null;
  if (raw.schema_version !== CONSTELLATION_SCHEMA_VERSION || raw.read_only !== true) return null;
  return {
    schema_version: CONSTELLATION_SCHEMA_VERSION,
    generated_at: typeof raw.generated_at === 'string' ? raw.generated_at : '',
    read_only: true,
    repository: typeof raw.repository === 'string' ? raw.repository : '',
    checkout_id: typeof raw.checkout_id === 'string' ? raw.checkout_id : '',
    branch: typeof raw.branch === 'string' ? raw.branch : '',
    observed_head_sha: typeof raw.observed_head_sha === 'string' ? raw.observed_head_sha : '',
    source_mode: typeof raw.source_mode === 'string' ? raw.source_mode : '',
    source_freshness: typeof raw.source_freshness === 'string' ? raw.source_freshness : '',
    watermark: typeof raw.watermark === 'string' ? raw.watermark : '',
    summary: raw.summary && typeof raw.summary === 'object' ? raw.summary : {},
    groups: Array.isArray(raw.groups) ? raw.groups : [],
    bindings: Array.isArray(raw.bindings) ? raw.bindings : [],
    separated: raw.separated && typeof raw.separated === 'object' ? raw.separated : {},
    contradictions: Array.isArray(raw.contradictions) ? raw.contradictions : [],
    disclosures: Array.isArray(raw.disclosures) ? raw.disclosures : [],
  };
}

function freezeObservation(value) {
  if (value && typeof value === 'object') {
    Object.freeze(value);
    for (const child of Object.values(value)) freezeObservation(child);
  }
  return value;
}

const MANIFOLD_MATRIX_PAGE_SIZE = 20;
const MANIFOLD_NETWORK_NODE_LIMIT = 96;
const MANIFOLD_LINEAGE_PAGE_SIZE = 10;

function correspondenceLabel(kind) {
  const labels = {
    relocation: 'Relocation',
    split_1_to_n: 'Split',
    merge_n_to_1: 'Merge',
    same_path_responsibility_shift: 'Responsibility shift',
    ambiguous: 'Unresolved correspondence',
  };
  return Object.hasOwn(labels, kind) ? labels[kind] : formatFieldLabel(kind || 'correspondence');
}

function hasNetworkPosition(component) {
  const position = component.network_position;
  return position && Number.isFinite(position.x) && Number.isFinite(position.y) && Number.isFinite(position.rank);
}

function networkManifoldComponents(components, layer, matching, focus, selected) {
  const scope = components.filter((component) => hasNetworkPosition(component)
    && (!layer || component.layer === layer) && (!matching || matching.has(component.id)));
  scope.sort((a, b) => Number(b.id === selected) - Number(a.id === selected)
    || Number(focus.has(b.id)) - Number(focus.has(a.id))
    || a.network_position.rank - b.network_position.rank || compareRelationshipText(a.id, b.id));
  const visible = scope.slice(0, MANIFOLD_NETWORK_NODE_LIMIT).map((component) => {
    const { x, y } = component.network_position;
    return { ...component, x, y, w: 162, h: 76, centroid_x: x + 81, centroid_y: y + 38 };
  });
  return { visible, scopedCount: scope.length };
}

function compareRelationshipText(a, b) {
  return a < b ? -1 : a > b ? 1 : 0;
}

function manifoldRelationships(projection) {
  const components = new Map(projection.components
    .filter((component) => component.present_at_rev !== false && component.status_at_rev !== 'removed' && component.status_at_rev !== 'ghost')
    .map((component) => [component.id, component]));
  const available = Array.isArray(projection.edges) && projection.relationship_extraction?.available !== false;
  const edges = [];
  const bySource = new Map();
  let unresolved = 0;
  let unrecorded = 0;
  for (const edge of available ? projection.edges : []) {
    if (edge?.recorded !== true) {
      unrecorded += 1;
      continue;
    }
    if (!components.has(edge.from) || !components.has(edge.to)) {
      unresolved += 1;
      continue;
    }
    edges.push(edge);
    if (!bySource.has(edge.from)) bySource.set(edge.from, new Map());
    const targets = bySource.get(edge.from);
    if (!targets.has(edge.to)) targets.set(edge.to, []);
    targets.get(edge.to).push(edge);
  }
  return { components, available, edges, bySource, unresolved, unrecorded };
}

function sortedManifoldEdges(edges) {
  return edges.slice().sort((a, b) => (b.evidence_count || 0) - (a.evidence_count || 0)
    || compareRelationshipText(a.from, b.from) || compareRelationshipText(a.to, b.to)
    || compareRelationshipText(a.kind, b.kind));
}

function manifoldSpine(edges, limit) {
  const ranked = sortedManifoldEdges(edges);
  const parents = new Map();
  const selected = new Set();
  function root(id) {
    if (!parents.has(id)) parents.set(id, id);
    while (parents.get(id) !== id) {
      parents.set(id, parents.get(parents.get(id)));
      id = parents.get(id);
    }
    return id;
  }
  for (const edge of ranked) {
    const from = root(edge.from);
    const to = root(edge.to);
    if (from === to) continue;
    parents.set(from, to);
    selected.add(edge);
    if (selected.size === limit) return [...selected];
  }
  for (const edge of ranked) {
    selected.add(edge);
    if (selected.size === limit) break;
  }
  return [...selected];
}

function recordedReturnPath(graph, from, to) {
  const queue = [to];
  const predecessor = new Map([[to, null]]);
  for (let i = 0; i < queue.length; i++) {
    const current = queue[i];
    if (current === from) {
      const path = [];
      for (let cursor = current; cursor !== null; cursor = predecessor.get(cursor)) path.push(cursor);
      return path.reverse();
    }
    for (const next of graph.bySource.get(current)?.keys() || []) {
      if (!predecessor.has(next)) {
        predecessor.set(next, current);
        queue.push(next);
      }
    }
  }
  return [];
}

function relationshipCoverageLabel(projection, graph) {
  if (!graph.available) return 'Recorded relationship extraction unavailable';
  const extraction = projection.relationship_extraction;
  if (!extraction) return 'Static extraction coverage unavailable';
  if (extraction.eligible_files === 0 && extraction.oversize_files === 0) return 'No files eligible for static relationship extraction';
  const notes = [`${extraction.examined_files} of ${extraction.eligible_files} eligible files examined`];
  if (extraction.selected_files < extraction.eligible_files) notes.push(`${extraction.eligible_files - extraction.selected_files} beyond scan limit`);
  if (extraction.examined_files < extraction.selected_files) notes.push(`${extraction.selected_files - extraction.examined_files} selected files unavailable`);
  if (extraction.oversize_files) notes.push(`${extraction.oversize_files} over size limit`);
  if (extraction.excluded_files) notes.push(`${extraction.excluded_files} outside scan`);
  if (extraction.recorded_edges > graph.edges.length + graph.unresolved) {
    notes.push(`${extraction.recorded_edges} edges in full revision extraction`);
  }
  return notes.join(' · ');
}

function readSavedPreference(win, key) {
  try {
    const store = win && win.localStorage;
    if (!store || typeof store.getItem !== 'function') return '';
    const value = store.getItem(key);
    return typeof value === 'string' ? value : '';
  } catch (_) {
    return '';
  }
}

function writeSavedPreference(win, key, value) {
  try {
    const store = win && win.localStorage;
    if (!store || typeof store.setItem !== 'function') return;
    store.setItem(key, String(value));
  } catch (_) {

  }
}

function resolveInitialTheme(optTheme, win) {
  if (optTheme === 'light' || optTheme === 'dark') return optTheme;
  const saved = readSavedPreference(win, THEME_STORAGE_KEY);
  if (saved === 'light' || saved === 'dark') return saved;
  if (win && typeof win.matchMedia === 'function') {
    try {
      return win.matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark';
    } catch (_) {
      return 'dark';
    }
  }
  return 'dark';
}

function resolveInitialDensity(optDensity, win) {
  if (optDensity === 'compact' || optDensity === 'comfortable') return optDensity;
  const saved = readSavedPreference(win, DENSITY_STORAGE_KEY);
  if (saved === 'compact' || saved === 'comfortable') return saved;
  return 'comfortable';
}

function resolveInitialReducedMotion(optReducedMotion, win) {
  if (typeof optReducedMotion === 'boolean') return optReducedMotion;
  if (win && typeof win.matchMedia === 'function') {
    try {
      return Boolean(win.matchMedia('(prefers-reduced-motion: reduce)').matches);
    } catch (_) {
      return false;
    }
  }
  return false;
}

function formatFieldLabel(key) {
  return String(key || '')
    .replace(/_/g, ' ')
    .replace(/\b\w/g, (c) => c.toUpperCase());
}
























export const ACTIVITY_KINDS = [
  { id: 'all', label: 'All Kinds' },
  { id: 'objective', label: 'Objectives' },
  { id: 'custody', label: 'Custody' },
  { id: 'handoff', label: 'Handoffs' },
  { id: 'consultation', label: 'Consultations' },
  { id: 'blocked_transition', label: 'Blocked' },
  { id: 'validation', label: 'Validation' },
  { id: 'action_ledger', label: 'Action Ledger' },
  { id: 'heartbeat', label: 'Heartbeats' },
  { id: 'system', label: 'System' },
];

export const ACTIVITY_WINDOWS = [
  { id: '', label: 'All time' },
  { id: '15m', label: '15m' },
  { id: '1h', label: '1h' },
  { id: '6h', label: '6h' },
  { id: '24h', label: '24h' },
  { id: '7d', label: '7d' },
];

const ANOMALY_LABELS = {
  sequence_gap_before: 'Sequence gap',
  duplicate_event: 'Duplicate event',
  duplicate_position: 'Duplicate position',
  out_of_order_delivery: 'Out-of-order delivery',
  delayed_result: 'Delayed result',
  interrupted_process: 'Interrupted process',
  admission_without_effect: 'Admitted without confirmed effect',
  effect_outcome_unknown: 'Effect outcome unknown',
};

function activityEventCanonicalKey(ev) {
  if (!ev || typeof ev !== 'object') return '';
  if (typeof ev.event_identity === 'string' && ev.event_identity.trim()) return ev.event_identity.trim();
  const origin = String(ev.origin || 'events');
  const stream = String(ev.stream || '');
  const seq = Number(ev.seq || 0);
  const rec = String(ev.record_id || ev.event_id || '');
  return `${origin}:${stream}:${seq}:${rec}`;
}

function activityTimestampMs(ev) {
  const raw = ev && (ev.recorded_at || ev.ts);
  if (typeof raw !== 'string' || !raw.trim()) return 0;
  const ms = Date.parse(raw);
  return Number.isFinite(ms) ? ms : 0;
}





export function mergeActivityEvents(existing, incoming) {
  const byKey = new Map();
  for (const list of [existing, incoming]) {
    if (!Array.isArray(list)) continue;
    for (const ev of list) {
      if (!ev || typeof ev !== 'object') continue;
      const key = activityEventCanonicalKey(ev);
      if (!key) continue;
      const prior = byKey.get(key);
      if (!prior) {
        byKey.set(key, ev);
      } else {
        const mergedAnomalies = Array.from(new Set([
          ...(Array.isArray(prior.anomalies) ? prior.anomalies : []),
          ...(Array.isArray(ev.anomalies) ? ev.anomalies : []),
        ])).sort();
        byKey.set(key, {
          ...prior,
          ...ev,
          event_identity: ev.event_identity || prior.event_identity || key,
          anomalies: mergedAnomalies,
        });
      }
    }
  }
  const merged = Array.from(byKey.values());
  merged.sort((a, b) => {
    const ta = activityTimestampMs(a);
    const tb = activityTimestampMs(b);
    if (ta !== tb) return tb - ta;
    const sa = Number(a.seq || 0);
    const sb = Number(b.seq || 0);
    if (sa !== sb) return sb - sa;
    const ka = activityEventCanonicalKey(a);
    const kb = activityEventCanonicalKey(b);
    return kb.localeCompare(ka);
  });
  return merged;
}

function inferSnapshotActivityKind(ev) {
  const et = String(ev?.kind || ev?.event_type || '').toLowerCase();
  const st = String(ev?.stream || '').toLowerCase();
  if (ev?.action_ledger || et.startsWith('action.') || et.startsWith('tool.') || st === 'action_ledger') return 'action_ledger';
  if (et.includes('heartbeat') || ev?.tier === 'heartbeat') return 'heartbeat';
  if (et.includes('handoff') || et.includes('reassign') || et.includes('reclaim') || et.includes('supersed')) return 'handoff';
  if (et.includes('blocked') || et.includes('unblock') || et.includes('stall')) return 'blocked_transition';
  if (st === 'proof' || et.startsWith('proof.') || et.includes('validat') || et.includes('verif')) return 'validation';
  if (st === 'governance' || st === 'knowledge' || et.includes('consult') || et.includes('decision') || et.includes('obligation')) return 'consultation';
  if (st === 'workspace_lifecycle' || et.includes('lease') || et.includes('custody') || et.includes('worktree')) return 'custody';
  if (ev?.tier === 'system' || st === 'broker') return 'system';
  return 'objective';
}

function deriveActivityFromSnapshot(snap) {
  const source = snap?.source || {};
  const sourceId = `src:snapshot:${source.repository || 'unconnected'}:${source.checkout_id || 'default'}`;
  const tasksById = new Map((snap?.tasks || []).map((t) => [t.id, t]));
  const wsByOwner = new Map();
  for (const w of (snap?.workspaces || [])) {
    if (w && w.owner && w.record_kind !== 'session') {
      if (!wsByOwner.has(w.owner) || w.status === 'active') wsByOwner.set(w.owner, w);
    }
  }
  const objectives = [];
  const seenAgents = new Set();
  for (const ag of (snap?.agents || [])) {
    if (!ag || !ag.agent_id || seenAgents.has(ag.agent_id)) continue;
    seenAgents.add(ag.agent_id);
    const task = ag.current_task_id ? tasksById.get(ag.current_task_id) : null;
    const ws = wsByOwner.get(ag.agent_id) || null;
    const title = String(task?.title || ag.current_task_title || '').trim();
    const hasObjective = Boolean(title);
    const observedFacts = [];
    if (hasObjective) {
      observedFacts.push({
        category: 'recorded_objective',
        statement: `Task ${task?.id || ag.current_task_id || ''}: ${title}`,
        provenance_ref: `task:${task?.id || ag.current_task_id || ''}`,
        recorded_at: task?.updated_at || ag.last_seen_at || '',
      });
    }
    if (ws) {
      observedFacts.push({
        category: 'worktree_custody',
        statement: `Worktree ${ws.id} on branch ${ws.branch || ag.workspace_branch || 'unknown'} (${ws.custody_state || ws.status || 'unknown'})`,
        provenance_ref: `workspace:${ws.id}`,
        recorded_at: ws.updated_at || '',
      });
    }
    objectives.push({
      agent_id: ag.agent_id,
      source_identity: sourceId,
      presence_status: ag.status || 'unknown',
      trust_level: ag.trust_level || '',
      objective_status: hasObjective ? 'recorded' : 'unknown',
      objective: hasObjective ? title : 'unknown',
      objective_task_id: hasObjective ? (task?.id || ag.current_task_id || '') : '',
      intent_anchor: task?.intent_anchor || '',
      task_status: task?.status || (hasObjective ? 'in_progress' : 'unknown'),
      verification_state: task?.verification_state || '',
      custody_state: ws?.custody_state || (task?.lease_state === 'active' ? 'active_lease' : task?.lease_state === 'stale' ? 'stale_lease' : 'unclaimed'),
      worktree_id: ws?.id || '',
      workspace_branch: ws?.branch || ag.workspace_branch || '',
      last_seen_at: ag.last_seen_at || '',
      observed_facts: observedFacts,
      hypotheses: [],
      provenance_refs: [`agent:${ag.agent_id}`, ...(hasObjective ? [`task:${task?.id || ag.current_task_id}`] : [])],
      epistemic_notice: hasObjective
        ? 'Objective observed from recorded Decapod task; internal agent thought is not observed.'
        : 'No explicit task or objective is recorded for this agent; internal thought is not observable.',
    });
  }
  const events = mergeActivityEvents([], (snap?.events || []).map((ev) => ({
    event_identity: ev.event_identity || `evid:snap:${ev.stream || 'events'}:${ev.seq || 0}:${ev.event_id || ''}`,
    source_identity: sourceId,
    origin: 'events',
    record_id: ev.event_id || '',
    stream: ev.stream || '',
    seq: Number(ev.seq || 0),
    recorded_at: ev.ts || '',
    activity_kind: inferSnapshotActivityKind(ev),
    event_type: ev.kind || 'event',
    tier: ev.tier || 'milestone',
    actor: ev.actor || 'decapod',
    target_agent: '',
    task_id: ev.task_id || '',
    summary: ev.summary || ev.kind || '',
    fact_class: 'observed_fact',
    observed_facts: ev.summary ? [ev.summary] : [],
    hypotheses: [],
    provenance_refs: ev.event_id ? [`events:${ev.event_id}`] : [],
    action_ledger: ev.action_ledger || null,
    anomalies: Array.isArray(ev.anomalies) ? ev.anomalies : [],

    event_id: ev.event_id || '',
    kind: ev.kind || 'event',
    ts: ev.ts || '',
  })));
  return {
    schema_version: 'darkmatter.live_activity.v1',
    generated_at: snap?.generated_at || '',
    read_only: true,
    source: {
      source_identity: sourceId,
      mode: source.mode || 'disconnected',
      repository: source.repository || '',
      freshness: source.freshness || 'disconnected',
      watermark: source.watermark || '',
      read_only: true,
    },
    window: {
      frozen: false,
      limit: events.length || 50,
      total_matched: events.length,
      returned: events.length,
      has_more: false,
      bounded: Boolean(snap?.window?.bounded),
      next_cursor: '',
      resume_cursor: '',
      snapshot_digest: '',
    },
    dimensions: {
      activity_events: events.length,
      active_agents: objectives.filter((o) => o.presence_status === 'active').length,
      unknown_objective_agents: objectives.filter((o) => o.objective_status === 'unknown').length,
      completed_tasks: Number(snap?.summary?.tasks_done || 0),
      verified_tasks: Number(snap?.summary?.tasks_verified_done || 0),
      claimed_unverified_tasks: Number(snap?.summary?.tasks_claimed_done || 0),
      failed_proofs: (snap?.proofs || []).filter((p) => p.status === 'failed').length,
      human_attention_count: Number(snap?.summary?.tasks_blocked || 0),
      action_unknown_outcomes: events.filter((e) => e.action_ledger?.effect_outcome === 'unknown').length,
      action_denied_count: events.filter((e) => e.action_ledger?.effect_outcome === 'denied').length,
      action_completed_count: events.filter((e) => e.action_ledger?.effect_outcome === 'completed').length,
    },
    objectives,
    signals: [],
    events,
  };
}

export const WORK_INSPECTION_SCHEMA = 'darkmatter.work_inspection.v1';
export const WORK_INTERVENTION_CATEGORIES = Object.freeze([
  'required_authority',
  'required_clarification',
  'avoidable_repair',
  'unknown_cause',
]);

function parseIsoMs(raw) {
  if (typeof raw !== 'string' || !raw.trim()) return null;
  const ms = Date.parse(raw);
  return Number.isFinite(ms) ? ms : null;
}

function formatMeasuredDuration(ms) {
  if (!Number.isFinite(ms) || ms < 0) return 'unknown';
  if (ms < 1000) return `${Math.round(ms)}ms`;
  const sec = ms / 1000;
  if (sec < 60) return `${sec.toFixed(sec < 10 ? 1 : 0)}s`;
  const min = sec / 60;
  if (min < 60) return `${min.toFixed(1)}m`;
  return `${(min / 60).toFixed(1)}h`;
}

function classifyHumanInterventionEvent(ev) {
  const kind = String(ev?.kind || ev?.event_type || '').toLowerCase();
  const payload = (ev && typeof ev.payload === 'object' && ev.payload !== null) ? ev.payload : {};
  const cause = String(
    payload.intervention_cause
    || payload.cause
    || payload.classification
    || ev?.intervention_cause
    || ''
  ).toLowerCase().trim();

  if (cause === 'required_authority' || cause === 'authority' || cause === 'approval' || cause === 'permission'
    || kind.includes('authority.grant') || kind.includes('approval.grant') || kind.includes('human.authority')) {
    return 'required_authority';
  }
  if (cause === 'required_clarification' || cause === 'clarification' || cause === 'ambiguity'
    || kind.includes('clarification') || kind.includes('human.clarify')) {
    return 'required_clarification';
  }
  if (cause === 'avoidable_repair' || cause === 'repeated_instruction' || cause === 'operator_repair' || cause === 'manual_rescue' || cause === 'unneeded_instruction'
    || kind.includes('avoidable_repair') || kind.includes('repeated_instruction') || kind.includes('operator.repair') || kind.includes('human.repair') || kind.includes('human.rescue')) {
    return 'avoidable_repair';
  }
  if (cause === 'unknown' || cause === 'unknown_cause' || cause === ''
    || kind.includes('human.intervention') || kind.includes('operator.intervention') || kind.includes('intervention')) {
    return 'unknown_cause';
  }
  return null;
}

function isHumanInterventionEvent(ev) {
  const kind = String(ev?.kind || ev?.event_type || '').toLowerCase();
  const payload = (ev && typeof ev.payload === 'object' && ev.payload !== null) ? ev.payload : {};
  if (payload.intervention === true || payload.human_intervention === true) return true;
  if (typeof payload.intervention_cause === 'string' && payload.intervention_cause.trim() !== '') return true;
  return kind.includes('human.') || kind.includes('operator.') || kind.includes('intervention') || kind.includes('authority.grant') || kind.includes('approval.grant') || kind.includes('clarification');
}

function isProofApplicableAndCurrent(proof, headSha) {
  if (!proof || typeof proof !== 'object') return false;
  if (proof.revoked === true || isNonProofEvidence(proof)) return false;
  const st = String(proof.status || '').trim().toLowerCase();
  const recSt = String(proof.recorded_status || '').trim().toLowerCase();
  const app = String(proof.applicability || '').trim().toLowerCase();
  const fresh = String(proof.freshness || '').trim().toLowerCase();
  const cls = String(proof.assurance_class || '').trim().toLowerCase();
  if (st !== 'verified' && st !== 'passed' && st !== 'pass' && st !== 'ok') return false;
  if (recSt && !EVIDENCE_PASSING_TOKENS.has(recSt)) return false;
  if (EVIDENCE_BOUNDED_TOKENS.has(cls) || cls === 'conditional' || proof.bounded === true) return false;
  if (proof.incomplete === true || proof.partial === true || proof.truncated === true || proof.coverage_complete === false) return false;
  if (Array.isArray(proof.conditions) && proof.conditions.length > 0) return false;
  if (Array.isArray(proof.assumptions) && proof.assumptions.length > 0) return false;
  if (fresh === 'stale' || app === 'historical_stale_head' || app === 'custody_retired' || app === 'stale' || app === 'wrong_candidate' || app === 'contradicted' || app === 'unrelated' || app === 'missing' || app === 'partial' || app === 'incomplete' || app === 'not_executed' || app === 'unsupported' || app === 'conditional' || app === 'bounded_observed' || app.startsWith('mismatched_')) {
    return false;
  }
  const cand = String(proof.candidate_sha || '').trim().toLowerCase();
  const head = String(headSha || '').trim().toLowerCase();
  if (!cand) return false;
  if (head && cand !== head) return false;
  return true;
}

export function projectWorkInspection(snapshot, options = {}) {
  const snap = (snapshot && typeof snapshot === 'object') ? snapshot : {};
  const source = (snap.source && typeof snap.source === 'object') ? snap.source : {};
  const auth = (options.auth && typeof options.auth === 'object') ? options.auth : { mode: 'local', authorized: true, revoked: false };
  const hostBindingInput = (options.hostBinding && typeof options.hostBinding === 'object') ? options.hostBinding : {};
  const selectedTaskId = String(options.selectedTaskId || hostBindingInput.task_id || '').trim();
  const selectedRevision = String(options.selectedRevision || hostBindingInput.selected_revision || source.head_sha || snap.cockpit_overview?.observation?.head_sha || '').trim();
  const repoId = String(options.repoId || hostBindingInput.repository || source.repository || '').trim();

  const invariants = Object.freeze({
    activity_is_not_progress: true,
    low_intervention_not_quality: true,
    no_unsupported_spend_estimates: true,
    no_token_rankings: true,
    no_hidden_reasoning: true,
    no_implied_provider_performance: true,
    stale_or_partial_never_accepted: true,
  });

  const authRevoked = auth.revoked === true || auth.accessRevoked === true;
  const authDenied = auth.authorized === false;
  const allowedRepos = Array.isArray(auth.authorizedRepos) ? new Set(auth.authorizedRepos.map((r) => String(r).trim()).filter(Boolean)) : null;
  const allowedScopes = Array.isArray(auth.authorizedScopes) ? new Set(auth.authorizedScopes.map((s) => String(s).trim()).filter(Boolean)) : null;
  const repoUnauthorized = Boolean(allowedRepos && repoId && !allowedRepos.has(repoId));

  if (authRevoked || authDenied || repoUnauthorized) {
    return {
      schema: WORK_INSPECTION_SCHEMA,
      read_only: true,
      observation_only: true,
      grants_authority: false,
      delegation_enabled: false,
      authorization_scope: authRevoked ? 'revoked' : 'unauthorized',
      access_restricted: true,
      invariants,
      host_binding: {
        repository: 'restricted',
        task_id: 'restricted',
        agent_id: 'restricted',
        harness: 'restricted',
        model: 'restricted',
        selected_revision: 'restricted',
        authority_boundary: 'observation_only_not_delegation',
      },
      freshness: 'restricted',
      coverage: {
        status: 'restricted',
        complete: false,
        gaps: ['Access is revoked or unauthorized; workstream records are omitted.'],
      },
      totals: {
        work_items: 0,
        verified_complete: 0,
        accepted_facts: 0,
        publication_pending: 0,
        claimed_unverified: 0,
        stale_evidence: 0,
        repeated_failure_no_progress: 0,
        legitimate_waiting: 0,
        resumed_after_crash: 0,
        outstanding_obligations: 0,
        interventions: {
          required_authority: 0,
          required_clarification: 0,
          avoidable_repair: 0,
          unknown_cause: 0,
          total: 0,
        },
      },
      measured_effort_and_latency: {
        time_to_verified_completion_ms: { value: null, unit: 'ms', status: 'unknown', denominator: '0 verified items', scope: 'restricted', provenance: 'omitted_by_authorization' },
        operator_repair_ms: { value: null, unit: 'ms', status: 'unknown', denominator: '0 avoidable repairs', scope: 'restricted', provenance: 'omitted_by_authorization' },
        verification_latency_ms: { value: null, unit: 'ms', status: 'unknown', denominator: '0 verification runs', scope: 'restricted', provenance: 'omitted_by_authorization' },
      },
      low_intervention_disclaimer: 'A low human intervention count is not evidence of quality, correctness, or unattended success.',
      items: [],
    };
  }

  const rawFreshness = String(source.freshness || 'unknown').toLowerCase();
  const isLiveFreshness = rawFreshness === 'live';
  const eventCoverage = (snap.event_coverage && typeof snap.event_coverage === 'object') ? snap.event_coverage : null;
  const coverageGaps = [];
  if (!isLiveFreshness) {
    coverageGaps.push(`Snapshot freshness is ${rawFreshness || 'unknown'}; recorded states are not presented as current accepted facts.`);
  }
  if (eventCoverage) {
    const gapCount = Number(eventCoverage.gap_count || 0);
    const unusable = Number(eventCoverage.unusable_rows || 0);
    const invalid = Number(eventCoverage.invalid_payloads || 0);
    if (gapCount > 0 || unusable > 0 || invalid > 0 || eventCoverage.older_rows_unchecked === true) {
      coverageGaps.push(`Event coverage is partial (gaps=${gapCount}, unusable=${unusable}, invalid=${invalid}${eventCoverage.older_rows_unchecked ? ', older_rows_unchecked=true' : ''}).`);
    }
  }

  const rawTasks = Array.isArray(snap.tasks) ? snap.tasks : [];
  const rawProofs = Array.isArray(snap.proofs) ? snap.proofs : [];
  const rawAgents = Array.isArray(snap.agents) ? snap.agents : [];
  const rawWorkspaces = Array.isArray(snap.workspaces) ? snap.workspaces : [];
  const rawEvents = [
    ...(Array.isArray(snap.events) ? snap.events : []),
    ...(Array.isArray(options.activityEvents) ? options.activityEvents : []),
  ];

  const isAuthorizedRecord = (rec) => {
    if (!rec || typeof rec !== 'object') return false;
    if (rec.authorized === false || rec.restricted === true) return false;
    if (allowedRepos && rec.repo_id && !allowedRepos.has(String(rec.repo_id).trim())) return false;
    if (allowedScopes && rec.scope_id && !allowedScopes.has(String(rec.scope_id).trim())) return false;
    return true;
  };

  const tasks = rawTasks.filter(isAuthorizedRecord);
  const proofs = rawProofs.filter(isAuthorizedRecord);
  const agents = rawAgents.filter(isAuthorizedRecord);
  const workspaces = rawWorkspaces.filter(isAuthorizedRecord);
  const seenEventKeys = new Set();
  const events = [];
  for (const ev of rawEvents) {
    if (!isAuthorizedRecord(ev)) continue;
    const key = String(ev.event_id || ev.id || `${ev.seq || ''}:${ev.ts || ''}:${ev.kind || ''}:${ev.task_id || ''}`);
    if (seenEventKeys.has(key)) continue;
    seenEventKeys.add(key);
    events.push(ev);
  }

  const proofsByTask = new Map();
  for (const p of proofs) {
    const tid = String(p.task_id || p.subject_id || '').trim();
    if (!tid) continue;
    if (!proofsByTask.has(tid)) proofsByTask.set(tid, []);
    proofsByTask.get(tid).push(p);
  }

  const eventsByTask = new Map();
  for (const ev of events) {
    const tid = String(ev.task_id || ev.objective_ref || ev.payload?.task_id || '').trim();
    if (!tid) continue;
    if (!eventsByTask.has(tid)) eventsByTask.set(tid, []);
    eventsByTask.get(tid).push(ev);
  }

  const agentById = new Map();
  for (const a of agents) {
    const aid = String(a.id || a.agent_id || '').trim();
    if (aid) agentById.set(aid, a);
  }

  const wsByTask = new Map();
  for (const ws of workspaces) {
    const tid = String(ws.task_id || '').trim();
    if (tid) wsByTask.set(tid, ws);
  }

  const prReadiness = snap.cockpit_overview?.pr_readiness || null;

  let verifiedCompleteCount = 0;
  let acceptedFactsCount = 0;
  let publicationPendingCount = 0;
  let claimedUnverifiedCount = 0;
  let staleEvidenceCount = 0;
  let repeatedFailureNoProgressCount = 0;
  let legitimateWaitingCount = 0;
  let resumedAfterCrashCount = 0;
  let totalOutstandingObligations = 0;

  const totalInterventions = {
    required_authority: 0,
    required_clarification: 0,
    avoidable_repair: 0,
    unknown_cause: 0,
    total: 0,
  };

  let verifiedDurationSumMs = 0;
  let verifiedDurationObservedCount = 0;
  let operatorRepairSumMs = 0;
  let operatorRepairObservedCount = 0;
  let verificationLatencySumMs = 0;
  let verificationLatencyObservedCount = 0;
  let anyUnknownInterventionCoverage = false;

  const items = tasks.map((t) => {
    const tid = String(t.id || '').trim();
    const taskProofs = proofsByTask.get(tid) || [];
    const taskEvents = (eventsByTask.get(tid) || []).slice().sort((a, b) => {
      const sa = Number(a.seq || 0);
      const sb = Number(b.seq || 0);
      if (sa !== sb) return sa - sb;
      return String(a.ts || a.recorded_at || '').localeCompare(String(b.ts || b.recorded_at || ''));
    });
    const ws = wsByTask.get(tid) || null;
    const assignedAgent = agentById.get(String(t.assigned_to || t.owner || '').trim()) || null;
    const effectiveHead = String(t.candidate_sha || ws?.head_sha || selectedRevision || '').trim();

    const currentValidProofs = taskProofs.filter((p) => isProofApplicableAndCurrent(p, effectiveHead));
    const staleProofs = taskProofs.filter((p) => {
      const app = String(p.applicability || '').toLowerCase();
      const st = String(p.status || '').toLowerCase();
      const fresh = String(p.freshness || '').toLowerCase();
      return fresh === 'stale' || st === 'stale' || app === 'historical_stale_head' || app === 'custody_retired' || app.startsWith('mismatched_')
        || (p.candidate_sha && effectiveHead && String(p.candidate_sha).toLowerCase() !== effectiveHead.toLowerCase());
    });
    const failedProofs = taskProofs.filter((p) => {
      const st = String(p.status || '').toLowerCase();
      return st === 'failed' || st === 'fail' || st === 'error';
    });

    // Repeated failures and unchanged-input loop detection
    const failureEvents = [];
    let unchangedInputsCount = 0;
    let lastFailureInputKey = '';
    let crashedCount = 0;
    let resumedCount = 0;
    let verifiedCheckpoints = 0;
    let observedArtifactChanges = 0;
    let passingChecks = currentValidProofs.length;
    let claimedDoneObserved = t.status === 'done' || t.status === 'closed';
    let publicationPending = String(t.publication_status || '').toLowerCase() === 'pending'
      || String(t.publication_status || '').toLowerCase() === 'blocked'
      || (Array.isArray(t.tags) && t.tags.some((tg) => String(tg).toLowerCase() === 'publication_pending'));
    if (claimedDoneObserved && prReadiness && (prReadiness.publication_status === 'pending' || prReadiness.publication_status === 'blocked') && t.publication_status !== 'published') {
      if (prReadiness.subject_id === tid || !prReadiness.subject_id) {
        publicationPending = true;
      }
    }

    const waitingReasons = [];
    if (typeof t.waiting_for === 'string' && t.waiting_for.trim()) {
      waitingReasons.push(t.waiting_for.trim());
    }

    const interventions = {
      required_authority: [],
      required_clarification: [],
      avoidable_repair: [],
      unknown_cause: [],
    };

    let itemOperatorRepairMs = 0;
    let itemOperatorRepairMeasured = 0;
    let itemVerificationLatencyMs = 0;
    let itemVerificationLatencyMeasured = 0;
    let activeAttemptMs = 0;
    let activeAttemptMeasured = 0;
    const attemptIds = new Set();

    for (const ev of taskEvents) {
      const kind = String(ev.kind || ev.event_type || '').toLowerCase();
      const payload = (ev.payload && typeof ev.payload === 'object') ? ev.payload : {};
      if (payload.attempt_id) attemptIds.add(String(payload.attempt_id));
      if (Number.isFinite(Number(payload.active_attempt_ms)) && Number(payload.active_attempt_ms) >= 0) {
        activeAttemptMs += Number(payload.active_attempt_ms);
        activeAttemptMeasured += 1;
      }
      if (Number.isFinite(Number(payload.verification_latency_ms)) && Number(payload.verification_latency_ms) >= 0) {
        itemVerificationLatencyMs += Number(payload.verification_latency_ms);
        itemVerificationLatencyMeasured += 1;
      }

      if (kind.includes('claim_done') || kind === 'todo.done' || payload.claimed_done === true) {
        claimedDoneObserved = true;
      }
      if (kind.includes('publication.pending') || payload.publication_status === 'pending') {
        publicationPending = true;
      }
      if (kind.includes('publication.published') || payload.publication_status === 'published') {
        publicationPending = false;
      }
      if (kind.includes('checkpoint') || kind.includes('validate.pass') || kind === 'todo.verify') {
        verifiedCheckpoints += 1;
      }
      if (kind.includes('commit') || kind.includes('artifact') || kind.includes('diff') || payload.artifact_changed === true) {
        observedArtifactChanges += 1;
      }
      if (kind.includes('crash') || payload.crashed === true) {
        crashedCount += 1;
      }
      if (kind.includes('resume') || payload.resumed_from_crash === true) {
        resumedCount += 1;
      }
      if (kind.includes('wait.') || kind.includes('approval.requested') || kind.includes('authority.requested') || kind.includes('escalation.submitted') || payload.waiting_for) {
        const wReason = String(payload.waiting_for || payload.wait_reason || (kind.includes('authority') || kind.includes('approval') ? 'authority' : kind.includes('clarif') || kind.includes('escalation') ? 'clarification' : 'external_dependency'));
        if (!waitingReasons.includes(wReason)) waitingReasons.push(wReason);
      }

      const isFailure = kind.includes('fail') || kind.includes('error') || payload.status === 'failed' || payload.outcome === 'failed';
      if (isFailure && !kind.includes('crash')) {
        const inputKey = String(payload.input_hash || payload.candidate_sha || payload.tree_sha || '');
        failureEvents.push({ event_id: ev.event_id || '', kind, input_hash: inputKey, ts: ev.ts || '' });
        if (inputKey && lastFailureInputKey && inputKey === lastFailureInputKey) {
          unchangedInputsCount += 1;
        }
        lastFailureInputKey = inputKey;
      }

      if (isHumanInterventionEvent(ev)) {
        const cat = classifyHumanInterventionEvent(ev) || 'unknown_cause';
        const durMs = Number.isFinite(Number(payload.duration_ms)) && Number(payload.duration_ms) >= 0 ? Number(payload.duration_ms) : null;
        interventions[cat].push({
          event_id: String(ev.event_id || ''),
          category: cat,
          summary: String(ev.summary || payload.reason || kind),
          actor: String(ev.actor || 'unknown'),
          ts: String(ev.ts || ''),
          duration_ms: durMs,
          provenance: `event:${ev.event_id || ev.seq || kind}`,
        });
        if (cat === 'avoidable_repair' && durMs !== null) {
          itemOperatorRepairMs += durMs;
          itemOperatorRepairMeasured += 1;
        }
      }
    }

    if (unchangedInputsCount > 0) {
      // Count includes the initial failure in the unchanged-input streak.
      unchangedInputsCount += 1;
    }

    const totalItemInterventions = interventions.required_authority.length
      + interventions.required_clarification.length
      + interventions.avoidable_repair.length
      + interventions.unknown_cause.length;

    const interventionCoverage = (coverageGaps.length > 0 || interventions.unknown_cause.length > 0 || t.intervention_coverage === 'partial' || t.intervention_coverage === 'unknown')
      ? (t.intervention_coverage === 'unknown' ? 'unknown' : 'partial')
      : 'complete';
    if (interventionCoverage !== 'complete') anyUnknownInterventionCoverage = true;

    const crashedAndResumed = crashedCount > 0 && resumedCount > 0;
    const hasIndependentProgress = verifiedCheckpoints > 0 || observedArtifactChanges > 0 || passingChecks > 0;
    const isLegitimateWaiting = waitingReasons.length > 0 && unchangedInputsCount === 0 && interventions.avoidable_repair.length === 0;

    // Outstanding obligations
    const obligations = [];
    if (publicationPending) {
      obligations.push({ code: 'publication_pending', label: 'Publication remains pending; claimed completion is not accepted.' });
    }
    if (currentValidProofs.length === 0 && (claimedDoneObserved || t.verification_state !== 'verified')) {
      obligations.push({ code: 'missing_current_proof', label: 'Current revision lacks an applicable verified proof receipt.' });
    }
    if (staleProofs.length > 0 && currentValidProofs.length === 0) {
      obligations.push({ code: 'stale_proof', label: 'Recorded proof is stale or bound to a prior revision.' });
    }
    if (failedProofs.length > 0 || unchangedInputsCount >= 2) {
      obligations.push({ code: 'unresolved_failure', label: unchangedInputsCount >= 2 ? 'Repeated failure without changed inputs requires root-cause change.' : 'Failed verification check remains unresolved.' });
    }
    if (Array.isArray(t.depends_on) && t.depends_on.length > 0) {
      obligations.push({ code: 'upstream_dependencies', label: `Depends on ${t.depends_on.length} upstream item(s).` });
    }
    if (waitingReasons.length > 0) {
      obligations.push({ code: 'awaiting_external_gate', label: `Waiting on ${waitingReasons.join(', ')}.` });
    }
    if (!isLiveFreshness) {
      obligations.push({ code: 'stale_snapshot', label: `Snapshot freshness is ${rawFreshness}; refresh required before accepting state.` });
    }

    // Verified outcome classification (fail-closed: never accept stale/partial/pending)
    let verifiedOutcome = 'in_progress';
    const hasVerifiedProof = currentValidProofs.length > 0 || (t.verification_state === 'verified' && staleProofs.length === 0 && failedProofs.length === 0);
    if (!isLiveFreshness || (staleProofs.length > 0 && currentValidProofs.length === 0)) {
      verifiedOutcome = 'stale_evidence';
    } else if (claimedDoneObserved && publicationPending) {
      verifiedOutcome = 'publication_pending';
    } else if (claimedDoneObserved && hasVerifiedProof && !publicationPending && obligations.length === 0) {
      verifiedOutcome = 'verified_complete';
    } else if (claimedDoneObserved && !hasVerifiedProof) {
      verifiedOutcome = 'claimed_unverified';
    } else if (unchangedInputsCount >= 2) {
      verifiedOutcome = 'failed_no_progress';
    } else if (isLegitimateWaiting) {
      verifiedOutcome = 'waiting_legitimate';
    } else if (crashedAndResumed) {
      verifiedOutcome = 'resumed_in_progress';
    } else if (t.status === 'blocked') {
      verifiedOutcome = 'blocked';
    } else if (t.status === 'open') {
      verifiedOutcome = 'open';
    }

    const acceptedFact = verifiedOutcome === 'verified_complete' && isLiveFreshness && coverageGaps.length === 0;

    // Time to verified completion (measured ONLY when verified_complete with observed timestamps)
    const startedMs = parseIsoMs(t.started_at || t.created_at || (taskEvents[0]?.ts || ''));
    const verifiedAtIso = currentValidProofs[0]?.recorded_at || t.verified_at || '';
    const verifiedMs = parseIsoMs(verifiedAtIso);
    let timeToVerified = {
      value_ms: null,
      status: verifiedOutcome === 'verified_complete' ? 'unknown' : 'not_verified',
      denominator: '1 work item',
      scope: `task:${tid}`,
      provenance: verifiedOutcome === 'verified_complete' ? 'missing_start_or_verified_timestamp' : `outcome:${verifiedOutcome}`,
    };
    if (verifiedOutcome === 'verified_complete' && startedMs !== null && verifiedMs !== null && verifiedMs >= startedMs) {
      const elapsed = verifiedMs - startedMs;
      timeToVerified = {
        value_ms: elapsed,
        status: 'observed',
        denominator: '1 verified work item',
        scope: `task:${tid}`,
        provenance: currentValidProofs[0]?.id ? `proof:${currentValidProofs[0].id}` : `task:${tid}:timestamps`,
      };
      verifiedDurationSumMs += elapsed;
      verifiedDurationObservedCount += 1;
    }

    // Aggregate totals
    if (verifiedOutcome === 'verified_complete') verifiedCompleteCount += 1;
    if (acceptedFact) acceptedFactsCount += 1;
    if (verifiedOutcome === 'publication_pending') publicationPendingCount += 1;
    if (verifiedOutcome === 'claimed_unverified') claimedUnverifiedCount += 1;
    if (verifiedOutcome === 'stale_evidence') staleEvidenceCount += 1;
    if (unchangedInputsCount >= 2) repeatedFailureNoProgressCount += 1;
    if (isLegitimateWaiting) legitimateWaitingCount += 1;
    if (crashedAndResumed) resumedAfterCrashCount += 1;
    totalOutstandingObligations += obligations.length;

    totalInterventions.required_authority += interventions.required_authority.length;
    totalInterventions.required_clarification += interventions.required_clarification.length;
    totalInterventions.avoidable_repair += interventions.avoidable_repair.length;
    totalInterventions.unknown_cause += interventions.unknown_cause.length;
    totalInterventions.total += totalItemInterventions;

    if (itemOperatorRepairMeasured > 0) {
      operatorRepairSumMs += itemOperatorRepairMs;
      operatorRepairObservedCount += itemOperatorRepairMeasured;
    }
    if (itemVerificationLatencyMeasured > 0) {
      verificationLatencySumMs += itemVerificationLatencyMs;
      verificationLatencyObservedCount += itemVerificationLatencyMeasured;
    }

    const itemHarness = String(t.harness || assignedAgent?.harness || assignedAgent?.runtime_family || hostBindingInput.harness || 'unknown').trim() || 'unknown';
    const itemModel = String(t.model || assignedAgent?.model || hostBindingInput.model || 'unknown').trim() || 'unknown';

    return {
      task_id: tid,
      title: String(t.title || tid),
      status: String(t.status || 'unknown'),
      verified_outcome: verifiedOutcome,
      accepted_fact: acceptedFact,
      time_to_verified_completion: timeToVerified,
      outstanding_obligations: obligations,
      independent_progress: {
        verified_checkpoints: verifiedCheckpoints,
        observed_artifact_changes: observedArtifactChanges,
        passing_checks: passingChecks,
        crashed_and_resumed: crashedAndResumed,
        crashed_count: crashedCount,
        resumed_count: resumedCount,
        has_independent_progress: hasIndependentProgress,
        raw_event_count: taskEvents.length,
        provenance: taskEvents.length > 0 ? `events:${taskEvents.length}` : 'task_snapshot_only',
      },
      repeated_failures: {
        total_failures: failureEvents.length + failedProofs.length,
        unchanged_inputs_count: unchangedInputsCount,
        no_progress_loop: unchangedInputsCount >= 2,
      },
      legitimate_waiting: {
        active: isLegitimateWaiting,
        reasons: waitingReasons,
      },
      human_interventions: {
        required_authority: interventions.required_authority.length,
        required_clarification: interventions.required_clarification.length,
        avoidable_repair: interventions.avoidable_repair.length,
        unknown_cause: interventions.unknown_cause.length,
        total: totalItemInterventions,
        coverage: interventionCoverage,
        records: [
          ...interventions.required_authority,
          ...interventions.required_clarification,
          ...interventions.avoidable_repair,
          ...interventions.unknown_cause,
        ],
      },
      measured_effort_and_latency: {
        active_attempt_ms: activeAttemptMeasured > 0
          ? { value: activeAttemptMs, unit: 'ms', status: 'observed', denominator: `${activeAttemptMeasured} measured event(s)`, scope: `task:${tid}`, provenance: 'recorded_attempt_events' }
          : { value: null, unit: 'ms', status: 'unknown', denominator: `task:${tid}`, scope: `task:${tid}`, provenance: 'not_recorded' },
        operator_repair_ms: itemOperatorRepairMeasured > 0
          ? { value: itemOperatorRepairMs, unit: 'ms', status: 'observed', denominator: `${itemOperatorRepairMeasured} avoidable repair(s)`, scope: `task:${tid}`, provenance: 'recorded_intervention_events' }
          : { value: null, unit: 'ms', status: 'unknown', denominator: `${interventions.avoidable_repair.length} avoidable repair(s)`, scope: `task:${tid}`, provenance: 'not_recorded' },
        verification_latency_ms: itemVerificationLatencyMeasured > 0
          ? { value: itemVerificationLatencyMs, unit: 'ms', status: 'observed', denominator: `${itemVerificationLatencyMeasured} verification run(s)`, scope: `task:${tid}`, provenance: 'recorded_verification_events' }
          : { value: null, unit: 'ms', status: 'unknown', denominator: `${taskProofs.length} proof record(s)`, scope: `task:${tid}`, provenance: 'not_recorded' },
        attempt_count: {
          value: attemptIds.size > 0 ? attemptIds.size : null,
          unit: 'attempts',
          status: attemptIds.size > 0 ? 'observed' : 'unknown',
          denominator: '1 work item',
          scope: `task:${tid}`,
          provenance: attemptIds.size > 0 ? 'recorded_attempt_ids' : 'not_recorded',
        },
      },
      host_binding: {
        repository: repoId || 'unknown',
        task_id: tid,
        agent_id: String(t.assigned_to || t.owner || 'unknown'),
        harness: itemHarness,
        model: itemModel,
        selected_revision: effectiveHead || 'unknown',
        authority_boundary: 'observation_only_not_delegation',
      },
    };
  });

  const focusedItem = items.find((it) => it.task_id === selectedTaskId) || items[0] || null;
  const hostBinding = {
    repository: repoId || focusedItem?.host_binding?.repository || 'unknown',
    task_id: selectedTaskId || focusedItem?.task_id || 'none',
    agent_id: String(hostBindingInput.agent_id || focusedItem?.host_binding?.agent_id || agents[0]?.id || 'unknown'),
    harness: String(hostBindingInput.harness || focusedItem?.host_binding?.harness || agents[0]?.harness || 'unknown'),
    model: String(hostBindingInput.model || focusedItem?.host_binding?.model || agents[0]?.model || 'unknown'),
    selected_revision: selectedRevision || focusedItem?.host_binding?.selected_revision || 'unknown',
    authority_boundary: 'observation_only_not_delegation',
  };

  if (anyUnknownInterventionCoverage) {
    coverageGaps.push('One or more work items have partial or unknown human intervention cause coverage.');
  }

  return {
    schema: WORK_INSPECTION_SCHEMA,
    read_only: true,
    observation_only: true,
    grants_authority: false,
    delegation_enabled: false,
    authorization_scope: auth.mode === 'hosted' ? 'authorized_hosted' : 'local_free',
    access_restricted: false,
    invariants,
    host_binding: hostBinding,
    freshness: rawFreshness || 'unknown',
    coverage: {
      status: coverageGaps.length === 0 ? 'complete' : 'partial',
      complete: coverageGaps.length === 0,
      gaps: coverageGaps,
    },
    totals: {
      work_items: items.length,
      verified_complete: verifiedCompleteCount,
      accepted_facts: acceptedFactsCount,
      publication_pending: publicationPendingCount,
      claimed_unverified: claimedUnverifiedCount,
      stale_evidence: staleEvidenceCount,
      repeated_failure_no_progress: repeatedFailureNoProgressCount,
      legitimate_waiting: legitimateWaitingCount,
      resumed_after_crash: resumedAfterCrashCount,
      outstanding_obligations: totalOutstandingObligations,
      interventions: totalInterventions,
    },
    measured_effort_and_latency: {
      time_to_verified_completion_ms: verifiedDurationObservedCount > 0
        ? {
            value: Math.round(verifiedDurationSumMs / verifiedDurationObservedCount),
            unit: 'ms',
            status: 'observed',
            denominator: `${verifiedDurationObservedCount}/${verifiedCompleteCount} verified item(s)`,
            scope: repoId || 'active_workspace',
            provenance: 'observed_task_and_proof_timestamps',
          }
        : {
            value: null,
            unit: 'ms',
            status: 'unknown',
            denominator: `0/${items.length} work item(s)`,
            scope: repoId || 'active_workspace',
            provenance: 'not_observed',
          },
      operator_repair_ms: operatorRepairObservedCount > 0
        ? {
            value: operatorRepairSumMs,
            unit: 'ms',
            status: 'observed',
            denominator: `${operatorRepairObservedCount}/${totalInterventions.avoidable_repair} avoidable repair(s)`,
            scope: repoId || 'active_workspace',
            provenance: 'observed_intervention_events',
          }
        : {
            value: null,
            unit: 'ms',
            status: 'unknown',
            denominator: `0/${totalInterventions.avoidable_repair} avoidable repair(s)`,
            scope: repoId || 'active_workspace',
            provenance: 'not_recorded',
          },
      verification_latency_ms: verificationLatencyObservedCount > 0
        ? {
            value: Math.round(verificationLatencySumMs / verificationLatencyObservedCount),
            unit: 'ms',
            status: 'observed',
            denominator: `${verificationLatencyObservedCount} verification run(s)`,
            scope: repoId || 'active_workspace',
            provenance: 'observed_verification_events',
          }
        : {
            value: null,
            unit: 'ms',
            status: 'unknown',
            denominator: '0 verification run(s)',
            scope: repoId || 'active_workspace',
            provenance: 'not_recorded',
          },
    },
    low_intervention_disclaimer: 'A low human intervention count is not evidence of quality, correctness, or unattended success.',
    items,
  };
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

const CH_SECRET_PATTERNS = Object.freeze([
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

function chHashPrefix(input) {
  let h = 2166136261;
  const s = String(input || '');
  for (let i = 0; i < s.length; i++) {
    h ^= s.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return (h >>> 0).toString(16).padStart(8, '0');
}

function chSanitizeSeg(raw, fallback) {
  const cleaned = String(raw || '').trim().replace(/[^a-zA-Z0-9._-]/g, '').slice(0, 48);
  return cleaned || fallback;
}

export function buildRedactedStableRef({ repoId = '', sessionId = '', revisionSha = '', spanId = '' } = {}) {
  const repoDigest = String(repoId || '').trim() ? chHashPrefix(`repo:${String(repoId).trim()}`) : 'unbound';
  const sessSeg = chSanitizeSeg(sessionId, 'session');
  const revRaw = String(revisionSha || '').trim().toLowerCase();
  const revSeg = /^[0-9a-f]{7,64}$/.test(revRaw) ? revRaw.slice(0, 12) : 'unbound';
  let ref = `dm-ref:v1:${repoDigest}:${sessSeg}@${revSeg}`;
  if (String(spanId || '').trim()) {
    ref += `#${chSanitizeSeg(spanId, 'span')}`;
  }
  return ref;
}

function chScrubText(rawText) {
  let text = String(rawText ?? '').trim();
  if (!text) return { text: '', redactedCount: 0 };
  let redactedCount = 0;
  for (const re of CH_SECRET_PATTERNS) {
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

function chNormalizeKind(raw) {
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

function chNormalizeQuality(rawQuality, hasNumericValue, sessionStale) {
  if (!hasNumericValue) return 'unknown';
  if (sessionStale) return 'stale';
  const q = String(rawQuality || '').trim().toLowerCase();
  if (q === 'observed' || q === 'exact' || q === 'measured') return 'observed';
  if (q === 'estimated' || q === 'approx' || q === 'list_equivalent') return 'estimated';
  if (q === 'stale' || q === 'cached_stale') return 'stale';
  if (q === 'unknown' || q === 'missing') return 'unknown';
  return 'observed';
}

function chNormalizeCostBasis(rawBasis) {
  const b = String(rawBasis || '').trim().toLowerCase();
  if (b === 'included' || b === 'included_subscription' || b === 'subscription') return 'included_subscription';
  if (b === 'local' || b === 'local_compute') return 'local_compute';
  if (b === 'metered' || b === 'metered_api' || b === 'api') return 'metered_api';
  if (b === 'list_equivalent' || b === 'list_equivalent_estimate') return 'list_equivalent_estimate';
  return 'unknown';
}

function chNormalizeCostClass(basis) {
  const b = chNormalizeCostBasis(basis);
  if (b === 'local_compute') return 'local';
  return b;
}

function chDescribeCostBasis(basis) {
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

  const sessionCostBasis = chNormalizeCostBasis(costBasis);

  for (const sid of orderedIds) {
    const entry = byId.get(sid);
    const sp = entry.raw;
    const kind = chNormalizeKind(sp.kind || sp.type);
    if (sp.raw_prompt || sp.raw_conversation || sp.hidden_reasoning || sp.chain_of_thought || sp.thinking) {
      secretsRedacted += 1;
    }
    const cleanTitle = chScrubText(sp.title || `${kind} ${sid}`);
    const cleanTool = chScrubText(sp.tool_name || '');
    secretsRedacted += cleanTitle.redactedCount + cleanTool.redactedCount;

    const startedAt = String(sp.started_at || sp.ts || '').trim();
    const parsedMs = startedAt ? Date.parse(startedAt) : NaN;
    let isLate = sp.late_arrival === true;
    if (Number.isFinite(parsedMs)) {
      if (maxPrevMs !== -Infinity && parsedMs < maxPrevMs) isLate = true;
      else if (parsedMs > maxPrevMs) maxPrevMs = parsedMs;
    }
    if (isLate && lateIds.length < 16) lateIds.push(sid);

    const rawDur = sp.duration_ms && typeof sp.duration_ms === 'object' ? sp.duration_ms.value : sp.duration_ms;
    const rawDurQual = sp.duration_ms && typeof sp.duration_ms === 'object' ? sp.duration_ms.status : sp.duration_quality;
    const hasDur = rawDur !== null && rawDur !== undefined && Number.isFinite(Number(rawDur));
    const durQual = chNormalizeQuality(rawDurQual, hasDur, sessionStale);
    const durVal = hasDur && durQual !== 'unknown' ? Math.max(0, Number(rawDur)) : null;

    const countDur = !childHasDur.has(sid);
    if (countDur) {
      if (durVal !== null) {
        if (durQual === 'estimated') { durEstimatedSum += durVal; durEstimatedCount += 1; }
        else { durObservedSum += durVal; durObservedCount += 1; }
      } else {
        durUnknownCount += 1;
      }
    }

    const extractInt = (rawVal, rawQual, unit) => {
      const valObj = rawVal && typeof rawVal === 'object' ? rawVal : null;
      const num = valObj ? valObj.value : rawVal;
      const qRaw = valObj ? valObj.status : rawQual;
      const has = num !== null && num !== undefined && Number.isFinite(Number(num));
      const q = chNormalizeQuality(qRaw, has, sessionStale);
      return {
        value: has && q !== 'unknown' ? Math.max(0, Math.round(Number(num))) : null,
        unit,
        status: q,
        provenance: String(sp.provenance || adapterId),
      };
    };

    const inTok = extractInt(sp.input_tokens, sp.token_quality, 'tokens');
    const outTok = extractInt(sp.output_tokens, sp.token_quality, 'tokens');
    const cacheRead = extractInt(sp.cache_read_tokens, sp.token_quality, 'tokens');
    const cacheWrite = extractInt(sp.cache_write_tokens, sp.token_quality, 'tokens');

    if (!childHasTok.has(sid)) {
      if (inTok.value !== null) { inTokSum += inTok.value; inTokCount += 1; if (inTok.status === 'estimated') tokEstimated = true; }
      if (outTok.value !== null) { outTokSum += outTok.value; outTokCount += 1; if (outTok.status === 'estimated') tokEstimated = true; }
      if (cacheRead.value !== null) { cacheReadSum += cacheRead.value; cacheReadCount += 1; }
      if (cacheWrite.value !== null) { cacheWriteSum += cacheWrite.value; cacheWriteCount += 1; }
    }

    const spCostBasis = chNormalizeCostBasis(sp.cost_basis) !== 'unknown'
      ? chNormalizeCostBasis(sp.cost_basis)
      : sessionCostBasis;
    const rawCostObj = sp.cost_usd && typeof sp.cost_usd === 'object' ? sp.cost_usd : null;
    const rawCost = rawCostObj ? rawCostObj.value : sp.cost_usd;
    const rawCostQual = rawCostObj ? rawCostObj.status : sp.cost_quality;
    const hasCost = rawCost !== null && rawCost !== undefined && Number.isFinite(Number(rawCost));
    const costQual = chNormalizeQuality(rawCostQual, hasCost, sessionStale);
    const costVal = hasCost && costQual !== 'unknown' ? Math.max(0, Number(rawCost)) : null;
    if (!childHasCost.has(sid) && costVal !== null) {
      costSum += costVal;
      costCount += 1;
      if (costQual === 'estimated' || spCostBasis === 'list_equivalent_estimate') costEstimated = true;
    }

    const proofRef = String(sp.proof_ref || '').trim();
    const indVerified = Boolean(allowVerifiedOutcome && kind === 'verified_outcome' && proofRef && verifiedProofIds && verifiedProofIds.has(proofRef));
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
    return { value: Math.round(sum), unit, status: sessionStale ? 'stale' : (estimated ? 'estimated' : 'observed'), denominator: `${count} leaf span(s)`, provenance: adapterId };
  };

  let durationSummary = { value: null, unit: 'ms', status: 'unknown', denominator: `0/${spans.length} spans`, provenance: 'not_observed' };
  if (durObservedCount > 0 && durEstimatedCount === 0) {
    durationSummary = { value: Math.round(durObservedSum), unit: 'ms', status: sessionStale ? 'stale' : 'observed', denominator: `${durObservedCount} observed leaf span(s), ${durUnknownCount} unknown`, provenance: adapterId };
  } else if (durObservedCount > 0 || durEstimatedCount > 0) {
    durationSummary = { value: Math.round(durObservedSum + durEstimatedSum), unit: 'ms', status: sessionStale ? 'stale' : 'estimated', denominator: `${durObservedCount} observed + ${durEstimatedCount} estimated leaf span(s)`, provenance: adapterId };
  }

  const costSummary = costCount > 0
    ? { value: Math.round(costSum * 100000) / 100000, unit: 'usd', status: sessionStale ? 'stale' : ((costEstimated || sessionCostBasis === 'list_equivalent_estimate') ? 'estimated' : 'observed'), denominator: `${costCount} leaf span(s) (${sessionCostBasis})`, provenance: adapterId }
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
      cost_disclosure: chDescribeCostBasis(sessionCostBasis),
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
  const authObj = (auth && typeof auth === 'object') ? auth : {};
  const authMode = String(authObj.mode || 'local').toLowerCase();
  const authRevoked = authObj.revoked === true || authObj.accessRevoked === true;
  const authDenied = authObj.authorized === false;
  const allowedRepos = Array.isArray(authObj.authorizedRepos) ? new Set(authObj.authorizedRepos.map((r) => String(r).trim()).filter(Boolean)) : null;
  const allowedScopes = Array.isArray(authObj.authorizedScopes) ? new Set(authObj.authorizedScopes.map((s) => String(s).trim()).filter(Boolean)) : null;
  const requestedAccount = String(filters.account || authObj.requestedAccount || '').trim();
  const wrongAccount = Boolean(authMode === 'hosted' && requestedAccount && authObj.principalAccount && requestedAccount !== String(authObj.principalAccount).trim());
  const wrongRepo = Boolean(authMode === 'hosted' && repoId && allowedRepos && !allowedRepos.has(String(repoId).trim()));

  if (authRevoked || authDenied || wrongAccount || wrongRepo) {
    return Object.freeze({
      schema: CROSS_HARNESS_INSPECTION_SCHEMA,
      read_only: true,
      opt_in_enabled: false,
      opt_in_required: true,
      authorization_scope: authRevoked ? 'revoked' : 'unauthorized',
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

  const isAuthRec = (rec) => {
    if (!rec || typeof rec !== 'object') return false;
    if (rec.authorized === false || rec.restricted === true) return false;
    if (allowedRepos && rec.repo_id && !allowedRepos.has(String(rec.repo_id).trim())) return false;
    if (allowedScopes && rec.scope_id && !allowedScopes.has(String(rec.scope_id).trim())) return false;
    return true;
  };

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
    if (!isAuthRec(raw)) continue;
    if (authMode === 'hosted') {
      const sRepo = String(raw.repo_id || '').trim();
      if (!sRepo || (allowedRepos && !allowedRepos.has(sRepo))) continue;
      if (raw.account_id && authObj.principalAccount && String(raw.account_id).trim() !== String(authObj.principalAccount).trim()) continue;
    }

    const sId = chSanitizeSeg(raw.session_id || raw.id, 'session');
    const sRepo = String(raw.repo_id || '').trim();
    const sTask = String(raw.task_id || '').trim();
    const obsRev = String(raw.observed_revision || raw.revision_sha || '').trim();
    const sHarness = String(raw.harness || 'unknown').trim().toLowerCase();
    const sProvider = String(raw.provider || 'unknown').trim();
    const sModel = String(raw.model || 'unknown').trim();
    const sAdapter = String(raw.adapter_id || 'pincher.observation.v1').trim();

    let revMatch = 'unknown';
    if (obsRev && selRev) revMatch = obsRev.toLowerCase() === selRev.toLowerCase() ? 'exact' : 'mismatch';
    let bindingState = 'bound_verified';
    if (!sRepo || (!sTask && !obsRev)) bindingState = 'unbound_external';
    else if (revMatch === 'mismatch') bindingState = 'revision_mismatch';

    const freshness = raw.offline === true ? 'offline' : (raw.stale === true ? 'stale' : String(raw.freshness || 'observed').toLowerCase());
    const sessionStale = freshness === 'stale' || freshness === 'offline';

    const verifiedProofIds = new Set();
    const verifiedProofs = [];
    const unresolvedChecks = [];
    const unrunChecks = [];
    const unrelatedReceipts = [];
    const lateCorrections = [];
    let publishedRef = '';
    let publishedCandSha = '';
    const authGaps = [];

    for (const p of rawProofs) {
      if (!isAuthRec(p)) continue;
      const targetRef = String(p.target_ref || p.task_id || '').trim();
      const st = String(p.status || '').toLowerCase();
      const kindLow = String(p.kind || '').toLowerCase();
      const app = String(p.applicability || '').toLowerCase();
      const cand = String(p.candidate_sha || '').trim();
      const pid = String(p.id || p.proof_id || p.check_id || 'proof').trim();

      if (sTask && targetRef && targetRef !== sTask) {
        unrelatedReceipts.push({
          proof_id: pid,
          target_ref: targetRef,
          candidate_sha: cand,
          status: st || 'unknown',
          exclusion_reason: 'wrong_scope',
          provenance: `decapod.proof:${pid}`,
        });
        continue;
      }

      if (st === 'retracted' || st === 'superseded' || st === 'late_correction' || app === 'late_correction' || kindLow === 'late_correction') {
        lateCorrections.push({
          ref_id: pid,
          source: `decapod.proof:${pid}`,
          summary: `Late correction on ${String(p.kind || pid)} (${st || app})`,
          recorded_at: String(p.recorded_at || p.ts || ''),
          effect: st || 'corrected',
        });
        if (st === 'retracted' || st === 'superseded') {
          unresolvedChecks.push({ check_id: pid, label: String(p.kind || p.label || pid), status: st, candidate_sha: cand, provenance: `decapod.proof:${pid}` });
          continue;
        }
      }

      if (selRev && cand && cand.toLowerCase() !== selRev.toLowerCase()) {
        unrelatedReceipts.push({
          proof_id: pid,
          target_ref: targetRef,
          candidate_sha: cand,
          status: st || 'unknown',
          exclusion_reason: 'wrong_revision',
          provenance: `decapod.proof:${pid}`,
        });
        continue;
      }

      if (selRev && !cand && (st === 'verified' || st === 'pass' || st === 'passed' || st === 'ok' || st === 'published')) {
        unrelatedReceipts.push({
          proof_id: pid,
          target_ref: targetRef,
          candidate_sha: '',
          status: st || 'unknown',
          exclusion_reason: 'missing_revision_binding',
          provenance: `decapod.proof:${pid}`,
        });
        continue;
      }

      if (st === 'not_run' || st === 'unrun' || st === 'no_checks_run' || st === 'unknown' || app === 'not_run') {
        const chk = { check_id: pid, label: String(p.kind || p.label || pid), status: 'no_checks_run', candidate_sha: cand, provenance: `decapod.proof:${pid}` };
        unrunChecks.push(chk);
        unresolvedChecks.push(chk);
        continue;
      }

      const matchesCand = !selRev || (cand && cand.toLowerCase() === selRev.toLowerCase());
      const isPublishedRec = (kindLow === 'published' || kindLow === 'publication' || kindLow === 'merge' || st === 'published' || String(p.publication_state || '').toLowerCase() === 'published')
        && snapLive && !p.revoked && matchesCand
        && app !== 'stale' && app !== 'historical_stale_head' && app !== 'wrong_candidate' && !app.startsWith('mismatched_');
      if (isPublishedRec) {
        publishedRef = pid;
        publishedCandSha = cand;
        continue;
      }

      const isValid = snapLive
        && !p.revoked
        && (st === 'verified' || st === 'pass' || st === 'passed' || st === 'ok')
        && app !== 'stale' && app !== 'historical_stale_head' && app !== 'wrong_candidate' && !app.startsWith('mismatched_')
        && matchesCand;
      if (isValid) {
        if (pid) verifiedProofIds.add(pid);
        verifiedProofs.push({ proof_id: pid, status: 'verified', candidate_sha: cand, freshness: String(p.applicability || 'current'), provenance: `decapod.proof:${pid}` });
      } else {
        unresolvedChecks.push({ check_id: pid, label: String(p.kind || p.label || pid), status: st || 'unresolved', candidate_sha: cand, provenance: `decapod.proof:${pid}` });
      }
    }

    let matchedTask = null;
    if (sTask) {
      for (const t of rawTasks) {
        if (!t || t.id !== sTask) continue;
        matchedTask = t;
        if (t.verification_state !== 'verified' && verifiedProofs.length === 0) {
          unresolvedChecks.push({ check_id: `task:${t.id}:verification`, label: `Task verification gate (${t.id})`, status: String(t.verification_state || 'unverified'), candidate_sha: selRev, provenance: `decapod.task:${t.id}` });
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
    if (bindingState === 'unbound_external') sourceGaps.push({ code: 'unbound_external_session', severity: 'warning', summary: 'External session has no verified Decapod repo/task/revision binding.' });
    if (revMatch === 'mismatch') sourceGaps.push({ code: 'revision_mismatch', severity: 'warning', summary: `Observed revision ${obsRev.slice(0, 12)} differs from selected revision ${selRev.slice(0, 12)}.` });
    if (freshness === 'offline') sourceGaps.push({ code: 'source_offline', severity: 'warning', summary: 'External observation source is offline; cached spans are stale.' });
    else if (freshness === 'stale') sourceGaps.push({ code: 'source_stale', severity: 'warning', summary: 'External observation source is stale.' });
    if (tree.anomalies.deduplicated_spans > 0) sourceGaps.push({ code: 'duplicate_spans_deduplicated', severity: 'info', summary: `Deduplicated ${tree.anomalies.deduplicated_spans} duplicate span(s).`, span_ids: tree.anomalies.duplicate_span_ids });
    if (tree.anomalies.orphaned_spans > 0) sourceGaps.push({ code: 'lost_or_orphaned_spans', severity: 'warning', summary: `${tree.anomalies.orphaned_spans} span(s) reference a missing parent span.`, span_ids: tree.anomalies.orphan_span_ids });
    if (tree.anomalies.late_spans > 0) sourceGaps.push({ code: 'late_spans', severity: 'info', summary: `${tree.anomalies.late_spans} span(s) arrived out of chronological order.`, span_ids: tree.anomalies.late_span_ids });
    if (tree.anomalies.cyclic_refs_broken > 0) sourceGaps.push({ code: 'cyclic_span_refs_broken', severity: 'warning', summary: `Broke ${tree.anomalies.cyclic_refs_broken} cyclic parent_span_id reference(s).`, span_ids: tree.anomalies.cyclic_span_ids });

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
      const hasOtherNonUnrun = unresolvedChecks.some((c) => c.status !== 'no_checks_run' && !String(c.check_id || '').startsWith('task:'));
      if (hasFailed) {
        verStatus = 'failed_checks';
        explanation = 'Required Decapod verification checks failed; execution activity does not override failed checks.';
      } else if (unrunChecks.length > 0 && !hasOtherNonUnrun) {
        verStatus = 'no_checks_run';
        explanation = 'Required Decapod verification checks have not been run; unrun checks remain unknown and never pass.';
      } else {
        verStatus = 'unresolved_checks';
        explanation = 'Decapod verification checks remain unresolved; execution activity is not admission or completion.';
      }
      authGaps.push({ code: 'unresolved_decapod_checks', severity: 'warning', summary: `${unresolvedChecks.length} Decapod check(s) remain unresolved.` });
    } else if (verifiedProofs.length > 0 && bindingState === 'bound_verified') {
      verStatus = 'verified_exact_candidate';
      exactVerified = true;
      explanation = 'Independently verified by canonical Decapod proof for the exact eligible candidate.';
    } else {
      authGaps.push({ code: 'missing_canonical_proof', severity: 'info', summary: 'No canonical Decapod proof is linked yet.' });
    }

    // Build 4-column Outcome, Resource & Proof Projection (compact per-attempt + aggregate, suppressed cost_per_outcome).
    const attemptMap = new Map();
    let hasGreenCommand = false;
    let hasCompaction = false;
    let hasStalled = false;
    let retryCount = 0;
    const childHasDurSet = new Set();
    const childHasTokSet = new Set();
    const childHasCostSet = new Set();
    for (const sp of tree.chronological) {
      if (sp.parent_span_id) {
        if (sp.duration_ms?.value !== null && sp.duration_ms?.value !== undefined) childHasDurSet.add(sp.parent_span_id);
        if (sp.input_tokens?.value !== null || sp.output_tokens?.value !== null || sp.cache_read_tokens?.value !== null || sp.cache_write_tokens?.value !== null) childHasTokSet.add(sp.parent_span_id);
        if (sp.cost_usd?.value !== null && sp.cost_usd?.value !== undefined) childHasCostSet.add(sp.parent_span_id);
      }
    }
    for (const sp of tree.chronological) {
      if (sp.late_arrival) {
        lateCorrections.push({
          ref_id: sp.span_id,
          source: sp.adapter_id || sAdapter,
          summary: sp.title,
          recorded_at: sp.started_at || '',
          effect: 'late_span_observed',
        });
      }
      if (sp.kind === 'retry' || sp.status === 'retry') retryCount += 1;
      if (sp.kind === 'context_compaction') hasCompaction = true;
      if (sp.status === 'stalled' || sp.status === 'blocked') hasStalled = true;
      if ((sp.kind === 'tool_call' || sp.kind === 'model_call' || sp.kind === 'child_run') && (sp.status === 'ok' || sp.status === 'pass' || sp.status === 'passed' || sp.status === 'completed')) {
        hasGreenCommand = true;
      }
      const attNum = sp.attempt > 0 ? sp.attempt : 1;
      let a = attemptMap.get(attNum);
      if (!a) {
        a = {
          attempt: attNum, spanCount: 0, hasFailed: false, hasRetry: false, hasActive: false, hasCompleted: false, qualifiedVerify: false,
          durSum: 0, durCnt: 0, durEst: false, inSum: 0, inCnt: 0, outSum: 0, outCnt: 0, crSum: 0, crCnt: 0, cwSum: 0, cwCnt: 0, tokEst: false,
          costSum: 0, costCnt: 0, costEst: false,
        };
        attemptMap.set(attNum, a);
      }
      a.spanCount += 1;
      if (sp.status === 'fail' || sp.status === 'failed' || sp.status === 'error') a.hasFailed = true;
      else if (sp.status === 'retry' || sp.kind === 'retry') a.hasRetry = true;
      else if (sp.status === 'running' || sp.status === 'active') a.hasActive = true;
      else if (sp.status === 'ok' || sp.status === 'pass' || sp.status === 'passed' || sp.status === 'completed') a.hasCompleted = true;
      if (sp.independently_verified) a.qualifiedVerify = true;
      if (!childHasDurSet.has(sp.span_id) && sp.duration_ms?.value !== null && sp.duration_ms?.value !== undefined) {
        a.durSum += sp.duration_ms.value; a.durCnt += 1; if (sp.duration_ms.status === 'estimated') a.durEst = true;
      }
      if (!childHasTokSet.has(sp.span_id)) {
        if (sp.input_tokens?.value !== null && sp.input_tokens?.value !== undefined) { a.inSum += sp.input_tokens.value; a.inCnt += 1; if (sp.input_tokens.status === 'estimated') a.tokEst = true; }
        if (sp.output_tokens?.value !== null && sp.output_tokens?.value !== undefined) { a.outSum += sp.output_tokens.value; a.outCnt += 1; if (sp.output_tokens.status === 'estimated') a.tokEst = true; }
        if (sp.cache_read_tokens?.value !== null && sp.cache_read_tokens?.value !== undefined) { a.crSum += sp.cache_read_tokens.value; a.crCnt += 1; }
        if (sp.cache_write_tokens?.value !== null && sp.cache_write_tokens?.value !== undefined) { a.cwSum += sp.cache_write_tokens.value; a.cwCnt += 1; }
      }
      if (!childHasCostSet.has(sp.span_id) && sp.cost_usd?.value !== null && sp.cost_usd?.value !== undefined) {
        a.costSum += sp.cost_usd.value; a.costCnt += 1; if (sp.cost_usd.status === 'estimated' || sp.cost_basis === 'list_equivalent_estimate') a.costEst = true;
      }
    }

    const sortedAttNums = Array.from(attemptMap.keys()).sort((x, y) => x - y);
    let failedAttempts = 0;
    let latestAttemptState = 'unknown';
    const mkAttInt = (sum, cnt, est, unit, attNum) => (cnt === 0
      ? { value: null, unit, status: 'unknown', denominator: `attempt ${attNum}`, provenance: 'not_observed' }
      : { value: Math.round(sum), unit, status: sessionStale ? 'stale' : (est ? 'estimated' : 'observed'), denominator: `attempt ${attNum}`, provenance: sAdapter });

    const attempts = sortedAttNums.map((attNum) => {
      const a = attemptMap.get(attNum);
      let state = 'unknown';
      if (a.hasFailed) { state = 'failed'; failedAttempts += 1; }
      else if (a.hasActive) state = 'active';
      else if (a.hasRetry) state = 'retry';
      else if (a.hasCompleted) state = 'completed';
      latestAttemptState = state;
      const costUsd = a.costCnt > 0
        ? { value: Math.round(a.costSum * 100000) / 100000, unit: 'usd', status: sessionStale ? 'stale' : ((a.costEst || tree.usage.cost_basis === 'list_equivalent_estimate') ? 'estimated' : 'observed'), denominator: `attempt ${attNum}`, provenance: sAdapter }
        : { value: null, unit: 'usd', status: 'unknown', denominator: `attempt ${attNum}`, provenance: 'not_observed' };
      return {
        attempt: attNum,
        state,
        span_count: a.spanCount,
        duration_ms: mkAttInt(a.durSum, a.durCnt, a.durEst, 'ms', attNum),
        input_tokens: mkAttInt(a.inSum, a.inCnt, a.tokEst, 'tokens', attNum),
        output_tokens: mkAttInt(a.outSum, a.outCnt, a.tokEst, 'tokens', attNum),
        cache_read_tokens: mkAttInt(a.crSum, a.crCnt, a.tokEst, 'tokens', attNum),
        cache_write_tokens: mkAttInt(a.cwSum, a.cwCnt, a.tokEst, 'tokens', attNum),
        cost_usd: costUsd,
        qualified_outcome: Boolean(exactVerified && a.qualifiedVerify && !a.hasFailed),
      };
    });

    const costClass = chNormalizeCostClass(tree.usage.cost_basis);
    const qualifiedOutcomeCount = exactVerified ? 1 : 0;
    const costPerOutcome = {
      value: null,
      unit: 'usd_per_outcome',
      status: 'unknown',
      denominator: qualifiedOutcomeCount,
      denominator_status: 'unknown',
      display_allowed: false,
      suppression_reason: '',
    };
    if (qualifiedOutcomeCount === 0) {
      costPerOutcome.suppression_reason = 'Denominator is unknown/zero: no independently qualified outcome exists for this candidate.';
    } else if (tree.usage.cost_usd?.value === null || tree.usage.cost_usd?.value === undefined || tree.usage.cost_usd?.status === 'unknown') {
      costPerOutcome.denominator_status = 'observed';
      costPerOutcome.suppression_reason = 'Resource cost is unknown; unknown cost is never coerced to zero.';
    } else if (costClass === 'included_subscription' || costClass === 'local' || costClass === 'unknown') {
      costPerOutcome.denominator_status = 'observed';
      costPerOutcome.suppression_reason = `Cost class ${costClass} does not represent metered per-outcome spend.`;
    } else {
      costPerOutcome.value = Math.round((tree.usage.cost_usd.value / qualifiedOutcomeCount) * 100000) / 100000;
      costPerOutcome.status = tree.usage.cost_usd.status;
      costPerOutcome.denominator_status = 'observed';
      costPerOutcome.display_allowed = true;
    }

    const requestedState = matchedTask ? String(matchedTask.status || 'requested').toLowerCase() : (sTask && bindingState !== 'unbound_external' ? 'requested' : 'untracked_external');
    const acceptedState = matchedTask ? 'accepted' : (sTask && bindingState !== 'unbound_external' ? 'unknown' : 'unaccepted');
    const completionStatus = exactVerified
      ? 'qualified'
      : ((hasGreenCommand && unresolvedChecks.length > 0 && verStatus === 'unresolved_checks') ? 'unqualified_green_activity_unmet_predicate' : verStatus);

    const pubOutcome = {
      status: (!snapLive || bindingState === 'unbound_external') ? 'unknown' : ((exactVerified && publishedRef) ? 'published' : 'unpublished'),
      published: Boolean(snapLive && bindingState !== 'unbound_external' && exactVerified && publishedRef),
      published_ref: (exactVerified && publishedRef) ? publishedRef : '',
      candidate_sha: (exactVerified && publishedCandSha) ? publishedCandSha : selRev,
      explanation: (!snapLive || bindingState === 'unbound_external')
        ? 'Publication status is unknown because the session is unbound or the Decapod snapshot is not live.'
        : ((exactVerified && publishedRef)
          ? 'Published outcome bound to independently qualified exact candidate revision.'
          : 'Candidate has no canonical publication receipt bound to the exact revision.'),
    };

    const activityState = tree.chronological.length === 0 ? 'no_activity_observed' : (sessionStale ? 'stale_observation' : (hasStalled ? 'stalled' : (retryCount > 0 ? 'retries_observed' : (hasCompaction ? 'compaction_observed' : 'spans_completed'))));

    const outcomeProjection = {
      requested_accepted_observed_work: {
        requested_state: requestedState,
        accepted_state: acceptedState,
        observed_activity_state: activityState,
        attempt_state: latestAttemptState,
        compaction_observed: hasCompaction,
        stalled_observed: hasStalled,
        late_correction_observed: lateCorrections.length > 0,
        late_corrections: lateCorrections,
        authority_note: 'Activity and authorization are distinct from independent proof; read-only external observations never authorize work.',
      },
      actual_resource_consumption: {
        elapsed_ms: tree.usage.duration_ms,
        input_tokens: tree.usage.input_tokens,
        output_tokens: tree.usage.output_tokens,
        cache_read_tokens: tree.usage.cache_read_tokens,
        cache_write_tokens: tree.usage.cache_write_tokens,
        cost_usd: tree.usage.cost_usd,
        cost_class: costClass,
        cost_disclosure: tree.usage.cost_disclosure,
        attempts,
        aggregate: {
          total_attempts: attempts.length,
          failed_attempts: failedAttempts,
          retry_count: retryCount,
          deduplicated_spans: tree.anomalies.deduplicated_spans,
          double_counting_prevented: true,
        },
        cost_per_outcome: costPerOutcome,
      },
      independently_qualified_completion: {
        status: completionStatus,
        qualified: exactVerified,
        eligible_candidate_sha: selRev,
        exact_revision_bound: bindingState === 'bound_verified' && revMatch === 'exact',
        unrun_checks: unrunChecks,
        unresolved_predicates: unresolvedChecks,
        unrelated_receipts: unrelatedReceipts,
        verified_proofs: verifiedProofs,
        late_corrections: lateCorrections,
        explanation,
      },
      published_outcome: pubOutcome,
    };

    if (harnessFilter && harnessFilter !== 'all' && sHarness !== harnessFilter) continue;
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
        activity_status: activityState,
        decapod_verification_status: verStatus,
        eligible_candidate_sha: selRev,
        exact_candidate_verified: exactVerified,
        activity_never_proves_completion: true,
        unresolved_checks: unresolvedChecks,
        verified_proofs: verifiedProofs,
        authority_evidence_gaps: authGaps,
        explanation,
      },
      outcome_projection: outcomeProjection,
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
    authorization_scope: authMode === 'hosted' ? 'hosted_authorized' : 'local_readonly',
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
  repoId = 'DecapodLabs/darkmatter',
  headSha = 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
  otherSha = 'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',
} = {}) {
  const count = Math.max(100, Math.floor(Number(eventCount) || 25000));
  const spans25k = new Array(count);
  for (let i = 0; i < count; i++) {
    const isRoot = i % 10 === 0;
    const kind = isRoot ? 'model_call' : (i % 10 === 4 ? 'retry' : (i % 10 === 7 ? 'context_compaction' : (i % 10 === 9 ? 'handoff' : 'tool_call')));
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

export function mountDarkmatter(container, options = {}) {
  if (!container) {
    throw new Error('Darkmatter.mount requires a target container element');
  }
  const doc = container.ownerDocument || (typeof document !== 'undefined' ? document : null);
  if (!doc) {
    throw new Error('Darkmatter.mount requires a DOM document');
  }
  const win = doc.defaultView;
  const pollMs = typeof options.pollIntervalMs === 'number' ? options.pollIntervalMs : 0;

  const hasManifoldProvider = typeof options.fetchManifold === 'function' || Boolean(options.manifold);
  const hasExplorerProvider = typeof options.fetchExplorer === 'function' || Boolean(options.explorer);
  const resolvedInitialLens = options.initialLens
    ? String(options.initialLens)
    : (hasManifoldProvider ? 'manifold' : 'evolution');
  const remoteViewConfig = normalizeRemoteViewOption(options.remoteView);

  const state = {
    unmounted: false,
    title: options.title || 'Darkmatter',
    mode: options.mode || 'local',
    theme: resolveInitialTheme(options.theme, win),
    density: resolveInitialDensity(options.density, win),
    reducedMotion: resolveInitialReducedMotion(options.reducedMotion, win),
    repositories: Array.isArray(options.repositories) ? options.repositories.slice() : [],
    horizon: options.horizon || null,
    discovery: normalizeDiscoveryReport(options.discovery || options.horizon?.discovery || null),
    selectedRepoId: options.selectedRepoId || (Array.isArray(options.repositories) && options.repositories[0] ? options.repositories[0].id : ''),
    lens: resolvedInitialLens,
    zoomLevel: typeof options.initialZoomLevel === 'number' ? options.initialZoomLevel : 1,
    evolutionView: ['capsules', 'map', 'canvas', 'list', 'delivery'].includes(options.initialEvolutionView) ? options.initialEvolutionView : 'capsules',
    evolutionCapsuleId: '',
    evolutionCapsulePage: 0,
    evolutionMapData: isEvolutionMapProjection(options.evolutionMap) ? options.evolutionMap : null,
    evolutionMapLoading: false,
    evolutionMapError: null,
    evolutionMapZoom: 1,
    evolutionMapPanX: 0,
    evolutionMapPanY: 0,
    evolutionMapCapsuleId: '',
    evolutionMapFocusId: '',
    evolutionMapRelationKind: 'all',
    evolutionMapDisclosure: 'overview',
    evolutionMapEpoch: 0,
    evolutionMapAbortCtrl: null,
    liveCapsulesData: options.liveEvolutionCapsules || null,
    liveCapsulesBaselineRef: options.initialBaselineRef || '',
    liveCapsulesLoading: false,
    liveCapsulesError: '',
    liveCapsulesEpoch: 0,
    liveCapsulesAbortCtrl: null,
    selectedWellId: '',
    horizonView: options.initialHorizonView || ((typeof options.fetchAssembly === 'function' || options.assembly) ? 'estate' : 'cards'),
    attentionOpen: false,
    attentionFilter: 'all',
    showInferredEdges: false,
    frozen: false,
    compareMode: 'off',

    camZoom: 1,
    camPanX: 0,
    camPanY: 0,

    manifoldAvailable: hasManifoldProvider,
    manifoldData: options.manifold || null,
    manifoldLoading: hasManifoldProvider && !options.manifold,
    manifoldError: null,
    manifoldView: ['network', 'matrix', 'territory', 'lineage', 'strata'].includes(options.initialManifoldView) ? options.initialManifoldView : 'network',
    manifoldPerspective: ['accepted', 'emerging', 'proposed'].includes(options.initialPerspective) ? options.initialPerspective : 'accepted',
    manifoldFilterOpen: false,
    manifoldSignalsOpen: false,
    manifoldTimelineOpen: false,
    territoryMetric: 'approx_lines',
    manifoldRev: options.initialRev || '',
    manifoldCompareMode: Boolean(options.initialCompareRev),
    manifoldCompareRev: options.initialCompareRev || '',
    manifoldLimit: 80,
    manifoldCursor: '',
    manifoldProjectionCursor: '',
    manifoldProjectionLimit: 80,
    manifoldSelectionUnavailable: false,
    manifoldInitialInspection: Boolean(options.initialInspectComponent || options.initialInspectCollision),
    manifoldSelectedComponent: options.initialIsolate || options.initialInspectComponent || '',
    manifoldIsolated: options.initialIsolate || '',
    manifoldLayerSlice: options.initialLayer || '',
    manifoldSearch: '',
    manifoldDirectoryOpen: false,
    manifoldShowAllEdges: false,
    manifoldRepresentation: 'network',
    manifoldMatrixRows: 0,
    manifoldMatrixColumns: 0,
    manifoldLineagePage: 0,
    manifoldShowPotential: true,
    manifoldCamZoom: 1,
    manifoldCamPanX: 0,
    manifoldCamPanY: 0,
    manifoldLineageCache: new Map(),
    manifoldLineageEpoch: 0,
    manifoldLineageRequest: '',
    manifoldLineageError: '',
    manifoldEpoch: 0,
    manifoldAbortCtrl: null,
    manifoldLineageAbortCtrl: null,

    manifoldAssemblyMode: Boolean(options.initialAssemblyMode),
    assemblyData: options.assembly || null,
    assemblyLayout: 'map',
    assemblyLoading: false,
    assemblyError: null,
    assemblyRepos: options.initialAssemblyRepos || '',
    assemblyAbortCtrl: null,

    explorerAvailable: hasExplorerProvider,
    explorerData: (options.explorer && options.explorer.schema_version === EXPLORER_SCHEMA_VERSION) ? options.explorer : null,
    explorerLoading: false,
    explorerError: '',
    explorerWorktree: options.initialWorktree || '',
    explorerBaseline: options.initialBaseline || '',
    explorerStateFilter: 'all',
    explorerSelectedPath: '',
    explorerIncludePatch: false,
    explorerSelectedOutcome: '',
    explorerEpoch: 0,
    explorerAbortCtrl: null,
    workView: ['board', 'list', 'execution'].includes(options.initialWorkView) ? options.initialWorkView : 'board',
    crossHarnessOptIn: Boolean(options.crossHarnessOptIn),
    crossHarnessMode: options.initialCrossHarnessMode === 'chronological' ? 'chronological' : 'waterfall',
    crossHarnessSessionId: '',
    crossHarnessHarnessFilter: 'all',
    crossHarnessSearch: '',
    crossHarnessWindowOffset: 0,
    crossHarnessSelectedSpanId: '',
    crossHarnessCollapsedParents: new Set(),
    crossHarnessExpandedSpans: new Set(),
    crossHarnessCopiedRef: '',
    crossHarnessPriorSelection: null,
    crossHarnessRemoteData: null,
    crossHarnessLoading: false,
    crossHarnessError: '',
    topologyView: 'map',
    atlasData: options.atlas || null,
    atlasScope: normalizeAtlasScope(options.initialAtlasScope || 'repository'),
    atlasScopeId: String(options.initialAtlasScopeId || ''),
    atlasRetainedIntents: Array.isArray(options.initialRetainedIntents) ? options.initialRetainedIntents.slice() : [],
    atlasRetainedEvidence: Array.isArray(options.initialRetainedEvidence) ? options.initialRetainedEvidence.slice() : [],
    atlasLoading: false,
    atlasError: '',
    atlasEpoch: 0,
    atlasAbortCtrl: null,
    workVerifyFilter: 'all',
    search: '',
    coverageStateFilter: 'all',
    coverageSearch: '',
    coverageCompact: false,
    coverageShowGraph: true,
    intentCoverageData: isIntentCoverageProjection(options.intentCoverage) ? options.intentCoverage : null,
    intentCoverageError: '',
    cockpitSearch: '',
    cockpitStateFilter: 'all',
    cockpitAgentFilter: 'all',
    cockpitData: null,
    cockpitLoading: false,
    cockpitError: '',
    cockpitEpoch: 0,
    tierFilter: 'milestone',
    scrubSeq: null,
    pulseWindowOffset: 0,
    workListWindowOffset: 0,
    eventCoverageOpen: false,

    activityData: options.activity || null,
    activityEvents: Array.isArray(options.activity?.events) ? mergeActivityEvents([], options.activity.events) : [],
    activityLoading: false,
    activityError: '',
    activityKindFilter: 'all',
    activityAgentFilter: '',
    activityWindowFilter: '',
    activityFrozenAt: '',
    activityFrozenView: null,
    activityPendingLiveCount: 0,
    activityResumeCursor: options.activity?.window?.resume_cursor || '',
    activityNextCursor: options.activity?.window?.next_cursor || '',
    activityHasMore: Boolean(options.activity?.window?.has_more),
    activityEpoch: 0,
    activityAbortCtrl: null,
    proofFilter: 'all',
    proofResultFilter: '',
    constellationFilter: 'all',
    constellationData: null,
    constellationEpoch: 0,
    constellationAbortCtrl: null,
    contextFilter: 'all',
    contextGraphOpen: true,

    rosterOpen: false,
    inspector: null,
    cmdkOpen: false,
    cmdkQuery: '',

    amnionAvailable: !remoteViewConfig && Boolean(options.amnion && typeof options.amnion.mountPanel === 'function'),
    amnionOpen: !remoteViewConfig && Boolean(options.amnion && typeof options.amnion.mountPanel === 'function' && options.initialAmnionOpen),
    amnionAttention: '',

    cloudConnectAvailable: !remoteViewConfig && Boolean(options.cloudConnect && options.mode !== 'cloud'),

    remoteView: remoteViewConfig,
    remoteAuthError: null,
    cloudModalOpen: false,
    cloudModalTab: 'upgrade',
    cloudStatus: null,
    cloudStatusLoading: false,
    cloudActionNotice: '',
    cloudAuthUrl: '',
    cloudBillingUrl: '',
    cloudMemberHandle: '',
    cloudMemberSlot: '',
    cloudFleetActive: false,
    loading: true,
    seatRequired: false,
    seatNotice: '',
    error: null,
    snapshot: normalizeSnapshot({
      source: { mode: 'disconnected', freshness: 'disconnected', notice: 'Connecting read-only snapshot…' },
    }),
    observationContinuity: null,
    eventSequenceCoverage: null,
    requestEpoch: 0,
    abortCtrl: null,
    pollTimer: null,
  };

  clearNode(container);
  const root = createEl(doc, 'div', 'dm-root');
  root.setAttribute('data-darkmatter-version', VERSION);
  root.setAttribute('data-theme', state.theme);
  root.setAttribute('data-density', state.density);
  root.setAttribute('data-reduced-motion', String(state.reducedMotion));
  container.appendChild(root);

  const skipLink = createEl(doc, 'a', 'dm-skip-link', 'Skip to main workspace');
  skipLink.href = '#dm-main-content';
  skipLink.setAttribute('data-action', 'skip-to-content');
  skipLink.addEventListener('click', (ev) => {
    ev.preventDefault?.();
    workspaceRef.focus({ preventScroll: true });
  });

  const headerRegion = createEl(doc, 'div', 'dm-render-region');
  const workspaceRef = createEl(doc, 'main', 'dm-workspace');
  workspaceRef.setAttribute('id', 'dm-main-content');
  workspaceRef.setAttribute('tabindex', '-1');
  const workspaceShell = state.amnionAvailable ? createEl(doc, 'div', 'dm-workspace-shell') : null;
  const overlayRegion = createEl(doc, 'div', 'dm-render-region');
  if (workspaceShell) workspaceShell.appendChild(workspaceRef);
  root.appendChild(skipLink);
  root.appendChild(headerRegion);
  root.appendChild(workspaceShell || workspaceRef);
  root.appendChild(overlayRegion);

  let amnionPanelNode = null;
  let amnionCtrl = null;
  let amnionCustodyRefreshTimer = null;
  let snapshotRequest = null;
  let snapshotSubscription = null;
  let quickJumpInvoker = null;
  let inspectorInvoker = null;
  let horizonAssemblyOrigin = null;
  let assemblyRequestEpoch = 0;

  const glidingPills = createGlidingPillController({ win, reducedMotion: () => state.reducedMotion });
  const affectiveSurfaces = installAffectiveSurfaceDelegation(root, { win, reducedMotion: () => state.reducedMotion });
  const manifoldPulse = createKineticPulseController({ win, reducedMotion: () => state.reducedMotion, durationMs: 1350 });
  let lastManifoldPulseKey = '';
  let lastInspectorRevealKey = '';
  let inspectorRevealCtrl = null;

  function amnionAvailableForSource() {
    const source = state.snapshot.source;
    return state.amnionAvailable && !state.loading && !source.replayed && source.freshness !== 'disconnected'
      && (!source.local_state || source.local_state === 'ready');
  }

  function toggleAmnion(forceOpen) {
    if (state.unmounted || !amnionAvailableForSource()) return;
    const next = typeof forceOpen === 'boolean' ? forceOpen : !state.amnionOpen;
    state.amnionOpen = next;
    if (amnionCtrl && typeof amnionCtrl.setOpen === 'function') {
      amnionCtrl.setOpen(next);
    }
    render();
  }

  function extractCorrelationFromInspector(kind, data) {
    if (!data || typeof data !== 'object') return null;
    const taskId = String(
      data.task_id
      || (kind === 'task' || kind === 'gravity_well' ? data.id : '')
      || (kind === 'proof' ? data.target_ref : '')
      || data.current_task_id
      || '',
    );
    const agentId = String(data.agent_id || (kind === 'agent' ? data.id : '') || data.owner || data.assigned_to || '');
    const branch = String(data.branch || data.workspace_branch || '');
    if (!taskId && !agentId && !branch) return null;
    return { taskId, agentId, branch };
  }

  function handleAmnionJump({ lens, taskId, branch, commitSha, agentId } = {}) {
    if (state.unmounted) return;
    if (lens && LENSES.some((l) => l.id === lens)) {
      state.lens = lens;
    }
    if (lens === 'manifold' && commitSha && typeof options.fetchManifold === 'function') {
      setManifoldRev(commitSha);
      return;
    }
    if (lens === 'evolution' && taskId) {
      const well = (state.snapshot.gravity_wells || []).find((w) => w.id === taskId || (Array.isArray(w.task_ids) && w.task_ids.includes(taskId)));
      if (well) {
        setZoomLevel(2, well.id);
        return;
      }
    }
    if (lens === 'topology' && (branch || taskId)) {
      const ws = state.snapshot.workspaces.find((w) => (branch && w.branch === branch) || (taskId && w.task_id === taskId));
      if (ws) {
        openInspector('workspace', ws.branch || ws.id, ws);
        return;
      }
    }
    if (lens === 'proofs' && taskId) {
      const prf = state.snapshot.proofs.find((p) => p.target_ref === taskId);
      if (prf) {
        openInspector('proof', prf.id || prf.kind, prf);
        return;
      }
    }
    if (taskId) {
      const task = state.snapshot.tasks.find((t) => t.id === taskId);
      if (task) {
        openInspector('task', task.title || task.id, task);
        return;
      }
    }
    if (agentId) {
      const ag = state.snapshot.agents.find((a) => a.agent_id === agentId);
      if (ag) {
        openInspector('agent', ag.agent_id, ag);
        return;
      }
    }
    if (lens === 'manifold' && !state.manifoldData && typeof options.fetchManifold === 'function') {
      refreshManifold();
    } else {
      render();
    }
  }

  function buildSelectionContext(kind, title, data) {
    const entityId = String(
      (data && data.component && data.component.id)
      || (data && data.edge && data.edge.id)
      || (data && data.id)
      || title
      || '',
    );
    const label = String(
      (data && data.component && (data.component.label || data.component.id))
      || (data && data.edge && `${data.edge.from} -> ${data.edge.to}`)
      || title
      || entityId,
    );
    return {
      schema_version: 'selection.context.v1',
      repo_id: state.selectedRepoId || (state.snapshot && state.snapshot.source && state.snapshot.source.repository) || '',
      accepted_rev: (state.manifoldData && state.manifoldData.selected_rev) || (state.snapshot && state.snapshot.source && state.snapshot.source.head_sha) || '',
      entity_kind: String(kind || 'entity'),
      entity_id: entityId,
      label,
      perspective: state.lens === 'manifold' ? state.manifoldPerspective : 'accepted',
      freshness: (state.snapshot && state.snapshot.source && state.snapshot.source.freshness) || 'live',
    };
  }

  function invokeAmnionWithContext(kind, title, data, mode = 'read_only') {
    if (!state.amnionAvailable || !amnionCtrl) return;
    const ctx = buildSelectionContext(kind, title, data);
    state.inspector = null;
    if (typeof amnionCtrl.setSelectionContext === 'function') {
      try {
        amnionCtrl.setSelectionContext(ctx, { openComposer: true, mode });
      } catch (_) {

      }
    }
    toggleAmnion(true);
  }

  if (state.amnionAvailable) {
    amnionPanelNode = createEl(doc, 'aside', 'dm-amnion-panel');
    amnionPanelNode.setAttribute('data-panel', 'amnion');
    amnionPanelNode.setAttribute('aria-label', 'Amnion governed intent panel');
    amnionCtrl = options.amnion.mountPanel(amnionPanelNode, {
      adapter: options.amnion,
      doc,
      initialRepoId: state.selectedRepoId,
      initialOpen: state.amnionOpen,
      fetchPortfolioInbox: options.fetchInbox,
      onAttentionChange(info) {
        if (state.unmounted) return;
        const nextLevel = (info && info.level) ? String(info.level) : '';
        if (nextLevel !== state.amnionAttention) {
          state.amnionAttention = nextLevel;
          render();
        }
      },
      onJumpToDarkmatter: handleAmnionJump,
      onRepoInitialized(repoId) {
        if (state.unmounted) return;
        Promise.resolve(typeof options.fetchRepositories === 'function' ? options.fetchRepositories() : null)
          .then((list) => {
            if (state.unmounted) return;
            if (Array.isArray(list)) state.repositories = list;
            if (repoId) {
              setRepository(repoId);
            } else {
              render();
            }
          })
          .catch(() => {
            if (!state.unmounted && repoId) setRepository(repoId);
          });
      },
      onCustodyActivity() {
        if (state.unmounted || amnionCustodyRefreshTimer) return;
        amnionCustodyRefreshTimer = setTimeout(() => {
          amnionCustodyRefreshTimer = null;
          if (!state.unmounted) refresh();
        }, 400);
      },
      onTodoCreated() {
        if (!state.unmounted) refresh();
      },
      onClose() {
        toggleAmnion(false);
      },
    });
  }

  function notifyTheme() {
    root.setAttribute('data-theme', state.theme);
    root.setAttribute('data-density', state.density);
    root.setAttribute('data-reduced-motion', String(state.reducedMotion));
    if (typeof options.onThemeChange === 'function') {
      try {
        options.onThemeChange(state.theme);
      } catch (_) {

      }
    }
  }
  notifyTheme();

  function cancelSnapshotRequest() {
    state.requestEpoch++;
    state.abortCtrl?.abort();
    state.abortCtrl = null;
    snapshotRequest = null;
  }

  function cancelInFlight() {
    cancelSnapshotRequest();
    if (state.manifoldAbortCtrl) {
      try {
        state.manifoldAbortCtrl.abort();
      } catch (_) {

      }
      state.manifoldAbortCtrl = null;
    }
    if (state.manifoldLineageAbortCtrl) {
      try {
        state.manifoldLineageAbortCtrl.abort();
      } catch (_) {

      }
      state.manifoldLineageAbortCtrl = null;
    }
    if (state.atlasAbortCtrl) {
      try {
        state.atlasAbortCtrl.abort();
      } catch (_) {

      }
      state.atlasAbortCtrl = null;
    }
    if (state.activityAbortCtrl) {
      try {
        state.activityAbortCtrl.abort();
      } catch (_) {

      }
      state.activityAbortCtrl = null;
    }
    if (state.explorerAbortCtrl) {
      try {
        state.explorerAbortCtrl.abort();
      } catch (_) {

      }
      state.explorerAbortCtrl = null;
    }
    if (state.evolutionMapAbortCtrl) {
      try {
        state.evolutionMapAbortCtrl.abort();
      } catch (_) {

      }
      state.evolutionMapAbortCtrl = null;
    }
    if (state.liveCapsulesAbortCtrl) {
      try {
        state.liveCapsulesAbortCtrl.abort();
      } catch (_) {

      }
      state.liveCapsulesAbortCtrl = null;
    }
  }

  async function refreshEvolutionMap() {
    if (state.unmounted) return state.evolutionMapData;
    if (typeof options.fetchEvolutionMap !== 'function') {
      state.evolutionMapLoading = false;
      return state.snapshot?.evolution_map || state.evolutionMapData;
    }
    if (state.evolutionMapAbortCtrl) {
      try { state.evolutionMapAbortCtrl.abort(); } catch (_) {   }
      state.evolutionMapAbortCtrl = null;
    }
    const epoch = ++state.evolutionMapEpoch;
    const ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null;
    state.evolutionMapAbortCtrl = ctrl;
    const repoId = state.selectedRepoId;
    state.evolutionMapLoading = true;
    state.evolutionMapError = null;
    renderWorkspaceOnly();
    try {
      const payload = await options.fetchEvolutionMap(repoId, {
        capsule: state.evolutionMapCapsuleId || '',
        relationKind: state.evolutionMapRelationKind === 'all' ? '' : state.evolutionMapRelationKind,
        focus: state.evolutionMapFocusId || '',
        signal: ctrl ? ctrl.signal : undefined,
      });
      if (state.unmounted || epoch !== state.evolutionMapEpoch || repoId !== state.selectedRepoId) {
        return state.evolutionMapData;
      }
      if (isEvolutionMapProjection(payload)) {
        state.evolutionMapData = payload;
        state.evolutionMapError = null;
      } else {
        state.evolutionMapData = null;
        state.evolutionMapError = 'Evolution map response did not satisfy source-backed schema darkmatter.evolution_map.v1.';
      }
    } catch (err) {
      if (state.unmounted || epoch !== state.evolutionMapEpoch || repoId !== state.selectedRepoId) {
        return state.evolutionMapData;
      }
      if (err && err.name === 'AbortError') return state.evolutionMapData;
      state.evolutionMapError = (err && err.message) ? String(err.message) : 'Unable to load evolution map.';
    } finally {
      if (epoch === state.evolutionMapEpoch) {
        state.evolutionMapLoading = false;
        state.evolutionMapAbortCtrl = null;
        renderWorkspaceOnly();
      }
    }
    return state.evolutionMapData;
  }

  function unsubscribeSnapshot() {
    const close = snapshotSubscription?.close;
    snapshotSubscription = null;
    try {
      if (typeof close === 'function') close();
    } catch (_) {

    }
  }

  function subscribeToSnapshot() {
    if (typeof options.subscribeSnapshot !== 'function') return;
    const subscription = { watermark: null, close: null };
    snapshotSubscription = subscription;
    const interrupted = () => {
      if (snapshotSubscription !== subscription || state.observationContinuity?.phase === 'polling') return;
      state.observationContinuity = { phase: 'polling', needsSnapshot: true };
      render();
    };
    const invalidate = (watermark, connected, cursorStatus) => {
      if (snapshotSubscription !== subscription) return;
      const phase = state.observationContinuity?.phase;
      const cursorReset = cursorStatus === 'cursor_reset';
      const superseded = connected && (cursorStatus === 'superseded' || cursorReset);
      if (!connected && !cursorReset && watermark === subscription.watermark && phase !== 'polling') return;
      subscription.watermark = watermark;
      if (cursorReset) {
        state.eventSequenceCoverage = null;
        state.pulseWindowOffset = 0;
      }
      if (!phase || phase === 'polling' || (superseded && phase !== 'superseded') || cursorReset) {
        const nextPhase = superseded ? 'superseded' : phase === 'polling' ? 'recovering' : 'refreshing';
        state.observationContinuity = { phase: nextPhase, needsSnapshot: true, cursorReset };
        render();
      }
      refresh({ invalidated: true });
    };
    try {
      subscription.close = options.subscribeSnapshot(state.selectedRepoId, {
        connected: (watermark, cursorStatus) => invalidate(watermark, true, cursorStatus),
        changed: (watermark) => invalidate(watermark, false),
        cursorReset: (watermark, cursorStatus) => invalidate(watermark, true, cursorStatus || 'cursor_reset'),
        interrupted,
      });
    } catch (_) {
      interrupted();
    }
  }

  function resetManifoldCamera() {
    state.manifoldCamZoom = 1;
    state.manifoldCamPanX = 0;
    state.manifoldCamPanY = 0;
  }

  async function refreshManifold(opts = {}) {
    if (state.unmounted) return state.manifoldData;
    if (typeof options.fetchManifold !== 'function') {
      state.manifoldLoading = false;
      render();
      return state.manifoldData;
    }
    if (state.manifoldAbortCtrl) {
      try { state.manifoldAbortCtrl.abort(); } catch (_) {   }
      state.manifoldAbortCtrl = null;
    }
    const epoch = ++state.manifoldEpoch;
    const ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null;
    state.manifoldAbortCtrl = ctrl;
    const targetRepo = state.selectedRepoId;
    const cursor = state.manifoldCursor;
    const limit = state.manifoldLimit;
    if (!opts.silent) {
      state.manifoldLoading = true;
      render();
    }
    try {
      const data = await options.fetchManifold(targetRepo, {
        rev: state.manifoldRev || '',
        compare: state.manifoldCompareMode ? (state.manifoldCompareRev || '') : '',
        isolate: state.manifoldIsolated || '',
        cursor,
        limit,
        signal: ctrl ? ctrl.signal : undefined,
      });
      if (state.unmounted || epoch !== state.manifoldEpoch) {
        return state.manifoldData;
      }
      if (!data) {
        state.manifoldLoading = false;
        state.manifoldAvailable = false;
        state.manifoldError = 'System Manifold structural projection is unavailable for this source.';
        if (!options.initialLens && state.lens === 'manifold') {
          state.lens = 'evolution';
        }
        render();
        return null;
      }
      state.manifoldAvailable = true;
      state.manifoldData = data;
      state.manifoldProjectionCursor = cursor;
      state.manifoldProjectionLimit = limit;
      state.manifoldLoading = false;
      state.manifoldError = null;
      if (data.selected_rev) {
        state.manifoldRev = data.selected_rev;
      }
      if (state.manifoldCompareMode && data.compare && data.compare.from_rev) {
        state.manifoldCompareRev = data.compare.from_rev;
      }
      reconcileManifoldSelection();
      const inspector = state.inspector;
      if (inspector?.kind === 'manifold_collision') {
        state.inspector = {
          kind: 'manifold_collision',
          title: formatManifoldRevisionTitle(data),
          data,
        };
      }
      if (inspector?.kind === 'manifold_component') {
        const component = data.components?.find((c) => c.id === inspector.data.component.id);
        state.inspector = component ? {
          kind: 'manifold_component',
          title: component.id,
          data: { component, lineage: state.manifoldLineageCache.get(manifoldLineageKey(component.id, data)), manifold: data },
        } : null;
      }
      render();
      openInitialManifoldInspection();
      if (state.inspector?.kind === 'manifold_component' && !state.inspector.data.lineage) {
        loadComponentLineage(state.inspector.data.component.id);
      }
      return data;
    } catch (err) {
      if (state.unmounted || epoch !== state.manifoldEpoch) return state.manifoldData;
      if (err && err.name === 'AbortError') return state.manifoldData;
      state.manifoldLoading = false;
      if (err && err.status === 404) {
        state.manifoldAvailable = false;
        state.manifoldError = 'System Manifold requires a local Git repository or Cloud structural projection.';
        if (!options.initialLens && state.lens === 'manifold') {
          state.lens = 'evolution';
        }
      } else {
        state.manifoldError = (err && err.message) ? String(err.message) : 'Unable to load System Manifold';
      }
      render();
      return null;
    }
  }

  function componentAtAcceptedRevision(id) {
    return state.manifoldData?.components?.find((component) => component.id === id && component.present_at_rev);
  }

  function reconcileManifoldSelection() {
    const selected = state.manifoldSelectedComponent;
    if (selected && !componentAtAcceptedRevision(selected)) {
      state.manifoldSelectedComponent = '';
      state.manifoldSelectionUnavailable = true;
      if (state.inspector?.kind === 'manifold_component' && state.inspector.data.component.id === selected) {
        state.inspector = null;
      }
    }
    if (state.manifoldIsolated && !componentAtAcceptedRevision(state.manifoldIsolated)) {
      state.manifoldIsolated = '';
    }
  }

  function openInitialManifoldInspection() {
    if (!state.manifoldInitialInspection) return;
    state.manifoldInitialInspection = false;
    if (options.initialInspectComponent) {
      const component = componentAtAcceptedRevision(options.initialInspectComponent);
      if (component) openManifoldComponentInspector(component);
    } else {
      openManifoldCollisionInspector();
    }
  }

  function manifoldLineageKey(componentId, projection) {
    return JSON.stringify([state.selectedRepoId, projection?.repository, projection?.selected_rev,
      projection?.window?.oldest_sha, projection?.window?.newest_sha,
      state.manifoldProjectionCursor, state.manifoldProjectionLimit, componentId]);
  }

  async function loadComponentLineage(componentId) {
    const projection = state.manifoldData;
    if (state.unmounted || !componentId || !projection?.selected_rev || typeof options.fetchManifoldLineage !== 'function') return null;
    const key = manifoldLineageKey(componentId, projection);
    if (state.manifoldLineageCache.has(key)) {
      return state.manifoldLineageCache.get(key);
    }
    if (state.manifoldLineageRequest === key) return null;
    if (state.manifoldLineageAbortCtrl) {
      try { state.manifoldLineageAbortCtrl.abort(); } catch (_) {   }
      state.manifoldLineageAbortCtrl = null;
    }
    const ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null;
    const epoch = ++state.manifoldLineageEpoch;
    state.manifoldLineageAbortCtrl = ctrl;
    state.manifoldLineageRequest = key;
    state.manifoldLineageError = '';
    render();
    try {
      const lin = await options.fetchManifoldLineage(state.selectedRepoId, {
        component: componentId,
        rev: projection.selected_rev,
        cursor: state.manifoldProjectionCursor,
        limit: state.manifoldProjectionLimit,
        signal: ctrl ? ctrl.signal : undefined,
      });
      if (state.unmounted || epoch !== state.manifoldLineageEpoch || key !== manifoldLineageKey(componentId, state.manifoldData)) return null;
      if (!lin || lin.selected_rev !== projection.selected_rev || lin.repository !== projection.repository || lin.component?.id !== componentId
        || (projection.window?.oldest_sha && lin.window?.oldest_sha !== projection.window.oldest_sha)
        || (projection.window?.newest_sha && lin.window?.newest_sha !== projection.window.newest_sha)) {
        state.manifoldLineageError = 'Component history did not match the selected repository and revision window.';
        return null;
      }
      if (state.manifoldLineageCache.size >= 24) state.manifoldLineageCache.delete(state.manifoldLineageCache.keys().next().value);
      state.manifoldLineageCache.set(key, lin);
      if (state.inspector?.kind === 'manifold_component' && state.inspector.data.component.id === componentId) {
        state.inspector.data = { ...state.inspector.data, lineage: lin, manifold: state.manifoldData };
      }
      return lin;
    } catch (err) {
      if (!state.unmounted && epoch === state.manifoldLineageEpoch && err?.name !== 'AbortError') {
        state.manifoldLineageError = 'Component history is unavailable for the selected revision.';
      }
      return null;
    } finally {
      if (!state.unmounted && epoch === state.manifoldLineageEpoch) {
        state.manifoldLineageRequest = '';
        state.manifoldLineageAbortCtrl = null;
        render();
      }
    }
  }

  function formatManifoldRevisionTitle(mf) {
    if (!mf) return 'Revision Collision';
    const rev = (mf.revisions || []).find((r) => r.sha === mf.selected_rev) || (mf.revisions || [])[Math.max(0, (mf.revisions || []).length - 1)];
    if (!rev) return mf.selected_rev ? mf.selected_rev.slice(0, 8) : 'HEAD';
    return (rev.pr_number ? `PR #${rev.pr_number} · ` : '') + (rev.short_sha || rev.sha.slice(0, 7)) + ' · ' + (rev.subject || 'Revision');
  }

  function openManifoldComponentInspector(comp) {
    if (!comp) return;
    state.manifoldSelectedComponent = comp.id;
    state.manifoldSelectionUnavailable = false;
    state.rosterOpen = false;
    state.cmdkOpen = false;
    state.manifoldLineageError = '';
    const key = manifoldLineageKey(comp.id, state.manifoldData);
    const cached = state.manifoldLineageCache.get(key) || null;
    const payload = { component: comp, lineage: cached, manifold: state.manifoldData };
    state.inspector = {
      kind: 'manifold_component',
      title: comp.id,
      data: payload,
    };
    if (amnionCtrl && typeof amnionCtrl.setSelectionContext === 'function') {
      try {
        amnionCtrl.setSelectionContext(buildSelectionContext('component', comp.id, payload), { openComposer: false });
      } catch (_) {

      }
    }
    render();
    if (!cached) {
      loadComponentLineage(comp.id);
    }
  }

  function openManifoldEdgeInspector(edge) {
    if (!edge) return;
    state.rosterOpen = false;
    state.cmdkOpen = false;
    const payload = { edge, manifold: state.manifoldData };
    const title = `${edge.from} -> ${edge.to}`;
    state.inspector = {
      kind: 'manifold_edge',
      title,
      data: payload,
    };
    if (amnionCtrl && typeof amnionCtrl.setSelectionContext === 'function') {
      try {
        amnionCtrl.setSelectionContext(buildSelectionContext('relationship', title, payload), { openComposer: false });
      } catch (_) {

      }
    }
    render();
  }

  function openManifoldCollisionInspector() {
    if (!state.manifoldData) return;
    state.rosterOpen = false;
    state.cmdkOpen = false;
    state.inspector = {
      kind: 'manifold_collision',
      title: formatManifoldRevisionTitle(state.manifoldData),
      data: state.manifoldData,
    };
    render();
  }

  function setManifoldRev(rev, compareRev) {
    if (state.unmounted) return Promise.resolve(state.manifoldData);
    state.manifoldRev = rev || '';
    state.manifoldLineagePage = 0;
    if (compareRev !== undefined) {
      state.manifoldCompareMode = Boolean(compareRev);
      state.manifoldCompareRev = compareRev || '';
    }
    return refreshManifold({ silent: true });
  }

  function setManifoldIsolate(componentId) {
    if (state.unmounted) return;
    const next = componentId && state.manifoldIsolated === componentId ? '' : (componentId || '');
    state.manifoldIsolated = next;
    if (next) {
      state.manifoldSelectedComponent = next;
      state.manifoldSelectionUnavailable = false;
    }
    render();
  }

  function toggleManifoldCompare() {
    if (!state.manifoldData || !Array.isArray(state.manifoldData.revisions) || state.manifoldData.revisions.length < 2) {
      return;
    }
    state.manifoldCompareMode = !state.manifoldCompareMode;
    if (state.manifoldCompareMode) {
      const revs = state.manifoldData.revisions;
      if (!state.manifoldCompareRev || state.manifoldCompareRev === state.manifoldRev) {
        state.manifoldCompareRev = revs[0].sha;
      }
      if (!state.manifoldRev || state.manifoldRev === state.manifoldCompareRev) {
        state.manifoldRev = revs[revs.length - 1].sha;
      }
    } else {
      state.manifoldCompareRev = '';
    }
    refreshManifold({ silent: true });
  }

  async function refreshConstellation() {
    if (state.unmounted || typeof options.fetchConstellation !== 'function') return null;
    if (state.constellationAbortCtrl) {
      try { state.constellationAbortCtrl.abort(); } catch (_) {   }
    }
    const ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null;
    state.constellationAbortCtrl = ctrl;
    const reqEpoch = ++state.constellationEpoch;
    const reqRepo = state.selectedRepoId;
    try {
      const raw = await options.fetchConstellation(reqRepo, { signal: ctrl ? ctrl.signal : undefined });
      if (state.unmounted || reqEpoch !== state.constellationEpoch || reqRepo !== state.selectedRepoId) return null;
      const parsed = normalizeConstellationPayload(raw);
      if (parsed) {
        state.constellationData = parsed;
        if (state.lens === 'proofs') renderWorkspaceOnly();
      }
      return parsed;
    } catch (_) {
      return null;
    }
  }

  function activeAtlasProjection() {
    if (state.atlasData && state.atlasData.schema_version === 'darkmatter.agent_atlas.v1') {
      return state.atlasData;
    }
    return deriveLocalAtlasFromSnapshot(
      state.snapshot,
      state.atlasScope,
      state.atlasScopeId,
      state.atlasRetainedIntents,
      state.atlasRetainedEvidence,
    );
  }

  async function refreshAtlas({ silent = false } = {}) {
    if (state.unmounted || typeof options.fetchAtlas !== 'function') return activeAtlasProjection();
    if (state.atlasAbortCtrl) {
      try { state.atlasAbortCtrl.abort(); } catch (_) {   }
      state.atlasAbortCtrl = null;
    }
    const ctrl = typeof AbortController === 'function' ? new AbortController() : null;
    state.atlasAbortCtrl = ctrl;
    const epoch = ++state.atlasEpoch;
    const targetRepo = state.selectedRepoId;
    if (!silent) {
      state.atlasLoading = true;
      state.atlasError = '';
      if (state.lens === 'topology') renderWorkspaceOnly();
    }
    try {
      const payload = await options.fetchAtlas(targetRepo, {
        scope: state.atlasScope,
        scope_id: state.atlasScopeId,
        retain_intent: state.atlasRetainedIntents.slice(),
        retain_evidence: state.atlasRetainedEvidence.slice(),
        signal: ctrl ? ctrl.signal : undefined,
      });
      if (state.unmounted || epoch !== state.atlasEpoch || targetRepo !== state.selectedRepoId) {
        return state.atlasData;
      }
      if (payload && payload.schema_version === 'darkmatter.agent_atlas.v1') {
        state.atlasData = payload;
        state.atlasRetainedIntents = Array.isArray(payload.scope?.retained_intent_refs)
          ? payload.scope.retained_intent_refs.slice() : state.atlasRetainedIntents;
        state.atlasRetainedEvidence = Array.isArray(payload.scope?.retained_evidence_refs)
          ? payload.scope.retained_evidence_refs.slice() : state.atlasRetainedEvidence;
        state.atlasError = '';
      }
    } catch (err) {
      if (state.unmounted || epoch !== state.atlasEpoch || (err && err.name === 'AbortError')) {
        return state.atlasData;
      }
      state.atlasError = err?.message || 'Atlas projection unavailable.';
    } finally {
      if (state.atlasAbortCtrl === ctrl) state.atlasAbortCtrl = null;
      if (!state.unmounted && epoch === state.atlasEpoch) {
        state.atlasLoading = false;
        if (state.lens === 'topology') renderWorkspaceOnly();
      }
    }
    return activeAtlasProjection();
  }

  function setAtlasScope(scopeKind, scopeId = '') {
    if (state.unmounted) return Promise.resolve(activeAtlasProjection());
    const current = activeAtlasProjection();
    const carriedIntents = new Set(state.atlasRetainedIntents);
    const carriedEvidence = new Set(state.atlasRetainedEvidence);
    for (const ref of (current.scope?.retained_intent_refs || [])) carriedIntents.add(ref);
    for (const ref of (current.scope?.retained_evidence_refs || [])) carriedEvidence.add(ref);
    state.atlasRetainedIntents = Array.from(carriedIntents).sort();
    state.atlasRetainedEvidence = Array.from(carriedEvidence).sort();

    const nextKind = normalizeAtlasScope(scopeKind);
    let nextId = String(scopeId || '').trim();
    if (nextKind === 'repository') {
      nextId = '';
    } else if (!nextId) {
      const avail = current.available_scopes || {};
      const list = nextKind === 'task' ? avail.tasks
        : nextKind === 'agent' ? avail.agents
        : nextKind === 'workspace' ? avail.workspaces
        : nextKind === 'prospective_pr' ? avail.prospective_prs : [];
      if (Array.isArray(list) && list.length > 0) {
        nextId = list[0].id;
      }
    }
    state.atlasScope = nextKind;
    state.atlasScopeId = nextId;
    if (typeof options.fetchAtlas === 'function') {
      return refreshAtlas();
    }
    if (state.atlasData) {

      state.atlasData = {
        ...state.atlasData,
        scope: {
          ...state.atlasData.scope,
          kind: nextKind,
          scope_id: nextId,
          retained_intent_refs: state.atlasRetainedIntents.slice(),
          retained_evidence_refs: state.atlasRetainedEvidence.slice(),
        },
      };
    }
    if (state.lens === 'topology') renderWorkspaceOnly();
    return Promise.resolve(activeAtlasProjection());
  }

  async function refreshIntentCoverage({ silent = false } = {}) {
    if (state.unmounted || typeof options.fetchIntentCoverage !== 'function') return state.intentCoverageData || state.snapshot.intent_coverage;
    try {
      const payload = await options.fetchIntentCoverage(state.selectedRepoId, {});
      if (state.unmounted) return null;
      if (isIntentCoverageProjection(payload)) {
        state.intentCoverageData = freezeObservation(payload);
        state.intentCoverageError = '';
      } else {
        state.intentCoverageError = 'Intent coverage endpoint returned an unexpected schema.';
      }
      if (!silent) renderWorkspaceOnly();
      return state.intentCoverageData;
    } catch (err) {
      if (state.unmounted) return null;
      state.intentCoverageError = (err && err.message) ? String(err.message) : 'Unable to load intent coverage projection.';
      if (!silent) renderWorkspaceOnly();
      return null;
    }
  }

  function getActiveActivityView() {
    if (state.activityFrozenAt && state.activityFrozenView) {
      return state.activityFrozenView;
    }
    if (state.activityData) {
      return {
        ...state.activityData,
        events: state.activityEvents,
      };
    }
    return deriveActivityFromSnapshot(state.snapshot);
  }

  function toggleActivityFreeze() {
    if (state.activityFrozenAt) {
      state.activityFrozenAt = '';
      state.activityFrozenView = null;
      state.activityPendingLiveCount = 0;
      if (typeof options.fetchActivity === 'function') {
        refreshActivity({ incremental: false, silent: false });
      } else {
        renderWorkspaceOnly();
      }
      return;
    }
    const current = getActiveActivityView();
    const freezeStamp = current?.window?.effective_until || current?.generated_at || state.snapshot?.generated_at || new Date().toISOString();
    state.activityFrozenAt = freezeStamp;
    state.activityFrozenView = JSON.parse(JSON.stringify({
      ...current,
      window: {
        ...(current.window || {}),
        frozen: true,
        freeze_at: freezeStamp,
        effective_until: freezeStamp,
      },
    }));
    state.activityPendingLiveCount = 0;
    renderWorkspaceOnly();
  }

  async function refreshActivity({ append = false, incremental = false, silent = false } = {}) {
    if (state.unmounted) return getActiveActivityView();
    if (typeof options.fetchActivity !== 'function') {
      if (state.activityFrozenAt && state.activityFrozenView) {
        const liveDerived = deriveActivityFromSnapshot(state.snapshot);
        const frozenKeys = new Set((state.activityFrozenView.events || []).map(activityEventCanonicalKey));
        let newer = 0;
        for (const ev of (liveDerived.events || [])) {
          if (!frozenKeys.has(activityEventCanonicalKey(ev))) newer++;
        }
        state.activityPendingLiveCount = newer;
      }
      if (!silent) renderWorkspaceOnly();
      return getActiveActivityView();
    }

    if (state.activityAbortCtrl) {
      try { state.activityAbortCtrl.abort(); } catch (_) {   }
      state.activityAbortCtrl = null;
    }
    const epoch = ++state.activityEpoch;
    const ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null;
    state.activityAbortCtrl = ctrl;

    const isFrozen = Boolean(state.activityFrozenAt);
    const params = {
      since: state.activityWindowFilter || '',
      kind: state.activityKindFilter && state.activityKindFilter !== 'all' ? state.activityKindFilter : '',
      agent: state.activityAgentFilter || '',
      limit: 50,
      signal: ctrl ? ctrl.signal : undefined,
    };
    if (isFrozen && append) {
      params.freeze_at = state.activityFrozenAt;
      params.cursor = state.activityFrozenView?.window?.next_cursor || '';
    } else if (isFrozen && incremental) {

      params.cursor = state.activityResumeCursor || '';
    } else if (isFrozen) {
      params.freeze_at = state.activityFrozenAt;
    } else if (append && state.activityNextCursor) {
      params.cursor = state.activityNextCursor;
    } else if (incremental && state.activityResumeCursor) {
      params.cursor = state.activityResumeCursor;
    }

    if (!silent) {
      state.activityLoading = true;
      state.activityError = '';
      renderWorkspaceOnly();
    }
    try {
      const data = await options.fetchActivity(state.selectedRepoId, params);
      if (state.unmounted || epoch !== state.activityEpoch) {
        return getActiveActivityView();
      }
      state.activityLoading = false;
      if (!data || typeof data !== 'object') {
        if (!silent) renderWorkspaceOnly();
        return getActiveActivityView();
      }

      const incomingEvents = Array.isArray(data.events) ? data.events : [];


      if (state.activityFrozenAt && state.activityFrozenView && incremental && !append) {
        const frozenKeys = new Set((state.activityFrozenView.events || []).map(activityEventCanonicalKey));
        let added = 0;
        for (const ev of incomingEvents) {
          if (!frozenKeys.has(activityEventCanonicalKey(ev))) added++;
        }
        if (added > 0) {
          state.activityPendingLiveCount += added;
        }
        if (data.window?.resume_cursor) {
          state.activityResumeCursor = data.window.resume_cursor;
        }
        renderWorkspaceOnly();
        return state.activityFrozenView;
      }

      if (state.activityFrozenAt && append && state.activityFrozenView) {
        state.activityFrozenView = {
          ...state.activityFrozenView,
          events: mergeActivityEvents(state.activityFrozenView.events, incomingEvents),
          window: {
            ...(state.activityFrozenView.window || {}),
            ...(data.window || {}),
            frozen: true,
            freeze_at: state.activityFrozenAt,
          },
        };
        renderWorkspaceOnly();
        return state.activityFrozenView;
      }

      if (append || incremental) {
        state.activityEvents = mergeActivityEvents(state.activityEvents, incomingEvents);
      } else {
        state.activityEvents = mergeActivityEvents([], incomingEvents);
      }
      state.activityData = data;
      if (data.window?.resume_cursor) {
        state.activityResumeCursor = data.window.resume_cursor;
      }
      if (!incremental) {
        state.activityNextCursor = data.window?.next_cursor || '';
        state.activityHasMore = Boolean(data.window?.has_more);
      }
      state.activityError = '';
      renderWorkspaceOnly();
      return getActiveActivityView();
    } catch (err) {
      if (state.unmounted || epoch !== state.activityEpoch) {
        return getActiveActivityView();
      }
      if (err && err.name === 'AbortError') {
        return getActiveActivityView();
      }
      state.activityLoading = false;
      state.activityError = 'Live activity endpoint temporarily unavailable; showing snapshot observation.';
      renderWorkspaceOnly();
      return getActiveActivityView();
    }
  }

  async function refreshExplorer({ worktree, baseline, stateFilter, path, includePatch, silent = false } = {}) {
    if (state.unmounted || typeof options.fetchExplorer !== 'function') return state.explorerData;
    if (worktree !== undefined) state.explorerWorktree = String(worktree || '');
    if (baseline !== undefined) state.explorerBaseline = String(baseline || '');
    if (stateFilter !== undefined) state.explorerStateFilter = String(stateFilter || 'all');
    if (path !== undefined) state.explorerSelectedPath = String(path || '');
    if (includePatch !== undefined) state.explorerIncludePatch = Boolean(includePatch);

    if (state.explorerAbortCtrl) {
      try { state.explorerAbortCtrl.abort(); } catch (_) {   }
    }
    const ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null;
    state.explorerAbortCtrl = ctrl;
    const epoch = ++state.explorerEpoch;
    const targetRepo = state.selectedRepoId;
    if (!silent) {
      state.explorerLoading = true;
      state.explorerError = '';
      renderWorkspaceOnly();
    }
    try {
      const payload = await options.fetchExplorer(targetRepo, {
        worktree: state.explorerWorktree,
        baseline: state.explorerBaseline,
        state: state.explorerStateFilter === 'all' ? '' : state.explorerStateFilter,
        path: state.explorerSelectedPath,
        includePatch: state.explorerIncludePatch,
        signal: ctrl ? ctrl.signal : undefined,
      });
      if (state.unmounted || epoch !== state.explorerEpoch || targetRepo !== state.selectedRepoId) {
        return null;
      }
      if (!payload || payload.schema_version !== EXPLORER_SCHEMA_VERSION) {
        state.explorerError = 'Unsupported workspace explorer payload schema.';
        state.explorerLoading = false;
        renderWorkspaceOnly();
        return null;
      }
      state.explorerData = payload;
      state.explorerAvailable = true;
      state.explorerError = '';
      state.explorerLoading = false;
      if (!state.explorerWorktree && payload.raw_source?.selected_worktree?.worktree_id) {
        state.explorerWorktree = payload.raw_source.selected_worktree.worktree_id;
      }
      renderWorkspaceOnly();
      return payload;
    } catch (err) {
      if (state.unmounted || epoch !== state.explorerEpoch || (err && err.name === 'AbortError')) {
        return null;
      }
      state.explorerLoading = false;
      state.explorerError = (err && err.message) ? String(err.message) : 'Unable to observe workspace explorer.';
      renderWorkspaceOnly();
      return null;
    }
  }

  async function refreshCockpit() {
    if (state.unmounted || typeof options.fetchCockpit !== 'function') return;
    const epoch = ++state.cockpitEpoch;
    const repoId = state.selectedRepoId;
    state.cockpitLoading = true;
    state.cockpitError = '';
    try {
      const res = await options.fetchCockpit(repoId);
      if (state.unmounted || epoch !== state.cockpitEpoch || repoId !== state.selectedRepoId) return;
      state.cockpitData = isCockpitOverview(res) ? res : null;
      state.cockpitLoading = false;
      render();
    } catch (err) {
      if (state.unmounted || epoch !== state.cockpitEpoch) return;
      state.cockpitLoading = false;
      state.cockpitError = (err && err.message) ? String(err.message) : 'Unable to refresh cockpit overview.';
      render();
    }
  }

  function setLens(lensId) {
    if (state.unmounted) return;
    if (LENSES.some((l) => l.id === lensId)) {
      state.lens = lensId;
      if (lensId === 'manifold' && !state.manifoldData && typeof options.fetchManifold === 'function') {
        refreshManifold();
      } else if (lensId === 'topology' && !state.atlasData && typeof options.fetchAtlas === 'function') {
        render();
        refreshAtlas({ silent: true });
      } else if (lensId === 'coverage' && typeof options.fetchIntentCoverage === 'function') {
        render();
        refreshIntentCoverage();
      } else if (lensId === 'pulse' && typeof options.fetchActivity === 'function') {
        render();
        refreshActivity({ incremental: Boolean(state.activityResumeCursor), silent: Boolean(state.activityData) });
      } else if (lensId === 'explorer' && !state.explorerData && typeof options.fetchExplorer === 'function') {
        render();
        refreshExplorer();
      } else if (lensId === 'cockpit' && !state.cockpitData && typeof options.fetchCockpit === 'function') {
        render();
        refreshCockpit();
      } else if (lensId === 'evolution' && !state.liveCapsulesData && typeof options.fetchEvolutionCapsules === 'function') {
        render();
        refreshLiveEvolutionCapsules();
      } else {
        if (lensId === 'proofs' && !state.constellationData && typeof options.fetchConstellation === 'function') {
          refreshConstellation();
        }
        render();
      }
    }
  }

  async function refreshLiveEvolutionCapsules(opts = {}) {
    if (state.unmounted) return state.liveCapsulesData;
    if (typeof options.fetchEvolutionCapsules !== 'function') {
      state.liveCapsulesLoading = false;
      return state.liveCapsulesData;
    }
    if (state.liveCapsulesAbortCtrl) {
      try { state.liveCapsulesAbortCtrl.abort(); } catch (_) {   }
      state.liveCapsulesAbortCtrl = null;
    }
    const epoch = ++state.liveCapsulesEpoch;
    const ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null;
    state.liveCapsulesAbortCtrl = ctrl;
    const targetRepo = state.selectedRepoId;
    const baselineRef = typeof opts.baselineRef === 'string' ? opts.baselineRef : state.liveCapsulesBaselineRef;
    if (!opts.silent) {
      state.liveCapsulesLoading = true;
      state.liveCapsulesError = '';
      if (state.lens === 'evolution') renderWorkspaceOnly();
    }
    try {
      const data = await options.fetchEvolutionCapsules(targetRepo, {
        baselineRef: baselineRef || '',
        signal: ctrl ? ctrl.signal : undefined,
      });
      if (state.unmounted || epoch !== state.liveCapsulesEpoch) {
        return state.liveCapsulesData;
      }
      state.liveCapsulesLoading = false;
      if (data && data.schema_version === 'darkmatter.live_evolution_capsules.v1') {
        state.liveCapsulesData = data;
        state.liveCapsulesError = '';
      } else {
        state.liveCapsulesData = null;
        state.liveCapsulesError = 'Live baseline comparison payload is unavailable.';
      }
      if (state.lens === 'evolution') renderWorkspaceOnly();
      return state.liveCapsulesData;
    } catch (err) {
      if (state.unmounted || epoch !== state.liveCapsulesEpoch) {
        return state.liveCapsulesData;
      }
      if (err && err.name === 'AbortError') {
        return state.liveCapsulesData;
      }
      state.liveCapsulesLoading = false;
      state.liveCapsulesError = 'Live baseline comparison is temporarily unavailable.';
      if (state.lens === 'evolution') renderWorkspaceOnly();
      return null;
    }
  }

  function setEvolutionBaselineRef(ref) {
    if (state.unmounted) return Promise.resolve(state.liveCapsulesData);
    state.liveCapsulesBaselineRef = String(ref || '').trim();
    return refreshLiveEvolutionCapsules({ baselineRef: state.liveCapsulesBaselineRef });
  }

  function applyRefreshedHorizon(horizon) {
    if (!horizon) return false;
    const key = observationRenderKey(horizon);
    const changed = key === null || key !== observationRenderKey(state.horizon)
      || observationRenderKey({ repositories: state.repositories }) !== observationRenderKey({ repositories: horizon.repositories });
    state.horizon = horizon;
    state.repositories = horizon.repositories.slice();
    const nextDisc = normalizeDiscoveryReport(horizon.discovery);
    if (nextDisc) state.discovery = nextDisc;
    return changed;
  }

  function matchesEventSequenceScope(coverage, source) {
    return coverage && source.mode === 'local_sqlite' && !source.replayed &&
      source.repository === coverage.repository && source.checkout_id === coverage.checkoutId;
  }

  function observeEventSequences(snapshot) {
    const { source, event_coverage: coverage } = snapshot;
    if (source.mode !== 'local_sqlite' || source.replayed ||
        typeof source.repository !== 'string' || source.repository === 'unconnected' || !source.checkout_id) return;
    const previous = state.eventSequenceCoverage;
    if (!matchesEventSequenceScope(previous, source)) {
      state.eventSequenceCoverage = {
        repository: source.repository, checkoutId: source.checkout_id, windows: new Map(), ranges: [], limited: false,
      };
    }
    if (source.freshness !== 'live' || !Array.isArray(coverage?.stream_windows) ||
        !Number.isSafeInteger(coverage.sampled_rows) || coverage.sampled_rows < 1 ||
        [coverage.gap_count, coverage.duplicate_ids, coverage.duplicate_positions, coverage.unusable_rows, coverage.invalid_payloads]
          .some((count) => count !== undefined && count !== 0)) return;

    const current = state.eventSequenceCoverage;
    const windows = new Map();
    for (const sample of coverage.stream_windows.slice(0, 24)) {
      if (!sample || typeof sample.stream !== 'string' || !/^[A-Za-z0-9_.-]{1,64}$/.test(sample.stream)) continue;
      const range = auditedSequenceBounds(sample);
      if (!range || !Number.isSafeInteger(sample.sampled_rows) || sample.sampled_rows < 1 ||
          sample.sampled_rows > coverage.sampled_rows || BigInt(sample.sampled_rows) !== range.last - range.first + 1n) continue;
      if (windows.has(sample.stream)) return;
      windows.set(sample.stream, range);
    }
    current.ranges = current.ranges.filter(({ stream, first, last }) => {
      const window = windows.get(stream);
      return !window || window.first > first || window.last < last;
    });
    for (const [stream, range] of windows) {
      const prior = current.windows.get(stream);
      if (!prior) continue;
      if (prior.last > range.last) {
        windows.set(stream, prior);
      } else if (prior.last + 1n < range.first) {
        if (current.ranges.length < 24) {
          current.ranges.push({ stream, first: prior.last + 1n, last: range.first - 1n });
        } else {
          current.limited = true;
        }
      }
    }
    current.windows = windows;
  }

  function hasUnexaminedEventRanges() {
    const coverage = state.eventSequenceCoverage;
    return matchesEventSequenceScope(coverage, state.snapshot.source) && (coverage.ranges.length > 0 || coverage.limited);
  }

  function refresh(opts = {}) {
    if (state.unmounted || state.frozen) return Promise.resolve(state.snapshot);
    if (snapshotRequest && !opts.force) {
      if (opts.invalidated) snapshotRequest.invalidated = true;
      return snapshotRequest.promise;
    }
    if (typeof options.fetchSnapshot !== 'function') {
      state.loading = false;
      render();
      return Promise.resolve(state.snapshot);
    }

    cancelSnapshotRequest();
    const epoch = state.requestEpoch;
    const ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null;
    state.abortCtrl = ctrl;
    const request = { invalidated: false, continuity: state.observationContinuity };
    snapshotRequest = request;
    request.promise = readSnapshot(state.selectedRepoId, epoch, ctrl?.signal, request).finally(() => {
      if (snapshotRequest !== request) return;
      snapshotRequest = null;
      state.abortCtrl = null;
      if (request.invalidated) refresh();
    });
    return request.promise;
  }

  async function readSnapshot(targetRepo, epoch, signal, request) {
    let pendingHorizon = null;
    try {
      if (typeof options.fetchHorizon === 'function' && (state.zoomLevel === 0 || !state.horizon || LOCAL_SETUP_TITLES.has(state.snapshot.source.local_state))) {
        try {
          const hz = await options.fetchHorizon({ signal });
          if (!state.unmounted && epoch === state.requestEpoch && hz && Array.isArray(hz.repositories)) {
            pendingHorizon = hz;
          }
        } catch (_) {

        }
      }
      if (state.unmounted || epoch !== state.requestEpoch) return state.snapshot;
      const useCloudFleet = state.cloudFleetActive && state.cloudConnectAvailable && typeof options.cloudConnect.fetchCloudSnapshot === 'function';
      const raw = useCloudFleet
        ? await options.cloudConnect.fetchCloudSnapshot(targetRepo, { signal })
        : await options.fetchSnapshot(targetRepo, { signal });
      if (state.unmounted || epoch !== state.requestEpoch) {
        return state.snapshot;
      }
      const horizonChanged = applyRefreshedHorizon(pendingHorizon);
      if (isSeatRequiredPayload(raw)) {
        clearObservationInspector();
        state.loading = false;
        state.seatRequired = true;
        state.seatNotice = 'A paid repository seat is required to observe this Decapod Cloud repository.';
        state.error = null;
        render();
        return state.snapshot;
      }
      const nextKey = observationRenderKey(raw);
      const stable = nextKey !== null && nextKey === lastObservationRenderKey
        && targetRepo === lastObservationRepository && !state.loading && !state.seatRequired && !state.error;
      const next = stable
        ? { ...state.snapshot, generated_at: raw.generated_at || (state.snapshot.source.replayed ? '' : new Date().toISOString()) }
        : normalizeSnapshot(raw);
      lastObservationRenderKey = nextKey;
      lastObservationRepository = targetRepo;
      state.snapshot = next;
      if (next.source.freshness === 'disconnected') clearObservationInspector();
      const continuity = request.continuity;
      const unexaminedBefore = hasUnexaminedEventRanges();
      if (!request.invalidated && continuity === state.observationContinuity) observeEventSequences(next);
      if (continuity?.needsSnapshot && continuity === state.observationContinuity && !request.invalidated && next.source.freshness === 'live') {
        state.observationContinuity = continuity.phase === 'polling' ? { phase: 'polling', needsSnapshot: false } : null;
      }
      state.loading = false;
      state.seatRequired = false;
      state.seatNotice = '';
      state.remoteAuthError = null;
      state.error = null;
      if (stable && !horizonChanged && continuity === state.observationContinuity &&
          unexaminedBefore === hasUnexaminedEventRanges()) updateAgeLabels(root);
      else render();
      if (state.lens === 'pulse') {
        if (typeof options.fetchActivity === 'function') {
          refreshActivity({ incremental: Boolean(state.activityResumeCursor), silent: true });
        } else if (state.activityFrozenAt && state.activityFrozenView) {
          refreshActivity({ incremental: true, silent: true });
        }
      }
      return next;
    } catch (err) {
      if (state.unmounted || epoch !== state.requestEpoch) {
        return state.snapshot;
      }
      if (err && err.name === 'AbortError') {
        return state.snapshot;
      }
      clearObservationInspector();
      applyRefreshedHorizon(pendingHorizon);
      if (isSeatRequiredError(err)) {
        state.loading = false;
        state.seatRequired = true;
        state.seatNotice = 'A paid repository seat is required to observe this Decapod Cloud repository.';
        state.remoteAuthError = null;
        state.error = null;
        render();
        return state.snapshot;
      }
      if (state.remoteView) {
        const remoteErr = classifyRemoteViewError(err);
        if (remoteErr) {
          state.loading = false;
          state.seatRequired = false;
          state.remoteAuthError = remoteErr;
          state.error = remoteErr.message;
          state.snapshot = normalizeSnapshot({
            source: {
              mode: 'disconnected',
              repository: targetRepo || '',
              freshness: 'disconnected',
              read_only: true,
              notice: remoteErr.message,
            },
          });
          render();
          return state.snapshot;
        }
      }
      state.loading = false;
      state.seatRequired = false;
      state.remoteAuthError = null;
      state.error = err?.status === 404
        ? 'The selected repository is unavailable.'
        : 'The read-only snapshot is temporarily unavailable.';
      state.snapshot = normalizeSnapshot({
        source: {
          mode: 'disconnected',
          repository: targetRepo || state.snapshot.source.repository,
          freshness: 'disconnected',
          read_only: true,
          notice: state.error,
        },
      });
      render();
      return state.snapshot;
    }
  }

  function clearObservationInspector() {
    const kind = state.inspector?.kind;
    if (kind !== 'manifold_component' && kind !== 'manifold_collision' && kind !== 'manifold_relationship') state.inspector = null;
  }

  function toggleObservationFreeze() {
    if (state.frozen) {
      state.frozen = false;
      state.inspector = null;
      state.loading = true;
      state.snapshot = {
        ...state.snapshot,
        source: { ...state.snapshot.source, freshness: 'stale', notice: 'Refreshing the frozen observation.' },
      };
      render();
      refresh();
      return;
    }
    const source = state.snapshot.source;
    if (state.seatRequired || state.loading || source.mode === 'disconnected' || source.freshness === 'disconnected') return;
    cancelSnapshotRequest();
    const frozen = freezeObservation(JSON.parse(JSON.stringify(state.snapshot)));
    if (state.inspector) {
      const { kind, data } = state.inspector;
      if (data === source || Object.values(state.snapshot).some((records) => Array.isArray(records) && records.includes(data))) {
        state.inspector = {
          ...state.inspector,
          data: freezeObservation(JSON.parse(JSON.stringify(data))),
          source: state.inspector.source === source ? frozen.source : state.inspector.source,
        };
      } else if (kind !== 'manifold_component' && kind !== 'manifold_collision' && kind !== 'manifold_relationship') {
        state.inspector = null;
      }
    }
    state.snapshot = frozen;
    state.frozen = true;
    render();
  }

  function resetCamera() {
    state.camZoom = 1;
    state.camPanX = 0;
    state.camPanY = 0;
  }

  function setRepository(repoId) {
    if (state.unmounted) return Promise.resolve(state.snapshot);
    const nextRepoId = repoId || '';
    const changed = nextRepoId !== state.selectedRepoId;
    if (!changed && state.frozen) return Promise.resolve(state.snapshot);
    unsubscribeSnapshot();
    ++state.manifoldEpoch;
    cancelInFlight();
    state.selectedRepoId = nextRepoId;
    state.observationContinuity = null;
    if (changed) state.eventSequenceCoverage = null;
    if (changed) state.frozen = false;
    state.snapshot = normalizeSnapshot({
      source: { repository: nextRepoId, mode: 'disconnected', freshness: 'disconnected', notice: 'Connecting read-only snapshot…' },
    });
    state.inspector = null;
    state.evolutionCapsuleId = '';
    state.evolutionCapsulePage = 0;
    state.evolutionMapEpoch++;
    state.evolutionMapData = null;
    state.evolutionMapLoading = false;
    state.evolutionMapError = null;
    state.evolutionMapZoom = 1;
    state.evolutionMapPanX = 0;
    state.evolutionMapPanY = 0;
    state.evolutionMapCapsuleId = '';
    state.evolutionMapFocusId = '';
    state.evolutionMapRelationKind = 'all';
    state.evolutionMapDisclosure = 'overview';
    state.liveCapsulesData = null;
    state.liveCapsulesBaselineRef = '';
    state.liveCapsulesError = '';
    state.liveCapsulesLoading = false;
    ++state.liveCapsulesEpoch;
    state.scrubSeq = null;
    state.pulseWindowOffset = 0;
    state.workListWindowOffset = 0;
    state.eventCoverageOpen = false;
    ++state.activityEpoch;
    state.activityData = null;
    state.activityEvents = [];
    state.activityLoading = false;
    state.activityError = '';
    state.activityFrozenAt = '';
    state.activityFrozenView = null;
    state.activityPendingLiveCount = 0;
    state.activityResumeCursor = '';
    state.activityNextCursor = '';
    state.activityHasMore = false;
    state.selectedWellId = '';
    state.attentionOpen = false;
    state.manifoldData = null;
    state.manifoldRev = '';
    state.manifoldCompareMode = false;
    state.manifoldCompareRev = '';
    state.manifoldIsolated = '';
    state.manifoldSelectedComponent = '';
    state.manifoldSelectionUnavailable = false;
    state.manifoldInitialInspection = false;
    state.manifoldLineageCache.clear();
    state.manifoldProjectionCursor = '';
    state.manifoldProjectionLimit = 80;
    state.manifoldLayerSlice = '';
    state.manifoldSearch = '';
    state.manifoldDirectoryOpen = false;
    state.manifoldCursor = '';
    state.manifoldMatrixRows = 0;
    state.manifoldMatrixColumns = 0;
    state.manifoldLineagePage = 0;
    state.manifoldLineageEpoch++;
    state.manifoldLineageRequest = '';
    state.manifoldLineageError = '';
    state.manifoldLimit = 80;
    state.manifoldError = null;
    state.constellationData = null;
    state.constellationFilter = 'all';
    state.constellationEpoch++;
    if (state.constellationAbortCtrl) {
      try { state.constellationAbortCtrl.abort(); } catch (_) {   }
      state.constellationAbortCtrl = null;
    }
    state.atlasData = null;
    state.atlasScope = 'repository';
    state.atlasScopeId = '';
    state.atlasRetainedIntents = [];
    state.atlasRetainedEvidence = [];
    state.atlasError = '';
    ++state.atlasEpoch;
    state.explorerData = null;
    state.explorerError = '';
    state.explorerWorktree = '';
    state.explorerBaseline = '';
    state.explorerStateFilter = 'all';
    state.explorerSelectedPath = '';
    state.explorerIncludePatch = false;
    state.explorerSelectedOutcome = '';
    state.explorerEpoch++;
    state.cockpitData = null;
    state.cockpitLoading = false;
    state.cockpitError = '';
    state.cockpitEpoch++;
    resetCamera();
    resetManifoldCamera();
    if (state.lens === 'evolution' && state.zoomLevel === 0) {
      state.zoomLevel = 1;
    }
    state.loading = true;
    state.seatRequired = false;
    render();
    if (typeof options.onSelectRepo === 'function') {
      try {
        options.onSelectRepo(state.selectedRepoId);
      } catch (_) {

      }
    }
    if (amnionCtrl && typeof amnionCtrl.setRepository === 'function') {
      try {
        amnionCtrl.setRepository(state.selectedRepoId);
      } catch (_) {

      }
    }
    if (typeof options.fetchManifold === 'function' && state.lens === 'manifold') {
      refreshManifold();
    }
    if (typeof options.fetchConstellation === 'function' && state.lens === 'proofs') {
      refreshConstellation();
    }
    if (typeof options.fetchAtlas === 'function' && state.lens === 'topology') {
      refreshAtlas({ silent: true });
    }
    if (typeof options.fetchExplorer === 'function' && state.lens === 'explorer') {
      refreshExplorer();
    }
    if (typeof options.fetchEvolutionCapsules === 'function' && state.lens === 'evolution') {
      refreshLiveEvolutionCapsules();
    }
    const pending = refresh({ force: true });
    subscribeToSnapshot();
    return pending;
  }

  function setRepositories(list) {
    if (state.unmounted) return;
    state.repositories = Array.isArray(list) ? list.slice() : [];
    if (!state.frozen && state.repositories.length > 0 && !state.repositories.some((r) => r.id === state.selectedRepoId)) {
      return setRepository(state.repositories[0].id);
    }
    render();
  }

  function setHorizon(horizon) {
    if (state.unmounted) return;
    state.horizon = horizon || null;
    if (horizon && Array.isArray(horizon.repositories)) {
      state.repositories = horizon.repositories.slice();
    }
    render();
  }

  function setZoomLevel(level, wellId) {
    if (state.unmounted) return;
    const clamped = Math.max(0, Math.min(2, Number(level) || 0));
    const returningToCanvas = state.lens === 'evolution' && state.zoomLevel === 2 && clamped === 1;
    state.lens = 'evolution';
    state.zoomLevel = clamped;
    state.attentionOpen = false;
    if (clamped === 1 && !returningToCanvas) resetCamera();
    if (clamped === 2) {
      if (wellId) {
        state.selectedWellId = wellId;
      } else if (!state.selectedWellId && state.snapshot.gravity_wells.length > 0) {
        state.selectedWellId = state.snapshot.gravity_wells[0].id;
      }
    }
    render();
  }

  function focusEvolutionControl(key) {
    if (!key) return false;
    for (const control of root.querySelectorAll('[data-evolution-focus]')) {
      if (control.getAttribute('data-evolution-focus') === key) {
        control.focus();
        return true;
      }
    }
    return false;
  }

  function openEvolutionWell(wellId) {
    setZoomLevel(2, wellId);
    focusEvolutionControl('deep-dive-title');
  }

  function returnToEvolutionCanvas() {
    setZoomLevel(1);
    if (!focusEvolutionControl('well:' + state.selectedWellId)) {
      focusEvolutionControl('canvas-home');
    }
  }

  function setTheme(theme) {
    if (state.unmounted) return;
    if (theme === 'light' || theme === 'dark') {
      state.theme = theme;
      writeSavedPreference(win, THEME_STORAGE_KEY, theme);
      notifyTheme();
      render();
    }
  }

  function setDensity(density) {
    if (state.unmounted) return;
    if (density === 'comfortable' || density === 'compact') {
      state.density = density;
      writeSavedPreference(win, DENSITY_STORAGE_KEY, density);
      root.setAttribute('data-density', state.density);
      if (typeof options.onDensityChange === 'function') {
        try {
          options.onDensityChange(state.density);
        } catch (_) {

        }
      }
      render();
    }
  }

  function setReducedMotion(enabled) {
    if (state.unmounted) return;
    state.reducedMotion = Boolean(enabled);
    root.setAttribute('data-reduced-motion', String(state.reducedMotion));
    render();
  }

  function openInspector(kind, title, data, returnFocus = '') {
    if (!returnFocus) {
      const active = doc.activeElement;
      inspectorInvoker = active && root.contains(active) ? active : null;
    } else {
      inspectorInvoker = null;
    }
    state.inspector = { kind, title, data, returnFocus, source: state.snapshot.source };
    state.rosterOpen = false;
    state.cmdkOpen = false;
    if (amnionCtrl && typeof amnionCtrl.highlightCorrelation === 'function') {
      const corr = extractCorrelationFromInspector(kind, data);
      if (corr) {
        try {
          amnionCtrl.highlightCorrelation(corr);
        } catch (_) {

        }
      }
    }
    if (amnionCtrl && typeof amnionCtrl.setSelectionContext === 'function') {
      try {
        amnionCtrl.setSelectionContext(buildSelectionContext(kind, title, data), { openComposer: false });
      } catch (_) {

      }
    }
    render(returnFocus ? 'provenance-close' : undefined);
  }

  function closeInspector() {
    const returnFocus = state.inspector?.returnFocus;
    const savedInvoker = inspectorInvoker;
    inspectorInvoker = null;
    state.inspector = null;
    render(returnFocus);
    if (returnFocus === 'quick-jump') {
      headerRegion.querySelector('[data-action="quick-jump"]')?.focus({ preventScroll: true });
    } else if (!returnFocus && savedInvoker && root.contains(savedInvoker)) {
      savedInvoker.focus({ preventScroll: true });
    }
  }

  function closeAgentsDrawer() {
    state.rosterOpen = false;
    render();
    headerRegion.querySelector('[data-action="agents-toggle"]')?.focus({ preventScroll: true });
  }

  function closeCloudProModal() {
    state.cloudModalOpen = false;
    render();
    headerRegion.querySelector('[data-action="cloud-connect"]')?.focus({ preventScroll: true });
  }

  function isEditableTarget(target) {
    if (!target || !target.tagName) return false;
    if (target.isContentEditable === true || target.getAttribute?.('contenteditable') === 'true') return true;
    const tag = String(target.tagName).toUpperCase();
    return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT';
  }

  function openQuickJump() {
    const active = doc.activeElement;
    const control = root.contains(active) ? active : null;
    const attribute = ['data-lens', 'data-action', 'data-observation-filter', 'data-evolution-focus', 'data-custody-focus']
      .find((name) => control?.getAttribute(name));
    quickJumpInvoker = { control, attribute, value: attribute ? control.getAttribute(attribute) : '' };
    state.cmdkOpen = true;
    state.cmdkQuery = '';
    render();
  }

  function closeQuickJump() {
    const invoker = quickJumpInvoker;
    state.cmdkOpen = false;
    render();
    let replacement = invoker?.control;
    if (invoker?.attribute && !root.contains(replacement)) {
      replacement = Array.from(root.querySelectorAll('[' + invoker.attribute + ']'))
        .find((control) => control.getAttribute(invoker.attribute) === invoker.value);
    }
    if (!root.contains(replacement)) replacement = null;
    (replacement || headerRegion.querySelector('[data-action="quick-jump"]'))?.focus({ preventScroll: true });
  }

  function onKeyDown(e) {
    if (state.unmounted || e.defaultPrevented) return;
    const quickJumpKey = (e.metaKey || e.ctrlKey) && String(e.key || '').toLowerCase() === 'k';
    const slashQuickJump = !e.metaKey && !e.ctrlKey && !e.altKey && e.key === '/' && !isEditableTarget(e.target) && !state.cmdkOpen;
    if (state.mode !== 'local' && (state.cmdkOpen || quickJumpKey || slashQuickJump) && e.target?.nodeType === 1 && !root.contains(e.target)) return;
    if (quickJumpKey) {
      e.preventDefault();
      if (state.cmdkOpen) closeQuickJump();
      else openQuickJump();
      return;
    }
    if (slashQuickJump) {
      e.preventDefault();
      openQuickJump();
      return;
    }
    if (amnionAvailableForSource() && (e.metaKey || e.ctrlKey) && String(e.key || '').toLowerCase() === 'j') {
      e.preventDefault();
      toggleAmnion();
      return;
    }
    if (e.key === 'Escape') {
      if (state.cloudModalOpen) {
        e.preventDefault();
        closeCloudProModal();
      } else if (state.cmdkOpen) {
        e.preventDefault();
        closeQuickJump();
      } else if (state.inspector) {
        closeInspector();
      } else if (state.rosterOpen) {
        closeAgentsDrawer();
      } else if (state.attentionOpen) {
        state.attentionOpen = false;
        render();
      } else if (state.lens === 'manifold' && state.manifoldAssemblyMode && horizonAssemblyOrigin !== null) {
        e.preventDefault();
        setAssemblyMode(false);
      } else if (state.lens === 'manifold' && (state.manifoldFilterOpen || state.manifoldSignalsOpen || state.manifoldTimelineOpen)) {
        state.manifoldFilterOpen = false;
        state.manifoldSignalsOpen = false;
        state.manifoldTimelineOpen = false;
        render();
      } else if (state.lens === 'manifold' && state.manifoldDirectoryOpen) {
        state.manifoldDirectoryOpen = false;
        render();
      } else if (state.lens === 'manifold' && state.manifoldIsolated) {
        state.manifoldIsolated = '';
        render();
      } else if (state.lens === 'manifold' && state.manifoldLayerSlice) {
        state.manifoldLayerSlice = '';
        render();
      } else if (state.lens === 'manifold' && state.manifoldCompareMode) {
        state.manifoldCompareMode = false;
        state.manifoldCompareRev = '';
        refreshManifold({ silent: true });
      } else if (state.lens === 'evolution' && state.zoomLevel === 2) {
        returnToEvolutionCanvas();
      } else if (state.lens === 'evolution' && state.zoomLevel > 0) {
        state.zoomLevel = state.zoomLevel - 1;
        render();
      }
      return;
    }
    if (!e.metaKey && !e.ctrlKey && !e.altKey && !isEditableTarget(e.target) && !state.cmdkOpen) {
      const keyLow = String(e.key || '').toLowerCase();
      if (state.lens === 'manifold') {
        if (keyLow === 'i' && state.manifoldSelectedComponent) {
          e.preventDefault();
          setManifoldIsolate(state.manifoldSelectedComponent);
          return;
        }
        if (keyLow === 'c' && state.manifoldData) {
          e.preventDefault();
          toggleManifoldCompare();
          return;
        }
        if ((e.key === 'ArrowLeft' || e.key === 'ArrowRight') && state.manifoldData && Array.isArray(state.manifoldData.revisions) && state.manifoldData.revisions.length > 1) {
          e.preventDefault();
          const revs = state.manifoldData.revisions;
          let idx = revs.findIndex((r) => r.sha === state.manifoldRev);
          if (idx === -1) idx = revs.length - 1;
          const nextIdx = e.key === 'ArrowLeft' ? Math.max(0, idx - 1) : Math.min(revs.length - 1, idx + 1);
          if (nextIdx !== idx) {
            setManifoldRev(revs[nextIdx].sha);
          }
          return;
        }
      }
      if (e.key === '1') {
        setZoomLevel(0);
      } else if (e.key === '2') {
        setZoomLevel(1);
      } else if (e.key === '3') {
        setZoomLevel(2);
      } else if ((e.key === '[' || e.key === ']') && !state.inspector && !state.cloudModalOpen && !state.rosterOpen) {
        e.preventDefault();
        const idx = Math.max(0, LENSES.findIndex((l) => l.id === state.lens));
        const nextIdx = e.key === '[' ? (idx - 1 + LENSES.length) % LENSES.length : (idx + 1) % LENSES.length;
        if (state.zoomLevel === 0) state.zoomLevel = 1;
        setLens(LENSES[nextIdx].id);
      }
    }
  }

  if (win && typeof win.addEventListener === 'function') {
    win.addEventListener('keydown', onKeyDown);
  }

  function matchesSearch(...fields) {
    const q = state.search.trim().toLowerCase();
    if (!q) return true;
    return fields.some((f) => String(f || '').toLowerCase().includes(q));
  }

  function isProjectionBehindHead(source = state.snapshot.source) {
    const head = String(source?.head_commit || source?.head_sha || '').trim().toLowerCase();
    const projected = String(source?.last_projected_revision_sha || '').trim().toLowerCase();
    return Boolean(head && projected && head !== projected);
  }

  function currentSnapshotView() {
    const source = state.snapshot.source;
    const reconnecting = Boolean(state.observationContinuity &&
      (state.observationContinuity.needsSnapshot ||
        ['refreshing', 'recovering', 'superseded'].includes(state.observationContinuity.phase)));
    return !state.frozen && !state.loading && !source.replayed && !reconnecting &&
      !isProjectionBehindHead(source) &&
      source.publication_status !== 'missing' && source.publication_status !== 'not_published' &&
      (source.mode === 'fixture' || (source.freshness === 'live' && !hasUnexaminedEventRanges()));
  }

  function currentWorkspaceCustody(workspace) {
    return workspace?.custody_state === 'matching_lease' && state.snapshot.source.freshness === 'live' && currentSnapshotView();
  }

  function proofBadge(status, observedSource = state.snapshot.source) {
    const source = state.snapshot.source;
    const sameScope = observedSource === source || (
      observedSource.watermark !== '0' && observedSource.watermark === source.watermark &&
      observedSource.repository === source.repository && observedSource.checkout_id === source.checkout_id &&
      (observedSource.head_commit || observedSource.head_sha) === (source.head_commit || source.head_sha)
    );
    if (status === 'verified' && (!currentSnapshotView() || !sameScope)) return { label: 'Verified in snapshot', tone: 'amber' };
    return { label: status, tone: statusTone(status) };
  }

  function renderBanner() {
    if (state.remoteAuthError) {
      const bar = createEl(doc, 'div', 'dm-banner dm-banner--disconnected');
      bar.setAttribute('role', 'status');
      bar.setAttribute('data-remote-auth-denied', state.remoteAuthError.code);
      const left = createEl(doc, 'div', 'dm-banner-left');
      left.appendChild(createEl(doc, 'span', 'dm-banner-badge', 'REMOTE ACCESS DENIED'));
      left.appendChild(createEl(doc, 'span', '', state.remoteAuthError.message));
      bar.appendChild(left);
      return bar;
    }
    if (state.seatRequired) {
      const bar = createEl(doc, 'div', 'dm-banner dm-banner--stale');
      bar.setAttribute('role', 'status');
      const left = createEl(doc, 'div', 'dm-banner-left');
      left.appendChild(createEl(doc, 'span', 'dm-banner-badge', 'SEAT REQUIRED'));
      left.appendChild(createEl(doc, 'span', '', state.seatNotice));
      bar.appendChild(left);
      return bar;
    }
    const src = state.snapshot.source;
    if (!state.frozen && !src.replayed && showLocalSetup()) return null;
    const historical = state.frozen || src.replayed;
    const behindHead = isProjectionBehindHead(src);
    const missingPub = src.publication_status === 'missing' || src.publication_status === 'not_published';
    const partialPag = Boolean(src.pagination && src.pagination.has_more);
    const show = historical || behindHead || missingPub || partialPag || src.mode === 'fixture' || src.freshness === 'stale' || src.freshness === 'degraded' || src.freshness === 'disconnected' || src.mode === 'disconnected';
    const continuity = !show && state.observationContinuity;
    const unexamined = !historical && hasUnexaminedEventRanges();
    if (!show && !continuity && !unexamined) return null;

    const variant = src.mode === 'fixture' ? 'fixture' : (src.freshness === 'disconnected' || src.mode === 'disconnected' ? 'disconnected' : 'stale');
    const bar = createEl(doc, 'div', 'dm-banner dm-banner--' + variant + (state.frozen ? ' dm-banner--frozen' : '') + (src.replayed ? ' dm-banner--replayed' : ''));
    bar.setAttribute('role', variant === 'disconnected' ? 'alert' : 'status');
    bar.setAttribute('data-semantic-status', variant === 'disconnected' ? 'failed' : 'stale');

    const left = createEl(doc, 'div', 'dm-banner-left');
    if (historical) {
      const label = src.replayed ? (state.frozen ? 'FROZEN REPLAY' : 'SAVED OBSERVATION') : 'FROZEN OBSERVATION';
      left.appendChild(createEl(doc, 'span', 'dm-banner-badge', src.mode === 'fixture' ? label + ' · FIXTURE' : label));
      const details = [
        'Captured ' + (state.snapshot.generated_at || 'time unavailable'),
        'Checkout HEAD ' + (src.head_commit || src.head_sha || 'unavailable'),
        'Watermark ' + (src.watermark === '0' ? 'unavailable' : src.watermark),
        'Source status at capture ' + (src.captured_freshness || (src.mode === 'fixture' ? 'fixture' : src.freshness)),
      ];
      left.appendChild(createEl(doc, 'span', '', details.join(' · ')));
      if (src.notice) left.appendChild(createEl(doc, 'span', '', src.notice));
      if (state.frozen && state.observationContinuity) {
        left.appendChild(createEl(doc, 'span', '', 'Snapshot frozen. Resume live updates to check this repository.'));
      }
    } else if (continuity) {
      const polling = pollMs > 0;
      const phase = continuity.phase;
      const [label, message] = phase === 'refreshing' ? ['REFRESHING', 'Waiting for a fresh snapshot.']
        : phase === 'recovering' ? ['RECONNECTING', 'Live notifications returned. Waiting for a fresh snapshot.']
        : phase === 'superseded' ? ['RECONNECTING', 'Previous notification position is unavailable. Waiting for a fresh snapshot.']
        : polling ? ['POLLING', 'Live notifications interrupted. Checking this repository by polling.']
        : ['INTERRUPTED', 'Live notifications interrupted. Snapshot refresh remains available.'];
      left.appendChild(createEl(doc, 'span', 'dm-banner-badge', label));
      left.appendChild(createEl(doc, 'span', '', message));
    } else if (behindHead || missingPub) {
      const headShort = String(src.head_commit || src.head_sha || '').slice(0, 7);
      const projShort = String(src.last_projected_revision_sha || '').slice(0, 7);
      const badge = missingPub ? 'MISSING PUBLICATION' : 'PROJECTION BEHIND HEAD';
      left.appendChild(createEl(doc, 'span', 'dm-banner-badge', badge));
      const detail = missingPub
        ? `Observed HEAD ${headShort || 'unavailable'} has no published structural projection yet.`
        : `Last projected revision ${projShort} lags observed HEAD ${headShort}.`;
      const wmNote = src.watermark && src.watermark !== '0' ? ` · Governance watermark ${src.watermark}` : '';
      left.appendChild(createEl(doc, 'span', '', detail + wmNote));
      if (src.notice) left.appendChild(createEl(doc, 'span', '', src.notice));
    } else if (show) {
      const badgeText = src.mode === 'fixture'
        ? 'FIXTURE'
        : (partialPag && src.freshness === 'live' ? 'PARTIAL HISTORY' : src.freshness.toUpperCase());
      left.appendChild(createEl(doc, 'span', 'dm-banner-badge', badgeText));
      const pagText = partialPag && typeof src.pagination.loaded_count === 'number' && typeof src.pagination.total_count === 'number'
        ? `Loaded ${src.pagination.loaded_count} of ${src.pagination.total_count} records.`
        : '';
      left.appendChild(createEl(doc, 'span', '', src.notice || pagText || ('Source status: ' + src.freshness)));
    }
    if (unexamined) {
      left.appendChild(createEl(doc, 'span', 'dm-banner-badge', 'INCOMPLETE EVENT HISTORY'));
      left.appendChild(createEl(doc, 'span', '', 'See Pulse for sequence intervals outside the observed samples.'));
    }
    bar.appendChild(left);

    if (!state.frozen) {
      const retryBtn = createEl(doc, 'button', 'dm-btn', 'Refresh');
      retryBtn.type = 'button';
      retryBtn.addEventListener('click', () => { refresh(); });
      bar.appendChild(retryBtn);
    }
    return bar;
  }


  function renderTopbar() {
    const snap = state.snapshot;
    const src = snap.source;
    const bar = createEl(doc, 'header', 'dm-topbar');


    const left = createEl(doc, 'div', 'dm-topbar-left');
    const brandMark = createEl(doc, 'span', 'dm-brand-mark');
    brandMark.setAttribute('aria-hidden', 'true');
    const brandGlyph = createEl(doc, 'span', 'brand-glyph');
    brandGlyph.setAttribute('aria-hidden', 'true');
    brandMark.appendChild(brandGlyph);
    left.appendChild(brandMark);
    left.appendChild(createEl(doc, 'span', 'dm-slash-sep', '/'));

    const select = createEl(doc, 'select', 'dm-repo-select');
    select.setAttribute('aria-label', 'Select repository or Organization Horizon');

    const currentRepo = { id: state.selectedRepoId || 'default', label: src.repository || 'Repository' };
    const repoList = state.repositories.slice();
    if (repoList.length === 0 || (state.selectedRepoId && !repoList.some((repo) => repo.id === currentRepo.id))) {
      repoList.unshift(currentRepo);
    }

    const hzOpt = createEl(doc, 'option', '', `Organization Horizon (${repoList.length})`);
    hzOpt.value = HORIZON_OPTION_VALUE;
    const onHorizon = state.lens === 'evolution' && state.zoomLevel === 0;
    if (onHorizon) hzOpt.selected = true;
    select.appendChild(hzOpt);

    for (const r of repoList) {
      const baseLabel = r.label || r.name || r.id;
      const optLabel = r.is_duplicate_clone && r.checkout_name ? `${baseLabel} [${r.checkout_name}]` : baseLabel;
      const opt = createEl(doc, 'option', '', optLabel);
      opt.value = r.id;
      if (!onHorizon && r.id === state.selectedRepoId) opt.selected = true;
      select.appendChild(opt);
    }
    select.addEventListener('change', (ev) => {
      const val = ev.target.value;
      if (val === HORIZON_OPTION_VALUE) {
        setZoomLevel(0);
      } else {
        setRepository(val);
      }
    });
    left.appendChild(select);

    const freshness = src.mode === 'fixture' || (src.freshness === 'live' && !currentSnapshotView()) ? 'stale' : src.freshness;
    left.appendChild(createEl(doc, 'span', 'dm-status-dot dm-status-dot--' + freshness));
    if (src.branch && !onHorizon) {
      left.appendChild(createEl(doc, 'span', 'dm-meta-inline', src.branch + (src.head_sha ? ' · ' + src.head_sha.slice(0, 7) : '')));
    }
    if (src.viewer_role) {
      const roleLabel = src.viewer_role.toLowerCase() === 'overseer' ? 'Overseer' : 'Contributor';
      left.appendChild(createEl(doc, 'span', 'dm-role-pill', roleLabel));
    }
    if (options.headerSlot && options.headerSlot.nodeType === 1) {
      left.appendChild(options.headerSlot);
    }
    bar.appendChild(left);


    const nav = createEl(doc, 'nav', 'dm-lens-tabs');
    nav.setAttribute('aria-label', 'Darkmatter lenses');
    let activeLensBtn = null;
    for (const l of LENSES) {
      const isActive = !onHorizon && state.lens === l.id;
      const btn = createEl(doc, 'button', 'dm-lens-tab' + (isActive ? ' dm-lens-tab--active' : ''), l.label);
      btn.type = 'button';
      btn.setAttribute('data-lens', l.id);
      btn.setAttribute('aria-current', isActive ? 'page' : 'false');
      btn.addEventListener('click', () => {
        if (onHorizon && l.id === 'evolution') {
          setZoomLevel(1);
        } else {
          if (state.zoomLevel === 0) state.zoomLevel = 1;
          setLens(l.id);
        }
      });
      nav.appendChild(btn);
      if (isActive) activeLensBtn = btn;
    }
    if (typeof win?.requestAnimationFrame === 'function') {
      win.requestAnimationFrame(() => glidingPills.sync(nav, activeLensBtn, { scopeKey: 'dm-lens-tabs', doc }));
    } else {
      glidingPills.sync(nav, activeLensBtn, { scopeKey: 'dm-lens-tabs', doc, immediate: true });
    }
    bar.appendChild(nav);


    const right = createEl(doc, 'div', 'dm-topbar-right');

    const cmdBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle');
    cmdBtn.type = 'button';
    cmdBtn.setAttribute('aria-label', 'Quick jump command palette (navigation only)');
    cmdBtn.setAttribute('data-action', 'quick-jump');
    cmdBtn.title = 'Quick jump - navigation only (Cmd+K or /)';
    cmdBtn.appendChild(createEl(doc, 'span', 'dm-kbd', '⌘K'));
    cmdBtn.addEventListener('click', openQuickJump);
    right.appendChild(cmdBtn);

    const densityBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle dm-btn--icon', state.density === 'compact' ? ICON_GLYPH_LANGUAGE.density_compact : ICON_GLYPH_LANGUAGE.density_comfortable);
    densityBtn.type = 'button';
    densityBtn.setAttribute('data-action', 'density-toggle');
    densityBtn.setAttribute('aria-pressed', String(state.density === 'compact'));
    densityBtn.setAttribute('aria-label', state.density === 'compact' ? 'Switch to Comfortable density' : 'Switch to Compact density');
    densityBtn.title = state.density === 'compact' ? 'Density: Compact (switch to Comfortable)' : 'Density: Comfortable (switch to Compact)';
    densityBtn.addEventListener('click', () => {
      setDensity(state.density === 'compact' ? 'comfortable' : 'compact');
    });
    right.appendChild(densityBtn);

    const themeBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle dm-btn--icon', state.theme === 'dark' ? '☀' : '☾');
    themeBtn.type = 'button';
    themeBtn.setAttribute('data-action', 'theme-toggle');
    themeBtn.setAttribute('aria-label', state.theme === 'dark' ? 'Switch to Light appearance' : 'Switch to Dark appearance');
    themeBtn.title = state.theme === 'dark' ? 'Switch to Light appearance' : 'Switch to Dark appearance';
    themeBtn.addEventListener('click', () => {
      setTheme(state.theme === 'dark' ? 'light' : 'dark');
    });
    right.appendChild(themeBtn);

    const freezeBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle' + (state.frozen ? ' dm-btn--active' : ''), state.frozen ? 'Frozen' : (src.replayed ? 'Freeze' : 'Live'));
    freezeBtn.type = 'button';
    freezeBtn.setAttribute('data-action', 'freeze-toggle');
    freezeBtn.setAttribute('aria-pressed', String(state.frozen));
    freezeBtn.disabled = !state.frozen && (state.seatRequired || state.loading || src.mode === 'disconnected' || src.freshness === 'disconnected');
    freezeBtn.title = state.frozen ? (src.replayed ? 'Resume reading the snapshot file' : 'Resume live observation') : 'Freeze the current observation';
    freezeBtn.addEventListener('click', toggleObservationFreeze);
    right.appendChild(freezeBtn);

    const activeAgents = snap.summary.active_agents || 0;
    const agentsBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle' + (state.rosterOpen ? ' dm-btn--active' : ''), activeAgents > 0 ? `Agents · ${activeAgents}` : 'Agents');
    agentsBtn.type = 'button';
    agentsBtn.setAttribute('data-action', 'agents-toggle');
    agentsBtn.setAttribute('aria-expanded', String(state.rosterOpen));
    agentsBtn.addEventListener('click', () => {
      state.rosterOpen = !state.rosterOpen;
      if (state.rosterOpen) state.inspector = null;
      render();
    });
    right.appendChild(agentsBtn);

    if (state.remoteView) {
      const scopePill = createEl(doc, 'span', 'dm-badge dm-badge--neutral');
      scopePill.setAttribute('data-remote-view-scope', 'true');
      const scopeParts = ['Remote'];
      if (state.remoteView.orgId) scopeParts.push(state.remoteView.orgId);
      scopeParts.push('Read-Only');
      scopePill.textContent = scopeParts.join(' · ');
      scopePill.title = state.remoteView.principal
        ? `Scoped read-only remote view (${state.remoteView.principal})`
        : 'Scoped read-only remote view';
      right.appendChild(scopePill);
    }

    if (amnionAvailableForSource()) {
      const amnionBtn = createEl(doc, 'button', 'dm-btn dm-amnion-toggle' + (state.amnionOpen ? ' dm-btn--active' : ''));
      amnionBtn.type = 'button';
      amnionBtn.setAttribute('data-action', 'amnion-toggle');
      amnionBtn.setAttribute('aria-expanded', String(state.amnionOpen));
      amnionBtn.title = 'Toggle Amnion contextual panel (Cmd+J)';
      if (state.amnionAttention) {
        amnionBtn.setAttribute('data-amnion-attention', state.amnionAttention);
        amnionBtn.appendChild(createEl(doc, 'span', 'dm-status-dot dm-status-dot--' + state.amnionAttention));
      }
      amnionBtn.appendChild(createEl(doc, 'span', '', 'Amnion'));
      amnionBtn.addEventListener('click', () => {
        toggleAmnion();
      });
      right.appendChild(amnionBtn);
    }

    if (state.cloudConnectAvailable) {
      const proBtn = createEl(doc, 'button', 'dm-btn dm-pro-btn' + (state.cloudFleetActive ? ' dm-pro-btn--connected' : ''));
      proBtn.type = 'button';
      proBtn.setAttribute('data-action', 'cloud-connect');
      proBtn.setAttribute('aria-expanded', String(state.cloudModalOpen));
      proBtn.title = state.cloudFleetActive
        ? 'Connected to Darkmatter Pro shared workspace'
        : 'Upgrade to Darkmatter Pro for shared governed repository knowledge and authorized organizational visibility';
      if (state.cloudFleetActive) {
        proBtn.appendChild(createEl(doc, 'span', 'dm-status-dot dm-status-dot--emerald'));
      }
      proBtn.appendChild(createEl(doc, 'span', '', state.cloudFleetActive ? 'Darkmatter Pro · Connected' : 'Darkmatter Pro'));
      proBtn.addEventListener('click', () => {
        state.cloudModalOpen = true;
        state.cmdkOpen = false;
        state.cloudActionNotice = '';
        render();
        loadCloudConnectStatus();
      });
      right.appendChild(proBtn);
    }

    const refreshBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle dm-btn--icon', '↻');
    refreshBtn.type = 'button';
    refreshBtn.setAttribute('aria-label', state.frozen ? 'Refresh accepted Git history' : 'Refresh snapshot');
    refreshBtn.title = state.frozen ? 'Refresh accepted Git history' : 'Refresh snapshot';
    refreshBtn.disabled = state.frozen && state.lens !== 'manifold';
    refreshBtn.addEventListener('click', () => {
      refresh();
      if (state.lens === 'manifold' && typeof options.fetchManifold === 'function') {
        refreshManifold();
      }
    });
    right.appendChild(refreshBtn);

    bar.appendChild(right);
    return bar;
  }

  function renderEmpty(title, subtitle, stateOpts = {}) {
    return renderStatePanel(doc, {
      kind: stateOpts.kind || 'empty',
      title,
      detail: subtitle,
      status: stateOpts.status,
      badgeLabel: stateOpts.badgeLabel,
      actionLabel: stateOpts.actionLabel,
      onAction: stateOpts.onAction,
    });
  }

  function activeDiscoveryReport() {
    return state.snapshot?.source?.discovery || state.discovery || null;
  }

  function resolveChooseProjectFolderHandler() {
    if (typeof options.onChooseProjectFolder === 'function') {
      return () => options.onChooseProjectFolder();
    }
    const post = win?.webkit?.messageHandlers?.chooseProjectFolder?.postMessage;
    if (typeof post === 'function') {
      return () => post.call(win.webkit.messageHandlers.chooseProjectFolder, null);
    }
    return null;
  }

  function inferDiscoveryStatus(src, discovery) {
    if (discovery && discovery.status) return discovery.status;
    if (src.local_state === 'directory_missing') return 'missing_root';
    if (src.local_state === 'directory_unavailable' || src.local_state === 'directory_required') return 'unreadable_root';
    if (src.local_state === 'no_repositories') return 'empty';
    return '';
  }

  function showLocalSetup() {
    return state.mode === 'local' && !state.snapshot.source.replayed && LOCAL_SETUP_TITLES.has(state.snapshot.source.local_state) &&
      (state.lens !== 'manifold' || !state.manifoldData);
  }

  function renderLocalSetup(workspaceNode) {
    const src = state.snapshot.source;
    const discovery = activeDiscoveryReport();
    const discStatus = inferDiscoveryStatus(src, discovery);
    const statusMeta = DISCOVERY_STATUS_META.get(discStatus) || null;
    const scroll = createEl(doc, 'div', 'dm-scroll-view');
    const detail = (discovery && discovery.summary) || src.notice;
    const panel = renderEmpty(LOCAL_SETUP_TITLES.get(src.local_state), detail, statusMeta
      ? { kind: statusMeta.kind, badgeLabel: statusMeta.badge }
      : {});
    panel.setAttribute('role', 'region');
    panel.setAttribute('aria-label', 'Local repository setup');
    if (discStatus) panel.setAttribute('data-discovery-status', discStatus);
    const setupOpts = createEl(doc, 'div', 'dm-local-setup');

    if (discovery && discovery.scanned_paths.length > 0) {
      const scannedRow = createEl(doc, 'div', 'dm-discovery-scanned');
      scannedRow.setAttribute('data-discovery-scanned', 'true');
      scannedRow.appendChild(createEl(doc, 'span', '', 'Scanned: '));
      scannedRow.appendChild(createEl(doc, 'code', 'dm-mono-id', discovery.scanned_paths.join(', ')));
      setupOpts.appendChild(scannedRow);
    }

    if (discovery && discovery.issues.length > 0) {
      const issueList = createEl(doc, 'ul', 'dm-discovery-issues');
      issueList.setAttribute('data-discovery-issues', 'true');
      for (const issue of discovery.issues) {
        const li = createEl(doc, 'li', '', issue.message || issue.path || issue.code);
        li.setAttribute('data-discovery-issue-code', issue.code);
        issueList.appendChild(li);
      }
      setupOpts.appendChild(issueList);
    }

    if (src.local_state === 'no_local_store') {
      setupOpts.appendChild(createEl(doc, 'span', '', 'Accepted Git history is available in Manifold after the first commit.'));
    } else if (src.local_state === 'configured_source_unavailable') {
      setupOpts.appendChild(createEl(doc, 'span', '', 'Use the checkout’s configured backend to inspect its governance records.'));
    }

    const chooseFolder = resolveChooseProjectFolderHandler();
    const actionRow = createEl(doc, 'div', 'dm-discovery-actions');
    if (chooseFolder) {
      const chooseBtn = createEl(doc, 'button', 'dm-btn dm-btn--primary', 'Choose folder');
      chooseBtn.type = 'button';
      chooseBtn.setAttribute('data-action', 'choose-project-folder');
      chooseBtn.addEventListener('click', () => chooseFolder());
      actionRow.appendChild(chooseBtn);
    }
    const retry = createEl(doc, 'button', 'dm-btn', 'Check again');
    retry.type = 'button';
    retry.addEventListener('click', () => {
      refresh({ force: true });
      if (state.lens === 'manifold') refreshManifold();
    });
    actionRow.appendChild(retry);
    setupOpts.appendChild(actionRow);

    setupOpts.appendChild(createEl(
      doc,
      'span',
      '',
      chooseFolder
        ? 'Choose folder to scan a different project directory, or select a checkout explicitly with --repo (read-only; nothing is initialized or uploaded).'
        : 'Choose folder in the Darkmatter Mac app (Darkmatter -> Choose Project Folder...), or launch Darkmatter with an explicit --repo directory (read-only; nothing is initialized or uploaded).',
    ));
    const explicitRepoCmd = discovery?.recovery?.explicit_repo_cmd || 'darkmatter --repo "/path/to/project"';
    setupOpts.appendChild(createMachinedCopyBar({
      doc,
      win,
      text: explicitRepoCmd,
      kind: 'command',
      codeClass: 'dm-mono-id',
      ariaLabel: `Copy command: ${explicitRepoCmd}`,
    }));
    setupOpts.appendChild(createEl(doc, 'span', '', 'To explore sample data, launch the offline fixture.'));
    setupOpts.appendChild(createMachinedCopyBar({
      doc,
      win,
      text: 'darkmatter --fixture',
      kind: 'command',
      codeClass: 'dm-mono-id',
      ariaLabel: 'Copy command: darkmatter --fixture',
    }));
    panel.appendChild(setupOpts);
    scroll.appendChild(panel);
    workspaceNode.appendChild(scroll);
  }

  function renderPartialDiscoveryBanner() {
    if (state.mode !== 'local' || state.snapshot.source.replayed) return null;
    const discovery = activeDiscoveryReport();
    if (!discovery || discovery.status !== 'partial_error' || discovery.issues.length === 0) return null;
    const banner = createEl(doc, 'section', 'dm-discovery-notice');
    banner.setAttribute('role', 'status');
    banner.setAttribute('aria-label', 'Partial project discovery warning');
    banner.setAttribute('data-discovery-status', 'partial_error');

    const head = createEl(doc, 'div', 'dm-discovery-notice-head');
    head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'Partial discovery'));
    head.appendChild(createEl(
      doc,
      'span',
      'dm-discovery-notice-summary',
      discovery.summary || `Discovered ${discovery.discovered_count} readable projects while skipping ${discovery.issue_count} unreadable or broken entries.`,
    ));
    const chooseFolder = resolveChooseProjectFolderHandler();
    if (chooseFolder) {
      const chooseBtn = createEl(doc, 'button', 'dm-btn', 'Choose folder');
      chooseBtn.type = 'button';
      chooseBtn.setAttribute('data-action', 'choose-project-folder');
      chooseBtn.addEventListener('click', () => chooseFolder());
      head.appendChild(chooseBtn);
    }
    banner.appendChild(head);

    if (discovery.scanned_paths.length > 0) {
      const scannedRow = createEl(doc, 'div', 'dm-discovery-scanned');
      scannedRow.setAttribute('data-discovery-scanned', 'true');
      scannedRow.appendChild(createEl(doc, 'span', '', 'Scanned: '));
      scannedRow.appendChild(createEl(doc, 'code', 'dm-mono-id', discovery.scanned_paths.join(', ')));
      banner.appendChild(scannedRow);
    }

    const list = createEl(doc, 'ul', 'dm-discovery-issues');
    list.setAttribute('data-discovery-issues', 'true');
    for (const issue of discovery.issues) {
      const li = createEl(doc, 'li', '', issue.message || issue.path || issue.code);
      li.setAttribute('data-discovery-issue-code', issue.code);
      list.appendChild(li);
    }
    banner.appendChild(list);

    banner.appendChild(createEl(
      doc,
      'div',
      'dm-discovery-recover',
      'Readable projects remain available. Choose folder or open an explicit checkout with darkmatter --repo "/path/to/project" (read-only; nothing is initialized or uploaded).',
    ));
    return banner;
  }

  function renderSeatRequiredState(parent) {
    const scroll = createEl(doc, 'div', 'dm-scroll-view');
    const box = createEl(doc, 'section', 'dm-seat-required');
    box.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'Paid seat required'));
    box.appendChild(createEl(doc, 'div', 'dm-empty-title', 'Repository observation requires an active seat'));
    box.appendChild(createEl(doc, 'div', 'dm-info-card-body', state.seatNotice || 'Contact your organization administrator in Decapod Cloud to assign a seat for this repository. Darkmatter is strictly read-only.'));
    scroll.appendChild(box);
    parent.appendChild(scroll);
  }

  function horizonRepositories() {
    if (Array.isArray(state.horizon?.repositories)) return state.horizon.repositories;
    if (state.repositories.length > 0) return state.repositories;
    const { source, summary, reported_completion: completion } = state.snapshot;
    return [{
      id: state.selectedRepoId || 'default',
      label: source.repository,
      freshness: source.freshness,
      replayed: source.replayed,
      active_agents: summary.active_agents,
      tasks_in_progress: summary.tasks_in_progress,
      tasks_blocked: summary.tasks_blocked,
      tasks_active_leased: summary.tasks_active_leased,
      tasks_stale_leased: summary.tasks_stale_leased,
      ...completion,
      attention_count: state.snapshot.attention.length,
      watermark: source.watermark,
    }];
  }




  function renderEvolutionLens(workspaceNode) {
    if (state.zoomLevel === 0) {
      renderHorizonZoom0(workspaceNode);
      return;
    }
    if (state.zoomLevel === 2) {
      renderCommitmentDeepDiveZoom2(workspaceNode);
      return;
    }
    if (state.evolutionView === 'delivery' && state.snapshot.prospective_delivery) {
      renderProspectiveDelivery(workspaceNode);
      return;
    }
    if (state.evolutionView === 'map') {
      renderEvolutionMap(workspaceNode);
      return;
    }
    if (state.evolutionView === 'capsules' && (state.snapshot.evolution_capsules || state.liveCapsulesData)) {
      renderEvolutionCapsules(workspaceNode);
      return;
    }
    renderEvolutionCanvasZoom1(workspaceNode);
  }

  function observationTailLabel() {
    const source = state.snapshot.source;
    if (source.replayed) return 'Latest in file';
    if (state.frozen) return 'Pinned latest';
    if (source.mode === 'fixture') return 'Latest in fixture';
    return currentSnapshotView() ? 'LIVE' : 'Latest observed';
  }

  function renderEvolutionCapsuleRows(containerNode, heading, records, renderRecord) {
    if (!records.length) return;
    const group = createEl(doc, 'section', 'dm-capsule-evidence');
    group.appendChild(createEl(doc, 'h3', 'dm-panel-heading', heading + ' (' + records.length + ')'));
    for (const entry of records.slice(0, 12)) group.appendChild(renderRecord(entry));
    if (records.length > 12) {
      const disclosure = createEl(doc, 'details', 'dm-raw-details');
      disclosure.appendChild(createEl(doc, 'summary', 'dm-raw-summary', 'Show ' + (records.length - 12) + ' more'));
      disclosure.addEventListener('toggle', () => {
        if (!disclosure.open || disclosure.children.length > 1) return;
        for (const entry of records.slice(12)) disclosure.appendChild(renderRecord(entry));
      });
      group.appendChild(disclosure);
    }
    containerNode.appendChild(group);
  }

  function renderLiveEvolutionSection(pane, live) {
    const section = createEl(doc, 'section', 'dm-live-baseline-bar');
    section.setAttribute('data-live-evolution-panel', 'true');
    section.setAttribute('aria-label', 'Pinned baseline and live workspace comparison');

    const roleLabels = {
      remote_tracking: 'Remote tracking',
      local_base: 'Local base',
      merge_base: 'Merge-base',
      explicit_ref: 'Explicit ref',
    };
    const consistencyLabels = {
      consistent: 'Consistent',
      non_atomic_drift: 'Non-atomic drift',
      degraded: 'Degraded',
    };
    const driftLabels = {
      uncommitted_workspace_changes: 'Uncommitted workspace changes',
      unclassified_live_changes: 'Unclassified live changes',
      stale_validation_for_live_head: 'Stale validation for live HEAD',
      baseline_refs_diverged: 'Local, remote, and merge-base refs diverged',
      non_atomic_observation_drift: 'Non-atomic observation drift',
      degraded_observation: 'Degraded observation',
      head_diverged_from_verified_candidate: 'HEAD diverged from last verified candidate',
    };
    const confidenceLabels = {
      unverified_claim: 'Unverified claim',
      observed_only: 'Observed only',
      partially_verified: 'Partially verified',
      verified_clean_head: 'Verified on clean HEAD',
      stale_invalidated: 'Stale / invalidated',
    };
    const shortId = (sha) => (typeof sha === 'string' && sha.length > 12 ? sha.slice(0, 12) : (sha || 'unavailable'));

    const topRow = createEl(doc, 'div', 'dm-live-top-row');
    const baseline = live.baseline || {};
    const candidates = Array.isArray(baseline.candidates) ? baseline.candidates : [];


    const selectorWrap = createEl(doc, 'label', 'dm-live-selector-wrap');
    selectorWrap.appendChild(createEl(doc, 'span', 'dm-panel-heading', 'Pinned baseline'));
    if (candidates.length > 0 && typeof options.fetchEvolutionCapsules === 'function') {
      const select = createEl(doc, 'select', 'dm-live-select');
      select.setAttribute('data-action', 'evolution-baseline-select');
      select.setAttribute('aria-label', 'Select comparison baseline');
      const currentValue = baseline.role === 'explicit_ref' ? (baseline.ref || '') : (baseline.role || '');
      for (const cand of candidates) {
        const opt = createEl(doc, 'option');
        const val = cand.role === 'explicit_ref' ? (cand.ref || '') : (cand.role || '');
        opt.value = val;
        const rLabel = roleLabels[cand.role] || cand.role || 'Ref';
        opt.textContent = rLabel + ': ' + (cand.display_ref || cand.ref || '') + ' (' + shortId(cand.commit_sha) + ')';
        if (val === currentValue) opt.selected = true;
        select.appendChild(opt);
      }
      select.value = currentValue;
      select.addEventListener('change', () => {
        setEvolutionBaselineRef(select.value);
      });
      selectorWrap.appendChild(select);
    } else {
      const pinnedText = (roleLabels[baseline.role] || 'Baseline') + ': ' + (baseline.display_ref || baseline.ref || 'unavailable');
      selectorWrap.appendChild(createEl(doc, 'span', 'dm-mono-id', pinnedText));
    }
    topRow.appendChild(selectorWrap);


    const statusPills = createEl(doc, 'div', 'dm-live-workspace-pills');
    const consistency = live.observation_consistency || 'degraded';
    const consBadge = createEl(doc, 'span', 'dm-live-consistency dm-live-consistency--' + consistency,
      'Observation: ' + (consistencyLabels[consistency] || consistency));
    consBadge.setAttribute('data-live-consistency', consistency);
    statusPills.appendChild(consBadge);

    const freshness = live.freshness || 'degraded';
    const freshBadge = createEl(doc, 'span', 'dm-live-freshness', 'Freshness: ' + formatFieldLabel(freshness));
    freshBadge.setAttribute('data-live-freshness', freshness);
    statusPills.appendChild(freshBadge);
    topRow.appendChild(statusPills);
    section.appendChild(topRow);

    if (live.consistency_reason) {
      section.appendChild(createEl(doc, 'div', 'dm-info-card-body', live.consistency_reason));
    }


    const pinnedRow = createEl(doc, 'div', 'dm-mono-id dm-live-pinned-identity');
    pinnedRow.setAttribute('data-live-pinned-baseline', 'true');
    const pinnedParts = [
      (roleLabels[baseline.role] || baseline.role || 'Baseline') + ' ' + (baseline.ref || baseline.display_ref || 'unavailable'),
      baseline.commit_sha ? 'commit ' + shortId(baseline.commit_sha) : 'commit unavailable',
      baseline.tree_sha ? 'tree ' + shortId(baseline.tree_sha) : 'tree unavailable',
    ];
    pinnedRow.textContent = pinnedParts.join(' · ');
    if (baseline.commit_sha || baseline.tree_sha) {
      pinnedRow.title = 'commit=' + (baseline.commit_sha || '') + ' tree=' + (baseline.tree_sha || '');
    }
    section.appendChild(pinnedRow);

    if (baseline.ref_separation_distinct) {
      const sepParts = [];
      if (baseline.remote_tracking?.available) sepParts.push('origin: ' + shortId(baseline.remote_tracking.commit_sha));
      if (baseline.local_base?.available) sepParts.push('local: ' + shortId(baseline.local_base.commit_sha));
      if (baseline.merge_base?.available) sepParts.push('merge-base: ' + shortId(baseline.merge_base.commit_sha));
      const divBadge = createEl(doc, 'div', 'dm-live-drift-banner',
        'Distinct baseline refs observed: ' + sepParts.join(' · '));
      divBadge.setAttribute('data-live-ref-diverged', 'true');
      section.appendChild(divBadge);
    }


    const ws = live.workspace || {};
    const wsRow = createEl(doc, 'div', 'dm-mono-id dm-live-workspace-row');
    wsRow.setAttribute('data-live-workspace-bar', 'true');
    const wsParts = [
      'Worktree ' + (ws.worktree_id || 'unavailable') + (ws.is_linked_worktree ? ' (linked)' : ''),
      'branch ' + (ws.branch || 'detached'),
      'HEAD ' + shortId(ws.head_sha),
      (ws.committed_diff_count || 0) + ' committed',
      (ws.staged_count || 0) + ' staged',
      (ws.unstaged_count || 0) + ' unstaged',
      (ws.untracked_count || 0) + ' untracked',
    ];
    wsRow.textContent = wsParts.join(' · ');
    section.appendChild(wsRow);


    const delivery = live.prospective_delivery;
    if (delivery?.drift_detected) {
      const driftBox = createEl(doc, 'div', 'dm-live-drift-banner');
      driftBox.setAttribute('data-live-drift-banner', 'true');
      const reasons = (delivery.drift_reasons || []).map((r) => driftLabels[r] || r);
      driftBox.appendChild(createEl(doc, 'div', 'dm-card-title',
        'Prospective delivery drift detected (' + (delivery.uncommitted_files || 0) + ' uncommitted, ' + (delivery.stale_checks || 0) + ' stale checks)'));
      if (reasons.length) {
        driftBox.appendChild(createEl(doc, 'div', 'dm-info-card-body', reasons.join(' · ')));
      }
      if (Array.isArray(delivery.expected_validation_requirements) && delivery.expected_validation_requirements.length) {
        driftBox.appendChild(createEl(doc, 'div', 'dm-info-card-body',
          'Next validation: ' + delivery.expected_validation_requirements.join(' · ')));
      }
      section.appendChild(driftBox);
    }


    const liveCapsules = Array.isArray(live.capsules) ? live.capsules : [];
    if (liveCapsules.length > 0) {
      const list = createEl(doc, 'section', 'dm-capsule-evidence');
      list.setAttribute('data-live-capsule-list', 'true');
      list.appendChild(createEl(doc, 'h3', 'dm-panel-heading',
        'Live Evolution Capsules (' + liveCapsules.length + ') · ' + (live.grouping_policy?.version || 'semantic-outcome-grouping.v1')));
      for (const cap of liveCapsules) {
        const card = createEl(doc, 'article', 'dm-live-capsule-card');
        card.setAttribute('data-live-evolution-capsule', cap.id || '');
        const meta = createEl(doc, 'div', 'dm-live-capsule-meta');
        meta.appendChild(createEl(doc, 'span', 'dm-live-category', formatFieldLabel(cap.category || 'behavior')));
        meta.appendChild(createEl(doc, 'span', 'dm-mono-id',
          formatFieldLabel(cap.state || 'observed') + ' · ' + (confidenceLabels[cap.confidence] || formatFieldLabel(cap.confidence || 'observed_only'))));
        card.appendChild(meta);
        card.appendChild(createEl(doc, 'div', 'dm-card-title', cap.caption || cap.id || 'Untitled capsule'));
        if (cap.intent_summary) {
          card.appendChild(createEl(doc, 'div', 'dm-info-card-body',
            (cap.claimed_by_agent ? 'Claimed intent: ' : 'Intent: ') + cap.intent_summary));
        }
        const ev = cap.evidence || {};
        card.appendChild(createEl(doc, 'div', 'dm-mono-id', [
          'Claimed ' + (ev.claimed?.length || 0),
          'Observed ' + (ev.observed?.length || 0),
          'Verified ' + (ev.verified?.length || 0),
          'Stale/Mismatched ' + (ev.stale_or_mismatched?.length || 0),
        ].join(' · ')));
        if (Array.isArray(cap.remaining_risks) && cap.remaining_risks.length) {
          card.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'Risks: ' + cap.remaining_risks.join(' · ')));
        }
        if (Array.isArray(cap.anchors) && cap.anchors.length) {
          const details = createEl(doc, 'details', 'dm-raw-details dm-live-anchors');
          details.appendChild(createEl(doc, 'summary', 'dm-raw-summary',
            'Inspect ' + cap.anchors.length + ' source anchors (read-only)'));
          for (const anchor of cap.anchors) {
            const line = anchor.path + ' [' + (anchor.states || []).join(', ') + '] +' + (anchor.additions || 0) + '/-' + (anchor.deletions || 0);
            details.appendChild(createEl(doc, 'div', 'dm-mono-id', line));
          }
          card.appendChild(details);
        }
        list.appendChild(card);
      }
      section.appendChild(list);
    }


    const unclassChanges = Array.isArray(live.unclassified_changes) ? live.unclassified_changes : [];
    if (unclassChanges.length > 0) {
      const unclassSec = createEl(doc, 'section', 'dm-live-unclassified');
      unclassSec.setAttribute('data-live-unclassified', 'true');
      unclassSec.appendChild(createEl(doc, 'h3', 'dm-panel-heading',
        'Unclassified live workspace changes (' + unclassChanges.length + ')'));
      unclassSec.appendChild(createEl(doc, 'div', 'dm-info-card-body',
        'These live workspace files are not bound to any recorded capsule and remain explicitly visible.'));
      for (const ch of unclassChanges) {
        const line = ch.path + ' · ' + (ch.change_kind || 'modified') + ' · [' + (ch.states || []).join(', ') + ']';
        unclassSec.appendChild(createEl(doc, 'div', 'dm-mono-id', line));
      }
      section.appendChild(unclassSec);
    }

    pane.appendChild(section);
  }

  function renderEvolutionCapsules(workspaceNode) {
    const snapshot = state.snapshot;
    const projection = snapshot.evolution_capsules;
    const selected = projection?.items?.find((capsule) => capsule.id === state.evolutionCapsuleId);
    const unclassified = state.evolutionCapsuleId === 'unclassified';
    const recordIndex = {
      tasks: new Map(snapshot.tasks.map((task) => [task.id, task])),
      obligations: new Map(snapshot.knowledge.filter((record) => record.kind === 'obligation').map((record) => [record.id, record])),
      decisions: new Map(snapshot.knowledge.filter((record) => record.kind === 'decision').map((record) => [record.id, record])),
      riskZones: new Map(snapshot.knowledge.filter((record) => record.kind === 'risk_zone').map((record) => [record.id, record])),
      workspaces: new Map(snapshot.workspaces.map((record) => [record.id, record])),
      events: new Map(snapshot.events.map((record) => [record.event_id, record])),
      proofs: new Map(snapshot.proofs.map((record) => [record.id, record])),
    };
    const viewIsCurrent = currentSnapshotView();
    function captionForCapsule(capsule) {
      if (isValidCapsuleCaption(capsule?.caption)) {
        return qualifyCaptionForView(capsule.caption, projection.observation, viewIsCurrent);
      }
      return synthesizeFallbackCapsuleCaption(capsule, snapshot, projection.observation, viewIsCurrent);
    }
    function captionForUnclassified() {
      if (isValidCapsuleCaption(projection.unclassified_caption)) {
        return qualifyCaptionForView(projection.unclassified_caption, projection.observation, viewIsCurrent);
      }
      const evCount = projection.unclassified_event_ids?.length || 0;
      const prCount = projection.unclassified_proof_ids?.length || 0;
      if (!evCount && !prCount) return null;
      const rev = shortCaptionRev(projection.observation?.observed_head);
      const freshness = String(projection.observation?.freshness || snapshot.source.freshness || 'disconnected');
      const tier = freshness === 'disconnected' ? 'unobserved' : 'observed';
      const meta = EPISTEMIC_CAPTION_TIERS[tier];
      const dims = {
        what_is_different: `${evCount} unclassified event(s) and ${prCount} unclassified proof/approval record(s) observed outside intent capsules`,
        why: 'Unclassified causality (no unambiguous task or intent reference in snapshot)',
        impact: 'Unclassified impact boundary (unbound activity may affect unattributed components or obligations)',
        current_certainty: `${meta.label} at rev ${rev} (${freshness} observation): records are unbound to any capsule`,
        remaining_work: `Review ${evCount} unclassified event(s) and ${prCount} unclassified proof record(s) to establish explicit attribution`,
      };
      return {
        schema_version: CAPSULE_CAPTION_SCHEMA,
        capsule_id: 'capsule:unclassified',
        short_text: `[${meta.label}] ${dims.what_is_different} | Why: ${dims.why} | Remaining: ${dims.remaining_work} (rev ${rev}, ${freshness})`,
        long_text: [
          'What is different: ' + dims.what_is_different,
          'Why: ' + dims.why,
          'Impact: ' + dims.impact,
          'Current certainty: ' + dims.current_certainty,
          'Remaining work: ' + dims.remaining_work,
        ].join('\n'),
        dimensions: dims,
        certainty: {
          tier,
          label: meta.label,
          confident_verbs_admitted: false,
          source_revision: rev,
          freshness,
          observed_at: projection.observation?.observed_at || '',
          candidate_matched: false,
          stale_or_mismatched: freshness !== 'live',
          downgrade_reasons: ['unclassified records lack unambiguous task or intent binding'],
          provenance_note: `repo=${projection.observation?.repository || ''} rev=${rev} freshness=${freshness}`,
        },
        contradictions: [],
        risks: ['Unbound activity cannot be attributed to an intent capsule without explicit source references'],
        unclassified_outcomes: [
          ...(evCount ? [{ label: 'unclassified_events', summary: `${evCount} event(s) have no recorded task binding in this snapshot`, record_ids: projection.unclassified_event_ids }] : []),
          ...(prCount ? [{ label: 'unclassified_proofs', summary: `${prCount} proof or approval record(s) have no unambiguous capsule binding`, record_ids: projection.unclassified_proof_ids }] : []),
        ],
        evidence_locators: [
          ...(projection.unclassified_event_ids || []).slice(0, 8).map((id) => ({
            id, kind: 'event', label: recordIndex.events.get(id)?.summary || id, source_ref: 'event:' + id, applicability: 'unclassified',
          })),
          ...(projection.unclassified_proof_ids || []).map((id) => ({
            id, kind: 'proof', label: recordIndex.proofs.get(id)?.summary || id, source_ref: 'proof:' + id, applicability: 'unclassified',
          })),
        ],
      };
    }
    function createTierPill(tierKey) {
      const meta = EPISTEMIC_CAPTION_TIERS[tierKey] || EPISTEMIC_CAPTION_TIERS.unobserved;
      const pill = createEl(doc, 'span', 'dm-epistemic-tier ' + meta.cls, meta.glyph + ' ' + meta.label);
      pill.setAttribute('data-epistemic-tier', tierKey || 'unobserved');
      return pill;
    }
    function openEvidenceLocator(loc) {
      if (!loc) return;
      if (loc.kind === 'proof' && recordIndex.proofs.has(loc.id)) {
        const rec = recordIndex.proofs.get(loc.id);
        openInspector('proof', rec.summary || rec.id, rec);
      } else if (loc.kind === 'task' && recordIndex.tasks.has(loc.id)) {
        const rec = recordIndex.tasks.get(loc.id);
        openInspector('task', rec.title || rec.id, rec);
      } else if (loc.kind === 'obligation' && recordIndex.obligations.has(loc.id)) {
        const rec = recordIndex.obligations.get(loc.id);
        openInspector('obligation', rec.title || rec.id, rec);
      } else if (loc.kind === 'workspace' && recordIndex.workspaces.has(loc.id)) {
        const rec = recordIndex.workspaces.get(loc.id);
        openInspector('workspace', rec.branch || rec.id, rec);
      } else if (loc.kind === 'event' && recordIndex.events.has(loc.id)) {
        const rec = recordIndex.events.get(loc.id);
        openInspector('event', rec.summary || rec.kind || rec.event_id, rec);
      } else if (loc.kind === 'decision' && recordIndex.decisions.has(loc.id)) {
        const rec = recordIndex.decisions.get(loc.id);
        openInspector('decision', rec.title || rec.id, rec);
      } else if (loc.kind === 'risk_zone' && recordIndex.riskZones.has(loc.id)) {
        const rec = recordIndex.riskZones.get(loc.id);
        openInspector('risk_zone', rec.title || rec.id, rec);
      } else {
        openInspector('provenance', loc.label || loc.id, {
          id: loc.id,
          kind: loc.kind,
          source_ref: loc.source_ref,
          revision: loc.revision || projection.observation?.observed_head || 'unavailable',
          applicability: loc.applicability || 'recorded',
        });
      }
    }
    function renderEpistemicCaptionPanel(targetNode, caption) {
      if (!caption) return;
      const panel = createEl(doc, 'section', 'dm-capsule-caption-panel');
      panel.setAttribute('data-caption-schema', caption.schema_version || CAPSULE_CAPTION_SCHEMA);
      panel.setAttribute('data-caption-view', 'long');
      panel.setAttribute('data-epistemic-tier', caption.certainty?.tier || 'unobserved');

      const header = createEl(doc, 'div', 'dm-capsule-caption-header');
      header.appendChild(createTierPill(caption.certainty?.tier || 'unobserved'));
      header.appendChild(createEl(doc, 'span', 'dm-mono-id', [
        'rev ' + (caption.certainty?.source_revision || 'unavailable'),
        formatFieldLabel(caption.certainty?.freshness || 'disconnected'),
        caption.certainty?.confident_verbs_admitted ? 'Current-candidate kernel proof' : 'Confident completion language withheld',
      ].join(' · ')));
      panel.appendChild(header);

      const dl = createEl(doc, 'dl', 'dm-capsule-dimensions');
      const rows = [
        ['what_is_different', 'What is different', caption.dimensions.what_is_different],
        ['why', 'Why', caption.dimensions.why],
        ['impact', 'Impact', caption.dimensions.impact],
        ['current_certainty', 'Current certainty', caption.dimensions.current_certainty],
        ['remaining_work', 'Remaining work', caption.dimensions.remaining_work],
      ];
      for (const [key, label, value] of rows) {
        dl.appendChild(createEl(doc, 'dt', 'dm-capsule-dim-label', label));
        const dd = createEl(doc, 'dd', 'dm-capsule-dim-value', value);
        dd.setAttribute('data-caption-dimension', key);
        dl.appendChild(dd);
      }
      panel.appendChild(dl);

      if (caption.certainty?.downgrade_reasons?.length && !caption.certainty.confident_verbs_admitted) {
        const dg = createEl(doc, 'div', 'dm-capsule-downgrades');
        dg.setAttribute('data-caption-section', 'downgrade_reasons');
        dg.appendChild(createEl(doc, 'strong', 'dm-capsule-subhead', 'Certainty qualification: '));
        dg.appendChild(createEl(doc, 'span', 'dm-info-card-body', caption.certainty.downgrade_reasons.join('; ')));
        panel.appendChild(dg);
      }

      if (caption.contradictions?.length) {
        const box = createEl(doc, 'div', 'dm-capsule-contradictions');
        box.setAttribute('data-caption-section', 'contradictions');
        box.appendChild(createEl(doc, 'h4', 'dm-panel-heading', `Contradictions (${caption.contradictions.length})`));
        for (const item of caption.contradictions) {
          box.appendChild(createEl(doc, 'p', 'dm-info-card-body', `[${item.severity || 'high'}] ${item.summary}`));
        }
        panel.appendChild(box);
      }

      if (caption.risks?.length) {
        const box = createEl(doc, 'div', 'dm-capsule-risks');
        box.setAttribute('data-caption-section', 'risks');
        box.appendChild(createEl(doc, 'h4', 'dm-panel-heading', `Risks (${caption.risks.length})`));
        for (const r of caption.risks) {
          box.appendChild(createEl(doc, 'p', 'dm-info-card-body', r));
        }
        panel.appendChild(box);
      }

      if (caption.unclassified_outcomes?.length) {
        const box = createEl(doc, 'div', 'dm-capsule-unclassified');
        box.setAttribute('data-caption-section', 'unclassified');
        box.appendChild(createEl(doc, 'h4', 'dm-panel-heading', `Unclassified outcomes (${caption.unclassified_outcomes.length})`));
        for (const u of caption.unclassified_outcomes) {
          box.appendChild(createEl(doc, 'p', 'dm-info-card-body', `${u.label}: ${u.summary}`));
        }
        panel.appendChild(box);
      }

      if (caption.evidence_locators?.length) {
        const box = createEl(doc, 'div', 'dm-capsule-locators');
        box.setAttribute('data-caption-section', 'evidence_locators');
        box.appendChild(createEl(doc, 'h4', 'dm-panel-heading', `Evidence locators (${caption.evidence_locators.length})`));
        const list = createEl(doc, 'div', 'dm-capsule-locator-list');
        for (const loc of caption.evidence_locators) {
          const btn = createEl(doc, 'button', 'dm-evidence-locator-btn', `${loc.kind}: ${loc.id}${loc.applicability ? ' (' + loc.applicability + ')' : ''}`);
          btn.type = 'button';
          btn.setAttribute('data-evidence-locator-kind', loc.kind);
          btn.setAttribute('data-evidence-locator-id', loc.id);
          btn.title = `${loc.source_ref || loc.id}${loc.revision ? ' @ ' + loc.revision : ''}`;
          btn.addEventListener('click', () => openEvidenceLocator(loc));
          list.appendChild(btn);
        }
        box.appendChild(list);
        panel.appendChild(box);
      }

      targetNode.appendChild(panel);
    }
    const scroll = createEl(doc, 'div', 'dm-scroll-view');
    const pane = createEl(doc, 'section', 'dm-capsules');
    const nav = createEl(doc, 'nav', 'dm-subbar-group dm-capsule-nav');
    nav.setAttribute('aria-label', 'Evolution views');
    function navButton(label, activate, action) {
      const button = createEl(doc, 'button', 'dm-btn', label);
      button.type = 'button';
      if (action) button.setAttribute('data-action', action);
      button.addEventListener('click', activate);
      nav.appendChild(button);
      return button;
    }
    navButton('Horizon', () => setZoomLevel(0));
    navButton('Evolution Map', () => {
      state.evolutionView = 'map';
      render('view:map');
      if (typeof options.fetchEvolutionMap === 'function' && !state.evolutionMapData && !state.evolutionMapLoading) {
        refreshEvolutionMap();
      }
    }, 'evolution-map');
    navButton('Canvas', () => { state.evolutionView = 'canvas'; render('view:canvas'); }, 'evolution-canvas')
      .setAttribute('data-evolution-focus', 'capsule-canvas');
    if (snapshot.prospective_delivery) {
      navButton('Delivery PR', () => { state.evolutionView = 'delivery'; render('view:delivery'); }, 'evolution-delivery')
        .setAttribute('data-evolution-focus', 'capsule-delivery');
    }
    if (state.explorerAvailable || typeof options.fetchExplorer === 'function') {
      navButton('Workspace Explorer', () => setLens('explorer'), 'open-workspace-explorer');
    }
    if (selected || unclassified) {
      navButton('All capsules', () => showCapsule(''), 'evolution-capsule-list');
    }
    pane.appendChild(nav);

    const heading = createEl(doc, 'header', 'dm-capsule-heading');
    heading.appendChild(createEl(doc, 'h1', 'dm-page-title', selected?.title || (unclassified ? 'Unclassified activity' : 'Evolution Capsules')));
    const observation = projection?.observation || {
      repository: state.liveCapsulesData?.repository || snapshot.source.repository,
      observed_head: state.liveCapsulesData?.workspace?.head_sha || snapshot.source.head_sha,
      freshness: state.liveCapsulesData?.freshness || snapshot.source.freshness,
      observed_at: state.liveCapsulesData?.observed_at || snapshot.generated_at,
      watermark: snapshot.source.watermark,
    };
    heading.appendChild(createEl(doc, 'div', 'dm-mono-id', [
      observation.repository,
      observation.observed_head ? 'Observed HEAD ' + observation.observed_head.slice(0, 12) : 'Observed HEAD unavailable',
      formatFieldLabel(observation.freshness),
      observation.observed_at,
    ].filter(Boolean).join(' · ')));
    if (projection && (projection.clustering_version || projection.clustering_digest || projection.coverage_indicator)) {
      const cov = projection.coverage_indicator;
      const digestShort = projection.clustering_digest ? 'Digest ' + projection.clustering_digest.slice(0, 19) : '';
      const covParts = [];
      if (cov && typeof cov === 'object') {
        if (cov.status) covParts.push('Coverage: ' + formatFieldLabel(cov.status));
        if (cov.total_files > 0) covParts.push(`${cov.grouped_files}/${cov.total_files} files grouped`);
        if (cov.ungrouped_files > 0) covParts.push(`${cov.ungrouped_files} ungrouped files`);
        if (cov.anomalies_total > 0) covParts.push(`${cov.anomalies_total} anomalies`);
        if (cov.unknown_effects_total > 0) covParts.push(`${cov.unknown_effects_total} unknown effects`);
      }
      if (typeof projection.unclassified_count === 'number' && projection.unclassified_count > 0) {
        covParts.push(`${projection.unclassified_count} unclassified`);
      }
      const provNode = createEl(doc, 'div', 'dm-capsule-provenance dm-mono-id', [
        projection.clustering_version,
        digestShort,
        ...covParts,
      ].filter(Boolean).join(' · '));
      if (projection.clustering_digest) {
        provNode.title = projection.clustering_digest;
        provNode.setAttribute('data-clustering-digest', projection.clustering_digest);
      }
      heading.appendChild(provNode);
    }
    const source = snapshot.source;
    const baseline = source.fixture_baseline;
    if (baseline) {
      const details = createEl(doc, 'div', 'dm-mono-id', 'Pinned fixture baseline ' + baseline.ref + ' · ' + baseline.commit.slice(0, 12));
      details.title = baseline.commit;
      heading.appendChild(details);
      const identity = [source.checkout_id, observation.watermark].filter(Boolean).join(' · ');
      heading.appendChild(rowButton('Inspect fixture source', identity, () => openInspector('source', 'Fixture source', {
        repository: observation.repository, baseline_ref: baseline.ref, baseline_commit: baseline.commit,
        fixture_checkout: source.checkout_id, observed_head: observation.observed_head, observation_watermark: observation.watermark,
        captured_at: observation.observed_at, freshness: observation.freshness,
      })));
    }
    if (!baseline || !selected) {
      heading.appendChild(createEl(doc, 'p', 'dm-info-card-body', selected
        ? 'Accepted comparison baseline and observed workspace content are unavailable in this projection.'
        : unclassified ? 'These records have no unambiguous capsule reference in the loaded snapshot.'
          : 'Tasks are grouped by their recorded intent. Tasks without an intent remain separate.'));
    }
    pane.appendChild(heading);

    if (!selected && !unclassified) {
      if (state.liveCapsulesData) {
        renderLiveEvolutionSection(pane, state.liveCapsulesData);
      } else if (state.liveCapsulesLoading) {
        pane.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'Loading live baseline comparison...'));
      } else if (state.liveCapsulesError) {
        pane.appendChild(createEl(doc, 'div', 'dm-info-card-body', state.liveCapsulesError));
      }
    }

    const states = {
      draft_proposed: 'Draft / Proposed',
      proposed: 'Proposed',
      observed: 'Observed activity',
      evidence_pending: 'Evidence pending',
      proven: 'Proven (current)',
      contradicted: 'Contradicted',
      stale: 'Stale observation',
      superseded: 'Superseded',
      closed: 'Closed',
    };
    const coverageLabels = {
      verified_evidence_linked: 'Verified evidence linked',
      evidence_linked_with_gaps: 'Evidence linked with gaps',
      claims_only_unverified: 'Claims only (unverified)',
      observation_stale: 'Observation stale',
    };
    function effectiveLifecycleState(capsule) {
      return capsule?.contract?.lifecycle_state || capsule?.state || '';
    }
    function stateLabel(capsule) {
      const st = effectiveLifecycleState(capsule);
      return Object.hasOwn(states, st) ? states[st] : 'Unknown state';
    }
    function coverageLabel(capsule) {
      if (!capsule?.coverage_indicator) return '';
      return Object.hasOwn(coverageLabels, capsule.coverage_indicator)
        ? coverageLabels[capsule.coverage_indicator]
        : formatFieldLabel(capsule.coverage_indicator);
    }
    function showCapsule(id) {
      state.evolutionCapsuleId = id;
      renderWorkspaceOnly();
      const title = container.querySelector?.('.dm-capsule-heading h1');
      title?.setAttribute('tabindex', '-1');
      title?.focus();
    }
    function rowButton(title, caption, onClick) {
      const button = createEl(doc, 'button', 'dm-capsule-row');
      button.type = 'button';
      button.appendChild(createEl(doc, 'span', 'dm-card-title', title));
      if (caption) button.appendChild(createEl(doc, 'span', 'dm-info-card-body', caption));
      button.addEventListener('click', onClick);
      return button;
    }
    function loaded(ids, index) {
      return (ids || []).map((id) => index.get(id)).filter(Boolean);
    }
    function showEvidence(eventIds, proofIds) {
      const events = loaded(eventIds, recordIndex.events);
      const proofs = loaded(proofIds, recordIndex.proofs);
      renderEvolutionCapsuleRows(pane, 'Observed events', events, (event) =>
        rowButton(event.summary || event.kind || event.event_id, [event.ts, event.tier].filter(Boolean).join(' · '),
          () => openInspector('event', event.summary || event.kind || event.event_id, event)));
      renderEvolutionCapsuleRows(pane, 'Proof and claim records', proofs, (proof) => {
        const evidence = evidenceDescription(proof, snapshot.source);
        const button = rowButton(proof.summary || proof.id, 'Recorded ' + evidence.result + ' · ' + PROOF_SCOPE_LABELS[evidence.scope],
          () => openInspector('proof', proof.summary || proof.id, proof));
        button.setAttribute('data-evidence-scope', evidence.scope);
        return button;
      });
      const missing = (eventIds?.length || 0) + (proofIds?.length || 0) - events.length - proofs.length;
      if (missing > 0) {
        pane.appendChild(createEl(doc, 'div', 'dm-info-card-body', `${missing} referenced evidence records unavailable in this snapshot.`));
      } else if (!events.length && !proofs.length) {
        pane.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'No event or proof records linked in the loaded snapshot.'));
      }
    }

    if (selected) {
      const contract = selected.contract || null;
      const summary = [
        stateLabel(selected),
        coverageLabel(selected),
        selected.intent_anchor || 'Intent link unavailable',
        (selected.completed_tasks || 0) + ' marked done',
        (selected.closed_tasks || 0) + ' closed',
        (selected.blocked_tasks || 0) + ' blocked',
        ...(selected.files?.length ? [selected.files.length + ' files'] : []),
      ].filter(Boolean);
      pane.appendChild(createEl(doc, 'div', 'dm-capsule-status dm-mono-id', summary.join(' · ')));
      renderEpistemicCaptionPanel(pane, captionForCapsule(selected));
      if (selected.grouping_basis?.length || selected.caption_authority || selected.capsule_id) {
        const provSection = createEl(doc, 'section', 'dm-capsule-evidence dm-capsule-audit-box');
        provSection.setAttribute('data-capsule-section', 'provenance');
        provSection.appendChild(createEl(doc, 'h3', 'dm-panel-heading', 'Clustering provenance'));
        const metaLines = [
          'Canonical ID: ' + (selected.capsule_id || selected.id),
          selected.caption_authority
            ? 'Caption authority: ' + selected.caption_authority + ' (optional captions never upgrade confidence or proof)'
            : '',
          selected.grouping_basis?.length
            ? 'Grouping basis: ' + selected.grouping_basis.join(' · ')
            : '',
        ].filter(Boolean);
        for (const line of metaLines) {
          provSection.appendChild(createEl(doc, 'div', 'dm-mono-id dm-capsule-meta-line', line));
        }
        pane.appendChild(provSection);
      }
      renderEvolutionCapsuleRows(pane, 'Semantic anomalies', selected.semantic_anomalies || [], (anomaly) => {
        const headingText = `[${anomaly.severity || 'medium'}] ${formatFieldLabel(anomaly.kind || 'anomaly')} · ${anomaly.subject_ref || ''}`;
        const detailText = [anomaly.related_ref ? 'Target: ' + anomaly.related_ref : '', anomaly.detail].filter(Boolean).join(' · ');
        const btn = rowButton(headingText, detailText, () => openInspector('anomaly', anomaly.kind || 'Semantic anomaly', anomaly));
        btn.setAttribute('data-capsule-anomaly', anomaly.kind || 'anomaly');
        return btn;
      });
      renderEvolutionCapsuleRows(pane, 'Contradictory captions', selected.contradictions || [], (item) => {
        const card = createEl(doc, 'div', 'dm-capsule-alert-card');
        card.setAttribute('data-capsule-contradiction', 'true');
        card.appendChild(createEl(doc, 'div', 'dm-card-title', item.reason || 'Conflicting untrusted captions'));
        if (item.sources?.length) {
          card.appendChild(createEl(doc, 'div', 'dm-mono-id', 'Sources: ' + item.sources.join(', ')));
        }
        for (const capText of item.captions || []) {
          card.appendChild(createEl(doc, 'p', 'dm-info-card-body', capText));
        }
        return card;
      });
      renderEvolutionCapsuleRows(pane, 'Unknown effects preserved', selected.unknown_effects || [], (item) => {
        const btn = rowButton(
          `${item.effect || 'unknown_effect'} · ${item.path || item.source_ref || 'unidentified'}`,
          [item.source_kind ? formatFieldLabel(item.source_kind) : '', item.detail].filter(Boolean).join(' · '),
          () => openInspector('unknown_effect', item.path || item.source_ref || 'Unknown effect', item),
        );
        btn.setAttribute('data-capsule-unknown-effect', item.effect || 'unknown');
        return btn;
      });

      if (contract) {
        const contractMeta = createEl(doc, 'section', 'dm-capsule-contract-meta');
        contractMeta.setAttribute('data-capsule-contract', contract.schema_version);
        contractMeta.setAttribute('data-capsule-lifecycle', contract.lifecycle_state);
        const headerLine = [
          contract.schema_version,
          'Presentation state only (non-authoritative)',
          'Category: ' + formatFieldLabel(contract.outcome_category || 'unknown'),
          'Confidence: ' + formatFieldLabel(contract.claim_confidence?.level || 'unproven'),
        ].join(' · ');
        contractMeta.appendChild(createEl(doc, 'div', 'dm-mono-id', headerLine));
        if (contract.lifecycle_reason) {
          contractMeta.appendChild(createEl(doc, 'p', 'dm-info-card-body', contract.lifecycle_reason));
        }
        const baselineLine = contract.baseline_commit
          ? 'Baseline ' + (contract.baseline_ref ? contract.baseline_ref + ' · ' : '') + contract.baseline_commit.slice(0, 12)
            + (contract.baseline_tree ? ' · tree ' + contract.baseline_tree.slice(0, 12) : '')
          : 'Baseline commit unavailable (not substituted with HEAD)';
        const custodyLine = 'Custody: ' + formatFieldLabel(contract.agent_custody?.custody_state || 'unclaimed')
          + (contract.agent_custody?.primary_custodian ? ' · ' + contract.agent_custody.primary_custodian : '');
        contractMeta.appendChild(createEl(doc, 'div', 'dm-mono-id', baselineLine + ' · ' + custodyLine));
        pane.appendChild(contractMeta);

        if (contract.contradictions?.length) {
          renderEvolutionCapsuleRows(pane, 'Contradictions (supporting vs contradicting)', contract.contradictions, (item) => {
            const detail = [
              item.summary,
              'Supporting: ' + ((item.supporting_refs || []).join(', ') || 'none'),
              'Contradicting: ' + ((item.contradicting_refs || []).join(', ') || 'none'),
            ].join(' · ');
            const button = rowButton(item.contradiction_id, detail,
              () => openInspector('contradiction', item.contradiction_id, item));
            button.setAttribute('data-capsule-contradiction', item.contradiction_id);
            return button;
          });
        }

        const lineage = contract.lineage || {};
        const lineageRows = [];
        if (lineage.rebase_lineage?.baseline_changed) {
          const rl = lineage.rebase_lineage;
          lineageRows.push({
            id: 'rebase',
            title: 'Baseline rebased: ' + rl.prior_baseline_commit.slice(0, 12) + ' -> ' + rl.new_baseline_commit.slice(0, 12),
            caption: [rl.baseline_ref || 'baseline', ...(rl.source_refs || [])].filter(Boolean).join(' · '),
            payload: rl,
          });
        }
        if (lineage.split_from?.length) {
          lineageRows.push({
            id: 'split_from',
            title: 'Split from ' + lineage.split_from.join(', '),
            caption: (lineage.provenance_refs || []).join(' · '),
            payload: { split_from: lineage.split_from, parent_ids: lineage.parent_ids, provenance_refs: lineage.provenance_refs },
          });
        }
        if (lineage.merged_from?.length) {
          lineageRows.push({
            id: 'merged_from',
            title: 'Merged from ' + lineage.merged_from.join(', '),
            caption: (lineage.provenance_refs || []).join(' · '),
            payload: { merged_from: lineage.merged_from, parent_ids: lineage.parent_ids, provenance_refs: lineage.provenance_refs },
          });
        }
        if (lineage.superseded_by) {
          lineageRows.push({
            id: 'superseded_by',
            title: 'Superseded by ' + lineage.superseded_by,
            caption: (lineage.provenance_refs || []).join(' · '),
            payload: { superseded_by: lineage.superseded_by, provenance_refs: lineage.provenance_refs },
          });
        }
        if (lineage.rework_count > 0) {
          lineageRows.push({
            id: 'rework',
            title: 'Stable capsule ID preserved across ' + lineage.rework_count + ' rework refresh(es)',
            caption: lineage.stable_key || contract.capsule_id,
            payload: lineage,
          });
        }
        renderEvolutionCapsuleRows(pane, 'Capsule lineage and provenance', lineageRows, (entry) => {
          const button = rowButton(entry.title, entry.caption,
            () => openInspector('capsule_lineage', entry.title, entry.payload));
          button.setAttribute('data-capsule-lineage', entry.id);
          return button;
        });

        renderEvolutionCapsuleRows(pane, 'Linked files (one-to-many outcomes)', contract.file_links || [], (fl) => {
          const desc = [
            formatFieldLabel(fl.status || 'unverified'),
            fl.shared_across_outcomes ? 'Shared across ' + (fl.outcome_ids?.length || 0) + ' outcomes' : 'Single outcome',
            fl.source_ref,
          ].filter(Boolean).join(' · ');
          const button = rowButton(fl.path, desc, () => openInspector('file_link', fl.path, fl));
          button.setAttribute('data-capsule-file-status', fl.status || 'unverified');
          return button;
        });

        renderEvolutionCapsuleRows(pane, 'Overlapping outcomes', contract.overlapping_outcomes || [], (ov) => {
          const desc = [
            (ov.overlap_kinds || []).map(formatFieldLabel).join(', '),
            ...(ov.shared_files?.length ? ['Files: ' + ov.shared_files.join(', ')] : []),
            ...(ov.shared_components?.length ? ['Components: ' + ov.shared_components.join(', ')] : []),
          ].filter(Boolean).join(' · ');
          const targetLoaded = projection.items.some((item) => item.id === ov.capsule_id);
          const button = rowButton(ov.title || ov.capsule_id, desc, () => {
            if (targetLoaded) showCapsule(ov.capsule_id);
            else openInspector('overlapping_outcome', ov.title || ov.capsule_id, ov);
          });
          button.setAttribute('data-capsule-overlap', ov.capsule_id);
          return button;
        });

        renderEvolutionCapsuleRows(pane, 'Explicit unknown fields', contract.unknown_fields || [], (unk) => {
          const desc = [formatFieldLabel(unk.reason || 'missing_in_source'), unk.detail].filter(Boolean).join(' · ');
          const button = rowButton(unk.field, desc, () => openInspector('unknown_field', unk.field, unk));
          button.setAttribute('data-capsule-unknown', unk.field);
          return button;
        });

        if (contract.label_traces?.length) {
          const traceSection = createEl(doc, 'section', 'dm-capsule-evidence');
          traceSection.setAttribute('data-capsule-label-traces', String(contract.label_traces.length));
          const disclosure = createEl(doc, 'details', 'dm-raw-details');
          disclosure.appendChild(createEl(doc, 'summary', 'dm-raw-summary',
            'Label source attribution (' + contract.label_traces.length + ' traced labels)'));
          for (const tr of contract.label_traces) {
            const trButton = rowButton(
              tr.label_field + ': ' + tr.displayed_value,
              [tr.source_kind + ':' + tr.source_id, tr.authority, tr.source_revision].filter(Boolean).join(' · '),
              () => openInspector('label_trace', tr.label_field, tr),
            );
            trButton.setAttribute('data-label-trace-field', tr.label_field);
            disclosure.appendChild(trButton);
          }
          traceSection.appendChild(disclosure);
          pane.appendChild(traceSection);
        }
      }

      renderEvolutionCapsuleRows(pane, 'Recorded captions differ', selected.recorded_captions || [],
        (caption) => createEl(doc, 'p', 'dm-info-card-body', caption));
      renderEvolutionCapsuleRows(pane, 'Supporting anchors', selected.supporting_anchors || [], (anchor) =>
        createEl(doc, 'div', 'dm-capsule-anchor-row dm-mono-id',
          `${anchor.kind || 'anchor'}: ${anchor.ref || ''} · ${anchor.authority || 'recorded_anchor'} · ${anchor.basis || ''}`));
      renderEvolutionCapsuleRows(pane, 'Observed files', selected.files || [], (filePath) =>
        createEl(doc, 'div', 'dm-capsule-anchor-row dm-mono-id', filePath));
      renderEvolutionCapsuleRows(pane, 'Affected behavior and symbols', selected.affected_behavior || [], (entry) =>
        createEl(doc, 'div', 'dm-capsule-anchor-row dm-mono-id', entry));
      renderEvolutionCapsuleRows(pane, 'Recorded work', loaded(selected.task_ids, recordIndex.tasks), (task) =>
        rowButton(task.title || task.id, [formatFieldLabel(task.status || 'unknown'), task.description].filter(Boolean).join(' · '),
          () => openInspector('task', task.title || task.id, task)));
      renderEvolutionCapsuleRows(pane, 'Recorded agent objectives',
        snapshot.agents.filter((agent) => selected.task_ids.includes(agent.current_task_id)), (agent) =>
          rowButton(agent.current_task_title || agent.current_task_id, agent.agent_id,
            () => openInspector('agent', agent.agent_id, agent)));
      renderEvolutionCapsuleRows(pane, 'Linked obligations', loaded(selected.obligation_ids, recordIndex.obligations), (item) => {
        const row = currentObligations().rows.get(item.id);
        const requirements = row?.requirements;
        let details = ['Declared proof references unavailable'];
        if (row?.ambiguous) details = ['Ambiguous obligation ID'];
        else if (requirements?.length === 0) details = ['No proof references declared'];
        else if (requirements) {
          details = [...new Set(requirements.filter((ref) => !ref.hasLinkedProofEvents).map((ref) => ref.label))];
          if (!details.length) details = ['Required evidence records observed'];
        }
        return rowButton(item.title || item.id, [formatFieldLabel(item.status || 'unknown'), ...details].join(' · '),
          () => openInspector('obligation', item.title || item.id, item));
      });
      renderEvolutionCapsuleRows(pane, 'Workspace bindings', loaded(selected.workspace_ids, recordIndex.workspaces), (item) =>
        rowButton(item.branch || 'Recorded workspace binding', [item.status, item.owner].filter(Boolean).join(' · '),
          () => openInspector('workspace', item.branch || 'Workspace binding', item)));
      if (selected.components?.length) {
        const section = createEl(doc, 'section', 'dm-capsule-evidence');
        section.appendChild(createEl(doc, 'h3', 'dm-panel-heading', 'Recorded component references'));
        const graph = state.manifoldData;
        const accepted = /^(?:[0-9a-f]{40}|[0-9a-f]{64})$/i.test(observation.observed_head || '')
          && graph?.repository === observation.repository && graph.selected_rev === observation.observed_head
          && state.manifoldRev === graph.selected_rev;
        for (const id of selected.components) {
          const node = accepted && graph.components?.find((component) => component.id === id && component.present_at_rev !== false);
          if (node) {
            section.appendChild(rowButton(id, 'Open matching accepted component', () => {
              if (state.manifoldData !== graph || state.snapshot.evolution_capsules !== projection) return;
              state.lens = 'manifold';
              openManifoldComponentInspector(node);
            }));
          } else {
            section.appendChild(createEl(doc, 'div', 'dm-info-card-body', id + ' · Matching accepted component unavailable'));
          }
        }
        pane.appendChild(section);
      }
      showEvidence(selected.event_ids, selected.proof_ids);
    } else if (unclassified && projection) {
      renderEpistemicCaptionPanel(pane, captionForUnclassified());
      const ungroupedFiles = projection.ungrouped_files || projection.unclassified_activity?.ungrouped_files || [];
      renderEvolutionCapsuleRows(pane, 'Ungrouped files preserved', ungroupedFiles, (filePath) => {
        const row = createEl(doc, 'div', 'dm-capsule-anchor-row dm-mono-id', filePath);
        row.setAttribute('data-ungrouped-file', filePath);
        return row;
      });
      renderEvolutionCapsuleRows(pane, 'Unclassified unknown effects', projection.unclassified_activity?.unknown_effects || [], (item) =>
        rowButton(`${item.effect || 'unknown_effect'} · ${item.path || item.source_ref || ''}`, item.detail || '',
          () => openInspector('unknown_effect', item.path || item.source_ref || 'Unknown effect', item)));
      renderEvolutionCapsuleRows(pane, 'Projection clustering anomalies', projection.anomalies || [], (anomaly) =>
        rowButton(`[${anomaly.severity || 'medium'}] ${formatFieldLabel(anomaly.kind || 'anomaly')} · ${anomaly.subject_ref || ''}`,
          anomaly.detail || '', () => openInspector('anomaly', anomaly.kind || 'Clustering anomaly', anomaly)));
      showEvidence(projection.unclassified_event_ids, projection.unclassified_proof_ids);
    } else if (projection) {
      const pageSize = 12;
      const lastPage = Math.max(0, Math.ceil(projection.items.length / pageSize) - 1);
      const page = Math.min(state.evolutionCapsulePage, lastPage);
      const capsules = projection.items.slice(page * pageSize, (page + 1) * pageSize);
      for (const capsule of capsules) {
        const cap = captionForCapsule(capsule);
        const contract = capsule.contract || null;
        const summary = [
          stateLabel(capsule),
          coverageLabel(capsule),
          ...(contract?.outcome_category && contract.outcome_category !== 'unknown'
            ? [formatFieldLabel(contract.outcome_category)] : []),
          ...(contract?.claim_confidence?.level ? [formatFieldLabel(contract.claim_confidence.level)] : []),
          (capsule.task_ids?.length || 0) + ' recorded tasks',
          ...(capsule.files?.length ? [capsule.files.length + ' files'] : []),
          ...(capsule.blocked_tasks ? [capsule.blocked_tasks + ' blocked'] : []),
          (capsule.proof_ids?.length || 0) + ' proof records',
          ...(capsule.semantic_anomalies?.length ? [capsule.semantic_anomalies.length + ' anomalies'] : []),
          ...(capsule.unknown_effects?.length ? [capsule.unknown_effects.length + ' unknown effects'] : []),
        ].filter(Boolean);
        if (contract?.overlapping_outcomes?.length) summary.push(contract.overlapping_outcomes.length + ' overlapping');
        if (contract?.unknown_fields?.length) summary.push(contract.unknown_fields.length + ' unknown fields');
        if (contract?.lineage?.rebase_lineage?.baseline_changed) summary.push('Rebased baseline');
        if (contract?.lineage?.split_from?.length) summary.push('Split lineage');
        if (contract?.lineage?.merged_from?.length) summary.push('Merged lineage');
        if (capsule.recorded_captions?.length > 1) summary.push('Recorded captions differ');
        else if (capsule.contradictions?.length) summary.push('Contradictory captions');
        const button = rowButton(capsule.title || capsule.id, summary.join(' · '), () => showCapsule(capsule.id));
        button.setAttribute('data-evolution-capsule', capsule.id);
        button.setAttribute('data-capsule-lifecycle', effectiveLifecycleState(capsule));
        if (cap) {
          button.setAttribute('data-epistemic-tier', cap.certainty?.tier || 'unobserved');
          const capBar = createEl(doc, 'span', 'dm-capsule-short-bar');
          capBar.appendChild(createTierPill(cap.certainty?.tier || 'unobserved'));
          const shortEl = createEl(doc, 'span', 'dm-capsule-short-caption', cap.short_text);
          shortEl.setAttribute('data-caption-view', 'short');
          capBar.appendChild(shortEl);
          button.appendChild(capBar);
        }
        pane.appendChild(button);
      }
      if (!capsules.length) pane.appendChild(renderEmpty('No recorded capsules in this snapshot', 'Recorded tasks will appear when the observation provides them.'));
      if (lastPage > 0) {
        const controls = createEl(doc, 'div', 'dm-subbar-group');
        controls.appendChild(createEl(doc, 'span', 'dm-mono-id',
          `${page * pageSize + 1}–${page * pageSize + capsules.length} of ${projection.items.length} capsules`));
        for (const [label, offset] of [['Previous capsules', -1], ['Next capsules', 1]]) {
          const button = createEl(doc, 'button', 'dm-btn', label);
          button.type = 'button';
          button.disabled = page + offset < 0 || page + offset > lastPage;
          button.addEventListener('click', () => { state.evolutionCapsulePage = page + offset; renderWorkspaceOnly(); });
          controls.appendChild(button);
        }
        pane.appendChild(controls);
      }
      const events = projection.unclassified_event_ids?.length || 0;
      const proofs = projection.unclassified_proof_ids?.length || 0;
      const files = (projection.ungrouped_files || projection.unclassified_activity?.ungrouped_files || []).length;
      const unknownEffects = (projection.unclassified_activity?.unknown_effects || []).length;
      const anomalies = (projection.anomalies || []).length;
      if (events || proofs || files || unknownEffects || anomalies) {
        const unclCap = captionForUnclassified();
        const parts = [
          ...(files ? [`${files} ungrouped files`] : []),
          `${events} events`,
          `${proofs} proof records`,
          ...(unknownEffects ? [`${unknownEffects} unknown effects`] : []),
          ...(anomalies ? [`${anomalies} anomalies`] : []),
        ];
        const unclBtn = rowButton('Unclassified activity', parts.join(' · '), () => showCapsule('unclassified'));
        unclBtn.setAttribute('data-evolution-capsule', 'unclassified');
        if (unclCap) {
          unclBtn.setAttribute('data-epistemic-tier', unclCap.certainty?.tier || 'observed');
          const capBar = createEl(doc, 'span', 'dm-capsule-short-bar');
          capBar.appendChild(createTierPill(unclCap.certainty?.tier || 'observed'));
          const shortEl = createEl(doc, 'span', 'dm-capsule-short-caption', unclCap.short_text);
          shortEl.setAttribute('data-caption-view', 'short');
          capBar.appendChild(shortEl);
          unclBtn.appendChild(capBar);
        }
        pane.appendChild(unclBtn);
      }
      if (snapshot.prospective_delivery) {
        const del = snapshot.prospective_delivery;
        const delLabel = DELIVERY_STATUS_LABELS[del.delivery_status] || del.delivery_status_label || 'Prospective delivery';
        const delMeta = [
          delLabel,
          del.published_pr ? `Published PR #${del.published_pr.number || '?'} (${del.published_pr.state || 'unknown'})` : 'No actual PR published',
          del.uncommitted_work_omitted ? 'Uncommitted work omitted' : '',
          `${del.exceptions?.length || 0} exception(s)`,
        ].filter(Boolean).join(' · ');
        const delBtn = rowButton('Prospective Delivery Narrative', delMeta, () => {
          state.evolutionView = 'delivery';
          render('view:delivery');
        });
        delBtn.setAttribute('data-action', 'open-prospective-delivery');
        delBtn.setAttribute('data-delivery-status', del.delivery_status);
        pane.appendChild(delBtn);
      }
    }
    scroll.appendChild(pane);
    workspaceNode.appendChild(scroll);
  }

  function renderProspectiveDelivery(workspaceNode) {
    const snapshot = state.snapshot;
    const delivery = snapshot.prospective_delivery;
    if (!delivery) return;

    const scroll = createEl(doc, 'div', 'dm-scroll-view');
    const pane = createEl(doc, 'section', 'dm-capsules dm-delivery');
    pane.setAttribute('data-delivery-view', 'prospective');

    const nav = createEl(doc, 'nav', 'dm-subbar-group dm-capsule-nav');
    nav.setAttribute('aria-label', 'Evolution views');
    function navButton(label, activate, action, active) {
      const button = createEl(doc, 'button', 'dm-btn' + (active ? ' dm-btn--active' : ''), label);
      button.type = 'button';
      if (action) button.setAttribute('data-action', action);
      if (active) button.setAttribute('aria-pressed', 'true');
      button.addEventListener('click', activate);
      nav.appendChild(button);
      return button;
    }
    navButton('Horizon', () => setZoomLevel(0));
    navButton('Canvas', () => { state.evolutionView = 'canvas'; render('view:canvas'); }, 'evolution-canvas', false);
    if (snapshot.evolution_capsules) {
      navButton('Capsules', () => { state.evolutionView = 'capsules'; render('capsule-canvas'); }, 'evolution-capsules', false);
    }
    navButton('Delivery PR', () => {}, 'evolution-delivery', true)
      .setAttribute('data-evolution-focus', 'view:delivery');
    pane.appendChild(nav);

    function deliveryToneClass(tone) {
      if (tone === 'ok') return 'dm-badge dm-badge--green';
      if (tone === 'err') return 'dm-badge dm-badge--red';
      if (tone === 'amber') return 'dm-badge dm-badge--amber';
      return 'dm-badge';
    }

    function shortSha(sha) {
      const s = String(sha || '');
      return s.length > 12 ? s.slice(0, 12) : s;
    }

    function rowButton(title, caption, onClick) {
      const button = createEl(doc, 'button', 'dm-capsule-row');
      button.type = 'button';
      button.appendChild(createEl(doc, 'span', 'dm-card-title', title));
      if (caption) button.appendChild(createEl(doc, 'span', 'dm-info-card-body', caption));
      button.addEventListener('click', onClick);
      return button;
    }


    const heading = createEl(doc, 'header', 'dm-capsule-heading dm-delivery-heading');
    heading.appendChild(createEl(doc, 'h1', 'dm-page-title', 'Prospective Delivery Narrative'));

    const badges = createEl(doc, 'div', 'dm-delivery-badges');
    const statusLabel = DELIVERY_STATUS_LABELS[delivery.delivery_status] || delivery.delivery_status_label || 'Unknown delivery posture';
    const statusBadge = createEl(doc, 'span', deliveryToneClass(DELIVERY_STATUS_TONES[delivery.delivery_status] || 'neutral'), statusLabel);
    statusBadge.setAttribute('data-delivery-status', delivery.delivery_status);
    badges.appendChild(statusBadge);

    const driftFlags = Array.isArray(delivery.drift_flags) ? delivery.drift_flags.slice() : [];
    if (delivery.uncommitted_work_omitted && !driftFlags.includes('uncommitted_work_omitted')) {
      driftFlags.push('uncommitted_work_omitted');
    }
    for (const flag of driftFlags) {
      const flagBadge = createEl(doc, 'span', 'dm-badge dm-badge--amber', DRIFT_FLAG_LABELS[flag] || formatFieldLabel(flag));
      flagBadge.setAttribute('data-drift-flag', flag);
      badges.appendChild(flagBadge);
    }
    heading.appendChild(badges);

    const obs = delivery.observation || {};
    const base = delivery.baseline || {};
    heading.appendChild(createEl(doc, 'div', 'dm-mono-id', [
      obs.repository,
      obs.checkout_id ? 'Checkout ' + obs.checkout_id : '',
      obs.branch ? 'Branch ' + obs.branch : '',
      obs.observed_head ? 'Observed HEAD ' + shortSha(obs.observed_head) : 'Observed HEAD unavailable',
      base.accepted_base_sha ? `Accepted base ${base.target_base_ref || ''} ${shortSha(base.accepted_base_sha)}`.trim() : 'Accepted base unavailable',
      formatFieldLabel(obs.freshness || 'unknown'),
      obs.watermark ? 'Watermark ' + obs.watermark : '',
      obs.observed_at || '',
    ].filter(Boolean).join(' · ')));
    heading.appendChild(createEl(doc, 'p', 'dm-info-card-body',
      'Read-only prospective PR preview organized by Evolution Capsules. Recorded PR plan and actual published PR are kept strictly separate.'));
    pane.appendChild(heading);


    const compareGrid = createEl(doc, 'div', 'dm-delivery-compare-grid');

    const planCard = createEl(doc, 'section', 'dm-delivery-card');
    planCard.setAttribute('data-delivery-plan', delivery.recorded_pr_plan ? 'present' : 'absent');
    const planHead = createEl(doc, 'div', 'dm-delivery-card-head');
    planHead.appendChild(createEl(doc, 'h2', 'dm-panel-heading', 'Recorded PR Plan'));
    planHead.appendChild(createEl(doc, 'span', 'dm-badge', 'Authored plan · Not published or merged'));
    planCard.appendChild(planHead);
    if (delivery.recorded_pr_plan) {
      const plan = delivery.recorded_pr_plan;
      planCard.appendChild(createEl(doc, 'div', 'dm-card-title', plan.title || plan.plan_id || 'Recorded plan'));
      if (plan.intent) planCard.appendChild(createEl(doc, 'p', 'dm-info-card-body', plan.intent));
      planCard.appendChild(createEl(doc, 'div', 'dm-mono-id', [
        plan.state ? 'State ' + plan.state : '',
        plan.target_base_ref ? 'Target base ' + plan.target_base_ref : '',
        plan.planned_base_sha ? 'Planned base ' + shortSha(plan.planned_base_sha) : '',
        `${plan.planned_scope_paths?.length || 0} planned path(s)`,
        `${plan.proof_hooks?.length || 0} proof hook(s)`,
      ].filter(Boolean).join(' · ')));
      if (plan.provenance) planCard.appendChild(createEl(doc, 'div', 'dm-mono-id', 'Provenance: ' + plan.provenance));
      planCard.appendChild(createEl(doc, 'p', 'dm-info-card-body',
        plan.disclosure || 'Recorded PR plan is an authored governance artifact; it does not prove publication or merge.'));
    } else {
      planCard.appendChild(createEl(doc, 'p', 'dm-info-card-body', 'No recorded PR plan observed in governance state.'));
    }
    compareGrid.appendChild(planCard);

    const prCard = createEl(doc, 'section', 'dm-delivery-card');
    prCard.setAttribute('data-delivery-pr', delivery.published_pr ? 'present' : 'absent');
    const prHead = createEl(doc, 'div', 'dm-delivery-card-head');
    prHead.appendChild(createEl(doc, 'h2', 'dm-panel-heading', 'Actual Published PR'));
    prHead.appendChild(createEl(doc, 'span', delivery.published_pr ? 'dm-badge dm-badge--green' : 'dm-badge',
      delivery.published_pr ? 'Observed publication' : 'No actual PR published'));
    prCard.appendChild(prHead);
    if (delivery.published_pr) {
      const pr = delivery.published_pr;
      const prHeading = (pr.number ? `PR #${pr.number}` : 'Observed PR') + (pr.title ? ' · ' + pr.title : '');
      prCard.appendChild(createEl(doc, 'div', 'dm-card-title', prHeading));
      prCard.appendChild(createEl(doc, 'div', 'dm-mono-id', [
        'State ' + (pr.state || 'unknown'),
        pr.head_ref ? 'Head ' + pr.head_ref : '',
        pr.head_sha ? 'Head SHA ' + shortSha(pr.head_sha) : '',
        pr.base_ref ? 'Base ' + pr.base_ref : '',
        pr.base_sha ? 'Base SHA ' + shortSha(pr.base_sha) : '',
      ].filter(Boolean).join(' · ')));
      prCard.appendChild(createEl(doc, 'div', 'dm-mono-id', [
        `${pr.included_files?.length || 0} included file(s)`,
        `${pr.included_commits?.length || 0} included commit(s)`,
        pr.observed_at ? 'Observed ' + pr.observed_at : '',
        pr.freshness ? 'Freshness ' + pr.freshness : '',
      ].filter(Boolean).join(' · ')));
      if (pr.superseded_by_pr || pr.superseded_by_branch) {
        prCard.appendChild(createEl(doc, 'p', 'dm-info-card-body',
          'Superseded by ' + (pr.superseded_by_pr || pr.superseded_by_branch)));
      }
      if (pr.url) prCard.appendChild(createEl(doc, 'div', 'dm-mono-id', 'URL: ' + pr.url));
      if (pr.provenance) prCard.appendChild(createEl(doc, 'div', 'dm-mono-id', 'Provenance: ' + pr.provenance));
    } else {
      prCard.appendChild(createEl(doc, 'p', 'dm-info-card-body',
        'No actual pull request has been observed or published. Darkmatter never invents PR numbers, URLs, or merge status from a plan.'));
    }
    compareGrid.appendChild(prCard);
    pane.appendChild(compareGrid);

    if (delivery.superseded_prs?.length) {
      const supSection = createEl(doc, 'section', 'dm-capsule-evidence');
      supSection.setAttribute('data-delivery-superseded', 'true');
      supSection.appendChild(createEl(doc, 'h3', 'dm-panel-heading', `Superseded candidates (${delivery.superseded_prs.length})`));
      for (const sup of delivery.superseded_prs) {
        const title = sup.number ? `Superseded PR #${sup.number}` : ('Superseded candidate ' + shortSha(sup.head_sha || sup.head_ref || 'unknown'));
        const detail = [
          sup.superseded_by_pr ? 'Replaced by ' + sup.superseded_by_pr : '',
          sup.superseded_by_branch ? 'Replaced by branch ' + sup.superseded_by_branch : '',
          sup.reason || '',
          sup.provenance || '',
        ].filter(Boolean).join(' · ');
        supSection.appendChild(rowButton(title, detail, () => openInspector('delivery_superseded', title, sup)));
      }
      pane.appendChild(supSection);
    }


    const valSection = createEl(doc, 'section', 'dm-capsule-evidence');
    valSection.setAttribute('data-delivery-validation', 'true');
    valSection.appendChild(createEl(doc, 'h3', 'dm-panel-heading', 'Validation & Base Comparison'));
    if (delivery.validation) {
      const v = delivery.validation;
      valSection.appendChild(createEl(doc, 'div', 'dm-capsule-status dm-mono-id', [
        'Recorded status ' + (v.status || 'unknown'),
        v.candidate_sha ? 'Validated candidate ' + shortSha(v.candidate_sha) : 'Candidate unknown',
        v.base_sha ? 'Validated base ' + shortSha(v.base_sha) : '',
        v.applicable_to_observed_head ? 'Applicable to observed head' : 'Not applicable to observed head',
        delivery.published_pr ? (v.applicable_to_published_pr ? 'Applicable to published PR' : 'Not applicable to published PR') : '',
      ].filter(Boolean).join(' · ')));
      if (v.disclosure) valSection.appendChild(createEl(doc, 'p', 'dm-info-card-body', v.disclosure));
    } else {
      valSection.appendChild(createEl(doc, 'p', 'dm-info-card-body', 'No candidate-bound validation receipt observed for this workspace.'));
    }
    if (delivery.scope_comparison) {
      const sc = delivery.scope_comparison;
      const scopeBox = createEl(doc, 'div', 'dm-delivery-scope-box');
      scopeBox.setAttribute('data-delivery-scope-diff', sc.has_scope_drift ? 'drifted' : 'aligned');
      scopeBox.appendChild(createEl(doc, 'div', 'dm-mono-id', [
        `Planned: ${sc.planned_files?.length || 0}`,
        `Observed committed: ${sc.observed_workspace_files?.length || 0}`,
        `Published PR: ${sc.published_pr_files?.length || 0}`,
        `Added outside plan: ${sc.added_outside_plan?.length || 0}`,
        `Missing from PR: ${sc.missing_from_pr?.length || 0}`,
        `Uncommitted omitted: ${sc.omitted_uncommitted_files?.length || 0}`,
      ].join(' · ')));
      if (sc.added_outside_plan?.length) {
        scopeBox.appendChild(createEl(doc, 'p', 'dm-info-card-body', 'Added outside recorded plan: ' + sc.added_outside_plan.join(', ')));
      }
      if (sc.missing_from_pr?.length) {
        scopeBox.appendChild(createEl(doc, 'p', 'dm-info-card-body', 'Planned scope missing from published PR: ' + sc.missing_from_pr.join(', ')));
      }
      if (sc.omitted_uncommitted_files?.length) {
        scopeBox.appendChild(createEl(doc, 'p', 'dm-info-card-body', 'Uncommitted workspace files omitted: ' + sc.omitted_uncommitted_files.join(', ')));
      }
      valSection.appendChild(scopeBox);
    }
    pane.appendChild(valSection);


    if (delivery.exceptions?.length) {
      const excSection = createEl(doc, 'section', 'dm-capsule-evidence');
      excSection.setAttribute('data-delivery-exceptions', 'true');
      excSection.appendChild(createEl(doc, 'h3', 'dm-panel-heading', `Traceable Exceptions (${delivery.exceptions.length})`));
      for (const exc of delivery.exceptions) {
        const caption = [
          formatFieldLabel(exc.severity || 'info'),
          exc.detail,
          exc.provenance ? 'Provenance ' + exc.provenance : '',
          exc.source_refs?.length ? 'Refs ' + exc.source_refs.slice(0, 4).join(', ') : '',
        ].filter(Boolean).join(' · ');
        const btn = rowButton(exc.title || exc.code, caption, () => openInspector('delivery_exception', exc.title || exc.code, exc));
        btn.setAttribute('data-delivery-exception', exc.code);
        excSection.appendChild(btn);
      }
      pane.appendChild(excSection);
    }


    const capSection = createEl(doc, 'section', 'dm-capsule-evidence');
    capSection.setAttribute('data-delivery-capsules', 'true');
    capSection.appendChild(createEl(doc, 'h3', 'dm-panel-heading', `Evolution Capsule Sequence (${delivery.capsule_sequence.length})`));
    if (!delivery.capsule_sequence.length) {
      capSection.appendChild(createEl(doc, 'p', 'dm-info-card-body', 'No Evolution Capsules observed in this snapshot.'));
    }
    for (const step of delivery.capsule_sequence) {
      const card = createEl(doc, 'article', 'dm-delivery-capsule-card');
      card.setAttribute('data-delivery-capsule', step.capsule_id);
      const stepBtn = rowButton(
        `#${step.order} · ${step.title || step.capsule_id}`,
        [
          formatFieldLabel(step.state || 'unknown'),
          step.intent_anchor || 'Intent link unavailable',
          step.summary,
          step.components?.length ? 'Components ' + step.components.join(', ') : '',
          step.remaining_obligation_ids?.length ? `${step.remaining_obligation_ids.length} remaining obligation(s)` : '',
          step.missing_evidence_refs?.length ? `${step.missing_evidence_refs.length} missing evidence ref(s)` : '',
        ].filter(Boolean).join(' · '),
        () => {
          if (snapshot.evolution_capsules) {
            state.evolutionView = 'capsules';
            state.evolutionCapsuleId = step.capsule_id;
            renderWorkspaceOnly();
          } else {
            openInspector('delivery_capsule', step.title || step.capsule_id, step);
          }
        },
      );
      card.appendChild(stepBtn);
      if (step.audit_commits?.length || step.audit_files?.length) {
        const auditDetails = createEl(doc, 'details', 'dm-raw-details');
        auditDetails.appendChild(createEl(doc, 'summary', 'dm-raw-summary',
          `Audit detail: ${step.audit_commits?.length || 0} commit(s) · ${step.audit_files?.length || 0} file ref(s)`));
        for (const c of step.audit_commits || []) {
          auditDetails.appendChild(createEl(doc, 'div', 'dm-mono-id', `${c.short_sha || shortSha(c.sha)} · ${c.subject}`));
        }
        for (const f of step.audit_files || []) {
          auditDetails.appendChild(createEl(doc, 'div', 'dm-mono-id',
            `${f.path} (${f.status}${f.uncommitted ? ', uncommitted/omitted' : ''})`));
        }
        card.appendChild(auditDetails);
      }
      capSection.appendChild(card);
    }
    pane.appendChild(capSection);


    const unc = delivery.unclassified_changes || {};
    const uncSection = createEl(doc, 'section', 'dm-capsule-evidence');
    uncSection.setAttribute('data-delivery-unclassified', 'true');
    uncSection.appendChild(createEl(doc, 'h3', 'dm-panel-heading', `Unclassified Changes (${unc.total_count || 0})`));
    if (unc.disclosure) uncSection.appendChild(createEl(doc, 'p', 'dm-info-card-body', unc.disclosure));
    for (const f of unc.files || []) {
      const caption = [
        formatFieldLabel(f.status || 'modified'),
        f.uncommitted ? 'Uncommitted (omitted from PR)' : 'Committed',
        f.reason || 'Unclassified file',
      ].filter(Boolean).join(' · ');
      uncSection.appendChild(rowButton(f.path, caption, () => openInspector('unclassified_file', f.path, f)));
    }
    for (const c of unc.commits || []) {
      uncSection.appendChild(rowButton(`${c.short_sha || shortSha(c.sha)} · ${c.subject}`, c.reason || 'Unclassified commit',
        () => openInspector('unclassified_commit', c.subject || c.sha, c)));
    }
    if (unc.event_ids?.length || unc.proof_ids?.length) {
      uncSection.appendChild(createEl(doc, 'div', 'dm-mono-id',
        `Unclassified events: ${unc.event_ids?.length || 0} · Unclassified proofs: ${unc.proof_ids?.length || 0}`));
    }
    pane.appendChild(uncSection);


    const oblSection = createEl(doc, 'section', 'dm-capsule-evidence');
    oblSection.setAttribute('data-delivery-obligations', 'true');
    oblSection.appendChild(createEl(doc, 'h3', 'dm-panel-heading', `Remaining Acceptance Obligations (${delivery.remaining_obligations.length})`));
    if (!delivery.remaining_obligations.length) {
      oblSection.appendChild(createEl(doc, 'p', 'dm-info-card-body', 'No remaining open acceptance obligations observed.'));
    }
    for (const obl of delivery.remaining_obligations) {
      const caption = [
        formatFieldLabel(obl.status || 'unknown'),
        'Coverage ' + formatFieldLabel(obl.coverage || 'unknown'),
        obl.missing_proof_refs?.length ? 'Missing proofs: ' + obl.missing_proof_refs.join(', ') : '',
        obl.provenance || '',
      ].filter(Boolean).join(' · ');
      oblSection.appendChild(rowButton(obl.title || obl.id, caption, () => openInspector('obligation', obl.title || obl.id, obl)));
    }
    pane.appendChild(oblSection);


    const evSection = createEl(doc, 'section', 'dm-capsule-evidence');
    evSection.setAttribute('data-delivery-evidence', 'true');
    evSection.appendChild(createEl(doc, 'h3', 'dm-panel-heading', `Required Evidence (${delivery.required_evidence.length})`));
    for (const item of delivery.required_evidence) {
      const caption = [
        formatFieldLabel(item.source_kind || 'evidence'),
        formatFieldLabel(item.status || 'unknown'),
        item.recorded_status ? 'Recorded ' + item.recorded_status : '',
        item.candidate_sha ? 'Candidate ' + shortSha(item.candidate_sha) : '',
        item.disclosure || '',
      ].filter(Boolean).join(' · ');
      evSection.appendChild(rowButton(item.label || item.id, caption, () => openInspector('delivery_evidence', item.label || item.id, item)));
    }
    pane.appendChild(evSection);


    if (delivery.audit_detail) {
      const ad = delivery.audit_detail;
      const auditSection = createEl(doc, 'section', 'dm-capsule-evidence');
      auditSection.setAttribute('data-delivery-audit', 'true');
      const details = createEl(doc, 'details', 'dm-raw-details');
      details.appendChild(createEl(doc, 'summary', 'dm-raw-summary',
        `Source & Commit Audit Detail (${ad.commits?.length || 0} commits · ${ad.files?.length || 0} files)`));
      if (ad.note) details.appendChild(createEl(doc, 'p', 'dm-info-card-body', ad.note));
      details.appendChild(createEl(doc, 'div', 'dm-mono-id', [
        ad.diff_range ? 'Range ' + ad.diff_range : '',
        ad.base_sha ? 'Base ' + shortSha(ad.base_sha) : '',
        ad.merge_base_sha ? 'Merge-base ' + shortSha(ad.merge_base_sha) : '',
        ad.head_sha ? 'Head ' + shortSha(ad.head_sha) : '',
      ].filter(Boolean).join(' · ')));
      for (const c of ad.commits || []) {
        details.appendChild(createEl(doc, 'div', 'dm-mono-id', `${c.short_sha || shortSha(c.sha)} · ${c.subject}`));
      }
      for (const f of ad.files || []) {
        details.appendChild(createEl(doc, 'div', 'dm-mono-id',
          `${f.path} · ${f.status}${f.uncommitted ? ' (uncommitted/omitted)' : ''}`));
      }
      auditSection.appendChild(details);
      pane.appendChild(auditSection);
    }


    if (delivery.uncertainty_disclosures?.length) {
      const uncNotes = createEl(doc, 'section', 'dm-capsule-evidence');
      uncNotes.setAttribute('data-delivery-uncertainty', 'true');
      uncNotes.appendChild(createEl(doc, 'h3', 'dm-panel-heading', 'Uncertainty & Freshness Disclosures'));
      for (const note of delivery.uncertainty_disclosures) {
        uncNotes.appendChild(createEl(doc, 'p', 'dm-info-card-body', note));
      }
      pane.appendChild(uncNotes);
    }

    scroll.appendChild(pane);
    workspaceNode.appendChild(scroll);
  }

  function renderEvolutionMap(workspaceNode) {
    const snap = state.snapshot;
    const rawMap = state.evolutionMapData || snap.evolution_map || null;

    if (!rawMap && !state.evolutionMapLoading && !state.evolutionMapError && typeof options.fetchEvolutionMap === 'function') {
      refreshEvolutionMap();
    }

    const scroll = createEl(doc, 'div', 'dm-scroll-view dm-evomap-scroll');
    const pane = createEl(doc, 'section', 'dm-evomap');
    pane.setAttribute('aria-label', 'Source-backed Evolution Map');
    pane.setAttribute('data-evolution-map-view', 'true');


    const nav = createEl(doc, 'nav', 'dm-subbar-group dm-capsule-nav');
    nav.setAttribute('aria-label', 'Evolution views');
    function navBtn(label, onClick, action, active = false) {
      const btn = createEl(doc, 'button', 'dm-btn' + (active ? ' dm-btn--active' : ''), label);
      btn.type = 'button';
      if (action) btn.setAttribute('data-action', action);
      if (active) btn.setAttribute('aria-pressed', 'true');
      btn.addEventListener('click', onClick);
      nav.appendChild(btn);
      return btn;
    }
    navBtn('Horizon', () => setZoomLevel(0));
    if (snap.evolution_capsules) {
      navBtn('Capsules', () => { state.evolutionView = 'capsules'; render('capsule-canvas'); }, 'evolution-capsules');
    }
    navBtn('Evolution Map', () => { state.evolutionView = 'map'; renderWorkspaceOnly(); }, 'evolution-map', true);
    navBtn('Canvas', () => { state.evolutionView = 'canvas'; render('view:canvas'); }, 'evolution-canvas');
    pane.appendChild(nav);

    if (state.evolutionMapLoading && !rawMap) {
      pane.appendChild(renderEmpty('Loading Evolution Map...', 'Reading source-backed capsules and attested relationships.'));
      scroll.appendChild(pane);
      workspaceNode.appendChild(scroll);
      return;
    }
    if (state.evolutionMapError && !rawMap) {
      pane.appendChild(renderEmpty('Evolution Map unavailable', state.evolutionMapError));
      scroll.appendChild(pane);
      workspaceNode.appendChild(scroll);
      return;
    }
    if (!rawMap) {
      pane.appendChild(renderEmpty('No Evolution Map in this observation', 'Load a snapshot or local repository with Evolution Capsules to inspect source-backed relationships.'));
      scroll.appendChild(pane);
      workspaceNode.appendChild(scroll);
      return;
    }

    const allCapsules = Array.isArray(rawMap.capsules) ? rawMap.capsules : [];
    const allNodes = Array.isArray(rawMap.nodes) ? rawMap.nodes : [];
    const allEdges = Array.isArray(rawMap.edges) ? rawMap.edges : [];
    const allRisks = Array.isArray(rawMap.visible_risks) ? rawMap.visible_risks : [];
    const allUncertainties = Array.isArray(rawMap.uncertainty_disclosures) ? rawMap.uncertainty_disclosures : [];
    const allRejected = Array.isArray(rawMap.rejected_relations) ? rawMap.rejected_relations : [];
    const baseline = rawMap.baseline || {};
    const observation = rawMap.observation || {};
    const nodeById = new Map(allNodes.map((n) => [n.id, n]));
    const capsuleById = new Map(allCapsules.map((c) => [c.id, c]));


    const focusedCapsule = state.evolutionMapCapsuleId ? capsuleById.get(state.evolutionMapCapsuleId) || null : null;
    const focusedNode = state.evolutionMapFocusId ? nodeById.get(state.evolutionMapFocusId) || null : null;
    const disclosureLevel = focusedNode ? 'drilldown' : (focusedCapsule ? 'capsule' : 'overview');
    state.evolutionMapDisclosure = disclosureLevel;


    const activeRel = state.evolutionMapRelationKind;
    const visibleCapsules = focusedCapsule ? [focusedCapsule] : allCapsules;
    const visibleCapIds = new Set(visibleCapsules.map((c) => c.id));
    const visibleNodes = allNodes.filter((n) => {
      if (focusedCapsule && n.capsule_id && !visibleCapIds.has(n.capsule_id)) return false;
      if (activeRel !== 'all' && n.relation_kind !== activeRel && !n.is_regression && !n.is_open_obligation) return false;
      return true;
    });
    const visibleNodeIds = new Set(visibleNodes.map((n) => n.id));
    const visibleEdges = allEdges.filter((e) => {
      if (!visibleNodeIds.has(e.from_id) || !visibleNodeIds.has(e.to_id)) return false;
      if (activeRel !== 'all' && e.relation_kind !== activeRel) return false;
      return true;
    });
    const visibleRisks = allRisks.filter((r) => !focusedCapsule || !r.capsule_id || r.capsule_id === focusedCapsule.id);

    const isStale = observation.freshness === 'stale' || observation.freshness === 'degraded'
      || snap.source.freshness === 'stale' || snap.source.replayed === true;


    const header = createEl(doc, 'header', 'dm-evomap-header');
    const titleRow = createEl(doc, 'div', 'dm-evomap-title-row');
    titleRow.appendChild(createEl(doc, 'h1', 'dm-page-title', focusedCapsule ? focusedCapsule.title : 'Evolution Map'));

    const crumbBar = createEl(doc, 'nav', 'dm-hud-pill-group dm-evomap-crumbs');
    crumbBar.setAttribute('aria-label', 'Evolution Map progressive disclosure');
    crumbBar.setAttribute('data-evomap-disclosure', disclosureLevel);
    const overviewBtn = createEl(doc, 'button', 'dm-crumb-btn' + (disclosureLevel === 'overview' ? ' dm-crumb-btn--active' : ''), 'Overview');
    overviewBtn.type = 'button';
    overviewBtn.setAttribute('data-evomap-level', 'overview');
    overviewBtn.addEventListener('click', () => {
      state.evolutionMapCapsuleId = '';
      state.evolutionMapFocusId = '';
      state.evolutionMapDisclosure = 'overview';
      state.evolutionMapZoom = 1;
      state.evolutionMapPanX = 0;
      state.evolutionMapPanY = 0;
      renderWorkspaceOnly();
    });
    crumbBar.appendChild(overviewBtn);
    if (focusedCapsule) {
      crumbBar.appendChild(createEl(doc, 'span', 'dm-crumb-sep', '/'));
      const capCrumb = createEl(doc, 'button', 'dm-crumb-btn' + (disclosureLevel === 'capsule' ? ' dm-crumb-btn--active' : ''), 'Capsule Focus: ' + truncateText(focusedCapsule.title, 28));
      capCrumb.type = 'button';
      capCrumb.setAttribute('data-evomap-level', 'capsule');
      capCrumb.addEventListener('click', () => {
        state.evolutionMapFocusId = '';
        state.evolutionMapDisclosure = 'capsule';
        renderWorkspaceOnly();
      });
      crumbBar.appendChild(capCrumb);
    }
    if (focusedNode) {
      crumbBar.appendChild(createEl(doc, 'span', 'dm-crumb-sep', '/'));
      const drillCrumb = createEl(doc, 'span', 'dm-crumb-btn dm-crumb-btn--active', 'Drilldown: ' + truncateText(focusedNode.label, 28));
      drillCrumb.setAttribute('data-evomap-level', 'drilldown');
      crumbBar.appendChild(drillCrumb);
    }
    titleRow.appendChild(crumbBar);
    header.appendChild(titleRow);


    const baselineStrip = createEl(doc, 'div', 'dm-evomap-baseline');
    baselineStrip.setAttribute('data-evomap-baseline', 'true');
    const baselineParts = [
      observation.repository || snap.source.repository || 'repository',
      baseline.availability === 'pinned'
        ? 'Baseline ' + (baseline.ref || 'pinned') + ' (' + String(baseline.commit || '').slice(0, 12) + ')'
        : 'Baseline unavailable',
      baseline.live_head ? 'Live HEAD ' + String(baseline.live_head).slice(0, 12) : 'Live HEAD unavailable',
      Array.isArray(baseline.workspace_branches) && baseline.workspace_branches.length
        ? baseline.workspace_branches.length + ' workspace branch' + (baseline.workspace_branches.length === 1 ? '' : 'es')
        : 'No active workspace branches',
    ];
    baselineStrip.appendChild(createEl(doc, 'span', 'dm-mono-id', baselineParts.join(' · ')));
    if (baseline.baseline_drift) {
      baselineStrip.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'Baseline drift'));
    }
    if (isStale) {
      const staleBadge = createEl(doc, 'span', 'dm-badge dm-badge--amber', 'Stale observation');
      staleBadge.setAttribute('data-evomap-stale-indicator', 'true');
      baselineStrip.appendChild(staleBadge);
    }
    if (allUncertainties.length > 0 || allRejected.length > 0 || visibleEdges.some((e) => !e.asserted_as_fact)) {
      const uncBadge = createEl(doc, 'span', 'dm-badge dm-badge--amber', 'Uncertainty disclosed');
      uncBadge.setAttribute('data-evomap-uncertainty-indicator', 'true');
      baselineStrip.appendChild(uncBadge);
    }
    header.appendChild(baselineStrip);
    if (baseline.drift_summary) {
      header.appendChild(createEl(doc, 'p', 'dm-info-card-body', baseline.drift_summary));
    }
    pane.appendChild(header);


    const controlsBar = createEl(doc, 'div', 'dm-evomap-controls');
    const filterGroup = createEl(doc, 'div', 'dm-subbar-group');
    filterGroup.setAttribute('role', 'group');
    filterGroup.setAttribute('aria-label', 'Filter by relation kind');
    for (const rk of ['all', ...EVOLUTION_MAP_RELATION_KINDS]) {
      const active = activeRel === rk;
      const label = rk === 'all' ? 'All relations' : rk[0].toUpperCase() + rk.slice(1);
      const btn = createEl(doc, 'button', 'dm-btn dm-btn--subtle' + (active ? ' dm-btn--active' : ''), label);
      btn.type = 'button';
      btn.setAttribute('data-evomap-relation', rk);
      btn.setAttribute('aria-pressed', String(active));
      btn.addEventListener('click', () => {
        state.evolutionMapRelationKind = rk;
        renderWorkspaceOnly();
      });
      filterGroup.appendChild(btn);
    }
    controlsBar.appendChild(filterGroup);

    const camGroup = createEl(doc, 'div', 'dm-zoom-controls');
    camGroup.setAttribute('role', 'group');
    camGroup.setAttribute('aria-label', 'Evolution Map pan and zoom controls');
    function clampZoom(z) {
      return Math.max(0.4, Math.min(2.5, Math.round(z * 100) / 100));
    }
    function applyCamera(nextZoom, nextX, nextY) {
      state.evolutionMapZoom = clampZoom(nextZoom);
      state.evolutionMapPanX = Math.round(nextX);
      state.evolutionMapPanY = Math.round(nextY);
      const vp = pane.querySelector?.('[data-evomap-viewport="true"]');
      if (vp) {
        vp.setAttribute('transform', `translate(${state.evolutionMapPanX} ${state.evolutionMapPanY}) scale(${state.evolutionMapZoom})`);
      }
      const ro = pane.querySelector?.('[data-evomap-zoom-readout="true"]');
      if (ro) ro.textContent = Math.round(state.evolutionMapZoom * 100) + '%';
    }
    function focusCapsule(capsule) {
      state.evolutionMapCapsuleId = capsule.id;
      state.evolutionMapFocusId = '';
      state.evolutionMapDisclosure = 'capsule';
      state.evolutionMapZoom = 1.15;
      state.evolutionMapPanX = Math.round(-(capsule.x || 0) * 0.5);
      state.evolutionMapPanY = Math.round(-(capsule.y || 0) * 0.5);
      renderWorkspaceOnly();
    }
    function openDrilldownNode(node) {
      state.evolutionMapFocusId = node.id;
      if (node.capsule_id) state.evolutionMapCapsuleId = node.capsule_id;
      state.evolutionMapDisclosure = 'drilldown';
      openInspector('evolution_map_node', node.label || node.id, {
        id: node.id,
        kind: node.kind,
        relation_kind: node.relation_kind,
        status: node.status,
        asserted_as_fact: node.asserted_as_fact,
        provenance_kind: node.provenance_kind,
        provenance_label: EVOLUTION_MAP_PROVENANCE_LABELS[node.provenance_kind] || node.provenance_kind,
        source_anchors: node.source_anchors || [],
        evidence_refs: node.evidence_refs || [],
        spec_refs: node.spec_refs || [],
        receipt_refs: node.receipt_refs || [],
        uncertainty: node.uncertainty,
        freshness: node.freshness,
        stale: Boolean(node.stale),
      });
      renderWorkspaceOnly();
    }
    function openDrilldownEdge(edge) {
      state.evolutionMapDisclosure = 'drilldown';
      openInspector('evolution_map_edge', (edge.label || edge.relation_kind) + ' (' + edge.from_id + ' -> ' + edge.to_id + ')', {
        id: edge.id,
        from_id: edge.from_id,
        to_id: edge.to_id,
        relation_kind: edge.relation_kind,
        label: edge.label,
        asserted_as_fact: edge.asserted_as_fact,
        provenance_kind: edge.provenance_kind,
        provenance_label: EVOLUTION_MAP_PROVENANCE_LABELS[edge.provenance_kind] || edge.provenance_kind,
        source_anchors: edge.source_anchors || [],
        evidence_refs: edge.evidence_refs || [],
        uncertainty: edge.uncertainty,
        freshness: edge.freshness,
        stale: Boolean(edge.stale),
      });
      renderWorkspaceOnly();
    }
    function openDrilldownRisk(risk) {
      state.evolutionMapDisclosure = 'drilldown';
      if (risk.capsule_id) state.evolutionMapCapsuleId = risk.capsule_id;
      if (risk.target_node_id) state.evolutionMapFocusId = risk.target_node_id;
      openInspector('evolution_map_risk', risk.title || risk.id, {
        id: risk.id,
        kind: risk.kind,
        severity: risk.severity,
        detail: risk.detail,
        provenance_kind: risk.provenance_kind,
        source_anchors: risk.source_anchors || [],
        evidence_refs: risk.evidence_refs || [],
        freshness: risk.freshness,
        stale: Boolean(risk.stale),
      });
      renderWorkspaceOnly();
    }

    const zOut = createEl(doc, 'button', 'dm-btn dm-btn--subtle dm-btn--icon', '-');
    zOut.type = 'button';
    zOut.setAttribute('data-evomap-zoom', 'out');
    zOut.setAttribute('aria-label', 'Zoom out evolution map');
    zOut.addEventListener('click', () => applyCamera(state.evolutionMapZoom - 0.15, state.evolutionMapPanX, state.evolutionMapPanY));
    camGroup.appendChild(zOut);

    const zReadout = createEl(doc, 'span', 'dm-zoom-readout', Math.round(state.evolutionMapZoom * 100) + '%');
    zReadout.setAttribute('data-evomap-zoom-readout', 'true');
    camGroup.appendChild(zReadout);

    const zIn = createEl(doc, 'button', 'dm-btn dm-btn--subtle dm-btn--icon', '+');
    zIn.type = 'button';
    zIn.setAttribute('data-evomap-zoom', 'in');
    zIn.setAttribute('aria-label', 'Zoom in evolution map');
    zIn.addEventListener('click', () => applyCamera(state.evolutionMapZoom + 0.15, state.evolutionMapPanX, state.evolutionMapPanY));
    camGroup.appendChild(zIn);

    const zFit = createEl(doc, 'button', 'dm-btn dm-btn--subtle', 'Fit');
    zFit.type = 'button';
    zFit.setAttribute('data-evomap-zoom', 'fit');
    zFit.setAttribute('aria-label', 'Fit evolution map to view');
    zFit.addEventListener('click', () => applyCamera(1, 0, 0));
    camGroup.appendChild(zFit);

    for (const [dir, label, dx, dy] of [['left', 'Pan left', 48, 0], ['up', 'Pan up', 0, 48], ['down', 'Pan down', 0, -48], ['right', 'Pan right', -48, 0]]) {
      const pBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle', label);
      pBtn.type = 'button';
      pBtn.setAttribute('data-evomap-pan', dir);
      pBtn.setAttribute('aria-label', label);
      pBtn.addEventListener('click', () => applyCamera(state.evolutionMapZoom, state.evolutionMapPanX + dx, state.evolutionMapPanY + dy));
      camGroup.appendChild(pBtn);
    }
    controlsBar.appendChild(camGroup);
    pane.appendChild(controlsBar);


    if (visibleRisks.length > 0 || allUncertainties.length > 0 || allRejected.length > 0) {
      const riskStrip = createEl(doc, 'section', 'dm-evomap-risks');
      riskStrip.setAttribute('data-evomap-risks', 'true');
      riskStrip.setAttribute('aria-label', 'Surfaced regressions, obligations, and uncertainty');
      riskStrip.appendChild(createEl(doc, 'h2', 'dm-panel-heading',
        `Surfaced Risks & Disclosures (${visibleRisks.length} risks · ${allUncertainties.length + allRejected.length} disclosures)`));
      const riskList = createEl(doc, 'div', 'dm-evomap-risk-list');
      for (const risk of visibleRisks) {
        const badgeCls = risk.kind === 'stale_evidence' ? 'dm-badge--amber' : 'dm-badge--rose';
        const btn = createEl(doc, 'button', 'dm-evomap-risk-item');
        btn.type = 'button';
        btn.setAttribute('data-evomap-risk', risk.id);
        btn.setAttribute('data-risk-kind', risk.kind);
        btn.appendChild(createEl(doc, 'span', 'dm-badge ' + badgeCls, formatFieldLabel(risk.kind)));
        btn.appendChild(createEl(doc, 'span', 'dm-card-title', risk.title));
        if (risk.stale) {
          btn.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'Stale'));
        }
        btn.addEventListener('click', () => openDrilldownRisk(risk));
        riskList.appendChild(btn);
      }
      for (const rej of allRejected) {
        const item = createEl(doc, 'div', 'dm-evomap-disclosure-row');
        item.setAttribute('data-evomap-rejected-relation', rej.id || (rej.from_id + '->' + rej.to_id));
        item.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', formatFieldLabel(rej.disposition || 'unverified_claim')));
        item.appendChild(createEl(doc, 'span', 'dm-info-card-body', `${rej.from_id} -> ${rej.to_id} (${rej.relation_kind}): ${rej.reason}`));
        riskList.appendChild(item);
      }
      for (const unc of allUncertainties) {
        const item = createEl(doc, 'div', 'dm-evomap-disclosure-row');
        item.setAttribute('data-evomap-uncertainty', unc.id);
        item.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', formatFieldLabel(unc.kind || 'uncertainty')));
        item.appendChild(createEl(doc, 'span', 'dm-info-card-body', unc.description));
        riskList.appendChild(item);
      }
      riskStrip.appendChild(riskList);
      pane.appendChild(riskStrip);
    }


    const stageWrap = createEl(doc, 'div', 'dm-evomap-stage');
    stageWrap.setAttribute('tabindex', '0');
    stageWrap.setAttribute('role', 'application');
    stageWrap.setAttribute('aria-label', 'Interactive Evolution Map spatial graph. Use plus, minus, zero, arrow keys, or Escape to navigate.');
    stageWrap.setAttribute('data-evomap-stage', 'true');

    const layoutW = Math.max(960, Number(rawMap.layout?.width || 1160));
    const layoutH = Math.max(400, Number(rawMap.layout?.height || 520));
    const svg = createSvg(doc, 'svg', {
      class: 'dm-evomap-svg',
      viewBox: `0 0 ${layoutW} ${layoutH}`,
      role: 'img',
      'aria-label': rawMap.text_equivalent?.summary || 'Evolution Map spatial graph',
      'data-evolution-map-svg': 'true',
    });

    const defs = createSvg(doc, 'defs');
    for (const [id, fill] of [
      ['evomap-arrow-direct_source', 'var(--dm-accent, #60a5fa)'],
      ['evomap-arrow-recorded_governance', 'var(--dm-text-secondary, #94a3b8)'],
      ['evomap-arrow-observed_receipt', 'var(--dm-emerald, #34d399)'],
      ['evomap-arrow-unverified_claim', 'var(--dm-amber, #f59e0b)'],
    ]) {
      const marker = createSvg(doc, 'marker', {
        id,
        viewBox: '0 0 10 10',
        refX: '9',
        refY: '5',
        markerWidth: '6',
        markerHeight: '6',
        orient: 'auto-start-reverse',
      });
      marker.appendChild(createSvg(doc, 'path', { d: 'M 0 1 L 10 5 L 0 9 z', fill }));
      defs.appendChild(marker);
    }
    svg.appendChild(defs);

    const vp = createSvg(doc, 'g', {
      'data-evomap-viewport': 'true',
      transform: `translate(${state.evolutionMapPanX} ${state.evolutionMapPanY}) scale(${state.evolutionMapZoom})`,
    });


    for (const cap of visibleCapsules) {
      const isSelected = focusedCapsule && focusedCapsule.id === cap.id;
      const gCap = createSvg(doc, 'g', {
        class: 'dm-evomap-capsule' + (isSelected ? ' dm-evomap-capsule--focused' : '') + (cap.stale ? ' dm-evomap-capsule--stale' : ''),
        'data-evomap-capsule': cap.id,
        role: 'button',
        tabindex: '0',
        'aria-label': `Evolution Capsule ${cap.title}: ${(cap.files || []).length} files, ${(cap.task_ids || []).length} tasks, ${cap.regression_count || 0} regressions, ${cap.open_obligation_count || 0} open obligations`,
      });
      gCap.appendChild(createSvg(doc, 'rect', {
        class: 'dm-evomap-capsule-bg',
        x: cap.x || 36,
        y: cap.y || 36,
        width: cap.width || 860,
        height: cap.height || 220,
        rx: '14',
      }));
      gCap.appendChild(createSvg(doc, 'text', {
        class: 'dm-evomap-capsule-title',
        x: (cap.x || 36) + 18,
        y: (cap.y || 36) + 26,
      }, truncateText(cap.title || cap.id, 64)));

      const metaBits = [
        `${(cap.task_ids || []).length} tasks`,
        `${(cap.files || []).length} files`,
        `${(cap.components || []).length} components`,
        cap.regression_count > 0 ? `${cap.regression_count} regressions` : null,
        cap.open_obligation_count > 0 ? `${cap.open_obligation_count} open obligations` : null,
        cap.stale_evidence_count > 0 ? `${cap.stale_evidence_count} stale` : null,
      ].filter(Boolean).join(' · ');
      gCap.appendChild(createSvg(doc, 'text', {
        class: 'dm-evomap-capsule-meta',
        x: (cap.x || 36) + 18,
        y: (cap.y || 36) + 46,
      }, metaBits));

      const activateCapsule = () => focusCapsule(cap);
      gCap.addEventListener('click', activateCapsule);
      gCap.addEventListener('keydown', (ev) => {
        if (ev.key === 'Enter' || ev.key === ' ') {
          ev.preventDefault?.();
          activateCapsule();
        }
      });
      vp.appendChild(gCap);
    }


    for (const edge of visibleEdges) {
      const fromNode = nodeById.get(edge.from_id);
      const toNode = nodeById.get(edge.to_id);
      if (!fromNode || !toNode) continue;
      const x1 = (fromNode.x || 0) + (fromNode.width || 190) / 2;
      const y1 = (fromNode.y || 0) + (fromNode.height || 54) / 2;
      const x2 = (toNode.x || 0) + (toNode.width || 190) / 2;
      const y2 = (toNode.y || 0) + (toNode.height || 54) / 2;
      const mx = (x1 + x2) / 2;
      const prov = edge.asserted_as_fact ? (edge.provenance_kind || 'recorded_governance') : 'unverified_claim';
      const dash = prov === 'direct_source' ? '' : (prov === 'unverified_claim' ? '3 5' : '6 4');
      const path = createSvg(doc, 'path', {
        class: `dm-evomap-edge dm-evomap-edge--${prov}`,
        d: `M ${x1} ${y1} C ${mx} ${y1}, ${mx} ${y2}, ${x2} ${y2}`,
        'stroke-dasharray': dash || undefined,
        'marker-end': `url(#evomap-arrow-${prov})`,
        'data-evomap-edge': edge.id,
        'data-relation-kind': edge.relation_kind,
        'data-provenance-kind': prov,
        'data-asserted-as-fact': String(Boolean(edge.asserted_as_fact)),
        role: 'button',
        tabindex: '0',
        'aria-label': `Edge ${edge.label || edge.relation_kind} from ${fromNode.label} to ${toNode.label} (${EVOLUTION_MAP_PROVENANCE_LABELS[prov] || prov})`,
      });
      path.addEventListener('click', (ev) => {
        ev.stopPropagation?.();
        openDrilldownEdge(edge);
      });
      path.addEventListener('keydown', (ev) => {
        if (ev.key === 'Enter' || ev.key === ' ') {
          ev.preventDefault?.();
          ev.stopPropagation?.();
          openDrilldownEdge(edge);
        }
      });
      vp.appendChild(path);
    }


    for (const node of visibleNodes) {
      const isFocused = focusedNode && focusedNode.id === node.id;
      const isUncertain = node.uncertainty?.status && node.uncertainty.status !== 'grounded';
      const gNode = createSvg(doc, 'g', {
        class: [
          'dm-evomap-node',
          `dm-evomap-node--${node.relation_kind || 'behavior'}`,
          isFocused ? 'dm-evomap-node--focused' : '',
          node.is_regression ? 'dm-evomap-node--regression' : '',
          node.is_open_obligation ? 'dm-evomap-node--obligation' : '',
          node.stale ? 'dm-evomap-node--stale' : '',
          !node.asserted_as_fact ? 'dm-evomap-node--unverified' : '',
        ].filter(Boolean).join(' '),
        'data-evomap-node': node.id,
        'data-relation-kind': node.relation_kind || '',
        'data-provenance-kind': node.provenance_kind || '',
        'data-stale': String(Boolean(node.stale)),
        'data-uncertain': String(Boolean(isUncertain)),
        role: 'button',
        tabindex: '0',
        'aria-label': `${node.label} (${node.relation_kind}, ${EVOLUTION_MAP_PROVENANCE_LABELS[node.provenance_kind] || node.provenance_kind}${node.stale ? ', stale' : ''}${isUncertain ? ', uncertain' : ''})`,
      });
      gNode.appendChild(createSvg(doc, 'rect', {
        class: 'dm-evomap-node-rect',
        x: node.x || 60,
        y: node.y || 100,
        width: node.width || 190,
        height: node.height || 54,
        rx: '8',
      }));
      gNode.appendChild(createSvg(doc, 'text', {
        class: 'dm-evomap-node-label',
        x: (node.x || 60) + 10,
        y: (node.y || 100) + 21,
      }, truncateText(node.label || node.id, 24)));

      const subParts = [
        node.relation_kind,
        node.stale ? 'STALE' : null,
        !node.asserted_as_fact ? 'UNVERIFIED' : (isUncertain ? 'UNCERTAIN' : null),
        node.is_regression ? 'REGRESSION' : null,
        node.is_open_obligation ? 'OPEN OBLIGATION' : null,
      ].filter(Boolean).join(' · ');
      gNode.appendChild(createSvg(doc, 'text', {
        class: 'dm-evomap-node-sub',
        x: (node.x || 60) + 10,
        y: (node.y || 100) + 40,
      }, truncateText(subParts, 28)));

      const activateNode = (ev) => {
        ev?.stopPropagation?.();
        openDrilldownNode(node);
      };
      gNode.addEventListener('click', activateNode);
      gNode.addEventListener('keydown', (ev) => {
        if (ev.key === 'Enter' || ev.key === ' ') {
          ev.preventDefault?.();
          activateNode(ev);
        }
      });
      vp.appendChild(gNode);
    }

    svg.appendChild(vp);
    stageWrap.appendChild(svg);


    let dragging = false;
    let dragStartX = 0;
    let dragStartY = 0;
    let dragOriginX = 0;
    let dragOriginY = 0;
    stageWrap.addEventListener('mousedown', (ev) => {
      if (ev.button && ev.button !== 0) return;
      dragging = true;
      dragStartX = Number(ev.clientX || 0);
      dragStartY = Number(ev.clientY || 0);
      dragOriginX = state.evolutionMapPanX;
      dragOriginY = state.evolutionMapPanY;
    });
    stageWrap.addEventListener('mousemove', (ev) => {
      if (!dragging) return;
      const dx = Number(ev.clientX || 0) - dragStartX;
      const dy = Number(ev.clientY || 0) - dragStartY;
      applyCamera(state.evolutionMapZoom, dragOriginX + dx, dragOriginY + dy);
    });
    stageWrap.addEventListener('mouseup', () => { dragging = false; });
    stageWrap.addEventListener('wheel', (ev) => {
      ev.preventDefault?.();
      const delta = Number(ev.deltaY || 0) < 0 ? 0.12 : -0.12;
      applyCamera(state.evolutionMapZoom + delta, state.evolutionMapPanX, state.evolutionMapPanY);
    });
    stageWrap.addEventListener('keydown', (ev) => {
      if (ev.key === '+' || ev.key === '=') {
        ev.preventDefault?.();
        applyCamera(state.evolutionMapZoom + 0.15, state.evolutionMapPanX, state.evolutionMapPanY);
      } else if (ev.key === '-') {
        ev.preventDefault?.();
        applyCamera(state.evolutionMapZoom - 0.15, state.evolutionMapPanX, state.evolutionMapPanY);
      } else if (ev.key === '0') {
        ev.preventDefault?.();
        applyCamera(1, 0, 0);
      } else if (ev.key === 'ArrowLeft') {
        ev.preventDefault?.();
        applyCamera(state.evolutionMapZoom, state.evolutionMapPanX + 40, state.evolutionMapPanY);
      } else if (ev.key === 'ArrowRight') {
        ev.preventDefault?.();
        applyCamera(state.evolutionMapZoom, state.evolutionMapPanX - 40, state.evolutionMapPanY);
      } else if (ev.key === 'ArrowUp') {
        ev.preventDefault?.();
        applyCamera(state.evolutionMapZoom, state.evolutionMapPanX, state.evolutionMapPanY + 40);
      } else if (ev.key === 'ArrowDown') {
        ev.preventDefault?.();
        applyCamera(state.evolutionMapZoom, state.evolutionMapPanX, state.evolutionMapPanY - 40);
      } else if (ev.key === 'Escape') {
        ev.preventDefault?.();
        if (state.evolutionMapFocusId) {
          state.evolutionMapFocusId = '';
          state.evolutionMapDisclosure = state.evolutionMapCapsuleId ? 'capsule' : 'overview';
          renderWorkspaceOnly();
        } else if (state.evolutionMapCapsuleId) {
          state.evolutionMapCapsuleId = '';
          state.evolutionMapDisclosure = 'overview';
          state.evolutionMapZoom = 1;
          state.evolutionMapPanX = 0;
          state.evolutionMapPanY = 0;
          renderWorkspaceOnly();
        }
      }
    });
    pane.appendChild(stageWrap);


    if (focusedCapsule) {
      const focusPanel = createEl(doc, 'section', 'dm-evomap-focus-panel');
      focusPanel.setAttribute('data-evomap-capsule-detail', focusedCapsule.id);
      focusPanel.appendChild(createEl(doc, 'h2', 'dm-panel-heading', `Focused Capsule: ${focusedCapsule.title}`));

      if (Array.isArray(focusedCapsule.files) && focusedCapsule.files.length > 0) {
        const filesBox = createEl(doc, 'div', 'dm-evomap-drill-group');
        filesBox.appendChild(createEl(doc, 'h3', 'dm-card-title', `Grouped source files (${focusedCapsule.files.length})`));
        const list = createEl(doc, 'ul', 'dm-evomap-list');
        for (const f of focusedCapsule.files) {
          list.appendChild(createEl(doc, 'li', 'dm-mono-id', f));
        }
        filesBox.appendChild(list);
        focusPanel.appendChild(filesBox);
      }

      if (Array.isArray(focusedCapsule.spec_refs) && focusedCapsule.spec_refs.length > 0) {
        const specBox = createEl(doc, 'div', 'dm-evomap-drill-group');
        specBox.appendChild(createEl(doc, 'h3', 'dm-card-title', `Spec references (${focusedCapsule.spec_refs.length})`));
        for (const sp of focusedCapsule.spec_refs) {
          const btn = createEl(doc, 'button', 'dm-capsule-row');
          btn.type = 'button';
          btn.setAttribute('data-evomap-spec-ref', sp);
          btn.appendChild(createEl(doc, 'span', 'dm-mono-id', sp));
          btn.addEventListener('click', () => openInspector('spec', sp, {
            path: sp,
            capsule_id: focusedCapsule.id,
            source_anchors: focusedCapsule.source_anchors || [],
          }));
          specBox.appendChild(btn);
        }
        focusPanel.appendChild(specBox);
      }

      if (Array.isArray(focusedCapsule.receipt_refs) && focusedCapsule.receipt_refs.length > 0) {
        const rcptBox = createEl(doc, 'div', 'dm-evomap-drill-group');
        rcptBox.appendChild(createEl(doc, 'h3', 'dm-card-title', `Observed receipt references (${focusedCapsule.receipt_refs.length})`));
        for (const rc of focusedCapsule.receipt_refs) {
          const btn = createEl(doc, 'button', 'dm-capsule-row');
          btn.type = 'button';
          btn.setAttribute('data-evomap-receipt-ref', rc);
          btn.appendChild(createEl(doc, 'span', 'dm-mono-id', rc));
          btn.addEventListener('click', () => openInspector('receipt', rc, {
            receipt_ref: rc,
            capsule_id: focusedCapsule.id,
            evidence_refs: focusedCapsule.evidence_refs || [],
          }));
          rcptBox.appendChild(btn);
        }
        focusPanel.appendChild(rcptBox);
      }

      pane.appendChild(focusPanel);
    }


    const textEq = createEl(doc, 'section', 'dm-evomap-text-equivalent');
    textEq.setAttribute('data-evolution-map-text-equivalent', 'true');
    textEq.setAttribute('aria-label', 'Evolution Map accessible text equivalent');
    textEq.appendChild(createEl(doc, 'h2', 'dm-panel-heading', 'Accessible Text Equivalent'));
    textEq.appendChild(createEl(doc, 'p', 'dm-info-card-body',
      rawMap.text_equivalent?.summary
      || `Evolution Map: ${visibleCapsules.length} capsules, ${visibleNodes.length} nodes, ${visibleEdges.length} edges.`));
    if (rawMap.text_equivalent?.baseline_line || baseline.drift_summary) {
      textEq.appendChild(createEl(doc, 'p', 'dm-mono-id', rawMap.text_equivalent?.baseline_line || baseline.drift_summary));
    }


    const capHeading = createEl(doc, 'h3', 'dm-card-title', `Evolution Capsules (${visibleCapsules.length})`);
    textEq.appendChild(capHeading);
    const capList = createEl(doc, 'ul', 'dm-evomap-list');
    for (const cap of visibleCapsules) {
      const li = createEl(doc, 'li', 'dm-evomap-text-row');
      const btn = createEl(doc, 'button', 'dm-btn dm-btn--subtle', `Focus ${cap.title}`);
      btn.type = 'button';
      btn.setAttribute('data-evomap-text-focus-capsule', cap.id);
      btn.addEventListener('click', () => focusCapsule(cap));
      li.appendChild(btn);
      li.appendChild(createEl(doc, 'span', 'dm-info-card-body',
        ` [${cap.state}] ${(cap.files || []).length} files, ${(cap.task_ids || []).length} tasks, ${cap.regression_count || 0} regressions, ${cap.open_obligation_count || 0} open obligations, ${cap.stale_evidence_count || 0} stale evidence (anchors: ${(cap.source_anchors || []).join(', ')})`));
      capList.appendChild(li);
    }
    textEq.appendChild(capList);


    textEq.appendChild(createEl(doc, 'h3', 'dm-card-title', `Source-Backed Relationships (${visibleEdges.length})`));
    const edgeList = createEl(doc, 'ul', 'dm-evomap-list');
    for (const edge of visibleEdges) {
      const fromLabel = nodeById.get(edge.from_id)?.label || edge.from_id;
      const toLabel = nodeById.get(edge.to_id)?.label || edge.to_id;
      const provText = edge.asserted_as_fact
        ? (EVOLUTION_MAP_PROVENANCE_LABELS[edge.provenance_kind] || edge.provenance_kind)
        : 'UNVERIFIED CLAIM (not asserted as architectural fact)';
      const li = createEl(doc, 'li', 'dm-evomap-text-row');
      const btn = createEl(doc, 'button', 'dm-btn dm-btn--subtle', `${fromLabel} -> ${toLabel}`);
      btn.type = 'button';
      btn.setAttribute('data-evomap-text-edge', edge.id);
      btn.addEventListener('click', () => openDrilldownEdge(edge));
      li.appendChild(btn);
      li.appendChild(createEl(doc, 'span', 'dm-info-card-body',
        ` [${edge.relation_kind}: ${edge.label || edge.relation_kind} | ${provText}${edge.stale ? ' | STALE' : ''}] anchors: ${(edge.source_anchors || []).join(', ') || 'none'}`));
      edgeList.appendChild(li);
    }
    if (visibleEdges.length === 0) {
      edgeList.appendChild(createEl(doc, 'li', 'dm-info-card-body', 'No relationships match the current filter.'));
    }
    textEq.appendChild(edgeList);


    if (visibleRisks.length > 0 || allUncertainties.length > 0 || allRejected.length > 0) {
      textEq.appendChild(createEl(doc, 'h3', 'dm-card-title', `Separate Regressions, Obligations & Uncertainty (${visibleRisks.length + allUncertainties.length + allRejected.length})`));
      const rList = createEl(doc, 'ul', 'dm-evomap-list');
      for (const risk of visibleRisks) {
        rList.appendChild(createEl(doc, 'li', 'dm-info-card-body',
          `[${risk.kind}/${risk.severity}${risk.stale ? '/stale' : ''}] ${risk.title}: ${risk.detail} (anchors: ${(risk.source_anchors || []).join(', ')})`));
      }
      for (const rej of allRejected) {
        rList.appendChild(createEl(doc, 'li', 'dm-info-card-body',
          `[${rej.disposition}] ${rej.from_id} -> ${rej.to_id} (${rej.relation_kind}): ${rej.reason}`));
      }
      for (const unc of allUncertainties) {
        rList.appendChild(createEl(doc, 'li', 'dm-info-card-body', `[${unc.kind}] ${unc.description}`));
      }
      textEq.appendChild(rList);
    }

    pane.appendChild(textEq);
    scroll.appendChild(pane);
    workspaceNode.appendChild(scroll);
  }

  function renderHorizonZoom0(workspaceNode) {
    const focused = state.selectedRepoId || 'default';
    const fixture = state.snapshot.source.mode === 'fixture';
    const qualifyFocus = fixture || !currentSnapshotView();
    const repositories = horizonRepositories().filter((repo) => repo && typeof repo === 'object')
      .map((repo) => qualifyFocus && repo.id === focused && repo.freshness === 'live'
        ? { ...repo, freshness: fixture ? 'fixture' : 'stale' }
        : repo);
    const rawLabelCounts = new Map();
    for (const repo of repositories) {
      const base = repo.label || repo.name || repo.id;
      rawLabelCounts.set(base, (rawLabelCounts.get(base) || 0) + 1);
    }
    const baseDisplayName = (r) => {
      const base = r.label || r.name || r.id;
      if (r.is_duplicate_clone && r.checkout_name) {
        const shortBase = base.includes('/') ? base.split('/').pop() : base;
        if (r.checkout_name.toLowerCase() === shortBase.toLowerCase()) return `${shortBase} (primary)`;
        return `${r.checkout_name} (clone)`;
      }
      if (rawLabelCounts.get(base) > 1 && r.id) return `${base} · ${r.id}`;
      return base;
    };
    const derivedNameCounts = new Map();
    for (const repo of repositories) {
      const dn = baseDisplayName(repo);
      derivedNameCounts.set(dn, (derivedNameCounts.get(dn) || 0) + 1);
    }
    const repoDisplayName = (r) => {
      const dn = baseDisplayName(r);
      if (derivedNameCounts.get(dn) > 1 && r.id) return `${dn} · ${r.id}`;
      return dn;
    };

    const visible = repositories.map((repo) => ({
      repo,
      label: repo.label || repo.name || repo.id,
      displayName: repoDisplayName(repo),
      observation: describeHorizonRepository(repo),
    })).filter(({ repo, label, displayName, observation }) => matchesSearch(
      label, displayName, repo.name, repo.id, repo.checkout_name,
      observation.posture, observation.dims.activity, observation.dims.assurance, observation.dims.attention, repo.freshness,
    ));



    if (state.horizonView === 'estate' && repositories.length <= HORIZON_ASSEMBLY_REPO_LIMIT && !state.assemblyData && !state.assemblyLoading && !state.assemblyError && typeof options.fetchAssembly === 'function') {
      refreshAssembly();
    }

    const repos = visible.map(({ repo }) => repo);

    const openRepo = (repo) => {
      state.zoomLevel = 1;
      if (state.manifoldAvailable) state.lens = 'manifold';
      if (repo.id && repo.id !== state.selectedRepoId) {
        setRepository(repo.id);
      } else {
        render();
      }
    };

    const dimTone = (dim, val) => {
      if (dim === 'assurance') {
        if (val === 'verified') return 'emerald';
        if (val === 'mixed' || val === 'claimed_only') return 'amber';
        return 'neutral';
      }
      if (dim === 'attention') {
        if (val === 'human_required') return 'rose';
        if (val === 'hygiene') return 'amber';
        return 'neutral';
      }
      if (dim === 'freshness') {
        if (val === 'live') return 'emerald';
        if (val === 'disconnected') return 'rose';
        if (val === 'unknown') return 'neutral';
        return 'amber';
      }
      return val === 'active' ? 'sky' : 'neutral';
    };

    const canonicalKeysVisible = new Set();
    let canonicalVisible = 0;
    let dupVisible = 0;
    for (const { repo } of visible) {
      const hasCanonicalKey = Boolean((repo.canonical_identity_proven || repo.is_duplicate_clone) && repo.canonical_key);
      if (hasCanonicalKey) {
        const ck = String(repo.canonical_key).toLowerCase();
        if (!canonicalKeysVisible.has(ck)) {
          canonicalKeysVisible.add(ck);
          canonicalVisible++;
        } else {
          dupVisible++;
        }
      } else {
        canonicalVisible++;
      }
    }
    const verifiedRepos = visible.filter(({ observation }) => observation.hasVerifiedOutcomes).length;
    const activeRepos = visible.filter(({ observation }) => observation.active).length;
    const attentionRequiredRepos = visible.filter(({ observation }) => observation.attentionRequired).length;
    const humanAttentionItems = visible.reduce((acc, { observation }) => acc + observation.humanAttentionCount, 0);
    const filteredSuffix = visible.length !== repositories.length ? ` of ${repositories.length}` : '';

    const headBar = createEl(doc, 'div', 'dm-horizon-bar');
    const barLeft = createEl(doc, 'div', 'dm-horizon-bar-left');
    barLeft.appendChild(createEl(doc, 'h1', 'dm-horizon-title', 'Organization Horizon'));
    const summaryParts = [
      `${canonicalVisible} ${canonicalVisible === 1 ? 'repo' : 'repos'}${dupVisible > 0 ? ` (+${dupVisible} ${dupVisible === 1 ? 'clone' : 'clones'})` : ''}${filteredSuffix}`,
      `${verifiedRepos} verified`,
      `${activeRepos} active`,
      `${attentionRequiredRepos} attention required`,
    ];
    if (humanAttentionItems > 0) {
      summaryParts.push(`${humanAttentionItems} human ${humanAttentionItems === 1 ? 'item' : 'items'}`);
    }
    const summaryEl = createEl(doc, 'span', 'dm-horizon-summary', summaryParts.join(' · '));
    summaryEl.setAttribute('data-horizon-attention-required', String(attentionRequiredRepos));
    summaryEl.setAttribute('data-horizon-human-items', String(humanAttentionItems));
    barLeft.appendChild(summaryEl);
    headBar.appendChild(barLeft);

    const barRight = createEl(doc, 'div', 'dm-horizon-bar-right');
    const search = createEl(doc, 'input', 'dm-input dm-horizon-search');
    search.type = 'search';
    search.placeholder = 'Filter repositories…';
    search.setAttribute('data-observation-filter', 'repositories');
    search.value = state.search;
    search.setAttribute('aria-label', 'Filter repositories');
    search.addEventListener('input', () => {
      const wasFocused = doc.activeElement === search;
      const { selectionStart, selectionEnd } = search;
      state.search = search.value;
      renderWorkspaceOnly();
      if (wasFocused) {
        const next = workspaceNode.querySelector('[aria-label="Filter repositories"]');
        next?.focus();
        next?.setSelectionRange(selectionStart, selectionEnd);
      }
    });
    barRight.appendChild(search);

    const viewSwitch = createEl(doc, 'div', 'dm-hud-pill');
    const viewOpts = [
      { id: 'estate', lbl: 'Estate' },
      { id: 'cards', lbl: 'Cards' },
      { id: 'list', lbl: 'List' },
    ];
    for (const v of viewOpts) {
      const btn = createEl(doc, 'button', 'dm-hud-btn' + (state.horizonView === v.id ? ' dm-hud-btn--active' : ''), v.lbl);
      btn.type = 'button';
      btn.setAttribute('data-horizon-view', v.id);
      btn.setAttribute('aria-pressed', String(state.horizonView === v.id));
      btn.addEventListener('click', () => {
        state.horizonView = v.id;
        renderWorkspaceOnly();
      });
      viewSwitch.appendChild(btn);
    }
    barRight.appendChild(viewSwitch);
    const assemblyRepoIds = [...new Set(visible.map(({ repo }) => repo.id).filter((id) => typeof id === 'string' && id))];
    if (typeof options.fetchAssembly === 'function' && assemblyRepoIds.length > 1) {
      const limited = assemblyRepoIds.length > HORIZON_ASSEMBLY_REPO_LIMIT;
      const label = limited ? 'Assembly (first ' + HORIZON_ASSEMBLY_REPO_LIMIT + ')' : 'Assembly';
      const assembly = createEl(doc, 'button', 'dm-btn', label);
      assembly.type = 'button';
      assembly.setAttribute('data-action', 'horizon-assembly');
      assembly.addEventListener('click', () => openHorizonAssembly(assemblyRepoIds.slice(0, HORIZON_ASSEMBLY_REPO_LIMIT)));
      barRight.appendChild(assembly);
    }
    headBar.appendChild(barRight);
    workspaceNode.appendChild(headBar);

    if (visible.length === 0) {
      const scroll = createEl(doc, 'div', 'dm-scroll-view');
      scroll.appendChild(renderEmpty('No repositories match filter', 'Clear the search query or launch Darkmatter pointing at repositories with .decapod/data/decapod.db.'));
      workspaceNode.appendChild(scroll);
      return;
    }


    if (state.horizonView === 'estate') {
      const stage = createEl(doc, 'div', 'dm-estate-stage');
      stage.setAttribute('data-horizon-estate', 'true');

      const asm = state.assemblyData;
      const contracts = (asm && Array.isArray(asm.cross_repo_contracts)) ? asm.cross_repo_contracts : [];
      const asmMembers = (asm && Array.isArray(asm.observed_revision_set)) ? asm.observed_revision_set : [];
      const asmById = new Map(asmMembers.map((m) => [m.repo_id, m]));
      const repoById = new Map(repos.map((r) => [r.id, r]));


      const connectedIds = new Set();
      const validContracts = [];
      for (const ed of contracts) {
        if (repoById.has(ed.from_repo) || asmById.has(ed.from_repo)) {
          if (repoById.has(ed.to_repo) || asmById.has(ed.to_repo)) {
            connectedIds.add(ed.from_repo);
            connectedIds.add(ed.to_repo);
            validContracts.push(ed);
          }
        }
      }


      const connectedNodes = [];
      const seenConn = new Set();
      for (const r of repos) {
        if (connectedIds.has(r.id) && !seenConn.has(r.id)) {
          seenConn.add(r.id);
          connectedNodes.push({ id: r.id, repo: r, asm: asmById.get(r.id) || null, external: false });
        }
      }
      for (const id of connectedIds) {
        if (!seenConn.has(id) && asmById.has(id)) {
          seenConn.add(id);
          const am = asmById.get(id);
          connectedNodes.push({ id, repo: null, asm: am, external: am.status !== 'authorized' });
        }
      }
      const independentRepos = repos.filter((r) => !seenConn.has(r.id));


      const nodeW = 248;
      const nodeH = 74;
      const gapX = 72;
      const gapY = 112;
      const padX = 56;
      const padY = 42;

      const posMap = new Map();
      let maxX = 1120;
      let curY = padY;

      if (connectedNodes.length > 0) {

        const inDeg = new Map();
        const outDeg = new Map();
        for (const n of connectedNodes) { inDeg.set(n.id, 0); outDeg.set(n.id, 0); }
        for (const ed of validContracts) {
          outDeg.set(ed.from_repo, (outDeg.get(ed.from_repo) || 0) + 1);
          inDeg.set(ed.to_repo, (inDeg.get(ed.to_repo) || 0) + 1);
        }
        const sortedConn = connectedNodes.slice().sort((a, b) => {
          const sa = (outDeg.get(a.id) || 0) - (inDeg.get(a.id) || 0);
          const sb = (outDeg.get(b.id) || 0) - (inDeg.get(b.id) || 0);
          if (sa !== sb) return sb - sa;
          return a.id.localeCompare(b.id);
        });
        const connCols = Math.min(4, Math.max(2, Math.ceil(Math.sqrt(sortedConn.length * 1.4))));
        const connRows = Math.ceil(sortedConn.length / connCols);
        const totalW = connCols * nodeW + (connCols - 1) * gapX;
        const startX = Math.max(padX, (maxX - totalW) / 2);
        if (startX + totalW + padX > maxX) maxX = startX + totalW + padX;
        sortedConn.forEach((n, idx) => {
          const col = idx % connCols;
          const row = Math.floor(idx / connCols);

          const stagger = (row % 2 === 1 && connCols >= 2) ? 28 : 0;
          const x = startX + col * (nodeW + gapX) + stagger;
          const y = curY + 28 + row * (nodeH + gapY);
          posMap.set(n.id, { x, y, w: nodeW, h: nodeH, cx: x + nodeW / 2, cy: y + nodeH / 2, node: n });
          if (x + nodeW + padX > maxX) maxX = x + nodeW + padX;
        });
        curY += 28 + connRows * (nodeH + gapY) + 16;
      }

      const indepStartY = curY;
      if (independentRepos.length > 0) {
        const indepCols = Math.min(4, Math.max(2, Math.ceil(Math.sqrt(independentRepos.length * 1.6))));
        const indepRows = Math.ceil(independentRepos.length / indepCols);
        const totalW = indepCols * nodeW + (indepCols - 1) * 32;
        const startX = Math.max(padX, (maxX - totalW) / 2);
        if (startX + totalW + padX > maxX) maxX = startX + totalW + padX;
        const rowTop = curY + (connectedNodes.length > 0 ? 44 : 24);
        independentRepos.forEach((r, idx) => {
          const col = idx % indepCols;
          const row = Math.floor(idx / indepCols);
          const x = startX + col * (nodeW + 32);
          const y = rowTop + row * (nodeH + 26);
          posMap.set(r.id, { x, y, w: nodeW, h: nodeH, cx: x + nodeW / 2, cy: y + nodeH / 2, node: { id: r.id, repo: r, asm: asmById.get(r.id) || null, external: false } });
          if (x + nodeW + padX > maxX) maxX = x + nodeW + padX;
        });
        curY = rowTop + indepRows * (nodeH + 26) + 28;
      }

      const svgH = Math.max(420, curY + 18);
      const svg = createSvg(doc, 'svg', {
        class: 'dm-estate-svg',
        viewBox: `0 0 ${Math.round(maxX)} ${Math.round(svgH)}`,
        preserveAspectRatio: 'xMidYMid meet',
        role: 'img',
        'aria-label': 'Organization Horizon spatial repository estate',
      });

      const defs = createSvg(doc, 'defs');
      const mk = createSvg(doc, 'marker', { id: 'dm-est-arrow', viewBox: '0 0 10 10', refX: '8.5', refY: '5', markerWidth: '6', markerHeight: '6', orient: 'auto-start-reverse' });
      mk.appendChild(createSvg(doc, 'path', { d: 'M 1 2 L 9 5 L 1 8 z', class: 'dm-mk-fill-recorded' }));
      defs.appendChild(mk);
      const mkDrift = createSvg(doc, 'marker', { id: 'dm-est-arrow-drift', viewBox: '0 0 10 10', refX: '8.5', refY: '5', markerWidth: '6', markerHeight: '6', orient: 'auto-start-reverse' });
      mkDrift.appendChild(createSvg(doc, 'path', { d: 'M 1 2 L 9 5 L 1 8 z', class: 'dm-mk-fill-potential' }));
      defs.appendChild(mkDrift);
      svg.appendChild(defs);

      if (connectedNodes.length > 0) {
        svg.appendChild(createSvg(doc, 'text', { x: padX, y: padY + 10, class: 'dm-estate-section-lbl' }, `CONNECTED ECOSYSTEM · ${validContracts.length} VERIFIED CROSS-REPO CONTRACTS`));
      }
      if (independentRepos.length > 0) {
        if (connectedNodes.length > 0) {
          svg.appendChild(createSvg(doc, 'line', { x1: padX, y1: indepStartY + 4, x2: maxX - padX, y2: indepStartY + 4, class: 'dm-estate-divider' }));
        }
        let indepHeading = `INDEPENDENT REPOSITORIES (${independentRepos.length}) · NO CROSS-REPO CONTRACTS RECORDED`;
        if (!asm && repositories.length > HORIZON_ASSEMBLY_REPO_LIMIT) {
          indepHeading = `UNINSPECTED REPOSITORIES (${independentRepos.length}) · ASSEMBLY AUTO-DISCOVERY BOUNDED AT ${HORIZON_ASSEMBLY_REPO_LIMIT}`;
        } else if (asm && asm.repository_scope_limited) {
          indepHeading = `INDEPENDENT OR UNINSPECTED REPOSITORIES (${independentRepos.length}) · ASSEMBLY BOUNDED AT ${asm.repository_limit || HORIZON_ASSEMBLY_REPO_LIMIT}`;
        }
        svg.appendChild(createSvg(doc, 'text', {
          x: padX,
          y: indepStartY + (connectedNodes.length > 0 ? 28 : 10),
          class: 'dm-estate-section-lbl',
        }, indepHeading));
      }


      const edgesG = createSvg(doc, 'g', { class: 'dm-estate-edges' });
      const edgeLabelsG = createSvg(doc, 'g', { class: 'dm-estate-edge-labels' });
      const byPair = new Map();
      for (const ed of validContracts) {
        const key = `${ed.from_repo}->${ed.to_repo}`;
        if (!byPair.has(key)) byPair.set(key, []);
        byPair.get(key).push(ed);
      }
      const pairCountSeen = new Map();
      const usedPillBoxes = [];
      const overlapsBox = (bx, by, bw, bh) => {
        for (const p of posMap.values()) {
          if (bx < p.x + p.w + 6 && bx + bw > p.x - 6 && by < p.y + p.h + 6 && by + bh > p.y - 6) return true;
        }
        for (const u of usedPillBoxes) {
          if (bx < u.x + u.w + 4 && bx + bw > u.x - 4 && by < u.y + u.h + 4 && by + bh > u.y - 4) return true;
        }
        return false;
      };
      for (const list of byPair.values()) {
        const primary = list[0];
        const p1 = posMap.get(primary.from_repo);
        const p2 = posMap.get(primary.to_repo);
        if (!p1 || !p2) continue;
        const undirKey = [primary.from_repo, primary.to_repo].sort().join('|');
        const ord = pairCountSeen.get(undirKey) || 0;
        pairCountSeen.set(undirKey, ord + 1);
        const hasDrift = list.some((e) => e.version_drift);
        const allAuth = list.every((e) => e.target_authorized);

        const dx = p2.cx - p1.cx;
        const dy = p2.cy - p1.cy;
        const len = Math.max(1, Math.hypot(dx, dy));
        const ux = dx / len;
        const uy = dy / len;
        const horiz = Math.abs(dx) * p1.h > Math.abs(dy) * p1.w;
        const sx = p1.cx + (horiz ? Math.sign(dx) * (p1.w / 2) : (dx / Math.max(1, Math.abs(dy))) * (p1.h / 2));
        const sy = p1.cy + (horiz ? (dy / Math.max(1, Math.abs(dx))) * (p1.w / 2) : Math.sign(dy) * (p1.h / 2));
        const ex = p2.cx - (horiz ? Math.sign(dx) * (p2.w / 2 + 4) : (dx / Math.max(1, Math.abs(dy))) * (p2.h / 2 + 4));
        const ey = p2.cy - (horiz ? (dy / Math.max(1, Math.abs(dx))) * (p2.w / 2 + 4) : Math.sign(dy) * (p2.h / 2 + 4));
        const curve = ord === 0 ? (Math.abs(dy) < 10 && Math.abs(dx) > p1.w + 90 ? -42 : 16) : -28;
        const mx = (sx + ex) / 2 + (-uy * curve);
        const my = (sy + ey) / 2 + (ux * curve);

        const eCls = 'dm-estate-edge' + (hasDrift ? ' dm-estate-edge--drift' : '') + (!allAuth ? ' dm-estate-edge--stub' : '');
        const pathEl = createSvg(doc, 'path', {
          d: `M ${sx.toFixed(1)} ${sy.toFixed(1)} Q ${mx.toFixed(1)} ${my.toFixed(1)} ${ex.toFixed(1)} ${ey.toFixed(1)}`,
          class: eCls,
          'data-estate-edge': primary.id,
          role: 'button',
          tabindex: '0',
          'aria-label': `Cross-repository contract ${primary.from_repo} to ${primary.to_repo}`,
          'marker-end': hasDrift ? 'url(#dm-est-arrow-drift)' : 'url(#dm-est-arrow)',
        });
        const tipText = list.map((e) => `${e.kind}: ${e.contract_name}`).join(' · ');
        pathEl.appendChild(createSvg(doc, 'title', {}, `${primary.from_repo} -> ${primary.to_repo} (${tipText})`));
        const openContract = () => openInspector('assembly_contract', `${primary.from_repo} -> ${primary.to_repo}`, list.length === 1 ? primary : { ...primary, bundled_contracts: list });
        pathEl.addEventListener('click', openContract);
        pathEl.addEventListener('keydown', (ev) => {
          if (ev.key === 'Enter' || ev.key === ' ') {
            ev.preventDefault();
            openContract();
          }
        });
        edgesG.appendChild(pathEl);


        const lx = (sx + 2 * mx + ex) / 4;
        const ly = (sy + 2 * my + ey) / 4;
        const shortLbl = list.length > 1 ? `${list.length} contracts` : truncateText(primary.contract_name || primary.kind, 15);
        const pillW = Math.max(58, shortLbl.length * 6.0 + 14);
        const pillH = 18;
        const px = lx - pillW / 2;
        const py = ly - pillH / 2;
        if (!overlapsBox(px, py, pillW, pillH)) {
          usedPillBoxes.push({ x: px, y: py, w: pillW, h: pillH });
          const lg = createSvg(doc, 'g', { class: 'dm-estate-edge-lbl' });
          lg.appendChild(createSvg(doc, 'rect', { x: px.toFixed(1), y: py.toFixed(1), width: pillW.toFixed(1), height: pillH, rx: 4, class: 'dm-asm-edge-pill' }));
          lg.appendChild(createSvg(doc, 'text', { x: lx.toFixed(1), y: (ly + 3.5).toFixed(1), 'text-anchor': 'middle', class: 'dm-mf-comp-foot' }, shortLbl));
          lg.addEventListener('click', openContract);
          edgeLabelsG.appendChild(lg);
        }
      }
      svg.appendChild(edgesG);


      const nodesG = createSvg(doc, 'g', { class: 'dm-estate-nodes' });
      const estateNodeEls = [];
      const estateTextItems = [];
      for (const entry of posMap.values()) {
        const { x, y, w, h, node } = entry;
        const r = node.repo;
        const am = node.asm;
        const obs = r ? describeHorizonRepository(r) : null;
        const dims = obs ? obs.dims : { activity: 'unknown', assurance: 'unknown', attention: 'unknown', freshness: 'disconnected' };
        const posture = obs ? obs.posture : 'disconnected';
        const isExt = node.external;

        const g = createSvg(doc, 'g', {
          class: 'dm-estate-node' +
            (isExt ? ' dm-estate-node--stub' : '') +
            (dims.attention === 'human_required' ? ' dm-estate-node--attn' : '') +
            (!isExt && dims.freshness !== 'live' ? ' dm-estate-node--degraded' : ''),
          'data-horizon-repo': node.id,
          'data-posture': posture,
          'data-dim-activity': dims.activity,
          'data-dim-assurance': dims.assurance,
          'data-dim-attention': dims.attention,
          'data-dim-freshness': dims.freshness,
          'data-human-attention': String(obs ? obs.humanAttentionCount : 0),
          role: 'button',
          tabindex: '0',
        });

        g.appendChild(createSvg(doc, 'rect', { x, y, width: w, height: h, rx: 8, class: 'dm-estate-node-rect' }));


        const rawTitle = r ? repoDisplayName(r) : ((am && am.repository) || node.id);
        const shortTitle = rawTitle.includes('/') && rawTitle.length > 26 && !rawTitle.includes(' · ') && !rawTitle.includes(' [')
          ? rawTitle.split('/').slice(1).join('/')
          : rawTitle;
        g.setAttribute('aria-label', `${rawTitle}: activity ${dims.activity}, assurance ${dims.assurance}, attention ${dims.attention}, freshness ${dims.freshness}`);
        g.appendChild(createSvg(doc, 'text', { x: x + 14, y: y + 27, class: 'dm-estate-node-title' }, truncateText(shortTitle, 26)));


        let dotCls = 'neutral';
        if (dims.freshness === 'disconnected' || dims.attention === 'human_required') dotCls = 'rose';
        else if (dims.freshness !== 'live') dotCls = 'amber';
        else if (dims.assurance === 'verified') dotCls = 'emerald';
        else if (dims.attention === 'hygiene' || dims.assurance === 'mixed' || dims.assurance === 'claimed_only') dotCls = 'amber';
        else if (dims.activity === 'active') dotCls = 'sky';
        g.appendChild(createSvg(doc, 'circle', { cx: x + w - 16, cy: y + 22, r: 4, class: 'dm-est-dot dm-est-dot--' + dotCls }));


        if (isExt) {
          g.appendChild(createSvg(doc, 'text', { x: x + 14, y: y + 52, class: 'dm-estate-node-meta' }, 'external boundary · internal hidden'));
        } else {
          const metaParts = [dims.activity, dims.assurance];
          if (dims.attention === 'human_required') metaParts.push(`human attn ${obs.humanAttentionCount}`);
          else if (dims.attention === 'hygiene') metaParts.push('hygiene');
          if (dims.freshness !== 'live') metaParts.push(dims.freshness);
          if (am && am.component_count) metaParts.push(`${am.component_count} comps`);
          g.appendChild(createSvg(doc, 'text', { x: x + 14, y: y + 52, class: 'dm-estate-node-meta' }, truncateText(metaParts.join(' · '), 34)));
        }

        const tip = r
          ? `${rawTitle} · activity: ${dims.activity}, assurance: ${dims.assurance}, attention: ${dims.attention}, freshness: ${dims.freshness} (verified ${r.tasks_verified_done ?? 'unknown'}, claimed ${r.tasks_claimed_done ?? 'unknown'}, human attn ${obs.humanAttentionCount})`
          : `${rawTitle} (external boundary)`;
        g.appendChild(createSvg(doc, 'title', {}, tip));
        estateTextItems.push(tip);

        const activateNode = () => {
          if (r) openRepo(r);
          else if (am) openInspector('external_boundary', am.repository || node.id, am);
        };
        g.addEventListener('click', activateNode);
        const nodeIdx = estateNodeEls.length;
        g.addEventListener('keydown', (ev) => {
          if (ev.key === 'Enter' || ev.key === ' ') {
            ev.preventDefault();
            activateNode();
          } else if (ev.key === 'ArrowRight' || ev.key === 'ArrowDown') {
            ev.preventDefault();
            const next = estateNodeEls[(nodeIdx + 1) % estateNodeEls.length];
            next?.focus?.();
          } else if (ev.key === 'ArrowLeft' || ev.key === 'ArrowUp') {
            ev.preventDefault();
            const prev = estateNodeEls[(nodeIdx - 1 + estateNodeEls.length) % estateNodeEls.length];
            prev?.focus?.();
          }
        });
        estateNodeEls.push(g);
        nodesG.appendChild(g);
      }
      svg.appendChild(nodesG);
      svg.appendChild(edgeLabelsG);

      stage.appendChild(svg);

      const provenance = createEl(doc, 'div', 'dm-estate-provenance');
      provenance.setAttribute('data-estate-provenance', 'true');
      const provParts = [
        'Independent repository revisions and watermarks (non-atomic estate projection)',
        `${validContracts.length} recorded cross-repo ${validContracts.length === 1 ? 'contract' : 'contracts'}`,
        `${attentionRequiredRepos} ${attentionRequiredRepos === 1 ? 'repo' : 'repos'} requiring attention`,
      ];
      if (!asm && repositories.length > HORIZON_ASSEMBLY_REPO_LIMIT) {
        provParts.push(`Assembly auto-discovery bounded at ${HORIZON_ASSEMBLY_REPO_LIMIT} repos (uninspected relations unknown)`);
      } else if (asm && asm.repository_scope_limited) {
        provParts.push(`Assembly scope bounded at ${asm.repository_limit || HORIZON_ASSEMBLY_REPO_LIMIT} repos`);
      }
      provenance.appendChild(createEl(doc, 'span', '', provParts.join(' · ')));
      stage.appendChild(provenance);

      const textAlt = createEl(doc, 'div', 'dm-sr-only');
      textAlt.setAttribute('data-estate-text-summary', 'true');
      textAlt.setAttribute('role', 'region');
      textAlt.setAttribute('aria-label', 'Estate graph text alternative');
      textAlt.appendChild(createEl(doc, 'p', '', `${validContracts.length} cross-repository contracts; ${estateTextItems.length} nodes: ${estateTextItems.join('; ')}`));
      stage.appendChild(textAlt);

      workspaceNode.appendChild(stage);
      return;
    }

    const scroll = createEl(doc, 'div', 'dm-scroll-view');
    const kpis = createEl(doc, 'section', 'dm-kpi-row');
    kpis.setAttribute('aria-label', 'Visible repository counts');
    const matching = (key) => visible.filter(({ observation }) => observation[key]).length;
    for (const [label, value] of [
      ['Visible rows', visible.length],
      ['With active work', matching('active')],
      ['With reported verification', matching('hasVerifiedOutcomes')],
      ['With reported attention', matching('attention')],
      ['Without live observation', visible.length - matching('live')],
    ]) {
      const cell = createEl(doc, 'div', 'dm-kpi-cell');
      cell.appendChild(createEl(doc, 'div', 'dm-kpi-val', value));
      cell.appendChild(createEl(doc, 'div', 'dm-kpi-lbl', label));
      kpis.appendChild(cell);
    }
    scroll.appendChild(kpis);

    const isList = state.horizonView === 'list';
    const entries = createEl(doc, 'section', isList ? 'dm-list-table' : 'dm-horizon-grid');
    entries.setAttribute('aria-label', isList ? 'Repository portfolio list' : 'Repository portfolio cards');
    const count = (value) => observationCount(value) ?? 'unknown';
    for (const { repo, displayName, observation } of visible) {
      const dims = observation.dims;
      const badge = postureMeta(observation.posture);
      const entry = createEl(doc, 'button', isList ? 'dm-horizon-list-row' : 'dm-horizon-card');
      entry.type = 'button';
      entry.setAttribute('data-horizon-repo', repo.id);
      entry.setAttribute('data-posture', observation.posture);
      entry.setAttribute('data-dim-activity', dims.activity);
      entry.setAttribute('data-dim-assurance', dims.assurance);
      entry.setAttribute('data-dim-attention', dims.attention);
      entry.setAttribute('data-dim-freshness', dims.freshness);
      entry.setAttribute('data-human-attention', String(observation.humanAttentionCount));
      const head = createEl(doc, 'div', 'dm-horizon-entry-head');
      head.appendChild(createEl(doc, 'span', 'dm-card-title', displayName));
      head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + badge.tone, badge.label));
      entry.appendChild(head);

      const dimRow = createEl(doc, 'div', 'dm-horizon-dims');
      for (const [key, lbl, val] of [
        ['activity', 'Activity', dims.activity],
        ['assurance', 'Evidence', dims.assurance],
        ['attention', 'Attention', dims.attention],
        ['freshness', 'Freshness', dims.freshness],
      ]) {
        const chip = createEl(doc, 'span', 'dm-dim-chip dm-dim-chip--' + dimTone(key, val), `${lbl}: ${val.replace('_', ' ')}`);
        chip.setAttribute('data-dim-chip', key);
        dimRow.appendChild(chip);
      }
      entry.appendChild(dimRow);

      const metrics = createEl(doc, 'div', 'dm-horizon-metrics');
      const verification = count(repo.tasks_verified_done);
      const attention = count(repo.attention_count);
      const attentionLabel = repo.attention_count_is_lower_bound === true && attention !== 'unknown'
        ? 'Reported attention at least ' + attention : 'Reported attention ' + attention;
      const humanLabel = observation.attentionRequired
        ? 'Attention required ' + observation.humanAttentionCount
        : 'Human attention ' + observation.humanAttentionCount;
      let delivery = verification === 'unknown'
        ? 'Recorded verification unknown'
        : 'Recorded verified ' + verification + ' of ' + count(repo.tasks_done) + ' done';
      if (observation.completionConflict) delivery = 'Reported completion counts conflict';
      for (const text of [
        delivery + ' · claimed-only ' + count(repo.tasks_claimed_done),
        'In progress ' + count(repo.tasks_in_progress) + ' · active leases ' + count(repo.tasks_active_leased),
        humanLabel + ' · ' + attentionLabel + ' · blocked ' + count(repo.tasks_blocked),
        'Source ' + (repo.freshness || 'unknown') + ' · stale leases ' + count(repo.tasks_stale_leased),
      ]) {
        metrics.appendChild(createEl(doc, 'span', '', text));
      }
      entry.appendChild(metrics);
      entry.addEventListener('click', () => openRepo(repo));
      entries.appendChild(entry);
    }
    scroll.appendChild(entries);
    workspaceNode.appendChild(scroll);
  }

  function renderPhaseGlyph(svg, cx, cy, pm) {
    const isLight = state.theme === 'light';
    if (pm.shape === 'circle_check') {
      svg.appendChild(createSvg(doc, 'circle', {
        cx, cy, r: 17,
        fill: isLight ? 'rgba(22, 163, 74, 0.14)' : 'rgba(34, 197, 94, 0.18)',
        stroke: isLight ? '#16a34a' : '#22c55e',
        'stroke-width': 2,
        'data-phase-shape': 'verified-circle',
      }));
      svg.appendChild(createSvg(doc, 'text', {
        x: cx, y: cy + 5, 'text-anchor': 'middle',
        fill: isLight ? '#15803d' : '#86efac', 'font-size': 14, 'font-weight': 700,
      }, '✓'));
      return;
    }
    if (pm.shape === 'hexagon_warn') {
      const r = 19;
      const pts = [];
      for (let i = 0; i < 6; i++) {
        const a = (Math.PI / 3) * i - Math.PI / 6;
        pts.push(`${(cx + r * Math.cos(a)).toFixed(1)},${(cy + r * Math.sin(a)).toFixed(1)}`);
      }
      svg.appendChild(createSvg(doc, 'polygon', {
        points: pts.join(' '),
        fill: isLight ? 'rgba(217, 119, 6, 0.14)' : 'rgba(245, 158, 11, 0.16)',
        stroke: isLight ? '#d97706' : '#f59e0b',
        'stroke-width': 2,
        'stroke-dasharray': '4 3',
        'data-phase-shape': 'claimed-hexagon',
      }));
      svg.appendChild(createSvg(doc, 'text', {
        x: cx, y: cy + 5, 'text-anchor': 'middle',
        fill: isLight ? '#b45309' : '#fcd34d', 'font-size': 14, 'font-weight': 700,
      }, '!'));
      return;
    }
    if (pm.shape === 'diamond_cross') {
      const r = 19;
      const pts = `${cx},${cy - r} ${cx + r},${cy} ${cx},${cy + r} ${cx - r},${cy}`;
      svg.appendChild(createSvg(doc, 'polygon', {
        points: pts,
        fill: isLight ? 'rgba(220, 38, 38, 0.14)' : 'rgba(239, 68, 68, 0.18)',
        stroke: isLight ? '#dc2626' : '#ef4444',
        'stroke-width': 2,
        'data-phase-shape': 'failed-diamond',
      }));
      svg.appendChild(createSvg(doc, 'text', {
        x: cx, y: cy + 4, 'text-anchor': 'middle',
        fill: isLight ? '#b91c1c' : '#fca5a5', 'font-size': 13, 'font-weight': 700,
      }, '✕'));
      return;
    }
    if (pm.shape === 'double_slate') {
      svg.appendChild(createSvg(doc, 'circle', {
        cx, cy, r: 17, fill: 'none', stroke: isLight ? '#b45309' : '#f59e0b',
        'stroke-width': 1.6, 'stroke-dasharray': '3 3', 'data-phase-shape': 'stale-ring',
      }));
      svg.appendChild(createSvg(doc, 'circle', {
        cx, cy, r: 10, fill: 'none', stroke: isLight ? '#71717a' : '#a1a1aa', 'stroke-width': 1.4,
      }));
      return;
    }
    if (pm.shape === 'double_active') {
      const ink = isLight ? '#09090b' : '#fafafa';
      svg.appendChild(createSvg(doc, 'circle', {
        cx, cy, r: 17, fill: isLight ? 'rgba(9,9,11,0.06)' : 'rgba(250,250,250,0.08)',
        stroke: ink, 'stroke-width': 2, 'data-phase-shape': 'inprogress-ring',
      }));
      svg.appendChild(createSvg(doc, 'circle', {
        cx, cy, r: 9, fill: 'none', stroke: ink, 'stroke-width': 1.5,
      }));
      return;
    }
    svg.appendChild(createSvg(doc, 'circle', {
      cx, cy, r: 16,
      fill: isLight ? '#ffffff' : '#111113',
      stroke: isLight ? '#71717a' : '#71717a',
      'stroke-width': 1.8,
      'data-phase-shape': 'open-hollow',
    }));
  }

  function renderEvolutionCanvasZoom1(workspaceNode) {
    const snap = state.snapshot;
    const current = currentSnapshotView();
    const wells = snap.gravity_wells || [];
    const attention = snap.attention || [];
    const isLight = state.theme === 'light';
    const listView = state.evolutionView === 'list';


    const stage = createEl(doc, 'div', 'dm-evo-stage' + (listView ? ' dm-evo-stage--list' : ''));


    const overlayTL = createEl(doc, 'div', 'dm-canvas-overlay-tl');
    const crumbs = createEl(doc, 'nav', 'dm-hud-pill-group');
    crumbs.setAttribute('aria-label', 'Semantic zoom levels');

    const z0 = createEl(doc, 'button', 'dm-crumb-btn', 'Horizon');
    z0.type = 'button';
    z0.setAttribute('data-zoom', '0');
    z0.addEventListener('click', () => setZoomLevel(0));
    crumbs.appendChild(z0);
    crumbs.appendChild(createEl(doc, 'span', 'dm-crumb-sep', '/'));

    const z1 = createEl(doc, 'button', 'dm-crumb-btn dm-crumb-btn--active', truncateText(snap.source.repository || 'Canvas', 28));
    z1.type = 'button';
    z1.setAttribute('data-zoom', '1');
    z1.setAttribute('data-evolution-focus', 'canvas-home');
    z1.setAttribute('aria-current', 'page');
    z1.addEventListener('click', () => setZoomLevel(1));
    crumbs.appendChild(z1);

    const targetWell = state.selectedWellId ? wells.find((w) => w.id === state.selectedWellId) : wells[0];
    if (targetWell) {
      crumbs.appendChild(createEl(doc, 'span', 'dm-crumb-sep', '/'));
      const z2 = createEl(doc, 'button', 'dm-crumb-btn', 'Deep Dive');
      z2.type = 'button';
      z2.setAttribute('data-zoom', '2');
      z2.addEventListener('click', () => openEvolutionWell(targetWell.id));
      crumbs.appendChild(z2);
    }
    overlayTL.appendChild(crumbs);


    const truthPills = createEl(doc, 'div', 'dm-hud-pill-group');
    const verified = observationCount(snap.summary.tasks_verified_done);
    if (verified > 0) {
      const label = current ? `✓ ${verified} Verified` : `${verified} verified in snapshot`;
      truthPills.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + (current ? 'emerald' : 'amber'), label));
    }
    if ((snap.summary.tasks_claimed_done || 0) > 0) {
      truthPills.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', `! ${snap.summary.tasks_claimed_done} Claimed-Only`));
    }
    if ((snap.summary.tasks_active_leased || 0) > 0) {
      truthPills.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', `${snap.summary.tasks_active_leased} Active Lease`));
    }
    if ((snap.summary.tasks_stale_leased || 0) > 0) {
      truthPills.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', `${snap.summary.tasks_stale_leased} Stale`));
    }
    if (truthPills.firstChild) overlayTL.appendChild(truthPills);
    stage.appendChild(overlayTL);


    const overlayTR = createEl(doc, 'div', 'dm-canvas-overlay-tr');
    if (snap.evolution_capsules) {
      const capsules = createEl(doc, 'button', 'dm-btn', 'Capsules');
      capsules.type = 'button';
      capsules.setAttribute('data-action', 'evolution-capsules');
      capsules.addEventListener('click', () => { state.evolutionView = 'capsules'; render('capsule-canvas'); });
      overlayTR.appendChild(capsules);
    }
    if (snap.prospective_delivery) {
      const deliveryBtn = createEl(doc, 'button', 'dm-btn', 'Delivery PR');
      deliveryBtn.type = 'button';
      deliveryBtn.setAttribute('data-action', 'evolution-delivery');
      deliveryBtn.addEventListener('click', () => { state.evolutionView = 'delivery'; render('view:delivery'); });
      overlayTR.appendChild(deliveryBtn);
    }
    if (snap.evolution_map || state.evolutionMapData || typeof options.fetchEvolutionMap === 'function') {
      const evoMapBtn = createEl(doc, 'button', 'dm-btn', 'Evolution Map');
      evoMapBtn.type = 'button';
      evoMapBtn.setAttribute('data-action', 'evolution-map');
      evoMapBtn.addEventListener('click', () => {
        state.evolutionView = 'map';
        render('view:map');
        if (typeof options.fetchEvolutionMap === 'function' && !state.evolutionMapData && !state.evolutionMapLoading) {
          refreshEvolutionMap();
        }
      });
      overlayTR.appendChild(evoMapBtn);
    }

    const views = createEl(doc, 'div', 'dm-zoom-controls');
    views.setAttribute('role', 'group');
    views.setAttribute('aria-label', 'Commitment view');
    for (const [view, label] of [['canvas', 'Canvas'], ['list', 'List']]) {
      const active = state.evolutionView === view || (view === 'canvas' && state.evolutionView === 'capsules' && !snap.evolution_capsules);
      const button = createEl(doc, 'button', 'dm-btn' + (active ? ' dm-btn--active' : ''), label);
      button.type = 'button';
      button.setAttribute('aria-pressed', String(active));
      button.setAttribute('data-evolution-focus', 'view:' + view);
      button.addEventListener('click', () => {
        state.evolutionView = view;
        render('view:' + view);
      });
      views.appendChild(button);
    }
    overlayTR.appendChild(views);

    if (attention.length > 0) {
      const humanCount = attention.filter((a) => a.requires_human_action).length;
      const attBtn = createEl(doc, 'button', 'dm-btn' + (state.attentionOpen ? ' dm-btn--active' : ''),
        humanCount > 0 ? `Attention (${attention.length} · ${humanCount} Human)` : `Attention (${attention.length})`);
      attBtn.type = 'button';
      attBtn.setAttribute('data-action', 'toggle-attention');
      attBtn.setAttribute('aria-expanded', String(state.attentionOpen));
      attBtn.addEventListener('click', () => { state.attentionOpen = !state.attentionOpen; renderWorkspaceOnly(); });
      overlayTR.appendChild(attBtn);
    }

    const zoomBox = createEl(doc, 'div', 'dm-zoom-controls');
    const zoomOutBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle dm-btn--icon', '−');
    zoomOutBtn.type = 'button';
    zoomOutBtn.setAttribute('data-canvas-zoom', 'out');
    zoomOutBtn.setAttribute('aria-label', 'Zoom out canvas');

    const zoomReadout = createEl(doc, 'span', 'dm-zoom-readout', Math.round(state.camZoom * 100) + '%');

    const zoomInBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle dm-btn--icon', '+');
    zoomInBtn.type = 'button';
    zoomInBtn.setAttribute('data-canvas-zoom', 'in');
    zoomInBtn.setAttribute('aria-label', 'Zoom in canvas');

    const fitBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle', 'Fit');
    fitBtn.type = 'button';
    fitBtn.setAttribute('data-canvas-zoom', 'fit');
    fitBtn.setAttribute('aria-label', 'Fit canvas to view');

    zoomBox.appendChild(zoomOutBtn);
    zoomBox.appendChild(zoomReadout);
    zoomBox.appendChild(zoomInBtn);
    zoomBox.appendChild(fitBtn);
    if (!listView) overlayTR.appendChild(zoomBox);
    stage.appendChild(overlayTR);


    if (state.attentionOpen && attention.length > 0) {
      const pop = createEl(doc, 'aside', 'dm-attention-popover');
      pop.setAttribute('aria-label', 'Actionable attention triage');

      const pHead = createEl(doc, 'div', 'dm-card-head');
      pHead.appendChild(createEl(doc, 'span', 'dm-panel-heading', `Actionable Attention (${attention.length})`));
      const closePop = createEl(doc, 'button', 'dm-btn dm-btn--icon', '✕');
      closePop.type = 'button';
      closePop.addEventListener('click', () => { state.attentionOpen = false; renderWorkspaceOnly(); });
      pHead.appendChild(closePop);
      pop.appendChild(pHead);

      const attentionStateOf = (a) => {
        const gs = String((a && a.governance_state) || '').toLowerCase().trim();
        if (['autonomous_remediation', 'evidence_pending', 'rejected_or_blocked', 'external_blocker', 'verified_completion'].includes(gs)) return gs;
        const cat = String((a && a.category) || '').toLowerCase().trim();
        if (cat === 'external_blocker' || cat === 'unavailable_source') return 'external_blocker';
        if (cat === 'failed_proof' || cat === 'blocked_chain') return 'rejected_or_blocked';
        if (cat === 'claimed_unverified_gap' || cat === 'unresolved_obligation') return 'evidence_pending';
        return 'autonomous_remediation';
      };
      const attentionStateBadge = (gs) => {
        switch (gs) {
          case 'rejected_or_blocked': return { label: 'Rejected / Blocked', tone: 'rose' };
          case 'external_blocker': return { label: 'External Blocker', tone: 'amber' };
          case 'evidence_pending': return { label: 'Evidence Pending', tone: 'sky' };
          case 'verified_completion': return { label: 'Verified Completion', tone: 'emerald' };
          default: return { label: 'Autonomous Remediation', tone: 'sky' };
        }
      };

      const fBar = createEl(doc, 'div', 'dm-subbar-group');
      const blockedCount = attention.filter((a) => attentionStateOf(a) === 'rejected_or_blocked').length;
      const extCount = attention.filter((a) => attentionStateOf(a) === 'external_blocker').length;
      const evCount = attention.filter((a) => attentionStateOf(a) === 'evidence_pending').length;
      const aCount = attention.filter((a) => attentionStateOf(a) === 'autonomous_remediation').length;
      for (const f of [
        { id: 'all', lbl: `All (${attention.length})` },
        { id: 'rejected_or_blocked', lbl: `Blocked (${blockedCount})` },
        { id: 'external_blocker', lbl: `External (${extCount})` },
        { id: 'evidence_pending', lbl: `Evidence (${evCount})` },
        { id: 'autonomous_remediation', lbl: `Autonomous (${aCount})` },
      ]) {
        const pill = createEl(doc, 'button', 'dm-pill-btn' + (state.attentionFilter === f.id ? ' dm-pill-btn--active' : ''), f.lbl);
        pill.type = 'button';
        pill.setAttribute('data-attention-filter', f.id);
        pill.addEventListener('click', () => { state.attentionFilter = f.id; renderWorkspaceOnly(); });
        fBar.appendChild(pill);
      }
      pop.appendChild(fBar);

      const visibleAtt = attention.filter((a) => {
        const gs = attentionStateOf(a);
        if (state.attentionFilter === 'human') return !!a.requires_human_action;
        if (state.attentionFilter === 'auto') return !a.requires_human_action && !!a.autonomous_repair_possible;
        if (state.attentionFilter !== 'all') return gs === state.attentionFilter;
        return true;
      });
      for (const a of visibleAtt) {
        const gs = attentionStateOf(a);
        const sb = attentionStateBadge(gs);
        const card = createEl(doc, 'button', 'dm-attention-card dm-attention-card--' + gs + ' ' + (a.requires_human_action ? 'dm-attention-card--human' : 'dm-attention-card--auto'));
        card.type = 'button';
        card.setAttribute('data-attention-id', a.id);
        card.setAttribute('data-governance-state', gs);
        const top = createEl(doc, 'div', 'dm-task-top');
        top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + sb.tone, sb.label));
        top.appendChild(createEl(doc, 'span', '', a.category));
        card.appendChild(top);
        card.appendChild(createEl(doc, 'div', 'dm-attention-title', a.title));
        if (a.explanation) card.appendChild(createEl(doc, 'div', 'dm-attention-desc', truncateText(a.explanation, 150)));
        card.addEventListener('click', () => {
          const matchWell = wells.find((w) => w.id === a.outcome_id || (w.task_ids || []).includes(a.outcome_id));
          if (matchWell) openEvolutionWell(matchWell.id);
          else openInspector('attention', a.title, a);
        });
        pop.appendChild(card);
      }
      stage.appendChild(pop);
    }


    if (wells.length === 0) {
      const emptyWrap = createEl(doc, 'div', 'dm-scroll-view');
      emptyWrap.style.paddingTop = '80px';
      emptyWrap.appendChild(renderEmpty(
        'No commitment gravity wells recorded yet',
        'This repository has no active tasks, commitments, or obligations in the observed snapshot. Select another repository or switch to Organization Horizon.'
      ));
      stage.appendChild(emptyWrap);
    } else if (listView) {
      const scroll = createEl(doc, 'div', 'dm-scroll-view');
      const list = createEl(doc, 'ul', 'dm-evolution-list');
      list.setAttribute('role', 'list');
      list.setAttribute('aria-label', 'Commitments');
      for (const well of wells.slice().sort((a, b) => String(a.title || a.id).localeCompare(String(b.title || b.id)) || String(a.id).localeCompare(String(b.id)))) {
        const row = createEl(doc, 'li');
        const button = createEl(doc, 'button', 'dm-record-item dm-record-button');
        button.type = 'button';
        button.setAttribute('data-well-id', well.id);
        button.setAttribute('data-evolution-focus', 'well:' + well.id);
        button.appendChild(createEl(doc, 'span', 'dm-task-title', well.title || well.id));
        const phase = phaseMeta(well, current);
        button.appendChild(createEl(doc, 'span', 'dm-agent-task', phase.label + ' · Custody: ' + (well.custody_state || 'unknown')));
        button.addEventListener('click', () => openEvolutionWell(well.id));
        row.appendChild(button);
        list.appendChild(row);
      }
      scroll.appendChild(list);
      stage.appendChild(scroll);
    } else {
      const cols = Math.min(5, Math.max(2, Math.ceil(Math.sqrt(wells.length * 1.45))));
      const rows = Math.ceil(wells.length / cols);
      const cellW = 300;
      const cellH = 216;
      const padX = 160;
      const padTop = 135;
      const padBottom = 110;
      const svgW = Math.max(1220, cols * cellW + padX);
      const svgH = Math.max(620, rows * cellH + padTop + padBottom);

      const svg = createSvg(doc, 'svg', {
        class: 'dm-evolution-svg',
        viewBox: `0 0 ${svgW} ${svgH}`,
        preserveAspectRatio: 'xMidYMid meet',
        role: 'group',
        'aria-label': 'Darkmatter Evolution Canvas showing commitment gravity wells, custody tethers, proof phases, and causal ribbons',
      });

      const viewport = createSvg(doc, 'g', {
        class: 'dm-evo-viewport',
        transform: `translate(${state.camPanX.toFixed(1)}, ${state.camPanY.toFixed(1)}) scale(${state.camZoom.toFixed(3)})`,
      });
      svg.appendChild(viewport);

      const applyTransform = () => {
        viewport.setAttribute('transform', `translate(${state.camPanX.toFixed(1)}, ${state.camPanY.toFixed(1)}) scale(${state.camZoom.toFixed(3)})`);
        zoomReadout.textContent = Math.round(state.camZoom * 100) + '%';
      };

      zoomInBtn.addEventListener('click', () => {
        state.camZoom = Math.min(2.4, Number((state.camZoom + 0.2).toFixed(2)));
        applyTransform();
      });
      zoomOutBtn.addEventListener('click', () => {
        state.camZoom = Math.max(0.5, Number((state.camZoom - 0.2).toFixed(2)));
        applyTransform();
      });
      fitBtn.addEventListener('click', () => {
        resetCamera();
        applyTransform();
      });


      let dragging = false;
      let startX = 0;
      let startY = 0;
      let origPanX = 0;
      let origPanY = 0;
      stage.addEventListener('mousedown', (ev) => {
        if (ev.button !== 0) return;
        const tgt = ev.target;
        if (tgt && tgt.tagName && ['BUTTON', 'INPUT', 'SELECT'].includes(String(tgt.tagName).toUpperCase())) return;
        dragging = true;
        startX = ev.clientX || 0;
        startY = ev.clientY || 0;
        origPanX = state.camPanX;
        origPanY = state.camPanY;
        stage.className = 'dm-evo-stage dm-evo-stage--panning';
      });
      stage.addEventListener('mousemove', (ev) => {
        if (!dragging) return;
        state.camPanX = origPanX + ((ev.clientX || 0) - startX);
        state.camPanY = origPanY + ((ev.clientY || 0) - startY);
        applyTransform();
      });
      const endDrag = () => {
        if (!dragging) return;
        dragging = false;
        stage.className = 'dm-evo-stage';
      };
      stage.addEventListener('mouseup', endDrag);
      stage.addEventListener('mouseleave', endDrag);
      stage.addEventListener('wheel', (ev) => {
        if (typeof ev.preventDefault === 'function') ev.preventDefault();
        const delta = (ev.deltaY || 0) > 0 ? -0.1 : 0.1;
        state.camZoom = Math.max(0.5, Math.min(2.4, Number((state.camZoom + delta).toFixed(2))));
        applyTransform();
      }, { passive: false });


      const sortedWells = wells.slice().sort((a, b) => stableHash(a.id) - stableHash(b.id));
      const wellPos = new Map();
      const totalGridW = (cols - 1) * cellW;
      const startGridX = (svgW - totalGridW) / 2;
      const totalGridH = (rows - 1) * cellH;
      const startGridY = Math.max(padTop, (svgH - totalGridH) / 2);

      sortedWells.forEach((w, idx) => {
        const col = idx % cols;
        const row = Math.floor(idx / cols);
        const h = stableHash(w.id);
        const jx = ((h % 19) - 9);
        const jy = (((h >> 5) % 15) - 7);
        const cx = startGridX + col * cellW + jx;
        const cy = startGridY + row * cellH + jy;
        wellPos.set(w.id, { cx, cy, well: w });
      });

      const taskToWell = new Map();
      for (const w of sortedWells) {
        taskToWell.set(w.id, w.id);
        for (const tid of (w.task_ids || [])) taskToWell.set(tid, w.id);
        for (const did of (w.decision_ids || [])) taskToWell.set(did, w.id);
      }


      const drawnEdges = new Set();
      const drawRecordedEdge = (fromId, toId, label) => {
        const wFrom = taskToWell.get(fromId);
        const wTo = taskToWell.get(toId);
        if (!wFrom || !wTo || wFrom === wTo) return;
        const key = `${wFrom}->${wTo}`;
        if (drawnEdges.has(key)) return;
        drawnEdges.add(key);
        const p1 = wellPos.get(wFrom);
        const p2 = wellPos.get(wTo);
        if (!p1 || !p2) return;
        const mx = (p1.cx + p2.cx) / 2;
        const my = (p1.cy + p2.cy) / 2 - 26;
        const path = createSvg(doc, 'path', {
          d: `M ${p1.cx} ${p1.cy} Q ${mx} ${my} ${p2.cx} ${p2.cy}`,
          class: 'dm-ribbon-recorded',
          'data-edge-kind': 'recorded',
        });
        path.appendChild(createSvg(doc, 'title', {}, `Recorded causality (${label}): ${wFrom} → ${wTo}`));
        viewport.appendChild(path);
      };
      for (const r of (snap.relations || [])) drawRecordedEdge(r.from_id, r.to_id, r.kind || 'relation');
      for (const t of (snap.tasks || [])) {
        for (const dep of (t.depends_on || [])) drawRecordedEdge(dep, t.id, 'depends_on');
      }


      if (state.showInferredEdges && sortedWells.length >= 2) {
        const byActor = new Map();
        for (const ev of snap.events) {
          if (state.scrubSeq !== null && Number(ev.seq || 0) > state.scrubSeq) continue;
          if (!ev.actor || !ev.task_id) continue;
          const wid = taskToWell.get(ev.task_id);
          if (!wid) continue;
          if (!byActor.has(ev.actor)) byActor.set(ev.actor, []);
          const list = byActor.get(ev.actor);
          if (!list.includes(wid)) list.push(wid);
        }
        let drewAny = false;
        for (const [actor, wids] of byActor.entries()) {
          for (let i = 0; i < wids.length - 1; i++) {
            const k = `${wids[i]}~${wids[i + 1]}`;
            if (drawnEdges.has(k) || drawnEdges.has(`${wids[i]}->${wids[i + 1]}`)) continue;
            drawnEdges.add(k);
            const p1 = wellPos.get(wids[i]);
            const p2 = wellPos.get(wids[i + 1]);
            if (!p1 || !p2) continue;
            const path = createSvg(doc, 'path', {
              d: `M ${p1.cx} ${p1.cy} Q ${(p1.cx + p2.cx) / 2} ${(p1.cy + p2.cy) / 2 + 32} ${p2.cx} ${p2.cy}`,
              class: 'dm-ribbon-inferred',
              'data-edge-kind': 'inferred',
            });
            path.appendChild(createSvg(doc, 'title', {}, `Inferred temporal proximity (shared actor ${actor}) · not recorded causality`));
            viewport.appendChild(path);
            drewAny = true;
          }
        }
        if (!drewAny && sortedWells.length >= 2) {
          const p1 = wellPos.get(sortedWells[0].id);
          const p2 = wellPos.get(sortedWells[1].id);
          if (p1 && p2) {
            const path = createSvg(doc, 'path', {
              d: `M ${p1.cx} ${p1.cy} Q ${(p1.cx + p2.cx) / 2} ${(p1.cy + p2.cy) / 2 + 32} ${p2.cx} ${p2.cy}`,
              class: 'dm-ribbon-inferred',
              'data-edge-kind': 'inferred',
            });
            path.appendChild(createSvg(doc, 'title', {}, 'Inferred temporal proximity · not recorded causality'));
            viewport.appendChild(path);
          }
        }
      }


      for (const w of sortedWells) {
        const pos = wellPos.get(w.id);
        if (!pos) continue;
        const { cx, cy } = pos;
        const mass = Math.min(20, (w.child_count || 0) * 2.5 + (w.decision_ids || []).length * 3 + (w.observation_ids || []).length * 2);
        const orbitR = 44 + mass * 0.55;
        const phase = phaseMeta(w, current);

        const g = createSvg(doc, 'g', {
          class: 'dm-evo-well',
          'data-well-id': w.id,
          'data-evolution-focus': 'well:' + w.id,
          'data-well-phase': isRecordedKnowledgeWell(w) ? 'unverified' : w.verification_phase,
          'data-well-custody': w.custody_state,
          role: 'button',
          tabindex: '0',
          'aria-label': `${w.title} · ${phase.label}, custody ${w.custody_state}`,
        });

        g.appendChild(createSvg(doc, 'circle', { cx, cy, r: orbitR, class: 'dm-well-orbit' }));


        if (w.custody_state && w.custody_state !== 'unclaimed') {
          const tx = cx + orbitR + 24;
          const ty = cy - orbitR * 0.52;
          const tetherCls = w.custody_state === 'active_lease'
            ? 'dm-tether-active'
            : (w.custody_state === 'stale_lease' ? 'dm-tether-stale' : 'dm-tether-retired');
          const tPath = createSvg(doc, 'path', {
            d: `M ${cx + 16} ${cy - 8} Q ${cx + orbitR * 0.8} ${cy - orbitR * 0.65} ${tx} ${ty}`,
            class: tetherCls,
            'data-custody-tether': w.custody_state,
          });
          tPath.appendChild(createSvg(doc, 'title', {}, w.custody_state === 'retired_custody' ? 'Retired custody (lease/worktree released · not integration proof)' : `Custody: ${w.custody_state}`));
          g.appendChild(tPath);

          const agentTag = (w.active_agent_ids && w.active_agent_ids[0])
            ? initialsOf(w.active_agent_ids[0])
            : (w.custody_state === 'stale_lease' ? 'ST' : 'RT');
          g.appendChild(createSvg(doc, 'circle', {
            cx: tx, cy: ty, r: 13,
            fill: isLight ? '#ffffff' : '#111113',
            stroke: w.custody_state === 'active_lease' ? (isLight ? '#16a34a' : '#22c55e') : (w.custody_state === 'stale_lease' ? (isLight ? '#d97706' : '#f59e0b') : '#71717a'),
            'stroke-width': 1.6,
          }));
          g.appendChild(createSvg(doc, 'text', {
            x: tx, y: ty + 4, 'text-anchor': 'middle', class: 'dm-svg-sub',
          }, agentTag));
        }


        const satellites = [
          ...(w.decision_ids || []).slice(0, 3).map((id) => ({ id, kind: 'decision' })),
          ...(w.observation_ids || []).slice(0, 3).map((id) => ({ id, kind: 'observation' })),
          ...(w.task_ids || []).slice(1, 5).map((id) => ({ id, kind: 'task' })),
        ];
        satellites.forEach((sat, sIdx) => {
          const angle = (Math.PI * 2 * sIdx) / Math.max(1, satellites.length) - Math.PI / 2;
          const sx = cx + orbitR * Math.cos(angle);
          const sy = cy + orbitR * Math.sin(angle);
          if (sat.kind === 'decision') {
            g.appendChild(createSvg(doc, 'polygon', {
              points: `${sx},${sy - 5} ${sx + 5},${sy} ${sx},${sy + 5} ${sx - 5},${sy}`,
              fill: isLight ? '#09090b' : '#fafafa',
            }));
          } else if (sat.kind === 'observation') {
            g.appendChild(createSvg(doc, 'circle', { cx: sx, cy: sy, r: 4, fill: isLight ? '#52525b' : '#a1a1aa' }));
          } else {
            g.appendChild(createSvg(doc, 'circle', { cx: sx, cy: sy, r: 3.5, fill: '#71717a' }));
          }
        });

        renderPhaseGlyph(g, cx, cy, phase);


        const labelText = truncateText(w.title || w.id, 26);
        const subText = `${phase.label} · ${w.custody_state.replace('_', ' ')}`;
        const plateW = 224;
        const plateH = 40;
        const plateY = cy + orbitR + 8;
        g.appendChild(createSvg(doc, 'rect', {
          x: cx - plateW / 2, y: plateY, width: plateW, height: plateH, rx: 6, class: 'dm-svg-label-plate',
        }));
        g.appendChild(createSvg(doc, 'text', { x: cx, y: plateY + 17, 'text-anchor': 'middle', class: 'dm-svg-label' }, labelText));
        g.appendChild(createSvg(doc, 'text', { x: cx, y: plateY + 33, 'text-anchor': 'middle', class: 'dm-svg-sub' }, truncateText(subText, 28)));

        g.addEventListener('click', () => openEvolutionWell(w.id));
        g.addEventListener('keydown', (event) => {
          if (event.key !== 'Enter' && event.key !== ' ') return;
          event.preventDefault();
          if (!event.repeat) openEvolutionWell(w.id);
        });
        viewport.appendChild(g);
      }

      stage.appendChild(svg);
    }

    workspaceNode.appendChild(stage);


    const seqs = snap.events.map((e) => Number(e.seq || 0)).filter((n) => n > 0);
    const minSeq = seqs.length ? Math.min(...seqs) : 0;
    const maxSeq = seqs.length ? Math.max(...seqs) : 0;
    const activeSeq = state.scrubSeq === null ? maxSeq : Math.max(minSeq, Math.min(maxSeq, state.scrubSeq));

    if (state.compareMode !== 'off' && seqs.length >= 2) {
      const baseSeq = state.compareMode === 'mid' ? Math.floor((minSeq + maxSeq) / 2) : minSeq;
      const inRange = snap.events.filter((e) => Number(e.seq || 0) > baseSeq && Number(e.seq || 0) <= activeSeq);
      const milestonesDelta = inRange.filter((e) => !e.tier || e.tier === 'milestone').length;
      const touchedTasks = new Set(inRange.map((e) => e.task_id).filter(Boolean)).size;
      const verEvents = inRange.filter((e) => String(e.kind || '').includes('verif') || String(e.kind || '').includes('proof') || String(e.kind || '').includes('done')).length;

      const cmp = createEl(doc, 'div', 'dm-compare-strip');
      cmp.setAttribute('data-compare-active', state.compareMode);
      cmp.appendChild(createEl(doc, 'span', 'dm-badge', 'Observed Window Delta'));
      cmp.appendChild(createEl(doc, 'span', '', `seq #${baseSeq} → #${activeSeq}`));
      cmp.appendChild(createEl(doc, 'span', '', `+${inRange.length} events`));
      cmp.appendChild(createEl(doc, 'span', '', `+${milestonesDelta} milestones`));
      cmp.appendChild(createEl(doc, 'span', '', `${touchedTasks} tasks touched`));
      cmp.appendChild(createEl(doc, 'span', '', `${verEvents} verification/completion events`));
      workspaceNode.appendChild(cmp);
    }


    const hud = createEl(doc, 'footer', 'dm-hud-bar');

    const hudLeft = createEl(doc, 'div', 'dm-hud-section');
    const wb = snap.window || { observed_events: snap.events.length, total_events: snap.summary.event_count || snap.events.length, bounded: false };
    const hasLowerBound = wb.total_events_is_lower_bound === true || snap.summary.event_count_is_lower_bound;
    const totalEvents = wb.total_events ?? snap.summary.event_count;
    const winText = hasLowerBound
      ? `Observed Window: ${wb.observed_events} displayed of at least ${totalEvents.toLocaleString()} events`
      : snap.event_coverage && snap.event_coverage.older_rows_unchecked === true
      ? `Observed Window: ${wb.observed_events} events displayed (Older history outside audit)`
      : wb.bounded
      ? `Observed Window: ${wb.observed_events} / ${(wb.total_events || 0).toLocaleString()} events (Bounded)`
      : `Observed Window: ${wb.observed_events} / ${wb.total_events || wb.observed_events} events`;
    hudLeft.appendChild(createEl(doc, 'span', 'dm-window-pill', winText));

    if (seqs.length >= 2) {
      const range = createEl(doc, 'input', 'dm-scrubber-range');
      range.type = 'range';
      range.min = String(minSeq);
      range.max = String(maxSeq);
      range.value = String(activeSeq);
      range.setAttribute('aria-label', 'Scrub Evolution Canvas sequence');
      range.addEventListener('input', (e) => {
        const val = Number(e.target.value);
        state.scrubSeq = val >= maxSeq ? null : val;
        renderWorkspaceOnly();
      });
      hudLeft.appendChild(range);
      hudLeft.appendChild(createEl(doc, 'span', 'dm-mono-id', '#' + activeSeq));

      const liveBtn = createEl(doc, 'button', 'dm-pill-btn' + (state.scrubSeq === null ? ' dm-pill-btn--active' : ''), observationTailLabel());
      liveBtn.type = 'button';
      liveBtn.addEventListener('click', () => { state.scrubSeq = null; renderWorkspaceOnly(); });
      hudLeft.appendChild(liveBtn);
    }
    hud.appendChild(hudLeft);

    const hudRight = createEl(doc, 'div', 'dm-hud-section');

    for (const cm of [{ id: 'off', lbl: 'Compare: Off' }, { id: 'mid', lbl: 'Mid' }, { id: 'start', lbl: 'Start' }]) {
      const btn = createEl(doc, 'button', 'dm-pill-btn' + (state.compareMode === cm.id ? ' dm-pill-btn--active' : ''), cm.lbl);
      btn.type = 'button';
      btn.setAttribute('data-compare', cm.id);
      btn.addEventListener('click', () => { state.compareMode = cm.id; renderWorkspaceOnly(); });
      hudRight.appendChild(btn);
    }

    const infBtn = createEl(doc, 'button', 'dm-pill-btn' + (state.showInferredEdges ? ' dm-pill-btn--active' : ''),
      state.showInferredEdges ? 'Inferred: ON' : 'Inferred: OFF');
    infBtn.type = 'button';
    infBtn.setAttribute('data-action', 'toggle-inferred');
    infBtn.setAttribute('aria-pressed', String(state.showInferredEdges));
    infBtn.title = 'Toggle dotted inferred temporal-proximity ribbons (not recorded causality)';
    infBtn.addEventListener('click', () => { state.showInferredEdges = !state.showInferredEdges; renderWorkspaceOnly(); });
    hudRight.appendChild(infBtn);

    const leg = createEl(doc, 'span', 'dm-legend-inline', '✓ Verified · ! Claimed-Only · ✕ Failed · ━ Recorded · ┈ Inferred');
    hudRight.appendChild(leg);
    hud.appendChild(hudRight);

    workspaceNode.appendChild(hud);
  }

  function provenanceButton(kind, title, record, origin = '') {
    const item = createEl(doc, 'button', 'dm-record-item dm-record-button');
    const key = 'record:' + kind + ':' + (record.id || record.event_id);
    item.type = 'button';
    item.setAttribute('data-evolution-focus', key);
    item.addEventListener('click', () => openInspector(kind, title, record, origin || key));
    return item;
  }

  function renderCommitmentDeepDiveZoom2(workspaceNode) {
    const snap = state.snapshot;
    const wells = snap.gravity_wells || [];
    const well = state.selectedWellId ? wells.find((w) => w.id === state.selectedWellId) : wells[0];

    const sub = createEl(doc, 'div', 'dm-subbar');
    const left = createEl(doc, 'div', 'dm-subbar-group');
    const backBtn = createEl(doc, 'button', 'dm-btn', '← Back to Canvas');
    backBtn.type = 'button';
    backBtn.addEventListener('click', returnToEvolutionCanvas);
    left.appendChild(backBtn);
    left.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Zoom 2 · Commitment Deep Dive'));
    sub.appendChild(left);

    if (well) {
      const right = createEl(doc, 'div', 'dm-subbar-group');
      const inspectBtn = createEl(doc, 'button', 'dm-btn', 'Inspect Provenance');
      inspectBtn.type = 'button';
      inspectBtn.setAttribute('data-evolution-focus', 'well-provenance');
      inspectBtn.addEventListener('click', () => openInspector('gravity_well', well.title || well.id, well, 'well-provenance'));
      right.appendChild(inspectBtn);
      sub.appendChild(right);
    }
    workspaceNode.appendChild(sub);

    const scroll = createEl(doc, 'div', 'dm-scroll-view');
    if (!well) {
      scroll.appendChild(renderEmpty(
        state.selectedWellId ? 'Selected commitment is no longer in this snapshot' : 'No commitment selected',
        'Return to the commitment view to inspect the available records.',
      ));
      workspaceNode.appendChild(scroll);
      return;
    }

    const wrap = createEl(doc, 'section', 'dm-deepdive');
    wrap.setAttribute('aria-label', 'Commitment deep dive');

    const hero = createEl(doc, 'div', 'dm-deepdive-hero');
    const pm = phaseMeta(well, currentSnapshotView());
    const badgeRow = createEl(doc, 'div', 'dm-subbar-group');
    badgeRow.appendChild(createEl(doc, 'span', 'dm-badge', well.kind || 'commitment'));
    badgeRow.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + pm.tone, pm.label));
    badgeRow.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + statusTone(well.custody_state), 'custody: ' + well.custody_state));
    hero.appendChild(badgeRow);

    const title = createEl(doc, 'h1', 'dm-page-title', well.title || well.id);
    title.setAttribute('tabindex', '-1');
    title.setAttribute('data-evolution-focus', 'deep-dive-title');
    hero.appendChild(title);
    hero.appendChild(createAgeLabel(doc, 'div', 'dm-mono-id', well.updated_at,
      `ID: ${well.id} · Recorded Edges: ${well.recorded_edge_count || 0} · Children: ${well.child_count || 0} · Updated: `));
    hero.appendChild(createEl(doc, 'div', 'dm-epistemic-note', 'Epistemic Boundary: Verification phase reflects recorded proof execution · it is NOT publication/merge status. Retired custody reflects lease/worktree release · it is NOT integration proof.'));
    wrap.appendChild(hero);

    const grid = createEl(doc, 'div', 'dm-deepdive-grid');
    const linkedTaskIds = new Set([well.id, ...(well.task_ids || [])]);


    const taskPanel = createEl(doc, 'div', 'dm-panel');
    const linkedTasks = (snap.tasks || []).filter((t) => linkedTaskIds.has(t.id));
    taskPanel.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Tasks & Recorded Dependencies (${linkedTasks.length})`));
    if (linkedTasks.length === 0) {
      taskPanel.appendChild(createEl(doc, 'div', 'dm-agent-task', 'No tasks directly bound to this gravity well.'));
    } else {
      for (const t of linkedTasks) {
        const item = provenanceButton('task', t.title || t.id, t);
        item.appendChild(createEl(doc, 'span', 'dm-task-title', t.title));
        const tags = createEl(doc, 'span', 'dm-task-tags');
        tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + statusTone(t.status), t.status));
        const verification = proofBadge(t.verification_state || 'unverified');
        tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + verification.tone, verification.label));
        if (t.lease_state && t.lease_state !== 'none') {
          tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + statusTone(t.lease_state), 'lease: ' + t.lease_state));
        }
        item.appendChild(tags);
        if (t.depends_on && t.depends_on.length > 0) {
          item.appendChild(createEl(doc, 'span', 'dm-mono-id', 'depends_on: ' + t.depends_on.join(', ')));
        }
        taskPanel.appendChild(item);
      }
    }
    grid.appendChild(taskPanel);


    const wsPanel = createEl(doc, 'div', 'dm-panel');
    const wsSet = new Set(well.workspace_ids || []);
    const linkedWs = (snap.workspaces || []).filter((w) => wsSet.has(w.id) || linkedTaskIds.has(w.task_id));
    wsPanel.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Parallel Workspaces & Custody (${linkedWs.length})`));
    if (linkedWs.length === 0) {
      wsPanel.appendChild(createEl(doc, 'div', 'dm-agent-task', 'No workspace authoring bindings recorded for this well.'));
    } else {
      for (const w of linkedWs) {
        const item = provenanceButton('workspace', workspaceTitle(w), w);
        item.appendChild(createEl(doc, 'span', 'dm-agent-name', workspaceTitle(w)));
        const actor = w.owner || w.release_actor;
        item.appendChild(createEl(doc, 'span', 'dm-agent-task', [actor, workspaceCustodyLabel(w)].filter(Boolean).join(' · ')));
        wsPanel.appendChild(item);
      }
    }
    grid.appendChild(wsPanel);


    const knPanel = createEl(doc, 'div', 'dm-panel');
    const knSet = new Set([well.id, ...(well.decision_ids || []), ...(well.observation_ids || [])]);
    const linkedKn = (snap.knowledge || []).filter((k) => knSet.has(k.id));
    knPanel.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Decisions & Observations (${linkedKn.length})`));
    if (linkedKn.length === 0) {
      knPanel.appendChild(createEl(doc, 'div', 'dm-agent-task', 'No recorded decisions or observations linked directly via relation edges.'));
    } else {
      for (const k of linkedKn) {
        const item = provenanceButton(k.kind || 'knowledge', k.title || k.id, k);
        item.appendChild(createEl(doc, 'span', 'dm-agent-name', `[${k.kind}] ${k.title || k.id}`));
        if (k.content) item.appendChild(createEl(doc, 'span', 'dm-agent-task', truncateText(k.content, 160)));
        knPanel.appendChild(item);
      }
    }
    grid.appendChild(knPanel);


    const prPanel = createEl(doc, 'div', 'dm-panel');
    const prSet = new Set(well.proof_ids || []);
    const linkedProofs = (snap.proofs || []).filter((p) => prSet.has(p.id) || linkedTaskIds.has(p.target_ref));
    prPanel.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Verification Proof Artifacts (${linkedProofs.length})`));
    if (linkedProofs.length === 0) {
      prPanel.appendChild(createEl(doc, 'div', 'dm-agent-task', 'No verification proof artifacts bound to this commitment yet.'));
    } else {
      for (const p of linkedProofs) {
        const item = provenanceButton('proof', p.summary || p.id, p);
        const top = createEl(doc, 'span', 'dm-task-top');
        top.appendChild(recordedEvidenceBadge(evidenceDescription(p)));
        top.appendChild(createEl(doc, 'span', '', p.assurance_class || p.kind));
        item.appendChild(top);
        item.appendChild(createEl(doc, 'span', 'dm-agent-task', p.summary || p.id));
        if (p.candidate_sha) item.appendChild(createEl(doc, 'span', 'dm-mono-id', 'candidate_sha: ' + p.candidate_sha));
        const unbound = describeUnboundProof(p);
        if (unbound) item.appendChild(createEl(doc, 'span', 'dm-mono-id', unbound));
        prPanel.appendChild(item);
      }
    }
    grid.appendChild(prPanel);

    wrap.appendChild(grid);
    scroll.appendChild(wrap);
    workspaceNode.appendChild(scroll);
  }




  function cockpitToneForState(raw) {
    const s = String(raw || '').toLowerCase();
    if (s === 'ready' || s === 'published' || s === 'verified' || s === 'passed' || s === 'current' || s === 'active_lease' || s === 'satisfied') {
      return 'emerald';
    }
    if (s === 'failed' || s === 'validation_failed' || s === 'critical' || s === 'conflicted') {
      return 'rose';
    }
    if (s === 'blocked' || s === 'stale' || s === 'stale_check' || s === 'missing' || s === 'missing_evidence' || s === 'stale_lease' || s === 'claimed_unverified' || s === 'incomplete' || s === 'high') {
      return 'amber';
    }
    if (s === 'in_progress' || s === 'partial' || s === 'planned' || s === 'pending' || s === 'running' || s === 'observed') {
      return 'sky';
    }
    return 'neutral';
  }

  function deriveClientCockpitOverview(snap) {
    const src = snap.source || {};
    const observedHead = src.head_commit || src.head_sha || '';
    const baseRef = src.fixture_baseline?.ref || '';
    const baseSHA = src.fixture_baseline?.commit || '';
    const tasks = Array.isArray(snap.tasks) ? snap.tasks : [];
    const agents = Array.isArray(snap.agents) ? snap.agents : [];
    const workspaces = Array.isArray(snap.workspaces) ? snap.workspaces : [];
    const proofs = Array.isArray(snap.proofs) ? snap.proofs : [];
    const knowledge = Array.isArray(snap.knowledge) ? snap.knowledge : [];
    const events = Array.isArray(snap.events) ? snap.events : [];

    const tasksById = new Map(tasks.map((t) => [t.id, t]));
    const wsByOwner = new Map();
    for (const w of workspaces) {
      if (w.owner && !wsByOwner.has(w.owner)) wsByOwner.set(w.owner, w);
    }
    const verifiedProofIds = new Set();
    const requiredChecks = [];
    const plannedChecks = [];
    const runningOutcomes = [];
    const staleChecks = [];
    const missingChecks = [];

    for (const p of proofs) {
      const st = String(p.status || 'unknown').toLowerCase();
      const candMismatch = Boolean(observedHead && p.candidate_sha && !observedHead.toLowerCase().startsWith(p.candidate_sha.toLowerCase()) && !p.candidate_sha.toLowerCase().startsWith(observedHead.toLowerCase()));
      const isStale = st === 'stale' || candMismatch || p.applicability === 'historical_stale_head' || p.candidate_applicability === 'unknown';
      const effStatus = isStale ? (p.candidate_applicability === 'unknown' ? 'unverified' : 'stale') : st;
      const check = {
        check_id: p.id,
        name: p.summary || p.id,
        kind: p.kind || 'unknown',
        category: p.kind === 'task_verification' || p.kind === 'approval' ? 'required' : (effStatus === 'pending' ? 'planned' : 'observed'),
        status: effStatus,
        freshness: isStale ? 'stale' : (effStatus === 'verified' || effStatus === 'failed' || effStatus === 'pending' ? 'current' : 'unknown'),
        applicability: p.applicability || (isStale ? 'historical_stale_head' : (effStatus === 'verified' ? 'current_verified' : effStatus)),
        target_ref: p.target_ref || '',
        candidate_sha: p.candidate_sha || '',
        observed_head_sha: observedHead,
        assurance_class: p.assurance_class || '',
        summary: p.summary || '',
        recorded_at: p.recorded_at || '',
        provenance_ref: 'proof:' + p.id,
      };
      if (effStatus === 'verified' && !isStale) verifiedProofIds.add(p.id);
      if (isStale) staleChecks.push(check);
      if (effStatus === 'pending' || effStatus === 'running') plannedChecks.push(check);
      if (p.kind === 'task_verification' || p.kind === 'proof_event' || p.kind === 'approval') requiredChecks.push(check);
      runningOutcomes.push(check);
    }

    const obligations = [];
    const decisions = [];
    for (const k of knowledge) {
      if (k.kind === 'obligation') {
        const reqs = Array.isArray(k.required_proofs) ? k.required_proofs : [];
        const missing = reqs.filter((id) => !verifiedProofIds.has(id));
        const satisfied = reqs.filter((id) => verifiedProofIds.has(id));
        for (const mid of missing) {
          missingChecks.push({
            check_id: mid,
            required_by_id: k.id,
            required_by_kind: 'obligation',
            reason: 'Required proof "' + mid + '" for obligation "' + k.id + '" has no current verified receipt.',
            provenance_ref: 'obligation:' + k.id,
          });
        }
        obligations.push({
          id: k.id,
          title: k.title,
          status: k.status || 'unknown',
          intent_ref: k.provenance || '',
          required_proofs_declared: Array.isArray(k.required_proofs),
          required_proofs: reqs,
          satisfied_proofs: satisfied,
          missing_proofs: missing,
          state: missing.length > 0 ? 'missing_evidence' : (String(k.status || '').toLowerCase() === 'open' ? 'planned' : 'observed'),
          updated_at: k.updated_at || '',
          provenance_ref: 'obligation:' + k.id,
        });
      } else if (k.kind === 'decision') {
        const stLow = String(k.status || '').toLowerCase();
        decisions.push({
          id: k.id,
          title: k.title,
          status: k.status || 'unknown',
          requires_human_action: stLow === 'open' || stLow === 'pending' || stLow === 'proposed',
          updated_at: k.updated_at || '',
          provenance_ref: 'decision:' + k.id,
        });
      }
    }

    const requests = tasks.map((t) => ({
      id: t.id,
      kind: 'task',
      title: t.title,
      intent_anchor: t.intent_anchor || '',
      state: t.status === 'blocked' ? 'blocked' : (t.status === 'done' || t.status === 'closed' ? (t.verification_state === 'verified' ? 'verified' : 'claimed_unverified') : (t.status === 'in_progress' ? 'in_progress' : 'planned')),
      priority: t.priority || 'medium',
      component: t.component || '',
      assigned_agent: t.assigned_to || t.owner || '',
      task_ids: [t.id],
      blocked_by_ids: Array.isArray(t.depends_on) ? t.depends_on : [],
      obligation_ids: [],
      proof_ids: proofs.filter((p) => p.target_ref === t.id).map((p) => p.id),
      updated_at: t.updated_at || '',
      provenance_ref: 'task:' + t.id,
    }));

    const deliveries = agents.map((a) => {
      const ws = wsByOwner.get(a.agent_id) || null;
      const tid = a.current_task_id || (ws && ws.status !== 'retired' ? ws.task_id : '') || '';
      const task = tid ? tasksById.get(tid) : null;
      const objective = (a.current_task_title || (task ? task.title : '') || '').trim();
      const recorded = objective !== '';
      return {
        agent_id: a.agent_id,
        status: a.status || 'unknown',
        trust_level: a.trust_level || '',
        last_seen_at: a.last_seen_at || '',
        workspace_id: ws?.id || '',
        branch: a.workspace_branch || ws?.branch || '',
        workspace_status: ws?.status || '',
        custody_state: ws?.custody_state || (ws?.status === 'active' ? 'active_lease' : (ws?.status === 'retired' ? 'retired_custody' : 'unknown')),
        lease_expires_at: a.lease_expires_at || ws?.lease_expires_at || '',
        recorded_objective_state: recorded ? 'recorded' : 'unknown',
        current_task_id: tid,
        current_objective: recorded ? objective : 'unknown',
        intent_anchor: task?.intent_anchor || '',
        prospective_pr_scope: {
          branch: a.workspace_branch || ws?.branch || '',
          target_base: baseRef,
          task_ids: tid ? [tid] : [],
          components: task?.component ? [task.component] : [],
          obligation_ids: [],
          scope_state: recorded ? 'observed' : 'unknown',
        },
        delivery_phase: task ? (task.status === 'blocked' ? 'blocked' : (task.status === 'done' ? (task.verification_state === 'verified' ? 'ready' : 'blocked') : 'partial')) : 'unknown',
        blocker_count: 0,
        evidence_refs: [],
        provenance_ref: 'agent:' + a.agent_id,
      };
    });

    const failedChecks = requiredChecks.filter((c) => c.status === 'failed');
    const blockers = [];
    for (const fc of failedChecks) {
      blockers.push({
        blocker_id: 'client:failed:' + fc.check_id,
        kind: 'failed_validation',
        severity: 'critical',
        requires_human_action: false,
        autonomous_repair_possible: true,
        title: 'Failed check: ' + fc.name,
        detail: fc.summary || 'Validation check failed.',
        subject_id: fc.target_ref,
        provenance_refs: [fc.provenance_ref],
      });
    }
    for (const sc of staleChecks) {
      blockers.push({
        blocker_id: 'client:stale:' + sc.check_id,
        kind: 'stale_check',
        severity: 'high',
        requires_human_action: false,
        autonomous_repair_possible: true,
        title: 'Stale or unbound check: ' + sc.name,
        detail: 'Applicability: ' + sc.applicability,
        subject_id: sc.target_ref,
        provenance_refs: [sc.provenance_ref],
      });
    }
    for (const mc of missingChecks) {
      blockers.push({
        blocker_id: 'client:missing:' + mc.check_id,
        kind: 'missing_check',
        severity: 'high',
        requires_human_action: false,
        autonomous_repair_possible: true,
        title: 'Missing required proof: ' + mc.check_id,
        detail: mc.reason,
        subject_id: mc.required_by_id,
        provenance_refs: [mc.provenance_ref],
      });
    }

    const verdict = failedChecks.length > 0 ? 'failed' : (staleChecks.length > 0 ? 'stale' : (blockers.length > 0 ? 'blocked' : 'unknown'));
    return {
      schema_version: COCKPIT_OVERVIEW_SCHEMA_VERSION,
      generated_at: snap.generated_at || '',
      read_only: true,
      observation: {
        mode: src.mode || 'disconnected',
        repository: src.repository || 'unconnected',
        checkout_id: src.checkout_id || '',
        branch: src.branch || '',
        observed_head_sha: observedHead,
        base_ref: baseRef,
        base_sha: baseSHA,
        watermark: src.watermark || '0',
        observed_at: snap.generated_at || '',
        freshness: src.freshness || 'disconnected',
        replayed: src.replayed === true,
        notice: src.notice || '',
      },
      summary: {
        accepted_objectives_total: requests.length,
        remaining_obligations: obligations.filter((o) => o.status === 'open' || o.missing_proofs.length > 0).length,
        blocked_items: requests.filter((r) => r.state === 'blocked').length,
        active_agents: deliveries.filter((d) => d.status === 'active').length,
        unknown_objective_agents: deliveries.filter((d) => d.recorded_objective_state === 'unknown').length,
        conflicted_ownership_count: 0,
        required_checks_total: requiredChecks.length,
        verified_checks: requiredChecks.filter((c) => c.status === 'verified').length,
        failed_checks: failedChecks.length,
        stale_checks: staleChecks.length,
        missing_checks: missingChecks.length,
        pr_ready_count: 0,
        pr_blocked_count: blockers.length > 0 ? deliveries.length : 0,
        pr_unknown_count: blockers.length === 0 ? deliveries.length : 0,
        pr_published_count: 0,
        recent_verified_outcomes: verifiedProofIds.size,
      },
      objectives_panel: {
        requests,
        obligations,
        decisions,
        recent_verified_outcomes: proofs.filter((p) => verifiedProofIds.has(p.id) && p.kind !== 'approval').map((p) => ({
          id: p.id,
          title: p.summary || p.id,
          target_ref: p.target_ref || '',
          candidate_sha: p.candidate_sha || '',
          assurance_class: p.assurance_class || '',
          recorded_at: p.recorded_at || '',
          provenance_ref: 'proof:' + p.id,
        })),
      },
      agents_panel: { deliveries },
      change_rollup_panel: {
        diff_summary: {
          availability: 'unavailable',
          observed_files: [],
          observed_commits: [],
          notice: 'File and line diff statistics are unavailable from database-only snapshot observations.',
        },
        conflicted_ownership: [],
        outstanding_scope: [],
        unclassified_event_ids: [],
        unclassified_proof_ids: [],
      },
      validation_pipeline_panel: {
        evidence_freshness: {
          overall_state: failedChecks.length > 0 ? 'failed' : (staleChecks.length > 0 ? 'stale' : (missingChecks.length > 0 ? 'incomplete' : 'unknown')),
          observed_head_sha: observedHead,
          snapshot_freshness: src.freshness || 'disconnected',
          snapshot_age_basis: snap.generated_at || '',
          verified_count: requiredChecks.filter((c) => c.status === 'verified').length,
          failed_count: failedChecks.length,
          stale_count: staleChecks.length,
          missing_count: missingChecks.length,
          pending_count: plannedChecks.length,
        },
        required_checks: requiredChecks,
        planned_checks: plannedChecks,
        running_outcomes: runningOutcomes,
        missing_checks: missingChecks,
        stale_checks: staleChecks,
      },
      pr_readiness_panel: {
        verdict,
        governed_verdict_source: 'unrecorded',
        governed_verdict_raw: 'unrecorded',
        publication_status: blockers.length > 0 ? 'blocked' : 'unknown',
        recorded_head: { branch: src.branch || '', head_sha: observedHead, base_ref: baseRef, base_sha: baseSHA },
        blockers,
        candidates: deliveries.map((d) => ({
          candidate_id: 'cand:' + d.agent_id,
          agent_id: d.agent_id,
          branch: d.branch,
          workspace_id: d.workspace_id,
          task_id: d.current_task_id,
          objective: d.current_objective,
          objective_state: d.recorded_objective_state,
          delivery_state: d.delivery_phase,
          verdict: d.delivery_phase === 'ready' ? 'ready' : (d.delivery_phase === 'unknown' ? 'unknown' : 'blocked'),
          publication_status: d.delivery_phase === 'unknown' ? 'unknown' : 'not_published',
          head_sha: observedHead,
          base_ref: baseRef,
          base_sha: baseSHA,
          required_check_count: 0,
          verified_check_count: 0,
          failed_check_count: 0,
          stale_check_count: 0,
          missing_check_count: 0,
          blockers: [],
          provenance_refs: [d.provenance_ref],
        })),
      },
      timeline: events.slice(0, 20).map((e) => ({
        event_id: e.event_id,
        seq: e.seq,
        ts: e.ts,
        stream: e.stream,
        kind: e.kind,
        tier: e.tier,
        actor: e.actor,
        task_id: e.task_id,
        summary: e.summary,
      })),
      unknowns: [],
    };
  }

  function renderCockpitLens(workspaceNode) {
    const ov = state.cockpitData || state.snapshot.cockpit_overview || deriveClientCockpitOverview(state.snapshot);
    const obs = ov.observation || {};
    const sum = ov.summary || {};
    const objPanel = ov.objectives_panel || {};
    const agPanel = ov.agents_panel || {};
    const chgPanel = ov.change_rollup_panel || {};
    const valPanel = ov.validation_pipeline_panel || {};
    const prPanel = ov.pr_readiness_panel || {};

    const scroll = createEl(doc, 'div', 'dm-workspace-scroll dm-cockpit-scroll');
    scroll.setAttribute('data-cockpit-overview', COCKPIT_OVERVIEW_SCHEMA_VERSION);
    scroll.setAttribute('data-read-only', 'true');

    const matchesCockpitText = (...fields) => {
      const q = (state.cockpitSearch || state.search || '').trim().toLowerCase();
      if (!q) return true;
      return fields.some((f) => String(f || '').toLowerCase().includes(q));
    };
    const matchesCockpitState = (st) => {
      if (state.cockpitStateFilter === 'all') return true;
      const low = String(st || '').toLowerCase();
      if (state.cockpitStateFilter === 'failed') return low.includes('fail');
      if (state.cockpitStateFilter === 'stale') return low.includes('stale');
      if (state.cockpitStateFilter === 'missing') return low.includes('missing') || low === 'claimed_unverified';
      return low === state.cockpitStateFilter;
    };
    const matchesCockpitAgent = (agentId) => {
      if (state.cockpitAgentFilter === 'all') return true;
      return String(agentId || '') === state.cockpitAgentFilter;
    };


    const hero = createEl(doc, 'section', 'dm-cockpit-hero');
    hero.setAttribute('data-cockpit-header', 'true');

    const heroTop = createEl(doc, 'div', 'dm-cockpit-hero-top');
    const titleWrap = createEl(doc, 'div', 'dm-cockpit-title-wrap');
    titleWrap.appendChild(createEl(doc, 'h1', 'dm-page-title', 'Cockpit Overview'));
    titleWrap.appendChild(createEl(doc, 'div', 'dm-cockpit-subtitle', 'What is each agent delivering, what validation will it undergo, and what is preventing its PR from being ready?'));
    heroTop.appendChild(titleWrap);

    const badgeRow = createEl(doc, 'div', 'dm-cockpit-badges');
    const roBadge = createEl(doc, 'span', 'dm-badge dm-badge--neutral', 'Read-Only');
    roBadge.setAttribute('data-cockpit-readonly', 'true');
    badgeRow.appendChild(roBadge);

    const verdictBadge = createEl(doc, 'span', 'dm-badge dm-badge--' + cockpitToneForState(prPanel.verdict), 'PR Verdict: ' + (prPanel.verdict || 'unknown'));
    verdictBadge.setAttribute('data-cockpit-verdict', prPanel.verdict || 'unknown');
    badgeRow.appendChild(verdictBadge);

    const pubBadge = createEl(doc, 'span', 'dm-badge dm-badge--' + cockpitToneForState(prPanel.publication_status), 'Publication: ' + (prPanel.publication_status || 'unknown'));
    pubBadge.setAttribute('data-cockpit-publication', prPanel.publication_status || 'unknown');
    badgeRow.appendChild(pubBadge);

    const freshBadge = createEl(doc, 'span', 'dm-badge dm-badge--' + cockpitToneForState(obs.freshness === 'live' ? 'current' : obs.freshness), 'Source: ' + (obs.freshness || 'unknown'));
    badgeRow.appendChild(freshBadge);

    if (obs.observed_at) {
      badgeRow.appendChild(createAgeLabel(doc, 'span', 'dm-badge dm-badge--neutral', obs.observed_at, 'Observed '));
    }
    heroTop.appendChild(badgeRow);
    hero.appendChild(heroTop);


    const recHead = prPanel.recorded_head || {};
    const gitBar = createEl(doc, 'div', 'dm-cockpit-gitbar');
    gitBar.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Repo: ' + (obs.repository || 'unconnected')));
    gitBar.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Branch: ' + (recHead.branch || obs.branch || 'unknown')));
    gitBar.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Head: ' + ((recHead.head_sha || obs.observed_head_sha || 'unknown').slice(0, 12))));
    gitBar.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Base: ' + (recHead.base_ref || obs.base_ref || 'unknown') + (recHead.base_sha ? ' @ ' + recHead.base_sha.slice(0, 12) : '')));
    gitBar.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Verdict Source: ' + (prPanel.governed_verdict_source || 'unrecorded') + ' (' + (prPanel.governed_verdict_raw || 'unrecorded') + ')'));
    if (recHead.receipt_id) {
      gitBar.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Receipt: ' + recHead.receipt_id));
    }
    hero.appendChild(gitBar);


    const kpiRow = createEl(doc, 'div', 'dm-cockpit-kpis');
    const addKpi = (label, value, sub, tone) => {
      const card = createEl(doc, 'div', 'dm-cockpit-kpi dm-cockpit-kpi--' + (tone || 'neutral'));
      card.appendChild(createEl(doc, 'div', 'dm-cockpit-kpi-label', label));
      card.appendChild(createEl(doc, 'div', 'dm-cockpit-kpi-val', String(value)));
      if (sub) card.appendChild(createEl(doc, 'div', 'dm-cockpit-kpi-sub', sub));
      kpiRow.appendChild(card);
    };
    addKpi('Objectives', sum.accepted_objectives_total ?? 0, (sum.remaining_obligations ?? 0) + ' open obligations, ' + (sum.blocked_items ?? 0) + ' blocked', (sum.blocked_items ?? 0) > 0 ? 'amber' : 'neutral');
    addKpi('Active Agents', sum.active_agents ?? 0, (sum.unknown_objective_agents ?? 0) + ' unknown objective', (sum.unknown_objective_agents ?? 0) > 0 ? 'amber' : 'sky');
    addKpi('Ownership Conflicts', sum.conflicted_ownership_count ?? 0, 'Active multi-agent or lease fence', (sum.conflicted_ownership_count ?? 0) > 0 ? 'rose' : 'emerald');
    addKpi('Validation Checks', (sum.verified_checks ?? 0) + ' verified', (sum.failed_checks ?? 0) + ' failed, ' + (sum.stale_checks ?? 0) + ' stale, ' + (sum.missing_checks ?? 0) + ' missing', (sum.failed_checks ?? 0) > 0 ? 'rose' : ((sum.stale_checks ?? 0) + (sum.missing_checks ?? 0) > 0 ? 'amber' : 'emerald'));
    addKpi('PR Readiness', (sum.pr_ready_count ?? 0) + ' ready', (sum.pr_blocked_count ?? 0) + ' blocked, ' + (sum.pr_published_count ?? 0) + ' published, ' + (sum.pr_unknown_count ?? 0) + ' unknown', cockpitToneForState(prPanel.verdict));
    hero.appendChild(kpiRow);


    const filterBar = createEl(doc, 'div', 'dm-cockpit-filters');
    const searchInput = createEl(doc, 'input', 'dm-input dm-cockpit-search');
    searchInput.type = 'search';
    searchInput.placeholder = 'Filter objectives, agents, branches, checks, blockers...';
    searchInput.value = state.cockpitSearch;
    searchInput.setAttribute('aria-label', 'Filter cockpit overview');
    searchInput.setAttribute('data-observation-filter', 'cockpit-search');
    searchInput.addEventListener('input', (e) => {
      state.cockpitSearch = String(e.target.value || '');
      renderWorkspaceOnly();
    });
    filterBar.appendChild(searchInput);

    const stateFilters = ['all', 'blocked', 'failed', 'stale', 'missing', 'unknown', 'ready', 'published'];
    const pillGroup = createEl(doc, 'div', 'dm-cockpit-pills');
    for (const sf of stateFilters) {
      const btn = createEl(doc, 'button', 'dm-chip' + (state.cockpitStateFilter === sf ? ' is-active' : ''), sf);
      btn.type = 'button';
      btn.setAttribute('data-cockpit-state-filter', sf);
      btn.addEventListener('click', () => {
        state.cockpitStateFilter = sf;
        renderWorkspaceOnly();
      });
      pillGroup.appendChild(btn);
    }
    filterBar.appendChild(pillGroup);

    const agentSelect = createEl(doc, 'select', 'dm-select dm-cockpit-agent-select');
    agentSelect.setAttribute('aria-label', 'Filter by agent');
    agentSelect.setAttribute('data-cockpit-agent-filter', 'true');
    const optAll = createEl(doc, 'option', '', 'All agents');
    optAll.value = 'all';
    agentSelect.appendChild(optAll);
    const uniqueAgentIds = Array.from(new Set((agPanel.deliveries || []).map((d) => d.agent_id).filter(Boolean))).sort();
    for (const aid of uniqueAgentIds) {
      const opt = createEl(doc, 'option', '', aid);
      opt.value = aid;
      if (state.cockpitAgentFilter === aid) opt.selected = true;
      agentSelect.appendChild(opt);
    }
    agentSelect.value = state.cockpitAgentFilter;
    agentSelect.addEventListener('change', (e) => {
      state.cockpitAgentFilter = String(e.target.value || 'all');
      renderWorkspaceOnly();
    });
    filterBar.appendChild(agentSelect);
    hero.appendChild(filterBar);

    if (state.cockpitError) {
      const errBanner = createEl(doc, 'div', 'dm-cockpit-callout dm-cockpit-callout--amber', 'Cockpit refresh notice: ' + state.cockpitError);
      errBanner.setAttribute('role', 'status');
      hero.appendChild(errBanner);
    }
    scroll.appendChild(hero);

    const makePanel = (id, num, title, badgeText, badgeTone, fullWidth = false) => {
      const sec = createEl(doc, 'section', 'dm-cockpit-panel' + (fullWidth ? ' dm-cockpit-panel--full' : ''));
      sec.setAttribute('data-cockpit-panel', id);
      const head = createEl(doc, 'div', 'dm-cockpit-panel-head');
      const left = createEl(doc, 'div', 'dm-cockpit-panel-title-group');
      left.appendChild(createEl(doc, 'span', 'dm-cockpit-panel-num', num));
      left.appendChild(createEl(doc, 'h2', 'dm-cockpit-panel-title', title));
      head.appendChild(left);
      if (badgeText) {
        head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + (badgeTone || 'neutral'), badgeText));
      }
      sec.appendChild(head);
      const body = createEl(doc, 'div', 'dm-cockpit-panel-body');
      sec.appendChild(body);
      return { sec, body };
    };

    const grid = createEl(doc, 'div', 'dm-cockpit-grid');


    const blockersList = (prPanel.blockers || []).filter((b) => matchesCockpitText(b.title, b.detail, b.kind, b.subject_id));
    const candidatesList = (prPanel.candidates || []).filter((c) => matchesCockpitAgent(c.agent_id)
      && matchesCockpitState(c.verdict === 'blocked' && c.delivery_state === 'planned' ? 'blocked' : (c.objective_state === 'unknown' ? 'unknown' : c.verdict))
      && matchesCockpitText(c.agent_id, c.branch, c.task_id, c.objective, c.delivery_state, c.verdict));

    const p5 = makePanel(
      'pr-readiness',
      '05',
      'PR Readiness, Governed Verdict & Blockers',
      'Verdict: ' + (prPanel.verdict || 'unknown') + ' · ' + blockersList.length + ' blockers',
      cockpitToneForState(prPanel.verdict),
      true,
    );


    const blockersBox = createEl(doc, 'div', 'dm-cockpit-subblock');
    blockersBox.setAttribute('data-cockpit-blockers', 'true');
    blockersBox.appendChild(createEl(doc, 'div', 'dm-cockpit-subhead', 'Explicit Readiness Blockers (' + blockersList.length + ')'));
    if (blockersList.length === 0) {
      blockersBox.appendChild(createEl(doc, 'div', 'dm-cockpit-empty', 'No recorded readiness blockers for the observed scope.'));
    } else {
      const bList = createEl(doc, 'div', 'dm-cockpit-list');
      for (const b of blockersList) {
        const row = createEl(doc, 'button', 'dm-cockpit-row dm-cockpit-row--' + cockpitToneForState(b.severity));
        row.type = 'button';
        row.setAttribute('data-cockpit-blocker-id', b.blocker_id);
        row.addEventListener('click', () => openInspector('blocker', b.title, b));
        const top = createEl(doc, 'div', 'dm-cockpit-row-top');
        top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + cockpitToneForState(b.severity), b.kind));
        top.appendChild(createEl(doc, 'span', 'dm-cockpit-row-title', b.title));
        top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + (b.requires_human_action ? 'amber' : 'sky'), b.requires_human_action ? 'Human decision' : 'Autonomous repair'));
        row.appendChild(top);
        if (b.detail) row.appendChild(createEl(doc, 'div', 'dm-cockpit-row-detail', b.detail));
        bList.appendChild(row);
      }
      blockersBox.appendChild(bList);
    }
    p5.body.appendChild(blockersBox);


    const candBox = createEl(doc, 'div', 'dm-cockpit-subblock');
    candBox.setAttribute('data-cockpit-candidates', 'true');
    candBox.appendChild(createEl(doc, 'div', 'dm-cockpit-subhead', 'Prospective PR Candidates (' + candidatesList.length + ')'));
    if (candidatesList.length === 0) {
      candBox.appendChild(createEl(doc, 'div', 'dm-cockpit-empty', 'No prospective PR candidates match the active filter.'));
    } else {
      const tableWrap = createEl(doc, 'div', 'dm-cockpit-table-wrap');
      const tbl = createEl(doc, 'table', 'dm-cockpit-table');
      const thead = createEl(doc, 'thead');
      const htr = createEl(doc, 'tr');
      for (const h of ['Agent / Branch', 'Objective', 'Delivery', 'Verdict', 'Publication', 'Checks (V/F/S/M)', 'Blockers']) {
        htr.appendChild(createEl(doc, 'th', '', h));
      }
      thead.appendChild(htr);
      tbl.appendChild(thead);
      const tbody = createEl(doc, 'tbody');
      for (const c of candidatesList) {
        const tr = createEl(doc, 'tr', 'dm-cockpit-tr');
        tr.setAttribute('data-cockpit-candidate-id', c.candidate_id);

        const tdAgent = createEl(doc, 'td');
        const agBtn = createEl(doc, 'button', 'dm-cockpit-link', c.agent_id || 'unassigned');
        agBtn.type = 'button';
        agBtn.addEventListener('click', () => openInspector('pr_candidate', (c.agent_id || 'PR') + ' · ' + (c.branch || c.task_id || 'scope'), c));
        tdAgent.appendChild(agBtn);
        if (c.branch) tdAgent.appendChild(createEl(doc, 'div', 'dm-mono-id dm-cockpit-meta', c.branch));
        tr.appendChild(tdAgent);

        const tdObj = createEl(doc, 'td');
        if (c.objective_state === 'unknown') {
          const unk = createEl(doc, 'span', 'dm-badge dm-badge--neutral', 'unknown');
          unk.setAttribute('data-objective-state', 'unknown');
          tdObj.appendChild(unk);
        } else {
          tdObj.appendChild(createEl(doc, 'span', '', truncateText(c.objective, 72)));
        }
        tr.appendChild(tdObj);

        const tdDel = createEl(doc, 'td');
        tdDel.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + cockpitToneForState(c.delivery_state), c.delivery_state || 'unknown'));
        tr.appendChild(tdDel);

        const tdVer = createEl(doc, 'td');
        tdVer.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + cockpitToneForState(c.verdict), c.verdict || 'unknown'));
        tr.appendChild(tdVer);

        const tdPub = createEl(doc, 'td');
        tdPub.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + cockpitToneForState(c.publication_status), c.publication_status || 'unknown'));
        tr.appendChild(tdPub);

        const tdChk = createEl(doc, 'td', 'dm-mono-id',
          (c.verified_check_count ?? 0) + ' / ' + (c.failed_check_count ?? 0) + ' / ' + (c.stale_check_count ?? 0) + ' / ' + (c.missing_check_count ?? 0));
        tr.appendChild(tdChk);

        const tdBlk = createEl(doc, 'td');
        const cBlockers = Array.isArray(c.blockers) ? c.blockers : [];
        if (cBlockers.length === 0) {
          tdBlk.appendChild(createEl(doc, 'span', 'dm-cockpit-meta', 'None'));
        } else {
          tdBlk.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', cBlockers.length + ': ' + truncateText(cBlockers[0].title, 42)));
        }
        tr.appendChild(tdBlk);

        tbody.appendChild(tr);
      }
      tbl.appendChild(tbody);
      tableWrap.appendChild(tbl);
      candBox.appendChild(tableWrap);
    }
    p5.body.appendChild(candBox);
    grid.appendChild(p5.sec);


    const reqList = (objPanel.requests || []).filter((r) => matchesCockpitAgent(r.assigned_agent || 'all')
      && matchesCockpitState(r.state)
      && matchesCockpitText(r.id, r.title, r.intent_anchor, r.component, r.assigned_agent, r.state));
    const oblList = (objPanel.obligations || []).filter((o) => matchesCockpitText(o.id, o.title, o.intent_ref, o.status, o.state));
    const decList = (objPanel.decisions || []).filter((d) => matchesCockpitText(d.id, d.title, d.status));

    const p1 = makePanel(
      'objectives',
      '01',
      'Incoming Requests, Objectives & Acceptance Obligations',
      reqList.length + ' objectives · ' + oblList.length + ' obligations',
      (sum.remaining_obligations ?? 0) > 0 ? 'amber' : 'emerald',
    );
    if (reqList.length === 0 && oblList.length === 0) {
      p1.body.appendChild(createEl(doc, 'div', 'dm-cockpit-empty', 'No objectives or obligations match the active filter.'));
    } else {
      if (oblList.length > 0) {
        p1.body.appendChild(createEl(doc, 'div', 'dm-cockpit-subhead', 'Acceptance Obligations (' + oblList.length + ')'));
        const oList = createEl(doc, 'div', 'dm-cockpit-list');
        for (const ob of oblList) {
          const row = createEl(doc, 'button', 'dm-cockpit-row');
          row.type = 'button';
          row.setAttribute('data-cockpit-obligation-id', ob.id);
          row.addEventListener('click', () => openInspector('obligation', ob.title || ob.id, ob));
          const top = createEl(doc, 'div', 'dm-cockpit-row-top');
          top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + cockpitToneForState(ob.state), ob.state));
          top.appendChild(createEl(doc, 'span', 'dm-cockpit-row-title', ob.title || ob.id));
          row.appendChild(top);
          const meta = createEl(doc, 'div', 'dm-cockpit-row-detail');
          if (ob.missing_proofs && ob.missing_proofs.length > 0) {
            meta.textContent = 'Missing required proofs: ' + ob.missing_proofs.join(', ');
          } else if (ob.required_proofs_declared) {
            meta.textContent = 'Required proofs satisfied: ' + (ob.satisfied_proofs || []).length + ' of ' + (ob.required_proofs || []).length;
          } else {
            meta.textContent = 'Status: ' + ob.status + ' (required_proofs declaration unavailable)';
          }
          row.appendChild(meta);
          oList.appendChild(row);
        }
        p1.body.appendChild(oList);
      }

      if (reqList.length > 0) {
        p1.body.appendChild(createEl(doc, 'div', 'dm-cockpit-subhead', 'Work Objectives (' + reqList.length + ')'));
        const rList = createEl(doc, 'div', 'dm-cockpit-list');
        for (const req of reqList) {
          const row = createEl(doc, 'button', 'dm-cockpit-row');
          row.type = 'button';
          row.setAttribute('data-cockpit-objective-id', req.id);
          row.addEventListener('click', () => {
            const fullTask = state.snapshot.tasks.find((t) => t.id === req.id);
            openInspector('task', req.title || req.id, fullTask || req);
          });
          const top = createEl(doc, 'div', 'dm-cockpit-row-top');
          top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + cockpitToneForState(req.state), req.state));
          top.appendChild(createEl(doc, 'span', 'dm-cockpit-row-title', req.title || req.id));
          if (req.assigned_agent) top.appendChild(createEl(doc, 'span', 'dm-mono-id dm-cockpit-meta', req.assigned_agent));
          row.appendChild(top);
          const detailParts = [req.id];
          if (req.component) detailParts.push('component=' + req.component);
          if (req.blocked_by_ids && req.blocked_by_ids.length > 0) detailParts.push('blocked_by=' + req.blocked_by_ids.join(','));
          row.appendChild(createEl(doc, 'div', 'dm-cockpit-row-detail dm-mono-id', detailParts.join(' · ')));
          rList.appendChild(row);
        }
        p1.body.appendChild(rList);
      }

      if (decList.length > 0) {
        p1.body.appendChild(createEl(doc, 'div', 'dm-cockpit-subhead', 'Recorded Decisions (' + decList.length + ')'));
        const dList = createEl(doc, 'div', 'dm-cockpit-list');
        for (const dec of decList) {
          const row = createEl(doc, 'button', 'dm-cockpit-row');
          row.type = 'button';
          row.addEventListener('click', () => openInspector('decision', dec.title || dec.id, dec));
          const top = createEl(doc, 'div', 'dm-cockpit-row-top');
          top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + (dec.requires_human_action ? 'amber' : 'neutral'), dec.requires_human_action ? 'human_decision' : dec.status));
          top.appendChild(createEl(doc, 'span', 'dm-cockpit-row-title', dec.title || dec.id));
          row.appendChild(top);
          dList.appendChild(row);
        }
        p1.body.appendChild(dList);
      }
    }
    grid.appendChild(p1.sec);


    const agList = (agPanel.deliveries || []).filter((d) => matchesCockpitAgent(d.agent_id)
      && matchesCockpitState(d.recorded_objective_state === 'unknown' ? 'unknown' : d.delivery_phase)
      && matchesCockpitText(d.agent_id, d.branch, d.workspace_id, d.current_task_id, d.current_objective, d.custody_state, d.delivery_phase));

    const p2 = makePanel(
      'agents',
      '02',
      'Active Agents, Worktrees & Branches',
      agList.length + ' agents · ' + (sum.unknown_objective_agents ?? 0) + ' unknown objective',
      (sum.unknown_objective_agents ?? 0) > 0 ? 'amber' : 'sky',
    );
    if (agList.length === 0) {
      p2.body.appendChild(createEl(doc, 'div', 'dm-cockpit-empty', 'No agents or isolated worktrees match the active filter.'));
    } else {
      const aList = createEl(doc, 'div', 'dm-cockpit-list');
      for (const d of agList) {
        const row = createEl(doc, 'button', 'dm-cockpit-row');
        row.type = 'button';
        row.setAttribute('data-cockpit-agent-id', d.agent_id);
        row.addEventListener('click', () => openInspector('agent', d.agent_id + (d.branch ? ' · ' + d.branch : ''), d));
        const top = createEl(doc, 'div', 'dm-cockpit-row-top');
        top.appendChild(createEl(doc, 'span', 'dm-cockpit-row-title', d.agent_id));
        top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + cockpitToneForState(d.custody_state), d.custody_state || 'unknown'));
        top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + cockpitToneForState(d.delivery_phase), d.delivery_phase || 'unknown'));
        row.appendChild(top);

        const objLine = createEl(doc, 'div', 'dm-cockpit-row-detail');
        objLine.appendChild(createEl(doc, 'span', 'dm-cockpit-meta', 'Recorded objective: '));
        if (d.recorded_objective_state === 'unknown') {
          const unk = createEl(doc, 'span', 'dm-badge dm-badge--neutral', 'unknown');
          unk.setAttribute('data-objective-state', 'unknown');
          objLine.appendChild(unk);
        } else {
          objLine.appendChild(createEl(doc, 'span', '', d.current_objective));
        }
        row.appendChild(objLine);

        const scopeLine = createEl(doc, 'div', 'dm-cockpit-row-detail dm-mono-id');
        const scopeParts = [];
        if (d.branch) scopeParts.push('branch=' + d.branch);
        if (d.workspace_id) scopeParts.push('ws=' + d.workspace_id);
        if (d.prospective_pr_scope?.target_base) scopeParts.push('base=' + d.prospective_pr_scope.target_base);
        if (d.prospective_pr_scope?.components?.length) scopeParts.push('components=' + d.prospective_pr_scope.components.join(','));
        scopeLine.textContent = scopeParts.join(' · ') || 'No active branch recorded';
        row.appendChild(scopeLine);
        aList.appendChild(row);
      }
      p2.body.appendChild(aList);
    }
    grid.appendChild(p2.sec);


    const diff = chgPanel.diff_summary || {};
    const conflicts = (chgPanel.conflicted_ownership || []).filter((c) => matchesCockpitText(c.subject_id, c.title, c.primary_custodian, c.reason, (c.conflicting_actors || []).join(' ')));
    const outScope = (chgPanel.outstanding_scope || []).filter((s) => matchesCockpitText(s.id, s.title, s.kind, s.reason, s.component));

    const p3 = makePanel(
      'change-rollup',
      '03',
      'Change Rollup & Conflicted Ownership',
      conflicts.length + ' conflicts · diff ' + (diff.availability || 'unavailable'),
      conflicts.length > 0 ? 'rose' : 'neutral',
    );
    const diffStrip = createEl(doc, 'div', 'dm-cockpit-diff-strip');
    diffStrip.setAttribute('data-diff-availability', diff.availability || 'unavailable');
    diffStrip.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Files: ' + (diff.files_changed_count !== undefined && diff.files_changed_count !== null ? String(diff.files_changed_count) : 'unavailable')));
    diffStrip.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Lines: ' + (diff.lines_added !== undefined && diff.lines_added !== null ? ('+' + diff.lines_added + ' / -' + (diff.lines_removed ?? 0)) : 'unavailable')));
    diffStrip.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Commits: ' + (diff.commits_count !== undefined && diff.commits_count !== null ? String(diff.commits_count) : 'unavailable')));
    p3.body.appendChild(diffStrip);
    if (diff.notice) {
      p3.body.appendChild(createEl(doc, 'div', 'dm-cockpit-meta', diff.notice));
    }

    const confBox = createEl(doc, 'div', 'dm-cockpit-subblock');
    confBox.setAttribute('data-cockpit-conflicts', 'true');
    confBox.appendChild(createEl(doc, 'div', 'dm-cockpit-subhead', 'Conflicted Ownership (' + conflicts.length + ')'));
    if (conflicts.length === 0) {
      confBox.appendChild(createEl(doc, 'div', 'dm-cockpit-empty', 'No multi-agent or custody fence conflicts observed.'));
    } else {
      const cList = createEl(doc, 'div', 'dm-cockpit-list');
      for (const c of conflicts) {
        const row = createEl(doc, 'button', 'dm-cockpit-row dm-cockpit-row--rose');
        row.type = 'button';
        row.setAttribute('data-cockpit-conflict-id', c.conflict_id);
        row.addEventListener('click', () => openInspector('ownership_conflict', c.title || c.subject_id, c));
        const top = createEl(doc, 'div', 'dm-cockpit-row-top');
        top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--rose', c.subject_kind));
        top.appendChild(createEl(doc, 'span', 'dm-cockpit-row-title', c.title || c.subject_id));
        row.appendChild(top);
        row.appendChild(createEl(doc, 'div', 'dm-cockpit-row-detail', 'Primary: ' + c.primary_custodian + ' · Actors: ' + (c.conflicting_actors || []).join(', ')));
        row.appendChild(createEl(doc, 'div', 'dm-cockpit-row-detail', c.reason));
        cList.appendChild(row);
      }
      confBox.appendChild(cList);
    }
    p3.body.appendChild(confBox);

    if (outScope.length > 0) {
      p3.body.appendChild(createEl(doc, 'div', 'dm-cockpit-subhead', 'Outstanding & Unclassified Scope (' + outScope.length + ')'));
      const sList = createEl(doc, 'div', 'dm-cockpit-list');
      for (const item of outScope) {
        const row = createEl(doc, 'button', 'dm-cockpit-row');
        row.type = 'button';
        row.addEventListener('click', () => openInspector('scope_item', item.title || item.id, item));
        const top = createEl(doc, 'div', 'dm-cockpit-row-top');
        top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', item.kind));
        top.appendChild(createEl(doc, 'span', 'dm-cockpit-row-title', item.title || item.id));
        row.appendChild(top);
        row.appendChild(createEl(doc, 'div', 'dm-cockpit-row-detail', item.reason));
        sList.appendChild(row);
      }
      p3.body.appendChild(sList);
    }
    const unclassEv = (chgPanel.unclassified_event_ids || []).length;
    const unclassPrf = (chgPanel.unclassified_proof_ids || []).length;
    if (unclassEv > 0 || unclassPrf > 0) {
      p3.body.appendChild(createEl(doc, 'div', 'dm-cockpit-meta dm-mono-id', 'Unclassified records: ' + unclassEv + ' events, ' + unclassPrf + ' proofs'));
    }
    grid.appendChild(p3.sec);


    const evFresh = valPanel.evidence_freshness || {};
    const missingList = (valPanel.missing_checks || []).filter((m) => matchesCockpitText(m.check_id, m.required_by_id, m.reason));
    const staleList = (valPanel.stale_checks || []).filter((s) => matchesCockpitText(s.check_id, s.name, s.target_ref, s.applicability));
    const reqChecksList = (valPanel.required_checks || []).filter((c) => matchesCockpitState(c.status)
      && matchesCockpitText(c.check_id, c.name, c.kind, c.status, c.target_ref, c.applicability));

    const p4 = makePanel(
      'validation-pipeline',
      '04',
      'Validation Pipeline & Evidence Freshness',
      'Freshness: ' + (evFresh.overall_state || 'unknown'),
      cockpitToneForState(evFresh.overall_state),
    );
    const freshStrip = createEl(doc, 'div', 'dm-cockpit-diff-strip');
    freshStrip.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Verified: ' + (evFresh.verified_count ?? 0)));
    freshStrip.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Failed: ' + (evFresh.failed_count ?? 0)));
    freshStrip.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Stale: ' + (evFresh.stale_count ?? 0)));
    freshStrip.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Missing: ' + (evFresh.missing_count ?? 0)));
    freshStrip.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Pending: ' + (evFresh.pending_count ?? 0)));
    p4.body.appendChild(freshStrip);

    if (missingList.length > 0) {
      const mBox = createEl(doc, 'div', 'dm-cockpit-subblock');
      mBox.setAttribute('data-cockpit-missing-checks', 'true');
      mBox.appendChild(createEl(doc, 'div', 'dm-cockpit-subhead', 'Missing Required Checks (' + missingList.length + ')'));
      const mList = createEl(doc, 'div', 'dm-cockpit-list');
      for (const m of missingList) {
        const row = createEl(doc, 'button', 'dm-cockpit-row dm-cockpit-row--amber');
        row.type = 'button';
        row.addEventListener('click', () => openInspector('missing_check', m.check_id, m));
        const top = createEl(doc, 'div', 'dm-cockpit-row-top');
        top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'missing'));
        top.appendChild(createEl(doc, 'span', 'dm-cockpit-row-title', m.check_id));
        row.appendChild(top);
        row.appendChild(createEl(doc, 'div', 'dm-cockpit-row-detail', m.reason));
        mList.appendChild(row);
      }
      mBox.appendChild(mList);
      p4.body.appendChild(mBox);
    }

    if (staleList.length > 0) {
      const sBox = createEl(doc, 'div', 'dm-cockpit-subblock');
      sBox.setAttribute('data-cockpit-stale-checks', 'true');
      sBox.appendChild(createEl(doc, 'div', 'dm-cockpit-subhead', 'Stale or Unbound Checks (' + staleList.length + ')'));
      const sList = createEl(doc, 'div', 'dm-cockpit-list');
      for (const sc of staleList) {
        const row = createEl(doc, 'button', 'dm-cockpit-row dm-cockpit-row--amber');
        row.type = 'button';
        row.addEventListener('click', () => {
          const fullProof = state.snapshot.proofs.find((p) => p.id === sc.check_id);
          openInspector('proof', sc.name || sc.check_id, fullProof || sc);
        });
        const top = createEl(doc, 'div', 'dm-cockpit-row-top');
        top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', sc.applicability || 'stale'));
        top.appendChild(createEl(doc, 'span', 'dm-cockpit-row-title', sc.name || sc.check_id));
        row.appendChild(top);
        row.appendChild(createEl(doc, 'div', 'dm-cockpit-row-detail dm-mono-id', 'candidate=' + ((sc.candidate_sha || 'unknown').slice(0, 12)) + ' · head=' + ((sc.observed_head_sha || 'unknown').slice(0, 12))));
        sList.appendChild(row);
      }
      sBox.appendChild(sList);
      p4.body.appendChild(sBox);
    }

    p4.body.appendChild(createEl(doc, 'div', 'dm-cockpit-subhead', 'Required & Observed Checks (' + reqChecksList.length + ')'));
    if (reqChecksList.length === 0) {
      p4.body.appendChild(createEl(doc, 'div', 'dm-cockpit-empty', 'No validation checks match the active filter.'));
    } else {
      const cList = createEl(doc, 'div', 'dm-cockpit-list');
      for (const chk of reqChecksList) {
        const row = createEl(doc, 'button', 'dm-cockpit-row');
        row.type = 'button';
        row.setAttribute('data-cockpit-check-id', chk.check_id);
        row.addEventListener('click', () => {
          const fullProof = state.snapshot.proofs.find((p) => p.id === chk.check_id);
          openInspector('proof', chk.name || chk.check_id, fullProof || chk);
        });
        const top = createEl(doc, 'div', 'dm-cockpit-row-top');
        top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + cockpitToneForState(chk.status), chk.status));
        top.appendChild(createEl(doc, 'span', 'dm-cockpit-row-title', chk.name || chk.check_id));
        top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', chk.applicability || 'unknown'));
        row.appendChild(top);
        row.appendChild(createEl(doc, 'div', 'dm-cockpit-row-detail dm-mono-id', (chk.kind || 'check') + ' · target=' + (chk.target_ref || 'unknown') + (chk.assurance_class ? ' · ' + chk.assurance_class : '')));
        cList.appendChild(row);
      }
      p4.body.appendChild(cList);
    }
    grid.appendChild(p4.sec);

    scroll.appendChild(grid);


    const unknowns = ov.unknowns || [];
    if (unknowns.length > 0) {
      const uSec = createEl(doc, 'section', 'dm-cockpit-panel dm-cockpit-panel--full');
      uSec.setAttribute('data-cockpit-unknowns', 'true');
      const uHead = createEl(doc, 'div', 'dm-cockpit-panel-head');
      uHead.appendChild(createEl(doc, 'h2', 'dm-cockpit-panel-title', 'Explicit Unknowns & Observational Limits (' + unknowns.length + ')'));
      uSec.appendChild(uHead);
      const uBody = createEl(doc, 'div', 'dm-cockpit-panel-body dm-cockpit-list');
      for (const u of unknowns) {
        const item = createEl(doc, 'div', 'dm-cockpit-unknown-item');
        item.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', u.panel || 'observation'));
        item.appendChild(createEl(doc, 'span', 'dm-mono-id', u.code));
        item.appendChild(createEl(doc, 'span', '', u.detail));
        uBody.appendChild(item);
      }
      uSec.appendChild(uBody);
      scroll.appendChild(uSec);
    }

    const timeline = (ov.timeline || []).filter((ev) => matchesCockpitAgent(ev.actor || 'all') && matchesCockpitText(ev.event_id, ev.kind, ev.actor, ev.task_id, ev.summary));
    if (timeline.length > 0) {
      const tSec = createEl(doc, 'section', 'dm-cockpit-panel dm-cockpit-panel--full');
      tSec.setAttribute('data-cockpit-timeline', 'true');
      const tHead = createEl(doc, 'div', 'dm-cockpit-panel-head');
      tHead.appendChild(createEl(doc, 'h2', 'dm-cockpit-panel-title', 'Recent Governance & Delivery Timeline (' + timeline.length + ')'));
      tSec.appendChild(tHead);
      const tBody = createEl(doc, 'div', 'dm-cockpit-panel-body dm-cockpit-list');
      for (const ev of timeline.slice(0, 12)) {
        const row = createEl(doc, 'button', 'dm-cockpit-row');
        row.type = 'button';
        row.addEventListener('click', () => openInspector('event', ev.kind + ' #' + ev.seq, ev));
        const top = createEl(doc, 'div', 'dm-cockpit-row-top');
        top.appendChild(createEl(doc, 'span', 'dm-mono-id dm-cockpit-meta', '#' + ev.seq));
        top.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', ev.kind));
        top.appendChild(createEl(doc, 'span', 'dm-cockpit-row-title', ev.summary || ev.kind));
        if (ev.actor) top.appendChild(createEl(doc, 'span', 'dm-mono-id dm-cockpit-meta', ev.actor));
        row.appendChild(top);
        tBody.appendChild(row);
      }
      tSec.appendChild(tBody);
      scroll.appendChild(tSec);
    }

    workspaceNode.appendChild(scroll);
  }

  function renderCrossHarnessWorkExecution(workspaceNode, snap) {
    const rawSessions = Array.isArray(options.crossHarnessSessions)
      ? options.crossHarnessSessions
      : (Array.isArray(state.crossHarnessRemoteData?.sessions) ? state.crossHarnessRemoteData.sessions : []);

    const proj = projectCrossHarnessExecution({
      sessions: rawSessions,
      proofs: snap.proofs || [],
      tasks: snap.tasks || [],
      selectedRevision: snap.source?.head_sha || snap.cockpit_overview?.observation?.head_sha || '',
      repoId: state.selectedRepoId || snap.source?.repository || '',
      optIn: state.crossHarnessOptIn,
      snapshotFreshness: snap.source?.freshness || 'unknown',
      auth: options.crossHarnessAuth || options.workInspectionAuth || (state.remoteAuthError ? { mode: 'hosted', authorized: false, revoked: true } : { mode: 'local', authorized: true }),
      filters: {
        harness: state.crossHarnessHarnessFilter,
        q: state.crossHarnessSearch,
      },
      windowOffset: 0,
      windowLimit: 60,
    });

    const shell = createEl(doc, 'section', 'dm-ch-work-shell');
    shell.setAttribute('data-cross-harness-work', 'true');
    shell.setAttribute('data-read-only', 'true');
    shell.setAttribute('data-authority-boundary', 'read_only_observation_never_authorizes_work');
    shell.setAttribute('aria-label', 'Cross-harness execution inspection');

    const ctrlBar = createEl(doc, 'div', 'dm-subbar dm-ch-ctrl-bar');
    const leftGrp = createEl(doc, 'div', 'dm-subbar-group');

    const optBtn = createEl(doc, 'button', 'dm-pill-btn' + (state.crossHarnessOptIn ? ' dm-pill-btn--active' : ''), state.crossHarnessOptIn ? 'Opt-In Host Observation: On' : 'Opt-In Host Observation: Off');
    optBtn.type = 'button';
    optBtn.setAttribute('data-ch-opt-in-toggle', 'true');
    optBtn.setAttribute('aria-pressed', String(state.crossHarnessOptIn));
    optBtn.addEventListener('click', () => {
      state.crossHarnessOptIn = !state.crossHarnessOptIn;
      state.crossHarnessWindowOffset = 0;
      if (state.crossHarnessOptIn && typeof options.fetchCrossHarnessSessions === 'function') {
        Promise.resolve(options.fetchCrossHarnessSessions({
          repoId: state.selectedRepoId || '',
          rev: snap.source?.head_sha || '',
          optIn: true,
        })).then((res) => {
          if (!state.unmounted && res && Array.isArray(res.sessions)) {
            state.crossHarnessRemoteData = res;
            renderWorkspaceOnly();
          }
        }).catch(() => {});
      }
      renderWorkspaceOnly();
    });
    leftGrp.appendChild(optBtn);

    const searchInput = createEl(doc, 'input', 'dm-input dm-ch-search');
    searchInput.type = 'search';
    searchInput.placeholder = 'Search sessions, tools, spans (/ to jump)';
    searchInput.value = state.crossHarnessSearch;
    searchInput.setAttribute('aria-label', 'Filter cross-harness sessions and spans');
    searchInput.setAttribute('data-ch-filter-input', 'true');
    searchInput.addEventListener('input', (e) => {
      state.crossHarnessSearch = e.target.value;
      state.crossHarnessWindowOffset = 0;
      renderWorkspaceOnly();
    });
    leftGrp.appendChild(searchInput);

    for (const hName of ['all', 'claude-code', 'codex', 'antigravity', 'pincher']) {
      const hBtn = createEl(doc, 'button', 'dm-pill-btn' + (state.crossHarnessHarnessFilter === hName ? ' dm-pill-btn--active' : ''), hName === 'all' ? 'All Harnesses' : hName);
      hBtn.type = 'button';
      hBtn.setAttribute('data-ch-harness-filter', hName);
      hBtn.addEventListener('click', () => {
        state.crossHarnessHarnessFilter = hName;
        state.crossHarnessWindowOffset = 0;
        renderWorkspaceOnly();
      });
      leftGrp.appendChild(hBtn);
    }
    ctrlBar.appendChild(leftGrp);

    const rightGrp = createEl(doc, 'div', 'dm-subbar-group');
    for (const m of [{ id: 'chronological', lbl: 'Chronological' }, { id: 'waterfall', lbl: 'Causal Waterfall' }]) {
      const mb = createEl(doc, 'button', 'dm-btn' + (state.crossHarnessMode === m.id ? ' dm-btn--active' : ''), m.lbl);
      mb.type = 'button';
      mb.setAttribute('data-ch-mode', m.id);
      mb.addEventListener('click', () => {
        state.crossHarnessMode = m.id;
        state.crossHarnessWindowOffset = 0;
        renderWorkspaceOnly();
      });
      rightGrp.appendChild(mb);
    }

    const copyRefBar = createMachinedCopyBar({
      doc,
      win,
      text: '',
      displayText: 'Redacted Ref',
      kind: 'receipt',
      compact: true,
      buttonLabel: 'Copy Redacted Ref (c)',
      copiedLabel: 'Copied',
      buttonAttrs: { 'data-ch-copy-ref': 'true' },
      ariaLabel: 'Copy redacted cross-harness session reference',
    });
    rightGrp.appendChild(copyRefBar);

    const returnBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle', 'Return Selection (Esc)');
    returnBtn.type = 'button';
    returnBtn.setAttribute('data-ch-return-selection', 'true');
    const handleReturnSelection = () => {
      const prior = state.crossHarnessPriorSelection;
      if (prior) {
        state.workView = prior.workView || 'board';
        state.selectedTaskId = prior.selectedTaskId || null;
        state.workVerifyFilter = prior.workVerifyFilter || 'all';
        state.search = prior.search || '';
      } else {
        state.workView = 'board';
      }
      renderWorkspaceOnly();
    };
    returnBtn.addEventListener('click', handleReturnSelection);
    rightGrp.appendChild(returnBtn);
    ctrlBar.appendChild(rightGrp);
    shell.appendChild(ctrlBar);

    if (proj.access_restricted) {
      const denied = createEl(doc, 'div', 'dm-work-inspection-notice dm-work-inspection-notice--warn', proj.access_notice);
      denied.setAttribute('data-ch-restricted', 'true');
      shell.appendChild(denied);
      workspaceNode.appendChild(shell);
      return;
    }

    const sessions = proj.sessions || [];
    if (sessions.length === 0) {
      const emptyWrap = createEl(doc, 'div', 'dm-scroll-view');
      emptyWrap.appendChild(renderEmpty(
        state.crossHarnessOptIn ? 'No authorized cross-harness sessions match current filter' : 'External host harness observation is opt-in',
        state.crossHarnessOptIn
          ? 'Select another harness or clear filters. External observations never authorize work.'
          : 'Enable Opt-In Host Observation above to inspect supported local Pincher/Amnion session projections without an always-on collector.',
      ));
      shell.appendChild(emptyWrap);
      workspaceNode.appendChild(shell);
      return;
    }

    let active = sessions.find((s) => s.session_id === state.crossHarnessSessionId) || sessions[0];
    state.crossHarnessSessionId = active.session_id;
    if (copyRefBar?.dlCopyBar) {
      copyRefBar.dlCopyBar.setText(active.stable_ref, active.stable_ref);
    }

    const handleCopyRef = () => {
      const ref = active.stable_ref;
      state.crossHarnessCopiedRef = ref;
      if (typeof options.onCopyStableRef === 'function') options.onCopyStableRef(ref);
      renderWorkspaceOnly();
    };
    copyRefBar.dlCopyBar.button.addEventListener('click', handleCopyRef);

    const sessTabs = createEl(doc, 'div', 'dm-ch-session-strip');
    let activeSessBtn = null;
    for (const s of sessions) {
      const isActSess = s.session_id === active.session_id;
      const tb = createEl(doc, 'button', 'dm-pill-btn' + (isActSess ? ' dm-pill-btn--active' : ''), `${s.harness} · ${s.model} · ${s.session_id}`);
      tb.type = 'button';
      tb.setAttribute('data-ch-session-tab', s.session_id);
      tb.addEventListener('click', () => {
        state.crossHarnessSessionId = s.session_id;
        state.crossHarnessWindowOffset = 0;
        renderWorkspaceOnly();
      });
      sessTabs.appendChild(tb);
      if (isActSess) activeSessBtn = tb;
    }
    if (typeof win?.requestAnimationFrame === 'function') {
      win.requestAnimationFrame(() => glidingPills.sync(sessTabs, activeSessBtn, { scopeKey: 'dm-ch-session-strip', doc }));
    } else {
      glidingPills.sync(sessTabs, activeSessBtn, { scopeKey: 'dm-ch-session-strip', doc, immediate: true });
    }
    if (state.crossHarnessCopiedRef) {
      const copiedBadge = createEl(doc, 'span', 'dm-badge dm-badge--neutral', `Copied: ${state.crossHarnessCopiedRef}`);
      copiedBadge.setAttribute('data-ch-copied-ref', state.crossHarnessCopiedRef);
      sessTabs.appendChild(copiedBadge);
    }
    shell.appendChild(sessTabs);

    const fmtMetric = (m, prefix = '') => {
      if (!m || m.value === null || m.value === undefined || m.status === 'unknown') return 'unknown';
      return `${prefix}${m.value} (${m.status})`;
    };

    const split = createEl(doc, 'div', 'dm-ch-boundary-grid');
    const actCard = createEl(doc, 'div', 'dm-ch-boundary-card dm-ch-boundary-card--activity');
    actCard.setAttribute('data-ch-activity-boundary', 'true');
    actCard.appendChild(createEl(doc, 'div', 'dm-work-inspection-label', 'Execution Activity (Observation Only - Never Authorizes or Verifies Work)'));
    actCard.appendChild(createEl(doc, 'div', 'dm-work-inspection-value', `${active.harness} / ${active.provider} / ${active.model}`));
    actCard.appendChild(createEl(doc, 'div', 'dm-work-inspection-detail', `Adapter: ${active.adapter_id} | Binding: ${active.binding_state} (rev: ${active.revision_match}) | Freshness: ${active.freshness} | Ref: ${active.stable_ref}`));
    actCard.appendChild(createEl(doc, 'div', 'dm-work-inspection-detail', `Time: ${fmtMetric(active.usage?.duration_ms)} ms | Tokens in/out/cache-r/cache-w: ${fmtMetric(active.usage?.input_tokens)} / ${fmtMetric(active.usage?.output_tokens)} / ${fmtMetric(active.usage?.cache_read_tokens)} / ${fmtMetric(active.usage?.cache_write_tokens)}`));
    actCard.appendChild(createEl(doc, 'div', 'dm-work-inspection-detail', `Resource Cost: ${fmtMetric(active.usage?.cost_usd, '$')} | Basis: ${active.usage?.cost_basis || 'unknown'} | ${active.usage?.cost_disclosure || ''}`));
    if (Array.isArray(active.source_gaps) && active.source_gaps.length > 0) {
      const sg = createEl(doc, 'div', 'dm-ch-gap-note', `Source Gaps: ${active.source_gaps.map((g) => `${g.code}: ${g.summary}`).join(' | ')}`);
      sg.setAttribute('data-ch-source-gaps', 'true');
      actCard.appendChild(sg);
    }
    split.appendChild(actCard);

    const ver = active.verification || {};
    const verCard = createEl(doc, 'div', 'dm-ch-boundary-card dm-ch-boundary-card--verification');
    verCard.setAttribute('data-ch-verification-boundary', 'true');
    verCard.appendChild(createEl(doc, 'div', 'dm-work-inspection-label', 'Decapod Verification & Eligible Candidate Authority'));
    verCard.appendChild(createEl(doc, 'div', 'dm-work-inspection-value dm-work-inspection-value--' + (ver.exact_candidate_verified ? 'emerald' : 'amber'), ver.decapod_verification_status || 'unverified_activity_only'));
    verCard.appendChild(createEl(doc, 'div', 'dm-work-inspection-detail', `Eligible Candidate: ${truncateText(ver.eligible_candidate_sha || 'none', 12)} | Exact Verified: ${ver.exact_candidate_verified ? 'yes' : 'no'} | ${ver.explanation || ''}`));
    if (Array.isArray(ver.unresolved_checks) && ver.unresolved_checks.length > 0) {
      verCard.appendChild(createEl(doc, 'div', 'dm-work-inspection-detail', `Unresolved Decapod Checks: ${ver.unresolved_checks.map((c) => `${c.label} (${c.status})`).join(', ')}`));
    }
    if (Array.isArray(ver.verified_proofs) && ver.verified_proofs.length > 0) {
      verCard.appendChild(createEl(doc, 'div', 'dm-work-inspection-detail', `Verified Proofs: ${ver.verified_proofs.map((p) => `${p.proof_id} (${p.status})`).join(', ')}`));
    }
    if (Array.isArray(ver.authority_evidence_gaps) && ver.authority_evidence_gaps.length > 0) {
      const ag = createEl(doc, 'div', 'dm-ch-gap-note', `Authority & Evidence Gaps: ${ver.authority_evidence_gaps.map((g) => `${g.code}: ${g.summary}`).join(' | ')}`);
      ag.setAttribute('data-ch-authority-gaps', 'true');
      verCard.appendChild(ag);
    }
    split.appendChild(verCard);
    shell.appendChild(split);

    // 4-column Outcome, Resource & Proof Projection (distinct Work / Resources / Qualified Completion / Published Outcome)
    const op = active.outcome_projection;
    if (op) {
      const colGrid = createEl(doc, 'div', 'dm-ch-outcome-grid');
      colGrid.setAttribute('data-ch-outcome-columns', 'true');

      const wCol = createEl(doc, 'div', 'dm-ch-outcome-col');
      wCol.setAttribute('data-ch-col', 'work');
      wCol.appendChild(createEl(doc, 'div', 'dm-work-inspection-label', '1. Requested / Accepted / Observed Work'));
      wCol.appendChild(createEl(doc, 'div', 'dm-work-inspection-value', `${op.requested_accepted_observed_work.requested_state} / ${op.requested_accepted_observed_work.accepted_state} / ${op.requested_accepted_observed_work.observed_activity_state}`));
      wCol.appendChild(createEl(doc, 'div', 'dm-work-inspection-detail', `Attempt: ${op.requested_accepted_observed_work.attempt_state} | Late Corrections: ${op.requested_accepted_observed_work.late_corrections.length}`));
      colGrid.appendChild(wCol);

      const rCol = createEl(doc, 'div', 'dm-ch-outcome-col');
      rCol.setAttribute('data-ch-col', 'resources');
      const res = op.actual_resource_consumption;
      rCol.appendChild(createEl(doc, 'div', 'dm-work-inspection-label', '2. Actual Resource Consumption'));
      rCol.appendChild(createEl(doc, 'div', 'dm-work-inspection-value', `Class: ${res.cost_class} | Cost: ${fmtMetric(res.cost_usd, '$')}`));
      rCol.appendChild(createEl(doc, 'div', 'dm-work-inspection-detail', `Attempts: ${res.aggregate.total_attempts} (${res.aggregate.failed_attempts} failed, ${res.aggregate.retry_count} retries, ${res.aggregate.deduplicated_spans} deduped) | Elapsed: ${fmtMetric(res.elapsed_ms)} ms`));
      if (res.cost_per_outcome?.display_allowed && res.cost_per_outcome?.value !== null) {
        rCol.appendChild(createEl(doc, 'div', 'dm-work-inspection-detail', `Cost/Outcome: $${res.cost_per_outcome.value} (${res.cost_per_outcome.status}, n=${res.cost_per_outcome.denominator})`));
      } else {
        const supEl = createEl(doc, 'div', 'dm-work-inspection-detail', `Cost/Outcome: unknown (omitted - ${res.cost_per_outcome?.suppression_reason || 'denominator unknown'})`);
        supEl.setAttribute('data-ch-cost-per-outcome-suppressed', 'true');
        rCol.appendChild(supEl);
      }
      colGrid.appendChild(rCol);

      const cCol = createEl(doc, 'div', 'dm-ch-outcome-col');
      cCol.setAttribute('data-ch-col', 'completion');
      const comp = op.independently_qualified_completion;
      cCol.appendChild(createEl(doc, 'div', 'dm-work-inspection-label', '3. Independently Qualified Completion'));
      cCol.appendChild(createEl(doc, 'div', 'dm-work-inspection-value dm-work-inspection-value--' + (comp.qualified ? 'emerald' : 'amber'), comp.status));
      cCol.appendChild(createEl(doc, 'div', 'dm-work-inspection-detail', `Qualified: ${comp.qualified ? 'yes' : 'no'} | Unrun: ${comp.unrun_checks.length} | Unmet: ${comp.unresolved_predicates.length} | Unrelated Excluded: ${comp.unrelated_receipts.length}`));
      colGrid.appendChild(cCol);

      const pCol = createEl(doc, 'div', 'dm-ch-outcome-col');
      pCol.setAttribute('data-ch-col', 'published');
      const pub = op.published_outcome;
      pCol.appendChild(createEl(doc, 'div', 'dm-work-inspection-label', '4. Published Outcome'));
      pCol.appendChild(createEl(doc, 'div', 'dm-work-inspection-value dm-work-inspection-value--' + (pub.published ? 'emerald' : 'neutral'), pub.status));
      pCol.appendChild(createEl(doc, 'div', 'dm-work-inspection-detail', pub.published_ref ? `Receipt: ${pub.published_ref} @ ${truncateText(pub.candidate_sha || '', 12)}` : pub.explanation));
      colGrid.appendChild(pCol);

      shell.appendChild(colGrid);
    }

    const rawSpanSource = state.crossHarnessMode === 'waterfall'
      ? (active._all_waterfall || active.waterfall_spans || active.spans || [])
      : (active._all_chronological || active.spans || []);

    const qLow = state.crossHarnessSearch.trim().toLowerCase();
    const visibleSpans = [];
    for (const sp of rawSpanSource) {
      if (state.crossHarnessMode === 'waterfall' && sp.parent_span_id && state.crossHarnessCollapsedParents.has(sp.parent_span_id)) continue;
      if (qLow && !`${sp.span_id} ${sp.kind} ${sp.title} ${sp.tool_name || ''}`.toLowerCase().includes(qLow)) continue;
      visibleSpans.push(sp);
    }

    const SPAN_ROW_HEIGHT = 40;
    const winSpec = computeVirtualWindow({
      totalCount: visibleSpans.length,
      rowHeight: SPAN_ROW_HEIGHT,
      maxWindow: VIRTUAL_LIST_DEFAULT_WINDOW,
      offsetIndex: state.crossHarnessWindowOffset,
    });
    state.crossHarnessWindowOffset = winSpec.start;

    if (winSpec.virtualized) {
      shell.appendChild(renderVirtualWindowBar(doc, 'cross-harness-spans', 'spans', winSpec, (nextOff) => {
        state.crossHarnessWindowOffset = nextOff;
        renderWorkspaceOnly();
      }));
    }

    const scroll = createEl(doc, 'div', 'dm-scroll-view dm-ch-scroll');
    const table = createEl(doc, 'div', 'dm-list-table dm-ch-span-table');
    table.setAttribute('data-ch-span-list', state.crossHarnessMode);

    const renderSpanSlice = (sliceWin) => {
      clearNode(table);
      if (sliceWin.virtualized && sliceWin.topSpacerPx > 0) {
        const topSpacer = createEl(doc, 'div', 'dm-virtual-spacer');
        topSpacer.setAttribute('aria-hidden', 'true');
        topSpacer.style.height = `${sliceWin.topSpacerPx}px`;
        table.appendChild(topSpacer);
      }
      for (let i = sliceWin.start; i < sliceWin.end; i++) {
        const sp = visibleSpans[i];
        const row = createEl(doc, 'div', 'dm-list-row dm-ch-span-row' + (state.crossHarnessSelectedSpanId === sp.span_id ? ' dm-ch-span-row--selected' : ''));
        row.setAttribute('data-ch-span-id', sp.span_id);
        row.setAttribute('data-ch-span-kind', sp.kind);
        row.setAttribute('data-ch-depth', String(sp.depth || 0));

        if (state.crossHarnessMode === 'waterfall' && sp.depth > 0) {
          row.style.paddingLeft = `${12 + Math.min(sp.depth, 8) * 16}px`;
        }

        if (state.crossHarnessMode === 'waterfall' && sp.has_children) {
          const toggleBtn = createEl(doc, 'button', 'dm-pill-btn dm-ch-expand-btn', state.crossHarnessCollapsedParents.has(sp.span_id) ? '+' : '-');
          toggleBtn.type = 'button';
          toggleBtn.setAttribute('data-ch-toggle-children', sp.span_id);
          toggleBtn.addEventListener('click', (ev) => {
            ev.stopPropagation?.();
            if (state.crossHarnessCollapsedParents.has(sp.span_id)) state.crossHarnessCollapsedParents.delete(sp.span_id);
            else state.crossHarnessCollapsedParents.add(sp.span_id);
            renderWorkspaceOnly();
          });
          row.appendChild(toggleBtn);
        }

        row.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', sp.kind));
        row.appendChild(createEl(doc, 'span', 'dm-task-title', sp.title));
        row.appendChild(createEl(doc, 'span', 'dm-mono-id', `${fmtMetric(sp.duration_ms)} ms`));
        row.appendChild(createEl(doc, 'span', 'dm-badge ' + (sp.independently_verified ? 'dm-badge--emerald' : 'dm-badge--neutral'), sp.independently_verified ? `Verified Proof (${sp.proof_ref})` : 'Activity Only'));

        if (sp.orphaned_parent) row.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'Orphaned'));
        if (sp.late_arrival) row.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'Late'));
        if (sp.cycle_broken) row.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--rose', 'Cycle Broken'));
        if (sp.duplicate_count > 0) row.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', `Dedup x${sp.duplicate_count + 1}`));

        row.addEventListener('click', () => {
          state.crossHarnessSelectedSpanId = sp.span_id;
          if (state.crossHarnessExpandedSpans.has(sp.span_id)) state.crossHarnessExpandedSpans.delete(sp.span_id);
          else state.crossHarnessExpandedSpans.add(sp.span_id);
          renderWorkspaceOnly();
        });
        table.appendChild(row);

        if (state.crossHarnessExpandedSpans.has(sp.span_id)) {
          const det = createEl(doc, 'div', 'dm-ch-span-detail');
          det.setAttribute('data-ch-span-detail', sp.span_id);
          det.textContent = `Ref: ${sp.stable_ref} | Seq: ${sp.seq} | Tokens in/out/cache: ${fmtMetric(sp.input_tokens)} / ${fmtMetric(sp.output_tokens)} / ${fmtMetric(sp.cache_read_tokens)} | Cost: ${fmtMetric(sp.cost_usd, '$')} (${sp.cost_basis || 'unknown'})`;
          table.appendChild(det);
        }
      }
      if (sliceWin.virtualized && sliceWin.bottomSpacerPx > 0) {
        const bottomSpacer = createEl(doc, 'div', 'dm-virtual-spacer');
        bottomSpacer.setAttribute('aria-hidden', 'true');
        bottomSpacer.style.height = `${sliceWin.bottomSpacerPx}px`;
        table.appendChild(bottomSpacer);
      }
    };

    renderSpanSlice(winSpec);
    if (winSpec.virtualized) {
      let lastStart = winSpec.start;
      scroll.addEventListener('scroll', () => {
        const nextWin = computeVirtualWindow({
          totalCount: visibleSpans.length,
          scrollTop: scroll.scrollTop || 0,
          viewportHeight: scroll.clientHeight || 600,
          rowHeight: SPAN_ROW_HEIGHT,
          maxWindow: VIRTUAL_LIST_DEFAULT_WINDOW,
        });
        if (nextWin.start !== lastStart) {
          lastStart = nextWin.start;
          state.crossHarnessWindowOffset = nextWin.start;
          renderSpanSlice(nextWin);
        }
      });
    }

    shell.addEventListener('keydown', (e) => {
      if (e.key === '/') {
        e.preventDefault?.();
        searchInput.focus?.();
      } else if (e.key === 'c') {
        handleCopyRef();
      } else if (e.key === 'Escape') {
        handleReturnSelection();
      }
    });

    scroll.appendChild(table);
    shell.appendChild(scroll);
    workspaceNode.appendChild(shell);
  }

  function renderWorkInspectionStrip(workspaceNode, inspection) {
    if (!inspection) return;
    const panel = createEl(doc, 'section', 'dm-work-inspection');
    panel.setAttribute('data-work-inspection', 'true');
    panel.setAttribute('data-read-only', 'true');
    panel.setAttribute('data-authority-boundary', inspection.host_binding?.authority_boundary || 'observation_only_not_delegation');
    panel.setAttribute('aria-label', 'Work progress and human intervention inspection');

    const hb = inspection.host_binding || {};
    const bindingRow = createEl(doc, 'div', 'dm-work-inspection-binding');
    bindingRow.setAttribute('data-work-host-binding', 'true');
    bindingRow.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', `Repo: ${hb.repository || 'unknown'}`));
    bindingRow.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', `Task: ${hb.task_id || 'none'}`));
    bindingRow.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', `Agent: ${hb.agent_id || 'unknown'}`));
    bindingRow.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', `Harness/Model: ${hb.harness || 'unknown'} / ${hb.model || 'unknown'}`));
    bindingRow.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', `Rev: ${truncateText(hb.selected_revision || 'unknown', 12)}`));
    bindingRow.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'Observation only (not delegation or authority)'));
    panel.appendChild(bindingRow);

    if (inspection.access_restricted) {
      const restricted = createEl(doc, 'div', 'dm-work-inspection-notice dm-work-inspection-notice--warn', 'Access restricted or revoked: work progress and intervention metrics are omitted.');
      restricted.setAttribute('data-work-access-restricted', 'true');
      panel.appendChild(restricted);
      workspaceNode.appendChild(panel);
      return;
    }

    if (!inspection.coverage?.complete && Array.isArray(inspection.coverage?.gaps) && inspection.coverage.gaps.length > 0) {
      const warn = createEl(doc, 'div', 'dm-work-inspection-notice dm-work-inspection-notice--warn', inspection.coverage.gaps.join(' '));
      warn.setAttribute('data-work-coverage-warning', 'true');
      panel.appendChild(warn);
    }

    const totals = inspection.totals || {};
    const iv = totals.interventions || {};
    const grid = createEl(doc, 'div', 'dm-work-inspection-grid');

    const addMetric = (attr, label, value, detail, tone = 'neutral') => {
      const card = createEl(doc, 'div', 'dm-work-inspection-card');
      card.setAttribute('data-work-metric', attr);
      card.appendChild(createEl(doc, 'div', 'dm-work-inspection-label', label));
      card.appendChild(createEl(doc, 'div', 'dm-work-inspection-value dm-work-inspection-value--' + tone, String(value)));
      if (detail) card.appendChild(createEl(doc, 'div', 'dm-work-inspection-detail', detail));
      grid.appendChild(card);
    };

    const ttv = inspection.measured_effort_and_latency?.time_to_verified_completion_ms;
    const ttvText = ttv && ttv.status === 'observed' ? formatMeasuredDuration(ttv.value) : 'unknown';
    addMetric(
      'verified_outcome',
      'Verified Outcomes',
      `${totals.verified_complete || 0}/${totals.work_items || 0}`,
      `Accepted facts: ${totals.accepted_facts || 0} | Avg time to verified: ${ttvText} (${ttv?.denominator || 'unknown'}, ${ttv?.provenance || 'unknown'})`,
      (totals.accepted_facts || 0) > 0 ? 'emerald' : 'neutral',
    );

    addMetric(
      'obligations_and_friction',
      'Obligations & Friction',
      `${totals.outstanding_obligations || 0} obligations`,
      `Pub pending: ${totals.publication_pending || 0} | Repeated unchanged failure: ${totals.repeated_failure_no_progress || 0} | Legitimate waiting: ${totals.legitimate_waiting || 0} | Resumed: ${totals.resumed_after_crash || 0}`,
      (totals.repeated_failure_no_progress || 0) > 0 || (totals.publication_pending || 0) > 0 ? 'amber' : 'neutral',
    );

    addMetric(
      'human_interventions',
      'Human Interventions',
      `${iv.avoidable_repair || 0} avoidable / ${iv.required_authority || 0} authority`,
      `Clarification: ${iv.required_clarification || 0} | Unknown cause: ${iv.unknown_cause || 0} | Coverage: ${inspection.coverage?.status || 'unknown'}`,
      (iv.avoidable_repair || 0) > 0 ? 'rose' : 'neutral',
    );

    const repair = inspection.measured_effort_and_latency?.operator_repair_ms;
    const verLat = inspection.measured_effort_and_latency?.verification_latency_ms;
    addMetric(
      'measured_effort_latency',
      'Measured Effort & Latency',
      repair && repair.status === 'observed' ? `Repair ${formatMeasuredDuration(repair.value)}` : 'Repair: unknown',
      `Repair denom: ${repair?.denominator || 'unknown'} (${repair?.provenance || 'unknown'}) | Verify latency: ${verLat && verLat.status === 'observed' ? formatMeasuredDuration(verLat.value) : 'unknown'} (${verLat?.denominator || 'unknown'})`,
      'neutral',
    );

    panel.appendChild(grid);
    const disclaimer = createEl(doc, 'div', 'dm-work-inspection-disclaimer', inspection.low_intervention_disclaimer || 'A low human intervention count is not evidence of quality.');
    disclaimer.setAttribute('data-work-low-intervention-disclaimer', 'true');
    panel.appendChild(disclaimer);
    workspaceNode.appendChild(panel);
  }

  function renderWorkLens(workspaceNode) {
    const snap = state.snapshot;
    const inspection = projectWorkInspection(snap, {
      activityEvents: state.activityEvents,
      repoId: state.selectedRepoId || snap.source?.repository || '',
      selectedTaskId: state.selectedTaskId || '',
      selectedRevision: snap.source?.head_sha || snap.cockpit_overview?.observation?.head_sha || '',
      auth: options.workInspectionAuth || (state.remoteAuthError ? { mode: 'hosted', authorized: false, revoked: true } : { mode: 'local', authorized: true }),
      hostBinding: options.hostBinding || null,
    });
    const inspectionByTaskId = new Map(inspection.items.map((it) => [it.task_id, it]));

    const sub = createEl(doc, 'div', 'dm-subbar');
    const left = createEl(doc, 'div', 'dm-subbar-group');
    const search = createEl(doc, 'input', 'dm-input');
    search.type = 'search';
    search.placeholder = 'Filter tasks…';
    search.value = state.search;
    search.setAttribute('aria-label', 'Filter work items');
    search.setAttribute('data-observation-filter', 'work');
    search.addEventListener('input', (e) => { state.search = e.target.value; state.workListWindowOffset = 0; renderWorkspaceOnly(); });
    left.appendChild(search);

    for (const f of [
      { id: 'all', lbl: `All (${snap.tasks.length})` },
      { id: 'verified', lbl: `Verified (${snap.summary.tasks_verified_done || 0})` },
      { id: 'claimed_unverified', lbl: `Claimed-Only (${snap.summary.tasks_claimed_done || 0})` },
      { id: 'active_lease', lbl: `Active Lease (${snap.summary.tasks_active_leased || 0})` },
      { id: 'stale_lease', lbl: `Stale Lease (${snap.summary.tasks_stale_leased || 0})` },
    ]) {
      const pill = createEl(doc, 'button', 'dm-pill-btn' + (state.workVerifyFilter === f.id ? ' dm-pill-btn--active' : ''), f.lbl);
      pill.type = 'button';
      pill.addEventListener('click', () => { state.workVerifyFilter = f.id; state.workListWindowOffset = 0; renderWorkspaceOnly(); });
      left.appendChild(pill);
    }
    sub.appendChild(left);

    const right = createEl(doc, 'div', 'dm-subbar-group');
    for (const v of [{ id: 'board', lbl: 'Board' }, { id: 'list', lbl: 'List' }, { id: 'execution', lbl: 'Execution' }]) {
      const btn = createEl(doc, 'button', 'dm-btn' + (state.workView === v.id ? ' dm-btn--active' : ''), v.lbl);
      btn.type = 'button';
      btn.setAttribute('data-work-view', v.id);
      btn.addEventListener('click', () => {
        if (v.id === 'execution' && state.workView !== 'execution') {
          state.crossHarnessPriorSelection = {
            lens: state.lens,
            workView: state.workView,
            selectedTaskId: state.selectedTaskId || '',
            workVerifyFilter: state.workVerifyFilter,
            search: state.search,
          };
        }
        state.workView = v.id;
        renderWorkspaceOnly();
      });
      right.appendChild(btn);
    }
    sub.appendChild(right);
    workspaceNode.appendChild(sub);
    renderWorkInspectionStrip(workspaceNode, inspection);

    if (inspection.access_restricted) {
      return;
    }

    if (state.workView === 'execution') {
      renderCrossHarnessWorkExecution(workspaceNode, snap);
      return;
    }

    const tasks = snap.tasks.filter((t) => {
      if (state.workVerifyFilter === 'verified' && t.verification_state !== 'verified') return false;
      if (state.workVerifyFilter === 'claimed_unverified' && !((t.status === 'done' || t.status === 'closed') && t.verification_state !== 'verified')) return false;
      if (state.workVerifyFilter === 'active_lease' && t.lease_state !== 'active') return false;
      if (state.workVerifyFilter === 'stale_lease' && t.lease_state !== 'stale') return false;
      return matchesSearch(t.id, t.title, t.description, t.owner, t.assigned_to, (t.tags || []).join(' '), t.component);
    });

    if (tasks.length === 0) {
      const scroll = createEl(doc, 'div', 'dm-scroll-view');
      scroll.appendChild(renderEmpty('No work items match current filter', 'Adjust search or verification filters to inspect all recorded tasks.'));
      workspaceNode.appendChild(scroll);
      return;
    }

    const currentView = currentSnapshotView();
    const verifiedText = currentView ? '✓ Verified' : 'Verified in snapshot';
    const verifiedTone = currentView ? 'emerald' : 'amber';
    if (state.workView === 'list') {
      const TASK_ROW_HEIGHT = 44;
      const winSpec = computeVirtualWindow({
        totalCount: tasks.length,
        rowHeight: TASK_ROW_HEIGHT,
        maxWindow: VIRTUAL_LIST_DEFAULT_WINDOW,
        offsetIndex: state.workListWindowOffset,
      });
      state.workListWindowOffset = winSpec.start;

      if (winSpec.virtualized) {
        workspaceNode.appendChild(renderVirtualWindowBar(doc, 'tasks', 'tasks', winSpec, (nextOffset) => {
          state.workListWindowOffset = nextOffset;
          renderWorkspaceOnly();
        }));
      }

      const scroll = createEl(doc, 'div', 'dm-scroll-view');
      const table = createEl(doc, 'div', 'dm-list-table');
      const renderTaskSlice = (sliceWin) => {
        clearNode(table);
        if (sliceWin.virtualized && sliceWin.topSpacerPx > 0) {
          const topSpacer = createEl(doc, 'div', 'dm-virtual-spacer');
          topSpacer.setAttribute('aria-hidden', 'true');
          topSpacer.style.height = `${sliceWin.topSpacerPx}px`;
          table.appendChild(topSpacer);
        }
        for (let idx = sliceWin.start; idx < sliceWin.end; idx++) {
          const t = tasks[idx];
          const row = createEl(doc, 'div', 'dm-list-row');
          row.appendChild(createEl(doc, 'span', 'dm-mono-id', t.id));
          const verLabel = (t.status === 'done' || t.status === 'closed')
            ? (t.verification_state === 'verified' ? verifiedText : '! Claimed-Only')
            : t.status;
          const verTone = (t.status === 'done' || t.status === 'closed')
            ? (t.verification_state === 'verified' ? verifiedTone : 'amber')
            : statusTone(t.status);
          row.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + verTone, verLabel));
          row.appendChild(createEl(doc, 'span', 'dm-task-title', t.title));
          row.appendChild(createEl(doc, 'span', 'dm-mono-id', t.assigned_to || t.owner || 'unassigned'));
          row.appendChild(t.lease_state && t.lease_state !== 'none'
            ? createEl(doc, 'span', 'dm-mono-id', 'lease:' + t.lease_state)
            : createAgeLabel(doc, 'span', 'dm-mono-id', t.updated_at));
          row.addEventListener('click', () => openInspector('task', t.title || t.id, t));
          table.appendChild(row);
        }
        if (sliceWin.virtualized && sliceWin.bottomSpacerPx > 0) {
          const bottomSpacer = createEl(doc, 'div', 'dm-virtual-spacer');
          bottomSpacer.setAttribute('aria-hidden', 'true');
          bottomSpacer.style.height = `${sliceWin.bottomSpacerPx}px`;
          table.appendChild(bottomSpacer);
        }
      };

      renderTaskSlice(winSpec);
      if (winSpec.virtualized) {
        let lastStart = winSpec.start;
        scroll.addEventListener('scroll', () => {
          const nextWin = computeVirtualWindow({
            totalCount: tasks.length,
            scrollTop: scroll.scrollTop || 0,
            viewportHeight: scroll.clientHeight || 600,
            rowHeight: TASK_ROW_HEIGHT,
            maxWindow: VIRTUAL_LIST_DEFAULT_WINDOW,
          });
          if (nextWin.start !== lastStart) {
            lastStart = nextWin.start;
            state.workListWindowOffset = nextWin.start;
            renderTaskSlice(nextWin);
          }
        });
      }
      scroll.appendChild(table);
      workspaceNode.appendChild(scroll);
      return;
    }


    const columns = [
      { id: 'open', title: 'Open', tone: 'neutral', items: [] },
      { id: 'active_lease', title: currentView ? 'Active Lease' : 'Lease Active in Snapshot', tone: verifiedTone, items: [] },
      { id: 'claimed_blocked', title: 'Claimed / Blocked', tone: 'amber', items: [] },
      { id: 'verified_done', title: currentView ? 'Verified Done' : 'Verified in Snapshot', tone: verifiedTone, items: [] },
    ];
    for (const t of tasks) {
      const isDone = t.status === 'done' || t.status === 'closed';
      if (isDone && t.verification_state === 'verified') {
        columns[3].items.push(t);
      } else if (t.status === 'blocked' || (isDone && t.verification_state !== 'verified')) {
        columns[2].items.push(t);
      } else if (t.status === 'in_progress' || t.lease_state === 'active') {
        columns[1].items.push(t);
      } else {
        columns[0].items.push(t);
      }
    }

    const boardScroll = createEl(doc, 'div', 'dm-board-scroll');
    const board = createEl(doc, 'div', 'dm-board');
    for (const col of columns) {
      const colEl = createEl(doc, 'section', 'dm-column');
      colEl.setAttribute('data-work-col', col.id);

      const head = createEl(doc, 'div', 'dm-column-head');
      head.appendChild(createEl(doc, 'span', '', col.title));
      head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + col.tone, String(col.items.length)));
      colEl.appendChild(head);

      const body = createEl(doc, 'div', 'dm-column-cards');
      if (col.items.length === 0) {
        body.appendChild(createEl(doc, 'div', 'dm-agent-task', 'No items in this column.'));
      }
      for (const t of col.items.slice(0, 80)) {
        const card = createEl(doc, 'article', 'dm-task-card');
        const top = createEl(doc, 'div', 'dm-task-top');
        top.appendChild(createEl(doc, 'span', '', truncateText(t.id, 20)));
        top.appendChild(createEl(doc, 'span', '', t.priority || 'medium'));
        card.appendChild(top);

        card.appendChild(createEl(doc, 'div', 'dm-task-title', t.title));

        const tags = createEl(doc, 'div', 'dm-task-tags');
        const workItem = inspectionByTaskId.get(t.id) || null;
        if (workItem?.verified_outcome === 'publication_pending') {
          tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'Publication Pending'));
        } else if ((t.status === 'done' || t.status === 'closed') && t.verification_state !== 'verified') {
          tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', '! Claimed-Only'));
        } else if (workItem?.repeated_failures?.no_progress_loop) {
          tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--rose', 'Repeated Failure (Unchanged Inputs)'));
        } else if (workItem?.legitimate_waiting?.active) {
          tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', `Waiting (${workItem.legitimate_waiting.reasons.join(', ')})`));
        } else if (t.status === 'blocked') {
          tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--rose', '✕ Blocked'));
        } else if (t.verification_state === 'verified') {
          tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + verifiedTone, verifiedText));
        }
        if (workItem?.independent_progress?.crashed_and_resumed) {
          tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', 'Resumed After Crash'));
        }
        if ((workItem?.human_interventions?.avoidable_repair || 0) > 0) {
          tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--rose', `Avoidable Repair: ${workItem.human_interventions.avoidable_repair}`));
        }
        if ((workItem?.human_interventions?.required_authority || 0) > 0) {
          tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', `Required Authority: ${workItem.human_interventions.required_authority}`));
        }
        if (t.lease_state === 'active') {
          tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + verifiedTone, currentView ? 'Active Lease' : 'Lease active in snapshot'));
        } else if (t.lease_state === 'stale') {
          tags.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'Stale Lease'));
        }
        for (const tg of (t.tags || []).slice(0, 3)) {
          tags.appendChild(createEl(doc, 'span', 'dm-tag', tg));
        }
        if (tags.children.length > 0) card.appendChild(tags);

        const foot = createEl(doc, 'div', 'dm-task-footer');
        foot.appendChild(createEl(doc, 'span', '', truncateText(t.assigned_to || t.owner || 'unassigned', 18)));
        foot.appendChild(createAgeLabel(doc, 'span', '', t.updated_at));
        card.appendChild(foot);

        card.addEventListener('click', () => openInspector('task', t.title || t.id, t));
        body.appendChild(card);
      }
      if (col.items.length > 80) {
        const capNotice = createEl(
          doc,
          'div',
          'dm-agent-task',
          `Showing 80 of ${col.items.length} items. Switch to List view for bounded navigation.`,
        );
        capNotice.setAttribute('data-column-truncated', col.id);
        body.appendChild(capNotice);
      }
      colEl.appendChild(body);
      board.appendChild(colEl);
    }
    boardScroll.appendChild(board);
    workspaceNode.appendChild(boardScroll);
  }




  function auditedSequenceBounds({ first, last }) {
    const decimal = /^[1-9]\d{0,18}$/;
    if (typeof first !== 'string' || typeof last !== 'string' || !decimal.test(first) || !decimal.test(last)) return null;
    const range = { first: BigInt(first), last: BigInt(last) };
    return range.first <= range.last && range.last <= 9223372036854775807n ? range : null;
  }

  function formatSequenceRange({ first, last }) {
    return first === last ? `#${first}` : `#${first}–#${last}`;
  }

  function renderSparklineSvg(buckets) {
    const vals = (Array.isArray(buckets) && buckets.length >= 2) ? buckets : [0, 0, 0, 0, 0, 0, 0, 0];
    const maxVal = Math.max(1, ...vals);
    const w = 110;
    const h = 22;
    const svg = createSvg(doc, 'svg', {
      class: 'dm-sparkline-svg',
      viewBox: `0 0 ${w} ${h}`,
      role: 'img',
      'aria-label': 'Event velocity sparkline',
    });
    const pts = vals.map((v, idx) => [
      ((idx / (vals.length - 1)) * w).toFixed(1),
      (h - 2 - ((v / maxVal) * (h - 4))).toFixed(1),
    ]);
    const lineD = 'M ' + pts.map((p) => p.join(' ')).join(' L ');
    svg.appendChild(createSvg(doc, 'path', { d: `${lineD} L ${w} ${h} L 0 ${h} Z`, class: 'dm-sparkline-area' }));
    svg.appendChild(createSvg(doc, 'path', { d: lineD, class: 'dm-sparkline-line' }));
    return svg;
  }

  function renderPulseLens(workspaceNode) {
    const view = getActiveActivityView();
    const isFrozen = Boolean(state.activityFrozenAt && state.activityFrozenView);
    const hasActivityFeed = Boolean(state.activityData || isFrozen);
    const rawEvents = hasActivityFeed ? (view.events || []) : state.snapshot.events;
    const objectives = Array.isArray(view.objectives) ? view.objectives : [];
    const signals = Array.isArray(view.signals) ? view.signals : [];
    const dims = view.dimensions || null;
    const coverage = state.snapshot.event_coverage;
    if (coverage && Number.isSafeInteger(coverage.sampled_rows) && coverage.sampled_rows >= 0) {
      const details = createEl(doc, 'details', 'dm-subbar');
      details.open = state.eventCoverageOpen;
      details.addEventListener('toggle', () => {
        if (details.isConnected) state.eventCoverageOpen = details.open;
      });
      const counts = [coverage.gap_count, coverage.duplicate_ids, coverage.duplicate_positions,
        coverage.unusable_rows, coverage.invalid_payloads]
        .map((count) => Number.isSafeInteger(count) && count > 0 ? count : 0);
      const unresolved = counts.some((count) => count > 0);
      details.appendChild(createEl(doc, 'summary', 'dm-subbar-group',
        unresolved ? 'Event history has unresolved coverage' : 'Event history coverage'));
      const limit = coverage.older_rows_unchecked === true ? ' Older rows were outside the sample.' : '';
      details.appendChild(createEl(doc, 'p', 'dm-subbar-group',
        `Checked ${coverage.sampled_rows} event rows by stream before display filtering.${limit}`));
      const windows = createEl(doc, 'ul', 'dm-subbar-group dm-event-stream-windows');
      windows.setAttribute('aria-label', 'Sampled event stream ranges');
      windows.tabIndex = 0;
      for (const sampled of (Array.isArray(coverage.stream_windows) ? coverage.stream_windows.slice(0, 24) : [])) {
        if (!sampled || typeof sampled.stream !== 'string' || !/^[A-Za-z0-9_.-]{1,64}$/.test(sampled.stream)) continue;
        const interval = auditedSequenceBounds(sampled);
        const rows = sampled.sampled_rows;
        if (!interval || !Number.isSafeInteger(rows) || rows < 1 || rows > coverage.sampled_rows) continue;
        windows.appendChild(createEl(doc, 'li', 'dm-mono-id',
          `${sampled.stream} ${formatSequenceRange(interval)} · ${rows} sampled row${rows === 1 ? '' : 's'}`));
      }
      if (windows.firstChild) {
        details.appendChild(createEl(doc, 'p', 'dm-subbar-group', 'Sampled sequence ranges'));
        details.appendChild(windows);
      }
      if (coverage.stream_windows_limited === true) {
        details.appendChild(createEl(doc, 'p', 'dm-subbar-group', 'Additional stream ranges unavailable.'));
      }
      if (unresolved) {
        const [gaps, ids, positions, unusable, invalidPayloads] = counts;
        const findings = [];
        if (gaps) findings.push(`${gaps} unresolved sequence range${gaps === 1 ? '' : 's'}`);
        if (ids) findings.push(`${ids} repeated event ID${ids === 1 ? '' : 's'}`);
        if (positions) findings.push(`${positions} repeated stream position${positions === 1 ? '' : 's'}`);
        if (unusable) findings.push(`${unusable} unusable row${unusable === 1 ? '' : 's'}`);
        if (invalidPayloads) findings.push(`${invalidPayloads} invalid event payload${invalidPayloads === 1 ? '' : 's'}`);
        details.appendChild(createEl(doc, 'p', 'dm-subbar-group', findings.join(' · ')));
        const ranges = createEl(doc, 'ul', 'dm-subbar-group');
        for (const gap of (Array.isArray(coverage.gaps) ? coverage.gaps.slice(0, 24) : [])) {
          const interval = gap && auditedSequenceBounds(gap);
          if (!interval) continue;
          const stream = typeof gap.stream === 'string' && /^[A-Za-z0-9_.-]{1,64}$/.test(gap.stream)
            ? gap.stream : 'Unnamed stream';
          ranges.appendChild(createEl(doc, 'li', 'dm-mono-id', `${stream} ${formatSequenceRange(interval)}`));
        }
        if (ranges.firstChild) details.appendChild(ranges);
      }
      workspaceNode.appendChild(details);
    }
    if (hasUnexaminedEventRanges()) {
      const { ranges, limited } = state.eventSequenceCoverage;
      const notice = createEl(doc, 'details', 'dm-subbar');
      notice.appendChild(createEl(doc, 'summary', 'dm-subbar-group', 'Unexamined between observations'));
      const list = createEl(doc, 'ul', 'dm-subbar-group dm-event-stream-windows');
      list.setAttribute('aria-label', 'Unexamined event sequence ranges');
      list.tabIndex = 0;
      for (const range of ranges) {
        list.appendChild(createEl(doc, 'li', 'dm-mono-id', `${range.stream} ${formatSequenceRange(range)}`));
      }
      if (list.firstChild) notice.appendChild(list);
      if (limited) notice.appendChild(createEl(doc, 'p', 'dm-subbar-group', 'Additional unexamined ranges exceed the display limit.'));
      workspaceNode.appendChild(notice);
    }

    if (isFrozen) {
      const banner = createEl(doc, 'div', 'dm-subbar dm-activity-frozen-banner');
      banner.setAttribute('data-activity-frozen-banner', 'true');
      banner.setAttribute('role', 'status');
      const queuedNote = state.activityPendingLiveCount > 0
        ? ` · ${state.activityPendingLiveCount} newer live event${state.activityPendingLiveCount === 1 ? '' : 's'} queued (frozen view unchanged)`
        : ' · Live updates paused for this frozen timeline view';
      banner.appendChild(createEl(doc, 'span', 'dm-mono-id', `Frozen snapshot at ${state.activityFrozenAt}${queuedNote}`));
      const unfreezeBtn = createEl(doc, 'button', 'dm-pill-btn dm-pill-btn--active', 'Resume live');
      unfreezeBtn.type = 'button';
      unfreezeBtn.setAttribute('data-activity-unfreeze', 'true');
      unfreezeBtn.addEventListener('click', () => toggleActivityFreeze());
      banner.appendChild(unfreezeBtn);
      workspaceNode.appendChild(banner);
    }

    if (state.activityError) {
      const errBar = createEl(doc, 'div', 'dm-subbar');
      errBar.setAttribute('role', 'status');
      errBar.appendChild(createEl(doc, 'span', 'dm-mono-id', state.activityError));
      workspaceNode.appendChild(errBar);
    }


    const sub = createEl(doc, 'div', 'dm-subbar');
    const left = createEl(doc, 'div', 'dm-subbar-group');

    const search = createEl(doc, 'input', 'dm-input');
    search.type = 'search';
    search.placeholder = 'Filter events...';
    search.value = state.search;
    search.setAttribute('aria-label', 'Filter events');
    search.setAttribute('data-observation-filter', 'pulse');
    search.addEventListener('input', (e) => { state.search = e.target.value; state.pulseWindowOffset = 0; renderWorkspaceOnly(); });
    left.appendChild(search);

    const tierCounts = {
      milestone: rawEvents.filter((e) => !e.tier || e.tier === 'milestone').length,
      heartbeat: rawEvents.filter((e) => e.tier === 'heartbeat').length,
      system: rawEvents.filter((e) => e.tier === 'system').length,
      all: rawEvents.length,
    };
    for (const tier of [
      { id: 'milestone', label: `Milestones (${tierCounts.milestone})` },
      { id: 'heartbeat', label: `Heartbeats (${tierCounts.heartbeat})` },
      { id: 'system', label: `System (${tierCounts.system})` },
      { id: 'all', label: `All (${tierCounts.all})` },
    ]) {
      const pill = createEl(doc, 'button', 'dm-pill-btn' + (state.tierFilter === tier.id ? ' dm-pill-btn--active' : ''), tier.label);
      pill.type = 'button';
      pill.setAttribute('data-tier', tier.id);
      pill.addEventListener('click', () => { state.tierFilter = tier.id; state.pulseWindowOffset = 0; renderWorkspaceOnly(); });
      left.appendChild(pill);
    }
    sub.appendChild(left);

    const right = createEl(doc, 'div', 'dm-subbar-group');
    const freezeBtn = createEl(doc, 'button', 'dm-pill-btn' + (isFrozen ? ' dm-pill-btn--active' : ''), isFrozen ? 'Unfreeze' : 'Freeze snapshot');
    freezeBtn.type = 'button';
    freezeBtn.setAttribute('data-activity-freeze', String(isFrozen));
    freezeBtn.setAttribute('aria-pressed', String(isFrozen));
    freezeBtn.addEventListener('click', () => toggleActivityFreeze());
    right.appendChild(freezeBtn);

    right.appendChild(renderSparklineSvg(state.snapshot.summary.activity_buckets));
    const seqs = rawEvents.map((e) => Number(e.seq || 0)).filter((n) => n > 0);
    if (seqs.length >= 2) {
      const minSeq = Math.min(...seqs);
      const maxSeq = Math.max(...seqs);
      const currentSeq = state.scrubSeq === null ? maxSeq : Math.max(minSeq, Math.min(maxSeq, state.scrubSeq));
      const range = createEl(doc, 'input', 'dm-scrubber-range');
      range.type = 'range';
      range.min = String(minSeq);
      range.max = String(maxSeq);
      range.value = String(currentSeq);
      range.setAttribute('aria-label', 'Scrub event sequence');
      range.addEventListener('input', (e) => {
        const val = Number(e.target.value);
        state.scrubSeq = val >= maxSeq ? null : val;
        renderWorkspaceOnly();
      });
      right.appendChild(range);
      right.appendChild(createEl(doc, 'span', 'dm-mono-id', '#' + currentSeq));
      const liveBtn = createEl(doc, 'button', 'dm-pill-btn' + (state.scrubSeq === null ? ' dm-pill-btn--active' : ''), observationTailLabel());
      liveBtn.type = 'button';
      liveBtn.addEventListener('click', () => { state.scrubSeq = null; renderWorkspaceOnly(); });
      right.appendChild(liveBtn);
    }
    sub.appendChild(right);
    workspaceNode.appendChild(sub);


    const filterBar = createEl(doc, 'div', 'dm-subbar dm-activity-controls');
    const winGroup = createEl(doc, 'div', 'dm-subbar-group');
    winGroup.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Window:'));
    for (const w of ACTIVITY_WINDOWS) {
      const active = state.activityWindowFilter === w.id;
      const btn = createEl(doc, 'button', 'dm-pill-btn' + (active ? ' dm-pill-btn--active' : ''), w.label);
      btn.type = 'button';
      btn.setAttribute('data-activity-window', w.id || 'all');
      btn.addEventListener('click', () => {
        state.activityWindowFilter = w.id;
        if (typeof options.fetchActivity === 'function' && !state.activityFrozenAt) {
          refreshActivity({ incremental: false, silent: false });
        } else {
          renderWorkspaceOnly();
        }
      });
      winGroup.appendChild(btn);
    }

    const agentIds = Array.from(new Set([
      ...objectives.map((o) => o.agent_id).filter(Boolean),
      ...rawEvents.map((e) => e.actor).filter((a) => a && a !== 'decapod' && a !== 'unknown'),
    ])).sort();
    const agentSel = createEl(doc, 'select', 'dm-select dm-activity-agent-select');
    agentSel.setAttribute('aria-label', 'Filter by agent');
    agentSel.setAttribute('data-activity-agent-filter', 'true');
    const allOpt = createEl(doc, 'option', '', 'All agents');
    allOpt.value = '';
    allOpt.selected = state.activityAgentFilter === '';
    agentSel.appendChild(allOpt);
    for (const aid of agentIds) {
      const opt = createEl(doc, 'option', '', aid);
      opt.value = aid;
      opt.selected = state.activityAgentFilter === aid;
      agentSel.appendChild(opt);
    }
    agentSel.addEventListener('change', (e) => {
      state.activityAgentFilter = e.target.value || '';
      if (typeof options.fetchActivity === 'function' && !state.activityFrozenAt) {
        refreshActivity({ incremental: false, silent: false });
      } else {
        renderWorkspaceOnly();
      }
    });
    winGroup.appendChild(agentSel);
    filterBar.appendChild(winGroup);

    const kindGroup = createEl(doc, 'div', 'dm-subbar-group');
    for (const k of ACTIVITY_KINDS) {
      const active = state.activityKindFilter === k.id;
      const btn = createEl(doc, 'button', 'dm-pill-btn' + (active ? ' dm-pill-btn--active' : ''), k.label);
      btn.type = 'button';
      btn.setAttribute('data-activity-kind', k.id);
      btn.addEventListener('click', () => {
        state.activityKindFilter = k.id;
        if (typeof options.fetchActivity === 'function' && !state.activityFrozenAt) {
          refreshActivity({ incremental: false, silent: false });
        } else {
          renderWorkspaceOnly();
        }
      });
      kindGroup.appendChild(btn);
    }
    filterBar.appendChild(kindGroup);
    workspaceNode.appendChild(filterBar);

    const scroll = createEl(doc, 'div', 'dm-scroll-view');



    const filteredObjectives = objectives.filter((obj) => !state.activityAgentFilter || obj.agent_id === state.activityAgentFilter);
    if (filteredObjectives.length > 0) {
      const objSection = createEl(doc, 'section', 'dm-activity-section dm-activity-objectives');
      objSection.setAttribute('data-activity-section', 'objectives');
      objSection.setAttribute('aria-label', 'Governed agent objectives');
      const secHead = createEl(doc, 'div', 'dm-activity-section-head');
      secHead.appendChild(createEl(doc, 'h3', 'dm-activity-section-title', `Governed Agent Objectives (${filteredObjectives.length})`));
      if (view.source?.source_identity) {
        secHead.appendChild(createEl(doc, 'span', 'dm-mono-id', view.source.source_identity));
      }
      objSection.appendChild(secHead);

      const grid = createEl(doc, 'div', 'dm-activity-objectives-grid');
      for (const obj of filteredObjectives) {
        const isUnknown = obj.objective_status !== 'recorded' || !obj.objective || obj.objective === 'unknown';
        const card = createEl(doc, 'article', 'dm-objective-card' + (isUnknown ? ' dm-objective-card--unknown' : ''));
        card.setAttribute('data-agent-id', obj.agent_id || '');
        card.setAttribute('data-objective-status', isUnknown ? 'unknown' : 'recorded');

        const head = createEl(doc, 'div', 'dm-objective-head');
        head.appendChild(createEl(doc, 'span', 'dm-event-actor', obj.agent_id || 'unknown'));
        head.appendChild(createEl(doc, 'span', 'dm-badge', obj.presence_status || 'unknown'));
        head.appendChild(createEl(doc, 'span', 'dm-badge' + (isUnknown ? ' dm-badge--amber' : ''), isUnknown ? 'Objective: unknown' : 'Recorded objective'));
        if (obj.custody_state) {
          head.appendChild(createEl(doc, 'span', 'dm-mono-id', 'custody:' + obj.custody_state));
        }
        card.appendChild(head);

        card.appendChild(createEl(doc, 'div', 'dm-objective-text', isUnknown ? 'unknown' : obj.objective));

        const meta = createEl(doc, 'div', 'dm-objective-meta');
        if (obj.objective_task_id) meta.appendChild(createEl(doc, 'span', 'dm-mono-id', obj.objective_task_id));
        if (obj.task_status && obj.task_status !== 'unknown') meta.appendChild(createEl(doc, 'span', 'dm-mono-id', 'task:' + obj.task_status));
        if (obj.workspace_branch) meta.appendChild(createEl(doc, 'span', 'dm-mono-id', obj.workspace_branch));
        if (meta.firstChild) card.appendChild(meta);

        const factsCount = Array.isArray(obj.observed_facts) ? obj.observed_facts.length : 0;
        const hypCount = Array.isArray(obj.hypotheses) ? obj.hypotheses.length : 0;
        card.appendChild(createEl(doc, 'div', 'dm-objective-epistemic',
          `Observed facts: ${factsCount} · Hypotheses: ${hypCount === 0 ? 'none recorded' : hypCount}`));
        if (obj.epistemic_notice) {
          card.appendChild(createEl(doc, 'div', 'dm-objective-notice', obj.epistemic_notice));
        }
        card.addEventListener('click', () => openInspector('agent_objective', obj.agent_id || 'agent', obj));
        grid.appendChild(card);
      }
      objSection.appendChild(grid);
      scroll.appendChild(objSection);
    }


    if (signals.length > 0 || (dims && hasActivityFeed)) {
      const sigSection = createEl(doc, 'section', 'dm-activity-section dm-activity-signals');
      sigSection.setAttribute('data-activity-section', 'signals');
      sigSection.setAttribute('aria-label', 'Engineering intelligence signals');
      const sigHead = createEl(doc, 'div', 'dm-activity-section-head');
      sigHead.appendChild(createEl(doc, 'h3', 'dm-activity-section-title', 'Meaningful Pulse Signals'));
      if (dims) {
        const dimStrip = createEl(doc, 'div', 'dm-activity-dimensions');
        dimStrip.appendChild(createEl(doc, 'span', 'dm-mono-id', `Activity: ${dims.activity_events || 0}`));
        dimStrip.appendChild(createEl(doc, 'span', 'dm-mono-id', `Completion: ${dims.completed_tasks || 0}`));
        dimStrip.appendChild(createEl(doc, 'span', 'dm-mono-id', `Assurance verified: ${dims.verified_tasks || 0} / claimed-only: ${dims.claimed_unverified_tasks || 0}`));
        dimStrip.appendChild(createEl(doc, 'span', 'dm-mono-id', `Human attention: ${dims.human_attention_count || 0}`));
        sigHead.appendChild(dimStrip);
      }
      sigSection.appendChild(sigHead);

      if (signals.length > 0) {
        const sigList = createEl(doc, 'div', 'dm-activity-signals-list');
        for (const sig of signals) {
          const card = createEl(doc, 'article', 'dm-signal-card');
          card.setAttribute('data-signal-kind', sig.kind || '');
          card.setAttribute('data-signal-dimension', sig.dimension || '');
          const head = createEl(doc, 'div', 'dm-objective-head');
          head.appendChild(createEl(doc, 'span', 'dm-badge', sig.dimension || 'assurance'));
          head.appendChild(createEl(doc, 'span', 'dm-mono-id', `${sig.numerator}/${sig.denominator}`));
          if (sig.time_window) head.appendChild(createEl(doc, 'span', 'dm-mono-id', sig.time_window));
          card.appendChild(head);
          card.appendChild(createEl(doc, 'div', 'dm-signal-title', sig.title || sig.kind));
          if (sig.uncertainty) card.appendChild(createEl(doc, 'div', 'dm-objective-notice', sig.uncertainty));
          card.addEventListener('click', () => openInspector('pulse_signal', sig.title || sig.signal_id, sig));
          sigList.appendChild(card);
        }
        sigSection.appendChild(sigList);
      }
      scroll.appendChild(sigSection);
    }


    const nowRefMs = isFrozen ? Date.parse(state.activityFrozenAt) : Date.now();
    const windowCutoffMs = (() => {
      if (!state.activityWindowFilter || !Number.isFinite(nowRefMs)) return 0;
      const durations = { '15m': 15 * 60e3, '1h': 3600e3, '6h': 6 * 3600e3, '24h': 24 * 3600e3, '7d': 7 * 24 * 3600e3 };
      const delta = durations[state.activityWindowFilter];
      return delta ? nowRefMs - delta : 0;
    })();

    const filtered = rawEvents.filter((ev) => {
      const evTier = ev.tier || 'milestone';
      if (state.tierFilter !== 'all' && evTier !== state.tierFilter) return false;
      if (state.scrubSeq !== null && Number(ev.seq || 0) > state.scrubSeq) return false;
      const evKind = ev.activity_kind || inferSnapshotActivityKind(ev);
      if (state.activityKindFilter !== 'all' && evKind !== state.activityKindFilter) return false;
      if (state.activityAgentFilter && ev.actor !== state.activityAgentFilter && ev.target_agent !== state.activityAgentFilter) return false;
      if (windowCutoffMs > 0) {
        const tsMs = activityTimestampMs(ev);
        if (tsMs > 0 && tsMs < windowCutoffMs) return false;
      }
      return matchesSearch(
        ev.summary,
        ev.kind,
        ev.event_type,
        evKind,
        ev.actor,
        ev.target_agent,
        ev.task_id,
        ev.stream,
        ev.event_id,
        ev.record_id,
        ev.event_identity,
        ev.action_ledger?.receipt_ref,
        ev.action_ledger?.idempotency_key,
      );
    });

    if (filtered.length === 0) {
      scroll.appendChild(renderEmpty('No matching events in this tier/window', 'Switch signal tier (Milestones / Heartbeats / System), adjust activity filters, or snap the scrubber to LIVE.'));
      workspaceNode.appendChild(scroll);
      return;
    }

    const EVENT_ROW_HEIGHT = 72;
    const winSpec = computeVirtualWindow({
      totalCount: filtered.length,
      rowHeight: EVENT_ROW_HEIGHT,
      maxWindow: VIRTUAL_LIST_DEFAULT_WINDOW,
      offsetIndex: state.pulseWindowOffset,
    });
    state.pulseWindowOffset = winSpec.start;

    if (winSpec.virtualized) {
      workspaceNode.appendChild(renderVirtualWindowBar(doc, 'events', 'events', winSpec, (nextOffset) => {
        state.pulseWindowOffset = nextOffset;
        renderWorkspaceOnly();
      }));
    }

    const list = createEl(doc, 'div', 'dm-pulse-list');
    const renderEventSlice = (sliceWin) => {
      clearNode(list);
      if (sliceWin.virtualized && sliceWin.topSpacerPx > 0) {
        const topSpacer = createEl(doc, 'div', 'dm-virtual-spacer');
        topSpacer.setAttribute('aria-hidden', 'true');
        topSpacer.style.height = `${sliceWin.topSpacerPx}px`;
        list.appendChild(topSpacer);
      }
      for (let idx = sliceWin.start; idx < sliceWin.end; idx++) {
        const ev = filtered[idx];
        const evIdentity = activityEventCanonicalKey(ev);
        const evKind = ev.activity_kind || inferSnapshotActivityKind(ev);
        const card = createEl(doc, 'article', 'dm-event-card');
        card.setAttribute('data-event-identity', evIdentity);
        if (ev.source_identity) card.setAttribute('data-source-identity', ev.source_identity);
        card.setAttribute('data-activity-kind', evKind);

        card.appendChild(createEl(doc, 'div', 'dm-avatar', initialsOf(ev.actor)));
        const body = createEl(doc, 'div', 'dm-event-body');
        const head = createEl(doc, 'div', 'dm-event-head');
        const actorText = ev.target_agent ? `${ev.actor || 'decapod'} -> ${ev.target_agent}` : (ev.actor || 'decapod');
        head.appendChild(createEl(doc, 'span', 'dm-event-actor', actorText));
        head.appendChild(createEl(doc, 'span', 'dm-badge', ev.event_type || ev.kind || 'event'));
        head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--kind', evKind));
        if (ev.stream) head.appendChild(createEl(doc, 'span', 'dm-mono-id', ev.stream));
        if (Number(ev.seq || 0) > 0) head.appendChild(createEl(doc, 'span', 'dm-mono-id', 'seq #' + ev.seq));
        if (ev.task_id) head.appendChild(createEl(doc, 'span', 'dm-mono-id', ev.task_id));
        head.appendChild(createAgeLabel(doc, 'span', 'dm-mono-id', ev.recorded_at || ev.ts));
        body.appendChild(head);
        body.appendChild(createEl(doc, 'div', 'dm-event-summary', ev.summary || ev.event_type || ev.kind));

        if (ev.action_ledger) {
          const al = ev.action_ledger;
          const ledgerRow = createEl(doc, 'div', 'dm-action-ledger-meta');
          ledgerRow.setAttribute('data-action-state', al.action_state || 'unknown');
          ledgerRow.setAttribute('data-effect-outcome', al.effect_outcome || 'unknown');
          ledgerRow.appendChild(createEl(doc, 'span', 'dm-badge', `state:${al.action_state || 'unknown'}`));
          ledgerRow.appendChild(createEl(doc, 'span', 'dm-badge' + (al.effect_outcome === 'unknown' ? ' dm-badge--amber' : ''), `effect:${al.effect_outcome || 'unknown'}`));
          if (al.causal_parent_id) ledgerRow.appendChild(createEl(doc, 'span', 'dm-mono-id', 'parent:' + al.causal_parent_id));
          if (al.idempotency_key) ledgerRow.appendChild(createEl(doc, 'span', 'dm-mono-id', 'idem:' + al.idempotency_key));
          if (al.custody_identity) ledgerRow.appendChild(createEl(doc, 'span', 'dm-mono-id', 'custody:' + al.custody_identity));
          if (al.receipt_ref) ledgerRow.appendChild(createEl(doc, 'span', 'dm-mono-id', 'receipt:' + al.receipt_ref));
          if (al.outcome_notice) ledgerRow.appendChild(createEl(doc, 'span', 'dm-objective-notice', al.outcome_notice));
          body.appendChild(ledgerRow);
        }

        if (Array.isArray(ev.anomalies) && ev.anomalies.length > 0) {
          const anomRow = createEl(doc, 'div', 'dm-anomaly-row');
          for (const a of ev.anomalies) {
            const badge = createEl(doc, 'span', 'dm-anomaly-badge', ANOMALY_LABELS[a] || a);
            badge.setAttribute('data-anomaly', a);
            anomRow.appendChild(badge);
          }
          body.appendChild(anomRow);
        }

        card.appendChild(body);
        card.addEventListener('click', () => openInspector('event', ev.event_type || ev.kind || ev.record_id || ev.event_id, ev));
        list.appendChild(card);
      }
      if (sliceWin.virtualized && sliceWin.bottomSpacerPx > 0) {
        const bottomSpacer = createEl(doc, 'div', 'dm-virtual-spacer');
        bottomSpacer.setAttribute('aria-hidden', 'true');
        bottomSpacer.style.height = `${sliceWin.bottomSpacerPx}px`;
        list.appendChild(bottomSpacer);
      }
    };

    renderEventSlice(winSpec);
    if (winSpec.virtualized) {
      let lastStart = winSpec.start;
      scroll.addEventListener('scroll', () => {
        const nextWin = computeVirtualWindow({
          totalCount: filtered.length,
          scrollTop: scroll.scrollTop || 0,
          viewportHeight: scroll.clientHeight || 600,
          rowHeight: EVENT_ROW_HEIGHT,
          maxWindow: VIRTUAL_LIST_DEFAULT_WINDOW,
        });
        if (nextWin.start !== lastStart) {
          lastStart = nextWin.start;
          state.pulseWindowOffset = nextWin.start;
          renderEventSlice(nextWin);
        }
      });
    }
    scroll.appendChild(list);

    const activeHasMore = isFrozen ? Boolean(state.activityFrozenView?.window?.has_more) : state.activityHasMore;
    if (activeHasMore && typeof options.fetchActivity === 'function') {
      const pager = createEl(doc, 'div', 'dm-activity-pager');
      const moreBtn = createEl(doc, 'button', 'dm-pill-btn', 'Load older events');
      moreBtn.type = 'button';
      moreBtn.setAttribute('data-activity-load-more', 'true');
      moreBtn.addEventListener('click', () => refreshActivity({ append: true, incremental: false, silent: false }));
      pager.appendChild(moreBtn);
      scroll.appendChild(pager);
    }

    workspaceNode.appendChild(scroll);
  }




  function renderAtlasScopeAndContext(workspaceNode, atlas) {
    const scopeBar = createEl(doc, 'div', 'dm-atlas-scope-bar');
    scopeBar.setAttribute('data-atlas-scope-bar', 'true');
    const scopeGroup = createEl(doc, 'div', 'dm-subbar-group');
    scopeGroup.setAttribute('role', 'group');
    scopeGroup.setAttribute('aria-label', 'Agent Atlas scope');
    for (const [kind, label] of ATLAS_SCOPES) {
      const active = state.atlasScope === kind;
      const btn = createEl(doc, 'button', 'dm-btn' + (active ? ' dm-btn--active' : ''), label);
      btn.type = 'button';
      btn.setAttribute('data-atlas-scope', kind);
      btn.setAttribute('aria-pressed', String(active));
      btn.addEventListener('click', () => { setAtlasScope(kind); });
      scopeGroup.appendChild(btn);
    }
    scopeBar.appendChild(scopeGroup);

    if (state.atlasScope !== 'repository') {
      const avail = atlas.available_scopes || {};
      const opts = state.atlasScope === 'task' ? (avail.tasks || [])
        : state.atlasScope === 'agent' ? (avail.agents || [])
        : state.atlasScope === 'workspace' ? (avail.workspaces || [])
        : (avail.prospective_prs || []);
      const sel = createEl(doc, 'select', 'dm-select dm-atlas-scope-select');
      sel.setAttribute('data-atlas-scope-select', state.atlasScope);
      sel.setAttribute('aria-label', 'Select ' + state.atlasScope + ' scope target');
      const allOpt = createEl(doc, 'option', '', 'All ' + state.atlasScope + 's');
      allOpt.value = '';
      if (!state.atlasScopeId) allOpt.selected = true;
      sel.appendChild(allOpt);
      for (const item of opts) {
        const opt = createEl(doc, 'option', '', item.detail ? `${item.label} (${item.detail})` : item.label);
        opt.value = item.id;
        if (item.id === state.atlasScopeId) opt.selected = true;
        sel.appendChild(opt);
      }
      sel.value = state.atlasScopeId;
      sel.addEventListener('change', (ev) => {
        setAtlasScope(state.atlasScope, ev.target.value);
      });
      scopeBar.appendChild(sel);
    }
    workspaceNode.appendChild(scopeBar);

    const ctxStrip = createEl(doc, 'div', 'dm-atlas-context-strip');
    ctxStrip.setAttribute('data-atlas-context-strip', 'true');
    const src = atlas.source || {};
    const revShort = src.observed_head_sha ? String(src.observed_head_sha).slice(0, 12) : 'rev:unknown';
    const metaText = [
      `Scope: ${atlas.scope?.kind || state.atlasScope}${atlas.scope?.scope_id ? ' / ' + atlas.scope.scope_id : ''}`,
      src.repository_name || state.snapshot.source.repository,
      revShort,
      `Freshness: ${src.freshness || state.snapshot.source.freshness || 'unknown'}`,
      'Decapod sole authority · Read-only atlas',
    ].filter(Boolean).join(' · ');
    ctxStrip.appendChild(createEl(doc, 'div', 'dm-mono-id', metaText));

    const retainedWrap = createEl(doc, 'div', 'dm-atlas-retained-row');
    retainedWrap.setAttribute('data-atlas-retained-context', 'true');
    const intents = atlas.scope?.retained_intent_refs || [];
    const evRefs = atlas.scope?.retained_evidence_refs || [];
    const intentBadge = createEl(doc, 'span', 'dm-badge dm-badge--neutral',
      intents.length > 0 ? `Retained intent: ${intents.join(', ')}` : 'Retained intent: none recorded');
    intentBadge.setAttribute('data-atlas-retained-intent', intents.join(','));
    retainedWrap.appendChild(intentBadge);
    const evBadge = createEl(doc, 'span', 'dm-badge dm-badge--neutral',
      evRefs.length > 0 ? `Retained evidence (${evRefs.length}): ${evRefs.slice(0, 3).join(', ')}` : 'Retained evidence: none recorded');
    evBadge.setAttribute('data-atlas-retained-evidence', evRefs.join(','));
    retainedWrap.appendChild(evBadge);
    ctxStrip.appendChild(retainedWrap);
    workspaceNode.appendChild(ctxStrip);
  }

  function renderAtlasPanels(scroll, atlas) {
    const hasAtlasContent = (atlas.components?.length || 0) > 0 ||
      (atlas.resources?.length || 0) > 0 ||
      (atlas.dependencies?.length || 0) > 0 ||
      (atlas.edges?.length || 0) > 0 ||
      (atlas.convergence_blockers?.length || 0) > 0 ||
      (atlas.prospective_prs?.length || 0) > 0 ||
      (atlas.lanes?.length || 0) > 0;
    if (!hasAtlasContent) return;

    const section = createEl(doc, 'section', 'dm-atlas-section');
    section.setAttribute('data-atlas-panel', 'true');
    section.setAttribute('aria-label', 'Agent and Worktree Atlas');


    const sum = atlas.summary || {};
    const sumRow = createEl(doc, 'div', 'dm-atlas-summary-row');
    for (const [label, val, tone] of [
      ['Admitted exclusive lanes', sum.admitted_exclusive_lanes || 0, 'neutral'],
      ['Concurrent components', sum.concurrent_components || 0, (sum.concurrent_components || 0) > 0 ? 'amber' : 'neutral'],
      ['Custody conflicts', sum.custody_conflicts || 0, (sum.custody_conflicts || 0) > 0 ? 'rose' : 'neutral'],
      ['Clean shared deps', sum.clean_shared_dependencies || 0, 'neutral'],
      ['Resource contentions', sum.resource_contentions || 0, (sum.resource_contentions || 0) > 0 ? 'amber' : 'neutral'],
      ['Convergence blockers', sum.convergence_blockers || 0, (sum.convergence_blockers || 0) > 0 ? 'rose' : 'neutral'],
    ]) {
      const chip = createEl(doc, 'span', `dm-badge dm-badge--${tone}`, `${label}: ${val}`);
      sumRow.appendChild(chip);
    }
    section.appendChild(sumRow);


    if ((atlas.components || []).length > 0) {
      const compBox = createEl(doc, 'div', 'dm-atlas-group');
      compBox.setAttribute('data-atlas-components', 'true');
      compBox.appendChild(createEl(doc, 'h3', 'dm-atlas-heading', `Component surfaces & parallel lanes (${atlas.components.length})`));
      const grid = createEl(doc, 'div', 'dm-card-grid');
      for (const comp of atlas.components) {
        const card = createEl(doc, 'div', 'dm-info-card dm-atlas-card');
        card.setAttribute('data-atlas-component', comp.component_id);
        card.setAttribute('data-atlas-overlap', comp.overlap_classification || 'unknown');
        const head = createEl(doc, 'div', 'dm-atlas-card-head');
        head.appendChild(createEl(doc, 'strong', 'dm-mono-id', comp.label || comp.component_id));
        const overlapTone = comp.overlap_classification === 'custody_conflict' ? 'rose'
          : comp.overlap_classification === 'concurrent_component_overlap' ? 'amber' : 'neutral';
        head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + overlapTone, comp.overlap_classification || 'unknown'));
        card.appendChild(head);
        card.appendChild(createEl(doc, 'div', 'dm-info-card-body', comp.disclosure || ''));
        if ((comp.occupants || []).length === 0) {
          card.appendChild(createEl(doc, 'div', 'dm-mono-id', 'No active custody holder (file presence does not confer custody).'));
        } else {
          for (const occ of comp.occupants) {
            const occRow = createEl(doc, 'div', 'dm-atlas-occupant');
            occRow.setAttribute('data-atlas-occupant-lane', occ.lane_id);
            occRow.setAttribute('data-atlas-exclusive', String(Boolean(occ.grants_exclusive_custody)));
            const genTxt = occ.lease_generation ? `gen #${occ.lease_generation}` : 'gen unconfirmed';
            const exclTxt = occ.grants_exclusive_custody ? 'exclusive holder' : 'non-exclusive';
            occRow.appendChild(createEl(doc, 'span', 'dm-mono-id',
              [occ.actor_id || 'unclaimed', occ.workspace_id || occ.branch || 'no-worktree', occ.task_id, genTxt, atlasCustodyLabel(occ.custody_state), exclTxt].filter(Boolean).join(' · ')));
            card.appendChild(occRow);
          }
        }
        card.addEventListener('click', () => openInspector('atlas_component', comp.component_id, comp));
        grid.appendChild(card);
      }
      compBox.appendChild(grid);
      section.appendChild(compBox);
    }


    if ((atlas.resources || []).length > 0) {
      const resBox = createEl(doc, 'div', 'dm-atlas-group');
      resBox.setAttribute('data-atlas-resources', 'true');
      resBox.appendChild(createEl(doc, 'h3', 'dm-atlas-heading', `Capability & resource contention (${atlas.resources.length})`));
      const grid = createEl(doc, 'div', 'dm-card-grid');
      for (const res of atlas.resources) {
        const card = createEl(doc, 'div', 'dm-info-card dm-atlas-card');
        card.setAttribute('data-atlas-resource', res.resource_id);
        card.setAttribute('data-atlas-reservation-mode', res.reservation_mode || 'unknown');
        card.setAttribute('data-atlas-contention-state', res.contention_state || 'unknown');
        const head = createEl(doc, 'div', 'dm-atlas-card-head');
        head.appendChild(createEl(doc, 'strong', 'dm-mono-id', res.label || res.resource_id));
        const modeTone = res.reservation_mode === 'enforced_exclusive_reservation' ? 'amber' : 'neutral';
        head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + modeTone, res.reservation_mode || 'unknown'));
        card.appendChild(head);
        card.appendChild(createEl(doc, 'div', 'dm-info-card-body', res.disclosure || ''));
        if (res.current_holder) {
          const h = res.current_holder;
          const hLine = createEl(doc, 'div', 'dm-atlas-holder',
            `Admitted holder: ${h.actor_id || 'unknown'} · task ${h.task_id || '-'} · ${h.workspace_id || 'no-worktree'}${h.lease_generation ? ' · gen #' + h.lease_generation : ''}`);
          hLine.setAttribute('data-atlas-resource-holder', h.actor_id || h.task_id || '');
          card.appendChild(hLine);
        } else {
          card.appendChild(createEl(doc, 'div', 'dm-mono-id', 'Admitted holder: none'));
        }
        for (const c of (res.contenders || [])) {
          const cLine = createEl(doc, 'div', 'dm-atlas-contender',
            `Contender (${c.disposition}): ${c.actor_id || 'unknown'} · task ${c.task_id || '-'}${c.reason ? ' · ' + c.reason : ''}`);
          cLine.setAttribute('data-atlas-contender-disposition', c.disposition || 'unknown');
          card.appendChild(cLine);
        }
        for (const tr of (res.transfers || [])) {
          const tLine = createEl(doc, 'div', 'dm-atlas-transfer',
            `${tr.fenced ? 'Fenced handoff' : 'Transfer'}: ${tr.from_actor_id || 'prior'} (gen #${tr.from_lease_generation || 0}) -> ${tr.to_actor_id || 'next'} (gen #${tr.to_lease_generation || 0})`);
          tLine.setAttribute('data-atlas-transfer-fenced', String(Boolean(tr.fenced)));
          card.appendChild(tLine);
        }
        card.addEventListener('click', () => openInspector('atlas_resource', res.resource_id, res));
        grid.appendChild(card);
      }
      resBox.appendChild(grid);
      section.appendChild(resBox);
    }


    if ((atlas.dependencies || []).length > 0) {
      const depBox = createEl(doc, 'div', 'dm-atlas-group');
      depBox.setAttribute('data-atlas-dependencies', 'true');
      depBox.appendChild(createEl(doc, 'h3', 'dm-atlas-heading', `Dependencies, overlaps & conflicts (${atlas.dependencies.length})`));
      for (const dep of atlas.dependencies) {
        const row = createEl(doc, 'div', 'dm-atlas-rel-row');
        row.setAttribute('data-atlas-rel-kind', dep.kind);
        row.setAttribute('data-atlas-rel-conflict', String(Boolean(dep.is_conflict)));
        const tone = dep.is_conflict ? 'rose' : (dep.kind === 'advisory_overlap' ? 'amber' : 'neutral');
        row.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + tone, dep.kind));
        row.appendChild(createEl(doc, 'span', 'dm-info-card-body', dep.summary || dep.relation_id));
        depBox.appendChild(row);
      }
      section.appendChild(depBox);
    }


    if ((atlas.edges || []).length > 0) {
      const edgeBox = createEl(doc, 'div', 'dm-atlas-group');
      edgeBox.setAttribute('data-atlas-edges', 'true');
      edgeBox.appendChild(createEl(doc, 'h3', 'dm-atlas-heading', `Handoffs & consultations (${atlas.edges.length})`));
      for (const edge of atlas.edges) {
        const row = createEl(doc, 'div', 'dm-atlas-rel-row');
        row.setAttribute('data-atlas-edge-kind', edge.kind);
        row.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', edge.kind));
        row.appendChild(createEl(doc, 'span', 'dm-info-card-body', edge.summary || `${edge.from_id} -> ${edge.to_id}`));
        edgeBox.appendChild(row);
      }
      section.appendChild(edgeBox);
    }


    if ((atlas.convergence_blockers || []).length > 0) {
      const blBox = createEl(doc, 'div', 'dm-atlas-group');
      blBox.setAttribute('data-atlas-blockers', 'true');
      blBox.appendChild(createEl(doc, 'h3', 'dm-atlas-heading', `Convergence blockers & hygiene facts (${atlas.convergence_blockers.length})`));
      for (const bl of atlas.convergence_blockers) {
        const row = createEl(doc, 'div', 'dm-atlas-rel-row');
        row.setAttribute('data-atlas-blocker-kind', bl.kind);
        const tone = bl.severity === 'critical' ? 'rose' : (bl.severity === 'warning' ? 'amber' : 'neutral');
        row.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + tone, bl.kind));
        row.appendChild(createEl(doc, 'span', 'dm-info-card-body', bl.fact_summary || bl.blocker_id));
        blBox.appendChild(row);
      }
      section.appendChild(blBox);
    }


    if ((atlas.prospective_prs || []).length > 0) {
      const prBox = createEl(doc, 'div', 'dm-atlas-group');
      prBox.setAttribute('data-atlas-prs', 'true');
      prBox.appendChild(createEl(doc, 'h3', 'dm-atlas-heading', `Prospective PR scopes (${atlas.prospective_prs.length})`));
      const grid = createEl(doc, 'div', 'dm-card-grid');
      for (const pr of atlas.prospective_prs) {
        const card = createEl(doc, 'div', 'dm-info-card dm-atlas-card');
        card.setAttribute('data-atlas-pr', pr.pr_id);
        card.setAttribute('data-atlas-state-class', pr.state_class || 'proposed');
        const head = createEl(doc, 'div', 'dm-atlas-card-head');
        head.appendChild(createEl(doc, 'strong', 'dm-mono-id', pr.branch || pr.pr_id));
        head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', `${pr.state_class || 'proposed'} · ${pr.evidence_readiness?.status || 'unknown'}`));
        card.appendChild(head);
        card.appendChild(createEl(doc, 'div', 'dm-info-card-body', pr.disclosure || ''));
        card.addEventListener('click', () => setAtlasScope('prospective_pr', pr.pr_id));
        grid.appendChild(card);
      }
      prBox.appendChild(grid);
      section.appendChild(prBox);
    }


    if ((atlas.lanes || []).length > 0) {
      const laneBox = createEl(doc, 'div', 'dm-atlas-group');
      laneBox.setAttribute('data-atlas-lanes', 'true');
      laneBox.appendChild(createEl(doc, 'h3', 'dm-atlas-heading', `Observed lanes & evidence readiness (${atlas.lanes.length})`));
      for (const lane of atlas.lanes) {
        const row = createEl(doc, 'div', 'dm-atlas-rel-row');
        row.setAttribute('data-atlas-lane-id', lane.lane_id);
        row.setAttribute('data-atlas-custody-state', lane.custody_state || 'unconfirmed_custody');
        row.setAttribute('data-atlas-exclusive', String(Boolean(lane.grants_exclusive_custody)));
        row.setAttribute('data-atlas-state-class', lane.state_class || 'unknown');
        const tone = lane.grants_exclusive_custody ? 'neutral'
          : ['conflicting_bindings', 'superseded_fence', 'duplicate_claim'].includes(lane.custody_state) ? 'rose'
          : ['expired_custody', 'abandoned_worktree'].includes(lane.custody_state) ? 'amber' : 'neutral';
        row.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + tone, atlasCustodyLabel(lane.custody_state)));
        const details = [
          lane.actor_id || 'unclaimed',
          lane.branch || lane.workspace_id || lane.record_kind,
          lane.task_id ? `task ${lane.task_id}` : '',
          lane.lease_generation ? `gen #${lane.lease_generation}` : '',
          `exclusive: ${lane.grants_exclusive_custody ? 'yes' : 'no'}`,
          `evidence: ${lane.evidence_readiness?.status || 'unknown'}`,
          (lane.hygiene_markers || []).length ? `markers: ${lane.hygiene_markers.join(', ')}` : '',
        ].filter(Boolean).join(' · ');
        row.appendChild(createEl(doc, 'span', 'dm-info-card-body', details));
        row.addEventListener('click', () => openInspector('atlas_lane', lane.active_objective || lane.lane_id, lane));
        laneBox.appendChild(row);
      }
      section.appendChild(laneBox);
    }

    scroll.appendChild(section);
  }

  function renderTopologyLens(workspaceNode) {
    const snap = state.snapshot;
    const atlas = activeAtlasProjection();
    const controls = createEl(doc, 'div', 'dm-subbar');
    const modes = createEl(doc, 'div', 'dm-subbar-group');
    for (const [mode, label] of [['map', 'Map'], ['list', 'Custody list']]) {
      const selected = state.topologyView === mode;
      const button = createEl(doc, 'button', 'dm-btn' + (selected ? ' dm-btn--active' : ''), label);
      button.type = 'button';
      button.setAttribute('aria-pressed', String(selected));
      button.addEventListener('click', () => { state.topologyView = mode; renderWorkspaceOnly(); });
      modes.appendChild(button);
    }
    controls.appendChild(modes);
    workspaceNode.appendChild(controls);
    renderAtlasScopeAndContext(workspaceNode, atlas);
    const scroll = createEl(doc, 'div', 'dm-scroll-view');
    if (state.topologyView === 'list') {
      renderWorkspaceCustodyList(scroll, snap);
      renderAtlasPanels(scroll, atlas);
      workspaceNode.appendChild(scroll);
      return;
    }

    const workspaces = snap.workspaces.slice(0, 8);
    const tasks = snap.tasks.slice(0, 10);
    const proofs = snap.proofs.slice(0, 8);
    const maxRows = Math.max(2, workspaces.length, tasks.length, proofs.length);
    const height = Math.max(480, 96 + maxRows * 74);
    const width = 1040;

    const wrap = createEl(doc, 'div', 'dm-canvas-wrap');
    const svg = createSvg(doc, 'svg', {
      class: 'dm-canvas-svg',
      viewBox: `0 0 ${width} ${height}`,
      role: 'img',
      'aria-label': 'Repository topology canvas',
    });

    const colX = { repo: 32, ws: 256, task: 520, proof: 796 };
    for (const h of [
      { x: colX.repo, lbl: 'REPOSITORY' },
      { x: colX.ws, lbl: `CUSTODY RECORDS (${snap.workspaces.length})` },
      { x: colX.task, lbl: `WORK DAG (${snap.tasks.length})` },
      { x: colX.proof, lbl: `PROOFS (${snap.proofs.length})` },
    ]) {
      svg.appendChild(createSvg(doc, 'text', { x: h.x, y: 32, class: 'dm-svg-sub' }, h.lbl));
    }

    const repoCenter = { x: colX.repo + 170, y: 112 };
    const wsPos = new Map();
    const taskPos = new Map();
    const proofPos = new Map();
    workspaces.forEach((w, i) => wsPos.set(w.id, { x: colX.ws, y: 64 + i * 74, w }));
    tasks.forEach((t, i) => taskPos.set(t.id, { x: colX.task, y: 64 + i * 74, t }));
    proofs.forEach((p, i) => proofPos.set(p.id, { x: colX.proof, y: 64 + i * 74, p }));

    const drawCurve = (x1, y1, x2, y2, active) => {
      const mx = (x1 + x2) / 2;
      svg.appendChild(createSvg(doc, 'path', {
        d: `M ${x1} ${y1} C ${mx} ${y1}, ${mx} ${y2}, ${x2} ${y2}`,
        class: active ? 'dm-topo-edge dm-topo-edge--active' : 'dm-topo-edge',
      }));
    };

    for (const { x, y, w } of wsPos.values()) {
      const matched = currentWorkspaceCustody(w);
      drawCurve(repoCenter.x, repoCenter.y, x, y + 26, matched);
      if (w.task_id && taskPos.has(w.task_id)) {
        const tp = taskPos.get(w.task_id);
        drawCurve(x + 210, y + 26, tp.x, tp.y + 26, matched);
      }
    }
    for (const { x, y, p } of proofPos.values()) {
      if (p.target_ref && taskPos.has(p.target_ref)) {
        const tp = taskPos.get(p.target_ref);
        drawCurve(tp.x + 220, tp.y + 26, x, y + 26, false);
      }
    }

    const drawBox = (x, y, w, title, sub, onClick) => {
      const g = createSvg(doc, 'g', { class: 'dm-topo-node' });
      g.appendChild(createSvg(doc, 'rect', { x, y, width: w, height: 54, rx: 6 }));
      g.appendChild(createSvg(doc, 'text', { x: x + 12, y: y + 23, class: 'dm-svg-label' }, truncateText(title, 22)));
      g.appendChild(createSvg(doc, 'text', { x: x + 12, y: y + 41, class: 'dm-svg-sub' }, truncateText(sub, 25)));
      if (onClick) g.addEventListener('click', onClick);
      svg.appendChild(g);
      return g;
    };

    drawBox(colX.repo, 84, 170, snap.source.repository, snap.source.branch || snap.source.mode, () => openInspector('source', snap.source.repository, snap.source));
    for (const { x, y, w } of wsPos.values()) {
      const label = workspaceCustodyLabel(w);
      const title = workspaceTitle(w);
      const node = drawBox(x, y, 210, title, label, () => openInspector('workspace', title, w));
      node.setAttribute('data-custody-state', w.custody_state || 'unknown');
      node.appendChild(createSvg(doc, 'title', {}, [title, w.owner || w.release_actor, label].filter(Boolean).join(' · ')));
    }
    for (const { x, y, t } of taskPos.values()) {
      const label = proofBadge(t.verification_state || 'unverified').label;
      drawBox(x, y, 220, t.title || t.id, `${t.status} · ${label}`, () => openInspector('task', t.title || t.id, t));
    }
    for (const { x, y, p } of proofPos.values()) {
      drawBox(x, y, 210, p.summary || p.id, PROOF_SCOPE_LABELS[evidenceDescription(p).scope], () => openInspector('proof', p.summary || p.id, p));
    }

    wrap.appendChild(svg);
    scroll.appendChild(wrap);
    renderAtlasPanels(scroll, atlas);
    workspaceNode.appendChild(scroll);
  }

  function renderWorkspaceCustodyList(scroll, snap) {
    if (snap.workspaces.length === 0) {
      scroll.appendChild(renderEmpty('No custody records in this snapshot', 'Recorded worktree bindings, releases, and decision sessions appear here.'));
      return;
    }
    const tasks = new Map(snap.tasks.map((task) => [task.id, task]));
    const table = createEl(doc, 'table', 'dm-custody-table');
    const observation = [snap.source.repository, snap.source.head_sha, snap.source.freshness, snap.source.watermark].filter(Boolean).join(' · ');
    const caption = createEl(doc, 'caption', 'dm-info-card-body', 'Observed custody · ' + observation);
    caption.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'Lease matches describe the recorded task and binding fields.'));
    table.appendChild(caption);
    const head = createEl(doc, 'thead');
    const headers = createEl(doc, 'tr');
    for (const label of ['Record', 'Agent and task', 'Lease evidence']) {
      const th = createEl(doc, 'th', '', label);
      th.setAttribute('scope', 'col');
      headers.appendChild(th);
    }
    head.appendChild(headers);
    table.appendChild(head);

    const body = createEl(doc, 'tbody');
    for (const w of snap.workspaces) {
      const title = workspaceTitle(w);
      const row = createEl(doc, 'tr');
      row.setAttribute('data-custody-state', w.custody_state || 'unknown');
      const record = createEl(doc, 'th');
      record.setAttribute('scope', 'row');
      const inspect = createEl(doc, 'button', 'dm-btn', title);
      inspect.type = 'button';
      inspect.setAttribute('data-custody-focus', 'record:' + w.id);
      inspect.addEventListener('click', () => {
        openInspector('workspace', title, w);
        const heading = container.querySelector?.('[data-drawer="provenance"] .dm-page-title');
        heading?.focus();
      });
      record.appendChild(inspect);
      record.appendChild(createEl(doc, 'div', 'dm-mono-id', w.worktree_id || w.id));
      row.appendChild(record);

      const subject = createEl(doc, 'td');
      if (w.owner) subject.appendChild(createEl(doc, 'div', 'dm-info-card-body', w.owner));
      if (w.release_actor) subject.appendChild(createEl(doc, 'div', 'dm-info-card-body', `Release recorded by ${w.release_actor}`));
      const task = tasks.get(w.task_id);
      if (task) {
        const link = createEl(doc, 'button', 'dm-btn', task.title || task.id);
        link.type = 'button';
        link.addEventListener('click', () => openInspector('task', task.title || task.id, task));
        subject.appendChild(link);
      } else if (w.task_id) {
        subject.appendChild(createEl(doc, 'div', 'dm-mono-id', w.task_id));
      }
      row.appendChild(subject);

      const evidence = createEl(doc, 'td');
      const tone = currentWorkspaceCustody(w) ? 'emerald'
        : ['conflicting_bindings', 'superseded', 'expired'].includes(w.custody_state) ? 'amber' : 'neutral';
      evidence.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + tone, workspaceCustodyLabel(w)));
      if (w.lease_generation) evidence.appendChild(createEl(doc, 'div', 'dm-mono-id', `Binding generation #${w.lease_generation}`));
      if (w.task_lease_generation) evidence.appendChild(createEl(doc, 'div', 'dm-mono-id', `Task lease generation #${w.task_lease_generation}`));
      if (w.task_lease_assignee && w.task_lease_assignee !== w.owner) {
        evidence.appendChild(createEl(doc, 'div', 'dm-mono-id', `Task lease holder: ${w.task_lease_assignee}`));
      }
      if (w.session_status) evidence.appendChild(createEl(doc, 'div', 'dm-mono-id', `Session status: ${w.session_status}`));
      row.appendChild(evidence);
      body.appendChild(row);
    }
    table.appendChild(body);
    scroll.appendChild(table);
  }




  function evidenceDescription(record, source = state.snapshot.source) {
    return describeRecordedEvidence(record, source, !currentSnapshotView());
  }

  function evidenceSearchFields(record, details) {
    return [record.id, record.summary, record.target_ref, record.candidate_sha, record.assurance_class, details.kind, details.result];
  }

  function recordedEvidenceBadge(details) {
    return createEl(doc, 'span', 'dm-badge dm-badge--' + details.tone, 'Recorded: ' + truncateText(String(details.result), 48));
  }

  function evidenceRecordButton(record, details) {
    const proj = details.projection || projectVerificationEvidenceRecord(record, state.snapshot.source, { frozen: !currentSnapshotView() });
    const card = createEl(doc, 'button', 'dm-info-card dm-evidence-record');
    card.type = 'button';
    card.setAttribute('data-evidence-scope', details.scope);
    card.setAttribute('data-evidence-disposition', details.disposition);
    card.setAttribute('data-verification-state', proj.state);
    const head = createEl(doc, 'span', 'dm-card-head');
    head.appendChild(createEl(doc, 'span', 'dm-mono-id', details.kind));
    head.appendChild(recordedEvidenceBadge(details));
    card.appendChild(head);
    card.appendChild(createEl(doc, 'span', 'dm-card-title', record.summary || record.id));
    card.appendChild(createEl(doc, 'span', 'dm-mono-id', PROOF_SCOPE_LABELS[details.scope]));
    const stateRow = createEl(doc, 'span', 'dm-evidence-state-row');
    const allowEmeraldChip = Boolean(
      proj.state === 'known_good'
      && proj.verified_current
      && currentSnapshotView()
      && state.snapshot.source.freshness === 'live'
      && state.snapshot.source.mode !== 'fixture'
    );
    const chipTone = proj.state === 'known_good'
      ? (allowEmeraldChip ? 'emerald' : 'neutral')
      : proj.tone;
    const stateChip = createEl(doc, 'span', 'dm-badge dm-badge--' + chipTone, proj.label);
    stateChip.setAttribute('data-assurance-state', proj.state);
    stateRow.appendChild(stateChip);
    card.appendChild(stateRow);
    if (proj.coverage_scope) {
      const scopeEl = createEl(doc, 'span', 'dm-evidence-meta-line', 'Scope: ' + proj.coverage_scope);
      scopeEl.setAttribute('data-evidence-coverage-scope', proj.coverage_scope);
      card.appendChild(scopeEl);
    }
    if (proj.conditions.length > 0) {
      const condEl = createEl(doc, 'span', 'dm-evidence-meta-line', 'Conditions: ' + proj.conditions.join('; '));
      condEl.setAttribute('data-evidence-conditions', proj.conditions.join('; '));
      card.appendChild(condEl);
    }
    if (proj.limitations.length > 0) {
      const limEl = createEl(doc, 'span', 'dm-evidence-meta-line', 'Limits: ' + proj.limitations.join('; '));
      limEl.setAttribute('data-evidence-uncertainty', proj.limitations.join('; '));
      card.appendChild(limEl);
    }
    if (record.recorded_at) card.appendChild(createAgeLabel(doc, 'span', 'dm-mono-id', record.recorded_at));
    card.addEventListener('click', () => openInspector('proof', record.summary || record.id, record));
    return card;
  }

  function bindingVerificationProjection(binding, observedHeadSha, sourceMode, isCurrentLive) {
    if (!binding || typeof binding !== 'object') return null;
    const ev = binding.evidence || {};
    const cand = binding.candidate || {};
    const pol = binding.policy_custody || {};
    return projectVerificationEvidenceRecord({
      id: binding.id || ev.evidence_id || '',
      kind: ev.record_kind || 'proof_event',
      status: ev.recorded_status || binding.applicability || '',
      recorded_status: ev.recorded_status || '',
      applicability: binding.applicability || '',
      disposition: binding.applicability || '',
      assurance_class: ev.assurance_class || '',
      coverage_scope: ev.coverage_scope || '',
      conditions: ev.conditions || binding.conditions || [],
      assumptions: ev.assumptions || binding.assumptions || [],
      limitations: ev.limitations || binding.limitations || [],
      uncertainty: ev.uncertainty || binding.uncertainty || [],
      incomplete: Boolean(ev.incomplete || binding.incomplete),
      partial: Boolean(ev.partial || binding.partial),
      candidate_sha: cand.candidate_sha || '',
      historical_head: Boolean(cand.historical_head),
      revision_mismatch: Boolean(pol.revision_mismatch),
      lease_mismatch: Boolean(pol.lease_mismatch),
      policy_expired: Boolean(pol.policy_expired),
      freshness: ev.freshness || '',
      revoked: Boolean(ev.revoked),
      canonical_bound: Boolean(ev.canonical_bound !== false && binding.applicability === 'applicable'),
    }, {
      head_commit: observedHeadSha || cand.observed_head_sha || '',
      head_sha: observedHeadSha || cand.observed_head_sha || '',
      freshness: isCurrentLive ? 'live' : 'stale',
      mode: sourceMode || state.snapshot.source.mode,
    }, { frozen: !isCurrentLive });
  }

  function constellationApplicabilityTone(app, sourceMode, isCurrentLive, binding = null, observedHeadSha = '') {
    if (binding) {
      const proj = bindingVerificationProjection(binding, observedHeadSha, sourceMode, isCurrentLive);
      if (proj) {
        if (proj.state === 'failed') return 'rose';
        if (proj.state === 'bounded_observed') return 'sky';
        if (proj.state !== 'known_good') {
          if (proj.state === 'stale' || proj.state === 'conditional' || proj.state === 'incomplete' || proj.state === 'not_executed' || proj.state === 'unsupported') {
            return 'amber';
          }
          if (app === 'wrong_candidate' || app === 'stale' || app === 'skipped') return 'amber';
          return 'neutral';
        }
      }
    }
    if (app === 'applicable' && isCurrentLive && sourceMode !== 'fixture') return 'emerald';
    if (app === 'contradicted') return 'rose';
    if (app === 'wrong_candidate' || app === 'stale' || app === 'skipped') return 'amber';
    return 'neutral';
  }

  function renderConstellationSVG(groups, isCurrentLive, sourceMode, observedHeadSha = '') {
    const visibleGroups = groups.slice(0, 12);
    const leftX = 16;
    const leftW = 240;
    const rightX = 340;
    const rightW = 300;
    const rowH = 44;
    let totalRows = 0;
    const layout = [];
    for (const grp of visibleGroups) {
      const bList = Array.isArray(grp.bindings) ? grp.bindings.slice(0, 6) : [];
      const count = Math.max(1, bList.length);
      const startRow = totalRows;
      layout.push({ grp, bindings: bList, startRow, count });
      totalRows += count;
    }
    const height = Math.max(120, totalRows * rowH + 28);
    const svg = createSvg(doc, 'svg', {
      class: 'dm-constellation-svg',
      viewBox: `0 0 660 ${height}`,
      role: 'img',
      'aria-label': 'Validation constellation linking claims and obligations to typed proof bindings',
    });

    for (const item of layout) {
      const gy = 16 + item.startRow * rowH + ((item.count - 1) * rowH) / 2;
      const gTone = constellationApplicabilityTone(item.grp.conservative_state, sourceMode, isCurrentLive);
      const gStroke = gTone === 'emerald' ? 'var(--dm-emerald)' : gTone === 'rose' ? 'var(--dm-rose)' : gTone === 'amber' ? 'var(--dm-amber)' : 'var(--dm-border-strong)';
      const gRect = createSvg(doc, 'rect', {
        x: leftX,
        y: gy,
        width: leftW,
        height: 32,
        rx: 6,
        fill: 'var(--dm-surface)',
        stroke: gStroke,
        'stroke-width': 1.5,
      });
      svg.appendChild(gRect);
      svg.appendChild(createSvg(doc, 'text', {
        x: leftX + 10,
        y: gy + 20,
        fill: 'var(--dm-text)',
        'font-size': 11,
        'font-family': 'var(--dm-font-sans)',
      }, truncateText(item.grp.title || item.grp.id, 30)));

      item.bindings.forEach((b, idx) => {
        const by = 16 + (item.startRow + idx) * rowH;
        const bTone = constellationApplicabilityTone(b.applicability, sourceMode, isCurrentLive, b, observedHeadSha);
        const stroke = bTone === 'emerald' ? 'var(--dm-emerald)' : bTone === 'rose' ? 'var(--dm-rose)' : bTone === 'sky' ? 'var(--dm-sky-fg)' : bTone === 'amber' ? 'var(--dm-amber)' : 'var(--dm-text-muted)';
        const dash = bTone === 'emerald' ? '' : '5 4';
        svg.appendChild(createSvg(doc, 'path', {
          d: `M ${leftX + leftW} ${gy + 16} C ${leftX + leftW + 40} ${gy + 16}, ${rightX - 40} ${by + 16}, ${rightX} ${by + 16}`,
          fill: 'none',
          stroke,
          'stroke-width': b.applicability === 'contradicted' ? 2.2 : 1.5,
          'stroke-dasharray': dash || undefined,
        }));
        const node = createSvg(doc, 'g', { style: 'cursor:pointer' });
        node.appendChild(createSvg(doc, 'rect', {
          x: rightX,
          y: by,
          width: rightW,
          height: 32,
          rx: 6,
          fill: 'var(--dm-surface-elevated)',
          stroke,
          'stroke-width': 1.4,
          'stroke-dasharray': dash || undefined,
        }));
        const label = `${CONSTELLATION_APPLICABILITY_LABELS[b.applicability] || b.applicability} · ${b.evidence?.evidence_id || b.criterion?.id || b.id}`;
        node.appendChild(createSvg(doc, 'text', {
          x: rightX + 10,
          y: by + 20,
          fill: 'var(--dm-text)',
          'font-size': 10.5,
          'font-family': 'var(--dm-font-mono)',
        }, truncateText(label, 38)));
        node.addEventListener('click', () => openInspector('proof_binding', b.criterion?.description || b.evidence?.evidence_id || b.id, b));
        svg.appendChild(node);
      });
    }
    return svg;
  }

  function renderValidationConstellation(parent, constellation) {
    const summary = constellation.summary || {};
    const isCurrentLive = currentSnapshotView() && constellation.source_freshness === 'live';
    const sourceMode = constellation.source_mode || state.snapshot.source.mode;
    const section = createEl(doc, 'section', 'dm-constellation-section');
    section.setAttribute('data-constellation', 'validation');
    section.setAttribute('aria-label', 'Validation constellation');


    const header = createEl(doc, 'div', 'dm-constellation-header');
    const titleBlock = createEl(doc, 'div', 'dm-constellation-title-block');
    const headRow = createEl(doc, 'div', 'dm-subbar-group');
    headRow.appendChild(createEl(doc, 'h2', 'dm-panel-heading', 'Validation Constellation'));
    const readinessKey = summary.conservative_readiness || 'incomplete_observation';
    const readinessTone = (readinessKey === 'verified_current' && isCurrentLive && sourceMode !== 'fixture')
      ? 'emerald'
      : readinessKey === 'blocked_contradicted' ? 'rose' : 'amber';
    const readinessBadge = createEl(doc, 'span', 'dm-badge dm-badge--' + readinessTone,
      CONSTELLATION_READINESS_LABELS[readinessKey] || readinessKey);
    readinessBadge.setAttribute('data-constellation-readiness', readinessKey);
    headRow.appendChild(readinessBadge);
    headRow.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', 'Read-only kernel readback'));
    titleBlock.appendChild(headRow);

    const anchorText = [
      constellation.repository || state.snapshot.source.repository,
      constellation.branch ? 'branch ' + constellation.branch : '',
      constellation.observed_head_sha ? 'HEAD ' + constellation.observed_head_sha.slice(0, 12) : 'HEAD unavailable',
      constellation.source_freshness ? 'freshness: ' + constellation.source_freshness : '',
    ].filter(Boolean).join(' · ');
    titleBlock.appendChild(createEl(doc, 'div', 'dm-mono-id', anchorText));
    header.appendChild(titleBlock);

    const stats = createEl(doc, 'div', 'dm-constellation-stats');
    const statDefs = [
      ['Applicable', summary.applicable || 0, (summary.applicable || 0) > 0 && isCurrentLive && sourceMode !== 'fixture' ? 'dm-constellation-stat--applicable' : ''],
      ['Wrong SHA', summary.wrong_candidate || 0, (summary.wrong_candidate || 0) > 0 ? 'dm-constellation-stat--warning' : ''],
      ['Stale', summary.stale || 0, (summary.stale || 0) > 0 ? 'dm-constellation-stat--warning' : ''],
      ['Missing', summary.missing_binding || 0, (summary.missing_binding || 0) > 0 ? 'dm-constellation-stat--warning' : ''],
      ['Contradicted', summary.contradicted || 0, (summary.contradicted || 0) > 0 ? 'dm-constellation-stat--contradicted' : ''],
      ['Pending', summary.pending || 0, ''],
      ['Skipped', summary.skipped || 0, (summary.skipped || 0) > 0 ? 'dm-constellation-stat--warning' : ''],
      ['Unrelated', summary.unrelated || 0, ''],
    ];
    for (const [label, count, mod] of statDefs) {
      stats.appendChild(createEl(doc, 'span', 'dm-constellation-stat' + (mod ? ' ' + mod : ''), `${label}: ${count}`));
    }
    header.appendChild(stats);
    section.appendChild(header);

    const reasons = Array.isArray(summary.readiness_reasons) ? summary.readiness_reasons : [];
    const disclosures = Array.isArray(constellation.disclosures) ? constellation.disclosures : [];
    if (reasons.length > 0 || disclosures.length > 0) {
      const box = createEl(doc, 'div', 'dm-constellation-reasons');
      for (const r of [...reasons, ...disclosures]) {
        box.appendChild(createEl(doc, 'div', '', r));
      }
      section.appendChild(box);
    }


    const contradictions = Array.isArray(constellation.contradictions) ? constellation.contradictions : [];
    if (contradictions.length > 0) {
      const contraBox = createEl(doc, 'div', 'dm-constellation-contradictions');
      contraBox.setAttribute('data-constellation-contradictions', String(contradictions.length));
      contraBox.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Contradictions detected (${contradictions.length})`));
      for (const c of contradictions) {
        contraBox.appendChild(createEl(doc, 'div', 'dm-info-card-body', `${c.kind}: ${c.summary}`));
      }
      section.appendChild(contraBox);
    }


    const allBindings = Array.isArray(constellation.bindings) ? constellation.bindings : [];
    const filterBar = createEl(doc, 'div', 'dm-constellation-filters');
    filterBar.setAttribute('role', 'group');
    filterBar.setAttribute('aria-label', 'Filter constellation by proof applicability');
    for (const [appKey, appLabel] of Object.entries(CONSTELLATION_APPLICABILITY_LABELS)) {
      const count = appKey === 'all' ? allBindings.length : allBindings.filter((b) => b.applicability === appKey).length;
      const btn = createEl(doc, 'button', 'dm-pill-btn' + (state.constellationFilter === appKey ? ' dm-pill-btn--active' : ''), `${appLabel} (${count})`);
      btn.type = 'button';
      btn.setAttribute('data-constellation-filter', appKey);
      btn.setAttribute('aria-pressed', String(state.constellationFilter === appKey));
      btn.addEventListener('click', () => {
        state.constellationFilter = appKey;
        renderWorkspaceOnly();
      });
      filterBar.appendChild(btn);
    }
    section.appendChild(filterBar);


    const rawGroups = Array.isArray(constellation.groups) ? constellation.groups : [];
    const filteredGroups = [];
    for (const grp of rawGroups) {
      const bindings = (Array.isArray(grp.bindings) ? grp.bindings : []).filter((b) => {
        if (state.constellationFilter !== 'all' && b.applicability !== state.constellationFilter) return false;
        return matchesSearch(
          grp.title,
          grp.id,
          grp.intent_ref,
          b.id,
          b.applicability,
          b.applicability_reason,
          b.criterion?.id,
          b.criterion?.description,
          b.candidate?.candidate_sha,
          b.candidate?.worktree_ref,
          b.evidence?.evidence_id,
          b.evidence?.environment,
          b.evidence?.coverage_scope,
          b.evidence?.recorded_status,
        );
      });
      if (bindings.length > 0 || (state.constellationFilter === 'all' && matchesSearch(grp.title, grp.id, grp.intent_ref))) {
        filteredGroups.push({ ...grp, bindings });
      }
    }

    if (filteredGroups.length > 0) {
      const svgWrap = createEl(doc, 'div', 'dm-constellation-svg-wrap');
      svgWrap.appendChild(renderConstellationSVG(filteredGroups, isCurrentLive, sourceMode, constellation.observed_head_sha || state.snapshot.source.head_commit || ''));
      section.appendChild(svgWrap);

      const groupsEl = createEl(doc, 'div', 'dm-constellation-groups');
      for (const grp of filteredGroups) {
        const card = createEl(doc, 'article', 'dm-constellation-group');
        card.setAttribute('data-constellation-group', grp.id);
        card.setAttribute('data-group-kind', grp.group_kind || 'obligation');

        const gHead = createEl(doc, 'div', 'dm-constellation-group-head');
        const gLeft = createEl(doc, 'div', 'dm-subbar-group');
        gLeft.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', (grp.group_kind || 'obligation').replace('_', ' ')));
        if (grp.risk_tier) gLeft.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'risk: ' + grp.risk_tier));
        gLeft.appendChild(createEl(doc, 'h3', 'dm-card-title', grp.title || grp.id));
        gHead.appendChild(gLeft);

        const gTone = constellationApplicabilityTone(grp.conservative_state, sourceMode, isCurrentLive);
        gHead.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + gTone,
          CONSTELLATION_APPLICABILITY_LABELS[grp.conservative_state] || grp.conservative_state || 'Missing binding'));
        card.appendChild(gHead);

        const gMeta = [
          grp.id,
          grp.intent_ref ? 'intent: ' + grp.intent_ref : '',
          `required checks: ${grp.required_checks_count || 0}`,
          `applicable: ${grp.applicable_count || 0}`,
          grp.source_anchor ? 'source: ' + grp.source_anchor : '',
        ].filter(Boolean).join(' · ');
        card.appendChild(createEl(doc, 'div', 'dm-mono-id', gMeta));


        if (grp.stages && typeof grp.stages === 'object') {
          const sep = createEl(doc, 'div', 'dm-stage-separation');
          sep.setAttribute('data-stage-separation', grp.id);
          for (const [label, st] of [
            ['1. Admission', grp.stages.admission],
            ['2. Effect', grp.stages.effect],
            ['3. Verification', grp.stages.verification],
            ['4. Independent Proof', grp.stages.independent_proof],
          ]) {
            if (!st) continue;
            const cell = createEl(doc, 'div', 'dm-stage-sep-cell');
            cell.setAttribute('data-stage-state', st.state || 'missing');
            cell.appendChild(createEl(doc, 'span', 'dm-stage-sep-label', `${label} · ${st.state || 'missing'}`));
            cell.appendChild(createEl(doc, 'span', '', st.summary || 'Unavailable'));
            sep.appendChild(cell);
          }
          card.appendChild(sep);
        }


        const bGrid = createEl(doc, 'div', 'dm-constellation-bindings');
        for (const b of grp.bindings) {
          const bProj = bindingVerificationProjection(b, constellation.observed_head_sha || state.snapshot.source.head_commit || '', sourceMode, isCurrentLive);
          const btn = createEl(doc, 'button', 'dm-constellation-binding');
          btn.type = 'button';
          btn.setAttribute('data-binding-id', b.id);
          btn.setAttribute('data-binding-applicability', b.applicability || 'missing_binding');
          btn.setAttribute('data-binding-stage', b.stage || 'required');
          if (bProj) btn.setAttribute('data-verification-state', bProj.state);

          const bTop = createEl(doc, 'span', 'dm-card-head');
          const bTitle = b.criterion?.description || b.evidence?.evidence_id || b.criterion?.id || b.id;
          bTop.appendChild(createEl(doc, 'span', 'dm-card-title', bTitle));
          const bTone = constellationApplicabilityTone(b.applicability, sourceMode, isCurrentLive, b, constellation.observed_head_sha || '');
          const bBadgeLabel = (bProj && b.applicability === 'applicable' && bProj.state !== 'known_good')
            ? bProj.label
            : (CONSTELLATION_APPLICABILITY_LABELS[b.applicability] || b.applicability);
          bTop.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + bTone, bBadgeLabel));
          btn.appendChild(bTop);


          const rail = createEl(doc, 'ol', 'dm-progression-rail');
          rail.setAttribute('aria-label', 'Validation progression stages');
          const steps = Array.isArray(b.progression) ? b.progression : [];
          for (const step of steps) {
            const li = createEl(doc, 'li', 'dm-progression-step',
              `${CONSTELLATION_STAGE_LABELS[step.stage] || step.stage}: ${step.status}`);
            li.setAttribute('data-step-stage', step.stage);
            li.setAttribute('data-step-status', step.status);
            rail.appendChild(li);
          }
          btn.appendChild(rail);

          const cand = b.candidate || {};
          const ev = b.evidence || {};
          const pol = b.policy_custody || {};
          const metaLine = [
            b.criterion?.required ? 'required' : 'optional',
            ev.record_kind ? 'kind: ' + ev.record_kind : '',
            ev.recorded_status ? 'recorded: ' + ev.recorded_status : '',
            cand.candidate_sha ? 'candidate: ' + cand.candidate_sha.slice(0, 12) : 'candidate: unbound',
            cand.worktree_ref ? 'worktree: ' + cand.worktree_ref : '',
            ev.environment ? 'env: ' + ev.environment : '',
            ev.coverage_scope ? 'scope: ' + ev.coverage_scope : '',
            ev.freshness ? 'freshness: ' + ev.freshness : '',
            pol.revision_mismatch ? 'REVISION MISMATCH' : '',
            pol.lease_mismatch ? 'LEASE MISMATCH' : '',
            pol.policy_expired ? 'POLICY EXPIRED' : '',
            ev.revoked ? 'REVOKED' : '',
          ].filter(Boolean).join(' · ');
          btn.appendChild(createEl(doc, 'span', 'dm-mono-id', metaLine));
          if (b.applicability_reason) {
            btn.appendChild(createEl(doc, 'span', 'dm-info-card-body', b.applicability_reason));
          }
          btn.addEventListener('click', () => openInspector('proof_binding', bTitle, b));
          bGrid.appendChild(btn);
        }
        card.appendChild(bGrid);
        groupsEl.appendChild(card);
      }
      section.appendChild(groupsEl);
    } else {
      section.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'No constellation bindings match the active applicability or search filter.'));
    }


    const sepDom = constellation.separated || {};
    const buckets = [
      ['approvals', 'Approvals (Admission Only - Not Delivery Proof)', sepDom.approvals],
      ['claim_definitions', 'Claim Definitions (Assertions - Not Execution Proof)', sepDom.claim_definitions],
      ['task_verifications', 'Task Verification Records (Historical / Operational)', sepDom.task_verifications],
      ['health_cache', 'Derived Health Cache (Non-Authoritative)', sepDom.health_cache],
      ['unrelated_checks', 'Unrelated / Out-of-Scope Checks', sepDom.unrelated_checks],
    ].filter(([, , list]) => Array.isArray(list) && list.length > 0);

    if (buckets.length > 0) {
      const sepGrid = createEl(doc, 'div', 'dm-constellation-separated');
      sepGrid.setAttribute('data-constellation-separated', 'true');
      for (const [bKey, bHeading, list] of buckets) {
        const bucket = createEl(doc, 'div', 'dm-separated-bucket');
        bucket.setAttribute('data-separated-domain', bKey);
        bucket.appendChild(createEl(doc, 'h3', 'dm-panel-heading', `${bHeading} (${list.length})`));
        const ul = createEl(doc, 'ul', 'dm-separated-list');
        for (const rec of list.slice(0, 12)) {
          const li = createEl(doc, 'li', 'dm-separated-item');
          li.appendChild(createEl(doc, 'div', 'dm-mono-id',
            `${rec.id} · ${CONSTELLATION_APPLICABILITY_LABELS[rec.applicability] || rec.applicability}${rec.revoked ? ' · REVOKED' : ''}`));
          li.appendChild(createEl(doc, 'div', '', rec.title || rec.id));
          if (rec.reason) li.appendChild(createEl(doc, 'div', 'dm-info-card-body', rec.reason));
          if (rec.source_anchor) li.appendChild(createEl(doc, 'div', 'dm-mono-id', 'source: ' + rec.source_anchor));
          ul.appendChild(li);
        }
        bucket.appendChild(ul);
        sepGrid.appendChild(bucket);
      }
      section.appendChild(sepGrid);
    }

    parent.appendChild(section);
  }

  function renderProofsLens(workspaceNode) {
    const records = state.snapshot.proofs.map((record) => ({ record, details: evidenceDescription(record) }));
    const sub = createEl(doc, 'div', 'dm-subbar dm-proof-toolbar');
    const left = createEl(doc, 'div', 'dm-subbar-group');
    const search = createEl(doc, 'input', 'dm-input');
    search.type = 'search';
    search.placeholder = 'Filter proofs…';
    search.setAttribute('data-observation-filter', 'proofs');
    search.value = state.search;
    search.addEventListener('input', (e) => { state.search = e.target.value; renderWorkspaceOnly(); });
    left.appendChild(search);

    const resultFilter = createEl(doc, 'select', 'dm-input');
    resultFilter.setAttribute('aria-label', 'Filter by recorded result');
    const results = new Set(records.map(({ details }) => String(details.result)));
    if (state.proofResultFilter) results.add(state.proofResultFilter);
    for (const result of ['', ...Array.from(results).sort()]) {
      const option = createEl(doc, 'option', '', result || 'All recorded results');
      option.value = result;
      option.selected = state.proofResultFilter === result;
      resultFilter.appendChild(option);
    }
    resultFilter.addEventListener('change', (event) => {
      state.proofResultFilter = event.target.value;
      renderWorkspaceOnly();
    });
    left.appendChild(resultFilter);

    for (const [scope, label] of Object.entries(PROOF_SCOPE_LABELS)) {
      const n = scope === 'all' ? records.length : records.filter(({ details }) => details.scope === scope).length;
      const pill = createEl(doc, 'button', 'dm-pill-btn' + (state.proofFilter === scope ? ' dm-pill-btn--active' : ''), `${label} (${n})`);
      pill.type = 'button';
      pill.setAttribute('aria-pressed', String(state.proofFilter === scope));
      pill.addEventListener('click', () => { state.proofFilter = scope; renderWorkspaceOnly(); });
      left.appendChild(pill);
    }
    sub.appendChild(left);

    const sum = state.snapshot.summary || {};
    const denomParts = [
      `Applicable verified ${sum.proofs_current_verified_count || 0}/${sum.proofs_applicable_count || 0}`,
    ];
    if ((sum.proofs_failed_count || 0) > 0) denomParts.push(`${sum.proofs_failed_count} failed/denied`);
    if ((sum.proofs_contradictory_count || 0) > 0) denomParts.push(`${sum.proofs_contradictory_count} contradictory`);
    if ((sum.proofs_stale_count || 0) > 0) denomParts.push(`${sum.proofs_stale_count} stale`);
    if ((sum.proofs_unknown_binding_count || 0) > 0) denomParts.push(`${sum.proofs_unknown_binding_count} unbound`);
    if ((sum.proofs_non_proof_records_count || 0) > 0) denomParts.push(`${sum.proofs_non_proof_records_count} non-proof`);
    const denomPill = createEl(doc, 'span', 'dm-mono-id', denomParts.join(' · '));
    denomPill.setAttribute('data-proof-denominator', 'true');
    sub.appendChild(denomPill);

    workspaceNode.appendChild(sub);

    const scroll = createEl(doc, 'div', 'dm-scroll-view');
    const activeConstellation = state.constellationData || state.snapshot.validation_constellation;
    if (activeConstellation) {
      renderValidationConstellation(scroll, activeConstellation);
    }

    const visible = records.filter(({ record, details }) => {
      if (state.proofFilter !== 'all' && details.scope !== state.proofFilter) return false;
      if (state.proofResultFilter && String(details.result) !== state.proofResultFilter) return false;
      return matchesSearch(...evidenceSearchFields(record, details), record.applicability);
    });
    if (visible.length === 0) {
      if (!activeConstellation) {
        scroll.appendChild(renderEmpty('No evidence records match', 'Search by reported result, target, or candidate.'));
      }
      workspaceNode.appendChild(scroll);
      return;
    }

    const byTarget = new Map();
    for (const item of visible) {
      const target = item.record.target_ref || '';
      if (!byTarget.has(target)) byTarget.set(target, []);
      byTarget.get(target).push(item);
    }
    for (const [target, group] of byTarget) {
      const section = createEl(doc, 'section', 'dm-evidence-group');
      section.appendChild(createEl(doc, 'h2', 'dm-panel-heading', target ? 'Reported target · ' + target : 'Target unavailable'));
      const grid = createEl(doc, 'div', 'dm-card-grid');
      for (const { record, details } of group) grid.appendChild(evidenceRecordButton(record, details));
      section.appendChild(grid);
      scroll.appendChild(section);
    }
    workspaceNode.appendChild(scroll);
  }




  let obligationSnapshot;
  let obligationIndex;

  function currentObligations() {
    if (obligationSnapshot !== state.snapshot) {
      obligationSnapshot = state.snapshot;
      obligationIndex = indexObligationEvidence(state.snapshot);
    }
    return obligationIndex;
  }

  function openCoverageRecord(ref, returnFocus = '') {
    const { kind, data } = ref;
    const title = data.title || data.summary || data.id;
    if (kind === 'evolution_capsule') {
      if (!state.snapshot.evolution_capsules?.items.includes(data)) return;
      state.inspector = null;
      state.cmdkOpen = false;
      state.lens = 'evolution';
      state.evolutionView = 'capsules';
      state.evolutionCapsuleId = data.id;
      state.zoomLevel = 1;
      render();
      const heading = workspaceRef.querySelector('.dm-capsule-heading .dm-page-title');
      heading?.setAttribute('tabindex', '-1');
      heading?.focus();
      return;
    }
    openInspector(kind === 'obligation_evidence' ? 'proof' : kind, title, data, returnFocus);
    if (returnFocus) return;
    const heading = container.querySelector?.('[data-drawer="provenance"] .dm-page-title');
    heading?.setAttribute('tabindex', '-1');
    heading?.focus();
  }

  function obligationLink(ref) {
    const { data } = ref;
    const button = createEl(doc, 'button', 'dm-btn dm-obligation-link', data.title || data.summary || data.id);
    button.type = 'button';
    button.addEventListener('click', () => openCoverageRecord(ref));
    return button;
  }

  function renderObligationRequirements(parent, requirements, expanded) {
    if (!requirements?.length) {
      parent.appendChild(createEl(doc, 'span', 'dm-info-card-body',
        requirements === null ? 'Declared proof references unavailable' : 'No proof references declared'));
      return;
    }
    const list = createEl(doc, 'ul', 'dm-obligation-list');
    for (const item of expanded ? requirements : requirements.slice(0, 6)) {
      const entry = createEl(doc, 'li', 'dm-record-item');
      entry.appendChild(createEl(doc, 'div', 'dm-mono-id', item.name));
      entry.appendChild(createEl(doc, 'div', 'dm-info-card-body', item.label));
      if (expanded) {
        for (const ref of item.records) entry.appendChild(obligationLink(ref));
      }
      list.appendChild(entry);
    }
    if (!expanded && requirements.length > 6) {
      list.appendChild(createEl(doc, 'li', 'dm-info-card-body', `${requirements.length - 6} more in the obligation inspector`));
    }
    parent.appendChild(list);
  }

  function renderObligationMatrix(node, records) {
    const { source } = state.snapshot;
    const { rows } = currentObligations();
    const table = createEl(doc, 'table', 'dm-obligation-table');
    const observation = [source.repository, source.head_commit || source.head_sha, source.freshness, source.watermark].filter(Boolean).join(' · ');
    const caption = createEl(doc, 'caption', 'dm-info-card-body', 'Observed obligation coverage · ' + observation);
    caption.appendChild(createEl(doc, 'div', 'dm-info-card-body',
      'Current applicability unavailable. Linked records may fall outside this snapshot.'));
    table.appendChild(caption);

    const head = createEl(doc, 'thead');
    const headers = createEl(doc, 'tr');
    for (const title of ['Obligation', 'Intent reference', 'Recorded links', 'Required evidence']) {
      const header = createEl(doc, 'th', '', title);
      header.setAttribute('scope', 'col');
      headers.appendChild(header);
    }
    head.appendChild(headers);
    table.appendChild(head);

    const body = createEl(doc, 'tbody');
    const visible = new Set();
    for (const record of records) {
      const projected = rows.get(record.id);
      if (!projected || visible.has(record.id)) continue;
      visible.add(record.id);
      const row = createEl(doc, 'tr');
      const subject = createEl(doc, 'th');
      subject.setAttribute('scope', 'row');
      subject.appendChild(obligationLink({ kind: 'obligation', data: projected.record }));
      subject.appendChild(createEl(doc, 'div', 'dm-mono-id', record.id));
      subject.appendChild(createEl(doc, 'div', 'dm-info-card-body',
        projected.ambiguous ? 'Ambiguous obligation ID' : 'Recorded status: ' + (record.status || 'unknown')));
      row.appendChild(subject);
      row.appendChild(createEl(doc, 'td', 'dm-mono-id', record.provenance || 'Intent reference unavailable'));

      const links = createEl(doc, 'td');
      const unresolved = projected.links.filter((link) => !link.ref).length;
      links.appendChild(createEl(doc, 'div', 'dm-info-card-body',
        projected.links.length ? `${projected.links.length} recorded link${projected.links.length === 1 ? '' : 's'}` : 'No recorded links'));
      if (unresolved) links.appendChild(createEl(doc, 'div', 'dm-info-card-body', `${unresolved} unresolved`));

      row.appendChild(links);
      const requirements = createEl(doc, 'td');
      renderObligationRequirements(requirements, projected.requirements, false);
      row.appendChild(requirements);
      body.appendChild(row);
    }
    table.appendChild(body);
    node.appendChild(table);
  }

  function renderObligationInspection(body, kind, id) {
    if (state.inspector.source !== state.snapshot.source) {
      if (kind === 'obligation') {
        body.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'Reopen the obligation to inspect links in the current snapshot.'));
      }
      return;
    }
    const { rows, reverse } = currentObligations();
    if (kind !== 'obligation') {
      const links = reverse.get(JSON.stringify([kind === 'proof' ? 'obligation_evidence' : kind, id]));
      if (!links?.size) return;
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Linked obligations'));
      for (const row of links) body.appendChild(obligationLink({ kind: 'obligation', data: row.record }));
      return;
    }
    const row = rows.get(id);
    if (!row) {
      body.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'This obligation is outside the current snapshot.'));
      return;
    }
    if (row.ambiguous) {
      body.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'Multiple records share this obligation ID.'));
      return;
    }
    body.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Required evidence'));
    body.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'Current applicability unavailable.'));
    renderObligationRequirements(body, row.requirements, true);
    body.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Recorded relationships'));
    if (row.links.length === 0) {
      body.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'No recorded links in this snapshot.'));
    }
    for (const link of row.links) {
      const item = createEl(doc, 'div', 'dm-record-item');
      item.appendChild(createEl(doc, 'div', 'dm-mono-id', (link.kind || 'relationship') + ' ' + link.direction + ' ' + link.id));
      if (link.ref) item.appendChild(obligationLink(link.ref));
      else item.appendChild(createEl(doc, 'div', 'dm-info-card-body',
        link.ambiguous ? 'Ambiguous target identity' : 'Linked record missing from this snapshot'));
      body.appendChild(item);
    }
  }

  function renderContextLens(workspaceNode) {
    const snap = state.snapshot;
    const sub = createEl(doc, 'div', 'dm-subbar');
    const left = createEl(doc, 'div', 'dm-subbar-group');
    const search = createEl(doc, 'input', 'dm-input');
    search.type = 'search';
    search.placeholder = 'Filter context…';
    search.setAttribute('data-observation-filter', 'context');
    search.value = state.search;
    search.addEventListener('input', (e) => { state.search = e.target.value; renderWorkspaceOnly(); });
    left.appendChild(search);

    const kinds = ['all', 'commitment', 'decision', 'observation', 'obligation', 'knowledge', 'risk_zone'];
    for (const k of kinds) {
      const n = k === 'all' ? snap.knowledge.length : snap.knowledge.filter((item) => item.kind === k).length;
      if (k !== 'all' && n === 0) continue;
      const pill = createEl(doc, 'button', 'dm-pill-btn' + (state.contextFilter === k ? ' dm-pill-btn--active' : ''), `${k} (${n})`);
      pill.type = 'button';
      pill.addEventListener('click', () => { state.contextFilter = k; renderWorkspaceOnly(); });
      left.appendChild(pill);
    }
    sub.appendChild(left);

    const right = createEl(doc, 'div', 'dm-subbar-group');
    const gBtn = createEl(doc, 'button', 'dm-btn' + (state.contextGraphOpen ? ' dm-btn--active' : ''), 'Constellation');
    gBtn.type = 'button';
    gBtn.setAttribute('aria-pressed', String(state.contextGraphOpen));
    gBtn.addEventListener('click', () => { state.contextGraphOpen = !state.contextGraphOpen; renderWorkspaceOnly(); });
    right.appendChild(gBtn);
    sub.appendChild(right);
    workspaceNode.appendChild(sub);

    const scroll = createEl(doc, 'div', 'dm-scroll-view');
    const items = snap.knowledge.filter((k) => {
      if (state.contextFilter !== 'all' && k.kind !== state.contextFilter) return false;
      return matchesSearch(k.id, k.title, k.content, k.kind, k.provenance);
    });

    const showingObligations = state.contextFilter === 'obligation' && items.length > 0;
    if (showingObligations) renderObligationMatrix(scroll, items);
    if (state.contextGraphOpen && items.length > 0) {
      const nodes = items.slice(0, showingObligations ? 10 : 18)
        .map((data) => ({ kind: data.kind || 'knowledge', data }));
      let relations = snap.relations;
      if (showingObligations) {
        const { rows } = currentObligations();
        const keys = new Set(nodes.map((ref) => ref.data.id));
        relations = [];
        const include = (ref, from, to, kind) => {
          if (!keys.has(ref.data.id) && nodes.length < 18) {
            keys.add(ref.data.id);
            nodes.push(ref);
          }
          if (keys.has(ref.data.id)) relations.push({ from_id: from, to_id: to, kind });
        };
        for (const { data } of nodes.slice()) {
          const row = rows.get(data.id);
          if (!row || row.ambiguous) continue;
          for (const link of row.links) {
            if (!link.ref) continue;
            const [from, to] = link.direction === 'to' ? [data.id, link.id] : [link.id, data.id];
            include(link.ref, from, to, link.kind);
          }
          for (const requirement of row.requirements || []) {
            for (const ref of requirement.records) {
              include(ref, data.id, ref.data.id, ref.data.kind === 'claim' ? 'declared claim reference' : 'recorded event for declared claim');
            }
          }
        }
      }
      const svgW = 920;
      const svgH = 260;
      const wrap = createEl(doc, 'div', 'dm-canvas-wrap');
      wrap.style.minHeight = '260px';
      wrap.style.marginBottom = '16px';
      const svg = createSvg(doc, 'svg', {
        class: 'dm-constellation-svg',
        viewBox: `0 0 ${svgW} ${svgH}`,
        role: 'img',
        'aria-label': showingObligations ? 'Sample of recorded obligation and evidence links' : 'Knowledge constellation',
      });
      const pos = new Map();
      const cols = Math.min(6, Math.max(3, Math.ceil(nodes.length / 3)));
      nodes.forEach((ref, idx) => {
        const c = idx % cols;
        const r = Math.floor(idx / cols);
        pos.set(ref.data.id, { x: 88 + c * ((svgW - 176) / Math.max(1, cols - 1)), y: 54 + r * 78, ref });
      });
      for (const rel of relations) {
        const a = pos.get(rel.from_id);
        const b = pos.get(rel.to_id);
        if (a && b) {
          const edge = createSvg(doc, 'path', {
            d: `M ${a.x} ${a.y} Q ${(a.x + b.x) / 2} ${(a.y + b.y) / 2 - 16} ${b.x} ${b.y}`,
            class: 'dm-ribbon-recorded',
          });
          if (rel.kind) edge.appendChild(createSvg(doc, 'title', {}, rel.kind));
          svg.appendChild(edge);
        }
      }
      for (const { x, y, ref } of pos.values()) {
        const n = ref.data;
        const g = createSvg(doc, 'g', { class: 'dm-evo-well' });
        g.appendChild(createSvg(doc, 'circle', {
          cx: x, cy: y, r: 9,
          fill: state.theme === 'light' ? '#ffffff' : '#111113',
          stroke: state.theme === 'light' ? '#09090b' : '#fafafa',
          'stroke-width': 1.8,
        }));
        g.appendChild(createSvg(doc, 'text', { x, y: y + 25, 'text-anchor': 'middle', class: 'dm-svg-sub' }, truncateText(n.title || n.summary || n.id, 20)));
        g.addEventListener('click', () => openCoverageRecord(ref));
        svg.appendChild(g);
      }
      wrap.appendChild(svg);
      scroll.appendChild(wrap);
    }

    if (showingObligations) {
      workspaceNode.appendChild(scroll);
      return;
    }

    if (items.length === 0) {
      scroll.appendChild(renderEmpty('No institutional knowledge records match filter', 'Decapod records commitments, decisions, observations, obligations, and risk zones here.'));
      workspaceNode.appendChild(scroll);
      return;
    }

    const grid = createEl(doc, 'div', 'dm-card-grid');
    for (const k of items) {
      const card = createEl(doc, 'article', 'dm-info-card');
      const head = createEl(doc, 'div', 'dm-card-head');
      head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + (k.kind === 'obligation' ? 'neutral' : statusTone(k.status || k.kind)), k.kind || 'knowledge'));
      head.appendChild(createAgeLabel(doc, 'span', 'dm-mono-id', k.updated_at));
      card.appendChild(head);
      card.appendChild(createEl(doc, 'div', 'dm-card-title', k.title || k.id));
      if (k.content) card.appendChild(createEl(doc, 'div', 'dm-info-card-body', truncateText(k.content, 180)));
      card.addEventListener('click', () => openInspector(k.kind || 'knowledge', k.title || k.id, k));
      grid.appendChild(card);
    }
    scroll.appendChild(grid);
    workspaceNode.appendChild(scroll);
  }






  function currentIntentCoverage() {
    if (isIntentCoverageProjection(state.intentCoverageData)) {
      const obsRepo = state.intentCoverageData.observation?.repository || '';
      const snapRepo = state.snapshot?.source?.repository || '';
      if (!obsRepo || !snapRepo || obsRepo === snapRepo) return state.intentCoverageData;
    }
    if (isIntentCoverageProjection(state.snapshot?.intent_coverage)) {
      return state.snapshot.intent_coverage;
    }
    return null;
  }

  function coverageStateMeta(st) {
    const key = String(st || '').toLowerCase();
    return INTENT_COVERAGE_STATE_META[key] || { label: formatFieldLabel(key || 'unknown'), tone: 'neutral', glyph: '○' };
  }

  function compressCoverageRowsForDisplay(rows, compact) {
    const list = Array.isArray(rows) ? rows : [];
    if (!compact) {
      return { visible: list, omittedProvenCount: 0, compressed: false };
    }

    const mustKeep = [];
    const provenOnly = [];
    for (const row of list) {
      if (row.never_compress !== false || row.coverage_state !== 'proven' || (Array.isArray(row.gap_states) && row.gap_states.length > 0)) {
        mustKeep.push(row);
      } else {
        provenOnly.push(row);
      }
    }
    const maxProvenInCompact = 2;
    const keptProven = provenOnly.slice(0, maxProvenInCompact);
    const omittedProvenCount = Math.max(0, provenOnly.length - keptProven.length);
    return {
      visible: [...mustKeep, ...keptProven],
      omittedProvenCount,
      compressed: omittedProvenCount > 0,
    };
  }

  function renderCoverageBadge(stateKey) {
    const meta = coverageStateMeta(stateKey);
    const badge = createEl(doc, 'span', 'dm-badge dm-badge--' + meta.tone, `${meta.glyph} ${meta.label}`);
    badge.setAttribute('data-coverage-state', String(stateKey || 'unknown'));
    return badge;
  }

  function jumpToCoverageTarget(kind, id) {
    const snap = state.snapshot;
    if (kind === 'capsule') {
      const cap = snap.evolution_capsules?.items?.find((c) => c.id === id);
      if (cap) {
        openCoverageRecord({ kind: 'evolution_capsule', data: cap });
        return;
      }
    }
    if (kind === 'task') {
      const t = snap.tasks.find((item) => item.id === id);
      if (t) {
        openInspector('task', t.title || t.id, t);
        return;
      }
    }
    if (kind === 'decision') {
      const d = snap.knowledge.find((item) => item.id === id);
      if (d) {
        openInspector('decision', d.title || d.id, d);
        return;
      }
    }
    if (kind === 'workspace') {
      const w = snap.workspaces.find((item) => item.id === id);
      if (w) {
        openInspector('workspace', workspaceTitle(w), w);
        return;
      }
    }
    if (kind === 'proof' || kind === 'receipt' || kind === 'check' || kind === 'claim') {
      const p = snap.proofs.find((item) => item.id === id || item.id === 'claim:' + id);
      if (p) {
        openInspector('proof', p.summary || p.id, p);
        return;
      }
    }
    if (kind === 'obligation') {
      const cov = currentIntentCoverage();
      const row = cov?.obligations?.find((r) => r.id === id);
      if (row) {
        openInspector('intent_obligation', row.title || row.id, { row, coverage: cov });
        return;
      }
      const k = snap.knowledge.find((item) => item.id === id);
      if (k) openInspector('obligation', k.title || k.id, k);
    }
  }

  function renderIntentCoverageGraphSVG(cov, visibleRows) {
    const graph = cov.graph || { roots: [], nodes: [], edges: [], cycles: [], unresolved_references: [] };
    const nodes = Array.isArray(graph.nodes) ? graph.nodes : [];
    const edges = Array.isArray(graph.edges) ? graph.edges : [];
    const rootSet = new Set(Array.isArray(graph.roots) ? graph.roots : []);
    const visibleOblIDs = new Set(visibleRows.map((r) => r.id));

    const columns = [
      { id: 'intent', label: 'Intent & Decisions', kinds: new Set(['intent', 'decision']) },
      { id: 'obligation', label: 'Obligations', kinds: new Set(['obligation']) },
      { id: 'impl', label: 'Capsules & Artifacts', kinds: new Set(['capsule', 'task', 'workspace', 'artifact']) },
      { id: 'proof', label: 'Checks, Receipts & Gaps', kinds: new Set(['claim', 'check', 'receipt', 'unresolved_reference']) },
    ];

    const buckets = columns.map(() => []);
    for (const n of nodes) {
      if (n.kind === 'obligation' && visibleOblIDs.size > 0 && !visibleOblIDs.has(n.id)) continue;
      const colIdx = columns.findIndex((c) => c.kinds.has(n.kind));
      if (colIdx !== -1 && buckets[colIdx].length < 10) {
        buckets[colIdx].push(n);
      }
    }

    const maxRows = Math.max(1, ...buckets.map((b) => b.length));
    const svgW = 980;
    const svgH = Math.max(240, 74 + maxRows * 56);
    const wrap = createEl(doc, 'div', 'dm-canvas-wrap dm-ic-graph-wrap');
    wrap.setAttribute('data-intent-coverage-graph', 'true');

    const graphMeta = createEl(doc, 'div', 'dm-ic-graph-head');
    graphMeta.appendChild(createEl(doc, 'span', 'dm-panel-heading', 'Directed Typed Coverage Network'));
    const stats = [
      `${nodes.length} nodes`,
      `${edges.length} directed edges`,
      `${rootSet.size} root${rootSet.size === 1 ? '' : 's'}`,
      `${(graph.cycles || []).length} cycle${(graph.cycles || []).length === 1 ? '' : 's'}`,
      `${(graph.unresolved_references || []).length} unresolved ref${(graph.unresolved_references || []).length === 1 ? '' : 's'}`,
    ];
    graphMeta.appendChild(createEl(doc, 'span', 'dm-mono-id', stats.join(' · ')));
    wrap.appendChild(graphMeta);

    const svg = createSvg(doc, 'svg', {
      class: 'dm-ic-graph-svg',
      viewBox: `0 0 ${svgW} ${svgH}`,
      role: 'img',
      'aria-label': 'Directed typed intent coverage network from intent and obligations through capsules and artifacts to checks and receipts',
    });

    const colW = (svgW - 48) / columns.length;
    const pos = new Map();

    columns.forEach((col, cIdx) => {
      const colX = 24 + cIdx * colW;
      svg.appendChild(createSvg(doc, 'text', {
        x: colX + 8,
        y: 24,
        class: 'dm-ic-col-label',
      }, col.label));
      const list = buckets[cIdx];
      list.forEach((n, rIdx) => {
        const nx = colX + 6;
        const ny = 42 + rIdx * 54;
        const nw = colW - 22;
        const nh = 42;
        pos.set(n.id, { x: nx, y: ny, w: nw, h: nh, cx: nx + nw / 2, cy: ny + nh / 2, node: n });
      });
    });

    const edgeLayer = createSvg(doc, 'g', { class: 'dm-ic-edges' });
    for (const e of edges) {
      const from = pos.get(e.from_id);
      const to = pos.get(e.to_id);
      if (!from || !to) continue;
      let d;
      if (e.from_id === e.to_id) {
        d = `M ${from.x + from.w} ${from.cy - 6} C ${from.x + from.w + 26} ${from.cy - 24}, ${from.x + from.w + 26} ${from.cy + 24}, ${from.x + from.w} ${from.cy + 6}`;
      } else if (Math.abs(from.x - to.x) < 10) {
        const arcX = Math.max(from.x, to.x) + from.w + 18;
        d = `M ${from.x + from.w} ${from.cy} Q ${arcX} ${(from.cy + to.cy) / 2} ${to.x + to.w} ${to.cy}`;
      } else {
        const x1 = from.x < to.x ? from.x + from.w : from.x;
        const x2 = from.x < to.x ? to.x : to.x + to.w;
        const midX = (x1 + x2) / 2;
        d = `M ${x1} ${from.cy} C ${midX} ${from.cy}, ${midX} ${to.cy}, ${x2} ${to.cy}`;
      }
      const cls = [
        'dm-ic-edge',
        !e.resolved ? 'dm-ic-edge--unresolved' : '',
        e.in_cycle ? 'dm-ic-edge--cycle' : '',
        e.kind === 'obligation_contradicts' ? 'dm-ic-edge--contradicted' : '',
        e.relation_class === 'witnessed' ? 'dm-ic-edge--witnessed' : '',
      ].filter(Boolean).join(' ');
      const path = createSvg(doc, 'path', {
        d,
        class: cls,
        'data-edge-kind': e.kind || '',
        'data-relation-class': e.relation_class || '',
        'data-in-cycle': e.in_cycle ? 'true' : 'false',
      });
      path.appendChild(createSvg(doc, 'title', {}, `${e.from_id} -> ${e.to_id} (${e.kind}, ${e.relation_class}${e.in_cycle ? ', cycle' : ''}${!e.resolved ? ', unresolved' : ''})`));
      edgeLayer.appendChild(path);
    }
    svg.appendChild(edgeLayer);

    const nodeLayer = createSvg(doc, 'g', { class: 'dm-ic-nodes' });
    for (const { x, y, w, h, node } of pos.values()) {
      const tone = node.coverage_state ? coverageStateMeta(node.coverage_state).tone : (node.kind === 'unresolved_reference' ? 'rose' : 'neutral');
      const g = createSvg(doc, 'g', {
        class: `dm-ic-node dm-ic-node--${tone}` + (node.in_cycle ? ' dm-ic-node--cycle' : ''),
        role: 'button',
        tabindex: '0',
        'data-node-id': node.id,
        'data-node-kind': node.kind,
        'data-coverage-root': rootSet.has(node.id) ? 'true' : 'false',
        'data-in-cycle': node.in_cycle ? 'true' : 'false',
        'aria-label': `${node.kind} ${node.title || node.id}${node.coverage_state ? ', ' + coverageStateMeta(node.coverage_state).label : ''}`,
      });
      g.appendChild(createSvg(doc, 'rect', {
        x, y, width: w, height: h, rx: 6,
        class: 'dm-ic-node-box',
      }));
      const prefix = rootSet.has(node.id) ? '★ ' : (node.in_cycle ? '↻ ' : '');
      g.appendChild(createSvg(doc, 'text', {
        x: x + 8, y: y + 17,
        class: 'dm-ic-node-title',
      }, truncateText(prefix + (node.title || node.id), 28)));
      const subParts = [node.kind, node.epistemic_role];
      if (node.coverage_state) subParts.push(coverageStateMeta(node.coverage_state).label);
      if (node.in_cycle) subParts.push('cycle');
      g.appendChild(createSvg(doc, 'text', {
        x: x + 8, y: y + 33,
        class: 'dm-ic-node-sub',
      }, truncateText(subParts.filter(Boolean).join(' · '), 32)));
      g.appendChild(createSvg(doc, 'title', {}, `${node.canonical_id || node.id} (${node.epistemic_role}, ${node.requirement_level || 'unknown'})`));
      const onSelect = () => jumpToCoverageTarget(node.kind, node.id);
      g.addEventListener('click', onSelect);
      g.addEventListener('keydown', (ev) => {
        if (ev.key === 'Enter' || ev.key === ' ') {
          ev.preventDefault();
          onSelect();
        }
      });
      nodeLayer.appendChild(g);
    }
    svg.appendChild(nodeLayer);
    wrap.appendChild(svg);
    return wrap;
  }

  function renderIntentCoverageLens(workspaceNode) {
    const cov = currentIntentCoverage();
    const scroll = createEl(doc, 'div', 'dm-scroll-view dm-ic-view');
    scroll.setAttribute('data-intent-coverage-view', 'true');

    if (!cov) {
      scroll.appendChild(renderEmpty(
        'Intent coverage projection unavailable',
        state.intentCoverageError || 'Connect a Decapod repository snapshot with recorded obligations or query /api/v1/intent-coverage.',
      ));
      workspaceNode.appendChild(scroll);
      return;
    }

    const obs = cov.observation || {};
    const sum = cov.summary || {};
    const prov = cov.intent_provenance || {};
    const allRows = Array.isArray(cov.obligations) ? cov.obligations : [];


    const summaryBanner = createEl(doc, 'section', 'dm-ic-summary');
    summaryBanner.setAttribute('data-intent-coverage-summary', 'true');

    const ratioBlock = createEl(doc, 'div', 'dm-ic-ratio-block');
    ratioBlock.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Authoritative Obligation Coverage'));
    let ratioHeadline;
    let ratioTone = 'neutral';
    if (sum.denominator_known === true && Number.isFinite(sum.authoritative_ratio) && sum.ratio_denominator > 0) {
      const pct = Math.round(sum.authoritative_ratio * 100);
      ratioHeadline = `${sum.ratio_numerator} / ${sum.ratio_denominator} required obligations proven (${pct}%)`;
      ratioTone = sum.ratio_numerator === sum.ratio_denominator ? 'emerald' : (sum.contradicted_count > 0 || sum.missing_implementation_count > 0 ? 'rose' : 'amber');
    } else if (sum.denominator_status === 'incomplete_window') {
      ratioHeadline = `${sum.ratio_numerator || 0} / ${sum.ratio_denominator || 0} observed · Denominator incomplete (bounded window)`;
      ratioTone = 'amber';
    } else {
      ratioHeadline = '0 required obligations recorded · Ratio unavailable';
      ratioTone = 'neutral';
    }
    const ratioVal = createEl(doc, 'div', 'dm-ic-ratio-val', ratioHeadline);
    ratioVal.setAttribute('data-authoritative-ratio', 'true');
    ratioVal.setAttribute('data-uses-file-counts', 'false');
    ratioBlock.appendChild(ratioVal);
    ratioBlock.appendChild(createEl(doc, 'div', 'dm-info-card-body',
      'Computed strictly from authoritative required obligations and applicable candidate-bound proof verdicts. File-count percentages are never used.'));

    const metaRow = createEl(doc, 'div', 'dm-pill-wrap');
    metaRow.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + ratioTone, sum.denominator_status || 'unknown'));
    metaRow.appendChild(createEl(doc, 'span', 'dm-badge', 'Read-Only'));
    if (obs.repository) metaRow.appendChild(createEl(doc, 'span', 'dm-badge dm-mono-id', obs.repository));
    if (obs.branch) metaRow.appendChild(createEl(doc, 'span', 'dm-badge dm-mono-id', obs.branch));
    if (obs.observed_head) metaRow.appendChild(createEl(doc, 'span', 'dm-badge dm-mono-id', 'HEAD ' + String(obs.observed_head).slice(0, 12)));
    if (obs.base_sha) metaRow.appendChild(createEl(doc, 'span', 'dm-badge dm-mono-id', 'base ' + String(obs.base_sha).slice(0, 12)));
    if (obs.freshness) metaRow.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + statusTone(obs.freshness), 'freshness: ' + obs.freshness));
    if (obs.watermark) metaRow.appendChild(createEl(doc, 'span', 'dm-badge dm-mono-id', obs.watermark));
    ratioBlock.appendChild(metaRow);
    summaryBanner.appendChild(ratioBlock);

    const kpiGrid = createEl(doc, 'div', 'dm-kpi-row dm-ic-kpi-row');
    const kpiItems = [
      { lbl: 'Required', val: String(sum.required_obligations || 0) },
      { lbl: 'Proven', val: String(sum.proven_obligations || 0) },
      { lbl: 'Unproven Gaps', val: String(sum.unproven_obligations || 0) },
      { lbl: 'Missing Impl', val: String(sum.missing_implementation_count || 0) },
      { lbl: 'Contradicted', val: String(sum.contradicted_count || 0) },
      { lbl: 'Claimed Unproven', val: String(sum.claimed_unproven_count || 0) },
      { lbl: 'Unrelated Ignored', val: String(sum.unrelated_checks_ignored || 0) },
      { lbl: 'Unsupported Captions', val: String(sum.unsupported_captions_count || 0) },
    ];
    for (const m of kpiItems) {
      const cell = createEl(doc, 'div', 'dm-kpi-cell');
      cell.appendChild(createEl(doc, 'div', 'dm-kpi-val', m.val));
      cell.appendChild(createEl(doc, 'div', 'dm-kpi-lbl', m.lbl));
      kpiGrid.appendChild(cell);
    }
    summaryBanner.appendChild(kpiGrid);

    if (Array.isArray(obs.disclosures) && obs.disclosures.length > 0) {
      const discWrap = createEl(doc, 'div', 'dm-ic-disclosures');
      for (const msg of obs.disclosures) {
        discWrap.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'Disclosure: ' + msg));
      }
      summaryBanner.appendChild(discWrap);
    }
    scroll.appendChild(summaryBanner);


    const provCard = createEl(doc, 'section', 'dm-ic-provenance');
    provCard.setAttribute('data-intent-provenance', 'true');
    provCard.appendChild(createEl(doc, 'h2', 'dm-panel-heading', 'Original vs Accepted Intent & Material Decisions'));

    const provGrid = createEl(doc, 'div', 'dm-kv-grid');
    provGrid.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Original Intent'));
    provGrid.appendChild(createEl(doc, 'div', 'dm-kv-val', prov.original_intent || 'Not explicitly recorded (never inferred from task titles)'));
    provGrid.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Accepted Intent'));
    provGrid.appendChild(createEl(doc, 'div', 'dm-kv-val', prov.accepted_intent || 'Not explicitly recorded'));
    if (prov.intent_revision) {
      provGrid.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Intent Revision'));
      provGrid.appendChild(createEl(doc, 'div', 'dm-kv-val dm-mono-id', prov.intent_revision));
    }
    provCard.appendChild(provGrid);

    if (Array.isArray(prov.superseded_intents) && prov.superseded_intents.length > 0) {
      provCard.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Superseded Intents (${prov.superseded_intents.length})`));
      const supList = createEl(doc, 'div', 'dm-pill-wrap');
      for (const si of prov.superseded_intents) {
        supList.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', `${si.title || si.id} (${si.status || 'superseded'})`));
      }
      provCard.appendChild(supList);
    }

    if (Array.isArray(prov.material_decisions) && prov.material_decisions.length > 0) {
      provCard.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Material Decisions (${prov.material_decisions.length})`));
      const decList = createEl(doc, 'div', 'dm-ic-decision-list');
      for (const dec of prov.material_decisions) {
        const btn = createEl(doc, 'button', 'dm-btn dm-ic-decision-chip');
        btn.type = 'button';
        btn.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + (dec.status === 'revoked' ? 'rose' : dec.status === 'superseded' ? 'amber' : 'neutral'), dec.status || 'recorded'));
        btn.appendChild(createEl(doc, 'span', '', dec.title || dec.id));
        if (Array.isArray(dec.linked_obligation_ids) && dec.linked_obligation_ids.length > 0) {
          btn.appendChild(createEl(doc, 'span', 'dm-mono-id', `${dec.linked_obligation_ids.length} obl`));
        }
        btn.addEventListener('click', () => jumpToCoverageTarget('decision', dec.id));
        decList.appendChild(btn);
      }
      provCard.appendChild(decList);
    }

    if (Array.isArray(prov.changing_constraints) && prov.changing_constraints.length > 0) {
      provCard.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Constraints & Risk Zones (${prov.changing_constraints.length})`));
      const cWrap = createEl(doc, 'div', 'dm-pill-wrap');
      for (const c of prov.changing_constraints) {
        cWrap.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', `${c.title || c.id} (${c.status || c.kind})`));
      }
      provCard.appendChild(cWrap);
    }
    scroll.appendChild(provCard);


    const sub = createEl(doc, 'div', 'dm-subbar');
    const left = createEl(doc, 'div', 'dm-subbar-group');
    const search = createEl(doc, 'input', 'dm-input');
    search.type = 'search';
    search.placeholder = 'Filter obligations, intents, checks...';
    search.setAttribute('data-observation-filter', 'coverage');
    search.value = state.coverageSearch;
    search.addEventListener('input', (e) => { state.coverageSearch = e.target.value; renderWorkspaceOnly(); });
    left.appendChild(search);

    const filterChoices = [
      { id: 'all', label: `All (${allRows.length})` },
      { id: 'unproven', label: `Unproven (${allRows.filter((r) => r.coverage_state !== 'proven').length})` },
      ...Object.keys(INTENT_COVERAGE_STATE_META).map((st) => ({
        id: st,
        label: `${coverageStateMeta(st).label} (${allRows.filter((r) => r.coverage_state === st || (r.gap_states || []).includes(st)).length})`,
        count: allRows.filter((r) => r.coverage_state === st || (r.gap_states || []).includes(st)).length,
      })),
    ];
    for (const fc of filterChoices) {
      if (fc.id !== 'all' && fc.id !== 'unproven' && fc.count === 0) continue;
      const pill = createEl(doc, 'button', 'dm-pill-btn' + (state.coverageStateFilter === fc.id ? ' dm-pill-btn--active' : ''), fc.label);
      pill.type = 'button';
      pill.setAttribute('data-coverage-filter', fc.id);
      pill.addEventListener('click', () => { state.coverageStateFilter = fc.id; renderWorkspaceOnly(); });
      left.appendChild(pill);
    }
    sub.appendChild(left);

    const right = createEl(doc, 'div', 'dm-subbar-group');
    const graphBtn = createEl(doc, 'button', 'dm-btn' + (state.coverageShowGraph ? ' dm-btn--active' : ''), 'Directed Graph');
    graphBtn.type = 'button';
    graphBtn.setAttribute('data-action', 'toggle-coverage-graph');
    graphBtn.setAttribute('aria-pressed', String(state.coverageShowGraph));
    graphBtn.addEventListener('click', () => { state.coverageShowGraph = !state.coverageShowGraph; renderWorkspaceOnly(); });
    right.appendChild(graphBtn);

    const compactBtn = createEl(doc, 'button', 'dm-btn' + (state.coverageCompact ? ' dm-btn--active' : ''), 'Compact View');
    compactBtn.type = 'button';
    compactBtn.setAttribute('data-action', 'toggle-coverage-compact');
    compactBtn.setAttribute('aria-pressed', String(state.coverageCompact));
    compactBtn.title = 'Fold excess proven rows while strictly preserving every missing/unproven requirement';
    compactBtn.addEventListener('click', () => { state.coverageCompact = !state.coverageCompact; renderWorkspaceOnly(); });
    right.appendChild(compactBtn);
    sub.appendChild(right);
    workspaceNode.appendChild(sub);

    const qLower = state.coverageSearch.trim().toLowerCase();
    const filteredRows = allRows.filter((row) => {
      if (state.coverageStateFilter === 'unproven' && row.coverage_state === 'proven') return false;
      if (state.coverageStateFilter !== 'all' && state.coverageStateFilter !== 'unproven') {
        if (row.coverage_state !== state.coverageStateFilter && !(row.gap_states || []).includes(state.coverageStateFilter)) return false;
      }
      if (!qLower) return true;
      const hay = [
        row.id, row.title, row.intent_ref, row.coverage_state,
        ...(row.gap_states || []), ...(row.linked_task_ids || []), ...(row.linked_capsule_ids || []),
        ...(row.required_checks || []).map((c) => c.name),
      ].join(' ').toLowerCase();
      return hay.includes(qLower);
    });

    const { visible: displayRows, omittedProvenCount, compressed } = compressCoverageRowsForDisplay(filteredRows, state.coverageCompact);
    if (compressed || cov.compression?.compressed) {
      const omitted = omittedProvenCount + Number(cov.compression?.omitted_proven_count || 0);
      const compNote = createEl(doc, 'div', 'dm-ic-compression-banner',
        `Compression active: ${omitted} proven obligation${omitted === 1 ? '' : 's'} folded. All missing, unproven, contradicted, stale, orphaned, and unresolved requirements are preserved.`);
      compNote.setAttribute('data-compression-banner', 'true');
      scroll.appendChild(compNote);
    }


    if (state.coverageShowGraph && ((cov.graph?.nodes || []).length > 0 || displayRows.length > 0)) {
      scroll.appendChild(renderIntentCoverageGraphSVG(cov, displayRows));
    }


    if (displayRows.length === 0) {
      scroll.appendChild(renderEmpty('No obligations match the active coverage filter', 'Adjust search or gap state filters to inspect all recorded obligations.'));
    } else {
      const table = createEl(doc, 'table', 'dm-obligation-table dm-ic-matrix');
      table.setAttribute('data-intent-coverage-matrix', 'true');
      table.appendChild(createEl(doc, 'caption', 'dm-info-card-body',
        `Intent Coverage Matrix: requirement -> capsule -> artifact -> check/receipt (${displayRows.length} shown of ${allRows.length})`));

      const thead = createEl(doc, 'thead');
      const hr = createEl(doc, 'tr');
      for (const colTitle of ['Obligation & Gap State', 'Intent & Decisions', 'Capsules & Artifacts', 'Checks, Receipts & Captions']) {
        const th = createEl(doc, 'th', '', colTitle);
        th.setAttribute('scope', 'col');
        hr.appendChild(th);
      }
      thead.appendChild(hr);
      table.appendChild(thead);

      const tbody = createEl(doc, 'tbody');
      for (const row of displayRows) {
        const tr = createEl(doc, 'tr', 'dm-ic-row');
        tr.setAttribute('data-obligation-id', row.id);
        tr.setAttribute('data-coverage-state', row.coverage_state);


        const c1 = createEl(doc, 'th');
        c1.setAttribute('scope', 'row');
        const titleBtn = createEl(doc, 'button', 'dm-btn dm-obligation-link', row.title || row.id);
        titleBtn.type = 'button';
        titleBtn.setAttribute('data-action', 'inspect-coverage-obligation');
        titleBtn.addEventListener('click', () => openInspector('intent_obligation', row.title || row.id, { row, coverage: cov }));
        c1.appendChild(titleBtn);
        c1.appendChild(createEl(doc, 'div', 'dm-mono-id', `${row.id} · ${row.requirement_level || 'required'} · recorded: ${row.recorded_status || 'unknown'}`));
        const badges = createEl(doc, 'div', 'dm-pill-wrap');
        badges.appendChild(renderCoverageBadge(row.coverage_state));
        for (const gs of (row.gap_states || [])) {
          if (gs !== row.coverage_state) badges.appendChild(renderCoverageBadge(gs));
        }
        if (row.in_cycle) badges.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', '↻ Cycle'));
        c1.appendChild(badges);
        if (Array.isArray(row.gap_reasons) && row.gap_reasons.length > 0) {
          c1.appendChild(createEl(doc, 'div', 'dm-info-card-body', row.gap_reasons[0]));
        }
        tr.appendChild(c1);


        const c2 = createEl(doc, 'td');
        c2.appendChild(createEl(doc, 'div', 'dm-mono-id', row.intent_ref || 'No intent_ref recorded'));
        if (row.original_intent_id) {
          c2.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'Original: ' + row.original_intent_id));
        }
        if (row.accepted_intent_id) {
          c2.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'Accepted: ' + row.accepted_intent_id));
        }
        for (const decId of (row.linked_decision_ids || [])) {
          const dBtn = createEl(doc, 'button', 'dm-btn dm-obligation-link', 'Decision: ' + decId);
          dBtn.type = 'button';
          dBtn.addEventListener('click', () => jumpToCoverageTarget('decision', decId));
          c2.appendChild(dBtn);
        }
        tr.appendChild(c2);


        const c3 = createEl(doc, 'td');
        if (!row.implementation_observed) {
          c3.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--rose', '✕ Missing implementation'));
        }
        for (const capId of (row.linked_capsule_ids || [])) {
          const cBtn = createEl(doc, 'button', 'dm-btn dm-obligation-link', 'Capsule: ' + capId);
          cBtn.type = 'button';
          cBtn.addEventListener('click', () => jumpToCoverageTarget('capsule', capId));
          c3.appendChild(cBtn);
        }
        for (const taskId of (row.linked_task_ids || [])) {
          const tBtn = createEl(doc, 'button', 'dm-btn dm-obligation-link', 'Task: ' + taskId);
          tBtn.type = 'button';
          tBtn.addEventListener('click', () => jumpToCoverageTarget('task', taskId));
          c3.appendChild(tBtn);
        }
        for (const art of (row.linked_artifacts || [])) {
          const aBtn = createEl(doc, 'button', 'dm-btn dm-obligation-link', `${art.kind}: ${art.label || art.id}`);
          aBtn.type = 'button';
          aBtn.addEventListener('click', () => jumpToCoverageTarget(art.kind === 'workspace' ? 'workspace' : 'obligation', art.kind === 'workspace' ? art.id : row.id));
          c3.appendChild(aBtn);
        }
        tr.appendChild(c3);


        const c4 = createEl(doc, 'td');
        if (Array.isArray(row.required_checks) && row.required_checks.length > 0) {
          const ul = createEl(doc, 'ul', 'dm-obligation-list');
          for (const rc of row.required_checks) {
            const li = createEl(doc, 'li', 'dm-record-item');
            li.appendChild(createEl(doc, 'div', 'dm-mono-id', `${rc.name} (${rc.status})`));
            li.appendChild(createEl(doc, 'div', 'dm-info-card-body', rc.explanation || ''));
            ul.appendChild(li);
          }
          c4.appendChild(ul);
        } else if (Array.isArray(row.receipts) && row.receipts.length > 0) {
          for (const rec of row.receipts.slice(0, 4)) {
            const rBtn = createEl(doc, 'button', 'dm-btn dm-obligation-link', `${rec.kind}: ${rec.id} (${rec.applicable ? 'applicable' : 'not applicable'})`);
            rBtn.type = 'button';
            rBtn.addEventListener('click', () => jumpToCoverageTarget('proof', rec.id));
            c4.appendChild(rBtn);
          }
        } else {
          c4.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'No applicable verification receipts observed.'));
        }
        for (const cap of (row.captions || [])) {
          if (!cap.verified_claim_allowed) {
            const warn = createEl(doc, 'div', 'dm-ic-caption-warn', `Unsupported caption (${cap.source_kind}): ${truncateText(cap.text, 80)} · Not verified`);
            warn.setAttribute('data-unsupported-caption', 'true');
            c4.appendChild(warn);
          }
        }
        tr.appendChild(c4);

        tbody.appendChild(tr);
      }
      table.appendChild(tbody);
      scroll.appendChild(table);
    }


    const unmapped = cov.unmapped_effects || {};
    const unresRefs = cov.graph?.unresolved_references || [];
    const totalUnmapped = (unmapped.unclassified_task_ids?.length || 0)
      + (unmapped.unclassified_artifact_ids?.length || 0)
      + (unmapped.unclassified_proof_ids?.length || 0)
      + unresRefs.length;
    if (totalUnmapped > 0) {
      const sec = createEl(doc, 'section', 'dm-ic-unmapped');
      sec.setAttribute('data-intent-unmapped', 'true');
      sec.appendChild(createEl(doc, 'h2', 'dm-panel-heading', `Unmapped Effects & Unresolved References (${totalUnmapped})`));
      if (unresRefs.length > 0) {
        const list = createEl(doc, 'ul', 'dm-obligation-list');
        for (const ur of unresRefs) {
          const li = createEl(doc, 'li', 'dm-record-item');
          li.appendChild(createEl(doc, 'div', 'dm-mono-id', `${ur.ref_kind}: ${ur.from_id} -> ${ur.target_ref}`));
          li.appendChild(createEl(doc, 'div', 'dm-info-card-body', ur.explanation));
          list.appendChild(li);
        }
        sec.appendChild(list);
      }
      const pills = createEl(doc, 'div', 'dm-pill-wrap');
      for (const tid of (unmapped.unclassified_task_ids || [])) {
        const b = createEl(doc, 'button', 'dm-btn dm-obligation-link', 'Unmapped task: ' + tid);
        b.type = 'button';
        b.addEventListener('click', () => jumpToCoverageTarget('task', tid));
        pills.appendChild(b);
      }
      for (const pid of (unmapped.unclassified_proof_ids || [])) {
        const b = createEl(doc, 'button', 'dm-btn dm-obligation-link', 'Unmapped check: ' + pid);
        b.type = 'button';
        b.addEventListener('click', () => jumpToCoverageTarget('proof', pid));
        pills.appendChild(b);
      }
      for (const aid of (unmapped.unclassified_artifact_ids || [])) {
        pills.appendChild(createEl(doc, 'span', 'dm-badge', 'Unmapped artifact: ' + aid));
      }
      sec.appendChild(pills);
      scroll.appendChild(sec);
    }

    workspaceNode.appendChild(scroll);
  }

  function renderIntentObligationInspectorBody(body, payload) {
    const row = payload?.row;
    const cov = payload?.coverage || currentIntentCoverage();
    if (!row) return;

    const badges = createEl(doc, 'div', 'dm-pill-wrap');
    badges.appendChild(renderCoverageBadge(row.coverage_state));
    for (const gs of (row.gap_states || [])) {
      if (gs !== row.coverage_state) badges.appendChild(renderCoverageBadge(gs));
    }
    if (row.in_cycle) badges.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', '↻ In Cycle'));
    body.appendChild(badges);

    if (row.content) body.appendChild(createEl(doc, 'div', 'dm-info-card-body', row.content));

    const kv = createEl(doc, 'div', 'dm-kv-grid');
    for (const [k, v] of [
      ['Obligation ID', row.id],
      ['Requirement Level', row.requirement_level || 'required'],
      ['Recorded Status', row.recorded_status || 'unknown'],
      ['Intent Ref', row.intent_ref || 'Unavailable'],
      ['Implementation Observed', row.implementation_observed ? 'Yes' : 'No (missing implementation)'],
      ['Applicable Proof Verified', row.applicable_proof_verified ? 'Yes' : 'No'],
      ['Observed HEAD', cov?.observation?.observed_head || 'Unavailable'],
      ['Freshness', cov?.observation?.freshness || 'unknown'],
    ]) {
      kv.appendChild(createEl(doc, 'div', 'dm-kv-key', k));
      kv.appendChild(createEl(doc, 'div', 'dm-kv-val', String(v)));
    }
    body.appendChild(kv);

    if (Array.isArray(row.gap_reasons) && row.gap_reasons.length > 0) {
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Gap Diagnostics'));
      const ul = createEl(doc, 'ul', 'dm-obligation-list');
      for (const reason of row.gap_reasons) {
        ul.appendChild(createEl(doc, 'li', 'dm-record-item', reason));
      }
      body.appendChild(ul);
    }

    if (Array.isArray(row.linked_capsule_ids) && row.linked_capsule_ids.length > 0) {
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Linked Capsules'));
      for (const cid of row.linked_capsule_ids) {
        const b = createEl(doc, 'button', 'dm-btn dm-obligation-link', cid);
        b.type = 'button';
        b.addEventListener('click', () => jumpToCoverageTarget('capsule', cid));
        body.appendChild(b);
      }
    }

    if (Array.isArray(row.linked_task_ids) && row.linked_task_ids.length > 0) {
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Linked Tasks'));
      for (const tid of row.linked_task_ids) {
        const b = createEl(doc, 'button', 'dm-btn dm-obligation-link', tid);
        b.type = 'button';
        b.addEventListener('click', () => jumpToCoverageTarget('task', tid));
        body.appendChild(b);
      }
    }

    if (Array.isArray(row.required_checks) && row.required_checks.length > 0) {
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Required Checks'));
      const ul = createEl(doc, 'ul', 'dm-obligation-list');
      for (const rc of row.required_checks) {
        const li = createEl(doc, 'li', 'dm-record-item');
        li.appendChild(createEl(doc, 'div', 'dm-mono-id', `${rc.name} · ${rc.status} · deduped receipts: ${rc.deduplicated_receipt_count || 0}`));
        li.appendChild(createEl(doc, 'div', 'dm-info-card-body', rc.explanation || ''));
        for (const rid of (rc.receipt_ids || [])) {
          const rb = createEl(doc, 'button', 'dm-btn dm-obligation-link', 'Inspect receipt: ' + rid);
          rb.type = 'button';
          rb.addEventListener('click', () => jumpToCoverageTarget('proof', rid));
          li.appendChild(rb);
        }
        ul.appendChild(li);
      }
      body.appendChild(ul);
    }

    if (Array.isArray(row.receipts) && row.receipts.length > 0) {
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Linked Receipts & Claims'));
      for (const rec of row.receipts) {
        const item = createEl(doc, 'div', 'dm-record-item');
        item.appendChild(createEl(doc, 'div', 'dm-mono-id', `${rec.kind}: ${rec.id} (${rec.relation_class}, ${rec.applicable ? 'applicable' : 'non-applicable'})`));
        item.appendChild(createEl(doc, 'div', 'dm-info-card-body', rec.reason || rec.summary || ''));
        const rb = createEl(doc, 'button', 'dm-btn dm-obligation-link', 'Open receipt details');
        rb.type = 'button';
        rb.addEventListener('click', () => jumpToCoverageTarget('proof', rec.id));
        item.appendChild(rb);
        body.appendChild(item);
      }
    }

    if (Array.isArray(row.captions) && row.captions.length > 0) {
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Recorded Captions'));
      for (const cap of row.captions) {
        const card = createEl(doc, 'div', cap.verified_claim_allowed ? 'dm-record-item' : 'dm-ic-caption-warn');
        card.appendChild(createEl(doc, 'div', 'dm-mono-id', `${cap.source_kind}:${cap.source_id} · ${cap.verified_claim_allowed ? 'Receipt-supported' : 'Unsupported by receipt (unverified)'}`));
        card.appendChild(createEl(doc, 'div', 'dm-info-card-body', cap.text));
        card.appendChild(createEl(doc, 'div', 'dm-info-card-body', cap.notice));
        body.appendChild(card);
      }
    }
  }




  function formatExplorerBytes(n) {
    const val = Number(n) || 0;
    if (val < 1024) return `${val} B`;
    if (val < 1024 * 1024) return `${(val / 1024).toFixed(1)} KiB`;
    return `${(val / (1024 * 1024)).toFixed(2)} MiB`;
  }

  function renderExplorerLens(workspaceNode) {
    const scroll = createEl(doc, 'div', 'dm-scroll-view');
    const rootPane = createEl(doc, 'section', 'dm-explorer');
    rootPane.setAttribute('data-explorer-root', 'true');
    rootPane.setAttribute('aria-label', 'Read-only workspace-aware repository explorer');

    if (state.explorerLoading && !state.explorerData) {
      rootPane.appendChild(renderEmpty('Observing workspace baseline and live changes', 'Reading strictly read-only Git objects and confined worktree metadata.'));
      scroll.appendChild(rootPane);
      workspaceNode.appendChild(scroll);
      return;
    }

    if (state.explorerError && !state.explorerData) {
      rootPane.appendChild(renderEmpty('Workspace explorer unavailable', state.explorerError));
      scroll.appendChild(rootPane);
      workspaceNode.appendChild(scroll);
      return;
    }

    const exp = state.explorerData;
    if (!exp || exp.schema_version !== EXPLORER_SCHEMA_VERSION) {
      rootPane.appendChild(renderEmpty('Workspace explorer requires a local repository provider', 'Connect a local checkout or fixture provider to explore baseline versus live workspace changes.'));
      scroll.appendChild(rootPane);
      workspaceNode.appendChild(scroll);
      return;
    }

    const obs = exp.observation || {};
    const raw = exp.raw_source || {};
    const interp = exp.interpretations || {};
    const baseline = raw.baseline || {};
    const selectedWT = raw.selected_worktree || {};
    const worktrees = Array.isArray(raw.worktrees) ? raw.worktrees : [];
    const liveChanges = Array.isArray(raw.live_changes) ? raw.live_changes : [];
    const committedDelta = Array.isArray(raw.committed_delta) ? raw.committed_delta : [];
    const specs = Array.isArray(raw.specs) ? raw.specs : [];
    const symbols = Array.isArray(raw.symbol_references) ? raw.symbol_references : [];
    const outcomes = Array.isArray(interp.semantic_outcomes) ? interp.semantic_outcomes : [];
    const govClaims = Array.isArray(interp.governance_claims) ? interp.governance_claims : [];
    const receipts = Array.isArray(interp.proof_receipts) ? interp.proof_receipts : [];
    const stateCounts = raw.live_state_counts || {};


    if (obs.non_atomic_warning) {
      const warn = createEl(doc, 'div', 'dm-explorer-warning');
      warn.setAttribute('role', 'alert');
      warn.setAttribute('data-explorer-non-atomic', 'true');
      warn.appendChild(createEl(doc, 'strong', 'dm-explorer-warning-title', 'Non-atomic observation window warning'));
      warn.appendChild(createEl(doc, 'p', 'dm-explorer-warning-body', obs.non_atomic_disclosure || 'Repository HEAD or files changed between observation start and completion.'));
      const movedMeta = [];
      if (obs.head_changed_during_read) {
        movedMeta.push(`HEAD changed: ${(obs.head_before || '').slice(0, 12)} -> ${(obs.head_after || '').slice(0, 12)}`);
      }
      if (Array.isArray(obs.files_changed_during_read) && obs.files_changed_during_read.length > 0) {
        movedMeta.push(`Moved files (${obs.files_changed_during_read.length}): ${obs.files_changed_during_read.join(', ')}`);
      }
      if (movedMeta.length > 0) {
        warn.appendChild(createEl(doc, 'div', 'dm-mono-id', movedMeta.join(' · ')));
      }
      rootPane.appendChild(warn);
    }


    const header = createEl(doc, 'header', 'dm-explorer-header');
    const titleGroup = createEl(doc, 'div', 'dm-explorer-title-group');
    titleGroup.appendChild(createEl(doc, 'h1', 'dm-page-title', 'Workspace-Aware Repository Explorer'));
    titleGroup.appendChild(createEl(doc, 'div', 'dm-mono-id', [
      exp.repository || 'repository',
      'Read-only bounded observation',
      obs.observed_started_at ? `Start ${obs.observed_started_at}` : '',
      obs.observed_completed_at ? `Complete ${obs.observed_completed_at}` : '',
    ].filter(Boolean).join(' · ')));
    header.appendChild(titleGroup);

    const controls = createEl(doc, 'div', 'dm-subbar-group dm-explorer-controls');
    if (worktrees.length > 0) {
      const wtSelect = createEl(doc, 'select', 'dm-select');
      wtSelect.setAttribute('aria-label', 'Select observed Git worktree');
      wtSelect.setAttribute('data-explorer-worktree-select', 'true');
      for (const wt of worktrees) {
        const opt = createEl(doc, 'option', '', `${wt.worktree_id} (${wt.branch || 'detached'} @ ${wt.short_head || ''})`);
        opt.value = wt.worktree_id;
        if (wt.worktree_id === (state.explorerWorktree || selectedWT.worktree_id)) {
          opt.selected = true;
        }
        wtSelect.appendChild(opt);
      }
      wtSelect.addEventListener('change', (e) => {
        state.explorerWorktree = e.target.value;
        state.explorerSelectedPath = '';
        state.explorerIncludePatch = false;
        if (typeof options.fetchExplorer === 'function') {
          refreshExplorer({ worktree: state.explorerWorktree, path: '', includePatch: false });
        } else {
          renderWorkspaceOnly();
        }
      });
      controls.appendChild(wtSelect);
    }
    const refreshBtn = createEl(doc, 'button', 'dm-btn', state.explorerLoading ? 'Refreshing...' : 'Refresh Observation');
    refreshBtn.type = 'button';
    refreshBtn.setAttribute('data-action', 'explorer-refresh');
    refreshBtn.addEventListener('click', () => {
      if (typeof options.fetchExplorer === 'function') {
        refreshExplorer();
      }
    });
    controls.appendChild(refreshBtn);
    header.appendChild(controls);
    rootPane.appendChild(header);


    const baselineStrip = createEl(doc, 'div', 'dm-explorer-baseline-strip');
    baselineStrip.setAttribute('data-explorer-baseline', baseline.commit_sha || '');
    const baseCard = createEl(doc, 'div', 'dm-explorer-meta-card');
    baseCard.appendChild(createEl(doc, 'span', 'dm-explorer-authority-badge dm-explorer-authority-badge--raw', 'raw_observed_source'));
    baseCard.appendChild(createEl(doc, 'div', 'dm-card-title', `Pinned Baseline: ${baseline.ref || 'unresolved'}`));
    baseCard.appendChild(createEl(doc, 'div', 'dm-mono-id', [
      baseline.short_sha ? `Commit ${baseline.short_sha}` : '',
      baseline.tree_sha ? `Tree ${baseline.tree_sha.slice(0, 12)}` : '',
      baseline.commit_timestamp || '',
    ].filter(Boolean).join(' · ')));
    if (baseline.subject) {
      baseCard.appendChild(createEl(doc, 'div', 'dm-info-card-body', baseline.subject));
    }
    baselineStrip.appendChild(baseCard);

    const wtCard = createEl(doc, 'div', 'dm-explorer-meta-card');
    wtCard.appendChild(createEl(doc, 'span', 'dm-explorer-authority-badge dm-explorer-authority-badge--raw', 'raw_observed_source'));
    wtCard.appendChild(createEl(doc, 'div', 'dm-card-title', `Live Worktree: ${selectedWT.worktree_id || 'main'}`));
    wtCard.appendChild(createEl(doc, 'div', 'dm-mono-id', [
      selectedWT.branch ? `Branch ${selectedWT.branch}` : 'Detached HEAD',
      selectedWT.short_head ? `HEAD ${selectedWT.short_head}` : '',
      `${raw.live_changes_total ?? liveChanges.length} uncommitted changes`,
    ].filter(Boolean).join(' · ')));
    baselineStrip.appendChild(wtCard);
    rootPane.appendChild(baselineStrip);




    const interpZone = createEl(doc, 'section', 'dm-explorer-zone dm-explorer-zone--interp');
    interpZone.setAttribute('data-explorer-authority-zone', 'interpretations');
    const interpHead = createEl(doc, 'div', 'dm-explorer-zone-head');
    interpHead.appendChild(createEl(doc, 'h2', 'dm-panel-heading', 'Semantic Outcomes, Claims & Receipts (Primary Navigation)'));
    interpHead.appendChild(createEl(doc, 'span', 'dm-explorer-authority-badge dm-explorer-authority-badge--claim', 'presentation_interpretation / agent_claim'));
    interpZone.appendChild(interpHead);
    interpZone.appendChild(createEl(doc, 'p', 'dm-info-card-body', interp.primary_navigation_note || 'Semantic outcomes and Evolution Capsules are primary navigation. Patches are optional secondary audit detail.'));


    const outcomeList = createEl(doc, 'div', 'dm-explorer-card-grid');
    if (outcomes.length === 0) {
      outcomeList.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'No semantic outcome capsules linked in this snapshot.'));
    } else {
      for (const item of outcomes.slice(0, 16)) {
        const card = createEl(doc, 'div', 'dm-explorer-card');
        card.setAttribute('data-explorer-outcome', item.capsule_id || '');
        card.setAttribute('data-authority', item.authority || 'presentation_interpretation');
        card.appendChild(createEl(doc, 'span', 'dm-explorer-authority-badge dm-explorer-authority-badge--interp', item.authority || 'presentation_interpretation'));
        card.appendChild(createEl(doc, 'div', 'dm-card-title', item.title || item.capsule_id));
        card.appendChild(createEl(doc, 'div', 'dm-mono-id', [
          item.state || 'observed',
          item.intent_anchor || '',
          `${(item.task_ids || []).length} tasks`,
          `${(item.proof_ids || []).length} proofs`,
        ].filter(Boolean).join(' · ')));
        outcomeList.appendChild(card);
      }
    }
    interpZone.appendChild(outcomeList);


    const evidenceSplit = createEl(doc, 'div', 'dm-explorer-two-col');
    const claimsBox = createEl(doc, 'div', 'dm-explorer-subpanel');
    claimsBox.appendChild(createEl(doc, 'h3', 'dm-panel-heading', `Governance Claims (${govClaims.length})`));
    if (govClaims.length === 0) {
      claimsBox.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'No claims parsed from .decapod/governance.json.'));
    } else {
      for (const cl of govClaims.slice(0, 16)) {
        const row = createEl(doc, 'div', 'dm-explorer-row');
        row.setAttribute('data-authority', cl.authority || 'agent_claim');
        row.appendChild(createEl(doc, 'span', 'dm-explorer-authority-badge dm-explorer-authority-badge--claim', `${cl.authority || 'agent_claim'} · ${cl.category || 'claim'}`));
        row.appendChild(createEl(doc, 'div', 'dm-card-title', cl.summary || cl.id));
        row.appendChild(createEl(doc, 'div', 'dm-mono-id', `${cl.status || 'recorded'} · ${cl.source_location || ''}`));
        claimsBox.appendChild(row);
      }
    }
    evidenceSplit.appendChild(claimsBox);

    const receiptsBox = createEl(doc, 'div', 'dm-explorer-subpanel');
    receiptsBox.appendChild(createEl(doc, 'h3', 'dm-panel-heading', `Attached Proof Receipts (${receipts.length})`));
    if (receipts.length === 0) {
      receiptsBox.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'No proof or checkpoint receipts attached to this observation.'));
    } else {
      for (const rc of receipts.slice(0, 16)) {
        const row = createEl(doc, 'div', 'dm-explorer-row');
        row.setAttribute('data-authority', rc.authority || 'agent_claim');
        row.setAttribute('data-explorer-receipt', rc.id || '');
        row.appendChild(createEl(doc, 'span', 'dm-explorer-authority-badge dm-explorer-authority-badge--claim', `${rc.authority || 'agent_claim'} · ${rc.kind || 'receipt'}`));
        row.appendChild(createEl(doc, 'div', 'dm-card-title', rc.summary || rc.receipt_id || rc.id));
        row.appendChild(createEl(doc, 'div', 'dm-mono-id', [
          rc.status || '',
          rc.applicability || '',
          rc.candidate_sha ? `SHA ${rc.candidate_sha.slice(0, 12)}` : '',
          rc.receipt_id ? `Receipt ${rc.receipt_id}` : '',
        ].filter(Boolean).join(' · ')));
        receiptsBox.appendChild(row);
      }
    }
    evidenceSplit.appendChild(receiptsBox);
    interpZone.appendChild(evidenceSplit);
    rootPane.appendChild(interpZone);




    const rawZone = createEl(doc, 'section', 'dm-explorer-zone dm-explorer-zone--raw');
    rawZone.setAttribute('data-explorer-authority-zone', 'raw_observed_source');
    const rawHead = createEl(doc, 'div', 'dm-explorer-zone-head');
    rawHead.appendChild(createEl(doc, 'h2', 'dm-panel-heading', 'Raw Observed Source (Worktree Files, Specs, Governance & Anchors)'));
    rawHead.appendChild(createEl(doc, 'span', 'dm-explorer-authority-badge dm-explorer-authority-badge--raw', raw.authority || 'raw_observed_source'));
    rawZone.appendChild(rawHead);


    const filterBar = createEl(doc, 'div', 'dm-subbar-group dm-explorer-filters');
    for (const stOpt of EXPLORER_STATES) {
      const count = stOpt.id === 'all' ? (raw.live_changes_total ?? liveChanges.length) : (stateCounts[stOpt.id] || 0);
      const pill = createEl(doc, 'button', 'dm-pill' + (state.explorerStateFilter === stOpt.id ? ' dm-pill--active' : ''), `${stOpt.label} (${count})`);
      pill.type = 'button';
      pill.setAttribute('data-explorer-state-filter', stOpt.id);
      pill.addEventListener('click', () => {
        state.explorerStateFilter = stOpt.id;
        if (typeof options.fetchExplorer === 'function') {
          refreshExplorer({ stateFilter: stOpt.id });
        } else {
          renderWorkspaceOnly();
        }
      });
      filterBar.appendChild(pill);
    }
    rawZone.appendChild(filterBar);

    const visibleLive = liveChanges.filter((item) => state.explorerStateFilter === 'all' || item.change_state === state.explorerStateFilter);
    const filesPanel = createEl(doc, 'div', 'dm-explorer-subpanel');
    filesPanel.appendChild(createEl(doc, 'h3', 'dm-panel-heading', `Live Uncommitted Changes (${visibleLive.length})`));
    if (visibleLive.length === 0) {
      filesPanel.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'No live uncommitted changes match the current state filter.'));
    } else {
      for (const file of visibleLive.slice(0, 100)) {
        const row = createEl(doc, 'div', 'dm-explorer-file-row');
        row.setAttribute('data-explorer-live-file', file.path);
        row.setAttribute('data-change-state', file.change_state);
        row.setAttribute('data-authority', file.authority || 'raw_observed_source');

        const topLine = createEl(doc, 'div', 'dm-explorer-file-top');
        topLine.appendChild(createEl(doc, 'span', `dm-explorer-state-badge dm-explorer-state--${file.change_state}`, file.change_state));
        topLine.appendChild(createEl(doc, 'span', 'dm-mono-id dm-explorer-filepath', file.path));
        if (file.source_anchor?.anchor_status && file.source_anchor.anchor_status !== 'valid') {
          topLine.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', `anchor: ${file.source_anchor.anchor_status}`));
        }
        row.appendChild(topLine);

        const metaLine = createEl(doc, 'div', 'dm-mono-id dm-explorer-file-meta', [
          file.sha256 ? `sha256:${file.sha256.slice(0, 16)}` : (file.sensitive_redacted ? 'sensitive content redacted' : 'no live bytes'),
          formatExplorerBytes(file.size_bytes),
          file.mtime ? `mtime ${file.mtime}` : '',
          file.baseline_blob_sha ? `baseline:${file.baseline_blob_sha.slice(0, 10)}` : '',
        ].filter(Boolean).join(' · '));
        row.appendChild(metaLine);

        if (!file.sensitive_redacted && file.source_anchor?.anchor_status !== 'symlink_rejected') {
          const auditBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle', 'Inspect Audit Context');
          auditBtn.type = 'button';
          auditBtn.setAttribute('data-explorer-inspect-path', file.path);
          auditBtn.addEventListener('click', () => {
            state.explorerSelectedPath = file.path;
            state.explorerIncludePatch = false;
            if (typeof options.fetchExplorer === 'function') {
              refreshExplorer({ path: file.path, includePatch: false });
            } else {
              renderWorkspaceOnly();
            }
          });
          row.appendChild(auditBtn);
        }
        filesPanel.appendChild(row);
      }
    }
    rawZone.appendChild(filesPanel);


    if (raw.file_audit) {
      const fa = raw.file_audit;
      const auditSection = createEl(doc, 'section', 'dm-explorer-audit');
      auditSection.setAttribute('data-explorer-file-audit', fa.path);
      auditSection.setAttribute('data-authority', fa.authority || 'raw_observed_source');

      const auditHead = createEl(doc, 'div', 'dm-explorer-zone-head');
      auditHead.appendChild(createEl(doc, 'h3', 'dm-panel-heading', `Secondary Audit Context: ${fa.path}`));
      const auditActions = createEl(doc, 'div', 'dm-subbar-group');
      if (!fa.patch_included && fa.change_state !== 'untracked') {
        const patchBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle', 'Load Optional Patch Detail');
        patchBtn.type = 'button';
        patchBtn.setAttribute('data-action', 'explorer-load-patch');
        patchBtn.addEventListener('click', () => {
          state.explorerIncludePatch = true;
          if (typeof options.fetchExplorer === 'function') {
            refreshExplorer({ path: fa.path, includePatch: true });
          } else {
            renderWorkspaceOnly();
          }
        });
        auditActions.appendChild(patchBtn);
      }
      const closeAuditBtn = createEl(doc, 'button', 'dm-btn', 'Close Audit Context');
      closeAuditBtn.type = 'button';
      closeAuditBtn.setAttribute('data-action', 'explorer-close-audit');
      closeAuditBtn.addEventListener('click', () => {
        state.explorerSelectedPath = '';
        state.explorerIncludePatch = false;
        if (typeof options.fetchExplorer === 'function') {
          refreshExplorer({ path: '', includePatch: false });
        } else if (state.explorerData && state.explorerData.raw_source) {
          state.explorerData = { ...state.explorerData, raw_source: { ...state.explorerData.raw_source, file_audit: null } };
          renderWorkspaceOnly();
        }
      });
      auditActions.appendChild(closeAuditBtn);
      auditHead.appendChild(auditActions);
      auditSection.appendChild(auditHead);

      const grid = createEl(doc, 'div', 'dm-explorer-audit-grid');
      const basePane = createEl(doc, 'div', 'dm-explorer-audit-pane');
      basePane.appendChild(createEl(doc, 'div', 'dm-mono-id', `Pinned Baseline (${fa.baseline_present ? (fa.baseline_sha256 || '').slice(0, 16) : 'absent'})`));
      basePane.appendChild(createEl(doc, 'pre', 'dm-explorer-code', fa.baseline_binary ? '[Binary baseline object]' : (fa.baseline_present ? (fa.baseline_excerpt || '') : '[Not present at pinned baseline]')));
      grid.appendChild(basePane);

      const livePane = createEl(doc, 'div', 'dm-explorer-audit-pane');
      livePane.appendChild(createEl(doc, 'div', 'dm-mono-id', `Live Worktree (${fa.live_present ? `${(fa.live_sha256 || '').slice(0, 16)} · ${fa.live_mtime || ''}` : 'deleted'})`));
      livePane.appendChild(createEl(doc, 'pre', 'dm-explorer-code', fa.live_binary ? '[Binary live file]' : (fa.live_present ? (fa.live_excerpt || '') : '[Deleted in live worktree]')));
      grid.appendChild(livePane);
      auditSection.appendChild(grid);

      if (fa.patch_included && fa.patch_excerpt) {
        const patchDetails = createEl(doc, 'details', 'dm-raw-details');
        patchDetails.setAttribute('data-explorer-patch-detail', 'true');
        patchDetails.appendChild(createEl(doc, 'summary', 'dm-raw-summary', 'Optional unified patch audit detail'));
        patchDetails.appendChild(createEl(doc, 'pre', 'dm-explorer-code', fa.patch_excerpt));
        auditSection.appendChild(patchDetails);
      }
      rawZone.appendChild(auditSection);
    }


    const rawBottom = createEl(doc, 'div', 'dm-explorer-two-col');
    const specsPanel = createEl(doc, 'div', 'dm-explorer-subpanel');
    specsPanel.appendChild(createEl(doc, 'h3', 'dm-panel-heading', `Living Specs & Governance Anchors (${specs.length + (raw.governance_file?.present ? 1 : 0)})`));
    if (raw.governance_file) {
      const gf = raw.governance_file;
      const gRow = createEl(doc, 'div', 'dm-explorer-row');
      gRow.setAttribute('data-authority', gf.authority || 'raw_observed_source');
      gRow.appendChild(createEl(doc, 'div', 'dm-mono-id', `${gf.path || '.decapod/governance.json'} (${gf.present ? 'present' : 'missing'})`));
      gRow.appendChild(createEl(doc, 'div', 'dm-info-card-body', [
        gf.sha256 ? `sha256:${gf.sha256.slice(0, 16)}` : '',
        gf.mtime || '',
        gf.change_state || 'clean',
      ].filter(Boolean).join(' · ')));
      specsPanel.appendChild(gRow);
    }
    for (const sp of specs.slice(0, 20)) {
      const sRow = createEl(doc, 'div', 'dm-explorer-row');
      sRow.setAttribute('data-authority', sp.authority || 'raw_observed_source');
      sRow.appendChild(createEl(doc, 'div', 'dm-mono-id', `${sp.path}${sp.change_state ? ` [${sp.change_state}]` : ''}`));
      sRow.appendChild(createEl(doc, 'div', 'dm-info-card-body', [
        sp.sha256 ? `sha256:${sp.sha256.slice(0, 16)}` : '',
        formatExplorerBytes(sp.size_bytes),
        sp.mtime || '',
      ].filter(Boolean).join(' · ')));
      specsPanel.appendChild(sRow);
    }
    if (committedDelta.length > 0) {
      specsPanel.appendChild(createEl(doc, 'h4', 'dm-panel-heading', `Committed Delta From Baseline (${committedDelta.length})`));
      for (const cd of committedDelta.slice(0, 20)) {
        specsPanel.appendChild(createEl(doc, 'div', 'dm-mono-id', `${cd.change_kind}: ${cd.path}`));
      }
    }
    rawBottom.appendChild(specsPanel);

    const symbolsPanel = createEl(doc, 'div', 'dm-explorer-subpanel');
    symbolsPanel.appendChild(createEl(doc, 'h3', 'dm-panel-heading', `Linked Symbol & Contract Anchors (${symbols.length})`));
    if (symbols.length === 0) {
      symbolsPanel.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'No symbol or contract references extracted for the current observation.'));
    } else {
      for (const sym of symbols.slice(0, 32)) {
        const symRow = createEl(doc, 'div', 'dm-explorer-row');
        symRow.setAttribute('data-authority', sym.authority || 'raw_observed_source');
        symRow.appendChild(createEl(doc, 'div', 'dm-mono-id', `${sym.symbol} (${sym.kind})`));
        symRow.appendChild(createEl(doc, 'div', 'dm-info-card-body', [
          sym.location || `${sym.path}:${sym.line}`,
          sym.anchor_sha256 ? `sha256:${sym.anchor_sha256.slice(0, 12)}` : '',
          sym.anchor_status || 'valid',
        ].filter(Boolean).join(' · ')));
        symbolsPanel.appendChild(symRow);
      }
    }
    rawBottom.appendChild(symbolsPanel);
    rawZone.appendChild(rawBottom);
    rootPane.appendChild(rawZone);

    scroll.appendChild(rootPane);
    workspaceNode.appendChild(scroll);
  }




  function renderAgentsDrawer() {
    if (!state.rosterOpen) return null;
    const snap = state.snapshot;

    const backdrop = createEl(doc, 'div', 'dm-drawer-backdrop');
    backdrop.addEventListener('click', (e) => {
      if (e.target === backdrop) {
        closeAgentsDrawer();
      }
    });

    const drawer = createEl(doc, 'aside', 'dm-drawer');
    drawer.setAttribute('role', 'dialog');
    drawer.setAttribute('aria-label', 'Agent presence diagnostic roster');
    drawer.setAttribute('data-drawer', 'agents');

    const head = createEl(doc, 'div', 'dm-drawer-head');
    head.appendChild(createEl(doc, 'span', 'dm-card-title', `Agent Presence (${snap.agents.length})`));
    const closeBtn = createEl(doc, 'button', 'dm-btn dm-btn--icon', '✕');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close agent presence drawer');
    closeBtn.addEventListener('click', closeAgentsDrawer);
    head.appendChild(closeBtn);
    drawer.appendChild(head);

    const body = createEl(doc, 'div', 'dm-drawer-body');


    const kpi = createEl(doc, 'div', 'dm-kpi-row');
    kpi.style.marginBottom = '0';
    for (const m of [
      { lbl: 'Active Agents', val: String(snap.summary.active_agents || 0) },
      { lbl: 'Active Leases', val: String(snap.summary.tasks_active_leased || 0) },
      { lbl: 'Verified Done', val: String(snap.summary.tasks_verified_done || 0) },
      { lbl: 'Claimed-Only', val: String(snap.summary.tasks_claimed_done || 0) },
    ]) {
      const c = createEl(doc, 'div', 'dm-kpi-cell');
      c.appendChild(createEl(doc, 'div', 'dm-kpi-val', m.val));
      c.appendChild(createEl(doc, 'div', 'dm-kpi-lbl', m.lbl));
      kpi.appendChild(c);
    }
    body.appendChild(kpi);

    for (const grp of [
      { key: 'active', label: 'Observed Active', dot: 'emerald' },
      { key: 'idle', label: 'Idle', dot: 'amber' },
      { key: 'stale', label: 'Historical / Stale', dot: 'neutral' },
    ]) {
      const members = snap.agents.filter((a) => a.status === grp.key);
      if (members.length === 0) continue;
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', `${grp.label} (${members.length})`));
      for (const a of members.slice(0, 40)) {
        const row = createEl(doc, 'div', 'dm-agent-row');
        const dot = createEl(doc, 'span', 'dm-status-dot dm-status-dot--' + grp.dot);
        dot.style.marginTop = '5px';
        row.appendChild(dot);
        const info = createEl(doc, 'div');
        info.style.minWidth = '0';
        info.style.flex = '1';
        info.appendChild(createEl(doc, 'div', 'dm-agent-name', a.agent_id));
        info.appendChild(createEl(doc, 'div', 'dm-agent-task', a.current_task_title || a.workspace_branch || 'observing repository'));
        row.appendChild(info);
        row.addEventListener('click', () => openInspector('agent', a.agent_id, a));
        body.appendChild(row);
      }
    }

    if (snap.agents.length === 0) {
      body.appendChild(createEl(doc, 'div', 'dm-agent-task', 'No agents recorded in this repository snapshot.'));
    }

    drawer.appendChild(body);
    backdrop.appendChild(drawer);
    return backdrop;
  }




  function shortenComponentLabel(id, maxChars) {
    const raw = String(id || '');
    if (raw.length <= maxChars) return raw;
    const parts = raw.split('/').filter(Boolean);
    if (parts.length >= 3) {
      const tail2 = parts.slice(-2).join('/');
      if (tail2.length <= maxChars) return tail2;
    }
    if (parts.length >= 2) {
      const tail1 = parts[parts.length - 1];
      if (tail1.length <= maxChars) return tail1;
    }
    return truncateText(raw, maxChars);
  }

  function componentParentPrefix(id, shortLabel) {
    const raw = String(id || '');
    if (raw === shortLabel) return '';
    const idx = raw.lastIndexOf(shortLabel);
    if (idx > 0) return raw.slice(0, idx).replace(/\/$/, '');
    return '';
  }

  function pickMilestoneRevisions(revs) {
    if (!Array.isArray(revs) || revs.length <= 2) return [];
    const scored = revs.map((r, idx) => {

      const added = observationCount(r.insertions);
      const removed = observationCount(r.deletions);
      const churn = added === null || removed === null ? 0 : added + removed;
      const comps = Array.isArray(r.touched_components) ? r.touched_components.length : 0;
      const hasGov = r.governance_summary && (r.governance_summary.derived_intent || r.governance_summary.original_intent) ? 1 : 0;
      const hasSpecs = Array.isArray(r.specs_touched) && r.specs_touched.length > 0 ? 1 : 0;
      const score = comps * 140 + Math.min(2400, churn) + hasGov * 320 + hasSpecs * 180;
      return { r, idx, score };
    });
    scored.sort((a, b) => b.score - a.score);
    const chosen = [];
    for (const item of scored) {
      if (item.idx === revs.length - 1) continue;
      if (chosen.some((c) => Math.abs(c.idx - item.idx) < 3)) continue;
      chosen.push(item);
      if (chosen.length >= 3) break;
    }
    chosen.sort((a, b) => a.idx - b.idx);
    return chosen.map((c) => c.r);
  }

  function renderAssemblyWorkspace() {
    const focus = doc.activeElement?.getAttribute('data-evolution-focus');
    renderWorkspaceOnly();
    focusEvolutionControl(focus);
  }

  async function refreshAssembly() {
    if (state.unmounted) return state.assemblyData;
    if (typeof options.fetchAssembly !== 'function') {
      state.assemblyLoading = false;
      renderAssemblyWorkspace();
      return state.assemblyData;
    }
    if (state.assemblyAbortCtrl) {
      try { state.assemblyAbortCtrl.abort(); } catch (_) {   }
    }
    const ctrl = typeof AbortController !== 'undefined' ? new AbortController() : null;
    const epoch = ++assemblyRequestEpoch;
    state.assemblyAbortCtrl = ctrl;
    state.assemblyLoading = true;
    state.assemblyError = null;
    renderAssemblyWorkspace();
    try {
      const data = await options.fetchAssembly({
        repos: state.assemblyRepos,
        signal: ctrl ? ctrl.signal : undefined,
      });
      if (state.unmounted || epoch !== assemblyRequestEpoch) return state.assemblyData;
      state.assemblyData = data;
      state.assemblyLoading = false;
      state.assemblyError = null;
      renderAssemblyWorkspace();
      return data;
    } catch (err) {
      if (state.unmounted || epoch !== assemblyRequestEpoch || (err && err.name === 'AbortError')) return state.assemblyData;
      state.assemblyLoading = false;
      state.assemblyError = (err && err.message) ? String(err.message) : 'Assembly unavailable';
      renderAssemblyWorkspace();
      return null;
    }
  }

  function openHorizonAssembly(repos) {
    horizonAssemblyOrigin = state.assemblyRepos;
    state.assemblyRepos = repos.join(',');
    state.assemblyData = null;
    setAssemblyMode(true);
    workspaceRef.querySelector('[data-action="assembly-back"]')?.focus({ preventScroll: true });
  }

  function restoreAssemblyScope() {
    state.assemblyRepos = horizonAssemblyOrigin;
    horizonAssemblyOrigin = null;
    state.assemblyAbortCtrl?.abort();
    state.assemblyAbortCtrl = null;
    assemblyRequestEpoch++;
    state.assemblyData = null;
    state.assemblyLoading = false;
    state.assemblyError = null;
  }

  function setAssemblyMode(on) {
    if (state.unmounted) return;
    if (!on && horizonAssemblyOrigin !== null) {
      restoreAssemblyScope();
      state.manifoldAssemblyMode = false;
      state.inspector = null;
      state.lens = 'evolution';
      state.zoomLevel = 0;
      render();
      const trigger = workspaceRef.querySelector('[data-action="horizon-assembly"]') ||
        workspaceRef.querySelector('[aria-label="Filter repositories"]');
      trigger?.focus({ preventScroll: true });
      return;
    }
    state.lens = 'manifold';
    state.manifoldAssemblyMode = Boolean(on);
    state.inspector = null;
    render();
    if (state.manifoldAssemblyMode && !state.assemblyData && typeof options.fetchAssembly === 'function') {
      refreshAssembly();
    }
  }

  function renderManifoldAssemblyView(workspaceNode) {
    const shell = createEl(doc, 'div', 'dm-assembly-shell');
    shell.setAttribute('data-assembly-view', 'true');

    const bar = createEl(doc, 'div', 'dm-assembly-bar');
    const left = createEl(doc, 'div', 'dm-subbar-group');
    const backBtn = createEl(doc, 'button', 'dm-btn',
      horizonAssemblyOrigin !== null ? '← Organization Horizon' : '← Single-Repo Manifold');
    backBtn.type = 'button';
    backBtn.setAttribute('data-action', 'assembly-back');
    backBtn.setAttribute('data-evolution-focus', 'assembly-back');
    backBtn.addEventListener('click', () => setAssemblyMode(false));
    left.appendChild(backBtn);
    left.appendChild(createEl(doc, 'span', 'dm-card-title', 'Composed Multi-Repository System Assembly'));
    left.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'Independently Versioned · Not Globally Atomic'));
    bar.appendChild(left);

    const right = createEl(doc, 'div', 'dm-subbar-group');
    const asm = state.assemblyData;
    if (asm) {
      const members = Array.isArray(asm.observed_revision_set) ? asm.observed_revision_set : [];
      const authCount = members.filter((m) => m.status === 'authorized').length;
      const stubCount = members.filter((m) => m.status !== 'authorized').length;
      const contractCount = Array.isArray(asm.cross_repo_contracts) ? asm.cross_repo_contracts.length : 0;
      right.appendChild(createEl(doc, 'span', 'dm-mono-id', `${authCount} authorized repos${stubCount > 0 ? ' · ' + stubCount + ' external stubs' : ''} · ${contractCount} verified contracts`));
      if (members.length > 0) {
        for (const [id, label] of [['map', 'Map'], ['list', 'List']]) {
          const selected = state.assemblyLayout === id;
          const button = createEl(doc, 'button', 'dm-btn' + (selected ? ' dm-btn--active' : ''), label);
          button.type = 'button';
          button.setAttribute('aria-pressed', String(selected));
          button.setAttribute('data-assembly-layout', id);
          button.setAttribute('data-evolution-focus', 'assembly-layout:' + id);
          button.addEventListener('click', () => {
            state.assemblyLayout = id;
            renderAssemblyWorkspace();
          });
          right.appendChild(button);
        }
      }
    }
    const refBtn = createEl(doc, 'button', 'dm-btn', '↻ Refresh');
    refBtn.type = 'button';
    refBtn.setAttribute('data-evolution-focus', 'assembly-refresh');
    refBtn.addEventListener('click', () => refreshAssembly());
    right.appendChild(refBtn);
    bar.appendChild(right);
    shell.appendChild(bar);

    const stage = createEl(doc, 'div', 'dm-assembly-stage');

    if (state.assemblyLoading && !asm) {
      stage.appendChild(renderEmpty(
        'Composing Multi-Repository Architectural Assembly…',
        'Inspecting each repository at its own accepted default-branch HEAD and verifying cross-repository lockfile, RPC, Edge, and projection contracts.',
        { kind: 'loading', badgeLabel: 'Loading' },
      ));
      shell.appendChild(stage);
      workspaceNode.appendChild(shell);
      return;
    }
    if (!asm || !Array.isArray(asm.observed_revision_set) || asm.observed_revision_set.length === 0) {
      stage.appendChild(renderEmpty(
        'No repositories in assembly',
        state.assemblyError || 'Launch Darkmatter with --scan or --repos covering multiple Git repositories.',
        state.assemblyError
          ? { kind: 'error', badgeLabel: 'Unavailable', actionLabel: 'Retry', onAction: () => refreshAssembly() }
          : { kind: 'empty', badgeLabel: 'Empty' },
      ));
      shell.appendChild(stage);
      workspaceNode.appendChild(shell);
      return;
    }

    const members = asm.observed_revision_set;
    const contracts = Array.isArray(asm.cross_repo_contracts) ? asm.cross_repo_contracts : [];
    if (state.assemblyLayout === 'list') renderAssemblyMembers(stage, members);
    else renderAssemblyGraph(stage, members, contracts);
    renderAssemblyContracts(stage, asm, contracts);
    shell.appendChild(stage);
    workspaceNode.appendChild(shell);
  }

  function openAssemblyMember(member, returnFocus = '') {
    if (member.status !== 'authorized') {
      openInspector('external_boundary', member.repository || member.repo_id, member, returnFocus);
      return;
    }
    state.manifoldAssemblyMode = false;
    setRepository(member.repo_id);
    if (returnFocus) headerRegion.querySelector('[data-lens="manifold"]')?.focus();
  }

  function renderAssemblyMembers(stage, members) {
    const list = createEl(doc, 'ul', 'dm-asm-members');
    list.setAttribute('role', 'list');
    list.setAttribute('aria-label', 'Assembly repositories');
    const counts = new Map();
    for (const member of members) {
      const label = member.repository || member.repo_id;
      counts.set(label, (counts.get(label) || 0) + 1);
    }
    for (const member of members) {
      const row = createEl(doc, 'li', 'dm-asm-member-row');
      const key = 'assembly-member:' + member.repo_id;
      const label = member.repository || member.repo_id;
      const button = createEl(doc, 'button', 'dm-btn', counts.get(label) > 1 ? label + ' · ' + member.repo_id : label);
      button.type = 'button';
      button.setAttribute('data-assembly-list-member', member.repo_id);
      button.setAttribute('data-member-status', member.status);
      button.setAttribute('data-evolution-focus', key);
      button.addEventListener('click', () => openAssemblyMember(member, key));
      row.appendChild(button);
      const revision = member.head_sha || member.short_sha || 'Revision unavailable';
      const details = member.status === 'authorized'
        ? [member.default_branch, revision, member.primary_lang].filter(Boolean).join(' · ')
        : 'External / unauthorized boundary';
      row.appendChild(createEl(doc, 'span', 'dm-mono-id', details));
      list.appendChild(row);
    }
    stage.appendChild(list);
  }

  function openAssemblyContract(edge, returnFocus = '') {
    openInspector('assembly_contract', `${edge.from_repo} → ${edge.to_repo} (${edge.kind})`, edge, returnFocus);
  }

  function renderAssemblyGraph(stage, members, contracts) {
    const memberByID = new Map(members.map((m) => [m.repo_id, m]));


    let maxX = 860;
    let maxY = 440;
    for (const m of members) {
      if ((m.x || 0) + (m.w || 300) + 70 > maxX) maxX = (m.x || 0) + (m.w || 300) + 70;
      if ((m.y || 0) + (m.h || 148) + 60 > maxY) maxY = (m.y || 0) + (m.h || 148) + 60;
    }

    const svg = createSvg(doc, 'svg', {
      class: 'dm-assembly-svg',
      viewBox: `0 0 ${maxX} ${maxY}`,
      role: 'img',
      'aria-label': 'Composed multi-repository architectural assembly graph',
    });

    const defs = createSvg(doc, 'defs');
    const mk = createSvg(doc, 'marker', { id: 'dm-asm-arrow', viewBox: '0 0 10 10', refX: '9', refY: '5', markerWidth: '6', markerHeight: '6', orient: 'auto-start-reverse' });
    mk.appendChild(createSvg(doc, 'path', { d: 'M 1 2 L 9 5 L 1 8 z', fill: 'currentColor', class: 'dm-mk-fill-focus' }));
    defs.appendChild(mk);
    svg.appendChild(defs);


    const edgePathsLayer = createSvg(doc, 'g', { class: 'dm-asm-edges-layer' });
    const nodesLayer = createSvg(doc, 'g', { class: 'dm-asm-nodes-layer' });
    const edgeLabelsLayer = createSvg(doc, 'g', { class: 'dm-asm-labels-layer' });

    const pairTotals = new Map();
    for (const ed of contracts) {
      const pKey = [ed.from_repo, ed.to_repo].sort().join('|');
      pairTotals.set(pKey, (pairTotals.get(pKey) || 0) + 1);
    }

    const pairCount = new Map();
    for (const ed of contracts) {
      const fromM = memberByID.get(ed.from_repo);
      const toM = memberByID.get(ed.to_repo);
      if (!fromM || !toM) continue;
      const pKey = [ed.from_repo, ed.to_repo].sort().join('|');
      const ord = pairCount.get(pKey) || 0;
      pairCount.set(pKey, ord + 1);
      const totalForPair = pairTotals.get(pKey) || 1;

      const x1 = Number(fromM.centroid_x || (fromM.x + fromM.w / 2));
      const y1 = Number(fromM.centroid_y || (fromM.y + fromM.h / 2));
      const x2 = Number(toM.centroid_x || (toM.x + toM.w / 2));
      const y2 = Number(toM.centroid_y || (toM.y + toM.h / 2));
      const mx = (x1 + x2) / 2;
      const my = (y1 + y2) / 2;
      const dx = x2 - x1;
      const dy = y2 - y1;
      const len = Math.max(1, Math.hypot(dx, dy));
      const offset = totalForPair === 1
        ? 0
        : (ord % 2 === 0 ? 1 : -1) * (44 + Math.floor(ord / 2) * 34);
      const cx = mx + (-dy / len) * offset;
      const cy = my + (dx / len) * offset;

      let eCls = 'dm-asm-edge';
      if (!ed.target_authorized) eCls += ' dm-asm-edge--stub';
      else if (ed.version_drift) eCls += ' dm-asm-edge--drift';
      else if (ed.kind === 'rpc_contract' || ed.kind === 'edge_http_contract') eCls += ' dm-asm-edge--rpc';

      const gEdge = createSvg(doc, 'g', { 'data-assembly-edge': ed.id, 'data-contract-kind': ed.kind });
      const pathEl = createSvg(doc, 'path', {
        d: `M ${x1.toFixed(1)} ${y1.toFixed(1)} Q ${cx.toFixed(1)} ${cy.toFixed(1)} ${x2.toFixed(1)} ${y2.toFixed(1)}`,
        class: eCls,
        'marker-end': 'url(#dm-asm-arrow)',
      });
      pathEl.appendChild(createSvg(doc, 'title', {}, `${ed.from_repo} → ${ed.to_repo} [${ed.kind}]: ${ed.contract_name}`));
      gEdge.appendChild(pathEl);
      gEdge.addEventListener('click', () => openAssemblyContract(ed));
      edgePathsLayer.appendChild(gEdge);


      const px = (x1 + 2 * cx + x2) / 4;
      const py = (y1 + 2 * cy + y2) / 4;
      const shortLbl = ed.kind === 'cargo_dependency'
        ? `${ed.contract_name} ${ed.resolved_version || ed.declared_constraint || ''}${ed.version_drift ? ' ≠ ' + ed.target_head_version : ''}`
        : truncateText(ed.kind.replace('_contract', '').toUpperCase() + ': ' + ed.contract_name, 24);
      const pillW = Math.min(204, Math.max(104, shortLbl.length * 6.5 + 16));
      const gLbl = createSvg(doc, 'g', { class: 'dm-asm-edge-label', 'data-assembly-edge-label': ed.id });
      gLbl.style.cursor = 'pointer';
      gLbl.appendChild(createSvg(doc, 'rect', {
        x: (px - pillW / 2).toFixed(1),
        y: (py - 11).toFixed(1),
        width: pillW.toFixed(1),
        height: 22,
        rx: 5,
        class: 'dm-asm-edge-pill',
      }));
      gLbl.appendChild(createSvg(doc, 'text', {
        x: px.toFixed(1),
        y: (py + 4).toFixed(1),
        'text-anchor': 'middle',
        class: 'dm-mf-comp-foot',
      }, shortLbl));
      gLbl.addEventListener('click', () => openAssemblyContract(ed));
      edgeLabelsLayer.appendChild(gLbl);
    }


    for (const m of members) {
      const isStub = m.status !== 'authorized';
      const g = createSvg(doc, 'g', {
        class: 'dm-asm-node' + (isStub ? ' dm-asm-node--stub' : ''),
        'data-assembly-member': m.repo_id,
        'data-member-status': m.status,
      });
      g.appendChild(createSvg(doc, 'rect', {
        x: m.x, y: m.y, width: m.w, height: m.h, rx: 8, class: 'dm-asm-node-rect',
      }));
      g.appendChild(createSvg(doc, 'text', {
        x: m.x + 14, y: m.y + 26, class: 'dm-mf-comp-title',
      }, truncateText(m.repository || m.repo_id, 28)));

      if (isStub) {
        g.appendChild(createSvg(doc, 'text', {
          x: m.x + 14, y: m.y + 48, class: 'dm-mf-comp-badge dm-mf-badge-amber',
        }, 'EXTERNAL / UNAUTHORIZED BOUNDARY'));
        g.appendChild(createSvg(doc, 'text', {
          x: m.x + 14, y: m.y + 70, class: 'dm-mf-comp-meta',
        }, 'Internal topology & counts not exposed'));
      } else {
        g.appendChild(createSvg(doc, 'text', {
          x: m.x + 14, y: m.y + 48, class: 'dm-mf-comp-badge dm-mf-badge-emerald',
        }, `${m.default_branch || 'main'} @ ${m.short_sha || ''}`));
        g.appendChild(createSvg(doc, 'text', {
          x: m.x + 14, y: m.y + 70, class: 'dm-mf-comp-meta',
        }, `${m.component_count || 0} comps · ${m.edge_count || 0} edges · ${m.primary_lang || ''}`));
        if (Array.isArray(m.key_subsystems) && m.key_subsystems.length > 0) {
          g.appendChild(createSvg(doc, 'text', {
            x: m.x + 14, y: m.y + 94, class: 'dm-mf-comp-foot',
          }, truncateText(m.key_subsystems.slice(0, 3).join(' · '), 38)));
        }
        g.appendChild(createSvg(doc, 'text', {
          x: m.x + 14, y: m.y + m.h - 14, class: 'dm-mf-comp-foot',
        }, 'Click to open repo System Manifold →'));
      }
      g.addEventListener('click', () => openAssemblyMember(m));
      nodesLayer.appendChild(g);
    }

    svg.appendChild(edgePathsLayer);
    svg.appendChild(nodesLayer);
    svg.appendChild(edgeLabelsLayer);

    stage.appendChild(svg);
  }

  function renderAssemblyContracts(stage, asm, contracts) {

    const boundary = asm.snapshot_boundary_note || 'Independently versioned repositories: not a globally atomic cross-repository snapshot.';
    const limit = asm.repository_scope_limited === true && Number.isInteger(asm.repository_limit) && asm.repository_limit > 0
      ? ' Default selection limited to ' + asm.repository_limit + ' repositories.'
      : '';
    const noteBar = createEl(doc, 'div', 'dm-epistemic-note', boundary + limit);
    noteBar.style.maxWidth = '1380px';
    noteBar.style.width = '100%';
    noteBar.style.margin = '0 auto';
    stage.appendChild(noteBar);

    if (contracts.length > 0) {
      const grid = createEl(doc, 'section', 'dm-asm-contracts-grid');
      grid.setAttribute('aria-label', 'Verified cross-repository contracts');
      for (const ed of contracts) {
        const card = createEl(doc, 'button', 'dm-info-card');
        card.type = 'button';
        card.setAttribute('data-contract-id', ed.id || '');
        const key = 'assembly-contract:' + ed.id;
        card.setAttribute('data-evolution-focus', key);
        const head = createEl(doc, 'span', 'dm-card-head');
        head.appendChild(createEl(doc, 'span', 'dm-badge ' + (ed.version_drift ? 'dm-badge--amber' : (ed.target_authorized ? 'dm-badge--emerald' : 'dm-badge--neutral')), ed.kind));
        if (ed.version_drift) {
          head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', `Drift: ${ed.resolved_version} vs ${ed.target_head_version}`));
        } else if (!ed.target_authorized) {
          head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'External / Unauthorized'));
        }
        card.appendChild(head);
        card.appendChild(createEl(doc, 'span', 'dm-card-title', `${ed.from_repo} → ${ed.to_repo}: ${ed.contract_name}`));
        if (ed.declared_constraint || ed.resolved_version) {
          card.appendChild(createEl(doc, 'span', 'dm-mono-id', `Declared: ${ed.declared_constraint || 'none'} · Cargo.lock: ${ed.resolved_version || 'none'}${ed.target_head_version ? ' · Target HEAD: ' + ed.target_head_version : ''}`));
        }
        if (Array.isArray(ed.consumer_evidence) && ed.consumer_evidence.length > 0) {
          card.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Consumer: ' + ed.consumer_evidence.slice(0, 2).join(', ')));
        }
        if (Array.isArray(ed.provider_evidence) && ed.provider_evidence.length > 0) {
          card.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Provider: ' + ed.provider_evidence.slice(0, 2).join(', ')));
        }
        card.addEventListener('click', () => openAssemblyContract(ed, key));
        grid.appendChild(card);
      }
      stage.appendChild(grid);
    }
  }

  function renderManifoldNodeShape(g, kind, cx, cy, w, h, extraCls) {
    const hw = w / 2;
    const hh = h / 2;
    const cls = 'dm-mf-node-shape' + (extraCls ? ' ' + extraCls : '');
    const k = String(kind || 'component').toLowerCase();
    if (k === 'interface' || k === 'surface') {

      const cut = 11;
      const pts = [
        `${cx - hw + cut},${cy - hh}`,
        `${cx + hw - cut},${cy - hh}`,
        `${cx + hw},${cy}`,
        `${cx + hw - cut},${cy + hh}`,
        `${cx - hw + cut},${cy + hh}`,
        `${cx - hw},${cy}`,
      ].join(' ');
      g.appendChild(createSvg(doc, 'polygon', { points: pts, class: cls }));
      return;
    }
    if (k === 'storage' || k === 'data') {

      const ry = 5.5;
      const topY = cy - hh + ry;
      const botY = cy + hh - ry;
      const d = `M ${cx - hw} ${topY} A ${hw} ${ry} 0 0 1 ${cx + hw} ${topY} L ${cx + hw} ${botY} A ${hw} ${ry} 0 0 1 ${cx - hw} ${botY} Z`;
      g.appendChild(createSvg(doc, 'path', { d, class: cls }));
      g.appendChild(createSvg(doc, 'path', {
        d: `M ${cx - hw} ${topY} A ${hw} ${ry} 0 0 0 ${cx + hw} ${topY}`,
        class: 'dm-mf-node-cyl-cap',
      }));
      return;
    }
    if (k === 'governance') {

      const c = 8;
      const pts = [
        `${cx - hw + c},${cy - hh}`,
        `${cx + hw - c},${cy - hh}`,
        `${cx + hw},${cy - hh + c}`,
        `${cx + hw},${cy + hh - c}`,
        `${cx + hw - c},${cy + hh}`,
        `${cx - hw + c},${cy + hh}`,
        `${cx - hw},${cy + hh - c}`,
        `${cx - hw},${cy - hh + c}`,
      ].join(' ');
      g.appendChild(createSvg(doc, 'polygon', { points: pts, class: cls }));
      return;
    }
    if (k === 'contract') {

      const c = 12;
      const pts = [
        `${cx - hw + c},${cy - hh}`,
        `${cx + hw - c},${cy - hh}`,
        `${cx + hw},${cy - 4}`,
        `${cx + hw},${cy + 4}`,
        `${cx + hw - c},${cy + hh}`,
        `${cx - hw + c},${cy + hh}`,
        `${cx - hw},${cy + 4}`,
        `${cx - hw},${cy - 4}`,
      ].join(' ');
      g.appendChild(createSvg(doc, 'polygon', { points: pts, class: cls }));
      return;
    }
    if (k === 'verification') {

      g.appendChild(createSvg(doc, 'rect', { x: cx - hw, y: cy - hh, width: w, height: h, rx: hh, class: cls }));
      g.appendChild(createSvg(doc, 'rect', { x: cx - hw + 3.5, y: cy - hh + 3.5, width: w - 7, height: h - 7, rx: hh - 3.5, class: 'dm-mf-node-inner-pill' }));
      return;
    }

    g.appendChild(createSvg(doc, 'rect', { x: cx - hw, y: cy - hh, width: w, height: h, rx: 7, class: cls }));
  }

  function renderManifoldMatrixView(stage, mf, ctx) {
    const comps = mf.components.filter((c) => c.present_at_rev && (!ctx.layerSlice || c.layer === ctx.layerSlice) && (!ctx.searchQuery || ctx.searchMatches.has(c.id)));
    const order = (mf.spatial_graph && Array.isArray(mf.spatial_graph.matrix_order) && mf.spatial_graph.matrix_order.length > 0)
      ? mf.spatial_graph.matrix_order.filter((id) => comps.some((c) => c.id === id))
      : comps.map((c) => c.id);
    const orderedComps = order.map((id) => ctx.compByID.get(id)).filter(Boolean).slice(0, 44);

    const wrap = createEl(doc, 'div', 'dm-matrix-wrap');
    wrap.setAttribute('data-manifold-matrix', 'true');
    if (orderedComps.length === 0) {
      wrap.appendChild(renderEmpty('No components in matrix filter', 'Reset layer slice or search filter to inspect the Dependency Structure Matrix.'));
      stage.appendChild(wrap);
      return;
    }

    const edgeMap = new Map();
    for (const e of (mf.edges || [])) {
      const key = `${e.from}->${e.to}`;
      if (!edgeMap.has(key) || (e.evidence_count || 0) > (edgeMap.get(key).evidence_count || 0)) {
        edgeMap.set(key, e);
      }
    }

    const metaRow = createEl(doc, 'div', 'dm-matrix-caption');
    metaRow.appendChild(createEl(doc, 'span', '', `Dependency Structure Matrix · ${orderedComps.length} × ${orderedComps.length} (row consumes column)`));
    metaRow.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Solid = import · Sky = contract · Muted = spec/schema · Rose outline = cycle'));
    wrap.appendChild(metaRow);

    const scroller = createEl(doc, 'div', 'dm-matrix-scroll');
    const table = createEl(doc, 'table', 'dm-dsm-table');
    const thead = createEl(doc, 'thead');
    const headRow = createEl(doc, 'tr');
    headRow.appendChild(createEl(doc, 'th', 'dm-dsm-corner', 'From \\ To'));
    orderedComps.forEach((c, idx) => {
      const th = createEl(doc, 'th', 'dm-dsm-col-hdr');
      th.title = `${c.id} (${c.layer})`;
      th.appendChild(createEl(doc, 'span', 'dm-dsm-col-lbl', `${idx + 1} ${shortenComponentLabel(c.label || c.id, 14)}`));
      th.addEventListener('click', () => openManifoldComponentInspector(c));
      headRow.appendChild(th);
    });
    thead.appendChild(headRow);
    table.appendChild(thead);

    const tbody = createEl(doc, 'tbody');
    orderedComps.forEach((rowC, rIdx) => {
      const tr = createEl(doc, 'tr');
      const rTh = createEl(doc, 'th', 'dm-dsm-row-hdr');
      rTh.title = `${rowC.id} (${rowC.layer})`;
      rTh.appendChild(createEl(doc, 'span', 'dm-mono-id', String(rIdx + 1).padStart(2, '0')));
      rTh.appendChild(createEl(doc, 'span', '', shortenComponentLabel(rowC.label || rowC.id, 22)));
      rTh.addEventListener('click', () => openManifoldComponentInspector(rowC));
      tr.appendChild(rTh);

      orderedComps.forEach((colC, cIdx) => {
        const td = createEl(doc, 'td', 'dm-dsm-cell' + (rIdx === cIdx ? ' dm-dsm-cell--diag' : ''));
        if (rIdx !== cIdx) {
          const ed = edgeMap.get(`${rowC.id}->${colC.id}`);
          if (ed) {
            const isCycle = Boolean(rowC.in_cycle && colC.in_cycle && cIdx > rIdx);
            const dot = createEl(doc, 'button', 'dm-dsm-mark dm-dsm-mark--' + (ed.kind || 'import') + (isCycle ? ' dm-dsm-mark--cycle' : ''), String(ed.evidence_count || 1));
            dot.type = 'button';
            dot.setAttribute('data-matrix-edge', `${ed.from}->${ed.to}`);
            dot.title = `${ed.from} -> ${ed.to} (${ed.kind || 'import'}, ${ed.evidence_count || 1} refs)${isCycle ? ' [cycle]' : ''}`;
            dot.addEventListener('click', () => openManifoldEdgeInspector(ed));
            td.appendChild(dot);
          }
        }
        tr.appendChild(td);
      });
      tbody.appendChild(tr);
    });
    table.appendChild(tbody);
    scroller.appendChild(table);
    wrap.appendChild(scroller);
    stage.appendChild(wrap);
  }

  function renderManifoldTerritoryView(stage, mf, ctx) {
    const metric = state.territoryMetric === 'file_count' ? 'file_count' : 'approx_lines';
    const wrap = createEl(doc, 'div', 'dm-territory-wrap');
    wrap.setAttribute('data-manifold-territory', 'true');

    const hdr = createEl(doc, 'div', 'dm-matrix-caption');
    hdr.appendChild(createEl(doc, 'span', '', `Architectural Territory · Area proportional to ${metric === 'approx_lines' ? 'approx_lines' : 'file_count'}`));
    const toggle = createEl(doc, 'div', 'dm-hud-pill');
    for (const m of [{ id: 'approx_lines', lbl: 'Lines' }, { id: 'file_count', lbl: 'Files' }]) {
      const b = createEl(doc, 'button', 'dm-hud-btn' + (metric === m.id ? ' dm-hud-btn--active' : ''), m.lbl);
      b.type = 'button';
      b.setAttribute('data-territory-metric', m.id);
      b.addEventListener('click', () => { state.territoryMetric = m.id; renderWorkspaceOnly(); });
      toggle.appendChild(b);
    }
    hdr.appendChild(toggle);
    wrap.appendChild(hdr);

    const groups = createEl(doc, 'div', 'dm-territory-groups');
    for (const st of STRATA_META) {
      if (ctx.layerSlice && ctx.layerSlice !== st.id) continue;
      const items = mf.components
        .filter((c) => c.present_at_rev && c.layer === st.id && (!ctx.searchQuery || ctx.searchMatches.has(c.id)))
        .sort((a, b) => Number(b[metric] || 0) - Number(a[metric] || 0));
      if (items.length === 0) continue;
      const layerTotal = Math.max(1, items.reduce((acc, c) => acc + Math.max(1, Number(c[metric] || 0)), 0));
      const sec = createEl(doc, 'section', 'dm-territory-layer');
      sec.setAttribute('data-territory-layer', st.id);
      const lh = createEl(doc, 'div', 'dm-territory-layer-head');
      lh.appendChild(createEl(doc, 'span', 'dm-panel-heading', `${st.num} ${st.label}`));
      lh.appendChild(createEl(doc, 'span', 'dm-mono-id', `${items.length} units · ${formatCountShort(layerTotal)} ${metric === 'approx_lines' ? 'L' : 'f'}`));
      sec.appendChild(lh);

      const tiles = createEl(doc, 'div', 'dm-territory-tiles');
      for (const c of items) {
        const val = Math.max(1, Number(c[metric] || 0));
        const share = Math.max(12, Math.min(100, (val / layerTotal) * 100));
        const isEpi = ctx.observedByComp.has(c.id);
        const tile = createEl(doc, 'button', 'dm-territory-tile' + (isEpi ? ' dm-territory-tile--epicenter' : '') + (c.in_cycle ? ' dm-territory-tile--cycle' : ''));
        tile.type = 'button';
        tile.style.flexGrow = String(Math.max(1, Math.round(share)));
        tile.style.flexBasis = `${Math.max(120, Math.round(share * 3.4))}px`;
        tile.setAttribute('data-component-id', c.id);
        tile.appendChild(createEl(doc, 'span', 'dm-territory-title', shortenComponentLabel(c.label || c.id, 24)));
        tile.appendChild(createEl(doc, 'span', 'dm-mono-id', metric === 'approx_lines' ? `${formatCountShort(c.approx_lines || 0)}L` : `${c.file_count || 0}f`));
        tile.addEventListener('click', () => openManifoldComponentInspector(c));
        tiles.appendChild(tile);
      }
      sec.appendChild(tiles);
      groups.appendChild(sec);
    }
    wrap.appendChild(groups);
    stage.appendChild(wrap);
  }

  function renderManifoldLineageView(stage, mf, ctx) {
    const revs = Array.isArray(mf.revisions) ? mf.revisions : [];
    const wrap = createEl(doc, 'div', 'dm-lineage-wrap');
    wrap.setAttribute('data-manifold-lineage', 'true');

    const hdr = createEl(doc, 'div', 'dm-matrix-caption');
    hdr.appendChild(createEl(doc, 'span', '', `Architectural Lineage Stream · ${revs.length} accepted revisions`));
    hdr.appendChild(createEl(doc, 'span', 'dm-mono-id', 'Click any revision to inspect its accepted architecture'));
    wrap.appendChild(hdr);

    const activeComps = mf.components
      .filter((c) => (!ctx.layerSlice || c.layer === ctx.layerSlice) && (!ctx.searchQuery || ctx.searchMatches.has(c.id)))
      .slice()
      .sort((a, b) => (b.transform_count || 0) - (a.transform_count || 0))
      .slice(0, 28);

    const list = createEl(doc, 'div', 'dm-lineage-rows');
    for (const c of activeComps) {
      const row = createEl(doc, 'div', 'dm-lineage-row');
      const lbl = createEl(doc, 'button', 'dm-lineage-comp', shortenComponentLabel(c.label || c.id, 26));
      lbl.type = 'button';
      lbl.title = c.id;
      lbl.addEventListener('click', () => openManifoldComponentInspector(c));
      row.appendChild(lbl);

      const track = createEl(doc, 'div', 'dm-lineage-track');
      const stepRevs = revs.slice(-32);
      for (const r of stepRevs) {
        const touched = Array.isArray(r.touched_components) && r.touched_components.includes(c.id);
        const isBirth = c.birth_rev === r.sha;
        const isSel = r.sha === mf.selected_rev;
        const pip = createEl(
          doc,
          'button',
          'dm-lineage-pip' + (isBirth ? ' dm-lineage-pip--birth' : (touched ? ' dm-lineage-pip--touch' : '')) + (isSel ? ' dm-lineage-pip--selected' : ''),
          isBirth ? '+' : (touched ? '•' : ''),
        );
        pip.type = 'button';
        pip.setAttribute('data-lineage-rev', r.sha);
        pip.title = `${r.short_sha} · ${r.subject || ''}${touched ? ' (touched ' + c.id + ')' : ''}`;
        pip.addEventListener('click', () => {
          state.manifoldView = 'network';
          setManifoldRev(r.sha);
        });
        track.appendChild(pip);
      }
      row.appendChild(track);
      row.appendChild(createEl(doc, 'span', 'dm-mono-id dm-lineage-count', `${c.transform_count || 0}Δ`));
      list.appendChild(row);
    }
    wrap.appendChild(list);
    stage.appendChild(wrap);
  }

  function renderManifoldNetworkSVG(mf, ctx, camHooks) {

    const posById = new Map();
    const hasSpatial = mf.components.some((c) => Number(c.graph_x || 0) > 0 || Number(c.graph_y || 0) > 0);
    if (hasSpatial) {
      for (const c of mf.components) {
        posById.set(c.id, { x: Number(c.graph_x || 120), y: Number(c.graph_y || 120) });
      }
    } else {
      const layerIdx = { surface: 0, interface: 1, domain: 2, data: 3, governance: 4, verification: 5 };
      const colCounts = [0, 0, 0, 0, 0, 0];
      for (const c of mf.components) {
        const col = layerIdx[c.layer] ?? 2;
        const row = colCounts[col]++;
        posById.set(c.id, { x: 120 + col * 240, y: 100 + row * 92 });
      }
    }

    const nodeW = 148;
    const nodeH = 40;


    const emergingWSByComp = new Map();
    const conflictComps = new Set();
    if (state.manifoldPerspective === 'emerging' && mf.emerging) {
      for (const ws of (mf.emerging.workspaces || [])) {
        for (const cid of (ws.touched_components || [])) {
          if (!emergingWSByComp.has(cid)) emergingWSByComp.set(cid, []);
          emergingWSByComp.get(cid).push(ws);
        }
      }
      for (const cf of (mf.emerging.conflicts || [])) {
        conflictComps.add(cf.component_id);
      }
    }


    const proposedByComp = new Map();
    if (state.manifoldPerspective === 'proposed' && mf.proposed && Array.isArray(mf.proposed.items)) {
      for (const item of mf.proposed.items) {
        if (item.component_id && ctx.compByID.has(item.component_id)) {
          if (!proposedByComp.has(item.component_id)) proposedByComp.set(item.component_id, []);
          proposedByComp.get(item.component_id).push(item);
        }
      }
    }


    let minX = Infinity;
    let minY = Infinity;
    let maxX = -Infinity;
    let maxY = -Infinity;
    for (const p of posById.values()) {
      if (p.x - nodeW / 2 < minX) minX = p.x - nodeW / 2;
      if (p.y - nodeH / 2 < minY) minY = p.y - nodeH / 2;
      if (p.x + nodeW / 2 > maxX) maxX = p.x + nodeW / 2;
      if (p.y + nodeH / 2 > maxY) maxY = p.y + nodeH / 2;
    }
    if (!Number.isFinite(minX)) { minX = 0; minY = 0; maxX = 1200; maxY = 640; }
    const padX = 76;
    const padTop = 136;
    const padBottom = 88;
    const vbX = Math.round(minX - padX);
    const vbY = Math.round(minY - padTop);
    const vbW = Math.max(920, Math.round((maxX - minX) + padX * 2));
    const vbH = Math.max(540, Math.round((maxY - minY) + padTop + padBottom));

    const svg = createSvg(doc, 'svg', {
      class: 'dm-manifold-svg dm-manifold-svg--network',
      viewBox: `${vbX} ${vbY} ${vbW} ${vbH}`,
      preserveAspectRatio: 'xMidYMid meet',
      role: 'img',
      'aria-label': `System Manifold spatial network graph for ${mf.repository}`,
    });

    const defs = createSvg(doc, 'defs');
    const makeMarker = (id, className) => {
      const m = createSvg(doc, 'marker', {
        id, viewBox: '0 0 10 10', refX: '8.5', refY: '5', markerWidth: '5.5', markerHeight: '5.5', orient: 'auto-start-reverse',
      });
      m.appendChild(createSvg(doc, 'path', { d: 'M 1 2 L 9 5 L 1 8 z', class: className }));
      defs.appendChild(m);
    };
    makeMarker('dm-mk-recorded', 'dm-mk-fill-recorded');
    makeMarker('dm-mk-focus', 'dm-mk-fill-focus');
    makeMarker('dm-mk-potential', 'dm-mk-fill-potential');
    makeMarker('dm-mk-empirical', 'dm-mk-fill-empirical');
    makeMarker('dm-mk-cycle', 'dm-mk-fill-cycle');
    svg.appendChild(defs);

    const viewport = createSvg(doc, 'g', {
      class: 'dm-manifold-viewport',
      transform: `translate(${state.manifoldCamPanX.toFixed(1)}, ${state.manifoldCamPanY.toFixed(1)}) scale(${state.manifoldCamZoom.toFixed(3)})`,
    });
    svg.appendChild(viewport);
    camHooks.bind(viewport, vbW, vbH);


    const clusters = (mf.spatial_graph && Array.isArray(mf.spatial_graph.clusters)) ? mf.spatial_graph.clusters : [];
    const hullLayer = createSvg(doc, 'g', { class: 'dm-mf-hulls-layer' });
    for (const cl of clusters) {
      const members = (cl.components || []).filter((id) => posById.has(id));
      if (members.length === 0) continue;
      let hx1 = Infinity; let hy1 = Infinity; let hx2 = -Infinity; let hy2 = -Infinity;
      for (const id of members) {
        const p = posById.get(id);
        if (p.x - nodeW / 2 < hx1) hx1 = p.x - nodeW / 2;
        if (p.y - nodeH / 2 < hy1) hy1 = p.y - nodeH / 2;
        if (p.x + nodeW / 2 > hx2) hx2 = p.x + nodeW / 2;
        if (p.y + nodeH / 2 > hy2) hy2 = p.y + nodeH / 2;
      }
      const isIsoHull = cl.id === 'isolated';
      const hg = createSvg(doc, 'g', { class: 'dm-mf-hull' + (isIsoHull ? ' dm-mf-hull--isolated' : ''), 'data-cluster-id': cl.id });
      hg.appendChild(createSvg(doc, 'rect', {
        x: Math.round(hx1 - 18),
        y: Math.round(hy1 - 28),
        width: Math.round((hx2 - hx1) + 36),
        height: Math.round((hy2 - hy1) + 46),
        rx: 12,
        class: 'dm-mf-hull-rect',
      }));
      hg.appendChild(createSvg(doc, 'text', {
        x: Math.round(hx1 - 6),
        y: Math.round(hy1 - 11),
        class: 'dm-mf-hull-label',
      }, cl.label || cl.id));
      hullLayer.appendChild(hg);
    }
    viewport.appendChild(hullLayer);


    function routeSpatialEdge(p1, p2) {
      const dx = p2.x - p1.x;
      const dy = p2.y - p1.y;
      const hw = nodeW / 2;
      const hh = nodeH / 2;
      if (Math.abs(dx) < 36) {

        const goingDown = dy >= 0;
        const sx = p1.x + hw * 0.45;
        const sy = p1.y + (goingDown ? hh : -hh);
        const ex = p2.x + hw * 0.45;
        const ey = p2.y + (goingDown ? -hh - 3 : hh + 3);
        const bow = Math.min(54, 24 + Math.abs(dy) * 0.14);
        return `M ${sx.toFixed(1)} ${sy.toFixed(1)} C ${(sx + bow).toFixed(1)} ${sy.toFixed(1)}, ${(ex + bow).toFixed(1)} ${ey.toFixed(1)}, ${ex.toFixed(1)} ${ey.toFixed(1)}`;
      }
      const goingRight = dx > 0;
      const sx = p1.x + (goingRight ? hw : -hw);
      const sy = p1.y;
      const ex = p2.x + (goingRight ? -hw - 3 : hw + 3);
      const ey = p2.y;
      const ctrlSpan = Math.max(36, Math.min(130, Math.abs(ex - sx) * 0.44));
      const c1x = sx + (goingRight ? ctrlSpan : -ctrlSpan);
      const c2x = ex + (goingRight ? -ctrlSpan : ctrlSpan);
      return `M ${sx.toFixed(1)} ${sy.toFixed(1)} C ${c1x.toFixed(1)} ${sy.toFixed(1)}, ${c2x.toFixed(1)} ${ey.toFixed(1)}, ${ex.toFixed(1)} ${ey.toFixed(1)}`;
    }


    const edgesLayer = createSvg(doc, 'g', { class: 'dm-mf-edges-layer' });
    const allEdges = (Array.isArray(mf.edges) ? mf.edges : []).filter((e) => e && e.recorded !== false && posById.has(e.from) && posById.has(e.to));
    const focusTarget = ctx.isolatedId || state.manifoldSelectedComponent || '';
    const visibleEdges = allEdges
      .slice()
      .sort((a, b) => (b.evidence_count || 0) - (a.evidence_count || 0))
      .slice(0, state.manifoldShowAllEdges ? 240 : 120);

    for (const e of visibleEdges) {
      const p1 = posById.get(e.from);
      const p2 = posById.get(e.to);
      const fromC = ctx.compByID.get(e.from);
      const toC = ctx.compByID.get(e.to);
      const isDirectFocus = focusTarget && (e.from === focusTarget || e.to === focusTarget);
      const isCycleEdge = Boolean(fromC && toC && fromC.in_cycle && toC.in_cycle && p2.x <= p1.x);
      const isDimmed = (Boolean(ctx.isolatedId) && !isDirectFocus)
        || (Boolean(ctx.layerSlice) && fromC && toC && fromC.layer !== ctx.layerSlice && toC.layer !== ctx.layerSlice);
      const cls = [
        'dm-mf-edge',
        'dm-mf-edge--recorded',
        'dm-mf-edge--kind-' + (e.kind || 'import'),
        isCycleEdge ? 'dm-mf-edge--cycle' : '',
        isDirectFocus ? 'dm-mf-edge--focused' : '',
        isDimmed ? 'dm-mf-edge--dimmed' : '',
      ].filter(Boolean).join(' ');
      const marker = isCycleEdge ? 'url(#dm-mk-cycle)' : (isDirectFocus ? 'url(#dm-mk-focus)' : 'url(#dm-mk-recorded)');
      const p = createSvg(doc, 'path', {
        d: routeSpatialEdge(p1, p2),
        class: cls,
        'data-edge-layer': 'recorded',
        'data-edge-kind': e.kind || 'import',
        'data-edge-id': e.id || `${e.from}->${e.to}`,
        'data-relationship-from': e.from,
        'data-relationship-to': e.to,
        tabindex: '0',
        'marker-end': marker,
      });
      p.appendChild(createSvg(doc, 'title', {}, `${e.from} -> ${e.to} · ${e.kind || 'import'} (${e.evidence_count || 1} refs)${isCycleEdge ? ' · cycle' : ''}`));
      p.addEventListener('click', (ev) => {
        if (typeof ev.stopPropagation === 'function') ev.stopPropagation();
        openManifoldEdgeInspector(e);
      });
      p.addEventListener('keydown', (ev) => {
        if (ev.key === 'Enter' || ev.key === ' ') {
          if (typeof ev.preventDefault === 'function') ev.preventDefault();
          if (typeof ev.stopPropagation === 'function') ev.stopPropagation();
          openManifoldRelationship([e], mf, ctx.graph);
        }
      });
      edgesLayer.appendChild(p);
    }


    if (state.manifoldShowPotential && Array.isArray(ctx.collision.potential_ramifications)) {
      const drawnPot = new Set();
      for (const pr of ctx.collision.potential_ramifications) {
        const pathArr = Array.isArray(pr.path) ? pr.path : [];
        for (let i = 0; i < pathArr.length - 1; i++) {
          const a = pathArr[i]; const b = pathArr[i + 1];
          const k = `${a}->${b}`;
          if (drawnPot.has(k) || !posById.has(a) || !posById.has(b)) continue;
          drawnPot.add(k);
          const isDimmed = Boolean(ctx.isolatedId) && !ctx.relatedSet.has(a) && !ctx.relatedSet.has(b);
          const p = createSvg(doc, 'path', {
            d: routeSpatialEdge(posById.get(a), posById.get(b)),
            class: 'dm-mf-edge dm-mf-edge--potential' + (isDimmed ? ' dm-mf-edge--dimmed' : ''),
            'data-edge-layer': 'potential',
            'marker-end': 'url(#dm-mk-potential)',
          });
          p.appendChild(createSvg(doc, 'title', {}, `Potential propagation (depth ${pr.depth || 1}): ${a} -> ${b}`));
          edgesLayer.appendChild(p);
        }
      }
    }


    if (Array.isArray(ctx.collision.empirically_established_consequences)) {
      const drawnEmp = new Set();
      for (const ec of ctx.collision.empirically_established_consequences) {
        const k = `${ec.epicenter_id}->${ec.component_id}`;
        if (drawnEmp.has(k) || !posById.has(ec.epicenter_id) || !posById.has(ec.component_id)) continue;
        drawnEmp.add(k);
        const isDimmed = Boolean(ctx.isolatedId) && !ctx.relatedSet.has(ec.epicenter_id) && !ctx.relatedSet.has(ec.component_id);
        const p = createSvg(doc, 'path', {
          d: routeSpatialEdge(posById.get(ec.epicenter_id), posById.get(ec.component_id)),
          class: 'dm-mf-edge dm-mf-edge--empirical' + (isDimmed ? ' dm-mf-edge--dimmed' : ''),
          'data-edge-layer': 'empirical',
          'marker-end': 'url(#dm-mk-empirical)',
        });
        p.appendChild(createSvg(doc, 'title', {}, `Witnessed (${ec.witness_kind}): ${ec.epicenter_id} -> ${ec.component_id}`));
        p.addEventListener('click', (ev) => {
          if (typeof ev.stopPropagation === 'function') ev.stopPropagation();
          openManifoldCollisionInspector();
        });
        edgesLayer.appendChild(p);
      }
    }
    viewport.appendChild(edgesLayer);


    const nodesLayer = createSvg(doc, 'g', { class: 'dm-mf-comps-layer' });
    for (const c of mf.components) {
      const pos = posById.get(c.id);
      if (!pos) continue;
      const oc = ctx.observedByComp.get(c.id) || null;
      const pr = ctx.potentialByComp.get(c.id) || null;
      const empList = ctx.empiricalByComp.get(c.id) || [];
      const isSelected = state.manifoldSelectedComponent === c.id;
      const isIsoTarget = ctx.isolatedId === c.id;
      const isDimmed = (Boolean(ctx.isolatedId) && !ctx.relatedSet.has(c.id))
        || (Boolean(ctx.layerSlice) && c.layer !== ctx.layerSlice)
        || (Boolean(ctx.searchQuery) && !ctx.searchMatches.has(c.id));
      const isGhost = !c.present_at_rev || c.status_at_rev === 'removed' || ctx.compareRemoved.has(c.id);
      const emWs = emergingWSByComp.get(c.id) || [];
      const isConflict = conflictComps.has(c.id);
      const propItems = proposedByComp.get(c.id) || [];

      let stateClass = 'dm-mf-comp--unchanged';
      if (ctx.compare) {
        if (ctx.compareAdded.has(c.id)) stateClass = 'dm-mf-comp--born';
        else if (ctx.compareRemoved.has(c.id)) stateClass = 'dm-mf-comp--removed';
        else if (ctx.compareReshaped.has(c.id)) stateClass = 'dm-mf-comp--reshaped';
        else stateClass = 'dm-mf-comp--bedrock';
      } else if (oc || c.status_at_rev === 'epicenter' || c.status_at_rev === 'added') {
        stateClass = 'dm-mf-comp--epicenter';
      } else if (empList.length > 0 || c.status_at_rev === 'downstream_empirical') {
        stateClass = 'dm-mf-comp--empirical';
      } else if (pr || c.status_at_rev === 'downstream_potential') {
        stateClass = 'dm-mf-comp--potential';
      } else if (isGhost) {
        stateClass = 'dm-mf-comp--ghost';
      }

      const gCls = [
        'dm-mf-node',
        stateClass,
        isSelected ? 'dm-mf-comp--selected' : '',
        isIsoTarget ? 'dm-mf-comp--isolated' : '',
        isDimmed ? 'dm-mf-comp--dimmed' : '',
        c.in_cycle ? 'dm-mf-node--cycle' : '',
      ].filter(Boolean).join(' ');

      const g = createSvg(doc, 'g', {
        class: gCls,
        'data-component-id': c.id,
        'data-component-layer': c.layer,
        'data-node-kind': c.node_kind || 'component',
        'data-component-status': ctx.compare
          ? (ctx.compareAdded.has(c.id) ? 'born' : ctx.compareRemoved.has(c.id) ? 'removed' : ctx.compareReshaped.has(c.id) ? 'reshaped' : 'bedrock')
          : (c.status_at_rev || 'unchanged'),
        role: 'button',
        tabindex: '0',
        'aria-label': `${c.id} (${c.node_kind || c.layer})`,
      });


      if (emWs.length > 0) {
        g.appendChild(createSvg(doc, 'rect', {
          x: pos.x - nodeW / 2 - 5,
          y: pos.y - nodeH / 2 - 5,
          width: nodeW + 10,
          height: nodeH + 10,
          rx: 11,
          class: isConflict ? 'dm-mf-halo dm-mf-halo--conflict' : 'dm-mf-halo dm-mf-halo--emerging',
        }));
      } else if (propItems.length > 0) {
        g.appendChild(createSvg(doc, 'rect', {
          x: pos.x - nodeW / 2 - 5,
          y: pos.y - nodeH / 2 - 5,
          width: nodeW + 10,
          height: nodeH + 10,
          rx: 11,
          class: 'dm-mf-halo dm-mf-halo--proposed',
        }));
      }

      renderManifoldNodeShape(g, c.node_kind || c.layer, pos.x, pos.y, nodeW, nodeH, '');


      const shortLbl = shortenComponentLabel(c.label || c.id, 17);
      g.appendChild(createSvg(doc, 'text', {
        x: pos.x,
        y: pos.y + 4,
        'text-anchor': 'middle',
        class: 'dm-mf-node-label',
      }, shortLbl));


      const isBulkCommit = ctx.observedByComp.size > Math.max(4, Math.floor(mf.components.length * 0.45));
      let dotTone = '';
      if (isConflict || ctx.compareRemoved.has(c.id)) dotTone = 'rose';
      else if (empList.length > 0 || ctx.compareAdded.has(c.id)) dotTone = 'emerald';
      else if (c.in_cycle) dotTone = 'rose';
      else if (emWs.length > 0) dotTone = 'sky';
      else if (pr || propItems.length > 0) dotTone = 'amber';
      else if (oc && !isBulkCommit) dotTone = 'ink';

      if (dotTone) {
        g.appendChild(createSvg(doc, 'circle', {
          cx: pos.x + nodeW / 2 - 11,
          cy: pos.y - nodeH / 2 + 10,
          r: 3.2,
          class: 'dm-mf-node-dot dm-mf-node-dot--' + dotTone,
        }));
      }

      const tipParts = [
        `${c.id} (${c.node_kind || c.layer})`,
        `${c.file_count || 0} files · ${formatCountShort(c.approx_lines || 0)}L · ${c.in_degree || 0} in / ${c.out_degree || 0} out`,
      ];
      if (c.in_cycle) tipParts.push('participates in dependency cycle');
      if (emWs.length > 0) tipParts.push(`emerging in ${emWs.length} workspace(s)`);
      if (propItems.length > 0) tipParts.push(`${propItems.length} proposed obligations`);
      g.appendChild(createSvg(doc, 'title', {}, tipParts.join(' · ')));

      g.addEventListener('click', (ev) => {
        if (camHooks.wasDragged()) return;
        if (typeof ev.stopPropagation === 'function') ev.stopPropagation();
        openManifoldComponentInspector(c);
      });
      g.addEventListener('keydown', (event) => {
        if (event.key !== 'Enter' && event.key !== ' ') return;
        event.preventDefault();
        openManifoldComponentInspector(c);
        root.querySelector('[data-action="close-component-inspector"]')?.focus({ preventScroll: true });
      });
      g.addEventListener('dblclick', (ev) => {
        if (typeof ev.stopPropagation === 'function') ev.stopPropagation();
        setManifoldIsolate(c.id);
      });
      nodesLayer.appendChild(g);
    }
    viewport.appendChild(nodesLayer);

    const pulseSelId = state.manifoldSelectedComponent || ctx.isolatedId || '';
    const pulseLayer = createSvg(doc, 'g', { class: 'dm-mf-pulses-layer', 'aria-hidden': 'true' });
    viewport.appendChild(pulseLayer);
    const pulseKey = pulseSelId ? `${mf.selected_rev || ''}:${pulseSelId}` : '';
    if (pulseKey !== lastManifoldPulseKey) {
      lastManifoldPulseKey = pulseKey;
      if (pulseSelId && posById.has(pulseSelId)) {
        const focusedEdgeEls = [];
        for (const ch of edgesLayer.children || []) {
          if (ch.getAttribute?.('data-relationship-from') === pulseSelId || ch.getAttribute?.('data-relationship-to') === pulseSelId) {
            focusedEdgeEls.push(ch);
          }
        }
        const originPos = posById.get(pulseSelId);
        const ringEl = createSvg(doc, 'rect', {
          x: (originPos.x - nodeW / 2 - 4).toFixed(1),
          y: (originPos.y - nodeH / 2 - 4).toFixed(1),
          width: (nodeW + 8).toFixed(1),
          height: (nodeH + 8).toFixed(1),
          rx: 10,
          class: 'dm-mf-pulse-ring',
        });
        const packetEls = [];
        for (const edgeEl of focusedEdgeEls.slice(0, 14)) {
          const isOut = edgeEl.getAttribute?.('data-relationship-from') === pulseSelId;
          for (let pIdx = 0; pIdx < 2; pIdx++) {
            const dot = createSvg(doc, 'circle', {
              cx: originPos.x.toFixed(1),
              cy: originPos.y.toFixed(1),
              r: '3.2',
              class: isOut ? 'dm-mf-pulse-dot dm-mf-pulse-dot--out' : 'dm-mf-pulse-dot dm-mf-pulse-dot--in',
            });
            packetEls.push({ dot, edgeEl, pIdx });
          }
        }
        const updatePulseSvg = (st) => {
          if (!pulseLayer) return;
          if (!st.active) {
            clearNode(pulseLayer);
            return;
          }
          if (pulseLayer.children.length === 0) {
            pulseLayer.appendChild(ringEl);
            for (const item of packetEls) pulseLayer.appendChild(item.dot);
          }
          const pad = 4 + (st.ringScale - 0.85) * 14;
          ringEl.setAttribute('x', (originPos.x - nodeW / 2 - pad).toFixed(1));
          ringEl.setAttribute('y', (originPos.y - nodeH / 2 - pad).toFixed(1));
          ringEl.setAttribute('width', (nodeW + pad * 2).toFixed(1));
          ringEl.setAttribute('height', (nodeH + pad * 2).toFixed(1));
          ringEl.setAttribute('opacity', (0.8 * st.ringAlpha).toFixed(3));
          for (const item of packetEls) {
            const pkt = st.packets.find((p) => p.index === item.pIdx);
            if (!pkt) {
              item.dot.setAttribute('opacity', '0');
              continue;
            }
            let px = originPos.x;
            let py = originPos.y;
            if (typeof item.edgeEl.getTotalLength === 'function' && typeof item.edgeEl.getPointAtLength === 'function') {
              try {
                const totalLen = item.edgeEl.getTotalLength();
                const pt = item.edgeEl.getPointAtLength(totalLen * pkt.t);
                if (pt && Number.isFinite(pt.x) && Number.isFinite(pt.y)) {
                  px = pt.x;
                  py = pt.y;
                }
              } catch (_) {}
            } else {
              const fromPos = posById.get(item.edgeEl.getAttribute?.('data-relationship-from') || '');
              const toPos = posById.get(item.edgeEl.getAttribute?.('data-relationship-to') || '');
              if (fromPos && toPos) {
                px = fromPos.x + (toPos.x - fromPos.x) * pkt.t;
                py = fromPos.y + (toPos.y - fromPos.y) * pkt.t;
              }
            }
            item.dot.setAttribute('cx', px.toFixed(1));
            item.dot.setAttribute('cy', py.toFixed(1));
            item.dot.setAttribute('opacity', (0.92 * pkt.alpha).toFixed(3));
          }
        };
        const svgPulseCtrl = createKineticPulseController({
          win,
          reducedMotion: () => state.reducedMotion,
          durationMs: 1350,
          onFrame: updatePulseSvg,
        });
        manifoldPulse.stop();
        svgPulseCtrl.trigger(pulseKey);
      } else {
        manifoldPulse.stop();
      }
    }
    return svg;
  }

  function openManifoldRelationship(edges, projection, graph) {
    const { from, to } = edges[0];
    const source = graph.components.get(from);
    const target = graph.components.get(to);
    state.manifoldSelectedComponent = from;
    openInspector('manifold_relationship', `${source.label || from} → ${target.label || to}`, {
      repository: projection.repository,
      revision: projection.selected_rev,
      observedAt: projection.generated_at,
      from,
      to,
      edges,
      returnPath: recordedReturnPath(graph, from, to),
    });
    const heading = container.querySelector?.('[data-drawer="manifold_relationship"] .dm-page-title');
    heading?.setAttribute('tabindex', '-1');
    heading?.focus();
  }

  function relationshipComponentButton(component, className) {
    const button = createEl(doc, 'button', className, component.label || component.id);
    button.type = 'button';
    button.setAttribute('title', component.id);
    button.addEventListener('click', () => openManifoldComponentInspector(component));
    return button;
  }

  function renderManifoldMatrix(projection, graph, layerSlice, searchQuery, searchMatches) {
    const pane = createEl(doc, 'section', 'dm-manifold-matrix');
    pane.setAttribute('aria-label', 'Recorded dependency matrix');
    const availableComponents = [...graph.components.values()];
    const strataOrder = new Map(STRATA_META.map((stratum, i) => [stratum.id, i]));
    const columns = availableComponents.filter((component) => !layerSlice || component.layer === layerSlice)
      .sort((a, b) => (strataOrder.get(a.layer) ?? STRATA_META.length) - (strataOrder.get(b.layer) ?? STRATA_META.length)
        || compareRelationshipText(a.id, b.id));
    const rows = searchQuery ? columns.filter((component) => searchMatches.has(component.id)) : columns;

    const summary = createEl(doc, 'div', 'dm-manifold-relationship-summary');
    summary.appendChild(createEl(doc, 'div', 'dm-card-title', 'Recorded dependencies'));
    summary.appendChild(createEl(doc, 'div', 'dm-info-card-body',
      'Rows point to columns. Cells show recorded relationships in the selected revision.'));
    summary.appendChild(createEl(doc, 'div', 'dm-info-card-body', relationshipCoverageLabel(projection, graph)));
    if (graph.available && graph.edges.length === 0) {
      summary.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'No recorded relationships with loaded endpoints'));
    }
    if (graph.unresolved || graph.unrecorded) {
      summary.appendChild(createEl(doc, 'div', 'dm-info-card-body',
        `${graph.unresolved} edges with unavailable endpoints · ${graph.unrecorded} edges without recorded evidence`));
    }
    pane.appendChild(summary);
    if (!graph.available || rows.length === 0 || columns.length === 0) {
      pane.appendChild(renderEmpty(graph.available ? 'No components in this matrix scope' : 'Recorded relationships unavailable',
        graph.available ? 'Change the component filters to show dependencies.' : 'This projection has no usable relationship readback.'));
      return pane;
    }

    const axes = createEl(doc, 'div', 'dm-manifold-matrix-controls');
    function page(axis, components, pageKey) {
      const last = Math.max(0, Math.ceil(components.length / MANIFOLD_MATRIX_PAGE_SIZE) - 1);
      const index = Math.min(state[pageKey], last);
      const offset = index * MANIFOLD_MATRIX_PAGE_SIZE;
      const active = components.slice(offset, offset + MANIFOLD_MATRIX_PAGE_SIZE);
      const group = createEl(doc, 'div', 'dm-subbar-group');
      group.appendChild(createEl(doc, 'span', 'dm-mono-id', `${axis} ${offset + 1}–${offset + active.length} of ${components.length}`));
      for (const [label, delta] of [['Previous', -1], ['Next', 1]]) {
        const button = createEl(doc, 'button', 'dm-btn', label);
        button.type = 'button';
        button.setAttribute('aria-label', label + ' matrix ' + axis.toLowerCase());
        button.disabled = index + delta < 0 || index + delta > last;
        button.addEventListener('click', () => {
          state[pageKey] = index + delta;
          renderWorkspaceOnly();
        });
        group.appendChild(button);
      }
      axes.appendChild(group);
      return active;
    }
    const visibleRows = page('Rows', rows, 'manifoldMatrixRows');
    const visibleColumns = page('Columns', columns, 'manifoldMatrixColumns');
    pane.appendChild(axes);

    const grid = createEl(doc, 'table', 'dm-manifold-dependency-table');
    grid.setAttribute('aria-label', 'Layer 2 recorded relationships from rows to columns');
    const head = createEl(doc, 'thead');
    const headings = createEl(doc, 'tr');
    const origin = createEl(doc, 'th', 'dm-manifold-matrix-origin', 'From → To');
    origin.setAttribute('scope', 'col');
    headings.appendChild(origin);
    for (const component of visibleColumns) {
      const col = createEl(doc, 'th', 'dm-manifold-matrix-column');
      col.setAttribute('scope', 'col');
      col.appendChild(relationshipComponentButton(component, 'dm-btn dm-manifold-matrix-node'));
      headings.appendChild(col);
    }
    head.appendChild(headings);
    grid.appendChild(head);

    const body = createEl(doc, 'tbody');
    for (const from of visibleRows) {
      const tr = createEl(doc, 'tr');
      const row = createEl(doc, 'th', 'dm-manifold-matrix-row');
      row.setAttribute('scope', 'row');
      row.appendChild(relationshipComponentButton(from, 'dm-btn dm-manifold-matrix-node'));
      row.appendChild(createEl(doc, 'span', 'dm-mono-id', formatFieldLabel(from.layer || 'unclassified')));
      tr.appendChild(row);
      for (const to of visibleColumns) {
        const edges = graph.bySource.get(from.id)?.get(to.id);
        const cell = createEl(doc, 'td', 'dm-manifold-matrix-cell');
        if (edges?.length) {
          const reciprocal = from.id !== to.id && graph.bySource.get(to.id)?.has(from.id);
          const button = createEl(doc, 'button', 'dm-mf-matrix-edge', reciprocal ? `${edges.length} ↔` : String(edges.length));
          button.type = 'button';
          button.setAttribute('data-relationship-from', from.id);
          button.setAttribute('data-relationship-to', to.id);
          button.setAttribute('aria-label', `${from.id} to ${to.id}: ${edges.length} recorded relationships${reciprocal ? ', reciprocal edge recorded' : ''}`);
          button.addEventListener('click', () => openManifoldRelationship(edges, projection, graph));
          cell.appendChild(button);
        } else {
          cell.setAttribute('aria-label', from.id + ' to ' + to.id + ': no recorded relationship in this projection');
          cell.appendChild(createEl(doc, 'span', 'dm-mf-matrix-empty', '·'));
        }
        tr.appendChild(cell);
      }
      body.appendChild(tr);
    }
    grid.appendChild(body);
    const scroll = createEl(doc, 'div', 'dm-manifold-matrix-scroll');
    scroll.setAttribute('tabindex', '0');
    scroll.setAttribute('role', 'region');
    scroll.setAttribute('aria-label', 'Scrollable dependency table');
    scroll.appendChild(grid);
    pane.appendChild(scroll);
    return pane;
  }

  function renderLineageCorrespondence(record) {
    const established = record.status === 'established' && record.kind !== 'ambiguous';
    const item = createEl(doc, 'section', 'dm-manifold-lineage-evidence');
    item.setAttribute('data-correspondence-kind', record.kind || '');
    item.setAttribute('data-correspondence-status', record.status || '');
    const head = createEl(doc, 'div', 'dm-event-head');
    head.appendChild(createEl(doc, 'h4', 'dm-card-title', correspondenceLabel(record.kind)));
    head.appendChild(createEl(doc, 'span', 'dm-badge ' + (established ? 'dm-badge--emerald' : 'dm-badge--amber'),
      established ? 'Recorded' : 'Identity unresolved'));
    item.appendChild(head);
    const fields = [
      ['Predecessors', record.predecessor_components],
      [established ? 'Successors' : 'Candidate successors', record.successor_components],
    ];
    for (const [label, components] of fields) {
      if (!Array.isArray(components) || components.length === 0) continue;
      item.appendChild(createEl(doc, 'div', 'dm-info-card-body', label + ' · ' + components.join(', ')));
    }
    if (record.witness_kind) item.appendChild(createEl(doc, 'div', 'dm-mono-id', formatFieldLabel(record.witness_kind)));
    if (record.note) item.appendChild(createEl(doc, 'p', 'dm-info-card-body', record.note));
    if (Array.isArray(record.witness_evidence) && record.witness_evidence.length > 0) {
      const witnesses = createEl(doc, 'ul', 'dm-manifold-edge-citations');
      for (const evidence of record.witness_evidence) witnesses.appendChild(createEl(doc, 'li', 'dm-mono-id', evidence));
      item.appendChild(witnesses);
    }
    for (const candidate of record.competing_candidates || []) {
      const evidence = [candidate.evidence_reason, ...(candidate.shared_symbols || []), ...(candidate.shared_contracts || [])].filter(Boolean);
      item.appendChild(createEl(doc, 'div', 'dm-mono-id', ['Candidate', candidate.component_id, ...evidence].join(' · ')));
    }
    return item;
  }

  function renderManifoldLineage(projection, revs, layerSlice, searchQuery, searchMatches) {
    const pane = createEl(doc, 'section', 'dm-manifold-lineage');
    pane.setAttribute('aria-label', 'Accepted architectural lineage');
    const selectedIndex = revs.findIndex((revision) => revision.sha && revision.sha === projection.selected_rev);
    if (selectedIndex < 0) {
      pane.appendChild(renderEmpty('Accepted lineage unavailable', 'This projection does not identify the selected revision in its history window.'));
      return pane;
    }

    const scope = state.manifoldIsolated || state.manifoldSelectedComponent;
    const eligibleIds = new Set(projection.components.filter((component) => (!scope || component.id === scope)
      && (!layerSlice || component.layer === layerSlice) && (!searchQuery || searchMatches.has(component.id))).map((component) => component.id));
    const scoped = Boolean(scope || layerSlice || searchQuery);
    const recordsByRevision = new Map();
    for (const record of projection.correspondences || []) {
      const participants = [...(record.predecessor_components || []), ...(record.successor_components || []),
        ...(record.competing_candidates || []).map((candidate) => candidate.component_id)];
      if (scoped && !participants.some((id) => eligibleIds.has(id))) continue;
      if (!recordsByRevision.has(record.revision_sha)) recordsByRevision.set(record.revision_sha, []);
      recordsByRevision.get(record.revision_sha).push(record);
    }
    const history = revs.slice(0, selectedIndex + 1).filter((revision) => revision.sha && (!scoped || recordsByRevision.has(revision.sha)
      || (revision.touched_components || []).some((id) => eligibleIds.has(id)))).reverse();

    const summary = createEl(doc, 'div', 'dm-manifold-relationship-summary');
    summary.appendChild(createEl(doc, 'h3', 'dm-card-title', scope ? 'Lineage for ' + scope : 'Accepted lineage'));
    summary.appendChild(createEl(doc, 'div', 'dm-info-card-body',
      `${projection.repository || 'Repository unavailable'} · Through ${projection.selected_rev}`));
    summary.appendChild(createEl(doc, 'div', 'dm-info-card-body',
      `${selectedIndex + 1} of ${projection.window?.total_revisions || revs.length} accepted revisions loaded through selection · Identity evidence comes from bounded static inspection`));
    if (state.manifoldError) {
      const warning = createEl(doc, 'div', 'dm-info-card-body', 'Showing previously loaded lineage. ' + state.manifoldError);
      warning.setAttribute('role', 'status');
      summary.appendChild(warning);
    }
    if (scope) {
      const clear = createEl(doc, 'button', 'dm-btn', 'Clear component focus');
      clear.type = 'button';
      clear.addEventListener('click', () => {
        state.manifoldSelectedComponent = '';
        state.manifoldLineagePage = 0;
        if (state.manifoldIsolated) setManifoldIsolate('');
        else renderWorkspaceOnly();
      });
      summary.appendChild(clear);
    }
    pane.appendChild(summary);
    if (!history.length) {
      pane.appendChild(renderEmpty('No accepted changes in this lineage scope', 'Change the component filters or select another revision.'));
      return pane;
    }

    const lastPage = Math.ceil(history.length / MANIFOLD_LINEAGE_PAGE_SIZE) - 1;
    const page = Math.min(state.manifoldLineagePage, lastPage);
    const offset = page * MANIFOLD_LINEAGE_PAGE_SIZE;
    const visible = history.slice(offset, offset + MANIFOLD_LINEAGE_PAGE_SIZE);
    const controls = createEl(doc, 'div', 'dm-subbar-group dm-manifold-lineage-controls');
    controls.appendChild(createEl(doc, 'span', 'dm-mono-id', `Revisions ${offset + 1}–${offset + visible.length} of ${history.length}`));
    for (const [label, delta] of [['Newer lineage revisions', -1], ['Older lineage revisions', 1]]) {
      const button = createEl(doc, 'button', 'dm-btn', delta < 0 ? 'Newer' : 'Older');
      button.setAttribute('aria-label', label);
      button.type = 'button';
      button.disabled = page + delta < 0 || page + delta > lastPage;
      button.addEventListener('click', () => {
        state.manifoldLineagePage = page + delta;
        renderWorkspaceOnly();
        container.querySelector?.(`[aria-label="${label}"]:not([disabled])`)?.focus();
      });
      controls.appendChild(button);
    }
    pane.appendChild(controls);

    const list = createEl(doc, 'ol', 'dm-manifold-lineage-list');
    for (const revision of visible) {
      const row = createEl(doc, 'li', 'dm-manifold-lineage-row');
      const label = revision.short_sha || revision.sha.slice(0, 8);
      const jump = createEl(doc, 'button', 'dm-btn dm-manifold-lineage-revision', label);
      jump.type = 'button';
      jump.setAttribute('aria-label', 'View accepted revision ' + label);
      jump.setAttribute('data-lineage-selection', revision.sha);
      jump.setAttribute('title', revision.sha);
      if (revision.sha === projection.selected_rev) jump.setAttribute('aria-current', 'step');
      jump.addEventListener('click', () => {
        setManifoldRev(revision.sha).then((result) => {
          if (result?.selected_rev === revision.sha) {
            container.querySelector?.('.dm-manifold-lineage [aria-current="step"]')?.focus();
          }
        });
      });
      row.appendChild(jump);
      const heading = createEl(doc, 'h4', 'dm-card-title', revision.subject || label);
      row.appendChild(heading);
      const details = [revision.timestamp, revision.pr_number ? 'PR #' + revision.pr_number : '',
        observationCount(revision.files_changed) !== null ? `${revision.files_changed} files changed` : ''].filter(Boolean);
      if (details.length) row.appendChild(createEl(doc, 'div', 'dm-mono-id', details.join(' · ')));
      const evidence = recordsByRevision.get(revision.sha) || [];
      for (const record of evidence.slice(0, 12)) row.appendChild(renderLineageCorrespondence(record));
      if (evidence.length > 12) row.appendChild(createEl(doc, 'div', 'dm-mono-id', `Showing 12 of ${evidence.length} correspondence records`));
      list.appendChild(row);
    }
    pane.appendChild(list);
    return pane;
  }

  function appendGovernanceReportBadge(parent, governance) {
    const result = recordedGovernanceResults(governance)[0];
    if (!result) return;
    const badge = createEl(doc, 'span', 'dm-badge dm-badge--neutral', result.label + ': ' + result.summary);
    badge.title = 'Proof applicability unavailable for committed records';
    badge.setAttribute('data-recorded-governance', 'true');
    parent.appendChild(badge);
  }

  function renderManifoldLens(workspaceNode) {
    if (state.manifoldAssemblyMode) {
      renderManifoldAssemblyView(workspaceNode);
      return;
    }
    if (!state.manifoldAvailable && !state.manifoldData) {
      const scroll = createEl(doc, 'div', 'dm-scroll-view');
      const box = createEl(doc, 'section', 'dm-seat-required');
      box.appendChild(createEl(doc, 'span', 'dm-badge', 'READ-ONLY STRUCTURAL PROJECTION'));
      box.appendChild(createEl(doc, 'div', 'dm-empty-title', 'System Manifold requires a structural Git projection'));
      box.appendChild(createEl(doc, 'div', 'dm-info-card-body', state.manifoldError || 'Run Darkmatter against a local repository or connect a Cloud structural projection to explore architectural strata, temporal evolution, and 4-layer causal ramifications.'));
      const btn = createEl(doc, 'button', 'dm-btn dm-btn--active', 'Open Evolution Canvas');
      btn.type = 'button';
      btn.addEventListener('click', () => { state.lens = 'evolution'; render(); });
      box.appendChild(btn);
      scroll.appendChild(box);
      workspaceNode.appendChild(scroll);
      return;
    }

    if (state.manifoldLoading && !state.manifoldData) {
      const scroll = createEl(doc, 'div', 'dm-scroll-view');
      scroll.appendChild(renderEmpty(
        'Building System Manifold…',
        'Indexing accepted canonical Git history, static recorded relationships, and spatially continuous strata.',
        { kind: 'loading', badgeLabel: 'Loading' },
      ));
      workspaceNode.appendChild(scroll);
      return;
    }

    const mf = state.manifoldData;
    if (!mf || !Array.isArray(mf.components) || mf.components.length === 0) {
      const scroll = createEl(doc, 'div', 'dm-scroll-view');
      scroll.appendChild(renderEmpty(
        'No architectural components observed',
        state.manifoldError || 'Select a repository with accepted commits on its default branch.',
        state.manifoldError
          ? { kind: 'error', badgeLabel: 'Unavailable', actionLabel: 'Retry', onAction: () => refreshManifold() }
          : { kind: 'empty', badgeLabel: 'Empty' },
      ));
      workspaceNode.appendChild(scroll);
      return;
    }

    const graph = manifoldRelationships(mf);
    const networkAvailable = Boolean(mf.network_layout_revision) && mf.components.some(hasNetworkPosition);
    const representation = state.manifoldRepresentation === 'network' && !networkAvailable
      ? 'territory' : state.manifoldRepresentation;
    const showingMatrix = representation === 'matrix';
    const showingNetwork = representation === 'network';
    const showingLineage = representation === 'lineage';
    const revs = Array.isArray(mf.revisions) ? mf.revisions : [];
    const activeRevIdx = Math.max(0, revs.findIndex((r) => r.sha === mf.selected_rev));
    const activeRev = revs[activeRevIdx] || revs[revs.length - 1] || null;
    const prevRev = activeRevIdx > 0 ? revs[activeRevIdx - 1] : null;
    const isAtHead = revs.length > 0 && activeRevIdx === revs.length - 1;
    const activeGov = governanceForManifoldRevision(activeRev);
    const collision = mf.collision || {
      observed_changes: [],
      relocations: [],
      edges_added: [],
      edges_removed: [],
      recorded_relationships: [],
      potential_ramifications: [],
      empirically_established_consequences: [],
    };
    const compare = state.manifoldCompareMode && mf.compare ? mf.compare : null;

    const observedByComp = new Map();
    for (const oc of (collision.observed_changes || [])) {
      observedByComp.set(oc.component_id, oc);
    }
    const potentialByComp = new Map();
    for (const pr of (collision.potential_ramifications || [])) {
      potentialByComp.set(pr.component_id, pr);
    }
    const empiricalByComp = new Map();
    for (const ec of (collision.empirically_established_consequences || [])) {
      if (!empiricalByComp.has(ec.component_id)) empiricalByComp.set(ec.component_id, []);
      empiricalByComp.get(ec.component_id).push(ec);
    }

    const compareAdded = new Set(compare ? (compare.added_components || []) : []);
    const compareReshaped = new Set(compare ? (compare.reshaped_components || []) : []);
    const compareRemoved = new Set(compare ? (compare.removed_components || []) : []);
    const compareBedrock = new Set(compare ? (compare.unchanged_bedrock_components || []) : []);

    const compByID = new Map();
    for (const c of mf.components) compByID.set(c.id, c);


    const layerSlice = state.manifoldLayerSlice || '';
    const searchQuery = String(state.manifoldSearch || '').trim().toLowerCase();
    const searchMatches = new Set();
    if (searchQuery) {
      for (const c of mf.components) {
        const hay = `${c.id} ${c.label || ''} ${c.layer || ''} ${c.language || ''} ${(c.spec_citations || []).join(' ')} ${(c.top_files || []).join(' ')}`.toLowerCase();
        if (hay.includes(searchQuery)) searchMatches.add(c.id);
      }
    }


    const isolatedId = state.manifoldIsolated && compByID.has(state.manifoldIsolated) ? state.manifoldIsolated : '';
    const relatedSet = new Set();
    const upstreamSet = new Set();
    const downstreamSet = new Set();
    if (isolatedId) {
      relatedSet.add(isolatedId);
      for (const e of graph.edges) {
        if (e.from === isolatedId) {
          relatedSet.add(e.to);
          upstreamSet.add(e.to);
        }
        if (e.to === isolatedId) {
          relatedSet.add(e.from);
          downstreamSet.add(e.from);
        }
      }
      for (const pr of (collision.potential_ramifications || [])) {
        if (pr.component_id === isolatedId || (Array.isArray(pr.path) && pr.path.includes(isolatedId))) {
          relatedSet.add(pr.component_id);
          for (const p of (pr.path || [])) relatedSet.add(p);
        }
      }
      for (const ec of (collision.empirically_established_consequences || [])) {
        if (ec.epicenter_id === isolatedId || ec.component_id === isolatedId) {
          relatedSet.add(ec.epicenter_id);
          relatedSet.add(ec.component_id);
        }
      }
    }


    const trajectoryCompId = isolatedId || state.manifoldSelectedComponent || '';
    const compTrajectoryRevs = trajectoryCompId
      ? revs.filter((r) => Array.isArray(r.touched_components) && r.touched_components.includes(trajectoryCompId))
      : [];

    const hasActiveContext = Boolean(isolatedId || layerSlice || searchQuery || state.manifoldCompareMode || state.manifoldCamZoom !== 1 || state.manifoldCamPanX !== 0 || state.manifoldCamPanY !== 0);

    const inspectorKind = state.inspector?.kind;
    const shell = createEl(doc, 'div', 'dm-manifold-shell' +
      (['manifold_component', 'manifold_collision', 'manifold_edge', 'manifold_relationship'].includes(inspectorKind) ? ' dm-manifold-shell--inspected' : ''));
    shell.setAttribute('data-manifold-view', 'true');
    shell.setAttribute('data-manifold-rep', state.manifoldView);
    shell.setAttribute('data-manifold-active-representation', state.manifoldView);
    shell.setAttribute('data-manifold-perspective', state.manifoldPerspective);
    if (isolatedId) shell.setAttribute('data-manifold-isolated', isolatedId);
    if (layerSlice) shell.setAttribute('data-manifold-layer-slice', layerSlice);
    if (compare) shell.setAttribute('data-manifold-compare', 'true');


    const stage = createEl(doc, 'div', 'dm-manifold-stage');
    const presentLayers = new Set(mf.components.map((c) => c.layer));
    const emergingCount = mf.emerging && Array.isArray(mf.emerging.workspaces) ? mf.emerging.workspaces.length : 0;
    const proposedCount = mf.proposed && Array.isArray(mf.proposed.items) ? mf.proposed.items.length : 0;
    const signals = Array.isArray(mf.signals) ? mf.signals : [];





    const floatTop = createEl(doc, 'div', 'dm-mf-float-top');
    const floatTL = createEl(doc, 'div', 'dm-mf-float-tl');
    const repPill = createEl(doc, 'div', 'dm-hud-pill');
    repPill.setAttribute('role', 'tablist');
    repPill.setAttribute('aria-label', 'Spatial representation');
    for (const rep of [
      { id: 'network', lbl: 'Network' },
      { id: 'matrix', lbl: 'Matrix' },
      { id: 'territory', lbl: 'Territory' },
      { id: 'lineage', lbl: 'Lineage' },
      { id: 'strata', lbl: 'Strata' },
    ]) {
      const btn = createEl(doc, 'button', 'dm-hud-btn' + (state.manifoldView === rep.id ? ' dm-hud-btn--active' : ''), rep.lbl);
      btn.type = 'button';
      btn.setAttribute('data-manifold-view-btn', rep.id);
      btn.setAttribute('data-manifold-representation', rep.id);
      btn.setAttribute('aria-selected', String(state.manifoldView === rep.id));
      btn.setAttribute('aria-pressed', String(state.manifoldView === rep.id));
      btn.addEventListener('click', () => {
        state.manifoldView = rep.id;
        state.manifoldRepresentation = rep.id;
        if (rep.id === 'network' || rep.id === 'territory') resetManifoldCamera();
        renderWorkspaceOnly();
      });
      repPill.appendChild(btn);
    }
    floatTL.appendChild(repPill);

    const filterPill = createEl(doc, 'div', 'dm-hud-pill');
    const filterActive = Boolean(layerSlice || searchQuery || state.manifoldFilterOpen);
    const filterBtn = createEl(doc, 'button', 'dm-hud-btn' + (filterActive ? ' dm-hud-btn--active' : ''), layerSlice ? `Filter · ${formatFieldLabel(layerSlice)}` : 'Filter');
    filterBtn.type = 'button';
    filterBtn.setAttribute('data-action', 'manifold-filter-toggle');
    filterBtn.setAttribute('aria-expanded', String(state.manifoldFilterOpen));
    filterBtn.addEventListener('click', () => {
      state.manifoldFilterOpen = !state.manifoldFilterOpen;
      state.manifoldSignalsOpen = false;
      state.manifoldTimelineOpen = false;
      renderWorkspaceOnly();
    });
    filterPill.appendChild(filterBtn);
    if (hasActiveContext) {
      const resetBtn = createEl(doc, 'button', 'dm-hud-btn', 'Reset');
      resetBtn.type = 'button';
      resetBtn.setAttribute('data-action', 'manifold-reset-context');
      resetBtn.addEventListener('click', () => {
        state.manifoldIsolated = '';
        state.manifoldLayerSlice = '';
        state.manifoldSearch = '';
        state.manifoldDirectoryOpen = false;
        state.manifoldFilterOpen = false;
        state.manifoldCompareMode = false;
        state.manifoldCompareRev = '';
        resetManifoldCamera();
        refreshManifold({ silent: true });
      });
      filterPill.appendChild(resetBtn);
    }
    floatTL.appendChild(filterPill);
    floatTop.appendChild(floatTL);




    const floatTR = createEl(doc, 'div', 'dm-mf-float-tr');
    const perspPill = createEl(doc, 'div', 'dm-hud-pill');
    perspPill.setAttribute('role', 'tablist');
    perspPill.setAttribute('aria-label', 'Temporal perspective');
    for (const p of [
      { id: 'accepted', lbl: 'Accepted', n: 0 },
      { id: 'emerging', lbl: emergingCount > 0 ? `Emerging · ${emergingCount}` : 'Emerging', n: emergingCount },
      { id: 'proposed', lbl: proposedCount > 0 ? `Proposed · ${proposedCount}` : 'Proposed', n: proposedCount },
    ]) {
      const btn = createEl(doc, 'button', 'dm-hud-btn' + (state.manifoldPerspective === p.id ? ' dm-hud-btn--active' : ''), p.lbl);
      btn.type = 'button';
      btn.setAttribute('data-perspective-btn', p.id);
      btn.setAttribute('aria-selected', String(state.manifoldPerspective === p.id));
      btn.addEventListener('click', () => {
        state.manifoldPerspective = p.id;
        renderWorkspaceOnly();
      });
      perspPill.appendChild(btn);
    }
    floatTR.appendChild(perspPill);

    const toolPill = createEl(doc, 'div', 'dm-hud-pill');
    const isoBtn = createEl(doc, 'button', 'dm-hud-btn' + (isolatedId ? ' dm-hud-btn--active' : ''), isolatedId ? 'Solo' : 'Solo');
    isoBtn.type = 'button';
    isoBtn.setAttribute('data-action', 'manifold-isolate-toggle');
    isoBtn.title = 'Solo / X-Ray isolate selected component (I key or double-click)';
    isoBtn.addEventListener('click', () => {
      const target = isolatedId || state.manifoldSelectedComponent || (collision.observed_changes && collision.observed_changes[0] && collision.observed_changes[0].component_id) || mf.components[0].id;
      setManifoldIsolate(target);
    });
    toolPill.appendChild(isoBtn);

    const cmpBtn = createEl(doc, 'button', 'dm-hud-btn' + (state.manifoldCompareMode ? ' dm-hud-btn--active' : ''), 'Compare');
    cmpBtn.type = 'button';
    cmpBtn.setAttribute('data-action', 'manifold-compare-toggle');
    cmpBtn.title = 'Compare baseline revision R1 vs target revision R2 in place (C key)';
    cmpBtn.addEventListener('click', () => toggleManifoldCompare());
    toolPill.appendChild(cmpBtn);

    const colBtn = createEl(doc, 'button', 'dm-hud-btn' + (state.inspector && state.inspector.kind === 'manifold_collision' ? ' dm-hud-btn--active' : ''), 'Collision');
    colBtn.type = 'button';
    colBtn.setAttribute('data-action', 'manifold-open-collision');
    colBtn.title = 'Open 4-layer epistemic collision inspector';
    colBtn.addEventListener('click', () => openManifoldCollisionInspector());
    toolPill.appendChild(colBtn);

    if (typeof options.fetchAssembly === 'function' || state.assemblyData) {
      const asmBtn = createEl(doc, 'button', 'dm-hud-btn' + (state.manifoldAssemblyMode ? ' dm-hud-btn--active' : ''), 'Assembly');
      asmBtn.type = 'button';
      asmBtn.setAttribute('data-action', 'manifold-assembly');
      asmBtn.title = 'Zoom out to composed multi-repository architectural assembly';
      asmBtn.addEventListener('click', () => setAssemblyMode(true));
      toolPill.appendChild(asmBtn);
    }
    floatTR.appendChild(toolPill);
    floatTop.appendChild(floatTR);
    stage.appendChild(floatTop);




    if (state.manifoldPerspective === 'emerging' || state.manifoldPerspective === 'proposed' || isolatedId || compare) {
      const floatTC = createEl(doc, 'div', 'dm-mf-float-tc');
      if (state.manifoldPerspective === 'emerging') {
        const confCount = mf.emerging && Array.isArray(mf.emerging.conflicts) ? mf.emerging.conflicts.length : 0;
        const note = createEl(doc, 'div', 'dm-mf-context-pill dm-mf-context-pill--sky');
        note.setAttribute('data-perspective-banner', 'emerging');
        note.appendChild(createEl(doc, 'span', '', `Emerging · ${emergingCount} active governed ${emergingCount === 1 ? 'workspace' : 'workspaces'}${confCount > 0 ? ` · ${confCount} component conflict${confCount === 1 ? '' : 's'}` : ''} (unmerged)`));
        floatTC.appendChild(note);
      } else if (state.manifoldPerspective === 'proposed') {
        const note = createEl(doc, 'div', 'dm-mf-context-pill dm-mf-context-pill--amber');
        note.setAttribute('data-perspective-banner', 'proposed');
        note.appendChild(createEl(doc, 'span', '', `Proposed · ${proposedCount} open obligations & plans (unimplemented intent)`));
        floatTC.appendChild(note);
      }
      if (isolatedId) {
        const isoChip = createEl(doc, 'div', 'dm-mf-context-pill');
        isoChip.appendChild(createEl(doc, 'span', 'dm-mono-id', `Solo: ${shortenComponentLabel(isolatedId, 28)} · ${upstreamSet.size} up · ${downstreamSet.size} down`));
        const exitIso = createEl(doc, 'button', 'dm-hud-btn', '×');
        exitIso.type = 'button';
        exitIso.setAttribute('data-action', 'manifold-exit-isolate');
        exitIso.addEventListener('click', () => setManifoldIsolate(''));
        isoChip.appendChild(exitIso);
        floatTC.appendChild(isoChip);
      }
      if (compare) {
        const cmpChip = createEl(doc, 'div', 'dm-mf-context-pill');
        cmpChip.appendChild(createEl(doc, 'span', 'dm-mono-id', `${(compare.from_rev || '').slice(0, 7)} → ${(compare.to_rev || '').slice(0, 7)} · +${(compare.added_components || []).length} born · ${(compare.reshaped_components || []).length} reshaped · -${(compare.removed_components || []).length} removed`));
        const exitCmp = createEl(doc, 'button', 'dm-hud-btn', '×');
        exitCmp.type = 'button';
        exitCmp.setAttribute('data-action', 'manifold-exit-compare');
        exitCmp.addEventListener('click', () => toggleManifoldCompare());
        cmpChip.appendChild(exitCmp);
        floatTC.appendChild(cmpChip);
      }
      stage.appendChild(floatTC);
    }

    const focusTarget = isolatedId || state.manifoldSelectedComponent || '';
    const focusIDs = new Set(relatedSet);
    if (focusTarget) focusIDs.add(focusTarget);
    const useAnchoredNetwork = state.manifoldView === 'network' && networkAvailable;
    const networkMatches = useAnchoredNetwork && searchQuery ? new Set(searchMatches) : null;
    if (useAnchoredNetwork && (networkMatches || focusTarget)) {
      for (const edge of graph.edges) {
        if (edge.from === focusTarget) focusIDs.add(edge.to);
        if (edge.to === focusTarget) focusIDs.add(edge.from);
        if (networkMatches && searchMatches.has(edge.from)) networkMatches.add(edge.to);
        if (networkMatches && searchMatches.has(edge.to)) networkMatches.add(edge.from);
      }
    }
    const network = useAnchoredNetwork
      ? networkManifoldComponents(mf.components, layerSlice, networkMatches, focusIDs, focusTarget)
      : null;
    const viewComponents = network ? network.visible : mf.components;
    const viewByID = network ? new Map(viewComponents.map((component) => [component.id, component])) : compByID;




    if (state.manifoldFilterOpen) {
      const pop = createEl(doc, 'div', 'dm-mf-popover dm-mf-popover--tl');
      pop.setAttribute('data-manifold-filter-popover', 'true');

      const searchInput = createEl(doc, 'input', 'dm-input dm-manifold-search');
      searchInput.type = 'search';
      searchInput.placeholder = 'Filter components or contracts…';
      searchInput.value = state.manifoldSearch;
      searchInput.setAttribute('aria-label', 'Search and focus architectural component');
      searchInput.addEventListener('input', (ev) => {
        state.manifoldSearch = ev.target.value;
        renderWorkspaceOnly();
      });
      searchInput.addEventListener('keydown', (ev) => {
        if (ev.key === 'Enter' && searchMatches.size > 0) {
          const comp = compByID.get(Array.from(searchMatches)[0]);
          if (comp) {
            state.manifoldFilterOpen = false;
            state.manifoldSelectedComponent = comp.id;
            state.manifoldIsolated = comp.id;
            openManifoldComponentInspector(comp);
          }
        }
      });
      pop.appendChild(searchInput);

      const sliceWrap = createEl(doc, 'div', 'dm-mf-popover-chips');
      const allBtn = createEl(doc, 'button', 'dm-pill-btn' + (!layerSlice ? ' dm-pill-btn--active' : ''), `All (${mf.components.filter((c) => c.present_at_rev).length})`);
      allBtn.type = 'button';
      allBtn.setAttribute('data-layer-slice', 'all');
      allBtn.addEventListener('click', () => { state.manifoldLayerSlice = ''; renderWorkspaceOnly(); });
      sliceWrap.appendChild(allBtn);
      for (const st of STRATA_META) {
        if (!presentLayers.has(st.id)) continue;
        const count = mf.components.filter((c) => c.layer === st.id && c.present_at_rev).length;
        const sBtn = createEl(doc, 'button', 'dm-pill-btn' + (layerSlice === st.id ? ' dm-pill-btn--active' : ''), `${formatFieldLabel(st.id)} (${count})`);
        sBtn.type = 'button';
        sBtn.setAttribute('data-layer-slice', st.id);
        sBtn.addEventListener('click', () => {
          state.manifoldLayerSlice = state.manifoldLayerSlice === st.id ? '' : st.id;
          renderWorkspaceOnly();
        });
        sliceWrap.appendChild(sBtn);
      }
      pop.appendChild(sliceWrap);

      const popFooter = createEl(doc, 'div', 'dm-mf-popover-actions');
      const dirBtn = createEl(doc, 'button', 'dm-btn' + (state.manifoldDirectoryOpen ? ' dm-btn--active' : ''), `Directory (${mf.components.length})`);
      dirBtn.type = 'button';
      dirBtn.setAttribute('data-action', 'manifold-directory-toggle');
      dirBtn.addEventListener('click', () => {
        state.manifoldDirectoryOpen = !state.manifoldDirectoryOpen;
        state.manifoldFilterOpen = false;
        renderWorkspaceOnly();
      });
      popFooter.appendChild(dirBtn);

      const edgesBtn = createEl(doc, 'button', 'dm-btn' + (state.manifoldShowAllEdges ? ' dm-btn--active' : ''), state.manifoldShowAllEdges ? 'All Links' : 'Focused Links');
      edgesBtn.type = 'button';
      edgesBtn.setAttribute('data-action', 'manifold-edges-toggle');
      edgesBtn.addEventListener('click', () => {
        state.manifoldShowAllEdges = !state.manifoldShowAllEdges;
        renderWorkspaceOnly();
      });
      popFooter.appendChild(edgesBtn);
      pop.appendChild(popFooter);

      stage.appendChild(pop);
    }


    if (state.manifoldDirectoryOpen) {
      const dirPanel = createEl(doc, 'div', 'dm-manifold-directory');
      dirPanel.setAttribute('data-manifold-directory', 'true');
      const dirHead = createEl(doc, 'div', 'dm-drawer-head');
      dirHead.appendChild(createEl(doc, 'span', 'dm-panel-heading', `Directory (${mf.components.length})`));
      const closeDir = createEl(doc, 'button', 'dm-btn dm-btn--icon', '✕');
      closeDir.type = 'button';
      closeDir.addEventListener('click', () => { state.manifoldDirectoryOpen = false; renderWorkspaceOnly(); });
      dirHead.appendChild(closeDir);
      dirPanel.appendChild(dirHead);

      const dirList = createEl(doc, 'div', 'dm-manifold-directory-list');
      for (const st of STRATA_META) {
        const items = mf.components.filter((c) => c.layer === st.id && (!searchQuery || searchMatches.has(c.id)));
        if (items.length === 0) continue;
        dirList.appendChild(createEl(doc, 'div', 'dm-panel-heading', `${st.num} ${st.label} (${items.length})`));
        for (const c of items) {
          const row = createEl(doc, 'button', 'dm-manifold-dir-item' + (state.manifoldSelectedComponent === c.id ? ' dm-manifold-dir-item--active' : ''));
          row.type = 'button';
          row.appendChild(createEl(doc, 'span', 'dm-mono-id', c.id));
          row.appendChild(createEl(doc, 'span', 'dm-mono-id', `${c.file_count}f`));
          row.addEventListener('click', () => {
            state.manifoldDirectoryOpen = false;
            state.manifoldSelectedComponent = c.id;
            openManifoldComponentInspector(c);
          });
          dirList.appendChild(row);
        }
      }
      dirPanel.appendChild(dirList);
      stage.appendChild(dirPanel);
    }




    const floatBottom = createEl(doc, 'div', 'dm-mf-float-bottom');
    const floatBL = createEl(doc, 'div', 'dm-mf-float-bl');
    const presentCount = mf.components.filter((c) => c.present_at_rev).length;
    const edgeCount = Array.isArray(mf.edges) ? mf.edges.length : 0;
    const cov = mf.extraction_coverage || null;
    const covNote = cov && cov.edge_status && cov.edge_status !== 'recorded'
      ? (cov.disclosure || `0 recorded links (${cov.edge_status})`)
      : `${edgeCount} ${edgeCount === 1 ? 'link' : 'links'}`;
    const summaryPill = createEl(doc, 'div', 'dm-mf-caption-pill');
    summaryPill.setAttribute('data-extraction-status', (cov && cov.edge_status) || (edgeCount > 0 ? 'recorded' : 'none_recorded'));
    summaryPill.appendChild(createEl(doc, 'span', '', `${presentCount} components · ${covNote}`));
    const winInfo = mf.window || { observed_revisions: revs.length, total_revisions: revs.length };
    if (winInfo.bounded) {
      const obsFmt = Number(winInfo.observed_revisions || revs.length).toLocaleString();
      const totFmt = Number(winInfo.total_revisions || revs.length).toLocaleString();
      summaryPill.appendChild(createEl(doc, 'span', 'dm-mf-caption-sep', '·'));
      summaryPill.appendChild(createEl(doc, 'span', 'dm-mf-caption-muted', `Observed ${obsFmt} of ${totFmt} accepted commits (bounded sample)`));
    }
    floatBL.appendChild(summaryPill);

    if (signals.length > 0) {
      const hasHigh = signals.some((s) => s.severity === 'high');
      const sigBtn = createEl(doc, 'button', 'dm-mf-signal-btn' + (hasHigh ? ' dm-mf-signal-btn--high' : '') + (state.manifoldSignalsOpen ? ' dm-mf-signal-btn--open' : ''), `${signals.length} ${signals.length === 1 ? 'signal' : 'signals'}`);
      sigBtn.type = 'button';
      sigBtn.setAttribute('data-action', 'manifold-signals-toggle');
      sigBtn.addEventListener('click', () => {
        state.manifoldSignalsOpen = !state.manifoldSignalsOpen;
        state.manifoldFilterOpen = false;
        state.manifoldTimelineOpen = false;
        renderWorkspaceOnly();
      });
      floatBL.appendChild(sigBtn);
    }
    floatBottom.appendChild(floatBL);


    if (state.manifoldSignalsOpen && signals.length > 0) {
      const sigPop = createEl(doc, 'div', 'dm-mf-popover dm-mf-popover--bl');
      sigPop.setAttribute('data-manifold-signals-popover', 'true');
      const sh = createEl(doc, 'div', 'dm-card-head');
      sh.appendChild(createEl(doc, 'span', 'dm-panel-heading', `Measured Engineering Signals (${signals.length})`));
      const closeSig = createEl(doc, 'button', 'dm-btn dm-btn--subtle dm-btn--icon', '✕');
      closeSig.type = 'button';
      closeSig.addEventListener('click', () => { state.manifoldSignalsOpen = false; renderWorkspaceOnly(); });
      sh.appendChild(closeSig);
      sigPop.appendChild(sh);
      for (const s of signals.slice(0, 12)) {
        const item = createEl(doc, 'button', 'dm-record-item dm-mf-signal-item');
        item.type = 'button';
        item.setAttribute('data-signal-kind', s.kind || '');
        const head = createEl(doc, 'div', 'dm-event-head');
        head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + (s.severity === 'high' ? 'rose' : (s.severity === 'medium' ? 'amber' : 'neutral')), String(s.kind || 'signal').replace(/_/g, ' ')));
        item.appendChild(head);
        item.appendChild(createEl(doc, 'div', 'dm-agent-name', s.title));
        if (s.explanation) item.appendChild(createEl(doc, 'div', 'dm-agent-task', truncateText(s.explanation, 120)));
        item.addEventListener('click', () => {
          state.manifoldSignalsOpen = false;
          const firstCompId = Array.isArray(s.component_ids) && s.component_ids[0];
          const comp = firstCompId ? compByID.get(firstCompId) : null;
          if (comp) {
            state.manifoldSelectedComponent = comp.id;
            openManifoldComponentInspector(comp);
          } else {
            openInspector('signal', s.title, s);
          }
        });
        sigPop.appendChild(item);
      }
      stage.appendChild(sigPop);
    }




    const floatBR = createEl(doc, 'div', 'dm-mf-float-br');
    if (activeRev) {
      const revPill = createEl(doc, 'button', 'dm-mf-rev-float' + (state.manifoldTimelineOpen ? ' dm-mf-rev-float--open' : ''));
      revPill.type = 'button';
      revPill.setAttribute('data-action', 'manifold-timeline-toggle');
      revPill.title = `${activeRev.short_sha}: ${activeRev.subject || ''} (click to scrub revisions)`;
      revPill.appendChild(createEl(doc, 'span', 'dm-mono-id', isAtHead ? 'HEAD' : `Rev ${activeRevIdx + 1}/${revs.length}`));
      revPill.appendChild(createEl(doc, 'span', 'dm-mf-caption-sep', '·'));
      revPill.appendChild(createEl(doc, 'span', 'dm-mono-id', activeRev.short_sha || activeRev.sha.slice(0, 7)));
      appendGovernanceReportBadge(revPill, activeGov);
      revPill.addEventListener('click', () => {
        state.manifoldTimelineOpen = !state.manifoldTimelineOpen;
        state.manifoldFilterOpen = false;
        state.manifoldSignalsOpen = false;
        renderWorkspaceOnly();
      });
      floatBR.appendChild(revPill);
    }

    const showCam = state.manifoldView === 'network' || state.manifoldView === 'strata';
    const camPill = createEl(doc, 'div', 'dm-hud-pill');
    const zoomOutBtn = createEl(doc, 'button', 'dm-hud-btn', '−');
    zoomOutBtn.type = 'button';
    zoomOutBtn.setAttribute('aria-label', 'Zoom out manifold');
    const zoomReadout = createEl(doc, 'span', 'dm-zoom-readout', Math.round(state.manifoldCamZoom * 100) + '%');
    const zoomInBtn = createEl(doc, 'button', 'dm-hud-btn', '+');
    zoomInBtn.type = 'button';
    zoomInBtn.setAttribute('aria-label', 'Zoom in manifold');
    const fitBtn = createEl(doc, 'button', 'dm-hud-btn', 'Fit');
    fitBtn.type = 'button';
    fitBtn.setAttribute('aria-label', 'Fit manifold to viewport');
    if (showCam) {
      camPill.appendChild(zoomOutBtn);
      camPill.appendChild(zoomReadout);
      camPill.appendChild(zoomInBtn);
      camPill.appendChild(fitBtn);
      floatBR.appendChild(camPill);
    }
    floatBottom.appendChild(floatBR);
    stage.appendChild(floatBottom);


    if (state.manifoldTimelineOpen && revs.length > 0) {
      const tlPop = createEl(doc, 'div', 'dm-mf-popover dm-mf-popover--br');
      tlPop.setAttribute('data-manifold-timeline-popover', 'true');
      if (activeRev) {
        tlPop.appendChild(createEl(doc, 'div', 'dm-agent-name', truncateText((activeRev.pr_number ? `#${activeRev.pr_number} · ` : '') + (activeRev.subject || activeRev.short_sha), 60)));
        tlPop.appendChild(createEl(doc, 'div', 'dm-agent-task', `${activeRev.short_sha} · ${activeRev.author || ''} · +${revisionMetric(activeRev.insertions)} / -${revisionMetric(activeRev.deletions)}`));
      }
      const scrubRow = createEl(doc, 'div', 'dm-mf-popover-actions');
      const prevBtn = createEl(doc, 'button', 'dm-btn dm-btn--icon', '←');
      prevBtn.type = 'button';
      prevBtn.disabled = activeRevIdx <= 0;
      prevBtn.addEventListener('click', () => { if (activeRevIdx > 0) setManifoldRev(revs[activeRevIdx - 1].sha); });
      scrubRow.appendChild(prevBtn);

      const slider = createEl(doc, 'input', 'dm-scrubber-range dm-manifold-scrubber');
      slider.type = 'range';
      slider.min = '0';
      slider.max = String(Math.max(0, revs.length - 1));
      slider.value = String(activeRevIdx);
      slider.setAttribute('aria-label', 'Scrub accepted HEAD revisions');
      slider.addEventListener('change', (ev) => {
        const idx = Math.max(0, Math.min(revs.length - 1, Number(ev.target.value) || 0));
        if (revs[idx]) setManifoldRev(revs[idx].sha);
      });
      scrubRow.appendChild(slider);

      const nextBtn = createEl(doc, 'button', 'dm-btn dm-btn--icon', '→');
      nextBtn.type = 'button';
      nextBtn.disabled = activeRevIdx >= revs.length - 1;
      nextBtn.addEventListener('click', () => { if (activeRevIdx < revs.length - 1) setManifoldRev(revs[activeRevIdx + 1].sha); });
      scrubRow.appendChild(nextBtn);

      const headBtn = createEl(doc, 'button', 'dm-btn' + (isAtHead ? ' dm-btn--active' : ''), 'HEAD');
      headBtn.type = 'button';
      headBtn.addEventListener('click', () => { if (revs.length > 0) setManifoldRev(revs[revs.length - 1].sha); });
      scrubRow.appendChild(headBtn);
      tlPop.appendChild(scrubRow);

      if (state.manifoldCompareMode && revs.length >= 2) {
        const cmpSelect = createEl(doc, 'select', 'dm-manifold-cmp-select');
        cmpSelect.setAttribute('aria-label', 'Select compare baseline revision');
        for (const r of revs) {
          const opt = createEl(doc, 'option', '', `R1: ${r.short_sha} · ${truncateText(r.subject, 30)}`);
          opt.value = r.sha;
          if (r.sha === state.manifoldCompareRev) opt.selected = true;
          cmpSelect.appendChild(opt);
        }
        cmpSelect.addEventListener('change', (ev) => {
          state.manifoldCompareRev = ev.target.value;
          refreshManifold({ silent: true });
        });
        tlPop.appendChild(cmpSelect);
      }

      if (winInfo.next_cursor) {
        const olderBtn = createEl(doc, 'button', 'dm-btn', 'Load older commits');
        olderBtn.type = 'button';
        olderBtn.setAttribute('data-action', 'manifold-load-older');
        olderBtn.addEventListener('click', () => {
          state.manifoldCursor = winInfo.next_cursor;
          state.manifoldRev = '';
          refreshManifold();
        });
        tlPop.appendChild(olderBtn);
      }
      stage.appendChild(tlPop);
    }


    const mfCtx = {
      revs,
      activeRevIdx,
      activeRev,
      collision,
      compare,
      observedByComp,
      potentialByComp,
      empiricalByComp,
      compareAdded,
      compareReshaped,
      compareRemoved,
      compareBedrock,
      compByID,
      layerSlice,
      searchQuery,
      searchMatches,
      isolatedId,
      relatedSet,
      upstreamSet,
      downstreamSet,
    };


    let boundViewport = null;
    let boundVbW = 1200;
    let boundVbH = 720;
    let dragMoved = false;
    const applyManifoldTransform = () => {
      if (boundViewport) {
        boundViewport.setAttribute('transform', `translate(${state.manifoldCamPanX.toFixed(1)}, ${state.manifoldCamPanY.toFixed(1)}) scale(${state.manifoldCamZoom.toFixed(3)})`);
      }
      zoomReadout.textContent = Math.round(state.manifoldCamZoom * 100) + '%';
    };
    const camHooks = {
      bind(vp, vbW, vbH) {
        boundViewport = vp;
        boundVbW = vbW;
        boundVbH = vbH;
      },
      wasDragged() {
        return dragMoved;
      },
    };

    if (showCam) {
      zoomInBtn.addEventListener('click', () => {
        state.manifoldCamZoom = Math.min(2.8, Number((state.manifoldCamZoom + 0.2).toFixed(2)));
        applyManifoldTransform();
      });
      zoomOutBtn.addEventListener('click', () => {
        state.manifoldCamZoom = Math.max(0.5, Number((state.manifoldCamZoom - 0.2).toFixed(2)));
        applyManifoldTransform();
      });
      fitBtn.addEventListener('click', () => {
        resetManifoldCamera();
        applyManifoldTransform();
      });
      let dragging = false;
      let startX = 0; let startY = 0; let origPanX = 0; let origPanY = 0;
      stage.addEventListener('mousedown', (ev) => {
        if (ev.button !== 0) return;
        const tgt = ev.target;
        if (tgt && tgt.tagName && ['BUTTON', 'INPUT', 'SELECT', 'OPTION'].includes(String(tgt.tagName).toUpperCase())) return;
        dragging = true;
        dragMoved = false;
        startX = ev.clientX || 0;
        startY = ev.clientY || 0;
        origPanX = state.manifoldCamPanX;
        origPanY = state.manifoldCamPanY;
        stage.className = 'dm-manifold-stage dm-manifold-stage--panning';
      });
      stage.addEventListener('mousemove', (ev) => {
        if (!dragging) return;
        const dx = (ev.clientX || 0) - startX;
        const dy = (ev.clientY || 0) - startY;
        if (Math.abs(dx) > 3 || Math.abs(dy) > 3) dragMoved = true;
        state.manifoldCamPanX = origPanX + dx * (boundVbW / 1200);
        state.manifoldCamPanY = origPanY + dy * (boundVbH / 760);
        applyManifoldTransform();
      });
      const endDrag = () => {
        if (!dragging) return;
        dragging = false;
        stage.className = 'dm-manifold-stage';
      };
      stage.addEventListener('mouseup', endDrag);
      stage.addEventListener('mouseleave', endDrag);
      stage.addEventListener('wheel', (ev) => {
        if (typeof ev.preventDefault === 'function') ev.preventDefault();
        const delta = (ev.deltaY || 0) > 0 ? -0.12 : 0.12;
        state.manifoldCamZoom = Math.max(0.5, Math.min(2.8, Number((state.manifoldCamZoom + delta).toFixed(2))));
        applyManifoldTransform();
      }, { passive: false });
    }


    if (state.manifoldView === 'matrix') {
      const matEl = renderManifoldMatrix(mf, graph, layerSlice, searchQuery, searchMatches);
      matEl.setAttribute('data-manifold-matrix', 'true');
      stage.appendChild(matEl);
      shell.appendChild(stage);
      workspaceNode.appendChild(shell);
      return;
    }
    if (state.manifoldView === 'territory') {
      renderManifoldTerritoryView(stage, mf, mfCtx);
      shell.appendChild(stage);
      workspaceNode.appendChild(shell);
      return;
    }
    if (state.manifoldView === 'lineage') {
      const linEl = renderManifoldLineage(mf, revs, layerSlice, searchQuery, searchMatches);
      linEl.setAttribute('data-manifold-lineage', 'true');
      stage.appendChild(linEl);
      shell.appendChild(stage);
      workspaceNode.appendChild(shell);
      return;
    }
    if (state.manifoldView === 'network' && !useAnchoredNetwork) {
      mfCtx.graph = graph;
      stage.appendChild(renderManifoldNetworkSVG(mf, mfCtx, camHooks));
      shell.appendChild(stage);
      workspaceNode.appendChild(shell);
      return;
    }
    if (network && viewComponents.length === 0) {
      stage.appendChild(renderEmpty('No Network components in this scope', 'Change the component filters to show the recorded dependencies.'));
      shell.appendChild(stage);
      workspaceNode.appendChild(shell);
      return;
    }


    const leftGutterX = -152;
    let minX = leftGutterX;
    let maxX = showingNetwork ? 720 : 1580;
    let minY = 20;
    let maxY = showingNetwork ? 300 : 640;
    const strataBounds = new Map();
    for (const c of viewComponents) {
      const x1 = Number(c.x || 0);
      const y1 = Number(c.y || 0);
      const x2 = x1 + Number(c.w || 200);
      const y2 = y1 + Number(c.h || 88);
      if (x2 + 28 > maxX) maxX = x2 + 28;
      if (y2 + 34 > maxY) maxY = y2 + 34;
      const b = strataBounds.get(c.layer) || { minY: y1, maxY: y2, total: 0, present: 0, mutated: 0 };
      if (y1 < b.minY) b.minY = y1;
      if (y2 > b.maxY) b.maxY = y2;
      b.total += 1;
      if (c.present_at_rev !== false) b.present += 1;
      if (observedByComp.has(c.id)) b.mutated += 1;
      strataBounds.set(c.layer, b);
    }

    const vbX = minX - 24;
    const vbY = minY - 64;
    const vbW = (maxX - minX) + 48;
    const vbH = (maxY - minY) + 128;

    const svg = createSvg(doc, 'svg', {
      class: 'dm-manifold-svg',
      viewBox: `${vbX} ${vbY} ${vbW} ${vbH}`,
      preserveAspectRatio: 'xMidYMid meet',
      role: 'group',
      'aria-label': `System Manifold ${useAnchoredNetwork ? 'Network' : 'Strata'} for ${mf.repository}`,
    });
    if (showingNetwork) svg.setAttribute('data-network-detail', state.manifoldCamZoom < 0.8 ? 'overview' : 'full');

    const defs = createSvg(doc, 'defs');
    const makeMarker = (id, className) => {
      const m = createSvg(doc, 'marker', {
        id,
        viewBox: '0 0 10 10',
        refX: '8',
        refY: '5',
        markerWidth: '6',
        markerHeight: '6',
        orient: 'auto-start-reverse',
      });
      m.appendChild(createSvg(doc, 'path', { d: 'M 1 2 L 9 5 L 1 8 z', class: className }));
      defs.appendChild(m);
    };
    makeMarker('dm-mk-recorded', 'dm-mk-fill-recorded');
    makeMarker('dm-mk-focus', 'dm-mk-fill-focus');
    makeMarker('dm-mk-potential', 'dm-mk-fill-potential');
    makeMarker('dm-mk-empirical', 'dm-mk-fill-empirical');
    svg.appendChild(defs);

    const viewport = createSvg(doc, 'g', {
      class: 'dm-manifold-viewport',
      transform: `translate(${state.manifoldCamPanX.toFixed(1)}, ${state.manifoldCamPanY.toFixed(1)}) scale(${state.manifoldCamZoom.toFixed(3)})`,
    });
    svg.appendChild(viewport);
    camHooks.bind(viewport, vbW, vbH);
    stage.setAttribute('role', 'region');
    stage.setAttribute('aria-label', 'Graph viewport. Use arrow keys to pan.');
    stage.setAttribute('tabindex', '0');
    stage.addEventListener('keydown', (event) => {
      if (event.target !== stage) return;
      const delta = { ArrowLeft: [1, 0], ArrowRight: [-1, 0], ArrowUp: [0, 1], ArrowDown: [0, -1] }[event.key];
      if (!delta) return;
      if (typeof event.preventDefault === 'function') event.preventDefault();
      state.manifoldCamPanX += delta[0] * vbW / 24;
      state.manifoldCamPanY += delta[1] * vbH / 24;
      applyManifoldTransform();
      if (useAnchoredNetwork) svg.setAttribute('data-network-detail', state.manifoldCamZoom < 0.8 ? 'overview' : 'full');
    });


    const strataLayer = createSvg(doc, 'g', { class: 'dm-mf-strata-layer' });
    for (const st of STRATA_META) {
      const b = strataBounds.get(st.id);
      if (!b) continue;
      const planeY = b.minY - 7;
      const planeH = (b.maxY - b.minY) + 14;
      const isStratumDimmed = Boolean(layerSlice) && layerSlice !== st.id;
      const g = createSvg(doc, 'g', {
        class: 'dm-mf-stratum' + (b.mutated > 0 ? ' dm-mf-stratum--active' : '') + (isStratumDimmed ? ' dm-mf-stratum--dimmed' : '') + (layerSlice === st.id ? ' dm-mf-stratum--sliced' : ''),
        'data-stratum': st.id,
      });
      g.appendChild(createSvg(doc, 'rect', {
        x: leftGutterX,
        y: planeY,
        width: (maxX - leftGutterX) - 10,
        height: planeH,
        rx: 8,
        class: 'dm-mf-stratum-plane',
      }));

      g.appendChild(createSvg(doc, 'line', {
        x1: 32,
        y1: planeY + 8,
        x2: 32,
        y2: planeY + planeH - 8,
        class: 'dm-mf-stratum-divider',
      }));

      g.appendChild(createSvg(doc, 'text', { x: leftGutterX + 14, y: planeY + 24, class: 'dm-mf-stratum-num' }, st.num));
      g.appendChild(createSvg(doc, 'text', { x: leftGutterX + 36, y: planeY + 24, class: 'dm-mf-stratum-label' }, st.label));
      g.appendChild(createSvg(doc, 'text', { x: leftGutterX + 14, y: planeY + 42, class: 'dm-mf-stratum-meta' }, `${b.present} ${b.present === 1 ? 'unit' : 'units'}${b.mutated > 0 ? ' · ' + b.mutated + ' Δ' : ''}`));
      if (planeH >= 74) {
        g.appendChild(createSvg(doc, 'text', { x: leftGutterX + 14, y: planeY + 58, class: 'dm-mf-stratum-desc' }, st.desc));
      }
      strataLayer.appendChild(g);
    }
    viewport.appendChild(strataLayer);


    function routeEdgePath(fromComp, toComp) {
      const fx = Number(fromComp.centroid_x || (fromComp.x + fromComp.w / 2));
      const fy = Number(fromComp.centroid_y || (fromComp.y + fromComp.h / 2));
      const tx = Number(toComp.centroid_x || (toComp.x + toComp.w / 2));
      const ty = Number(toComp.centroid_y || (toComp.y + toComp.h / 2));
      const sameRow = Math.abs(fy - ty) < 42;
      if (sameRow) {
        const yEdge = Math.min(fromComp.y, toComp.y);
        const span = Math.abs(tx - fx);
        const lift = Math.min(34, 14 + span * 0.045);
        return `M ${fx.toFixed(1)} ${yEdge.toFixed(1)} Q ${((fx + tx) / 2).toFixed(1)} ${(yEdge - lift).toFixed(1)} ${tx.toFixed(1)} ${yEdge.toFixed(1)}`;
      }
      const goingDown = ty > fy;
      const y1 = goingDown ? (fromComp.y + fromComp.h) : fromComp.y;
      const y2 = goingDown ? toComp.y : (toComp.y + toComp.h);
      const midY = (y1 + y2) / 2;
      return `M ${fx.toFixed(1)} ${y1.toFixed(1)} C ${fx.toFixed(1)} ${midY.toFixed(1)}, ${tx.toFixed(1)} ${midY.toFixed(1)}, ${tx.toFixed(1)} ${y2.toFixed(1)}`;
    }


    const edgesLayer = createSvg(doc, 'g', { class: 'dm-mf-edges-layer' });
    const scopedEdges = graph.edges.filter((edge) => {
      if (!viewByID.has(edge.from) || !viewByID.has(edge.to)) return false;
      if (layerSlice && (compByID.get(edge.from).layer !== layerSlice || compByID.get(edge.to).layer !== layerSlice)) return false;
      if (isolatedId) return edge.from === isolatedId || edge.to === isolatedId;
      if (searchQuery && !searchMatches.has(edge.from) && !searchMatches.has(edge.to)) return false;
      return state.manifoldShowAllEdges || !focusTarget || edge.from === focusTarget || edge.to === focusTarget;
    });
    const displayEdges = state.manifoldShowAllEdges ? sortedManifoldEdges(scopedEdges).slice(0, 140) : manifoldSpine(scopedEdges, 42);
    const layoutDisclosure = showingNetwork
      ? `Showing ${viewComponents.length} of ${network.scopedCount} scoped components · Layout pinned to ${String(mf.network_layout_revision).slice(0, 12)} · `
      : '';
    const disclosure = graph.available
      ? `Showing ${displayEdges.length} of ${graph.edges.length} recorded edges with loaded endpoints · `
      : '';
    shell.appendChild(createEl(doc, 'div', 'dm-manifold-edge-summary',
      layoutDisclosure + disclosure + relationshipCoverageLabel(mf, graph) +
      (graph.unresolved ? ` · ${graph.unresolved} edges with unavailable endpoints` : '')));

    for (const e of displayEdges) {
      const fromC = viewByID.get(e.from);
      const toC = viewByID.get(e.to);
      if (!fromC || !toC) continue;
      const isDirectFocus = focusTarget && (e.from === focusTarget || e.to === focusTarget);
      const isDimmed = Boolean(isolatedId) && !isDirectFocus;
      const cls = [
        'dm-mf-edge',
        'dm-mf-edge--recorded',
        isDirectFocus ? 'dm-mf-edge--focused' : '',
        isDimmed ? 'dm-mf-edge--dimmed' : '',
      ].filter(Boolean).join(' ');
      const p = createSvg(doc, 'path', {
        d: routeEdgePath(fromC, toC),
        class: cls,
        'data-edge-layer': 'recorded',
        'data-edge-kind': e.kind || 'relationship',
        'data-relationship-from': e.from,
        'data-relationship-to': e.to,
        role: 'button',
        tabindex: '0',
        'aria-label': `${e.from} to ${e.to}, recorded ${e.kind || 'relationship'}`,
        'marker-end': isDirectFocus ? 'url(#dm-mk-focus)' : 'url(#dm-mk-recorded)',
      });
      p.appendChild(createSvg(doc, 'title', {}, `Layer 2 Recorded (${e.kind || 'relationship'}): ${e.from} → ${e.to}`));
      p.addEventListener('click', () => { if (!dragMoved) openManifoldRelationship([e], mf, graph); });
      p.addEventListener('keydown', (event) => {
        if (event.key === 'Enter' || event.key === ' ') {
          event.preventDefault();
          openManifoldRelationship([e], mf, graph);
        }
      });
      edgesLayer.appendChild(p);
    }


    if (state.manifoldShowPotential && Array.isArray(collision.potential_ramifications)) {
      const drawnPot = new Set();
      for (const pr of collision.potential_ramifications) {
        const pathArr = Array.isArray(pr.path) ? pr.path : [];
        for (let i = 0; i < pathArr.length - 1; i++) {
          const a = pathArr[i];
          const b = pathArr[i + 1];
          const k = `${a}->${b}`;
          if (drawnPot.has(k)) continue;
          drawnPot.add(k);
          const ca = viewByID.get(a);
          const cb = viewByID.get(b);
          if (!ca || !cb) continue;
          const isDimmed = Boolean(isolatedId) && !relatedSet.has(a) && !relatedSet.has(b);
          const p = createSvg(doc, 'path', {
            d: routeEdgePath(ca, cb),
            class: 'dm-mf-edge dm-mf-edge--potential' + (isDimmed ? ' dm-mf-edge--dimmed' : ''),
            'data-edge-layer': 'potential',
            'data-depth': String(pr.depth || 1),
            'marker-end': 'url(#dm-mk-potential)',
          });
          const hasUnproven = Array.isArray(pr.corroborating_subsequent_touches) && pr.corroborating_subsequent_touches.length > 0;
          p.appendChild(createSvg(doc, 'title', {}, `Layer 3 Potential (static dependency propagation, depth ${pr.depth || 1}): ${a} → ${b}${hasUnproven ? ' · includes unproven subsequent touch (not causal proof)' : ''}`));
          edgesLayer.appendChild(p);
        }
      }
    }


    if (Array.isArray(collision.empirically_established_consequences)) {
      const drawnEmp = new Set();
      for (const ec of collision.empirically_established_consequences) {
        const k = `${ec.epicenter_id}->${ec.component_id}`;
        if (drawnEmp.has(k)) continue;
        drawnEmp.add(k);
        const ca = viewByID.get(ec.epicenter_id);
        const cb = viewByID.get(ec.component_id);
        if (!ca || !cb) continue;
        const isDimmed = Boolean(isolatedId) && !relatedSet.has(ec.epicenter_id) && !relatedSet.has(ec.component_id);
        const p = createSvg(doc, 'path', {
          d: routeEdgePath(ca, cb),
          class: 'dm-mf-edge dm-mf-edge--empirical' + (isDimmed ? ' dm-mf-edge--dimmed' : ''),
          'data-edge-layer': 'empirical',
          'data-witness-kind': ec.witness_kind || '',
          'marker-end': 'url(#dm-mk-empirical)',
        });
        p.appendChild(createSvg(doc, 'title', {}, `Layer 4 Empirically Witnessed (${ec.witness_kind}): ${ec.epicenter_id} → ${ec.component_id} · ${ec.witness_detail}`));
        p.addEventListener('click', (ev) => {
          if (typeof ev.stopPropagation === 'function') ev.stopPropagation();
          openManifoldCollisionInspector();
        });
        edgesLayer.appendChild(p);
      }
    }
    viewport.appendChild(edgesLayer);


    const compsLayer = createSvg(doc, 'g', { class: 'dm-mf-comps-layer' });
    for (const c of viewComponents) {
      const oc = observedByComp.get(c.id) || null;
      const pr = potentialByComp.get(c.id) || null;
      const empList = empiricalByComp.get(c.id) || [];
      const isSelected = state.manifoldSelectedComponent === c.id;
      const isIsoTarget = isolatedId === c.id;
      const isLayerDimmed = Boolean(layerSlice) && c.layer !== layerSlice;
      const isSearchDimmed = Boolean(searchQuery) && !searchMatches.has(c.id);
      const isDimmed = (Boolean(isolatedId) && !relatedSet.has(c.id)) || isLayerDimmed || isSearchDimmed;
      const isGhost = c.present_at_rev === false || c.status_at_rev === 'removed' || c.status_at_rev === 'ghost' || compareRemoved.has(c.id);
      const isRelocated = Boolean(c.identity_preserved && Array.isArray(c.relocated_from) && c.relocated_from.length > 0);
      const hasSemanticShift = Number(c.semantic_drift_score || 0) >= 0.35;
      const hasContractHit = Boolean(oc && Array.isArray(oc.contract_files_hit) && oc.contract_files_hit.length > 0);

      let stateClass = 'dm-mf-comp--unchanged';
      if (compare) {
        if (compareAdded.has(c.id)) stateClass = 'dm-mf-comp--born';
        else if (compareRemoved.has(c.id)) stateClass = 'dm-mf-comp--removed';
        else if (compareReshaped.has(c.id)) stateClass = 'dm-mf-comp--reshaped';
        else if (compareBedrock.has(c.id)) stateClass = 'dm-mf-comp--bedrock';
      } else if (oc || c.status_at_rev === 'epicenter' || c.status_at_rev === 'added') {
        stateClass = 'dm-mf-comp--epicenter';
      } else if (empList.length > 0 || c.status_at_rev === 'downstream_empirical') {
        stateClass = 'dm-mf-comp--empirical';
      } else if (pr || c.status_at_rev === 'downstream_potential') {
        stateClass = 'dm-mf-comp--potential';
      } else if (isGhost) {
        stateClass = 'dm-mf-comp--ghost';
      }

      const gCls = [
        'dm-mf-comp',
        stateClass,
        isSelected ? 'dm-mf-comp--selected' : '',
        isIsoTarget ? 'dm-mf-comp--isolated' : '',
        isDimmed ? 'dm-mf-comp--dimmed' : '',
        isRelocated ? 'dm-mf-comp--relocated' : '',
      ].filter(Boolean).join(' ');

      const g = createSvg(doc, 'g', {
        class: gCls,
        'data-component-id': c.id,
        'data-component-layer': c.layer,
        'data-component-status': compare ? (compareAdded.has(c.id) ? 'born' : compareRemoved.has(c.id) ? 'removed' : compareReshaped.has(c.id) ? 'reshaped' : 'bedrock') : (c.status_at_rev || 'unchanged'),
        role: 'button',
        tabindex: '0',
        'aria-label': `${c.id} (${c.layer}) · ${c.file_count} files, ${c.approx_lines} lines`,
      });

      const x = Number(c.x || 0);
      const y = Number(c.y || 0);
      const w = Number(c.w || 200);
      const h = Number(c.h || 88);

      const bodyClass = 'dm-mf-comp-rect';
      if (showingNetwork && (c.layer === 'governance' || c.layer === 'verification')) {
        const inset = c.layer === 'governance' ? 7 : 12;
        const points = [
          [x + inset, y], [x + w - inset, y], [x + w, y + inset],
          [x + w, y + h - inset], [x + w - inset, y + h], [x + inset, y + h],
          [x, y + h - inset], [x, y + inset],
        ].map((point) => point.join(',')).join(' ');
        g.appendChild(createSvg(doc, 'polygon', { points, class: bodyClass }));
      } else {
        const rx = showingNetwork && c.layer === 'data' ? 18 : 7;
        g.appendChild(createSvg(doc, 'rect', { x, y, width: w, height: h, rx, class: bodyClass }));
      }


      const massNorm = Math.min(1, Math.max(0.22, Number(c.mass || 1) / 35));
      g.appendChild(createSvg(doc, 'rect', {
        x: x + 1,
        y: y + 6,
        width: 3,
        height: Math.max(18, (h - 12) * massNorm),
        rx: 1.5,
        class: 'dm-mf-comp-accent',
      }));


      const maxTitleChars = showingNetwork ? Math.floor((w - 24) / 6.8) : Math.max(12, Math.floor((w - 82) / 8.6));
      const shortTitle = shortenComponentLabel(c.label || c.id, maxTitleChars);
      g.appendChild(createSvg(doc, 'text', {
        x: x + 12,
        y: y + 23,
        class: 'dm-mf-comp-title',
      }, shortTitle));

      let rightBadge = '';
      let rightBadgeCls = 'dm-mf-badge-neutral';
      if (compare) {
        if (compareAdded.has(c.id)) { rightBadge = 'BORN'; rightBadgeCls = 'dm-mf-badge-emerald'; }
        else if (compareRemoved.has(c.id)) { rightBadge = 'REMOVED'; rightBadgeCls = 'dm-mf-badge-rose'; }
        else if (compareReshaped.has(c.id)) { rightBadge = 'RESHAPED'; rightBadgeCls = 'dm-mf-badge-ink'; }
        else { rightBadge = 'BEDROCK'; rightBadgeCls = 'dm-mf-badge-muted'; }
      } else if (oc) {
        rightBadge = `+${revisionMetric(oc.insertions, formatCountShort)}/-${revisionMetric(oc.deletions, formatCountShort)}`;
        rightBadgeCls = 'dm-mf-badge-ink';
      } else if (empList.length > 0) {
        rightBadge = 'WITNESSED';
        rightBadgeCls = 'dm-mf-badge-emerald';
      } else if (pr) {
        rightBadge = `POT d${pr.depth || 1}`;
        rightBadgeCls = 'dm-mf-badge-amber';
      } else if (isGhost) {
        rightBadge = 'ABSENT';
        rightBadgeCls = 'dm-mf-badge-muted';
      } else if (c.language) {
        rightBadge = String(c.language).slice(0, 4).toUpperCase();
        rightBadgeCls = 'dm-mf-badge-muted';
      }

      if (rightBadge && !showingNetwork) {
        g.appendChild(createSvg(doc, 'text', {
          x: x + w - 10,
          y: y + 22,
          'text-anchor': 'end',
          class: 'dm-mf-comp-badge ' + rightBadgeCls,
        }, rightBadge));
      }


      const massText = isGhost
        ? 'Not present at revision'
        : `${c.file_count || 0}f · ${formatCountShort(c.approx_lines || 0)}L · ${c.transform_count || 0}Δ`;
      g.appendChild(createSvg(doc, 'text', {
        x: x + 12,
        y: y + 43,
        class: 'dm-mf-comp-meta',
      }, truncateText(massText, Math.max(18, Math.floor((w - 22) / 6.6)))));


      const prefix = componentParentPrefix(c.id, shortTitle);
      if (prefix && h >= 94) {
        g.appendChild(createSvg(doc, 'text', {
          x: x + 12,
          y: y + 59,
          class: 'dm-mf-comp-prefix',
        }, truncateText(prefix + '/', Math.max(18, Math.floor((w - 22) / 6.3)))));
      }


      const footTags = [];
      if (oc) {
        footTags.push(hasContractHit ? 'EPICENTER · CONTRACT' : 'EPICENTER');
      } else if (empList.length > 0) {
        footTags.push('✓ Witnessed');
      } else if (pr) {
        const hasCorrob = Array.isArray(pr.corroborating_subsequent_touches) && pr.corroborating_subsequent_touches.length > 0;
        footTags.push(hasCorrob ? '◌ Potential · unproven' : '◌ Potential');
      } else if (isIsoTarget) {
        footTags.push('SOLO FOCUS');
      } else if (isolatedId && upstreamSet.has(c.id)) {
        footTags.push('↑ UPSTREAM');
      } else if (isolatedId && downstreamSet.has(c.id)) {
        footTags.push('↓ DEPENDENT');
      }

      if (isRelocated) footTags.push('↦ relocated');
      if (hasSemanticShift) footTags.push(`Δ ${Math.round(c.semantic_drift_score * 100)}%`);
      if (footTags.length === 0 && Array.isArray(c.spec_citations) && c.spec_citations.length > 0) {
        footTags.push(`spec: ${c.spec_citations.length}`);
      }
      if (footTags.length === 0 && !isGhost) {
        const stab = Math.round(Number(c.stability_score || 0) * 100);
        footTags.push(stab >= 85 ? 'bedrock' : `stability ${stab}%`);
      }

      const footText = truncateText(footTags.join(' · '), Math.max(24, Math.floor((w - 18) / 5.8)));
      g.appendChild(createSvg(doc, 'text', {
        x: x + 12,
        y: y + h - 12,
        class: 'dm-mf-comp-foot ' + (empList.length > 0 ? 'dm-mf-badge-emerald' : pr ? 'dm-mf-badge-amber' : isRelocated || hasSemanticShift ? 'dm-mf-badge-sky' : ''),
      }, footText));

      g.appendChild(createSvg(doc, 'title', {}, `${c.id} [${c.layer}] · ${c.file_count} files, ${c.approx_lines} lines, ${c.transform_count} transforms${isRelocated ? ' (relocated from ' + c.relocated_from.join(', ') + ')' : ''}`));

      g.addEventListener('click', (ev) => {
        if (dragMoved) return;
        if (typeof ev.stopPropagation === 'function') ev.stopPropagation();
        openManifoldComponentInspector(compByID.get(c.id));
      });
      g.addEventListener('keydown', (event) => {
        if (event.key !== 'Enter' && event.key !== ' ') return;
        event.preventDefault();
        openManifoldComponentInspector(compByID.get(c.id));
        root.querySelector('[data-action="close-component-inspector"]')?.focus({ preventScroll: true });
      });
      g.addEventListener('dblclick', (ev) => {
        if (typeof ev.stopPropagation === 'function') ev.stopPropagation();
        setManifoldIsolate(c.id);
      });
      compsLayer.appendChild(g);
    }
    viewport.appendChild(compsLayer);

    stage.appendChild(svg);
    shell.appendChild(stage);
    workspaceNode.appendChild(shell);
  }




  function renderManifoldComponentInspectorBody(body, payload) {
    const comp = payload.component;
    const lin = payload.lineage;
    const mf = payload.manifold || state.manifoldData;
    const revisions = mf?.revisions || [];
    const selectedIndex = revisions.findIndex((revision) => revision.sha === mf?.selected_rev);
    const scopedRevisions = revisions.slice(0, selectedIndex + 1);
    const revisionIsInScope = (sha) => scopedRevisions.some((revision) => revision.sha === sha || revision.short_sha === sha);
    const isIso = state.manifoldIsolated === comp.id;
    if (mf?.selected_rev) {
      const revision = createEl(doc, 'div', 'dm-agent-task dm-mono-id', 'Accepted revision ' + mf.selected_rev.slice(0, 8));
      revision.title = mf.selected_rev;
      body.appendChild(revision);
    }


    const actRow = createEl(doc, 'div', 'dm-subbar-group');
    const isoBtn = createEl(doc, 'button', 'dm-btn' + (isIso ? ' dm-btn--active' : ''), isIso ? 'Exit Solo (Esc)' : 'Isolate in X-Ray (I)');
    isoBtn.type = 'button';
    isoBtn.setAttribute('data-action', 'inspector-isolate');
    isoBtn.addEventListener('click', () => setManifoldIsolate(comp.id));
    actRow.appendChild(isoBtn);

    if (mf && mf.collision) {
      const colBtn = createEl(doc, 'button', 'dm-btn', 'Inspect Revision Collision');
      colBtn.type = 'button';
      colBtn.addEventListener('click', () => openManifoldCollisionInspector());
      actRow.appendChild(colBtn);
    }
    body.appendChild(actRow);


    const roleText = (lin && lin.architectural_role) || `${formatFieldLabel(comp.layer)} stratum subsystem (${comp.language || 'multi-lang'}).`;
    body.appendChild(createEl(doc, 'div', 'dm-info-card-body', roleText));
    if (lin && lin.spec_summary) {
      const specCard = createEl(doc, 'div', 'dm-mf-callout');
      specCard.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Living Spec Grounding'));
      specCard.appendChild(createEl(doc, 'div', 'dm-info-card-body', lin.spec_summary));
      body.appendChild(specCard);
    }
    if (Array.isArray(comp.spec_citations) && comp.spec_citations.length > 0) {
      const citRow = createEl(doc, 'div', 'dm-pill-wrap');
      for (const s of comp.spec_citations) {
        citRow.appendChild(createEl(doc, 'span', 'dm-badge', s));
      }
      body.appendChild(citRow);
    }


    const kpi = createEl(doc, 'div', 'dm-kpi-row');
    kpi.style.marginBottom = '0';
    for (const m of [
      { lbl: 'Files', val: String(comp.file_count || 0) },
      { lbl: 'Approx Lines', val: formatCountShort(comp.approx_lines || 0) },
      { lbl: 'Transforms', val: Number.isFinite(lin?.total_transforms) ? String(lin.total_transforms) : 'Unavailable' },
      { lbl: 'Stability', val: Math.round(Number(comp.stability_score || 0) * 100) + '%' },
    ]) {
      const cell = createEl(doc, 'div', 'dm-kpi-cell');
      cell.appendChild(createEl(doc, 'div', 'dm-kpi-val', m.val));
      cell.appendChild(createEl(doc, 'div', 'dm-kpi-lbl', m.lbl));
      kpi.appendChild(cell);
    }
    body.appendChild(kpi);


    const kv = createEl(doc, 'div', 'dm-kv-grid');
    kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Stratum'));
    kv.appendChild(createEl(doc, 'div', 'dm-kv-val', `${comp.layer} · ${comp.language || 'mixed'}`));
    if (comp.birth_rev && revisionIsInScope(comp.birth_rev)) {
      kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Birth Rev'));
      const bBtn = createEl(doc, 'button', 'dm-link-inline dm-mono-id', comp.birth_rev.slice(0, 8));
      bBtn.type = 'button';
      bBtn.addEventListener('click', () => setManifoldRev(comp.birth_rev));
      kv.appendChild(bBtn);
    }
    const lastChange = lin?.key_revisions?.at(-1)?.sha || comp.last_changed_rev;
    if (lastChange && revisionIsInScope(lastChange)) {
      kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Last Changed'));
      const lBtn = createEl(doc, 'button', 'dm-link-inline dm-mono-id', lastChange.slice(0, 8));
      lBtn.type = 'button';
      lBtn.addEventListener('click', () => setManifoldRev(lastChange));
      kv.appendChild(lBtn);
    }
    if (Array.isArray(comp.relocated_from) && comp.relocated_from.length > 0) {
      kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Relocated From'));
      kv.appendChild(createEl(doc, 'div', 'dm-kv-val', comp.relocated_from.join(', ') + (comp.identity_preserved ? ' (identity preserved)' : '')));
    }
    kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Window semantic drift'));
    const observedShifts = (comp.semantic_shift_revisions || []).filter(revisionIsInScope);
    kv.appendChild(createEl(doc, 'div', 'dm-kv-val', `${Math.round(Number(comp.semantic_drift_score || 0) * 100)}%${observedShifts.length ? ' (' + observedShifts.map((s) => s.slice(0, 7)).join(', ') + ')' : ''}`));
    body.appendChild(kv);

    if (state.manifoldLineageRequest === manifoldLineageKey(comp.id, mf) && !lin) {
      body.appendChild(createEl(doc, 'div', 'dm-agent-task', 'Loading component lineage & transformation history…'));
    } else if (!lin && state.manifoldLineageError) {
      body.appendChild(createEl(doc, 'div', 'dm-agent-task', state.manifoldLineageError));
    }


    if (Array.isArray(mf?.components)) {
      const graph = manifoldRelationships(mf);
      for (const [label, endpoint] of [['Upstream Dependencies', 'from'], ['Downstream Dependents', 'to']]) {
        const edges = graph.edges.filter((edge) => edge[endpoint] === comp.id);
        if (!edges.length) continue;
        body.appendChild(createEl(doc, 'div', 'dm-panel-heading', `${label} (${edges.length})`));
        for (const edge of edges.slice(0, 12)) {
          const button = createEl(doc, 'button', 'dm-btn dm-manifold-relationship-link', `${edge.from} → ${edge.to} · ${formatFieldLabel(edge.kind || 'relationship')}`);
          button.type = 'button';
          button.addEventListener('click', () => openManifoldRelationship([edge], mf, graph));
          body.appendChild(button);
        }
      }
    }


    const keyRevs = (lin && Array.isArray(lin.key_revisions)) ? lin.key_revisions : [];
    if (keyRevs.length > 0) {
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Transformation Lineage (${keyRevs.length})`));
      for (const r of keyRevs.slice(0, 14)) {
        const item = createEl(doc, 'button', 'dm-record-item dm-manifold-relationship-link');
        item.type = 'button';
        item.setAttribute('data-lineage-rev', r.sha);
        const top = createEl(doc, 'div', 'dm-event-head');
        if (r.pr_number) top.appendChild(createEl(doc, 'span', 'dm-badge', '#' + r.pr_number));
        top.appendChild(createEl(doc, 'span', 'dm-mono-id', r.short_sha || r.sha.slice(0, 7)));
        top.appendChild(createEl(doc, 'span', 'dm-mono-id dm-delta-pos', '+' + revisionMetric(r.insertions)));
        top.appendChild(createEl(doc, 'span', 'dm-mono-id dm-delta-neg', '-' + revisionMetric(r.deletions)));
        const governance = governanceForManifoldRevision(r);
        appendGovernanceReportBadge(top, governance);
        item.appendChild(top);
        item.appendChild(createEl(doc, 'div', 'dm-agent-name', truncateText(r.subject || r.short_sha, 76)));
        if (governance && (governance.derived_intent || governance.original_intent)) {
          item.appendChild(createEl(doc, 'div', 'dm-agent-task', 'Intent: ' + truncateText(governance.derived_intent || governance.original_intent, 120)));
        }
        item.addEventListener('click', () => {
          setManifoldRev(r.sha);
        });
        body.appendChild(item);
      }
    }


    const origWaves = (lin && Array.isArray(lin.originated_waves)) ? lin.originated_waves : [];
    if (origWaves.length > 0) {
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Empirically Witnessed Outbound Waves (${origWaves.length})`));
      for (const w of origWaves.slice(0, 8)) {
        const item = createEl(doc, 'div', 'dm-record-item dm-record-item--empirical');
        item.appendChild(createEl(doc, 'div', 'dm-agent-name', `→ ${w.component_id} (${formatFieldLabel(w.witness_kind)})`));
        item.appendChild(createEl(doc, 'div', 'dm-agent-task', w.witness_detail || w.subsequent_subject));
        item.addEventListener('click', () => setManifoldRev(w.subsequent_sha));
        body.appendChild(item);
      }
    }
    const absWaves = (lin && Array.isArray(lin.absorbed_waves)) ? lin.absorbed_waves : [];
    if (absWaves.length > 0) {
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Empirically Witnessed Inbound Waves (${absWaves.length})`));
      for (const w of absWaves.slice(0, 8)) {
        const item = createEl(doc, 'div', 'dm-record-item dm-record-item--empirical');
        item.appendChild(createEl(doc, 'div', 'dm-agent-name', `← ${w.epicenter_id} (${formatFieldLabel(w.witness_kind)})`));
        item.appendChild(createEl(doc, 'div', 'dm-agent-task', w.witness_detail || w.subsequent_subject));
        item.addEventListener('click', () => setManifoldRev(w.subsequent_sha));
        body.appendChild(item);
      }
    }


    if (Array.isArray(comp.top_files) && comp.top_files.length > 0) {
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Representative Files (${comp.top_files.length})`));
      const fList = createEl(doc, 'div', 'dm-mono-list');
      for (const f of comp.top_files.slice(0, 8)) {
        fList.appendChild(createEl(doc, 'div', 'dm-mono-id', f));
      }
      body.appendChild(fList);
    }
  }

  function renderManifoldCollisionInspectorBody(body, mf) {
    const revs = Array.isArray(mf.revisions) ? mf.revisions : [];
    const activeRev = revs.find((r) => r.sha === mf.selected_rev) || revs[revs.length - 1] || null;
    const collision = mf.collision || {
      observed_changes: [],
      relocations: [],
      edges_added: [],
      edges_removed: [],
      recorded_relationships: [],
      potential_ramifications: [],
      empirically_established_consequences: [],
    };
    const compare = state.manifoldCompareMode && mf.compare ? mf.compare : null;

    if (activeRev) {
      const kv = createEl(doc, 'div', 'dm-kv-grid');
      kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Commit'));
      kv.appendChild(createEl(doc, 'div', 'dm-kv-val', `${activeRev.short_sha}${activeRev.pr_number ? ' · PR #' + activeRev.pr_number : ''}`));
      kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Author'));
      kv.appendChild(createAgeLabel(doc, 'div', 'dm-kv-val', activeRev.timestamp, `${activeRev.author || '-'} · `));
      kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Diff Volume'));
      kv.appendChild(createEl(doc, 'div', 'dm-kv-val', `${revisionFiles(activeRev)} · +${revisionMetric(activeRev.insertions)} / -${revisionMetric(activeRev.deletions)}`));
      const gs = governanceForManifoldRevision(activeRev);
      if (gs) {
        if (gs.derived_intent || gs.original_intent) {
          kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Merged Intent'));
          kv.appendChild(createEl(doc, 'div', 'dm-kv-val', gs.derived_intent || gs.original_intent));
        }
        for (const { label, detail } of recordedGovernanceResults(gs)) {
          kv.appendChild(createEl(doc, 'div', 'dm-kv-key', label));
          kv.appendChild(createEl(doc, 'div', 'dm-kv-val', detail));
        }
        kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Proof applicability'));
        kv.appendChild(createEl(doc, 'div', 'dm-kv-val', 'Unavailable for committed records'));
      } else {
        kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Governance Record'));
        kv.appendChild(createEl(doc, 'div', 'dm-kv-val', 'Not modified in this commit (stale/inherited governance omitted)'));
      }
      body.appendChild(kv);
    }


    if (compare) {
      const cmpBox = createEl(doc, 'div', 'dm-mf-callout');
      cmpBox.setAttribute('data-epistemic-section', 'compare');
      cmpBox.appendChild(createEl(doc, 'div', 'dm-panel-heading', `In-Place Revision Compare (${(compare.from_rev || '').slice(0, 7)} → ${(compare.to_rev || '').slice(0, 7)})`));
      cmpBox.appendChild(createEl(doc, 'div', 'dm-info-card-body', `${compare.revisions_between || 0} accepted revisions · +${(compare.added_components || []).length} born · ${(compare.reshaped_components || []).length} reshaped · -${(compare.removed_components || []).length} removed · ${(compare.unchanged_bedrock_components || []).length} bedrock · +${(compare.new_edges || []).length} / -${(compare.broken_edges || []).length} edges`));
      if (Array.isArray(compare.cumulative_intent_log) && compare.cumulative_intent_log.length > 0) {
        for (const il of compare.cumulative_intent_log.slice(0, 6)) {
          const row = createEl(doc, 'div', 'dm-record-item');
          row.appendChild(createEl(doc, 'div', 'dm-agent-name', `${il.pr_number ? '#' + il.pr_number + ' · ' : ''}${il.short_sha} · ${truncateText(il.subject, 54)}`));
          if (il.derived_intent) row.appendChild(createEl(doc, 'div', 'dm-agent-task', truncateText(il.derived_intent, 110)));
          row.addEventListener('click', () => setManifoldRev(il.sha));
          cmpBox.appendChild(row);
        }
      }
      body.appendChild(cmpBox);
    }


    const s1 = createEl(doc, 'div', 'dm-epistemic-section');
    s1.setAttribute('data-epistemic-layer', '1');
    s1.appendChild(createEl(doc, 'div', 'dm-panel-heading', `1. Observed Changes (${(collision.observed_changes || []).length})`));
    if ((collision.observed_changes || []).length === 0) {
      s1.appendChild(createEl(doc, 'div', 'dm-agent-task', 'No tracked architectural components mutated in this revision.'));
    } else {
      for (const oc of collision.observed_changes) {
        const item = createEl(doc, 'div', 'dm-record-item');
        const head = createEl(doc, 'div', 'dm-event-head');
        head.appendChild(createEl(doc, 'span', 'dm-agent-name', oc.component_id));
        head.appendChild(createEl(doc, 'span', 'dm-mono-id dm-delta-pos', '+' + revisionMetric(oc.insertions)));
        head.appendChild(createEl(doc, 'span', 'dm-mono-id dm-delta-neg', '-' + revisionMetric(oc.deletions)));
        item.appendChild(head);
        item.appendChild(createEl(doc, 'div', 'dm-agent-task', `${oc.layer} · ${revisionFiles(oc)}${oc.files_renamed ? ' · ' + oc.files_renamed + ' renamed' : ''}${Array.isArray(oc.contract_files_hit) && oc.contract_files_hit.length > 0 ? ' · CONTRACT: ' + oc.contract_files_hit.slice(0, 2).join(', ') : ''}`));
        item.addEventListener('click', () => {
          const target = (mf.components || []).find((c) => c.id === oc.component_id);
          if (target) openManifoldComponentInspector(target);
        });
        s1.appendChild(item);
      }
    }
    body.appendChild(s1);


    const s2 = createEl(doc, 'div', 'dm-epistemic-section');
    s2.setAttribute('data-epistemic-layer', '2');
    s2.appendChild(createEl(doc, 'div', 'dm-panel-heading', `2. Recorded Relationships (${(collision.recorded_relationships || []).length})`));
    if ((collision.recorded_relationships || []).length === 0) {
      s2.appendChild(createEl(doc, 'div', 'dm-agent-task', 'No verified static import, schema, contract, or spec links directly touch the epicenter.'));
    } else {
      for (const e of (collision.recorded_relationships || []).slice(0, 12)) {
        const item = createEl(doc, 'div', 'dm-record-item');
        item.appendChild(createEl(doc, 'div', 'dm-agent-name', `${e.from} → ${e.to}`));
        item.appendChild(createEl(doc, 'div', 'dm-agent-task', `Recorded ${e.kind || 'import'} · ${e.evidence_count || 1} refs`));
        s2.appendChild(item);
      }
    }
    body.appendChild(s2);


    const s3 = createEl(doc, 'div', 'dm-epistemic-section');
    s3.setAttribute('data-epistemic-layer', '3');
    s3.appendChild(createEl(doc, 'div', 'dm-panel-heading', `3. Potential Ramifications (${(collision.potential_ramifications || []).length})`));
    const s3Note = createEl(doc, 'div', 'dm-epistemic-disclaimer dm-epistemic-disclaimer--amber', 'Potential (static dependency propagation, depth 1-3). Unwitnessed subsequent touches do NOT establish causality.');
    s3.appendChild(s3Note);
    if ((collision.potential_ramifications || []).length === 0) {
      s3.appendChild(createEl(doc, 'div', 'dm-agent-task', 'No downstream static dependents within depth 1-3.'));
    } else {
      for (const pr of (collision.potential_ramifications || []).slice(0, 12)) {
        const item = createEl(doc, 'div', 'dm-record-item dm-record-item--potential');
        const head = createEl(doc, 'div', 'dm-event-head');
        head.appendChild(createEl(doc, 'span', 'dm-agent-name', pr.component_id));
        head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', `Potential · d${pr.depth || 1}`));
        item.appendChild(head);
        if (Array.isArray(pr.path) && pr.path.length > 0) {
          item.appendChild(createEl(doc, 'div', 'dm-agent-task', pr.path.join(' → ')));
        }
        if (Array.isArray(pr.corroborating_subsequent_touches) && pr.corroborating_subsequent_touches.length > 0) {
          const ct = pr.corroborating_subsequent_touches[0];
          item.appendChild(createEl(doc, 'div', 'dm-unproven-tag', `Unproven subsequent touch (not causal proof): ${ct.subsequent_short} ${truncateText(ct.subsequent_subject || '', 44)}`));
        }
        item.addEventListener('click', () => {
          const target = (mf.components || []).find((c) => c.id === pr.component_id);
          if (target) openManifoldComponentInspector(target);
        });
        s3.appendChild(item);
      }
    }
    body.appendChild(s3);


    const s4 = createEl(doc, 'div', 'dm-epistemic-section');
    s4.setAttribute('data-epistemic-layer', '4');
    s4.appendChild(createEl(doc, 'div', 'dm-panel-heading', `4. Empirically Established Consequences (${(collision.empirically_established_consequences || []).length})`));
    if ((collision.empirically_established_consequences || []).length === 0) {
      s4.appendChild(createEl(doc, 'div', 'dm-agent-task', 'No explicit causal witnesses (symbol/contract adaptation, renamed-path adaptation, PR/SHA/claim or spec reference) observed in this window.'));
    } else {
      for (const ec of collision.empirically_established_consequences) {
        const isClaimWitness = ec.witness_kind === 'governance_or_pr_reference' || ec.witness_kind === 'spec_reference';
        const item = createEl(doc, 'div', 'dm-record-item dm-record-item--empirical');
        const head = createEl(doc, 'div', 'dm-event-head');
        head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--emerald', formatFieldLabel(ec.witness_kind || 'witnessed')));
        head.appendChild(createEl(doc, 'span', 'dm-badge', isClaimWitness ? 'Recorded Claim Witness' : 'Structural Witness'));
        head.appendChild(createEl(doc, 'span', 'dm-mono-id', (ec.subsequent_pr ? '#' + ec.subsequent_pr + ' · ' : '') + ec.subsequent_short));
        item.appendChild(head);
        item.appendChild(createEl(doc, 'div', 'dm-agent-name', `${ec.epicenter_id} → ${ec.component_id}`));
        item.appendChild(createEl(doc, 'div', 'dm-agent-task', ec.witness_detail || ec.subsequent_subject));
        if (isClaimWitness) {
          item.appendChild(createEl(doc, 'div', 'dm-mono-id', 'Scope: recorded governance/PR/spec citation (explicit claim, not raw code-symbol proof).'));
        }
        if (Array.isArray(ec.evidence_files) && ec.evidence_files.length > 0) {
          item.appendChild(createEl(doc, 'div', 'dm-mono-id', 'Evidence: ' + ec.evidence_files.slice(0, 3).join(', ')));
        }
        item.addEventListener('click', () => setManifoldRev(ec.subsequent_sha));
        s4.appendChild(item);
      }
    }
    body.appendChild(s4);


    const corrs = Array.isArray(mf.correspondences) ? mf.correspondences : [];
    const s5 = createEl(doc, 'div', 'dm-epistemic-section');
    s5.setAttribute('data-correspondence-section', 'true');
    s5.appendChild(createEl(doc, 'div', 'dm-panel-heading', `5. Semantic Correspondence (${corrs.length})`));
    if (corrs.length === 0) {
      s5.appendChild(createEl(doc, 'div', 'dm-agent-task', 'No witnessed relocations, 1->N splits, N->1 merges, or contract responsibility shifts observed in this window.'));
    } else {
      const kindLabel = (k) => {
        switch (k) {
          case 'split_1_to_n': return '1 -> N Split';
          case 'merge_n_to_1': return 'N -> 1 Merge';
          case 'relocation': return 'Relocation';
          case 'same_path_responsibility_shift': return 'Same-Path Shift';
          case 'ambiguous': return 'Ambiguous';
          default: return formatFieldLabel(k);
        }
      };
      for (const c of corrs.slice(0, 12)) {
        const isAmbig = c.status === 'ambiguous' || c.kind === 'ambiguous';
        const item = createEl(doc, 'div', 'dm-record-item ' + (isAmbig ? 'dm-record-item--ambiguous' : 'dm-record-item--correspondence'));
        item.setAttribute('data-correspondence-kind', c.kind || '');
        item.setAttribute('data-correspondence-status', c.status || '');
        const head = createEl(doc, 'div', 'dm-event-head');
        head.appendChild(createEl(doc, 'span', 'dm-badge ' + (isAmbig ? 'dm-badge--rose' : 'dm-badge--emerald'), kindLabel(c.kind)));
        if (isAmbig) {
          head.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--amber', 'Unresolved Identity'));
        }
        head.appendChild(createEl(doc, 'span', 'dm-mono-id', c.short_sha || ''));
        item.appendChild(head);
        const preds = (c.predecessor_components || []).join(', ');
        const succs = (c.successor_components || []).join(', ');
        item.appendChild(createEl(doc, 'div', 'dm-agent-name', `${preds} → ${succs}`));
        if (c.note) item.appendChild(createEl(doc, 'div', 'dm-agent-task', c.note));
        if (Array.isArray(c.competing_candidates) && c.competing_candidates.length > 0) {
          for (const cc of c.competing_candidates) {
            item.appendChild(createEl(doc, 'div', 'dm-mono-id', `Candidate: ${cc.component_id} (${cc.evidence_reason || ''})`));
          }
        } else if (Array.isArray(c.witness_evidence) && c.witness_evidence.length > 0) {
          item.appendChild(createEl(doc, 'div', 'dm-mono-id', 'Witness: ' + c.witness_evidence.slice(0, 2).join(' · ')));
        }
        if (c.revision_sha) {
          item.addEventListener('click', () => setManifoldRev(c.revision_sha));
        }
        s5.appendChild(item);
      }
    }
    body.appendChild(s5);
  }

  function renderManifoldEdgeInspectorBody(body, payload) {
    const edge = payload.edge;
    const mf = payload.manifold || state.manifoldData;
    const fromComp = mf && (mf.components || []).find((c) => c.id === edge.from);
    const toComp = mf && (mf.components || []).find((c) => c.id === edge.to);
    const inCycle = Boolean(fromComp && toComp && fromComp.in_cycle && toComp.in_cycle);

    const kv = createEl(doc, 'div', 'dm-kv-grid');
    kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Consumer'));
    kv.appendChild(createEl(doc, 'div', 'dm-kv-val', edge.from));
    kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Dependency'));
    kv.appendChild(createEl(doc, 'div', 'dm-kv-val', edge.to));
    kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Relationship'));
    kv.appendChild(createEl(doc, 'div', 'dm-kv-val', edge.kind || 'import'));
    kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Source Refs'));
    kv.appendChild(createEl(doc, 'div', 'dm-kv-val', `${edge.evidence_count || 1} recorded`));
    if (inCycle) {
      kv.appendChild(createEl(doc, 'div', 'dm-kv-key', 'Cycle Status'));
      kv.appendChild(createEl(doc, 'div', 'dm-kv-val', 'Mutual dependency cycle (SCC)'));
    }
    body.appendChild(kv);

    const navRow = createEl(doc, 'div', 'dm-subbar-group');
    if (fromComp) {
      const fBtn = createEl(doc, 'button', 'dm-btn', `Inspect ${shortenComponentLabel(fromComp.id, 18)}`);
      fBtn.type = 'button';
      fBtn.addEventListener('click', () => openManifoldComponentInspector(fromComp));
      navRow.appendChild(fBtn);
    }
    if (toComp) {
      const tBtn = createEl(doc, 'button', 'dm-btn', `Inspect ${shortenComponentLabel(toComp.id, 18)}`);
      tBtn.type = 'button';
      tBtn.addEventListener('click', () => openManifoldComponentInspector(toComp));
      navRow.appendChild(tBtn);
    }
    if (navRow.children.length > 0) body.appendChild(navRow);

    if (Array.isArray(edge.evidence_files) && edge.evidence_files.length > 0) {
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Source Evidence (${edge.evidence_files.length})`));
      const fList = createEl(doc, 'div', 'dm-mono-list');
      for (const f of edge.evidence_files.slice(0, 10)) {
        fList.appendChild(createEl(doc, 'div', 'dm-mono-id', f));
      }
      body.appendChild(fList);
    }
  }




  function renderProofBindingReadback(body, binding) {
    const subj = binding.subject || {};
    const crit = binding.criterion || {};
    const cand = binding.candidate || {};
    const pol = binding.policy_custody || {};
    const ev = binding.evidence || {};
    const activeHead = state.snapshot.source.head_commit || state.snapshot.source.head_sha || '';
    const headMoved = Boolean(activeHead && cand.observed_head_sha && activeHead !== cand.observed_head_sha);

    if (binding.applicability_reason) {
      body.appendChild(createEl(doc, 'div', 'dm-info-card-body', binding.applicability_reason));
    }
    if (binding.non_proof_reason) {
      body.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'Non-proof domain notice: ' + binding.non_proof_reason));
    }
    if (headMoved) {
      body.appendChild(createEl(doc, 'div', 'dm-info-card-body',
        `Historical observation: checkout HEAD moved from ${cand.observed_head_sha} to ${activeHead}. Current proof requires fresh canonical readback.`));
    }

    const bProj = bindingVerificationProjection(
      binding,
      activeHead || cand.observed_head_sha || '',
      state.snapshot.source.mode,
      currentSnapshotView() && state.snapshot.source.freshness === 'live',
    );
    const rows = [
      ['Binding ID', binding.id],
      ['Verification state', bProj ? bProj.label : 'Unavailable'],
      ['Applicability', CONSTELLATION_APPLICABILITY_LABELS[binding.applicability] || binding.applicability],
      ['Progression stage', CONSTELLATION_STAGE_LABELS[binding.stage] || binding.stage],
      ['Subject', [subj.kind, subj.id, subj.label].filter(Boolean).join(' · ')],
      ['Worktree / branch', [subj.worktree_id, cand.worktree_ref || subj.worktree_branch].filter(Boolean).join(' · ')],
      ['Criterion / obligation', [crit.obligation_id || crit.claim_id || crit.id, crit.required ? 'required' : 'optional', crit.risk_tier ? 'risk ' + crit.risk_tier : ''].filter(Boolean).join(' · ')],
      ['Intent reference', crit.intent_ref],
      ['Candidate SHA', cand.candidate_sha],
      ['Tree SHA', cand.tree_sha],
      ['Base SHA', cand.base_sha],
      ['Observed HEAD SHA', cand.observed_head_sha],
      ['Historical HEAD', cand.historical_head ? 'Yes (HEAD moved past recorded candidate)' : 'No'],
      ['Policy revision', pol.policy_revision],
      ['Custody', [pol.custody_agent, pol.custody_state].filter(Boolean).join(' · ')],
      ['Task revision fence', pol.task_revision !== undefined ? `${pol.task_revision}${pol.revision_mismatch ? ' (MISMATCH vs ' + pol.observed_task_revision + ')' : ''}` : ''],
      ['Lease generation fence', pol.lease_generation !== undefined ? `${pol.lease_generation}${pol.lease_mismatch ? ' (MISMATCH vs ' + pol.observed_lease_generation + ')' : ''}` : ''],
      ['Record class / authority', [ev.record_kind, ev.authority].filter(Boolean).join(' · ')],
      ['Producer / environment', [ev.producer, ev.environment].filter(Boolean).join(' · ')],
      ['Assurance class', ev.assurance_class],
      ['Coverage scope', ev.coverage_scope],
      ['Conditions / assumptions', bProj && bProj.conditions.length > 0 ? bProj.conditions.join('; ') : ''],
      ['Uncertainty / limits', bProj && bProj.limitations.length > 0 ? bProj.limitations.join('; ') : ''],
      ['Recorded status', ev.recorded_status],
      ['Freshness', ev.freshness],
      ['Canonical receipt ID', ev.receipt_id],
      ['Canonical receipt source', ev.receipt_source || binding.source_anchor],
      ['Recorded at', ev.recorded_at],
      ['Revoked', ev.revoked ? `Yes (${ev.revoked_by_event_id || 'revoked'})` : 'No'],
    ];
    if (headMoved) {
      rows.push(['Current checkout HEAD', activeHead]);
    }
    const fields = createEl(doc, 'div', 'dm-kv-grid dm-evidence-fields');
    fields.setAttribute('data-proof-binding-readback', binding.id || '');
    for (const [label, value] of rows) {
      fields.appendChild(createEl(doc, 'div', 'dm-kv-key', label));
      fields.appendChild(createEl(doc, 'div', 'dm-kv-val', value || 'Unavailable'));
    }
    body.appendChild(fields);

    const steps = Array.isArray(binding.progression) ? binding.progression : [];
    if (steps.length > 0) {
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Validation Progression'));
      const rail = createEl(doc, 'ol', 'dm-progression-rail');
      for (const st of steps) {
        const li = createEl(doc, 'li', 'dm-progression-step',
          `${CONSTELLATION_STAGE_LABELS[st.stage] || st.stage}: ${st.status}`);
        li.setAttribute('data-step-stage', st.stage);
        li.setAttribute('data-step-status', st.status);
        rail.appendChild(li);
      }
      body.appendChild(rail);
    }
  }

  function renderEvidenceReadback(body, record) {
    const source = state.inspector.source;
    const details = evidenceDescription(record, source);
    const active = evidenceDescription(record);
    const proj = details.projection || projectVerificationEvidenceRecord(record, source, { frozen: !currentSnapshotView() });
    const activeProj = active.projection || projectVerificationEvidenceRecord(record, state.snapshot.source, { frozen: !currentSnapshotView() });
    const rows = [
      ['Record ID', record.id],
      ['Reported target', record.target_ref],
      ['Verification state', proj.label],
      ['Recorded result', details.result],
      ['Disposition', details.disposition],
      ['Assurance class', record.assurance_class],
      ['Canonical source', record.canonical_source],
      ['Recorded at', record.recorded_at],
      ['Observed at', record.observed_at],
      ['Observed repository', source.repository],
      ['Observed checkout', source.checkout_id],
      ['Observation watermark', source.watermark === '0' ? '' : source.watermark],
      ['Observation freshness', source.captured_freshness || source.freshness],
      ['Observed checkout SHA', details.observed],
      ['Recorded candidate SHA', details.candidate],
      ['Candidate comparison', PROOF_SCOPE_LABELS[details.scope]],
    ];
    if (proj.coverage_scope) rows.push(['Coverage scope', proj.coverage_scope]);
    if (proj.conditions.length > 0) rows.push(['Conditions / assumptions', proj.conditions.join('; ')]);
    if (proj.limitations.length > 0) rows.push(['Uncertainty / limits', proj.limitations.join('; ')]);
    if (record.producer) rows.push(['Producer', record.producer]);
    if (record.environment) rows.push(['Environment', record.environment]);
    if (record.revoked) rows.push(['Revoked', `Yes (${record.revoked_by_event_id || 'revoked'})`]);
    if (record.tree_sha) rows.push(['Recorded tree SHA', record.tree_sha]);
    if (record.base_sha) rows.push(['Recorded base SHA', record.base_sha]);
    if (record.policy_revision) rows.push(['Policy revision', record.policy_revision]);
    if (record.intent_revision) rows.push(['Intent revision', record.intent_revision]);
    if (record.obligation_revision) rows.push(['Obligation revision', record.obligation_revision]);
    if (record.custody_grant_id) rows.push(['Custody grant', record.custody_grant_id]);
    if (record.custody_state) rows.push(['Custody state', record.custody_state]);
    if (record.receipt_id) rows.push(['Canonical receipt', record.receipt_id]);
    if (record.acceptance_state) rows.push(['Acceptance state', record.acceptance_state]);
    if (record.publication_state) rows.push(['Publication state', record.publication_state]);
    if (active.observed && active.observed !== details.observed) {
      rows.push(['Current checkout SHA', active.observed], ['Current comparison', PROOF_SCOPE_LABELS[active.scope]]);
    }
    const effectiveState = activeProj.state !== proj.state && active.observed && active.observed !== details.observed
      ? activeProj.state
      : proj.state;
    let applicabilityText = 'Canonical receipt readback required';
    if (record.candidate_applicability === 'unknown') {
      applicabilityText = 'Candidate applicability unknown';
    } else if (
      proj.state === 'known_good'
      && activeProj.state === 'known_good'
      && proj.verified_current
      && activeProj.verified_current
      && currentSnapshotView()
    ) {
      applicabilityText = 'Current verified (canonical readback)';
    } else if (effectiveState === 'stale') {
      applicabilityText = 'Stale / inapplicable to selected revision (Canonical receipt readback required)';
    } else if (effectiveState === 'bounded_observed') {
      applicabilityText = 'Bounded observed only (not universal proof; Canonical receipt readback required)';
    } else if (effectiveState === 'conditional') {
      applicabilityText = 'Conditional (assumptions apply; Canonical receipt readback required)';
    } else if (effectiveState === 'incomplete') {
      applicabilityText = 'Incomplete observation (not complete; Canonical receipt readback required)';
    } else if (effectiveState === 'not_executed') {
      applicabilityText = 'Not executed (distinct from pass/fail; Canonical receipt readback required)';
    } else if (effectiveState === 'unsupported') {
      applicabilityText = 'Unsupported verification target (Canonical receipt readback required)';
    } else if (effectiveState === 'failed') {
      applicabilityText = 'Failed verification (not verified; Canonical receipt readback required)';
    }
    rows.push(['Current applicability', applicabilityText]);
    const fields = createEl(doc, 'div', 'dm-kv-grid dm-evidence-fields');
    fields.setAttribute('data-verification-state', effectiveState);
    for (const [label, value] of rows) {
      fields.appendChild(createEl(doc, 'div', 'dm-kv-key', label));
      fields.appendChild(createEl(doc, 'div', 'dm-kv-val', value || 'Unavailable'));
    }
    body.appendChild(fields);
  }

  function renderManifoldRelationshipInspectorBody(body, data) {
    const context = createEl(doc, 'div', 'dm-mono-id');
    context.appendChild(createEl(doc, 'div', '', data.repository || 'Repository unavailable'));
    context.appendChild(createEl(doc, 'div', '', data.revision || 'Revision unavailable'));
    if (data.observedAt) context.appendChild(createEl(doc, 'div', '', 'Projection generated ' + data.observedAt));
    body.appendChild(context);

    body.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Recorded direction'));
    body.appendChild(createEl(doc, 'div', 'dm-mono-id', data.from + ' → ' + data.to));
    const activeProjection = state.manifoldData;
    if (activeProjection && activeProjection.repository === data.repository && activeProjection.selected_rev === data.revision) {
      const endpoints = createEl(doc, 'div', 'dm-subbar-group');
      for (const id of [data.from, data.to]) {
        const component = activeProjection.components.find((candidate) => candidate.id === id);
        if (component) endpoints.appendChild(relationshipComponentButton(component, 'dm-btn dm-manifold-matrix-node'));
      }
      body.appendChild(endpoints);
    } else {
      body.appendChild(createEl(doc, 'p', 'dm-info-card-body', 'This relationship belongs to the previously selected revision.'));
    }

    for (const edge of data.edges) {
      const record = createEl(doc, 'section', 'dm-record-item');
      record.appendChild(createEl(doc, 'div', 'dm-card-title', formatFieldLabel(edge.kind || 'relationship')));
      const evidenceCount = Number.isFinite(edge.evidence_count) ? `${edge.evidence_count} recorded references` : 'Reference count unavailable';
      record.appendChild(createEl(doc, 'div', 'dm-mono-id', evidenceCount));
      const citations = Array.isArray(edge.evidence_sample) ? edge.evidence_sample : [];
      if (citations.length) {
        const list = createEl(doc, 'ul', 'dm-manifold-edge-citations');
        for (const citation of citations) list.appendChild(createEl(doc, 'li', 'dm-mono-id', citation));
        record.appendChild(list);
      } else {
        record.appendChild(createEl(doc, 'p', 'dm-info-card-body', 'Source citations unavailable in this projection'));
      }
      body.appendChild(record);
    }

    if (data.returnPath.length > 1) {
      body.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Recorded dependency cycle'));
      body.appendChild(createEl(doc, 'div', 'dm-mono-id', [data.from, ...data.returnPath].join(' → ')));
    }
  }

  function renderInspectorDrawer() {
    if (!state.inspector || state.seatRequired) return null;
    const { kind, returnFocus } = state.inspector;
    const workspace = kind === 'workspace' && state.snapshot.workspaces.find((w) => w.id === state.inspector.data?.id);
    const data = workspace || state.inspector.data;
    const title = workspace ? workspaceTitle(workspace) : state.inspector.title;
    const recordedWell = kind === 'gravity_well' && data && isRecordedKnowledgeWell(data);
    const isManifoldInspector = kind === 'manifold_component' || kind === 'manifold_collision' || kind === 'manifold_edge' || kind === 'manifold_relationship';
    if (isManifoldInspector && (state.lens !== 'manifold' || state.manifoldAssemblyMode || !state.manifoldAvailable)) return null;

    const backdrop = createEl(doc, 'div', 'dm-drawer-backdrop' + (isManifoldInspector ? ' dm-drawer-backdrop--docked' : ''));
    backdrop.addEventListener('click', (e) => {
      if (e.target === backdrop) closeInspector();
    });

    const drawer = createEl(doc, 'aside', 'dm-drawer dl-affective' + (isManifoldInspector ? ' dm-drawer--manifold' : ''));
    drawer.setAttribute('role', 'dialog');
    drawer.setAttribute('aria-label', isManifoldInspector ? 'Architectural inspector' : 'Provenance inspector');
    drawer.setAttribute('data-drawer', isManifoldInspector ? kind : 'provenance');
    const inspRevealKey = `${kind}:${data?.id || title || ''}`;
    if (inspRevealKey !== lastInspectorRevealKey) {
      lastInspectorRevealKey = inspRevealKey;
      if (inspectorRevealCtrl) inspectorRevealCtrl.destroy();
      inspectorRevealCtrl = triggerSpringReveal(drawer, { win, reducedMotion: () => state.reducedMotion, fromY: 10, fromScale: 0.994 });
    }

    const head = createEl(doc, 'div', 'dm-drawer-head');
    const headLeft = createEl(doc, 'div', 'dm-subbar-group');
    if (kind === 'manifold_component') {
      headLeft.appendChild(createEl(doc, 'span', 'dm-badge', 'COMPONENT'));
      if (data && data.component && data.component.layer) {
        headLeft.appendChild(createEl(doc, 'span', 'dm-badge', data.component.layer.toUpperCase()));
      }
    } else if (kind === 'manifold_edge') {
      headLeft.appendChild(createEl(doc, 'span', 'dm-badge', 'RELATIONSHIP'));
      if (data && data.edge && data.edge.kind) {
        headLeft.appendChild(createEl(doc, 'span', 'dm-badge', String(data.edge.kind).toUpperCase()));
      }
    } else if (kind === 'manifold_collision') {
      headLeft.appendChild(createEl(doc, 'span', 'dm-badge', '4-LAYER COLLISION'));
    } else if (kind === 'proof' && data) {
      const details = evidenceDescription(data, state.inspector.source);
      headLeft.appendChild(createEl(doc, 'span', 'dm-badge', details.kind));
      headLeft.appendChild(recordedEvidenceBadge(details));
    } else if (kind === 'proof_binding' && data) {
      const isCurrentLive = currentSnapshotView() && state.snapshot.source.freshness === 'live';
      const tone = constellationApplicabilityTone(data.applicability, state.snapshot.source.mode, isCurrentLive);
      headLeft.appendChild(createEl(doc, 'span', 'dm-badge', 'PROOF BINDING'));
      headLeft.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + tone,
        CONSTELLATION_APPLICABILITY_LABELS[data.applicability] || data.applicability || 'Missing binding'));
    } else if (kind === 'manifold_relationship') {
      headLeft.appendChild(createEl(doc, 'span', 'dm-badge', 'Recorded relationship'));
    } else {
      headLeft.appendChild(createEl(doc, 'span', 'dm-badge', kind === 'obligation_evidence' ? 'Recorded evidence' : kind));
      if (kind === 'workspace' && data) {
        const tone = currentWorkspaceCustody(workspace)
          ? 'emerald' : 'neutral';
        headLeft.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--' + tone, workspaceCustodyLabel(data)));
      } else if (recordedWell) {
        headLeft.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', phaseMeta(data, false).label));
      } else if (data && (data.verification_state || data.verification_phase || data.status)) {
        const st = data.verification_state || data.verification_phase || data.status;
        const badge = proofBadge(st, state.inspector.source);
        headLeft.appendChild(createEl(doc, 'span',
          'dm-badge dm-badge--' + (kind === 'obligation' ? 'neutral' : badge.tone),
          kind === 'obligation' ? 'Recorded: ' + st : badge.label));
      }
    }
    head.appendChild(headLeft);

    const closeBtn = createEl(doc, 'button', 'dm-btn dm-btn--icon', '✕');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close inspector');
    if (returnFocus) closeBtn.setAttribute('data-evolution-focus', 'provenance-close');
    if (kind === 'manifold_component') closeBtn.setAttribute('data-action', 'close-component-inspector');
    closeBtn.addEventListener('click', closeInspector);
    head.appendChild(closeBtn);
    drawer.appendChild(head);

    const body = createEl(doc, 'div', 'dm-drawer-body');
    const heading = createEl(doc, 'div', 'dm-page-title', title || (data && data.id) || kind);
    if (kind === 'workspace' && data?.id) {
      heading.setAttribute('data-custody-focus', 'inspector:' + data.id);
      heading.setAttribute('tabindex', '-1');
      if (!workspace) body.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'Record outside the current snapshot.'));
    }
    body.appendChild(heading);


    if (state.amnionAvailable) {
      const amnRow = createEl(doc, 'div', 'dm-subbar-group dm-inspector-amnion-bar');
      const askBtn = createEl(doc, 'button', 'dm-btn', 'Ask Amnion');
      askBtn.type = 'button';
      askBtn.setAttribute('data-action', 'inspector-ask-amnion');
      askBtn.title = 'Open Amnion in read-only inquiry mode grounded on this selection';
      askBtn.addEventListener('click', () => invokeAmnionWithContext(kind, title, data, 'read_only'));
      amnRow.appendChild(askBtn);

      const chgBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle', 'Propose Change');
      chgBtn.type = 'button';
      chgBtn.setAttribute('data-action', 'inspector-propose-change');
      chgBtn.title = 'Open Amnion in governed-change mode grounded on this selection';
      chgBtn.addEventListener('click', () => invokeAmnionWithContext(kind, title, data, 'governed_change'));
      amnRow.appendChild(chgBtn);
      body.appendChild(amnRow);
    }

    if (kind === 'manifold_component' && data && data.component) {
      renderManifoldComponentInspectorBody(body, data);
    } else if (kind === 'manifold_edge' && data && data.edge) {
      renderManifoldEdgeInspectorBody(body, data);
    } else if (kind === 'manifold_collision' && data) {
      renderManifoldCollisionInspectorBody(body, data);
    } else if (kind === 'proof' && data) {
      renderEvidenceReadback(body, data);
    } else if (kind === 'proof_binding' && data) {
      renderProofBindingReadback(body, data);
    } else if (kind === 'intent_obligation' && data && data.row) {
      renderIntentObligationInspectorBody(body, data);
    } else if (kind === 'manifold_relationship' && data) {
      renderManifoldRelationshipInspectorBody(body, data);
    } else {

      const prose = data && (data.description || data.content || data.explanation || (data.summary && data.summary !== title ? data.summary : ''));
      if (prose) {
        body.appendChild(createEl(doc, 'div', 'dm-info-card-body', String(prose)));
      }


      if (data && typeof data === 'object') {
        const kv = createEl(doc, 'div', 'dm-kv-grid');
        const skipKeys = new Set(['description', 'content', 'explanation', 'payload']);
        if (recordedWell) skipKeys.add('verification_phase');
        for (const [k, v] of Object.entries(data)) {
          if (skipKeys.has(k) || v === null || v === undefined || v === '' || (Array.isArray(v) && v.length === 0)) continue;
          if (typeof v === 'object' && !Array.isArray(v)) continue;
          kv.appendChild(createEl(doc, 'div', 'dm-kv-key', formatFieldLabel(k)));
          if (k.endsWith('_at') || k === 'ts') {
            kv.appendChild(createAgeLabel(doc, 'div', 'dm-kv-val', v, '', ` (${String(v)})`));
            continue;
          }
          const formatVal = (key, val) => {
            if (key === 'workspace_ids' && Array.isArray(val)) {
              return val.map((item) => {
                const s = String(item);
                const slash = s.lastIndexOf('/');
                return slash !== -1 ? s.slice(slash + 1) : truncateText(s, 48);
              }).join(', ');
            }
            return Array.isArray(val) ? val.join(', ') : String(val);
          };
          const formattedVal = formatVal(k, v);
          const copyKind = (k === 'commit_sha' || k === 'head_sha' || k === 'candidate_sha' || k === 'revision_sha' || k === 'rev' || k === 'sha')
            ? 'sha'
            : (k === 'branch' || k === 'worktree_path' || k === 'worktree_id' || k === 'path')
              ? 'path'
              : (k === 'receipt_id' || k === 'stable_ref')
                ? 'receipt'
                : (k === 'command' || k === 'cli_handoff')
                  ? 'command'
                  : '';
          if (copyKind && formattedVal && !Array.isArray(v)) {
            const valWrap = createEl(doc, 'div', 'dm-kv-val');
            valWrap.appendChild(createMachinedCopyBar({
              doc,
              win,
              text: formattedVal,
              kind: copyKind,
              compact: true,
              ariaLabel: `Copy ${formatFieldLabel(k)}: ${formattedVal}`,
            }));
            kv.appendChild(valWrap);
          } else {
            kv.appendChild(createEl(doc, 'div', 'dm-kv-val', formattedVal));
          }
        }
        if (kv.children.length > 0) body.appendChild(kv);

        if (kind === 'obligation' && data.id && state.inspector.source === state.snapshot.source) {
          const records = state.snapshot.proofs.filter((record) => record.target_ref === data.id);
          body.appendChild(createEl(doc, 'div', 'dm-panel-heading', 'Evidence records reporting this target'));
          for (const record of records) body.appendChild(evidenceRecordButton(record, evidenceDescription(record)));
          if (records.length === 0) {
            body.appendChild(createEl(doc, 'div', 'dm-info-card-body', 'No records reported this target in the observed window.'));
          }
        }


        if ((kind === 'task' || kind === 'gravity_well') && data.id) {
          const relEvents = state.snapshot.events.filter((ev) => ev.task_id === data.id).slice(0, 6);
          if (relEvents.length > 0) {
            body.appendChild(createEl(doc, 'div', 'dm-panel-heading', `Related Evolution Events (${relEvents.length})`));
            for (const ev of relEvents) {
              const item = provenanceButton('event', ev.kind || ev.event_id, ev, returnFocus);
              item.appendChild(createAgeLabel(doc, 'span', 'dm-agent-name', ev.ts, `${ev.kind || 'event'} · seq #${ev.seq} · `));
              item.appendChild(createEl(doc, 'span', 'dm-agent-task', ev.summary));
              body.appendChild(item);
            }
          }
        }
      }
    }

    if (data?.id) renderObligationInspection(body, kind, data.id);


    const rawDetails = createEl(doc, 'details', 'dm-raw-details');
    rawDetails.appendChild(createEl(doc, 'summary', 'dm-raw-summary', 'Raw JSON record'));
    const rawObj = kind === 'manifold_component' && data ? { component: data.component, lineage: data.lineage } : data;
    rawDetails.appendChild(createEl(doc, 'pre', 'dm-json-pre', JSON.stringify(rawObj, null, 2)));
    body.appendChild(rawDetails);

    drawer.appendChild(body);
    backdrop.appendChild(drawer);
    return backdrop;
  }




  function renderCmdKModal() {
    if (!state.cmdkOpen) return null;
    const backdrop = createEl(doc, 'div', 'dm-modal-backdrop');
    backdrop.addEventListener('click', (e) => {
      if (e.target === backdrop) closeQuickJump();
    });

    const modal = createEl(doc, 'div', 'dm-cmdk-modal');
    modal.setAttribute('role', 'dialog');
    modal.setAttribute('aria-label', 'Quick jump command palette');
    modal.setAttribute('data-navigation-only', 'true');
    modal.setAttribute('data-command-palette', 'navigation-only');
    if (state.mode === 'local') modal.setAttribute('aria-modal', 'true');

    const toolbar = createEl(doc, 'div', 'dm-cmdk-toolbar');
    const input = createEl(doc, 'input', 'dm-cmdk-input');
    input.type = 'text';
    input.placeholder = 'Jump to a lens, repository, capsule, obligation, agent, or filter…';
    input.value = state.cmdkQuery;
    input.setAttribute('aria-label', 'Search for a record, filter, or view');
    input.setAttribute('data-quick-jump-focus', 'query');
    toolbar.appendChild(input);
    const close = createEl(doc, 'button', 'dm-btn dm-cmdk-close', '×');
    close.type = 'button';
    close.setAttribute('aria-label', 'Close Quick Jump');
    close.setAttribute('data-quick-jump-focus', 'close');
    close.addEventListener('click', closeQuickJump);
    toolbar.appendChild(close);
    modal.appendChild(toolbar);

    const resultsNode = createEl(doc, 'div', 'dm-cmdk-results');
    resultsNode.setAttribute('role', 'listbox');
    resultsNode.setAttribute('aria-label', 'Navigation results');
    modal.appendChild(resultsNode);

    const footer = createEl(doc, 'div', 'dm-cmdk-footer');
    footer.appendChild(createEl(doc, 'span', '', 'Navigation only · Read-only jump'));
    footer.appendChild(createEl(doc, 'span', 'dm-cmdk-kbd-hints', '↑↓ move · Enter jump · Esc close'));
    modal.appendChild(footer);

    const snapshot = state.snapshot;

    function populateResults() {
      clearNode(resultsNode);
      const q = state.cmdkQuery.trim().toLowerCase();
      const entries = [
        { key: 'horizon', kind: 'zoom', navigation_only: true, label: 'Organization Horizon (Portfolio Overview)', action: () => { state.cmdkOpen = false; setZoomLevel(0); } },
      ];
      for (const r of state.repositories) {
        entries.push({ key: 'repo:' + r.id, kind: 'repo', navigation_only: true, label: (r.label || r.name || r.id), action: () => { state.cmdkOpen = false; setRepository(r.id); } });
      }
      for (const l of LENSES) {
        entries.push({ key: 'lens:' + l.id, kind: 'lens', navigation_only: true, label: l.label + ' · ' + l.subtitle, action: () => { state.cmdkOpen = false; setLens(l.id); } });
      }
      if (state.manifoldData && Array.isArray(state.manifoldData.components)) {
        for (const c of state.manifoldData.components.slice(0, 60)) {
          entries.push({
            key: 'component:' + c.id,
            kind: 'component',
            navigation_only: true,
            label: `${c.id} [${c.layer}] (${c.file_count}f · ${c.transform_count}Δ)`,
            action: () => {
              state.cmdkOpen = false;
              state.lens = 'manifold';
              openManifoldComponentInspector(c);
            },
          });
        }
      }
      for (const w of (state.snapshot.gravity_wells || []).slice(0, 24)) {
        entries.push({ key: 'well:' + w.id, kind: 'well', navigation_only: true, label: `${w.id} · ${w.title} (${w.verification_phase})`, action: () => { state.cmdkOpen = false; setZoomLevel(2, w.id); } });
      }
      for (const t of state.snapshot.tasks.slice(0, 80)) {
        entries.push({ key: 'task:' + t.id, kind: 'task', navigation_only: true, label: `${t.id} · ${t.title}`, action: () => openInspector('task', t.title || t.id, t, 'quick-jump') });
      }
      for (const a of state.snapshot.agents.slice(0, 40)) {
        entries.push({ key: 'agent:' + a.agent_id, kind: 'agent', navigation_only: true, label: `${a.agent_id} (${a.status})`, action: () => openInspector('agent', a.agent_id, a, 'quick-jump') });
      }
      for (const k of snapshot.knowledge.filter((record) => record && (!q || record.kind !== 'obligation')).slice(0, 40)) {
        entries.push({ key: 'knowledge:' + k.kind + ':' + k.id, kind: k.kind || 'knowledge', navigation_only: true, label: k.title || k.id, action: () => openInspector(k.kind || 'knowledge', k.title || k.id, k, 'quick-jump') });
      }

      for (const filterJump of [
        { key: 'filter:work:claimed', label: 'Filter Work: Claimed-Only / Not Proven', fields: ['filter', 'not_proven', 'unverified', 'claimed'], apply: () => { state.lens = 'work'; state.workVerifyFilter = 'claimed_unverified'; } },
        { key: 'filter:work:verified', label: 'Filter Work: Proven / Verified Done', fields: ['filter', 'proven', 'verified'], apply: () => { state.lens = 'work'; state.workVerifyFilter = 'verified'; } },
        { key: 'filter:proofs:all', label: 'Filter Proofs: Inspect All Evidence Records', fields: ['filter', 'proofs', 'evidence', 'receipts'], apply: () => { state.lens = 'proofs'; state.proofFilter = 'all'; state.proofResultFilter = ''; } },
        { key: 'filter:clear', label: 'Filter: Reset Active View Filters', fields: ['filter', 'reset', 'clear'], apply: () => { state.search = ''; state.workVerifyFilter = 'all'; state.proofFilter = 'all'; state.proofResultFilter = ''; state.contextFilter = 'all'; } },
      ]) {
        entries.push({
          key: filterJump.key,
          kind: 'filter',
          badge: 'Filter',
          navigation_only: true,
          label: filterJump.label,
          fields: filterJump.fields,
          action: () => {
            state.cmdkOpen = false;
            filterJump.apply();
            render();
          },
        });
      }
      if (q && !state.seatRequired) {
        for (const [kind, badge, records] of [
          ['obligation', 'Obligation', snapshot.knowledge.filter((record) => record?.kind === 'obligation')],
          ['evolution_capsule', 'Evolution Capsule', snapshot.evolution_capsules?.items || []],
        ]) {
          const byId = new Map();
          for (const record of records) {
            if (typeof record.id !== 'string' || !record.id) continue;
            byId.set(record.id, byId.has(record.id) ? null : record);
          }
          for (const data of byId.values()) {
            if (!data) continue;
            entries.push({
              key: kind + ':' + data.id,
              kind,
              badge,
              navigation_only: true,
              label: data.title || data.id,
              fields: [data.id, data.provenance, data.intent_anchor].filter((value) => typeof value === 'string'),
              action: () => {

                if (!state.cmdkOpen || state.seatRequired || state.snapshot.source !== snapshot.source) return;
                openCoverageRecord({ kind, data }, 'quick-jump');
              },
            });
          }
        }
        for (const record of state.snapshot.proofs) {
          if (typeof record?.id !== 'string' || !record.id) continue;
          const details = evidenceDescription(record);
          const title = record.summary || record.id;
          entries.push({
            key: 'proof:' + state.selectedRepoId + ':' + record.kind + ':' + record.id,
            kind: 'proof',
            navigation_only: true,
            label: title,
            scope: details.scope,
            fields: evidenceSearchFields(record, details),
            action: () => openInspector('proof', title, record, 'quick-jump'),
          });
        }
      }

      const hits = filterNavigationPaletteEntries(entries, state.cmdkQuery);
      for (const hit of hits) {
        const btn = createEl(doc, 'button', 'dm-cmdk-item');
        btn.type = 'button';
        btn.setAttribute('role', 'option');
        btn.setAttribute('data-quick-jump-focus', hit.key);
        btn.setAttribute('data-navigation-only', 'true');
        if (hit.scope) btn.setAttribute('data-evidence-scope', hit.scope);
        btn.appendChild(createEl(doc, 'span', '', truncateText(hit.label, 68)));
        btn.appendChild(createEl(doc, 'span', 'dm-badge', hit.scope ? PROOF_SCOPE_LABELS[hit.scope] : hit.badge || hit.kind));
        btn.addEventListener('click', hit.action);
        resultsNode.appendChild(btn);
      }
      if (hits.length === 0) {
        resultsNode.appendChild(createEl(doc, 'div', 'dm-agent-task', 'No matching records.'));
      }
    }

    input.addEventListener('input', (e) => {
      state.cmdkQuery = e.target.value;
      populateResults();
    });
    populateResults();

    modal.addEventListener('keydown', (event) => {
      if (event.key === 'Tab') {
        const controls = Array.from(modal.querySelectorAll('[data-quick-jump-focus]'));
        const first = controls[0];
        const last = controls.at(-1);
        if ((event.shiftKey && doc.activeElement === first) || (!event.shiftKey && doc.activeElement === last)) {
          event.preventDefault();
          (event.shiftKey ? last : first).focus();
        }
        return;
      }
      if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
        const items = Array.from(resultsNode.querySelectorAll('.dm-cmdk-item'));
        if (items.length === 0) return;
        event.preventDefault();
        const curIdx = items.indexOf(doc.activeElement);
        if (event.key === 'ArrowDown') {
          const next = curIdx === -1 ? items[0] : items[(curIdx + 1) % items.length];
          next.focus();
        } else {
          if (curIdx <= 0) input.focus();
          else items[curIdx - 1].focus();
        }
        return;
      }
      if (event.key === 'Enter' && doc.activeElement === input) {
        const firstItem = resultsNode.querySelector('.dm-cmdk-item');
        if (firstItem) {
          event.preventDefault();
          firstItem.click ? firstItem.click() : firstItem.dispatch?.('click');
        }
      }
    });
    backdrop.appendChild(modal);
    return backdrop;
  }

  let lastObservationRenderKey = null;
  let lastObservationRepository = null;

  function workspaceViewKey() {
    return JSON.stringify([state.selectedRepoId, state.lens, state.zoomLevel, state.workView]);
  }

  function captureWorkspaceContinuity() {
    if (!workspaceRef?.querySelectorAll || workspaceRef.getAttribute('data-observation-view') !== workspaceViewKey()) return null;
    const scroll = Array.from(workspaceRef.querySelectorAll('.dm-scroll-view'), (pane) => [pane.scrollLeft, pane.scrollTop]);
    const active = doc.activeElement;
    const filter = active && workspaceRef.contains(active) && active.getAttribute('data-observation-filter');
    return { scroll, focus: filter ? { filter, start: active.selectionStart, end: active.selectionEnd, direction: active.selectionDirection } : null };
  }

  function restoreWorkspaceContinuity(continuity) {
    if (!continuity || state.seatRequired) return;
    const panes = workspaceRef.querySelectorAll('.dm-scroll-view');
    continuity.scroll.forEach(([left, top], i) => {
      if (panes[i]) {
        panes[i].scrollLeft = left;
        panes[i].scrollTop = top;
      }
    });
    if (!continuity.focus || state.cmdkOpen || state.inspector || state.rosterOpen) return;
    const { filter, start, end, direction } = continuity.focus;
    const field = Array.from(workspaceRef.querySelectorAll('[data-observation-filter]'))
      .find((input) => input.getAttribute('data-observation-filter') === filter);
    if (field) {
      field.focus({ preventScroll: true });
      if (start !== null && end !== null) field.setSelectionRange?.(start, end, direction);
    }
  }

  function renderWorkspaceOnly() {
    const continuity = captureWorkspaceContinuity();
    renderWorkspaceContent();
    restoreWorkspaceContinuity(continuity);
  }

  function renderManifoldContext() {
    if (!state.manifoldAvailable || !state.manifoldData || state.manifoldError || state.manifoldAssemblyMode
        || (state.lens === 'evolution' && state.zoomLevel === 0)) return null;
    if (state.manifoldSelectionUnavailable) {
      const notice = createEl(doc, 'div', 'dm-manifold-context', 'The selected component is unavailable at this accepted revision.');
      notice.setAttribute('role', 'status');
      return notice;
    }
    if (state.lens === 'manifold') return null;
    const component = componentAtAcceptedRevision(state.manifoldSelectedComponent);
    const revision = state.manifoldData.selected_rev;
    if (!component || !revision) return null;

    const context = createEl(doc, 'div', 'dm-manifold-context');
    context.setAttribute('role', 'group');
    context.setAttribute('aria-label', 'Accepted component context');
    const identity = createEl(doc, 'span', 'dm-mono-id', component.id + ' · ' + revision.slice(0, 8));
    identity.title = revision;
    context.appendChild(identity);
    const back = createEl(doc, 'button', 'dm-btn', 'Inspect in Manifold');
    back.type = 'button';
    back.setAttribute('data-action', 'return-to-component');
    back.addEventListener('click', () => {
      state.lens = 'manifold';
      openManifoldComponentInspector(component);
      root.querySelector('[data-action="close-component-inspector"]')?.focus({ preventScroll: true });
    });
    context.appendChild(back);
    return context;
  }

  function renderWorkspaceContent() {
    workspaceRef.setAttribute('data-observation-view', workspaceViewKey());
    clearNode(workspaceRef);
    if (state.remoteAuthError) {
      const bar = createEl(doc, 'div', 'dm-banner dm-banner--disconnected');
      bar.setAttribute('role', 'status');
      bar.setAttribute('data-remote-auth-denied', state.remoteAuthError.code);
      const left = createEl(doc, 'div', 'dm-banner-left');
      left.appendChild(createEl(doc, 'span', 'dm-banner-badge', 'REMOTE ACCESS DENIED'));
      left.appendChild(createEl(doc, 'span', '', state.remoteAuthError.message));
      bar.appendChild(left);
      return bar;
    }
    if (state.seatRequired) {
      renderSeatRequiredState(workspaceRef);
      return;
    }
    if (showLocalSetup()) {
      renderLocalSetup(workspaceRef);
      return;
    }
    const partialDiscovery = renderPartialDiscoveryBanner();
    if (partialDiscovery) workspaceRef.appendChild(partialDiscovery);
    const componentContext = renderManifoldContext();
    if (componentContext) workspaceRef.appendChild(componentContext);
    switch (state.lens) {
      case 'manifold':
        renderManifoldLens(workspaceRef);
        break;
      case 'evolution':
        renderEvolutionLens(workspaceRef);
        break;
      case 'cockpit':
        renderCockpitLens(workspaceRef);
        break;
      case 'work':
        renderWorkLens(workspaceRef);
        break;
      case 'pulse':
        renderPulseLens(workspaceRef);
        break;
      case 'topology':
        renderTopologyLens(workspaceRef);
        break;
      case 'proofs':
        renderProofsLens(workspaceRef);
        break;
      case 'context':
        renderContextLens(workspaceRef);
        break;
      case 'coverage':
        renderIntentCoverageLens(workspaceRef);
        break;
      case 'explorer':
        renderExplorerLens(workspaceRef);
        break;
      default:
        renderEvolutionLens(workspaceRef);
    }
  }

  async function loadCloudConnectStatus() {
    if (!state.cloudConnectAvailable || typeof options.cloudConnect.getStatus !== 'function') return;
    state.cloudStatusLoading = true;
    render();
    try {
      const st = await options.cloudConnect.getStatus(state.selectedRepoId);
      if (state.unmounted) return;
      state.cloudStatus = st;
      state.cloudStatusLoading = false;
      render();
    } catch (err) {
      if (state.unmounted) return;
      state.cloudStatusLoading = false;
      state.cloudActionNotice = (err && err.message) ? String(err.message) : 'Unable to check Decapod Cloud status.';
      render();
    }
  }

  function renderCloudProModal() {
    if (!state.cloudModalOpen || !state.cloudConnectAvailable) return null;
    const backdrop = createEl(doc, 'div', 'dm-pro-backdrop');
    backdrop.setAttribute('data-cloud-connect-modal', 'true');
    backdrop.setAttribute('role', 'dialog');
    backdrop.setAttribute('aria-modal', 'true');
    backdrop.setAttribute('aria-label', 'Darkmatter Pro · Team Fleet');
    backdrop.addEventListener('click', (e) => {
      if (e.target === backdrop) {
        closeCloudProModal();
      }
    });

    const card = createEl(doc, 'div', 'dm-pro-modal');
    const st = state.cloudStatus || {};
    const authed = Boolean(st.authenticated);
    const signupUrl = st.signup_url || 'https://decapodlabs.ai/signup/';
    const cloudWebUrl = st.darkmatter_cloud_url || 'https://decapodlabs.ai/darkmatter/';

    const header = createEl(doc, 'div', 'dm-pro-header');
    const titleWrap = createEl(doc, 'div', 'dm-pro-title-wrap');
    const titleRow = createEl(doc, 'div', 'dm-subbar-group');
    titleRow.appendChild(createEl(doc, 'span', 'dm-pro-title', 'Darkmatter Pro'));
    titleRow.appendChild(createEl(doc, 'span', 'dm-badge ' + (authed ? 'dm-badge--emerald' : 'dm-badge--sky'), authed ? 'Darkmatter Pro Connected' : 'Shared Knowledge'));
    titleWrap.appendChild(titleRow);
    titleWrap.appendChild(createEl(doc, 'div', 'dm-pro-subtitle', 'Darkmatter Pro adds shared governed repository knowledge and authorized organizational visibility per repository. Contributor $50/mo ($552/yr) · Observer / Operator $20/mo ($220.80/yr), per person per repository. Personal local workspaces stay free.'));
    header.appendChild(titleWrap);

    const closeBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle dm-btn--icon', '✕');
    closeBtn.type = 'button';
    closeBtn.setAttribute('data-action', 'close-cloud-modal');
    closeBtn.setAttribute('aria-label', 'Close Darkmatter Pro modal');
    closeBtn.addEventListener('click', closeCloudProModal);
    header.appendChild(closeBtn);
    card.appendChild(header);


    const modeBar = createEl(doc, 'div', 'dm-pro-mode-bar');
    const localModeBtn = createEl(doc, 'button', 'dm-pro-mode-opt' + (!state.cloudFleetActive ? ' dm-pro-mode-opt--active' : ''), 'Local Workspace (Free · SQLite)');
    localModeBtn.type = 'button';
    localModeBtn.setAttribute('data-cloud-mode', 'local');
    localModeBtn.addEventListener('click', () => {
      state.cloudFleetActive = false;
      render();
      refresh({ force: true });
    });
    const fleetModeBtn = createEl(doc, 'button', 'dm-pro-mode-opt' + (state.cloudFleetActive ? ' dm-pro-mode-opt--active' : ''), 'Darkmatter Pro (Shared)');
    fleetModeBtn.type = 'button';
    fleetModeBtn.setAttribute('data-cloud-mode', 'cloud');
    fleetModeBtn.addEventListener('click', () => {
      state.cloudFleetActive = true;
      state.cloudActionNotice = authed ? 'Switched local Darkmatter to live Darkmatter Pro shared observation.' : 'Sign in below to view your authorized Darkmatter Pro shared repositories.';
      render();
      if (authed) refresh({ force: true });
    });
    modeBar.appendChild(localModeBtn);
    modeBar.appendChild(fleetModeBtn);
    if (typeof win?.requestAnimationFrame === 'function') {
      win.requestAnimationFrame(() => glidingPills.sync(modeBar, state.cloudFleetActive ? fleetModeBtn : localModeBtn, { scopeKey: 'dm-pro-mode-bar', doc }));
    } else {
      glidingPills.sync(modeBar, state.cloudFleetActive ? fleetModeBtn : localModeBtn, { scopeKey: 'dm-pro-mode-bar', doc, immediate: true });
    }
    card.appendChild(modeBar);
    card.appendChild(createEl(doc, 'div', 'dm-pro-boundary-note', 'Switching view changes observation only. Local repositories remain local-only until you explicitly enroll and enable Darkmatter Pro.'));


    const tabRow = createEl(doc, 'div', 'dm-pro-tabs');
    let activeProTabBtn = null;
    for (const t of [
      { id: 'upgrade', label: '1. Sign up & Connect' },
      { id: 'repos', label: '2. Repositories' },
      { id: 'users', label: '3. Team & Users' },
    ]) {
      const isActProTab = state.cloudModalTab === t.id;
      const tb = createEl(doc, 'button', 'dm-pill-btn' + (isActProTab ? ' dm-pill-btn--active' : ''), t.label);
      tb.type = 'button';
      tb.setAttribute('data-cloud-tab', t.id);
      tb.addEventListener('click', () => {
        state.cloudModalTab = t.id;
        render();
      });
      tabRow.appendChild(tb);
      if (isActProTab) activeProTabBtn = tb;
    }
    if (typeof win?.requestAnimationFrame === 'function') {
      win.requestAnimationFrame(() => glidingPills.sync(tabRow, activeProTabBtn, { scopeKey: 'dm-pro-tabs', doc }));
    } else {
      glidingPills.sync(tabRow, activeProTabBtn, { scopeKey: 'dm-pro-tabs', doc, immediate: true });
    }
    card.appendChild(tabRow);

    const body = createEl(doc, 'div', 'dm-pro-body');
    if (state.cloudModalTab === 'upgrade') {
      const statusBox = createEl(doc, 'div', 'dm-pro-status-row');
      statusBox.appendChild(createEl(doc, 'span', 'dm-mono-id', state.cloudStatusLoading
        ? 'Inspecting DPoP device custody…'
        : (authed
          ? ('Signed in' + (st.account ? ' as ' + st.account : '') + (st.selected_project ? ' · ' + st.selected_project : ''))
          : (st.device_key_present ? 'DPoP device enrolled · sign in to connect' : 'Local-only mode · no Cloud account connected'))));
      const refBtn = createEl(doc, 'button', 'dm-btn dm-btn--subtle', 'Refresh');
      refBtn.type = 'button';
      refBtn.addEventListener('click', () => loadCloudConnectStatus());
      statusBox.appendChild(refBtn);
      body.appendChild(statusBox);

      const ctaRow = createEl(doc, 'div', 'dm-pro-actions');
      const signupLink = createEl(doc, 'a', 'dm-btn dm-btn--active', 'Sign up & Pay \u2192');
      signupLink.href = signupUrl;
      signupLink.target = '_blank';
      signupLink.rel = 'noopener noreferrer';
      signupLink.setAttribute('data-cloud-action', 'signup');
      ctaRow.appendChild(signupLink);

      if (typeof options.cloudConnect.startLogin === 'function') {
        const loginBtn = createEl(doc, 'button', 'dm-btn', authed ? 'Re-authenticate DPoP' : 'Sign in');
        loginBtn.type = 'button';
        loginBtn.setAttribute('data-cloud-action', 'login');
        loginBtn.addEventListener('click', async () => {
          state.cloudActionNotice = 'Starting DPoP Cloud sign-in…';
          render();
          try {
            const res = await options.cloudConnect.startLogin(state.selectedRepoId);
            if (state.unmounted) return;
            state.cloudAuthUrl = (res && res.authorize_url) ? String(res.authorize_url) : '';
            state.cloudActionNotice = (res && res.notice) ? String(res.notice) : 'Cloud login initiated.';
            render();
            loadCloudConnectStatus();
          } catch (err) {
            if (state.unmounted) return;
            state.cloudActionNotice = (err && err.message) ? String(err.message) : 'Cloud login failed.';
            render();
          }
        });
        ctaRow.appendChild(loginBtn);
      }

      if (typeof options.cloudConnect.openBillingPortal === 'function') {
        const billBtn = createEl(doc, 'button', 'dm-btn', 'Billing');
        billBtn.type = 'button';
        billBtn.setAttribute('data-cloud-action', 'billing');
        billBtn.addEventListener('click', async () => {
          try {
            const res = await options.cloudConnect.openBillingPortal(state.selectedRepoId);
            if (state.unmounted) return;
            state.cloudBillingUrl = (res && res.portal_url) ? String(res.portal_url) : signupUrl;
            state.cloudActionNotice = (res && res.notice) ? String(res.notice) : 'Billing portal ready.';
            render();
          } catch (err) {
            if (state.unmounted) return;
            state.cloudActionNotice = (err && err.message) ? String(err.message) : 'Billing portal unavailable.';
            render();
          }
        });
        ctaRow.appendChild(billBtn);
      }
      body.appendChild(ctaRow);

      if (state.cloudAuthUrl) {
        const linkWrap = createEl(doc, 'div', 'dm-pro-callout');
        const a = createEl(doc, 'a', 'dm-btn dm-btn--active', 'Open Browser Sign-In Authorization ->');
        a.href = state.cloudAuthUrl;
        a.target = '_blank';
        a.rel = 'noopener noreferrer';
        a.setAttribute('data-cloud-auth-link', state.cloudAuthUrl);
        linkWrap.appendChild(a);
        body.appendChild(linkWrap);
      }
      if (state.cloudBillingUrl) {
        const bWrap = createEl(doc, 'div', 'dm-pro-callout');
        const ba = createEl(doc, 'a', 'dm-btn', 'Open Verified Billing Portal ->');
        ba.href = state.cloudBillingUrl;
        ba.target = '_blank';
        ba.rel = 'noopener noreferrer';
        bWrap.appendChild(ba);
        body.appendChild(bWrap);
      }
    } else if (state.cloudModalTab === 'repos') {
      const projects = Array.isArray(st.projects) ? st.projects : [];
      if (projects.length === 0) {
        body.appendChild(createEl(doc, 'div', 'dm-pro-subtitle', authed ? 'No Cloud repositories enrolled yet.' : 'Sign in to Decapod Cloud to view enrolled repositories.'));
      } else {
        const list = createEl(doc, 'div', 'dm-pro-list');
        for (const p of projects.slice(0, 12)) {
          const row = createEl(doc, 'div', 'dm-pro-list-row');
          const lbl = typeof p === 'string' ? p : String(p.name || p.canonical_name || p.project_id || 'repository');
          row.appendChild(createEl(doc, 'span', 'dm-mono-id', lbl));
          row.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--emerald', 'Enrolled'));
          list.appendChild(row);
        }
        body.appendChild(list);
      }
      const addRow = createEl(doc, 'div', 'dm-pro-actions');
      const addRepoLink = createEl(doc, 'a', 'dm-btn dm-btn--active', '+ Add Repositories & Subscribe ->');
      addRepoLink.href = signupUrl;
      addRepoLink.target = '_blank';
      addRepoLink.rel = 'noopener noreferrer';
      addRow.appendChild(addRepoLink);
      body.appendChild(addRow);
    } else if (state.cloudModalTab === 'users') {
      const members = Array.isArray(st.members) ? st.members : [];
      if (members.length === 0) {
        body.appendChild(createEl(doc, 'div', 'dm-pro-subtitle', authed ? 'No team members listed yet. Assign a seat slot or open Cloud Admin to add GitHub contributors.' : 'Sign in to Decapod Cloud to view and manage team seats.'));
      } else {
        const list = createEl(doc, 'div', 'dm-pro-list');
        for (const m of members.slice(0, 12)) {
          const row = createEl(doc, 'div', 'dm-pro-list-row');
          const name = typeof m === 'string' ? m : String(m.github_login || m.email || m.member_id || ('Slot #' + (m.slot || '?')));
          row.appendChild(createEl(doc, 'span', 'dm-mono-id', name));
          row.appendChild(createEl(doc, 'span', 'dm-badge dm-badge--neutral', String((m && m.role) || 'member')));
          list.appendChild(row);
        }
        body.appendChild(list);
      }
      const form = createEl(doc, 'div', 'dm-pro-member-form');
      const handleInput = createEl(doc, 'input', 'dm-input');
      handleInput.type = 'text';
      handleInput.placeholder = '@github-handle or seat slot';
      handleInput.value = state.cloudMemberHandle;
      handleInput.setAttribute('aria-label', 'GitHub handle to add');
      handleInput.addEventListener('input', (e) => { state.cloudMemberHandle = e.target.value; });
      form.appendChild(handleInput);

      const addBtn = createEl(doc, 'button', 'dm-btn dm-btn--active', 'Add User');
      addBtn.type = 'button';
      addBtn.setAttribute('data-cloud-action', 'add-member');
      addBtn.addEventListener('click', async () => {
        if (typeof options.cloudConnect.addMember !== 'function') return;
        try {
          const res = await options.cloudConnect.addMember(state.selectedRepoId, {
            handle: state.cloudMemberHandle.trim(),
            project_id: st.selected_project || '',
            slot: /^\d+$/.test(state.cloudMemberHandle.trim()) ? state.cloudMemberHandle.trim() : '',
          });
          if (state.unmounted) return;
          state.cloudActionNotice = (res && res.notice) ? String(res.notice) : 'Team seat request processed.';
          if (res && res.portal_url) state.cloudBillingUrl = String(res.portal_url);
          render();
        } catch (err) {
          if (state.unmounted) return;
          state.cloudActionNotice = (err && err.message) ? String(err.message) : 'Failed to add user.';
          render();
        }
      });
      form.appendChild(addBtn);
      body.appendChild(form);

      const webAdmin = createEl(doc, 'a', 'dm-btn dm-btn--subtle', 'Open Cloud Team Admin ->');
      webAdmin.href = cloudWebUrl;
      webAdmin.target = '_blank';
      webAdmin.rel = 'noopener noreferrer';
      body.appendChild(webAdmin);
    }

    if (state.cloudActionNotice) {
      body.appendChild(createEl(doc, 'div', 'dm-pro-notice', state.cloudActionNotice));
    }
    card.appendChild(body);
    backdrop.appendChild(card);
    return backdrop;
  }

  function render(focusKey = doc.activeElement?.getAttribute('data-evolution-focus')) {
    if (state.unmounted) return;
    if (horizonAssemblyOrigin !== null && (state.lens !== 'manifold' || !state.manifoldAssemblyMode)) {
      restoreAssemblyScope();
      state.manifoldAssemblyMode = false;
    }
    const continuity = captureWorkspaceContinuity();
    const active = doc.activeElement;
    const focusedControl = active && root.contains?.(active) ? active : null;
    const custodyFocus = focusedControl?.getAttribute('data-custody-focus');
    const focusedLens = focusedControl?.getAttribute('data-lens');
    const focusedAction = focusedControl?.getAttribute('data-action');
    const quickJumpFocus = focusedControl?.getAttribute('data-quick-jump-focus');
    const quickJumpSelection = quickJumpFocus === 'query' && Number.isInteger(focusedControl.selectionStart)
      ? [focusedControl.selectionStart, focusedControl.selectionEnd, focusedControl.selectionDirection] : null;
    const quickJumpScroll = state.cmdkOpen ? overlayRegion.querySelector('.dm-cmdk-results')?.scrollTop : null;
    root.setAttribute('data-theme', state.theme);
    root.setAttribute('data-density', state.density);
    root.setAttribute('data-reduced-motion', String(state.reducedMotion));

    clearNode(headerRegion);
    const banner = renderBanner();
    if (banner) headerRegion.appendChild(banner);
    headerRegion.appendChild(renderTopbar());

    renderWorkspaceContent();
    if (workspaceShell && amnionPanelNode) {
      const showAmnion = state.amnionOpen && amnionAvailableForSource();
      workspaceShell.className = 'dm-workspace-shell' + (showAmnion ? ' dm-workspace-shell--amnion-open' : '');
      if (showAmnion && amnionPanelNode.parentNode !== workspaceShell) {
        workspaceShell.appendChild(amnionPanelNode);
      } else if (!showAmnion && amnionPanelNode.parentNode === workspaceShell) {
        workspaceShell.removeChild(amnionPanelNode);
      }
    }

    clearNode(overlayRegion);
    const agentsDrawer = renderAgentsDrawer();
    if (agentsDrawer) overlayRegion.appendChild(agentsDrawer);

    const inspector = renderInspectorDrawer();
    if (inspector) overlayRegion.appendChild(inspector);

    const modal = renderCmdKModal();
    const proModal = renderCloudProModal();
    const activeModal = modal || proModal;
    headerRegion.inert = Boolean(activeModal);
    (workspaceShell || workspaceRef).inert = Boolean(activeModal);
    if (modal) {
      if (agentsDrawer) agentsDrawer.inert = true;
      if (inspector) inspector.inert = true;
      overlayRegion.appendChild(modal);
      const query = modal.querySelector('[data-quick-jump-focus="query"]');
      const target = Array.from(modal.querySelectorAll('[data-quick-jump-focus]'))
        .find((control) => control.getAttribute('data-quick-jump-focus') === quickJumpFocus) || query;
      if (quickJumpScroll != null) modal.querySelector('.dm-cmdk-results').scrollTop = quickJumpScroll;
      target.focus({ preventScroll: true });
      if (target === query && quickJumpSelection) query.setSelectionRange?.(...quickJumpSelection);
    } else {
      quickJumpInvoker = null;
    }
    if (proModal) {
      if (agentsDrawer) agentsDrawer.inert = true;
      if (inspector) inspector.inert = true;
      overlayRegion.appendChild(proModal);
    }
    restoreWorkspaceContinuity(continuity);

    if (!modal && !proModal && !focusEvolutionControl(focusKey)) {
      if (custodyFocus) {
        const replacement = Array.from(root.querySelectorAll('[data-custody-focus]'))
          .find((node) => node.getAttribute('data-custody-focus') === custodyFocus);
        replacement?.focus({ preventScroll: true });
      } else if (LENSES.some((lens) => lens.id === focusedLens)) {
        headerRegion.querySelector('[data-lens="' + focusedLens + '"]')?.focus({ preventScroll: true });
      } else if (['return-to-component', 'close-component-inspector', 'assembly-back', 'horizon-assembly'].includes(focusedAction)) {
        const replacement = root.querySelector('[data-action="' + focusedAction + '"]') ||
          headerRegion.querySelector('[data-lens="' + state.lens + '"]');
        replacement?.focus({ preventScroll: true });
      }
    }
  }

  render();
  refresh();
  subscribeToSnapshot();
  if (state.manifoldAssemblyMode && typeof options.fetchAssembly === 'function' && !state.assemblyData) {
    refreshAssembly();
  }
  if (state.lens === 'pulse' && typeof options.fetchActivity === 'function' && !state.activityData) {
    refreshActivity();
  }
  if (typeof options.fetchManifold === 'function' && (state.lens === 'manifold' || !state.manifoldData)) {
    refreshManifold();
  } else if (state.manifoldData) {
    reconcileManifoldSelection();
    openInitialManifoldInspection();
    render();
  }
  if (typeof options.fetchExplorer === 'function' && state.lens === 'explorer' && !state.explorerData) {
    refreshExplorer();
  }
  if (typeof options.fetchEvolutionCapsules === 'function' && state.lens === 'evolution' && !state.liveCapsulesData) {
    refreshLiveEvolutionCapsules();
  }

  if (pollMs > 0) {
    state.pollTimer = setInterval(() => {
      if (!state.unmounted) refresh();
    }, pollMs);
  }

  return {
    refresh,
    refreshActivity,
    toggleActivityFreeze,
    refreshManifold,
    refreshExplorer,
    refreshEvolutionMap,
    refreshAssembly,
    refreshAtlas,
    setAtlasScope,
    setWorkView(view) {
      if (['board', 'list', 'execution'].includes(view)) {
        state.workView = view;
        renderWorkspaceOnly();
      }
    },
    setCrossHarnessOptIn(enabled) {
      state.crossHarnessOptIn = Boolean(enabled);
      state.crossHarnessWindowOffset = 0;
      renderWorkspaceOnly();
    },
    getCrossHarnessState() {
      return {
        workView: state.workView,
        optIn: state.crossHarnessOptIn,
        mode: state.crossHarnessMode,
        sessionId: state.crossHarnessSessionId,
        copiedRef: state.crossHarnessCopiedRef,
        windowOffset: state.crossHarnessWindowOffset,
      };
    },
    setEvolutionView(view) {
      if (['capsules', 'map', 'canvas', 'list', 'delivery'].includes(view)) {
        state.evolutionView = view;
        renderWorkspaceOnly();
        if (view === 'map' && typeof options.fetchEvolutionMap === 'function' && !state.evolutionMapData && !state.evolutionMapLoading) {
          refreshEvolutionMap();
        }
      }
    },
    refreshLiveEvolutionCapsules,
    setEvolutionBaselineRef,
    setAssemblyMode,
    setRepository,
    setRepositories,
    setHorizon,
    setZoomLevel,
    setLens,
    setManifoldRev,
    setManifoldIsolate,
    setManifoldView(v) {
      if (['network', 'matrix', 'territory', 'lineage', 'strata'].includes(v)) {
        state.manifoldView = v;
        renderWorkspaceOnly();
      }
    },
    setManifoldPerspective(p) {
      if (['accepted', 'emerging', 'proposed'].includes(p)) {
        state.manifoldPerspective = p;
        renderWorkspaceOnly();
      }
    },
    toggleManifoldCompare,
    openManifoldComponentInspector,
    openManifoldEdgeInspector,
    openManifoldCollisionInspector,
    setTheme,
    setDensity,
    setReducedMotion,
    openQuickJump,
    closeQuickJump,
    openInspector,
    toggleAmnion,
    getState() {
      return {
        lens: state.lens,
        theme: state.theme,
        density: state.density,
        reducedMotion: state.reducedMotion,
        cmdkOpen: state.cmdkOpen,
        selectedRepoId: state.selectedRepoId,
        amnionAvailable: state.amnionAvailable,
        amnionOpen: state.amnionOpen,
        amnionAttention: state.amnionAttention,
        manifoldAvailable: state.manifoldAvailable,
        manifoldView: state.manifoldView,
        manifoldPerspective: state.manifoldPerspective,
        manifoldRev: state.manifoldRev,
        manifoldCompareMode: state.manifoldCompareMode,
        manifoldCompareRev: state.manifoldCompareRev,
        manifoldIsolated: state.manifoldIsolated,
        manifoldSelectedComponent: state.manifoldSelectedComponent,
        atlasScope: state.atlasScope,
        atlasScopeId: state.atlasScopeId,
        atlasRetainedIntents: state.atlasRetainedIntents.slice(),
        atlasRetainedEvidence: state.atlasRetainedEvidence.slice(),
        explorerAvailable: state.explorerAvailable,
        explorerWorktree: state.explorerWorktree,
        explorerStateFilter: state.explorerStateFilter,
        explorerSelectedPath: state.explorerSelectedPath,
        evolutionView: state.evolutionView,
        evolutionMapZoom: state.evolutionMapZoom,
        evolutionMapPanX: state.evolutionMapPanX,
        evolutionMapPanY: state.evolutionMapPanY,
        evolutionMapDisclosure: state.evolutionMapDisclosure,
        evolutionMapCapsuleId: state.evolutionMapCapsuleId,
        evolutionMapFocusId: state.evolutionMapFocusId,
        evolutionMapRelationKind: state.evolutionMapRelationKind,
        liveCapsulesBaselineRef: state.liveCapsulesBaselineRef,
      };
    },
    clearProtectedState({ reason = 'sign_out' } = {}) {
      if (state.unmounted) return;
      unsubscribeSnapshot();
      cancelInFlight();
      if (state.constellationAbortCtrl) {
        try { state.constellationAbortCtrl.abort(reason); } catch (_) {   }
        state.constellationAbortCtrl = null;
      }
      state.snapshot = normalizeSnapshot({
        source: { mode: 'disconnected', freshness: 'disconnected', repository: '', watermark: '0', notice: `Cleared protected state (${reason}).` },
      });
      state.repositories = [];
      state.selectedRepoId = '';
      state.selectedTaskId = null;
      state.inspectorOpen = false;
      state.activityData = null;
      state.activityEvents = [];
      state.activityHasMore = false;
      state.activityNextCursor = '';
      state.constellationData = null;
      state.evolutionMapData = null;
      state.liveCapsulesData = null;
      state.remoteAuthError = null;
      state.seatRequired = false;
      state.seatNotice = '';
      state.crossHarnessRemoteData = null;
      state.crossHarnessOptIn = false;
      state.crossHarnessCopiedRef = '';
      state.crossHarnessSessionId = '';
      state.crossHarnessWindowOffset = 0;
      render();
    },
    unmount() {
      state.unmounted = true;
      glidingPills.destroy();
      affectiveSurfaces.destroy();
      manifoldPulse.destroy();
      if (inspectorRevealCtrl) {
        try { inspectorRevealCtrl.destroy(); } catch (_) {}
        inspectorRevealCtrl = null;
      }
      unsubscribeSnapshot();
      cancelInFlight();
      if (state.constellationAbortCtrl) {
        try { state.constellationAbortCtrl.abort(); } catch (_) {   }
        state.constellationAbortCtrl = null;
      }
      if (amnionCustodyRefreshTimer) {
        clearTimeout(amnionCustodyRefreshTimer);
        amnionCustodyRefreshTimer = null;
      }
      if (amnionCtrl && typeof amnionCtrl.unmount === 'function') {
        try { amnionCtrl.unmount(); } catch (_) {   }
        amnionCtrl = null;
      }
      if (state.pollTimer) {
        clearInterval(state.pollTimer);
        state.pollTimer = null;
      }
      if (win && typeof win.removeEventListener === 'function') {
        win.removeEventListener('keydown', onKeyDown);
      }
      clearNode(container);
    },
  };
}

if (typeof globalThis !== 'undefined') {
  globalThis.Darkmatter = {
    mount: mountDarkmatter,
    VERSION,
    DESIGN_SYSTEM_CONTRACT,
    SEMANTIC_STATUS_TOKENS,
    VERIFICATION_EVIDENCE_PROJECTION_SCHEMA,
    VERIFICATION_EVIDENCE_STATES,
    VERIFICATION_EVIDENCE_STATE_META,
    projectVerificationEvidenceRecord,
    projectVerificationEvidenceBatch,
    WORK_INSPECTION_SCHEMA,
    WORK_INTERVENTION_CATEGORIES,
    projectWorkInspection,
    CROSS_HARNESS_INSPECTION_SCHEMA,
    CROSS_HARNESS_SPAN_KINDS,
    CROSS_HARNESS_METRIC_QUALITIES,
    CROSS_HARNESS_COST_BASES,
    CROSS_HARNESS_READONLY_GUARD,
    buildRedactedStableRef,
    buildCrossHarnessCausalTree,
    projectCrossHarnessExecution,
    buildSynthetic25kCrossHarnessFixture,
    classifySemanticStatus,
    createSemanticBadge,
    renderStatePanel,
    EXPERIENTIAL_MOTION_SCHEMA,
    SPRING_PRESETS,
    prefersReducedMotion,
    stepSpring,
    createSpringValue,
    createSpringGroup,
    createGlidingPillController,
    installAffectiveSurfaceDelegation,
    triggerSpringReveal,
    createKineticPulseController,
    tokenizeCopySnippet,
    copyTextWithFallback,
    createMachinedCopyBar,
    SOURCE_READ_CLASSIFICATIONS,
    classifySourceReadError,
    executeBoundedSourceRead,
    WorkspaceStore,
  };
}
