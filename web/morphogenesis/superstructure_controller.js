import { copyTextWithFallback } from './workspace_substrate.js';
import {
  CAPSULE_CAPTION_SCHEMA,
  EPISTEMIC_TIER_GRAMMAR,
  PRESENTATION_CONTRACT_VERSION,
  buildLocalInterventionPreview,
  buildRuntimeCapabilities,
  createSubjectRef,
  createViewerState,
  deriveSupervisoryDisplayPosture,
  evaluateStreamHorizon,
  pinBaselineSnapshot,
  placeNonOverlappingLabel,
  projectSupervisoryMarkers,
  rectsOverlap,
  resolveEntityEpistemicCaption,
  selectEntity,
  switchMode,
} from './morphogenesis.js';
import {
  QUALITY_PRESETS,
  SUPERSTRUCTURE_ENGINE_CONTRACT,
  SUPERSTRUCTURE_VERSION,
  VISUAL_DESIGNS,
  WebGL2SpecimenEngine,
  buildAmnionAuthorityChain,
  buildAmnionObservationContext,
  buildScopedGovernedIntent,
  projectWorldToScreen,
} from './webgl2_engine.js';
import {
  ANALYTICAL_FIELD_MAP,
  SPATIAL_QUESTIONS,
  buildHistoricalFreezeGuard,
  buildSpatialContextEnvelope,
  createEpochGuard,
  executeSpatialQuery,
  formatStructuralDiffChips,
} from './spatial_query.js';
import {
  composeExpr,
  createAtom,
  createReasoningHistory,
  evaluateComparativeExperimentLocal,
  evaluateReasoningLocal,
  evaluateSpatialLasso,
  formatExprFormula,
  formatFourRealityName,
  pushReasoningExpr,
  redoExpr,
  undoExpr,
  validateReasoningExpr,
} from './reasoning_algebra.js';
import {
  DEFAULT_OBJECTIVES,
  OBJECTIVE_REGISTRY,
  PARETO_GUARDRAIL_TEXT,
  PARETO_NON_OPTIMALITY_STATEMENT,
  SENSITIVITY_SIGMA_DEFAULT,
  buildDesignSpaceAmnionBrief,
  compareAlternatives,
  computeSensitivityOverlayFromSpectrum,
  computeTemporalDesignSpaceDrift,
  evaluateLocalCounterfactual,
  evaluateLocalCrossRepoFusion,
  evaluateLocalDesignSpace,
  evaluateLocalSensitivitySpectrum,
  evaluateLocalSurgicalTopology,
} from './design_space.js';
import {
  COUNTERFACTUAL_BANNER_TEXT,
  buildArticulationFulcrumProgram,
  buildDesignSpaceEvalProgram,
  buildMFASCounterfactualProgram,
  evaluateLocalReasoningProgram,
  validateReasoningProgram,
} from './reasoning_program.js';
import {
  SPLIT_DEFAULT_RATIO,
  SPLIT_MODES,
  SplitLensController,
  getSplitPaneContracts,
} from './split_comparator.js';
import { mountWorkspace, WORKSPACE_SHELL_CONTRACT } from './workspace_shell.js';
import {
  FORBIDDEN_PRIVATE_SUMMARY_KEYS,
  OBSERVATION_INTEGRITY_CONTRACT,
  reconcileObservationIntegrityState,
  rejectMixedRevisionGeneration,
  verifySourceFreeStructuralSummary,
} from './workspace_substrate.js';

export {
  SUPERSTRUCTURE_VERSION,
  SUPERSTRUCTURE_ENGINE_CONTRACT,
  PARETO_NON_OPTIMALITY_STATEMENT,
  OBSERVATION_INTEGRITY_CONTRACT,
  FORBIDDEN_PRIVATE_SUMMARY_KEYS,
  reconcileObservationIntegrityState,
  rejectMixedRevisionGeneration,
  verifySourceFreeStructuralSummary,
};
export { mountWorkspace, WORKSPACE_SHELL_CONTRACT };

export const SUPERSTRUCTURE_HOST_CONTRACT_VERSION = 'darkmatter.superstructure.host.v1';


export const SHARED_FRONTEND_FILE_COUNT = 17;

export const DEFAULT_VISIBLE_CHROME_IDS = Object.freeze([
  'dm-gl-canvas',
  'dm-2d-canvas',
  'dm-repo-btn',
  'dm-quickjump-btn',
  'dm-amnion-btn',
  'dm-app-menu-btn',
]);

const ALL_MODES = Object.freeze(['mesh', 'voxel', 'decompose', 'schematic', 'structure']);

const REQUIRED_HANDLE_METHODS = Object.freeze([
  'updateAdapterData',
  'setRepository',
  'setTheme',
  'setOptions',
  'clearProtectedState',
  'resize',
  'unmount',
  'getStateSnapshot',
]);








export function validateSuperstructureConformance(candidate = {}) {
  const errors = [];
  if (!candidate || typeof candidate !== 'object') {
    return { ok: false, version: '', errors: ['conformance candidate must be a non-null object'] };
  }

  const version = String(candidate.version || candidate.VERSION || candidate.darkmatter_version || '');
  const contract = candidate.engineContract
    || candidate.engine_contract
    || candidate.SUPERSTRUCTURE_ENGINE_CONTRACT
    || candidate.diagnostics?.engineContract
    || (typeof candidate.getEngineContract === 'function' ? candidate.getEngineContract() : null);

  if (!contract || typeof contract !== 'object') {
    errors.push('missing SUPERSTRUCTURE_ENGINE_CONTRACT (darkmatter.superstructure.engine.v1)');
  } else {
    if (contract.schema_version !== SUPERSTRUCTURE_ENGINE_CONTRACT.schema_version) {
      errors.push(`engine contract schema_version mismatch: expected ${SUPERSTRUCTURE_ENGINE_CONTRACT.schema_version}, got ${String(contract.schema_version || '')}`);
    }
    if (contract.engine_id !== SUPERSTRUCTURE_ENGINE_CONTRACT.engine_id) {
      errors.push(`engine_id mismatch: expected ${SUPERSTRUCTURE_ENGINE_CONTRACT.engine_id}, got ${String(contract.engine_id || '')}`);
    }
    if (contract.renderer_family !== SUPERSTRUCTURE_ENGINE_CONTRACT.renderer_family) {
      errors.push(`renderer_family mismatch: expected ${SUPERSTRUCTURE_ENGINE_CONTRACT.renderer_family}, got ${String(contract.renderer_family || '')}`);
    }
    const caps = Array.isArray(contract.capabilities) ? contract.capabilities : [];
    for (const reqCap of SUPERSTRUCTURE_ENGINE_CONTRACT.capabilities) {
      if (!caps.includes(reqCap)) {
        errors.push(`missing required engine capability: ${reqCap}`);
      }
    }
  }

  if (candidate.mountSuperstructure !== undefined && typeof candidate.mountSuperstructure !== 'function') {
    errors.push('mountSuperstructure export must be a function');
  }

  if (candidate.handle) {
    for (const method of REQUIRED_HANDLE_METHODS) {
      if (typeof candidate.handle[method] !== 'function') {
        errors.push(`mounted Superstructure handle missing method: ${method}`);
      }
    }
    if (!candidate.handle.diagnostics || typeof candidate.handle.diagnostics !== 'object') {
      errors.push('mounted Superstructure handle missing diagnostics object');
    } else if (candidate.handle.diagnostics.canvasMountCount !== 1) {
      errors.push(`persistent single-canvas invariant violated: canvasMountCount=${String(candidate.handle.diagnostics.canvasMountCount)}`);
    }
  }

  if (candidate.manifest) {
    const m = candidate.manifest;
    if (m.schema_version !== 'darkmatter.shared_frontend.manifest.v1') {
      errors.push(`manifest schema_version mismatch: ${String(m.schema_version || '')}`);
    }
    if (!m.engine_contract || m.engine_contract.engine_id !== SUPERSTRUCTURE_ENGINE_CONTRACT.engine_id) {
      errors.push('manifest engine_contract missing or mismatched');
    }
    const filesObj = m.files && typeof m.files === 'object' ? m.files : null;
    if (!filesObj || Object.keys(filesObj).length !== SHARED_FRONTEND_FILE_COUNT) {
      errors.push(`manifest must declare exactly the ${SHARED_FRONTEND_FILE_COUNT} allowlisted shared frontend files`);
    }
    if (candidate.expectedDigests && filesObj) {
      for (const [name, expectedSha] of Object.entries(candidate.expectedDigests)) {
        const entry = filesObj[name];
        if (!entry || entry.sha256 !== expectedSha) {
          errors.push(`manifest digest mismatch for ${name}`);
        }
      }
    }
  }

  return {
    ok: errors.length === 0,
    version,
    errors,
  };
}

function truncateText(str, maxLen) {
  const s = String(str || '').trim();
  if (s.length <= maxLen) return s;
  return s.slice(0, Math.max(1, maxLen - 1)) + '...';
}

function formatBytes(n) {
  const v = Number(n) || 0;
  if (v < 1024) return `${v} B`;
  if (v < 1024 * 1024) return `${(v / 1024).toFixed(1)} KB`;
  return `${(v / (1024 * 1024)).toFixed(2)} MB`;
}

function formatShortDate(iso) {
  const s = String(iso || '');
  return s.length >= 10 ? s.slice(0, 10) : s;
}

function proofCategory(entity) {
  const f = entity?.fields || {};
  const app = String(f.proof_applicability || '').toLowerCase();
  const st = String(entity?.epistemic_state || '').toLowerCase();
  const flags = Array.isArray(entity?.epistemic_flags) ? entity.epistemic_flags : [];
  if (flags.includes('contradictory') || flags.includes('mismatched_fence') || flags.includes('revoked') || st === 'failed' || st === 'denied' || st === 'contradictory') return 'error';
  if (app === 'currently_applicable' || app === 'current_verified' || st === 'verified') return 'verified';
  if (app === 'historical_only' || app === 'stale_candidate' || app === 'unverified' || st === 'stale' || st === 'expired' || st === 'claimed_unverified' || flags.includes('stale') || flags.includes('unverified')) return 'stale';
  if (entity?.authority === 'authoritative_operational') return 'authoritative';
  if (entity?.authority === 'advisory_knowledge' || entity?.authority === 'derived_cache' || entity?.authority === 'service_metadata') return 'advisory';
  return 'neutral';
}

function proofLabel(entity) {
  const f = entity?.fields || {};
  if (f.change_kind) return String(f.change_kind);
  if (f.proof_applicability) return String(f.proof_applicability);
  if (entity?.epistemic_state) return String(entity.epistemic_state);
  return entity?.coverage || 'observed';
}

export function codebaseMeshToScene(mesh, overlay) {
  if (!mesh) return null;
  const rev = mesh.revision || {};
  const overlayByComp = new Map();
  for (const b of overlay?.bindings || []) {
    overlayByComp.set(b.component_id, b);
  }

  const layerToStratum = {
    governance: 'seed',
    data: 'root',
    domain: 'growth',
    interface: 'growth',
    surface: 'living_object',
    verification: 'living_object',
  };
  const layerToAuthority = {
    interface: 'authoritative_operational',
    domain: 'artifact_ref',
    data: 'immutable_history',
    governance: 'authored_input',
    verification: 'assertion',
    surface: 'canonical_record',
  };

  const entities = (mesh.components || []).map((c) => {
    const ck = c.change_kind || 'unchanged';
    let epistemicState = ck;
    let proofApp = '';
    const flags = [];
    if (c.in_cycle) flags.push('source_dependency_cycle');
    if (ck === 'added' || ck === 'renamed_exact_git' || ck === 'split' || ck === 'merged') {
      epistemicState = 'verified';
      proofApp = 'currently_applicable';
    } else if (ck === 'modified' || ck === 'renamed_derived_ambiguous') {
      epistemicState = 'stale';
    } else if (ck === 'removed') {
      epistemicState = 'revoked';
      flags.push('revoked');
    }
    const ov = overlayByComp.get(c.id) || null;
    return {
      canonical_id: c.canonical_id,
      key: { kind: 'source_component', id: c.id, repo_scope: mesh.repo_scope || mesh.repository || '' },
      label: c.name || c.id,
      subtitle: `${c.language || 'source'} · ${c.file_count || 0} files · ${formatBytes(c.source_bytes)}`,
      stratum: layerToStratum[c.layer] || 'growth',
      authority: layerToAuthority[c.layer] || 'artifact_ref',
      coverage: 'observed',
      epistemic_state: epistemicState,
      in_cycle: Boolean(c.in_cycle),
      epistemic_flags: flags,
      provenance: {
        carrier: 'git_committed_tree',
        source_location: c.path || c.id,
        primary_key: `${rev.short_sha || 'HEAD'}:${c.id}`,
      },
      fields: {
        change_kind: ck,
        correspondence_basis: c.correspondence_basis || '',
        relocated_from: c.relocated_from || [],
        layer: c.layer || 'domain',
        language: c.language || 'other',
        file_count: c.file_count || 0,
        source_bytes: c.source_bytes || 0,
        delta_files: c.delta_files || 0,
        delta_bytes: c.delta_bytes || 0,
        interfaces: c.interfaces || [],
        files: c.files || [],
        proof_applicability: proofApp,
        governance_overlay: ov,
      },
    };
  });

  const edges = (mesh.edges || []).map((ed) => ({
    edge_id: ed.edge_id,
    from_canonical_id: ed.from_canonical_id,
    to_canonical_id: ed.to_canonical_id,
    edge_kind: ed.edge_kind || 'import',
    basis: ed.basis || 'explicit_fk',
    in_cycle: Boolean(ed.in_cycle),
    change_kind: ed.change_kind || 'unchanged',
    evidence_refs: ed.evidence_refs || [],
  }));

  return {
    schema_version: 'darkmatter.scene.v1',
    observed_at: mesh.generated_at || new Date().toISOString(),
    source: {
      mode: 'git_codebase_mesh',
      snapshot_id: rev.sha || 'HEAD',
      repo_scope: mesh.repo_scope || mesh.repository || '',
      repository_name: (mesh.repository || '').split('/').pop() || mesh.repository || 'Repository',
      branch: mesh.default_branch || 'main',
      observed_head_sha: rev.sha || '',
      read_only: true,
      coverage: mesh.anchor?.is_shallow ? 'partial' : 'observed',
    },
    entities,
    edges,
    events: [],
    event_streams: [],
    collections: [],
    findings: [],
    _codebaseMesh: mesh,
    _codebaseOverlay: overlay || null,
  };
}

function normalizeCapabilities(adapter) {
  const raw = (adapter && typeof adapter.getCapabilities === 'function')
    ? (adapter.getCapabilities() || {})
    : {};
  const surface = raw.surface || adapter?.surface || 'local_desktop';
  return {
    surface,
    label: raw.label || (surface === 'signed_out_preview'
      ? 'Preview · Reference Architecture (Non-Customer)'
      : (surface === 'hosted_cloud' || surface === 'cloud_hosted' ? 'Cloud Read-Only' : 'Local Desktop')),
    shortLabel: raw.shortLabel || (surface === 'signed_out_preview'
      ? 'Preview'
      : (surface === 'hosted_cloud' || surface === 'cloud_hosted' ? 'Cloud' : 'Local')),
    detail: raw.detail || '',
    sourceFree: Boolean(raw.sourceFree ?? adapter?.sourceFree ?? (surface !== 'local_desktop')),
    localExecutionAvailable: Boolean(raw.localExecutionAvailable ?? adapter?.localExecutionAvailable ?? (surface === 'local_desktop')),
    amnionStatus: raw.amnionStatus || (surface === 'local_desktop' ? 'available' : (surface === 'signed_out_preview' ? 'preview_only' : 'local_required')),
    cloudStatus: raw.cloudStatus || (surface === 'signed_out_preview' ? 'preview_reference' : (surface === 'local_desktop' ? 'local_only' : 'hosted_managed')),
    classicViewHref: typeof raw.classicViewHref === 'string' && raw.classicViewHref.trim() ? raw.classicViewHref.trim() : null,
    canInitializeRepo: Boolean(raw.canInitializeRepo),
  };
}

export function mountSuperstructure({ rootEl, adapter, initialOptions = {} } = {}) {
  if (!rootEl) {
    throw new Error('mountSuperstructure requires a rootEl container');
  }

  const doc = rootEl.ownerDocument || (typeof document !== 'undefined' ? document : null);
  const win = doc?.defaultView || (typeof window !== 'undefined' ? window : null);
  if (!doc) {
    throw new Error('mountSuperstructure requires a document environment');
  }

  function el(tag, className, text) {
    const node = doc.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  }

  function clearNode(node) {
    while (node && node.firstChild) node.removeChild(node.firstChild);
  }

  function addListener(target, event, handler, opts = {}) {
    if (!target || typeof target.addEventListener !== 'function') return;
    target.addEventListener(event, handler, { ...opts, signal: mountAbort.signal });
  }

  const mountAbort = new AbortController();
  let dataAbort = new AbortController();
  let activeAdapter = adapter || {};
  let unmounted = false;
  let canvasMountCount = 0;
  let unsubscribeEvents = null;
  let resizeRafId = 0;
  let drawRafId = 0;

  const opts = {
    syncUrlHash: Boolean(initialOptions.syncUrlHash),
    syncDocumentTheme: initialOptions.syncDocumentTheme !== false,
    autoBoot: initialOptions.autoBoot !== false,
    theme: initialOptions.theme || '',
    perspective: initialOptions.perspective || '',
    quality: initialOptions.quality || '',
    mode: initialOptions.mode || '',
    repo: initialOptions.repo || '',
    rev: initialOptions.rev || '',
    compare: initialOptions.compare || '',
    field: initialOptions.field || '',
    stratum: initialOptions.stratum || '',
    hostMenuActions: Array.isArray(initialOptions.hostMenuActions) ? initialOptions.hostMenuActions : null,
    estateSwitchers: Array.isArray(initialOptions.estateSwitchers) ? initialOptions.estateSwitchers : null,
    hostIdentity: initialOptions.hostIdentity && typeof initialOptions.hostIdentity === 'object' ? initialOptions.hostIdentity : null,
    buildInfo: initialOptions.buildInfo && typeof initialOptions.buildInfo === 'object' ? initialOptions.buildInfo : null,
    onAddRepositories: typeof initialOptions.onAddRepositories === 'function' ? initialOptions.onAddRepositories : null,
  };

  const urlParams = (opts.syncUrlHash && win?.location?.search)
    ? new URLSearchParams(win.location.search)
    : new URLSearchParams();

  const motionMql = win && typeof win.matchMedia === 'function'
    ? win.matchMedia('(prefers-reduced-motion: reduce)')
    : null;
  const prefersReducedMotion = Boolean(motionMql && motionMql.matches);


  clearNode(rootEl);
  const rootContainer = el('div', 'dm-superstructure-root');
  rootContainer.setAttribute('data-superstructure-version', SUPERSTRUCTURE_VERSION);

  const stageEl = el('main', 'dm-stage');
  stageEl.setAttribute('role', 'main');
  stageEl.setAttribute('aria-label', 'Darkmatter Superstructure 3D Canvas');
  rootContainer.appendChild(stageEl);


  const glCanvas = el('canvas', 'dm-gl-canvas');
  glCanvas.id = 'dm-gl-canvas';
  glCanvas.setAttribute('aria-hidden', 'true');
  stageEl.appendChild(glCanvas);

  const canvas = el('canvas', 'dm-2d-canvas');
  canvas.id = 'dm-2d-canvas';
  canvas.tabIndex = 0;
  canvas.setAttribute(
    'aria-label',
    'Interactive Darkmatter Superstructure 3D Canvas. Drag or Arrow keys to orbit, Shift+drag to pan, scroll or +/- to zoom, Q for Spatial Reasoning, Cmd+K for Search, Cmd+J for Amnion.',
  );
  stageEl.appendChild(canvas);
  canvasMountCount = 1;

  const ctx = typeof canvas.getContext === 'function' ? canvas.getContext('2d') : null;


  const topLeftBar = el('header', 'dm-float-tl');
  topLeftBar.setAttribute('role', 'banner');
  topLeftBar.setAttribute('aria-label', 'Repository Selector and Command Search');
  stageEl.appendChild(topLeftBar);


  const repoWrap = el('div', 'dm-repo-wrap');
  const repoBtn = el('button', 'dm-hair-btn dm-repo-btn');
  repoBtn.type = 'button';
  repoBtn.id = 'dm-repo-btn';
  repoBtn.setAttribute('aria-haspopup', 'listbox');
  repoBtn.setAttribute('aria-expanded', 'false');
  const repoDot = el('span', 'dm-status-dot');
  repoDot.id = 'dm-repo-dot';
  repoDot.setAttribute('aria-hidden', 'true');
  const repoNameEl = el('span', 'dm-repo-name', 'Repositories');
  repoNameEl.id = 'dm-repo-name';
  const repoRefEl = el('span', 'dm-repo-ref');
  repoRefEl.id = 'dm-repo-ref';
  const repoCaret = el('span', 'dm-caret', '▾');
  repoCaret.setAttribute('aria-hidden', 'true');
  repoBtn.appendChild(repoDot);
  repoBtn.appendChild(repoNameEl);
  repoBtn.appendChild(repoRefEl);
  repoBtn.appendChild(repoCaret);
  repoWrap.appendChild(repoBtn);

  const repoMenu = el('div', 'dm-popover dm-repo-menu');
  repoMenu.id = 'dm-repo-menu';
  repoMenu.hidden = true;
  repoMenu.setAttribute('role', 'listbox');
  repoMenu.setAttribute('aria-label', 'Authorized Repositories');
  repoWrap.appendChild(repoMenu);
  topLeftBar.appendChild(repoWrap);


  const quickJumpBtn = el('button', 'dm-hair-btn');
  quickJumpBtn.type = 'button';
  quickJumpBtn.id = 'dm-quickjump-btn';
  quickJumpBtn.title = 'Search & Commands (Cmd+K / Ctrl+K)';
  quickJumpBtn.setAttribute('aria-keyshortcuts', 'Meta+K Control+K');
  quickJumpBtn.setAttribute('aria-label', 'Search and Commands');
  quickJumpBtn.appendChild(el('span', '', 'Search'));
  quickJumpBtn.appendChild(el('span', 'dm-kbd', '⌘K'));
  topLeftBar.appendChild(quickJumpBtn);


  const fixtureBanner = el('div', 'dm-fixture-banner');
  fixtureBanner.id = 'dm-fixture-banner';
  fixtureBanner.setAttribute('role', 'status');
  fixtureBanner.setAttribute('aria-live', 'polite');
  fixtureBanner.hidden = true;
  fixtureBanner.appendChild(el('span', 'dm-fixture-badge', 'OFFLINE FIXTURE'));
  fixtureBanner.appendChild(el('span', 'dm-fixture-text', 'Demonstration data · NOT live repository truth'));
  stageEl.appendChild(fixtureBanner);


  const topRightBar = el('div', 'dm-float-tr');
  topRightBar.setAttribute('role', 'region');
  topRightBar.setAttribute('aria-label', 'Amnion and Application Menu');
  stageEl.appendChild(topRightBar);


  const amnionBtn = el('button', 'dm-hair-btn');
  amnionBtn.type = 'button';
  amnionBtn.id = 'dm-amnion-btn';
  amnionBtn.title = 'Amnion Inspector & Spatial Q&A (Cmd+J)';
  amnionBtn.setAttribute('aria-expanded', 'false');
  amnionBtn.setAttribute('aria-keyshortcuts', 'Meta+J Control+J');
  const amnionDot = el('span', 'dm-amnion-dot');
  amnionDot.id = 'dm-amnion-dot';
  amnionDot.setAttribute('aria-hidden', 'true');
  const amnionLbl = el('span', '', 'Amnion');
  const amnionBadge = el('span', 'dm-amnion-badge');
  amnionBadge.id = 'dm-amnion-badge';
  amnionBadge.hidden = true;
  amnionBtn.appendChild(amnionDot);
  amnionBtn.appendChild(amnionLbl);
  amnionBtn.appendChild(amnionBadge);
  topRightBar.appendChild(amnionBtn);


  function localTeamSharingButton(context) {
    if (typeof initialOptions.onLocalTeamSharing !== 'function') return null;
    const button = el('button', 'dm-team-sharing-trigger', 'Share with team');
    button.type = 'button';
    button.setAttribute('data-local-team-sharing', context);
    button.setAttribute('aria-haspopup', 'dialog');
    button.addEventListener('click', () => {
      if (!button.disabled) {
        initialOptions.onLocalTeamSharing(button, {
          context,
          sourceLabel: context === 'decision' ? 'Local decision · Not shared' : 'Local checkout · Not shared',
        });
      }
    });
    return button;
  }

  const stageSharingButton = localTeamSharingButton('workspace');
  if (stageSharingButton) stageEl.appendChild(stageSharingButton);

  const appMenuWrap = el('div', 'dm-app-menu-wrap');
  const appMenuBtn = el('button', 'dm-hair-btn');
  appMenuBtn.type = 'button';
  appMenuBtn.id = 'dm-app-menu-btn';
  appMenuBtn.title = 'Application Menu';
  appMenuBtn.setAttribute('aria-expanded', 'false');
  appMenuBtn.setAttribute('aria-controls', 'dm-app-menu-popover');
  const menuGlyph = el('span', 'dm-menu-glyph', '☰');
  menuGlyph.setAttribute('aria-hidden', 'true');
  appMenuBtn.appendChild(menuGlyph);
  appMenuBtn.appendChild(el('span', '', 'Menu'));
  appMenuWrap.appendChild(appMenuBtn);


  const appMenuPopover = el('section', 'dm-popover dm-app-menu-popover');
  appMenuPopover.id = 'dm-app-menu-popover';
  appMenuPopover.hidden = true;
  appMenuPopover.setAttribute('aria-label', 'Superstructure Application Menu');
  appMenuWrap.appendChild(appMenuPopover);
  topRightBar.appendChild(appMenuWrap);



  const sec1 = el('div', 'dm-menu-section');
  sec1.appendChild(el('div', 'dm-inst-section-lbl', 'Perspective & Dimensions'));
  const perspSeg = el('div', 'dm-inst-seg');
  perspSeg.setAttribute('role', 'tablist');
  perspSeg.setAttribute('aria-label', 'Observation Perspective');
  const perspCodeBtn = el('button', 'dm-inst-btn is-active', 'Codebase');
  perspCodeBtn.type = 'button';
  perspCodeBtn.setAttribute('role', 'tab');
  perspCodeBtn.dataset.perspective = 'codebase';
  perspCodeBtn.setAttribute('aria-selected', 'true');
  const perspGovBtn = el('button', 'dm-inst-btn', 'Governance');
  perspGovBtn.type = 'button';
  perspGovBtn.setAttribute('role', 'tab');
  perspGovBtn.dataset.perspective = 'governance';
  perspGovBtn.setAttribute('aria-selected', 'false');
  perspSeg.appendChild(perspCodeBtn);
  perspSeg.appendChild(perspGovBtn);
  const perspRow = el('div', 'dm-inst-row');
  perspRow.appendChild(perspSeg);
  sec1.appendChild(perspRow);
  const perspButtons = [perspCodeBtn, perspGovBtn];

  const dimGrid = el('div', 'dm-dim-grid');
  dimGrid.setAttribute('role', 'group');
  dimGrid.setAttribute('aria-label', 'Composable Dimensions');
  const dimDefs = [
    { id: 'structure', label: 'Structure', anchored: true, title: '1 · Structure (Always anchored)' },
    { id: 'flow', label: 'Flow', anchored: false, title: '2 · Flow directional conduits' },
    { id: 'volume', label: 'Volume', anchored: false, title: '3 · Volumetric scalar field' },
    { id: 'governance', label: 'Governance', anchored: false, title: '4 · Co-located Governance overlay' },
    { id: 'time', label: 'Time', anchored: false, title: '5 · Architectural Spacetime' },
  ];
  const dimButtons = dimDefs.map((d) => {
    const b = el('button', 'dm-dim-btn' + (d.anchored ? ' is-active is-anchored' : ''), d.label);
    b.type = 'button';
    b.dataset.dimension = d.id;
    b.title = d.title;
    b.setAttribute('aria-pressed', d.anchored ? 'true' : 'false');
    dimGrid.appendChild(b);
    return b;
  });
  sec1.appendChild(dimGrid);

  const govBlendWrap = el('div', 'dm-inst-row');
  govBlendWrap.id = 'dm-gov-blend-wrap';
  govBlendWrap.hidden = true;
  govBlendWrap.appendChild(el('span', 'dm-inst-lbl', 'Gov Blend'));
  const govBlendInput = el('input', 'dm-dim-blend');
  govBlendInput.id = 'dm-gov-blend';
  govBlendInput.type = 'range';
  govBlendInput.min = '0';
  govBlendInput.max = '100';
  govBlendInput.step = '5';
  govBlendInput.value = '55';
  govBlendInput.setAttribute('aria-label', 'Governance blend');
  govBlendWrap.appendChild(govBlendInput);
  sec1.appendChild(govBlendWrap);

  const scaleRow = el('div', 'dm-inst-row');
  const scaleVernier = el('div', 'dm-scale-vernier');
  scaleVernier.id = 'dm-scale-vernier';
  scaleVernier.setAttribute('role', 'tablist');
  scaleVernier.setAttribute('aria-label', 'Scale Vernier');
  const vernierDefs = [
    { scale: 'ecosystem', label: 'ECO', title: 'Ecosystem Constellation (Key 0)' },
    { scale: 'repository', label: 'REPO', title: 'Repository Architecture' },
    { scale: 'region', label: 'REG', title: 'Architectural Region' },
    { scale: 'module', label: 'MOD', title: 'Module Neighborhood' },
    { scale: 'file', label: 'FILE', title: 'Source Files' },
    { scale: 'symbol', label: 'SYM', title: 'Declared Symbols' },
  ];
  const vernierTicks = vernierDefs.map((v) => {
    const b = el('button', 'dm-vernier-tick' + (v.scale === 'repository' ? ' is-active' : ''), v.label);
    b.type = 'button';
    b.setAttribute('role', 'tab');
    b.dataset.scale = v.scale;
    b.title = v.title;
    b.setAttribute('aria-selected', v.scale === 'repository' ? 'true' : 'false');
    scaleVernier.appendChild(b);
    return b;
  });
  scaleRow.appendChild(scaleVernier);
  sec1.appendChild(scaleRow);

  const fitRow = el('div', 'dm-inst-row');
  const btnFit = el('button', 'dm-inst-btn', 'Fit View');
  btnFit.type = 'button';
  btnFit.id = 'dm-zoom-fit';
  const btnReset = el('button', 'dm-inst-btn', 'Reset Camera');
  btnReset.type = 'button';
  btnReset.id = 'dm-btn-reset';
  btnReset.title = 'Reset Camera (R)';
  fitRow.appendChild(btnFit);
  fitRow.appendChild(btnReset);
  sec1.appendChild(fitRow);
  appMenuPopover.appendChild(sec1);


  const sec2 = el('div', 'dm-menu-section');
  sec2.appendChild(el('div', 'dm-inst-section-lbl', 'Timeline & History'));
  const tlRow = el('div', 'dm-inst-row');
  const menuTimelineToggleBtn = el('button', 'dm-inst-btn', 'Timeline');
  menuTimelineToggleBtn.type = 'button';
  menuTimelineToggleBtn.id = 'dm-menu-timeline-toggle';
  menuTimelineToggleBtn.setAttribute('aria-pressed', 'false');
  menuTimelineToggleBtn.setAttribute('aria-controls', 'dm-timeline-bar');
  const menuSpacetimeBtn = el('button', 'dm-inst-btn', 'Spacetime (H)');
  menuSpacetimeBtn.type = 'button';
  menuSpacetimeBtn.id = 'dm-menu-spacetime-btn';
  tlRow.appendChild(menuTimelineToggleBtn);
  tlRow.appendChild(menuSpacetimeBtn);
  sec2.appendChild(tlRow);
  appMenuPopover.appendChild(sec2);


  const sec3 = el('div', 'dm-menu-section');
  sec3.appendChild(el('div', 'dm-inst-section-lbl', 'Analytical Instruments'));
  const reasonRow = el('div', 'dm-inst-row');
  const btnComposeQuery = el('button', 'dm-inst-btn', 'Reasoning (Q)');
  btnComposeQuery.type = 'button';
  btnComposeQuery.id = 'dm-btn-compose-query';
  btnComposeQuery.setAttribute('aria-pressed', 'false');
  btnComposeQuery.setAttribute('aria-controls', 'dm-reasoning-ribbon');
  const btnLasso = el('button', 'dm-inst-btn', 'Lasso (L)');
  btnLasso.type = 'button';
  btnLasso.id = 'dm-btn-lasso';
  btnLasso.setAttribute('aria-pressed', 'false');
  const btnDissect = el('button', 'dm-inst-btn', 'Dissect (D)');
  btnDissect.type = 'button';
  btnDissect.id = 'dm-btn-dissect';
  btnDissect.setAttribute('aria-pressed', 'false');
  reasonRow.appendChild(btnComposeQuery);
  reasonRow.appendChild(btnLasso);
  reasonRow.appendChild(btnDissect);
  sec3.appendChild(reasonRow);

  const fieldRow = el('div', 'dm-inst-row');
  fieldRow.appendChild(el('span', 'dm-inst-lbl', 'Field'));
  const analyticalFieldSelect = el('select', 'dm-dock-select');
  analyticalFieldSelect.id = 'dm-analytical-field';
  analyticalFieldSelect.setAttribute('aria-label', 'Quantitative Field');
  for (const [val, lbl] of [
    ['committed_bytes', 'Committed Size'],
    ['brandes_bottleneck', 'Bottlenecks'],
    ['martin_instability', 'Instability'],
    ['four_reality', '4-Reality'],
    ['structural_sensitivity', 'Structural Sensitivity'],
  ]) {
    const o = el('option', '', lbl);
    o.value = val;
    analyticalFieldSelect.appendChild(o);
  }
  fieldRow.appendChild(analyticalFieldSelect);
  sec3.appendChild(fieldRow);

  const stratumRow = el('div', 'dm-inst-row');
  stratumRow.appendChild(el('span', 'dm-inst-lbl', 'Stratum'));
  const stratumSeg = el('div', 'dm-inst-seg');
  const stratumCodeBtn = el('button', 'dm-inst-btn is-active', 'Code Graph');
  stratumCodeBtn.type = 'button';
  stratumCodeBtn.id = 'dm-stratum-code';
  stratumCodeBtn.dataset.stratum = 'code_graph';
  stratumCodeBtn.setAttribute('aria-pressed', 'true');
  const stratumFullBtn = el('button', 'dm-inst-btn', 'Full Graph');
  stratumFullBtn.type = 'button';
  stratumFullBtn.id = 'dm-stratum-full';
  stratumFullBtn.dataset.stratum = 'full_graph';
  stratumFullBtn.setAttribute('aria-pressed', 'false');
  stratumSeg.appendChild(stratumCodeBtn);
  stratumSeg.appendChild(stratumFullBtn);
  stratumRow.appendChild(stratumSeg);
  sec3.appendChild(stratumRow);

  const analyticalUnitsEl = el('div', 'dm-inst-units dm-mono', 'Units: log2(bytes) · code_graph');
  analyticalUnitsEl.id = 'dm-analytical-units';
  sec3.appendChild(analyticalUnitsEl);

  const sliceRow = el('div', 'dm-inst-row');
  sliceRow.style.marginTop = '7px';
  sliceRow.appendChild(el('span', 'dm-inst-lbl', 'Slice'));
  const sliceSeg = el('div', 'dm-inst-seg');
  const sliceButtons = ['off', 'x', 'y', 'z'].map((ax) => {
    const b = el('button', 'dm-inst-btn' + (ax === 'off' ? ' is-active' : ''), ax === 'off' ? 'Off' : ax.toUpperCase());
    b.type = 'button';
    b.dataset.slice = ax;
    b.setAttribute('aria-pressed', ax === 'off' ? 'true' : 'false');
    sliceSeg.appendChild(b);
    return b;
  });
  sliceRow.appendChild(sliceSeg);
  sec3.appendChild(sliceRow);

  const sliceSliderRow = el('div', 'dm-inst-row');
  sliceSliderRow.id = 'dm-slice-slider-row';
  sliceSliderRow.hidden = true;
  const sliceValLabel = el('span', 'dm-inst-lbl dm-mono', '0.00');
  sliceValLabel.id = 'dm-slice-val';
  const slicePosInput = el('input', 'dm-inst-range');
  slicePosInput.id = 'dm-slice-pos';
  slicePosInput.type = 'range';
  slicePosInput.min = '-5.0';
  slicePosInput.max = '5.0';
  slicePosInput.step = '0.05';
  slicePosInput.value = '0';
  slicePosInput.setAttribute('aria-label', 'Cross-section plane offset');
  sliceSliderRow.appendChild(sliceValLabel);
  sliceSliderRow.appendChild(slicePosInput);
  sec3.appendChild(sliceSliderRow);

  const voxelMeasureRow = el('div', 'dm-inst-row');
  voxelMeasureRow.id = 'dm-voxel-measure-row';
  voxelMeasureRow.hidden = true;
  voxelMeasureRow.appendChild(el('span', 'dm-inst-lbl', 'Volume'));
  const voxelMeasureSelect = el('select', 'dm-dock-select');
  voxelMeasureSelect.id = 'dm-voxel-measure';
  voxelMeasureSelect.setAttribute('aria-label', 'Volumetric Measure');
  for (const [val, lbl] of [
    ['entity_density', 'Entity Density'],
    ['committed_bytes', 'Committed Bytes'],
    ['event_activity', 'Event Activity'],
    ['proof_coverage', 'Proof Coverage'],
    ['epistemic_risk', 'Epistemic Risk'],
  ]) {
    const o = el('option', '', lbl);
    o.value = val;
    voxelMeasureSelect.appendChild(o);
  }
  voxelMeasureRow.appendChild(voxelMeasureSelect);
  sec3.appendChild(voxelMeasureRow);
  appMenuPopover.appendChild(sec3);


  const sec4 = el('div', 'dm-menu-section dm-menu-section--frontier');
  sec4.id = 'dm-menu-design-space-section';
  sec4.appendChild(el('div', 'dm-inst-section-lbl', 'Computational Design Space'));

  const frontierPrimaryRow = el('div', 'dm-inst-row');
  const menuFrontierDesignSpaceBtn = el('button', 'dm-inst-btn dm-frontier-primary-btn', 'Design-Space Pareto Prism');
  menuFrontierDesignSpaceBtn.type = 'button';
  menuFrontierDesignSpaceBtn.id = 'dm-menu-frontier-design-space';
  frontierPrimaryRow.appendChild(menuFrontierDesignSpaceBtn);
  sec4.appendChild(frontierPrimaryRow);

  const frontierGrid = el('div', 'dm-frontier-menu-grid');
  const menuFrontierProgramBtn = el('button', 'dm-inst-btn', 'Analytical Program (DAG)');
  menuFrontierProgramBtn.type = 'button';
  menuFrontierProgramBtn.id = 'dm-menu-frontier-program';
  const menuFrontierCounterfactualBtn = el('button', 'dm-inst-btn', 'Counterfactual Sandbox');
  menuFrontierCounterfactualBtn.type = 'button';
  menuFrontierCounterfactualBtn.id = 'dm-menu-frontier-counterfactual';
  const menuFrontierFusionBtn = el('button', 'dm-inst-btn', 'Cross-Repo Fusion');
  menuFrontierFusionBtn.type = 'button';
  menuFrontierFusionBtn.id = 'dm-menu-frontier-fusion';
  const menuFrontierSplitBtn = el('button', 'dm-inst-btn', 'A/B Split Comparator');
  menuFrontierSplitBtn.type = 'button';
  menuFrontierSplitBtn.id = 'dm-menu-frontier-split';
  const menuSavedBtn = el('button', 'dm-inst-btn', 'Saved Investigations');
  menuSavedBtn.type = 'button';
  menuSavedBtn.id = 'dm-menu-saved-btn';
  const menuReentryBtn = el('button', 'dm-inst-btn', 'Re-entry Δ');
  menuReentryBtn.type = 'button';
  menuReentryBtn.id = 'dm-menu-reentry-btn';
  const reentryPostureTag = el('span', 'dm-tag', 'Quiet');
  reentryPostureTag.id = 'dm-reentry-badge';
  menuReentryBtn.appendChild(reentryPostureTag);
  for (const b of [
    menuFrontierProgramBtn,
    menuFrontierCounterfactualBtn,
    menuFrontierFusionBtn,
    menuFrontierSplitBtn,
    menuSavedBtn,
    menuReentryBtn,
  ]) {
    frontierGrid.appendChild(b);
  }
  sec4.appendChild(frontierGrid);

  const coverageRow = el('div', 'dm-inst-row');
  const coveragePill = el('button', 'dm-inst-link');
  coveragePill.type = 'button';
  coveragePill.id = 'dm-coverage-pill';
  coveragePill.appendChild(el('span', '', 'Coverage & Anchor'));
  const coverageText = el('span', 'dm-mono dm-muted', 'Loading...');
  coverageText.id = 'dm-coverage-text';
  coveragePill.appendChild(coverageText);
  coverageRow.appendChild(coveragePill);
  sec4.appendChild(coverageRow);
  appMenuPopover.appendChild(sec4);


  const sec5 = el('div', 'dm-menu-section');
  sec5.appendChild(el('div', 'dm-inst-section-lbl', 'Appearance & Rendering'));
  const modeSeg = el('div', 'dm-inst-seg dm-segmented');
  modeSeg.setAttribute('role', 'tablist');
  modeSeg.setAttribute('aria-label', 'Specimen Representation');
  const modeDefs = [
    { id: 'mesh', label: 'Specimen', title: 'Shift+1 Specimen' },
    { id: 'voxel', label: 'Volumetric', title: 'Shift+2 Volumetric' },
    { id: 'schematic', label: 'Schematic', title: 'Shift+4 Schematic' },
    { id: 'structure', label: 'Structure', title: 'Shift+5 Accessible Structure' },
  ];
  const modeButtons = modeDefs.map((m) => {
    const b = el('button', 'dm-inst-btn' + (m.id === 'mesh' ? ' is-active' : ''), m.label);
    b.type = 'button';
    b.setAttribute('role', 'tab');
    b.dataset.mode = m.id;
    b.title = m.title;
    b.setAttribute('aria-selected', m.id === 'mesh' ? 'true' : 'false');
    modeSeg.appendChild(b);
    return b;
  });
  const modeRow = el('div', 'dm-inst-row');
  modeRow.appendChild(modeSeg);
  sec5.appendChild(modeRow);

  const renderRow = el('div', 'dm-inst-row');
  const projSeg = el('div', 'dm-inst-seg');
  const projPerspBtn = el('button', 'dm-inst-btn is-active', 'Persp');
  projPerspBtn.type = 'button';
  projPerspBtn.id = 'dm-proj-persp';
  projPerspBtn.setAttribute('aria-pressed', 'true');
  const projOrthoBtn = el('button', 'dm-inst-btn', 'Ortho');
  projOrthoBtn.type = 'button';
  projOrthoBtn.id = 'dm-proj-ortho';
  projOrthoBtn.setAttribute('aria-pressed', 'false');
  projSeg.appendChild(projPerspBtn);
  projSeg.appendChild(projOrthoBtn);
  const btnXRay = el('button', 'dm-inst-btn', 'X-Ray');
  btnXRay.type = 'button';
  btnXRay.id = 'dm-btn-xray';
  btnXRay.setAttribute('aria-pressed', 'false');
  const btnTheme = el('button', 'dm-inst-btn', 'Light');
  btnTheme.type = 'button';
  btnTheme.id = 'dm-btn-theme';
  btnTheme.title = 'Toggle Dark / Light Theme (T)';
  renderRow.appendChild(projSeg);
  renderRow.appendChild(btnXRay);
  renderRow.appendChild(btnTheme);
  sec5.appendChild(renderRow);

  const qualRow = el('div', 'dm-inst-row');
  const qualityPill = el('button', 'dm-inst-btn', 'GPU: High');
  qualityPill.type = 'button';
  qualityPill.id = 'dm-quality-pill';
  const menuMotionBtn = el('button', 'dm-inst-btn', 'Reduced Motion');
  menuMotionBtn.type = 'button';
  menuMotionBtn.id = 'dm-menu-motion';
  menuMotionBtn.setAttribute('aria-pressed', 'false');
  const btnStratumTint = el('button', 'dm-inst-btn', 'Stratum Tint');
  btnStratumTint.type = 'button';
  btnStratumTint.id = 'dm-btn-stratum-tint';
  btnStratumTint.setAttribute('aria-pressed', 'false');
  qualRow.appendChild(qualityPill);
  qualRow.appendChild(menuMotionBtn);
  qualRow.appendChild(btnStratumTint);
  sec5.appendChild(qualRow);

  const instLegend = el('div', 'dm-inst-legend');
  instLegend.setAttribute('aria-label', 'Material Key');
  for (const [cls, lbl] of [
    ['dm-sw--ok', 'Verified proof'],
    ['dm-sw--warn', 'Awaiting proof'],
    ['dm-sw--err', 'Cycle / Blocked'],
    ['dm-sw--sel', 'Active focus'],
  ]) {
    const sp = el('span', '');
    sp.appendChild(el('i', `dm-sw ${cls}`));
    sp.appendChild(doc.createTextNode(lbl));
    instLegend.appendChild(sp);
  }
  sec5.appendChild(instLegend);

  const instMeta = el('div', 'dm-inst-meta dm-mono', 'Initializing WebGL2...');
  instMeta.id = 'dm-inst-meta';
  sec5.appendChild(instMeta);
  appMenuPopover.appendChild(sec5);


  const sec6 = el('div', 'dm-menu-section');
  sec6.appendChild(el('div', 'dm-inst-section-lbl', 'Environment & Account'));
  const envCard = el('div', 'dm-env-card');
  const envLeft = el('div', '');
  const envTitleEl = el('div', 'dm-env-title', 'Local Desktop');
  envTitleEl.id = 'dm-env-title';
  const envSubEl = el('div', 'dm-env-sub', 'Read-only spatial observatory');
  envSubEl.id = 'dm-env-sub';
  envLeft.appendChild(envTitleEl);
  envLeft.appendChild(envSubEl);
  const cloudBtn = el('button', 'dm-tiny-btn', 'Details');
  cloudBtn.type = 'button';
  cloudBtn.id = 'dm-cloud-btn';
  envCard.appendChild(envLeft);
  envCard.appendChild(cloudBtn);
  sec6.appendChild(envCard);

  const envLinks = el('div', 'dm-inst-links');
  const classicLink = el('a', 'dm-inst-link', 'Classic view');
  classicLink.id = 'dm-classic-link';
  classicLink.hidden = true;
  envLinks.appendChild(classicLink);
  const hostActionsContainer = el('div', 'dm-inst-links');
  hostActionsContainer.id = 'dm-host-menu-actions';
  envLinks.appendChild(hostActionsContainer);
  sec6.appendChild(envLinks);
  appMenuPopover.appendChild(sec6);




  const objectPopover = el('section', 'dm-object-popover');
  objectPopover.id = 'dm-object-popover';
  objectPopover.hidden = true;
  objectPopover.setAttribute('role', 'dialog');
  objectPopover.setAttribute('aria-label', 'Selected Object Quick Actions');
  stageEl.appendChild(objectPopover);


  const structDiffStrip = el('div', 'dm-struct-diff-strip');
  structDiffStrip.id = 'dm-struct-diff-strip';
  structDiffStrip.hidden = true;
  structDiffStrip.setAttribute('role', 'region');
  structDiffStrip.setAttribute('aria-label', 'A/B Quantitative Structural Differential');
  stageEl.appendChild(structDiffStrip);


  const reasoningRibbon = el('section', 'dm-reasoning-ribbon');
  reasoningRibbon.id = 'dm-reasoning-ribbon';
  reasoningRibbon.hidden = true;
  reasoningRibbon.setAttribute('role', 'region');
  reasoningRibbon.setAttribute('aria-label', 'Spatial Reasoning Bar');
  stageEl.appendChild(reasoningRibbon);

  const rrTop = el('div', 'dm-rr-top');
  rrTop.appendChild(el('span', 'dm-rr-badge', 'REASON'));
  const rrFormulaEl = el('div', 'dm-rr-formula dm-mono', 'Select modules, drag Lasso (L), or pick a predicate');
  rrFormulaEl.id = 'dm-rr-formula';
  rrFormulaEl.setAttribute('aria-live', 'polite');
  const rrCountEl = el('span', 'dm-rr-count dm-mono');
  rrCountEl.id = 'dm-rr-count';
  rrCountEl.setAttribute('aria-live', 'polite');
  const rrVerifyPill = el('span', 'dm-rr-verify-pill dm-mono');
  rrVerifyPill.id = 'dm-rr-verify-pill';
  rrVerifyPill.hidden = true;
  rrVerifyPill.setAttribute('aria-live', 'polite');

  const rrHistoryDiv = el('div', 'dm-rr-history');
  const rrUndoBtn = el('button', 'dm-tiny-btn', '↶');
  rrUndoBtn.type = 'button'; rrUndoBtn.id = 'dm-rr-undo'; rrUndoBtn.disabled = true; rrUndoBtn.setAttribute('aria-label', 'Undo');
  const rrRedoBtn = el('button', 'dm-tiny-btn', '↷');
  rrRedoBtn.type = 'button'; rrRedoBtn.id = 'dm-rr-redo'; rrRedoBtn.disabled = true; rrRedoBtn.setAttribute('aria-label', 'Redo');
  const rrClearBtn = el('button', 'dm-tiny-btn', 'Clear');
  rrClearBtn.type = 'button'; rrClearBtn.id = 'dm-rr-clear';
  const rrSaveBtn = el('button', 'dm-tiny-btn', 'Save');
  rrSaveBtn.type = 'button'; rrSaveBtn.id = 'dm-rr-save'; rrSaveBtn.disabled = true;
  const rrSavedBtn = el('button', 'dm-tiny-btn');
  rrSavedBtn.type = 'button'; rrSavedBtn.id = 'dm-rr-saved-btn';
  rrSavedBtn.appendChild(doc.createTextNode('Saved'));
  const rrSavedCountEl = el('span', 'dm-tag');
  rrSavedCountEl.id = 'dm-rr-saved-count';
  rrSavedCountEl.hidden = true;
  rrSavedBtn.appendChild(rrSavedCountEl);
  const rrCopyRefBtn = el('button', 'dm-tiny-btn', 'Copy Ref');
  rrCopyRefBtn.type = 'button'; rrCopyRefBtn.id = 'dm-rr-copy-ref';
  const rrInterpretBtn = el('button', 'dm-tiny-btn dm-rr-interpret-btn', 'Interpret in Amnion');
  rrInterpretBtn.type = 'button'; rrInterpretBtn.id = 'dm-rr-interpret';
  const rrCloseBtn = el('button', 'dm-tiny-icon', '✕');
  rrCloseBtn.type = 'button'; rrCloseBtn.id = 'dm-rr-close'; rrCloseBtn.setAttribute('aria-label', 'Hide reasoning bar');
  for (const b of [rrUndoBtn, rrRedoBtn, rrClearBtn, rrSaveBtn, rrSavedBtn, rrCopyRefBtn, rrInterpretBtn, rrCloseBtn]) {
    rrHistoryDiv.appendChild(b);
  }
  rrTop.appendChild(rrFormulaEl);
  rrTop.appendChild(rrCountEl);
  rrTop.appendChild(rrVerifyPill);
  rrTop.appendChild(rrHistoryDiv);
  reasoningRibbon.appendChild(rrTop);

  const rrControls = el('div', 'dm-rr-controls');
  const rrOps = el('div', 'dm-rr-ops');
  const rrOpButtons = [];
  for (const [op, glyph, lbl] of [
    ['union', '∪', 'Union'],
    ['intersect', '∩', 'Intersect'],
    ['difference', '\\', 'Exclude'],
    ['compare', 'Δ', 'Compare'],
  ]) {
    const b = el('button', 'dm-rr-op-btn', glyph);
    b.type = 'button';
    b.dataset.reasonOp = op;
    b.title = lbl;
    b.setAttribute('aria-pressed', 'false');
    rrOps.appendChild(b);
    rrOpButtons.push(b);
  }
  const projGroup = el('span', 'dm-rr-inline-group');
  const rrProjBtn = el('button', 'dm-rr-op-btn', 'π');
  rrProjBtn.type = 'button'; rrProjBtn.dataset.reasonOp = 'project'; rrProjBtn.setAttribute('aria-pressed', 'false');
  rrOpButtons.push(rrProjBtn);
  const rrProjectTargetSelect = el('select', 'dm-rr-select');
  rrProjectTargetSelect.id = 'dm-rr-project-target';
  for (const v of ['governance', 'code', 'spacetime']) {
    const o = el('option', '', v); o.value = v; rrProjectTargetSelect.appendChild(o);
  }
  projGroup.appendChild(rrProjBtn);
  projGroup.appendChild(rrProjectTargetSelect);
  rrOps.appendChild(projGroup);

  const decGroup = el('span', 'dm-rr-inline-group');
  const rrDecBtn = el('button', 'dm-rr-op-btn', '⊞');
  rrDecBtn.type = 'button'; rrDecBtn.dataset.reasonOp = 'decompose'; rrDecBtn.setAttribute('aria-pressed', 'false');
  rrOpButtons.push(rrDecBtn);
  const rrDecomposeAxisSelect = el('select', 'dm-rr-select');
  rrDecomposeAxisSelect.id = 'dm-rr-decompose-axis';
  for (const v of ['four_reality', 'scc_vs_acyclic', 'layer', 'instability_band', 'language']) {
    const o = el('option', '', v); o.value = v; rrDecomposeAxisSelect.appendChild(o);
  }
  decGroup.appendChild(rrDecBtn);
  decGroup.appendChild(rrDecomposeAxisSelect);
  rrOps.appendChild(decGroup);
  rrControls.appendChild(rrOps);

  const rrPreds = el('div', 'dm-rr-preds');
  const rrLassoBtn = el('button', 'dm-tiny-btn', 'Lasso (L)');
  rrLassoBtn.type = 'button'; rrLassoBtn.id = 'dm-rr-lasso'; rrLassoBtn.setAttribute('aria-pressed', 'false');
  rrPreds.appendChild(rrLassoBtn);

  const rrPredButtons = [];
  const nbBtn = el('button', 'dm-tiny-btn', 'Neighborhood');
  nbBtn.type = 'button'; nbBtn.dataset.reasonPred = 'neighborhood';
  rrPreds.appendChild(nbBtn);
  rrPredButtons.push(nbBtn);

  const metricGroup = el('span', 'dm-rr-inline-group');
  const metricBtn = el('button', 'dm-tiny-btn', 'Metric');
  metricBtn.type = 'button'; metricBtn.dataset.reasonPred = 'metric';
  rrPredButtons.push(metricBtn);
  const rrMetricNameSelect = el('select', 'dm-rr-select');
  rrMetricNameSelect.id = 'dm-rr-metric-name';
  for (const m of ['cb_dir', 'cb_undir', 'instability', 'bytes', 'in_scc', 'sdp_violating']) {
    const o = el('option', '', m); o.value = m; rrMetricNameSelect.appendChild(o);
  }
  const rrMetricValInput = el('input', 'dm-rr-num dm-mono');
  rrMetricValInput.id = 'dm-rr-metric-val';
  rrMetricValInput.type = 'number';
  rrMetricValInput.step = 'any';
  rrMetricValInput.value = '0.001';
  metricGroup.appendChild(metricBtn);
  metricGroup.appendChild(rrMetricNameSelect);
  metricGroup.appendChild(rrMetricValInput);
  rrPreds.appendChild(metricGroup);

  const frGroup = el('span', 'dm-rr-inline-group');
  const frBtn = el('button', 'dm-tiny-btn', '4-Reality');
  frBtn.type = 'button'; frBtn.dataset.reasonPred = 'four_reality';
  rrPredButtons.push(frBtn);
  const rrFourRealitySelect = el('select', 'dm-rr-select');
  rrFourRealitySelect.id = 'dm-rr-four-reality';
  for (const s of [
    'observed_unproven',
    'verified_current',
    'proven_stale',
    'potential_untouched',
    'intended_unobserved',
    'unobserved_knowledge_boundary',
  ]) {
    const o = el('option', '', s); o.value = s; rrFourRealitySelect.appendChild(o);
  }
  frGroup.appendChild(frBtn);
  frGroup.appendChild(rrFourRealitySelect);
  rrPreds.appendChild(frGroup);

  for (const [k, l] of [['revision_delta', 'Rev Delta'], ['governed_by', 'Governed']]) {
    const b = el('button', 'dm-tiny-btn', l);
    b.type = 'button'; b.dataset.reasonPred = k;
    rrPreds.appendChild(b);
    rrPredButtons.push(b);
  }
  rrControls.appendChild(rrPreds);
  reasoningRibbon.appendChild(rrControls);

  const rrSaveRow = el('div', 'dm-rr-save-row');
  rrSaveRow.id = 'dm-rr-save-row';
  rrSaveRow.hidden = true;
  const rrSaveTitleInput = el('input', 'dm-rr-input');
  rrSaveTitleInput.id = 'dm-rr-save-title';
  rrSaveTitleInput.type = 'text';
  rrSaveTitleInput.placeholder = 'Name this pinned investigation...';
  const rrSaveNotesInput = el('input', 'dm-rr-input');
  rrSaveNotesInput.id = 'dm-rr-save-notes';
  rrSaveNotesInput.type = 'text';
  rrSaveNotesInput.placeholder = 'Optional notes...';
  const rrSaveConfirmBtn = el('button', 'dm-tiny-btn dm-rr-interpret-btn', 'Confirm Save');
  rrSaveConfirmBtn.type = 'button'; rrSaveConfirmBtn.id = 'dm-rr-save-confirm';
  const rrSaveCancelBtn = el('button', 'dm-tiny-btn', 'Cancel');
  rrSaveCancelBtn.type = 'button'; rrSaveCancelBtn.id = 'dm-rr-save-cancel';
  rrSaveRow.appendChild(rrSaveTitleInput);
  rrSaveRow.appendChild(rrSaveNotesInput);
  rrSaveRow.appendChild(rrSaveConfirmBtn);
  rrSaveRow.appendChild(rrSaveCancelBtn);
  reasoningRibbon.appendChild(rrSaveRow);

  const rrStatusEl = el('div', 'dm-rr-status dm-mono');
  rrStatusEl.id = 'dm-rr-status';
  rrStatusEl.hidden = true;
  rrStatusEl.setAttribute('role', 'status');
  rrStatusEl.setAttribute('aria-live', 'polite');
  reasoningRibbon.appendChild(rrStatusEl);

  const rrSavedPopover = el('div', 'dm-rr-saved-popover');
  rrSavedPopover.id = 'dm-rr-saved-popover';
  rrSavedPopover.hidden = true;
  const rrSavedHead = el('div', 'dm-rr-saved-head');
  rrSavedHead.appendChild(el('span', 'dm-inst-section-lbl', 'Saved Reproducible Investigations'));
  const rrSavedHeadActions = el('div', 'dm-rr-history');
  const rrExportBtn = el('button', 'dm-tiny-btn', 'Export JSON');
  rrExportBtn.type = 'button'; rrExportBtn.id = 'dm-rr-export';
  const rrImportBtn = el('button', 'dm-tiny-btn', 'Import');
  rrImportBtn.type = 'button'; rrImportBtn.id = 'dm-rr-import';
  const rrSavedCloseBtn = el('button', 'dm-tiny-icon', '✕');
  rrSavedCloseBtn.type = 'button'; rrSavedCloseBtn.id = 'dm-rr-saved-close';
  rrSavedHeadActions.appendChild(rrExportBtn);
  rrSavedHeadActions.appendChild(rrImportBtn);
  rrSavedHeadActions.appendChild(rrSavedCloseBtn);
  rrSavedHead.appendChild(rrSavedHeadActions);
  const rrSavedListEl = el('div', 'dm-rr-saved-list');
  rrSavedListEl.id = 'dm-rr-saved-list';
  rrSavedPopover.appendChild(rrSavedHead);
  rrSavedPopover.appendChild(rrSavedListEl);
  reasoningRibbon.appendChild(rrSavedPopover);


  const spacetimeBar = el('div', 'dm-spacetime-bar');
  spacetimeBar.id = 'dm-spacetime-bar';
  spacetimeBar.hidden = true;
  const stCompLabel = el('span', 'dm-tag dm-tag--cyan', 'Spacetime');
  stCompLabel.id = 'dm-st-comp-label';
  const stScaleOrdinalBtn = el('button', 'dm-tiny-btn is-active', 'Ordinal');
  stScaleOrdinalBtn.type = 'button'; stScaleOrdinalBtn.id = 'dm-st-scale-ordinal';
  const stScaleCalendarBtn = el('button', 'dm-tiny-btn', 'Calendar');
  stScaleCalendarBtn.type = 'button'; stScaleCalendarBtn.id = 'dm-st-scale-calendar';
  const stPinABtn = el('button', 'dm-tiny-btn', 'Pin A');
  stPinABtn.type = 'button'; stPinABtn.id = 'dm-st-pin-a';
  const stClearABBtn = el('button', 'dm-tiny-btn', 'Clear A/B');
  stClearABBtn.type = 'button'; stClearABBtn.id = 'dm-st-clear-ab'; stClearABBtn.hidden = true;
  const stReturnBtn = el('button', 'dm-tiny-btn dm-rr-interpret-btn', 'Return');
  stReturnBtn.type = 'button'; stReturnBtn.id = 'dm-st-return';
  for (const n of [stCompLabel, stScaleOrdinalBtn, stScaleCalendarBtn, stPinABtn, stClearABBtn, stReturnBtn]) {
    spacetimeBar.appendChild(n);
  }
  stageEl.appendChild(spacetimeBar);

  const stCloudOverlay = el('div', 'dm-st-cloud-overlay');
  stCloudOverlay.id = 'dm-spacetime-cloud-overlay';
  stCloudOverlay.hidden = true;
  stageEl.appendChild(stCloudOverlay);


  const commitWhisper = el('div', 'dm-commit-whisper');
  commitWhisper.id = 'dm-commit-whisper';
  commitWhisper.hidden = true;
  const commitWhisperMeta = el('span', 'dm-mono dm-whisper-meta');
  const commitWhisperSubj = el('span', 'dm-whisper-subj');
  commitWhisper.appendChild(commitWhisperMeta);
  commitWhisper.appendChild(commitWhisperSubj);
  stageEl.appendChild(commitWhisper);

  const timelineBar = el('div', 'dm-timeline-bar');
  timelineBar.id = 'dm-timeline-bar';
  timelineBar.hidden = true;
  timelineBar.setAttribute('role', 'region');
  timelineBar.setAttribute('aria-label', 'Contextual Timeline Scrubber');

  const cbTimelineEl = el('div', 'dm-bottom-seg');
  cbTimelineEl.id = 'dm-codebase-timeline';
  const cbPrevBtn = el('button', 'dm-tiny-icon', '‹'); cbPrevBtn.type = 'button'; cbPrevBtn.id = 'dm-cb-prev-btn'; cbPrevBtn.setAttribute('aria-label', 'Previous commit');
  const cbPlayBtn = el('button', 'dm-tiny-btn', '▶'); cbPlayBtn.type = 'button'; cbPlayBtn.id = 'dm-cb-play-btn'; cbPlayBtn.setAttribute('aria-label', 'Play commits');
  const cbNextBtn = el('button', 'dm-tiny-icon', '›'); cbNextBtn.type = 'button'; cbNextBtn.id = 'dm-cb-next-btn'; cbNextBtn.setAttribute('aria-label', 'Next commit');
  const cbSpeedBtn = el('button', 'dm-tiny-btn', '1×'); cbSpeedBtn.type = 'button'; cbSpeedBtn.id = 'dm-cb-speed-btn';
  const cbGenesisBtn = el('button', 'dm-tiny-btn', 'Genesis'); cbGenesisBtn.type = 'button'; cbGenesisBtn.id = 'dm-cb-genesis-btn';
  const cbSlider = el('input', 'dm-hair-range');
  cbSlider.id = 'dm-cb-slider'; cbSlider.type = 'range'; cbSlider.min = '0'; cbSlider.max = '0'; cbSlider.step = '1'; cbSlider.value = '0';
  cbSlider.setAttribute('aria-label', 'Commit Timeline');
  const cbRevLabel = el('span', 'dm-mono dm-tiny-readout', 'HEAD');
  cbRevLabel.id = 'dm-cb-rev-label';
  const cbCompareBtn = el('button', 'dm-tiny-btn', 'A/B'); cbCompareBtn.type = 'button'; cbCompareBtn.id = 'dm-cb-compare-btn'; cbCompareBtn.setAttribute('aria-pressed', 'false');
  const liveFreezeBadge = el('span', 'dm-freeze-badge');
  liveFreezeBadge.id = 'dm-live-freeze-badge';
  liveFreezeBadge.hidden = true;
  for (const n of [cbPrevBtn, cbPlayBtn, cbNextBtn, cbSpeedBtn, cbGenesisBtn, cbSlider, cbRevLabel, cbCompareBtn, liveFreezeBadge]) {
    cbTimelineEl.appendChild(n);
  }
  timelineBar.appendChild(cbTimelineEl);

  const govTimelineEl = el('div', 'dm-bottom-seg');
  govTimelineEl.id = 'dm-gov-timeline';
  govTimelineEl.hidden = true;
  const liveBtn = el('button', 'dm-tiny-btn', 'Live'); liveBtn.type = 'button'; liveBtn.id = 'dm-live-btn';
  const streamSelect = el('select', 'dm-hair-select'); streamSelect.id = 'dm-stream-select'; streamSelect.setAttribute('aria-label', 'Event Stream');
  const streamSeq = el('input', 'dm-hair-range'); streamSeq.id = 'dm-stream-seq'; streamSeq.type = 'range'; streamSeq.min = '1'; streamSeq.max = '1'; streamSeq.value = '1';
  const streamSeqLabel = el('span', 'dm-mono dm-tiny-readout', 'seq -'); streamSeqLabel.id = 'dm-stream-seq-label';
  for (const n of [liveBtn, streamSelect, streamSeq, streamSeqLabel]) govTimelineEl.appendChild(n);
  timelineBar.appendChild(govTimelineEl);

  const timelineCloseBtn = el('button', 'dm-tiny-icon', '✕');
  timelineCloseBtn.type = 'button';
  timelineCloseBtn.id = 'dm-timeline-close';
  timelineCloseBtn.setAttribute('aria-label', 'Hide timeline');
  timelineBar.appendChild(timelineCloseBtn);
  stageEl.appendChild(timelineBar);


  const gpuBanner = el('div', 'dm-gpu-banner');
  gpuBanner.id = 'dm-gpu-banner'; gpuBanner.hidden = true;
  stageEl.appendChild(gpuBanner);

  const breadcrumbEl = el('div', 'dm-breadcrumb');
  breadcrumbEl.id = 'dm-breadcrumb'; breadcrumbEl.hidden = true;
  stageEl.appendChild(breadcrumbEl);

  const hoverTip = el('div', 'dm-hover-tip');
  hoverTip.id = 'dm-hover-tip'; hoverTip.hidden = true; hoverTip.setAttribute('role', 'tooltip');
  stageEl.appendChild(hoverTip);

  const structureView = el('section', 'dm-structure-view');
  structureView.id = 'dm-structure-view'; structureView.hidden = true;
  const structureHead = el('div', 'dm-structure-head');
  const structureFilter = el('input', 'dm-search-input');
  structureFilter.id = 'dm-structure-filter'; structureFilter.type = 'search'; structureFilter.placeholder = 'Filter records...';
  const structureChips = el('div', 'dm-rr-history');
  const structureCount = el('span', 'dm-muted dm-mono');
  structureHead.appendChild(structureFilter);
  structureHead.appendChild(structureChips);
  structureHead.appendChild(structureCount);
  const structureBody = el('div', 'dm-structure-body');
  structureBody.setAttribute('role', 'tree');
  structureView.appendChild(structureHead);
  structureView.appendChild(structureBody);
  stageEl.appendChild(structureView);


  const drawerEl = el('aside', 'dm-drawer');
  drawerEl.id = 'dm-drawer'; drawerEl.hidden = true;
  drawerEl.setAttribute('aria-label', 'Inspector, Re-entry Delta, and Amnion');
  const drawerHead = el('div', 'dm-drawer-head');
  const drawerTabs = el('div', 'dm-drawer-tabs');
  drawerTabs.setAttribute('role', 'tablist');
  const drawerTabBtns = [
    ['inspect', 'Inspect'],
    ['frontier', 'Design Space'],
    ['reentry', 'Re-entry Δ'],
    ['amnion', 'Amnion'],
  ].map(([id, lbl]) => {
    const b = el('button', id === 'inspect' ? 'is-active' : '', lbl);
    b.type = 'button'; b.setAttribute('role', 'tab'); b.dataset.drawerTab = id;
    b.setAttribute('aria-selected', id === 'inspect' ? 'true' : 'false');
    drawerTabs.appendChild(b);
    return b;
  });
  const drawerClose = el('button', 'dm-drawer-close', '✕');
  drawerClose.type = 'button'; drawerClose.id = 'dm-drawer-close'; drawerClose.setAttribute('aria-label', 'Close drawer');
  drawerHead.appendChild(drawerTabs);
  drawerHead.appendChild(drawerClose);
  const paneInspect = el('div', 'dm-drawer-pane'); paneInspect.id = 'dm-drawer-inspect';
  const paneFrontier = el('div', 'dm-drawer-pane dm-drawer-frontier'); paneFrontier.id = 'dm-drawer-frontier'; paneFrontier.hidden = true;
  const paneReentry = el('div', 'dm-drawer-pane'); paneReentry.id = 'dm-drawer-reentry'; paneReentry.hidden = true;
  const paneAmnion = el('div', 'dm-drawer-pane dm-drawer-amnion'); paneAmnion.id = 'dm-drawer-amnion'; paneAmnion.hidden = true;
  drawerEl.appendChild(drawerHead);
  drawerEl.appendChild(paneInspect);
  drawerEl.appendChild(paneFrontier);
  drawerEl.appendChild(paneReentry);
  drawerEl.appendChild(paneAmnion);
  stageEl.appendChild(drawerEl);


  const modalBackdrop = el('div', 'dm-modal-backdrop');
  modalBackdrop.id = 'dm-modal-backdrop'; modalBackdrop.hidden = true;
  const modalDialog = el('div', 'dm-modal');
  modalDialog.setAttribute('role', 'dialog'); modalDialog.setAttribute('aria-modal', 'true');
  const modalHead = el('div', 'dm-modal-head');
  const modalTitle = el('h2', 'dm-modal-title', 'Search & Commands');
  modalTitle.id = 'dm-modal-title';
  const modalClose = el('button', 'dm-drawer-close', '✕');
  modalClose.type = 'button'; modalClose.id = 'dm-modal-close'; modalClose.setAttribute('aria-label', 'Close dialog');
  modalHead.appendChild(modalTitle);
  modalHead.appendChild(modalClose);
  const modalBody = el('div', 'dm-modal-body');
  modalDialog.appendChild(modalHead);
  modalDialog.appendChild(modalBody);
  modalBackdrop.appendChild(modalDialog);
  rootContainer.appendChild(modalBackdrop);

  rootEl.appendChild(rootContainer);





  const workspacePrimary = initialOptions.workspace !== undefined
    ? Boolean(initialOptions.workspace)
    : Boolean(opts.autoBoot && win && typeof win.WebGL2RenderingContext === 'function' && typeof win.ResizeObserver === 'function');
  let workspaceHandle = null;
  let workspaceHost = null;
  let workspaceBoundAdapter = null;
  if (workspacePrimary) {
    workspaceHost = el('div', 'dm-workspace-host');
    workspaceHost.id = 'dm-workspace-host';
    rootContainer.appendChild(workspaceHost);
    mountWorkspaceSurface(activeAdapter, initialOptions.selectedRepoId || opts.repo || urlParams.get('repo') || '');
  }

  function syncWorkspaceStageVisibility() {
    const wsActive = Boolean(workspaceHandle && workspaceHost && !workspaceHost.hidden);
    stageEl.hidden = wsActive;
    if (stageSharingButton) {
      stageSharingButton.hidden = wsActive;
      if (wsActive && stageSharingButton.parentNode === stageEl) {
        stageEl.removeChild(stageSharingButton);
      } else if (!wsActive && stageSharingButton.parentNode !== stageEl) {
        stageEl.appendChild(stageSharingButton);
      }
    }
    if (wsActive) stageEl.setAttribute('aria-hidden', 'true');
    else stageEl.removeAttribute('aria-hidden');
  }




  function mountWorkspaceSurface(nextAdapter, repoId, extraOpts = {}) {
    if (!workspaceHost) return;
    if (workspaceHandle) {
      try { workspaceHandle.destroy(); } catch (_) {}
      workspaceHandle = null;
    }
    workspaceBoundAdapter = nextAdapter || null;
    if (!nextAdapter) {
      syncWorkspaceStageVisibility();
      return;
    }
    const wasVisible = !workspaceHost.hidden;
    const desiredInitialView = typeof extraOpts.initialView === 'string'
      ? extraOpts.initialView
      : (typeof initialOptions.initialView === 'string' ? initialOptions.initialView : '');
    try {
      workspaceHandle = mountWorkspace({
        rootEl: workspaceHost,
        adapter: nextAdapter,
        initialRepoId: repoId || '',
        initialView: desiredInitialView,
        theme: (opts.theme || urlParams.get('theme')) === 'light' ? 'light' : 'dark',
        hostMenuActions: getActiveHostMenuActions(),
        estateSwitchers: getActiveEstateSwitchers(),
        hostIdentity: getActiveHostIdentity(),
        buildInfo: getActiveBuildInfo(),
        onLocalTeamSharing: typeof initialOptions.onLocalTeamSharing === 'function' ? initialOptions.onLocalTeamSharing : null,
        onAddRepositories: typeof opts.onAddRepositories === 'function' ? opts.onAddRepositories : null,
        onSelectRepo: typeof initialOptions.onSelectRepo === 'function' ? initialOptions.onSelectRepo : null,
        onThemeChange: (nextTheme) => {
          opts.theme = nextTheme === 'light' ? 'light' : 'dark';
          if (typeof initialOptions.onThemeChange === 'function') {
            try { initialOptions.onThemeChange(opts.theme); } catch (_) {}
          }
        },
      });
      workspaceHandle.setVisible(wasVisible);
    } catch (err) {
      workspaceHost.hidden = true;
      workspaceHandle = null;
      if (win?.console) win.console.error('[Darkmatter workspace mount failed]', err);
    }
    syncWorkspaceStageVisibility();
  }


  const initialPersp = (opts.perspective || urlParams.get('perspective')) === 'governance' ? 'governance' : 'codebase';
  const initialTheme = (opts.theme || urlParams.get('theme')) === 'light' ? 'light' : 'dark';
  const initialQuality = QUALITY_PRESETS[opts.quality || urlParams.get('quality')] ? (opts.quality || urlParams.get('quality')) : 'high';
  const initialMode = ALL_MODES.includes(opts.mode || urlParams.get('mode')) ? (opts.mode || urlParams.get('mode')) : 'mesh';
  const initialField = ANALYTICAL_FIELD_MAP[opts.field || urlParams.get('field')] ? (opts.field || urlParams.get('field')) : 'committed_bytes';

  const app = {
    version: SUPERSTRUCTURE_VERSION,
    capabilities: normalizeCapabilities(activeAdapter),
    health: null,
    amnionLiveAvailable: null,
    amnionLiveReason: '',
    cloudConnected: false,
    cloudDetail: '',
    repositories: [],
    repositoriesLoaded: false,
    selectedRepoId: opts.repo || urlParams.get('repo') || '',
    perspective: initialPersp,
    design: 'mineral_manifold',
    appMenuOpen: false,
    timelineVisible: false,
    objectPopoverOpen: false,
    objectPopoverAnchor: { x: 0, y: 0 },
    dissectActive: false,
    lastLabelRects: [],
    stratumTint: false,
    govOverlayEnabled: urlParams.get('overlay') === '1',

    scene: null,
    govScene: null,
    codebaseHistory: null,
    codebaseMesh: null,
    codebaseOverlay: null,
    codebaseRev: opts.rev || urlParams.get('rev') || 'HEAD',
    codebaseCompare: opts.compare || urlParams.get('compare') || '',
    codebasePlaying: false,
    codebasePlayTimer: null,
    codebasePlaySpeeds: [
      { label: '0.5×', ms: 1500 },
      { label: '1×', ms: 900 },
      { label: '2×', ms: 520 },
    ],
    codebasePlaySpeedIdx: 1,
    scrubbingCommit: false,
    componentHistoryCache: new Map(),
    componentDetailCache: new Map(),
    trajectoryCache: new Map(),
    govTrajectoryCache: new Map(),
    activeGovTrajectory: null,
    selectedDualIntersection: null,
    selectedDualGovEntity: null,
    spacetime: {
      active: false,
      domain: 'codebase',
      loading: false,
      componentId: '',
      canonicalId: null,
      trajectory: null,
      scaleMode: 'ordinal',
      selectedIndex: -1,
      pinAIndex: -1,
      pinBIndex: -1,
      cloudUnavailable: null,
    },
    activeDetailCanonicalId: null,
    activeDetailData: null,
    selectedFilePath: null,
    selectedFile: null,
    selectedSymbolId: null,
    selectedSymbol: null,

    sceneLoadMs: 0,
    viewerState: createViewerState(null),
    activeMode: initialMode,
    theme: initialTheme,
    gpuEngine: null,
    gpuQuality: initialQuality,
    gpuFallbackReason: '',
    projection: 'perspective',
    sliceAxis: 'off',
    slicePos: 0.0,
    voxelMeasure: 'entity_density',

    selectedRegionId: null,
    drawerOpen: false,
    drawerTab: 'inspect',
    previewData: null,
    reentryData: null,
    reentryPosture: null,
    pinnedBaseline: null,
    observationIntegrityInput: null,
    observationIntegrity: null,
    quietRefreshTimer: null,

    cam: { x: 0, y: 0, zoom: 1.0 },
    viewport: { w: 1280, h: 780, dpr: 1 },
    dragging: false,
    dragButton: 0,
    dragShift: false,
    dragStart: { x: 0, y: 0 },
    dragLast: { x: 0, y: 0 },
    dragMoved: false,
    lastHoverPickAt: 0,
    hoveredHit: null,
    hitTargets: [],
    labelHits: [],
    decomposePath: [],
    structureStratum: 'all',
    structureQuery: '',
    entityByID: new Map(),
    degreeMap: new Map(),
    neighborsByID: new Map(),
    markerMap: new Map(),
    amnionPanel: null,
    amnionCtxBar: null,
    amnionCapStrip: null,
    amnionAttentionLevel: 0,
    intentComposerOpen: false,
    intentDraftObjective: '',
    intentLastPacket: null,
    amnionCtxReplyText: '',
    analyticalField: initialField,
    metricsStratum: (opts.stratum || urlParams.get('stratum')) === 'full_graph' ? 'full_graph' : 'code_graph',
    quantitativeMetrics: null,
    meshEpoch: createEpochGuard(),
    repoSwitchEpoch: createEpochGuard(),
    metricsEpoch: createEpochGuard(),
    spatialQueryEpoch: createEpochGuard(),
    spatialQueryActiveId: '',
    spatialQueryLoading: false,
    spatialQueryAnswer: null,
    spatialQueryError: '',
    reasoningEpoch: createEpochGuard(),
    investigationReopenGen: 0,
    investigationReopenAbort: null,
    reasoningHistory: createReasoningHistory(null),
    reasoningResult: null,
    reasoningLoading: false,
    frontier: {
      activeView: 'pareto',
      loading: false,
      error: '',
      focusModule: '',
      selectedObjectives: [...DEFAULT_OBJECTIVES],
      designSpace: null,
      focusedCandidateIds: [],
      sensitivity: null,
      sensitivityLensOn: false,
      temporalDrift: null,
      temporalFromRev: '',
      temporalToRev: 'HEAD',
      surgical: null,
      counterfactual: null,
      counterfactualDraftEdges: [],
      counterfactualDraftModules: [],
      programAst: null,
      programResult: null,
      savedPrograms: [],
      fusion: null,
      splitController: new SplitLensController(),
      splitMode: SPLIT_MODES.OFF,
      splitRatio: SPLIT_DEFAULT_RATIO,
    },
    reasoningError: '',
    reasoningRibbonVisible: false,
    reasoningPendingOp: '',
    savedInvestigations: [],
    savedInvestigationsLoaded: false,
    savedPopoverOpen: false,
    saveRowOpen: false,
    activeInvestigation: null,
    investigationVerification: null,
    comparativeExperiment: null,
    rrStatusText: '',
    modalReturnFocusEl: null,
    drawerReturnFocusEl: null,
    kbdFocusCanonicalId: null,
    userReducedMotionOverride: false,
    lassoActive: false,
    lassoDragging: false,
    lassoPoints: [],
    backgroundLiveUpdatesCount: 0,
    lastSseWatermark: '',
    dimensions: {
      structure: true,
      flow: urlParams.get('flow') === '1',
      volume: urlParams.get('volume') === '1',
      governance: urlParams.get('overlay') === '1' || urlParams.get('gov') === '1',
      time: false,
    },
    governanceBlend: 0.55,
    ecosystem: {
      active: urlParams.get('scale') === 'ecosystem',
      loading: false,
      data: null,
    },
    receding: {
      active: false,
      timer: null,
      pointerInChrome: false,
    },
    lastMetaSyncAt: 0,
  };
  app.viewerState.reducedMotion = prefersReducedMotion;

  function isWebGL2Mode() {
    return (
      ['mesh', 'voxel', 'decompose'].includes(app.activeMode) &&
      app.gpuQuality !== '2d' &&
      Boolean(app.gpuEngine && app.gpuEngine.supported && !app.gpuEngine.contextLost)
    );
  }

  function currentGpuBackendId() {
    if (app.gpuEngine?.contextLost) return '2d_fallback_context_lost';
    return isWebGL2Mode() ? 'webgl2' : '2d_fallback';
  }

  function computeRuntimeCapabilities() {
    const caps = app.capabilities;
    const amnionStatus = caps.surface === 'local_desktop'
      ? (app.amnionLiveAvailable === true ? 'available' : (app.health?.amnion_enabled === false ? 'read_only' : (app.amnionLiveAvailable === false ? 'unavailable' : caps.amnionStatus)))
      : caps.amnionStatus;
    const cloudStatus = caps.surface === 'local_desktop'
      ? (app.cloudConnected ? 'connected' : (app.health?.cloud_connect_enabled ? 'configured_disconnected' : 'local_only'))
      : caps.cloudStatus;
    return buildRuntimeCapabilities({
      surface: caps.surface === 'hosted_cloud' ? 'cloud_hosted' : caps.surface,
      amnionStatus,
      amnionReason: app.amnionLiveReason || caps.detail,
      cloudStatus,
      cloudDetail: app.cloudDetail || caps.detail,
      gpuBackend: currentGpuBackendId(),
      gpuRenderer: app.gpuEngine?.glRenderer || '',
    });
  }

  function withPreservedScrollAndFocus(container, renderFn) {
    if (!container) { renderFn(); return; }
    const scrollTop = container.scrollTop || 0;
    const activeEl = doc.activeElement;
    const wasInside = Boolean(activeEl && container.contains(activeEl));
    const focusClass = wasInside && activeEl.className ? String(activeEl.className) : '';
    const focusSelStart = wasInside && typeof activeEl.selectionStart === 'number' ? activeEl.selectionStart : null;
    const focusSelEnd = wasInside && typeof activeEl.selectionEnd === 'number' ? activeEl.selectionEnd : null;
    renderFn();
    container.scrollTop = scrollTop;
    if (wasInside && focusClass) {
      const target = container.querySelector(`.${focusClass.trim().split(/\s+/)[0]}`);
      if (target && typeof target.focus === 'function') {
        try {
          target.focus({ preventScroll: true });
          if (focusSelStart !== null && typeof target.setSelectionRange === 'function') {
            target.setSelectionRange(focusSelStart, focusSelEnd ?? focusSelStart);
          }
        } catch (_) {}
      }
    }
  }

  function applyTheme(nextTheme) {
    app.theme = nextTheme === 'light' ? 'light' : 'dark';
    opts.theme = app.theme;
    rootContainer.setAttribute('data-theme', app.theme);
    if (opts.syncDocumentTheme && doc.documentElement) {
      doc.documentElement.setAttribute('data-theme', app.theme);
    }
    if (workspaceHandle && typeof workspaceHandle.setTheme === 'function') {
      workspaceHandle.setTheme(app.theme);
    }
    if (app.gpuEngine) app.gpuEngine.updateState({ theme: app.theme });
    syncControlsUI();
    requestDraw();
  }

  function applyReducedMotion(nextVal, { fromSystem = false } = {}) {
    if (!fromSystem) app.userReducedMotionOverride = true;
    app.viewerState.reducedMotion = Boolean(nextVal);
    rootContainer.setAttribute('data-reduced-motion', app.viewerState.reducedMotion ? 'true' : 'false');
    if (menuMotionBtn) {
      menuMotionBtn.setAttribute('aria-pressed', app.viewerState.reducedMotion ? 'true' : 'false');
    }
    if (app.gpuEngine) app.gpuEngine.updateState({ reducedMotion: app.viewerState.reducedMotion });
    requestDraw();
  }

  function getActiveHostMenuActions() {
    if (Array.isArray(opts.hostMenuActions)) return opts.hostMenuActions;
    if (activeAdapter && typeof activeAdapter.getHostMenuActions === 'function') {
      const list = activeAdapter.getHostMenuActions();
      return Array.isArray(list) ? list : [];
    }
    return [];
  }

  function getActiveEstateSwitchers() {
    if (Array.isArray(opts.estateSwitchers)) return opts.estateSwitchers;
    if (activeAdapter && typeof activeAdapter.getEstateSwitchers === 'function') {
      const list = activeAdapter.getEstateSwitchers();
      return Array.isArray(list) ? list : null;
    }
    return null;
  }

  function getActiveHostIdentity() {
    if (opts.hostIdentity && typeof opts.hostIdentity === 'object') return opts.hostIdentity;
    if (activeAdapter && typeof activeAdapter.getHostIdentity === 'function') {
      const identity = activeAdapter.getHostIdentity();
      return identity && typeof identity === 'object' ? identity : null;
    }
    return null;
  }

  function getActiveBuildInfo() {
    if (opts.buildInfo && typeof opts.buildInfo === 'object') return opts.buildInfo;
    if (activeAdapter && typeof activeAdapter.getBuildInfo === 'function') {
      const info = activeAdapter.getBuildInfo();
      return info && typeof info === 'object' ? info : null;
    }
    return null;
  }

  function isFixtureMode() {
    return Boolean(
      app.health?.mode === 'fixture'
      || app.health?.is_fixture === true
      || app.health?.projection_kind === 'offline_fixture'
      || app.scene?.source?.mode === 'fixture',
    );
  }

  function isSnapshotReplayMode() {
    return Boolean(
      app.health?.mode === 'snapshot_file'
      || app.health?.projection_kind === 'snapshot_replay',
    );
  }

  function currentObservationMode() {
    if (isFixtureMode()) return 'fixture';
    if (isSnapshotReplayMode()) return 'snapshot_replay';
    if (app.capabilities.surface === 'signed_out_preview') return 'preview';
    return 'real_projection';
  }

  function renderEnvironmentSection() {
    const caps = app.capabilities;
    if (isFixtureMode()) {
      envTitleEl.textContent = 'Offline Fixture Mode';
      envSubEl.textContent = 'Demonstration fixture · NOT live repository truth';
    } else if (isSnapshotReplayMode()) {
      envTitleEl.textContent = 'Saved Snapshot Replay';
      envSubEl.textContent = 'Historical capture · NOT live repository truth';
    } else if (caps.surface === 'signed_out_preview') {
      envTitleEl.textContent = caps.label;
      envSubEl.textContent = 'Reference specimen · zero customer data';
    } else if (caps.localExecutionAvailable) {
      envTitleEl.textContent = 'Local Desktop · Real Projection';
      envSubEl.textContent = 'Local loopback · real read-only projection';
    } else {
      envTitleEl.textContent = caps.label;
      envSubEl.textContent = 'Observation-only · zero browser executor';
    }
    if (caps.classicViewHref) {
      classicLink.href = caps.classicViewHref;
      classicLink.hidden = false;
    } else {
      classicLink.removeAttribute('href');
      classicLink.hidden = true;
    }

    clearNode(hostActionsContainer);
    const actions = getActiveHostMenuActions();
    if (workspaceHandle && typeof workspaceHandle.setHostMenuActions === 'function') {
      workspaceHandle.setHostMenuActions(actions);
    }
    if (actions.length > 0) {
      hostActionsContainer.appendChild(el('div', 'dm-menu-sep'));
      for (const act of actions) {
        if (!act || !act.label) continue;
        const btn = el('button', 'dm-menu-item' + (act.tone === 'danger' ? ' is-danger' : ''));
        btn.type = 'button';
        btn.disabled = Boolean(act.disabled);
        btn.appendChild(el('span', '', act.label));
        if (act.detail) btn.appendChild(el('span', 'dm-tag', act.detail));
        btn.addEventListener('click', () => {
          closePopovers();
          if (typeof act.onSelect === 'function') act.onSelect();
        });
        hostActionsContainer.appendChild(btn);
      }
    }
  }

  function syncAmnionAttentionIndicator() {
    const deps = Array.isArray(app.reentryData?.actionable_human_dependencies)
      ? app.reentryData.actionable_human_dependencies
      : [];
    const criticalCoverage = app.scene?.source?.coverage === 'unavailable' || app.scene?.source?.coverage === 'error';
    const posture = app.reentryPosture?.posture || '';
    const count = deps.length;

    if (count > 0) {
      amnionBadge.hidden = false;
      amnionBadge.textContent = String(count);
      amnionBadge.className = 'dm-amnion-badge' + (posture === 'actionable_exception' ? ' is-err' : '');
      amnionDot.className = 'dm-amnion-dot ' + (posture === 'actionable_exception' ? 'is-err' : 'is-warn');
    } else if (criticalCoverage || app.amnionAttentionLevel > 0) {
      amnionBadge.hidden = false;
      amnionBadge.textContent = '!';
      amnionBadge.className = 'dm-amnion-badge is-err';
      amnionDot.className = 'dm-amnion-dot is-err';
    } else if (posture === 'incomplete_observation') {
      amnionBadge.hidden = true;
      amnionDot.className = 'dm-amnion-dot is-warn';
    } else {
      amnionBadge.hidden = true;
      amnionDot.className = 'dm-amnion-dot';
    }
  }

  function syncControlsUI() {
    appMenuPopover.hidden = !app.appMenuOpen;
    appMenuBtn.setAttribute('aria-expanded', app.appMenuOpen ? 'true' : 'false');
    amnionBtn.setAttribute('aria-expanded', (app.drawerOpen && app.drawerTab === 'amnion') ? 'true' : 'false');

    for (const b of perspButtons) {
      const active = b.dataset.perspective === app.perspective;
      b.classList.toggle('is-active', active);
      b.setAttribute('aria-selected', active ? 'true' : 'false');
    }
    for (const b of dimButtons) {
      const id = b.dataset.dimension;
      const active = id === 'structure' ? true : Boolean(app.dimensions[id]);
      b.classList.toggle('is-active', active);
      b.setAttribute('aria-pressed', active ? 'true' : 'false');
    }
    govBlendWrap.hidden = !app.dimensions.governance;
    govBlendInput.value = String(Math.round(app.governanceBlend * 100));

    menuTimelineToggleBtn.setAttribute('aria-pressed', app.timelineVisible ? 'true' : 'false');
    menuTimelineToggleBtn.classList.toggle('is-active', app.timelineVisible);
    timelineBar.hidden = !app.timelineVisible;
    cbTimelineEl.hidden = app.perspective !== 'codebase';
    govTimelineEl.hidden = app.perspective !== 'governance';

    btnComposeQuery.setAttribute('aria-pressed', app.reasoningRibbonVisible ? 'true' : 'false');
    btnComposeQuery.classList.toggle('is-active', app.reasoningRibbonVisible);
    btnLasso.setAttribute('aria-pressed', app.lassoActive ? 'true' : 'false');
    btnLasso.classList.toggle('is-active', app.lassoActive);
    btnDissect.setAttribute('aria-pressed', app.dissectActive ? 'true' : 'false');
    btnDissect.classList.toggle('is-active', app.dissectActive);
    btnXRay.setAttribute('aria-pressed', app.viewerState.xray ? 'true' : 'false');
    btnXRay.classList.toggle('is-active', Boolean(app.viewerState.xray));
    btnStratumTint.setAttribute('aria-pressed', app.stratumTint ? 'true' : 'false');
    btnStratumTint.classList.toggle('is-active', Boolean(app.stratumTint));

    analyticalFieldSelect.value = app.analyticalField;
    stratumCodeBtn.classList.toggle('is-active', app.metricsStratum === 'code_graph');
    stratumCodeBtn.setAttribute('aria-pressed', app.metricsStratum === 'code_graph' ? 'true' : 'false');
    stratumFullBtn.classList.toggle('is-active', app.metricsStratum === 'full_graph');
    stratumFullBtn.setAttribute('aria-pressed', app.metricsStratum === 'full_graph' ? 'true' : 'false');
    const fieldUnit = app.analyticalField === 'brandes_bottleneck'
      ? 'Units: C_B^dir [0..1]'
      : (app.analyticalField === 'martin_instability'
        ? 'Units: I = Ce/(Ca+Ce) [0..1]'
        : (app.analyticalField === 'four_reality'
          ? 'Units: 6-state epistemic proof'
          : (app.analyticalField === 'structural_sensitivity'
            ? `Units: Wendland C^2 sensitivity (sigma=${SENSITIVITY_SIGMA_DEFAULT})`
            : 'Units: log2(bytes)')));
    analyticalUnitsEl.textContent = `${fieldUnit} · ${app.metricsStratum}`;

    for (const b of sliceButtons) {
      const on = b.dataset.slice === app.sliceAxis;
      b.classList.toggle('is-active', on);
      b.setAttribute('aria-pressed', on ? 'true' : 'false');
    }
    sliceSliderRow.hidden = app.sliceAxis === 'off';
    slicePosInput.value = String(app.slicePos);
    sliceValLabel.textContent = Number(app.slicePos || 0).toFixed(2);
    voxelMeasureRow.hidden = !(app.activeMode === 'voxel' || app.dimensions.volume);
    voxelMeasureSelect.value = app.voxelMeasure;

    for (const b of modeButtons) {
      const on = b.dataset.mode === app.activeMode;
      b.classList.toggle('is-active', on);
      b.setAttribute('aria-selected', on ? 'true' : 'false');
    }
    projPerspBtn.classList.toggle('is-active', app.projection === 'perspective');
    projPerspBtn.setAttribute('aria-pressed', app.projection === 'perspective' ? 'true' : 'false');
    projOrthoBtn.classList.toggle('is-active', app.projection === 'orthographic');
    projOrthoBtn.setAttribute('aria-pressed', app.projection === 'orthographic' ? 'true' : 'false');
    btnTheme.textContent = app.theme === 'dark' ? 'Light' : 'Dark';

    const preset = QUALITY_PRESETS[app.gpuQuality] || QUALITY_PRESETS.high;
    qualityPill.textContent = `GPU: ${preset.label}`;
    cbPlayBtn.textContent = app.codebasePlaying ? '❚❚' : '▶';
    cbSpeedBtn.textContent = (app.codebasePlaySpeeds[app.codebasePlaySpeedIdx] || app.codebasePlaySpeeds[1]).label;
    cbCompareBtn.setAttribute('aria-pressed', app.codebaseCompare ? 'true' : 'false');
    cbCompareBtn.classList.toggle('is-active', Boolean(app.codebaseCompare));

    stageEl.classList.toggle('dm-has-drawer', app.drawerOpen);
    stageEl.classList.toggle('dm-has-ribbon', app.reasoningRibbonVisible);

    syncAmnionAttentionIndicator();
    renderEnvironmentSection();
    syncTelemetryMeta();
  }

  function closePopovers() {
    app.appMenuOpen = false;
    repoMenu.hidden = true;
    repoBtn.setAttribute('aria-expanded', 'false');
    appMenuPopover.hidden = true;
    appMenuBtn.setAttribute('aria-expanded', 'false');
  }

  function hideObjectPopover() {
    app.objectPopoverOpen = false;
    objectPopover.hidden = true;
  }

  function openModal(title, renderFn) {
    closePopovers();
    app.modalReturnFocusEl = doc.activeElement;
    modalTitle.textContent = title;
    clearNode(modalBody);
    renderFn(modalBody);
    modalBackdrop.hidden = false;
  }

  function closeModal() {
    modalBackdrop.hidden = true;
    const prev = app.modalReturnFocusEl;
    app.modalReturnFocusEl = null;
    if (prev && typeof prev.focus === 'function') {
      try { prev.focus(); } catch (_) {}
    }
  }

  function openDrawer(tab = 'inspect') {
    if (!app.drawerOpen) app.drawerReturnFocusEl = doc.activeElement;
    app.drawerOpen = true;
    app.drawerTab = ['inspect', 'frontier', 'reentry', 'amnion'].includes(tab) ? tab : 'inspect';
    drawerEl.hidden = false;
    syncDrawerTabs();
    syncControlsUI();
    renderDrawerContent();
    if (app.gpuEngine) app.gpuEngine.updateState({ drawerOpenOffset: 1 });
    requestDraw();
  }

  function closeDrawer() {
    app.drawerOpen = false;
    drawerEl.hidden = true;
    syncControlsUI();
    if (app.gpuEngine) app.gpuEngine.updateState({ drawerOpenOffset: 0 });
    const prev = app.drawerReturnFocusEl;
    app.drawerReturnFocusEl = null;
    if (prev && typeof prev.focus === 'function') {
      try { prev.focus(); } catch (_) {}
    }
    requestDraw();
  }

  function syncDrawerTabs() {
    for (const b of drawerTabBtns) {
      const on = b.dataset.drawerTab === app.drawerTab;
      b.classList.toggle('is-active', on);
      b.setAttribute('aria-selected', on ? 'true' : 'false');
    }
    paneInspect.hidden = app.drawerTab !== 'inspect';
    paneFrontier.hidden = app.drawerTab !== 'frontier';
    paneReentry.hidden = app.drawerTab !== 'reentry';
    paneAmnion.hidden = app.drawerTab !== 'amnion';
  }


  function rebuildSceneIndices() {
    app.entityByID.clear();
    app.degreeMap.clear();
    app.neighborsByID.clear();
    const sc = app.scene;
    if (!sc) return;
    for (const e of sc.entities || []) {
      app.entityByID.set(e.canonical_id, e);
      app.degreeMap.set(e.canonical_id, 0);
      app.neighborsByID.set(e.canonical_id, new Set());
    }
    for (const ed of sc.edges || []) {
      app.degreeMap.set(ed.from_canonical_id, (app.degreeMap.get(ed.from_canonical_id) || 0) + 1);
      app.degreeMap.set(ed.to_canonical_id, (app.degreeMap.get(ed.to_canonical_id) || 0) + 1);
      if (app.neighborsByID.has(ed.from_canonical_id)) app.neighborsByID.get(ed.from_canonical_id).add(ed.to_canonical_id);
      if (app.neighborsByID.has(ed.to_canonical_id)) app.neighborsByID.get(ed.to_canonical_id).add(ed.from_canonical_id);
    }
  }

  function syncGpuSceneState() {
    if (!app.gpuEngine) return;
    app.gpuEngine.updateState({
      design: app.design,
      mode: app.activeMode === 'structure' || app.activeMode === 'schematic' ? 'mesh' : app.activeMode,
      quality: app.gpuQuality,
      theme: app.theme,
      projection: app.projection,
      xray: Boolean(app.viewerState.xray),
      dissectActive: Boolean(app.dissectActive),
      stratumTint: Boolean(app.stratumTint),
      sliceAxis: app.sliceAxis,
      slicePos: app.slicePos,
      voxelMeasure: app.voxelMeasure,
      reducedMotion: Boolean(app.viewerState.reducedMotion),
      selectedCanonicalId: app.viewerState.selectedCanonicalID,
      selectedRegionId: app.selectedRegionId,
      hoveredCanonicalId: app.hoveredHit?.canonicalId || null,
      isolatedCanonicalId: app.viewerState.isolatedCanonicalID,
      decomposePath: app.decomposePath,
      analyticalField: app.analyticalField,
      metricsStratum: app.metricsStratum,
    });
    if (typeof app.gpuEngine.setDimensions === 'function') {
      app.gpuEngine.setDimensions(app.dimensions, app.governanceBlend);
    }
    requestDraw();
  }

  function pushActiveSceneToGpu(refitCamera = false, { animateMorph = false } = {}) {
    if (!app.gpuEngine || !app.scene) return;
    const horizon = app.perspective === 'governance' && app.viewerState.streamScrubActive
      ? evaluateStreamHorizon(app.scene, app.viewerState.streamSelection, app.viewerState.streamSeqCutoff)
      : null;
    app.gpuEngine.setScene(app.scene, {
      refitCamera,
      animateMorph,
      markerMap: app.markerMap,
      activeHorizonSet: horizon?.activeEntityIDs || null,
    });
    syncGpuSceneState();
  }

  function initWebGL2Engine() {
    app.gpuEngine = new WebGL2SpecimenEngine(glCanvas, {
      design: app.design,
      onContextLost() {
        gpuBanner.textContent = 'WebGL2 context lost. Running in 2D Canvas fallback until restored.';
        gpuBanner.hidden = false;
        requestDraw();
      },
      onContextRestored() {
        gpuBanner.hidden = true;
        if (app.scene) pushActiveSceneToGpu(false);
        if (app.quantitativeMetrics && typeof app.gpuEngine.setQuantitativeMetrics === 'function') {
          app.gpuEngine.setQuantitativeMetrics(app.quantitativeMetrics, app.analyticalField, app.metricsStratum);
        }
        if (app.reasoningResult && typeof app.gpuEngine.setReasoningOverlay === 'function') {
          app.gpuEngine.setReasoningOverlay(app.reasoningResult);
        }
        if (app.activeDetailCanonicalId && app.activeDetailData && typeof app.gpuEngine.setComponentDetail === 'function') {
          app.gpuEngine.setComponentDetail(app.activeDetailCanonicalId, app.activeDetailData, {
            selectedFilePath: app.selectedFilePath,
            selectedSymbolId: app.selectedSymbolId,
          });
        }
        requestDraw();
      },
    });
    if (!app.gpuEngine.supported) {
      app.gpuFallbackReason = app.gpuEngine.telemetry?.initError || 'WebGL2 unavailable';
    }
  }


  function computeObjectScreenPosition(canonicalId) {
    if (app.gpuEngine?.supported && app.gpuEngine._renderPosMap?.has(canonicalId)) {
      const p = app.gpuEngine._renderPosMap.get(canonicalId);
      const proj = projectWorldToScreen(p, app.gpuEngine.viewProj, app.viewport.w, app.viewport.h);
      if (proj && Number.isFinite(proj.x) && Number.isFinite(proj.y)) {
        return { x: proj.x, y: proj.y };
      }
    }
    return { x: Math.round(app.viewport.w * 0.5), y: Math.round(app.viewport.h * 0.45) };
  }

  function showObjectPopover(entity, screenPos = null) {
    if (!entity) { hideObjectPopover(); return; }
    const pos = screenPos || computeObjectScreenPosition(entity.canonical_id);
    app.objectPopoverAnchor = pos;
    app.objectPopoverOpen = true;

    clearNode(objectPopover);
    const head = el('div', 'dm-obj-head');
    head.appendChild(el('div', 'dm-obj-title', entity.label || entity.key?.id || entity.canonical_id));
    const closeBtn = el('button', 'dm-tiny-icon', '✕');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Dismiss selection popover');
    closeBtn.addEventListener('click', () => hideObjectPopover());
    head.appendChild(closeBtn);
    objectPopover.appendChild(head);

    const meta = el('div', 'dm-obj-meta');
    meta.appendChild(el('span', 'dm-tag', entity.fields?.layer || entity.key?.kind || 'record'));
    const pCat = proofCategory(entity);
    const pCls = pCat === 'verified' ? 'dm-tag--ok' : (pCat === 'error' ? 'dm-tag--err' : (pCat === 'stale' ? 'dm-tag--warn' : ''));
    const modMetric = (app.quantitativeMetrics?.modules || []).find((m) => (
      m.canonical_id === entity.canonical_id || m.id === entity.key?.id || m.module_id === entity.key?.id
    ));
    const canonicalFourReality = modMetric?.four_reality_state
      || entity.fields?.four_reality_state
      || (pCat === 'verified' ? 'verified_current' : (pCat === 'error' ? 'contradicted' : (pCat === 'stale' ? 'drifted' : 'observed_unproven')));
    const frLabel = formatFourRealityName(canonicalFourReality) || proofLabel(entity);
    const frBadge = el('span', `dm-tag ${pCls}`.trim(), frLabel);
    frBadge.setAttribute('data-four-reality', canonicalFourReality);
    meta.appendChild(frBadge);
    objectPopover.appendChild(meta);

    const deg = app.degreeMap.get(entity.canonical_id) || 0;
    const linkWord = deg === 1 ? 'link' : 'links';
    const fileCount = Number(entity.fields?.file_count || 0);
    const fileWord = fileCount === 1 ? 'file' : 'files';
    const metricsLine = entity.fields?.source_bytes
      ? `${fileCount} ${fileWord} · ${formatBytes(entity.fields.source_bytes)} · ${deg} ${linkWord}`
      : `${entity.subtitle || entity.provenance?.source_location || ''} · ${deg} ${linkWord}`;
    objectPopover.appendChild(el('div', 'dm-obj-metrics dm-mono', metricsLine));

    const modId = String(entity.key?.id || entity.id || entity.label || '');
    const epCaption = resolveEntityEpistemicCaption(app.scene, entity);
    if (epCaption) {
      const tierKey = epCaption.certainty?.tier || 'unobserved';
      const tierMeta = EPISTEMIC_TIER_GRAMMAR[tierKey] || EPISTEMIC_TIER_GRAMMAR.unobserved;
      const capWrap = el('div', 'dm-obj-caption-wrap');
      capWrap.setAttribute('data-caption-schema', epCaption.schema_version || CAPSULE_CAPTION_SCHEMA);
      capWrap.setAttribute('data-caption-view', 'short');
      capWrap.setAttribute('data-epistemic-tier', tierKey);
      const pill = el('span', `dm-epistemic-pill dm-epistemic-pill--${tierKey}`, `${tierMeta.glyph} ${tierMeta.label}`);
      pill.setAttribute('data-epistemic-tier', tierKey);
      capWrap.appendChild(pill);
      const shortNode = el('p', 'dm-obj-caption', epCaption.short_text);
      shortNode.setAttribute('data-caption-view', 'short');
      capWrap.appendChild(shortNode);
      objectPopover.appendChild(capWrap);
    }
    const actions = el('div', 'dm-obj-actions');
    const makeAction = (label, primary, handler, dataAct = '') => {
      const b = el('button', primary ? 'dm-tiny-btn dm-rr-interpret-btn' : 'dm-tiny-btn', label);
      b.type = 'button';
      if (dataAct) b.dataset.popoverAction = dataAct;
      b.addEventListener('click', handler);
      actions.appendChild(b);
    };
    makeAction('Explore Perturbation →', true, () => {
      hideObjectPopover();
      openFrontierView('pareto', { focusModule: modId, autoRun: true });
    }, 'explore_perturbation');
    makeAction('Run Counterfactual', false, () => {
      hideObjectPopover();
      openFrontierView('counterfactual', { focusModule: modId, autoRun: true });
    }, 'run_counterfactual');
    makeAction('Trace Cut-Set', false, () => {
      hideObjectPopover();
      runSurgicalCutSet({ focusModule: modId, openDrawerView: true });
    }, 'trace_cut_set');
    makeAction('Ask Amnion', true, () => {
      syncAmnionFrontierContext(entity);
      openDrawer('amnion');
    }, 'ask_amnion');
    makeAction('Inspect', false, () => {
      openDrawer('inspect');
    }, 'inspect');
    makeAction('Focus (F)', false, () => {
      if (app.gpuEngine?.supported) app.gpuEngine.focusOnCanonicalId(entity.canonical_id);
      requestDraw();
    }, 'focus');
    makeAction(app.viewerState.isolatedCanonicalID === entity.canonical_id ? 'Unisolate' : 'Isolate', false, () => {
      app.viewerState.isolatedCanonicalID = app.viewerState.isolatedCanonicalID === entity.canonical_id ? null : entity.canonical_id;
      syncGpuSceneState();
      showObjectPopover(entity, app.objectPopoverAnchor);
    }, 'isolate');
    makeAction('+ Reason', false, () => {
      composeOperandIntoReasoning(createAtom('entity', { ids: [entity.canonical_id] }), app.reasoningPendingOp || 'union');
    }, 'reason');
    if (entity.key?.kind === 'source_component' || app.perspective === 'governance') {
      makeAction('History (H)', false, () => {
        if (app.perspective === 'governance') {
          openGovernanceSpacetime(entity.canonical_id, { openInspector: true });
        } else {
          openSpacetimeForComponent(entity.key.id, { canonicalId: entity.canonical_id, openInspector: true });
        }
      }, 'history');
    }
    objectPopover.appendChild(actions);

    const popW = 312;
    const popH = 196;
    const rightMargin = app.drawerOpen ? 404 : 16;
    const left = Math.max(14, Math.min(app.viewport.w - rightMargin - popW, Math.round(pos.x + 18)));
    const top = Math.max(60, Math.min(app.viewport.h - popH - 18, Math.round(pos.y - 36)));
    objectPopover.style.left = `${left}px`;
    objectPopover.style.top = `${top}px`;
    objectPopover.hidden = false;
  }

  function selectCanonicalID(canonicalID, { openInspector = false, showPopover = true, flyCamera = false, screenPos = null } = {}) {
    if (!canonicalID || !app.entityByID.has(canonicalID)) {
      app.viewerState.selectedCanonicalID = null;
      app.selectedRegionId = null;
      hideObjectPopover();
      syncGpuSceneState();
      if (app.drawerOpen) renderDrawerContent();
      return;
    }
    app.viewerState = selectEntity(app.viewerState, app.scene, canonicalID);
    app.selectedRegionId = null;
    const ent = app.entityByID.get(canonicalID);
    syncGpuSceneState();
    if (flyCamera && app.gpuEngine?.supported) {
      app.gpuEngine.focusOnCanonicalId(canonicalID);
    }
    if (showPopover) {
      showObjectPopover(ent, screenPos);
    }
    if (openInspector) {
      openDrawer('inspect');
    } else if (app.drawerOpen) {
      renderDrawerContent();
    }
    requestDraw();
  }

  function selectRegion(regionId, { flyCamera = true, openInspector = false } = {}) {
    app.selectedRegionId = regionId || null;
    if (flyCamera && regionId && app.gpuEngine?.supported) {
      app.gpuEngine.focusOnRegion(regionId);
    }
    syncGpuSceneState();
    if (openInspector) openDrawer('inspect');
    else if (app.drawerOpen) renderDrawerContent();
    requestDraw();
  }


  function syncUrlHash() {
    if (!opts.syncUrlHash || !win?.history?.replaceState || !win?.location) return;
    const base = win.location.pathname + win.location.search;
    const activeInvId = app.activeInvestigation?.investigation_id || app.activeInvestigation?.id || '';
    if (activeInvId) {
      const nextHash = `#inv=${encodeURIComponent(activeInvId)}`;
      if (win.location.hash !== nextHash) win.history.replaceState(null, '', base + nextHash);
      return;
    }
    if (app.reasoningHistory?.present) {
      try {
        const encoded = encodeURIComponent(JSON.stringify(app.reasoningHistory.present));
        const nextHash = `#reason=${encoded}`;
        if (win.location.hash !== nextHash) win.history.replaceState(null, '', base + nextHash);
      } catch (_) {}
      return;
    }
    if (win.location.hash && (win.location.hash.startsWith('#inv=') || win.location.hash.startsWith('#reason='))) {
      win.history.replaceState(null, '', base);
    }
  }

  function stripProtectedUrlHash() {
    if (!opts.syncUrlHash || !win?.history?.replaceState || !win?.location) return;
    const h = String(win.location.hash || '');
    if (h.startsWith('#inv=') || h.startsWith('#reason=')) {
      win.history.replaceState(null, '', win.location.pathname + win.location.search);
    }
  }


  function setRibbonStatus(msg) {
    app.rrStatusText = msg || '';
    if (!app.rrStatusText) {
      rrStatusEl.hidden = true;
      rrStatusEl.textContent = '';
    } else {
      rrStatusEl.hidden = false;
      rrStatusEl.textContent = app.rrStatusText;
    }
  }

  function renderSavedInvestigationsList() {
    clearNode(rrSavedListEl);
    const invApi = activeAdapter?.investigations;
    const disabledMode = !invApi || invApi.mode === 'disabled';
    if (disabledMode) {
      rrSavedListEl.appendChild(el('div', 'dm-menu-meta', 'Saved investigations are disabled in this session.'));
      return;
    }
    if (app.savedInvestigations.length === 0) {
      rrSavedListEl.appendChild(el('div', 'dm-menu-meta', 'No saved investigations yet. Build a query and click Save.'));
      return;
    }
    const activeExpr = app.reasoningHistory?.present || null;
    for (const inv of app.savedInvestigations) {
      const invId = inv.investigation_id || inv.id || '';
      const invRepo = inv.repository || inv.repo_id || 'default';
      const invVer = Number(inv.version || 1);
      const row = el('div', 'dm-saved-row');
      const left = el('div', '');
      left.appendChild(el('div', '', inv.title || invId));
      left.appendChild(el('div', 'dm-muted dm-mono', `${invRepo} @ ${(inv.rev || 'HEAD').slice(0, 7)} (v${invVer})`));
      const right = el('div', 'dm-rr-history');
      const openBtn = el('button', 'dm-tiny-btn', 'Reopen');
      openBtn.type = 'button';
      openBtn.addEventListener('click', () => reopenSavedInvestigation(invId));
      const cmpBtn = el('button', 'dm-tiny-btn', 'Compare');
      cmpBtn.type = 'button';
      cmpBtn.disabled = !activeExpr;
      cmpBtn.title = activeExpr ? 'Run comparative computational experiment against current query' : 'Build an active query to compare against this saved baseline';
      cmpBtn.addEventListener('click', () => compareWithSavedInvestigation(inv));
      const delBtn = el('button', 'dm-tiny-icon', '✕');
      delBtn.type = 'button';
      delBtn.setAttribute('aria-label', `Delete ${inv.title || invId}`);
      delBtn.addEventListener('click', () => deleteSavedInvestigation(invId));
      right.appendChild(openBtn);
      right.appendChild(cmpBtn);
      right.appendChild(delBtn);
      row.appendChild(left);
      row.appendChild(right);
      rrSavedListEl.appendChild(row);
    }

    if (app.comparativeExperiment) {
      const exp = app.comparativeExperiment;
      const cmp0 = Array.isArray(exp.comparisons) && exp.comparisons.length > 0 ? exp.comparisons[0] : null;
      const card = el('div', 'dm-saved-row');
      const info = el('div', '');
      info.appendChild(el('div', '', `Experiment: ${exp.title || exp.experiment_id || 'Comparative'}`));
      info.appendChild(el('div', 'dm-muted dm-mono', `base ${String(exp.baseline_digest || '').slice(0, 10)} | var ${String(exp.variant_digest || '').slice(0, 10)} | delta ${String(exp.delta_digest || '').slice(0, 10)}`));
      const frontierTxt = Array.isArray(exp.pareto_frontier) && exp.pareto_frontier.length > 0
        ? exp.pareto_frontier.join(', ')
        : 'none';
      const sensTxt = cmp0
        ? `Pareto: [${frontierTxt}] | Struct sens: ${cmp0.structural_sensitivity} | Mem sens: ${cmp0.membership_sensitivity}`
        : `Pareto: [${frontierTxt}]`;
      info.appendChild(el('div', 'dm-muted dm-mono', sensTxt));
      if (exp.any_stale_against_head) {
        info.appendChild(el('div', 'dm-menu-meta', `stale_against_head: ${(exp.stale_arm_ids || []).join(', ')} (historical provenance preserved)`));
      }
      info.appendChild(el('div', 'dm-menu-meta', 'Metric-relative static observation only; non-authoritative.'));
      const clearCmpBtn = el('button', 'dm-tiny-icon', '✕');
      clearCmpBtn.type = 'button';
      clearCmpBtn.setAttribute('aria-label', 'Dismiss comparative experiment summary');
      clearCmpBtn.addEventListener('click', () => {
        app.comparativeExperiment = null;
        renderReasoningRibbon();
      });
      card.appendChild(info);
      card.appendChild(clearCmpBtn);
      rrSavedListEl.appendChild(card);
    }
  }

  function renderReasoningRibbon() {
    reasoningRibbon.hidden = !app.reasoningRibbonVisible;
    rrSavedPopover.hidden = !app.savedPopoverOpen;
    rrSaveRow.hidden = !app.saveRowOpen;
    const expr = app.reasoningHistory?.present || null;
    rrFormulaEl.textContent = expr ? formatExprFormula(expr) : 'Select modules, drag Lasso (L), or pick a predicate';
    const matched = app.reasoningResult?.matched_ids?.length ?? 0;
    rrCountEl.textContent = expr ? `${matched} matched` : '';
    rrUndoBtn.disabled = !(app.reasoningHistory?.past?.length > 0);
    rrRedoBtn.disabled = !(app.reasoningHistory?.future?.length > 0);
    const invEnabled = Boolean(activeAdapter?.investigations && activeAdapter.investigations.mode !== 'disabled');
    rrSaveBtn.disabled = !expr || !invEnabled;
    rrLassoBtn.setAttribute('aria-pressed', app.lassoActive ? 'true' : 'false');
    rrLassoBtn.classList.toggle('is-active', app.lassoActive);

    if (app.savedInvestigations.length > 0) {
      rrSavedCountEl.hidden = false;
      rrSavedCountEl.textContent = String(app.savedInvestigations.length);
    } else {
      rrSavedCountEl.hidden = true;
    }

    for (const b of rrOpButtons) {
      b.setAttribute('aria-pressed', b.dataset.reasonOp === app.reasoningPendingOp ? 'true' : 'false');
    }

    if (app.investigationVerification) {
      const v = app.investigationVerification;
      rrVerifyPill.hidden = false;
      rrVerifyPill.textContent = v.label;
      rrVerifyPill.className = `dm-rr-verify-pill dm-mono ${v.tone === 'ok' ? 'is-ok' : (v.tone === 'err' ? 'is-err' : 'is-warn')}`;
    } else {
      rrVerifyPill.hidden = true;
    }
    if (app.savedPopoverOpen) renderSavedInvestigationsList();
    syncControlsUI();
  }

  function buildReasoningLocalState() {
    return {
      repoScope: app.scene?.source?.repo_scope || app.selectedRepoId || 'default',
      rev: app.codebaseMesh?.revision?.sha || app.codebaseRev || 'HEAD',
      compareRev: app.codebaseCompare || '',
      stratum: app.metricsStratum,
      entities: app.scene?.entities || [],
      edges: app.scene?.edges || [],
      regions: app.gpuEngine?.topology?.regions || [],
      metrics: app.quantitativeMetrics,
      overlay: app.codebaseOverlay,
    };
  }

  async function applyReasoningExpr(expr, { recordHistory = true, openAmnion = false, keepInvestigation = false, fromInvestigationReopen = false } = {}) {
    const check = validateReasoningExpr(expr);
    if (!check.ok) {
      setRibbonStatus(`Invalid query: ${check.error || 'malformed AST'}`);
      return null;
    }
    if (!keepInvestigation && !fromInvestigationReopen) {
      invalidateInvestigationReopen('new_reasoning_query');
    }
    if (!keepInvestigation) {
      app.activeInvestigation = null;
      app.investigationVerification = null;
    }
    if (recordHistory) {
      app.reasoningHistory = pushReasoningExpr(app.reasoningHistory, expr);
    }
    app.reasoningRibbonVisible = true;
    app.reasoningPendingOp = '';
    const localState = buildReasoningLocalState();
    app.reasoningResult = evaluateReasoningLocal(localState, expr, app.metricsStratum);
    if (app.gpuEngine?.supported && typeof app.gpuEngine.setReasoningOverlay === 'function') {
      app.gpuEngine.setReasoningOverlay(app.reasoningResult);
    }
    syncUrlHash();
    renderReasoningRibbon();
    requestDraw();

    if (typeof activeAdapter.evaluateReasoning === 'function') {
      const epoch = app.reasoningEpoch.next();
      app.reasoningLoading = true;
      try {
        const verified = await activeAdapter.evaluateReasoning({
          repoId: app.selectedRepoId,
          rev: app.codebaseMesh?.revision?.sha || app.codebaseRev || 'HEAD',
          compare: app.codebaseCompare || '',
          stratum: app.metricsStratum,
          expr,
          state: localState,
          signal: dataAbort.signal,
        });
        if (!app.reasoningEpoch.isCurrent(epoch) || unmounted) return app.reasoningResult;
        if (verified && typeof verified === 'object') {
          app.reasoningResult = verified;
          if (app.gpuEngine?.supported && typeof app.gpuEngine.setReasoningOverlay === 'function') {
            app.gpuEngine.setReasoningOverlay(app.reasoningResult);
          }
          renderReasoningRibbon();
          requestDraw();
        }
      } catch (_) {}
      finally {
        app.reasoningLoading = false;
      }
    }
    if (openAmnion) openDrawer('amnion');
    return app.reasoningResult;
  }

  function clearReasoning({ hideRibbon = false } = {}) {
    invalidateInvestigationReopen('clear_reasoning');
    app.reasoningEpoch.invalidate();
    app.reasoningHistory = createReasoningHistory(null);
    app.reasoningResult = null;
    app.reasoningPendingOp = '';
    app.activeInvestigation = null;
    app.investigationVerification = null;
    app.comparativeExperiment = null;
    app.lassoActive = false;
    if (hideRibbon) {
      app.reasoningRibbonVisible = false;
      app.savedPopoverOpen = false;
      app.saveRowOpen = false;
    }
    if (app.gpuEngine?.supported && typeof app.gpuEngine.setReasoningOverlay === 'function') {
      app.gpuEngine.setReasoningOverlay(null);
    }
    setRibbonStatus('');
    syncUrlHash();
    renderReasoningRibbon();
    requestDraw();
  }

  function composeOperandIntoReasoning(operandExpr, explicitOp = '') {
    const cur = app.reasoningHistory?.present || null;
    const op = explicitOp || app.reasoningPendingOp;
    let next = operandExpr;
    if (cur && op && ['union', 'intersect', 'difference', 'compare'].includes(op)) {
      next = composeExpr(op, cur, operandExpr);
    }
    return applyReasoningExpr(next);
  }

  function applyRibbonOperator(op, extraOpts = null) {
    const cur = app.reasoningHistory?.present || null;
    if (op === 'project') {
      if (!cur) { setRibbonStatus('Select a set before applying Project (π).'); return null; }
      const target = extraOpts?.target || rrProjectTargetSelect.value || 'governance';
      return applyReasoningExpr(composeExpr('project', cur, { target }));
    }
    if (op === 'decompose') {
      if (!cur) { setRibbonStatus('Select a set before applying Decompose (⊞).'); return null; }
      const axis = extraOpts?.axis || rrDecomposeAxisSelect.value || 'four_reality';
      return applyReasoningExpr(composeExpr('decompose', cur, { axis }));
    }
    app.reasoningPendingOp = app.reasoningPendingOp === op ? '' : op;
    renderReasoningRibbon();
    return null;
  }

  function buildQuickPredicate(kind) {
    if (kind === 'neighborhood') {
      const cid = app.viewerState.selectedCanonicalID || app.scene?.entities?.[0]?.canonical_id;
      if (!cid) return null;
      return createAtom('neighborhood', { seed: cid, hops: 2, direction: 'downstream' });
    }
    if (kind === 'metric') {
      const field = rrMetricNameSelect.value || 'cb_dir';
      const val = Number(rrMetricValInput.value);
      return createAtom('metric', { field, op: '>=', value: Number.isFinite(val) ? val : 0.001 });
    }
    if (kind === 'four_reality') {
      return createAtom('four_reality', { state: rrFourRealitySelect.value || 'observed_unproven' });
    }
    if (kind === 'revision_delta') {
      return createAtom('revision_delta', { change_kinds: ['added', 'modified'] });
    }
    if (kind === 'governed_by') {
      return createAtom('governed_by', {});
    }
    return null;
  }

  function setLassoMode(forceVal) {
    app.lassoActive = forceVal !== undefined ? Boolean(forceVal) : !app.lassoActive;
    if (app.lassoActive) app.reasoningRibbonVisible = true;
    app.lassoDragging = false;
    app.lassoPoints = [];
    renderReasoningRibbon();
    requestDraw();
    return app.lassoActive;
  }

  async function loadSavedInvestigations() {
    const invApi = activeAdapter?.investigations;
    if (!invApi || invApi.mode === 'disabled' || typeof invApi.list !== 'function') {
      app.savedInvestigations = [];
      app.savedInvestigationsLoaded = true;
      renderReasoningRibbon();
      return [];
    }
    try {
      const list = await invApi.list({ repoId: app.selectedRepoId, signal: dataAbort.signal });
      if (unmounted) return [];
      app.savedInvestigations = Array.isArray(list) ? list : (Array.isArray(list?.investigations) ? list.investigations : []);
      app.savedInvestigationsLoaded = true;
      renderReasoningRibbon();
      return app.savedInvestigations;
    } catch (_) {
      return app.savedInvestigations;
    }
  }

  async function saveCurrentInvestigation(title, notes = '') {
    const expr = app.reasoningHistory?.present;
    const invApi = activeAdapter?.investigations;
    if (!expr || !invApi || invApi.mode === 'disabled' || typeof invApi.save !== 'function') {
      setRibbonStatus('Saving investigations is unavailable in this session.');
      return null;
    }
    try {
      const saved = await invApi.save({
        title: String(title || formatExprFormula(expr)).trim(),
        notes: String(notes || '').trim(),
        repository: app.selectedRepoId || 'default',
        repo_id: app.selectedRepoId || 'default',
        rev: app.codebaseMesh?.revision?.sha || app.codebaseRev || 'HEAD',
        compare_rev: app.codebaseCompare || '',
        stratum: app.metricsStratum,
        expr,
        signal: dataAbort.signal,
      });
      if (saved?.error) {
        setRibbonStatus(saved.error);
        return null;
      }
      const savedRecord = saved?.investigation || saved;
      app.activeInvestigation = savedRecord;
      app.saveRowOpen = false;
      setRibbonStatus(`Saved investigation: ${savedRecord.title || savedRecord.investigation_id || savedRecord.id}`);
      syncUrlHash();
      await loadSavedInvestigations();
      renderReasoningRibbon();
      return saved;
    } catch (err) {
      setRibbonStatus(`Save failed: ${err?.message || 'error'}`);
      return null;
    }
  }

  async function compareWithSavedInvestigation(savedInv) {
    const activeExpr = app.reasoningHistory?.present;
    if (!savedInv || !activeExpr) {
      setRibbonStatus('Select an active reasoning query to run a comparative experiment.');
      return null;
    }
    const invId = savedInv.investigation_id || savedInv.id || '';
    const invRepo = savedInv.repository || savedInv.repo_id || app.selectedRepoId || 'default';
    const currentRepo = app.selectedRepoId || 'default';
    const currentRev = app.codebaseMesh?.revision?.sha || app.codebaseRev || 'HEAD';
    const expTitle = `${savedInv.title || invId || 'Baseline'} vs Current`;

    const invApi = activeAdapter?.investigations;
    if (invApi && typeof invApi.compare === 'function' && invId) {
      try {
        const resp = await invApi.compare({
          title: expTitle,
          arms: [
            {
              arm_id: 'baseline',
              investigation_id: invId,
              assumption: 'Saved pinned baseline investigation',
            },
            {
              arm_id: 'variant-current',
              label: 'Current workspace query',
              repository: currentRepo,
              rev: currentRev,
              stratum: savedInv.stratum || app.metricsStratum || 'code_graph',
              assumption: 'Active reasoning query in current scene',
              expr: activeExpr,
            },
          ],
          signal: dataAbort.signal,
        });
        if (unmounted) return null;
        if (resp?.experiment) {
          app.comparativeExperiment = resp.experiment;
          setRibbonStatus(`Comparative experiment verified (delta ${String(resp.experiment.delta_digest || '').slice(0, 10)})`);
          renderReasoningRibbon();
          return resp.experiment;
        }
        if (resp?.error) {
          setRibbonStatus(resp.error);
          return null;
        }
      } catch (_) {}
    }

    const localState = buildReasoningLocalState();
    const localExp = evaluateComparativeExperimentLocal({
      title: expTitle,
      state: localState,
      arms: [
        {
          arm_id: 'baseline',
          label: savedInv.title || invId || 'Baseline',
          investigation_id: invId,
          repository: invRepo,
          rev: savedInv.rev || 'HEAD',
          current_head_rev: currentRev,
          stratum: savedInv.stratum || app.metricsStratum || 'code_graph',
          expr: savedInv.expr,
        },
        {
          arm_id: 'variant-current',
          label: 'Current workspace query',
          repository: currentRepo,
          rev: currentRev,
          current_head_rev: currentRev,
          stratum: savedInv.stratum || app.metricsStratum || 'code_graph',
          expr: activeExpr,
        },
      ],
    });
    if (!localExp.ok) {
      setRibbonStatus(`Compare failed: ${localExp.error}`);
      return null;
    }
    app.comparativeExperiment = localExp;
    setRibbonStatus(`Local comparative experiment computed (delta ${String(localExp.delta_digest || '').slice(0, 10)})`);
    renderReasoningRibbon();
    return localExp;
  }

  function invalidateInvestigationReopen(reason = 'superseded') {
    app.investigationReopenGen += 1;
    if (app.investigationReopenAbort) {
      try { app.investigationReopenAbort.abort(reason); } catch (_) {}
      app.investigationReopenAbort = null;
    }
  }

  function isInvestigationReopenCurrent(gen, adapterRef) {
    return !unmounted && gen === app.investigationReopenGen && activeAdapter === adapterRef;
  }

  function isRepoAuthorizedForReopen(repoId) {
    const target = String(repoId || '').trim();
    if (!target || target === 'default') return true;
    if (!app.repositoriesLoaded) return true;
    return app.repositories.some((r) => String(r?.id || r?.repo_key || r?.repo_id || '').trim() === target);
  }

  async function reopenSavedInvestigation(id) {
    const invApi = activeAdapter?.investigations;
    if (!id || !invApi || invApi.mode === 'disabled' || typeof invApi.reopen !== 'function') return null;

    invalidateInvestigationReopen('superseded_by_reopen');
    const reopenGen = app.investigationReopenGen;
    const adapterRef = activeAdapter;
    const reopenAbort = new AbortController();
    app.investigationReopenAbort = reopenAbort;
    const onDataAbort = () => {
      try { reopenAbort.abort('data_abort'); } catch (_) {}
    };
    if (dataAbort.signal.aborted) {
      reopenAbort.abort('data_abort');
    } else {
      dataAbort.signal.addEventListener('abort', onDataAbort, { once: true });
    }

    try {
      const data = await invApi.reopen(id, { signal: reopenAbort.signal });
      if (!isInvestigationReopenCurrent(reopenGen, adapterRef) || reopenAbort.signal.aborted) return null;
      if (data?.status === 403 || data?.code === 'unauthorized_repo' || data?.reproduction_status === 'unauthorized_repo') {
        app.activeInvestigation = null;
        app.investigationVerification = { tone: 'err', label: 'Unauthorized Repo' };
        renderReasoningRibbon();
        return data;
      }
      if (data?.status === 404 || data?.code === 'subject_unavailable' || data?.reproduction_status === 'subject_unavailable') {
        app.activeInvestigation = null;
        app.investigationVerification = { tone: 'warn', label: 'Subject Unavailable' };
        renderReasoningRibbon();
        return data;
      }
      const inv = data?.investigation || data;
      const invRepo = String(inv?.repository || inv?.repo_id || '').trim();
      if (invRepo && !isRepoAuthorizedForReopen(invRepo)) {
        app.activeInvestigation = null;
        app.investigationVerification = { tone: 'err', label: 'Unauthorized Repo' };
        renderReasoningRibbon();
        return { status: 403, code: 'unauthorized_repo', reproduction_status: 'unauthorized_repo' };
      }

      const targetRev = String(inv?.rev || '').trim();
      const targetCompare = String(inv?.compare_rev || '').trim();
      if (invRepo && invRepo !== app.selectedRepoId) {
        const switched = await switchRepository(invRepo, {
          preserveInvestigation: true,
          rev: targetRev || 'HEAD',
          compare: targetCompare,
        });
        if (!isInvestigationReopenCurrent(reopenGen, adapterRef) || reopenAbort.signal.aborted || switched === null) {
          return null;
        }
        if (!isRepoAuthorizedForReopen(invRepo)) {
          app.activeInvestigation = null;
          app.investigationVerification = { tone: 'err', label: 'Unauthorized Repo' };
          renderReasoningRibbon();
          return null;
        }
      } else if (
        targetRev
        && app.perspective === 'codebase'
        && typeof activeAdapter.fetchCodebaseMesh === 'function'
        && (targetRev !== app.codebaseRev || targetCompare !== app.codebaseCompare)
      ) {
        const loadedScene = await loadCodebaseMeshAtRev(targetRev, targetCompare, {
          refitCamera: false,
          skipReasoningReeval: true,
          fromInvestigationReopen: true,
        });
        if (!isInvestigationReopenCurrent(reopenGen, adapterRef) || reopenAbort.signal.aborted || loadedScene === null) {
          return null;
        }
      }

      if (!isInvestigationReopenCurrent(reopenGen, adapterRef) || reopenAbort.signal.aborted) return null;

      app.activeInvestigation = inv;
      setRibbonStatus('');
      const shortRev = String(inv?.rev || 'HEAD').slice(0, 7);
      const staleHead = Boolean(data?.stale_against_head || data?.head_freshness_status === 'stale_against_head' || data?.reproduction_status === 'stale_against_head');
      const exactMatch = data?.reproduced !== false && data?.verified_exact_match !== false && data?.reproduction_status !== 'drifted';
      if (staleHead && exactMatch) {
        app.investigationVerification = { tone: 'warn', label: `Exact Match @ ${shortRev} (stale_against_head)` };
      } else if (staleHead) {
        app.investigationVerification = { tone: 'warn', label: `Stale vs HEAD @ ${shortRev}` };
      } else if (exactMatch) {
        app.investigationVerification = { tone: 'ok', label: `Verified Exact Match @ ${shortRev}` };
      } else {
        app.investigationVerification = { tone: 'warn', label: `Reopened @ ${shortRev} (drift detected)` };
      }
      if (inv?.expr) {
        await applyReasoningExpr(inv.expr, { recordHistory: true, keepInvestigation: true, fromInvestigationReopen: true });
        if (!isInvestigationReopenCurrent(reopenGen, adapterRef) || reopenAbort.signal.aborted) return null;
      }
      const focusCid = String(inv?.selected_canonical_id || inv?.focus_canonical_id || '').trim();
      if (focusCid && app.entityByID.has(focusCid)) {
        selectCanonicalID(focusCid, { openInspector: false, showPopover: false, flyCamera: false });
      }
      app.reasoningRibbonVisible = true;
      app.savedPopoverOpen = false;
      syncUrlHash();
      renderReasoningRibbon();
      return data;
    } catch (err) {
      if (!isInvestigationReopenCurrent(reopenGen, adapterRef) || reopenAbort.signal.aborted || err?.name === 'AbortError') {
        return null;
      }
      setRibbonStatus(`Reopen failed: ${err?.message || 'error'}`);
      return null;
    } finally {
      dataAbort.signal.removeEventListener('abort', onDataAbort);
      if (app.investigationReopenAbort === reopenAbort) {
        app.investigationReopenAbort = null;
      }
    }
  }

  async function deleteSavedInvestigation(id) {
    const invApi = activeAdapter?.investigations;
    if (!id || !invApi || typeof invApi.remove !== 'function') return false;
    invalidateInvestigationReopen('delete_investigation');
    try {
      await invApi.remove(id, { signal: dataAbort.signal });
      const curId = app.activeInvestigation?.investigation_id || app.activeInvestigation?.id || '';
      if (curId === id) {
        app.activeInvestigation = null;
        app.investigationVerification = null;
      }
      await loadSavedInvestigations();
      renderReasoningRibbon();
      return true;
    } catch (_) {
      return false;
    }
  }

  async function restoreFromUrlHash() {
    if (!opts.syncUrlHash || !win?.location?.hash) return false;
    const hash = String(win.location.hash || '');
    if (hash.startsWith('#inv=')) {
      const id = decodeURIComponent(hash.slice(5));
      if (id) { await reopenSavedInvestigation(id); return true; }
    }
    if (hash.startsWith('#reason=')) {
      try {
        const expr = JSON.parse(decodeURIComponent(hash.slice(8)));
        await applyReasoningExpr(expr);
        return true;
      } catch (_) {}
    }
    return false;
  }


  function renderRepoMenu() {
    clearNode(repoMenu);
    const ecoBtn = el('button', 'dm-menu-item' + (app.ecosystem.active ? ' is-selected' : ''));
    ecoBtn.type = 'button';
    ecoBtn.setAttribute('role', 'option');
    ecoBtn.appendChild(el('span', '', 'Ecosystem Constellation'));
    ecoBtn.appendChild(el('span', 'dm-tag dm-tag--cyan', '0'));
    ecoBtn.addEventListener('click', () => {
      closePopovers();
      if (app.ecosystem.active) exitEcosystemScale(app.selectedRepoId);
      else enterEcosystemScale();
    });
    repoMenu.appendChild(ecoBtn);
    repoMenu.appendChild(el('div', 'dm-menu-sep'));

    if (app.repositories.length === 0) {
      repoMenu.appendChild(el('div', 'dm-menu-meta', 'No authorized repositories available.'));
    } else {
      for (const r of app.repositories) {
        const btn = el('button', 'dm-menu-item' + (!app.ecosystem.active && r.id === app.selectedRepoId ? ' is-selected' : ''));
        btn.type = 'button';
        btn.setAttribute('role', 'option');
        btn.appendChild(el('span', '', r.label || r.name || r.id));
        btn.appendChild(el('span', 'dm-tag', r.posture || r.freshness || app.capabilities.shortLabel));
        btn.addEventListener('click', () => {
          closePopovers();
          switchRepository(r.id);
        });
        repoMenu.appendChild(btn);
      }
    }
    if (app.capabilities.canInitializeRepo) {
      repoMenu.appendChild(el('div', 'dm-menu-sep'));
      const initBtn = el('button', 'dm-menu-item', '+ Initialize repository via Amnion...');
      initBtn.type = 'button';
      initBtn.addEventListener('click', () => { closePopovers(); openDrawer('amnion'); });
      repoMenu.appendChild(initBtn);
    }
  }

  function updateReadouts() {
    const sc = app.scene;
    const isPreview = app.capabilities.surface === 'signed_out_preview';
    const isFixture = isFixtureMode();
    const obsMode = currentObservationMode();
    rootContainer.setAttribute('data-observation-mode', obsMode);
    fixtureBanner.hidden = !isFixture;
    if (isFixture) {
      repoBtn.setAttribute('data-fixture-mode', 'true');
    } else {
      repoBtn.removeAttribute('data-fixture-mode');
    }

    if (app.ecosystem.active) {
      repoNameEl.textContent = 'Ecosystem';
      if (isFixture) {
        repoRefEl.textContent = 'OFFLINE FIXTURE';
        repoRefEl.className = 'dm-repo-ref is-fixture-pill';
        repoDot.className = 'dm-status-dot is-fixture';
      } else {
        repoRefEl.textContent = `${app.ecosystem.data?.repositories?.length || app.repositories.length} repos`;
        repoRefEl.className = 'dm-repo-ref';
        repoDot.className = 'dm-status-dot' + (isPreview ? ' is-preview' : '');
      }
    } else if (sc) {
      repoNameEl.textContent = sc.source?.repository_name || 'Repository';
      if (isFixture) {
        repoRefEl.textContent = 'OFFLINE FIXTURE';
        repoRefEl.className = 'dm-repo-ref is-fixture-pill';
        repoDot.className = 'dm-status-dot is-fixture';
      } else if (isPreview) {
        repoRefEl.textContent = 'Preview';
        repoRefEl.className = 'dm-repo-ref is-preview-pill';
        repoDot.className = 'dm-status-dot is-preview';
      } else {
        const br = sc.source?.branch || '';
        const integrity = recomputeObservationIntegrity();
        const obsShort = integrity.observed_head_sha ? integrity.observed_head_sha.slice(0, 7) : '';
        const projShort = integrity.last_projected_revision_sha ? integrity.last_projected_revision_sha.slice(0, 7) : '';
        const selShort = integrity.selected_revision_sha ? integrity.selected_revision_sha.slice(0, 7) : '';
        if (integrity.status === 'denied_transport') {
          repoRefEl.textContent = [br, 'access denied'].filter(Boolean).join(' · ');
          repoRefEl.className = 'dm-repo-ref';
          repoDot.className = 'dm-status-dot is-warn';
        } else if (integrity.status === 'unavailable_transport') {
          repoRefEl.textContent = [br, 'transport unavailable'].filter(Boolean).join(' · ');
          repoRefEl.className = 'dm-repo-ref';
          repoDot.className = 'dm-status-dot is-warn';
        } else if (integrity.status === 'missing_publication') {
          repoRefEl.textContent = [br, obsShort, 'unprojected'].filter(Boolean).join(' · ');
          repoRefEl.className = 'dm-repo-ref';
          repoDot.className = 'dm-status-dot is-warn';
        } else if (integrity.status === 'stale_behind_head') {
          repoRefEl.textContent = [br, `projected ${projShort}`, `HEAD ${obsShort}`].filter(Boolean).join(' · ');
          repoRefEl.className = 'dm-repo-ref';
          repoDot.className = 'dm-status-dot is-warn';
        } else if (integrity.status === 'historical_selection') {
          repoRefEl.textContent = [br, `viewing ${selShort}`, `HEAD ${obsShort}`].filter(Boolean).join(' · ');
          repoRefEl.className = 'dm-repo-ref';
          repoDot.className = 'dm-status-dot is-warn';
        } else {
          const sha = obsShort || (sc.source?.observed_head_sha ? sc.source.observed_head_sha.slice(0, 7) : '');
          repoRefEl.textContent = [br, sha].filter(Boolean).join(' · ');
          repoRefEl.className = 'dm-repo-ref';
          repoDot.className = 'dm-status-dot' + (integrity.is_current && sc.source?.coverage === 'observed' ? '' : ' is-warn');
        }
      }

      if (app.perspective === 'codebase' && app.codebaseMesh) {
        const a = app.codebaseMesh.anchor || {};
        const compCnt = (app.codebaseMesh.components || []).length;
        const pag = app.observationIntegrity?.pagination;
        const pagNote = pag?.is_bounded_partial && pag.loaded_count !== null && pag.total_count !== null
          ? ` · ${pag.loaded_count}/${pag.total_count} loaded`
          : '';
        coverageText.textContent = `${compCnt} modules · ${a.governed_commit_count || 0} commits${pagNote}`;
      } else {
        const contractTables = sc.logical_contract?.table_count || 36;
        const statusLabel = app.observationIntegrity && !app.observationIntegrity.is_current
          ? app.observationIntegrity.status
          : (sc.source?.coverage || 'observed');
        coverageText.textContent = `${contractTables} tables · ${statusLabel}`;
      }
    } else {
      repoNameEl.textContent = isFixture ? 'Offline Fixture' : (isPreview ? 'Preview' : 'Repositories');
      repoRefEl.textContent = isFixture ? 'OFFLINE FIXTURE' : (isPreview ? 'Preview' : '');
      repoRefEl.className = isFixture ? 'dm-repo-ref is-fixture-pill' : (isPreview ? 'dm-repo-ref is-preview-pill' : 'dm-repo-ref');
      repoDot.className = 'dm-status-dot' + (isFixture ? ' is-fixture' : (isPreview ? ' is-preview' : ''));
    }

    if (app.reentryPosture) {
      const p = app.reentryPosture.posture;
      reentryPostureTag.textContent = p === 'quiet_verified_evolution' ? 'Quiet' : (p === 'actionable_exception' ? 'Attention' : 'Incomplete');
      reentryPostureTag.className = 'dm-tag ' + (p === 'quiet_verified_evolution' ? 'dm-tag--ok' : (p === 'actionable_exception' ? 'dm-tag--err' : 'dm-tag--warn'));
    }
    syncAmnionAttentionIndicator();
    syncTelemetryMeta();
  }

  function syncTelemetryMeta() {
    const count = app.perspective === 'codebase' && app.codebaseMesh
      ? (app.codebaseMesh.components || []).length
      : (app.scene?.entities?.length || 0);
    const unit = app.perspective === 'codebase' ? 'modules' : 'entities';
    const tel = app.gpuEngine?.telemetry || {};
    const shadow = app.gpuEngine?.shadowSize || 0;
    const fps = tel.fps || 0;
    const backendTag = isWebGL2Mode() ? `${fps} FPS` : '2D Fallback';
    instMeta.textContent = `${backendTag} · ${count} ${unit} · shadow ${shadow}px`;
  }

  function renderStructuralDiffStrip() {
    clearNode(structDiffStrip);
    const diff = app.quantitativeMetrics?.structural_diff;
    if (!app.codebaseCompare || !diff) {
      structDiffStrip.hidden = true;
      return;
    }
    const chips = formatStructuralDiffChips(diff, app.metricsStratum);
    for (const c of chips) {
      const chip = el('span', 'dm-tag');
      chip.appendChild(el('span', 'dm-muted', `${c.label}: `));
      const valCls = c.tone === 'ok' ? 'dm-sdiff-v--ok' : (c.tone === 'err' ? 'dm-sdiff-v--err' : (c.tone === 'warn' ? 'dm-sdiff-v--warn' : ''));
      chip.appendChild(el('span', `dm-mono ${valCls}`.trim(), c.value));
      structDiffStrip.appendChild(chip);
    }
    structDiffStrip.hidden = false;
  }

  function updateHistoricalFreezeBadge() {
    const guard = buildHistoricalFreezeGuard({
      perspective: app.perspective,
      pinnedHeadSha: app.codebaseHistory?.pinned_head_sha || '',
      activeRevSha: app.codebaseMesh?.revision?.sha || app.codebaseRev || '',
      streamScrubActive: Boolean(app.viewerState.streamScrubActive),
    });
    if (guard.freezeGeometry && app.backgroundLiveUpdatesCount > 0) {
      liveFreezeBadge.textContent = `Frozen (+${app.backgroundLiveUpdatesCount} live)`;
      liveFreezeBadge.hidden = false;
    } else {
      liveFreezeBadge.hidden = true;
    }
  }

  function updateCommitWhisper(overrideEntry = null) {
    const rev = overrideEntry || app.codebaseMesh?.revision;
    if (!rev || (!app.scrubbingCommit && !app.codebasePlaying && rev.is_head)) {
      commitWhisper.hidden = true;
      return;
    }
    commitWhisperMeta.textContent = `${rev.short_sha || ''} · ${formatShortDate(rev.timestamp)}`;
    commitWhisperSubj.textContent = truncateText(rev.subject || '', 84);
    commitWhisper.hidden = false;
  }

  async function loadHealth() {
    if (typeof activeAdapter.fetchHealth !== 'function') return null;
    try {
      const h = await activeAdapter.fetchHealth({ signal: dataAbort.signal });
      if (unmounted) return null;
      app.health = h || null;
      if (h?.version) app.version = h.version;
      if (app.capabilities.surface === 'local_desktop') {
        if (h?.amnion_enabled === true && h?.amnion_startup_unavailable !== true && h?.interaction_degraded !== true) {
          app.amnionLiveAvailable = true;
          app.amnionLiveReason = '';
        } else {
          app.amnionLiveAvailable = false;
          app.amnionLiveReason = (h?.amnion_startup_unavailable || h?.interaction_degraded)
            ? 'Optional local Pincher/Amnion runtime unavailable; read-only observation remains active.'
            : 'Local execution disabled; read-only observation remains active.';
        }
      }
      renderRuntimeCapabilitiesStrip();
      renderEnvironmentSection();
      updateReadouts();
      return app.health;
    } catch (_) {
      return null;
    }
  }

  async function loadRepositories() {
    if (typeof activeAdapter.fetchRepositories !== 'function') return [];
    try {
      const body = await activeAdapter.fetchRepositories({ signal: dataAbort.signal });
      if (unmounted) return [];
      app.repositories = Array.isArray(body) ? body : (Array.isArray(body?.repositories) ? body.repositories : []);
      app.repositoriesLoaded = true;
      if (!app.selectedRepoId && app.repositories.length > 0) app.selectedRepoId = app.repositories[0].id;
      renderRepoMenu();
      return app.repositories;
    } catch (_) {
      app.repositories = [];
      renderRepoMenu();
      return [];
    }
  }

  async function fetchQuantitativeMetrics(rev, compare = '') {
    if (typeof activeAdapter.fetchCodebaseMetrics !== 'function') return null;
    const epoch = app.metricsEpoch.next();
    try {
      const data = await activeAdapter.fetchCodebaseMetrics({
        repoId: app.selectedRepoId,
        rev,
        compare,
        signal: dataAbort.signal,
      });
      if (!app.metricsEpoch.isCurrent(epoch) || unmounted) return null;
      app.quantitativeMetrics = data || null;
      if (app.gpuEngine && typeof app.gpuEngine.setQuantitativeMetrics === 'function') {
        app.gpuEngine.setQuantitativeMetrics(app.quantitativeMetrics, app.analyticalField, app.metricsStratum);
      }
      renderStructuralDiffStrip();
      requestDraw();
      return app.quantitativeMetrics;
    } catch (_) {
      return null;
    }
  }

  function syncCodebaseSlider() {
    const samples = app.codebaseHistory?.overview_samples || [];
    cbSlider.min = '0';
    cbSlider.max = String(Math.max(0, samples.length - 1));
    const curSHA = app.codebaseMesh?.revision?.sha || app.codebaseHistory?.pinned_head_sha || '';
    let idx = Math.max(0, samples.length - 1);
    if (curSHA && samples.length > 0) {
      const exact = samples.findIndex((s) => s.sha === curSHA);
      if (exact >= 0) idx = exact;
    }
    cbSlider.value = String(idx);
    const rev = app.codebaseMesh?.revision;
    if (rev) {
      const tag = rev.is_genesis ? 'Genesis' : (rev.is_head ? 'HEAD' : `${(rev.index ?? 0) + 1}/${rev.governed_count || samples.length}`);
      cbRevLabel.textContent = `${tag} · ${rev.short_sha || ''}`;
    }
  }

  async function ensureDualGovernanceScene({ force = false } = {}) {
    if (app.govScene && !force) return app.govScene;
    if (typeof activeAdapter.fetchGovernanceScene !== 'function') return null;
    try {
      const sc = await activeAdapter.fetchGovernanceScene({ repoId: app.selectedRepoId, signal: dataAbort.signal });
      if (unmounted) return null;
      app.govScene = sc || null;
      if (app.gpuEngine && app.govScene && typeof app.gpuEngine.setDualGovernanceScene === 'function') {
        app.gpuEngine.setDualGovernanceScene(app.govScene);
      }
      return app.govScene;
    } catch (_) {
      return null;
    }
  }

  async function loadCodebaseMeshAtRev(rev, compare = '', { refitCamera = false, skipReasoningReeval = false, fromInvestigationReopen = false } = {}) {
    if (typeof activeAdapter.fetchCodebaseMesh !== 'function') return null;
    const t0 = typeof performance !== 'undefined' ? performance.now() : Date.now();
    if (!fromInvestigationReopen && !skipReasoningReeval) {
      invalidateInvestigationReopen('load_revision');
    }
    const epoch = app.meshEpoch.next();
    app.codebaseRev = rev || 'HEAD';
    app.codebaseCompare = compare || '';
    app.reasoningEpoch.invalidate();

    const isPinnedMatchingRev = Boolean(
      skipReasoningReeval
      || (app.activeInvestigation && app.activeInvestigation.rev && app.activeInvestigation.rev === app.codebaseRev),
    );
    if (!isPinnedMatchingRev) {
      app.activeInvestigation = null;
      app.investigationVerification = null;
      app.reasoningResult = null;
      if (app.gpuEngine?.supported && typeof app.gpuEngine.setReasoningOverlay === 'function') {
        app.gpuEngine.setReasoningOverlay(null);
      }
      renderReasoningRibbon();
    }

    const meshPayload = await activeAdapter.fetchCodebaseMesh({
      repoId: app.selectedRepoId,
      rev: app.codebaseRev,
      compare: app.codebaseCompare,
      pinnedHead: app.codebaseHistory?.pinned_head_sha || '',
      signal: dataAbort.signal,
    });
    if (!app.meshEpoch.isCurrent(epoch) || unmounted) return null;
    app.codebaseMesh = meshPayload;

    app.codebaseOverlay = null;
    if ((app.govOverlayEnabled || app.dimensions.governance) && typeof activeAdapter.fetchCodebaseOverlay === 'function') {
      try {
        const ov = await activeAdapter.fetchCodebaseOverlay({
          repoId: app.selectedRepoId,
          rev: app.codebaseMesh?.revision?.sha || app.codebaseRev,
          pinnedHead: app.codebaseHistory?.pinned_head_sha || '',
          signal: dataAbort.signal,
        });
        if (!app.meshEpoch.isCurrent(epoch) || unmounted) return null;
        app.codebaseOverlay = ov || null;
      } catch (_) {}
    }

    if (!app.meshEpoch.isCurrent(epoch) || unmounted) return null;
    app.scene = codebaseMeshToScene(app.codebaseMesh, app.codebaseOverlay);
    rebuildSceneIndices();
    if (app.dimensions.governance) {
      await ensureDualGovernanceScene();
      if (!app.meshEpoch.isCurrent(epoch) || unmounted) return null;
    }
    if (app.gpuEngine) {
      if (typeof app.gpuEngine.setGovernanceOverlayData === 'function') {
        app.gpuEngine.setGovernanceOverlayData(app.codebaseOverlay, app.codebaseMesh?.revision?.sha || '');
      }
      if (typeof app.gpuEngine.setDimensions === 'function') {
        app.gpuEngine.setDimensions(app.dimensions, app.governanceBlend);
      }
    }
    pushActiveSceneToGpu(refitCamera, { animateMorph: !refitCamera });
    app.sceneLoadMs = Math.round(((typeof performance !== 'undefined' ? performance.now() : Date.now()) - t0) * 100) / 100;
    updateReadouts();
    syncCodebaseSlider();
    syncControlsUI();
    updateCommitWhisper();
    updateHistoricalFreezeBadge();
    await fetchQuantitativeMetrics(app.codebaseMesh?.revision?.sha || app.codebaseRev, app.codebaseCompare);
    if (!app.meshEpoch.isCurrent(epoch) || unmounted) return null;
    if (!isPinnedMatchingRev && app.reasoningHistory?.present) {
      await applyReasoningExpr(app.reasoningHistory.present, { recordHistory: false });
    }
    if (app.activeMode === 'structure') renderStructureView();
    if (app.drawerOpen) renderDrawerContent();
    requestDraw();
    return app.scene;
  }

  async function loadCodebasePerspective({ refitCamera = false, skipReasoningReeval = false, fromInvestigationReopen = false, switchEpoch = null } = {}) {
    if (typeof activeAdapter.fetchCodebaseHistory === 'function') {
      try {
        const hist = await activeAdapter.fetchCodebaseHistory({
          repoId: app.selectedRepoId,
          pinnedHead: urlParams.get('pinned_head') || '',
          signal: dataAbort.signal,
        });
        if (unmounted || (switchEpoch !== null && !app.repoSwitchEpoch.isCurrent(switchEpoch))) return null;
        app.codebaseHistory = hist || null;
        syncCodebaseSlider();
      } catch (_) {}
    }
    if (unmounted || (switchEpoch !== null && !app.repoSwitchEpoch.isCurrent(switchEpoch))) return null;
    return loadCodebaseMeshAtRev(app.codebaseRev || 'HEAD', app.codebaseCompare, {
      refitCamera,
      skipReasoningReeval,
      fromInvestigationReopen,
    });
  }

  async function loadGovernancePerspective({ refitCamera = false, preserveSelection = true, switchEpoch = null } = {}) {
    if (typeof activeAdapter.fetchGovernanceScene !== 'function') return null;
    const t0 = typeof performance !== 'undefined' ? performance.now() : Date.now();
    const sc = await activeAdapter.fetchGovernanceScene({ repoId: app.selectedRepoId, signal: dataAbort.signal });
    if (unmounted || !sc || (switchEpoch !== null && !app.repoSwitchEpoch.isCurrent(switchEpoch))) return null;
    app.govScene = sc;
    app.scene = sc;
    rebuildSceneIndices();


    if (!preserveSelection) {
      app.viewerState.selectedCanonicalID = null;
      app.viewerState.isolatedCanonicalID = null;
    } else {
      if (app.viewerState.selectedCanonicalID && !app.entityByID.has(app.viewerState.selectedCanonicalID)) {
        app.viewerState.selectedCanonicalID = null;
      }
      if (app.viewerState.isolatedCanonicalID && !app.entityByID.has(app.viewerState.isolatedCanonicalID)) {
        app.viewerState.isolatedCanonicalID = null;
      }
    }
    pushActiveSceneToGpu(refitCamera);
    app.sceneLoadMs = Math.round(((typeof performance !== 'undefined' ? performance.now() : Date.now()) - t0) * 100) / 100;
    syncStreamControls();
    updateReadouts();
    syncControlsUI();
    if (app.activeMode === 'structure') renderStructureView();
    if (app.drawerOpen) renderDrawerContent();
    requestDraw();
    return sc;
  }

  async function fetchSupervisoryReentry(baselineRef = '') {
    if (typeof activeAdapter.fetchSupervisoryReentry !== 'function') return null;
    try {
      const body = await activeAdapter.fetchSupervisoryReentry({
        repoId: app.selectedRepoId,
        baselineRef,
        signal: dataAbort.signal,
      });
      if (unmounted) return null;
      app.reentryData = body || null;
      app.reentryPosture = body?.display_posture || deriveSupervisoryDisplayPosture(body);
      if (app.perspective === 'governance' && app.scene) {
        app.markerMap = projectSupervisoryMarkers(app.scene, app.reentryData);
        pushActiveSceneToGpu(false);
      }
      updateReadouts();
      if (app.drawerOpen && app.drawerTab === 'reentry') renderReentryPane();
      return app.reentryData;
    } catch (_) {
      app.reentryPosture = deriveSupervisoryDisplayPosture(null);
      updateReadouts();
      return null;
    }
  }

  function syncStreamControls() {
    const streams = app.govScene?.event_streams || [];
    clearNode(streamSelect);
    if (streams.length === 0) {
      const opt = el('option', '', 'No streams'); opt.value = ''; streamSelect.appendChild(opt);
      streamSeq.min = '1'; streamSeq.max = '1'; streamSeq.value = '1';
      streamSeqLabel.textContent = 'seq 0';
      return;
    }
    for (const st of streams) {
      const opt = el('option', '', `${st.stream} (${st.min_seq}..${st.max_seq})`);
      opt.value = st.stream;
      if (st.stream === app.viewerState.streamSelection) opt.selected = true;
      streamSelect.appendChild(opt);
    }
    const active = streams.find((s) => s.stream === streamSelect.value) || streams[0];
    app.viewerState.streamSelection = active.stream;
    streamSeq.min = String(active.min_seq || 1);
    streamSeq.max = String(Math.max(active.min_seq || 1, active.max_seq || 1));
    if (!app.viewerState.streamScrubActive) app.viewerState.streamSeqCutoff = active.max_seq || 1;
    streamSeq.value = String(app.viewerState.streamSeqCutoff || active.max_seq || 1);
    streamSeqLabel.textContent = `seq ${streamSeq.value}`;
    liveBtn.textContent = app.viewerState.streamScrubActive ? 'Pinned' : 'Live';
  }


  function stopPlayback() {
    app.codebasePlaying = false;
    if (app.codebasePlayTimer) {
      clearInterval(app.codebasePlayTimer);
      app.codebasePlayTimer = null;
    }
    syncControlsUI();
  }

  function togglePlayback() {
    if (app.codebasePlaying) { stopPlayback(); return; }
    const samples = app.codebaseHistory?.overview_samples || [];
    if (samples.length < 2) return;
    app.timelineVisible = true;
    app.codebasePlaying = true;
    let idx = Number(cbSlider.value) || 0;
    if (idx >= samples.length - 1) idx = 0;
    syncControlsUI();
    const speed = app.codebasePlaySpeeds[app.codebasePlaySpeedIdx] || app.codebasePlaySpeeds[1];
    let playTickInFlight = false;
    app.codebasePlayTimer = setInterval(() => {
      if (!app.codebasePlaying || unmounted) { stopPlayback(); return; }
      if (doc?.hidden === true || playTickInFlight) return;
      idx += 1;
      if (idx >= samples.length) { stopPlayback(); return; }
      cbSlider.value = String(idx);
      updateCommitWhisper(samples[idx]);
      playTickInFlight = true;
      loadCodebaseMeshAtRev(samples[idx].sha, app.codebaseCompare, { refitCamera: false })
        .catch(() => stopPlayback())
        .finally(() => { playTickInFlight = false; });
    }, speed.ms);
  }

  async function stepCodebaseCommit(delta) {
    stopPlayback();
    const samples = app.codebaseHistory?.overview_samples || [];
    if (samples.length < 2) return;
    const curIdx = Math.max(0, Math.min(samples.length - 1, Number(cbSlider.value) || (samples.length - 1)));
    const nextIdx = Math.max(0, Math.min(samples.length - 1, curIdx + delta));
    if (nextIdx === curIdx) return;
    app.timelineVisible = true;
    cbSlider.value = String(nextIdx);
    updateCommitWhisper(samples[nextIdx]);
    await loadCodebaseMeshAtRev(samples[nextIdx].sha, app.codebaseCompare, { refitCamera: false });
  }


  async function enterEcosystemScale() {
    invalidateInvestigationReopen('enter_ecosystem');
    if (typeof activeAdapter.fetchEcosystem !== 'function') return null;
    app.ecosystem.loading = true;
    try {
      const data = await activeAdapter.fetchEcosystem({ signal: dataAbort.signal });
      if (unmounted) return null;
      app.ecosystem.data = data || null;
      app.ecosystem.active = Boolean(data);
      if (app.gpuEngine && data && typeof app.gpuEngine.setEcosystemData === 'function') {
        app.gpuEngine.setEcosystemData(data, { active: true, selectedRepoId: app.selectedRepoId, frameCamera: true });
      }
      syncVernierUI('ecosystem');
      updateReadouts();
      requestDraw();
      return data;
    } finally {
      app.ecosystem.loading = false;
    }
  }

  async function exitEcosystemScale(targetRepoId = '') {
    invalidateInvestigationReopen('exit_ecosystem');
    app.ecosystem.active = false;
    if (app.gpuEngine && app.ecosystem.data && typeof app.gpuEngine.setEcosystemData === 'function') {
      app.gpuEngine.setEcosystemData(app.ecosystem.data, { active: false, selectedRepoId: targetRepoId || app.selectedRepoId, frameCamera: false });
    }
    syncVernierUI('repository');
    if (targetRepoId && targetRepoId !== app.selectedRepoId) {
      await switchRepository(targetRepoId);
    } else {
      updateReadouts();
      requestDraw();
    }
  }

  async function openSpacetimeForComponent(compId, { canonicalId = null, openInspector = true } = {}) {
    invalidateInvestigationReopen('open_spacetime');
    if (!compId || typeof activeAdapter.fetchCodebaseTrajectory !== 'function') return null;
    app.spacetime.loading = true;
    try {
      const traj = await activeAdapter.fetchCodebaseTrajectory({ repoId: app.selectedRepoId, compId, signal: dataAbort.signal });
      if (unmounted || !traj) return null;
      app.spacetime.active = true;
      app.spacetime.domain = 'codebase';
      app.spacetime.componentId = compId;
      app.spacetime.canonicalId = canonicalId;
      app.spacetime.trajectory = traj;
      app.spacetime.selectedIndex = Math.max(0, (traj.slices?.length || 1) - 1);
      app.dimensions.time = true;
      stCompLabel.textContent = `Spacetime · ${compId}`;
      spacetimeBar.hidden = false;
      if (app.gpuEngine && typeof app.gpuEngine.setSpacetimeTrajectory === 'function') {
        app.gpuEngine.setSpacetimeTrajectory(traj, {
          active: true,
          scaleMode: app.spacetime.scaleMode,
          selectedIndex: app.spacetime.selectedIndex,
        });
      }
      syncControlsUI();
      if (openInspector) openDrawer('inspect');
      requestDraw();
      return traj;
    } finally {
      app.spacetime.loading = false;
    }
  }

  async function openGovernanceSpacetime(canonicalId, { openInspector = true } = {}) {
    invalidateInvestigationReopen('open_spacetime');
    if (!canonicalId || typeof activeAdapter.fetchGovernanceTrajectory !== 'function') return null;
    app.spacetime.loading = true;
    try {
      const traj = await activeAdapter.fetchGovernanceTrajectory({ repoId: app.selectedRepoId, canonicalId, signal: dataAbort.signal });
      if (unmounted || !traj) return null;
      app.spacetime.active = true;
      app.spacetime.domain = 'governance';
      app.spacetime.canonicalId = canonicalId;
      app.spacetime.trajectory = traj;
      app.dimensions.time = true;
      stCompLabel.textContent = `Gov Spacetime · ${traj.subject_label || canonicalId}`;
      spacetimeBar.hidden = false;
      syncControlsUI();
      if (openInspector) openDrawer('inspect');
      requestDraw();
      return traj;
    } finally {
      app.spacetime.loading = false;
    }
  }

  function closeSpacetime({ restoreCamera = true } = {}) {
    app.spacetime.active = false;
    app.spacetime.trajectory = null;
    app.dimensions.time = false;
    spacetimeBar.hidden = true;
    stCloudOverlay.hidden = true;
    if (app.gpuEngine && typeof app.gpuEngine.setSpacetimeTrajectory === 'function') {
      app.gpuEngine.setSpacetimeTrajectory(null, { active: false });
      if (restoreCamera) app.gpuEngine.resetCamera(false);
    }
    syncControlsUI();
    requestDraw();
  }


  async function toggleDimension(dimName, forcedVal) {
    if (dimName === 'structure') return;
    const nextVal = forcedVal !== undefined ? Boolean(forcedVal) : !app.dimensions[dimName];
    app.dimensions[dimName] = nextVal;
    if (dimName === 'time') {
      if (nextVal) {
        const ent = app.entityByID.get(app.viewerState.selectedCanonicalID) || app.scene?.entities?.[0];
        if (ent && ent.key?.kind === 'source_component') {
          await openSpacetimeForComponent(ent.key.id, { canonicalId: ent.canonical_id, openInspector: false });
        }
      } else {
        closeSpacetime({ restoreCamera: true });
      }
    } else if (dimName === 'governance' && nextVal) {
      await ensureDualGovernanceScene();
    }
    syncGpuSceneState();
    syncControlsUI();
  }

  async function setPerspective(nextPersp) {
    const p = nextPersp === 'governance' ? 'governance' : 'codebase';
    if (app.perspective === p && app.scene) return;
    invalidateInvestigationReopen('perspective_change');
    app.perspective = p;
    hideObjectPopover();
    syncControlsUI();
    if (p === 'codebase') await loadCodebasePerspective({ refitCamera: true });
    else await loadGovernancePerspective({ refitCamera: true, preserveSelection: false });
  }

  function setMode(mode) {
    app.activeMode = ALL_MODES.includes(mode) ? mode : 'mesh';
    app.viewerState = switchMode(app.viewerState, app.activeMode === 'structure' || app.activeMode === 'schematic' ? 'mesh' : app.activeMode);
    structureView.hidden = app.activeMode !== 'structure';
    if (app.activeMode === 'structure') renderStructureView();
    syncControlsUI();
    syncGpuSceneState();
  }

  function syncVernierUI(activeScale) {
    for (const t of vernierTicks) {
      const on = t.dataset.scale === activeScale;
      t.classList.toggle('is-active', on);
      t.setAttribute('aria-selected', on ? 'true' : 'false');
    }
  }

  async function jumpToScale(targetScale) {
    syncVernierUI(targetScale);
    if (targetScale === 'ecosystem') {
      await enterEcosystemScale();
      return;
    }
    if (app.ecosystem.active) await exitEcosystemScale(app.selectedRepoId);
    if (!app.gpuEngine?.supported) return;
    const base = app.gpuEngine.baseDistance || 11.0;
    const distByScale = { repository: base, region: base * 0.72, module: base * 0.45, file: base * 0.28, symbol: base * 0.16 };
    app.gpuEngine.cam.targetDistance = distByScale[targetScale] || base;
    requestDraw();
  }

  function resetCamera() {
    if (app.gpuEngine) app.gpuEngine.resetCamera(false);
    app.cam = { x: 0, y: 0, zoom: 1.0 };
    syncVernierUI(app.ecosystem.active ? 'ecosystem' : 'repository');
    requestDraw();
  }

  function adjustZoom(factor) {
    if (app.gpuEngine?.supported) {
      app.gpuEngine.zoomBy(factor);
    } else {
      app.cam.zoom = Math.max(0.25, Math.min(6, app.cam.zoom * factor));
    }
    requestDraw();
  }

  function toggleDissect(forceVal) {
    app.dissectActive = forceVal !== undefined ? Boolean(forceVal) : !app.dissectActive;
    syncControlsUI();
    syncGpuSceneState();
  }

  async function applyAnalyticalField(fieldId) {
    if (fieldId === 'structural_sensitivity') {
      await toggleSensitivityLens(true);
      return;
    }
    if (app.frontier.sensitivityLensOn) {
      app.frontier.sensitivityLensOn = false;
      if (app.gpuEngine && typeof app.gpuEngine.setSensitivityField === 'function') {
        app.gpuEngine.setSensitivityField(null);
      }
    }
    app.analyticalField = ANALYTICAL_FIELD_MAP[fieldId] ? fieldId : 'committed_bytes';
    if (app.gpuEngine && typeof app.gpuEngine.setQuantitativeMetrics === 'function') {
      app.gpuEngine.setQuantitativeMetrics(app.quantitativeMetrics, app.analyticalField, app.metricsStratum);
    }
    syncControlsUI();
    syncGpuSceneState();
  }

  async function applyMetricsStratum(stratum) {
    app.metricsStratum = stratum === 'full_graph' ? 'full_graph' : 'code_graph';
    if (app.gpuEngine && typeof app.gpuEngine.setQuantitativeMetrics === 'function') {
      app.gpuEngine.setQuantitativeMetrics(app.quantitativeMetrics, app.analyticalField, app.metricsStratum);
    }
    renderStructuralDiffStrip();
    syncControlsUI();
    syncGpuSceneState();
  }


  function renderStructureView() {
    if (structureView.hidden) return;
    clearNode(structureBody);
    const ents = app.scene?.entities || [];
    const q = app.structureQuery.trim().toLowerCase();
    const filtered = ents.filter((e) => !q || `${e.label || ''} ${e.key?.id || ''} ${e.fields?.layer || ''}`.toLowerCase().includes(q));
    const shown = filtered.slice(0, 200);
    structureCount.textContent = filtered.length > 200 ? `Showing 200 of ${filtered.length}` : `${filtered.length} records`;
    for (const e of shown) {
      const row = el('div', 'dm-jump-row');
      row.setAttribute('role', 'treeitem');
      row.appendChild(el('span', '', e.label || e.key?.id));
      const right = el('span', 'dm-jump-row-actions');
      right.appendChild(el('span', 'dm-tag', e.fields?.layer || e.key?.kind || 'record'));
      const addBtn = el('button', 'dm-struct-reason-btn', 'Add to Reason');
      addBtn.type = 'button';
      addBtn.addEventListener('click', (ev) => {
        ev.stopPropagation();
        composeOperandIntoReasoning(createAtom('entity', { ids: [e.canonical_id] }), app.reasoningPendingOp || 'union');
      });
      right.appendChild(addBtn);
      row.appendChild(right);
      row.addEventListener('click', () => {
        setMode('mesh');
        selectCanonicalID(e.canonical_id, { openInspector: true, flyCamera: true });
      });
      structureBody.appendChild(row);
    }
  }

  function renderInspectPane() {
    withPreservedScrollAndFocus(paneInspect, () => {
      clearNode(paneInspect);
      const cid = app.viewerState.selectedCanonicalID;
      const ent = cid ? app.entityByID.get(cid) : null;
      if (!ent) {
        const card = el('div', 'dm-card');
        card.appendChild(el('h3', 'dm-card-title', 'Specimen Overview'));
        card.appendChild(el('p', 'dm-muted', 'Click any module, cluster, or governance record on the 3D canvas to inspect provenance, 4-Reality proof posture, and blast radius.'));
        const dl = el('dl', 'dm-kv');
        for (const [k, v] of [
          ['Repository', app.scene?.source?.repository_name || 'None'],
          ['Perspective', app.perspective],
          ['Entities', String(app.scene?.entities?.length || 0)],
          ['Edges', String(app.scene?.edges?.length || 0)],
          ['Engine', `${SUPERSTRUCTURE_ENGINE_CONTRACT.engine_id} (${SUPERSTRUCTURE_VERSION})`],
        ]) {
          dl.appendChild(el('dt', '', k));
          dl.appendChild(el('dd', 'dm-mono', v));
        }
        card.appendChild(dl);
        paneInspect.appendChild(card);

        const sceneCaps = Array.isArray(app.scene?.capsule_captions) ? app.scene.capsule_captions : [];
        if (sceneCaps.length > 0) {
          const capListCard = el('section', 'dm-card dm-caption-list-card');
          capListCard.setAttribute('data-caption-schema', CAPSULE_CAPTION_SCHEMA);
          capListCard.appendChild(el('h3', 'dm-card-title', `Epistemic Capsule Captions (${sceneCaps.length})`));
          for (const cap of sceneCaps) {
            const tierKey = cap.certainty?.tier || 'unobserved';
            const tierMeta = EPISTEMIC_TIER_GRAMMAR[tierKey] || EPISTEMIC_TIER_GRAMMAR.unobserved;
            const row = el('button', 'dm-caption-summary-row');
            row.type = 'button';
            row.setAttribute('data-caption-view', 'short');
            row.setAttribute('data-epistemic-tier', tierKey);
            const pill = el('span', `dm-epistemic-pill dm-epistemic-pill--${tierKey}`, `${tierMeta.glyph} ${tierMeta.label}`);
            row.appendChild(pill);
            row.appendChild(el('span', 'dm-caption-summary-text', cap.short_text || cap.capsule_id));
            row.addEventListener('click', () => {
              const targetLoc = (cap.evidence_locators || []).find((l) => l.source_ref && app.entityByID.has(l.source_ref));
              if (targetLoc) {
                selectCanonicalID(targetLoc.source_ref, { openInspector: true, flyCamera: true });
              }
            });
            capListCard.appendChild(row);
          }
          paneInspect.appendChild(capListCard);
        }
        return;
      }

      const card = el('div', 'dm-card');
      card.appendChild(el('h3', 'dm-card-title', ent.label || ent.key?.id));
      const dl = el('dl', 'dm-kv');
      for (const [k, v] of [
        ['Canonical ID', ent.canonical_id],
        ['Layer / Kind', ent.fields?.layer || ent.key?.kind || 'record'],
        ['Proof Posture', proofLabel(ent)],
        ['Source Path', ent.provenance?.source_location || '-'],
        ['Size / Files', ent.fields?.source_bytes ? `${formatBytes(ent.fields.source_bytes)} (${ent.fields.file_count || 0} files)` : '-'],
        ['Connected Links', String(app.degreeMap.get(ent.canonical_id) || 0)],
      ]) {
        dl.appendChild(el('dt', '', k));
        dl.appendChild(el('dd', 'dm-mono', v));
      }
      card.appendChild(dl);
      paneInspect.appendChild(card);

      const epCaption = resolveEntityEpistemicCaption(app.scene, ent);
      if (epCaption) {
        const tierKey = epCaption.certainty?.tier || 'unobserved';
        const tierMeta = EPISTEMIC_TIER_GRAMMAR[tierKey] || EPISTEMIC_TIER_GRAMMAR.unobserved;
        const capCard = el('section', 'dm-card dm-caption-card');
        capCard.setAttribute('data-caption-schema', epCaption.schema_version || CAPSULE_CAPTION_SCHEMA);
        capCard.setAttribute('data-caption-view', 'long');
        capCard.setAttribute('data-epistemic-tier', tierKey);

        const capHead = el('div', 'dm-caption-card-head');
        capHead.appendChild(el('h3', 'dm-card-title', 'Epistemic Capsule Caption'));
        const pill = el('span', `dm-epistemic-pill dm-epistemic-pill--${tierKey}`, `${tierMeta.glyph} ${tierMeta.label}`);
        pill.setAttribute('data-epistemic-tier', tierKey);
        capHead.appendChild(pill);
        capCard.appendChild(capHead);

        capCard.appendChild(el('div', 'dm-muted dm-mono dm-caption-meta', [
          `rev ${epCaption.certainty?.source_revision || 'unavailable'}`,
          epCaption.certainty?.freshness || 'disconnected',
          epCaption.certainty?.confident_verbs_admitted ? 'Current-candidate kernel proof' : 'Confident completion language withheld',
        ].join(' · ')));

        const capDL = el('dl', 'dm-kv dm-caption-kv');
        for (const [dimKey, dimLabel, dimVal] of [
          ['what_is_different', 'What is different', epCaption.dimensions?.what_is_different || ''],
          ['why', 'Why', epCaption.dimensions?.why || ''],
          ['impact', 'Impact', epCaption.dimensions?.impact || ''],
          ['current_certainty', 'Current certainty', epCaption.dimensions?.current_certainty || ''],
          ['remaining_work', 'Remaining work', epCaption.dimensions?.remaining_work || ''],
        ]) {
          capDL.appendChild(el('dt', '', dimLabel));
          const dd = el('dd', '', dimVal);
          dd.setAttribute('data-caption-dimension', dimKey);
          capDL.appendChild(dd);
        }
        capCard.appendChild(capDL);

        if (epCaption.contradictions?.length) {
          const box = el('div', 'dm-caption-callout dm-caption-callout--err');
          box.setAttribute('data-caption-section', 'contradictions');
          box.appendChild(el('div', 'dm-inst-section-lbl', `Contradictions (${epCaption.contradictions.length})`));
          for (const c of epCaption.contradictions) {
            box.appendChild(el('p', 'dm-caption-callout-line', `[${c.severity || 'high'}] ${c.summary}`));
          }
          capCard.appendChild(box);
        }

        if (epCaption.risks?.length) {
          const box = el('div', 'dm-caption-callout dm-caption-callout--warn');
          box.setAttribute('data-caption-section', 'risks');
          box.appendChild(el('div', 'dm-inst-section-lbl', `Risks (${epCaption.risks.length})`));
          for (const r of epCaption.risks) {
            box.appendChild(el('p', 'dm-caption-callout-line', r));
          }
          capCard.appendChild(box);
        }

        if (epCaption.unclassified_outcomes?.length) {
          const box = el('div', 'dm-caption-callout dm-caption-callout--info');
          box.setAttribute('data-caption-section', 'unclassified');
          box.appendChild(el('div', 'dm-inst-section-lbl', `Unclassified outcomes (${epCaption.unclassified_outcomes.length})`));
          for (const u of epCaption.unclassified_outcomes) {
            box.appendChild(el('p', 'dm-caption-callout-line', `${u.label}: ${u.summary}`));
          }
          capCard.appendChild(box);
        }

        if (epCaption.evidence_locators?.length) {
          const locBox = el('div', 'dm-caption-locators');
          locBox.setAttribute('data-caption-section', 'evidence_locators');
          locBox.appendChild(el('div', 'dm-inst-section-lbl', `Evidence locators (${epCaption.evidence_locators.length})`));
          const chips = el('div', 'dm-obj-actions');
          for (const loc of epCaption.evidence_locators) {
            const canSelect = Boolean(loc.source_ref && app.entityByID.has(loc.source_ref));
            const chip = el('button', 'dm-sq-cite-chip dm-caption-loc-chip', `${loc.kind}: ${loc.id}`);
            chip.type = 'button';
            chip.disabled = !canSelect;
            chip.setAttribute('data-evidence-locator-kind', loc.kind);
            chip.setAttribute('data-evidence-locator-id', loc.id);
            chip.title = `${loc.source_ref || loc.id}${loc.applicability ? ' (' + loc.applicability + ')' : ''}`;
            if (canSelect) {
              chip.addEventListener('click', () => selectCanonicalID(loc.source_ref, { openInspector: true, flyCamera: true }));
            }
            chips.appendChild(chip);
          }
          locBox.appendChild(chips);
          capCard.appendChild(locBox);
        }

        paneInspect.appendChild(capCard);
      }

      const preview = buildLocalInterventionPreview(app.scene, createSubjectRef(app.scene, ent), app.reentryData);
      if (preview) {
        const pCard = el('div', 'dm-card');
        pCard.appendChild(el('h3', 'dm-card-title', 'Local Impact Preview (Read-Only)'));
        pCard.appendChild(el('p', 'dm-muted', preview.disclosure || 'Derived local structural neighborhood; adjudicated exclusively by Decapod.'));
        paneInspect.appendChild(pCard);
      }
    });
  }

  function renderReentryPane() {
    withPreservedScrollAndFocus(paneReentry, () => {
      clearNode(paneReentry);
      const card = el('div', 'dm-card');
      card.appendChild(el('h3', 'dm-card-title', 'Supervisory Re-entry Delta'));
      const posture = app.reentryPosture || deriveSupervisoryDisplayPosture(app.reentryData);
      card.appendChild(el('p', 'dm-muted', posture.summary || 'Observing current repository evolution.'));
      const deps = Array.isArray(app.reentryData?.actionable_human_dependencies) ? app.reentryData.actionable_human_dependencies : [];
      if (deps.length === 0) {
        card.appendChild(el('div', 'dm-tag dm-tag--ok', 'Zero pending human decisions'));
      } else {
        for (const dep of deps) {
          const item = el('div', 'dm-banner');
          item.textContent = dep.summary || dep.title || dep.id || 'Actionable dependency';
          card.appendChild(item);
        }
        const decisionSharingButton = localTeamSharingButton('decision');
        if (decisionSharingButton) card.appendChild(decisionSharingButton);
      }
      paneReentry.appendChild(card);

      const pinBtn = el('button', 'dm-tiny-btn', 'Pin Current Baseline');
      pinBtn.type = 'button';
      pinBtn.addEventListener('click', () => {
        if (!app.scene) return;
        app.pinnedBaseline = pinBaselineSnapshot(app.viewerState, app.scene, 'Manual baseline');
        fetchSupervisoryReentry(app.pinnedBaseline?.snapshot_id || '');
      });
      paneReentry.appendChild(pinBtn);
    });
  }

  function renderRuntimeCapabilitiesStrip() {
    if (!app.amnionCapStrip) return;
    clearNode(app.amnionCapStrip);
    const cap = computeRuntimeCapabilities();
    const grid = el('div', 'dm-cap-grid');
    for (const it of [
      { k: 'Surface', v: cap.surface_label, cls: 'is-cyan' },
      { k: '3D Engine', v: cap.gpu_specimen.label, cls: cap.gpu_specimen.hardware_accelerated ? 'is-ok' : 'is-warn' },
      { k: 'Execution', v: cap.local_execution.label, cls: cap.local_execution.available ? 'is-ok' : 'is-warn' },
      { k: 'Boundary', v: cap.cloud_sync.label, cls: cap.cloud_sync.posture === 'connected' ? 'is-ok' : '' },
    ]) {
      const box = el('div', 'dm-cap-item');
      box.appendChild(el('span', 'dm-cap-k', it.k));
      box.appendChild(el('span', `dm-cap-v ${it.cls}`.trim(), it.v));
      grid.appendChild(box);
    }
    app.amnionCapStrip.appendChild(grid);
  }

  async function runSpatialInterrogation(qId, { openDrawerOnResult = true } = {}) {
    app.spatialQueryActiveId = qId;
    app.spatialQueryLoading = true;
    app.spatialQueryError = '';
    if (openDrawerOnResult) openDrawer('amnion');
    renderAmnionContextBar();

    if (typeof activeAdapter.runSpatialQuery !== 'function') {
      app.spatialQueryLoading = false;
      app.spatialQueryAnswer = {
        question_id: qId,
        title: SPATIAL_QUESTIONS.find((q) => q.id === qId)?.title || qId,
        summary: 'Local spatial interrogation evaluated on the active specimen.',
        facts: [],
        citations: [],
      };
      renderAmnionContextBar();
      return app.spatialQueryAnswer;
    }

    const epoch = app.spatialQueryEpoch.next();
    try {
      const ans = await activeAdapter.runSpatialQuery({
        repoId: app.selectedRepoId,
        question: qId,
        rev: app.codebaseMesh?.revision?.sha || app.codebaseRev || 'HEAD',
        compare: app.codebaseCompare || '',
        stratum: app.metricsStratum,
        canonicalId: app.viewerState.selectedCanonicalID || '',
        regionId: app.selectedRegionId || '',
        signal: dataAbort.signal,
      });
      if (!app.spatialQueryEpoch.isCurrent(epoch) || unmounted) return null;
      app.spatialQueryAnswer = ans || null;
      return app.spatialQueryAnswer;
    } catch (err) {
      app.spatialQueryError = err?.message || 'Spatial query failed';
      return null;
    } finally {
      app.spatialQueryLoading = false;
      renderAmnionContextBar();
    }
  }

  function renderAmnionContextBar() {
    if (!app.amnionCtxBar) return;
    withPreservedScrollAndFocus(app.amnionCtxBar, () => {
      clearNode(app.amnionCtxBar);
      const ent = app.viewerState.selectedCanonicalID ? app.entityByID.get(app.viewerState.selectedCanonicalID) : null;
      const obsCtx = buildAmnionObservationContext({
        scale: app.ecosystem.active ? 'ecosystem' : 'repository',
        repository: app.scene?.source?.repository_name || app.selectedRepoId || 'Repository',
        perspective: app.perspective,
        subjectRef: ent ? createSubjectRef(app.scene, ent) : null,
        runtimeCapabilities: computeRuntimeCapabilities(),
      });
      const chain = buildAmnionAuthorityChain({
        runtimeCapabilities: computeRuntimeCapabilities(),
        perspective: app.perspective,
      });

      app.amnionCtxBar.appendChild(el('div', 'dm-inst-section-lbl', `Spatial Context · ${obsCtx.subjectLabel || app.scene?.source?.repository_name || 'Specimen'}`));
      const frontierCtx = buildFrontierAmnionContextPayload(ent);
      if (frontierCtx.hypothetical_boundary) {
        const fChip = el('div', 'dm-frontier-amnion-chip');
        fChip.setAttribute('data-amnion-frontier-context', 'true');
        fChip.appendChild(el('span', 'dm-hypothetical-badge', 'HYPOTHETICAL'));
        fChip.appendChild(el('span', 'dm-mono', frontierCtx.summary));
        app.amnionCtxBar.appendChild(fChip);
      }
      const qRow = el('div', 'dm-obj-actions dm-amnion-ctx-actions');
      for (const q of SPATIAL_QUESTIONS.slice(0, 4)) {
        const b = el('button', 'dm-tiny-btn dm-amnion-ctx-chip' + (app.spatialQueryActiveId === q.id ? ' is-active' : ''), q.chip || q.id);
        b.type = 'button';
        b.title = q.title || q.chip || q.id;
        b.addEventListener('click', () => runSpatialInterrogation(q.id, { openDrawerOnResult: false }));
        qRow.appendChild(b);
      }
      app.amnionCtxBar.appendChild(qRow);

      if (app.spatialQueryLoading) {
        app.amnionCtxBar.appendChild(el('div', 'dm-muted', 'Evaluating spatial query...'));
      } else if (app.spatialQueryAnswer) {
        const ansCard = el('div', 'dm-card');
        ansCard.style.marginTop = '8px';
        ansCard.appendChild(el('h3', 'dm-card-title', app.spatialQueryAnswer.title || 'Spatial Answer'));
        ansCard.appendChild(el('p', 'dm-muted', app.spatialQueryAnswer.summary || ''));
        if (Array.isArray(app.spatialQueryAnswer.citations) && app.spatialQueryAnswer.citations.length > 0) {
          const cites = el('div', 'dm-obj-actions');
          for (const cite of app.spatialQueryAnswer.citations) {
            const chip = el('button', 'dm-sq-cite-chip', cite.label || cite.id);
            chip.type = 'button';
            chip.addEventListener('click', () => selectCanonicalID(cite.id, { openInspector: false, flyCamera: true }));
            cites.appendChild(chip);
          }
          ansCard.appendChild(cites);
        }
        app.amnionCtxBar.appendChild(ansCard);
      }

      const composerLabel = el('div', 'dm-inst-section-lbl', `Scoped Intent Draft (${chain.adjudicator})`);
      composerLabel.style.marginTop = '8px';
      app.amnionCtxBar.appendChild(composerLabel);
      const ta = el('textarea', 'dm-c2-intent-input');
      ta.placeholder = 'Describe an architectural question or scoped intent for Amnion...';
      ta.value = app.intentDraftObjective;
      ta.addEventListener('input', () => {
        app.intentDraftObjective = ta.value;
      });
      app.amnionCtxBar.appendChild(ta);

      const submitBtn = el('button', 'dm-tiny-btn dm-rr-interpret-btn', 'Prepare Scoped Packet');
      submitBtn.type = 'button';
      submitBtn.style.marginTop = '6px';
      submitBtn.addEventListener('click', () => {
        const fCtx = buildFrontierAmnionContextPayload(ent);
        const scopedObj = app.intentDraftObjective || (fCtx.hypothetical_boundary ? fCtx.suggested_intent : '');
        app.intentLastPacket = buildScopedGovernedIntent({
          repository: app.scene?.source?.repository_name || app.selectedRepoId || 'default',
          repoScope: app.scene?.source?.repo_scope || app.selectedRepoId || 'default',
          revisionSha: app.codebaseMesh?.revision?.sha || 'HEAD',
          subjectRef: ent ? createSubjectRef(app.scene, ent) : null,
          objective: scopedObj,
          runtimeCapabilities: computeRuntimeCapabilities(),
        });
        app.intentLastPacket.frontier_context = fCtx;
        syncAmnionFrontierContext(ent);
        app.amnionCtxReplyText = app.intentLastPacket.summary_text || 'Scoped packet prepared (proposal-only).';
        renderAmnionContextBar();
      });
      app.amnionCtxBar.appendChild(submitBtn);
      if (app.amnionCtxReplyText) {
        const reply = el('div', 'dm-banner');
        reply.style.marginTop = '6px';
        reply.textContent = app.amnionCtxReplyText;
        app.amnionCtxBar.appendChild(reply);
      }
    });
  }

  function ensureAmnionMounted() {
    if (!app.amnionCtxBar) {
      clearNode(paneAmnion);
      app.amnionCtxBar = el('div', 'dm-amnion-ctx-bar');
      paneAmnion.appendChild(app.amnionCtxBar);
      app.amnionCapStrip = el('div', 'dm-cap-strip');
      paneAmnion.appendChild(app.amnionCapStrip);
    }
    renderAmnionContextBar();
    renderRuntimeCapabilitiesStrip();
    if (app.amnionPanel) return;

    if (typeof activeAdapter.mountAmnionPanel === 'function' && app.health?.amnion_enabled !== false) {
      const aside = el('aside', 'dm-amnion-panel');
      paneAmnion.appendChild(aside);
      app.amnionPanel = activeAdapter.mountAmnionPanel(aside, {
        initialOpen: true,
        initialRepoId: app.selectedRepoId || 'default',
        onAttentionChange(level) {
          app.amnionAttentionLevel = level ? 1 : 0;
          syncAmnionAttentionIndicator();
        },
        onStatusChange({ available, reason }) {
          app.amnionLiveAvailable = Boolean(available);
          app.amnionLiveReason = available ? '' : (reason || 'Local Pincher runtime unavailable; read-only observation remains active.');
          renderRuntimeCapabilitiesStrip();
        },
        onRepoInitialized(newRepoId) {
          loadRepositories().then(() => { if (newRepoId) switchRepository(newRepoId); });
        },
        onTodoCreated() {
          if (app.selectedRepoId) {
            switchRepository(app.selectedRepoId, { preserveInvestigation: true });
          }
        },
      });
      return;
    }

    if (!paneAmnion.querySelector('.dm-amnion-unavail')) {
      const box = el('div', 'dm-card dm-amnion-unavail');
      box.style.margin = '12px';
      box.appendChild(el('h3', 'dm-card-title', 'Contextual Amnion Surface'));
      const msg = app.capabilities.surface === 'signed_out_preview'
        ? 'Preview · Reference Architecture (Non-Customer). Spatial Q&A above runs locally with zero customer data.'
        : 'Observation-only mode active. Use Darkmatter Desktop for local Pincher execution; Spatial Q&A and inspection remain fully active.';
      box.appendChild(el('p', 'dm-muted', msg));
      paneAmnion.appendChild(box);
    }
  }


  function getDesignSpaceCandidateId(cand) {
    return String(cand?.id || cand?.candidate_id || '');
  }

  function getDesignSpaceCandidateMetrics(cand) {
    const m = cand?.metrics || cand?.objective_vector || {};
    const obj = cand?.objectives || {};
    const scc = m.after_scc_nodes ?? obj.dependency_cycles?.after_scc_nodes ?? null;
    const sdp = m.after_sdp_violations ?? obj.interface_stability?.after_sdp_violations ?? null;
    const hhiRaw = m.after_hhi_in ?? obj.structural_concentration?.after_hhi_in ?? null;
    const hhiFmt = (hhiRaw !== null && hhiRaw !== undefined && Number.isFinite(Number(hhiRaw)))
      ? Number(hhiRaw).toFixed(3)
      : '-';
    const scope = m.affected_modules_count ?? obj.governed_work_scope?.affected_modules_count ?? null;
    return {
      after_scc_nodes: scc,
      after_sdp_violations: sdp,
      after_hhi_in: hhiRaw,
      after_hhi_in_formatted: hhiFmt,
      affected_modules_count: scope,
    };
  }

  function buildFrontierAmnionContextPayload(entity = null) {
    const f = app.frontier;
    const focusedIds = f.focusedCandidateIds || [];
    const ds = f.designSpace;
    const focusedCand = ds?.candidates?.find((c) => focusedIds.includes(getDesignSpaceCandidateId(c)))
      || ds?.candidates?.find((c) => c.pareto_rank === 1)
      || null;
    const focusedCandId = getDesignSpaceCandidateId(focusedCand);
    const hasHypothetical = Boolean(
      ds || f.counterfactual || f.sensitivityLensOn || f.programResult?.hypothetical_derived || f.temporalDrift
    );
    const parts = [];
    if (ds) parts.push(`Pareto Rank-1: ${ds.pareto_rank_1_count ?? (ds.candidates || []).filter((c) => c.pareto_rank === 1).length}`);
    if (focusedCand) parts.push(`Candidate: ${focusedCand.label || focusedCandId}`);
    if (f.counterfactual) parts.push(`Counterfactual cuts: ${(f.counterfactual.removed_edges || []).length}`);
    if (f.programAst) parts.push(`DAG: ${f.programAst.title || 'Analytical Program'}`);
    if (f.sensitivityLensOn) parts.push('Sensitivity Lens active');

    const brief = ds ? buildDesignSpaceAmnionBrief(ds, focusedCandId ? [focusedCandId] : []) : null;
    return {
      schema_version: 'darkmatter.frontier_amnion_context.v1',
      entity_kind: entity?.key?.kind || (hasHypothetical ? 'hypothetical_investigation' : 'repository'),
      entity_id: entity?.key?.id || entity?.canonical_id || app.selectedRepoId || 'default',
      label: entity?.label || focusedCand?.label || f.programAst?.title || app.selectedRepoId || 'Specimen',
      repo_id: app.selectedRepoId || 'default',
      accepted_rev: app.codebaseMesh?.revision?.sha || app.codebaseRev || 'HEAD',
      hypothetical_boundary: hasHypothetical,
      mutates_repository: false,
      proves_runtime_behavior: false,
      non_optimality_disclosure: PARETO_NON_OPTIMALITY_STATEMENT,
      program_ast: f.programAst || null,
      counterfactual_assumptions: f.counterfactual ? {
        removed_edges: f.counterfactual.removed_edges || [],
        removed_modules: f.counterfactual.removed_modules || [],
        deltas: f.counterfactual.deltas || null,
      } : null,
      pareto_candidate: focusedCand ? {
        id: focusedCandId,
        label: focusedCand.label || focusedCandId,
        pareto_rank: focusedCand.pareto_rank,
        selected_objectives: ds?.selected_objectives || f.selectedObjectives,
        metrics: getDesignSpaceCandidateMetrics(focusedCand),
      } : null,
      summary: parts.join(' · ') || 'Observed architecture context',
      suggested_intent: brief?.suggested_intent || (focusedCand
        ? `Evaluate fresh governed change candidate inspired by hypothetical ${focusedCand.label || focusedCandId}`
        : 'Investigate observed structural tradeoffs and propose a scoped governed change'),
    };
  }

  function syncAmnionFrontierContext(entity = null) {
    const ent = entity || (app.viewerState.selectedCanonicalID ? app.entityByID.get(app.viewerState.selectedCanonicalID) : null);
    const payload = buildFrontierAmnionContextPayload(ent);
    if (app.amnionPanel && typeof app.amnionPanel.setSelectionContext === 'function') {
      try {
        app.amnionPanel.setSelectionContext(payload);
      } catch (_) {}
    }
    return payload;
  }

  function createHypotheticalGuardrailBox() {
    const box = el('div', 'dm-frontier-guardrail');
    box.setAttribute('data-frontier-guardrail', 'true');
    const row = el('div', 'dm-frontier-guardrail-head');
    row.appendChild(el('span', 'dm-hypothetical-badge', 'HYPOTHETICAL'));
    row.appendChild(el('span', 'dm-mono dm-muted', COUNTERFACTUAL_BANNER_TEXT));
    box.appendChild(row);
    box.appendChild(el('p', 'dm-frontier-guardrail-text', PARETO_NON_OPTIMALITY_STATEMENT));
    return box;
  }

  async function runSurgicalCutSet({ focusModule = '', openDrawerView = false } = {}) {
    app.frontier.loading = true;
    app.frontier.error = '';
    if (focusModule) app.frontier.focusModule = focusModule;
    if (openDrawerView) {
      app.frontier.activeView = 'pareto';
      openDrawer('frontier');
    }
    try {
      let res = null;
      if (typeof activeAdapter.fetchSurgical === 'function') {
        res = await activeAdapter.fetchSurgical({
          repoId: app.selectedRepoId,
          rev: app.codebaseRev || 'HEAD',
          stratum: app.metricsStratum,
          signal: dataAbort.signal,
        });
      }
      if (!res || res.error) {
        res = evaluateLocalSurgicalTopology(app.scene, app.quantitativeMetrics, app.metricsStratum);
      }
      if (unmounted) return null;
      app.frontier.surgical = res;
      if (app.gpuEngine && typeof app.gpuEngine.setSurgicalOverlay === 'function') {
        app.gpuEngine.setSurgicalOverlay(res);
      }
      syncAmnionFrontierContext();
      return res;
    } catch (err) {
      app.frontier.error = err?.message || 'Surgical cut-set evaluation failed.';
      return null;
    } finally {
      app.frontier.loading = false;
      if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
      requestDraw();
    }
  }

  async function runDesignSpace({ focusModule = '', objectives = null } = {}) {
    if (focusModule !== undefined && focusModule !== '') app.frontier.focusModule = focusModule;
    if (Array.isArray(objectives) && objectives.length >= 2) {
      app.frontier.selectedObjectives = [...objectives];
    }
    app.frontier.loading = true;
    app.frontier.error = '';
    if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
    try {
      let res = null;
      if (typeof activeAdapter.evaluateDesignSpace === 'function') {
        res = await activeAdapter.evaluateDesignSpace({
          repoId: app.selectedRepoId,
          rev: app.codebaseRev || 'HEAD',
          stratum: app.metricsStratum,
          selectedObjectives: app.frontier.selectedObjectives,
          maxCandidates: 20,
          signal: dataAbort.signal,
        });
      }
      if (!res || res.error || !Array.isArray(res.candidates)) {
        res = evaluateLocalDesignSpace(app.scene, app.quantitativeMetrics, {
          selectedObjectives: app.frontier.selectedObjectives,
          focusModule: app.frontier.focusModule,
          maxCandidates: 16,
          stratum: app.metricsStratum,
        });
      }
      if (unmounted) return null;
      app.frontier.designSpace = res;
      const rank1 = (res.candidates || []).filter((c) => c.pareto_rank === 1);
      app.frontier.focusedCandidateIds = rank1.slice(0, 2).map((c) => getDesignSpaceCandidateId(c)).filter(Boolean);
      if (res.surgical && app.gpuEngine && typeof app.gpuEngine.setSurgicalOverlay === 'function') {
        app.frontier.surgical = res.surgical;
        app.gpuEngine.setSurgicalOverlay(res.surgical);
      }
      syncAmnionFrontierContext();
      return res;
    } catch (err) {
      app.frontier.error = err?.message || 'Design-space evaluation failed.';
      return null;
    } finally {
      app.frontier.loading = false;
      if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
      requestDraw();
    }
  }

  async function toggleSensitivityLens(forceVal) {
    const next = forceVal !== undefined ? Boolean(forceVal) : !app.frontier.sensitivityLensOn;
    app.frontier.sensitivityLensOn = next;
    if (!next) {
      if (app.gpuEngine && typeof app.gpuEngine.setSensitivityField === 'function') {
        app.gpuEngine.setSensitivityField(null);
      }
      if (app.analyticalField === 'structural_sensitivity') {
        app.analyticalField = 'committed_bytes';
      }
      syncControlsUI();
      if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
      requestDraw();
      return null;
    }
    try {
      let spec = null;
      if (typeof activeAdapter.fetchSensitivity === 'function') {
        spec = await activeAdapter.fetchSensitivity({
          repoId: app.selectedRepoId,
          rev: app.codebaseRev || 'HEAD',
          stratum: app.metricsStratum,
          signal: dataAbort.signal,
        });
      }
      if (!spec || spec.error) {
        spec = evaluateLocalSensitivitySpectrum(app.scene, app.quantitativeMetrics, app.metricsStratum);
      }
      if (unmounted) return null;
      app.frontier.sensitivity = spec;
      app.analyticalField = 'structural_sensitivity';
      const overlay = computeSensitivityOverlayFromSpectrum(spec);
      if (app.gpuEngine && typeof app.gpuEngine.setSensitivityField === 'function') {
        app.gpuEngine.setSensitivityField(overlay);
      }
      syncControlsUI();
      syncAmnionFrontierContext();
      if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
      requestDraw();
      return spec;
    } catch (err) {
      app.frontier.error = err?.message || 'Sensitivity spectrum evaluation failed.';
      app.frontier.sensitivityLensOn = false;
      syncControlsUI();
      return null;
    }
  }

  async function runTemporalDrift({ fromRev = '', toRev = 'HEAD' } = {}) {
    app.frontier.loading = true;
    app.frontier.error = '';
    if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
    try {
      const commits = Array.isArray(app.codebaseHistory?.commits) ? app.codebaseHistory.commits : [];
      const resolvedTo = toRev || commits[0]?.sha || app.codebaseRev || 'HEAD';
      const resolvedFrom = fromRev || (commits.length >= 2 ? commits[Math.min(commits.length - 1, 3)]?.sha : '');
      app.frontier.temporalFromRev = resolvedFrom;
      app.frontier.temporalToRev = resolvedTo;

      if (typeof activeAdapter.evaluateTemporalDrift === 'function' && resolvedFrom) {
        const res = await activeAdapter.evaluateTemporalDrift({
          repoId: app.selectedRepoId,
          fromRev: resolvedFrom,
          toRev: resolvedTo,
          stratum: app.metricsStratum,
          selectedObjectives: app.frontier.selectedObjectives,
          maxCandidates: 16,
          signal: dataAbort.signal,
        });
        if (res && !res.error) {
          app.frontier.temporalDrift = res;
          syncAmnionFrontierContext();
          return res;
        }
      }


      if (commits.length >= 2 && typeof activeAdapter.fetchCodebaseMesh === 'function') {
        const fromSha = resolvedFrom || commits[commits.length - 1]?.sha;
        const toSha = resolvedTo || commits[0]?.sha;
        const [fromMesh, toMesh] = await Promise.all([
          activeAdapter.fetchCodebaseMesh({ repoId: app.selectedRepoId, rev: fromSha, signal: dataAbort.signal }),
          activeAdapter.fetchCodebaseMesh({ repoId: app.selectedRepoId, rev: toSha, signal: dataAbort.signal }),
        ]);
        if (fromMesh && toMesh) {
          const fromScene = codebaseMeshToScene(fromMesh, null);
          const toScene = codebaseMeshToScene(toMesh, null);
          const fromRep = evaluateLocalDesignSpace(fromScene, null, {
            selectedObjectives: app.frontier.selectedObjectives,
            maxCandidates: 12,
            stratum: app.metricsStratum,
          });
          const toRep = evaluateLocalDesignSpace(toScene, null, {
            selectedObjectives: app.frontier.selectedObjectives,
            maxCandidates: 12,
            stratum: app.metricsStratum,
          });
          const drift = computeTemporalDesignSpaceDrift(
            { ...fromRep, rev: { sha: fromSha, short_sha: String(fromSha).slice(0, 8) } },
            { ...toRep, rev: { sha: toSha, short_sha: String(toSha).slice(0, 8) } },
            { selectedObjectives: app.frontier.selectedObjectives, stratum: app.metricsStratum },
          );
          drift.cloud_revision_disclosure = 'Computed client-side across available historical projection revisions. Local Desktop Git history is required for arbitrary commit-level drift outside stored Cloud revisions.';
          app.frontier.temporalDrift = drift;
          syncAmnionFrontierContext();
          return drift;
        }
      }

      app.frontier.temporalDrift = {
        unavailable: true,
        disclosure: 'Temporal Pareto Drift requires at least 2 historical revisions. Local Desktop Git history is required for arbitrary commit-level drift.',
      };
      return app.frontier.temporalDrift;
    } catch (err) {
      app.frontier.error = err?.message || 'Temporal Pareto drift evaluation failed.';
      return null;
    } finally {
      app.frontier.loading = false;
      if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
      requestDraw();
    }
  }

  async function runCounterfactual(perturbation = null) {
    const f = app.frontier;
    let pert = perturbation;
    if (!pert) {
      const edges = f.counterfactualDraftEdges.length > 0 ? f.counterfactualDraftEdges : [];
      const mods = f.counterfactualDraftModules.length > 0 ? f.counterfactualDraftModules : [];
      if (edges.length === 0 && mods.length === 0 && f.focusModule) {
        const sceneEdges = Array.isArray(app.scene?.edges) ? app.scene.edges : [];
        const matchEdges = [];
        for (const e of sceneEdges) {
          const fr = String(e.from || '').replace(/^.*::/, '');
          const to = String(e.to || '').replace(/^.*::/, '');
          if (fr === f.focusModule || to === f.focusModule) {
            matchEdges.push({ from: fr, to });
            if (matchEdges.length >= 2) break;
          }
        }
        pert = matchEdges.length > 0 ? { remove_edges: matchEdges } : { remove_modules: [f.focusModule] };
      } else if (edges.length === 0 && mods.length === 0) {
        const surgical = f.surgical || evaluateLocalSurgicalTopology(app.scene, app.quantitativeMetrics, app.metricsStratum);
        const mfas = surgical?.mfas?.cut_edges || [];
        if (mfas.length > 0) {
          pert = { remove_edges: [{ from: mfas[0].from, to: mfas[0].to }] };
        } else {
          const firstEdge = (app.scene?.edges || [])[0];
          pert = firstEdge
            ? { remove_edges: [{ from: String(firstEdge.from || '').replace(/^.*::/, ''), to: String(firstEdge.to || '').replace(/^.*::/, '') }] }
            : { remove_edges: [] };
        }
      } else {
        pert = { remove_edges: edges, remove_modules: mods };
      }
    }

    f.loading = true;
    f.error = '';
    if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
    try {
      let res = null;
      if (typeof activeAdapter.evaluateCounterfactual === 'function') {
        res = await activeAdapter.evaluateCounterfactual({
          repoId: app.selectedRepoId,
          rev: app.codebaseRev || 'HEAD',
          perturbation: pert,
          signal: dataAbort.signal,
        });
      }
      if (!res || res.error) {
        res = evaluateLocalCounterfactual(app.scene, app.quantitativeMetrics, pert, app.metricsStratum);
      }
      if (unmounted) return null;
      f.counterfactual = res;
      if (app.gpuEngine && typeof app.gpuEngine.setCounterfactualOverlay === 'function') {
        app.gpuEngine.setCounterfactualOverlay(res);
      }
      syncAmnionFrontierContext();
      return res;
    } catch (err) {
      f.error = err?.message || 'Counterfactual evaluation failed.';
      return null;
    } finally {
      f.loading = false;
      if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
      requestDraw();
    }
  }

  function clearCounterfactual() {
    app.frontier.counterfactual = null;
    app.frontier.counterfactualDraftEdges = [];
    app.frontier.counterfactualDraftModules = [];
    if (app.gpuEngine && typeof app.gpuEngine.setCounterfactualOverlay === 'function') {
      app.gpuEngine.setCounterfactualOverlay(null);
    }
    syncAmnionFrontierContext();
    if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
    requestDraw();
  }

  async function runProgram(programAst = null) {
    const f = app.frontier;
    const prog = programAst || f.programAst || buildDesignSpaceEvalProgram({
      scopeMode: 'scc_core',
      selectedObjectives: f.selectedObjectives,
      stratum: app.metricsStratum,
    });
    const validation = validateReasoningProgram(prog);
    if (!validation.ok) {
      f.error = validation.error || 'Invalid analytical DAG program.';
      if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
      return null;
    }
    f.programAst = prog;
    f.loading = true;
    f.error = '';
    if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
    try {
      let res = null;
      if (typeof activeAdapter.evaluateProgram === 'function') {
        res = await activeAdapter.evaluateProgram({
          repoId: app.selectedRepoId,
          rev: app.codebaseRev || 'HEAD',
          compare: app.codebaseCompare || '',
          program: prog,
          signal: dataAbort.signal,
        });
      }
      if (!res || res.error) {
        res = evaluateLocalReasoningProgram(app.scene, app.quantitativeMetrics, prog, {
          evaluateSurgical: evaluateLocalSurgicalTopology,
          evaluateCounterfactual: evaluateLocalCounterfactual,
          evaluateDesignSpace: evaluateLocalDesignSpace,
        });
      }
      if (unmounted) return null;
      f.programResult = res;
      if (app.gpuEngine && typeof app.gpuEngine.setProgramFilaments === 'function') {
        app.gpuEngine.setProgramFilaments(res);
      }
      syncAmnionFrontierContext();
      return res;
    } catch (err) {
      f.error = err?.message || 'Analytical program evaluation failed.';
      return null;
    } finally {
      f.loading = false;
      if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
      requestDraw();
    }
  }

  async function runCrossRepoFusion() {
    const f = app.frontier;
    f.loading = true;
    f.error = '';
    if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
    try {
      let res = null;
      if (typeof activeAdapter.fetchFusion === 'function') {
        res = await activeAdapter.fetchFusion({
          repos: app.repositories.map((r) => r.id || r.repo_id).filter(Boolean),
          signal: dataAbort.signal,
        });
      }
      if (!res || res.error) {
        let eco = app.ecosystem.data;
        if (!eco && typeof activeAdapter.fetchEcosystem === 'function') {
          try { eco = await activeAdapter.fetchEcosystem({ signal: dataAbort.signal }); } catch (_) {}
        }
        res = evaluateLocalCrossRepoFusion(eco, app.repositories);
      }
      if (unmounted) return null;
      f.fusion = res;
      return res;
    } catch (err) {
      f.error = err?.message || 'Cross-repo fusion evaluation failed.';
      return null;
    } finally {
      f.loading = false;
      if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
    }
  }

  function applySplitComparison({ mode = SPLIT_MODES.OFF, ratio = null } = {}) {
    const f = app.frontier;
    const nextRatio = ratio !== null ? Number(ratio) : f.splitRatio;
    const nextMode = (mode === SPLIT_MODES.REVISION_AB || mode === SPLIT_MODES.OBSERVED_VS_COUNTERFACTUAL)
      ? mode
      : SPLIT_MODES.OFF;
    f.splitMode = nextMode;
    f.splitRatio = Math.max(0.25, Math.min(0.75, Number.isFinite(nextRatio) ? nextRatio : SPLIT_DEFAULT_RATIO));
    const splitMeta = {
      revA: app.codebaseRev || 'HEAD',
      revB: app.codebaseCompare || 'HEAD~1',
    };
    if (nextMode === SPLIT_MODES.OFF) f.splitController.deactivate();
    else f.splitController.activate(nextMode, splitMeta);
    f.splitController.setRatio(f.splitRatio);
    if (app.gpuEngine && typeof app.gpuEngine.setSplitComparator === 'function') {
      app.gpuEngine.setSplitComparator({
        mode: f.splitMode,
        ratio: f.splitRatio,
        meta: splitMeta,
      });
    }
    if (app.drawerOpen && app.drawerTab === 'frontier') renderFrontierPane();
    requestDraw();
    return { mode: f.splitMode, ratio: f.splitRatio };
  }

  function openFrontierView(view = 'pareto', { focusModule = '', autoRun = false } = {}) {
    closePopovers();
    const validViews = ['pareto', 'program', 'counterfactual', 'fusion', 'split'];
    app.frontier.activeView = validViews.includes(view) ? view : 'pareto';
    if (focusModule) app.frontier.focusModule = focusModule;
    openDrawer('frontier');
    if (autoRun) {
      if (app.frontier.activeView === 'pareto') runDesignSpace({ focusModule });
      else if (app.frontier.activeView === 'counterfactual') runCounterfactual();
      else if (app.frontier.activeView === 'program') runProgram();
      else if (app.frontier.activeView === 'fusion') runCrossRepoFusion();
    } else {
      if (app.frontier.activeView === 'pareto' && !app.frontier.designSpace) runDesignSpace({ focusModule });
      else if (app.frontier.activeView === 'fusion' && !app.frontier.fusion) runCrossRepoFusion();
    }
  }

  function openLocalFirstJsonModal() {
    openModal('Saved Investigations & Programs (Local-First JSON)', (body) => {
      body.appendChild(el('p', 'dm-muted', 'Export or import reproducible investigations and analytical DAG programs as portable JSON files without requiring Cloud storage.'));
      const bundle = {
        schema_version: 'darkmatter.local_bundle.v1',
        version: SUPERSTRUCTURE_VERSION,
        exported_at: new Date().toISOString(),
        investigations: app.savedInvestigations || [],
        active_program: app.frontier.programAst || null,
        selected_objectives: app.frontier.selectedObjectives || [...DEFAULT_OBJECTIVES],
      };
      const ta = el('textarea', 'dm-c2-intent-input dm-mono');
      ta.rows = 10;
      ta.value = JSON.stringify(bundle, null, 2);
      ta.setAttribute('aria-label', 'Portable investigation JSON bundle');
      body.appendChild(ta);

      const statusLine = el('div', 'dm-muted dm-mono', '');
      statusLine.style.marginTop = '6px';
      const btnRow = el('div', 'dm-obj-actions');
      btnRow.style.marginTop = '8px';

      const copyBtn = el('button', 'dm-tiny-btn dm-rr-interpret-btn', 'Copy JSON');
      copyBtn.type = 'button';
      copyBtn.addEventListener('click', () => {
        void copyTextWithFallback(ta.value, { doc, win });
        statusLine.textContent = 'Copied portable JSON bundle to clipboard.';
      });
      btnRow.appendChild(copyBtn);

      const importBtn = el('button', 'dm-tiny-btn', 'Import Pasted JSON');
      importBtn.type = 'button';
      importBtn.addEventListener('click', async () => {
        try {
          const parsed = JSON.parse(ta.value);
          const invs = Array.isArray(parsed?.investigations) ? parsed.investigations : [];
          if (invs.length > 0) {
            app.savedInvestigations = [...invs, ...(app.savedInvestigations || [])].slice(0, 50);
            renderSavedInvestigationsList();
          }
          if (parsed?.active_program) {
            const v = validateReasoningProgram(parsed.active_program);
            if (v.ok) {
              app.frontier.programAst = parsed.active_program;
              await runProgram(parsed.active_program);
            }
          }
          if (Array.isArray(parsed?.selected_objectives) && parsed.selected_objectives.length >= 2) {
            app.frontier.selectedObjectives = [...parsed.selected_objectives];
          }
          statusLine.textContent = `Imported ${invs.length} investigation(s)${parsed?.active_program ? ' + 1 analytical DAG program' : ''}.`;
        } catch (err) {
          statusLine.textContent = `Invalid JSON: ${err?.message || 'parse error'}`;
        }
      });
      btnRow.appendChild(importBtn);
      body.appendChild(btnRow);
      body.appendChild(statusLine);
    });
  }

  function renderFrontierPane() {
    withPreservedScrollAndFocus(paneFrontier, () => {
      clearNode(paneFrontier);
      const f = app.frontier;

      const subTabs = el('div', 'dm-frontier-subtabs');
      subTabs.setAttribute('role', 'tablist');
      subTabs.setAttribute('aria-label', 'Computational Design Space Views');
      for (const [id, lbl] of [
        ['pareto', 'Pareto Prism'],
        ['program', 'Program DAG'],
        ['counterfactual', 'Counterfactual'],
        ['fusion', 'Fusion'],
        ['split', 'A/B Split'],
      ]) {
        const b = el('button', 'dm-tiny-btn' + (f.activeView === id ? ' is-active' : ''), lbl);
        b.type = 'button';
        b.setAttribute('role', 'tab');
        b.setAttribute('aria-selected', f.activeView === id ? 'true' : 'false');
        b.dataset.frontierView = id;
        b.addEventListener('click', () => {
          f.activeView = id;
          renderFrontierPane();
          if (id === 'pareto' && !f.designSpace) runDesignSpace();
          if (id === 'fusion' && !f.fusion) runCrossRepoFusion();
        });
        subTabs.appendChild(b);
      }
      paneFrontier.appendChild(subTabs);

      if (f.error) {
        const errBox = el('div', 'dm-banner dm-banner--warn', f.error);
        paneFrontier.appendChild(errBox);
      }
      if (f.loading) {
        paneFrontier.appendChild(el('div', 'dm-muted dm-mono', 'Evaluating isolated structural projection...'));
      }

      if (f.activeView === 'pareto') {
        paneFrontier.appendChild(createHypotheticalGuardrailBox());

        const ctrlCard = el('div', 'dm-card');
        ctrlCard.appendChild(el('h3', 'dm-card-title', 'Design-Space Pareto Prism'));
        const objRow = el('div', 'dm-frontier-obj-grid');
        for (const obj of OBJECTIVE_REGISTRY.slice(0, 6)) {
          const active = f.selectedObjectives.includes(obj.id);
          const btn = el('button', 'dm-tiny-btn' + (active ? ' is-active' : ''), obj.shortLabel || obj.label);
          btn.type = 'button';
          btn.setAttribute('aria-pressed', active ? 'true' : 'false');
          btn.addEventListener('click', () => {
            const set = new Set(f.selectedObjectives);
            if (set.has(obj.id) && set.size > 2) set.delete(obj.id);
            else set.add(obj.id);
            f.selectedObjectives = Array.from(set);
            runDesignSpace();
          });
          objRow.appendChild(btn);
        }
        ctrlCard.appendChild(objRow);

        const actRow = el('div', 'dm-obj-actions');
        actRow.style.marginTop = '8px';
        const runBtn = el('button', 'dm-tiny-btn dm-rr-interpret-btn', 'Evaluate Frontier');
        runBtn.type = 'button';
        runBtn.addEventListener('click', () => runDesignSpace());
        actRow.appendChild(runBtn);

        const sensBtn = el('button', 'dm-tiny-btn' + (f.sensitivityLensOn ? ' is-active' : ''), f.sensitivityLensOn ? 'Sensitivity Lens: ON' : 'Sensitivity Lens');
        sensBtn.type = 'button';
        sensBtn.setAttribute('aria-pressed', f.sensitivityLensOn ? 'true' : 'false');
        sensBtn.addEventListener('click', () => toggleSensitivityLens());
        actRow.appendChild(sensBtn);

        const cutBtn = el('button', 'dm-tiny-btn', 'Trace Cut-Set');
        cutBtn.type = 'button';
        cutBtn.addEventListener('click', () => runSurgicalCutSet());
        actRow.appendChild(cutBtn);

        const driftBtn = el('button', 'dm-tiny-btn', 'Temporal Drift');
        driftBtn.type = 'button';
        driftBtn.addEventListener('click', () => runTemporalDrift());
        actRow.appendChild(driftBtn);

        const amnionBtnLocal = el('button', 'dm-tiny-btn', 'Discuss with Amnion');
        amnionBtnLocal.type = 'button';
        amnionBtnLocal.addEventListener('click', () => {
          syncAmnionFrontierContext();
          openDrawer('amnion');
        });
        actRow.appendChild(amnionBtnLocal);
        ctrlCard.appendChild(actRow);
        paneFrontier.appendChild(ctrlCard);

        const ds = f.designSpace;
        if (ds && Array.isArray(ds.candidates)) {
          const rank1 = ds.candidates.filter((c) => c.pareto_rank === 1);
          const listCard = el('div', 'dm-card');
          listCard.appendChild(el('h3', 'dm-card-title', `Rank-1 Non-Dominated (${rank1.length} of ${ds.candidates.length})`));
          for (const cand of ds.candidates.slice(0, 12)) {
            const cid = getDesignSpaceCandidateId(cand);
            const row = el('div', 'dm-frontier-cand-row' + (cand.pareto_rank === 1 ? ' is-rank1' : ''));
            const top = el('div', 'dm-frontier-cand-head');
            top.appendChild(el('span', 'dm-frontier-cand-title', cand.label || cid));
            top.appendChild(el('span', cand.pareto_rank === 1 ? 'dm-tag dm-tag--ok' : 'dm-tag', `Rank ${cand.pareto_rank ?? '-'}`));
            row.appendChild(top);
            const m = getDesignSpaceCandidateMetrics(cand);
            const metricTxt = `SCC: ${m.after_scc_nodes ?? '-'} · SDP: ${m.after_sdp_violations ?? '-'} · HHI: ${m.after_hhi_in_formatted} · Scope: ${m.affected_modules_count ?? '-'}`;
            row.appendChild(el('div', 'dm-mono dm-muted dm-frontier-cand-metrics', metricTxt));

            const cActs = el('div', 'dm-obj-actions');
            const previewBtn = el('button', 'dm-tiny-btn', 'Preview Ghost Overlay');
            previewBtn.type = 'button';
            previewBtn.addEventListener('click', () => {
              f.focusedCandidateIds = [cid, ...(f.focusedCandidateIds || []).filter((x) => x !== cid)].slice(0, 2);
              if (cand.counterfactual) {
                f.counterfactual = cand.counterfactual;
                if (app.gpuEngine?.setCounterfactualOverlay) app.gpuEngine.setCounterfactualOverlay(cand.counterfactual);
              } else if (cand.perturbation) {
                runCounterfactual(cand.perturbation);
              }
              syncAmnionFrontierContext();
              renderFrontierPane();
              requestDraw();
            });
            cActs.appendChild(previewBtn);
            row.appendChild(cActs);
            listCard.appendChild(row);
          }
          paneFrontier.appendChild(listCard);

          if ((f.focusedCandidateIds || []).length >= 2) {
            const cmp = compareAlternatives(ds.candidates, f.focusedCandidateIds, f.selectedObjectives);
            if (cmp && Array.isArray(cmp.pairwiseTradeoffs) && cmp.pairwiseTradeoffs.length > 0) {
              const cmpCard = el('div', 'dm-card');
              cmpCard.appendChild(el('h3', 'dm-card-title', 'Pairwise Tradeoff Comparison'));
              for (const t of cmp.pairwiseTradeoffs.slice(0, 3)) {
                cmpCard.appendChild(el('p', 'dm-muted', t.summary || `${t.leftId} vs ${t.rightId}`));
              }
              paneFrontier.appendChild(cmpCard);
            }
          }
        }

        if (f.temporalDrift) {
          const driftCard = el('div', 'dm-card');
          driftCard.appendChild(el('h3', 'dm-card-title', 'Temporal Pareto Drift'));
          if (f.temporalDrift.unavailable) {
            driftCard.appendChild(el('p', 'dm-muted', f.temporalDrift.disclosure));
          } else {
            driftCard.appendChild(el('p', 'dm-muted', f.temporalDrift.brief?.headline || 'Temporal Pareto drift evaluated.'));
            if (f.temporalDrift.cloud_revision_disclosure) {
              driftCard.appendChild(el('p', 'dm-muted dm-mono', f.temporalDrift.cloud_revision_disclosure));
            }
          }
          paneFrontier.appendChild(driftCard);
        }
      } else if (f.activeView === 'program') {
        paneFrontier.appendChild(createHypotheticalGuardrailBox());
        const card = el('div', 'dm-card');
        card.appendChild(el('h3', 'dm-card-title', 'Analytical Program (DAG)'));
        const presetRow = el('div', 'dm-obj-actions');
        const p1 = el('button', 'dm-tiny-btn dm-rr-interpret-btn', 'SCC -> Pareto DAG');
        p1.type = 'button';
        p1.addEventListener('click', () => runProgram(buildDesignSpaceEvalProgram({
          scopeMode: 'scc_core',
          selectedObjectives: f.selectedObjectives,
          stratum: app.metricsStratum,
        })));
        const p2 = el('button', 'dm-tiny-btn', 'MFAS Counterfactual DAG');
        p2.type = 'button';
        p2.addEventListener('click', async () => {
          const surg = f.surgical || await runSurgicalCutSet();
          runProgram(buildMFASCounterfactualProgram(surg, app.metricsStratum));
        });
        const p3 = el('button', 'dm-tiny-btn', 'Articulation Fulcrum DAG');
        p3.type = 'button';
        p3.addEventListener('click', async () => {
          const surg = f.surgical || await runSurgicalCutSet();
          runProgram(buildArticulationFulcrumProgram(surg, app.metricsStratum));
        });
        const pJson = el('button', 'dm-tiny-btn', 'Export / Import JSON');
        pJson.type = 'button';
        pJson.addEventListener('click', () => openLocalFirstJsonModal());
        for (const b of [p1, p2, p3, pJson]) presetRow.appendChild(b);
        card.appendChild(presetRow);
        paneFrontier.appendChild(card);

        if (f.programResult) {
          const resCard = el('div', 'dm-card');
          resCard.appendChild(el('h3', 'dm-card-title', f.programResult.title || 'DAG Execution Stages'));
          for (const st of (f.programResult.stages || [])) {
            const sRow = el('div', 'dm-frontier-cand-row');
            const head = el('div', 'dm-frontier-cand-head');
            head.appendChild(el('span', 'dm-frontier-cand-title', `${st.id}: ${st.label || st.kind}`));
            head.appendChild(el('span', st.hypothetical_derived ? 'dm-hypothetical-badge' : 'dm-tag dm-tag--ok', st.hypothetical_derived ? 'HYPOTHETICAL' : 'OBSERVED'));
            sRow.appendChild(head);
            sRow.appendChild(el('div', 'dm-mono dm-muted', `Matched: ${st.matched_count ?? (st.matched_modules || []).length} modules`));
            resCard.appendChild(sRow);
          }
          paneFrontier.appendChild(resCard);
        }
      } else if (f.activeView === 'counterfactual') {
        paneFrontier.appendChild(createHypotheticalGuardrailBox());
        const card = el('div', 'dm-card');
        card.appendChild(el('h3', 'dm-card-title', 'Counterfactual Sandbox'));
        card.appendChild(el('p', 'dm-muted', f.focusModule
          ? `Isolated-copy perturbation seeded on module ${f.focusModule}. Zero repository mutation.`
          : 'Simulate severing structural edges or modules on an isolated copy without mutating real repository or governance state.'));
        const row = el('div', 'dm-obj-actions');
        const simBtn = el('button', 'dm-tiny-btn dm-rr-interpret-btn', 'Run Counterfactual Copy');
        simBtn.type = 'button';
        simBtn.addEventListener('click', () => runCounterfactual());
        const splitBtn = el('button', 'dm-tiny-btn', 'Split Compare');
        splitBtn.type = 'button';
        splitBtn.addEventListener('click', () => {
          applySplitComparison({ mode: SPLIT_MODES.OBSERVED_VS_COUNTERFACTUAL });
          f.activeView = 'split';
          renderFrontierPane();
        });
        const clrBtn = el('button', 'dm-tiny-btn', 'Clear Overlay');
        clrBtn.type = 'button';
        clrBtn.addEventListener('click', () => clearCounterfactual());
        for (const b of [simBtn, splitBtn, clrBtn]) row.appendChild(b);
        card.appendChild(row);
        paneFrontier.appendChild(card);

        if (f.counterfactual) {
          const cf = f.counterfactual;
          const d = cf.deltas || {};
          const resCard = el('div', 'dm-card');
          resCard.appendChild(el('h3', 'dm-card-title', 'Isolated-Copy Structural Deltas'));
          const lines = [
            `Severed edges: ${(cf.removed_edges || []).length}`,
            `SCC nodes delta: ${d.scc_nodes ?? 0}`,
            `SDP violations delta: ${d.sdp_violations ?? 0}`,
            `WCC components delta: ${d.wcc_count ?? 0}`,
            `HHI-in delta: ${d.hhi_in ?? 0}`,
            `Affected modules: ${(cf.affected_modules || []).length}`,
          ];
          for (const ln of lines) resCard.appendChild(el('div', 'dm-mono dm-frontier-metric-line', ln));
          paneFrontier.appendChild(resCard);
        }
      } else if (f.activeView === 'fusion') {
        const card = el('div', 'dm-card');
        card.appendChild(el('h3', 'dm-card-title', 'Cross-Repo Structural Fusion'));
        const runBtn = el('button', 'dm-tiny-btn dm-rr-interpret-btn', 'Refresh Authorized Fusion');
        runBtn.type = 'button';
        runBtn.addEventListener('click', () => runCrossRepoFusion());
        card.appendChild(runBtn);
        if (f.fusion) {
          card.appendChild(el('p', 'dm-muted', f.fusion.disclosure || 'Non-atomic per-repository watermarks across authorized repositories.'));
          const wms = Array.isArray(f.fusion.watermarks) ? f.fusion.watermarks : [];
          for (const w of wms) {
            card.appendChild(el('div', 'dm-mono dm-frontier-metric-line', `${w.name || w.repo_id} · ${w.branch || 'main'}@${w.head_short_sha || '-'}`));
          }
          const edges = Array.isArray(f.fusion.edges) ? f.fusion.edges : [];
          card.appendChild(el('div', 'dm-inst-section-lbl', `Cross-Repo Contracts (${edges.length})`));
          for (const e of edges.slice(0, 12)) {
            card.appendChild(el('div', 'dm-mono dm-muted dm-frontier-metric-line', `${e.from_repo || e.source_repo} -> ${e.to_repo || e.target_repo} (${e.kind || 'contract'})`));
          }
        }
        paneFrontier.appendChild(card);
      } else if (f.activeView === 'split') {
        paneFrontier.appendChild(createHypotheticalGuardrailBox());
        const card = el('div', 'dm-card');
        card.appendChild(el('h3', 'dm-card-title', 'A/B Split Comparator (Single WebGL2 Context)'));
        const modeRow = el('div', 'dm-obj-actions');
        for (const [mVal, mLbl] of [
          [SPLIT_MODES.OFF, 'Off'],
          [SPLIT_MODES.OBSERVED_VS_COUNTERFACTUAL, 'Observed vs Hypothetical'],
          [SPLIT_MODES.REVISION_AB, 'Revision A / B'],
        ]) {
          const b = el('button', 'dm-tiny-btn' + (f.splitMode === mVal ? ' is-active' : ''), mLbl);
          b.type = 'button';
          b.addEventListener('click', () => applySplitComparison({ mode: mVal }));
          modeRow.appendChild(b);
        }
        card.appendChild(modeRow);

        const ratioRow = el('div', 'dm-inst-row');
        ratioRow.style.marginTop = '10px';
        ratioRow.appendChild(el('span', 'dm-inst-lbl', `Split ${Math.round(f.splitRatio * 100)}%`));
        const slider = el('input', 'dm-inst-range');
        slider.type = 'range';
        slider.min = '0.25';
        slider.max = '0.75';
        slider.step = '0.01';
        slider.value = String(f.splitRatio);
        slider.setAttribute('aria-label', 'Split comparator divider ratio');
        slider.addEventListener('input', () => applySplitComparison({ mode: f.splitMode === SPLIT_MODES.OFF ? SPLIT_MODES.OBSERVED_VS_COUNTERFACTUAL : f.splitMode, ratio: Number(slider.value) }));
        ratioRow.appendChild(slider);
        card.appendChild(ratioRow);

        const contracts = getSplitPaneContracts(f.splitMode, {
          revA: app.codebaseRev || 'HEAD',
          revB: app.codebaseCompare || 'HEAD~1',
        });
        if (contracts?.left && contracts?.right) {
          card.appendChild(el('div', 'dm-mono dm-muted dm-frontier-metric-line', `Left: ${contracts.left.label} · Right: ${contracts.right.label}`));
        }
        paneFrontier.appendChild(card);
      }
    });
  }

  function renderDrawerContent() {
    if (!app.drawerOpen) return;
    if (app.drawerTab === 'inspect') renderInspectPane();
    else if (app.drawerTab === 'frontier') renderFrontierPane();
    else if (app.drawerTab === 'reentry') renderReentryPane();
    else if (app.drawerTab === 'amnion') ensureAmnionMounted();
  }


  function openQuickJump() {
    openModal('Search & Commands', (body) => {
      const input = el('input', 'dm-search-input');
      input.type = 'search';
      input.placeholder = 'Search modules, files, symbols, tasks, or commands...';
      body.appendChild(input);

      const listEl = el('div', 'dm-jump-list');
      body.appendChild(listEl);

      const hostCmds = getActiveHostMenuActions().map((a) => ({
        kind: 'command',
        id: `host_${a.id || a.label}`,
        label: a.label,
        badge: a.detail || 'Account',
        hay: `${a.label} ${a.detail || ''} account host`.toLowerCase(),
        run() { closeModal(); if (typeof a.onSelect === 'function') a.onSelect(); },
      }));

      const commands = [
        { kind: 'command', id: 'persp_code', label: 'Perspective: Codebase', badge: 'View', hay: 'perspective codebase architecture', run() { closeModal(); setPerspective('codebase'); } },
        { kind: 'command', id: 'persp_gov', label: 'Perspective: Governance', badge: 'View', hay: 'perspective governance decapod tasks', run() { closeModal(); setPerspective('governance'); } },
        { kind: 'command', id: 'dim_flow', label: 'Toggle Dimension: Flow (2)', badge: 'Dimension', hay: 'dimension flow conduits 2', run() { closeModal(); toggleDimension('flow'); } },
        { kind: 'command', id: 'dim_vol', label: 'Toggle Dimension: Volume (3)', badge: 'Dimension', hay: 'dimension volume scalar 3', run() { closeModal(); toggleDimension('volume'); } },
        { kind: 'command', id: 'dim_gov', label: 'Toggle Dimension: Governance (4)', badge: 'Dimension', hay: 'dimension governance overlay 4', run() { closeModal(); toggleDimension('governance'); } },
        { kind: 'command', id: 'dim_time', label: 'Toggle Dimension: Time / Spacetime (5)', badge: 'Dimension', hay: 'dimension time spacetime 5', run() { closeModal(); toggleDimension('time'); } },
        { kind: 'command', id: 'compose_query', label: 'Compose Spatial Query (Q)', badge: 'Reasoning', hay: 'compose spatial query reasoning ribbon q', run() { closeModal(); app.reasoningRibbonVisible = true; renderReasoningRibbon(); } },
        { kind: 'command', id: 'spatial_lasso', label: '3D Spatial Lasso (L)', badge: 'Reasoning', hay: '3d spatial lasso polygon l', run() { closeModal(); setLassoMode(true); } },
        { kind: 'command', id: 'open_timeline', label: app.timelineVisible ? 'Hide Timeline Scrubber' : 'Open Timeline Scrubber', badge: 'History', hay: 'open hide timeline scrubber playback commits', run() { closeModal(); app.timelineVisible = !app.timelineVisible; syncControlsUI(); } },
        { kind: 'command', id: 'frontier_pareto', label: 'Design-Space Pareto Prism', badge: 'Frontier', hay: 'design space pareto prism tradeoffs sensitivity frontier', run() { closeModal(); openFrontierView('pareto', { autoRun: true }); } },
        { kind: 'command', id: 'frontier_program', label: 'Analytical Program (DAG)', badge: 'Frontier', hay: 'analytical program dag stages notebook frontier', run() { closeModal(); openFrontierView('program', { autoRun: true }); } },
        { kind: 'command', id: 'frontier_counterfactual', label: 'Counterfactual Sandbox', badge: 'Frontier', hay: 'counterfactual sandbox hypothetical cut perturbation frontier', run() { closeModal(); openFrontierView('counterfactual', { autoRun: true }); } },
        { kind: 'command', id: 'frontier_fusion', label: 'Cross-Repo Fusion', badge: 'Frontier', hay: 'cross repo fusion ecosystem watermarks frontier', run() { closeModal(); openFrontierView('fusion', { autoRun: true }); } },
        { kind: 'command', id: 'frontier_split', label: 'A/B Split Comparator', badge: 'Frontier', hay: 'ab split comparator lens dual scissor frontier', run() { closeModal(); openFrontierView('split'); } },
        { kind: 'command', id: 'frontier_sensitivity', label: 'Toggle Structural Sensitivity Lens', badge: 'Frontier', hay: 'structural sensitivity lens cliffs traps leverage wendland', run() { closeModal(); toggleSensitivityLens(); } },
        { kind: 'command', id: 'saved_investigations', label: `Saved Investigations (${app.savedInvestigations.length})`, badge: 'Investigations', hay: 'saved investigations reopen pinned export import json', run() { closeModal(); app.reasoningRibbonVisible = true; app.savedPopoverOpen = true; loadSavedInvestigations(); renderReasoningRibbon(); } },
        { kind: 'command', id: 'toggle_theme', label: `Toggle Theme (${app.theme === 'dark' ? 'Switch to Light' : 'Switch to Dark'})`, badge: 'Appearance', hay: 'toggle light dark theme t', run() { closeModal(); applyTheme(app.theme === 'dark' ? 'light' : 'dark'); } },
        { kind: 'command', id: 'fit_view', label: 'Fit View / Reset Camera (R)', badge: 'Camera', hay: 'fit view reset camera r', run() { closeModal(); resetCamera(); } },
        ...hostCmds,
      ];

      let items = [];
      let activeIdx = 0;

      function activateItem(item) {
        if (!item) return;
        if (item.kind === 'command') { item.run(); return; }
        closeModal();
        if (app.reasoningPendingOp) {
          composeOperandIntoReasoning(createAtom('entity', { ids: [item.entity.canonical_id] }), app.reasoningPendingOp);
        } else {
          selectCanonicalID(item.entity.canonical_id, { openInspector: false, showPopover: true, flyCamera: true });
        }
      }

      function renderMatches() {
        clearNode(listEl);
        const q = input.value.trim().toLowerCase();
        const cmdMatches = commands.filter((c) => !q || c.hay.includes(q) || c.label.toLowerCase().includes(q));
        const entMatches = (app.scene?.entities || [])
          .filter((e) => !q || `${e.label || ''} ${e.key?.kind || ''} ${e.key?.id || ''} ${e.provenance?.source_location || ''}`.toLowerCase().includes(q))
          .sort((a, b) => (app.degreeMap.get(b.canonical_id) || 0) - (app.degreeMap.get(a.canonical_id) || 0))
          .slice(0, 22)
          .map((e) => ({ kind: 'entity', entity: e }));

        items = [...cmdMatches, ...entMatches];
        activeIdx = Math.min(activeIdx, Math.max(0, items.length - 1));
        let renderedCmdHead = false;
        let renderedEntHead = false;
        items.forEach((it, idx) => {
          if (it.kind === 'command' && !renderedCmdHead) {
            renderedCmdHead = true;
            listEl.appendChild(el('div', 'dm-jump-section-lbl', 'Commands & Views'));
          } else if (it.kind === 'entity' && !renderedEntHead) {
            renderedEntHead = true;
            listEl.appendChild(el('div', 'dm-jump-section-lbl', 'Entities, Modules & Tasks'));
          }
          const row = el('div', 'dm-jump-row' + (idx === activeIdx ? ' is-active' : ''));
          row.setAttribute('role', 'button');
          row.tabIndex = 0;
          if (it.kind === 'command') {
            row.appendChild(el('span', '', it.label));
            row.appendChild(el('span', 'dm-tag dm-tag--cyan', it.badge));
          } else {
            const e = it.entity;
            row.appendChild(el('span', '', truncateText(e.label || e.key?.id, 42)));
            const right = el('span', 'dm-jump-row-actions');
            right.appendChild(el('span', 'dm-tag', e.fields?.layer || e.key?.kind || 'record'));
            const addBtn = el('button', 'dm-struct-reason-btn', '+ Reason');
            addBtn.type = 'button';
            addBtn.addEventListener('click', (ev) => {
              ev.stopPropagation();
              closeModal();
              composeOperandIntoReasoning(createAtom('entity', { ids: [e.canonical_id] }), app.reasoningPendingOp || 'union');
            });
            right.appendChild(addBtn);
            row.appendChild(right);
          }
          row.addEventListener('click', () => activateItem(it));
          listEl.appendChild(row);
        });
      }

      input.addEventListener('input', () => { activeIdx = 0; renderMatches(); });
      input.addEventListener('keydown', (ev) => {
        if (ev.key === 'ArrowDown') { ev.preventDefault(); activeIdx = Math.min(Math.max(0, items.length - 1), activeIdx + 1); renderMatches(); }
        else if (ev.key === 'ArrowUp') { ev.preventDefault(); activeIdx = Math.max(0, activeIdx - 1); renderMatches(); }
        else if (ev.key === 'Enter' && items[activeIdx]) { ev.preventDefault(); activateItem(items[activeIdx]); }
      });
      renderMatches();
      setTimeout(() => { try { input.focus(); } catch (_) {} }, 10);
    });
  }

  function openCoverageModal() {
    openModal('Coverage & Provenance Anchor', (body) => {
      if (app.perspective === 'codebase' && app.codebaseMesh) {
        const m = app.codebaseMesh;
        const a = m.anchor || {};
        const cov = m.coverage || {};
        body.appendChild(el('div', 'dm-banner', a.disclosure || 'Committed-tree architectural observation.'));
        const dl = el('dl', 'dm-kv');
        for (const [k, v] of [
          ['Anchor SHA', `${a.anchor_short_sha || ''} (${a.basis || ''})`],
          ['Confidence', `${a.confidence || ''} · ${a.history_completeness || ''}`],
          ['Governed Span', `${a.governed_commit_count || 0} commits`],
          ['Tree Analyzed', `${cov.analyzed_source_files || 0} of ${cov.total_tree_entries || 0} files`],
          ['Dependencies', `${(m.edges || []).length} edges (${cov.edge_status || 'observed'})`],
        ]) {
          dl.appendChild(el('dt', '', k));
          dl.appendChild(el('dd', 'dm-mono', v));
        }
        body.appendChild(dl);
        return;
      }
      const sc = app.govScene || app.scene;
      body.appendChild(el('div', 'dm-banner', `Logical contract ${sc?.logical_contract?.abi_version || 'v1'} · ${(sc?.collections || []).length} collections.`));
    });
  }

  function openBoundaryModal() {
    openModal('Environment & Capability Boundary', (body) => {
      const cap = computeRuntimeCapabilities();
      body.appendChild(el('div', 'dm-banner', cap.local_execution.detail));
      body.appendChild(el('div', 'dm-banner', cap.cloud_sync.detail));
    });
  }


  function performResize() {
    if (unmounted) return;
    const rect = typeof rootEl.getBoundingClientRect === 'function' ? rootEl.getBoundingClientRect() : { width: 1280, height: 780 };
    const w = Math.max(320, Math.round(rect.width || 1280));
    const h = Math.max(240, Math.round(rect.height || 780));
    const dpr = Math.min(2, Number(win?.devicePixelRatio || 1));
    app.viewport = { w, h, dpr };
    canvas.width = Math.round(w * dpr);
    canvas.height = Math.round(h * dpr);
    canvas.style.width = `${w}px`;
    canvas.style.height = `${h}px`;
    if (app.gpuEngine) app.gpuEngine.resize(w, h, dpr);
    requestDraw();
  }

  function scheduleResize() {
    if (unmounted || stageEl.hidden || doc?.hidden === true) return;
    if (typeof win?.requestAnimationFrame === 'function') {
      if (resizeRafId) return;
      resizeRafId = win.requestAnimationFrame(() => {
        resizeRafId = 0;
        if (unmounted || stageEl.hidden || doc?.hidden === true) return;
        performResize();
      });
    } else {
      performResize();
    }
  }

  function drawOverlayAndFallback() {
    if (unmounted || !ctx) return;
    const { w, h, dpr } = app.viewport;
    ctx.save();
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, w, h);

    const isLight = app.theme === 'light';
    const accentHex = isLight ? '#1e4e79' : '#7dd3fc';
    app.lastLabelRects = [];
    app.labelHits = [];

    const ribbonBottom = (!reasoningRibbon.hidden && typeof reasoningRibbon.getBoundingClientRect === 'function')
      ? (() => {
          const rRect = reasoningRibbon.getBoundingClientRect();
          const sRect = typeof stageEl.getBoundingClientRect === 'function' ? stageEl.getBoundingClientRect() : { top: 0 };
          return Math.max(58, (rRect.bottom - sRect.top) + 10);
        })()
      : 58;

    if (isWebGL2Mode() && app.gpuEngine) {
      app.gpuEngine.renderFrame();
      const regs = app.gpuEngine.topology?.regions || [];
      const maxRight = app.drawerOpen ? w - 404 : w - 16;
      const placed = [];
      ctx.font = '600 11px -apple-system, BlinkMacSystemFont, system-ui, sans-serif';
      for (const reg of regs.slice(0, 14)) {
        if (!Array.isArray(reg.centroid)) continue;
        const pt = projectWorldToScreen(reg.centroid, app.gpuEngine.viewProj, w, h);
        if (!pt || !pt.visible || pt.x < 24 || pt.x > maxRight - 24 || pt.y < ribbonBottom || pt.y > h - 32) continue;
        const countSuffix = Number(reg.constituentCount || 0) > 0 ? ` · ${reg.constituentCount}` : '';
        const label = truncateText(reg.label || reg.id, 22) + countSuffix;
        const tw = Math.ceil(ctx.measureText(label).width) + 16;
        const rect = placeNonOverlappingLabel({
          desiredX: pt.x - tw / 2,
          desiredY: pt.y - 11,
          w: tw,
          h: 22,
          placedRects: placed,
          bounds: { minX: 14, minY: ribbonBottom, maxX: maxRight, maxY: h - 24 },
          pad: 6,
          anchorX: pt.x,
          anchorY: pt.y,
          priority: app.selectedRegionId === reg.id,
        });
        if (!rect) continue;
        app.lastLabelRects.push(rect);
        app.labelHits.push({ kind: 'region', regionId: reg.id, ...rect });
        ctx.fillStyle = isLight ? 'rgba(252,250,245,0.92)' : 'rgba(12,17,27,0.82)';
        ctx.strokeStyle = app.selectedRegionId === reg.id ? accentHex : (isLight ? 'rgba(22,30,44,0.22)' : 'rgba(214,224,240,0.22)');
        ctx.lineWidth = 1;
        ctx.beginPath();
        if (typeof ctx.roundRect === 'function') ctx.roundRect(rect.x, rect.y, rect.w, rect.h, 6);
        else ctx.rect(rect.x, rect.y, rect.w, rect.h);
        ctx.fill();
        ctx.stroke();
        ctx.fillStyle = app.selectedRegionId === reg.id ? accentHex : (isLight ? '#18202c' : '#e6edf8');
        ctx.fillText(label, rect.x + 8, rect.y + 15);
      }

      const now = Date.now();
      const loadedCount = app.perspective === 'codebase' && app.codebaseMesh
        ? (app.codebaseMesh.components || []).length
        : (app.scene?.entities?.length || 0);
      if (now - app.lastMetaSyncAt > 450 || loadedCount !== app._lastMetaCount) {
        app.lastMetaSyncAt = now;
        app._lastMetaCount = loadedCount;
        syncTelemetryMeta();
      }
    } else if (app.scene) {

      ctx.fillStyle = isLight ? '#f5f2eb' : '#090c12';
      ctx.fillRect(0, 0, w, h);
      app.hitTargets = [];
      const ents = app.scene.entities || [];
      const cx = w * 0.5 + app.cam.x;
      const cy = h * 0.5 + app.cam.y;
      const rad = Math.min(w, h) * 0.32 * app.cam.zoom;
      ents.forEach((e, idx) => {
        const ang = (idx / Math.max(1, ents.length)) * Math.PI * 2;
        const x = cx + Math.cos(ang) * rad;
        const y = cy + Math.sin(ang) * rad * 0.72;
        const r = e.canonical_id === app.viewerState.selectedCanonicalID ? 11 : 8;
        ctx.beginPath();
        ctx.arc(x, y, r, 0, Math.PI * 2);
        ctx.fillStyle = e.canonical_id === app.viewerState.selectedCanonicalID ? accentHex : (isLight ? '#3d4859' : '#7a8ea8');
        ctx.fill();
        app.hitTargets.push({ kind: 'entity', canonicalId: e.canonical_id, x, y, r: r + 5 });
      });
    }


    if (app.lassoDragging && app.lassoPoints.length > 1) {
      ctx.beginPath();
      ctx.moveTo(app.lassoPoints[0][0], app.lassoPoints[0][1]);
      for (let i = 1; i < app.lassoPoints.length; i++) ctx.lineTo(app.lassoPoints[i][0], app.lassoPoints[i][1]);
      ctx.closePath();
      ctx.fillStyle = isLight ? 'rgba(29,78,120,0.14)' : 'rgba(124,196,250,0.16)';
      ctx.strokeStyle = accentHex;
      ctx.lineWidth = 1.5;
      ctx.fill();
      ctx.stroke();
    }

    ctx.restore();
  }

  function requestDraw() {
    if (unmounted || stageEl.hidden || doc?.hidden === true) return;
    if (typeof win?.requestAnimationFrame === 'function') {
      if (drawRafId) return;
      drawRafId = win.requestAnimationFrame(() => {
        drawRafId = 0;
        if (unmounted || stageEl.hidden || doc?.hidden === true) return;
        drawOverlayAndFallback();
      });
    } else {
      drawOverlayAndFallback();
    }
  }

  function findHitAt(mx, my) {
    for (let i = app.labelHits.length - 1; i >= 0; i--) {
      const l = app.labelHits[i];
      if (mx >= l.x && mx <= l.x + l.w && my >= l.y && my <= l.y + l.h) return l;
    }
    if (isWebGL2Mode() && app.gpuEngine) return app.gpuEngine.pickAt(mx, my);
    for (let i = app.hitTargets.length - 1; i >= 0; i--) {
      const t = app.hitTargets[i];
      if (Math.hypot(mx - t.x, my - t.y) <= t.r) return t;
    }
    return null;
  }


  function handleLiveBackgroundWatermark(watermark = '') {
    if (watermark && watermark === app.lastSseWatermark) return { applied: false, frozen: false };
    if (watermark) app.lastSseWatermark = watermark;
    const activeInput = doc.activeElement;
    const draftFocused = Boolean(activeInput && activeInput.classList && activeInput.classList.contains('dm-c2-intent-input'));
    const guard = buildHistoricalFreezeGuard({
      perspective: app.perspective,
      pinnedHeadSha: app.codebaseHistory?.pinned_head_sha || '',
      activeRevSha: app.codebaseMesh?.revision?.sha || app.codebaseRev || '',
      streamScrubActive: Boolean(app.viewerState.streamScrubActive),
      intentDraftFocused: draftFocused,
      intentDraftText: app.intentDraftObjective,
      selectedCanonicalId: app.viewerState.selectedCanonicalID,
    });
    if (guard.freezeGeometry) {
      app.backgroundLiveUpdatesCount += 1;
      updateHistoricalFreezeBadge();
      return { applied: false, frozen: true, reason: guard.reason, count: app.backgroundLiveUpdatesCount };
    }
    if (app.perspective === 'governance' && !app.viewerState.streamScrubActive) {
      loadGovernancePerspective({ refitCamera: false, preserveSelection: true })
        .then(() => fetchSupervisoryReentry(app.pinnedBaseline?.snapshot_id || ''))
        .catch(() => {});
      return { applied: true, frozen: false, reason: guard.reason };
    }
    app.backgroundLiveUpdatesCount += 1;
    fetchSupervisoryReentry(app.pinnedBaseline?.snapshot_id || '').catch(() => {});
    return { applied: true, frozen: false, reason: guard.reason, count: app.backgroundLiveUpdatesCount };
  }

  function subscribeAdapterEvents() {
    if (typeof unsubscribeEvents === 'function') {
      try { unsubscribeEvents(); } catch (_) {}
      unsubscribeEvents = null;
    }
    if (typeof activeAdapter.subscribeEvents !== 'function' || isFixtureMode()) return;
    try {
      const unsub = activeAdapter.subscribeEvents({
        repoId: app.selectedRepoId,
        onEvent(ev) {
          if (unmounted) return;
          handleLiveBackgroundWatermark(ev?.watermark || '');
        },
      });
      if (typeof unsub === 'function') unsubscribeEvents = unsub;
    } catch (_) {}
  }

  async function switchRepository(repoId, { preserveInvestigation = false, rev = 'HEAD', compare = '' } = {}) {
    if (!preserveInvestigation) {
      invalidateInvestigationReopen('switch_repository');
    }
    const switchEpoch = app.repoSwitchEpoch.next();
    stopPlayback();
    closeSpacetime({ restoreCamera: false });
    hideObjectPopover();
    if (app.ecosystem.active) {
      app.ecosystem.active = false;
      if (app.gpuEngine && app.ecosystem.data && typeof app.gpuEngine.setEcosystemData === 'function') {
        app.gpuEngine.setEcosystemData(app.ecosystem.data, { active: false, selectedRepoId: repoId, frameCamera: false });
      }
    }
    app.selectedRepoId = repoId || '';
    app.govScene = null;
    app.activeGovTrajectory = null;
    app.selectedRegionId = null;
    app.viewerState.selectedCanonicalID = null;
    app.viewerState.isolatedCanonicalID = null;
    app.activeDetailCanonicalId = null;
    app.activeDetailData = null;
    if (app.gpuEngine && typeof app.gpuEngine.setComponentDetail === 'function') {
      app.gpuEngine.setComponentDetail(null, null);
    }
    app.codebaseRev = rev || 'HEAD';
    app.codebaseCompare = compare || '';
    app.pinnedBaseline = null;
    app.quantitativeMetrics = null;
    app.spatialQueryAnswer = null;
    app.spatialQueryActiveId = '';
    app.backgroundLiveUpdatesCount = 0;
    app.meshEpoch.invalidate();
    app.metricsEpoch.invalidate();
    app.spatialQueryEpoch.invalidate();
    if (!preserveInvestigation) clearReasoning({ hideRibbon: true });
    renderStructuralDiffStrip();
    updateHistoricalFreezeBadge();
    if (app.amnionPanel && typeof app.amnionPanel.setRepository === 'function') {
      app.amnionPanel.setRepository(app.selectedRepoId || 'default');
    }
    renderRepoMenu();
    const loaded = app.perspective === 'codebase'
      ? await loadCodebasePerspective({
        refitCamera: !preserveInvestigation,
        skipReasoningReeval: preserveInvestigation,
        fromInvestigationReopen: preserveInvestigation,
        switchEpoch,
      })
      : await loadGovernancePerspective({
        refitCamera: !preserveInvestigation,
        preserveSelection: false,
        switchEpoch,
      });
    if (!app.repoSwitchEpoch.isCurrent(switchEpoch) || unmounted || loaded === null) return null;
    await fetchSupervisoryReentry();
    if (!app.repoSwitchEpoch.isCurrent(switchEpoch) || unmounted) return null;
    subscribeAdapterEvents();
    return true;
  }


  addListener(repoBtn, 'click', (ev) => {
    ev.stopPropagation();
    const opening = repoMenu.hidden;
    closePopovers();
    repoMenu.hidden = !opening;
    repoBtn.setAttribute('aria-expanded', opening ? 'true' : 'false');
  });

  addListener(quickJumpBtn, 'click', () => openQuickJump());

  addListener(amnionBtn, 'click', () => {
    closePopovers();
    if (app.drawerOpen && app.drawerTab === 'amnion') closeDrawer();
    else openDrawer('amnion');
  });

  addListener(appMenuBtn, 'click', (ev) => {
    ev.stopPropagation();
    const opening = !app.appMenuOpen;
    closePopovers();
    app.appMenuOpen = opening;
    syncControlsUI();
  });

  addListener(doc, 'click', (ev) => {
    if (!repoWrap.contains(ev.target) && !appMenuWrap.contains(ev.target)) {
      closePopovers();
    }
  });

  for (const b of perspButtons) {
    addListener(b, 'click', () => {
      closePopovers();
      setPerspective(b.dataset.perspective);
    });
  }
  for (const b of dimButtons) {
    addListener(b, 'click', () => toggleDimension(b.dataset.dimension));
  }
  addListener(govBlendInput, 'input', () => {
    app.governanceBlend = Math.max(0, Math.min(1, Number(govBlendInput.value) / 100));
    syncGpuSceneState();
  });
  for (const t of vernierTicks) {
    addListener(t, 'click', () => jumpToScale(t.dataset.scale));
  }
  addListener(btnFit, 'click', () => resetCamera());
  addListener(btnReset, 'click', () => resetCamera());

  addListener(menuTimelineToggleBtn, 'click', () => {
    app.timelineVisible = !app.timelineVisible;
    syncControlsUI();
  });
  addListener(timelineCloseBtn, 'click', () => {
    stopPlayback();
    app.timelineVisible = false;
    syncControlsUI();
  });
  addListener(menuSpacetimeBtn, 'click', () => {
    closePopovers();
    const ent = app.entityByID.get(app.viewerState.selectedCanonicalID) || app.scene?.entities?.[0];
    if (app.perspective === 'governance' && ent) openGovernanceSpacetime(ent.canonical_id, { openInspector: true });
    else if (ent?.key?.kind === 'source_component') openSpacetimeForComponent(ent.key.id, { canonicalId: ent.canonical_id, openInspector: true });
  });

  addListener(btnComposeQuery, 'click', () => {
    app.reasoningRibbonVisible = !app.reasoningRibbonVisible;
    if (app.reasoningRibbonVisible && !app.savedInvestigationsLoaded) loadSavedInvestigations();
    renderReasoningRibbon();
  });
  addListener(btnLasso, 'click', () => setLassoMode());
  addListener(btnDissect, 'click', () => toggleDissect());
  addListener(analyticalFieldSelect, 'change', () => applyAnalyticalField(analyticalFieldSelect.value));
  addListener(stratumCodeBtn, 'click', () => applyMetricsStratum('code_graph'));
  addListener(stratumFullBtn, 'click', () => applyMetricsStratum('full_graph'));
  for (const b of sliceButtons) {
    addListener(b, 'click', () => {
      app.sliceAxis = b.dataset.slice || 'off';
      syncControlsUI();
      syncGpuSceneState();
    });
  }
  addListener(slicePosInput, 'input', () => {
    app.slicePos = Number(slicePosInput.value) || 0;
    syncControlsUI();
    syncGpuSceneState();
  });
  addListener(voxelMeasureSelect, 'change', () => {
    app.voxelMeasure = voxelMeasureSelect.value || 'entity_density';
    syncGpuSceneState();
  });

  addListener(menuFrontierDesignSpaceBtn, 'click', () => openFrontierView('pareto', { autoRun: true }));
  addListener(menuFrontierProgramBtn, 'click', () => openFrontierView('program', { autoRun: true }));
  addListener(menuFrontierCounterfactualBtn, 'click', () => openFrontierView('counterfactual', { autoRun: true }));
  addListener(menuFrontierFusionBtn, 'click', () => openFrontierView('fusion', { autoRun: true }));
  addListener(menuFrontierSplitBtn, 'click', () => openFrontierView('split'));
  addListener(menuSavedBtn, 'click', () => {
    closePopovers();
    app.reasoningRibbonVisible = true;
    app.savedPopoverOpen = true;
    loadSavedInvestigations();
    renderReasoningRibbon();
  });
  addListener(menuReentryBtn, 'click', () => {
    closePopovers();
    openDrawer('reentry');
  });
  addListener(coveragePill, 'click', () => openCoverageModal());

  for (const b of modeButtons) {
    addListener(b, 'click', () => setMode(b.dataset.mode));
  }
  addListener(projPerspBtn, 'click', () => { app.projection = 'perspective'; syncControlsUI(); syncGpuSceneState(); });
  addListener(projOrthoBtn, 'click', () => { app.projection = 'orthographic'; syncControlsUI(); syncGpuSceneState(); });
  addListener(btnXRay, 'click', () => { app.viewerState.xray = !app.viewerState.xray; syncControlsUI(); syncGpuSceneState(); });
  addListener(btnTheme, 'click', () => applyTheme(app.theme === 'dark' ? 'light' : 'dark'));
  addListener(btnStratumTint, 'click', () => { app.stratumTint = !app.stratumTint; syncControlsUI(); syncGpuSceneState(); });
  addListener(menuMotionBtn, 'click', () => applyReducedMotion(!app.viewerState.reducedMotion));
  addListener(qualityPill, 'click', () => {
    const order = ['high', 'balanced', 'low', '2d'];
    const next = order[(order.indexOf(app.gpuQuality) + 1) % order.length];
    app.gpuQuality = next;
    syncControlsUI();
    syncGpuSceneState();
  });
  addListener(cloudBtn, 'click', () => openBoundaryModal());


  addListener(rrUndoBtn, 'click', () => {
    app.reasoningHistory = undoExpr(app.reasoningHistory);
    if (app.reasoningHistory.present) applyReasoningExpr(app.reasoningHistory.present, { recordHistory: false });
    else clearReasoning();
  });
  addListener(rrRedoBtn, 'click', () => {
    app.reasoningHistory = redoExpr(app.reasoningHistory);
    if (app.reasoningHistory.present) applyReasoningExpr(app.reasoningHistory.present, { recordHistory: false });
  });
  addListener(rrClearBtn, 'click', () => clearReasoning());
  addListener(rrCloseBtn, 'click', () => {
    invalidateInvestigationReopen('close_ribbon');
    app.reasoningRibbonVisible = false;
    app.savedPopoverOpen = false;
    app.saveRowOpen = false;
    app.lassoActive = false;
    renderReasoningRibbon();
  });
  addListener(rrLassoBtn, 'click', () => setLassoMode());
  addListener(rrSaveBtn, 'click', () => {
    app.saveRowOpen = !app.saveRowOpen;
    renderReasoningRibbon();
    if (app.saveRowOpen) { try { rrSaveTitleInput.focus(); } catch (_) {} }
  });
  addListener(rrSaveCancelBtn, 'click', () => { app.saveRowOpen = false; renderReasoningRibbon(); });
  addListener(rrSaveConfirmBtn, 'click', () => saveCurrentInvestigation(rrSaveTitleInput.value, rrSaveNotesInput.value));
  addListener(rrSavedBtn, 'click', () => {
    app.savedPopoverOpen = !app.savedPopoverOpen;
    if (app.savedPopoverOpen) loadSavedInvestigations();
    renderReasoningRibbon();
  });
  addListener(rrSavedCloseBtn, 'click', () => { app.savedPopoverOpen = false; renderReasoningRibbon(); });
  addListener(rrExportBtn, 'click', () => openLocalFirstJsonModal());
  addListener(rrImportBtn, 'click', () => openLocalFirstJsonModal());
  addListener(rrCopyRefBtn, 'click', () => {
    syncUrlHash();
    const ref = win?.location?.href || '';
    if (ref) void copyTextWithFallback(ref, { doc, win });
    setRibbonStatus(`Copied reproducible reference: ${win?.location?.hash || ref}`);
  });
  addListener(rrInterpretBtn, 'click', () => openDrawer('amnion'));
  for (const b of rrOpButtons) {
    addListener(b, 'click', () => applyRibbonOperator(b.dataset.reasonOp));
  }
  for (const b of rrPredButtons) {
    addListener(b, 'click', () => {
      const pred = buildQuickPredicate(b.dataset.reasonPred);
      if (pred) composeOperandIntoReasoning(pred);
    });
  }


  addListener(cbPrevBtn, 'click', () => stepCodebaseCommit(-1));
  addListener(cbNextBtn, 'click', () => stepCodebaseCommit(1));
  addListener(cbPlayBtn, 'click', () => togglePlayback());
  addListener(cbSpeedBtn, 'click', () => {
    app.codebasePlaySpeedIdx = (app.codebasePlaySpeedIdx + 1) % app.codebasePlaySpeeds.length;
    syncControlsUI();
    if (app.codebasePlaying) { stopPlayback(); togglePlayback(); }
  });
  addListener(cbGenesisBtn, 'click', () => {
    const samples = app.codebaseHistory?.overview_samples || [];
    if (samples[0]?.sha) {
      loadCodebaseMeshAtRev(samples[0].sha, app.codebaseCompare, { refitCamera: false }).catch(() => {});
    }
  });
  addListener(cbSlider, 'input', () => {
    const samples = app.codebaseHistory?.overview_samples || [];
    const entry = samples[Number(cbSlider.value) || 0];
    if (entry) {
      app.scrubbingCommit = true;
      updateCommitWhisper(entry);
    }
  });
  addListener(cbSlider, 'change', () => {
    const samples = app.codebaseHistory?.overview_samples || [];
    const entry = samples[Number(cbSlider.value) || 0];
    app.scrubbingCommit = false;
    if (entry?.sha) {
      loadCodebaseMeshAtRev(entry.sha, app.codebaseCompare, { refitCamera: false }).catch(() => {});
    }
  });
  addListener(cbCompareBtn, 'click', () => {
    const samples = app.codebaseHistory?.overview_samples || [];
    const genesisSha = samples[0]?.sha || '';
    const nextCompare = app.codebaseCompare ? '' : genesisSha;
    loadCodebaseMeshAtRev(app.codebaseRev || 'HEAD', nextCompare, { refitCamera: false }).catch(() => {});
  });
  addListener(liveBtn, 'click', () => {
    app.viewerState.streamScrubActive = !app.viewerState.streamScrubActive;
    syncStreamControls();
    pushActiveSceneToGpu(false);
  });
  addListener(streamSeq, 'input', () => {
    app.viewerState.streamScrubActive = true;
    app.viewerState.streamSeqCutoff = Number(streamSeq.value) || 1;
    syncStreamControls();
    pushActiveSceneToGpu(false);
  });


  addListener(stScaleOrdinalBtn, 'click', () => {
    app.spacetime.scaleMode = 'ordinal';
    stScaleOrdinalBtn.classList.add('is-active');
    stScaleCalendarBtn.classList.remove('is-active');
    requestDraw();
  });
  addListener(stScaleCalendarBtn, 'click', () => {
    app.spacetime.scaleMode = 'calendar';
    stScaleCalendarBtn.classList.add('is-active');
    stScaleOrdinalBtn.classList.remove('is-active');
    requestDraw();
  });
  addListener(stReturnBtn, 'click', () => closeSpacetime({ restoreCamera: true }));


  addListener(structureFilter, 'input', () => {
    app.structureQuery = structureFilter.value || '';
    renderStructureView();
  });


  addListener(drawerClose, 'click', () => closeDrawer());
  for (const b of drawerTabBtns) {
    addListener(b, 'click', () => {
      app.drawerTab = b.dataset.drawerTab;
      syncDrawerTabs();
      renderDrawerContent();
    });
  }
  addListener(modalClose, 'click', () => closeModal());
  addListener(modalBackdrop, 'click', (ev) => {
    if (ev.target === modalBackdrop) closeModal();
  });


  addListener(canvas, 'pointerdown', (ev) => {
    closePopovers();
    const rect = canvas.getBoundingClientRect();
    const mx = ev.clientX - rect.left;
    const my = ev.clientY - rect.top;
    if (app.lassoActive) {
      app.lassoDragging = true;
      app.lassoPoints = [[mx, my]];
      requestDraw();
      return;
    }
    app.dragging = true;
    app.dragButton = ev.button;
    app.dragShift = ev.shiftKey;
    app.dragStart = { x: mx, y: my };
    app.dragLast = { x: mx, y: my };
    app.dragMoved = false;
  });

  addListener(win, 'pointermove', (ev) => {
    if (!app.dragging && !app.lassoDragging) return;
    const rect = canvas.getBoundingClientRect();
    const mx = ev.clientX - rect.left;
    const my = ev.clientY - rect.top;
    if (app.lassoDragging) {
      app.lassoPoints.push([mx, my]);
      requestDraw();
      return;
    }
    const dx = mx - app.dragLast.x;
    const dy = my - app.dragLast.y;
    if (Math.hypot(mx - app.dragStart.x, my - app.dragStart.y) > 4) app.dragMoved = true;
    app.dragLast = { x: mx, y: my };
    if (app.gpuEngine?.supported) {
      if (app.dragShift || app.dragButton === 2) app.gpuEngine.panBy(dx, dy);
      else app.gpuEngine.orbitBy(-dx * 0.0065, dy * 0.0065);
    } else {
      app.cam.x += dx;
      app.cam.y += dy;
    }
    requestDraw();
  });

  addListener(win, 'pointerup', (ev) => {
    if (app.lassoDragging) {
      app.lassoDragging = false;
      app.lassoActive = false;
      const pts = app.gpuEngine?.getProjectedEntityScreenPoints
        ? app.gpuEngine.getProjectedEntityScreenPoints(app.viewport.w, app.viewport.h)
        : [];
      const res = evaluateSpatialLasso(app.lassoPoints, pts);
      app.lassoPoints = [];
      if (res?.expr) composeOperandIntoReasoning(res.expr);
      renderReasoningRibbon();
      requestDraw();
      return;
    }
    if (!app.dragging) return;
    const wasDrag = app.dragMoved;
    app.dragging = false;
    if (wasDrag) return;
    const rect = canvas.getBoundingClientRect();
    const mx = ev.clientX - rect.left;
    const my = ev.clientY - rect.top;
    const hit = findHitAt(mx, my);
    if (!hit) {
      selectCanonicalID(null);
      return;
    }
    if (hit.kind === 'region') {
      selectRegion(hit.regionId, { flyCamera: true, openInspector: false });
      return;
    }
    const cid = hit.canonicalId || hit.canonical_id;
    if (cid) {
      if (ev.shiftKey && app.reasoningRibbonVisible) {
        composeOperandIntoReasoning(createAtom('entity', { ids: [cid] }), 'union');
      } else if (ev.altKey && app.reasoningRibbonVisible) {
        composeOperandIntoReasoning(createAtom('entity', { ids: [cid] }), 'intersect');
      } else {

        selectCanonicalID(cid, { openInspector: false, showPopover: true, flyCamera: false, screenPos: { x: mx, y: my } });
      }
    }
  });

  addListener(canvas, 'wheel', (ev) => {
    ev.preventDefault();
    const factor = ev.deltaY < 0 ? 1.12 : (1 / 1.12);
    adjustZoom(factor);
  }, { passive: false });


  addListener(win, 'keydown', (ev) => {
    if (workspaceHandle && workspaceHost && !workspaceHost.hidden) return;
    if ((ev.metaKey || ev.ctrlKey) && ev.key.toLowerCase() === 'k') {
      ev.preventDefault();
      if (!modalBackdrop.hidden) closeModal();
      else openQuickJump();
      return;
    }
    if ((ev.metaKey || ev.ctrlKey) && ev.key.toLowerCase() === 'j') {
      ev.preventDefault();
      if (app.drawerOpen && app.drawerTab === 'amnion') closeDrawer();
      else openDrawer('amnion');
      return;
    }
    if (ev.key === 'Escape') {
      if (!modalBackdrop.hidden) closeModal();
      else if (app.appMenuOpen || !repoMenu.hidden) closePopovers();
      else if (app.objectPopoverOpen) hideObjectPopover();
      else if (app.drawerOpen) closeDrawer();
      else if (app.spacetime.active) closeSpacetime({ restoreCamera: true });
      return;
    }
    const tag = (ev.target && ev.target.tagName) || '';
    if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return;
    const lk = ev.key.toLowerCase();
    if (ev.key === '0') {
      if (app.ecosystem.active) exitEcosystemScale(app.selectedRepoId);
      else enterEcosystemScale();
    } else if (ev.shiftKey && (ev.key === '!' || ev.code === 'Digit1')) setMode('mesh');
    else if (ev.shiftKey && (ev.key === '@' || ev.code === 'Digit2')) setMode('voxel');
    else if (ev.shiftKey && (ev.key === '$' || ev.code === 'Digit4')) setMode('schematic');
    else if (ev.shiftKey && (ev.key === '%' || ev.code === 'Digit5')) setMode('structure');
    else if (ev.key === '1') toggleDimension('structure');
    else if (ev.key === '2') toggleDimension('flow');
    else if (ev.key === '3') toggleDimension('volume');
    else if (ev.key === '4') toggleDimension('governance');
    else if (ev.key === '5') toggleDimension('time');
    else if (lk === 'f') {
      if (app.viewerState.selectedCanonicalID && app.gpuEngine?.supported) app.gpuEngine.focusOnCanonicalId(app.viewerState.selectedCanonicalID);
      else resetCamera();
    } else if (lk === 'r') resetCamera();
    else if (lk === 'i') {
      if (ev.shiftKey) {
        const cid = app.viewerState.selectedCanonicalID;
        app.viewerState.isolatedCanonicalID = app.viewerState.isolatedCanonicalID ? null : cid;
        syncGpuSceneState();
      } else if (app.drawerOpen && app.drawerTab === 'inspect') {
        closeDrawer();
      } else {
        openDrawer('inspect');
      }
    } else if (lk === 'q') {
      app.reasoningRibbonVisible = !app.reasoningRibbonVisible;
      if (app.reasoningRibbonVisible && !app.savedInvestigationsLoaded) loadSavedInvestigations();
      renderReasoningRibbon();
    } else if (lk === 'l') setLassoMode();
    else if (lk === 'd') toggleDissect();
    else if (lk === 't') applyTheme(app.theme === 'dark' ? 'light' : 'dark');
    else if (lk === 'p') { app.projection = app.projection === 'perspective' ? 'orthographic' : 'perspective'; syncControlsUI(); syncGpuSceneState(); }
    else if (lk === 'x') { app.viewerState.xray = !app.viewerState.xray; syncControlsUI(); syncGpuSceneState(); }
    else if (lk === 'h') {
      if (app.spacetime.active) closeSpacetime({ restoreCamera: true });
      else {
        const ent = app.entityByID.get(app.viewerState.selectedCanonicalID);
        if (ent?.key?.kind === 'source_component') openSpacetimeForComponent(ent.key.id, { canonicalId: ent.canonical_id, openInspector: true });
      }
    } else if (ev.key === '+' || ev.key === '=') adjustZoom(1.25);
    else if (ev.key === '-') adjustZoom(1 / 1.25);
  });


  let resizeObserver = null;
  if (typeof win?.ResizeObserver === 'function') {
    resizeObserver = new win.ResizeObserver(() => scheduleResize());
    resizeObserver.observe(rootEl);
  }
  addListener(win, 'resize', () => scheduleResize());
  if (motionMql && typeof motionMql.addEventListener === 'function') {
    addListener(motionMql, 'change', (ev) => {
      if (!app.userReducedMotionOverride) applyReducedMotion(Boolean(ev.matches), { fromSystem: true });
    });
  }


  async function bootCurrentAdapter({ refitCamera = true } = {}) {
    if (unmounted) return;
    app.capabilities = normalizeCapabilities(activeAdapter);
    renderEnvironmentSection();
    updateReadouts();
    try {
      await Promise.all([loadHealth(), loadRepositories()]);
      if (unmounted) return;
      if (app.perspective === 'codebase') await loadCodebasePerspective({ refitCamera });
      else await loadGovernancePerspective({ refitCamera, preserveSelection: false });
      if (unmounted) return;
      if (app.ecosystem.active) await enterEcosystemScale();
      loadSavedInvestigations();
      await restoreFromUrlHash();
      await fetchSupervisoryReentry();
      subscribeAdapterEvents();
    } catch (err) {
      coverageText.textContent = `Observation error: ${err?.message || 'unavailable'}`;
    }
  }

  const workspaceActiveAtBoot = Boolean(workspacePrimary && workspaceHandle && workspaceHost && !workspaceHost.hidden);
  if (!workspaceActiveAtBoot) {
    initWebGL2Engine();
  }
  applyTheme(app.theme);
  applyReducedMotion(prefersReducedMotion, { fromSystem: true });
  if (!workspaceActiveAtBoot) {
    performResize();
    syncControlsUI();
    setMode(app.activeMode);
    if (opts.autoBoot) {
      bootCurrentAdapter({ refitCamera: true });
    }
  }


  function updateAdapterData(patch = {}) {
    if (unmounted || !patch || typeof patch !== 'object') return;
    if (Array.isArray(patch.hostMenuActions)) {
      opts.hostMenuActions = patch.hostMenuActions;
    }
    if ('estateSwitchers' in patch) {
      opts.estateSwitchers = Array.isArray(patch.estateSwitchers) ? patch.estateSwitchers : null;
    }
    if ('hostIdentity' in patch) {
      opts.hostIdentity = patch.hostIdentity && typeof patch.hostIdentity === 'object' ? patch.hostIdentity : null;
    }
    if ('buildInfo' in patch) {
      opts.buildInfo = patch.buildInfo && typeof patch.buildInfo === 'object' ? patch.buildInfo : null;
    }
    if ('onAddRepositories' in patch) {
      opts.onAddRepositories = typeof patch.onAddRepositories === 'function' ? patch.onAddRepositories : null;
    }
    if (patch.adapter) {
      activeAdapter = patch.adapter;
      app.capabilities = normalizeCapabilities(activeAdapter);
      if (workspaceHost && activeAdapter !== workspaceBoundAdapter) {
        const repoForWorkspace = typeof patch.selectedRepoId === 'string' ? patch.selectedRepoId : '';
        mountWorkspaceSurface(activeAdapter, repoForWorkspace, {
          initialView: typeof patch.initialView === 'string' ? patch.initialView : '',
        });
      }
    }
    if (workspaceHandle && typeof workspaceHandle.setHostMenuActions === 'function') {
      workspaceHandle.setHostMenuActions(getActiveHostMenuActions());
    }
    if (workspaceHandle && typeof workspaceHandle.setEstateSwitchers === 'function') {
      workspaceHandle.setEstateSwitchers(getActiveEstateSwitchers());
    }
    if (workspaceHandle && typeof workspaceHandle.setHostIdentity === 'function') {
      workspaceHandle.setHostIdentity(getActiveHostIdentity());
    }
    if (workspaceHandle && typeof workspaceHandle.setBuildInfo === 'function') {
      workspaceHandle.setBuildInfo(getActiveBuildInfo());
    }
    if (workspaceHandle && 'onAddRepositories' in patch && typeof workspaceHandle.setOnAddRepositories === 'function') {
      workspaceHandle.setOnAddRepositories(opts.onAddRepositories);
    }
    if (workspaceHandle && (patch.constellation || patch.ecosystem) && typeof workspaceHandle.updateConstellation === 'function') {
      workspaceHandle.updateConstellation(patch.constellation || patch.ecosystem);
    }
    if (workspaceHandle && patch.viewBeacon && typeof workspaceHandle.triggerViewUpdateBeacon === 'function') {
      workspaceHandle.triggerViewUpdateBeacon(patch.viewBeacon.viewKey, patch.viewBeacon.summary, patch.viewBeacon);
    }
    if (patch.health !== undefined) app.health = patch.health;
    if (Array.isArray(patch.repositories)) {
      app.repositories = patch.repositories;
      app.repositoriesLoaded = true;
      if (!app.selectedRepoId && app.repositories.length > 0) app.selectedRepoId = app.repositories[0].id;
      renderRepoMenu();
    }
    if (typeof patch.selectedRepoId === 'string') {
      app.selectedRepoId = patch.selectedRepoId;
    }
    if (patch.codebaseHistory !== undefined) {
      app.codebaseHistory = patch.codebaseHistory;
      syncCodebaseSlider();
    }
    if (patch.codebaseOverlay !== undefined) {
      app.codebaseOverlay = patch.codebaseOverlay;
    }
    if (patch.codebaseMesh) {
      app.codebaseMesh = patch.codebaseMesh;
      app.scene = codebaseMeshToScene(app.codebaseMesh, app.codebaseOverlay);
      rebuildSceneIndices();
      pushActiveSceneToGpu(Boolean(patch.refitCamera), { animateMorph: false });
    }
    if (patch.govScene) {
      app.govScene = patch.govScene;
      if (app.perspective === 'governance') {
        app.scene = patch.govScene;
        rebuildSceneIndices();
        pushActiveSceneToGpu(Boolean(patch.refitCamera), { animateMorph: false });
      } else if (app.gpuEngine && typeof app.gpuEngine.setDualGovernanceScene === 'function') {
        app.gpuEngine.setDualGovernanceScene(app.govScene);
      }
    }
    if (patch.quantitativeMetrics !== undefined) {
      app.quantitativeMetrics = patch.quantitativeMetrics;
      if (app.gpuEngine && typeof app.gpuEngine.setQuantitativeMetrics === 'function') {
        app.gpuEngine.setQuantitativeMetrics(app.quantitativeMetrics, app.analyticalField, app.metricsStratum);
      }
      renderStructuralDiffStrip();
    }
    if (patch.reentryData !== undefined) {
      app.reentryData = patch.reentryData;
      app.reentryPosture = patch.reentryData?.display_posture || deriveSupervisoryDisplayPosture(patch.reentryData);
    }
    if (patch.observationIntegrity !== undefined) {
      app.observationIntegrityInput = patch.observationIntegrity && typeof patch.observationIntegrity === 'object'
        ? { ...patch.observationIntegrity }
        : null;
    }
    recomputeObservationIntegrity();
    updateReadouts();
    syncControlsUI();
    if (app.activeMode === 'structure') renderStructureView();
    if (app.drawerOpen) renderDrawerContent();
    requestDraw();
  }

  function recomputeObservationIntegrity() {
    const ext = app.observationIntegrityInput || {};
    const sc = app.scene;
    const mesh = app.codebaseMesh;
    const hist = app.codebaseHistory;
    const observedHeadSha = ext.observedHeadSha
      || sc?.source?.observed_head_sha
      || mesh?.revision?.sha
      || hist?.pinned_head_sha
      || '';
    const lastProjectedRevisionSha = ext.lastProjectedRevisionSha !== undefined
      ? ext.lastProjectedRevisionSha
      : (sc?.source?.last_projected_revision_sha !== undefined
        ? sc.source.last_projected_revision_sha
        : (ext.publicationStatus === 'missing' || sc?.source?.publication_status === 'missing' ? '' : observedHeadSha));
    const selectedRevisionSha = ext.selectedRevisionSha
      || (app.codebaseRev && app.codebaseRev !== 'HEAD' ? app.codebaseRev : '')
      || (app.spacetime.active && app.spacetime.selectedIndex >= 0
        ? (app.spacetime.trajectory?.points?.[app.spacetime.selectedIndex]?.commit_sha || '')
        : '');
    const evidenceRefs = [
      ...(Array.isArray(ext.evidenceRefs) ? ext.evidenceRefs : []),
      ...(Array.isArray(app.spacetime?.trajectory?.evidence_refs) ? app.spacetime.trajectory.evidence_refs : []),
    ];
    app.observationIntegrity = reconcileObservationIntegrityState({
      observedHeadSha,
      lastProjectedRevisionSha,
      selectedRevisionSha,
      sourceWatermark: ext.sourceWatermark ?? (mesh?.revision?.sha || hist?.pinned_head_sha || ''),
      governanceWatermark: ext.governanceWatermark ?? (app.lastSseWatermark || app.govScene?.source?.watermark || ''),
      publicationStatus: ext.publicationStatus ?? sc?.source?.publication_status ?? (lastProjectedRevisionSha ? 'published' : 'missing'),
      transportStatus: ext.transportStatus ?? sc?.source?.transport_status ?? 'ok',
      transportErrorCode: ext.transportErrorCode ?? sc?.source?.transport_error_code ?? '',
      historyCompleteness: ext.historyCompleteness ?? (mesh?.anchor?.is_shallow || sc?.source?.coverage === 'partial' ? 'partial' : 'complete'),
      isShallow: Boolean(ext.isShallow || mesh?.anchor?.is_shallow),
      taskCount: ext.taskCount !== undefined ? ext.taskCount : (Array.isArray(app.govScene?.entities) ? app.govScene.entities.length : null),
      edgeCount: ext.edgeCount !== undefined ? ext.edgeCount : (Array.isArray(sc?.edges) ? sc.edges.length : null),
      pagination: ext.pagination ?? sc?.source?.pagination ?? null,
      evidenceRefs,
      representation: app.spacetime.active ? 'spacetime' : app.perspective,
    });
    return app.observationIntegrity;
  }

  async function quietRefresh() {
    if (unmounted || isFixtureMode()) return { refreshed: false, reason: 'inactive' };
    try {
      if (typeof activeAdapter.fetchGovernanceScene === 'function' && app.perspective === 'governance') {
        await loadGovernancePerspective({ refitCamera: false, preserveSelection: true });
      } else if (typeof activeAdapter.fetchCodebaseMesh === 'function') {
        const rev = app.codebaseRev || 'HEAD';
        await loadCodebaseMeshAtRev(rev, app.codebaseCompare, { refitCamera: false });
      } else if (typeof activeAdapter.refreshObservation === 'function') {
        const next = await activeAdapter.refreshObservation({ repoId: app.selectedRepoId, signal: dataAbort.signal });
        if (next && typeof next === 'object') updateAdapterData(next);
      }
      recomputeObservationIntegrity();
      updateReadouts();
      return { refreshed: true, integrity: app.observationIntegrity };
    } catch (err) {
      if (unmounted || err?.name === 'AbortError') return { refreshed: false, reason: 'aborted' };
      const status = err?.status === 401 || err?.status === 403 ? 'denied' : 'unavailable';
      app.observationIntegrityInput = {
        ...(app.observationIntegrityInput || {}),
        transportStatus: status,
        transportErrorCode: err?.code || (err?.status ? `http_${err.status}` : 'network_error'),
      };
      recomputeObservationIntegrity();
      updateReadouts();
      return { refreshed: false, reason: status, integrity: app.observationIntegrity };
    }
  }

  async function retryObservation() {
    if (unmounted) return { retried: false, reason: 'unmounted' };
    const integrity = app.observationIntegrity || recomputeObservationIntegrity();
    if (!integrity.retry_policy?.retryable) {
      return {
        retried: false,
        reason: integrity.retry_policy?.kind || 'not_retryable',
        integrity,
      };
    }
    const res = await quietRefresh();
    return { retried: true, ...res };
  }

  async function clearProtectedState({ nextAdapter = null, reason = 'sign_out' } = {}) {
    if (unmounted) return;
    if (app.quietRefreshTimer) {
      clearInterval(app.quietRefreshTimer);
      app.quietRefreshTimer = null;
    }
    app.observationIntegrityInput = null;
    app.observationIntegrity = null;

    if (workspaceHost) mountWorkspaceSurface(null, '');

    invalidateInvestigationReopen(reason);
    dataAbort.abort(reason);
    dataAbort = new AbortController();
    app.meshEpoch.invalidate();
    app.repoSwitchEpoch.invalidate();
    app.metricsEpoch.invalidate();
    app.spatialQueryEpoch.invalidate();
    app.reasoningEpoch.invalidate();


    if (typeof unsubscribeEvents === 'function') {
      try { unsubscribeEvents(); } catch (_) {}
      unsubscribeEvents = null;
    }
    stopPlayback();


    app.repositories = [];
    app.repositoriesLoaded = false;
    app.selectedRepoId = '';
    app.health = null;
    app.scene = null;
    app.govScene = null;
    app.codebaseHistory = null;
    app.codebaseMesh = null;
    app.codebaseOverlay = null;
    app.codebaseRev = 'HEAD';
    app.codebaseCompare = '';
    app.quantitativeMetrics = null;
    app.reentryData = null;
    app.reentryPosture = null;
    app.pinnedBaseline = null;
    app.previewData = null;
    app.componentHistoryCache.clear();
    app.componentDetailCache.clear();
    app.trajectoryCache.clear();
    app.govTrajectoryCache.clear();
    app.entityByID.clear();
    app.degreeMap.clear();
    app.neighborsByID.clear();
    app.markerMap.clear();
    app.savedInvestigations = [];
    app.savedInvestigationsLoaded = false;
    app.activeInvestigation = null;
    app.investigationVerification = null;
    app.comparativeExperiment = null;
    app.reasoningHistory = createReasoningHistory(null);
    app.reasoningResult = null;
    app.reasoningError = '';
    app.reasoningPendingOp = '';
    app.reasoningRibbonVisible = false;
    app.savedPopoverOpen = false;
    app.saveRowOpen = false;
    app.lassoActive = false;
    app.lassoDragging = false;
    app.lassoPoints = [];
    app.spatialQueryAnswer = null;
    app.spatialQueryActiveId = '';
    app.spatialQueryError = '';
    app.intentDraftObjective = '';
    app.intentComposerOpen = false;
    app.intentLastPacket = null;
    app.amnionCtxReplyText = '';
    app.amnionAttentionLevel = 0;
    app.backgroundLiveUpdatesCount = 0;
    app.lastSseWatermark = '';
    app.selectedRegionId = null;
    app.activeDetailCanonicalId = null;
    app.activeDetailData = null;
    app.selectedFilePath = null;
    app.selectedFile = null;
    app.selectedSymbolId = null;
    app.selectedSymbol = null;
    app.ecosystem = { active: false, loading: false, data: null };
    app.frontier = {
      activeView: 'pareto',
      loading: false,
      error: '',
      focusModule: '',
      selectedObjectives: [...DEFAULT_OBJECTIVES],
      designSpace: null,
      focusedCandidateIds: [],
      sensitivity: null,
      sensitivityLensOn: false,
      temporalDrift: null,
      temporalFromRev: '',
      temporalToRev: 'HEAD',
      surgical: null,
      counterfactual: null,
      counterfactualDraftEdges: [],
      counterfactualDraftModules: [],
      programAst: null,
      programResult: null,
      savedPrograms: [],
      fusion: null,
      splitController: new SplitLensController(),
      splitMode: SPLIT_MODES.OFF,
      splitRatio: SPLIT_DEFAULT_RATIO,
    };
    app.spacetime = {
      active: false, domain: 'codebase', loading: false, componentId: '', canonicalId: null,
      trajectory: null, scaleMode: 'ordinal', selectedIndex: -1, pinAIndex: -1, pinBIndex: -1, cloudUnavailable: null,
    };
    const keepReducedMotion = app.viewerState.reducedMotion;
    app.viewerState = createViewerState(null);
    app.viewerState.reducedMotion = keepReducedMotion;


    if (app.amnionPanel && typeof app.amnionPanel.unmount === 'function') {
      try { app.amnionPanel.unmount(); } catch (_) {}
    }
    app.amnionPanel = null;
    app.amnionCtxBar = null;
    app.amnionCapStrip = null;
    clearNode(paneInspect);
    clearNode(paneFrontier);
    clearNode(paneReentry);
    clearNode(paneAmnion);
    clearNode(rrSavedListEl);
    clearNode(repoMenu);
    clearNode(objectPopover);
    clearNode(structureBody);
    clearNode(modalBody);


    closePopovers();
    hideObjectPopover();
    closeDrawer();
    closeModal();
    app.timelineVisible = false;
    fixtureBanner.hidden = true;
    spacetimeBar.hidden = true;
    stCloudOverlay.hidden = true;
    structDiffStrip.hidden = true;
    commitWhisper.hidden = true;
    reasoningRibbon.hidden = true;
    stripProtectedUrlHash();


    if (app.gpuEngine && typeof app.gpuEngine.clearSceneData === 'function') {
      app.gpuEngine.clearSceneData();
    }


    if (nextAdapter) {
      activeAdapter = nextAdapter;
      app.capabilities = normalizeCapabilities(activeAdapter);
      if (workspaceHost) mountWorkspaceSurface(activeAdapter, '');
      syncControlsUI();
      await bootCurrentAdapter({ refitCamera: true });
    } else {
      updateReadouts();
      syncControlsUI();
      requestDraw();
    }
  }

  function setOptions(nextOpts = {}) {
    if (unmounted || !nextOpts || typeof nextOpts !== 'object') return;
    if ('syncUrlHash' in nextOpts) opts.syncUrlHash = Boolean(nextOpts.syncUrlHash);
    if ('reducedMotion' in nextOpts) applyReducedMotion(Boolean(nextOpts.reducedMotion));
    if ('quality' in nextOpts && QUALITY_PRESETS[nextOpts.quality]) {
      app.gpuQuality = nextOpts.quality;
      syncControlsUI();
      syncGpuSceneState();
    }
    if ('timelineVisible' in nextOpts) {
      app.timelineVisible = Boolean(nextOpts.timelineVisible);
      syncControlsUI();
    }
    if ('perspective' in nextOpts) setPerspective(nextOpts.perspective);
    if (Array.isArray(nextOpts.hostMenuActions)) {
      opts.hostMenuActions = nextOpts.hostMenuActions;
      renderEnvironmentSection();
      if (workspaceHandle && typeof workspaceHandle.setHostMenuActions === 'function') {
        workspaceHandle.setHostMenuActions(getActiveHostMenuActions());
      }
    }
    if ('estateSwitchers' in nextOpts) {
      opts.estateSwitchers = Array.isArray(nextOpts.estateSwitchers) ? nextOpts.estateSwitchers : null;
      if (workspaceHandle && typeof workspaceHandle.setEstateSwitchers === 'function') {
        workspaceHandle.setEstateSwitchers(getActiveEstateSwitchers());
      }
    }
    if ('hostIdentity' in nextOpts) {
      opts.hostIdentity = nextOpts.hostIdentity && typeof nextOpts.hostIdentity === 'object' ? nextOpts.hostIdentity : null;
      if (workspaceHandle && typeof workspaceHandle.setHostIdentity === 'function') {
        workspaceHandle.setHostIdentity(getActiveHostIdentity());
      }
    }
    if ('buildInfo' in nextOpts) {
      opts.buildInfo = nextOpts.buildInfo && typeof nextOpts.buildInfo === 'object' ? nextOpts.buildInfo : null;
      if (workspaceHandle && typeof workspaceHandle.setBuildInfo === 'function') {
        workspaceHandle.setBuildInfo(getActiveBuildInfo());
      }
    }
    if ('onAddRepositories' in nextOpts) {
      opts.onAddRepositories = typeof nextOpts.onAddRepositories === 'function' ? nextOpts.onAddRepositories : null;
      if (workspaceHandle && typeof workspaceHandle.setOnAddRepositories === 'function') {
        workspaceHandle.setOnAddRepositories(opts.onAddRepositories);
      }
    }
  }

  function setEstateSwitchers(next) {
    if (unmounted) return;
    opts.estateSwitchers = Array.isArray(next) ? next : null;
    if (workspaceHandle && typeof workspaceHandle.setEstateSwitchers === 'function') {
      workspaceHandle.setEstateSwitchers(getActiveEstateSwitchers());
    }
  }

  function setHostIdentity(next) {
    if (unmounted) return;
    opts.hostIdentity = next && typeof next === 'object' ? next : null;
    if (workspaceHandle && typeof workspaceHandle.setHostIdentity === 'function') {
      workspaceHandle.setHostIdentity(getActiveHostIdentity());
    }
  }

  function setBuildInfo(next) {
    if (unmounted) return;
    opts.buildInfo = next && typeof next === 'object' ? next : null;
    if (workspaceHandle && typeof workspaceHandle.setBuildInfo === 'function') {
      workspaceHandle.setBuildInfo(getActiveBuildInfo());
    }
  }

  function unmount() {
    if (unmounted) return;
    unmounted = true;
    invalidateInvestigationReopen('unmount');
    app.repoSwitchEpoch.invalidate();
    mountAbort.abort('unmount');
    dataAbort.abort('unmount');
    if (typeof unsubscribeEvents === 'function') {
      try { unsubscribeEvents(); } catch (_) {}
      unsubscribeEvents = null;
    }
    stopPlayback();
    if (app.quietRefreshTimer) { clearInterval(app.quietRefreshTimer); app.quietRefreshTimer = null; }
    if (app.receding.timer) { clearTimeout(app.receding.timer); app.receding.timer = null; }
    if (resizeRafId && typeof win?.cancelAnimationFrame === 'function') { win.cancelAnimationFrame(resizeRafId); resizeRafId = 0; }
    if (drawRafId && typeof win?.cancelAnimationFrame === 'function') { win.cancelAnimationFrame(drawRafId); drawRafId = 0; }
    if (resizeObserver) { try { resizeObserver.disconnect(); } catch (_) {} resizeObserver = null; }
    if (app.amnionPanel && typeof app.amnionPanel.unmount === 'function') {
      try { app.amnionPanel.unmount(); } catch (_) {}
      app.amnionPanel = null;
    }
    if (app.gpuEngine) {
      app.gpuEngine.dispose();
      app.gpuEngine = null;
    }
    if (workspaceHandle) {
      try { workspaceHandle.destroy(); } catch (_) {}
      workspaceHandle = null;
    }
    clearNode(rootEl);
  }

  function getStateSnapshot() {
    const openSurfaces = [];
    if (app.appMenuOpen) openSurfaces.push('app_menu');
    if (!repoMenu.hidden) openSurfaces.push('repo_menu');
    if (app.objectPopoverOpen) openSurfaces.push('object_popover');
    if (app.timelineVisible) openSurfaces.push('timeline');
    if (app.reasoningRibbonVisible) openSurfaces.push('reasoning_ribbon');
    if (app.drawerOpen) openSurfaces.push(`drawer:${app.drawerTab}`);
    if (!modalBackdrop.hidden) openSurfaces.push('modal');
    if (app.spacetime.active) openSurfaces.push('spacetime');
    return {
      version: app.version,
      surface: app.capabilities.surface,
      observationMode: currentObservationMode(),
      isFixture: isFixtureMode(),
      canvasMountCount,
      glContextCreationCount: app.gpuEngine?.getEngineContract?.().glContextCreationCount ?? 0,
      selectedRepoId: app.selectedRepoId,
      repositoryCount: app.repositories.length,
      perspective: app.perspective,
      theme: app.theme,
      quality: app.gpuQuality,
      mode: app.activeMode,
      dimensions: { ...app.dimensions },
      selectedCanonicalId: app.viewerState.selectedCanonicalID,
      isolatedCanonicalId: app.viewerState.isolatedCanonicalID,
      drawerOpen: app.drawerOpen,
      drawerTab: app.drawerTab,
      objectPopoverOpen: app.objectPopoverOpen,
      timelineVisible: app.timelineVisible,
      reasoningRibbonVisible: app.reasoningRibbonVisible,
      appMenuOpen: app.appMenuOpen,
      openSurfaces,
      hasProtectedData: Boolean(app.scene && app.capabilities.surface !== 'signed_out_preview'),
      entityCount: app.scene?.entities?.length || 0,
      edgeCount: app.scene?.edges?.length || 0,
      savedInvestigationsCount: app.savedInvestigations.length,
      intentDraftObjective: app.intentDraftObjective,
      codebaseRev: app.codebaseRev,
      observationIntegrity: app.observationIntegrity,
    };
  }

  const diagnostics = {
    get version() { return app.version; },
    get canvasMountCount() { return canvasMountCount; },
    get glContextCreationCount() { return app.gpuEngine?.getEngineContract?.().glContextCreationCount ?? 0; },
    get engineContract() { return app.gpuEngine?.getEngineContract?.() || SUPERSTRUCTURE_ENGINE_CONTRACT; },
    get backend() { return currentGpuBackendId(); },
    get glRenderer() { return app.gpuEngine?.glRenderer || 'unavailable'; },
    get webgl2Active() { return isWebGL2Mode(); },
    get surface() { return app.capabilities.surface; },
    get observationMode() { return currentObservationMode(); },
    get isFixture() { return isFixtureMode(); },
    get perspective() { return app.perspective; },
    get theme() { return app.theme; },
    get quality() { return app.gpuQuality; },
    get mode() { return app.activeMode; },
    get entityCount() { return app.scene?.entities?.length || 0; },
    get edgeCount() { return app.scene?.edges?.length || 0; },
    get selectedCanonicalId() { return app.viewerState.selectedCanonicalID; },
    get presentationContractVersion() { return PRESENTATION_CONTRACT_VERSION; },
    get workspacePrimary() { return Boolean(workspaceHandle); },
    get workspaceVisible() { return Boolean(workspaceHandle && workspaceHost && !workspaceHost.hidden); },
    getStateSnapshot,
    getRuntimeCapabilities() { return computeRuntimeCapabilities(); },
    getCamera() { return app.gpuEngine ? { ...app.gpuEngine.cam, target: [...app.gpuEngine.cam.target] } : { ...app.cam }; },
    setCamera(cfg) {
      if (app.gpuEngine) {
        app.gpuEngine.setCameraImmediate(cfg);
        if (cfg?.projection) { app.projection = cfg.projection; syncControlsUI(); }
        app.gpuEngine.renderFrame();
      }
    },
    getVisibleChromeIds() {
      const ids = [];
      for (const node of [glCanvas, canvas, repoBtn, quickJumpBtn, fixtureBanner, amnionBtn, appMenuBtn, appMenuPopover, repoMenu, objectPopover, timelineBar, reasoningRibbon, spacetimeBar, structDiffStrip, drawerEl, modalBackdrop, structureView]) {
        if (!node.hidden) ids.push(node.id);
      }
      return ids;
    },
    getLabelOverlapCount() {
      const rects = app.lastLabelRects || [];
      let overlaps = 0;
      for (let i = 0; i < rects.length; i++) {
        for (let j = i + 1; j < rects.length; j++) {
          if (rectsOverlap(rects[i], rects[j], 0)) overlaps += 1;
        }
      }
      return { labelCount: rects.length, overlaps };
    },
    toggleAppMenu(open) {
      app.appMenuOpen = open !== undefined ? Boolean(open) : !app.appMenuOpen;
      syncControlsUI();
    },
    toggleTimeline(open) {
      app.timelineVisible = open !== undefined ? Boolean(open) : !app.timelineVisible;
      syncControlsUI();
    },
    openReasoningRibbon(on = true) {
      app.reasoningRibbonVisible = Boolean(on);
      renderReasoningRibbon();
      return app.reasoningRibbonVisible;
    },
    setReasoningExpr(expr, o) { return applyReasoningExpr(expr, o || {}); },
    reopenInvestigation(id) { return reopenSavedInvestigation(id); },
    getRibbonStatus() { return app.rrStatusText; },
    clearReasoning(o) { clearReasoning(o || {}); },
    selectEntity(cid, o) { selectCanonicalID(cid, o || { openInspector: false, showPopover: true }); },
    openDrawer(tab) { openDrawer(tab); },
    closeDrawer() { closeDrawer(); },
    setTheme(t) { applyTheme(t); },
    setPerspective(p) { return setPerspective(p); },
    setDimension(name, on) { return toggleDimension(name, on); },
    setAnalyticalField(f) { return applyAnalyticalField(f); },
    setMetricsStratum(s) { return applyMetricsStratum(s); },
    runSpatialQuery(qId, o) { return runSpatialInterrogation(qId, o || {}); },
    simulateBackgroundLiveRefreshForTest(wm) { return handleLiveBackgroundWatermark(wm || ('sim-' + Date.now())); },
    getSpatialContextEnvelope() {
      return buildSpatialContextEnvelope({
        repoScope: app.scene?.source?.repo_scope || app.selectedRepoId || 'default',
        perspective: app.perspective,
        rev: app.codebaseMesh?.revision?.sha || app.codebaseRev,
        compareRev: app.codebaseCompare,
        stratum: app.metricsStratum,
        analyticalField: app.analyticalField,
        selectedCanonicalId: app.viewerState.selectedCanonicalID,
        selectedRegionId: app.selectedRegionId,
        sliceAxis: app.sliceAxis,
        slicePos: app.slicePos,
        camera: app.gpuEngine?.cam || {},
      });
    },
    executeSpatialQuery(req) {
      return executeSpatialQuery({
        repoScope: app.scene?.source?.repo_scope || app.selectedRepoId || 'default',
        perspective: app.perspective,
        rev: app.codebaseMesh?.revision?.sha || app.codebaseRev,
        compareRev: app.codebaseCompare,
        stratum: app.metricsStratum,
        analyticalField: app.analyticalField,
        selectedCanonicalId: app.viewerState.selectedCanonicalID,
        selectedRegionId: app.selectedRegionId,
        sliceAxis: app.sliceAxis,
        slicePos: app.slicePos,
        camera: app.gpuEngine?.cam || {},
        entities: app.scene?.entities || [],
        edges: app.scene?.edges || [],
        regions: app.gpuEngine?.topology?.regions || [],
        positions: app.gpuEngine?._renderPosMap || new Map(),
        metrics: app.quantitativeMetrics,
      }, req || {});
    },
    getReasoningState() {
      return {
        ribbonVisible: Boolean(!reasoningRibbon.hidden),
        lassoActive: Boolean(app.lassoActive),
        pendingOp: app.reasoningPendingOp,
        expr: app.reasoningHistory?.present || null,
        formula: app.reasoningHistory?.present ? formatExprFormula(app.reasoningHistory.present) : '',
        result: app.reasoningResult,
        activeInvestigation: app.activeInvestigation,
        investigationVerification: app.investigationVerification,
        savedInvestigationsCount: app.savedInvestigations.length,
      };
    },
    getFrontierState() {
      return {
        activeView: app.frontier.activeView,
        focusModule: app.frontier.focusModule,
        selectedObjectives: [...app.frontier.selectedObjectives],
        designSpace: app.frontier.designSpace,
        sensitivityLensOn: app.frontier.sensitivityLensOn,
        sensitivity: app.frontier.sensitivity,
        temporalDrift: app.frontier.temporalDrift,
        surgical: app.frontier.surgical,
        counterfactual: app.frontier.counterfactual,
        programAst: app.frontier.programAst,
        programResult: app.frontier.programResult,
        fusion: app.frontier.fusion,
        splitMode: app.frontier.splitMode,
        splitRatio: app.frontier.splitRatio,
        nonOptimalityDisclosure: PARETO_NON_OPTIMALITY_STATEMENT,
        gpuFrontier: app.gpuEngine?.getFrontierDiagnostics?.() || null,
      };
    },
    openFrontier(view, o) { return openFrontierView(view, o || {}); },
    runDesignSpace(o) { return runDesignSpace(o || {}); },
    toggleSensitivityLens(v) { return toggleSensitivityLens(v); },
    runTemporalDrift(o) { return runTemporalDrift(o || {}); },
    runSurgicalCutSet(o) { return runSurgicalCutSet(o || {}); },
    runCounterfactual(p) { return runCounterfactual(p); },
    clearCounterfactual() { return clearCounterfactual(); },
    runProgram(p) { return runProgram(p); },
    runFusion() { return runCrossRepoFusion(); },
    setSplitComparison(cfg) { return applySplitComparison(cfg || {}); },
    getAmnionFrontierContext() { return buildFrontierAmnionContextPayload(); },
    validateConformance(extra = {}) {
      return validateSuperstructureConformance({
        version: app.version,
        engineContract: this.engineContract,
        mountSuperstructure,
        handle: publicHandle,
        ...extra,
      });
    },
  };

  const publicHandle = {
    updateAdapterData,
    setRepository: switchRepository,
    setTheme: applyTheme,
    setOptions,
    setEstateSwitchers,
    setHostIdentity,
    setBuildInfo,
    clearProtectedState,
    quietRefresh,
    retryObservation,
    resize: performResize,
    unmount,
    getStateSnapshot,
    diagnostics,
    get workspace() { return workspaceHandle; },
  };

  return publicHandle;
}
