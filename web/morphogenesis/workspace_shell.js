import {
  WorkspaceStore,
  SliceEngine,
  REPRESENTATIONS,
  SCALAR_FIELDS,
  DEFAULT_VIEW_FILTERS,
  normalizeLabelMode,
  SDLC_OVERLAY_DEFS,
  ROLE_PERSPECTIVES,
  ROLE_PERSPECTIVE_BY_ID,
  SAVED_PERSPECTIVE_PRESETS,
  INTENT_INTAKE_PROVIDERS,
  buildPipelineIntentRecords,
  serializePerspectivePermalink,
  deserializePerspectivePermalink,
  searchWorkspaceUniverse,
  parseInquisitionQuery,
  stripCanonicalPrefix,
  COMPLIANCE_VERDICT_STATES,
  detectClientPlaintextSecret,
  PARTNER_ALLOWED_SLICES,
  isFormalProofDischarged,
  CONTROL_PLANE_DOMAINS,
  CONTROL_PLANE_ROLES,
  createSyntheticEvidenceChangeFixture,
  createTrajectoryReplayController,
  KNOWLEDGE_INSPECTION_INTERACTION_LIMITS,
  projectDecisionKnowledgeInspection,
  drillDownFleetOutcome,
  createGlidingPillController,
  installAffectiveSurfaceDelegation,
  triggerSpringReveal,
  createMachinedCopyBar,
  copyTextWithFallback,
} from './workspace_substrate.js';
import {
  executeAmnionDirective,
  followHistoricalAmnionCitation,
  getSuggestedDirectives,
  submitDecapodTodoFromAmnion,
  buildFleetInitiativeDraft,
  queueEvidenceFindingAsTask,
  buildPostmortemTodoDrafts,
  buildScorecardRemediationDrafts,
  buildSandboxRemediationDrafts,
  buildFormalCounterexampleTodoDrafts,
  createAmnionFocusReturnController,
} from './workspace_amnion.js';
import { mountMesh3DView, SPATIAL_MESH_REPRESENTATIONS, getCameraPresetsForView } from './workspace_mesh3d.js';
import { mountPlanarView } from './workspace_planar.js';
import {
  WORKSTATION_PERF_SCHEMA,
  WORKSTATION_PERF_BUDGETS,
  createWorkstationPerfMonitor,
  createVisibilityRenderScheduler,
} from './workstation_perf.js';
import {
  WORKSTATION_LAYOUT_SCHEMA,
  WORKSTATION_SURFACE_KINDS,
  createComposableWorkspaceController,
} from './workstation_shell.js';
import {
  COMMAND_SYSTEM_SCHEMA,
  COMMAND_MODES,
  generateTargetHintLabels,
  buildDisambiguatedTargetHints,
  createModalCommandSystem,
} from './workstation_commands.js';
import {
  TERMINAL_SURFACE_SCHEMA,
  TERMINAL_EMULATOR_ENGINE,
  createTerminalSurfaceController,
} from './terminal_surface.js';
import {
  BROWSER_SURFACE_SCHEMA,
  classifyBrowserNavigationUrl,
  createIsolatedBrowserController,
} from './browser_surface.js';

export {
  WORKSTATION_PERF_SCHEMA,
  WORKSTATION_PERF_BUDGETS,
  createWorkstationPerfMonitor,
  createVisibilityRenderScheduler,
  WORKSTATION_LAYOUT_SCHEMA,
  WORKSTATION_SURFACE_KINDS,
  createComposableWorkspaceController,
  COMMAND_SYSTEM_SCHEMA,
  COMMAND_MODES,
  generateTargetHintLabels,
  buildDisambiguatedTargetHints,
  createModalCommandSystem,
  TERMINAL_SURFACE_SCHEMA,
  TERMINAL_EMULATOR_ENGINE,
  createTerminalSurfaceController,
  BROWSER_SURFACE_SCHEMA,
  classifyBrowserNavigationUrl,
  createIsolatedBrowserController,
};

const SPATIAL_REPR_SET = new Set(SPATIAL_MESH_REPRESENTATIONS);

export const WORKSPACE_SHELL_CONTRACT = Object.freeze({
  contract_id: 'darkmatter.workspace.shell.v1',
  version: '5.0.0',
  mount: 'mountWorkspace({ rootEl, adapter, initialRepoId, theme })',
  required_adapter_methods: Object.freeze(['fetchRepositories', 'fetchCodebaseMesh']),
  optional_adapter_methods: Object.freeze([
    'fetchCodebaseHistory',
    'fetchCodebaseOverlay',
    'fetchCodebaseMetrics',
    'fetchEpochIndex',
    'fetchEpochDetail',
    'fetchFileSource',
    'fetchCommitDiff',
    'fetchFileSymbols',
    'fetchGovernanceScene',
    'fetchLiveActivity',
    'fetchWorkspaceExplorer',
    'fetchSupervisoryReentry',
    'fetchGovernanceTrajectory',
    'fetchSDLCStatus',
    'fetchSDLCObservation',
    'fetchSDLCComponentDetail',
    'fetchInfraSummary',
    'fetchInfraCBOM',
    'fetchSecretsStatus',
    'fetchSDLCConnectors',
    'fetchDeliveryPolicy',
    'fetchDeliveryAdapters',
    'fetchDeliveryReceipts',
    'fetchDiscoveryIllumination',
    'fetchPRWorkbench',
    'fetchFleetConstellation',
    'fetchConvergenceMatrix',
    'fetchFleetBlastRadius',
    'fetchSecurityLens',
    'fetchInquisitionCockpit',
    'fetchSteeringOverview',
    'fetchIdentityCockpit',
    'fetchWarRoomSessions',
    'fetchWarRoomSession',
    'createWarRoomSession',
    'postWarRoomEvent',
    'fetchScorecardsOverview',
    'fetchScorecardsBriefing',
    'fetchMarketplaceCatalog',
    'fetchMarketplaceWizard',
    'fetchSandboxOverview',
    'runSandboxSimulation',
    'fetchDiligenceRoom',
    'fetchDiligenceAirGap',
    'fetchDiligencePartnerView',
    'fetchFormalStrata',
    'fetchFormalPQGraph',
    'fetchFormalOutcomes',
    'fetchControlPlaneManifest',
    'fetchControlPlaneDomain',
    'fetchControlPlaneAgentConfig',
    'postControlPlaneDomainAction',
    'validatePerspectivePermalink',
    'refreshSDLCExtension',
    'runCounterfactual',
    'evaluateCounterfactual',
    'listInvestigations',
    'saveInvestigation',
    'deleteInvestigation',
    'askAmnion',
    'listDecapodTodos',
    'createDecapodTodo',
    'fetchCloudStatus',
    'startCloudLogin',
    'openCloudBillingPortal',
    'initCloudBackend',
    'fetchSharedAccessStatus',
    'requestContributorAccess',
    'openSeatManagement',
  ]),
});

const DARKMATTER_PRO_BASE_URL = ['https:', '', 'decapodlabs.ai', 'darkmatter', ''].join('/');
const DARKMATTER_PRO_PRICING_URL = ['https:', '', 'decapodlabs.ai', 'pricing', ''].join('/');
const DARKMATTER_PRO_PROCUREMENT_URL = ['https:', '', 'decapodlabs.ai', 'trust', '#procurement'].join('/');
const DARKMATTER_REPO_SLUG_RE = /^[A-Za-z0-9_.-]{1,100}\/[A-Za-z0-9_.-]{1,100}$/;

export const DARKMATTER_PRO_PURCHASE_CONTRACT_VERSION = 'darkmatter_pro';
export const DARKMATTER_PRO_INTENT_STORAGE_KEY = 'darkmatter.pro.purchase_intent.v1';
export const DARKMATTER_PRO_NO_DUPLICATE_CHARGE_NOTICE =
  'Your Darkmatter Pro payment is already confirmed. Resuming activation will not charge you twice.';
export const DARKMATTER_PRO_ESTIMATE_DISCLOSURE =
  'Estimate before applicable tax · Final confirmed price and renewal terms shown before Stripe Checkout';
export const DARKMATTER_PRO_PRICING = Object.freeze({
  contributorMonthlyCents: 5000,
  contributorAnnualCents: 55200,
  observerMonthlyCents: 2000,
  observerAnnualCents: 22080,
  annualSavingsPct: 8,
});

export const DARKMATTER_PRO_ACTIVATION_STAGES = Object.freeze([
  Object.freeze({ id: 'purchase', index: 0, label: 'Purchase' }),
  Object.freeze({ id: 'settlement_verified', index: 1, label: 'Settlement verified' }),
  Object.freeze({ id: 'organization_provisioned', index: 2, label: 'Organization provisioned' }),
  Object.freeze({ id: 'repository_authorized', index: 3, label: 'Repository authorized' }),
  Object.freeze({ id: 'seats_assigned', index: 4, label: 'Seats assigned' }),
  Object.freeze({ id: 'workspace_connected', index: 5, label: 'Workspace connected' }),
  Object.freeze({ id: 'first_shared_evidence_verified', index: 6, label: 'First shared evidence verified' }),
]);

const DARKMATTER_PRO_STAGE_INDEX = new Map(
  DARKMATTER_PRO_ACTIVATION_STAGES.map((stage) => [stage.id, stage.index])
);

export function isAllowedDarkmatterExternalUrl(rawUrl) {
  const trimmed = String(rawUrl || '').trim();
  if (!trimmed) return false;
  let parsed;
  try {
    parsed = new URL(trimmed);
  } catch (_) {
    return false;
  }
  if (parsed.protocol !== 'https:' || parsed.username || parsed.password) {
    return false;
  }
  const host = parsed.hostname.toLowerCase();
  return (
    host === 'decapodlabs.ai' ||
    host.endsWith('.decapodlabs.ai') ||
    host === 'checkout.stripe.com' ||
    host === 'billing.stripe.com'
  );
}

export function isValidDarkmatterRepoSlug(raw) {
  const s = String(raw || '').trim();
  if (!DARKMATTER_REPO_SLUG_RE.test(s)) return false;
  const parts = s.split('/');
  if (parts.length !== 2) return false;
  return parts.every((p) => p && p !== '.' && p !== '..' && !p.includes('..') && !p.startsWith('-'));
}

export function validateDarkmatterProSeatPlan({
  repository = '',
  repo = '',
  seats,
  contributors,
  observers = 0,
  billing,
  cadence,
  repos = 1,
} = {}) {
  const repoSlug = String(repository || repo || '').trim();
  const cNum = Number(seats !== undefined ? seats : (contributors !== undefined ? contributors : 1));
  const oNum = Number(observers);
  const rNum = Number(repos);
  const rawBilling = String(billing !== undefined ? billing : (cadence !== undefined ? cadence : 'month')).toLowerCase().trim();
  const normBilling = rawBilling === 'year' ? 'year' : 'month';
  if (!Number.isInteger(cNum) || cNum < 1) {
    const safeSeats = Number.isFinite(cNum) ? Math.trunc(cNum) : 0;
    const safeObs = Number.isInteger(oNum) && oNum >= 0 ? oNum : 0;
    const safeRepos = Number.isInteger(rNum) && rNum >= 1 ? rNum : 1;
    return {
      valid: false,
      purchaseContract: DARKMATTER_PRO_PURCHASE_CONTRACT_VERSION,
      source: 'desktop',
      repository: repoSlug,
      repos: safeRepos,
      seats: safeSeats,
      contributors: safeSeats,
      observers: safeObs,
      billing: normBilling,
      cadence: normBilling,
      error: 'At least 1 Contributor seat is required to purchase Darkmatter Pro.',
    };
  }
  if (!Number.isInteger(oNum) || oNum < 0) {
    const safeRepos = Number.isInteger(rNum) && rNum >= 1 ? rNum : 1;
    return {
      valid: false,
      purchaseContract: DARKMATTER_PRO_PURCHASE_CONTRACT_VERSION,
      source: 'desktop',
      repository: repoSlug,
      repos: safeRepos,
      seats: cNum,
      contributors: cNum,
      observers: 0,
      billing: normBilling,
      cadence: normBilling,
      error: 'Observer seats must be 0 or more.',
    };
  }
  if (!Number.isInteger(rNum) || rNum < 1) {
    return {
      valid: false,
      purchaseContract: DARKMATTER_PRO_PURCHASE_CONTRACT_VERSION,
      source: 'desktop',
      repository: repoSlug,
      repos: Number.isFinite(rNum) ? Math.trunc(rNum) : 0,
      seats: cNum,
      contributors: cNum,
      observers: oNum,
      billing: normBilling,
      cadence: normBilling,
      error: 'At least 1 shared repository is required to purchase Darkmatter Pro.',
    };
  }
  if (repoSlug && !isValidDarkmatterRepoSlug(repoSlug)) {
    return {
      valid: false,
      purchaseContract: DARKMATTER_PRO_PURCHASE_CONTRACT_VERSION,
      source: 'desktop',
      repository: repoSlug,
      repos: rNum,
      seats: cNum,
      contributors: cNum,
      observers: oNum,
      billing: normBilling,
      cadence: normBilling,
      error: 'Repository must be a valid GitHub owner/repo slug.',
    };
  }
  return {
    valid: true,
    purchaseContract: DARKMATTER_PRO_PURCHASE_CONTRACT_VERSION,
    source: 'desktop',
    repository: repoSlug,
    repos: rNum,
    seats: cNum,
    contributors: cNum,
    observers: oNum,
    billing: normBilling,
    cadence: normBilling,
    error: '',
  };
}

function formatDarkmatterUsdFromCents(cents) {
  const safe = Number.isFinite(cents) ? Math.max(0, Math.round(cents)) : 0;
  const dollars = safe / 100;
  if (safe % 100 === 0) {
    return `$${dollars.toLocaleString('en-US')}`;
  }
  return `$${dollars.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
}

export function calculateDarkmatterProEstimate({
  seats,
  contributors,
  observers = 0,
  billing,
  cadence,
  repos = 1,
} = {}) {
  const plan = validateDarkmatterProSeatPlan({
    seats,
    contributors,
    observers,
    billing,
    cadence,
    repos,
  });
  if (!plan.valid) {
    return {
      valid: false,
      error: plan.error,
      billing: plan.billing,
      seats: plan.seats,
      contributors: plan.seats,
      observers: plan.observers,
      repos: plan.repos,
      subtotalCents: 0,
      monthlyTotalCents: 0,
      annualTotalCents: 0,
      annualSavingsCents: 0,
      annualSavingsPct: DARKMATTER_PRO_PRICING.annualSavingsPct,
      formattedSubtotal: '',
      formattedSavings: '',
      breakdownText: '',
      savingsText: '',
      disclosure: DARKMATTER_PRO_ESTIMATE_DISCLOSURE,
    };
  }
  const monthlyPerRepoCents =
    plan.seats * DARKMATTER_PRO_PRICING.contributorMonthlyCents +
    plan.observers * DARKMATTER_PRO_PRICING.observerMonthlyCents;
  const annualPerRepoCents =
    plan.seats * DARKMATTER_PRO_PRICING.contributorAnnualCents +
    plan.observers * DARKMATTER_PRO_PRICING.observerAnnualCents;
  const monthlyTotalCents = monthlyPerRepoCents * plan.repos;
  const annualTotalCents = annualPerRepoCents * plan.repos;
  const annualSavingsCents = monthlyTotalCents * 12 - annualTotalCents;
  const isAnnual = plan.billing === 'year';
  const subtotalCents = isAnnual ? annualTotalCents : monthlyTotalCents;
  const suffix = isAnnual ? '/yr' : '/mo';
  const formattedSubtotal = `${formatDarkmatterUsdFromCents(subtotalCents)}${suffix}`;
  const formattedSavings = `${formatDarkmatterUsdFromCents(annualSavingsCents)}/yr`;

  const parts = [
    `${plan.seats} Contributor${plan.seats === 1 ? '' : 's'} \u00d7 ${isAnnual ? '$552/yr' : '$50/mo'}`,
  ];
  if (plan.observers > 0) {
    parts.push(`${plan.observers} Observer${plan.observers === 1 ? '' : 's'} \u00d7 ${isAnnual ? '$220.80/yr' : '$20/mo'}`);
  }
  let breakdownText = parts.join(' · ');
  if (plan.repos > 1) {
    breakdownText += ` \u00d7 ${plan.repos} shared repos`;
  }
  breakdownText += ' · $0 per agent';

  const savingsText = isAnnual
    ? `Includes ${DARKMATTER_PRO_PRICING.annualSavingsPct}% annual savings (save ${formattedSavings} vs monthly).`
    : `Switch to annual billing to save ${DARKMATTER_PRO_PRICING.annualSavingsPct}% (${formattedSavings}).`;

  return {
    valid: true,
    error: '',
    billing: plan.billing,
    seats: plan.seats,
    contributors: plan.seats,
    observers: plan.observers,
    repos: plan.repos,
    subtotalCents,
    monthlyTotalCents,
    annualTotalCents,
    annualSavingsCents,
    annualSavingsPct: DARKMATTER_PRO_PRICING.annualSavingsPct,
    formattedSubtotal,
    formattedSavings,
    breakdownText,
    savingsText,
    disclosure: DARKMATTER_PRO_ESTIMATE_DISCLOSURE,
  };
}

export function buildDarkmatterProCheckoutUrl({
  repository = '',
  repo = '',
  seats,
  contributors,
  observers = 0,
  billing,
  cadence,
  repos = 1,
  baseUrl = DARKMATTER_PRO_BASE_URL,
} = {}) {
  const plan = validateDarkmatterProSeatPlan({
    repository,
    repo,
    seats,
    contributors,
    observers,
    billing,
    cadence,
    repos,
  });
  if (!plan.valid) return '';
  const safeBase = isAllowedDarkmatterExternalUrl(baseUrl) ? baseUrl : DARKMATTER_PRO_BASE_URL;
  const u = new URL(safeBase);
  if (u.hostname.toLowerCase() !== 'decapodlabs.ai' && !u.hostname.toLowerCase().endsWith('.decapodlabs.ai')) {
    return '';
  }
  u.searchParams.set('intent', 'onboard');
  u.searchParams.set('purchase_contract', DARKMATTER_PRO_PURCHASE_CONTRACT_VERSION);
  u.searchParams.set('seats', String(plan.seats));
  u.searchParams.set('observers', String(plan.observers));
  u.searchParams.set('billing', plan.billing);
  if (plan.repos > 1) {
    u.searchParams.set('repos', String(plan.repos));
  }
  u.searchParams.set('source', 'desktop');
  if (plan.repository) {
    u.searchParams.set('repo', plan.repository);
  }
  return u.toString();
}

export function shouldShowLocalProDiscovery({
  surface = 'local_desktop',
  repoBackend = 'local',
  verifiedEnrolled = false,
  airGapEnforced = false,
  dismissed = false,
  verifiedRole = '',
  promotionalSuppressed = false,
  priorPurchaser = false,
} = {}) {
  if (surface !== 'local_desktop') return false;
  if (airGapEnforced || dismissed || verifiedEnrolled || promotionalSuppressed || priorPurchaser) return false;
  const role = String(verifiedRole || '').toLowerCase().trim();
  if (role === 'observer') return false;
  const backend = String(repoBackend || 'local').toLowerCase().trim();
  return backend !== 'darkmatter' && backend !== 'cloud' && backend !== 'dactyl';
}

export function evaluateLocalTeamSharingBanner({
  surface = 'local_desktop',
  repoBackend = 'local',
  verifiedEnrolled = false,
  accessState = null,
  dismissed = false,
  loading = false,
  hasHandler = false,
} = {}) {
  const st = accessState || createSharedAccessControllerState();
  const backend = String(repoBackend || 'local').toLowerCase().trim();
  const isSharedBackend = backend === 'darkmatter' || backend === 'cloud' || backend === 'dactyl';
  const isSharedSource = st.source === 'shared' || st.source === 'darkmatter' || st.source === 'cloud' || st.source === 'hosted_web';
  const observerBanner = evaluateObserverBanner(st);
  const isVerifiedObserver = observerBanner.visible || (st.roleVerified && String(st.role || '').toLowerCase() === 'observer');

  let suppressedReason = '';
  if (surface !== 'local_desktop') suppressedReason = 'non_local_surface';
  else if (!hasHandler) suppressedReason = 'no_handler';
  else if (loading) suppressedReason = 'loading';
  else if (isVerifiedObserver) suppressedReason = 'observer_banner_active';
  else if (isSharedSource || isSharedBackend || verifiedEnrolled) suppressedReason = 'shared_workspace';
  else if (dismissed) suppressedReason = 'dismissed';

  const isShared = isSharedSource || isSharedBackend || Boolean(verifiedEnrolled);
  return Object.freeze({
    visible: suppressedReason === '',
    workspaceSource: isShared ? 'shared' : 'local',
    sourceLabel: isShared ? 'Shared workspace' : 'Local checkout · Not shared',
    text: isShared ? '' : 'Tasks, decisions, history, and proofs stay on this machine.',
    actionLabel: 'Share with team',
    suppressedReason,
  });
}

export function createDarkmatterProControllerState({ airGapEnforced = false } = {}) {
  return {
    checked: false,
    healthChecked: Boolean(airGapEnforced),
    loading: false,
    activating: false,
    authenticated: false,
    account: '',
    repoBackend: 'local',
    repoBackendIsCloud: false,
    detectedRepo: '',
    enrolledRepos: [],
    detectedRepoEnrolled: false,
    selectedRepo: '',
    contributors: 1,
    observers: 0,
    cadence: 'month',
    repos: 1,
    notice: '',
    error: '',
    airGapBlocked: Boolean(airGapEnforced),
    awaitingBrowserReturn: false,
    purchaseCanceled: false,
    discoveryDismissed: false,
    accountSession: false,
    accountName: '',
    avatarUrl: '',
    accountSync: null,
    settlementVerified: false,
    organizationProvisioned: false,
    repositoryAuthorized: false,
    seatsAssigned: false,
    workspaceConnected: false,
    firstSharedEvidenceVerified: false,
    activationStage: '',
    resumeActivationUrl: '',
    priorPurchaser: false,
    promotionalSuppressed: false,
  };
}

export function persistDarkmatterProPurchaseIntent(storage, state) {
  if (!storage || typeof storage.setItem !== 'function' || !state || typeof state !== 'object') return false;
  const plan = validateDarkmatterProSeatPlan({
    repository: state.selectedRepo || state.detectedRepo || '',
    seats: state.contributors,
    observers: state.observers,
    billing: state.cadence,
    repos: state.repos,
  });
  if (!plan.valid) return false;
  try {
    storage.setItem(DARKMATTER_PRO_INTENT_STORAGE_KEY, JSON.stringify({
      version: DARKMATTER_PRO_PURCHASE_CONTRACT_VERSION,
      account: String(state.account || '').trim(),
      selectedRepo: plan.repository,
      contributors: plan.seats,
      observers: plan.observers,
      cadence: plan.billing,
      repos: plan.repos,
      awaitingBrowserReturn: Boolean(state.awaitingBrowserReturn),
    }));
    return true;
  } catch (_) {
    return false;
  }
}

export function clearDarkmatterProPurchaseIntent(storage) {
  if (!storage || typeof storage.removeItem !== 'function') return false;
  try {
    storage.removeItem(DARKMATTER_PRO_INTENT_STORAGE_KEY);
    return true;
  } catch (_) {
    return false;
  }
}

export function restoreDarkmatterProPurchaseIntent(storage, baseState) {
  const base = baseState ? { ...baseState } : createDarkmatterProControllerState();
  if (!storage || typeof storage.getItem !== 'function') return base;
  let raw = '';
  try {
    raw = storage.getItem(DARKMATTER_PRO_INTENT_STORAGE_KEY) || '';
  } catch (_) {
    return base;
  }
  if (!raw) return base;
  let parsed;
  try {
    parsed = JSON.parse(raw);
  } catch (_) {
    clearDarkmatterProPurchaseIntent(storage);
    return base;
  }
  if (
    !parsed ||
    typeof parsed !== 'object' ||
    (parsed.version !== DARKMATTER_PRO_PURCHASE_CONTRACT_VERSION && parsed.version !== 'v1')
  ) {
    clearDarkmatterProPurchaseIntent(storage);
    return base;
  }
  const storedAccount = String(parsed.account || '').trim();
  const baseAccount = String(base.account || '').trim();
  if (storedAccount && baseAccount && storedAccount.toLowerCase() !== baseAccount.toLowerCase()) {
    clearDarkmatterProPurchaseIntent(storage);
    return base;
  }
  const plan = validateDarkmatterProSeatPlan({
    repository: parsed.selectedRepo || '',
    seats: parsed.contributors,
    observers: parsed.observers,
    billing: parsed.cadence,
    repos: parsed.repos,
  });
  if (!plan.valid) return base;
  return {
    ...base,
    selectedRepo: plan.repository || base.selectedRepo,
    contributors: plan.seats,
    observers: plan.observers,
    cadence: plan.billing,
    repos: plan.repos,
    awaitingBrowserReturn: Boolean(parsed.awaitingBrowserReturn),
  };
}

export function evaluateDarkmatterProActivation(proState) {
  const st = proState && typeof proState === 'object' ? proState : createDarkmatterProControllerState();
  const explicitStageIdx = DARKMATTER_PRO_STAGE_INDEX.has(st.activationStage)
    ? DARKMATTER_PRO_STAGE_INDEX.get(st.activationStage)
    : -1;

  const firstSharedEvidenceVerified = Boolean(
    st.firstSharedEvidenceVerified || explicitStageIdx >= 6
  );
  const workspaceConnected = Boolean(
    st.workspaceConnected || st.repoBackendIsCloud || firstSharedEvidenceVerified || explicitStageIdx >= 5
  );
  const seatsAssigned = Boolean(
    st.seatsAssigned || workspaceConnected || explicitStageIdx >= 4
  );
  const repositoryAuthorized = Boolean(
    st.repositoryAuthorized || st.detectedRepoEnrolled || seatsAssigned || explicitStageIdx >= 3
  );
  const organizationProvisioned = Boolean(
    st.organizationProvisioned || repositoryAuthorized || explicitStageIdx >= 2
  );
  const settlementVerified = Boolean(
    st.settlementVerified || organizationProvisioned || explicitStageIdx >= 1
  );
  const purchaseStartedOrPaid = Boolean(
    settlementVerified || st.awaitingBrowserReturn || explicitStageIdx >= 0
  );

  const flags = [
    purchaseStartedOrPaid,
    settlementVerified,
    organizationProvisioned,
    repositoryAuthorized,
    seatsAssigned,
    workspaceConnected,
    firstSharedEvidenceVerified,
  ];

  const firstIncompleteIdx = flags.findIndex((done) => !done);
  const activationComplete = firstIncompleteIdx === -1;
  const currentIdx = activationComplete ? DARKMATTER_PRO_ACTIVATION_STAGES.length - 1 : firstIncompleteIdx;
  const stages = DARKMATTER_PRO_ACTIVATION_STAGES.map((stage, idx) => ({
    ...stage,
    status: flags[idx] ? 'complete' : (idx === currentIdx ? 'current' : 'pending'),
  }));
  const completedCount = flags.filter(Boolean).length;
  const paymentVerified = settlementVerified;
  const activationPending = paymentVerified && !activationComplete;
  const blockDuplicatePurchase = paymentVerified;

  let resumeAction = null;
  if (activationPending) {
    const safeResumeUrl = isAllowedDarkmatterExternalUrl(st.resumeActivationUrl)
      ? String(st.resumeActivationUrl).trim()
      : '';
    if (!st.authenticated) {
      resumeAction = {
        kind: 'sign_in',
        label: 'Resume Activation: Sign in with GitHub',
        url: '',
      };
    } else if (repositoryAuthorized && !workspaceConnected) {
      resumeAction = {
        kind: 'enable_repo_backend',
        label: 'Resume Activation: Enable Darkmatter Pro for this repo',
        url: '',
      };
    } else if (safeResumeUrl) {
      resumeAction = {
        kind: 'open_resume_url',
        label: 'Resume Activation on decapodlabs.ai \u2197',
        url: safeResumeUrl,
      };
    } else {
      resumeAction = {
        kind: 'refresh_status',
        label: 'Resume Activation: Refresh Status',
        url: '',
      };
    }
  }

  const currentStage = stages[currentIdx];
  return {
    stages,
    completedCount,
    totalStages: DARKMATTER_PRO_ACTIVATION_STAGES.length,
    currentStage,
    currentStageId: currentStage.id,
    currentStageLabel: currentStage.label,
    paymentVerified,
    activationPending,
    activationComplete,
    blockDuplicatePurchase,
    noDuplicateChargeNotice: blockDuplicatePurchase ? DARKMATTER_PRO_NO_DUPLICATE_CHARGE_NOTICE : '',
    resumeAction,
  };
}

// Same-origin relative avatar paths are served by the host adapter (CSP img-src 'self').
export function isSameOriginAvatarPath(raw) {
  const s = String(raw || '');
  return /^\/[A-Za-z0-9_\/-]{1,120}$/.test(s) && !s.startsWith('//') && !s.includes('..');
}
const ACCOUNT_SYNC_STATUSES = new Set(['never', 'syncing', 'synced', 'pending_service', 'failed']);

export function normalizeDarkmatterAccountSync(raw) {
  if (!raw || typeof raw !== 'object') return null;
  const status = ACCOUNT_SYNC_STATUSES.has(raw.status) ? raw.status : 'never';
  const count = (v) => (Number.isSafeInteger(v) && v >= 0 ? v : 0);
  return {
    status,
    syncedAt: typeof raw.synced_at === 'string' ? raw.synced_at.slice(0, 40) : '',
    accountRepositoryCount: count(raw.account_repository_count),
    importedRepositoryCount: count(raw.imported_repository_count),
    accountRepositoriesRefreshed: raw.account_repositories_refreshed === true,
    error: typeof raw.error === 'string' ? raw.error.slice(0, 240) : '',
  };
}

export function describeDarkmatterAccountSync(sync) {
  if (!sync) return '';
  const n = (v, one, many) => `${v} ${v === 1 ? one : many}`;
  switch (sync.status) {
    case 'synced':
      return `Synced ${n(sync.accountRepositoryCount, 'GitHub repository', 'GitHub repositories')} and ${n(sync.importedRepositoryCount, 'imported repository', 'imported repositories')} to your Darkmatter Pro account.`;
    case 'syncing':
      return 'Syncing your GitHub profile and repositories to Darkmatter Pro...';
    case 'pending_service':
    case 'failed':
      return sync.error || 'Repository sync will retry automatically.';
    default:
      return 'Your GitHub profile and repositories will sync to Darkmatter Pro.';
  }
}

export function reconcileDarkmatterProStatus(prevState, statusPayload, { storage = null } = {}) {
  const prev = prevState || createDarkmatterProControllerState();
  const st = statusPayload && typeof statusPayload === 'object' ? statusPayload : {};
  const nextAuth = Boolean(st.authenticated);
  const nextAccount = nextAuth ? String(st.account || '').trim() : '';
  const signedOut = prev.authenticated && !nextAuth;
  const switchedAccount = Boolean(prev.account && nextAccount && prev.account.toLowerCase() !== nextAccount.toLowerCase());
  const detectedRepo = String(st.detected_repo || '').trim();
  const repoBackendRaw = String(st.repo_backend || prev.repoBackend || 'local').toLowerCase().trim();
  const repoBackendIsCloud = Boolean(
    st.repo_backend_is_cloud ||
    repoBackendRaw === 'darkmatter' ||
    repoBackendRaw === 'cloud' ||
    repoBackendRaw === 'dactyl'
  );
  const enrolledRepos = nextAuth && Array.isArray(st.enrolled_repos)
    ? st.enrolled_repos.map((r) => String(r || '').trim()).filter((r) => isValidDarkmatterRepoSlug(r))
    : [];
  const detectedRepoEnrolled = Boolean(
    nextAuth && (st.detected_repo_enrolled || (detectedRepo && enrolledRepos.some((r) => r.toLowerCase() === detectedRepo.toLowerCase())))
  );
  const paymentStatusRaw = String(st.payment_status || st.purchase_status || '').toLowerCase().trim();
  const marketingElig = String(st.marketing_eligibility || '').toLowerCase().trim();
  const explicitSettlement = st.settlement_verified === true || paymentStatusRaw === 'paid' || paymentStatusRaw === 'settled' || paymentStatusRaw === 'verified';
  const explicitOrgProvisioned = st.organization_provisioned === true || (nextAuth && Array.isArray(st.organizations) && st.organizations.length > 0);
  const explicitRepoAuthorized = st.repository_authorized === true || detectedRepoEnrolled;
  const explicitSeatsAssigned = st.seats_assigned === true || (Number.isInteger(st.assigned_seats) && st.assigned_seats > 0) || (nextAuth && Array.isArray(st.members) && st.members.length > 0);
  const explicitWorkspaceConnected = st.workspace_connected === true || repoBackendIsCloud;
  const explicitEvidenceVerified = st.first_shared_evidence_verified === true || st.shared_evidence_verified === true;
  const explicitPriorPurchaser = Boolean(
    st.prior_purchaser === true ||
    marketingElig === 'paid' ||
    explicitSettlement ||
    enrolledRepos.length > 0 ||
    repoBackendIsCloud
  );
  const explicitPromoSuppressed = Boolean(
    st.promotional_suppressed === true ||
    explicitPriorPurchaser ||
    marketingElig === 'paid' ||
    marketingElig === 'suppressed' ||
    marketingElig === 'ineligible'
  );
  const rawActivationStage = String(st.activation_stage || '').toLowerCase().trim();
  const activationStage = DARKMATTER_PRO_STAGE_INDEX.has(rawActivationStage) ? rawActivationStage : '';
  const resumeActivationUrl = isAllowedDarkmatterExternalUrl(st.resume_activation_url)
    ? String(st.resume_activation_url).trim()
    : '';
  const checkoutCanceled = st.checkout_canceled === true || st.canceled === true;

  const next = {
    ...prev,
    checked: true,
    loading: false,
    authenticated: nextAuth,
    account: nextAccount,
    repoBackend: repoBackendIsCloud ? (repoBackendRaw === 'cloud' ? 'cloud' : 'darkmatter') : 'local',
    repoBackendIsCloud,
    detectedRepo,
    enrolledRepos,
    detectedRepoEnrolled,
    accountSession: Boolean(nextAuth && st.account_session === true),
    accountName: nextAuth && typeof st.account_name === 'string' ? st.account_name.trim().slice(0, 120) : '',
    avatarUrl: nextAuth && isSameOriginAvatarPath(st.account_avatar_url) ? st.account_avatar_url : '',
    accountSync: normalizeDarkmatterAccountSync(st.account_sync),
    settlementVerified: nextAuth ? Boolean(explicitSettlement || prev.settlementVerified) : explicitSettlement,
    organizationProvisioned: nextAuth ? Boolean(explicitOrgProvisioned || prev.organizationProvisioned) : false,
    repositoryAuthorized: nextAuth ? Boolean(explicitRepoAuthorized || prev.repositoryAuthorized) : false,
    seatsAssigned: nextAuth ? Boolean(explicitSeatsAssigned || prev.seatsAssigned) : false,
    workspaceConnected: Boolean(explicitWorkspaceConnected),
    firstSharedEvidenceVerified: nextAuth ? Boolean(explicitEvidenceVerified || prev.firstSharedEvidenceVerified) : false,
    priorPurchaser: nextAuth ? Boolean(explicitPriorPurchaser || prev.priorPurchaser) : explicitPriorPurchaser,
    promotionalSuppressed: nextAuth ? Boolean(explicitPromoSuppressed || prev.promotionalSuppressed) : explicitPromoSuppressed,
    activationStage: activationStage || (nextAuth ? prev.activationStage : ''),
    resumeActivationUrl: resumeActivationUrl || (nextAuth ? prev.resumeActivationUrl : ''),
    purchaseCanceled: checkoutCanceled,
    error: '',
  };
  if (signedOut || switchedAccount) {
    next.selectedRepo = detectedRepo;
    next.contributors = 1;
    next.observers = 0;
    next.cadence = 'month';
    next.repos = 1;
    next.awaitingBrowserReturn = false;
    next.purchaseCanceled = false;
    next.settlementVerified = switchedAccount ? explicitSettlement : false;
    next.organizationProvisioned = switchedAccount ? explicitOrgProvisioned : false;
    next.repositoryAuthorized = switchedAccount ? explicitRepoAuthorized : false;
    next.seatsAssigned = switchedAccount ? explicitSeatsAssigned : false;
    next.workspaceConnected = switchedAccount ? explicitWorkspaceConnected : false;
    next.firstSharedEvidenceVerified = switchedAccount ? explicitEvidenceVerified : false;
    next.priorPurchaser = switchedAccount ? explicitPriorPurchaser : false;
    next.promotionalSuppressed = switchedAccount ? explicitPromoSuppressed : false;
    next.activationStage = switchedAccount ? activationStage : '';
    next.resumeActivationUrl = switchedAccount ? resumeActivationUrl : '';
    next.notice = signedOut ? 'Signed out. Pending Pro selections were cleared.' : `Switched account to ${nextAccount}. Pending selections were reset.`;
    clearDarkmatterProPurchaseIntent(storage);
  } else {
    if (!next.selectedRepo && detectedRepo) {
      next.selectedRepo = detectedRepo;
    }
    if (checkoutCanceled) {
      next.awaitingBrowserReturn = false;
      next.notice = 'Checkout was canceled. Your selected Darkmatter Pro seat plan was preserved.';
    }
    persistDarkmatterProPurchaseIntent(storage, next);
  }
  return next;
}

export const OBSERVER_BANNER_COPY =
  "Observer · You can review shared work here. Your agents need Contributor access to write to this repository's shared workspace.";

const VALID_SHARED_ROLES = new Set(['observer', 'contributor', 'admin', 'owner', 'none']);
const VALID_REQUEST_STATUSES = new Set([
  'idle',
  'submitting',
  'pending',
  'declined',
  'provisioning',
  'active',
  'unavailable',
  'error',
]);

export function normalizeSharedAccessRole(rawRole) {
  const r = String(rawRole || '').toLowerCase().trim();
  return VALID_SHARED_ROLES.has(r) ? r : 'none';
}

function normalizeRequestStatus(rawStatus) {
  const s = String(rawStatus || '').toLowerCase().trim();
  return VALID_REQUEST_STATUSES.has(s) ? s : 'idle';
}

export function createSharedAccessControllerState({
  repository = '',
  organization = '',
  account = '',
  source = 'local',
  role = 'none',
  roleVerified = false,
  canManageSeats = false,
  isAdmin = false,
  orgFunded = false,
  priorPurchaser = false,
  promotionalSuppressed = false,
  airGapEnforced = false,
  offline = false,
  requestDestination = '',
  requestStatus = 'idle',
  requestId = '',
  requestMessage = '',
  requestAvailable = true,
  stale = false,
  loading = false,
} = {}) {
  const normRole = normalizeSharedAccessRole(role);
  const normSource = String(source || 'local').toLowerCase().trim() || 'local';
  const adminFlag = Boolean(isAdmin || canManageSeats || normRole === 'admin' || normRole === 'owner');
  const effectiveRepo = String(repository || '').trim();
  const effectiveOrg = String(organization || '').trim();
  return {
    contextGeneration: 1,
    repository: effectiveRepo,
    organization: effectiveOrg,
    account: String(account || '').trim(),
    source: normSource,
    role: normRole,
    roleVerified: Boolean(roleVerified && normRole !== 'none'),
    canManageSeats: adminFlag,
    isAdmin: adminFlag,
    orgFunded: Boolean(orgFunded),
    priorPurchaser: Boolean(priorPurchaser),
    promotionalSuppressed: Boolean(promotionalSuppressed),
    airGapEnforced: Boolean(airGapEnforced),
    offline: Boolean(offline),
    requestDestination: String(requestDestination || '').trim() || (effectiveOrg ? `${effectiveOrg} workspace administrators` : (effectiveRepo ? `${effectiveRepo} administrators` : 'repository administrators')),
    requestStatus: normalizeRequestStatus(requestStatus),
    requestId: String(requestId || '').trim(),
    requestMessage: String(requestMessage || '').trim(),
    requestAvailable: Boolean(requestAvailable && !airGapEnforced),
    stale: Boolean(stale),
    loading: Boolean(loading),
    lastBlockedAction: null,
  };
}

function sharedContextChanged(prev, next) {
  return (
    String(prev.repository || '').toLowerCase() !== String(next.repository || '').toLowerCase() ||
    String(prev.organization || '').toLowerCase() !== String(next.organization || '').toLowerCase() ||
    String(prev.account || '').toLowerCase() !== String(next.account || '').toLowerCase() ||
    String(prev.source || '').toLowerCase() !== String(next.source || '').toLowerCase() ||
    String(prev.role || '').toLowerCase() !== String(next.role || '').toLowerCase() ||
    Boolean(prev.roleVerified) !== Boolean(next.roleVerified)
  );
}

export function reconcileSharedAccessContext(prevState, payload) {
  const prev = prevState || createSharedAccessControllerState();
  const p = payload && typeof payload === 'object' ? payload : {};

  const repository = p.repository !== undefined ? String(p.repository || '').trim() : prev.repository;
  const organization = p.organization !== undefined ? String(p.organization || '').trim() : prev.organization;
  const account = p.account !== undefined ? String(p.account || '').trim() : prev.account;
  const source = p.source !== undefined
    ? (String(p.source || 'local').toLowerCase().trim() || 'local')
    : (p.repo_backend_is_cloud ? 'shared' : prev.source);

  const rawRole = p.role !== undefined
    ? p.role
    : (p.verified_role !== undefined ? p.verified_role : (p.workspace_role !== undefined ? p.workspace_role : prev.role));
  const role = normalizeSharedAccessRole(rawRole);
  const roleVerified = p.roleVerified !== undefined
    ? Boolean(p.roleVerified && role !== 'none')
    : (p.role_verified !== undefined ? Boolean(p.role_verified && role !== 'none') : (p.verified_role !== undefined ? role !== 'none' : prev.roleVerified));

  const adminFlag = Boolean(
    (p.isAdmin !== undefined ? p.isAdmin : (p.is_admin !== undefined ? p.is_admin : prev.isAdmin)) ||
    (p.canManageSeats !== undefined ? p.canManageSeats : (p.can_manage_seats !== undefined ? p.can_manage_seats : prev.canManageSeats)) ||
    role === 'admin' ||
    role === 'owner'
  );
  const airGapEnforced = p.airGapEnforced !== undefined ? Boolean(p.airGapEnforced) : prev.airGapEnforced;
  const offline = p.offline !== undefined ? Boolean(p.offline) : prev.offline;
  const requestAvailable = p.requestAvailable !== undefined
    ? Boolean(p.requestAvailable && !airGapEnforced)
    : (p.request_available !== undefined ? Boolean(p.request_available && !airGapEnforced) : !airGapEnforced);

  const candidate = {
    ...prev,
    repository,
    organization,
    account,
    source,
    role,
    roleVerified,
    canManageSeats: adminFlag,
    isAdmin: adminFlag,
    orgFunded: p.orgFunded !== undefined ? Boolean(p.orgFunded) : (p.org_funded !== undefined ? Boolean(p.org_funded) : prev.orgFunded),
    priorPurchaser: p.priorPurchaser !== undefined ? Boolean(p.priorPurchaser) : (p.prior_purchaser !== undefined ? Boolean(p.prior_purchaser) : prev.priorPurchaser),
    promotionalSuppressed: p.promotionalSuppressed !== undefined ? Boolean(p.promotionalSuppressed) : (p.promotional_suppressed !== undefined ? Boolean(p.promotional_suppressed) : prev.promotionalSuppressed),
    airGapEnforced,
    offline,
    requestAvailable,
    stale: p.stale !== undefined ? Boolean(p.stale) : false,
    loading: p.loading !== undefined ? Boolean(p.loading) : false,
    requestDestination: String(
      p.requestDestination ?? p.request_destination ?? ''
    ).trim() || (organization ? `${organization} workspace administrators` : (repository ? `${repository} administrators` : 'repository administrators')),
  };

  const switched = sharedContextChanged(prev, candidate);
  if (switched) {
    candidate.contextGeneration = Number(prev.contextGeneration || 1) + 1;
    candidate.lastBlockedAction = null;
    if (p.requestStatus !== undefined || p.request_status !== undefined) {
      candidate.requestStatus = normalizeRequestStatus(p.requestStatus ?? p.request_status);
      candidate.requestId = String(p.requestId ?? p.request_id ?? '').trim();
      candidate.requestMessage = String(p.requestMessage ?? p.request_message ?? '').trim();
    } else if (roleVerified && (role === 'contributor' || role === 'admin' || role === 'owner')) {
      candidate.requestStatus = 'active';
      candidate.requestId = '';
      candidate.requestMessage = 'Effective Contributor access is active for this repository.';
    } else {
      candidate.requestStatus = 'idle';
      candidate.requestId = '';
      candidate.requestMessage = '';
    }
  } else {
    if (p.requestStatus !== undefined || p.request_status !== undefined) {
      candidate.requestStatus = normalizeRequestStatus(p.requestStatus ?? p.request_status);
    }
    if (p.requestId !== undefined || p.request_id !== undefined) {
      candidate.requestId = String(p.requestId ?? p.request_id ?? '').trim();
    }
    if (p.requestMessage !== undefined || p.request_message !== undefined) {
      candidate.requestMessage = String(p.requestMessage ?? p.request_message ?? '').trim();
    }
  }

  return candidate;
}

export function evaluateObserverBanner(accessState) {
  const st = accessState || createSharedAccessControllerState();
  const isShared = st.source === 'shared' || st.source === 'darkmatter' || st.source === 'cloud' || st.source === 'hosted_web';
  const isVerifiedObserver = Boolean(isShared && st.roleVerified && st.role === 'observer');
  if (!isVerifiedObserver) {
    return Object.freeze({
      visible: false,
      role: st.role,
      repository: st.repository,
      text: '',
      actionKind: 'none',
      actionLabel: '',
      actionDisabled: false,
      statusBadge: '',
      statusDetail: '',
      destination: st.requestDestination,
      suppressPromotions: false,
    });
  }

  const isAdmin = Boolean(st.canManageSeats || st.isAdmin);
  let actionKind = isAdmin ? 'review_seats' : 'request_contributor';
  let actionLabel = isAdmin ? 'Review seats' : 'Request Contributor access';
  let actionDisabled = false;
  let statusBadge = 'Observer';
  let statusDetail = '';

  if (!isAdmin) {
    if (st.requestStatus === 'submitting') {
      actionLabel = 'Sending request…';
      actionDisabled = true;
      statusDetail = `Sending Contributor access request to ${st.requestDestination}.`;
    } else if (st.requestStatus === 'pending') {
      actionLabel = 'Contributor request pending';
      actionDisabled = true;
      statusBadge = 'Observer · Pending';
      statusDetail = st.requestMessage || `Request sent to ${st.requestDestination}. Shared writes stay disabled until Contributor access is verified.`;
    } else if (st.requestStatus === 'provisioning') {
      actionLabel = 'Contributor access provisioning';
      actionDisabled = true;
      statusBadge = 'Observer · Provisioning';
      statusDetail = st.requestMessage || 'Request approved. Waiting for verified Contributor access to take effect. Retry your action manually once active.';
    } else if (st.requestStatus === 'declined') {
      actionLabel = 'Request Contributor access';
      statusBadge = 'Observer · Declined';
      statusDetail = st.requestMessage || `Contributor request was declined by ${st.requestDestination}.`;
    } else if (st.requestStatus === 'unavailable' || st.offline || !st.requestAvailable) {
      actionLabel = 'Request unavailable';
      actionDisabled = true;
      statusBadge = 'Observer · Offline';
      statusDetail = st.requestMessage || `Access requests are currently unavailable for ${st.repository || 'this repository'}. Local checkout inspection and GitHub access remain available.`;
    } else if (st.requestStatus === 'error') {
      actionLabel = 'Retry Contributor request';
      statusDetail = st.requestMessage || 'Request could not be sent. No request was recorded.';
    }
  } else {
    statusDetail = `You can manage Contributor and Observer seats for ${st.repository || 'this repository'}.`;
  }

  return Object.freeze({
    visible: true,
    role: 'observer',
    repository: st.repository,
    text: OBSERVER_BANNER_COPY,
    actionKind,
    actionLabel,
    actionDisabled,
    statusBadge,
    statusDetail,
    destination: st.requestDestination,
    suppressPromotions: true,
  });
}

const RESTRICTED_ACTION_LABELS = Object.freeze({
  claim_task: 'Claim shared task',
  record_decision: 'Record shared decision',
  publish_proof: 'Publish shared proof',
  continue_agent_work: "Continue another agent's work",
  create_todo: 'Create shared task',
  share_local_work: 'Share local work with teammates',
  web_commit_context: 'View shared task and verification for commit',
});

export function evaluateUnavailableActionGuidance({
  actionId = '',
  actionLabel = '',
  surface = 'local_desktop',
  accessState = null,
  reasonOverride = '',
  hasLocalCheckout = true,
} = {}) {
  const st = accessState || createSharedAccessControllerState();
  const id = String(actionId || '').trim() || 'shared_action';
  const label = String(actionLabel || '').trim() || RESTRICTED_ACTION_LABELS[id] || 'Perform shared workspace action';
  const isShared = st.source === 'shared' || st.source === 'darkmatter' || st.source === 'cloud' || st.source === 'hosted_web';

  let reason = String(reasonOverride || '').toLowerCase().trim();
  if (!reason) {
    if (st.offline) reason = 'offline';
    else if (st.loading) reason = 'loading';
    else if (st.stale) reason = 'stale_status';
    else if (st.airGapEnforced) reason = 'policy_denied';
    else if (isShared && st.roleVerified && st.role === 'observer') reason = 'observer_read_only';
    else if (!isShared && id === 'share_local_work') reason = 'local_share_guidance';
    else if (id === 'web_commit_context') reason = 'web_commit_guidance';
    else if (isShared && st.roleVerified && (st.role === 'contributor' || st.role === 'admin' || st.role === 'owner')) reason = 'permitted';
    else reason = 'missing_data';
  }

  if (reason === 'permitted') {
    return Object.freeze({
      blocked: false,
      reason: 'permitted',
      actionId: id,
      actionLabel: label,
      title: label,
      explanation: 'Permitted with your verified workspace access.',
      localNote: '',
      recommendsSeat: false,
      ctaKind: 'none',
      ctaLabel: '',
      ctaDisabled: false,
      destination: '',
      statusLine: '',
      sideEffectsOnOpen: false,
    });
  }

  if (reason === 'observer_read_only') {
    const banner = evaluateObserverBanner(st);
    const localNote = hasLocalCheckout
      ? 'Your local checkout and GitHub permissions are unaffected by your Observer role.'
      : 'Your GitHub repository permissions are unaffected by your Observer role.';
    return Object.freeze({
      blocked: true,
      reason: 'observer_read_only',
      actionId: id,
      actionLabel: label,
      title: `${label} requires Contributor access`,
      explanation: `You have Observer access to ${st.repository || 'this shared repository'}. You can inspect shared work, decisions, and proofs here, while writing to the shared workspace requires Contributor access.`,
      localNote,
      recommendsSeat: true,
      ctaKind: banner.actionKind,
      ctaLabel: banner.actionLabel,
      ctaDisabled: banner.actionDisabled,
      destination: st.requestDestination,
      statusLine: banner.statusDetail,
      sideEffectsOnOpen: false,
    });
  }

  if (reason === 'offline' || reason === 'outage') {
    return Object.freeze({
      blocked: true,
      reason,
      actionId: id,
      actionLabel: label,
      title: `${label} is temporarily unavailable`,
      explanation: 'The shared workspace service is currently unreachable. This is a connectivity or service outage, not a seat restriction.',
      localNote: hasLocalCheckout ? 'Local checkout inspection and local tasks remain available offline.' : 'Retry once connectivity returns.',
      recommendsSeat: false,
      ctaKind: 'none',
      ctaLabel: '',
      ctaDisabled: false,
      destination: '',
      statusLine: 'Service unreachable · no shared write was attempted.',
      sideEffectsOnOpen: false,
    });
  }

  if (reason === 'missing_data') {
    return Object.freeze({
      blocked: true,
      reason: 'missing_data',
      actionId: id,
      actionLabel: label,
      title: `No shared record available for ${label.toLowerCase()}`,
      explanation: 'No verified shared record exists for this selection at the current revision. Darkmatter will not fabricate missing records.',
      localNote: surface === 'hosted_web' ? 'A web browser cannot inspect your local database directly.' : 'Local checkout files remain inspectable.',
      recommendsSeat: false,
      ctaKind: 'none',
      ctaLabel: '',
      ctaDisabled: false,
      destination: '',
      statusLine: 'Missing evidence at selected revision.',
      sideEffectsOnOpen: false,
    });
  }

  if (reason === 'loading') {
    return Object.freeze({
      blocked: true,
      reason: 'loading',
      actionId: id,
      actionLabel: label,
      title: `Checking access for ${label.toLowerCase()}`,
      explanation: 'Workspace access status is still loading. Wait for verification to finish before attempting a shared write.',
      localNote: hasLocalCheckout ? 'Local inspection remains usable while status loads.' : '',
      recommendsSeat: false,
      ctaKind: 'none',
      ctaLabel: '',
      ctaDisabled: false,
      destination: '',
      statusLine: 'Verification in progress.',
      sideEffectsOnOpen: false,
    });
  }

  if (reason === 'stale_status') {
    return Object.freeze({
      blocked: true,
      reason: 'stale_status',
      actionId: id,
      actionLabel: label,
      title: `Refresh access status before ${label.toLowerCase()}`,
      explanation: 'Your workspace access snapshot may be stale after a session or permission change. Refresh status to verify current permissions.',
      localNote: hasLocalCheckout ? 'Local inspection remains available without revalidating.' : '',
      recommendsSeat: false,
      ctaKind: 'refresh_status',
      ctaLabel: 'Refresh status',
      ctaDisabled: Boolean(st.loading || st.airGapEnforced),
      destination: '',
      statusLine: 'Access status needs revalidation.',
      sideEffectsOnOpen: false,
    });
  }

  if (reason === 'policy_denied' || reason === 'github_authority') {
    return Object.freeze({
      blocked: true,
      reason,
      actionId: id,
      actionLabel: label,
      title: `${label} is restricted by repository policy`,
      explanation: reason === 'github_authority'
        ? 'Your GitHub account does not have the required repository authority for this action.'
        : 'This workspace is guarded by an active read-only, air-gap, or authorization policy.',
      localNote: hasLocalCheckout ? 'Local read-only inspection remains available.' : '',
      recommendsSeat: false,
      ctaKind: 'none',
      ctaLabel: '',
      ctaDisabled: false,
      destination: '',
      statusLine: 'Policy or GitHub authorization boundary.',
      sideEffectsOnOpen: false,
    });
  }

  if (reason === 'local_share_guidance') {
    return Object.freeze({
      blocked: true,
      reason: 'local_share_guidance',
      actionId: id,
      actionLabel: label,
      title: 'Local task is only on this machine',
      explanation: 'Team sharing lets teammates and their agents coordinate on the selected task, decision, or verification result. Local results are never treated as shared evidence.',
      localNote: 'Your current local investigation stays usable with no interruption.',
      recommendsSeat: false,
      ctaKind: 'none',
      ctaLabel: '',
      ctaDisabled: false,
      destination: '',
      statusLine: 'Local-only workspace · no remote upload occurred.',
      sideEffectsOnOpen: false,
    });
  }

  return Object.freeze({
    blocked: true,
    reason: 'web_commit_guidance',
    actionId: id,
    actionLabel: label,
    title: 'Shared task and verification context',
    explanation: 'Linking this commit to a shared workspace records team tasks, decisions, and verification proofs alongside the revision without fabricating missing history.',
    localNote: 'A web browser does not inspect your local database.',
    recommendsSeat: false,
    ctaKind: 'none',
    ctaLabel: '',
    ctaDisabled: false,
    destination: '',
    statusLine: 'Read-only commit inspection.',
    sideEffectsOnOpen: false,
  });
}

export function createSharedAccessCoordinator({
  initialState = null,
  requestContributorAccess = null,
  onStateChange = null,
} = {}) {
  let state = initialState ? { ...initialState } : createSharedAccessControllerState();
  let inFlightKey = '';

  function emit() {
    if (typeof onStateChange === 'function') onStateChange(state);
  }

  function contextKey(st) {
    return [
      st.contextGeneration,
      String(st.repository || '').toLowerCase(),
      String(st.organization || '').toLowerCase(),
      String(st.account || '').toLowerCase(),
      String(st.source || '').toLowerCase(),
    ].join('|');
  }

  return {
    getState() {
      return state;
    },

    reconcile(payload) {
      const prevGen = state.contextGeneration;
      state = reconcileSharedAccessContext(state, payload);
      if (state.contextGeneration !== prevGen) {
        inFlightKey = '';
      }
      emit();
      return state;
    },

    recordBlockedAttempt(actionId) {
      // Explicitly never stores or auto-replays any write callback.
      state = {
        ...state,
        lastBlockedAction: String(actionId || '').trim() || null,
      };
      emit();
      return state;
    },

    async submitContributorRequest({ explicitHumanClick = false } = {}) {
      if (!explicitHumanClick) {
        return { submitted: false, reason: 'explicit_click_required', state };
      }
      const banner = evaluateObserverBanner(state);
      if (!banner.visible || banner.actionKind !== 'request_contributor') {
        return { submitted: false, reason: 'not_eligible', state };
      }
      if (state.requestStatus === 'submitting' || state.requestStatus === 'pending' || state.requestStatus === 'provisioning') {
        return { submitted: false, reason: 'deduplicated', state };
      }
      if (state.offline || state.airGapEnforced || !state.requestAvailable || typeof requestContributorAccess !== 'function') {
        state = {
          ...state,
          requestStatus: 'unavailable',
          requestMessage: `Access requests are unavailable right now for ${state.repository || 'this repository'}. Contact ${state.requestDestination} directly.`,
        };
        emit();
        return { submitted: false, reason: 'unavailable', state };
      }

      const key = contextKey(state);
      if (inFlightKey === key) {
        return { submitted: false, reason: 'deduplicated', state };
      }

      const capturedGen = state.contextGeneration;
      const capturedRepo = state.repository;
      const capturedAccount = state.account;
      const capturedOrg = state.organization;
      const capturedSource = state.source;
      inFlightKey = key;

      state = {
        ...state,
        requestStatus: 'submitting',
        requestMessage: `Sending Contributor access request to ${state.requestDestination}…`,
      };
      emit();

      try {
        const res = await requestContributorAccess({
          repository: capturedRepo,
          requestedRole: 'contributor',
          organization: capturedOrg,
          account: capturedAccount,
        });

        // Discard late response if repository, account, role, source, or organization changed while in flight.
        if (
          state.contextGeneration !== capturedGen ||
          state.repository !== capturedRepo ||
          state.account !== capturedAccount ||
          state.organization !== capturedOrg ||
          state.source !== capturedSource
        ) {
          return { submitted: false, discardedStale: true, state };
        }

        inFlightKey = '';
        const nextStatus = normalizeRequestStatus(res?.status || (res?.ok ? 'pending' : 'error'));
        if (nextStatus === 'error' || (!res || (res.ok === false && !res.status))) {
          state = {
            ...state,
            requestStatus: 'error',
            requestId: '',
            requestMessage: String(res?.message || res?.error || 'Request could not be sent. No request was recorded.').trim(),
          };
          emit();
          return { submitted: false, reason: 'error', state };
        }

        const nextDest = String(res?.destination || '').trim() || state.requestDestination;
        const nextRoleVerified = nextStatus === 'active' && Boolean(res?.verified_effective_access);
        state = {
          ...state,
          requestDestination: nextDest,
          requestStatus: nextStatus === 'active' && !nextRoleVerified ? 'provisioning' : nextStatus,
          requestId: String(res?.request_id || res?.requestId || '').trim(),
          requestMessage: String(res?.message || '').trim() || (
            nextStatus === 'pending'
              ? `Request sent to ${nextDest}.`
              : (nextStatus === 'declined'
                ? `Request declined by ${nextDest}.`
                : (nextStatus === 'unavailable'
                  ? `Requests are unavailable for ${capturedRepo}.`
                  : (nextRoleVerified
                    ? 'Contributor access is active. Retry your action manually when ready.'
                    : 'Request approved. Waiting for effective Contributor access to finish provisioning.')))
          ),
          role: nextRoleVerified ? 'contributor' : state.role,
        };
        emit();
        return { submitted: true, state };
      } catch (err) {
        if (
          state.contextGeneration !== capturedGen ||
          state.repository !== capturedRepo ||
          state.account !== capturedAccount ||
          state.organization !== capturedOrg ||
          state.source !== capturedSource
        ) {
          return { submitted: false, discardedStale: true, state };
        }
        inFlightKey = '';
        const isOffline = Boolean(err?.offline || err?.name === 'TypeError');
        state = {
          ...state,
          requestStatus: isOffline ? 'unavailable' : 'error',
          requestId: '',
          requestMessage: String(err?.message || 'Unable to reach the access request service. No request was recorded.').trim(),
        };
        emit();
        return { submitted: false, reason: isOffline ? 'unavailable' : 'error', state };
      }
    },
  };
}

const WORKSPACE_SVG_NS = ['http:', '', 'www.w3.org', '2000', 'svg'].join('/');

const WORKSPACE_MIC_ICON_SHAPES = Object.freeze([
  ['rect', { x: '6', y: '2.2', width: '4', height: '7.2', rx: '2' }],
  ['path', { d: 'M3.8 7.8a4.2 4.2 0 0 0 8.4 0M8 12v2.2M5.8 14.2h4.4' }],
]);

function createWorkspaceIconSvg(doc, shapes, size = 15) {
  const svg = typeof doc.createElementNS === 'function'
    ? doc.createElementNS(WORKSPACE_SVG_NS, 'svg')
    : doc.createElement('svg');
  svg.setAttribute('width', String(size));
  svg.setAttribute('height', String(size));
  svg.setAttribute('viewBox', '0 0 16 16');
  svg.setAttribute('fill', 'none');
  svg.setAttribute('stroke', 'currentColor');
  svg.setAttribute('stroke-width', '1.55');
  svg.setAttribute('stroke-linecap', 'round');
  svg.setAttribute('stroke-linejoin', 'round');
  svg.setAttribute('aria-hidden', 'true');
  for (const [tag, attrs] of shapes) {
    const elNode = typeof doc.createElementNS === 'function'
      ? doc.createElementNS(WORKSPACE_SVG_NS, tag)
      : doc.createElement(tag);
    for (const [k, v] of Object.entries(attrs)) elNode.setAttribute(k, String(v));
    svg.appendChild(elNode);
  }
  return svg;
}

function buildWorkspaceSkeleton(doc, rootEl) {
  const mk = (tag, attrs = {}, children = []) => {
    const node = doc.createElement(tag);
    for (const [k, v] of Object.entries(attrs)) {
      if (v === null || v === undefined || v === false) continue;
      if (k === 'className') node.className = v;
      else if (k === 'text') node.textContent = String(v);
      else node.setAttribute(k, String(v));
    }
    for (const c of children) if (c) node.appendChild(c);
    return node;
  };
  const mkSvg = (shapes) => createWorkspaceIconSvg(doc, shapes, 15);
  const ICONS = {
    compare: [['rect', { x: '2', y: '3', width: '12', height: '10', rx: '2' }], ['line', { x1: '8', y1: '3', x2: '8', y2: '13' }]],
    addPane: [['rect', { x: '2', y: '3', width: '12', height: '10', rx: '2' }], ['line', { x1: '8', y1: '5.8', x2: '8', y2: '10.2' }], ['line', { x1: '5.8', y1: '8', x2: '10.2', y2: '8' }]],
    reset: [['path', { d: 'M3 6.5V4a1 1 0 0 1 1-1h2.5M13 6.5V4a1 1 0 0 0-1-1H9.5M3 9.5V12a1 1 0 0 0 1 1h2.5M13 9.5V12a1 1 0 0 1-1 1H9.5' }]],
    bookmark: [['path', { d: 'M4.5 2.5h7a1 1 0 0 1 1 1v10.2L8 11l-4.5 2.7V3.5a1 1 0 0 1 1-1z' }]],
    sun: [['circle', { cx: '8', cy: '8', r: '2.6' }], ['path', { d: 'M8 1.8v1.4M8 12.8v1.4M1.8 8h1.4M12.8 8h1.4M3.6 3.6l1 1M11.4 11.4l1 1M12.4 3.6l-1 1M4.6 11.4l-1 1' }]],
    outline: [['path', { d: 'M3 4h10M6 8h7M6 12h7' }], ['circle', { cx: '3.4', cy: '8', r: '0.85', fill: 'currentColor', stroke: 'none' }], ['circle', { cx: '3.4', cy: '12', r: '0.85', fill: 'currentColor', stroke: 'none' }]],
    cog: [['circle', { cx: '8', cy: '8', r: '2.2' }], ['path', { d: 'M13.2 8c0-.3 0-.6-.1-.9l1.2-1-1.2-2-1.5.5a5 5 0 0 0-1.5-.9L9.7 2H6.3l-.4 1.7a5 5 0 0 0-1.5.9l-1.5-.5-1.2 2 1.2 1a4.7 4.7 0 0 0 0 1.8l-1.2 1 1.2 2 1.5-.5c.4.4 1 .7 1.5.9L6.3 14h3.4l.4-1.7a5 5 0 0 0 1.5-.9l1.5.5 1.2-2-1.2-1c.1-.3.1-.6.1-.9z' }]],
    help: [['circle', { cx: '8', cy: '8', r: '5.6' }], ['path', { d: 'M6.4 6.4a1.65 1.65 0 0 1 3.1.8c0 1.1-1.5 1.3-1.5 2.3' }], ['circle', { cx: '8', cy: '11.5', r: '0.7', fill: 'currentColor', stroke: 'none' }]],
    layers: [['polygon', { points: '8,2.2 13.8,5.4 8,8.6 2.2,5.4' }], ['polyline', { points: '2.2,8.4 8,11.6 13.8,8.4' }], ['polyline', { points: '2.2,11.2 8,14.2 13.8,11.2' }]],
    camera: [['rect', { x: '2', y: '4.4', width: '8.6', height: '7.2', rx: '1.6' }], ['polygon', { points: '10.6,6.8 14.2,5.1 14.2,10.9 10.6,9.2' }]],
    info: [['circle', { cx: '8', cy: '4.6', r: '0.85', fill: 'currentColor', stroke: 'none' }], ['path', { d: 'M8 7.2v4.6' }]],
    user: [['circle', { cx: '8', cy: '5.5', r: '2.4' }], ['path', { d: 'M3.2 13.4c.7-2.2 2.5-3.4 4.8-3.4s4.1 1.2 4.8 3.4' }]],
    mic: WORKSPACE_MIC_ICON_SHAPES,
  };
  const sep = () => mk('span', { className: 'pill-sep', 'aria-hidden': 'true' });

  const app = mk('div', { id: 'workspace-app', className: 'workspace-app', 'data-theme': 'dark' });

  app.appendChild(mk('main', { id: 'stage-grid', className: 'stage-grid panes-1', 'aria-label': 'Darkmatter Workspace Stage' }));

  app.appendChild(mk('header', { className: 'float-pill pill-top-left', 'aria-label': 'Repository and View Controls' }, [
    mk('button', { id: 'btn-brand', className: 'brand-mark', type: 'button', title: 'Switch repository', 'aria-label': 'Darkmatter repositories', 'aria-haspopup': 'dialog', 'aria-expanded': 'false', 'aria-controls': 'popover-estate' }, [
      mk('span', { className: 'brand-glyph', 'aria-hidden': 'true' }),
      mk('span', { className: 'brand-name', text: 'DARKMATTER' }),
    ]),
    sep(),
    mk('button', { id: 'btn-constellation', className: 'crumb-btn hidden', type: 'button', title: 'All organizations and repositories', text: 'All' }),
    sep(),
    mk('button', { id: 'btn-estate', className: 'crumb-btn', type: 'button', 'aria-haspopup': 'dialog', 'aria-expanded': 'false' }, [
      mk('span', { id: 'estate-pulse', className: 'dm-telemetry-dot is-loading', 'aria-hidden': 'true' }),
      mk('span', { id: 'estate-label', className: 'crumb-primary', text: 'Loading\u2026' }),
      mk('span', { className: 'crumb-caret', 'aria-hidden': 'true', text: '\u25be' }),
    ]),
    mk('button', { id: 'estate-rev', className: 'crumb-btn crumb-rev-btn mono hidden', type: 'button', 'aria-label': 'Inspect revision in Source' }),
    sep(),
    mk('button', { id: 'btn-slice', className: 'crumb-btn', type: 'button', 'aria-haspopup': 'dialog', 'aria-expanded': 'false' }, [
      mk('span', { id: 'slice-label', className: 'crumb-primary', text: 'Full Architecture' }),
      mk('span', { id: 'slice-badge', className: 'crumb-count mono' }),
      mk('span', { className: 'crumb-caret', 'aria-hidden': 'true', text: '\u25be' }),
    ]),
    mk('button', { id: 'btn-isolate', className: 'crumb-btn dm-isolate-trigger hidden', type: 'button', 'aria-haspopup': 'dialog', 'aria-expanded': 'false', title: 'Isolate organizations or repositories (F)' }, [
      mk('span', { id: 'isolate-label', className: 'crumb-primary', text: 'Isolate' }),
      mk('span', { id: 'isolate-badge', className: 'crumb-count mono hidden' }),
      mk('span', { className: 'crumb-caret', 'aria-hidden': 'true', text: '\u25be' }),
    ]),
    mk('button', { id: 'btn-isolate-clear', className: 'dm-isolate-clear-btn hidden', type: 'button', title: 'Clear constellation filter', 'aria-label': 'Clear constellation filter', text: '\u00d7' }),
    sep(),
    mk('button', { id: 'btn-role-perspective', className: 'crumb-btn role-perspective-trigger', type: 'button', 'aria-haspopup': 'dialog', 'aria-expanded': 'false', 'aria-controls': 'popover-role-perspective', title: 'Role-adaptive perspective & saved permalinks' }, [
      mk('span', { id: 'role-perspective-label', className: 'crumb-primary', text: 'Engineer' }),
      mk('span', { className: 'crumb-caret', 'aria-hidden': 'true', text: '\u25be' }),
    ]),
  ]));

  app.appendChild(mk('div', { id: 'context-banner-wrap', className: 'context-banner-wrap hidden', role: 'status', 'aria-live': 'polite' }));
  app.appendChild(mk('div', {
    id: 'local-team-sharing-banner',
    className: 'local-team-sharing-banner hidden',
    role: 'region',
    'aria-label': 'Local workspace sharing status',
    'data-local-team-sharing-banner': 'true',
  }));
  app.appendChild(mk('div', {
    id: 'observer-access-banner',
    className: 'observer-access-banner hidden',
    role: 'region',
    'aria-label': 'Shared workspace access role',
    'data-observer-banner': 'true',
  }));

  app.appendChild(mk('nav', { className: 'float-pill pill-top-right', 'aria-label': 'Workspace Controls' }, [
    mk('button', { id: 'btn-compare', className: 'util-btn util-icon-btn', type: 'button', 'aria-label': 'Compare side by side', 'data-tip': 'Compare (C)' }, [mkSvg(ICONS.compare)]),
    mk('button', { id: 'btn-add-pane', className: 'util-btn util-icon-btn hidden', type: 'button', 'aria-label': 'Add pane', 'data-tip': 'Add pane' }, [mkSvg(ICONS.addPane)]),
    mk('button', { id: 'btn-reintegrate', className: 'util-btn util-icon-btn hidden', type: 'button', 'aria-label': 'Reset to full repository view', 'data-tip': 'Reset view' }, [mkSvg(ICONS.reset)]),
    sep(),
    mk('button', { id: 'btn-investigations', className: 'util-btn util-icon-btn', type: 'button', 'aria-haspopup': 'dialog', 'aria-expanded': 'false', 'aria-label': 'Saved views', 'data-tip': 'Saved views' }, [mkSvg(ICONS.bookmark)]),
    mk('button', { id: 'btn-tree', className: 'util-btn util-icon-btn', type: 'button', 'aria-haspopup': 'dialog', 'aria-expanded': 'false', 'aria-label': 'Architecture outline', 'data-tip': 'Outline (O)' }, [mkSvg(ICONS.outline)]),
    mk('span', { id: 'dm-pro-discovery-pill', className: 'dm-pro-discovery-pill hidden', 'data-pro-discovery': 'pill' }, [
      mk('button', { id: 'btn-pro-discovery-open', className: 'dm-pro-pill-btn', type: 'button', 'aria-label': 'See Darkmatter Pro pricing' }, [mk('span', { text: 'Darkmatter Pro' })]),
      mk('button', { id: 'btn-pro-discovery-dismiss', className: 'dm-pro-pill-dismiss', type: 'button', 'aria-label': 'Dismiss Darkmatter Pro notice', text: '\u00d7' }),
    ]),
    mk('button', {
      id: 'btn-view-guide',
      className: 'util-btn util-icon-btn view-guide-btn',
      type: 'button',
      'aria-label': 'View guide and legend',
      'aria-haspopup': 'dialog',
      'aria-expanded': 'false',
      'aria-controls': 'popover-view-guide',
    }, [
      mk('span', { className: 'view-guide-beacon-ring', 'aria-hidden': 'true' }),
      mkSvg(ICONS.info),
      mk('span', { id: 'view-guide-dot', className: 'view-guide-beacon-dot hidden', 'aria-hidden': 'true' }),
    ]),
    mk('button', {
      id: 'btn-host-menu',
      className: 'util-btn util-icon-btn user-avatar-btn hidden',
      type: 'button',
      'aria-label': 'Account and Settings',
      'data-tip': 'Account & Settings',
      'aria-haspopup': 'dialog',
      'aria-expanded': 'false',
      'aria-controls': 'popover-host-menu',
    }, [
      mk('span', { id: 'dm-user-avatar', className: 'dm-user-avatar', 'aria-hidden': 'true' }, [mkSvg(ICONS.user)]),
    ]),
  ]));

  app.appendChild(mk('div', { className: 'float-pill pill-bottom-center', role: 'toolbar', 'aria-label': 'View Switcher and Amnion' }, [
    mk('div', { id: 'repr-segment', className: 'repr-segment', role: 'tablist', 'aria-label': 'Active View' }),
    sep(),
    mk('button', { id: 'btn-amnion', className: 'amnion-trigger', type: 'button', 'aria-label': 'Ask Amnion (C for quick prompt, Cmd+C for full)' }, [
      mk('span', { className: 'amnion-orb', 'aria-hidden': 'true' }),
      mk('span', { text: 'Ask Amnion' }),
      mk('kbd', { className: 'kbd-hint', text: 'C' }),
    ]),
    mk('button', { id: 'btn-amnion-mic', className: 'amnion-mic-trigger', type: 'button', 'aria-label': 'Talk to Amnion (V for voice, Cmd+V for Live Call)', title: 'Voice (V hold/latch) · Live Call (⌘V)' }, [
      mk('span', { className: 'amnion-mic-dot', 'aria-hidden': 'true' }),
      mk('span', { className: 'amnion-mic-icon', 'aria-hidden': 'true' }, [mkSvg(ICONS.mic)]),
      mk('span', { id: 'amnion-mic-label', text: 'Speak' }),
      mk('kbd', { className: 'kbd-hint', text: 'V' }),
    ]),
    mk('span', { id: 'amnion-active-thread-badge', className: 'dm-thread-badge hidden', title: 'Active threaded agent stream (Cmd+1..9 or Cmd+Space to cycle, Cmd+0 for Thread 0)' }),
    mk('button', { id: 'dm-live-call-pill', className: 'dm-live-call-pill hidden', type: 'button', 'aria-label': 'End Live Call', title: 'Live Call active (⌘V to end)' }, [
      mk('span', { className: 'dm-live-call-dot', 'aria-hidden': 'true' }),
      mk('span', { id: 'dm-live-call-label', text: 'Live Call' }),
    ]),
    mk('span', { id: 'amnion-voice-whisper', className: 'amnion-voice-whisper hidden', role: 'status', 'aria-live': 'polite' }),
    mk('div', { id: 'dm-stashed-tray', className: 'dm-stashed-tray hidden' }, [
      mk('button', { id: 'btn-stashed-tray', className: 'dm-stashed-tray-btn', type: 'button', 'aria-haspopup': 'dialog', 'aria-expanded': 'false', 'aria-label': 'Stashed agent intents', title: 'Hover or click to inspect stashed intents' }, [
        mk('span', { id: 'stashed-tray-dot', className: 'dm-stashed-dot', 'aria-hidden': 'true' }),
        mk('span', { text: 'Stashed' }),
        mk('span', { id: 'stashed-tray-count', className: 'dm-stashed-count mono', text: '0' }),
      ]),
      mk('section', { id: 'popover-stashed-tray', className: 'glass-popover dm-stashed-popover hidden', role: 'dialog', 'aria-label': 'Stashed Agent Intents' }),
    ]),
  ]));

  app.appendChild(mk('section', { id: 'popover-lens-explorer', className: 'lens-explorer-popover hidden', role: 'dialog', 'aria-label': 'Lens Telemetry Explorer' }));
  app.appendChild(mk('section', { id: 'popover-cockpits', className: 'glass-popover cockpits-popover hidden', role: 'dialog', 'aria-label': 'Workspace Cockpits and Planes' }));

  app.appendChild(mk('div', { id: 'view-guide-dock', className: 'view-guide-dock' }, [
    mk('section', { id: 'popover-camera-presets', className: 'camera-presets-popover hidden', role: 'dialog', 'aria-label': 'Camera Angles' }),
    mk('section', { id: 'popover-view-layers', className: 'view-layers-popover hidden', role: 'dialog', 'aria-label': 'View Layers and Filters' }),
    mk('div', { className: 'view-dock-actions' }, [
      mk('div', { id: 'camera-preset-pill', className: 'camera-preset-pill', role: 'group', 'aria-label': 'Camera angles' }, [
        mk('button', {
          id: 'btn-camera-presets',
          className: 'camera-pill-toggle',
          type: 'button',
          title: 'Camera angles (Shift+1 to Shift+5)',
          'aria-label': 'Camera angles',
          'aria-haspopup': 'dialog',
          'aria-expanded': 'false',
          'aria-controls': 'popover-camera-presets',
        }, [mkSvg(ICONS.camera)]),
        mk('div', { id: 'camera-preset-slots', className: 'camera-preset-slots' }),
      ]),
      mk('button', {
        id: 'btn-view-layers',
        className: 'view-layers-btn',
        type: 'button',
        title: 'View layers & label presence (V / L)',
        'aria-label': 'View layers and filters',
        'aria-haspopup': 'dialog',
        'aria-expanded': 'false',
        'aria-controls': 'popover-view-layers',
      }, [
        mkSvg(ICONS.layers),
        mk('span', { id: 'view-layers-badge', className: 'vl-badge mono hidden' }),
      ]),
    ]),
  ]));

  app.appendChild(mk('div', { id: 'capability-banner', className: 'capability-banner hidden', role: 'note', 'aria-label': 'Workspace Capability Notes' }));

  app.appendChild(mk('section', { id: 'popover-estate', className: 'glass-popover popover-left hidden', role: 'dialog', 'aria-label': 'Repositories' }));
  app.appendChild(mk('section', { id: 'popover-slice', className: 'glass-popover popover-slice hidden', role: 'dialog', 'aria-label': 'Views and Slices' }));
  app.appendChild(mk('section', { id: 'popover-isolate', className: 'glass-popover dm-isolate-popover hidden', role: 'dialog', 'aria-label': 'Isolate Workspaces' }));
  app.appendChild(mk('section', { id: 'popover-investigations', className: 'glass-popover popover-right hidden', role: 'dialog', 'aria-label': 'Saved Views' }));
  app.appendChild(mk('section', { id: 'popover-view-guide', className: 'view-guide-popover popover-right hidden', role: 'dialog', 'aria-label': 'View Guide and Legend' }));
  app.appendChild(mk('section', { id: 'popover-host-menu', className: 'glass-popover popover-right dm-account-popover hidden', role: 'dialog', 'aria-label': 'Account and Settings' }));
  app.appendChild(mk('section', {
    id: 'popover-action-guidance',
    className: 'glass-popover action-guidance-popover hidden',
    role: 'dialog',
    'aria-modal': 'false',
    'aria-label': 'Action availability',
    tabindex: '-1',
    'data-action-guidance-popover': 'true',
  }));
  app.appendChild(mk('aside', { id: 'drawer-tree', className: 'glass-drawer drawer-right hidden', role: 'dialog', 'aria-label': 'Architecture Outline' }));
  app.appendChild(mk('aside', { id: 'drawer-extensions', className: 'glass-drawer drawer-right drawer-extensions hidden', role: 'dialog', 'aria-label': 'Extensions and Connectors' }));
  app.appendChild(mk('section', { id: 'popover-role-perspective', className: 'glass-popover popover-left popover-role hidden', role: 'dialog', 'aria-label': 'Role Perspectives and Permalinks' }));
  app.appendChild(mk('aside', { id: 'drawer-intent-plane', className: 'glass-drawer drawer-right drawer-intent-plane hidden', role: 'dialog', 'aria-label': 'Pipeline-Native Intent Plane' }));
  app.appendChild(mk('aside', { id: 'drawer-pr-workbench', className: 'glass-drawer drawer-right drawer-pr-workbench hidden', role: 'dialog', 'aria-label': 'Agent-PR Visual Review Workbench' }));
  app.appendChild(mk('aside', { id: 'drawer-security-lens', className: 'glass-drawer drawer-right drawer-wave3b hidden', role: 'dialog', 'aria-label': 'Security Lenses' }));
  app.appendChild(mk('aside', { id: 'drawer-inquisition-cockpit', className: 'glass-drawer drawer-right drawer-wave3b hidden', role: 'dialog', 'aria-label': 'Inquisition Cockpit' }));
  app.appendChild(mk('aside', { id: 'drawer-steering-cockpit', className: 'glass-drawer drawer-right drawer-wave3b hidden', role: 'dialog', 'aria-label': 'Governed Delivery Steering' }));
  app.appendChild(mk('aside', { id: 'drawer-identity-cockpit', className: 'glass-drawer drawer-right drawer-wave3b hidden', role: 'dialog', 'aria-label': 'Enterprise Identity Cockpit' }));
  app.appendChild(mk('aside', { id: 'drawer-warroom', className: 'glass-drawer drawer-right drawer-wave4a hidden', role: 'dialog', 'aria-label': 'Live Multiplayer War-Room' }));
  app.appendChild(mk('aside', { id: 'drawer-scorecards', className: 'glass-drawer drawer-right drawer-wave4a hidden', role: 'dialog', 'aria-label': 'Maturity Scorecards and Executive Briefings' }));
  app.appendChild(mk('aside', { id: 'drawer-return-briefing', className: 'glass-drawer drawer-right hidden', role: 'dialog', 'aria-label': 'Return-to-Work Briefing', 'data-drawer': 'return-briefing' }));
  app.appendChild(mk('aside', { id: 'drawer-marketplace', className: 'glass-drawer drawer-right drawer-wave4a hidden', role: 'dialog', 'aria-label': 'Curated Extension Marketplace' }));
  app.appendChild(mk('aside', { id: 'drawer-sandbox', className: 'glass-drawer drawer-right drawer-wave4b hidden', role: 'dialog', 'aria-label': 'Pre-Merge Counterfactual Simulation Sandbox' }));
  app.appendChild(mk('aside', { id: 'drawer-diligence', className: 'glass-drawer drawer-right drawer-wave4b hidden', role: 'dialog', 'aria-label': 'M&A Technical Due Diligence, Sovereign Air-Gap and Partner Views' }));
  app.appendChild(mk('aside', { id: 'drawer-formal', className: 'glass-drawer drawer-right drawer-wave4b hidden', role: 'dialog', 'aria-label': 'Formal Verification Proof Strata, Federated PQ Graph and Strategic Outcomes' }));
  app.appendChild(mk('aside', { id: 'drawer-control-plane', className: 'glass-drawer drawer-right drawer-control-plane hidden', role: 'dialog', 'aria-label': 'Role-Aware Control and Access Plane' }));
  app.appendChild(mk('section', { id: 'company-constellation-panel', className: 'company-constellation-panel hidden', role: 'region', 'aria-label': 'Company Tech-Stack Constellation Plane' }));
  app.appendChild(mk('section', { id: 'day0-illumination-panel', className: 'day0-illumination-panel hidden', role: 'region', 'aria-label': 'Repository Auto-Illumination' }));
  app.appendChild(mk('aside', { id: 'inspector-panel', className: 'glass-inspector hidden', role: 'complementary', 'aria-label': 'Inspector' }));
  app.appendChild(mk('div', { id: 'amnion-backdrop', className: 'amnion-backdrop hidden', role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Amnion' }, [
    mk('div', { id: 'amnion-horizon', className: 'amnion-horizon' }),
  ]));
  app.appendChild(mk('div', { id: 'spotlight-backdrop', className: 'amnion-backdrop hidden', role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Quick Jump' }, [
    mk('div', { id: 'spotlight-card', className: 'dm-spotlight-card' }),
  ]));
  app.appendChild(mk('div', { id: 'shortcuts-backdrop', className: 'amnion-backdrop hidden', role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Keyboard Shortcuts' }, [
    mk('div', { id: 'shortcuts-card', className: 'dm-shortcuts-card' }),
  ]));
  app.appendChild(mk('div', { id: 'dm-workstation-tabstrip', className: 'dm-ws-tabstrip hidden', role: 'tablist', 'aria-label': 'Workstation Tabs' }));
  app.appendChild(mk('section', { id: 'dm-terminal-dock', className: 'dm-ws-terminal-dock hidden', role: 'region', 'aria-label': 'Repository Terminal', 'data-surface-kind': 'terminal' }));
  app.appendChild(mk('section', { id: 'dm-browser-dock', className: 'dm-ws-browser-dock hidden', role: 'region', 'aria-label': 'Isolated Browser Surface', 'data-surface-kind': 'browser' }));
  app.appendChild(mk('div', { id: 'dm-workstation-mode-pill', className: 'dm-ws-mode-pill hidden', role: 'status', 'aria-live': 'polite' }));
  app.appendChild(mk('div', { id: 'dm-target-hints-layer', className: 'dm-ws-hints-layer hidden', role: 'dialog', 'aria-label': 'Keyboard Target Hints' }));
  app.appendChild(mk('div', { id: 'dm-command-palette-backdrop', className: 'amnion-backdrop hidden', role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Command Palette' }, [
    mk('div', { id: 'dm-command-palette-card', className: 'dm-spotlight-card dm-ws-palette-card' }),
  ]));

  app.appendChild(mk('div', { id: 'settings-backdrop', className: 'amnion-backdrop dm-settings-backdrop hidden', role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Settings' }, [
    mk('div', { id: 'settings-modal', className: 'dm-settings-modal' }),
  ]));
  app.appendChild(mk('div', { id: 'load-error-veil', className: 'loading-veil hidden', role: 'alert', 'aria-live': 'assertive' }, [
    mk('div', { id: 'load-error-card', className: 'dm-load-error-card' }),
  ]));
  app.appendChild(mk('div', { id: 'loading-veil', className: 'loading-veil hidden', role: 'status', 'aria-live': 'polite' }, [
    mk('div', { className: 'loading-card' }, [
      mk('span', { className: 'loading-pulse', 'aria-hidden': 'true' }),
      mk('span', { id: 'loading-text', text: 'Loading repository\u2026' }),
    ]),
  ]));

  while (rootEl.firstChild) rootEl.removeChild(rootEl.firstChild);
  rootEl.appendChild(app);
  return app;
}



export function workspaceTreeRecords(store) {
  const historicalByPane = new Map();
  const revisionsByPane = new Map();
  return store.registry.listAll().filter((record) => {
    if (record.primitive_id.startsWith('historical_dependency:')) {
      if (!historicalByPane.has(record.pane_id)) {
        const graph = store.getPaneHistoricalDependencies?.(record.pane_id);
        historicalByPane.set(record.pane_id, graph?.status === 'observed'
          ? { revision: graph.revision, keys: new Set(graph.edges.map(({ key }) => key)) }
          : null);
      }
      const observed = historicalByPane.get(record.pane_id);
      return observed?.revision === record.revision_clock.source_rev &&
        observed.keys.has(record.metadata?.edgeKey);
    }
    if (!record.primitive_id.startsWith('mesh:')) return true;
    const pane = store.getPane(record.pane_id);
    if (pane?.representation !== 'mesh') return false;
    const epoch = pane.epochId || 'head';
    const slicePrefix = `mesh:${pane.paneId}:${pane.sliceId}:`;
    if (record.primitive_kind === 'genesis_anchor') return record.primitive_id.endsWith(`:${epoch}`);
    if (record.primitive_kind === 'hypothetical_cut') {
      return record.primitive_id.startsWith(`${slicePrefix}hypothetical_cut:`);
    }
    if (!record.primitive_id.startsWith(`${slicePrefix}${epoch}:`)) return false;
    if (!pane.epochId) return true;
    if (!revisionsByPane.has(pane.paneId)) {
      revisionsByPane.set(pane.paneId, store.getEpochDetail(pane.epochId)?.architecture_transformation?.revision_sha);
    }
    return record.revision_clock.source_rev === revisionsByPane.get(pane.paneId);
  });
}

function epochEndpoint(epoch) {
  const sha = epoch?.to_sha || epoch?.sha;
  return /^(?:[a-f0-9]{40}|[a-f0-9]{64})$/.test(sha || '') ? sha : '';
}

export function estateRevisionLabel(entry, model) {
  if (entry.head_short) return entry.head_short;
  const observed = model?.raw?.mesh?.revision?.sha;
  if (entry.repo_key === model?.repoKey && /^(?:[a-f0-9]{40}|[a-f0-9]{64})$/.test(observed || '')) {
    return observed.slice(0, 8);
  }
  return 'Revision unavailable';
}

const TREE_PAGE_SIZE = 60;

export function workspaceTreePage(records, query, requestedPage) {
  const term = query.trim().toLowerCase();
  const matches = term ? records.filter((record) =>
    [record.title, record.primitive_kind, record.primitive_id].some((value) => value?.toLowerCase().includes(term))) : records;
  const pageCount = Math.max(1, Math.ceil(matches.length / TREE_PAGE_SIZE));
  const index = Math.min(Math.max(0, requestedPage), pageCount - 1);
  const offset = index * TREE_PAGE_SIZE;
  return { index, pageCount, offset, matchCount: matches.length, records: matches.slice(offset, offset + TREE_PAGE_SIZE) };
}

export function mountWorkspace({
  rootEl,
  adapter,
  initialRepoId = '',
  initialView = '',
  theme = 'dark',
  hostMenuActions = null,
  estateSwitchers = null,
  hostIdentity = null,
  buildInfo = null,
  onLocalTeamSharing = null,
  onAddRepositories = null,
  onReorderRepositories = null,
  onRemoveRepository = null,
  onSelectRepo = null,
  onThemeChange = null,
  proIntentStorage = null,
  exposeDiagnostics = false,
} = {}) {
  if (!rootEl) throw new Error('mountWorkspace requires a rootEl container');
  const doc = rootEl.ownerDocument || document;
  const win = doc.defaultView || window;
  const lifecycle = new AbortController();
  const listen = (target, type, fn, opts = {}) => {
    if (target && typeof target.addEventListener === 'function') {
      target.addEventListener(type, fn, { ...opts, signal: lifecycle.signal });
    }
  };

  const appRoot = buildWorkspaceSkeleton(doc, rootEl);
  const $id = (id) => appRoot.querySelector(`#${id}`);
  const glidingPills = createGlidingPillController({ win });
  const affectiveSurfaces = installAffectiveSurfaceDelegation(appRoot, { win, signal: lifecycle.signal });
  let inspectorRevealCtrl = null;

  function el(tag, className = '', text = null) {
    const node = doc.createElement(tag);
    if (className) node.className = className;
    if (text !== null && text !== undefined) node.textContent = String(text);
    return node;
  }

  const initialRepo = String(initialRepoId || '');
  const surface = adapter?.surface || adapter?.getCapabilities?.()?.surface;
  const workspaceLaunch = ['local_desktop', 'cloud_hosted', 'browser_github'].includes(surface);
  const hasPerspective = String(win?.location?.hash || '').startsWith('#dm=');
  const startInGalaxy = !initialRepo && !hasPerspective &&
    (initialView === 'galaxy' || (!initialView && workspaceLaunch));
  const store = new WorkspaceStore({
    adapter,
    initialRepo,
    initialView: startInGalaxy ? 'galaxy' : 'repo',
    theme: theme === 'light' ? 'light' : 'dark',
  });

  appRoot.dataset.theme = store.theme;
  const isNativeDesktopHost = Boolean(win?.webkit?.messageHandlers || typeof win?.darkmatterDesktopBuild === 'string');
  if (isNativeDesktopHost) {
    appRoot.dataset.nativeDesktop = 'true';
  }

  const btnBrand = $id('btn-brand');
  const capabilityBanner = $id('capability-banner');

  function discoveryMetaForStatus(status) {
    switch (String(status || '').trim()) {
      case 'missing_root':
        return { badge: 'MISSING DIRECTORY', label: 'Project directory not found' };
      case 'unreadable_root':
        return { badge: 'UNREADABLE DIRECTORY', label: 'Project directory could not be read' };
      case 'empty':
        return { badge: 'EMPTY FOLDER', label: 'No repositories found yet' };
      case 'partial_error':
        return { badge: 'PARTIAL DISCOVERY', label: 'Some project directories could not be read' };
      default:
        return null;
    }
  }

  function appendDiscoveryDetails(parent, discovery) {
    if (!parent || !discovery || typeof discovery !== 'object') return;
    const scanned = Array.isArray(discovery.scanned_paths) ? discovery.scanned_paths.filter(Boolean) : [];
    if (scanned.length > 0) {
      parent.appendChild(el('p', 'dm-discovery-scanned', `Scanned: ${scanned.join(', ')}`));
    }
    const issues = Array.isArray(discovery.issues) ? discovery.issues : [];
    if (issues.length > 0) {
      const list = el('ul', 'dm-discovery-issues');
      for (const issue of issues.slice(0, 6)) {
        const text = String(issue?.message || issue?.path || issue?.code || '').trim();
        if (text) list.appendChild(el('li', 'dm-discovery-issue-item', text));
      }
      if (list.childNodes.length > 0) parent.appendChild(list);
    }
    const explicitCmd = String(discovery.recovery?.explicit_repo_cmd || 'darkmatter --repo "/path/to/project"').trim();
    parent.appendChild(el('p', 'dm-discovery-recovery', `Read-only recovery: choose another folder or run ${explicitCmd}. Nothing is initialized or uploaded.`));
    parent.appendChild(createMachinedCopyBar({
      doc,
      win,
      text: explicitCmd,
      kind: 'command',
      compact: true,
      ariaLabel: `Copy read-only recovery command: ${explicitCmd}`,
      extraClass: 'dm-discovery-copybar',
    }));
  }

  function renderCapabilityBanner() {
    capabilityBanner.replaceChildren();
    const discovery = store.discovery;
    const status = String(discovery?.status || '').trim();
    const showPartial = status === 'partial_error' && store.estate.length > 0;
    const showZeroState = (status === 'missing_root' || status === 'unreadable_root' || status === 'empty')
      && store.estate.length === 0 && !uiState.loadError;
    const meta = (showPartial || showZeroState) ? discoveryMetaForStatus(status) : null;
    if (!meta) {
      capabilityBanner.classList.add('hidden');
      return;
    }
    capabilityBanner.classList.remove('hidden');
    capabilityBanner.dataset.discoveryStatus = status;
    const box = el('div', 'dm-discovery-banner');
    box.setAttribute('role', status === 'empty' ? 'status' : 'alert');
    box.appendChild(el('strong', 'dm-discovery-badge', meta.badge));
    box.appendChild(el('span', 'dm-discovery-summary', String(discovery.summary || meta.label)));
    appendDiscoveryDetails(box, discovery);
    if (typeof win.webkit?.messageHandlers?.chooseProjectFolder?.postMessage === 'function') {
      const chooseBtn = el('button', 'dm-load-error-btn', 'Choose folder');
      chooseBtn.type = 'button';
      chooseBtn.dataset.discoveryAction = 'choose-folder';
      chooseBtn.addEventListener('click', () => {
        win.webkit.messageHandlers.chooseProjectFolder.postMessage(null);
      });
      box.appendChild(chooseBtn);
    }
    capabilityBanner.appendChild(box);
  }

  const stageGrid = $id('stage-grid');
  const btnConstellation = $id('btn-constellation');
  const btnEstate = $id('btn-estate');
  const estatePulse = $id('estate-pulse');
  const estateLabel = $id('estate-label');
  const estateRev = $id('estate-rev');
  const btnSlice = $id('btn-slice');
  const sliceLabel = $id('slice-label');
  const sliceBadge = $id('slice-badge');
  const btnIsolate = $id('btn-isolate');
  const isolateLabel = $id('isolate-label');
  const isolateBadge = $id('isolate-badge');
  const btnIsolateClear = $id('btn-isolate-clear');
  const btnRolePerspective = $id('btn-role-perspective');
  const rolePerspectiveLabel = $id('role-perspective-label');
  const contextBannerWrap = $id('context-banner-wrap');
  const localTeamSharingBanner = $id('local-team-sharing-banner');
  const observerAccessBanner = $id('observer-access-banner');
  const popoverActionGuidance = $id('popover-action-guidance');
  let localSharingBannerDismissed = false;

  const btnCompare = $id('btn-compare');
  const btnAddPane = $id('btn-add-pane');
  const btnReintegrate = $id('btn-reintegrate');
  const btnInvestigations = $id('btn-investigations');
  const btnTree = $id('btn-tree');
  const proDiscoveryPill = $id('dm-pro-discovery-pill');
  const btnProDiscoveryOpen = $id('btn-pro-discovery-open');
  const btnProDiscoveryDismiss = $id('btn-pro-discovery-dismiss');
  const btnHostMenu = $id('btn-host-menu');
  const dmUserAvatar = $id('dm-user-avatar');
  const btnShortcuts = $id('btn-shortcuts');

  const reprSegment = $id('repr-segment');
  const btnAmnion = $id('btn-amnion');
  const btnAmnionMic = $id('btn-amnion-mic');
  const amnionMicLabel = $id('amnion-mic-label');
  const amnionThreadBadge = $id('amnion-active-thread-badge');
  const liveCallPill = $id('dm-live-call-pill');
  const liveCallLabel = $id('dm-live-call-label');
  const amnionVoiceWhisper = $id('amnion-voice-whisper');
  const stashedTrayWrap = $id('dm-stashed-tray');
  const btnStashedTray = $id('btn-stashed-tray');
  const stashedTrayDot = $id('stashed-tray-dot');
  const stashedTrayCount = $id('stashed-tray-count');
  const popoverStashedTray = $id('popover-stashed-tray');
  const viewGuideDock = $id('view-guide-dock');
  const popoverLensExplorer = $id('popover-lens-explorer');
  const popoverCockpits = $id('popover-cockpits');
  const cameraPresetPill = $id('camera-preset-pill');
  const btnCameraPresets = $id('btn-camera-presets');
  const cameraPresetSlots = $id('camera-preset-slots');
  const popoverCameraPresets = $id('popover-camera-presets');
  const btnViewLayers = $id('btn-view-layers');
  const viewLayersBadge = $id('view-layers-badge');
  const popoverViewLayers = $id('popover-view-layers');
  const btnViewGuide = $id('btn-view-guide');
  const viewGuideDot = $id('view-guide-dot');
  const popoverViewGuide = $id('popover-view-guide');

  const popoverEstate = $id('popover-estate');
  const popoverSlice = $id('popover-slice');
  const popoverIsolate = $id('popover-isolate');
  const popoverInvestigations = $id('popover-investigations');
  const popoverHostMenu = $id('popover-host-menu');
  const drawerTree = $id('drawer-tree');
  const drawerExtensions = $id('drawer-extensions');
  const popoverRolePerspective = $id('popover-role-perspective');
  const drawerIntentPlane = $id('drawer-intent-plane');
  const drawerPRWorkbench = $id('drawer-pr-workbench');
  const drawerSecurityLens = $id('drawer-security-lens');
  const drawerInquisitionCockpit = $id('drawer-inquisition-cockpit');
  const drawerSteeringCockpit = $id('drawer-steering-cockpit');
  const drawerIdentityCockpit = $id('drawer-identity-cockpit');
  const drawerWarRoom = $id('drawer-warroom');
  const drawerScorecards = $id('drawer-scorecards');
  const drawerReturnBriefing = $id('drawer-return-briefing');
  const drawerMarketplace = $id('drawer-marketplace');
  const drawerSandbox = $id('drawer-sandbox');
  const drawerDiligence = $id('drawer-diligence');
  const drawerFormal = $id('drawer-formal');
  const drawerControlPlane = $id('drawer-control-plane');
  const companyConstellationPanel = $id('company-constellation-panel');
  const day0Panel = $id('day0-illumination-panel');
  const inspectorPanel = $id('inspector-panel');
  const amnionBackdrop = $id('amnion-backdrop');
  const amnionHorizon = $id('amnion-horizon');
  const spotlightBackdrop = $id('spotlight-backdrop');
  const spotlightCard = $id('spotlight-card');
  const shortcutsBackdrop = $id('shortcuts-backdrop');
  const shortcutsCard = $id('shortcuts-card');
  const settingsBackdrop = $id('settings-backdrop');
  const settingsModal = $id('settings-modal');
  const loadErrorVeil = $id('load-error-veil');
  const loadErrorCard = $id('load-error-card');
  const loadingVeil = $id('loading-veil');
  const loadingText = $id('loading-text');





  let proState = restoreDarkmatterProPurchaseIntent(
    proIntentStorage,
    createDarkmatterProControllerState({
      airGapEnforced: Boolean(adapter?.getCapabilities?.()?.airGapEnforced || adapter?.airGapEnforced),
    })
  );

  let actionGuidanceOpen = false;
  let actionGuidanceTriggerEl = null;
  let actionGuidanceSpec = null;

  const initialCaps = adapter?.getCapabilities?.() || {};
  const sharedAccessCoordinator = createSharedAccessCoordinator({
    initialState: createSharedAccessControllerState({
      repository: initialCaps.repository || '',
      organization: initialCaps.organization || '',
      account: initialCaps.account || '',
      source: surface === 'hosted_web' || surface === 'cloud_hosted' ? 'shared' : (initialCaps.cloudStatus === 'shared' ? 'shared' : 'local'),
      role: initialCaps.verifiedRole || initialCaps.role || 'none',
      roleVerified: Boolean(initialCaps.roleVerified || initialCaps.verifiedRole),
      canManageSeats: Boolean(initialCaps.canManageSeats || initialCaps.isAdmin),
      isAdmin: Boolean(initialCaps.isAdmin),
      orgFunded: Boolean(initialCaps.orgFunded),
      priorPurchaser: Boolean(initialCaps.priorPurchaser),
      promotionalSuppressed: Boolean(initialCaps.promotionalSuppressed),
      airGapEnforced: Boolean(initialCaps.airGapEnforced || adapter?.airGapEnforced),
      offline: Boolean(initialCaps.offline),
      requestDestination: initialCaps.requestDestination || '',
      requestStatus: initialCaps.requestStatus || 'idle',
      requestAvailable: initialCaps.requestAvailable !== false,
    }),
    requestContributorAccess: typeof adapter?.requestContributorAccess === 'function'
      ? (req) => adapter.requestContributorAccess({ repoId: store.repoKey, ...req, signal: lifecycle.signal })
      : null,
    onStateChange() {
      syncProDiscoveryPill();
      renderObserverAccessBanner();
      renderLocalTeamSharingBanner();
      if (actionGuidanceOpen && actionGuidanceSpec) {
        const refreshed = evaluateUnavailableActionGuidance({
          actionId: actionGuidanceSpec.actionId,
          actionLabel: actionGuidanceSpec.actionLabel,
          surface,
          accessState: sharedAccessCoordinator.getState(),
          reasonOverride: actionGuidanceSpec.reasonOverride || '',
          hasLocalCheckout: surface === 'local_desktop',
        });
        if (!refreshed.blocked) {
          closeActionGuidancePopover({ restoreFocus: false });
        } else {
          renderActionGuidancePopover(refreshed);
        }
      }
      if (store.selectedRecord) renderInspector();
      syncAccountSurfaces();
    },
  });

  function getLocalTeamSharingView({ ignoreDismissed = false } = {}) {
    return evaluateLocalTeamSharingBanner({
      surface,
      repoBackend: proState.repoBackend,
      verifiedEnrolled: proState.detectedRepoEnrolled,
      accessState: sharedAccessCoordinator.getState(),
      dismissed: ignoreDismissed ? false : localSharingBannerDismissed,
      loading: Boolean(store.loading || (loadingVeil && !loadingVeil.classList.contains('hidden'))),
      hasHandler: typeof onLocalTeamSharing === 'function',
    });
  }

  function renderLocalTeamSharingBanner() {
    const view = getLocalTeamSharingView();
    appRoot.setAttribute('data-workspace-source', view.workspaceSource);
    if (!localTeamSharingBanner) return;
    localTeamSharingBanner.replaceChildren();
    if (!view.visible) {
      localTeamSharingBanner.classList.add('hidden');
      localTeamSharingBanner.setAttribute('data-workspace-source', view.workspaceSource);
      return;
    }

    localTeamSharingBanner.classList.remove('hidden');
    localTeamSharingBanner.setAttribute('data-workspace-source', 'local');

    const copyWrap = el('div', 'local-sharing-banner-copy');
    const badge = el('span', 'local-sharing-banner-badge', view.sourceLabel);
    badge.setAttribute('data-local-sharing-source', 'local');
    copyWrap.appendChild(badge);
    const msg = el('span', 'local-sharing-banner-text', view.text);
    msg.setAttribute('data-local-sharing-text', 'true');
    copyWrap.appendChild(msg);
    localTeamSharingBanner.appendChild(copyWrap);

    const actionWrap = el('div', 'local-sharing-banner-actions');
    const shareBtn = el('button', 'dm-team-sharing-trigger local-sharing-banner-btn', view.actionLabel);
    shareBtn.type = 'button';
    shareBtn.setAttribute('data-local-team-sharing', 'workspace');
    shareBtn.setAttribute('aria-haspopup', 'dialog');
    shareBtn.addEventListener('click', () => {
      if (typeof onLocalTeamSharing === 'function') {
        onLocalTeamSharing(shareBtn, { context: 'workspace', sourceLabel: view.sourceLabel });
      }
    });
    actionWrap.appendChild(shareBtn);

    const dismissBtn = el('button', 'local-sharing-banner-dismiss', '\u00d7');
    dismissBtn.type = 'button';
    dismissBtn.setAttribute('aria-label', 'Dismiss local workspace sharing notice');
    dismissBtn.setAttribute('data-local-sharing-dismiss', 'true');
    dismissBtn.addEventListener('click', () => {
      localSharingBannerDismissed = true;
      renderLocalTeamSharingBanner();
      btnEstate?.focus?.({ preventScroll: true });
    });
    actionWrap.appendChild(dismissBtn);
    localTeamSharingBanner.appendChild(actionWrap);
  }

  function renderObserverAccessBanner() {
    if (!observerAccessBanner) return;
    const st = sharedAccessCoordinator.getState();
    const view = evaluateObserverBanner(st);
    observerAccessBanner.replaceChildren();
    if (!view.visible) {
      observerAccessBanner.classList.add('hidden');
      observerAccessBanner.removeAttribute('data-role');
      observerAccessBanner.removeAttribute('data-request-status');
      return;
    }

    observerAccessBanner.classList.remove('hidden');
    observerAccessBanner.setAttribute('data-role', 'observer');
    observerAccessBanner.setAttribute('data-request-status', st.requestStatus);

    const copyWrap = el('div', 'observer-banner-copy');
    const badge = el('span', 'observer-banner-badge', view.statusBadge || 'Observer');
    badge.setAttribute('data-observer-badge', 'true');
    copyWrap.appendChild(badge);

    if (view.repository) {
      const repoTag = el('span', 'observer-banner-repo mono', view.repository);
      repoTag.setAttribute('data-observer-repo', view.repository);
      copyWrap.appendChild(repoTag);
    }

    const msg = el('span', 'observer-banner-text', view.text);
    msg.setAttribute('data-observer-text', 'true');
    copyWrap.appendChild(msg);

    if (view.statusDetail) {
      const detail = el('span', 'observer-banner-detail', view.statusDetail);
      detail.setAttribute('data-observer-detail', 'true');
      copyWrap.appendChild(detail);
    }
    observerAccessBanner.appendChild(copyWrap);

    const actionWrap = el('div', 'observer-banner-actions');
    if (view.actionKind !== 'none' && view.actionLabel) {
      const btn = el('button', 'observer-banner-btn', view.actionLabel);
      btn.type = 'button';
      btn.disabled = Boolean(view.actionDisabled);
      btn.setAttribute('data-observer-action', view.actionKind);
      btn.addEventListener('click', () => {
        if (view.actionKind === 'review_seats') {
          triggerSeatManagement();
        } else {
          triggerContributorAccessRequest({ explicitHumanClick: true });
        }
      });
      actionWrap.appendChild(btn);
    }
    observerAccessBanner.appendChild(actionWrap);
  }

  function triggerSeatManagement() {
    if (typeof adapter?.openSeatManagement === 'function') {
      Promise.resolve(adapter.openSeatManagement({ repoId: store.repoKey, signal: lifecycle.signal }))
        .then((res) => {
          if (res?.url && isAllowedDarkmatterExternalUrl(res.url)) {
            openExternalProUrl(res.url);
          } else {
            openSettingsModal(true, 'billing');
          }
        })
        .catch(() => openSettingsModal(true, 'billing'));
      return;
    }
    openSettingsModal(true, 'billing');
  }

  function triggerContributorAccessRequest({ explicitHumanClick = true } = {}) {
    return sharedAccessCoordinator.submitContributorRequest({ explicitHumanClick: Boolean(explicitHumanClick) });
  }

  function positionActionGuidancePopover(triggerEl) {
    if (!popoverActionGuidance) return;
    if (!triggerEl || typeof triggerEl.getBoundingClientRect !== 'function') {
      popoverActionGuidance.style.top = '';
      popoverActionGuidance.style.left = '';
      return;
    }
    const rect = triggerEl.getBoundingClientRect();
    const vw = Number(win?.innerWidth || 1024);
    const vh = Number(win?.innerHeight || 768);
    const maxW = Math.min(360, Math.max(240, vw - 24));
    const left = Math.max(12, Math.min(rect.left, vw - maxW - 12));
    const top = Math.max(56, Math.min(rect.bottom + 8, vh - 220));
    popoverActionGuidance.style.left = `${Math.round(left)}px`;
    popoverActionGuidance.style.top = `${Math.round(top)}px`;
  }

  function renderActionGuidancePopover(guidance) {
    if (!popoverActionGuidance || !guidance) return;
    popoverActionGuidance.replaceChildren();
    popoverActionGuidance.setAttribute('data-guidance-reason', guidance.reason);
    popoverActionGuidance.setAttribute('data-guidance-action', guidance.actionId);

    const head = el('div', 'pop-header');
    head.appendChild(el('span', 'pop-title', guidance.title));
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Dismiss explanation');
    closeBtn.setAttribute('data-guidance-close', 'true');
    closeBtn.addEventListener('click', () => closeActionGuidancePopover({ restoreFocus: true }));
    head.appendChild(closeBtn);
    popoverActionGuidance.appendChild(head);

    const body = el('div', 'action-guidance-body');
    const exp = el('p', 'action-guidance-text', guidance.explanation);
    exp.setAttribute('data-guidance-explanation', 'true');
    body.appendChild(exp);

    if (guidance.localNote) {
      const localNote = el('p', 'action-guidance-local-note', guidance.localNote);
      localNote.setAttribute('data-guidance-local-note', 'true');
      body.appendChild(localNote);
    }

    if (guidance.destination && guidance.recommendsSeat) {
      const dest = el('div', 'action-guidance-meta', `Destination: ${guidance.destination}`);
      dest.setAttribute('data-guidance-destination', guidance.destination);
      body.appendChild(dest);
    }

    if (guidance.statusLine) {
      const stEl = el('div', 'action-guidance-status', guidance.statusLine);
      stEl.setAttribute('data-guidance-status', 'true');
      body.appendChild(stEl);
    }

    const footer = el('div', 'action-guidance-actions');
    if (guidance.ctaKind && guidance.ctaKind !== 'none' && guidance.ctaLabel) {
      const cta = el('button', 'host-menu-item is-primary action-guidance-cta', guidance.ctaLabel);
      cta.type = 'button';
      cta.disabled = Boolean(guidance.ctaDisabled);
      cta.setAttribute('data-guidance-cta', guidance.ctaKind);
      cta.addEventListener('click', () => {
        if (guidance.ctaKind === 'request_contributor') {
          triggerContributorAccessRequest({ explicitHumanClick: true });
        } else if (guidance.ctaKind === 'review_seats') {
          closeActionGuidancePopover({ restoreFocus: false });
          triggerSeatManagement();
        } else if (guidance.ctaKind === 'refresh_status') {
          refreshProStatus();
        }
      });
      footer.appendChild(cta);
    }

    const dismissBtn = el('button', 'host-menu-item action-guidance-dismiss', 'Dismiss');
    dismissBtn.type = 'button';
    dismissBtn.setAttribute('data-guidance-dismiss', 'true');
    dismissBtn.addEventListener('click', () => closeActionGuidancePopover({ restoreFocus: true }));
    footer.appendChild(dismissBtn);

    body.appendChild(footer);
    popoverActionGuidance.appendChild(body);
  }

  function openActionGuidancePopover({
    triggerEl = null,
    actionId = '',
    actionLabel = '',
    reasonOverride = '',
  } = {}) {
    const st = sharedAccessCoordinator.getState();
    const guidance = evaluateUnavailableActionGuidance({
      actionId,
      actionLabel,
      surface,
      accessState: st,
      reasonOverride,
      hasLocalCheckout: surface === 'local_desktop',
    });
    if (!guidance.blocked) return guidance;

    sharedAccessCoordinator.recordBlockedAttempt(guidance.actionId);
    actionGuidanceTriggerEl = triggerEl || doc.activeElement || null;
    actionGuidanceSpec = { actionId: guidance.actionId, actionLabel: guidance.actionLabel, reasonOverride };
    actionGuidanceOpen = true;
    renderActionGuidancePopover(guidance);
    positionActionGuidancePopover(actionGuidanceTriggerEl);
    popoverActionGuidance?.classList.remove('hidden');
    if (actionGuidanceTriggerEl && typeof actionGuidanceTriggerEl.setAttribute === 'function') {
      actionGuidanceTriggerEl.setAttribute('aria-expanded', 'true');
      actionGuidanceTriggerEl.setAttribute('aria-controls', 'popover-action-guidance');
    }
    popoverActionGuidance?.focus?.({ preventScroll: true });
    return guidance;
  }

  function closeActionGuidancePopover({ restoreFocus = true } = {}) {
    if (!actionGuidanceOpen && popoverActionGuidance?.classList.contains('hidden')) return;
    const prevTrigger = actionGuidanceTriggerEl;
    actionGuidanceOpen = false;
    actionGuidanceSpec = null;
    actionGuidanceTriggerEl = null;
    if (popoverActionGuidance) {
      popoverActionGuidance.classList.add('hidden');
      popoverActionGuidance.replaceChildren();
    }
    if (prevTrigger && typeof prevTrigger.setAttribute === 'function') {
      prevTrigger.setAttribute('aria-expanded', 'false');
    }
    if (restoreFocus && prevTrigger && typeof prevTrigger.focus === 'function') {
      prevTrigger.focus({ preventScroll: true });
    }
  }

  function applySharedAccessPayload(payload) {
    const prevGen = sharedAccessCoordinator.getState().contextGeneration;
    const next = sharedAccessCoordinator.reconcile(payload);
    if (next.contextGeneration !== prevGen) {
      closeActionGuidancePopover({ restoreFocus: false });
    }
    return next;
  }

  function isProTargetRepoEnrolled(targetRepo) {
    const slug = String(targetRepo || '').trim();
    if (!proState.authenticated || !isValidDarkmatterRepoSlug(slug)) return false;
    return proState.enrolledRepos.some((r) => r.toLowerCase() === slug.toLowerCase());
  }

  function syncProDiscoveryPill() {
    renderLocalTeamSharingBanner();
    if (!proDiscoveryPill) return;
    const accessState = sharedAccessCoordinator.getState();
    const show = shouldShowLocalProDiscovery({
      surface,
      repoBackend: proState.repoBackend,
      verifiedEnrolled: proState.detectedRepoEnrolled,
      airGapEnforced: proState.airGapBlocked,
      dismissed: proState.discoveryDismissed,
      verifiedRole: accessState.roleVerified ? accessState.role : '',
      promotionalSuppressed: Boolean(accessState.promotionalSuppressed || proState.promotionalSuppressed),
      priorPurchaser: Boolean(accessState.priorPurchaser || proState.priorPurchaser || proState.settlementVerified),
    });
    proDiscoveryPill.classList.toggle('hidden', !show);
  }

  function openExternalProUrl(url, { preferAccountBridge = false } = {}) {
    if (!isAllowedDarkmatterExternalUrl(url)) return false;
    const accountBridge = win.webkit?.messageHandlers?.openDarkmatterAccount;
    if (preferAccountBridge && url === DARKMATTER_PRO_BASE_URL && typeof accountBridge?.postMessage === 'function') {
      accountBridge.postMessage(null);
      return true;
    }
    if (typeof win.open === 'function') {
      win.open(url, '_blank', 'noopener,noreferrer');
      return true;
    }
    if (typeof doc.createElement === 'function') {
      const link = doc.createElement('a');
      link.href = url;
      link.target = '_blank';
      link.rel = 'noopener noreferrer';
      if (typeof link.click === 'function') {
        link.click();
        return true;
      }
    }
    if (typeof accountBridge?.postMessage === 'function') {
      accountBridge.postMessage(null);
      return true;
    }
    return false;
  }

  function syncAccountSurfaces() {
    if (uiState.hostMenuOpen) renderHostMenuPopover();
    if (uiState.settingsOpen) renderSettingsModal();
    syncUserAvatarButton();
  }

  async function ensureProNetworkAllowed() {
    if (proState.airGapBlocked) return false;
    if (proState.healthChecked) return !proState.airGapBlocked;
    if (typeof adapter.fetchHealth === 'function') {
      const health = await Promise.resolve()
        .then(() => adapter.fetchHealth({ signal: lifecycle.signal }))
        .catch(() => null);
      if (lifecycle.signal.aborted) return false;
      if (health && typeof health === 'object') {
        runtimeHealthMeta = health;
      }
      if (!health || health.status !== 'ok' || health.air_gap_enforced !== false || health.remote_view_enabled) {
        proState.airGapBlocked = true;
        proState.healthChecked = true;
        proState.error = 'Web access unavailable in this workspace (air-gap or remote-view policy active).';
        syncProDiscoveryPill();
        syncAccountSurfaces();
        return false;
      }
      proState.healthChecked = true;
    }
    return true;
  }

  async function refreshProStatus() {
    if (proState.loading || proState.airGapBlocked) return;
    const allowed = await ensureProNetworkAllowed();
    if (!allowed) return;
    if (typeof adapter.fetchCloudStatus !== 'function') {
      proState.error = 'Cloud status adapter is unavailable in this session.';
      syncAccountSurfaces();
      return;
    }
    proState.loading = true;
    proState.error = '';
    syncAccountSurfaces();
    try {
      const payload = await adapter.fetchCloudStatus({ repoId: store.repoId, signal: lifecycle.signal });
      if (lifecycle.signal.aborted) return;
      proState = reconcileDarkmatterProStatus(proState, payload, { storage: proIntentStorage });
      if (proState.authenticated) proState.awaitingBrowserReturn = false;
      if (payload && typeof payload === 'object') {
        applySharedAccessPayload({
          repository: payload.detected_repo || proState.detectedRepo,
          organization: payload.organization || '',
          account: payload.account || '',
          source: payload.repo_backend_is_cloud ? 'shared' : 'local',
          role: payload.verified_role ?? payload.workspace_role ?? payload.role,
          roleVerified: payload.role_verified ?? Boolean(payload.verified_role),
          isAdmin: payload.is_admin ?? payload.can_manage_seats,
          canManageSeats: payload.can_manage_seats ?? payload.is_admin,
          orgFunded: payload.org_funded,
          priorPurchaser: payload.prior_purchaser !== undefined ? payload.prior_purchaser : proState.priorPurchaser,
          promotionalSuppressed: payload.promotional_suppressed !== undefined ? payload.promotional_suppressed : proState.promotionalSuppressed,
          requestDestination: payload.request_destination,
          requestStatus: payload.request_status,
          requestId: payload.request_id,
          requestMessage: payload.request_message,
          requestAvailable: payload.request_available,
          offline: false,
          stale: false,
          loading: false,
        });
      }
    } catch (err) {
      if (lifecycle.signal.aborted) return;
      proState.loading = false;
      if (err?.status === 403 && (err?.code === 'unsupported_in_air_gap' || String(err?.message || '').toLowerCase().includes('air-gap'))) {
        proState.airGapBlocked = true;
      }
      proState.error = err?.message || 'Unable to check Darkmatter Pro status. Your selections were preserved.';
    }
    syncProDiscoveryPill();
    syncAccountSurfaces();
    if (uiState.estateOpen) renderEstatePopover();
  }

  let signInWatchTimer = null;
  const scheduleTimer = (fn, ms) => (typeof win.setTimeout === 'function' ? win.setTimeout(fn, ms) : setTimeout(fn, ms));
  const cancelTimer = (id) => (typeof win.clearTimeout === 'function' ? win.clearTimeout(id) : clearTimeout(id));
  function stopSignInWatch() {
    if (signInWatchTimer !== null) cancelTimer(signInWatchTimer);
    signInWatchTimer = null;
  }
  lifecycle.signal.addEventListener?.('abort', stopSignInWatch);
  function startSignInWatch() {
    stopSignInWatch();
    const deadline = Date.now() + 5 * 60 * 1000;
    const tick = async () => {
      signInWatchTimer = null;
      if (lifecycle.signal.aborted || !proState.awaitingBrowserReturn) return;
      try {
        const payload = await adapter.fetchCloudStatus({ repoId: store.repoId, signal: lifecycle.signal });
        if (lifecycle.signal.aborted) return;
        if (payload && payload.authenticated && payload.account_session === true) {
          proState.awaitingBrowserReturn = false;
          await refreshProStatus();
          proState.notice = proState.account ? `Signed in with GitHub as @${proState.account}.` : 'Signed in with GitHub.';
          syncAccountSurfaces();
          return;
        }
      } catch (_) {}
      if (Date.now() < deadline) {
        signInWatchTimer = scheduleTimer(tick, 2500);
      } else {
        proState.awaitingBrowserReturn = false;
        proState.notice = 'GitHub sign-in was not completed. Try again whenever you are ready.';
        syncAccountSurfaces();
      }
    };
    signInWatchTimer = scheduleTimer(tick, 2500);
  }

  async function signOutGitHubAccount() {
    if (typeof adapter.signOutCloudAccount !== 'function') return;
    stopSignInWatch();
    try {
      await adapter.signOutCloudAccount({ signal: lifecycle.signal });
    } catch (err) {
      if (lifecycle.signal.aborted) return;
      proState.error = err?.message || 'Sign-out failed. Try again.';
      syncAccountSurfaces();
      return;
    }
    if (lifecycle.signal.aborted) return;
    clearDarkmatterProPurchaseIntent(proIntentStorage);
    proState = createDarkmatterProControllerState({ airGapEnforced: proState.airGapBlocked });
    proState.healthChecked = true;
    proState.notice = 'Signed out. Darkmatter keeps working locally.';
    syncProDiscoveryPill();
    syncAccountSurfaces();
    await refreshProStatus();
  }

  async function requestGitHubAccountSync() {
    if (typeof adapter.syncCloudAccount !== 'function') return;
    try {
      await adapter.syncCloudAccount({ signal: lifecycle.signal });
      if (proState.accountSync) proState.accountSync = { ...proState.accountSync, status: 'syncing' };
      syncAccountSurfaces();
      scheduleTimer(() => { if (!lifecycle.signal.aborted) refreshProStatus(); }, 4000);
    } catch (err) {
      if (lifecycle.signal.aborted) return;
      proState.error = err?.message || 'Sync could not start. Try again.';
      syncAccountSurfaces();
    }
  }

  async function restoreGitHubAccountSession() {
    if (typeof adapter.fetchCloudAccount !== 'function' || proState.airGapBlocked) return;
    try {
      const payload = await adapter.fetchCloudAccount({ signal: lifecycle.signal });
      if (lifecycle.signal.aborted || !payload || payload.account_session !== true) return;
      proState = reconcileDarkmatterProStatus(proState, { ...payload, detected_repo: proState.detectedRepo, repo_backend: proState.repoBackend });
      proState.checked = false;
      syncAccountSurfaces();
    } catch (_) {}
  }

  async function startProSignIn() {
    if (proState.loading || proState.airGapBlocked) return;
    const allowed = await ensureProNetworkAllowed();
    if (!allowed) return;
    if (typeof adapter.startCloudLogin !== 'function') {
      proState.error = 'Sign-in adapter is unavailable in this session.';
      syncAccountSurfaces();
      return;
    }
    proState.loading = true;
    proState.error = '';
    proState.notice = '';
    syncAccountSurfaces();
    try {
      const res = await adapter.startCloudLogin({ repoId: store.repoId, signal: lifecycle.signal });
      if (lifecycle.signal.aborted) return;
      proState.loading = false;
      const authUrl = String(res?.authorize_url || '').trim();
      if (authUrl && isAllowedDarkmatterExternalUrl(authUrl)) {
        proState.awaitingBrowserReturn = true;
        proState.notice = 'Complete GitHub sign-in in your browser. Darkmatter updates automatically when you return.';
        if (res?.opened_by_host !== true && !openExternalProUrl(authUrl)) {
          proState.awaitingBrowserReturn = false;
          proState.error = 'Darkmatter could not open your browser for GitHub sign-in.';
        } else {
          startSignInWatch();
        }
      } else if (res?.status === 'authenticated') {
        proState.notice = 'Already signed in to Darkmatter Pro.';
        await refreshProStatus();
        return;
      } else {
        proState.error = res?.notice || 'Sign-in could not start. Retry in a moment.';
      }
    } catch (err) {
      if (lifecycle.signal.aborted) return;
      proState.loading = false;
      proState.error = err?.message || 'Unable to start GitHub sign-in. Your selections were preserved.';
    }
    syncAccountSurfaces();
  }

  async function openProCheckout() {
    if (proState.airGapBlocked) return;
    const activation = evaluateDarkmatterProActivation(proState);
    if (activation.blockDuplicatePurchase) {
      proState.error = '';
      proState.notice = activation.noDuplicateChargeNotice;
      syncAccountSurfaces();
      return;
    }
    const plan = validateDarkmatterProSeatPlan({
      repository: proState.selectedRepo || proState.detectedRepo,
      seats: proState.contributors,
      observers: proState.observers,
      billing: proState.cadence,
      repos: proState.repos,
    });
    if (!plan.valid) {
      proState.error = plan.error;
      syncAccountSurfaces();
      return;
    }
    const allowed = await ensureProNetworkAllowed();
    if (!allowed) return;
    const checkoutUrl = buildDarkmatterProCheckoutUrl(plan);
    if (!checkoutUrl) {
      proState.error = 'Checkout URL could not be constructed for the selected seats.';
      syncAccountSurfaces();
      return;
    }
    proState.error = '';
    proState.purchaseCanceled = false;
    proState.awaitingBrowserReturn = true;
    proState.notice = 'Review final confirmed price, tax, and renewal terms on decapodlabs.ai, then return here to complete activation.';
    persistDarkmatterProPurchaseIntent(proIntentStorage, proState);
    openExternalProUrl(checkoutUrl);
    syncAccountSurfaces();
  }

  async function resumeProActivation() {
    const activation = evaluateDarkmatterProActivation(proState);
    if (!activation.resumeAction) return;
    switch (activation.resumeAction.kind) {
      case 'sign_in':
        await startProSignIn();
        return;
      case 'enable_repo_backend':
        await activateProBackend();
        return;
      case 'open_resume_url':
        if (activation.resumeAction.url && isAllowedDarkmatterExternalUrl(activation.resumeAction.url)) {
          proState.awaitingBrowserReturn = true;
          proState.notice = activation.noDuplicateChargeNotice;
          openExternalProUrl(activation.resumeAction.url);
          syncAccountSurfaces();
        }
        return;
      default:
        await refreshProStatus();
    }
  }

  async function openProBillingPortal() {
    if (proState.loading || proState.airGapBlocked) return;
    const allowed = await ensureProNetworkAllowed();
    if (!allowed) return;
    if (typeof adapter.openCloudBillingPortal !== 'function') {
      openExternalProUrl(DARKMATTER_PRO_BASE_URL, { preferAccountBridge: true });
      return;
    }
    proState.loading = true;
    proState.error = '';
    syncAccountSurfaces();
    try {
      const res = await adapter.openCloudBillingPortal({ repoId: store.repoId, signal: lifecycle.signal });
      if (lifecycle.signal.aborted) return;
      proState.loading = false;
      const portalUrl = String(res?.portal_url || '').trim();
      if (portalUrl && isAllowedDarkmatterExternalUrl(portalUrl)) {
        proState.awaitingBrowserReturn = true;
        proState.notice = res?.notice || 'Opened billing and seat management portal in your browser.';
        openExternalProUrl(portalUrl);
      } else {
        proState.error = 'Billing portal URL was blocked by the strict allowlist.';
      }
    } catch (err) {
      if (lifecycle.signal.aborted) return;
      proState.loading = false;
      proState.error = err?.message || 'Unable to open billing portal.';
    }
    syncAccountSurfaces();
  }

  async function activateProBackend() {
    if (proState.activating || proState.airGapBlocked) return;
    const targetRepo = String(proState.selectedRepo || proState.detectedRepo || '').trim();
    if (!proState.authenticated || !isProTargetRepoEnrolled(targetRepo)) {
      proState.error = 'Server-verified entitlement for this repository is required before enabling shared Darkmatter Pro state.';
      syncAccountSurfaces();
      return;
    }
    const allowed = await ensureProNetworkAllowed();
    if (!allowed) return;
    if (typeof adapter.initCloudBackend !== 'function') {
      proState.error = 'Backend activation adapter is unavailable in this session.';
      syncAccountSurfaces();
      return;
    }
    proState.activating = true;
    proState.error = '';
    proState.notice = '';
    syncAccountSurfaces();
    try {
      const res = await adapter.initCloudBackend({
        repoId: store.repoId,
        repository: targetRepo,
        confirm: true,
        signal: lifecycle.signal,
      });
      if (lifecycle.signal.aborted) return;
      proState.activating = false;
      if (res?.ok === true && res?.verified_entitlement === true) {
        proState.repoBackend = 'darkmatter';
        proState.repoBackendIsCloud = true;
        proState.detectedRepoEnrolled = true;
        proState.notice = `Confirmed Darkmatter Pro shared repository state active for ${targetRepo}.`;
      } else {
        proState.error = 'Server did not confirm repository entitlement activation.';
      }
    } catch (err) {
      if (lifecycle.signal.aborted) return;
      proState.activating = false;
      proState.error = err?.message || 'Unable to enable Darkmatter Pro shared state. Your selections were preserved.';
    }
    syncProDiscoveryPill();
    syncAccountSurfaces();
    if (uiState.estateOpen) renderEstatePopover();
  }

  if (btnProDiscoveryOpen) {
    listen(btnProDiscoveryOpen, 'click', () => openSettingsModal(true, 'billing'));
  }
  if (btnProDiscoveryDismiss) {
    listen(btnProDiscoveryDismiss, 'click', () => {
      proState.discoveryDismissed = true;
      syncProDiscoveryPill();
      if (uiState.estateOpen) renderEstatePopover();
    });
  }
  syncProDiscoveryPill();

  let trajectoryReplayMount = null;
  let trajectoryReplayHost = null;

  const uiState = {
    estateOpen: false,
    estateQuery: '',
    galaxyOrgFilter: null,
    sliceOpen: false,
    isolateOpen: false,
    investigationsOpen: false,
    hostMenuOpen: false,
    settingsOpen: false,
    settingsTab: 'account',
    investigationDraft: '',
    investigationError: '',
    savingInvestigation: false,
    treeOpen: false,
    treeQuery: '',
    treePages: new Map(),
    extensionsOpen: false,
    extensionsBusy: false,
    extensionsNotice: '',
    roleMenuOpen: false,
    intentPlaneOpen: false,
    intentBusy: false,
    intentNotice: '',
    prWorkbenchOpen: false,
    prWorkbenchBusy: false,
    prWorkbenchDisposition: 'Approve',
    securityLensOpen: false,
    securityLensBusy: false,
    securityLensTab: 'secrets',
    inquisitionCockpitOpen: false,
    inquisitionCockpitBusy: false,
    inquisitionTab: 'fleet',
    steeringCockpitOpen: false,
    steeringCockpitBusy: false,
    steeringTab: 'preview',
    steeringNotice: '',
    identityCockpitOpen: false,
    identityCockpitBusy: false,
    identityTab: 'federation',
    warRoomOpen: false,
    warRoomBusy: false,
    warRoomTab: 'overview',
    warRoomNotice: '',
    scorecardsOpen: false,
    scorecardsBusy: false,
    scorecardsTab: 'matrix',
    scorecardsNotice: '',
    marketplaceOpen: false,
    marketplaceBusy: false,
    marketplaceTab: 'catalog',
    marketplaceCategory: '',
    marketplaceQuery: '',
    marketplaceSelectedExt: 'hashicorp-vault',
    marketplaceNotice: '',
    sandboxOpen: false,
    sandboxBusy: false,
    sandboxTab: 'blast',
    sandboxNotice: '',
    diligenceOpen: false,
    diligenceBusy: false,
    diligenceTab: 'room',
    diligenceNotice: '',
    formalOpen: false,
    formalBusy: false,
    formalTab: 'strata',
    formalNotice: '',
    controlPlaneOpen: false,
    controlPlaneBusy: false,
    controlPlaneTab: 'domains',
    controlPlaneDomain: 'delivery_policy',
    controlPlaneNotice: '',
    controlPlaneStepUpPrompt: null,
    goldenKeySelectedAlg: 'ed25519',
    goldenKeyRevokeConfirmOpen: false,
    goldenKeyRevokeReason: '',
    goldenKeyIdemCounter: 0,
    companyMatrixOpen: false,
    permalinkNotice: '',
    lastInquisition: null,
    amnionOpen: false,
    amnionCompact: false,
    liveCallActive: false,
    voiceKeyMode: 'latch', // 'latch' | 'hold'
    activeThreadIndex: 0,
    activeThreadIntentId: '',
    activeThreadTitle: '',
    amnionRouteMenuOpen: false,
    amnionRoutingError: null,
    stashedTrayOpen: false,
    stashedTrayPinned: false,
    stashedIntents: [],
    pinnedAmnionContext: [],
    amnionRouting: {
      repo_id: '',
      orchestrator_policy: 'primary_first',
      repo_defaults: {
        orchestrator_policy: 'primary_first',
        primary: { harness: 'antigravity', model: 'latest' },
        secondary: { harness: 'claude', model: 'latest' },
        tertiary: { harness: 'codex', model: 'latest' },
      },
      local_override: null,
      effective: { harness: 'antigravity', model: 'latest' },
      effective_source: 'default',
      available_harnesses: [
        { id: 'antigravity', label: 'Antigravity', models: ['latest'] },
        { id: 'claude', label: 'Claude Code', models: ['latest'] },
        { id: 'codex', label: 'Codex', models: ['latest'] },
        { id: 'pincher', label: 'Pincher Direct (NVIDIA NIM & OSS)', models: ['latest', 'nvidia/nemotron-ultra-253b', 'deepseek-ai/deepseek-r1', 'qwen/qwen3-coder-480b'] },
      ],
    },
    spotlightOpen: false,
    spotlightQuery: '',
    spotlightIndex: 0,
    shortcutsOpen: false,
    viewGuideOpen: false,
    viewGuidePinned: false,
    returnBriefingOpen: false,
    returnBriefingLoading: false,
    returnBriefingData: null,
    returnBriefingError: '',
    viewLayersOpen: false,
    cameraPresetsOpen: false,
    lensExplorerOpen: false,
    lensExplorerSpec: null,
    lensExplorerQuery: '',
    cockpitsMenuOpen: false,
    illuminationManualOpen: false,
    loadError: '',
    amnionBusy: false,
    lastAmnionReply: null,
    amnionCitationVisit: null,
    algebraA: 'slice_repo',
    algebraOp: 'intersect',
    algebraB: '',
  };
  let companyConstellationGen = 0;

  const mountedPanes = new Map();

  function normalizeHostActions(rawActions) {
    const src = Array.isArray(rawActions)
      ? rawActions
      : (adapter && typeof adapter.getHostMenuActions === 'function' ? adapter.getHostMenuActions() : []);
    return Array.isArray(src) ? src.filter((a) => a && typeof a === 'object' && typeof a.label === 'string' && a.label.trim()) : [];
  }

  function normalizeEstateSwitchers(rawSwitchers, { fallbackToAdapter = false } = {}) {
    const src = Array.isArray(rawSwitchers)
      ? rawSwitchers
      : (fallbackToAdapter && adapter && typeof adapter.getEstateSwitchers === 'function'
          ? adapter.getEstateSwitchers()
          : []);
    if (!Array.isArray(src)) return [];
    return src
      .filter((item) => item && typeof item === 'object' && typeof item.label === 'string' && item.label.trim())
      .map((item, idx) => ({
        id: String(item.id || `collection_${idx}`),
        label: item.label.trim(),
        count: item.count !== undefined && item.count !== null && item.count !== '' ? item.count : null,
        active: Boolean(item.active),
        detail: typeof item.detail === 'string' ? item.detail.trim() : '',
        onSelect: typeof item.onSelect === 'function' ? item.onSelect : null,
      }));
  }

  function normalizeHostIdentity(raw) {
    if (!raw || typeof raw !== 'object') return null;
    return {
      displayName: typeof raw.displayName === 'string' ? raw.displayName.trim() : '',
      handle: typeof raw.handle === 'string' ? raw.handle.trim() : '',
      subtitle: typeof raw.subtitle === 'string' ? raw.subtitle.trim() : '',
      avatarUrl: typeof raw.avatarUrl === 'string' ? raw.avatarUrl.trim() : '',
      tierLabel: typeof raw.tierLabel === 'string' ? raw.tierLabel.trim() : '',
      tierTone: typeof raw.tierTone === 'string' ? raw.tierTone.trim() : '',
      signedIn: typeof raw.signedIn === 'boolean' ? raw.signedIn : null,
      triggerLabel: typeof raw.triggerLabel === 'string' ? raw.triggerLabel.trim() : '',
    };
  }

  let currentOnAddRepositories = typeof onAddRepositories === 'function' ? onAddRepositories : null;
  let currentEstateSwitchers = normalizeEstateSwitchers(estateSwitchers, { fallbackToAdapter: estateSwitchers == null });
  let explicitHostIdentity = hostIdentity !== undefined && hostIdentity !== null
    ? normalizeHostIdentity(hostIdentity)
    : null;
  let hasExplicitHostIdentity = hostIdentity !== undefined && hostIdentity !== null;

  function getEffectiveHostIdentity() {
    if (hasExplicitHostIdentity) return explicitHostIdentity;
    if (adapter && typeof adapter.getHostIdentity === 'function') {
      return normalizeHostIdentity(adapter.getHostIdentity());
    }
    return null;
  }

  // Speech belongs to one open palette. Discard callbacks from older turns.
  let listening = null;
  let speaking = null;
  let speechRate = 1;
  let flightSpeed = 1;
  function stopVoice() {
    const mic = listening;
    listening = null;
    if (mic) {
      try { mic.abort(); } catch {}
    }
    if (speaking) {
      speaking = null;
      win.speechSynthesis.cancel();
    }
  }

  function voiceControls(input, exchange) {
    const bar = el('div', 'dm-voice');
    const status = el('span', 'dm-voice-status');
    status.setAttribute('role', 'status');
    const add = (name, handler) => {
      const btn = el('button', 'ghost-btn', name);
      btn.type = 'button';
      btn.addEventListener('click', handler);
      bar.appendChild(btn);
      return btn;
    };
    const synth = win.speechSynthesis;
    synth?.getVoices?.(); // Prime asynchronous system voice lists before the first click.
    const Recognition = win.SpeechRecognition || win.webkitSpeechRecognition;
    const nativeMic = surface === 'local_desktop' && win.webkit?.messageHandlers?.workspaceDictation;
    const systemDictation = surface === 'local_desktop' && win.webkit?.messageHandlers?.chooseProjectFolder;
    function idle(message) {
      status.textContent = message;
      input.readOnly = false;
      dictate.textContent = dictationLabel;
      stop.hidden = true;
    }
    function cancel() {
      stopVoice();
      idle('Stopped');
    }
    const dictationLabel = systemDictation ? 'Mac Dictation' : 'Dictate';
    const dictate = add(dictationLabel, () => {
      if (listening) {
        try { listening.stop(); } catch { cancel(); }
        return;
      }
      cancel();
      input.focus();
      if (nativeMic) {
        const mic = {
          native: true,
          stop: () => nativeMic.postMessage('finish'),
          abort: () => nativeMic.postMessage('cancel'),
        };
        listening = mic;
        input.readOnly = true;
        dictate.textContent = 'Finish';
        stop.hidden = false;
        status.textContent = 'Mac dictation · Finish to review';
        nativeMic.postMessage('start').then(words => {
          if (mic !== listening) return;
          listening = null;
          idle(words ? 'Review before Run' : 'No speech added');
          if (words) {
            input.value = [input.value, words].filter(Boolean).join(' ');
            input.dispatchEvent(new Event('input', { bubbles: true }));
          }
          input.focus();
        }).catch(() => {
          if (mic !== listening) return;
          listening = null;
          idle('On-device speech unavailable. Use your keyboard’s Dictation shortcut or type.');
        });
        return;
      }
      if (surface === 'local_desktop' || !Recognition) {
        idle('Use your keyboard’s Dictation shortcut here. Review the text before Run.');
        return;
      }
      if (!win.confirm('Your browser may send audio to its speech service. Start dictation?')) return;
      try {
        const mic = new Recognition();
        listening = mic;
        const draft = input.value;
        input.readOnly = true;
        stop.hidden = false;
        dictate.textContent = 'Finish';
        status.textContent = 'Listening…';
        mic.interimResults = true;
        let words = '';
        mic.onresult = event => {
          if (listening !== mic) return;
          words = Array.from(event.results, result => result[0].transcript).join(' ').trim();
          status.textContent = words || 'Listening…';
        };
        mic.onerror = () => {
          if (listening !== mic) return;
          listening = null;
          idle('Speech unavailable. Type your question instead.');
        };
        mic.onend = () => {
          if (listening !== mic) return;
          listening = null;
          idle(words ? 'Review before Run' : 'No speech detected');
          if (words) {
            input.value = [draft, words].filter(Boolean).join(' ');
            input.dispatchEvent(new Event('input', { bubbles: true }));
          }
          input.focus();
        };
        mic.start();
      } catch {
        stopVoice();
        idle('Dictation unavailable. Type your question instead.');
      }
    });

    function play(turns) {
      stopVoice();
      idle('');
      const voices = synth?.getVoices?.().filter(v => v.localService) || [];
      if (!voices.length || !win.SpeechSynthesisUtterance) {
        idle('No local speech voice available. Check your device’s voice settings.');
        return;
      }
      const voice = voices.find(v => v.default) || voices[0];
      const next = index => {
        if (index === turns.length) return idle('Playback complete');
        const [speaker, text] = turns[index];
        const line = new win.SpeechSynthesisUtterance(text);
        line.voice = voice;
        line.rate = speechRate;
        speaking = line;
        status.textContent = speaker + ' · ' + (index + 1) + ' / ' + turns.length;
        stop.hidden = false;
        line.onend = () => {
          if (speaking !== line) return;
          speaking = null;
          next(index + 1);
        };
        line.onerror = () => {
          if (speaking !== line) return;
          speaking = null;
          idle('Playback unavailable');
        };
        try { synth.speak(line); } catch {
          speaking = null;
          idle('Playback unavailable');
        }
      };
      next(0);
    }
    add('Read draft', () => {
      if (input.value.trim()) play([['You', input.value.trim()]]);
      else status.textContent = 'Enter a question first';
    });
    if (exchange?.reply) {
      const answer = [exchange.reply.title, exchange.reply.summary].filter(Boolean).join('. ');
      if (answer) {
        add('Read reply', () => play([['Amnion', answer]]));
        if (exchange.input) add('Play both', () => play([['You', exchange.input], ['Amnion', answer]]));
      }
    }
    const stop = add('Stop', cancel);
    stop.hidden = true;
    bar.appendChild(status);
    bar.addEventListener('darkmatter:stop-voice', cancel);
    return bar;
  }

  let currentHostMenuActions = normalizeHostActions(hostMenuActions);

  function visibleHostMenuActions() {
    const hostActions = currentHostMenuActions;
    if (surface !== 'local_desktop') return hostActions;
    const defaults = [
      ...(typeof win.webkit?.messageHandlers?.chooseProjectFolder?.postMessage === 'function' ? [{
        id: 'local_scan_root', label: 'Choose project folder…', detail: 'Scan its immediate subfolders on next launch',
        onSelect: () => win.webkit.messageHandlers.chooseProjectFolder.postMessage(null),
      }] : []),
      { id: 'local_theme', label: store.theme === 'dark' ? 'Switch to light theme' : 'Switch to dark theme',
        onSelect: () => store.toggleTheme() },
      { id: 'local_labels', label: 'Mesh labels', detail: 'Current mode · ' + store.getViewFilters('mesh').labelMode,
        onSelect: () => store.cycleLabelMode('mesh') },
      { id: 'local_shortcuts', label: 'Keyboard shortcuts', onSelect: () => openShortcuts(true) },
    ];
    const actions = new Map(defaults.map((action) => [action.id, action]));
    for (const action of hostActions) actions.set(action.id || Symbol(), action);
    return [...actions.values()];
  }

  function detectSystemTheme() {
    try {
      const mq = typeof win.matchMedia === 'function' ? win.matchMedia('(prefers-color-scheme: light)') : null;
      return mq && mq.matches ? 'light' : 'dark';
    } catch (_) {
      return 'dark';
    }
  }

  function applyThemePreference(pref) {
    const norm = pref === 'light' || pref === 'dark' || pref === 'system' ? pref : 'dark';
    store.setThemePreference(norm, detectSystemTheme());
    if (typeof adapter?.onThemePreferenceChange === 'function') {
      try { adapter.onThemePreferenceChange(norm); } catch (_) {}
    }
  }

  try {
    const colorSchemeMq = typeof win.matchMedia === 'function' ? win.matchMedia('(prefers-color-scheme: light)') : null;
    if (colorSchemeMq && typeof colorSchemeMq.addEventListener === 'function') {
      const onSchemeChange = (ev) => store.applySystemTheme(ev?.matches ? 'light' : 'dark');
      colorSchemeMq.addEventListener('change', onSchemeChange, { signal: lifecycle.signal });
    }
  } catch (_) {}

  function isSafeAvatarUrl(raw) {
    const s = String(raw || '').trim();
    if (!s) return false;
    if (isSameOriginAvatarPath(s)) return true;
    try {
      const u = new URL(s);
      return u.protocol === 'https:' && !u.username && !u.password;
    } catch (_) {
      return false;
    }
  }

  function resolveUserIdentity() {
    const caps = adapter?.getCapabilities?.() || {};
    const accessSt = sharedAccessCoordinator.getState();
    const hostId = surface !== 'local_desktop' ? getEffectiveHostIdentity() : null;
    const baseAccount = String(proState.account || accessSt.account || caps.account || caps.userHandle || caps.username || '').trim();
    const rawAccount = hostId?.handle ? hostId.handle.replace(/^@/, '') : (hostId?.signedIn === false ? '' : baseAccount);
    const handle = hostId?.handle
      ? (hostId.handle.startsWith('@') ? hostId.handle : `@${hostId.handle}`)
      : (rawAccount ? (rawAccount.startsWith('@') ? rawAccount : `@${rawAccount}`) : '');
    const displayName = (hostId && (hostId.displayName || (hostId.handle ? hostId.handle.replace(/^@/, '') : '')))
      || proState.accountName
      || (rawAccount ? rawAccount.replace(/^@/, '') : 'Local User');
    const rawAvatar = (hostId && hostId.avatarUrl) || proState.avatarUrl || caps.avatarUrl || caps.userAvatarUrl || '';
    const avatarUrl = isSafeAvatarUrl(rawAvatar) ? rawAvatar : '';
    const signedIn = hostId && typeof hostId.signedIn === 'boolean'
      ? hostId.signedIn
      : Boolean(proState.authenticated || rawAccount || currentHostMenuActions.some((a) => a.id === 'sign_out'));
    const identitySeed = hostId
      ? (signedIn ? (hostId.handle ? hostId.handle.replace(/^@/, '') : hostId.displayName) : '')
      : rawAccount;
    const initials = identitySeed
      ? (displayName.replace(/[^a-zA-Z0-9]/g, '').slice(0, 2).toUpperCase() || 'U')
      : '';
    let tierLabel = 'Local';
    let tierTone = 'is-local';
    if (accessSt.roleVerified && accessSt.role === 'observer') {
      tierLabel = 'Observer';
      tierTone = 'is-observer';
    } else if (proState.repoBackendIsCloud) {
      tierLabel = 'Darkmatter Pro';
      tierTone = 'is-pro';
    } else if (accessSt.roleVerified && (accessSt.role === 'admin' || accessSt.role === 'owner')) {
      tierLabel = 'Admin';
      tierTone = 'is-pro';
    } else if (accessSt.roleVerified && accessSt.role === 'contributor') {
      tierLabel = 'Contributor';
      tierTone = 'is-pro';
    } else if (signedIn) {
      tierLabel = 'GitHub';
      tierTone = 'is-ready';
    }
    if (hostId?.tierLabel) {
      tierLabel = hostId.tierLabel;
    }
    if (hostId?.tierTone) {
      const cleanTone = hostId.tierTone.replace(/[^a-zA-Z0-9_-]/g, '');
      if (cleanTone) tierTone = cleanTone.startsWith('is-') ? cleanTone : `is-${cleanTone}`;
    }
    const subtitle = hostId?.subtitle || '';
    const triggerLabel = hostId?.triggerLabel || '';
    return { rawAccount, handle, displayName, subtitle, avatarUrl, initials, signedIn, tierLabel, tierTone, triggerLabel };
  }

  function createUserIconSvg(size = 15) {
    const SVG_NS = ['http:', '', 'www.w3.org', '2000', 'svg'].join('/');
    const svg = typeof doc.createElementNS === 'function' ? doc.createElementNS(SVG_NS, 'svg') : doc.createElement('svg');
    svg.setAttribute('width', String(size));
    svg.setAttribute('height', String(size));
    svg.setAttribute('viewBox', '0 0 16 16');
    svg.setAttribute('fill', 'none');
    svg.setAttribute('stroke', 'currentColor');
    svg.setAttribute('stroke-width', '1.55');
    svg.setAttribute('stroke-linecap', 'round');
    svg.setAttribute('stroke-linejoin', 'round');
    svg.setAttribute('aria-hidden', 'true');
    for (const [tag, attrs] of [
      ['circle', { cx: '8', cy: '5.5', r: '2.4' }],
      ['path', { d: 'M3.2 13.4c.7-2.2 2.5-3.4 4.8-3.4s4.1 1.2 4.8 3.4' }],
    ]) {
      const node = typeof doc.createElementNS === 'function' ? doc.createElementNS(SVG_NS, tag) : doc.createElement(tag);
      for (const [k, v] of Object.entries(attrs)) node.setAttribute(k, String(v));
      svg.appendChild(node);
    }
    return svg;
  }

  function populateAvatarContainer(container, identity, size = 15) {
    if (!container) return;
    container.replaceChildren();
    if (identity.avatarUrl) {
      const img = doc.createElement('img');
      img.className = 'dm-user-avatar-img';
      img.src = identity.avatarUrl;
      img.alt = identity.displayName;
      img.decoding = 'async';
      img.referrerPolicy = 'no-referrer';
      container.setAttribute('data-avatar-mode', 'image');
      container.appendChild(img);
    } else if (identity.initials) {
      const init = el('span', 'dm-user-avatar-initials', identity.initials);
      container.setAttribute('data-avatar-mode', 'initials');
      container.appendChild(init);
    } else {
      container.setAttribute('data-avatar-mode', 'local');
      container.appendChild(createUserIconSvg(size));
    }
  }

  function syncUserAvatarButton() {
    if (!btnHostMenu || !dmUserAvatar) return;
    const identity = resolveUserIdentity();
    populateAvatarContainer(dmUserAvatar, identity, 15);
    const showTriggerLabel = Boolean(!identity.signedIn && identity.triggerLabel);
    btnHostMenu.classList.toggle('has-trigger-label', showTriggerLabel);
    let triggerLabelEl = btnHostMenu.querySelector('.dm-host-trigger-label');
    if (showTriggerLabel) {
      if (!triggerLabelEl) {
        triggerLabelEl = el('span', 'dm-host-trigger-label', identity.triggerLabel);
        btnHostMenu.appendChild(triggerLabelEl);
      } else {
        triggerLabelEl.textContent = identity.triggerLabel;
      }
    } else if (triggerLabelEl) {
      triggerLabelEl.remove();
    }
    const ariaLabel = showTriggerLabel
      ? `${identity.triggerLabel} · Account and Settings`
      : (identity.handle ? `Account and Settings (${identity.handle})` : 'Account and Settings');
    const tipLabel = showTriggerLabel
      ? `${identity.triggerLabel} · Account & Settings`
      : (identity.handle ? `${identity.handle} · Account & Settings` : 'Account & Settings');
    btnHostMenu.setAttribute('aria-label', ariaLabel);
    btnHostMenu.setAttribute('data-tip', tipLabel);
    btnHostMenu.setAttribute('data-avatar-state', identity.signedIn ? 'signed_in' : 'local');
  }

  function syncHostMenuTrigger() {
    const actions = visibleHostMenuActions();
    syncUserAvatarButton();
    if (btnHostMenu) {
      btnHostMenu.classList.toggle('hidden', actions.length === 0);
      btnHostMenu.setAttribute('aria-haspopup', 'dialog');
    }
    if (actions.length === 0 && uiState.hostMenuOpen) {
      uiState.hostMenuOpen = false;
      syncOverlayVisibility();
    } else if (uiState.hostMenuOpen) {
      renderHostMenuPopover();
    }
    if (uiState.settingsOpen) {
      renderSettingsModal();
    }
    if (uiState.estateOpen) {
      renderEstatePopover();
    }
  }

  function closeAllPopovers(except = null) {
    if (except !== 'estate') uiState.estateOpen = false;
    if (except !== 'slice') uiState.sliceOpen = false;
    if (except !== 'isolate') uiState.isolateOpen = false;
    if (except !== 'investigations') uiState.investigationsOpen = false;
    if (except !== 'hostMenu') uiState.hostMenuOpen = false;
    if (except !== 'settings') uiState.settingsOpen = false;
    if (except !== 'tree') uiState.treeOpen = false;
    if (except !== 'extensions') uiState.extensionsOpen = false;
    if (except !== 'roleMenu') uiState.roleMenuOpen = false;
    if (except !== 'intentPlane') uiState.intentPlaneOpen = false;
    if (except !== 'prWorkbench') uiState.prWorkbenchOpen = false;
    if (except !== 'securityLens') uiState.securityLensOpen = false;
    if (except !== 'inquisitionCockpit') uiState.inquisitionCockpitOpen = false;
    if (except !== 'steeringCockpit') uiState.steeringCockpitOpen = false;
    if (except !== 'identityCockpit') uiState.identityCockpitOpen = false;
    if (except !== 'warRoom') uiState.warRoomOpen = false;
    if (except !== 'scorecards') uiState.scorecardsOpen = false;
    if (except !== 'returnBriefing') uiState.returnBriefingOpen = false;
    if (except !== 'marketplace') uiState.marketplaceOpen = false;
    if (except !== 'sandbox') uiState.sandboxOpen = false;
    if (except !== 'diligence') uiState.diligenceOpen = false;
    if (except !== 'formal') uiState.formalOpen = false;
    if (except !== 'controlPlane') uiState.controlPlaneOpen = false;
    if (except !== 'companyMatrix') {
      uiState.companyMatrixOpen = false;
      companyConstellationGen += 1;
    }
    if (except !== 'cockpitsMenu') uiState.cockpitsMenuOpen = false;
    if (except !== 'amnion') {
      stopVoice();
      uiState.amnionOpen = false;
    }
    if (except !== 'spotlight') uiState.spotlightOpen = false;
    if (except !== 'shortcuts') uiState.shortcutsOpen = false;
    if (except !== 'viewGuide') {
      uiState.viewGuideOpen = false;
      uiState.viewGuidePinned = false;
    }
    if (except !== 'viewLayers') uiState.viewLayersOpen = false;
    if (except !== 'cameraPresets') uiState.cameraPresetsOpen = false;
    if (except !== 'lensExplorer') {
      uiState.lensExplorerOpen = false;
      uiState.lensExplorerSpec = null;
      uiState.lensExplorerQuery = '';
    }
  }

  function syncOverlayVisibility() {
    popoverEstate.classList.toggle('hidden', !uiState.estateOpen);
    popoverSlice.classList.toggle('hidden', !uiState.sliceOpen);
    if (popoverIsolate) popoverIsolate.classList.toggle('hidden', !uiState.isolateOpen);
    popoverInvestigations.classList.toggle('hidden', !uiState.investigationsOpen);
    if (popoverHostMenu) popoverHostMenu.classList.toggle('hidden', !uiState.hostMenuOpen);
    drawerTree.classList.toggle('hidden', !uiState.treeOpen);
    if (drawerExtensions) drawerExtensions.classList.toggle('hidden', !uiState.extensionsOpen);
    if (popoverRolePerspective) popoverRolePerspective.classList.toggle('hidden', !uiState.roleMenuOpen);
    if (drawerIntentPlane) drawerIntentPlane.classList.toggle('hidden', !uiState.intentPlaneOpen);
    if (drawerPRWorkbench) drawerPRWorkbench.classList.toggle('hidden', !uiState.prWorkbenchOpen);
    if (drawerSecurityLens) drawerSecurityLens.classList.toggle('hidden', !uiState.securityLensOpen);
    if (drawerInquisitionCockpit) drawerInquisitionCockpit.classList.toggle('hidden', !uiState.inquisitionCockpitOpen);
    if (drawerSteeringCockpit) drawerSteeringCockpit.classList.toggle('hidden', !uiState.steeringCockpitOpen);
    if (drawerIdentityCockpit) drawerIdentityCockpit.classList.toggle('hidden', !uiState.identityCockpitOpen);
    if (drawerWarRoom) drawerWarRoom.classList.toggle('hidden', !uiState.warRoomOpen);
    if (drawerScorecards) drawerScorecards.classList.toggle('hidden', !uiState.scorecardsOpen);
    if (drawerReturnBriefing) drawerReturnBriefing.classList.toggle('hidden', !uiState.returnBriefingOpen);
    if (drawerMarketplace) drawerMarketplace.classList.toggle('hidden', !uiState.marketplaceOpen);
    if (drawerSandbox) drawerSandbox.classList.toggle('hidden', !uiState.sandboxOpen);
    if (drawerDiligence) drawerDiligence.classList.toggle('hidden', !uiState.diligenceOpen);
    if (drawerFormal) drawerFormal.classList.toggle('hidden', !uiState.formalOpen);
    if (drawerControlPlane) drawerControlPlane.classList.toggle('hidden', !uiState.controlPlaneOpen);
    if (companyConstellationPanel) {
      companyConstellationPanel.classList.toggle('hidden', !(uiState.companyMatrixOpen && store.scaleMode === 'galaxy'));
    }
    amnionBackdrop.classList.toggle('hidden', !uiState.amnionOpen);
    spotlightBackdrop.classList.toggle('hidden', !uiState.spotlightOpen);
    shortcutsBackdrop.classList.toggle('hidden', !uiState.shortcutsOpen);
    if (settingsBackdrop) settingsBackdrop.classList.toggle('hidden', !uiState.settingsOpen);
    if (popoverViewGuide) popoverViewGuide.classList.toggle('hidden', !uiState.viewGuideOpen);
    if (popoverViewLayers) popoverViewLayers.classList.toggle('hidden', !uiState.viewLayersOpen);
    if (popoverCameraPresets) popoverCameraPresets.classList.toggle('hidden', !uiState.cameraPresetsOpen);
    if (popoverCockpits) popoverCockpits.classList.toggle('hidden', !uiState.cockpitsMenuOpen);
    if (popoverLensExplorer) {
      popoverLensExplorer.classList.toggle('hidden', !uiState.lensExplorerOpen);

    }
    appRoot.dataset.treeOpen = uiState.treeOpen ? 'true' : 'false';
    appRoot.dataset.popoverOpen = (
      uiState.estateOpen ||
      uiState.sliceOpen ||
      uiState.isolateOpen ||
      uiState.investigationsOpen ||
      uiState.hostMenuOpen ||
      uiState.roleMenuOpen ||
      uiState.viewGuideOpen ||
      uiState.viewLayersOpen ||
      uiState.cockpitsMenuOpen ||
      uiState.cameraPresetsOpen ||
      uiState.lensExplorerOpen
    ) ? 'true' : 'false';

    btnEstate.classList.toggle('is-open', uiState.estateOpen);
    btnEstate.setAttribute('aria-expanded', String(uiState.estateOpen));
    btnBrand.setAttribute('aria-expanded', String(uiState.estateOpen));
    btnSlice.classList.toggle('is-open', uiState.sliceOpen);
    btnSlice.setAttribute('aria-expanded', String(uiState.sliceOpen));
    if (btnIsolate) {
      btnIsolate.classList.toggle('is-open', uiState.isolateOpen);
      btnIsolate.setAttribute('aria-expanded', String(uiState.isolateOpen));
    }
    if (btnRolePerspective) {
      btnRolePerspective.classList.toggle('is-open', uiState.roleMenuOpen);
      btnRolePerspective.setAttribute('aria-expanded', String(uiState.roleMenuOpen));
    }
    btnInvestigations.classList.toggle('is-open', uiState.investigationsOpen);
    btnInvestigations.setAttribute('aria-expanded', String(uiState.investigationsOpen));
    if (btnHostMenu) {
      btnHostMenu.classList.toggle('is-open', uiState.hostMenuOpen);
      btnHostMenu.setAttribute('aria-expanded', String(uiState.hostMenuOpen));
    }
    btnTree.classList.toggle('is-open', uiState.treeOpen);
    btnTree.setAttribute('aria-expanded', String(uiState.treeOpen));
    if (btnShortcuts) {
      btnShortcuts.classList.toggle('is-open', uiState.shortcutsOpen);
      btnShortcuts.setAttribute('aria-expanded', String(uiState.shortcutsOpen));
    }
    if (btnViewGuide) {
      btnViewGuide.classList.toggle('is-open', uiState.viewGuideOpen);
      btnViewGuide.setAttribute('aria-expanded', String(uiState.viewGuideOpen));
    }
    if (btnViewLayers) {
      btnViewLayers.classList.toggle('is-open', uiState.viewLayersOpen);
      btnViewLayers.setAttribute('aria-expanded', String(uiState.viewLayersOpen));
    }
    if (btnCameraPresets) {
      btnCameraPresets.classList.toggle('is-open', uiState.cameraPresetsOpen);
      btnCameraPresets.setAttribute('aria-expanded', String(uiState.cameraPresetsOpen));
    }

    const hasBlockingOverlay = Boolean(
      uiState.amnionOpen ||
      uiState.spotlightOpen ||
      uiState.shortcutsOpen ||
      uiState.settingsOpen ||
      (uiState.companyMatrixOpen && store.scaleMode === 'galaxy'),
    );
    appRoot.classList.toggle('has-blocking-overlay', hasBlockingOverlay);
    if (typeof renderDay0IlluminationPanel === 'function') {
      renderDay0IlluminationPanel();
    }
  }

  function renderTelemetryPulse() {
    if (!estatePulse) return;
    estatePulse.classList.remove('is-live', 'is-stale', 'is-error', 'is-loading');
    if (uiState.loadError) {
      estatePulse.classList.add('is-error');
      btnEstate.title = `Unable to load: ${uiState.loadError}`;
      return;
    }
    if (store.scaleMode === 'galaxy') {
      estatePulse.classList.add('is-live');
      const repos = store.getConstellationRepos();
      const orgs = store.constellation.organizations.length || (repos.length ? 1 : 0);
      btnEstate.title = `${orgs} ${orgs === 1 ? 'organization' : 'organizations'} · ${repos.length} repositories`;
      return;
    }
    if (store.loading || !store.model) {
      estatePulse.classList.add('is-loading');
      btnEstate.title = 'Loading repository';
      return;
    }
    const freshness = String(store.model.freshness || 'live').toLowerCase();
    const fullName = store.model.repository || store.repoKey || 'Repository';
    if (freshness === 'stale' || freshness === 'degraded') {
      estatePulse.classList.add('is-stale');
      btnEstate.title = `${fullName} · ${freshness} at ${store.model.headShort || 'HEAD'}`;
    } else {
      estatePulse.classList.add('is-live');
      btnEstate.title = `${fullName} · ${store.model.headShort || 'HEAD'}`;
    }
  }

  function renderLoadErrorOverlay() {
    if (!loadErrorVeil || !loadErrorCard) return;
    const msg = uiState.loadError;
    loadErrorVeil.classList.toggle('hidden', !msg);
    loadErrorCard.replaceChildren();
    if (!msg) return;

    const discovery = store.discovery;
    const discStatus = String(discovery?.status || '').trim();
    const discMeta = (discStatus === 'missing_root' || discStatus === 'unreadable_root' || discStatus === 'empty')
      ? discoveryMetaForStatus(discStatus)
      : null;

    const head = el('div', 'dm-load-error-head');
    head.appendChild(el('span', 'dm-load-error-badge', discMeta ? discMeta.badge : 'UNAVAILABLE'));
    loadErrorCard.appendChild(head);
    loadErrorCard.appendChild(el('p', 'dm-load-error-msg', discMeta ? String(discovery.summary || msg) : msg));
    if (discMeta) {
      loadErrorCard.dataset.discoveryStatus = discStatus;
      appendDiscoveryDetails(loadErrorCard, discovery);
    } else {
      delete loadErrorCard.dataset.discoveryStatus;
    }

    const actions = el('div', 'dm-load-error-actions');
    if (discMeta && typeof win.webkit?.messageHandlers?.chooseProjectFolder?.postMessage === 'function') {
      const chooseFolderBtn = el('button', 'dm-load-error-btn is-primary', 'Choose folder');
      chooseFolderBtn.type = 'button';
      chooseFolderBtn.dataset.discoveryAction = 'choose-folder';
      chooseFolderBtn.addEventListener('click', () => {
        win.webkit.messageHandlers.chooseProjectFolder.postMessage(null);
      });
      actions.appendChild(chooseFolderBtn);
    }
    const retryBtn = el('button', discMeta ? 'dm-load-error-btn' : 'dm-load-error-btn is-primary', 'Retry');
    retryBtn.type = 'button';
    retryBtn.addEventListener('click', () => {
      uiState.loadError = '';
      renderLoadErrorOverlay();
      renderTelemetryPulse();
      store.loadRepo(store.repoKey || initialRepo || 'default').catch((err) => {
        uiState.loadError = err?.message || 'Unable to load repository.';
        renderLoadErrorOverlay();
        renderTelemetryPulse();
      });
    });
    actions.appendChild(retryBtn);

    const chooserBtn = el('button', 'dm-load-error-btn', 'Choose Repository');
    chooserBtn.type = 'button';
    chooserBtn.addEventListener('click', () => {
      uiState.loadError = '';
      renderLoadErrorOverlay();
      openEstateMenu(true);
    });
    actions.appendChild(chooserBtn);
    loadErrorCard.appendChild(actions);
  }

  async function activateRepositorySelection(repoKey, meta = null) {
    const key = String(repoKey || '').trim();
    if (!key) return;
    let hostHandled = false;
    if (typeof onSelectRepo === 'function') {
      try {
        const res = await onSelectRepo(key, meta);
        if (res === true || (res && typeof res === 'object' && res.handled === true)) {
          hostHandled = true;
        }
      } catch {}
    }
    if (hostHandled || lifecycle.signal.aborted) return;
    if (key !== store.repoKey || !store.model || store.scaleMode !== 'repo') {
      await store.loadRepo(key);
    }
  }

  function spotlightCandidates(query) {
    const q = String(query || '').trim().toLowerCase();
    if (store.scaleMode === 'galaxy') {
      const repos = store.getConstellationRepos();
      const scored = [];
      for (const r of repos) {
        const label = String(r.repository || r.repo_key || '');
        const orgLabel = String(r.organization_name || r.organization_slug || '');
        const hay = `${label} ${orgLabel} ${r.repo_key || ''}`.toLowerCase();
        const item = {
          kind: 'repo',
          repo: r,
          shortId: r.repo_key,
          label,
          communityName: orgLabel,
          degree: Number(r.module_count || 0),
          fileCount: 0,
        };
        if (!q) {
          scored.push({ ...item, score: (r.updated_at ? 50 : 0) + (Number(r.module_count) || 0) });
          continue;
        }
        const idx = hay.indexOf(q);
        if (idx >= 0) {
          const prefixBonus = label.toLowerCase().startsWith(q) || orgLabel.toLowerCase().startsWith(q) ? 1000 : 0;
          scored.push({ ...item, score: prefixBonus + 500 - idx });
        }
      }
      scored.sort((a, b) => b.score - a.score || a.label.localeCompare(b.label));
      return scored.slice(0, 18);
    }

    const comps = Array.isArray(store.model?.components) ? store.model.components : [];
    const commLabelById = new Map((store.model?.communities || []).map((cm) => [cm.id, cm.label]));
    const scored = [];
    for (const c of comps) {
      const shortId = String(c.shortId || c.id || '');
      const label = String(c.name || c.label || shortId);
      const communityName = String(commLabelById.get(c.communityId) || c.communityName || c.layer || '');
      const degree = Number.isFinite(c.totalDegree) ? c.totalDegree : (Number.isFinite(c.degree) ? c.degree : 0);
      const fileCount = Number.isFinite(c.fileCount) ? c.fileCount : 0;
      const hay = `${label} ${shortId} ${communityName}`.toLowerCase();
      const item = { kind: 'component', comp: c, shortId, label, communityName, degree, fileCount };
      if (!q) {
        scored.push({ ...item, score: degree * 2 + fileCount * 0.25 });
        continue;
      }
      const idx = hay.indexOf(q);
      if (idx >= 0) {
        const prefixBonus = label.toLowerCase().startsWith(q) || shortId.toLowerCase().startsWith(q) ? 1000 : 0;
        scored.push({ ...item, score: prefixBonus + 500 - idx + degree });
      }
    }
    scored.sort((a, b) => b.score - a.score || a.shortId.localeCompare(b.shortId));
    return scored.slice(0, 14);
  }

  function selectSpotlightComponent(item) {
    if (item?.kind === 'repo' && item.repo) {
      uiState.spotlightOpen = false;
      syncOverlayVisibility();
      activateRepositorySelection(item.repo.repo_key, item.repo).catch((err) => {
        uiState.loadError = err?.message || 'Unable to load repository.';
        renderLoadErrorOverlay();
        renderTelemetryPulse();
      });
      return;
    }
    const comp = item?.comp || item;
    if (!comp) return;
    const shortId = String(item?.shortId || comp.shortId || comp.id || '');
    if (!shortId) return;
    uiState.spotlightOpen = false;
    syncOverlayVisibility();
    const allRecs = typeof store.registry?.listAll === 'function' ? store.registry.listAll() : [];
    const match = allRecs.find(
      (r) =>
        r.primitive_kind === 'component_node' &&
        r.pane_id === store.activePaneId &&
        (r.metadata?.shortId === shortId || r.metadata?.componentId === shortId),
    ) || allRecs.find(
      (r) =>
        r.primitive_kind === 'component_node' &&
        (r.metadata?.shortId === shortId || r.metadata?.componentId === shortId),
    );
    const rec = match || store.selectSubject('component_node', shortId, store.activePaneId);
    if (match) {
      store.selectRecord(match);
    }
    const targetRec = store.selectedRecord || rec;
    const activeEntry = mountedPanes.get(store.activePaneId);
    if (targetRec && activeEntry?.controller?.canFocusComponent?.(targetRec)) {
      activeEntry.controller.focusComponent(targetRec);
    }
  }

  function renderSpotlight() {
    if (!spotlightCard) return;
    spotlightCard.replaceChildren();
    const header = el('div', 'dm-spotlight-head');
    const input = el('input', 'dm-spotlight-input');
    input.type = 'search';
    input.value = uiState.spotlightQuery;
    input.placeholder = store.scaleMode === 'galaxy'
      ? 'Jump to organization or repository...'
      : 'Jump to module or subsystem...';
    input.setAttribute('aria-label', store.scaleMode === 'galaxy' ? 'Filter organizations and repositories' : 'Filter repository modules');
    header.appendChild(input);

    const kbdEsc = el('kbd', 'kbd-hint', 'ESC');
    header.appendChild(kbdEsc);
    spotlightCard.appendChild(header);

    const list = el('div', 'dm-spotlight-list');
    list.setAttribute('role', 'listbox');
    list.setAttribute('aria-label', 'Matching modules');

    function populateList() {
      list.replaceChildren();
      const matches = spotlightCandidates(uiState.spotlightQuery);
      if (uiState.spotlightIndex >= matches.length) uiState.spotlightIndex = Math.max(0, matches.length - 1);
      if (matches.length === 0) {
        list.appendChild(el('div', 'dm-spotlight-empty', 'No matching modules in this repository.'));
        return matches;
      }
      matches.forEach((item, idx) => {
        const row = el('button', 'dm-spotlight-row');
        row.type = 'button';
        row.setAttribute('role', 'option');
        row.setAttribute('aria-selected', String(idx === uiState.spotlightIndex));
        if (idx === uiState.spotlightIndex) row.classList.add('is-selected');

        const main = el('div', 'dm-spotlight-main');
        main.appendChild(el('span', 'dm-spotlight-name', item.label));
        if (item.shortId && item.shortId !== item.label) {
          main.appendChild(el('span', 'dm-spotlight-path mono', item.shortId));
        }
        row.appendChild(main);

        const meta = el('div', 'dm-spotlight-meta');
        if (item.communityName) meta.appendChild(el('span', 'dm-spotlight-chip', item.communityName));
        if (item.degree > 0) meta.appendChild(el('span', 'dm-spotlight-chip mono', `${item.degree} ${item.degree === 1 ? 'link' : 'links'}`));
        row.appendChild(meta);

        row.addEventListener('click', () => selectSpotlightComponent(item));
        list.appendChild(row);
      });
      return matches;
    }

    let currentMatches = populateList();
    input.addEventListener('input', () => {
      uiState.spotlightQuery = input.value;
      uiState.spotlightIndex = 0;
      currentMatches = populateList();
    });
    input.addEventListener('keydown', (ev) => {
      if (ev.key === 'ArrowDown') {
        ev.preventDefault();
        if (currentMatches.length > 0) {
          uiState.spotlightIndex = (uiState.spotlightIndex + 1) % currentMatches.length;
          currentMatches = populateList();
        }
      } else if (ev.key === 'ArrowUp') {
        ev.preventDefault();
        if (currentMatches.length > 0) {
          uiState.spotlightIndex = (uiState.spotlightIndex - 1 + currentMatches.length) % currentMatches.length;
          currentMatches = populateList();
        }
      } else if (ev.key === 'Enter') {
        ev.preventDefault();
        if (currentMatches[uiState.spotlightIndex]) {
          selectSpotlightComponent(currentMatches[uiState.spotlightIndex]);
        }
      }
    });

    spotlightCard.appendChild(list);
    setTimeout(() => input.focus(), 0);
  }

  function openSpotlight(open) {
    closeAllPopovers(open ? 'spotlight' : null);
    uiState.spotlightOpen = Boolean(open);
    if (uiState.spotlightOpen) {
      uiState.spotlightQuery = '';
      uiState.spotlightIndex = 0;
      renderSpotlight();
    }
    syncOverlayVisibility();
  }

  function sanitizeBuildToken(value) {
    if (typeof value !== 'string') return '';
    const trimmed = value.trim();
    if (!trimmed || trimmed.length > 80) return '';
    return /^[a-zA-Z0-9._+:/-]+$/.test(trimmed) ? trimmed : '';
  }

  function normalizeBuildInfo(raw) {
    if (!raw || typeof raw !== 'object') return null;
    const version = sanitizeBuildToken(raw.version || raw.appVersion || '');
    const build = sanitizeBuildToken(raw.build || raw.buildNumber || raw.assetRelease || raw.commit || raw.buildCommit || raw.build_commit || '');
    const uiCommit = sanitizeBuildToken(raw.uiCommit || raw.ui_commit || raw.sharedUiCommit || '');
    const buildTime = sanitizeBuildToken(raw.buildTime || raw.build_time || '');
    const labelRaw = typeof raw.label === 'string' ? raw.label.trim().slice(0, 120) : '';
    if (!version && !build && !uiCommit && !buildTime && !labelRaw) return null;
    return { version, build, uiCommit, buildTime, label: labelRaw };
  }

  let currentBuildInfo = normalizeBuildInfo(buildInfo);
  let runtimeHealthMeta = null;
  let buildCopyTimer = null;

  function loadRuntimeHealthMeta() {
    if (typeof adapter?.fetchHealth !== 'function') return;
    Promise.resolve()
      .then(() => adapter.fetchHealth({ signal: lifecycle.signal }))
      .then((health) => {
        if (lifecycle.signal.aborted || !health || typeof health !== 'object') return;
        runtimeHealthMeta = health;
        if (uiState.settingsOpen) renderSettingsModal();
        if (uiState.shortcutsOpen) renderShortcutsModal();
      })
      .catch(() => {});
  }

  function resolveBuildDisplay() {
    const adapterBuild = typeof adapter?.getBuildInfo === 'function' ? normalizeBuildInfo(adapter.getBuildInfo()) : null;
    const explicit = currentBuildInfo || adapterBuild;
    const health = (runtimeHealthMeta && typeof runtimeHealthMeta === 'object' ? runtimeHealthMeta : null)
      || (store.model?.raw?.health && typeof store.model.raw.health === 'object' ? store.model.raw.health : null);
    const healthVersion = sanitizeBuildToken(health?.version || '');
    const healthCommit = sanitizeBuildToken(health?.build_commit || health?.buildCommit || '');
    const healthTime = sanitizeBuildToken(health?.build_time || health?.buildTime || '');
    const desktopBuild = surface === 'local_desktop' ? sanitizeBuildToken(win?.darkmatterDesktopBuild || '') : '';
    const metaRelease = sanitizeBuildToken(doc.querySelector?.('meta[name="decapod-asset-release"]')?.content || '');

    const version = explicit ? explicit.version : healthVersion;
    const build = explicit ? explicit.build : (healthCommit || metaRelease);
    const uiCommit = explicit?.uiCommit || '';
    const buildTime = explicit?.buildTime || healthTime;

    if (explicit) {
      const parts = [
        version ? `Darkmatter ${version}` : 'Darkmatter',
        build ? `build ${build}` : '',
        uiCommit ? `ui ${uiCommit}` : '',
        desktopBuild && desktopBuild !== build ? `desktop ${desktopBuild}` : '',
      ].filter(Boolean);
      const text = explicit.label || parts.join(' · ');
      return { compactText: text, fullText: text, copyText: text, version, build, uiCommit, buildTime, desktopBuild };
    }

    if (healthCommit) {
      const parts = [
        healthVersion ? `Darkmatter ${healthVersion}` : 'Darkmatter',
        `build ${healthCommit}`,
        desktopBuild ? `desktop ${desktopBuild}` : '',
      ].filter(Boolean);
      const text = parts.join(' · ');
      return { compactText: text, fullText: text, copyText: text, version: healthVersion, build: healthCommit, uiCommit: '', buildTime: healthTime, desktopBuild };
    }

    if (desktopBuild) {
      const compact = `Build ${desktopBuild}`;
      const full = healthVersion ? `Darkmatter ${healthVersion} · ${compact}` : `Darkmatter · ${compact}`;
      return { compactText: compact, fullText: full, copyText: full, version: healthVersion, build: desktopBuild, uiCommit: '', buildTime: healthTime, desktopBuild };
    }

    if (metaRelease) {
      const compact = `Build ${metaRelease}`;
      const full = healthVersion ? `Darkmatter ${healthVersion} · build ${metaRelease}` : `Darkmatter · build ${metaRelease}`;
      return { compactText: compact, fullText: full, copyText: full, version: healthVersion, build: metaRelease, uiCommit: '', buildTime: healthTime, desktopBuild: '' };
    }

    if (healthVersion) {
      const text = `Darkmatter ${healthVersion}`;
      return { compactText: text, fullText: text, copyText: text, version: healthVersion, build: '', uiCommit: '', buildTime: healthTime, desktopBuild: '' };
    }

    return { compactText: '', fullText: 'Darkmatter · build dev', copyText: 'Darkmatter · build dev', version: '', build: 'dev', uiCommit: '', buildTime: '', desktopBuild: '' };
  }

  function triggerBuildCopy(btn, text, idleLabel) {
    if (!btn || !text) return;
    copyTextWithFallback(text, { doc, win });
    btn.textContent = 'Copied';
    btn.classList.add('is-copied');
    if (buildCopyTimer) clearTimeout(buildCopyTimer);
    buildCopyTimer = setTimeout(() => {
      buildCopyTimer = null;
      if (!lifecycle.signal.aborted && btn.isConnected) {
        btn.textContent = idleLabel;
        btn.classList.remove('is-copied');
      }
    }, 1500);
  }

  function appendBuild(container, { copyable = false } = {}) {
    const info = resolveBuildDisplay();
    if (copyable) {
      const label = info.compactText || info.fullText;
      const btn = el('button', 'dm-build-label is-copyable', label);
      btn.type = 'button';
      btn.setAttribute('data-settings-action', 'copy-build');
      btn.setAttribute('data-build-value', info.copyText);
      btn.title = 'Click to copy build identifier';
      btn.setAttribute('aria-label', `Copy build info: ${info.copyText}`);
      btn.addEventListener('click', () => triggerBuildCopy(btn, info.copyText, label));
      container.appendChild(btn);
      return;
    }
    if (info.compactText) {
      container.appendChild(el('small', 'dm-build-label', info.compactText));
    }
  }

  function renderShortcutsModal() {
    if (!shortcutsCard) return;
    shortcutsCard.replaceChildren();
    const head = el('div', 'dm-shortcuts-head');
    head.appendChild(el('h2', 'dm-shortcuts-title', 'Keyboard Shortcuts'));
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close keyboard shortcuts');
    closeBtn.addEventListener('click', () => openShortcuts(false));
    head.appendChild(closeBtn);
    shortcutsCard.appendChild(head);

    const rows = [
      ['C', 'Quick Amnion prompt (minified; \u2922 expands; Thread 0 by default)'],
      ['\u2318C', 'Open full Amnion chat interface'],
      ['V', 'Voice (hold push-to-talk or tap latch; configurable in Settings)'],
      ['\u2318V', 'Live Call (continuous voice + ONNX neural playback)'],
      ['\u23181 - \u23189', 'Target threaded agent stream #1-#9 (\u23180 returns to Thread 0)'],
      ['\u2318Space', 'Cycle threaded agent streams (#1 -> #2 -> ... -> Thread 0)'],
      ['/', 'Quick-jump to any module or workspace'],
      ['Shift + V', 'Toggle View Layers & Filters'],
      ['\u2318A / \u2318K', 'Open Amnion from the canvas'],
      ['W A S D', 'Fly up, left, down or right'],
      ['Q / E', 'Orbit left or right, or scroll sideways'],
      ['[ / ]', 'Browse targets from the center outward'],
      ['Enter / Esc', 'Select target / dismiss'],
      ['↑ / ↓ or + / −', 'Zoom in or out'],
      ['Shift / Z', 'Fly faster or move precisely'],
      ['Shift + R', 'Return to where you started flying'],
      ['1 - 6', 'Switch active view'],
      ['Shift + 1 - 5', 'Jump to curated 3D camera angles'],
      ['Drag / Shift+Drag', 'Orbit 3D view / Pan camera plane'],
      ['Shift + Scroll', 'Fine precision zoom'],
      ['L', 'Cycle label presence (Full / Compact / Hover / Off)'],
      ['O', 'Toggle architecture outline'],
      ['F', 'Isolate orgs / repos (constellation)'],
      ['I', 'Show view guide & legend'],
      ['R', 'Reset 3D camera framing'],
      ['T', 'Toggle dark / light theme'],
      ['\u2325 + Arrows', 'Inspect selected module in 3D'],
      ['?', 'Show or hide shortcuts'],
      ['Esc', 'Close overlay or clear selection'],
    ];
    const grid = el('dl', 'dm-shortcuts-grid');
    for (const [keys, desc] of rows) {
      const item = el('div', 'dm-shortcut-row');
      const dt = el('dt', 'dm-shortcut-keys');
      dt.appendChild(el('kbd', 'kbd-hint', keys));
      const dd = el('dd', 'dm-shortcut-desc', desc);
      item.appendChild(dt);
      item.appendChild(dd);
      grid.appendChild(item);
    }
    shortcutsCard.appendChild(grid);
    appendBuild(shortcutsCard);
  }





  let viewGuideHoverTimer = null;
  let viewGuideAckTimer = null;

  function activeViewGuideKey() {
    if (store.scaleMode === 'galaxy') return 'galaxy';
    const repr = store.getActivePane()?.representation || 'mesh';
    if (repr === 'field') return 'metrics';
    if (repr === 'governance') return 'custody';
    return repr;
  }

  function formatAgo(ts) {
    if (!ts) return 'just now';
    const diff = Math.max(0, Math.round((Date.now() - ts) / 1000));
    if (diff < 10) return 'just now';
    if (diff < 60) return `${diff}s ago`;
    const mins = Math.round(diff / 60);
    if (mins < 60) return `${mins}m ago`;
    return `${Math.round(mins / 60)}h ago`;
  }

  function buildViewGuideSpec(viewKey) {
    const model = store.model;
    const pane = store.getActivePane();
    const slice = store.getActiveSlice();
    const modCount = slice?.componentIds?.length ?? model?.components?.length ?? 0;
    const edgeCount = slice?.edgeKeys?.length ?? model?.edges?.length ?? 0;
    const sccCount = (model?.sccs || []).length;

    if (viewKey === 'galaxy') {
      const repos = store.getConstellationRepos();
      const orgs = store.constellation.organizations.length || (repos.length ? 1 : 0);
      const liveCount = store.constellation.livePulses?.size || 0;
      return {
        title: 'All Workspaces',
        stat: `${orgs} org${orgs === 1 ? '' : 's'} · ${repos.length} repo${repos.length === 1 ? '' : 's'}`,
        summary: 'Every organization you have access to orbits as a spiral galaxy; each orbital beacon is a repository sized by architectural mass. Scroll or click any beacon to dive straight into its codebase, or press F to isolate subsets.',
        hint: 'Drag to orbit · Scroll into a beacon to open · Shift+click to isolate',
        legend: [
          { swatch: 'emerald', label: 'Verified repository beacon', detail: 'Current checks passed' },
          { swatch: 'cyan', label: 'Observed repository beacon', detail: 'Active architecture indexed' },
          { swatch: 'crimson', label: 'Attention / cycle beacon', detail: 'Cycles or alerts present' },
          { swatch: 'pulse', label: 'Live update sonar ring', detail: liveCount > 0 ? `${liveCount} active right now` : 'Recent Decapod / commit activity' },
        ],
      };
    }

    if (viewKey === 'matrix') {
      return {
        title: 'Dependency Matrix',
        stat: `${modCount}×${modCount} · ${edgeCount} links`,
        summary: 'A 3D milled-glass Design Structure Matrix of your architecture. Rows and columns identify the endpoints of recorded links. Highlighted cycle cells are imports within a strongly connected component.',
        hint: 'Hover any prism to trace a live caller-to-callee arc · Click to simulate cutting',
        legend: [
          { swatch: 'cyan', label: 'Diagonal module spine', detail: 'Module row/column alignment' },
          { swatch: 'teal', label: 'Acyclic dependency prism', detail: 'Taller prism = stronger coupling' },
          { swatch: 'crimson', label: 'Circular cycle tower', detail: 'Upper-triangle mutual import loop' },
          { swatch: 'amber', label: 'Fragile stability link', detail: 'Stable module depends on unstable' },
        ],
      };
    }

    if (viewKey === 'spacetime') {
      const epochs = (model?.epochs || []).length;
      const driftRings = model?.sdlc?.driftRings || [];
      const driftLegend = driftRings.length > 0
        ? [
            { swatch: 'amber', label: 'Deployment drift vector', detail: `${driftRings.filter((r) => r.alignment === 'stale_behind_head').length} lagging HEAD` },
            { swatch: 'slate', label: 'Out-of-band runtime beacon', detail: `${driftRings.filter((r) => r.alignment === 'sha_unavailable').length} sha_unavailable (off-axis)` },
          ]
        : [];
      return {
        title: 'Spacetime Strata',
        stat: epochs > 0 ? `${epochs} strata · HEAD ${model?.headShort || ''}` : `HEAD ${model?.headShort || ''}`,
        summary: 'Chronological crystalline strata rising through commit history up to the glowing cyan HEAD ring. Vertical worldline ribbons connect each module across revisions, and deployment datum rings pin environment drift.',
        hint: 'Use Play / scrubber above dock · Double-click any disc to inspect that revision',
        legend: [
          { swatch: 'cyan', label: 'HEAD astrolabe disc', detail: 'Current committed architecture' },
          { swatch: 'slate', label: 'Historical commit stratum', detail: 'Earlier observed snapshot' },
          { swatch: 'teal', label: 'Module worldline ribbon', detail: 'Continuous module trajectory' },
          { swatch: 'emerald', label: 'Change burst ring', detail: 'Module modified in this commit' },
          ...driftLegend,
        ],
      };
    }

    if (viewKey === 'metrics') {
      const fId = pane?.fieldId || 'four_reality';
      const fieldObj = SCALAR_FIELDS.find((f) => f.id === fId) || SCALAR_FIELDS[0];
      const fieldLabel = fieldObj?.label || 'Proof Posture';
      const fieldBlurb = {
        four_reality: 'Proof Posture contrasts observed modules against cryptographically verified ones, elevating gaps that still need validation proof.',
        betweenness_cb: 'Betweenness highlights architectural crossroads sitting on the most dependency paths across your codebase.',
        sdp_instability: 'Instability measures outgoing vs total dependencies (0.00 = stable core, 1.00 = volatile leaf).',
        observed_churn: 'Observed Churn elevates modules touched most frequently across the loaded commit window.',
      }[fId] || 'Continuous 3D elevation surface mapping architectural intensity across modules.';
      let peakDetail = 'Highest measured concentration in scope';
      if (model && Array.isArray(model.components) && model.components.length > 0) {
        const compSet = slice?.componentIds ? new Set(slice.componentIds) : null;
        let bestId = '';
        let bestVal = -Infinity;
        for (const c of model.components) {
          if (compSet && !compSet.has(c.id)) continue;
          let v = 0;
          if (fId === 'four_reality') {
            v = c.fourReality === 'verified_current' ? 1.0 : c.fourReality === 'proven_stale' ? 0.65 : 0.35;
          } else if (fId === 'betweenness_cb') {
            v = Number(c.cbDir ?? c.centrality ?? 0);
          } else if (fId === 'sdp_instability') {
            v = Number(c.instability ?? 0);
          } else if (fId === 'observed_churn') {
            v = Number(c.churn ?? c.commitCount ?? 0);
          }
          if (v > bestVal) {
            bestVal = v;
            bestId = c.shortId || c.id;
          }
        }
        if (bestId && bestVal > 0) {
          const fmtVal = fId === 'four_reality'
            ? (bestVal >= 0.9 ? 'Verified' : bestVal >= 0.6 ? 'Stale' : 'Observed')
            : (fId === 'sdp_instability' || fId === 'betweenness_cb'
              ? bestVal.toFixed(2)
              : `${Math.round(bestVal)} changes`);
          peakDetail = `Peak: ${bestId} (${fmtVal})`;
        }
      }
      return {
        title: `Metrics · ${fieldLabel}`,
        stat: `${modCount} modules`,
        summary: `A 3D cutaway topographic elevation slab projecting ${fieldLabel.toLowerCase()} across your codebase. ${fieldBlurb}`,
        hint: 'Switch metric pills above the dock · Hover any spire to isolate its neighbors',
        spectrum: true,
        legend: [
          { swatch: 'cyan', label: 'Glass telemetry spire', detail: 'Module elevation needle & crown beacon' },
          { swatch: 'crimson', label: 'Peak hotspot spire', detail: peakDetail },
        ],
      };
    }

    if (viewKey === 'custody') {
      const tasks = (model?.tasks || []).length;
      const contribs = (model?.contributions || []).length;
      const ps = model?.governanceTruth?.proofSummary || null;
      const proofLabel = ps && ps.applicable_total !== null
        ? `Proof ${ps.applicable_verified}/${ps.applicable_total}`
        : 'Proof unobserved';
      const delMode = model?.sdlc?.delivery?.effective_mode || 'observe_only';
      return {
        title: 'Custody Vault',
        stat: `${contribs} commits · ${tasks} tasks · ${proofLabel}`,
        summary: 'Four concentric verification rings radiating from the central repository vault, separated from the outer North-East Custody Delivery Arc. External CI, IaC, and runtime observations never establish Decapod proof.',
        hint: 'Orbit to compare verified vs observed modules · Click any pillar, claim, lease, or delivery stage to inspect',
        legend: [
          { swatch: 'emerald', label: 'Verified & passing pillar', detail: 'Backed by passing candidate-bound validation proof' },
          { swatch: 'cyan', label: 'Observed module / external arc', detail: `External observation · mode: ${delMode}` },
          { swatch: 'amber', label: 'Governance plans, leases & tasks', detail: 'Linked specs, plans, claims, and Decapod todos' },
          { swatch: 'crimson', label: 'Attention, stale proof, or missing link', detail: 'Broken custody link, cycle, or stale receipt' },
        ],
      };
    }

    if (viewKey === 'source') {
      return {
        title: 'Source & Symbols',
        stat: `${modCount} modules`,
        summary: 'Read-only syntax-highlighted code explorer, symbol jump outline, and unified Git commit diff inspector synchronized with your active architectural slice.',
        hint: 'Filter modules on the left · Click any symbol chip to jump · Copy path or code',
        legend: [
          { swatch: 'cyan', label: 'Types, interfaces & structs', detail: 'Structural declarations' },
          { swatch: 'teal', label: 'Functions & methods', detail: 'Callable entrypoints' },
          { swatch: 'emerald', label: 'Diff additions (+)', detail: 'Lines introduced in commit' },
          { swatch: 'crimson', label: 'Diff removals (-)', detail: 'Lines removed in commit' },
        ],
      };
    }


    const activeOverlays = store.getSDLCOverlays ? store.getSDLCOverlays() : {};
    const overlayLegend = [];
    if (activeOverlays.iac) overlayLegend.push({ swatch: 'amber', label: 'IaC brass collar & ribbon', detail: 'Committed infrastructure provisioning link (external observation)' });
    if (activeOverlays.ci) overlayLegend.push({ swatch: 'emerald', label: 'CI run halo', detail: 'Exact-head pass vs stale-behind-head vs failed receipt' });
    if (activeOverlays.runtime) overlayLegend.push({ swatch: 'cyan', label: 'Orbital runtime beacon', detail: 'Deployed environments and dashed telemetry coupling arcs' });
    if (activeOverlays.alerts) overlayLegend.push({ swatch: 'crimson', label: 'Alert / CBOM corona', detail: 'Active operational anomalies or cryptographic findings' });
    if (activeOverlays.secrets) overlayLegend.push({ swatch: 'teal', label: 'Metadata-only secret posture', detail: 'Credential slot & CBOM posture (zero secret values)' });
    return {
      title: 'Architecture Mesh',
      stat: sccCount > 0 ? `${modCount} modules · ${sccCount} cycle${sccCount === 1 ? '' : 's'}` : `${modCount} modules · ${edgeCount} links`,
      summary: 'A live 3D map of your codebase. Each machined monolith is a module grouped inside translucent subsystem shells; toggle quiet IaC, CI, Runtime, Alerts, and Secrets chips above the dock to overlay live SDLC perspective.',
      hint: 'Hover to spotlight 1-hop callers & callees · Click to inspect · Drag to orbit · Scroll to zoom',
      legend: [
        { swatch: 'cyan', label: 'Healthy module monolith', detail: 'Height & form reflect role and mass' },
        { swatch: 'crimson', label: 'Dependency cycle', detail: 'Glowing red aura marks circular imports' },
        { swatch: 'teal', label: 'Module-to-module flow arc', detail: 'Pearls stream caller -> callee' },
        { swatch: 'amber', label: 'Outgoing / fragile dependency', detail: 'Highlighted on hover or stability drift' },
        ...overlayLegend,
      ],
    };
  }

  function desktopRelease() {
    if (surface !== 'local_desktop' || typeof win.webkit?.messageHandlers?.restartDarkmatter?.postMessage !== 'function') return null;
    const release = win.darkmatterRelease;
    if (!release || typeof release.version !== 'string' || !/^\d+\.\d+\.\d+$/.test(release.version) ||
        typeof release.summary !== 'string') return null;
    return { version: release.version, summary: release.summary.slice(0, 165) };
  }

  listen(win, 'darkmatter:release', () => {
    if (desktopRelease()) renderViewGuide();
  });

  function renderViewGuide() {
    if (!btnViewGuide || !popoverViewGuide) return;
    const viewKey = activeViewGuideKey();
    const updateState = store.getViewUpdateState?.(viewKey) || { unread: false, count: 0, items: [] };

    const release = desktopRelease();
    const unread = Boolean(release || updateState.unread);
    btnViewGuide.dataset.viewKey = viewKey;
    btnViewGuide.classList.toggle('is-beaconing', unread);
    if (viewGuideDot) viewGuideDot.classList.toggle('hidden', !unread);
    btnViewGuide.setAttribute(
      'aria-label',
      release ? 'View guide and legend · Darkmatter ' + release.version + ' ready to restart' : updateState.unread
        ? `View guide and legend (${updateState.latestText || 'recent update'})`
        : 'View guide and legend',
    );

    if (!uiState.viewGuideOpen) return;

    const spec = buildViewGuideSpec(viewKey);
    popoverViewGuide.replaceChildren();

    const head = el('div', 'vg-head');
    const titleWrap = el('div', 'vg-title-wrap');
    titleWrap.appendChild(el('span', 'vg-title', spec.title));
    if (spec.stat) titleWrap.appendChild(el('span', 'vg-stat mono', spec.stat));
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close view guide');
    closeBtn.addEventListener('click', () => openViewGuide(false));
    head.appendChild(closeBtn);
    popoverViewGuide.appendChild(head);

    if (release) {
      const card = el('div', 'vg-release');
      const copy = el('div');
      copy.appendChild(el('strong', '', 'Restart for Darkmatter ' + release.version));
      copy.appendChild(el('div', 'vg-release-summary', release.summary));
      const restart = el('button', 'primary-btn', '⌘+R');
      restart.type = 'button';
      restart.setAttribute('aria-label', 'Restart with Darkmatter ' + release.version);
      restart.addEventListener('click', () => win.webkit.messageHandlers.restartDarkmatter.postMessage(release.version));
      card.appendChild(copy);
      card.appendChild(restart);
      popoverViewGuide.appendChild(card);
    }

    popoverViewGuide.appendChild(el('p', 'vg-summary', spec.summary));

    if (spec.spectrum) {
      const rampWrap = el('div', 'vg-spectrum-wrap');
      const rampLabels = el('div', 'vg-spectrum-labels mono');
      rampLabels.appendChild(el('span', '', 'LOW'));
      rampLabels.appendChild(el('span', '', 'ELEVATED'));
      rampLabels.appendChild(el('span', '', 'PEAK'));
      rampWrap.appendChild(rampLabels);
      rampWrap.appendChild(el('div', 'vg-spectrum-bar'));
      popoverViewGuide.appendChild(rampWrap);
    }

    const legendSec = el('div', 'vg-legend');
    legendSec.appendChild(el('div', 'vg-section-label', 'Legend'));
    for (const item of spec.legend) {
      const row = el('div', 'vg-legend-row');
      row.appendChild(el('span', `vg-swatch is-${item.swatch}`));
      const txt = el('div', 'vg-legend-text');
      txt.appendChild(el('span', 'vg-legend-name', item.label));
      if (item.detail) txt.appendChild(el('span', 'vg-legend-detail', item.detail));
      row.appendChild(txt);
      legendSec.appendChild(row);
    }
    popoverViewGuide.appendChild(legendSec);

    if (updateState.items.length > 0) {
      const actSec = el('div', 'vg-updates');
      actSec.appendChild(el('div', 'vg-section-label', updateState.unread ? 'Recent Updates · New' : 'Recent Activity'));
      for (const u of updateState.items.slice(0, 3)) {
        const row = el('div', 'vg-update-row');
        row.appendChild(el('span', `vg-update-dot is-${u.kind || 'update'}`));
        row.appendChild(el('span', 'vg-update-text', u.text));
        row.appendChild(el('span', 'vg-update-time mono', formatAgo(u.ts)));
        actSec.appendChild(row);
      }
      popoverViewGuide.appendChild(actSec);
    }

    if (spec.hint) {
      popoverViewGuide.appendChild(el('div', 'vg-hint', spec.hint));
    }
  }

  function openViewGuide(open, { pinned = false } = {}) {
    if (viewGuideHoverTimer) { clearTimeout(viewGuideHoverTimer); viewGuideHoverTimer = null; }
    if (viewGuideAckTimer) { clearTimeout(viewGuideAckTimer); viewGuideAckTimer = null; }
    if (open) uiState.viewLayersOpen = false;
    uiState.viewGuideOpen = Boolean(open);
    uiState.viewGuidePinned = open ? Boolean(pinned) : false;
    if (uiState.viewGuideOpen) {
      renderViewGuide();
      const key = activeViewGuideKey();
      viewGuideAckTimer = setTimeout(() => {
        store.acknowledgeViewUpdates?.(key);
      }, 450);
    }
    syncOverlayVisibility();
  }





  const VIEW_LAYER_SCHEMAS = Object.freeze({
    mesh: Object.freeze({
      title: 'Mesh Layers',
      presets: Object.freeze([
        Object.freeze({ id: 'default', label: 'Default', patch: {} }),
        Object.freeze({ id: 'clean', label: 'Clean Nodes', patch: { showShells: false, edgesHoverOnly: true } }),
        Object.freeze({ id: 'cycles', label: 'Cycles Only', patch: { onlyCycles: true, showHealthyEdges: false, showShells: false } }),
        Object.freeze({ id: 'structure', label: 'Structure', patch: { showEdges: false, showShells: true } }),
      ]),
      groups: Object.freeze([
        Object.freeze({
          label: 'Geometry',
          items: Object.freeze([
            Object.freeze({ key: 'showShells', label: 'Subsystem group fields', desc: 'Translucent enclosures around module groups' }),
            Object.freeze({ key: 'showCycleHalos', label: 'Cycle halos', desc: 'Red rings on circular dependency modules' }),
            Object.freeze({ key: 'showGovArches', label: 'Tracked arches', desc: 'Gold arcs over Decapod-tracked modules' }),
          ]),
        }),
        Object.freeze({
          label: 'Connection Lines',
          items: Object.freeze([
            Object.freeze({ key: 'showEdges', label: 'Dependency lines', desc: 'Master switch for module-to-module links' }),
            Object.freeze({ key: 'edgesHoverOnly', label: 'Show lines on hover only', desc: 'Hide static lines until hovering a module', dependsOn: 'showEdges' }),
            Object.freeze({ key: 'showIntraGroupEdges', label: 'Within-group lines', desc: 'Links between modules inside the same group', dependsOn: 'showEdges' }),
            Object.freeze({ key: 'showCrossGroupEdges', label: 'Cross-group lines', desc: 'Links crossing between subsystem groups', dependsOn: 'showEdges' }),
            Object.freeze({ key: 'showHealthyEdges', label: 'Normal links', desc: 'Standard acyclic dependency ribbons', dependsOn: 'showEdges' }),
            Object.freeze({ key: 'showRiskEdges', label: 'Cycle & fragile links', desc: 'Circular imports and stability drift', dependsOn: 'showEdges' }),
          ]),
        }),
        Object.freeze({
          label: 'Module Scope',
          items: Object.freeze([
            Object.freeze({ key: 'hideTests', label: 'Hide test modules', desc: 'Exclude tests, fixtures, mocks, and benches' }),
            Object.freeze({ key: 'hideIsolated', label: 'Hide unconnected modules', desc: 'Remove modules with zero dependency lines' }),
            Object.freeze({ key: 'onlyCycles', label: 'Cycles only', desc: 'Focus exclusively on circular dependency rings' }),
            Object.freeze({ key: 'onlyTracked', label: 'Tracked only', desc: 'Show only Decapod-governed modules' }),
          ]),
        }),
      ]),
    }),
    matrix: Object.freeze({
      title: 'Matrix Layers',
      presets: Object.freeze([
        Object.freeze({ id: 'default', label: 'Default', patch: {} }),
        Object.freeze({ id: 'cycles', label: 'Cycles Only', patch: { showHealthyCells: false, showFragileCells: false } }),
        Object.freeze({ id: 'fragile', label: 'Fragile Only', patch: { showHealthyCells: false, showCycleCells: false } }),
        Object.freeze({ id: 'clean', label: 'Clean Deck', patch: { showLabels: false, showDiagonal: false } }),
      ]),
      groups: Object.freeze([
        Object.freeze({
          label: 'Dependency Cells',
          items: Object.freeze([
            Object.freeze({ key: 'showHealthyCells', label: 'Normal dependencies', desc: 'Lower-triangle acyclic cells' }),
            Object.freeze({ key: 'showCycleCells', label: 'Cycle cells & blocks', desc: 'Upper-triangle loops and red block borders' }),
            Object.freeze({ key: 'showFragileCells', label: 'Fragile cells', desc: 'Amber stability-drift dependencies' }),
          ]),
        }),
        Object.freeze({
          label: 'Deck & Guides',
          items: Object.freeze([
            Object.freeze({ key: 'showDiagonal', label: 'Identity diagonal', desc: 'Spine dividing normal and feedback cells' }),
            Object.freeze({ key: 'showHoverArcs', label: 'Hover & selection arcs', desc: 'Crosshair rails and sweeping Bezier arcs' }),
            Object.freeze({ key: 'hideTests', label: 'Hide test modules', desc: 'Exclude tests from matrix rows and columns' }),
          ]),
        }),
      ]),
    }),
    spacetime: Object.freeze({
      title: 'Spacetime Layers',
      presets: Object.freeze([
        Object.freeze({ id: 'default', label: 'Default', patch: {} }),
        Object.freeze({ id: 'worldlines', label: 'Worldlines', patch: { showStrataDiscs: false, showHeadArcs: false } }),
        Object.freeze({ id: 'changes', label: 'Changes Only', patch: { onlyChanged: true, showHeadArcs: false } }),
        Object.freeze({ id: 'clean', label: 'Clean Strata', patch: { showLabels: false, showHeadArcs: false } }),
      ]),
      groups: Object.freeze([
        Object.freeze({
          label: 'Timeline Structure',
          items: Object.freeze([
            Object.freeze({ key: 'showStrataDiscs', label: 'Epoch discs', desc: 'Translucent glass timeline platforms' }),
            Object.freeze({ key: 'showWorldlines', label: 'Worldline conduits', desc: 'Vertical ribbons threading across epochs' }),
            Object.freeze({ key: 'showChangeBursts', label: 'Change bursts', desc: 'Glow rings on newly born or changed nodes' }),
            Object.freeze({ key: 'showHeadArcs', label: 'HEAD dependency arcs', desc: 'Live dependency lines on the top stratum' }),
          ]),
        }),
        Object.freeze({
          label: 'Display & Scope',
          items: Object.freeze([
            Object.freeze({ key: 'onlyChanged', label: 'Changed modules only', desc: 'Hide untouched modules across epochs' }),
          ]),
        }),
      ]),
    }),
    field: Object.freeze({
      title: 'Metrics Layers',
      presets: Object.freeze([
        Object.freeze({ id: 'default', label: 'Default', patch: {} }),
        Object.freeze({ id: 'hotspots', label: 'Hotspots', patch: { onlyHotspots: true, showEdges: false } }),
        Object.freeze({ id: 'surface', label: 'Pure Surface', patch: { showSpires: false, showEdges: false, showLabels: false } }),
        Object.freeze({ id: 'clean', label: 'Clean Terrain', patch: { showEdges: false, showContours: true } }),
      ]),
      groups: Object.freeze([
        Object.freeze({
          label: 'Topography',
          items: Object.freeze([
            Object.freeze({ key: 'showSurface', label: 'Elevation surface', desc: '3D heat-mapped terrain slab and grid' }),
            Object.freeze({ key: 'showContours', label: 'Contour lines', desc: 'Iso-elevation topographic contour rings' }),
            Object.freeze({ key: 'showSpires', label: 'Module spires', desc: 'Telemetry needles and beacons on peaks' }),
            Object.freeze({ key: 'showEdges', label: 'Dependency threads', desc: '3D links draped across the terrain' }),
          ]),
        }),
        Object.freeze({
          label: 'Display & Scope',
          items: Object.freeze([
            Object.freeze({ key: 'onlyHotspots', label: 'Hotspots only', desc: 'Show only highest-elevation spires' }),
            Object.freeze({ key: 'hideTests', label: 'Hide test modules', desc: 'Exclude tests from relief and spires' }),
          ]),
        }),
      ]),
    }),
    governance: Object.freeze({
      title: 'Custody Layers',
      presets: Object.freeze([
        Object.freeze({ id: 'default', label: 'Default', patch: {} }),
        Object.freeze({ id: 'gaps', label: 'Gaps Only', patch: { showVerified: false, showGovMarkers: false } }),
        Object.freeze({ id: 'verified', label: 'Verified Only', patch: { showObserved: false, showAttention: false } }),
        Object.freeze({ id: 'clean', label: 'Clean Vault', patch: { showBindings: false, showLabels: false } }),
      ]),
      groups: Object.freeze([
        Object.freeze({
          label: 'Module Posture',
          items: Object.freeze([
            Object.freeze({ key: 'showVerified', label: 'Verified modules', desc: 'Green elevated modules with current proofs' }),
            Object.freeze({ key: 'showObserved', label: 'Observed modules', desc: 'Modules without verified proof receipts' }),
            Object.freeze({ key: 'showAttention', label: 'Stale & planned', desc: 'Amber stale proofs and unobserved targets' }),
          ]),
        }),
        Object.freeze({
          label: 'Vault & Custody',
          items: Object.freeze([
            Object.freeze({ key: 'showVaultRings', label: 'Vault astrolabe rings', desc: 'Concentric custody tiers and radial spokes' }),
            Object.freeze({ key: 'showGovMarkers', label: 'Outer custody ring', desc: 'Intent bindings, commits, and proof channels' }),
            Object.freeze({ key: 'showBindings', label: 'Binding arcs', desc: 'Gold ribbons linking records to modules' }),
          ]),
        }),
      ]),
    }),
    galaxy: Object.freeze({
      title: 'Galaxy Layers',
      presets: Object.freeze([
        Object.freeze({ id: 'default', label: 'Default', patch: {} }),
        Object.freeze({ id: 'live', label: 'Active Orbs', patch: { onlyLive: true } }),
        Object.freeze({ id: 'clean', label: 'Clean Stars', patch: { showSpiralDust: false, showOrbitalRings: false } }),
      ]),
      groups: Object.freeze([
        Object.freeze({
          label: 'Constellation',
          items: Object.freeze([
            Object.freeze({ key: 'showSpiralDust', label: 'Spiral dust & halos', desc: 'Volumetric 3-arm star-dust per org' }),
            Object.freeze({ key: 'showOrbitalRings', label: 'Astrolabe rings & arms', desc: 'Orbital tracks and spiral conduits' }),
            Object.freeze({ key: 'showLivePulses', label: 'Live update ripples', desc: 'Expanding pulses on active repositories' }),
          ]),
        }),
        Object.freeze({
          label: 'Display & Scope',
          items: Object.freeze([
            Object.freeze({ key: 'onlyLive', label: 'Live repos only', desc: 'Focus on recently updated repositories' }),
          ]),
        }),
      ]),
    }),
    source: Object.freeze({
      title: 'Source Layers',
      presets: Object.freeze([
        Object.freeze({ id: 'default', label: 'Default', patch: {} }),
        Object.freeze({ id: 'prod', label: 'Prod Code', patch: { hideTests: true } }),
        Object.freeze({ id: 'minimal', label: 'Minimal', patch: { showSymbols: false, showLineNumbers: false } }),
      ]),
      groups: Object.freeze([
        Object.freeze({
          label: 'Reader & Tree',
          items: Object.freeze([
            Object.freeze({ key: 'hideTests', label: 'Hide test files', desc: 'Exclude test modules and files from tree' }),
            Object.freeze({ key: 'syntaxHighlight', label: 'Syntax highlighting', desc: 'Colorize keywords, strings, and symbols' }),
            Object.freeze({ key: 'showSymbols', label: 'Symbol navigation', desc: 'Inline symbol jump strip and tree counts' }),
            Object.freeze({ key: 'showLineNumbers', label: 'Line numbers', desc: 'Clickable line gutter in the code reader' }),
          ]),
        }),
      ]),
    }),
  });

  const LABEL_MODE_OPTIONS = Object.freeze([
    Object.freeze({ id: 'full', label: 'Full', desc: 'Full cards with metrics & tags' }),
    Object.freeze({ id: 'compact', label: 'Compact', desc: 'Single-line micro title pills' }),
    Object.freeze({ id: 'hover', label: 'Hover', desc: 'Only show labels on hover or selection' }),
    Object.freeze({ id: 'hidden', label: 'Off', desc: 'Pure 3D geometry without text cards' }),
  ]);

  function isPresetActive(viewKey, presetPatch, currentFilters) {
    const defaults = DEFAULT_VIEW_FILTERS[viewKey] || {};
    const target = { ...defaults, ...presetPatch };
    if (Object.prototype.hasOwnProperty.call(defaults, 'labelMode')) {
      if (Object.prototype.hasOwnProperty.call(presetPatch || {}, 'labelMode')) {
        target.showLabels = target.labelMode !== 'hidden';
      } else if (Object.prototype.hasOwnProperty.call(presetPatch || {}, 'showLabels')) {
        target.labelMode = target.showLabels ? 'full' : 'hidden';
      }
    }
    for (const [k, v] of Object.entries(target)) {
      if (typeof v === 'string') {
        if (String(currentFilters[k] ?? defaults[k]) !== v) return false;
      } else if (Boolean(currentFilters[k]) !== Boolean(v)) {
        return false;
      }
    }
    return true;
  }

  function renderViewLayers() {
    if (!btnViewLayers || !popoverViewLayers) return;
    const viewKey = store.getActiveViewKey?.() || 'mesh';
    const schema = VIEW_LAYER_SCHEMAS[viewKey] || VIEW_LAYER_SCHEMAS.mesh;
    const vf = store.getViewFilters?.(viewKey) || DEFAULT_VIEW_FILTERS[viewKey] || {};
    const activeCount = store.getActiveFilterCount?.(viewKey) || 0;

    btnViewLayers.dataset.viewKey = viewKey;
    btnViewLayers.classList.toggle('has-filters', activeCount > 0);
    if (viewLayersBadge) {
      viewLayersBadge.textContent = activeCount > 0 ? String(activeCount) : '';
      viewLayersBadge.classList.toggle('hidden', activeCount === 0);
    }
    btnViewLayers.setAttribute(
      'aria-label',
      activeCount > 0
        ? `${schema.title} (${activeCount} active ${activeCount === 1 ? 'filter' : 'filters'})`
        : `${schema.title} and visibility filters`,
    );

    if (!uiState.viewLayersOpen) return;

    popoverViewLayers.replaceChildren();

    const head = el('div', 'vl-head');
    const titleWrap = el('div', 'vl-title-wrap');
    titleWrap.appendChild(el('span', 'vl-title', schema.title));
    if (activeCount > 0) {
      titleWrap.appendChild(el('span', 'vl-active-pill mono', `${activeCount} active`));
    }
    head.appendChild(titleWrap);

    const headRight = el('div', 'vl-head-actions');
    if (activeCount > 0) {
      const resetBtn = el('button', 'vl-reset-btn', 'Reset');
      resetBtn.type = 'button';
      resetBtn.addEventListener('click', () => {
        store.resetViewFilters?.(viewKey);
      });
      headRight.appendChild(resetBtn);
    }
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close view layers');
    closeBtn.addEventListener('click', () => openViewLayers(false));
    headRight.appendChild(closeBtn);
    head.appendChild(headRight);
    popoverViewLayers.appendChild(head);

    if (schema.presets?.length) {
      const presetsWrap = el('div', 'vl-presets');
      for (const preset of schema.presets) {
        const active = isPresetActive(viewKey, preset.patch, vf);
        const btn = el('button', `vl-preset-btn${active ? ' is-active' : ''}`, preset.label);
        btn.type = 'button';
        btn.dataset.presetId = preset.id;
        btn.setAttribute('aria-pressed', String(active));
        btn.addEventListener('click', () => {
          const defaults = DEFAULT_VIEW_FILTERS[viewKey] || {};
          store.setViewFilter?.(viewKey, { ...defaults, ...preset.patch });
        });
        presetsWrap.appendChild(btn);
      }
      popoverViewLayers.appendChild(presetsWrap);
    }

    const body = el('div', 'vl-body');
    const defaultsForView = DEFAULT_VIEW_FILTERS[viewKey] || {};
    if (Object.prototype.hasOwnProperty.call(defaultsForView, 'labelMode')) {
      const curLabelMode = normalizeLabelMode(vf.labelMode, vf.showLabels === false ? 'hidden' : 'full');
      const lblGrp = el('div', 'vl-group');
      const lblHead = el('div', 'vl-group-label-row');
      lblHead.appendChild(el('span', 'vl-group-label', 'Label Presence'));
      lblHead.appendChild(el('kbd', 'kbd-hint', 'L'));
      lblGrp.appendChild(lblHead);
      const seg = el('div', 'vl-label-seg');
      seg.setAttribute('role', 'radiogroup');
      seg.setAttribute('aria-label', 'Label presence');
      for (const opt of LABEL_MODE_OPTIONS) {
        const isSel = curLabelMode === opt.id;
        const btn = el('button', `vl-seg-btn${isSel ? ' is-active' : ''}`, opt.label);
        btn.type = 'button';
        btn.dataset.labelMode = opt.id;
        btn.title = opt.desc;
        btn.setAttribute('role', 'radio');
        btn.setAttribute('aria-checked', String(isSel));
        btn.addEventListener('click', () => {
          store.setViewFilter?.(viewKey, { labelMode: opt.id });
        });
        seg.appendChild(btn);
      }
      lblGrp.appendChild(seg);
      body.appendChild(lblGrp);
    }

    for (const group of schema.groups || []) {
      const grpEl = el('div', 'vl-group');
      grpEl.appendChild(el('div', 'vl-group-label', group.label));
      for (const item of group.items) {
        const checked = Boolean(vf[item.key]);
        const dimmed = Boolean(item.dependsOn && !vf[item.dependsOn]);
        const row = el('button', `vl-row${checked ? ' is-on' : ''}${dimmed ? ' is-dimmed' : ''}`);
        row.type = 'button';
        row.setAttribute('role', 'switch');
        row.setAttribute('aria-checked', String(checked));
        row.dataset.filterKey = item.key;

        const txt = el('span', 'vl-row-text');
        txt.appendChild(el('span', 'vl-row-label', item.label));
        if (item.desc) txt.appendChild(el('span', 'vl-row-desc', item.desc));
        row.appendChild(txt);

        const sw = el('span', 'vl-switch');
        sw.setAttribute('aria-hidden', 'true');
        sw.appendChild(el('span', 'vl-thumb'));
        row.appendChild(sw);

        row.addEventListener('click', () => {
          const nextVal = !Boolean(vf[item.key]);
          const patch = { [item.key]: nextVal };
          if (nextVal && item.dependsOn && !vf[item.dependsOn]) {
            patch[item.dependsOn] = true;
          }
          store.setViewFilter?.(viewKey, patch);
        });
        grpEl.appendChild(row);
      }
      body.appendChild(grpEl);
    }
    popoverViewLayers.appendChild(body);
    popoverViewLayers.appendChild(el('div', 'vl-foot', 'V layers · L cycle labels · Shift+1-5 camera angles'));
  }

  function openViewLayers(open) {
    const next = Boolean(open);
    if (next) {
      closeAllPopovers('viewLayers');
    }
    uiState.viewLayersOpen = next;
    if (uiState.viewLayersOpen) {
      renderViewLayers();
    }
    syncOverlayVisibility();
  }





  function activeCameraViewKey() {
    if (store.scaleMode === 'galaxy') return 'galaxy';
    return store.getActivePane()?.representation || 'mesh';
  }

  function getActiveSpatialController() {
    const entry = mountedPanes.get(store.activePaneId) || [...mountedPanes.values()][0] || null;
    if (!entry) return null;
    if (entry.controller?.getMetrics?.()?.fallbackActive) return null;
    return typeof entry.controller?.applyCameraPreset === 'function' ? entry.controller : null;
  }

  function applyActiveCameraPreset(presetIdOrIndex, opts = {}) {
    const ctrl = getActiveSpatialController();
    if (!ctrl) return null;
    const chosen = ctrl.applyCameraPreset(presetIdOrIndex, opts);
    renderCameraPresets();
    return chosen;
  }

  function renderCameraPresets() {
    if (!cameraPresetPill || !cameraPresetSlots) return;
    const viewKey = activeCameraViewKey();
    const isSpatial = viewKey === 'galaxy' || SPATIAL_REPR_SET.has(viewKey);
    const ctrl = getActiveSpatialController();
    const showPill = Boolean(isSpatial && (ctrl || store.model || store.scaleMode === 'galaxy'));
    cameraPresetPill.classList.toggle('hidden', !showPill);
    if (!showPill) {
      if (uiState.cameraPresetsOpen) {
        uiState.cameraPresetsOpen = false;
        syncOverlayVisibility();
      }
      return;
    }

    const presets = getCameraPresetsForView(viewKey);
    const activeId = ctrl?.getActiveCameraPresetId?.() ?? null;

    cameraPresetSlots.replaceChildren();
    presets.forEach((preset, idx) => {
      const isAct = activeId === preset.id;
      const slotBtn = el('button', `cam-slot-btn mono${isAct ? ' is-active' : ''}`, String(idx + 1));
      slotBtn.type = 'button';
      slotBtn.dataset.cameraPreset = preset.id;
      slotBtn.dataset.cameraIndex = String(idx);
      slotBtn.title = `${preset.label} (Shift+${idx + 1}) - ${preset.desc}`;
      slotBtn.setAttribute('aria-label', `Camera angle ${idx + 1}: ${preset.label}`);
      slotBtn.setAttribute('aria-pressed', String(isAct));
      slotBtn.addEventListener('click', (ev) => {
        ev?.stopPropagation?.();
        applyActiveCameraPreset(idx);
      });
      cameraPresetSlots.appendChild(slotBtn);
    });

    if (!uiState.cameraPresetsOpen || !popoverCameraPresets) return;

    popoverCameraPresets.replaceChildren();
    const head = el('div', 'cam-pop-head');
    const titleWrap = el('div', 'vl-title-wrap');
    const viewTitle = viewKey === 'galaxy' ? 'Galaxy'
      : viewKey === 'field' ? 'Metrics'
      : viewKey === 'governance' ? 'Custody'
      : viewKey.charAt(0).toUpperCase() + viewKey.slice(1);
    titleWrap.appendChild(el('span', 'vl-title', `${viewTitle} Camera Angles`));
    head.appendChild(titleWrap);

    const headRight = el('div', 'vl-head-actions');
    const resetBtn = el('button', 'vl-reset-btn', 'Reset');
    resetBtn.type = 'button';
    resetBtn.title = 'Reset camera to default angle (R)';
    resetBtn.addEventListener('click', () => {
      applyActiveCameraPreset(0);
    });
    headRight.appendChild(resetBtn);

    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close camera angles');
    closeBtn.addEventListener('click', () => openCameraPresets(false));
    headRight.appendChild(closeBtn);
    head.appendChild(headRight);
    popoverCameraPresets.appendChild(head);

    const list = el('div', 'cam-pop-list');
    presets.forEach((preset, idx) => {
      const isAct = activeId === preset.id;
      const row = el('button', `cam-pop-row${isAct ? ' is-active' : ''}`);
      row.type = 'button';
      row.dataset.cameraPreset = preset.id;
      row.setAttribute('aria-pressed', String(isAct));

      const numBadge = el('span', 'cam-pop-num mono', String(idx + 1));
      row.appendChild(numBadge);

      const txt = el('span', 'cam-pop-text');
      const nameRow = el('span', 'cam-pop-label', preset.label);
      if (idx === 0) {
        const defTag = el('span', 'cam-pop-default', 'Default');
        nameRow.appendChild(defTag);
      }
      txt.appendChild(nameRow);
      txt.appendChild(el('span', 'cam-pop-desc', preset.desc));
      row.appendChild(txt);

      row.appendChild(el('kbd', 'kbd-hint', `Shift+${idx + 1}`));
      row.addEventListener('click', () => {
        applyActiveCameraPreset(idx);
      });
      list.appendChild(row);
    });
    popoverCameraPresets.appendChild(list);
    popoverCameraPresets.appendChild(el('div', 'vl-foot', 'Drag: Orbit · Shift+Drag: Pan · Shift+Scroll: Fine zoom'));
  }

  function openCameraPresets(open) {
    const next = Boolean(open);
    if (next) {
      closeAllPopovers('cameraPresets');
    }
    uiState.cameraPresetsOpen = next;
    if (uiState.cameraPresetsOpen) {
      renderCameraPresets();
    }
    syncOverlayVisibility();
  }

  function openShortcuts(open) {
    closeAllPopovers(open ? 'shortcuts' : null);
    uiState.shortcutsOpen = Boolean(open);
    if (uiState.shortcutsOpen) {
      renderShortcutsModal();
    }
    syncOverlayVisibility();
  }





  function addThirdPane() {
    if (store.panes.length >= 3) return;
    const usedReprs = new Set(store.panes.map((p) => p.representation));
    const fallbackOrder = ['spacetime', 'matrix', 'field', 'governance', 'source', 'mesh'];
    const nextRepr = fallbackOrder.find((r) => !usedReprs.has(r)) || 'spacetime';
    const active = store.getActivePane() || store.panes[0];
    const slice = store.getSlice(active?.sliceId);
    const historicalExperiment = slice?.is_hypothetical && slice.epochId;
    const paneId = ['pane_1', 'pane_2', 'pane_3'].find((id) => !store.getPane(id));
    const pane3 = {
      paneId,
      sliceId: active?.sliceId || 'slice_repo',
      representation: historicalExperiment ? 'matrix' : nextRepr,
      epochId: active?.epochId ?? null,
      fieldId: active?.fieldId || 'four_reality',
    };
    store.panes = [...store.panes, pane3];
    store.activePaneId = paneId;
    store._emit('pane_split', { paneId });
  }

  function renderPaneMicroHeader(headerEl, pane) {
    headerEl.replaceChildren();
    const isSplit = store.scaleMode !== 'galaxy' && store.panes.length >= 2;
    headerEl.classList.toggle('hidden', !isSplit);
    if (!isSplit || !store.model) return;

    const slice = store.getSlice(pane.sliceId);
    const historicalExperiment = Boolean(slice?.is_hypothetical && slice.epochId);
    const left = el('div', 'pane-micro-group');
    left.appendChild(el('span', 'pane-id-dot'));


    const sliceSel = el('select', 'pane-micro-select');
    sliceSel.setAttribute('aria-label', `Slice for ${pane.paneId}`);
    for (const s of store.slices) {
      const opt = el('option', '', `${s.name} (${s.componentIds.length})`);
      opt.value = s.id;
      opt.selected = s.id === pane.sliceId;
      sliceSel.appendChild(opt);
    }
    sliceSel.addEventListener('change', () => {
      store.setActivePane(pane.paneId);
      store.setPaneSlice(pane.paneId, sliceSel.value);
    });
    left.appendChild(sliceSel);


    const reprSel = el('select', 'pane-micro-select');
    reprSel.setAttribute('aria-label', `Representation for ${pane.paneId}`);
    reprSel.disabled = historicalExperiment;
    for (const r of REPRESENTATIONS) {
      const opt = el('option', '', `${r.shortLabel} (${r.dim})`);
      opt.value = r.id;
      opt.selected = r.id === pane.representation;
      reprSel.appendChild(opt);
    }
    reprSel.addEventListener('change', () => {
      store.setActivePane(pane.paneId);
      store.setPaneRepresentation(pane.paneId, reprSel.value);
    });
    left.appendChild(reprSel);


    const epSel = el('select', 'pane-micro-select');
    epSel.setAttribute('aria-label', `Temporal epoch for ${pane.paneId}`);
    epSel.disabled = historicalExperiment;
    const headOpt = el('option', '', `HEAD · ${store.model.headShort}`);
    headOpt.value = '';
    headOpt.selected = !pane.epochId;
    epSel.appendChild(headOpt);
    for (const ep of store.model.epochs || []) {
      const opt = el('option', '', ep.label);
      opt.value = ep.epoch_id;
      opt.selected = ep.epoch_id === pane.epochId;
      epSel.appendChild(opt);
    }
    epSel.addEventListener('change', () => {
      store.setActivePane(pane.paneId);
      store.setPaneEpoch(pane.paneId, epSel.value || null);
    });
    left.appendChild(epSel);


    if (pane.representation === 'mesh' || pane.representation === 'field') {
      const fldSel = el('select', 'pane-micro-select');
      fldSel.setAttribute('aria-label', `Scalar field for ${pane.paneId}`);
      for (const f of SCALAR_FIELDS) {
        const opt = el('option', '', f.shortLabel);
        opt.value = f.id;
        opt.selected = f.id === pane.fieldId;
        fldSel.appendChild(opt);
      }
      fldSel.addEventListener('change', () => {
        store.setActivePane(pane.paneId);
        store.setPaneField(pane.paneId, fldSel.value);
      });
      left.appendChild(fldSel);
    }

    headerEl.appendChild(left);


    const right = el('div', 'pane-micro-group');
    const expandBtn = el('button', 'pane-micro-btn', 'Expand');
    expandBtn.type = 'button';
    expandBtn.title = 'Focus this pane solo across full stage';
    expandBtn.addEventListener('click', (e) => {
      e.stopPropagation();
      const keep = { ...pane, paneId: 'pane_1' };
      for (const p of store.panes) {
        if (p.paneId !== pane.paneId) store.registry.clearPane(p.paneId);
      }
      store.panes = [keep];
      store.activePaneId = 'pane_1';
      store._emit('reintegrated', { paneId: 'pane_1' });
    });
    right.appendChild(expandBtn);

    if (store.panes.length > 1) {
      const closeBtn = el('button', 'pop-close pane-micro-close', '\u00d7');
      closeBtn.type = 'button';
      closeBtn.title = `Close ${pane.paneId}`;
      closeBtn.addEventListener('click', (e) => {
        e.stopPropagation();
        store.closePane(pane.paneId);
      });
      right.appendChild(closeBtn);
    }
    headerEl.appendChild(right);
  }

  function describeWebGLFallback(reason, detail) {
    if (reason === 'shader_setup_failed') {
      return detail || 'WebGL2 shader setup failed: displaying accessible 2D architecture view.';
    }
    if (reason === 'webgl_context_lost') {
      return detail || 'WebGL2 graphics context was lost: displaying accessible 2D architecture view.';
    }
    return detail || 'WebGL2 is unavailable in this browser: displaying accessible 2D architecture view.';
  }

  function mountMeshWithFallback(viewportEl, pane) {
    viewportEl.replaceChildren();
    const meshHost = el('div', 'pane-mesh-host');
    meshHost.style.cssText = 'position:absolute;inset:0;width:100%;height:100%;';
    viewportEl.appendChild(meshHost);

    let meshCtrl = null;
    let fallbackCtrl = null;
    let fallbackWrap = null;
    let fallbackMode = pane.representation && pane.representation !== 'mesh' ? pane.representation : 'matrix';
    let fallbackReason = null;
    let fallbackDetail = null;
    let destroyed = false;

    function tearDownFallback() {
      if (fallbackCtrl) {
        try {
          fallbackCtrl.destroy?.();
        } catch {}
        fallbackCtrl = null;
      }
      if (fallbackWrap && fallbackWrap.parentNode === viewportEl) {
        viewportEl.removeChild(fallbackWrap);
      }
      fallbackWrap = null;
      fallbackReason = null;
      fallbackDetail = null;
    }

    function activateFallback(reason, detail, keepMeshForRestore) {
      if (destroyed) return;
      if (!keepMeshForRestore && meshCtrl) {
        try {
          meshCtrl.destroy?.();
        } catch {}
        meshCtrl = null;
        if (meshHost.parentNode === viewportEl) {
          viewportEl.removeChild(meshHost);
        }
      } else if (meshHost) {
        meshHost.style.display = 'none';
      }

      if (fallbackWrap && fallbackReason === reason) {
        return;
      }
      tearDownFallback();
      fallbackReason = reason || 'webgl2_unavailable';
      fallbackDetail = describeWebGLFallback(fallbackReason, detail);

      fallbackWrap = el('div', 'dm-render-fallback');
      fallbackWrap.dataset.renderFallback = 'true';
      fallbackWrap.dataset.renderFallbackReason = fallbackReason;
      fallbackWrap.dataset.fallbackRepresentation = fallbackMode;

      const banner = el('div', 'dm-render-fallback-banner');
      banner.setAttribute('role', 'status');
      banner.setAttribute('aria-live', 'polite');

      const msg = el('span', 'dm-render-fallback-text', fallbackDetail);
      banner.appendChild(msg);

      const switcher = el('div', 'dm-render-fallback-switch');
      switcher.setAttribute('role', 'group');
      switcher.setAttribute('aria-label', 'Accessible 2D representation');
      const fallbackModes = [
        ['matrix', 'Matrix'],
        ['field', 'Field'],
        ['spacetime', 'Spacetime'],
      ];
      for (const [mode, label] of fallbackModes) {
        const btn = el('button', 'dm-render-fallback-btn', label);
        btn.type = 'button';
        btn.dataset.fallbackMode = mode;
        btn.setAttribute('aria-pressed', String(fallbackMode === mode));
        if (fallbackMode === mode) btn.classList.add('is-active');
        btn.addEventListener('click', () => {
          if (destroyed || fallbackMode === mode) return;
          fallbackMode = mode;
          const prevReason = fallbackReason;
          const prevDetail = fallbackDetail;
          tearDownFallback();
          activateFallback(prevReason, prevDetail, keepMeshForRestore);
        });
        switcher.appendChild(btn);
      }
      banner.appendChild(switcher);

      const fallbackHost = el('div', 'dm-render-fallback-stage');
      fallbackWrap.appendChild(banner);
      fallbackWrap.appendChild(fallbackHost);
      viewportEl.appendChild(fallbackWrap);

      fallbackCtrl = mountPlanarView(fallbackHost, store, pane.paneId, fallbackMode);

      const estateFallbackEl = el('div', 'dm-fallback-estate hidden');
      estateFallbackEl.setAttribute('data-fallback-estate', 'true');
      fallbackHost.appendChild(estateFallbackEl);

      const syncEstateFallback = () => {
        const showEstate = store.scaleMode === 'galaxy' || !store.model;
        estateFallbackEl.classList.toggle('hidden', !showEstate);
        if (!showEstate) {
          estateFallbackEl.replaceChildren();
          return;
        }
        estateFallbackEl.replaceChildren();
        const header = el('div', 'dm-fallback-estate-head');
        header.appendChild(el('h3', 'dm-fallback-estate-title', 'Workspaces (Accessible 2D View)'));
        header.appendChild(el('p', 'dm-fallback-estate-sub', 'Select a repository to inspect its dependency matrix, metric field, or commit spacetime without WebGL2.'));
        estateFallbackEl.appendChild(header);
        const constellationRepos = typeof store.getConstellationRepos === 'function' ? store.getConstellationRepos() : [];
        const rawRepos = constellationRepos.length > 0 ? constellationRepos : (Array.isArray(store.estate) ? store.estate : []);
        const repos = rawRepos.filter(Boolean);
        if (repos.length === 0) {
          estateFallbackEl.appendChild(el('p', 'dm-fallback-estate-empty', 'No repositories discovered in this session yet.'));
          return;
        }
        const grid = el('div', 'dm-fallback-estate-grid');
        for (const r of repos.slice(0, 48)) {
          const card = el('button', 'dm-fallback-repo-card');
          card.type = 'button';
          card.dataset.fallbackRepoKey = r.repo_key || '';
          const top = el('div', 'dm-fallback-repo-top');
          top.appendChild(el('span', 'dm-fallback-repo-name', r.repository || r.repo_key || 'Repository'));
          top.appendChild(el('span', 'dm-fallback-repo-badge mono', 'Open 2D'));
          card.appendChild(top);
          const metaParts = [];
          if (r.organization_name) metaParts.push(r.organization_name);
          if (r.tasks_open != null) metaParts.push(`${r.tasks_open} open`);
          if (r.tasks_done != null) metaParts.push(`${r.tasks_done} done`);
          if (metaParts.length > 0) {
            card.appendChild(el('div', 'dm-fallback-repo-meta mono', metaParts.join(' · ')));
          }
          card.addEventListener('click', () => {
            activateRepositorySelection(r.repo_key, r).catch((err) => {
              uiState.loadError = err?.message || 'Unable to load repository.';
              renderLoadErrorOverlay();
              renderTelemetryPulse();
            });
          });
          grid.appendChild(card);
        }
        estateFallbackEl.appendChild(grid);
      };
      syncEstateFallback();
      const unsubEstateFallback = typeof store.subscribe === 'function'
        ? store.subscribe(() => { if (!destroyed) syncEstateFallback(); })
        : null;
      const origUpdate = fallbackCtrl?.update;
      const origDestroy = fallbackCtrl?.destroy;
      if (fallbackCtrl) {
        fallbackCtrl.update = () => {
          syncEstateFallback();
          origUpdate?.();
        };
        fallbackCtrl.destroy = () => {
          unsubEstateFallback?.();
          origDestroy?.();
        };
      }
    }

    function onRenderStateChange(state) {
      if (destroyed) return;
      if (state?.ok) {
        tearDownFallback();
        if (meshHost.parentNode !== viewportEl) {
          viewportEl.appendChild(meshHost);
        }
        meshHost.style.display = '';
        meshCtrl?.resize?.();
        return;
      }
      const keepForRestore = state?.reason === 'webgl_context_lost';
      activateFallback(state?.reason || 'webgl2_unavailable', state?.detail, keepForRestore);
    }

    meshCtrl = mountMesh3DView(meshHost, store, pane.paneId, {
      flightInput,
      flightSpeed: () => flightSpeed,
      onRenderStateChange,
      onCameraPresetChange: () => {
        if (!destroyed) renderCameraPresets();
      },
      onSelectConstellationRepo: (repoKey, star) => {
        return activateRepositorySelection(repoKey, star).catch((err) => {
          uiState.loadError = err?.message || 'Unable to load repository.';
          renderLoadErrorOverlay();
          renderTelemetryPulse();
        });
      },
    });
    const initialMetrics = meshCtrl.getMetrics?.();
    if (!initialMetrics?.glContextOk) {
      const reason = initialMetrics?.fallbackReason || 'webgl2_unavailable';
      const keepForRestore = reason === 'webgl_context_lost';
      activateFallback(reason, initialMetrics?.fallbackDetail, keepForRestore);
    }

    return {
      update: () => (fallbackCtrl ? fallbackCtrl.update?.() : meshCtrl?.update?.()),
      updateHover: () => (fallbackCtrl ? fallbackCtrl.update?.() : meshCtrl?.updateHover?.()),
      resize: () => (fallbackCtrl ? fallbackCtrl.resize?.() : meshCtrl?.resize?.()),
      syncFallbackRepresentation: (nextRepr) => {
        if (!fallbackCtrl || destroyed) return;
        const nextMode = nextRepr && nextRepr !== 'mesh' ? nextRepr : 'matrix';
        if (nextMode === fallbackMode) return;
        fallbackMode = nextMode;
        const prevReason = fallbackReason;
        const prevDetail = fallbackDetail;
        const keepMeshForRestore = prevReason === 'webgl_context_lost';
        tearDownFallback();
        activateFallback(prevReason, prevDetail, keepMeshForRestore);
      },
      browseTarget: direction => !fallbackCtrl && meshCtrl?.browseTarget?.(direction),
      activateTarget: () => !fallbackCtrl && meshCtrl?.activateTarget?.(),
      clearTarget: () => !fallbackCtrl && meshCtrl?.clearTarget?.(),
      flyCamera: (keys, dt) => !fallbackCtrl && meshCtrl?.flyCamera?.(keys, dt),
      returnFromFlight: () => !fallbackCtrl && meshCtrl?.returnFromFlight?.(),
      snapCamera: () => meshCtrl?.snapCamera?.(),
      resetCamera: () => (fallbackCtrl ? fallbackCtrl.resetCamera?.() : meshCtrl?.resetCamera?.()),
      setCameraAngles: (...args) => meshCtrl?.setCameraAngles?.(...args),
      applyCameraPreset: (...args) => meshCtrl?.applyCameraPreset?.(...args),
      getCameraPresets: () => meshCtrl?.getCameraPresets?.() || [],
      getActiveCameraPresetId: () => meshCtrl?.getActiveCameraPresetId?.() ?? null,
      focusGalaxyOrg: (orgId) => meshCtrl?.focusGalaxyOrg?.(orgId),
      getGalaxyTarget: (kind, id) => fallbackCtrl ? null : meshCtrl?.getGalaxyTarget?.(kind, id),
      focusGalaxyStar: (repoKey) => meshCtrl?.focusGalaxyStar?.(repoKey),
      focusPrimitiveById: (...args) => meshCtrl?.focusPrimitiveById?.(...args),
      getCameraPose: () => meshCtrl?.getCameraPose?.() || null,
      restoreCameraPose: (pose) => meshCtrl?.restoreCameraPose?.(pose),
      canFocusComponent: (record) => Boolean(meshCtrl?.canFocusComponent?.(record)),
      focusComponent: (record) => meshCtrl?.focusComponent?.(record),
      hasComponentFocus: () => Boolean(meshCtrl?.hasComponentFocus?.()),
      returnFromComponentFocus: () => meshCtrl?.returnFromComponentFocus?.(),
      setSuspended: (next) => meshCtrl?.setSuspended?.(next),
      getResourceState: () => {
        if (meshCtrl?.getResourceState) return meshCtrl.getResourceState();
        return {
          paneId,
          running: false,
          suspended: Boolean(doc && doc.hidden === true),
          explicitlySuspended: false,
          documentHidden: Boolean(doc && doc.hidden === true),
          frameCount: 0,
          glContextOk: false,
        };
      },
      getMetrics: () => {
        if (fallbackCtrl) {
          return {
            ...(fallbackCtrl.getMetrics?.() || {}),
            glContextOk: false,
            fallbackActive: true,
            fallbackReason,
            fallbackRepresentation: fallbackMode,
          };
        }
        return {
          ...(meshCtrl?.getMetrics?.() || {}),
          fallbackActive: false,
        };
      },
      destroy: () => {
        if (destroyed) return;
        destroyed = true;
        tearDownFallback();
        if (meshCtrl) {
          try {
            meshCtrl.destroy?.();
          } catch {}
          meshCtrl = null;
        }
        if (meshHost.parentNode === viewportEl) {
          viewportEl.removeChild(meshHost);
        }
      },
    };
  }

  let spacetimePlayTimer = null;
  let spacetimePlayingPaneId = null;
  let spacetimeStepFn = null;
  let spacetimeSuspendedByVisibility = false;
  let workspaceVisibilitySuspended = Boolean(doc && doc.hidden === true);
  let visibilitySuspendCount = 0;
  let visibilityResumeCount = 0;

  function stopSpacetimePlayback() {
    if (spacetimePlayTimer !== null) {
      clearInterval(spacetimePlayTimer);
      spacetimePlayTimer = null;
    }
    spacetimePlayingPaneId = null;
    spacetimeStepFn = null;
    spacetimeSuspendedByVisibility = false;
  }

  function suspendSpacetimePlaybackForVisibility() {
    if (spacetimePlayTimer !== null) {
      clearInterval(spacetimePlayTimer);
      spacetimePlayTimer = null;
      spacetimeSuspendedByVisibility = true;
    }
  }

  function resumeSpacetimePlaybackAfterVisibility() {
    if (!spacetimeSuspendedByVisibility || !spacetimePlayingPaneId || typeof spacetimeStepFn !== 'function') {
      spacetimeSuspendedByVisibility = false;
      return;
    }
    spacetimeSuspendedByVisibility = false;
    const pNow = store.getPane(spacetimePlayingPaneId);
    if (!pNow || pNow.representation !== 'spacetime') {
      stopSpacetimePlayback();
      return;
    }
    spacetimePlayTimer = setInterval(spacetimeStepFn, 1350);
  }





  function findRenderedRecord(paneId, predicate) {
    const all = store.registry.listAll();
    const exact = all.find((r) => r.pane_id === paneId && predicate(r));
    return exact || all.find(predicate) || null;
  }

  function focusAndSelectRecord(paneId, rec, controller) {
    if (!rec) return false;
    store.setActivePane(paneId);
    store.selectRecord(rec);
    const ctrl = controller || mountedPanes.get(paneId)?.controller;
    if (ctrl?.focusPrimitiveById?.(rec.primitive_id)) return true;
    if (ctrl?.focusComponent?.(rec)) return true;
    return true;
  }

  let lensHoverCloseTimer = null;
  let lensExplorerPinned = false;
  let lensOpeningFromHover = false;
  function cancelLensHoverClose() {
    if (lensHoverCloseTimer) { clearTimeout(lensHoverCloseTimer); lensHoverCloseTimer = null; }
  }
  function scheduleLensHoverClose() {
    if (lensExplorerPinned) return;
    cancelLensHoverClose();
    lensHoverCloseTimer = setTimeout(() => {
      if (!lensExplorerPinned && uiState.lensExplorerOpen) openLensExplorer(null);
    }, 240);
  }

  function openLensExplorer(spec, { fromHover = false } = {}) {
    const hoverTrigger = Boolean(fromHover || lensOpeningFromHover);
    cancelLensHoverClose();
    if (!spec) {
      lensExplorerPinned = false;
      closeAllPopovers(null);
      syncOverlayVisibility();
      return;
    }
    const sameKey = uiState.lensExplorerOpen &&
      uiState.lensExplorerSpec?.key === spec.key &&
      uiState.lensExplorerSpec?.paneId === spec.paneId;
    if (sameKey) {
      if (hoverTrigger) return;
      if (!lensExplorerPinned) {
        lensExplorerPinned = true;
        return;
      }
      lensExplorerPinned = false;
      uiState.lensExplorerOpen = false;
      uiState.lensExplorerSpec = null;
      uiState.lensExplorerQuery = '';
      syncOverlayVisibility();
      for (const entry of mountedPanes.values()) {
        const p = store.getPane(entry.paneEl?.dataset?.paneId);
        if (p) renderPaneLensBar(entry.lensBarEl, p, entry.controller);
      }
      return;
    }
    closeAllPopovers('lensExplorer');
    lensExplorerPinned = !hoverTrigger;
    uiState.lensExplorerOpen = true;
    uiState.lensExplorerSpec = spec;
    uiState.lensExplorerQuery = '';
    renderLensExplorer();
    syncOverlayVisibility();
    for (const entry of mountedPanes.values()) {
      const p = store.getPane(entry.paneEl?.dataset?.paneId);
      if (p) renderPaneLensBar(entry.lensBarEl, p, entry.controller);
    }
  }

  function renderLensExplorer() {
    if (!popoverLensExplorer) return;
    const spec = uiState.lensExplorerSpec;
    if (!uiState.lensExplorerOpen || !spec) return;

    popoverLensExplorer.replaceChildren();
    const head = el('div', 'le-head');
    const titleWrap = el('div', 'vl-title-wrap');
    titleWrap.appendChild(el('span', 'vl-title', spec.title));
    titleWrap.appendChild(el('span', `le-count mono${spec.tone ? ` is-${spec.tone}` : ''}`, String(spec.items.length)));
    head.appendChild(titleWrap);

    const actions = el('div', 'vl-head-actions');
    if (spec.quickFilter) {
      const qf = spec.quickFilter;
      const curVf = store.getViewFilters?.(qf.viewKey) || {};
      const isApplied = qf.isActive ? qf.isActive(curVf) : false;
      const qBtn = el('button', `le-filter-btn${isApplied ? ' is-active' : ''}`, isApplied ? (qf.resetLabel || 'Show All') : qf.label);
      qBtn.type = 'button';
      qBtn.setAttribute('aria-pressed', String(isApplied));
      qBtn.addEventListener('click', () => {
        if (isApplied) {
          store.resetViewFilters?.(qf.viewKey);
        } else {
          const defaults = DEFAULT_VIEW_FILTERS[qf.viewKey] || {};
          store.setViewFilter?.(qf.viewKey, { ...defaults, ...qf.patch });
        }
        renderLensExplorer();
      });
      actions.appendChild(qBtn);
    }
    if (spec.clearAction) {
      const clrBtn = el('button', 'le-filter-btn is-active', spec.clearAction.label || 'Show All');
      clrBtn.type = 'button';
      clrBtn.dataset.lensClearFilter = 'true';
      clrBtn.addEventListener('click', () => {
        spec.clearAction.onClear?.();
      });
      actions.appendChild(clrBtn);
    }
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close telemetry explorer');
    closeBtn.addEventListener('click', () => openLensExplorer(null));
    actions.appendChild(closeBtn);
    head.appendChild(actions);
    popoverLensExplorer.appendChild(head);

    if (spec.summary) {
      popoverLensExplorer.appendChild(el('div', 'le-summary', spec.summary));
    }

    const q = uiState.lensExplorerQuery.trim().toLowerCase();
    if (spec.items.length > 7) {
      const searchWrap = el('div', 'le-search-wrap');
      const input = el('input', 'le-search-input');
      input.type = 'search';
      input.placeholder = `Filter ${spec.items.length} items\u2026`;
      input.value = uiState.lensExplorerQuery;
      input.setAttribute('aria-label', `Filter ${spec.title}`);
      input.addEventListener('input', () => {
        uiState.lensExplorerQuery = input.value;
        renderLensExplorer();
        const refocused = popoverLensExplorer.querySelector('.le-search-input');
        if (refocused) {
          refocused.focus({ preventScroll: true });
          refocused.setSelectionRange?.(refocused.value.length, refocused.value.length);
        }
      });
      searchWrap.appendChild(input);
      popoverLensExplorer.appendChild(searchWrap);
    }

    const filtered = q
      ? spec.items.filter((it) => `${it.title} ${it.subtitle || ''} ${it.badge || ''}`.toLowerCase().includes(q))
      : spec.items;

    const list = el('div', 'le-list');
    if (filtered.length === 0) {
      list.appendChild(el('div', 'le-empty', spec.emptyText || 'No matching items in this view.'));
    } else {
      for (const item of filtered.slice(0, 60)) {
        const row = el('button', `le-row${item.isActive ? ' is-active' : ''}`);
        row.type = 'button';
        const main = el('span', 'le-row-main');
        const dot = el('span', `le-dot${item.tone ? ` is-${item.tone}` : ''}`);
        dot.setAttribute('aria-hidden', 'true');
        main.appendChild(dot);
        const textWrap = el('span', 'le-row-text');
        textWrap.appendChild(el('span', 'le-row-title', item.title));
        if (item.subtitle) textWrap.appendChild(el('span', 'le-row-sub mono', item.subtitle));
        main.appendChild(textWrap);
        row.appendChild(main);
        if (item.badge) {
          row.appendChild(el('span', `le-row-badge mono${item.tone ? ` is-${item.tone}` : ''}`, item.badge));
        }
        if (typeof item.onHover === 'function') {
          row.addEventListener('pointerenter', () => item.onHover(true));
          row.addEventListener('pointerleave', () => item.onHover(false));
        }
        row.addEventListener('click', () => {
          item.onSelect?.();
          if (item.keepOpen !== true) {
            openLensExplorer(null);
          }
        });
        list.appendChild(row);
      }
      if (filtered.length > 60) {
        list.appendChild(el('div', 'le-more mono', `Showing 60 of ${filtered.length} · type above to narrow`));
      }
    }
    popoverLensExplorer.appendChild(list);
  }

  function makeLensStatBtn(lensBarEl, { key, label, tone = '', paneId, title, onOpen }) {
    const isOpen = Boolean(
      uiState.lensExplorerOpen &&
      uiState.lensExplorerSpec?.key === key &&
      uiState.lensExplorerSpec?.paneId === paneId,
    );
    const btn = el('button', `mesh-lens-stat is-explorable${tone ? ` ${tone}` : ''}${isOpen ? ' is-open' : ''}`, label);
    btn.type = 'button';
    btn.dataset.lensStat = key;
    btn.title = title || `Explore ${label}`;
    btn.setAttribute('aria-haspopup', 'dialog');
    btn.setAttribute('aria-expanded', String(isOpen));
    btn.addEventListener('pointerenter', (ev) => {
      if (ev?.pointerType === 'touch') return;
      cancelLensHoverClose();
      lensOpeningFromHover = true;
      try {
        onOpen({ fromHover: true });
      } finally {
        lensOpeningFromHover = false;
      }
    });
    btn.addEventListener('pointerleave', (ev) => {
      if (ev?.pointerType === 'touch') return;
      scheduleLensHoverClose();
    });
    btn.addEventListener('click', (ev) => {
      ev?.stopPropagation?.();
      onOpen({ fromHover: false });
    });
    lensBarEl.appendChild(btn);
    return btn;
  }

  function renderPaneLensBar(lensBarEl, pane, controller) {
    if (!lensBarEl) return;
    const model = store.model;
    const repr = store.scaleMode === 'galaxy' ? 'mesh' : pane?.representation || 'mesh';
    const isFallback = Boolean(controller?.getMetrics?.()?.fallbackActive);
    if (spacetimePlayingPaneId === pane?.paneId && repr !== 'spacetime') {
      stopSpacetimePlayback();
    }
    if (isFallback || repr === 'source') {
      lensBarEl.hidden = true;
      lensBarEl.replaceChildren();
      return;
    }


    if (store.scaleMode === 'galaxy') {
      const repos = store.getConstellationRepos();
      const orgs = store.constellation.organizations || [];
      const liveSet = store.constellation.livePulses || new Set();
      if (repos.length === 0 && orgs.length === 0) {
        lensBarEl.hidden = true;
        lensBarEl.replaceChildren();
        return;
      }
      const normOrgKey = (val) => String(val || '').trim().toLowerCase();
      const repoOrgKey = (r) => normOrgKey(
        r?.organization_slug || r?.org_slug || r?.org || r?.organization_id ||
        (String(r?.repository || '').includes('/') ? String(r.repository).split('/')[0] : '')
      );
      const matchesSelectedOrg = (r, targetKey) => {
        if (!targetKey) return true;
        const rk = repoOrgKey(r);
        if (rk && rk === targetKey) return true;
        const oid = normOrgKey(r?.organization_id);
        return Boolean(oid && oid === targetKey);
      };
      const selectedOrgObj = uiState.galaxyOrgFilter
        ? orgs.find((o) => normOrgKey(o.slug || o.id) === uiState.galaxyOrgFilter || normOrgKey(o.id) === uiState.galaxyOrgFilter) || null
        : null;
      if (uiState.galaxyOrgFilter && !selectedOrgObj) {
        uiState.galaxyOrgFilter = null;
      }
      const activeOrgFilter = uiState.galaxyOrgFilter;
      const selectedOrgLabel = selectedOrgObj ? (selectedOrgObj.label || selectedOrgObj.slug || selectedOrgObj.id) : '';
      const scopedRepos = activeOrgFilter ? repos.filter((r) => matchesSelectedOrg(r, activeOrgFilter)) : repos;

      const clearOrgFilter = () => {
        uiState.galaxyOrgFilter = null;
        controller?.resetView?.();
        for (const entry of mountedPanes.values()) {
          const p = store.getPane(entry.paneEl?.dataset?.paneId);
          if (p) renderPaneLensBar(entry.lensBarEl, p, entry.controller);
        }
        if (uiState.lensExplorerOpen && uiState.lensExplorerSpec?.key === 'galaxy_orgs') {
          uiState.lensExplorerSpec = buildOrgsSpec();
          renderLensExplorer();
        } else if (uiState.lensExplorerOpen && uiState.lensExplorerSpec?.key === 'galaxy_repos') {
          uiState.lensExplorerSpec = buildReposSpec();
          renderLensExplorer();
        }
      };

      const buildOrgsSpec = () => {
        const curFilter = uiState.galaxyOrgFilter;
        const curOrgObj = curFilter
          ? orgs.find((o) => normOrgKey(o.slug || o.id) === curFilter || normOrgKey(o.id) === curFilter) || null
          : null;
        const curLabel = curOrgObj ? (curOrgObj.label || curOrgObj.slug || curOrgObj.id) : '';
        return {
          key: 'galaxy_orgs',
          paneId: pane.paneId,
          title: 'Organizations',
          tone: 'accent',
          clearAction: curFilter ? { label: 'Show all', onClear: clearOrgFilter } : null,
          summary: curFilter
            ? `Filtering by ${curLabel}. Click ${curLabel} again or Show all to clear.`
            : 'Hover any organization to preview its cluster. Click to filter repositories (click again to deselect).',
          items: orgs.map((org) => {
            const orgKey = normOrgKey(org.slug || org.id);
            const count = repos.filter((r) => matchesSelectedOrg(r, orgKey)).length;
            const isSelected = Boolean(curFilter && curFilter === orgKey);
            return {
              title: org.label || org.slug || org.id,
              subtitle: `${count || org.repo_count || 0} ${(count || org.repo_count || 0) === 1 ? 'repository' : 'repositories'}`,
              badge: isSelected ? 'Selected \u2713' : 'Focus',
              tone: isSelected ? 'ok' : 'accent',
              isActive: isSelected,
              keepOpen: true,
              onHover: (entering) => {
                if (entering) controller?.focusGalaxyOrg?.(org.id || org.slug);
              },
              onSelect: () => {
                if (uiState.galaxyOrgFilter === orgKey) {
                  uiState.galaxyOrgFilter = null;
                  controller?.resetView?.();
                } else {
                  uiState.galaxyOrgFilter = orgKey;
                  controller?.focusGalaxyOrg?.(org.id || org.slug);
                }
                for (const entry of mountedPanes.values()) {
                  const p = store.getPane(entry.paneEl?.dataset?.paneId);
                  if (p) renderPaneLensBar(entry.lensBarEl, p, entry.controller);
                }
                if (uiState.lensExplorerOpen && uiState.lensExplorerSpec?.key === 'galaxy_orgs') {
                  uiState.lensExplorerSpec = buildOrgsSpec();
                  renderLensExplorer();
                }
              },
            };
          }),
        };
      };

      const buildReposSpec = () => {
        const curFilter = uiState.galaxyOrgFilter;
        const curOrgObj = curFilter
          ? orgs.find((o) => normOrgKey(o.slug || o.id) === curFilter || normOrgKey(o.id) === curFilter) || null
          : null;
        const curLabel = curOrgObj ? (curOrgObj.label || curOrgObj.slug || curOrgObj.id) : '';
        const curRepos = curFilter ? repos.filter((r) => matchesSelectedOrg(r, curFilter)) : repos;
        return {
          key: 'galaxy_repos',
          paneId: pane.paneId,
          title: curFilter ? `Repositories · ${curLabel}` : 'Repositories',
          clearAction: curFilter ? { label: 'Show all', onClear: clearOrgFilter } : null,
          summary: curFilter
            ? `Showing repositories in ${curLabel}. Click Show all to view every organization.`
            : 'Hover to focus a repository or click to open its architecture workspace.',
          items: curRepos.map((r) => ({
            title: r.repository || r.repo_key,
            subtitle: r.head_short ? `HEAD ${r.head_short}` : 'Ready',
            badge: liveSet.has(r.repo_key) ? 'Live' : 'Open',
            tone: liveSet.has(r.repo_key) ? 'ok' : '',
            onHover: (entering) => {
              if (entering) controller?.focusGalaxyStar?.(r.repo_key);
            },
            onSelect: () => activateRepositorySelection(r.repo_key, r),
          })),
        };
      };

      lensBarEl.replaceChildren();
      lensBarEl.dataset.lens = 'galaxy';

      makeLensStatBtn(lensBarEl, {
        key: 'galaxy_orgs',
        label: activeOrgFilter ? `${selectedOrgLabel} · ${orgs.length} orgs` : `${orgs.length} ${orgs.length === 1 ? 'org' : 'orgs'}`,
        tone: activeOrgFilter ? 'ok' : 'accent',
        paneId: pane.paneId,
        title: activeOrgFilter
          ? `Filtered to ${selectedOrgLabel}. Hover or click to switch or deselect.`
          : 'Hover organizations to focus or click to filter repositories',
        onOpen: (opts) => openLensExplorer(buildOrgsSpec(), opts),
      });

      makeLensStatBtn(lensBarEl, {
        key: 'galaxy_repos',
        label: `${scopedRepos.length} ${scopedRepos.length === 1 ? 'repo' : 'repos'}`,
        paneId: pane.paneId,
        title: activeOrgFilter
          ? `Browse ${scopedRepos.length} ${scopedRepos.length === 1 ? 'repository' : 'repositories'} in ${selectedOrgLabel}`
          : 'Browse and dive into any repository in this constellation',
        onOpen: (opts) => openLensExplorer(buildReposSpec(), opts),
      });

      const activeRepos = scopedRepos.filter((r) => liveSet.has(r.repo_key) || r.recently_updated);
      if (activeRepos.length > 0) {
        makeLensStatBtn(lensBarEl, {
          key: 'galaxy_live',
          label: `${activeRepos.length} live`,
          tone: 'ok',
          paneId: pane.paneId,
          title: 'Explore repositories with recent agent activity',
          onOpen: () => openLensExplorer({
            key: 'galaxy_live',
            paneId: pane.paneId,
            title: 'Active Repositories',
            tone: 'ok',
            summary: 'Repositories with recent Decapod updates.',
            quickFilter: {
              viewKey: 'galaxy',
              label: 'Live only',
              patch: { onlyLive: true },
              isActive: (vf) => Boolean(vf.onlyLive),
            },
            items: activeRepos.map((r) => ({
              title: r.repository || r.repo_key,
              subtitle: r.head_short ? `HEAD ${r.head_short}` : 'Updated recently',
              badge: 'Live',
              tone: 'ok',
              onSelect: () => activateRepositorySelection(r.repo_key, r),
            })),
          }),
        });
      }

      if (hasFleetConstellationBacking()) {
        const matrixBtn = el('button', `mesh-lens-btn company-matrix-trigger${uiState.companyMatrixOpen ? ' is-active' : ''}`, 'Company Matrix');
        matrixBtn.type = 'button';
        matrixBtn.dataset.workspaceAction = 'open_company_matrix';
        matrixBtn.setAttribute('aria-pressed', String(uiState.companyMatrixOpen));
        matrixBtn.addEventListener('click', () => openCompanyMatrix(!uiState.companyMatrixOpen));
        lensBarEl.appendChild(matrixBtn);
      }

      if (store.model) {
        const backRepoBtn = el('button', 'mesh-lens-btn', 'Single Repo');
        backRepoBtn.type = 'button';
        backRepoBtn.dataset.workspaceAction = 'return_single_repo';
        backRepoBtn.addEventListener('click', () => {
          uiState.companyMatrixOpen = false;
          store.setScaleMode('repo');
        });
        lensBarEl.appendChild(backRepoBtn);
      }

      lensBarEl.hidden = false;
      return;
    }

    if (!model) {
      lensBarEl.hidden = true;
      lensBarEl.replaceChildren();
      return;
    }

    const slice = store.getSlice(pane.sliceId) || store.activeSlice;
    const compSet = new Set(slice?.componentIds || []);
    const sliceComps = (slice?.componentIds || []).map((id) => model.compById.get(id)).filter(Boolean);
    const sliceEdgeSet = new Set(slice?.edgeKeys || []);
    const sliceEdges = model.edges.filter((e) => sliceEdgeSet.has(e.key) && compSet.has(e.from) && compSet.has(e.to));

    const hoverComponent = (compId, entering) => {
      if (!entering) {
        if (store.hoveredSubject?.fromPaneId === pane.paneId) store.setHover(null);
        return;
      }
      store.setHover({ kind: 'component_node', id: compId, label: compId, fromPaneId: pane.paneId });
    };
    const selectComponent = (compId) => {
      const rec = findRenderedRecord(
        pane.paneId,
        (r) => (r.primitive_kind === 'component_node' || r.primitive_kind === 'scalar_field_locus') &&
          (r.metadata?.shortId === compId || r.metadata?.componentId === compId),
      );
      if (rec) focusAndSelectRecord(pane.paneId, rec, controller);
    };
    const selectEdgeRecord = (edgeKey, fallbackCompId) => {
      const rec = findRenderedRecord(
        pane.paneId,
        (r) => (r.metadata?.edgeKey === edgeKey) ||
          (r.primitive_kind === 'matrix_cell' && `${r.metadata?.from}->${r.metadata?.to}` === edgeKey),
      );
      if (rec) {
        focusAndSelectRecord(pane.paneId, rec, controller);
      } else if (fallbackCompId) {
        selectComponent(fallbackCompId);
      }
    };

    lensBarEl.replaceChildren();
    lensBarEl.dataset.lens = repr;

    if (repr === 'mesh') {
      const commMap = new Map();
      for (const c of sliceComps) {
        const cid = c.communityId || 'ungrouped';
        if (!commMap.has(cid)) commMap.set(cid, []);
        commMap.get(cid).push(c);
      }
      const cycleComps = sliceComps.filter((c) => c.inScc);
      const fragileEdges = sliceEdges.filter((e) => e.isSdpViolation);
      const trackedComps = sliceComps.filter((c) => c.isGoverned);

      if (commMap.size > 1) {
        makeLensStatBtn(lensBarEl, {
          key: 'mesh_groups',
          label: `${commMap.size} groups`,
          tone: 'accent',
          paneId: pane.paneId,
          title: 'Explore subsystem groups and focus or drill in',
          onOpen: () => openLensExplorer({
            key: 'mesh_groups',
            paneId: pane.paneId,
            title: 'Subsystem Groups',
            tone: 'accent',
            summary: 'Click a subsystem group to inspect or isolate it.',
            items: [...commMap.entries()]
              .sort((a, b) => b[1].length - a[1].length)
              .map(([commId, members]) => {
                const comm = model.communityById.get(commId);
                const cyc = members.filter((m) => m.inScc).length;
                return {
                  title: comm?.label || commId,
                  subtitle: `${members.length} modules${cyc > 0 ? ` · ${cyc} in cycle` : ''}`,
                  badge: `${members.length}m`,
                  tone: cyc > 0 ? 'danger' : 'accent',
                  onHover: (entering) => {
                    if (!entering) {
                      if (store.hoveredSubject?.fromPaneId === pane.paneId) store.setHover(null);
                      return;
                    }
                    store.setHover({ kind: 'formation_domain', id: commId, label: comm?.label || commId, fromPaneId: pane.paneId });
                  },
                  onSelect: () => {
                    const rec = findRenderedRecord(pane.paneId, (r) => r.primitive_kind === 'formation_domain' && r.metadata?.communityId === commId);
                    if (rec) focusAndSelectRecord(pane.paneId, rec, controller);
                    else if (members[0]) selectComponent(members[0].shortId);
                  },
                };
              }),
          }),
        });
      }

      makeLensStatBtn(lensBarEl, {
        key: 'mesh_modules',
        label: `${sliceComps.length} modules`,
        tone: commMap.size <= 1 ? 'accent' : '',
        paneId: pane.paneId,
        title: 'Explore modules sorted by coupling gravity',
        onOpen: () => openLensExplorer({
          key: 'mesh_modules',
          paneId: pane.paneId,
          title: 'Architecture Modules',
          summary: 'Ranked by architectural mass and coupling. Hover to spotlight; click to focus.',
          items: [...sliceComps]
            .sort((a, b) => (b.inDegree + b.outDegree) - (a.inDegree + a.outDegree) || b.fileCount - a.fileCount)
            .map((c) => ({
              title: c.shortId,
              subtitle: `${c.fileCount}f · ${c.inDegree} in / ${c.outDegree} out · I=${c.instability.toFixed(2)}`,
              badge: c.inScc ? 'Cycle' : (c.isGoverned ? 'Tracked' : `${c.inDegree + c.outDegree} links`),
              tone: c.inScc ? 'danger' : (c.isGoverned ? 'ok' : ''),
              onHover: (entering) => hoverComponent(c.shortId, entering),
              onSelect: () => selectComponent(c.shortId),
            })),
        }),
      });

      if (cycleComps.length > 0) {
        makeLensStatBtn(lensBarEl, {
          key: 'mesh_cycles',
          label: `${cycleComps.length} in cycles`,
          tone: 'danger',
          paneId: pane.paneId,
          title: 'Explore modules trapped in circular dependency cycles',
          onOpen: () => openLensExplorer({
            key: 'mesh_cycles',
            paneId: pane.paneId,
            title: 'Circular Dependencies',
            tone: 'danger',
            summary: 'Modules participating in Tarjan strongly connected cycles.',
            quickFilter: {
              viewKey: 'mesh',
              label: 'Cycles only',
              patch: { onlyCycles: true, showHealthyEdges: false, showShells: false },
              isActive: (vf) => Boolean(vf.onlyCycles),
            },
            items: cycleComps
              .sort((a, b) => (b.inDegree + b.outDegree) - (a.inDegree + a.outDegree))
              .map((c) => ({
                title: c.shortId,
                subtitle: `${c.fileCount}f · ${c.inDegree} in / ${c.outDegree} out`,
                badge: 'Cycle',
                tone: 'danger',
                onHover: (entering) => hoverComponent(c.shortId, entering),
                onSelect: () => selectComponent(c.shortId),
              })),
          }),
        });
      } else {
        makeLensStatBtn(lensBarEl, {
          key: 'mesh_acyclic',
          label: 'No import cycles',
          tone: 'ok',
          paneId: pane.paneId,
          title: 'Zero circular dependency rings in this slice',
          onOpen: () => openLensExplorer({
            key: 'mesh_acyclic',
            paneId: pane.paneId,
            title: 'Acyclic Architecture',
            tone: 'ok',
            summary: `All ${sliceComps.length} modules in this slice form a clean directed acyclic graph with 0 Tarjan import cycles.`,
            emptyText: 'No dependency cycles detected.',
            items: [],
          }),
        });
      }

      if (fragileEdges.length > 0) {
        makeLensStatBtn(lensBarEl, {
          key: 'mesh_fragile',
          label: `${fragileEdges.length} fragile`,
          tone: 'warn',
          paneId: pane.paneId,
          title: 'Explore stability-drift dependencies (SDP violations)',
          onOpen: () => openLensExplorer({
            key: 'mesh_fragile',
            paneId: pane.paneId,
            title: 'Fragile Dependencies',
            tone: 'warn',
            summary: 'Stable modules depending on more volatile modules (Delta-I > 0).',
            quickFilter: {
              viewKey: 'mesh',
              label: 'Risk links only',
              patch: { showHealthyEdges: false, showRiskEdges: true },
              isActive: (vf) => !vf.showHealthyEdges && vf.showRiskEdges,
            },
            items: [...fragileEdges]
              .sort((a, b) => (b.deltaI || 0) - (a.deltaI || 0))
              .map((e) => ({
                title: `${e.from} -> ${e.to}`,
                subtitle: `Weight ${e.weight} · Stability drift +${(e.deltaI || 0).toFixed(2)}`,
                badge: `+${(e.deltaI || 0).toFixed(2)}`,
                tone: 'warn',
                onHover: (entering) => hoverComponent(e.from, entering),
                onSelect: () => selectEdgeRecord(e.key, e.from),
              })),
          }),
        });
      }

      if (trackedComps.length > 0) {
        makeLensStatBtn(lensBarEl, {
          key: 'mesh_tracked',
          label: `${trackedComps.length} tracked`,
          tone: 'ok',
          paneId: pane.paneId,
          title: 'Explore Decapod-governed modules',
          onOpen: () => openLensExplorer({
            key: 'mesh_tracked',
            paneId: pane.paneId,
            title: 'Decapod-Tracked Modules',
            tone: 'ok',
            summary: 'Modules bound to Decapod governance specs, tasks, or proof receipts.',
            quickFilter: {
              viewKey: 'mesh',
              label: 'Tracked only',
              patch: { onlyTracked: true },
              isActive: (vf) => Boolean(vf.onlyTracked),
            },
            items: trackedComps.map((c) => ({
              title: c.shortId,
              subtitle: `${c.linkedTasks.length} tasks · ${c.linkedSpecs.length} specs`,
              badge: c.fourRealityPosture === 'verified_current' ? 'Verified' : 'Tracked',
              tone: c.fourRealityPosture === 'verified_current' ? 'ok' : 'accent',
              onHover: (entering) => hoverComponent(c.shortId, entering),
              onSelect: () => selectComponent(c.shortId),
            })),
          }),
        });
      }

      const overlays = store.getSDLCOverlays ? store.getSDLCOverlays() : {};
      const obs = model.sdlc?.observation || {};
      const counts = {
        iac: (obs.iac_locations || []).length,
        ci: (obs.ci_runs || []).length,
        runtime: (obs.runtime_deployments || []).length,
        alerts: (obs.alert_signals || []).length,
        secrets: (model.sdlc?.cbom?.signals || []).length + (model.discovery?.secret_key_references || []).length,
      };
      const showSDLCChips = Boolean(
        store._adapterMethod?.('fetchSDLCObservation') ||
        store._adapterMethod?.('fetchSDLCStatus') ||
        Object.values(counts).some((v) => v > 0),
      );
      if (showSDLCChips) {
        const grp = el('div', 'mesh-lens-group sdlc-overlay-chips');
        grp.setAttribute('role', 'group');
        grp.setAttribute('aria-label', 'Spatial SDLC overlays');
        for (const def of SDLC_OVERLAY_DEFS) {
          const isOn = Boolean(overlays[def.id]);
          const c = counts[def.id] || 0;
          const btn = el('button', `mesh-lens-btn sdlc-chip${isOn ? ' is-active' : ''}`, c > 0 ? `${def.label} ${c}` : def.label);
          btn.type = 'button';
          btn.dataset.sdlcOverlay = def.id;
          btn.title = `${def.description} (external observation; does not establish Decapod proof)`;
          btn.setAttribute('aria-pressed', String(isOn));
          btn.addEventListener('click', () => {
            store.toggleSDLCOverlay(def.id);
          });
          grp.appendChild(btn);
        }
        lensBarEl.appendChild(grp);
      }

      const cockpits = availableCockpitItems();
      if (cockpits.length > 0) {
        const activeCockpit = activeCockpitEntry(cockpits);
        const cpBtn = el(
          'button',
          `mesh-lens-btn cockpits-launcher-trigger${uiState.cockpitsMenuOpen || activeCockpit ? ' is-active' : ''}`,
          activeCockpit ? `Cockpits · ${activeCockpit.label} \u25be` : `Cockpits ${cockpits.length} \u25be`,
        );
        cpBtn.id = 'btn-cockpits-menu';
        cpBtn.type = 'button';
        cpBtn.dataset.workspaceAction = 'open_cockpits_menu';
        cpBtn.setAttribute('aria-haspopup', 'dialog');
        cpBtn.setAttribute('aria-expanded', String(uiState.cockpitsMenuOpen));
        cpBtn.setAttribute('aria-controls', 'popover-cockpits');
        cpBtn.title = 'Open workspace cockpits and operational planes';
        cpBtn.addEventListener('click', (ev) => {
          ev.stopPropagation();
          openCockpitsMenu(!uiState.cockpitsMenuOpen);
        });
        lensBarEl.appendChild(cpBtn);
      }

      if (store.illuminationDismissed && model.discovery && !model.discovery._synthesized) {
        const illumBtn = el('button', 'mesh-lens-btn sdlc-illum-trigger', 'Illuminate');
        illumBtn.type = 'button';
        illumBtn.dataset.workspaceAction = 'open_illumination';
        illumBtn.addEventListener('click', () => openIllumination(true));
        lensBarEl.appendChild(illumBtn);
      }
      lensBarEl.hidden = false;
      return;
    }

    if (repr === 'field') {
      const grp = el('div', 'mesh-lens-group');
      grp.setAttribute('role', 'group');
      grp.setAttribute('aria-label', 'Scalar metric surface');
      for (const f of SCALAR_FIELDS) {
        const btn = el('button', `mesh-lens-btn${pane.fieldId === f.id ? ' is-active' : ''}`, f.shortLabel);
        btn.type = 'button';
        btn.setAttribute('aria-pressed', String(pane.fieldId === f.id));
        btn.addEventListener('click', () => {
          store.setActivePane(pane.paneId);
          store.setPaneField(pane.paneId, f.id);
        });
        grp.appendChild(btn);
      }
      lensBarEl.appendChild(grp);

      const fieldDef = SCALAR_FIELDS.find((f) => f.id === pane.fieldId) || SCALAR_FIELDS[0];
      const ranked = sliceComps
        .map((c) => ({ comp: c, val: Number(c.fieldValues?.[fieldDef.id] ?? 0) }))
        .sort((a, b) => b.val - a.val);
      const hotspots = ranked.filter((r) => r.val >= 0.62);
      const sepDot = el('span', 'pill-sep');
      sepDot.setAttribute('aria-hidden', 'true');
      lensBarEl.appendChild(sepDot);

      makeLensStatBtn(lensBarEl, {
        key: 'field_hotspots',
        label: `${hotspots.length} ${hotspots.length === 1 ? 'hotspot' : 'hotspots'}`,
        tone: hotspots.length > 0 ? 'warn' : 'ok',
        paneId: pane.paneId,
        title: `Explore highest ${fieldDef.shortLabel} terrain peaks`,
        onOpen: () => openLensExplorer({
          key: 'field_hotspots',
          paneId: pane.paneId,
          title: `${fieldDef.shortLabel} Hotspots`,
          tone: hotspots.length > 0 ? 'warn' : 'ok',
          summary: `Modules scoring >= 0.62 on ${fieldDef.label}. Click to focus peak on the terrain.`,
          quickFilter: {
            viewKey: 'field',
            label: 'Hotspots only',
            patch: { onlyHotspots: true, showEdges: false },
            isActive: (vf) => Boolean(vf.onlyHotspots),
          },
          emptyText: 'No elevated hotspots for this metric.',
          items: hotspots.map(({ comp, val }) => ({
            title: comp.shortId,
            subtitle: `${comp.fileCount}f · ${comp.inDegree} in / ${comp.outDegree} out`,
            badge: val.toFixed(2),
            tone: val >= 0.8 ? 'danger' : 'warn',
            onHover: (entering) => hoverComponent(comp.shortId, entering),
            onSelect: () => selectComponent(comp.shortId),
          })),
        }),
      });

      makeLensStatBtn(lensBarEl, {
        key: 'field_all',
        label: `${ranked.length} ranked`,
        paneId: pane.paneId,
        title: `Explore all modules ranked by ${fieldDef.shortLabel}`,
        onOpen: () => openLensExplorer({
          key: 'field_all',
          paneId: pane.paneId,
          title: `${fieldDef.shortLabel} Ranking`,
          summary: `Every module ordered from highest to lowest ${fieldDef.label}.`,
          items: ranked.map(({ comp, val }) => ({
            title: comp.shortId,
            subtitle: `${comp.fileCount}f · I=${comp.instability.toFixed(2)}`,
            badge: val.toFixed(2),
            tone: val >= 0.8 ? 'danger' : (val >= 0.62 ? 'warn' : 'accent'),
            onHover: (entering) => hoverComponent(comp.shortId, entering),
            onSelect: () => selectComponent(comp.shortId),
          })),
        }),
      });

      lensBarEl.hidden = false;
      return;
    }

    if (repr === 'matrix') {
      const historical = pane.epochId ? store.getPaneHistoricalMatrix(pane.paneId) : null;
      const order = pane.epochId ? historical?.order : (slice ? store.getTarjanOrder(slice.id) : null);
      if (order) {
        const n = order.orderedIds.length;
        const cycleCells = order.cells.filter(c => c.isScc);
        const cycleComponents = new Set(cycleCells.flatMap(c => [c.from,c.to]));
        const incoming = new Map();
        const outgoing = new Map();
        for (const cell of order.cells) {
          incoming.set(cell.to, (incoming.get(cell.to) || 0) + 1);
          outgoing.set(cell.from, (outgoing.get(cell.from) || 0) + 1);
        }
        const sdpCells = order.cells.filter((c) => c.isSdp);

        makeLensStatBtn(lensBarEl, {
          key: 'matrix_modules',
          label: `${n}\u00d7${n}`,
          tone: 'accent',
          paneId: pane.paneId,
          title: 'Explore all modules in Tarjan topological matrix order',
          onOpen: () => openLensExplorer({
            key: 'matrix_modules',
            paneId: pane.paneId,
            title: `Matrix Modules (${n}\u00d7${n})`,
            tone: 'accent',
            summary: 'Ordered by Tarjan topological strata (rows = consumers, columns = providers). Click to focus.',
            items: order.orderedIds.map((cid, idx) => {
              const c = historical ? historical.components.get(cid) : model.compById.get(cid);
              const outC = outgoing.get(cid) || 0;
              const inC = incoming.get(cid) || 0;
              return {
                title: `${idx + 1}. ${cid}`,
                subtitle: `${outC} outbound links · ${inC} inbound links${c ? ` · ${c.fileCount}f` : ''}`,
                badge: cycleComponents.has(cid) ? 'Cycle' : `Row ${idx + 1}`,
                tone: cycleComponents.has(cid) ? 'danger' : 'accent',
                onHover: (entering) => hoverComponent(cid, entering),
                onSelect: () => selectComponent(cid),
              };
            }),
          }),
        });

        makeLensStatBtn(lensBarEl, {
          key: 'matrix_links',
          label: `${order.cells.length} links`,
          paneId: pane.paneId,
          title: 'Explore all matrix dependency cells sorted by risk and weight',
          onOpen: () => openLensExplorer({
            key: 'matrix_links',
            paneId: pane.paneId,
            title: 'Matrix Dependency Links',
            summary: 'Every non-zero cell in the matrix sorted by cycle risk, fragility, and link weight.',
            items: [...order.cells]
              .sort((a, b) => (b.isScc ? 2 : 0) - (a.isScc ? 2 : 0) || (b.isSdp ? 1 : 0) - (a.isSdp ? 1 : 0) || (b.weight || 1) - (a.weight || 1))
              .map((cell) => ({
                title: `${cell.from} -> ${cell.to}`,
                subtitle: `${cell.edgeKinds.join(', ')} · Row ${cell.row + 1}, Col ${cell.col + 1} · weight ${cell.weight || 1}`,
                badge: cell.isScc ? 'Cycle' : (cell.isSdp ? 'Fragile' : `w=${cell.weight || 1}`),
                tone: cell.isScc ? 'danger' : (cell.isSdp ? 'warn' : ''),
                onHover: (entering) => hoverComponent(cell.from, entering),
                onSelect: () => selectEdgeRecord(`${cell.from}->${cell.to}`, cell.from),
              })),
          }),
        });

        if (cycleCells.length > 0) {
          makeLensStatBtn(lensBarEl, {
            key: 'matrix_cycles',
            label: `${cycleCells.length} ${cycleCells.length === 1 ? 'cycle cell' : 'cycle cells'}`,
            tone: 'danger',
            paneId: pane.paneId,
            title: 'Inspect imports within cycles',
            onOpen: () => openLensExplorer({
              key: 'matrix_cycles',
              paneId: pane.paneId,
              title: 'Matrix Feedback Cycles',
              tone: 'danger',
              summary: 'Imports inside strongly connected components. Click any cell to inspect or simulate severing.',
              quickFilter: {
                viewKey: 'matrix',
                label: 'Isolate cycles',
                patch: { showHealthyCells: false, showFragileCells: false, showCycleCells: true },
                isActive: (vf) => !vf.showHealthyCells && !vf.showFragileCells && vf.showCycleCells,
              },
              items: cycleCells.map((cell) => ({
                title: `${cell.from} -> ${cell.to}`,
                subtitle: `${cell.isAboveDiagonal ? 'Upper triangle' : 'Cycle return'} · Row ${cell.row + 1}, Col ${cell.col + 1} · w=${cell.weight || 1}`,
                badge: 'Cycle',
                tone: 'danger',
                onHover: (entering) => hoverComponent(cell.from, entering),
                onSelect: () => selectEdgeRecord(`${cell.from}->${cell.to}`, cell.from),
              })),
            }),
          });
        } else {
          makeLensStatBtn(lensBarEl, {
            key: 'matrix_acyclic',
            label: 'No import cycles',
            tone: 'ok',
            paneId: pane.paneId,
            title: 'No import cycles in this selection',
            onOpen: () => openLensExplorer({
              key: 'matrix_acyclic',
              paneId: pane.paneId,
              title: 'Acyclic Dependency Matrix',
              tone: 'ok',
              summary: `No recorded imports form a cycle across ${n} modules. Other static relationships may appear on either side of the diagonal.`,
              emptyText: 'No feedback cycles detected.',
              items: [],
            }),
          });
        }

        if (sdpCells.length > 0) {
          makeLensStatBtn(lensBarEl, {
            key: 'matrix_fragile',
            label: `${sdpCells.length} fragile`,
            tone: 'warn',
            paneId: pane.paneId,
            title: 'Explore fragile stability-drift cells',
            onOpen: () => openLensExplorer({
              key: 'matrix_fragile',
              paneId: pane.paneId,
              title: 'Fragile Matrix Links',
              tone: 'warn',
              summary: 'Stable modules importing more volatile modules (SDP violations).',
              quickFilter: {
                viewKey: 'matrix',
                label: 'Isolate fragile',
                patch: { showHealthyCells: false, showCycleCells: false, showFragileCells: true },
                isActive: (vf) => !vf.showHealthyCells && !vf.showCycleCells && vf.showFragileCells,
              },
              items: sdpCells.map((cell) => ({
                title: `${cell.from} -> ${cell.to}`,
                subtitle: `Row ${cell.row + 1}, Col ${cell.col + 1} · w=${cell.weight || 1}`,
                badge: 'Fragile',
                tone: 'warn',
                onHover: (entering) => hoverComponent(cell.from, entering),
                onSelect: () => selectEdgeRecord(`${cell.from}->${cell.to}`, cell.from),
              })),
            }),
          });
        }

        lensBarEl.hidden = false;
        return;
      }
      lensBarEl.hidden = true;
      return;
    }

    if (repr === 'spacetime') {
      const rawEpochs = Array.isArray(model.epochs) ? model.epochs : [];
      const epochs = rawEpochs.slice(-14);
      const epCount = rawEpochs.length;
      const commits = model.historyEpochs?.total_governed_commits_exact;

      if (epochs.length > 1) {
        const isPlaying = spacetimePlayingPaneId === pane.paneId && spacetimePlayTimer !== null;
        const playBtn = el('button', `mesh-lens-btn mesh-lens-play${isPlaying ? ' is-active' : ''}`, isPlaying ? 'Pause' : 'Play');
        playBtn.type = 'button';
        playBtn.setAttribute('aria-pressed', String(isPlaying));
        playBtn.setAttribute('aria-label', isPlaying ? 'Pause spacetime playback' : 'Play spacetime timeline');
        playBtn.addEventListener('click', () => {
          store.setActivePane(pane.paneId);
          if (spacetimePlayingPaneId === pane.paneId && spacetimePlayTimer !== null) {
            stopSpacetimePlayback();
            renderPaneLensBar(lensBarEl, store.getPane(pane.paneId) || pane, controller);
            return;
          }
          stopSpacetimePlayback();
          spacetimePlayingPaneId = pane.paneId;
          let curIdx = pane.epochId ? epochs.findIndex((e) => e.epoch_id === pane.epochId) : -1;
          const stepNext = () => {
            if (workspaceVisibilitySuspended || (doc && doc.hidden === true)) return;
            const pNow = store.getPane(pane.paneId);
            if (!pNow || pNow.representation !== 'spacetime') {
              stopSpacetimePlayback();
              return;
            }
            curIdx++;
            if (curIdx >= epochs.length) {
              stopSpacetimePlayback();
              store.setPaneEpoch(pane.paneId, null);
              return;
            }
            const targetEp = epochs[curIdx];
            store.setPaneEpoch(pane.paneId, curIdx === epochs.length - 1 ? null : targetEp.epoch_id);
          };
          spacetimeStepFn = stepNext;
          stepNext();
          if (workspaceVisibilitySuspended || (doc && doc.hidden === true)) {
            spacetimeSuspendedByVisibility = true;
          } else {
            spacetimePlayTimer = setInterval(stepNext, 1350);
          }
          renderPaneLensBar(lensBarEl, store.getPane(pane.paneId) || pane, controller);
        });
        lensBarEl.appendChild(playBtn);

        const rail = el('div', 'mesh-lens-group mesh-lens-rail');
        rail.setAttribute('role', 'group');
        rail.setAttribute('aria-label', 'Epoch timeline');
        const sampled = [];
        if (epochs.length <= 6) {
          for (let i = 0; i < epochs.length; i++) sampled.push({ ep: epochs[i], idx: i });
        } else {
          for (let k = 0; k < 5; k++) {
            const idx = Math.round((k / 5) * (epochs.length - 1));
            sampled.push({ ep: epochs[idx], idx });
          }
          sampled.push({ ep: epochs[epochs.length - 1], idx: epochs.length - 1 });
        }
        for (const { ep, idx } of sampled) {
          const isHead = idx === epochs.length - 1;
          const isActiveEp = isHead ? !pane.epochId : pane.epochId === ep.epoch_id;
          const shortLbl = isHead ? 'HEAD' : String(ep.label || `E${idx + 1}`).split(' ')[0];
          const stepBtn = el('button', `mesh-lens-btn mesh-lens-step${isActiveEp ? ' is-active' : ''}`, shortLbl);
          stepBtn.type = 'button';
          const endpoint = epochEndpoint(ep);
          if (endpoint && !isHead) {
            stepBtn.setAttribute('title', 'Inspect revision ' + endpoint);
            stepBtn.setAttribute('aria-description', 'Inspect revision ' + endpoint);
          }
          stepBtn.setAttribute('aria-pressed', String(isActiveEp));
          stepBtn.addEventListener('click', () => {
            stopSpacetimePlayback();
            store.setActivePane(pane.paneId);
            store.setPaneEpoch(pane.paneId, isHead ? null : ep.epoch_id);
          });
          rail.appendChild(stepBtn);
        }
        lensBarEl.appendChild(rail);
      }

      const openEpochsExplorer = (key, title) => openLensExplorer({
        key,
        paneId: pane.paneId,
        title,
        tone: 'accent',
        summary: 'Click any historical stratum to inspect the repository state at that exact epoch.',
        items: (rawEpochs.length > 0 ? [...rawEpochs].reverse() : []).map((ep, revIdx) => {
          const isHead = revIdx === 0;
          const active = isHead ? !pane.epochId : pane.epochId === ep.epoch_id;
          return {
            title: isHead ? `HEAD (${ep.label || model.headShort})` : (ep.label || ep.epoch_id),
            subtitle: [ep.date_end || ep.date_start, ep.commit_count ? `${ep.commit_count} commits` : ''].filter(Boolean).join(' · ') || 'Architectural epoch',
            badge: isHead ? 'HEAD' : (active ? 'Active' : 'Inspect'),
            tone: active ? 'accent' : '',
            isActive: active,
            onSelect: () => {
              stopSpacetimePlayback();
              store.setActivePane(pane.paneId);
              store.setPaneEpoch(pane.paneId, isHead ? null : ep.epoch_id);
              if (!isHead) store.resolveEpoch?.(ep.epoch_id);
            },
          };
        }),
        emptyText: `Single HEAD stratum (${model.headShort || 'current revision'}).`,
      });

      makeLensStatBtn(lensBarEl, {
        key: 'spacetime_strata',
        label: `${epCount} ${epCount === 1 ? 'stratum' : 'strata'}`,
        tone: 'accent',
        paneId: pane.paneId,
        title: 'Explore all spacetime strata and jump to any epoch',
        onOpen: () => openEpochsExplorer('spacetime_strata', 'Spacetime Strata'),
      });

      if (commits > 0) {
        makeLensStatBtn(lensBarEl, {
          key: 'spacetime_commits',
          label: `${commits} commits`,
          paneId: pane.paneId,
          title: 'Browse commit chronicle across strata',
          onOpen: () => openEpochsExplorer('spacetime_commits', `Commit Chronicle (${commits})`),
        });
      }
      const driftRings = model.sdlc?.driftRings || [];
      if (driftRings.length > 0) {
        const lagging = driftRings.filter((r) => r.alignment === 'stale_behind_head').length;
        const noSha = driftRings.filter((r) => r.alignment === 'sha_unavailable').length;
        if (lagging > 0) lensBarEl.appendChild(el('span', 'mesh-lens-stat warn', `${lagging} drift`));
        if (noSha > 0) lensBarEl.appendChild(el('span', 'mesh-lens-stat', `${noSha} no-sha`));
      }
      lensBarEl.hidden = false;
      return;
    }

    if (repr === 'governance') {
      const overlayAvailable = model.overlay?.status !== 'unavailable' &&
        (!model.sourceFree || (!pane.epochId && model.overlay?.coverage?.binding_status === 'observed'));
      const bindings = overlayAvailable
        ? (model.overlay?.bindings || []).filter((b) => compSet.has(stripCanonicalPrefix(b.component_id)))
        : [];
      const verifiedComps = [];
      const staleComps = [];
      const unprovenComps = [];
      for (const c of sliceComps) {
        if (c.fourRealityPosture === 'verified_current') verifiedComps.push(c);
        else if (c.fourRealityPosture === 'proven_stale') staleComps.push(c);
        else unprovenComps.push(c);
      }
      const ps = model.governanceTruth?.proofSummary || null;
      if (ps && ps.applicable_total !== null) {
        const isExact = ps.posture === 'exact_head_verified';
        lensBarEl.appendChild(el('span', `mesh-lens-stat ${isExact ? 'ok' : (ps.contradictory_count > 0 ? 'danger' : 'warn')}`, `Proof ${ps.applicable_verified}/${ps.applicable_total}`));
      } else {
        lensBarEl.appendChild(el('span', 'mesh-lens-stat', 'Proof unobserved'));
      }

      makeLensStatBtn(lensBarEl, {
        key: 'custody_bindings',
        label: `${bindings.length} bindings`,
        tone: 'accent',
        paneId: pane.paneId,
        title: 'Explore Decapod governance bindings in this slice',
        onOpen: () => openLensExplorer({
          key: 'custody_bindings',
          paneId: pane.paneId,
          title: 'Governance Bindings',
          tone: 'accent',
          summary: 'Direct Decapod custody links between modules, tasks, and living specs.',
          emptyText: 'No active governance bindings in this slice.',
          items: bindings.map((b) => {
            const cid = stripCanonicalPrefix(b.component_id);
            const tLen = Array.isArray(b.task_ids) ? b.task_ids.length : 0;
            const sLen = Array.isArray(b.spec_refs) ? b.spec_refs.length : 0;
            return {
              title: cid,
              subtitle: `${tLen} tasks · ${sLen} specs`,
              badge: 'Bound',
              tone: 'accent',
              onHover: (entering) => hoverComponent(cid, entering),
              onSelect: () => selectComponent(cid),
            };
          }),
        }),
      });

      if (verifiedComps.length > 0) {
        makeLensStatBtn(lensBarEl, {
          key: 'custody_verified',
          label: `${verifiedComps.length} verified`,
          tone: 'ok',
          paneId: pane.paneId,
          title: 'Explore modules with current verified proofs',
          onOpen: () => openLensExplorer({
            key: 'custody_verified',
            paneId: pane.paneId,
            title: 'Verified Modules',
            tone: 'ok',
            summary: 'Modules with passing current proof receipts at HEAD.',
            quickFilter: {
              viewKey: 'governance',
              label: 'Verified only',
              patch: { showObserved: false, showAttention: false, showVerified: true },
              isActive: (vf) => !vf.showObserved && !vf.showAttention && vf.showVerified,
            },
            items: verifiedComps.map((c) => ({
              title: c.shortId,
              subtitle: `${c.fileCount}f · ${c.linkedTasks.length} tasks · ${c.linkedSpecs.length} specs`,
              badge: 'Verified',
              tone: 'ok',
              onHover: (entering) => hoverComponent(c.shortId, entering),
              onSelect: () => selectComponent(c.shortId),
            })),
          }),
        });
      }

      if (staleComps.length > 0 || (ps?.stale_count || 0) > 0) {
        const staleCount = Math.max(staleComps.length, ps?.stale_count || 0);
        makeLensStatBtn(lensBarEl, {
          key: 'custody_stale',
          label: `${staleCount} stale`,
          tone: 'warn',
          paneId: pane.paneId,
          title: 'Explore modules whose proof receipts predate HEAD',
          onOpen: () => openLensExplorer({
            key: 'custody_stale',
            paneId: pane.paneId,
            title: 'Stale Proof Modules',
            tone: 'warn',
            summary: 'Modules previously verified that need fresh validation at current HEAD.',
            quickFilter: {
              viewKey: 'governance',
              label: 'Attention only',
              patch: { showVerified: false, showObserved: false, showAttention: true },
              isActive: (vf) => !vf.showVerified && !vf.showObserved && vf.showAttention,
            },
            items: staleComps.map((c) => ({
              title: c.shortId,
              subtitle: `${c.fileCount}f · ${c.inDegree} in / ${c.outDegree} out`,
              badge: 'Stale',
              tone: 'warn',
              onHover: (entering) => hoverComponent(c.shortId, entering),
              onSelect: () => selectComponent(c.shortId),
            })),
          }),
        });
      }

      if ((ps?.contradictory_count || 0) > 0) {
        lensBarEl.appendChild(el('span', 'mesh-lens-stat danger', `${ps.contradictory_count} conflict`));
      }

      makeLensStatBtn(lensBarEl, {
        key: 'custody_unverified',
        label: `${unprovenComps.length} unverified`,
        paneId: pane.paneId,
        title: 'Explore unverified modules ranked by architectural blast radius',
        onOpen: () => openLensExplorer({
          key: 'custody_unverified',
          paneId: pane.paneId,
          title: 'Unverified Modules',
          summary: 'Sorted by fan-in blast radius so highest-impact proof gaps surface first.',
          quickFilter: {
            viewKey: 'governance',
            label: 'Gaps only',
            patch: { showVerified: false, showGovMarkers: false },
            isActive: (vf) => !vf.showVerified,
          },
          items: [...unprovenComps]
            .sort((a, b) => b.inDegree - a.inDegree || b.fileCount - a.fileCount)
            .map((c) => ({
              title: c.shortId,
              subtitle: `${c.inDegree} dependents · ${c.fileCount}f${c.inScc ? ' · in cycle' : ''}`,
              badge: c.inDegree > 0 ? `${c.inDegree} blast` : 'Unverified',
              tone: c.inScc ? 'danger' : (c.inDegree >= 3 ? 'warn' : ''),
              onHover: (entering) => hoverComponent(c.shortId, entering),
              onSelect: () => selectComponent(c.shortId),
            })),
        }),
      });

      const delMode = model.sdlc?.delivery?.effective_mode || 'observe_only';
      lensBarEl.appendChild(el('span', 'mesh-lens-stat mono', delMode));
      const govBtn = el('button', 'mesh-lens-btn', 'Inspect Governance');
      govBtn.type = 'button';
      govBtn.dataset.workspaceAction = 'open_governance_summary';
      govBtn.addEventListener('click', () => openGovernanceSummary());
      lensBarEl.appendChild(govBtn);
      lensBarEl.hidden = false;
      return;
    }

    lensBarEl.hidden = true;
  }

  function mountControllerForPane(viewportEl, pane) {
    viewportEl.replaceChildren();
    if (SPATIAL_REPR_SET.has(pane.representation)) {
      return mountMeshWithFallback(viewportEl, pane);
    }
    return mountPlanarView(viewportEl, store, pane.paneId, pane.representation);
  }

  function syncStagePanes(meta = {}) {


    const active = store.getActivePane();
    const panes = store.scaleMode === 'galaxy' && active
      ? [{ ...active, representation: 'mesh', epochId: null }]
      : store.panes;
    const paneCount = panes.length;
    const prevSplitClass = stageGrid.classList.contains('is-split');
    stageGrid.classList.remove('panes-1', 'panes-2', 'panes-3', 'is-split');
    stageGrid.classList.add(`panes-${Math.min(3, Math.max(1, paneCount))}`);
    if (paneCount >= 2) stageGrid.classList.add('is-split');

    const validIds = new Set(panes.map((p) => p.paneId));
    for (const [pid, entry] of [...mountedPanes.entries()]) {
      if (!validIds.has(pid)) {
        try {
          entry.controller?.destroy?.();
        } catch {}
        entry.paneEl.remove();
        mountedPanes.delete(pid);
      }
    }

    let layoutChanged = prevSplitClass !== (paneCount >= 2);

    for (const pane of panes) {
      let entry = mountedPanes.get(pane.paneId);
      if (!entry) {
        const paneEl = el('section', 'stage-pane');
        paneEl.dataset.paneId = pane.paneId;
        const headerEl = el('div', 'pane-micro-header');
        const viewportEl = el('div', 'pane-viewport');
        const lensBarEl = el('div', 'mesh-lens-bar');
        lensBarEl.hidden = true;
        paneEl.appendChild(headerEl);
        paneEl.appendChild(viewportEl);
        paneEl.appendChild(lensBarEl);
        paneEl.addEventListener('pointerdown', () => {
          if (store.activePaneId !== pane.paneId) {
            store.setActivePane(pane.paneId);
          }
        });
        stageGrid.appendChild(paneEl);

        entry = {
          paneEl,
          headerEl,
          viewportEl,
          lensBarEl,
          representation: null,
          controller: null,
        };
        mountedPanes.set(pane.paneId, entry);
        layoutChanged = true;
      }

      entry.paneEl.classList.toggle('is-active', pane.paneId === store.activePaneId);
      renderPaneMicroHeader(entry.headerEl, pane);

      if (!store.model && store.scaleMode !== 'galaxy') {
        renderPaneLensBar(entry.lensBarEl, pane, entry.controller);
        continue;
      }

      const keepSpatialController = Boolean(
        entry.controller &&
        SPATIAL_REPR_SET.has(entry.representation) &&
        SPATIAL_REPR_SET.has(pane.representation) &&
        meta.type !== 'repo_loaded',
      );
      if (keepSpatialController) {
        entry.representation = pane.representation;
        entry.controller.syncFallbackRepresentation?.(pane.representation);
        entry.controller.update?.();
      } else if (entry.representation !== pane.representation || meta.type === 'repo_loaded') {
        try {
          entry.controller?.destroy?.();
        } catch {}
        entry.representation = pane.representation;
        entry.controller = mountControllerForPane(entry.viewportEl, pane);
        layoutChanged = true;
      } else {
        entry.controller?.update?.();
      }
      renderPaneLensBar(entry.lensBarEl, pane, entry.controller);
    }

    if (layoutChanged) {
      requestAnimationFrame(() => {
        for (const entry of mountedPanes.values()) {
          try {
            entry.controller?.resize?.();
          } catch {}
        }
      });
    }
  }





  function renderChromePills() {
    const model = store.model;
    const isGalaxy = store.scaleMode === 'galaxy';
    const activePane = store.getActivePane();
    const activeSlice = store.getActiveSlice();

    if (btnConstellation) {
      const showConstellationCrumb = !isGalaxy && store.canEnterGalaxyView();
      btnConstellation.classList.toggle('hidden', !showConstellationCrumb);
      if (btnConstellation.nextElementSibling?.classList.contains('pill-sep')) {
        btnConstellation.nextElementSibling.classList.toggle('hidden', !showConstellationCrumb);
      }
    }

    if (isGalaxy) {
      const repos = store.getConstellationRepos();
      const orgs = store.constellation.organizations.length || (repos.length ? 1 : 0);
      estateLabel.textContent = 'All Workspaces';
      estateRev.textContent = `${orgs} ${orgs === 1 ? 'org' : 'orgs'} · ${repos.length} ${repos.length === 1 ? 'repo' : 'repos'}`;
      estateRev.disabled = true;
      estateRev.removeAttribute('data-full-sha');
      estateRev.removeAttribute('data-branch');
      estateRev.removeAttribute('data-tip');
      estateRev.title = '';
      estateRev.setAttribute('aria-label', estateRev.textContent);
      estateRev.classList.remove('hidden');
    } else if (model) {
      estateLabel.textContent = model.repository;
      const activePane = store.getPane(store.activePaneId) || store.panes[0];
      const paneBasis = activePane ? store.getPaneSourceBasis(activePane.paneId) : null;
      const revText = model.sourceFree
        ? estateRevisionLabel({ repo_key: model.repoKey }, model)
        : (paneBasis?.revision ? paneBasis.revision.slice(0, 8) : model.headShort);
      const fullSha = paneBasis?.revision || model.headSha || '';
      const branch = model.defaultBranch || 'HEAD';
      const showRev = Boolean(revText && revText !== 'Revision unavailable');
      estateRev.textContent = showRev ? revText : '';
      estateRev.disabled = !showRev;
      estateRev.classList.toggle('hidden', !showRev);
      if (showRev) {
        const provenance = model.sourceFree ? 'published snapshot' : (paneBasis?.epoch ? `epoch ${paneBasis.epoch.label}` : 'observed revision');
        const tip = `${branch} · ${fullSha || revText} (${provenance}) · Open Source`;
        estateRev.dataset.fullSha = fullSha;
        estateRev.dataset.branch = branch;
        estateRev.setAttribute('data-tip', tip);
        estateRev.title = tip;
        estateRev.setAttribute('aria-label', `Revision ${revText} on ${branch}, full SHA ${fullSha || revText}. Activate to open Source.`);
      } else {
        estateRev.removeAttribute('data-full-sha');
        estateRev.removeAttribute('data-branch');
        estateRev.removeAttribute('data-tip');
        estateRev.title = '';
        estateRev.setAttribute('aria-label', 'Revision unavailable');
      }
    } else {
      estateLabel.textContent = 'Loading…';
      estateRev.textContent = '';
      estateRev.disabled = true;
      estateRev.removeAttribute('data-full-sha');
      estateRev.removeAttribute('data-branch');
      estateRev.removeAttribute('data-tip');
      estateRev.classList.add('hidden');
    }

    const sliceSep = btnSlice.previousElementSibling;
    const totalConstRepos = store.getConstellationRepos().length;
    const showIsolate = isGalaxy && totalConstRepos >= 2;
    btnSlice.classList.toggle('hidden', isGalaxy);
    if (sliceSep?.classList.contains('pill-sep')) sliceSep.classList.toggle('hidden', isGalaxy && !showIsolate);
    if (btnIsolate) {
      btnIsolate.classList.toggle('hidden', !showIsolate);
      if (showIsolate) {
        const filtered = store.isConstellationFiltered();
        const shownCount = store.getFilteredConstellationRepos().length;
        btnIsolate.classList.toggle('is-active', filtered);
        if (isolateLabel) isolateLabel.textContent = filtered ? 'Isolated' : 'Isolate';
        if (isolateBadge) {
          isolateBadge.textContent = filtered ? `${shownCount}/${totalConstRepos}` : '';
          isolateBadge.classList.toggle('hidden', !filtered);
        }
        if (btnIsolateClear) btnIsolateClear.classList.toggle('hidden', !filtered);
      } else if (btnIsolateClear) {
        btnIsolateClear.classList.add('hidden');
      }
    }

    if (!isGalaxy && activeSlice) {
      sliceLabel.textContent = activeSlice.name;
      sliceBadge.textContent = `${activeSlice.componentIds.length}`;
    }

    const showRoleBtn = hasRolePerspectiveBacking() && (!isGalaxy || hasFleetConstellationBacking());
    if (rolePerspectiveLabel) {
      const activeRole = store.getActiveRolePerspective?.();
      rolePerspectiveLabel.textContent = activeRole?.label || 'Engineer';
      rolePerspectiveLabel.dataset.shortLabel = activeRole?.shortLabel || 'Eng';
    }
    if (btnRolePerspective) {
      btnRolePerspective.classList.toggle('hidden', !showRoleBtn);
      btnRolePerspective.dataset.activeRole = store.activeRolePerspective || 'engineer';
      if (btnRolePerspective.previousElementSibling?.classList.contains('pill-sep')) {
        btnRolePerspective.previousElementSibling.classList.toggle('hidden', !showRoleBtn);
      }
    }


    const isSplit = store.panes.length >= 2;
    btnCompare.classList.toggle('hidden', isGalaxy || isSplit);
    btnAddPane.classList.toggle('hidden', isGalaxy || !isSplit || store.panes.length >= 3);
    btnReintegrate.classList.toggle('hidden', isGalaxy || (!isSplit && activeSlice?.id === 'slice_repo' && !activePane?.epochId));
    btnInvestigations.classList.toggle('hidden', isGalaxy);
    btnTree.classList.toggle('hidden', isGalaxy);
    const rightSep = btnInvestigations.previousElementSibling;
    if (rightSep?.classList.contains('pill-sep')) rightSep.classList.toggle('hidden', isGalaxy);


    appRoot.dataset.scaleMode = isGalaxy ? 'galaxy' : 'repo';
    appRoot.dataset.activeRepr = isGalaxy ? 'galaxy' : (activePane?.representation || 'mesh');

    reprSegment.replaceChildren();
    let activeReprBtn = null;
    for (let idx = 0; idx < REPRESENTATIONS.length; idx++) {
      const r = REPRESENTATIONS[idx];
      const isActiveRepr = isGalaxy ? r.id === 'mesh' : activePane?.representation === r.id;
      const btn = el('button', `repr-btn${isActiveRepr ? ' active' : ''}`, r.shortLabel);
      btn.type = 'button';
      btn.setAttribute('role', 'tab');
      btn.setAttribute('aria-selected', String(isActiveRepr));
      btn.disabled = isGalaxy
        ? r.id !== 'mesh'
        : Boolean(activeSlice?.is_hypothetical && activeSlice.epochId && r.id !== 'matrix');
      btn.title = isGalaxy && r.id !== 'mesh' ? 'Select a repository to open view' : `${r.label} (${idx + 1})`;
      btn.addEventListener('click', () => {
        if (store.scaleMode === 'galaxy') return;
        store.setPaneRepresentation(store.activePaneId, r.id);
      });
      reprSegment.appendChild(btn);
      if (isActiveRepr) activeReprBtn = btn;
    }
    glidingPills.sync(reprSegment, activeReprBtn, { scopeKey: 'repr-segment', doc });
    if (activeReprBtn && typeof activeReprBtn.scrollIntoView === 'function') {
      activeReprBtn.scrollIntoView({ inline: 'nearest', block: 'nearest' });
    }


    contextBannerWrap.replaceChildren();
    if (isGalaxy) { contextBannerWrap.classList.add('hidden'); return; }
    const hypoPane = activeSlice?.is_hypothetical
      ? activePane
      : store.panes.find((p) => store.getSlice(p.sliceId)?.is_hypothetical);
    const hypoSlice = hypoPane ? store.getSlice(hypoPane.sliceId) : null;

    if (hypoSlice) {
      const pill = el('div', 'safety-pill hypothetical');
      pill.appendChild(el('span', 'safety-tag violet', 'Simulation · read-only'));
      const cf = hypoSlice.counterfactual;
      if (cf) {
        const parts = [];
        if (hypoSlice.epochId && cf.rev) parts.push(cf.rev.slice(0, 8));
        parts.push(`cycles ${cf.delta_scc_count > 0 ? '+' : ''}${cf.delta_scc_count ?? 0}`);
        if (!hypoSlice.epochId) parts.push(`fragile ${cf.delta_sdp_count > 0 ? '+' : ''}${cf.delta_sdp_count ?? 0}`);
        pill.appendChild(el('span', 'mono', parts.join(' · ')));
      }
      const disc = el('button', 'safety-action', 'Discard Simulation');
      disc.type = 'button';
      disc.addEventListener('click', () => {
        store.discardCounterfactual(hypoSlice.id);
        if (!hypoSlice.epochId && store.panes.length > 1 && hypoPane.paneId === 'pane_2') {
          store.closePane('pane_2');
        }
        if (store.selectedRecord?.primitive_kind === 'hypothetical_cut') {
          store.selectRecord(null);
        }
      });
      pill.appendChild(disc);
      contextBannerWrap.appendChild(pill);
      contextBannerWrap.classList.remove('hidden');
    } else if (store.panes.length === 1 && activePane?.epochId && model) {
      const ep = model.epochs.find((e) => e.epoch_id === activePane.epochId);
      const pill = el('div', 'safety-pill epoch');
      const endpoint = epochEndpoint(ep);
      const label = ep?.label || 'Historical Epoch';
      const short = endpoint.slice(0, 8);
      const tag = el('span', 'safety-tag accent', short && !label.includes(short) ? label + ' · ' + short : label);
      if (endpoint) tag.setAttribute('title', endpoint);
      pill.appendChild(tag);
      if (store.getEpochDetail(activePane.epochId)?.historicalDependencies?.status === 'unavailable') {
        pill.appendChild(el('span', 'mono', 'Dependencies unavailable'));
      }
      const ret = el('button', 'safety-action', 'Return to HEAD');
      ret.type = 'button';
      ret.addEventListener('click', () => store.setPaneEpoch(activePane.paneId, null));
      pill.appendChild(ret);
      contextBannerWrap.appendChild(pill);
      contextBannerWrap.classList.remove('hidden');
    } else {
      contextBannerWrap.classList.add('hidden');
    }
  }





  function renderEstatePopover() {
    if (!uiState.estateOpen) return;
    popoverEstate.replaceChildren();

    const head = el('div', 'pop-header');
    head.appendChild(el('span', 'pop-title', 'Repositories'));
    const close = el('button', 'pop-close', '×');
    close.type = 'button';
    close.setAttribute('aria-label', 'Close repositories menu');
    close.addEventListener('click', () => {
      uiState.estateOpen = false;
      syncOverlayVisibility();
    });
    const addRepoHandler = typeof currentOnAddRepositories === 'function'
      ? currentOnAddRepositories
      : (typeof hostMenuActions?.onAddRepositories === 'function' ? hostMenuActions.onAddRepositories : null);
    head.appendChild(close);
    popoverEstate.appendChild(head);

    if (currentEstateSwitchers.length > 0) {
      const switchSec = el('div', 'pop-section dm-estate-switcher-section');
      const seg = el('div', 'dm-estate-switcher-seg');
      seg.setAttribute('role', 'tablist');
      seg.setAttribute('aria-label', 'Workspace collections');
      seg.style.setProperty('--dm-switcher-cols', String(Math.max(1, currentEstateSwitchers.length)));
      const hasActive = currentEstateSwitchers.some((s) => s.active);
      const tabButtons = [];
      currentEstateSwitchers.forEach((item, idx) => {
        const isSelected = Boolean(item.active);
        const btn = el('button', `dm-estate-switcher-btn${isSelected ? ' is-active' : ''}`);
        btn.type = 'button';
        btn.setAttribute('role', 'tab');
        btn.setAttribute('aria-selected', String(isSelected));
        btn.setAttribute('tabindex', isSelected || (!hasActive && idx === 0) ? '0' : '-1');
        btn.setAttribute('data-estate-switcher', item.id);
        if (item.detail) btn.title = item.detail;
        btn.appendChild(el('span', 'dm-estate-switcher-label', item.label));
        if (item.count !== null) {
          btn.appendChild(el('span', 'dm-estate-switcher-count mono', String(item.count)));
        }
        btn.addEventListener('click', () => {
          if (typeof item.onSelect === 'function') {
            item.onSelect(item);
          }
          if (uiState.estateOpen) {
            renderEstatePopover();
          }
        });
        btn.addEventListener('keydown', (ev) => {
          if (!ev || tabButtons.length < 2) return;
          let nextIdx = -1;
          if (ev.key === 'ArrowRight' || ev.key === 'ArrowDown') nextIdx = (idx + 1) % tabButtons.length;
          else if (ev.key === 'ArrowLeft' || ev.key === 'ArrowUp') nextIdx = (idx - 1 + tabButtons.length) % tabButtons.length;
          else if (ev.key === 'Home') nextIdx = 0;
          else if (ev.key === 'End') nextIdx = tabButtons.length - 1;
          if (nextIdx >= 0) {
            ev.preventDefault?.();
            tabButtons[nextIdx]?.focus?.();
          }
        });
        tabButtons.push(btn);
        seg.appendChild(btn);
      });
      switchSec.appendChild(seg);
      popoverEstate.appendChild(switchSec);
    }

    const allRepos = store.getConstellationRepos().length > 0
      ? store.getConstellationRepos()
      : (store.estate.length > 0
          ? store.estate
          : [{ repo_key: store.repoKey, repository: store.model?.repository || store.repoKey, head_short: '', posture: 'observed', available: true }]);

    const resolveRepoTier = (r) => {
      const explicit = String(r?.access_tier || r?.accessTier || '').trim().toLowerCase();
      if (explicit === 'admin') return { label: 'Admin', tone: 'accent', tip: 'Organization admin: manage roles, seats, and shared Cloud state' };
      if (explicit === 'contributor') return { label: 'Contributor', tone: 'ok', tip: 'Contributor: shared Cloud read/write and agent execution' };
      if (explicit === 'observer' || explicit === 'overseer') return { label: 'Observer', tone: 'warn', tip: 'Observer: shared Cloud read-only access' };
      if (explicit === 'free') return { label: 'Free', tone: '', tip: 'Free: GitHub or local repository exploration' };
      if (r?.admin === true) return { label: 'Admin', tone: 'accent', tip: 'Organization admin: manage roles, seats, and shared Cloud state' };
      if (r?.seat_role === 'contributor' || r?.backend_authorized === true) return { label: 'Contributor', tone: 'ok', tip: 'Contributor: shared Cloud read/write and agent execution' };
      if (r?.seat_role === 'overseer' || r?.seat_role === 'observer') return { label: 'Observer', tone: 'warn', tip: 'Observer: shared Cloud read-only access' };
      return { label: 'Free', tone: '', tip: 'Free: GitHub or local repository exploration' };
    };

    if (store.canEnterGalaxyView()) {
      const galSec = el('div', 'pop-section');
      const galBtn = el('button', `estate-item${store.scaleMode === 'galaxy' ? ' active' : ''}`);
      galBtn.type = 'button';
      const top = el('div', 'item-top');
      top.appendChild(el('span', 'item-name', 'All Workspaces (Constellation)'));
      const orgCount = store.constellation.organizations.length || 1;
      top.appendChild(el('span', 'crumb-rev mono', `${orgCount} org · ${allRepos.length}`));
      galBtn.appendChild(top);
      galBtn.addEventListener('click', () => {
        uiState.estateOpen = false;
        syncOverlayVisibility();
        store.setScaleMode('galaxy');
      });
      galSec.appendChild(galBtn);
      popoverEstate.appendChild(galSec);
    }

    const listWrap = el('div', 'pop-section');
    const renderItems = (queryStr) => {
      const q = String(queryStr || '').trim().toLowerCase();
      const filtered = q
        ? allRepos.filter((r) => `${r.repository || ''} ${r.organization_name || ''} ${r.repo_key || ''}`.toLowerCase().includes(q))
        : allRepos;
      itemsContainer.replaceChildren();
      const visible = filtered.slice(0, 60);
      for (let rIdx = 0; rIdx < visible.length; rIdx++) {
        const r = visible[rIdx];
        const isCurrent = store.scaleMode !== 'galaxy' && r.repo_key === store.repoKey;
        const item = el('button', `estate-item${isCurrent ? ' active' : ''}`);
        item.type = 'button';
        const top = el('div', 'item-top');
        top.appendChild(el('span', 'item-name', r.repository || r.repo_key));
        const tier = resolveRepoTier(r);
        const tierPill = el('span', `le-row-badge mono${tier.tone ? ` is-${tier.tone}` : ''}`, tier.label);
        tierPill.title = tier.tip;
        tierPill.dataset.accessTier = tier.label.toLowerCase();
        top.appendChild(tierPill);
        const revLabel = estateRevisionLabel(r, store.model);
        if (revLabel && revLabel !== 'Revision unavailable') {
          top.appendChild(el('span', 'crumb-rev mono', revLabel));
        }
        item.appendChild(top);

        const meta = el('div', 'item-meta');
        if (r.tasks_open !== null && r.tasks_open !== undefined) {
          meta.appendChild(el('span', '', `${r.tasks_open} open`));
        }
        if (r.tasks_done !== null && r.tasks_done !== undefined) {
          meta.appendChild(el('span', '', `${r.tasks_done} done`));
        }
        if (meta.childNodes.length > 0) item.appendChild(meta);

        item.addEventListener('click', async () => {
          uiState.estateOpen = false;
          syncOverlayVisibility();
          await activateRepositorySelection(r.repo_key, r);
        });
        itemsContainer.appendChild(item);
      }
      if (filtered.length > visible.length) {
        itemsContainer.appendChild(el('div', 'item-meta', `Showing ${visible.length} of ${filtered.length} repositories. Type to filter.`));
      } else if (visible.length === 0) {
        itemsContainer.appendChild(el('div', 'item-meta', 'No matching repositories.'));
      }
    };

    if (allRepos.length > 8) {
      const search = el('input', 'estate-search-input');
      search.type = 'search';
      search.placeholder = `Filter ${allRepos.length} repositories...`;
      search.value = uiState.estateQuery || '';
      search.setAttribute('aria-label', 'Filter repositories');
      search.addEventListener('input', () => {
        uiState.estateQuery = search.value;
        renderItems(search.value);
      });
      listWrap.appendChild(search);
    }

    const itemsContainer = el('div', 'estate-list-scroll');
    listWrap.appendChild(itemsContainer);
    renderItems(uiState.estateQuery || '');
    popoverEstate.appendChild(listWrap);

    if (addRepoHandler) {
      const footer = el('div', 'pop-footer');
      const addBtn = el('button', 'estate-add-repo-btn', '+ Add repository');
      addBtn.type = 'button';
      addBtn.dataset.workspaceAction = 'add_repositories';
      addBtn.addEventListener('click', () => {
        uiState.estateOpen = false;
        syncOverlayVisibility();
        addRepoHandler();
      });
      footer.appendChild(addBtn);
      popoverEstate.appendChild(footer);
    }

    const estateAccessState = sharedAccessCoordinator.getState();
    if (shouldShowLocalProDiscovery({
      surface,
      repoBackend: proState.repoBackend,
      verifiedEnrolled: proState.detectedRepoEnrolled,
      airGapEnforced: proState.airGapBlocked,
      dismissed: proState.discoveryDismissed,
      verifiedRole: estateAccessState.roleVerified ? estateAccessState.role : '',
      promotionalSuppressed: Boolean(estateAccessState.promotionalSuppressed || proState.promotionalSuppressed),
      priorPurchaser: Boolean(estateAccessState.priorPurchaser || proState.priorPurchaser || proState.settlementVerified),
    })) {
      const card = el('div', 'pop-section dm-pro-discovery-card');
      card.setAttribute('data-pro-discovery', 'card');
      card.appendChild(el('div', 'pop-label', 'Darkmatter Pro · Shared repository knowledge'));
      card.appendChild(el('p', 'dm-pro-discovery-copy', 'Personal local repositories stay free with no repository limit. Darkmatter Pro adds shared governed repository knowledge and authorized organizational visibility: Contributor $50/mo ($552/yr) and Observer / Operator $20/mo ($220.80/yr), per person per repository.'));
      const row = el('div', 'dm-pro-btn-row');
      const exploreBtn = el('button', 'host-menu-item is-primary', 'See Darkmatter Pro pricing');
      exploreBtn.type = 'button';
      exploreBtn.setAttribute('data-pro-discovery-action', 'open-settings');
      exploreBtn.addEventListener('click', () => openSettingsModal(true, 'billing'));
      const dismissBtn = el('button', 'host-menu-item', 'Dismiss');
      dismissBtn.type = 'button';
      dismissBtn.setAttribute('data-pro-discovery-action', 'dismiss');
      dismissBtn.addEventListener('click', () => {
        proState.discoveryDismissed = true;
        syncProDiscoveryPill();
        renderEstatePopover();
      });
      row.appendChild(exploreBtn);
      row.appendChild(dismissBtn);
      card.appendChild(row);
      popoverEstate.appendChild(card);
    }
  }

  function buildAppearanceSegmentedControl(scope) {
    const group = el('div', 'dm-appearance-seg');
    group.setAttribute('role', 'radiogroup');
    group.setAttribute('aria-label', 'Appearance theme');
    group.setAttribute('data-appearance-control', scope);
    const activePref = store.themePreference || store.theme || 'dark';
    for (const [id, label] of [['light', 'Light'], ['dark', 'Dark'], ['system', 'System']]) {
      const btn = el('button', `dm-appearance-opt${activePref === id ? ' is-active' : ''}`, label);
      btn.type = 'button';
      btn.setAttribute('role', 'radio');
      btn.setAttribute('aria-checked', String(activePref === id));
      btn.setAttribute('data-theme-choice', id);
      btn.addEventListener('click', () => {
        applyThemePreference(id);
      });
      group.appendChild(btn);
    }
    return group;
  }

  function renderHostMenuPopover() {
    if (!popoverHostMenu || !uiState.hostMenuOpen) return;
    popoverHostMenu.replaceChildren();

    const identity = resolveUserIdentity();
    const actions = visibleHostMenuActions();
    const orgActions = actions.filter((a) => typeof a.id === 'string' && a.id.startsWith('switch_org:'));
    const signOutAction = actions.find((a) => a.id === 'sign_out');
    const hostOpenSettingsAction = actions.find((a) => a.id === 'open_settings' && !a.disabled && typeof a.onSelect === 'function');
    const scanRootAction = actions.find((a) => a.id === 'local_scan_root');
    const labelsAction = actions.find((a) => a.id === 'local_labels');
    const shortcutsAction = actions.find((a) => a.id === 'local_shortcuts');
    const localSharingEligible = getLocalTeamSharingView({ ignoreDismissed: true }).workspaceSource === 'local'
      && !evaluateObserverBanner(sharedAccessCoordinator.getState()).visible;
    const extraManageActions = actions.filter(
      (a) => a !== signOutAction
        && a !== hostOpenSettingsAction
        && a !== scanRootAction
        && a !== labelsAction
        && a.id !== 'local_theme'
        && a.id !== 'local_shortcuts'
        && (a.id !== 'local-team-sharing' || localSharingEligible)
        && !orgActions.includes(a)
    );

    const head = el('div', 'dm-account-pop-header');
    const avatarWrap = el('span', 'dm-user-avatar dm-user-avatar--lg');
    avatarWrap.setAttribute('aria-hidden', 'true');
    populateAvatarContainer(avatarWrap, identity, 18);
    head.appendChild(avatarWrap);

    const idCol = el('div', 'dm-account-pop-meta');
    const nameRow = el('div', 'dm-account-pop-name-row');
    nameRow.appendChild(el('span', 'dm-account-pop-name', identity.handle || identity.displayName));
    const tierPill = el('span', `dm-pro-status-pill ${identity.tierTone}`, identity.tierLabel);
    tierPill.setAttribute('data-account-tier-pill', identity.tierLabel.toLowerCase().replace(/\s+/g, '_'));
    nameRow.appendChild(tierPill);
    idCol.appendChild(nameRow);
    const subText = identity.subtitle || (identity.signedIn ? 'Signed in with GitHub' : 'Local workspace · No account required');
    idCol.appendChild(el('div', 'dm-account-pop-sub', subText));
    head.appendChild(idCol);

    const close = el('button', 'pop-close', '\u00d7');
    close.type = 'button';
    close.setAttribute('aria-label', 'Close account menu');
    close.addEventListener('click', () => openHostMenu(false));
    head.appendChild(close);
    popoverHostMenu.appendChild(head);

    const appearanceSec = el('div', 'pop-section dm-appearance-section');
    appearanceSec.appendChild(el('div', 'pop-label', 'Appearance'));
    appearanceSec.appendChild(buildAppearanceSegmentedControl('popup'));
    popoverHostMenu.appendChild(appearanceSec);

    const makeActionBtn = (act, extraCls = '') => {
      const toneCls = act.tone === 'danger'
        ? ' is-danger'
        : (act.tone === 'primary' ? ' is-primary' : '');
      const activeCls = act.active && !extraCls.includes('is-active') ? ' is-active' : '';
      const btn = el('button', `host-menu-item${extraCls ? ' ' + extraCls : ''}${toneCls}${activeCls}`);
      btn.type = 'button';
      if (act.id) btn.setAttribute('data-host-action', String(act.id));
      if (act.active) btn.setAttribute('aria-current', 'true');
      btn.disabled = Boolean(act.disabled);
      btn.appendChild(el('span', 'host-menu-label', act.label));
      if (act.detail) {
        btn.appendChild(el('span', 'host-menu-detail', act.detail));
      }
      btn.addEventListener('click', () => {
        if (act.disabled) return;
        openHostMenu(false);
        if (typeof act.onSelect === 'function') act.onSelect();
      });
      return btn;
    };

    const navSec = el('div', 'pop-section');
    const navList = el('div', 'host-menu-list');

    if (surface === 'local_desktop' || hostOpenSettingsAction) {
      const settingsCls = surface === 'local_desktop'
        ? 'host-menu-item is-primary'
        : `host-menu-item${hostOpenSettingsAction.tone === 'primary' || (!hostOpenSettingsAction.tone && !extraManageActions.some((a) => a.tone === 'primary')) ? ' is-primary' : ''}`;
      const settingsBtn = el('button', settingsCls);
      settingsBtn.type = 'button';
      settingsBtn.setAttribute('data-settings-action', 'open-workspace');
      if (hostOpenSettingsAction && surface !== 'local_desktop') {
        settingsBtn.setAttribute('data-host-action', 'open_settings');
      }
      settingsBtn.appendChild(el('span', 'host-menu-label', (hostOpenSettingsAction && surface !== 'local_desktop' ? hostOpenSettingsAction.label : '') || 'Settings'));
      settingsBtn.appendChild(el('span', 'host-menu-detail', (hostOpenSettingsAction && surface !== 'local_desktop' ? hostOpenSettingsAction.detail : '') || 'Account, appearance, workspace, Darkmatter Pro & billing'));
      settingsBtn.addEventListener('click', () => {
        openHostMenu(false);
        if (hostOpenSettingsAction && surface !== 'local_desktop') {
          hostOpenSettingsAction.onSelect();
          return;
        }
        openSettingsModal(true, 'account');
      });
      navList.appendChild(settingsBtn);
    }

    if (scanRootAction) {
      navList.appendChild(makeActionBtn(scanRootAction));
    }
    if (labelsAction) {
      navList.appendChild(makeActionBtn(labelsAction));
    }
    for (const act of extraManageActions) {
      navList.appendChild(makeActionBtn(act));
    }

    const kbBtn = el('button', 'host-menu-item');
    kbBtn.type = 'button';
    kbBtn.setAttribute('data-settings-action', 'keybindings');
    kbBtn.appendChild(el('span', 'host-menu-label', 'Keyboard shortcuts (?)'));
    kbBtn.addEventListener('click', () => {
      openHostMenu(false);
      if (typeof shortcutsAction?.onSelect === 'function') {
        shortcutsAction.onSelect();
      } else {
        openShortcuts(true);
      }
    });
    navList.appendChild(kbBtn);
    navSec.appendChild(navList);
    popoverHostMenu.appendChild(navSec);

    if (orgActions.length > 0) {
      const orgSec = el('div', 'pop-section dm-host-orgs-section');
      orgSec.setAttribute('data-host-orgs-section', 'true');
      orgSec.appendChild(el('div', 'pop-label', 'Organizations'));
      const orgList = el('div', 'host-menu-list');
      for (const act of orgActions) {
        orgList.appendChild(makeActionBtn(act, (act.active || act.disabled) ? 'is-active' : ''));
      }
      orgSec.appendChild(orgList);
      popoverHostMenu.appendChild(orgSec);
    }

    if (signOutAction) {
      const acctSec = el('div', 'pop-section');
      const acctList = el('div', 'host-menu-list');
      acctList.appendChild(makeActionBtn({
        ...signOutAction,
        tone: signOutAction.tone || 'danger',
        onSelect: () => {
          clearDarkmatterProPurchaseIntent(proIntentStorage);
    proState = createDarkmatterProControllerState({ airGapEnforced: proState.airGapBlocked });
          applySharedAccessPayload({
            account: '',
            organization: '',
            source: 'local',
            role: 'none',
            roleVerified: false,
            isAdmin: false,
            canManageSeats: false,
            requestStatus: 'idle',
            requestId: '',
            requestMessage: '',
          });
          syncProDiscoveryPill();
          syncUserAvatarButton();
          if (typeof signOutAction.onSelect === 'function') signOutAction.onSelect();
        },
      }));
      acctSec.appendChild(acctList);
      popoverHostMenu.appendChild(acctSec);
    }
  }

  const SETTINGS_SECTIONS = [
    { id: 'account', label: 'Account & Profile', subtitle: 'GitHub identity, access role, and connected organizations.' },
    { id: 'appearance', label: 'Appearance & Theme', subtitle: 'Light, Dark, or System appearance and spatial display options.' },
    { id: 'workspace', label: 'Workspace & Controls', subtitle: 'Project folder, navigation, Amnion voice, and keyboard shortcuts.' },
    { id: 'billing', label: 'Darkmatter Pro & Billing', subtitle: 'Per-repository shared knowledge, seats, and billing portal.' },
  ];

  function openSettingsModal(open, tab = null) {
    const nextOpen = Boolean(open);
    if (tab && SETTINGS_SECTIONS.some((s) => s.id === tab)) {
      uiState.settingsTab = tab;
    }
    closeAllPopovers(nextOpen ? 'settings' : null);
    uiState.settingsOpen = nextOpen;
    syncOverlayVisibility();
    if (nextOpen) {
      renderSettingsModal();
      settingsModal?.querySelector('.pop-close')?.focus();
    } else {
      btnHostMenu?.focus();
    }
  }

  function renderSettingsRoleCard(container) {
    const roleSec = el('div', 'dm-settings-card dm-role-settings-card');
    roleSec.setAttribute('data-settings-role-section', 'true');
    const accessSt = sharedAccessCoordinator.getState();
    const bannerView = evaluateObserverBanner(accessSt);
    const roleHead = el('div', 'dm-pro-header-row');
    roleHead.appendChild(el('div', 'dm-settings-card-title', 'Workspace Access & Role'));
    const roleLabelText = accessSt.roleVerified
      ? (accessSt.role === 'observer' ? 'Observer (read-only)' : (accessSt.role === 'contributor' ? 'Contributor (read/write)' : (accessSt.role === 'admin' || accessSt.role === 'owner' ? 'Administrator' : 'Local checkout')))
      : 'Local checkout';
    const rolePill = el('span', `dm-pro-status-pill ${accessSt.role === 'observer' ? 'is-observer' : (accessSt.roleVerified ? 'is-pro' : 'is-local')}`, roleLabelText);
    rolePill.setAttribute('data-settings-role-pill', accessSt.roleVerified ? accessSt.role : 'local');
    roleHead.appendChild(rolePill);
    roleSec.appendChild(roleHead);

    const roleSummary = accessSt.roleVerified && accessSt.role === 'observer'
      ? `Repository: ${accessSt.repository || 'shared workspace'}. You can review shared work here; your agents need Contributor access for shared writes. Local checkout and GitHub permissions are unaffected.`
      : (accessSt.roleVerified && (accessSt.role === 'contributor' || accessSt.role === 'admin' || accessSt.role === 'owner')
        ? `Repository: ${accessSt.repository || 'shared workspace'}. Verified ${roleLabelText} access is active.`
        : 'Local checkout mode. Personal local repositories stay read/write locally without requiring an account.');
    roleSec.appendChild(el('p', 'dm-settings-card-copy', roleSummary));

    if (bannerView.visible) {
      if (bannerView.destination && bannerView.actionKind === 'request_contributor') {
        roleSec.appendChild(el('div', 'host-menu-detail', `Request destination: ${bannerView.destination}`));
      }
      if (bannerView.statusDetail) {
        const stLine = el('div', 'host-menu-detail dm-pro-notice', bannerView.statusDetail);
        stLine.setAttribute('data-settings-access-status', accessSt.requestStatus);
        roleSec.appendChild(stLine);
      }
      if (bannerView.actionKind !== 'none' && bannerView.actionLabel) {
        const roleActBtn = el('button', 'host-menu-item is-primary', bannerView.actionLabel);
        roleActBtn.type = 'button';
        roleActBtn.disabled = Boolean(bannerView.actionDisabled);
        roleActBtn.setAttribute('data-settings-access-action', bannerView.actionKind);
        roleActBtn.addEventListener('click', () => {
          if (bannerView.actionKind === 'review_seats') {
            triggerSeatManagement();
          } else {
            triggerContributorAccessRequest({ explicitHumanClick: true });
          }
        });
        roleSec.appendChild(roleActBtn);
      }
    } else if (accessSt.isAdmin && accessSt.roleVerified) {
      const manageBtn = el('button', 'host-menu-item', 'Review seats');
      manageBtn.type = 'button';
      manageBtn.setAttribute('data-settings-access-action', 'review_seats');
      manageBtn.addEventListener('click', () => triggerSeatManagement());
      roleSec.appendChild(manageBtn);
    }
    container.appendChild(roleSec);
    return bannerView;
  }

  function renderSettingsModal() {
    if (!settingsModal || !uiState.settingsOpen) return;
    settingsModal.replaceChildren();

    const activeTab = SETTINGS_SECTIONS.find((s) => s.id === uiState.settingsTab) || SETTINGS_SECTIONS[0];
    const identity = resolveUserIdentity();
    const actions = visibleHostMenuActions();
    const orgActions = actions.filter((a) => typeof a.id === 'string' && a.id.startsWith('switch_org:'));
    const signOutAction = actions.find((a) => a.id === 'sign_out');
    const scanRootAction = actions.find((a) => a.id === 'local_scan_root');

    const nav = el('nav', 'dm-settings-nav');
    nav.setAttribute('role', 'tablist');
    nav.setAttribute('aria-label', 'Settings sections');
    nav.appendChild(el('div', 'dm-settings-nav-title', 'Settings'));

    const navList = el('div', 'dm-settings-nav-list');
    let activeSettingsTabBtn = null;
    for (const sec of SETTINGS_SECTIONS) {
      const tabBtn = el('button', `dm-settings-tab${sec.id === activeTab.id ? ' is-active' : ''}`, sec.label);
      tabBtn.type = 'button';
      tabBtn.setAttribute('role', 'tab');
      tabBtn.setAttribute('aria-selected', String(sec.id === activeTab.id));
      tabBtn.setAttribute('data-settings-tab', sec.id);
      tabBtn.addEventListener('click', () => {
        uiState.settingsTab = sec.id;
        renderSettingsModal();
      });
      navList.appendChild(tabBtn);
      if (sec.id === activeTab.id) activeSettingsTabBtn = tabBtn;
    }
    nav.appendChild(navList);
    appendBuild(nav, { copyable: true });
    settingsModal.appendChild(nav);
    if (typeof win?.requestAnimationFrame === 'function') {
      win.requestAnimationFrame(() => {
        glidingPills.sync(navList, activeSettingsTabBtn, { scopeKey: 'settings-nav', doc });
        if (activeSettingsTabBtn && typeof activeSettingsTabBtn.scrollIntoView === 'function') {
          activeSettingsTabBtn.scrollIntoView({ inline: 'center', block: 'nearest' });
        }
      });
    } else {
      glidingPills.sync(navList, activeSettingsTabBtn, { scopeKey: 'settings-nav', doc, immediate: true });
    }

    const content = el('div', 'dm-settings-content');
    content.setAttribute('role', 'tabpanel');
    content.setAttribute('data-settings-panel', activeTab.id);

    const header = el('div', 'dm-settings-content-head');
    const titleCol = el('div', 'dm-settings-title-col');
    titleCol.appendChild(el('h2', 'dm-settings-heading', activeTab.label));
    titleCol.appendChild(el('p', 'dm-settings-subheading', activeTab.subtitle));
    header.appendChild(titleCol);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close settings');
    closeBtn.addEventListener('click', () => openSettingsModal(false));
    header.appendChild(closeBtn);
    content.appendChild(header);

    const body = el('div', 'dm-settings-body');

    if (activeTab.id === 'account') {
      const profileCard = el('div', 'dm-settings-card dm-settings-profile-card');
      const profileRow = el('div', 'dm-settings-profile-row');
      const avatarLg = el('span', 'dm-user-avatar dm-user-avatar--xl');
      avatarLg.setAttribute('aria-hidden', 'true');
      populateAvatarContainer(avatarLg, identity, 22);
      profileRow.appendChild(avatarLg);

      const profileMeta = el('div', 'dm-settings-profile-meta');
      const titleLine = el('div', 'dm-pro-header-row');
      titleLine.appendChild(el('span', 'dm-settings-card-title', identity.handle || identity.displayName));
      titleLine.appendChild(el('span', `dm-pro-status-pill ${identity.tierTone}`, identity.tierLabel));
      profileMeta.appendChild(titleLine);
      profileMeta.appendChild(el(
        'p',
        'dm-settings-card-copy',
        proState.accountSession
          ? 'Signed in with GitHub. The same account works in local and cloud Darkmatter, so you can switch between them anytime.'
          : identity.signedIn
            ? 'Connected via GitHub for shared team workspaces and repository access.'
            : 'Running locally without an account. Sign in with GitHub anytime to connect shared repositories.',
      ));
      if (proState.accountSession) {
        const syncLine = el('p', 'dm-settings-card-copy dm-account-sync-line', describeDarkmatterAccountSync(proState.accountSync));
        syncLine.setAttribute('data-account-sync', proState.accountSync?.status || 'never');
        profileMeta.appendChild(syncLine);
      }
      if (proState.notice || proState.error) {
        const noticeLine = el('p', `dm-settings-card-copy${proState.error ? ' is-error' : ''}`, proState.error || proState.notice);
        noticeLine.setAttribute('role', 'status');
        profileMeta.appendChild(noticeLine);
      }
      profileRow.appendChild(profileMeta);
      profileCard.appendChild(profileRow);

      const profileBtns = el('div', 'dm-pro-btn-row');
      const signInBtn = el('button', 'host-menu-item', proState.authenticated ? 'Reconnect GitHub' : 'Sign in with GitHub');
      signInBtn.type = 'button';
      signInBtn.setAttribute('data-settings-action', 'sign-in');
      signInBtn.disabled = proState.airGapBlocked || proState.loading;
      signInBtn.addEventListener('click', () => startProSignIn());
      if (proState.awaitingBrowserReturn) {
        signInBtn.textContent = 'Waiting for GitHub...';
        signInBtn.disabled = true;
      }
      if (!proState.accountSession) profileBtns.appendChild(signInBtn);

      if (proState.accountSession) {
        const syncBtn = el('button', 'host-menu-item', proState.accountSync?.status === 'syncing' ? 'Syncing...' : 'Sync now');
        syncBtn.type = 'button';
        syncBtn.setAttribute('data-settings-action', 'account-sync');
        syncBtn.disabled = proState.accountSync?.status === 'syncing';
        syncBtn.addEventListener('click', () => requestGitHubAccountSync());
        profileBtns.appendChild(syncBtn);
        const localOut = el('button', 'host-menu-item is-danger', 'Sign out');
        localOut.type = 'button';
        localOut.setAttribute('data-settings-action', 'account-sign-out');
        localOut.addEventListener('click', () => signOutGitHubAccount());
        profileBtns.appendChild(localOut);
      }

      if (signOutAction && !proState.accountSession) {
        const outBtn = el('button', 'host-menu-item is-danger', signOutAction.label || 'Sign out');
        outBtn.type = 'button';
        outBtn.setAttribute('data-host-action', 'sign_out');
        outBtn.addEventListener('click', () => {
          openSettingsModal(false);
          clearDarkmatterProPurchaseIntent(proIntentStorage);
    proState = createDarkmatterProControllerState({ airGapEnforced: proState.airGapBlocked });
          applySharedAccessPayload({
            account: '',
            organization: '',
            source: 'local',
            role: 'none',
            roleVerified: false,
            isAdmin: false,
            canManageSeats: false,
            requestStatus: 'idle',
            requestId: '',
            requestMessage: '',
          });
          syncProDiscoveryPill();
          syncUserAvatarButton();
          if (typeof signOutAction.onSelect === 'function') signOutAction.onSelect();
        });
        profileBtns.appendChild(outBtn);
      }
      profileCard.appendChild(profileBtns);
      body.appendChild(profileCard);

      renderSettingsRoleCard(body);

      const orgCard = el('div', 'dm-settings-card');
      orgCard.appendChild(el('div', 'dm-settings-card-title', 'Connected Organizations'));
      if (orgActions.length > 0) {
        const orgList = el('div', 'host-menu-list');
        for (const act of orgActions) {
          const btn = el('button', `host-menu-item${act.disabled ? ' is-active' : ''}`);
          btn.type = 'button';
          btn.disabled = Boolean(act.disabled);
          if (act.id) btn.setAttribute('data-host-action', String(act.id));
          btn.appendChild(el('span', 'host-menu-label', act.label));
          if (act.detail) btn.appendChild(el('span', 'host-menu-detail', act.detail));
          btn.addEventListener('click', () => {
            if (act.disabled) return;
            openSettingsModal(false);
            if (typeof act.onSelect === 'function') act.onSelect();
          });
          orgList.appendChild(btn);
        }
        orgCard.appendChild(orgList);
      } else {
        orgCard.appendChild(el('p', 'dm-settings-card-copy', 'No external organizations connected in this session. Personal local repositories remain available with no account.'));
      }
      body.appendChild(orgCard);

      const buildInfoView = resolveBuildDisplay();
      const buildCard = el('div', 'dm-settings-card dm-settings-build-card');
      buildCard.setAttribute('data-settings-section', 'build');
      const buildHead = el('div', 'dm-pro-header-row');
      buildHead.appendChild(el('div', 'dm-settings-card-title', 'Build & Runtime'));
      const surfaceLabel = surface === 'local_desktop'
        ? (isNativeDesktopHost ? 'Desktop' : 'Local')
        : (surface === 'cloud_hosted' || surface === 'hosted_cloud' ? 'Hosted Web' : 'Preview');
      buildHead.appendChild(el('span', 'dm-pro-status-pill is-neutral', surfaceLabel));
      buildCard.appendChild(buildHead);
      const buildRow = el('div', 'dm-settings-build-row');
      const buildCode = el('code', 'dm-settings-build-value mono', buildInfoView.fullText);
      buildCode.setAttribute('data-build-readout', 'true');
      buildRow.appendChild(buildCode);
      const copyBuildBtn = el('button', 'host-menu-item dm-settings-copy-btn', 'Copy');
      copyBuildBtn.type = 'button';
      copyBuildBtn.setAttribute('data-settings-action', 'copy-build-card');
      copyBuildBtn.setAttribute('aria-label', `Copy build info: ${buildInfoView.copyText}`);
      copyBuildBtn.addEventListener('click', () => triggerBuildCopy(copyBuildBtn, buildInfoView.copyText, 'Copy'));
      buildRow.appendChild(copyBuildBtn);
      buildCard.appendChild(buildRow);
      if (buildInfoView.buildTime) {
        buildCard.appendChild(el('p', 'dm-settings-card-copy mono', `Built ${buildInfoView.buildTime.slice(0, 10)}`));
      }
      body.appendChild(buildCard);
    } else if (activeTab.id === 'appearance') {
      const themeCard = el('div', 'dm-settings-card');
      const activePref = store.themePreference || store.theme || 'dark';
      const resolvedLabel = store.theme === 'light' ? 'Light' : 'Dark';
      themeCard.appendChild(el('div', 'dm-settings-card-title', 'Theme'));
      themeCard.appendChild(el(
        'p',
        'dm-settings-card-copy',
        activePref === 'system'
          ? `Following your operating system appearance (${resolvedLabel}). Press T anytime to toggle.`
          : `Using ${resolvedLabel} theme. Press T anytime to toggle.`,
      ));
      themeCard.appendChild(buildAppearanceSegmentedControl('settings'));

      const swatchGrid = el('div', 'dm-theme-swatch-grid');
      for (const [id, title, desc] of [
        ['light', 'Light', 'Crisp daylight surface with high-contrast labels'],
        ['dark', 'Dark', 'Deep observatory dark canvas for spatial inspection'],
        ['system', 'System', 'Automatically tracks macOS / browser color scheme'],
      ]) {
        const cardBtn = el('button', `dm-theme-swatch-card is-${id}${activePref === id ? ' is-active' : ''}`);
        cardBtn.type = 'button';
        cardBtn.setAttribute('data-theme-swatch', id);
        cardBtn.setAttribute('aria-pressed', String(activePref === id));
        const preview = el('span', `dm-theme-swatch-preview is-${id}`);
        preview.setAttribute('aria-hidden', 'true');
        cardBtn.appendChild(preview);
        cardBtn.appendChild(el('span', 'dm-theme-swatch-title', title));
        cardBtn.appendChild(el('span', 'dm-theme-swatch-desc', desc));
        cardBtn.addEventListener('click', () => applyThemePreference(id));
        swatchGrid.appendChild(cardBtn);
      }
      themeCard.appendChild(swatchGrid);
      body.appendChild(themeCard);

      const displayCard = el('div', 'dm-settings-card');
      displayCard.appendChild(el('div', 'dm-settings-card-title', 'Spatial Labels'));
      const labelMode = store.getViewFilters('mesh').labelMode;
      displayCard.appendChild(el('p', 'dm-settings-card-copy', `Current Mesh label presence: ${labelMode}. Press L on the canvas to cycle modes.`));
      const cycleBtn = el('button', 'host-menu-item', `Cycle Mesh Labels (current: ${labelMode})`);
      cycleBtn.type = 'button';
      cycleBtn.setAttribute('data-settings-action', 'cycle-labels');
      cycleBtn.addEventListener('click', () => {
        store.cycleLabelMode('mesh');
        renderSettingsModal();
      });
      displayCard.appendChild(cycleBtn);
      body.appendChild(displayCard);
    } else if (activeTab.id === 'workspace') {
      const folderCard = el('div', 'dm-settings-card');
      folderCard.appendChild(el('div', 'dm-settings-card-title', 'Default Project Folder'));
      if (scanRootAction) {
        folderCard.appendChild(el('p', 'dm-settings-card-copy', 'Choose the root Mac folder whose immediate Git repositories are scanned on launch.'));
        const folderBtn = el('button', 'host-menu-item is-primary', scanRootAction.label);
        folderBtn.type = 'button';
        folderBtn.setAttribute('data-host-action', 'local_scan_root');
        folderBtn.addEventListener('click', () => {
          openSettingsModal(false);
          scanRootAction.onSelect();
        });
        folderCard.appendChild(folderBtn);
      } else {
        folderCard.appendChild(el('p', 'dm-settings-card-copy', 'Inspecting repositories served by the active Darkmatter workspace host.'));
      }
      body.appendChild(folderCard);

      const navCard = el('div', 'dm-settings-card dm-preferences');
      navCard.appendChild(el('div', 'dm-settings-card-title', 'Navigation & Amnion Voice'));
      const addChoice = (label, values, current, update) => {
        const row = el('label', 'dm-choice', label);
        const select = el('select', 'dm-setting-select');
        select.setAttribute('aria-label', label);
        for (const [name, value] of values) {
          const option = el('option', '', name);
          option.value = String(value);
          option.selected = current === value;
          select.appendChild(option);
        }
        select.addEventListener('change', () => update(Number(select.value)));
        row.appendChild(select);
        navCard.appendChild(row);
      };
      addChoice('Flight speed', [['Precise', 0.5], ['Standard', 1], ['Fast', 1.75]], flightSpeed, (value) => { flightSpeed = value; });
      addChoice('Amnion reading speed', [['0.8×', 0.8], ['1×', 1], ['1.25×', 1.25], ['1.5×', 1.5]], speechRate, (value) => { speechRate = value; });
      const voiceRow = el('label', 'dm-choice', 'Voice key (V) mode');
      const voiceSelect = el('select', 'dm-setting-select');
      voiceSelect.id = 'dm-settings-voice-mode';
      voiceSelect.setAttribute('aria-label', 'Voice key (V) mode');
      for (const [optLabel, optVal] of [['Tap latch', 'latch'], ['Hold push-to-talk', 'hold']]) {
        const opt = doc.createElement('option');
        opt.value = optVal;
        opt.textContent = optLabel;
        if (uiState.voiceMode === optVal) opt.selected = true;
        voiceSelect.appendChild(opt);
      }
      voiceSelect.addEventListener('change', () => {
        uiState.voiceMode = voiceSelect.value === 'hold' ? 'hold' : 'latch';
      });
      voiceRow.appendChild(voiceSelect);
      navCard.appendChild(voiceRow);
      navCard.appendChild(el('p', 'dm-settings-card-copy', 'Press C for quick Amnion prompt (Thread 0), \u2318C for full chat, V to speak, \u2318V for Live Call, and \u23181-\u23189 / \u2318Space to switch threaded agent streams.'));
      body.appendChild(navCard);

      const kbCard = el('div', 'dm-settings-card');
      kbCard.appendChild(el('div', 'dm-settings-card-title', 'Keyboard Shortcuts'));
      const kbGrid = el('div', 'dm-settings-kb-grid');
      for (const [keyCombo, desc] of [
        ['C', 'Quick Amnion prompt (minified; \u2922 expands; Thread 0)'],
        ['\u2318C', 'Open full Amnion chat interface'],
        ['V', 'Voice (hold push-to-talk or tap latch)'],
        ['\u2318V', 'Live Call (continuous voice + ONNX playback)'],
        ['\u23181 - \u23189', 'Target threaded agent stream #1-#9 (\u23180 Thread 0)'],
        ['\u2318Space', 'Cycle threaded agent streams (#1 -> ... -> Thread 0)'],
        ['Shift + V', 'View layers & filters'],
        ['1 - 5', 'Switch spatial views'],
        ['/', 'Quick Jump search'],
        ['?', 'Full shortcuts reference'],
      ]) {
        const row = el('div', 'dm-settings-kb-row');
        row.appendChild(el('kbd', 'dm-settings-kbd', keyCombo));
        row.appendChild(el('span', 'dm-settings-kb-desc', desc));
        kbGrid.appendChild(row);
      }
      kbCard.appendChild(kbGrid);
      const openKbBtn = el('button', 'host-menu-item', 'Open full shortcuts overlay (?)');
      openKbBtn.type = 'button';
      openKbBtn.setAttribute('data-settings-action', 'keybindings');
      openKbBtn.addEventListener('click', () => {
        openSettingsModal(false);
        openShortcuts(true);
      });
      kbCard.appendChild(openKbBtn);
      body.appendChild(kbCard);

      const extCard = el('div', 'dm-settings-card');
      extCard.appendChild(el('div', 'dm-settings-card-title', 'Extensions & Delivery'));
      const extList = el('div', 'host-menu-list');
      const extBtn = el('button', 'host-menu-item');
      extBtn.type = 'button';
      extBtn.setAttribute('data-host-action', 'open_extensions_drawer');
      extBtn.appendChild(el('span', 'host-menu-label', 'Extensions & Connectors'));
      extBtn.appendChild(el('span', 'host-menu-detail', store.isRemoteReadOnly() ? 'Read-only (observe_only)' : '9-state health, connectors & delivery policy'));
      extBtn.addEventListener('click', () => {
        openSettingsModal(false);
        openExtensionsDrawer(true);
      });
      extList.appendChild(extBtn);
      if (store.model?.discovery) {
        const day0Btn = el('button', 'host-menu-item');
        day0Btn.type = 'button';
        day0Btn.setAttribute('data-host-action', 'open_day0_illumination');
        day0Btn.appendChild(el('span', 'host-menu-label', 'Day-0 Auto-Illumination'));
        day0Btn.appendChild(el('span', 'host-menu-detail', 'Zero-YAML tech stack & governance posture'));
        day0Btn.addEventListener('click', () => {
          openSettingsModal(false);
          openIllumination(true);
        });
        extList.appendChild(day0Btn);
      }
      extCard.appendChild(extList);
      body.appendChild(extCard);
    } else if (activeTab.id === 'billing') {
      const accessSt = sharedAccessCoordinator.getState();
      const bannerView = evaluateObserverBanner(accessSt);
      if (bannerView.visible) {
        renderSettingsRoleCard(body);
      } else {
        const team = el('div', 'dm-settings-card dm-pro-settings');
        team.setAttribute('data-pro-panel', 'true');

        const headRow = el('div', 'dm-pro-header-row');
        headRow.appendChild(el('div', 'dm-settings-card-title', 'Darkmatter Pro'));
        const targetRepo = String(proState.selectedRepo || proState.detectedRepo || '').trim();
        const targetEnrolled = isProTargetRepoEnrolled(targetRepo);
        const activation = evaluateDarkmatterProActivation(proState);
        const pillText = activation.activationComplete
          ? 'Darkmatter Pro · Active'
          : (activation.activationPending
            ? `Activation pending · ${activation.currentStageLabel}`
            : (proState.repoBackendIsCloud
              ? 'Darkmatter Pro · Active'
              : (proState.authenticated && targetEnrolled ? 'Entitled · Ready to enable' : 'Local SQLite')));
        const pillTone = (activation.activationComplete || proState.repoBackendIsCloud)
          ? 'is-pro'
          : ((activation.activationPending || (proState.authenticated && targetEnrolled)) ? 'is-ready' : 'is-local');
        const statusPill = el('span', `dm-pro-status-pill ${pillTone}`, pillText);
        statusPill.setAttribute('data-pro-backend-pill', proState.repoBackend);
        headRow.appendChild(statusPill);
        team.appendChild(headRow);

        team.appendChild(el('strong', '', 'Shared governed repository knowledge for your team and agents'));
        team.appendChild(el('p', '', 'Personal local repositories stay free with no repository limit. Darkmatter Pro adds shared governed repository knowledge and authorized organizational visibility per repository: Contributor $50/mo ($552/yr) and Observer / Operator $20/mo ($220.80/yr), per person per repository (first shared repository requires at least one Contributor seat).'));

        const authLine = el(
          'div',
          'host-menu-detail dm-pro-auth-line',
          proState.airGapBlocked
            ? 'Air-Gap mode active: external Darkmatter Pro network actions are disabled.'
            : (proState.checked
              ? (proState.authenticated
                ? `Signed in${proState.account ? ` as ${proState.account}` : ''} · ${proState.enrolledRepos.length} enrolled repositor${proState.enrolledRepos.length === 1 ? 'y' : 'ies'}.`
                : 'Not signed in · Local-only mode.')
              : 'Local-only mode · No network calls until you click Refresh Status or Sign in.')
        );
        authLine.setAttribute('data-pro-auth-status', proState.authenticated ? 'authenticated' : 'signed_out');
        team.appendChild(authLine);

        const authBtns = el('div', 'dm-pro-btn-row');
        const signInBtn = el('button', 'host-menu-item', proState.authenticated ? 'Reconnect GitHub' : 'Sign in with GitHub');
        signInBtn.type = 'button';
        signInBtn.setAttribute('data-pro-action', 'sign-in');
        signInBtn.disabled = proState.airGapBlocked || proState.loading;
        signInBtn.addEventListener('click', () => startProSignIn());
        authBtns.appendChild(signInBtn);

        const refreshBtn = el('button', 'host-menu-item', proState.loading ? 'Refreshing\u2026' : 'Refresh Status');
        refreshBtn.type = 'button';
        refreshBtn.setAttribute('data-pro-action', 'refresh-status');
        refreshBtn.disabled = proState.airGapBlocked || proState.loading;
        refreshBtn.addEventListener('click', () => refreshProStatus());
        authBtns.appendChild(refreshBtn);
        team.appendChild(authBtns);

        const stageWrap = el('div', 'dm-pro-activation-list');
        stageWrap.setAttribute('data-pro-activation-stages', 'true');
        stageWrap.appendChild(el('div', 'dm-pro-activation-title', `Activation progression (${activation.completedCount}/${activation.totalStages})`));
        const stageOl = el('ol', 'dm-pro-activation-steps');
        for (const st of activation.stages) {
          const li = el('li', `dm-pro-activation-step is-${st.status}`);
          li.setAttribute('data-pro-stage', st.id);
          li.setAttribute('data-pro-stage-status', st.status);
          const marker = st.status === 'complete' ? '\u2713' : (st.status === 'current' ? '\u25cf' : '\u25cb');
          li.appendChild(el('span', 'dm-pro-activation-marker', marker));
          li.appendChild(el('span', 'dm-pro-activation-label', st.label));
          stageOl.appendChild(li);
        }
        stageWrap.appendChild(stageOl);
        team.appendChild(stageWrap);

        if (activation.activationPending) {
          const pendingBox = el('div', 'dm-pro-pending-banner');
          pendingBox.setAttribute('data-pro-pending-activation', 'true');
          pendingBox.appendChild(el('strong', '', `Payment confirmed · Current stage: ${activation.currentStageLabel}`));
          const noDup = el('p', 'dm-pro-no-dup-note', activation.noDuplicateChargeNotice);
          noDup.setAttribute('data-pro-no-duplicate-charge', 'true');
          pendingBox.appendChild(noDup);
          if (activation.resumeAction) {
            const resumeBtn = el('button', 'host-menu-item is-primary', activation.resumeAction.label);
            resumeBtn.type = 'button';
            resumeBtn.setAttribute('data-pro-action', 'resume-activation');
            resumeBtn.disabled = proState.airGapBlocked || proState.loading || proState.activating;
            resumeBtn.addEventListener('click', () => resumeProActivation());
            pendingBox.appendChild(resumeBtn);
          }
          team.appendChild(pendingBox);
        }

        if (proState.repoBackendIsCloud) {
          const activeBanner = el('div', 'dm-pro-active-banner', `Confirmed Darkmatter Pro shared repository state active${targetRepo ? ` for ${targetRepo}` : ''}.`);
          activeBanner.setAttribute('data-pro-active', 'true');
          team.appendChild(activeBanner);

          const billingBtn = el('button', 'host-menu-item is-primary', 'Manage Billing & Usage \u2197');
          billingBtn.type = 'button';
          billingBtn.setAttribute('data-pro-action', 'billing-portal');
          billingBtn.disabled = proState.airGapBlocked || proState.loading;
          billingBtn.addEventListener('click', () => openProBillingPortal());
          team.appendChild(billingBtn);
        } else {
          const planner = el('div', 'dm-pro-planner');
          planner.setAttribute('data-pro-planner', 'true');

          const repoRow = el('label', 'dm-pro-field', 'GitHub repository (optional before checkout)');
          const repoInput = el('input', 'dm-setting-input');
          repoInput.type = 'text';
          repoInput.placeholder = 'owner/repo (optional; can connect after payment)';
          repoInput.value = targetRepo;
          repoInput.setAttribute('aria-label', 'GitHub repository');
          repoInput.setAttribute('data-pro-input', 'repository');
          repoInput.disabled = proState.airGapBlocked;
          repoRow.appendChild(repoInput);
          planner.appendChild(repoRow);

          const seatGrid = el('div', 'dm-pro-seat-grid');

          const contribRow = el('label', 'dm-pro-field', 'Contributor seats');
          const contribInput = el('input', 'dm-setting-input');
          contribInput.type = 'number';
          contribInput.min = '1';
          contribInput.step = '1';
          contribInput.value = String(proState.contributors);
          contribInput.setAttribute('aria-label', 'Contributor seats');
          contribInput.setAttribute('data-pro-input', 'contributors');
          contribInput.disabled = proState.airGapBlocked;
          contribRow.appendChild(contribInput);
          seatGrid.appendChild(contribRow);

          const obsRow = el('label', 'dm-pro-field', 'Observer / Operator seats');
          const obsInput = el('input', 'dm-setting-input');
          obsInput.type = 'number';
          obsInput.min = '0';
          obsInput.step = '1';
          obsInput.value = String(proState.observers);
          obsInput.setAttribute('aria-label', 'Observer / Operator seats');
          obsInput.setAttribute('data-pro-input', 'observers');
          obsInput.disabled = proState.airGapBlocked;
          obsRow.appendChild(obsInput);
          seatGrid.appendChild(obsRow);

          const reposRow = el('label', 'dm-pro-field', 'Shared repositories');
          const reposInput = el('input', 'dm-setting-input');
          reposInput.type = 'number';
          reposInput.min = '1';
          reposInput.step = '1';
          reposInput.value = String(proState.repos);
          reposInput.setAttribute('aria-label', 'Shared repositories');
          reposInput.setAttribute('data-pro-input', 'repos');
          reposInput.disabled = proState.airGapBlocked;
          reposRow.appendChild(reposInput);
          seatGrid.appendChild(reposRow);

          const cadenceRow = el('label', 'dm-pro-field', 'Billing cadence');
          const cadenceSelect = el('select', 'dm-setting-select');
          cadenceSelect.setAttribute('aria-label', 'Billing cadence');
          cadenceSelect.setAttribute('data-pro-input', 'cadence');
          cadenceSelect.disabled = proState.airGapBlocked;
          for (const [label, value] of [['Monthly', 'month'], ['Annual (Save 8%)', 'year']]) {
            const opt = el('option', '', label);
            opt.value = value;
            opt.selected = proState.cadence === value;
            cadenceSelect.appendChild(opt);
          }
          cadenceRow.appendChild(cadenceSelect);
          seatGrid.appendChild(cadenceRow);

          planner.appendChild(seatGrid);

          const valErr = el('div', 'dm-pro-error', '');
          valErr.setAttribute('role', 'alert');
          valErr.setAttribute('data-pro-error', 'seat-plan');
          valErr.hidden = true;
          planner.appendChild(valErr);

          const estimateBox = el('div', 'dm-pro-estimate-box');
          estimateBox.setAttribute('data-pro-estimate', 'true');
          const estimateTotalEl = el('div', 'dm-pro-estimate-total', '');
          estimateTotalEl.setAttribute('data-pro-estimate-total', 'true');
          const estimateBreakdownEl = el('div', 'dm-pro-estimate-breakdown', '');
          estimateBreakdownEl.setAttribute('data-pro-estimate-breakdown', 'true');
          const estimateSavingsEl = el('div', 'dm-pro-estimate-savings', '');
          estimateSavingsEl.setAttribute('data-pro-estimate-savings', 'true');
          estimateBox.appendChild(estimateTotalEl);
          estimateBox.appendChild(estimateBreakdownEl);
          estimateBox.appendChild(estimateSavingsEl);
          planner.appendChild(estimateBox);

          const disclosureNote = el('p', 'dm-pro-pricing-note', DARKMATTER_PRO_ESTIMATE_DISCLOSURE);
          disclosureNote.setAttribute('data-pro-estimate-disclosure', 'true');
          planner.appendChild(disclosureNote);

          const linksRow = el('div', 'dm-pro-links-row');
          const pricingLink = el('a', 'dm-pro-ext-link', 'Multi-repo pricing estimator \u2197');
          pricingLink.href = DARKMATTER_PRO_PRICING_URL;
          pricingLink.target = '_blank';
          pricingLink.rel = 'noopener noreferrer';
          pricingLink.setAttribute('data-pro-link', 'pricing');
          pricingLink.addEventListener('click', (ev) => {
            if (proState.airGapBlocked) {
              ev.preventDefault();
              return;
            }
            if (win.webkit?.messageHandlers?.openDarkmatterAccount) {
              ev.preventDefault();
              openExternalProUrl(DARKMATTER_PRO_PRICING_URL);
            }
          });
          linksRow.appendChild(pricingLink);

          const procurementLink = el('a', 'dm-pro-ext-link', 'Enterprise security & procurement \u2197');
          procurementLink.href = DARKMATTER_PRO_PROCUREMENT_URL;
          procurementLink.target = '_blank';
          procurementLink.rel = 'noopener noreferrer';
          procurementLink.setAttribute('data-pro-link', 'procurement');
          procurementLink.addEventListener('click', (ev) => {
            if (proState.airGapBlocked) {
              ev.preventDefault();
              return;
            }
            if (win.webkit?.messageHandlers?.openDarkmatterAccount) {
              ev.preventDefault();
              openExternalProUrl(DARKMATTER_PRO_PROCUREMENT_URL);
            }
          });
          linksRow.appendChild(procurementLink);
          planner.appendChild(linksRow);

          const ctaBtns = el('div', 'dm-pro-btn-row');
          let checkoutBtn = null;
          if (!activation.blockDuplicatePurchase) {
            checkoutBtn = el('button', 'host-menu-item is-primary', 'Buy Darkmatter Pro \u2192');
            checkoutBtn.type = 'button';
            checkoutBtn.setAttribute('data-pro-action', 'checkout');
            checkoutBtn.addEventListener('click', () => openProCheckout());
            ctaBtns.appendChild(checkoutBtn);
          }

          const enableBtn = el('button', 'host-menu-item', proState.activating ? 'Enabling Darkmatter Pro\u2026' : 'Enable Darkmatter Pro for this repo');
          enableBtn.type = 'button';
          enableBtn.setAttribute('data-pro-action', 'init-backend');
          enableBtn.addEventListener('click', () => activateProBackend());
          ctaBtns.appendChild(enableBtn);

          const billingBtn = el('button', 'host-menu-item', 'Manage Billing & Usage \u2197');
          billingBtn.type = 'button';
          billingBtn.setAttribute('data-pro-action', 'billing-portal');
          billingBtn.addEventListener('click', () => openProBillingPortal());
          ctaBtns.appendChild(billingBtn);
          planner.appendChild(ctaBtns);

          const runtimeErrRef = { node: null };
          const syncProPlannerLiveUI = () => {
            const currentRepo = String(proState.selectedRepo || proState.detectedRepo || '').trim();
            const currentEnrolled = isProTargetRepoEnrolled(currentRepo);
            const seatPlan = validateDarkmatterProSeatPlan({
              repository: currentRepo,
              seats: proState.contributors,
              observers: proState.observers,
              billing: proState.cadence,
              repos: proState.repos,
            });
            const est = calculateDarkmatterProEstimate({
              seats: proState.contributors,
              observers: proState.observers,
              billing: proState.cadence,
              repos: proState.repos,
            });
            valErr.hidden = seatPlan.valid;
            valErr.textContent = seatPlan.valid ? '' : seatPlan.error;

            estimateBox.hidden = !est.valid;
            if (est.valid) {
              estimateTotalEl.textContent = `Estimated subtotal: ${est.formattedSubtotal}`;
              estimateBreakdownEl.textContent = est.breakdownText;
              estimateSavingsEl.textContent = est.savingsText;
            } else {
              estimateTotalEl.textContent = '';
              estimateBreakdownEl.textContent = '';
              estimateSavingsEl.textContent = '';
            }

            if (checkoutBtn) {
              checkoutBtn.disabled = proState.airGapBlocked || !seatPlan.valid;
            }
            enableBtn.disabled = proState.airGapBlocked || proState.activating || !proState.authenticated || !currentEnrolled;
            const showBilling = Boolean(proState.authenticated && currentEnrolled);
            billingBtn.hidden = !showBilling;
            billingBtn.disabled = proState.airGapBlocked || proState.loading || !showBilling;

            const nextPillText = activation.activationComplete
              ? 'Darkmatter Pro · Active'
              : (activation.activationPending
                ? `Activation pending · ${activation.currentStageLabel}`
                : (proState.repoBackendIsCloud
                  ? 'Darkmatter Pro · Active'
                  : (proState.authenticated && currentEnrolled ? 'Entitled · Ready to enable' : 'Local SQLite')));
            const nextPillTone = (activation.activationComplete || proState.repoBackendIsCloud)
              ? 'is-pro'
              : ((activation.activationPending || (proState.authenticated && currentEnrolled)) ? 'is-ready' : 'is-local');
            statusPill.textContent = nextPillText;
            statusPill.className = `dm-pro-status-pill ${nextPillTone}`;
            if (runtimeErrRef.node) {
              runtimeErrRef.node.hidden = !proState.error;
              runtimeErrRef.node.textContent = proState.error || '';
            }
          };

          repoInput.addEventListener('input', () => {
            proState.selectedRepo = repoInput.value.trim();
            proState.error = '';
            persistDarkmatterProPurchaseIntent(proIntentStorage, proState);
            syncProPlannerLiveUI();
          });
          contribInput.addEventListener('input', () => {
            proState.contributors = Number(contribInput.value);
            persistDarkmatterProPurchaseIntent(proIntentStorage, proState);
            syncProPlannerLiveUI();
          });
          obsInput.addEventListener('input', () => {
            proState.observers = Number(obsInput.value);
            persistDarkmatterProPurchaseIntent(proIntentStorage, proState);
            syncProPlannerLiveUI();
          });
          reposInput.addEventListener('input', () => {
            proState.repos = Number(reposInput.value);
            persistDarkmatterProPurchaseIntent(proIntentStorage, proState);
            syncProPlannerLiveUI();
          });
          cadenceSelect.addEventListener('change', () => {
            proState.cadence = cadenceSelect.value === 'year' ? 'year' : 'month';
            persistDarkmatterProPurchaseIntent(proIntentStorage, proState);
            syncProPlannerLiveUI();
          });

          syncProPlannerLiveUI();
          team.appendChild(planner);

          if (proState.notice) {
            const noticeEl = el('div', 'host-menu-detail dm-pro-notice', proState.notice);
            noticeEl.setAttribute('data-pro-notice', 'true');
            team.appendChild(noticeEl);
          }
          const errEl = el('div', 'dm-pro-error', proState.error || '');
          errEl.setAttribute('role', 'alert');
          errEl.setAttribute('data-pro-error', 'runtime');
          errEl.hidden = !proState.error;
          runtimeErrRef.node = errEl;
          team.appendChild(errEl);
        }

        if (proState.repoBackendIsCloud && proState.notice) {
          const noticeEl = el('div', 'host-menu-detail dm-pro-notice', proState.notice);
          noticeEl.setAttribute('data-pro-notice', 'true');
          team.appendChild(noticeEl);
        }
        if (proState.repoBackendIsCloud && proState.error) {
          const errEl = el('div', 'dm-pro-error', proState.error);
          errEl.setAttribute('role', 'alert');
          errEl.setAttribute('data-pro-error', 'runtime');
          team.appendChild(errEl);
        }

        const boundary = el('p', 'dm-pro-boundary-note', 'Darkmatter Pro covers shared repository seats only, stays strictly separate from model/provider spend, and never enables metered model routing.');
        boundary.setAttribute('data-pro-boundary', 'true');
        team.appendChild(boundary);

        body.appendChild(team);
      }
    }

    content.appendChild(body);
    settingsModal.appendChild(content);
  }





  function renderSlicePopover() {
    if (!uiState.sliceOpen || !store.model) return;
    const model = store.model;
    const activePane = store.getActivePane();
    popoverSlice.replaceChildren();

    const head = el('div', 'pop-header');
    head.appendChild(el('span', 'pop-title', 'Views & Slices'));
    const close = el('button', 'pop-close', '×');
    close.type = 'button';
    close.addEventListener('click', () => {
      uiState.sliceOpen = false;
      syncOverlayVisibility();
    });
    head.appendChild(close);
    popoverSlice.appendChild(head);


    const shelf = el('div', 'pop-section');
    shelf.appendChild(el('div', 'pop-label', `Active Slices (${store.slices.length})`));
    for (const s of store.slices) {
      const row = el('div', `slice-item${s.id === activePane?.sliceId ? ' active' : ''}`);
      const top = el('div', 'item-top');
      const nameBtn = el('button', 'item-name', s.name);
      nameBtn.type = 'button';
      nameBtn.style.background = 'transparent';
      nameBtn.style.border = 'none';
      nameBtn.style.textAlign = 'left';
      nameBtn.addEventListener('click', () => {
        store.setPaneSlice(store.activePaneId, s.id);
        uiState.sliceOpen = false;
        syncOverlayVisibility();
      });
      top.appendChild(nameBtn);

      const rightBtns = el('div', 'pane-micro-group');
      if (s.is_hypothetical) {
        rightBtns.appendChild(el('span', 'insp-badge violet', 'Simulation'));
      }
      if (s.id !== 'slice_repo') {
        const del = el('button', 'ghost-btn danger', '×');
        del.type = 'button';
        del.title = 'Remove slice';
        del.addEventListener('click', (e) => {
          e.stopPropagation();
          store.removeSlice(s.id);
          renderSlicePopover();
        });
        rightBtns.appendChild(del);
      }
      top.appendChild(rightBtns);
      row.appendChild(top);

      const meta = el('div', 'item-meta mono');
      const mParts = [`${s.componentIds.length} modules`, `${s.edgeKeys.length} links`];
      if (s.sccCount > 0) mParts.push(`${s.sccCount} cycles`);
      if (s.sdpCount > 0) mParts.push(`${s.sdpCount} fragile`);
      meta.appendChild(el('span', '', mParts.join(' · ')));
      row.appendChild(meta);
      shelf.appendChild(row);
    }
    popoverSlice.appendChild(shelf);


    const smartSec = el('div', 'pop-section');
    smartSec.appendChild(el('div', 'pop-label', 'Quick Filters'));
    const grid = el('div', 'smart-grid');

    const smartDefs = [
      {
        label: `Dependency Cycles (${model.sccs.length})`,
        run: () => store.addSlice(SliceEngine.createSccSlice(model), { openInActivePane: true }),
      },
      {
        label: `Fragile Dependencies (${model.sdpViolations.length})`,
        run: () => store.addSlice(SliceEngine.createSdpSlice(model), { openInActivePane: true }),
      },
      {
        label: `Governed Modules (${model.components.filter((c) => c.isGoverned).length})`,
        run: () => store.addSlice(SliceEngine.createGovernanceSlice(model), { openInActivePane: true }),
      },
      ...(model.epochs.length > 0 ? [{
        label: 'First Epoch Changes',
        run: async () => {
          const ep = model.epochs[0];
          if (!ep) return;
          const det = await store.setPaneEpoch(store.activePaneId, ep.epoch_id);
          const s = SliceEngine.createEpochTransformedSlice(model, det);
          store.addSlice(s, { openInActivePane: true });
        },
      }] : []),
    ];
    for (const def of smartDefs) {
      const b = el('button', 'smart-chip', def.label);
      b.type = 'button';
      b.addEventListener('click', async () => {
        await def.run();
        renderSlicePopover();
      });
      grid.appendChild(b);
    }
    smartSec.appendChild(grid);
    popoverSlice.appendChild(smartSec);


    const algSec = el('details', 'insp-details');
    algSec.appendChild(el('summary', 'insp-details-summary', 'Combine Slices'));
    const box = el('div', 'algebra-box');

    const operands = [
      ...store.slices,
      ...(!store.slices.some((s) => s.id === 'slice_scc_closure') ? [SliceEngine.createSccSlice(model)] : []),
      ...(!store.slices.some((s) => s.id === 'slice_sdp_frontier') ? [SliceEngine.createSdpSlice(model)] : []),
      ...(!store.slices.some((s) => s.id === 'slice_governance_scope') ? [SliceEngine.createGovernanceSlice(model)] : []),
    ];

    if (!operands.some((o) => o.id === uiState.algebraA)) uiState.algebraA = operands[0]?.id || 'slice_repo';
    if (!operands.some((o) => o.id === uiState.algebraB)) uiState.algebraB = operands[1]?.id || operands[0]?.id || 'slice_repo';

    const row = el('div', 'algebra-row');
    const selA = el('select', 'glass-select');
    selA.setAttribute('aria-label', 'Left slice operand');
    for (const o of operands) {
      const opt = el('option', '', `${o.name} (${o.componentIds.length})`);
      opt.value = o.id;
      opt.selected = o.id === uiState.algebraA;
      selA.appendChild(opt);
    }
    selA.addEventListener('change', () => { uiState.algebraA = selA.value; });

    const selOp = el('select', 'glass-select');
    selOp.setAttribute('aria-label', 'Set operator');
    for (const [val, txt] of [
      ['union', '∪ Union'],
      ['intersect', '∩ Intersect'],
      ['subtract', '\\ Subtract'],
    ]) {
      const opt = el('option', '', txt);
      opt.value = val;
      opt.selected = val === uiState.algebraOp;
      selOp.appendChild(opt);
    }
    selOp.addEventListener('change', () => { uiState.algebraOp = selOp.value; });

    const selB = el('select', 'glass-select');
    selB.setAttribute('aria-label', 'Right slice operand');
    for (const o of operands) {
      const opt = el('option', '', `${o.name} (${o.componentIds.length})`);
      opt.value = o.id;
      opt.selected = o.id === uiState.algebraB;
      selB.appendChild(opt);
    }
    selB.addEventListener('change', () => { uiState.algebraB = selB.value; });

    row.appendChild(selA);
    row.appendChild(selOp);
    row.appendChild(selB);
    box.appendChild(row);

    const actions = el('div', 'inv-actions');
    const composeBtn = el('button', 'primary-btn', 'Create Slice');
    composeBtn.type = 'button';
    composeBtn.addEventListener('click', () => {
      const a = operands.find((o) => o.id === selA.value);
      const b = operands.find((o) => o.id === selB.value);
      if (!a || !b) return;
      const composed = SliceEngine.composeSlices(model, selOp.value, a, b);
      store.addSlice(composed, { openInActivePane: true });
      uiState.sliceOpen = false;
      syncOverlayVisibility();
    });
    actions.appendChild(composeBtn);

    const reintBtn = el('button', 'ghost-btn', 'Full Repo');
    reintBtn.type = 'button';
    reintBtn.addEventListener('click', () => {
      store.reintegrate('mesh');
      uiState.sliceOpen = false;
      syncOverlayVisibility();
    });
    actions.appendChild(reintBtn);
    box.appendChild(actions);

    algSec.appendChild(box);
    popoverSlice.appendChild(algSec);
  }





  function renderInvestigationsPopover() {
    if (!uiState.investigationsOpen) return;
    const previousInput = popoverInvestigations.querySelector('.inv-save-row input');
    const restoreFocus = previousInput && doc.activeElement === previousInput;
    const selection = restoreFocus ? [previousInput.selectionStart, previousInput.selectionEnd] : null;
    popoverInvestigations.replaceChildren();

    const head = el('div', 'pop-header');
    head.appendChild(el('span', 'pop-title', 'Saved Views'));
    const close = el('button', 'pop-close', '×');
    close.type = 'button';
    close.addEventListener('click', () => {
      uiState.investigationsOpen = false;
      syncOverlayVisibility();
    });
    head.appendChild(close);
    popoverInvestigations.appendChild(head);

    const saveSec = el('div', 'pop-section');
    saveSec.appendChild(el('div', 'pop-label', 'Save Current View'));
    const saveRow = el('div', 'inv-save-row');
    const input = el('input', 'glass-input');
    input.type = 'text';
    input.value = uiState.investigationDraft;
    input.disabled = uiState.savingInvestigation;
    input.setAttribute('aria-label', 'View name');
    input.placeholder = `${store.repoKey} · ${store.getActiveSlice()?.name || 'Snapshot'}`;
    input.addEventListener('input', () => { uiState.investigationDraft = input.value; });
    const saveBtn = el('button', 'primary-btn', 'Save');
    saveBtn.type = 'button';
    saveBtn.disabled = uiState.savingInvestigation;
    const performSave = async () => {
      if (uiState.savingInvestigation) return;
      uiState.savingInvestigation = true;
      saveBtn.disabled = true;
      input.disabled = true;
      uiState.investigationError = '';
      try {
        const cameraByPane = Object.fromEntries([...mountedPanes].map(([paneId, entry]) =>
          [paneId, entry.controller?.getCameraPose?.()]));
        await store.saveInvestigation(uiState.investigationDraft, cameraByPane);
        uiState.investigationDraft = '';
      } catch (err) {
        uiState.investigationError = err.message;
      } finally {
        uiState.savingInvestigation = false;
        renderInvestigationsPopover();
      }
    };
    saveBtn.addEventListener('click', performSave);
    input.addEventListener('keydown', (ev) => {
      if (ev.key === 'Enter') {
        ev.preventDefault();
        performSave();
      }
    });
    saveRow.appendChild(input);
    saveRow.appendChild(saveBtn);
    saveSec.appendChild(saveRow);
    if (store.getCapabilityDisclosure?.()?.investigations?.mode === 'disabled') {
      saveSec.appendChild(el('p', 'insp-prose dim', 'Session-only in preview mode (clears on reload).'));
    }
    popoverInvestigations.appendChild(saveSec);
    if (uiState.investigationError) {
      const notice = el('p', 'insp-prose', uiState.investigationError);
      notice.setAttribute('role', 'alert');
      popoverInvestigations.appendChild(notice);
    }

    const listSec = el('div', 'pop-section');
    listSec.appendChild(el('div', 'pop-label', `Saved (${store.savedInvestigations.length})`));
    if (store.savedInvestigations.length === 0) {
      listSec.appendChild(el('div', 'insp-prose', 'No saved views yet. Save your active panes, slices, and camera above.'));
    } else {
      for (const inv of store.savedInvestigations) {
        const card = el('div', 'inv-item');
        const top = el('div', 'item-top');
        top.appendChild(el('span', 'item-name', inv.name));
        top.appendChild(el('span', 'crumb-rev mono', `${inv.repo_key} @ ${inv.head_short || 'HEAD'}`));
        card.appendChild(top);
        const meta = el('div', 'item-meta mono');
        const pCnt = Array.isArray(inv.state?.panes) ? inv.state.panes.length : 1;
        const sCnt = Array.isArray(inv.state?.slices) ? inv.state.slices.length : 1;
        meta.appendChild(el('span', '', `${pCnt} ${pCnt === 1 ? 'pane' : 'panes'} · ${sCnt} ${sCnt === 1 ? 'slice' : 'slices'} · ${(inv.saved_at || '').slice(0, 16).replace('T', ' ')}`));
        card.appendChild(meta);

        const act = el('div', 'inv-actions');
        const restoreBtn = el('button', 'primary-btn', 'Restore');
        restoreBtn.type = 'button';
        restoreBtn.addEventListener('click', async () => {
          uiState.investigationError = '';
          try {
            await store.restoreInvestigation(inv.id);
            uiState.investigationsOpen = false;
            syncOverlayVisibility();
          } catch (err) {
            uiState.investigationError = err.message;
            renderInvestigationsPopover();
          }
        });
        const delBtn = el('button', 'ghost-btn danger', 'Delete');
        delBtn.type = 'button';
        delBtn.addEventListener('click', async () => {
          await store.deleteInvestigation(inv.id);
          renderInvestigationsPopover();
        });
        act.appendChild(restoreBtn);
        act.appendChild(delBtn);
        card.appendChild(act);
        listSec.appendChild(card);
      }
    }
    popoverInvestigations.appendChild(listSec);
    if (selection && !input.disabled) {
      input.focus({ preventScroll: true });
      input.setSelectionRange(...selection);
    }
  }





  function renderTreeDrawer() {
    if (!uiState.treeOpen) return;
    if (!drawerTree.children.length) {
      const head = el('div', 'pop-header');
      head.appendChild(el('span', 'pop-title', 'Architecture Outline'));
      const close = el('button', 'pop-close', '×');
      close.type = 'button';
      close.setAttribute('aria-label', 'Close outline');
      close.addEventListener('click', () => openTree(false));
      head.appendChild(close);
      const search = el('input', 'glass-input');
      search.type = 'search';
      search.id = 'primitive-tree-search';
      search.placeholder = 'Filter modules or links...';
      search.setAttribute('aria-label', 'Filter modules or links');
      search.addEventListener('input', () => {
        uiState.treeQuery = search.value;
        uiState.treePages.clear();
        drawerTree.querySelector('.tree-scroll').scrollTop = 0;
        renderTreeDrawer();
      });
      const status = el('div', 'tree-match-status insp-prose');
      status.setAttribute('role', 'status');
      drawerTree.append(head, el('div', 'audit-pill hidden'), search, status, el('div', 'tree-scroll'));
    }

    const audit = store.registry.runConformanceAudit();
    const pill = drawerTree.querySelector('.audit-pill');
    const hasRealAuditIssues = audit.unaddressable_primitives > 0 || audit.unsupported_attributions > 0 || audit.schema_violations > 0;
    const showAudit = Boolean(exposeDiagnostics || (audit.total_primitives > 0 && !audit.passed) || hasRealAuditIssues);
    pill.className = `audit-pill ${audit.passed ? 'pass' : 'fail'} mono${showAudit ? '' : ' hidden'}`;
    if (showAudit) {
      pill.replaceChildren(
        el('span', '',
          `${audit.passed ? 'Audit OK' : 'Audit issue'} · ${audit.unaddressable_primitives} unaddressable · ${audit.unsupported_attributions} unsupported`),
        el('span', '', `${audit.total_primitives}`),
      );
    } else {
      pill.replaceChildren();
    }
    const tree = drawerTree.querySelector('.tree-scroll');
    const search = drawerTree.querySelector('#primitive-tree-search');
    const status = drawerTree.querySelector('.tree-match-status');
    const focused = tree.contains(doc.activeElement) ? doc.activeElement : null;
    const savedScroll = tree.scrollTop;
    if (search.value !== uiState.treeQuery) search.value = uiState.treeQuery;

    const reprTitle = (repr) => REPRESENTATIONS.find((r) => r.id === repr)?.shortLabel || repr;
    const formatTreeKind = (k) => ({
      component_node: 'Module',
      formation_domain: 'Subsystem',
      dependency_edge: 'Dependency',
      dependency_bundle: 'Links',
      scc_cycle: 'Cycle',
      sdp_violation: 'Fragile',
      matrix_cell: 'Link',
      epoch_stratum: 'Epoch',
      contribution_record: 'Commit',
      architectural_delta: 'Change',
      scalar_field_locus: 'Metric',
      governance_binding: 'Custody',
      verification_channel: 'Check',
      hypothetical_cut: 'Simulation',
      genesis_anchor: 'Origin',
      file_record: 'File',
      symbol_record: 'Symbol',
    })[k] || String(k || '').replace(/_/g, ' ');

    const byPane = new Map();
    const multiPane = store.panes.length > 1;
    for (const rec of workspaceTreeRecords(store)) {
      if (rec.epistemic_class === 'provider_not_configured') continue;
      const paneNum = String(rec.pane_id || '').replace(/^pane_/, '');
      const key = multiPane ? `Pane ${paneNum} · ${reprTitle(rec.representation)}` : reprTitle(rec.representation);
      if (!byPane.has(key)) byPane.set(key, []);
      byPane.get(key).push(rec);
    }
    const groups = [];
    let matchCount = 0;
    let replacement = null;
    for (const [label, records] of byPane) {
      const view = workspaceTreePage(records, uiState.treeQuery, uiState.treePages.get(label) ?? 0);
      matchCount += view.matchCount;
      if (!view.matchCount) continue;
      uiState.treePages.set(label, view.index);
      const group = el('section', 'tree-group');
      group.appendChild(el('h3', 'tree-group-head mono', label));

      if (view.pageCount > 1) {
        const pager = el('div', 'tree-pagination');
        pager.setAttribute('role', 'group');
        pager.setAttribute('aria-label', `Pages for ${label}`);
        const prev = el('button', 'ghost-btn', 'Previous');
        const next = el('button', 'ghost-btn', 'Next');
        for (const [button, step] of [[prev, -1], [next, 1]]) {
          button.type = 'button';
          button.disabled = view.index + step < 0 || view.index + step >= view.pageCount;
          button.dataset.treePage = String(step);
          button.dataset.treeGroup = label;
          button.addEventListener('click', () => {
            uiState.treePages.set(label, view.index + step);
            renderTreeDrawer();
          });
        }
        if (focused?.dataset.treeGroup === label) {
          const same = focused.dataset.treePage === '-1' ? prev : next;
          replacement = same.disabled ? (same === prev ? next : prev) : same;
        }
        const range = el('span', 'dim mono', `${view.offset + 1}–${view.offset + view.records.length} of ${view.matchCount}`);
        range.setAttribute('aria-live', 'polite');
        pager.append(prev, range, next);
        group.appendChild(pager);
      }

      const rows = el('div', 'tree-group');
      rows.setAttribute('role', 'tree');
      rows.setAttribute('aria-label', label);
      rows.addEventListener('keydown', (event) => {
        const items = [...rows.children];
        const current = items.indexOf(doc.activeElement);
        if (current < 0) return;
        const positions = {
          ArrowUp: Math.max(0, current - 1),
          ArrowDown: Math.min(items.length - 1, current + 1),
          Home: 0,
          End: items.length - 1,
        };
        if (!Object.hasOwn(positions, event.key)) return;
        event.preventDefault();
        items[positions[event.key]].focus();
      });
      for (const rec of view.records) {
        const btn = el('button', 'tree-node-btn');
        btn.type = 'button';
        btn.setAttribute('role', 'treeitem');
        btn.dataset.primitiveId = rec.primitive_id;
        if (rec.primitive_id === focused?.dataset.primitiveId) replacement = btn;
        btn.setAttribute('aria-selected', String(store.selectedRecord?.primitive_id === rec.primitive_id));
        btn.appendChild(el('span', 'mono', rec.title));
        btn.appendChild(el('span', 'tree-node-kind', formatTreeKind(rec.primitive_kind)));
        btn.addEventListener('click', () => {
          store.setActivePane(rec.pane_id);
          store.selectRecord(rec);
          const ctrl = mountedPanes.get(rec.pane_id)?.controller;
          if (ctrl?.focusComponent) ctrl.focusComponent(rec);

          openTree(false);
        });
        rows.appendChild(btn);
      }
      group.appendChild(rows);
      groups.push(group);
    }
    const message = !matchCount ? (uiState.treeQuery.trim()
      ? 'No matching records in the displayed panes.'
      : 'No inspectable records in the displayed panes.') : uiState.treeQuery.trim() ? `${matchCount} matching records` : '';
    if (status.textContent !== message) status.textContent = message;
    tree.replaceChildren(...groups);
    tree.scrollTop = savedScroll;
    if (focused) (replacement || search).focus({ preventScroll: true });
  }





  function handleCitationClick(ref) {
    const s = String(ref || '').trim();
    if (!s || !store.model) return;
    const idx = s.indexOf(':');
    if (idx <= 0) return;
    const prefix = s.slice(0, idx).toLowerCase();
    const val = s.slice(idx + 1);

    if (prefix === 'component') {
      store.selectSubject('component_node', val, store.activePaneId);
    } else if (prefix === 'edge') {
      store.selectSubject('dependency_edge', val, store.activePaneId);
    } else if (prefix === 'formation') {
      store.selectSubject('formation_domain', val, store.activePaneId);
    } else if (prefix === 'epoch') {
      store.setPaneEpoch(store.activePaneId, val);
      store.selectSubject('epoch_stratum', val, store.activePaneId);
    } else if (prefix === 'slice') {
      if (store.slices.some((sl) => sl.id === val)) {
        store.setPaneSlice(store.activePaneId, val);
      }
    } else if (prefix === 'file') {
      store.setPaneRepresentation(store.activePaneId, 'source');
      const entry = mountedPanes.get(store.activePaneId);
      entry?.controller?.openFileLine?.(val, 1);
    } else if (prefix === 'commit') {
      store.setPaneRepresentation(store.activePaneId, 'source');
      requestAnimationFrame(() => {
        mountedPanes.get(store.activePaneId)?.controller?.openDiff?.(val, val);
      });
    } else if (prefix === 'channel' || prefix === 'task' || prefix === 'spec') {
      store.setPaneRepresentation(store.activePaneId, 'governance');
    }
  }

  function isNavigableCitation(ref) {
    const s = String(ref || '').trim();
    const idx = s.indexOf(':');
    if (idx <= 0) return false;
    const prefix = s.slice(0, idx).toLowerCase();
    return ['component', 'edge', 'formation', 'epoch', 'slice', 'file', 'commit', 'channel', 'task', 'spec'].includes(prefix);
  }

  function renderInspector() {
    const rec = store.selectedRecord;
    const open = Boolean(rec && store.model);
    const wasOpen = stageGrid.classList.contains('inspector-open');
    stageGrid.classList.toggle('inspector-open', open);
    appRoot.dataset.inspectorOpen = open ? 'true' : 'false';
    if (wasOpen !== open) {
      requestAnimationFrame(() => {
        for (const entry of mountedPanes.values()) entry?.controller?.resize?.();
      });
    }
    if (!open) {
      if (inspectorRevealCtrl) {
        inspectorRevealCtrl.destroy();
        inspectorRevealCtrl = null;
      }
      inspectorPanel.classList.add('hidden');
      inspectorPanel.replaceChildren();
      return;
    }
    inspectorPanel.classList.remove('hidden');
    if (!wasOpen) {
      if (inspectorRevealCtrl) inspectorRevealCtrl.destroy();
      inspectorRevealCtrl = triggerSpringReveal(inspectorPanel, { win, fromY: 12, fromScale: 0.992 });
    }
    inspectorPanel.replaceChildren();
    const model = store.model;

    const formatKindLabel = (k) => ({
      component_node: 'Module',
      formation_domain: 'Subsystem',
      dependency_edge: 'Dependency',
      dependency_bundle: 'Link Group',
      scc_cycle: 'Cycle',
      sdp_violation: 'Fragile Link',
      matrix_cell: 'Dependency',
      epoch_stratum: 'Epoch',
      contribution_record: 'Commit',
      architectural_delta: 'Change',
      scalar_field_locus: 'Metric',
      governance_binding: 'Custody',
      verification_channel: 'Verification',
      hypothetical_cut: 'Simulation',
      genesis_anchor: 'Origin',
      file_record: 'File',
      symbol_record: 'Symbol',
      governance_plan: 'Plan',
      governance_claim: 'Claim',
      governance_decision: 'Decision',
      governance_lease: 'Lease & Custody',
      governance_worktree: 'Uncommitted Worktree',
      sdlc_iac: 'Infrastructure',
      sdlc_ci: 'CI Receipt',
      sdlc_runtime: 'Runtime Deployment',
      sdlc_alert: 'SDLC Signal',
      sdlc_drift_ring: 'Deployment Drift',
      delivery_arc_node: 'Delivery Stage',
    })[k] || String(k || 'Item').replace(/_/g, ' ');

    const formatStatusLabel = (s) => ({
      verified_current: 'Verified',
      observed_unproven: 'Observed',
      unlinked_observed: 'Unlinked',
      computed_structural_representation: 'Computed',
      hypothetical_structural_perturbation_copy: 'Simulation',
      pre_window_baseline: 'Baseline',
      absent_at_epoch: 'Not yet created',
      historical_anchor_boundary: 'Origin',
      governance_binding_overlay: 'Custody',
      provider_not_configured: 'Not configured',
      observed: 'Active',
      proven_stale: 'Stale Proof',
      contradictory: 'Contradictory',
      external_observation: 'External Observation',
      working_tree_uncommitted: 'Uncommitted',
      stale_behind_head: 'Inapplicable to selection',
      sha_unavailable: 'SHA Unavailable',
    })[s] || String(s || '').replace(/_/g, ' ');


    const topRow = el('div', 'pop-header');
    const badges = el('div', 'insp-badges');
    const kindBadge = el('span', 'insp-badge accent', formatKindLabel(rec.primitive_kind));
    kindBadge.setAttribute('data-primitive-kind', String(rec.primitive_kind || ''));
    badges.appendChild(kindBadge);
    const epCls = rec.epistemic_class === 'hypothetical_structural_perturbation_copy'
      ? 'violet'
      : rec.primitive_kind === 'scc_cycle'
        ? 'danger'
        : '';
    const statusBadge = el('span', `insp-badge ${epCls}`, formatStatusLabel(rec.epistemic_class));
    statusBadge.setAttribute('data-epistemic-class', String(rec.epistemic_class || ''));
    badges.appendChild(statusBadge);
    topRow.appendChild(badges);

    const closeBtn = el('button', 'pop-close', '×');
    closeBtn.type = 'button';
    closeBtn.title = 'Close Inspector (Esc)';
    closeBtn.addEventListener('click', () => store.selectRecord(null));
    topRow.appendChild(closeBtn);
    inspectorPanel.appendChild(topRow);

    const titleWrap = el('div');
    titleWrap.appendChild(el('h2', 'insp-title', rec.title));
    if (rec.subtitle) titleWrap.appendChild(el('div', 'insp-sub', rec.subtitle));
    inspectorPanel.appendChild(titleWrap);


    const hasCustodyClock = Boolean(
      rec.revision_clock?.governance_rev ||
      rec.primitive_kind === 'governance_binding' ||
      rec.primitive_kind === 'verification_channel' ||
      rec.primitive_kind === 'governance_plan' ||
      rec.primitive_kind === 'governance_claim' ||
      rec.primitive_kind === 'governance_decision' ||
      rec.primitive_kind === 'governance_lease' ||
      rec.primitive_kind === 'delivery_arc_node',
    );
    const clocks = el('div', hasCustodyClock ? 'clock-grid' : 'clock-grid is-single');
    const srcBox = el('div', 'clock-box dl-affective');
    srcBox.appendChild(el('span', 'clock-label', 'Revision'));
    const fullSourceRev = String(rec.revision_clock?.source_rev || model.headSha || model.headShort || '').trim();
    const shortSourceRev = String(rec.revision_clock?.source_rev || model.headShort).slice(0, 10);
    if (fullSourceRev) {
      srcBox.appendChild(createMachinedCopyBar({
        doc,
        win,
        text: fullSourceRev,
        displayText: shortSourceRev,
        kind: 'sha',
        compact: true,
        codeClass: 'clock-val',
        ariaLabel: `Copy revision SHA ${fullSourceRev}`,
      }));
    } else {
      srcBox.appendChild(el('span', 'clock-val mono', shortSourceRev));
    }
    srcBox.appendChild(el('span', 'clock-val mono', (rec.revision_clock?.source_clock || '').slice(0, 10) || 'current'));
    clocks.appendChild(srcBox);
    if (hasCustodyClock) {
      const govBox = el('div', 'clock-box dl-affective');
      govBox.appendChild(el('span', 'clock-label', 'Custody'));
      const fullGovRev = rec.revision_clock?.governance_rev ? String(rec.revision_clock.governance_rev) : '';
      if (fullGovRev) {
        govBox.appendChild(createMachinedCopyBar({
          doc,
          win,
          text: fullGovRev,
          displayText: fullGovRev.slice(0, 10),
          kind: 'sha',
          compact: true,
          codeClass: 'clock-val',
          ariaLabel: `Copy custody revision ${fullGovRev}`,
        }));
      } else {
        govBox.appendChild(el('span', 'clock-val mono', 'Not linked'));
      }
      govBox.appendChild(el('span', 'clock-val mono', rec.revision_clock?.governance_clock ? rec.revision_clock.governance_clock.slice(0, 10) : 'No receipt'));
      clocks.appendChild(govBox);
    }
    inspectorPanel.appendChild(clocks);
    const inspCopyPath = rec.metadata?.worktreePath || rec.metadata?.worktree_path || rec.metadata?.branch || rec.metadata?.filePath || rec.metadata?.path || '';
    if (inspCopyPath) {
      inspectorPanel.appendChild(createMachinedCopyBar({
        doc,
        win,
        text: String(inspCopyPath),
        kind: 'path',
        compact: true,
        label: rec.metadata?.branch && inspCopyPath === rec.metadata.branch ? 'BRANCH' : 'PATH',
        ariaLabel: `Copy path ${inspCopyPath}`,
      }));
    }


    const actionsWrap = el('div', 'insp-actions');
    const addAction = (label, cls, onClick) => {
      const b = el('button', `insp-action-btn ${cls}`, label);
      b.type = 'button';
      b.addEventListener('click', onClick);
      actionsWrap.appendChild(b);
      return b;
    };

    const camera = mountedPanes.get(store.activePaneId)?.controller;
    if (camera?.hasComponentFocus?.() || camera?.canFocusComponent?.(rec)) {
      const focusLabel = 'Focus camera';
      const returnLabel = 'Return to previous view';
      const action = addAction(camera.hasComponentFocus() ? returnLabel : focusLabel, 'camera-focus-action', () => {
        if (camera.hasComponentFocus()) {
          camera.returnFromComponentFocus();
          if (!camera.canFocusComponent(rec)) {
            renderInspector();
            inspectorPanel.querySelector('.pop-close')?.focus({ preventScroll: true });
          } else {
            action.textContent = focusLabel;
          }
        } else if (camera.focusComponent(rec)) {
          action.textContent = returnLabel;
        }
      });
    }

    const kind = rec.primitive_kind;
    const meta = rec.metadata || {};
    const subjectPane = store.getPane(rec.pane_id);
    const historical = Boolean(subjectPane?.epochId);
    const hypothetical = Boolean(subjectPane && store.getSlice(subjectPane.sliceId)?.is_hypothetical);

    if (kind === 'component_node' || kind === 'scalar_field_locus') {
      const sid = meta.shortId || meta.componentId;
      const activeRepr = subjectPane?.representation || store.getActivePane()?.representation || 'mesh';
      if (sid && historical && activeRepr !== 'matrix') {
        addAction('Open in Matrix', '', () => {
          store.setActivePane(subjectPane.paneId);
          store.setPaneRepresentation(subjectPane.paneId, 'matrix');
          store.selectSubject('component_node', sid, subjectPane.paneId);
        });
      }
      if (sid && !historical) {
        addAction('Focus Neighbors', 'primary', () => {
          const sl = SliceEngine.createNeighborhoodSlice(model, sid, 1, 'both');
          store.addSlice(sl, { openInActivePane: true, representation: 'mesh' });
        });
        if (activeRepr !== 'matrix') {
          addAction('Open in Matrix', '', () => {
            store.splitCompare({ sliceId: store.getActiveSlice()?.id || 'slice_repo', representation: 'matrix' });
          });
        }
      }
      if (sid && !hypothetical && activeRepr !== 'source') {
        const sourceStatus = el('p', 'dim');
        sourceStatus.setAttribute('role', 'status');
        sourceStatus.hidden = true;
        addAction('View Source', '', () => {
          const result = store.openSourceVisit(rec);
          if (result.error) {
            sourceStatus.textContent = result.error;
            sourceStatus.hidden = false;
          } else if (!result.visit) {
            mountedPanes.get(result.paneId)?.controller?.openComponent?.(result.componentId);
          }
        });
        actionsWrap.appendChild(sourceStatus);
      }
    } else if (kind === 'formation_domain' && meta.communityId) {
      addAction('Focus Group', 'primary', () => {
        const sl = SliceEngine.createCommunitySlice(model, meta.communityId);
        store.addSlice(sl, { openInActivePane: true, representation: 'mesh' });
      });
      addAction('Compare in Matrix', '', () => {
        const sl = SliceEngine.createCommunitySlice(model, meta.communityId);
        store.addSlice(sl, { openInActivePane: true, representation: 'mesh' });
        store.splitCompare({ sliceId: sl.id, representation: 'matrix' });
      });
    } else if (
      (kind === 'dependency_edge' || kind === 'scc_cycle' || kind === 'sdp_violation' || kind === 'matrix_cell') &&
      !hypothetical &&
      meta.from &&
      meta.to
    ) {
      const experimentStatus = el('p', 'dim', '');
      experimentStatus.setAttribute('role', 'status');
      experimentStatus.hidden = true;
      addAction('Simulate Import Removal', 'violet', async () => {
        experimentStatus.hidden = true;
        try {
          await store.runCounterfactual(rec.pane_id || store.activePaneId,
            [{ from: meta.from, to: meta.to, edgeKey: meta.edgeKey }], {
              expectedRevision: rec.revision_clock?.source_rev,
              openInComparePane: true,
            });
        } catch (err) {
          experimentStatus.textContent = err?.message || 'Unable to run simulation.';
          experimentStatus.hidden = false;
        }
      });
      actionsWrap.appendChild(experimentStatus);
      if (!historical) addAction('Focus Endpoints', 'primary', () => {
        const slA = SliceEngine.createNeighborhoodSlice(model, meta.from, 1, 'both');
        const slB = SliceEngine.createNeighborhoodSlice(model, meta.to, 1, 'both');
        const u = SliceEngine.composeSlices(model, 'union', slA, slB, `${meta.from} + ${meta.to}`);
        store.addSlice(u, { openInActivePane: true, representation: 'mesh' });
      });
    } else if ((kind === 'epoch_stratum' || kind === 'architectural_delta') && meta.epochId) {
      addAction('View in Mesh', 'primary', async () => {
        await store.setPaneEpoch('pane_1', meta.epochId);
        store.setPaneRepresentation('pane_1', 'mesh');
      });
      addAction('Changed Modules', '', async () => {
        const det = await store.setPaneEpoch(store.activePaneId, meta.epochId);
        if (det) {
          const sl = SliceEngine.createEpochTransformedSlice(model, det);
          store.addSlice(sl, { openInActivePane: true });
        }
      });
      addAction('Return to HEAD', '', () => {
        store.setPaneEpoch(store.activePaneId, null);
      });
    } else if ((kind === 'file_record' || kind === 'symbol_record') && meta.filePath) {
      addAction('Open Source', 'primary', () => {
        const paneId = rec.pane_id;
        const basis = store.getPaneSourceBasis(paneId);
        if (!basis || rec.revision_clock?.source_rev !== basis.revision) return;
        store.setActivePane(paneId);
        store.setPaneRepresentation(paneId, 'source');
        mountedPanes.get(paneId)?.controller?.openFileLine?.(meta.filePath, meta.line || 1);
      });
    } else if (kind === 'contribution_record' && meta.sha) {
      addAction('View Diff', 'primary', () => {
        store.setPaneRepresentation(store.activePaneId, 'source');
        requestAnimationFrame(() => {
          mountedPanes.get(store.activePaneId)?.controller?.openDiff?.(meta.sha, rec.title);
        });
      });
    } else if (kind === 'hypothetical_cut' && meta.sliceId) {
      addAction('Discard Simulation', 'violet', () => {
        store.discardCounterfactual(meta.sliceId);
      });
    } else if (kind === 'sdlc_iac' && meta.filePath) {
      addAction('Jump to IaC Source', 'primary', () => {
        const paneId = store.activePaneId;
        store.setPaneRepresentation(paneId, 'source');
        requestAnimationFrame(() => {
          mountedPanes.get(paneId)?.controller?.openFileLine?.(meta.filePath, Number(meta.line || 1));
        });
      });
    } else if (kind === 'sdlc_drift_ring' && meta.epochId) {
      addAction('Inspect Epoch', 'primary', () => {
        store.setPaneEpoch(store.activePaneId, meta.epochId);
        store.setPaneRepresentation(store.activePaneId, 'spacetime');
      });
    } else if (kind === 'delivery_arc_node') {
      addAction('Extensions & Delivery', 'primary', () => {
        openExtensionsDrawer(true);
      });
    }

    const question = uiState.amnionCitationVisit;
    if (question?.citationPrimitive === rec.primitive_id) {
      addAction('Back to question', '', () => {
        const context = question.entry.reply.observedContext;
        if (!followHistoricalAmnionCitation(store, context, context.subjectRef)) return;
        uiState.amnionCitationVisit = null;
        uiState.lastAmnionReply = question.entry;
        openAmnion(true, question.entry.input);
      });
    }
    addAction('Ask Amnion', '', () => {
      openAmnion(true, historical ? 'What is this?' : `Explain ${rec.title}`);
    });
    inspectorPanel.appendChild(actionsWrap);


    const compSid = (kind === 'component_node' || kind === 'scalar_field_locus')
      ? (meta.shortId || meta.componentId)
      : null;
    const compObj = compSid ? model.compById.get(compSid) : null;
    if (compObj && !historical) {
      const kpiGrid = el('div', 'insp-kpi-grid');
      const instVal = compObj.instability === null || compObj.instability === undefined ? null : Number(compObj.instability);
      const cbVal = Number(compObj.cb_dir || 0);
      const kpis = [
        ['Fan-in', String(compObj.ca ?? compObj.inDegree ?? 0), 'Incoming callers'],
        ['Fan-out', String(compObj.ce ?? compObj.outDegree ?? 0), 'Outgoing links'],
        ['Instability', instVal === null ? 'n/a' : instVal.toFixed(2), instVal !== null && instVal >= 0.75 ? 'Volatile' : instVal !== null && instVal <= 0.25 ? 'Stable core' : 'Balanced'],
        ['Centrality', cbVal.toFixed(2), compObj.inScc ? 'In cycle' : 'Acyclic'],
      ];
      for (const [kLabel, kVal, kSub] of kpis) {
        const tile = el('div', 'insp-kpi-tile');
        tile.appendChild(el('span', 'insp-kpi-label', kLabel));
        const valEl = el('span', `insp-kpi-val mono${kLabel === 'Centrality' && compObj.inScc ? ' is-danger' : ''}`, kVal);
        tile.appendChild(valEl);
        tile.appendChild(el('span', 'insp-kpi-sub', kSub));
        kpiGrid.appendChild(tile);
      }
      inspectorPanel.appendChild(kpiGrid);

      if (instVal !== null) {
        const meterWrap = el('div', 'insp-instability-wrap');
        const meterHead = el('div', 'insp-instability-head');
        meterHead.appendChild(el('span', 'pop-label', 'Stability Index'));
        meterHead.appendChild(el('span', 'mono dim', `${Math.round(instVal * 100)}%`));
        meterWrap.appendChild(meterHead);
        const track = el('div', 'insp-instability-track');
        const fill = el('div', `insp-instability-fill${compObj.inScc ? ' is-danger' : instVal >= 0.75 ? ' is-warn' : ''}`);
        fill.style.width = `${Math.max(4, Math.min(100, Math.round(instVal * 100)))}%`;
        track.appendChild(fill);
        meterWrap.appendChild(track);
        inspectorPanel.appendChild(meterWrap);
      }

      const renderNeighborChips = (heading, list, dirCls) => {
        if (!Array.isArray(list) || list.length === 0) return;
        const sec = el('div', 'insp-section');
        sec.appendChild(el('div', 'pop-label', `${heading} (${list.length})`));
        const wrap = el('div', 'insp-neighbor-chips');
        for (const nbId of list.slice(0, 10)) {
          const nbComp = model.compById.get(nbId);
          const isCyclePair = Boolean(compObj.inScc && nbComp?.inScc && compObj.sccId === nbComp.sccId);
          const chip = el('button', `insp-neighbor-chip mono ${dirCls}${isCyclePair ? ' is-cycle' : ''}`, nbId);
          chip.type = 'button';
          chip.addEventListener('click', () => {
            const paneId = store.activePaneId;
            store.selectSubject('component_node', nbId, paneId);
            const ctrl = mountedPanes.get(paneId)?.controller;
            if (ctrl?.focusComponent && store.selectedRecord) ctrl.focusComponent(store.selectedRecord);
          });
          wrap.appendChild(chip);
        }
        if (list.length > 10) wrap.appendChild(el('span', 'dim mono', `+${list.length - 10} more`));
        sec.appendChild(wrap);
        inspectorPanel.appendChild(sec);
      };
      renderNeighborChips('Called By', compObj.inNeighbors, 'is-in');
      renderNeighborChips('Depends On', compObj.outNeighbors, 'is-out');

      if (Array.isArray(compObj.files) && compObj.files.length > 0) {
        const fSec = el('div', 'insp-section');
        fSec.appendChild(el('div', 'pop-label', `Files (${compObj.files.length})`));
        const fList = el('div', 'insp-file-list');
        for (const fp of compObj.files.slice(0, 8)) {
          const fBtn = el('button', 'insp-file-btn mono', fp);
          fBtn.type = 'button';
          fBtn.addEventListener('click', () => {
            store.setPaneRepresentation(store.activePaneId, 'source');
            requestAnimationFrame(() => {
              mountedPanes.get(store.activePaneId)?.controller?.openFileLine?.(fp, 1);
            });
          });
          fList.appendChild(fBtn);
        }
        if (compObj.files.length > 8) fList.appendChild(el('span', 'dim mono', `+${compObj.files.length - 8} more files`));
        fSec.appendChild(fList);
        inspectorPanel.appendChild(fSec);
      }

      const linkedTasks = compObj.linkedTasks || [];
      const linkedSpecs = compObj.linkedSpecs || [];
      if (linkedTasks.length > 0 || linkedSpecs.length > 0) {
        const gSec = el('div', 'insp-section');
        gSec.appendChild(el('div', 'pop-label', `Tasks & Specs (${linkedTasks.length + linkedSpecs.length})`));
        const wrap = el('div', 'ref-chips');
        for (const t of linkedTasks.slice(0, 6)) {
          const label = typeof t === 'string' ? t : (t.title || t.id || 'Task');
          wrap.appendChild(el('span', 'ref-chip is-static mono', label));
        }
        for (const sp of linkedSpecs.slice(0, 4)) {
          const label = typeof sp === 'string' ? sp : (sp.path || sp.id || 'Spec');
          wrap.appendChild(el('span', 'ref-chip is-static mono', label));
        }
        gSec.appendChild(wrap);
        inspectorPanel.appendChild(gSec);
      }
    } else {

      const factsSec = el('div', 'insp-section');
      factsSec.appendChild(el('div', 'pop-label', 'Summary'));
      const ul = el('ul', 'insp-facts');
      for (const f of rec.summary_facts || []) {
        const cleanFact = String(f)
          .replace(/\bobserved_unproven\b/g, 'Observed')
          .replace(/\bverified_current\b/g, 'Verified')
          .replace(/\bproven_stale\b/g, 'Stale proof');
        ul.appendChild(el('li', '', cleanFact));
      }
      factsSec.appendChild(ul);
      inspectorPanel.appendChild(factsSec);
    }


    const isGovKind = (
      kind === 'governance_binding' ||
      kind === 'verification_channel' ||
      kind === 'governance_plan' ||
      kind === 'governance_claim' ||
      kind === 'governance_decision' ||
      kind === 'governance_lease' ||
      kind === 'governance_worktree' ||
      kind === 'delivery_arc_node'
    );
    const isSDLCKind = (
      kind === 'sdlc_iac' ||
      kind === 'sdlc_ci' ||
      kind === 'sdlc_runtime' ||
      kind === 'sdlc_alert' ||
      kind === 'sdlc_drift_ring' ||
      kind === 'delivery_arc_node'
    );
    if (!historical && (isGovKind || (compObj && model.governanceTruth?.available))) {
      renderGovernanceTruthSection(inspectorPanel, model, compObj, rec, isGovKind);
    }
    if (!historical && (isSDLCKind || (compObj && model.sdlc?.byComponent?.has(compObj.shortId)))) {
      renderSDLCComponentSection(inspectorPanel, model, compObj, rec, isSDLCKind);
    }

    if (kind === 'hypothetical_cut' && historical) {
      const routes = el('section', 'insp-section');
      routes.setAttribute('aria-label', 'Modeled dependency routes');
      routes.appendChild(el('h3', 'pop-label', 'Modeled dependency routes'));
      for (const { from, to, alternate, lost } of meta.counterfactual?.modeled_routes || []) {
        const group = el('div');
        group.appendChild(el('p', 'mono', `${from} → ${to}`));
        if (alternate.length) {
          const details = el('details');
          details.appendChild(el('summary', 'insp-prose', `Surviving path · ${alternate.length} links`));
          const list = el('ol', 'insp-facts');
          for (const edge of alternate) {
            const evidence = edge.evidenceRefs[0];
            list.appendChild(el('li', '', `${edge.from} → ${edge.to} · ${edge.edgeKind}` + (evidence ? ` · ${evidence}` : '')));
          }
          details.appendChild(list);
          group.appendChild(details);
        } else {
          group.appendChild(el('p', 'dim', from === to
            ? 'Route comparison covers distinct components.'
            : 'No surviving path in this slice.'));
        }
        const loss = el('details');
        loss.appendChild(el('summary', 'insp-prose', `Components losing a route to ${to} · ${lost.length}`));
        if (lost.length) {
          const list = el('ul', 'insp-facts');
          for (const id of lost.slice(0, 12)) list.appendChild(el('li', '', id));
          if (lost.length > 12) list.appendChild(el('li', '', `${lost.length - 12} additional components`));
          loss.appendChild(list);
        }
        group.appendChild(loss);
        routes.appendChild(group);
      }
      routes.appendChild(el('p', 'dim', 'Routes use recorded static code dependencies within the pinned slice.'));
      inspectorPanel.appendChild(routes);

      const comparison = el('section', 'insp-section');
      comparison.setAttribute('aria-label', 'Observed comparison');
      comparison.appendChild(el('h3', 'pop-label', 'Observed comparison'));
      const results = store.getHistoricalExperimentComparisons(rec.pane_id);
      if (!results.length) {
        comparison.appendChild(el('p', 'insp-prose', 'Open an observed pane at another revision to compare the model.'));
      }
      for (const result of results) {
        const group = el('div');
        const revision = el('p', 'mono', `Observed revision ${result.revision.slice(0, 12)}`);
        revision.title = result.revision;
        group.appendChild(revision);
        if (result.status !== 'observed') {
          group.appendChild(el('p', 'dim', result.status === 'loading'
            ? 'Loading the observed dependency graph.'
            : 'Exact dependency coverage is unavailable for this observation.'));
          comparison.appendChild(group);
          continue;
        }

        const statuses = {
          absent: 'Absent in the observed graph',
          present: 'Still present in the observed graph',
          unresolved: 'Endpoint outside the comparable scope',
        };
        group.appendChild(el('p', 'insp-prose',
          `${result.matchedComponents} matched components · ${result.matchingEdges} matching dependency records`));
        for (const cut of result.cuts) {
          group.appendChild(el('p', 'insp-prose', `${cut.from} → ${cut.to} · ${statuses[cut.importStatus || cut.status]}`));
        }
        if (result.modeledComponentsOutsideComparison.length) {
          const excluded = result.modeledComponentsOutsideComparison;
          const details = el('details');
          details.appendChild(el('summary', 'insp-prose', `${excluded.length} modeled components outside the comparable scope`));
          const list = el('ul', 'insp-facts');
          for (const component of excluded) list.appendChild(el('li', '', component));
          details.appendChild(list);
          group.appendChild(details);
        }
        for (const [label, edges] of [
          ['Modeled only', result.expectedOnly], ['Observed only', result.observedOnly],
        ]) {
          const details = el('details');
          details.appendChild(el('summary', 'insp-prose', `${label} · ${edges.length}`));
          if (edges.length) {
            const list = el('ul', 'insp-facts');
            for (const { from, to, edgeKind, evidenceRefs } of edges.slice(0, 12)) {
              list.appendChild(el('li', '', `${from} → ${to} · ${edgeKind}` +
                (evidenceRefs.length ? ` · ${evidenceRefs[0]}` : '')));
            }
            if (edges.length > 12) list.appendChild(el('li', '', `${edges.length - 12} additional records`));
            details.appendChild(list);
          }
          group.appendChild(details);
        }
        comparison.appendChild(group);
      }
      if (results.some(({ status }) => status === 'observed')) {
        comparison.appendChild(el('p', 'dim',
          'This compares static dependency records. Engineering acceptance and cause require governed evidence.'));
      }
      inspectorPanel.appendChild(comparison);
    }


    const visibleRefs = (rec.subject_refs || []).filter((ref) => {
      const s = String(ref);
      if (s.startsWith('repo:') || s.startsWith('rev:')) return false;
      if (compObj && s === `component:${compObj.shortId}`) return false;
      return true;
    });
    if (visibleRefs.length > 0) {
      const refSec = el('div', 'insp-section');
      refSec.appendChild(el('div', 'pop-label', 'References'));
      const chips = el('div', 'ref-chips');
      for (const ref of visibleRefs) {
        const historicalTarget = ref.startsWith('component:') ? 'component_node'
          : ref.startsWith('edge:') ? 'dependency_edge' : null;
        if ((historical && !historicalTarget) || (!historical && !isNavigableCitation(ref))) {
          chips.appendChild(el('span', 'ref-chip is-static mono', ref));
          continue;
        }
        const chip = el('button', 'ref-chip mono', ref);
        chip.type = 'button';
        chip.addEventListener('click', () => {
          if (historical) {
            store.setActivePane(subjectPane.paneId);
            store.selectSubject(historicalTarget, ref.slice(ref.indexOf(':') + 1), subjectPane.paneId);
          } else {
            handleCitationClick(ref);
          }
        });
        chips.appendChild(chip);
      }
      refSec.appendChild(chips);
      inspectorPanel.appendChild(refSec);
    }


    const detailsEl = el('details', 'insp-details');
    detailsEl.appendChild(el('summary', 'insp-details-summary', 'Verification & Method'));

    const chList = el('div', 'channel-mini-list');
    const sourceRevision = rec.revision_clock?.source_rev;
    const proofAvailable = !historical && (!sourceRevision || sourceRevision === model.headSha);
    const vs = model.verificationStatus || {};
    const rawChannels = proofAvailable ? [
      ['Validation', vs.validation?.status || 'unavailable'],
      ['Formal Verification', vs.formal_anneal?.status || 'provider_not_configured'],
      ['Bounded Simulation', vs.bounded_anomaly_tear?.status || 'provider_not_configured'],
    ].filter(([, st]) => st && st !== 'provider_not_configured')
      .map(([lbl, st]) => [lbl, formatStatusLabel(st)])
      : [['Verification', 'Unavailable at this revision']];
    for (const [label, status] of rawChannels) {
      const row = el('div', 'channel-mini-row');
      row.appendChild(el('span', '', label));
      row.appendChild(el('span', 'mono', status));
      chList.appendChild(row);
    }
    detailsEl.appendChild(chList);
    if (rec.derivation?.formula_or_method) {
      detailsEl.appendChild(el('p', 'insp-prose', rec.derivation.formula_or_method));
    }
    if (rec.coverage_and_limits) {
      detailsEl.appendChild(el('p', 'insp-prose dim', rec.coverage_and_limits));
    }
    inspectorPanel.appendChild(detailsEl);
  }

  function jumpToSourceFileLine(filePath, line = 1) {
    const cleanPath = String(filePath || '').trim();
    if (!cleanPath) return;
    const paneId = store.activePaneId;
    store.setPaneRepresentation(paneId, 'source');
    requestAnimationFrame(() => {
      mountedPanes.get(paneId)?.controller?.openFileLine?.(cleanPath, Math.max(1, Number(line || 1)));
    });
  }

  function renderGovernanceTruthSection(container, model, compObj, rec, expandedByDefault) {
    const gt = model.governanceTruth;
    if (!gt) return;

    const sec = el('section', 'insp-section gov-chasm-section');
    sec.setAttribute('data-governance-chasm', 'true');
    sec.setAttribute('aria-label', 'Governed Engineering Truth');

    const head = el('div', 'gov-chasm-head');
    head.appendChild(el('span', 'pop-label', 'Governed Engineering State'));
    const ps = gt.proofSummary || {};
    const postureMeta = {
      exact_head_verified: { label: 'Verified at ' + model.headShort, cls: 'is-ok' },
      stale_behind_head: { label: 'Inapplicable to selection', cls: 'is-warn' },
      contradictory: { label: 'Contradictory', cls: 'is-danger' },
      failed: { label: 'Validation Failed', cls: 'is-danger' },
      partial_or_unverified: { label: 'Partial / Unverified', cls: 'is-warn' },
      missing_receipt: { label: 'No Receipt', cls: 'is-muted' },
      unobserved: { label: 'Unobserved', cls: 'is-muted' },
    }[ps.posture || 'unobserved'] || { label: 'Unobserved', cls: 'is-muted' };
    const posturePill = el('span', `gov-pill ${postureMeta.cls}`, postureMeta.label);
    posturePill.setAttribute('data-proof-posture', String(ps.posture || 'unobserved'));
    head.appendChild(posturePill);
    sec.appendChild(head);


    const proofCard = el('div', 'gov-card');
    const denomText = ps.applicable_total !== null && ps.applicable_total !== undefined
      ? `${ps.applicable_verified}/${ps.applicable_total} applicable verified`
      : 'Proof denominator unobserved';
    const proofRow = el('div', 'gov-card-row');
    proofRow.appendChild(el('span', 'gov-card-key', 'Validation Proof'));
    const denomEl = el('span', `gov-card-val mono ${postureMeta.cls}`, denomText);
    denomEl.setAttribute('data-proof-denominator', ps.applicable_total !== null && ps.applicable_total !== undefined ? `${ps.applicable_verified}/${ps.applicable_total}` : 'unobserved');
    proofRow.appendChild(denomEl);
    proofCard.appendChild(proofRow);

    if (ps.candidate_sha || ps.observed_head_sha) {
      const shaRow = el('div', 'gov-card-row');
      shaRow.appendChild(el('span', 'gov-card-key', 'Candidate vs selection'));
      const candShort = ps.candidate_sha ? ps.candidate_sha.slice(0, 8) : 'none';
      const headShort = model.headShort;
      const matchTag = ps.candidate_sha
        ? (ps.matches_head ? 'exact-head' : 'stale-mismatch')
        : 'unlinked';
      shaRow.appendChild(el('span', 'gov-card-val mono', `${candShort} / ${headShort} (${matchTag})`));
      proofCard.appendChild(shaRow);
    }
    if (ps.receipt_id) {
      const recRow = el('div', 'gov-card-row gov-card-row--stack');
      recRow.appendChild(el('span', 'gov-card-key', 'Receipt'));
      recRow.appendChild(createMachinedCopyBar({
        doc,
        win,
        text: String(ps.receipt_id),
        kind: 'receipt',
        compact: true,
        codeClass: 'gov-card-val',
        ariaLabel: `Copy validation receipt ${ps.receipt_id}`,
      }));
      proofCard.appendChild(recRow);
    }
    const counts = [];
    if (ps.stale_count > 0) counts.push(`${ps.stale_count} stale`);
    if (ps.contradictory_count > 0) counts.push(`${ps.contradictory_count} contradictory`);
    if (ps.unbound_count > 0) counts.push(`${ps.unbound_count} unbound`);
    if (ps.pending_count > 0) counts.push(`${ps.pending_count} pending`);
    if (counts.length > 0) {
      proofCard.appendChild(el('div', 'gov-subline warn', counts.join(' · ')));
    }
    if (Array.isArray(ps.blockers) && ps.blockers.length > 0) {
      for (const blk of ps.blockers.slice(0, 3)) {
        proofCard.appendChild(el('div', 'gov-blocker-line', `${blk.title || blk.kind}: ${blk.detail || 'blocking readiness'}`));
      }
    }
    if (ps.proof_contract?.proof_commands?.length > 0) {
      const contractDet = el('details', 'gov-mini-details');
      contractDet.appendChild(el('summary', 'gov-mini-summary', `Proof Contract (${ps.proof_contract.proof_commands.length} commands)`));
      for (const cmd of ps.proof_contract.proof_commands.slice(0, 6)) {
        const cmdText = String(cmd.command || '');
        if (cmdText) {
          contractDet.appendChild(createMachinedCopyBar({
            doc,
            win,
            text: cmdText,
            kind: 'command',
            compact: true,
            label: cmd.name || 'gate',
            extraClass: 'gov-cmd-row',
            codeClass: 'gov-cmd-text',
            ariaLabel: `Copy proof command ${cmd.name || 'gate'}`,
          }));
        } else {
          const crow = el('div', 'gov-cmd-row mono');
          crow.appendChild(el('span', 'gov-cmd-name', cmd.name || 'gate'));
          crow.appendChild(el('span', 'gov-cmd-text', ''));
          contractDet.appendChild(crow);
        }
      }
      proofCard.appendChild(contractDet);
    }
    sec.appendChild(proofCard);


    if (gt.plans.length > 0) {
      const pDet = el('details', 'gov-mini-details');
      pDet.open = Boolean(expandedByDefault || rec.primitive_kind === 'governance_plan');
      pDet.appendChild(el('summary', 'gov-mini-summary', `Plans (${gt.plans.length})`));
      for (const pl of gt.plans.slice(0, 4)) {
        const card = el('div', 'gov-item-card');
        card.setAttribute('data-gov-plan', pl.id);
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', pl.title));
        top.appendChild(el('span', `gov-pill ${pl.state === 'APPROVED' ? 'is-ok' : 'is-warn'}`, pl.state));
        card.appendChild(top);
        if (pl.intent) card.appendChild(el('p', 'gov-item-body', pl.intent));
        if (pl.todo_ids?.length > 0) {
          card.appendChild(el('div', 'gov-subline mono', `Todos: ${pl.todo_ids.join(', ')}`));
        }
        if (pl.unknowns?.length > 0) {
          card.appendChild(el('div', 'gov-subline warn', `Unknowns: ${pl.unknowns.join(' · ')}`));
        }
        if (pl.contradictions?.length > 0) {
          card.appendChild(el('div', 'gov-blocker-line', `Contradictions: ${pl.contradictions.join(' · ')}`));
        }
        pDet.appendChild(card);
      }
      sec.appendChild(pDet);
    }


    if (gt.claims.length > 0) {
      const cDet = el('details', 'gov-mini-details');
      cDet.open = Boolean(expandedByDefault || rec.primitive_kind === 'governance_claim');
      cDet.appendChild(el('summary', 'gov-mini-summary', `Claims (${gt.claims.length})`));
      for (const cl of gt.claims.slice(0, 8)) {
        const card = el('div', 'gov-item-card');
        card.setAttribute('data-gov-claim', cl.id);
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', cl.statement));
        const stCls = cl.contradicted ? 'is-danger' : (cl.status === 'verified' ? 'is-ok' : 'is-warn');
        top.appendChild(el('span', `gov-pill ${stCls}`, cl.contradicted ? 'contradicted' : cl.status));
        card.appendChild(top);
        if (cl.falsifier) {
          card.appendChild(el('div', 'gov-subline', `Falsifier: ${cl.falsifier}`));
        }
        if (cl.proof_refs?.length > 0) {
          card.appendChild(el('div', 'gov-subline mono', `Proof refs: ${cl.proof_refs.join(', ')}`));
        }
        cDet.appendChild(card);
      }
      sec.appendChild(cDet);
    }


    if (gt.trajectories.length > 0) {
      const tDet = el('details', 'gov-mini-details');
      tDet.open = Boolean(expandedByDefault);
      tDet.appendChild(el('summary', 'gov-mini-summary', `Run Trajectories (${gt.trajectories.length})`));
      for (const tr of gt.trajectories.slice(0, 3)) {
        const card = el('div', 'gov-item-card');
        card.setAttribute('data-gov-trajectory', tr.run_id);
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', tr.run_id));
        const trCls = tr.proof_status === 'passed' ? 'is-ok' : (tr.proof_status === 'failed' ? 'is-danger' : 'is-warn');
        top.appendChild(el('span', `gov-pill ${trCls}`, tr.proof_status || 'no_checks_run'));
        card.appendChild(top);
        if (tr.derived_intent || tr.original_intent) {
          if (tr.original_intent) card.appendChild(el('p', 'gov-item-body', 'Original · ' + tr.original_intent));
          if (tr.derived_intent) card.appendChild(el('p', 'gov-item-body', 'Interpretation · ' + tr.derived_intent));
        }
        card.appendChild(el(
          'div',
          'gov-subline mono',
          `${tr.inspected_files.length} inspected · ${tr.modified_files.length} modified · ${tr.loops.length} loops`,
        ));
        if (tr.checks.length > 0) {
          const chkRow = el('div', 'ref-chips');
          for (const ck of tr.checks.slice(0, 6)) {
            chkRow.appendChild(el('span', 'ref-chip is-static mono', `${ck.name}=${ck.status}`));
          }
          card.appendChild(chkRow);
        }
        if (tr.modified_files.length > 0) {
          const modRow = el('div', 'ref-chips');
          for (const fp of tr.modified_files.slice(0, 4)) {
            const btn = el('button', 'ref-chip mono', fp);
            btn.type = 'button';
            btn.addEventListener('click', () => jumpToSourceFileLine(fp, 1));
            modRow.appendChild(btn);
          }
          card.appendChild(modRow);
        }
        if (tr.unresolved_assumptions.length > 0) {
          card.appendChild(el('div', 'gov-subline warn', `Assumptions: ${tr.unresolved_assumptions.join(' · ')}`));
        }
        if (tr.shortcut_risk_signals.length > 0) {
          card.appendChild(el('div', 'gov-blocker-line', `Shortcut signals: ${tr.shortcut_risk_signals.join(' · ')}`));
        }
        tDet.appendChild(card);
      }
      sec.appendChild(tDet);
    }


    const reqDedupes = Array.isArray(gt.requestDedupes) ? gt.requestDedupes : [];
    const impactItems = Array.isArray(gt.decisionImpact?.items) ? gt.decisionImpact.items : [];
    if (gt.decisions.length > 0 || gt.knowledge.length > 0 || gt.riskZones.length > 0 || gt.actionWitnesses.length > 0 || reqDedupes.length > 0 || impactItems.length > 0) {
      const dDet = el('details', 'gov-mini-details');
      dDet.open = Boolean(rec.primitive_kind === 'governance_decision' || gt.decisionImpact?.affected_count > 0);
      dDet.appendChild(el(
        'summary',
        'gov-mini-summary',
        `Decisions & Memory (${gt.decisions.length} decisions · ${gt.knowledge.length} advisory · ${gt.actionWitnesses.length} witnesses${reqDedupes.length > 0 ? ` · ${reqDedupes.length} dedupe acks` : ''})`,
      ));
      for (const dec of gt.decisions.slice(0, 5)) {
        const card = el('div', 'gov-item-card');
        card.setAttribute('data-gov-decision', dec.id);
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', dec.question));
        top.appendChild(el('span', `gov-pill ${dec.revoked ? 'is-danger' : 'is-ok'}`, dec.revoked ? 'revoked' : dec.state));
        card.appendChild(top);
        if (dec.chosen) card.appendChild(el('div', 'gov-subline', `Chosen: ${dec.chosen}`));
        if (dec.rationale) card.appendChild(el('p', 'gov-item-body', dec.rationale));
        dDet.appendChild(card);
      }
      if (impactItems.length > 0) {
        const impactWrap = el('div', 'gov-item-card');
        impactWrap.setAttribute('data-gov-decision-impact', 'true');
        const di = gt.decisionImpact;
        impactWrap.appendChild(el(
          'div',
          'gov-subline',
          `Rule-Change Reassessment (${di.affected_count} needs recheck · ${di.unaffected_count} valid · ${di.rechecked_count} rechecked · ${di.unknown_count} unknown${di.inaccessible_count > 0 ? ` · ${di.inaccessible_count} inaccessible` : ''})`,
        ));
        for (const item of impactItems.slice(0, 6)) {
          const row = el('div', 'gov-item-card');
          row.setAttribute('data-reassessment-id', item.id);
          row.setAttribute('data-reassessment-status', item.reassessment_status);
          const top = el('div', 'gov-item-top');
          top.appendChild(el('span', 'gov-item-title', item.restricted ? `${item.id} (restricted)` : (item.label || item.id)));
          const pillCls = item.reassessment_status === 'needs_recheck_changed_requirement'
            ? 'is-warn'
            : (item.reassessment_status === 'inaccessible' || item.reassessment_status === 'unknown'
              ? 'is-danger'
              : 'is-ok');
          top.appendChild(el('span', `gov-pill ${pillCls}`, item.reassessment_status));
          row.appendChild(top);
          if (!item.restricted) {
            const orig = item.original_decision;
            const revShort = orig.revision_sha ? orig.revision_sha.slice(0, 8) : 'unpinned';
            row.appendChild(el(
              'div',
              'gov-subline mono',
              `Original: ${orig.result} @ ${revShort} (${orig.evidence_refs.length} evidence ref${orig.evidence_refs.length === 1 ? '' : 's'})`,
            ));
            if (item.adopted_rules.length > 0) {
              const ruleText = item.adopted_rules.map((r) => `${r.rule_id}@${r.version || 'restricted'}`).join(', ');
              row.appendChild(el('div', 'gov-subline mono', `Adopted rule: ${ruleText}`));
            }
            if (item.latest_recheck) {
              row.appendChild(el(
                'div',
                'gov-subline mono',
                `Fresh check: ${item.latest_recheck.result} (original result preserved)`,
              ));
            }
          } else {
            row.appendChild(el('div', 'gov-subline', 'Details protected: inaccessible rule or decision record.'));
          }
          impactWrap.appendChild(row);
        }
        dDet.appendChild(impactWrap);
      }
      for (const kn of gt.knowledge.slice(0, 3)) {
        dDet.appendChild(el('div', 'gov-subline', `Advisory (${kn.authority}): ${kn.title}`));
      }
      for (const rz of gt.riskZones.slice(0, 3)) {
        dDet.appendChild(el('div', 'gov-subline warn', `Risk Zone: ${rz.label}${rz.subtitle ? ` (${rz.subtitle})` : ''}`));
      }
      for (const aw of gt.actionWitnesses.slice(0, 3)) {
        const awLine = el('div', 'gov-subline mono', `Action Witness: ${aw.action} · ${aw.status}${aw.receipt_id ? ` · ${aw.receipt_id}` : ''}`);
        awLine.setAttribute('data-witness-kind', 'action_witness');
        dDet.appendChild(awLine);
      }
      for (const rd of reqDedupes.slice(0, 3)) {
        const rdLine = el('div', 'gov-subline mono', `Request Dedupe (acknowledgement only, not an action witness): ${rd.action} · ${rd.status}${rd.receipt_id ? ` · ${rd.receipt_id}` : ''}`);
        rdLine.setAttribute('data-witness-kind', 'request_dedupe');
        dDet.appendChild(rdLine);
      }
      sec.appendChild(dDet);
    }

    if (gt.knowledgeInspection || gt.decisions.length > 0) {
      const kiProjection = gt.knowledgeInspection
        ? gt.knowledgeInspection
        : projectDecisionKnowledgeInspection({
          decision: gt.decisions[0],
          sources: gt.knowledge.map((kn, idx) => ({
            source_id: kn.id || `advisory_${idx + 1}`,
            label: kn.title || kn.id || `advisory_${idx + 1}`,
            revision_sha: model?.headSha || '',
            link_kind: 'recorded_use',
            signed_observation: false,
          })),
          coverage: {
            status: gt.decisions.length > 0 && gt.knowledge.length === 0 ? 'sparse' : 'complete',
          },
          auth: { mode: 'local' },
        });
      renderKnowledgeInspectionSection(sec, kiProjection, {
        doc,
        reducedMotion: Boolean(win?.matchMedia?.('(prefers-reduced-motion: reduce)')?.matches),
      });
    }


    if (gt.leases.length > 0) {
      const lDet = el('details', 'gov-mini-details');
      lDet.open = Boolean(expandedByDefault || rec.primitive_kind === 'governance_lease');
      const activeCount = gt.leases.filter((l) => l.active).length;
      const expiredCount = gt.leases.filter((l) => l.expired).length;
      lDet.appendChild(el('summary', 'gov-mini-summary', `Leases & Custody (${activeCount} active · ${expiredCount} expired)`));
      for (const ls of gt.leases.slice(0, 8)) {
        const card = el('div', 'gov-item-card');
        card.setAttribute('data-gov-lease', ls.id);
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', ls.branch || ls.task_id || ls.id));
        const lCls = ls.mismatched_fence ? 'is-danger' : (ls.active ? 'is-ok' : (ls.expired ? 'is-muted' : 'is-warn'));
        const lLbl = ls.mismatched_fence ? 'fence mismatch' : ls.status;
        top.appendChild(el('span', `gov-pill ${lCls}`, lLbl));
        card.appendChild(top);
        const parts = [];
        if (ls.primary_custody || ls.agent_id) parts.push(`owner: ${ls.primary_custody || ls.agent_id}`);
        if (ls.lease_generation !== null && ls.lease_generation !== undefined) parts.push(`gen ${ls.lease_generation}`);
        if (ls.secondary_owners?.length > 0) parts.push(`secondary: ${ls.secondary_owners.join(', ')}`);
        if (parts.length > 0) card.appendChild(el('div', 'gov-subline mono', parts.join(' · ')));
        if (ls.resolved_deps?.length > 0 || ls.unresolved_deps?.length > 0) {
          card.appendChild(el(
            'div',
            `gov-subline ${ls.unresolved_deps?.length > 0 ? 'warn' : ''}`,
            `Deps: ${ls.resolved_deps?.length || 0} resolved · ${ls.unresolved_deps?.length || 0} unresolved`,
          ));
        }
        lDet.appendChild(card);
      }
      sec.appendChild(lDet);
    }


    if (gt.livingSpecs.length > 0 || gt.uncommittedWorktrees.length > 0) {
      const sDet = el('details', 'gov-mini-details');
      sDet.open = Boolean(rec.primitive_kind === 'governance_worktree' || gt.livingSpecs.some((s) => s.stale));
      const staleSpecCount = gt.livingSpecs.filter((s) => s.stale).length;
      sDet.appendChild(el(
        'summary',
        'gov-mini-summary',
        `Living Specs (${gt.livingSpecs.length}${staleSpecCount > 0 ? `, ${staleSpecCount} stale` : ''}) & Worktrees (${gt.uncommittedWorktrees.length})`,
      ));
      for (const sp of gt.livingSpecs.slice(0, 6)) {
        const row = el('div', 'gov-card-row');
        const pathBtn = el('button', 'insp-file-btn mono', sp.path);
        pathBtn.type = 'button';
        pathBtn.addEventListener('click', () => jumpToSourceFileLine(sp.path, 1));
        row.appendChild(pathBtn);
        row.appendChild(el('span', `gov-pill ${sp.stale ? 'is-warn' : 'is-ok'}`, sp.stale ? 'stale spec' : 'current'));
        sDet.appendChild(row);
      }
      for (const wt of gt.uncommittedWorktrees.slice(0, 4)) {
        const card = el('div', 'gov-item-card');
        card.setAttribute('data-epistemic-label', 'working_tree_uncommitted');
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', wt.branch || wt.worktree_id));
        top.appendChild(el('span', 'gov-pill is-warn', 'working_tree_uncommitted'));
        card.appendChild(top);
        card.appendChild(el(
          'div',
          'gov-subline mono',
          `${wt.dirty_count} uncommitted file${wt.dirty_count === 1 ? '' : 's'}${wt.overlapping_components?.length ? ` · overlaps ${wt.overlapping_components.join(', ')}` : ''}`,
        ));
        sDet.appendChild(card);
      }
      sec.appendChild(sDet);
    }

    const localShareCtxView = evaluateLocalTeamSharingBanner({
      surface,
      repoBackend: proState.repoBackend,
      verifiedEnrolled: proState.detectedRepoEnrolled,
      accessState: sharedAccessCoordinator.getState(),
      dismissed: false,
      loading: false,
      hasHandler: typeof onLocalTeamSharing === 'function',
    });
    if (localShareCtxView.visible) {
      const ctxKind = rec?.primitive_kind === 'governance_decision'
        ? 'decision'
        : (rec?.primitive_kind === 'governance_plan'
          ? 'task'
          : (gt.trajectories.length > 0 && rec?.primitive_kind !== 'governance_claim' ? 'history' : 'proof'));
      const shareBar = el('div', 'dm-team-sharing-inline-bar');
      shareBar.setAttribute('data-local-team-sharing-context', ctxKind);
      const srcBadge = el('span', 'dm-team-sharing-source-badge', 'Local only · Not shared');
      srcBadge.setAttribute('data-local-source-label', 'local');
      shareBar.appendChild(srcBadge);
      const shareBtn = el('button', 'dm-team-sharing-trigger dm-team-sharing-inline', 'Share with team');
      shareBtn.type = 'button';
      shareBtn.setAttribute('data-local-team-sharing', ctxKind);
      shareBtn.setAttribute('aria-haspopup', 'dialog');
      shareBtn.addEventListener('click', () => {
        onLocalTeamSharing(shareBtn, { context: ctxKind, sourceLabel: 'Local checkout · Not shared' });
      });
      shareBar.appendChild(shareBtn);
      sec.appendChild(shareBar);
    }

    container.appendChild(sec);
  }

  function renderSDLCComponentSection(container, model, compObj, rec, isSDLCKind) {
    const sdlc = model.sdlc;
    if (!sdlc) return;

    const bucket = compObj ? (sdlc.byComponent?.get(compObj.shortId) || null) : null;
    const sec = el('section', 'insp-section sdlc-insp-section');
    sec.setAttribute('data-sdlc-inspector', 'true');
    sec.setAttribute('aria-label', 'Spatial SDLC Observation');

    const head = el('div', 'gov-chasm-head');
    head.appendChild(el('span', 'pop-label', 'Spatial SDLC Plane'));
    const authPill = el('span', 'gov-pill is-muted', 'External · Non-Authoritative');
    authPill.setAttribute('data-grants-readiness', 'false');
    head.appendChild(authPill);
    sec.appendChild(head);

    sec.appendChild(el('div', 'sdlc-authority-note', sdlc.authority_boundary || 'External observation · Does not establish Decapod proof'));


    const iacItems = bucket?.iac?.length
      ? bucket.iac
      : (rec.primitive_kind === 'sdlc_iac' && rec.metadata?.filePath ? [{
          kind: rec.metadata.iacKind || 'iac',
          path: rec.metadata.filePath,
          line: rec.metadata.line || 1,
          resource_name: rec.title,
        }] : []);
    if (iacItems.length > 0) {
      const sub = el('div', 'sdlc-sub-block');
      sub.appendChild(el('div', 'pop-label', `IaC Definitions (${iacItems.length})`));
      for (const loc of iacItems.slice(0, 6)) {
        const lineNum = Number(loc.line || 1);
        const jumpBtn = el('button', 'insp-file-btn sdlc-iac-jump mono', `${loc.path}:${lineNum}`);
        jumpBtn.type = 'button';
        jumpBtn.dataset.iacJump = `${loc.path}:${lineNum}`;
        jumpBtn.title = `${loc.kind || 'iac'} ${loc.resource_name || ''} (jump to Source)`;
        jumpBtn.addEventListener('click', () => jumpToSourceFileLine(loc.path, lineNum));
        sub.appendChild(jumpBtn);
      }
      sec.appendChild(sub);
    }


    const ciItems = bucket?.ci || [];
    if (ciItems.length > 0) {
      const sub = el('div', 'sdlc-sub-block');
      sub.appendChild(el('div', 'pop-label', `CI Runs (${ciItems.length})`));
      for (const run of ciItems.slice(0, 5)) {
        const row = el('div', 'gov-card-row');
        row.appendChild(el('span', 'gov-card-key', run.workflow_name || run.name || 'workflow'));
        const stCls = run.status === 'passed' && run.alignment === 'exact_head'
          ? 'is-ok'
          : (run.status === 'failed' ? 'is-danger' : 'is-warn');
        row.appendChild(el('span', `gov-pill ${stCls}`, `${run.status || 'observed'} · ${run.alignment || 'unbound'}`));
        sub.appendChild(row);
      }
      sec.appendChild(sub);
    }


    const rtItems = bucket?.runtime || [];
    const showDrift = rec.primitive_kind === 'sdlc_drift_ring' || (isSDLCKind && sdlc.driftRings.length > 0);
    if (rtItems.length > 0 || showDrift) {
      const sub = el('div', 'sdlc-sub-block');
      const list = showDrift ? sdlc.driftRings : rtItems;
      sub.appendChild(el('div', 'pop-label', showDrift ? `Spacetime Drift Rings (${list.length})` : `Runtime Deployments (${list.length})`));
      for (const item of list.slice(0, 6)) {
        const card = el('div', 'gov-item-card');
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', item.environment || item.namespace || item.name || 'runtime'));
        const align = item.alignment || 'sha_unavailable';
        const aCls = align === 'aligned_head' ? 'is-ok' : (align === 'stale_behind_head' ? 'is-warn' : 'is-muted');
        top.appendChild(el('span', `gov-pill ${aCls}`, align));
        card.appendChild(top);
        const shaLine = item.commit_sha
          ? `${item.commit_sha.slice(0, 10)}${item.hash_alg ? ` (${item.hash_alg})` : ''}${item.branch ? ` · ${item.branch}` : ''}${item.tag ? ` @ ${item.tag}` : ''}`
          : 'sha_unavailable (rendered off-axis; no synthetic epoch alignment)';
        card.appendChild(el('div', 'gov-subline mono', shaLine));
        sub.appendChild(card);
      }
      sec.appendChild(sub);
    }


    const sigItems = [...(bucket?.alerts || []), ...(bucket?.cbom || [])];
    if (sigItems.length > 0) {
      const sub = el('div', 'sdlc-sub-block');
      sub.appendChild(el('div', 'pop-label', `CBOM & Telemetry Signals (${sigItems.length})`));
      for (const sig of sigItems.slice(0, 6)) {
        const row = el('div', 'gov-card-row');
        row.appendChild(el('span', 'gov-card-key', sig.message || sig.algorithm || sig.kind || 'signal'));
        const sevCls = sig.severity === 'critical' || sig.severity === 'high' ? 'is-danger' : 'is-warn';
        row.appendChild(el('span', `gov-pill ${sevCls}`, sig.severity || sig.kind || 'info'));
        sub.appendChild(row);
      }
      sec.appendChild(sub);
    }


    if (rec.primitive_kind === 'delivery_arc_node' || rec.primitive_kind === 'governance_binding') {
      const arc = sdlc.delivery?.custody_arc || [];
      if (arc.length > 0) {
        const sub = el('div', 'sdlc-sub-block');
        const mode = sdlc.delivery?.effective_mode || 'observe_only';
        sub.appendChild(el('div', 'pop-label', `Custody Delivery Arc (${mode})`));
        const list = el('div', 'delivery-arc-list');
        for (const st of arc) {
          const row = el('div', 'gov-card-row');
          row.setAttribute('data-delivery-stage', st.stage);
          row.appendChild(el('span', 'gov-card-key', `${st.label}${st.external ? ' (ext)' : ''}`));
          const sCls = st.status === 'verified' || st.status === 'present'
            ? 'is-ok'
            : (st.status === 'observed' ? 'is-accent' : (st.status === 'stale' ? 'is-warn' : 'is-danger'));
          row.appendChild(el('span', `gov-pill ${sCls}`, st.status));
          list.appendChild(row);
        }
        sub.appendChild(list);
        sec.appendChild(sub);
      }
    }

    container.appendChild(sec);
  }





  function renderExtensionsDrawer() {
    if (!drawerExtensions || !uiState.extensionsOpen) return;
    drawerExtensions.replaceChildren();
    const model = store.model;
    const sdlc = model?.sdlc || null;
    const remoteReadOnly = Boolean(store.isRemoteReadOnly?.());
    const canMutate = Boolean(store.canMutateSDLC?.());

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Extensions & Connectors'));
    if (remoteReadOnly) {
      const roBadge = el('span', 'gov-pill is-warn', 'Remote Read-Only · observe_only');
      roBadge.setAttribute('data-remote-read-only', 'true');
      titleWrap.appendChild(roBadge);
    }
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close Extensions drawer');
    closeBtn.addEventListener('click', () => openExtensionsDrawer(false));
    head.appendChild(closeBtn);
    drawerExtensions.appendChild(head);

    const boundary = el(
      'div',
      'sdlc-authority-note',
      'External observations are strictly read-only and never establish Decapod proof. Zero secret values are stored or rendered in the browser.',
    );
    boundary.setAttribute('data-grants-readiness', 'false');
    drawerExtensions.appendChild(boundary);

    const runExtensionRefresh = async (extId, extLabel) => {
      uiState.extensionsBusy = true;
      uiState.extensionsNotice = '';
      renderExtensionsDrawer();
      try {
        const res = await store.refreshSDLCExtension(extId);
        uiState.extensionsNotice = res?.ok
          ? `Refreshed ${extLabel || extId}.`
          : (res?.error || res?.message || 'Refresh unavailable.');
      } catch (err) {
        uiState.extensionsNotice = err?.message || 'Refresh failed.';
      } finally {
        uiState.extensionsBusy = false;
        renderExtensionsDrawer();
      }
    };

    if (sdlc?.observation?.stale) {
      const staleBanner = el('div', 'ext-notice is-stale');
      staleBanner.setAttribute('role', 'status');
      staleBanner.setAttribute('data-sdlc-stale', 'true');
      const obsTs = sdlc.observation.observed_at
        ? ` Last observed at ${sdlc.observation.observed_at}.`
        : '';
      const msgText = sdlc.observation.refresh_error || uiState.extensionsNotice || 'Observation refresh failed.';
      staleBanner.appendChild(el('div', 'ext-stale-text', `Showing stale observation data.${obsTs} ${msgText}`));
      if (canMutate && sdlc.observation.retryable !== false) {
        const retryExtId = sdlc.observation.failed_extension_id || sdlc.extensions?.[0]?.id || '';
        const retryBtn = el('button', 'ghost-btn ext-retry-btn', uiState.extensionsBusy ? 'Retrying...' : 'Retry');
        retryBtn.type = 'button';
        retryBtn.disabled = uiState.extensionsBusy;
        retryBtn.dataset.extAction = 'retry-refresh';
        retryBtn.addEventListener('click', () => runExtensionRefresh(retryExtId, retryExtId || 'observation'));
        staleBanner.appendChild(retryBtn);
      }
      drawerExtensions.appendChild(staleBanner);
    } else if (uiState.extensionsNotice) {
      const note = el('div', 'ext-notice', uiState.extensionsNotice);
      note.setAttribute('role', 'status');
      drawerExtensions.appendChild(note);
    }

    const body = el('div', 'ext-drawer-body');
    if (!sdlc) {
      body.appendChild(el('p', 'dim', 'Load a repository to inspect local scanners, connectors, and delivery adapters.'));
      drawerExtensions.appendChild(body);
      return;
    }

    const healthClass = (h) => {
      const v = String(h || '').toLowerCase();
      if (v === 'active_fresh' || v === 'healthy' || v === 'authenticated' || v === 'active' || v === 'available') return 'is-ok';
      if (v === 'configured' || v === 'degraded' || v === 'stale' || v === 'rate_limited' || v === 'auth_expired' || v === 'expired' || v === 'timeout') return 'is-warn';
      if (v === 'denied' || v === 'incompatible' || v === 'unsupported_in_mode' || v === 'offline' || v === 'error') return 'is-danger';
      return 'is-muted';
    };


    const extSec = el('section', 'ext-section');
    extSec.appendChild(el('div', 'pop-label', `Local Scanners & Extensions (${sdlc.extensions.length})`));
    if (sdlc.extensions.length === 0) {
      extSec.appendChild(el('p', 'dim', 'No SDLC extensions reported for this repository.'));
    } else {
      for (const ext of sdlc.extensions) {
        const card = el('div', 'gov-item-card');
        card.setAttribute('data-extension-id', String(ext.id || ''));
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', ext.display_name || ext.name || ext.id));
        const hPill = el('span', `gov-pill ${healthClass(ext.health)}`, String(ext.health || 'unconfigured'));
        hPill.setAttribute('data-extension-health', String(ext.health || 'unconfigured'));
        top.appendChild(hPill);
        card.appendChild(top);
        if (ext.description || ext.reason) {
          card.appendChild(el('div', 'gov-subline', ext.reason || ext.description));
        }
        if (canMutate) {
          const actRow = el('div', 'ext-card-actions');
          const refBtn = el('button', 'ghost-btn ext-refresh-btn', uiState.extensionsBusy ? 'Refreshing...' : 'Refresh');
          refBtn.type = 'button';
          refBtn.disabled = uiState.extensionsBusy;
          refBtn.dataset.extAction = 'refresh';
          refBtn.addEventListener('click', () => runExtensionRefresh(ext.id, ext.display_name || ext.id));
          actRow.appendChild(refBtn);
          card.appendChild(actRow);
        }
        extSec.appendChild(card);
      }
    }
    if (remoteReadOnly) {
      const guard = el('div', 'ext-remote-guard', 'Remote read-only mode (observe_only): loopback-only Refresh, Execute, and Rollback actions are disabled.');
      guard.setAttribute('data-remote-guarded', 'true');
      extSec.appendChild(guard);
    }
    body.appendChild(extSec);


    const connSec = el('section', 'ext-section');
    connSec.setAttribute('data-connectors-section', 'true');
    connSec.appendChild(el('div', 'pop-label', `First-Party Read-Only Connectors (${sdlc.connectors.length})`));
    const catLabels = {
      cloud_infra: 'Cloud & Infra',
      ci_cd: 'CI/CD & Artifacts',
      observability: 'Observability',
      code_work: 'Code & Work',
      data_security: 'Data & Security',
    };
    const grouped = new Map();
    for (const c of sdlc.connectors) {
      const cat = c.category || 'cloud_infra';
      if (!grouped.has(cat)) grouped.set(cat, []);
      grouped.get(cat).push(c);
    }
    for (const [cat, list] of grouped.entries()) {
      const det = el('details', 'gov-mini-details');
      det.open = list.some((c) => c.configured || c.enabled);
      det.appendChild(el('summary', 'gov-mini-summary', `${catLabels[cat] || cat} (${list.length})`));
      for (const c of list) {
        const card = el('div', 'gov-item-card');
        card.setAttribute('data-connector-id', c.id);
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', c.display_name));
        top.appendChild(el('span', `gov-pill ${healthClass(c.health)}`, `${c.health} · ${c.auth_status}`));
        card.appendChild(top);
        if (c.credential_slots?.length > 0) {
          card.appendChild(el('div', 'gov-subline mono', `Slots (names only): ${c.credential_slots.join(', ')}`));
        }
        det.appendChild(card);
      }
      connSec.appendChild(det);
    }
    body.appendChild(connSec);


    const vbSec = el('section', 'ext-section');
    vbSec.setAttribute('data-vaultbridge-section', 'true');
    vbSec.appendChild(el('div', 'pop-label', `Vault & SSO Bridge (${sdlc.vaultBridge.providers.length})`));
    if (sdlc.vaultBridge.unavailable_in_remote_view) {
      vbSec.appendChild(el('div', 'ext-remote-guard', 'Local SSO and vault bridge metadata is loopback-only and unavailable in remote read-only view.'));
    } else if (sdlc.vaultBridge.providers.length === 0) {
      vbSec.appendChild(el('p', 'dim', 'No local SSO sessions detected. Credentials remain in-memory only with zero secret values exposed.'));
    } else {
      for (const p of sdlc.vaultBridge.providers) {
        const row = el('div', 'gov-card-row');
        row.setAttribute('data-sso-provider', p.provider);
        const left = el('span', 'gov-card-key', p.display_name || p.provider);
        row.appendChild(left);
        const badge = el('span', `gov-pill ${healthClass(p.auth_status)}`, p.auth_status);
        badge.setAttribute('data-sso-state', p.auth_status);
        row.appendChild(badge);
        vbSec.appendChild(row);
        if (p.principal || p.context || p.account_id) {
          const metaLine = [p.principal, p.account_id, p.context].filter(Boolean).join(' · ');
          vbSec.appendChild(el('div', 'gov-subline mono', metaLine));
        }
      }
    }
    body.appendChild(vbSec);


    const del = sdlc.delivery;
    const delSec = el('section', 'ext-section');
    delSec.setAttribute('data-delivery-section', 'true');
    const delHead = el('div', 'gov-chasm-head');
    delHead.appendChild(el('span', 'pop-label', `BYO Delivery Plane (${del.adapters.length} adapters)`));
    const modePill = el('span', `gov-pill ${del.effective_mode === 'observe_only' ? 'is-muted' : 'is-warn'} mono`, del.effective_mode);
    modePill.setAttribute('data-delivery-mode', del.effective_mode);
    delHead.appendChild(modePill);
    delSec.appendChild(delHead);

    const policyLine = [
      `mutations: ${del.mutations_allowed && !remoteReadOnly ? 'enabled' : 'blocked'}`,
      `hooks: ${del.hooks_allowed && !remoteReadOnly ? 'enabled' : 'paused'}`,
      `receipts: ${del.receipts.length} (${del.chain_valid ? 'chain valid' : 'chain invalid'})`,
    ].join(' · ');
    delSec.appendChild(el('div', 'gov-subline mono', policyLine));
    if (del.kill_switch_active) {
      delSec.appendChild(el('div', 'gov-blocker-line', 'Delivery kill-switch active: all mutating delivery actions halted.'));
    }

    for (const ad of del.adapters) {
      const card = el('div', 'gov-item-card');
      card.setAttribute('data-delivery-adapter', String(ad.id || ''));
      const top = el('div', 'gov-item-top');
      top.appendChild(el('span', 'gov-item-title', ad.display_name || ad.id));
      top.appendChild(el('span', `gov-pill ${healthClass(ad.status)}`, `${ad.category || 'delivery'} · ${ad.status || 'observe_only'}`));
      card.appendChild(top);
      delSec.appendChild(card);
    }
    body.appendChild(delSec);

    drawerExtensions.appendChild(body);
  }

  function openExtensionsDrawer(open) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'extensions' : null);
    uiState.extensionsOpen = next;
    if (uiState.extensionsOpen) renderExtensionsDrawer();
    syncOverlayVisibility();
  }





  function executeUniverseAction(action) {
    if (!action || typeof action !== 'object') return;
    switch (action.type) {
      case 'apply_role':
        applyRolePerspectiveUI(action.roleId);
        break;
      case 'apply_permalink':
        store.applyPerspectivePermalink(action.permalink);
        renderRolePerspectivePopover();
        break;
      case 'select_component': {
        const compId = action.componentId;
        if (compId) {
          if (store.scaleMode === 'galaxy' && store.model) store.setScaleMode('repo');
          store.selectSubject('component_node', compId, store.activePaneId);
        }
        break;
      }
      case 'select_epoch':
        if (action.epochId) {
          if (store.scaleMode === 'galaxy' && store.model) store.setScaleMode('repo');
          store.setPaneRepresentation(store.activePaneId, 'spacetime');
          store.setPaneEpoch(store.activePaneId, action.epochId);
        }
        break;
      case 'toggle_overlay_and_focus':
        if (action.overlay) store.setSDLCOverlays({ [action.overlay]: true });
        if (action.componentId) {
          if (store.scaleMode === 'galaxy' && store.model) store.setScaleMode('repo');
          store.selectSubject('component_node', action.componentId, store.activePaneId);
        }
        break;
      case 'open_governance':
        openGovernanceSummary();
        break;
      case 'open_extensions':
        openExtensionsDrawer(true);
        break;
      case 'open_pr_workbench':
        openPRWorkbench(true);
        break;
      case 'enter_constellation':
        enterCompanyConstellation({ openMatrix: true });
        break;
      default:
        break;
    }
  }

  async function applyRolePerspectiveUI(roleId) {
    const spec = store.applyRolePerspective(roleId);
    if (!spec) return null;
    const myGen = ++companyConstellationGen;
    const startRepoId = store.activeRepoId || '';
    if (spec.default_scale === 'galaxy') {
      if (hasFleetConstellationBacking() && !store.fleetConstellation) {
        await store.loadFleetConstellation();
      }
      if (myGen !== companyConstellationGen || (store.scaleMode === 'repo' && (store.activeRepoId || '') !== startRepoId)) {
        return spec;
      }
      store.setScaleMode('galaxy');
      uiState.companyMatrixOpen = Boolean(hasFleetConstellationBacking() && store.fleetConstellation);
      renderCompanyConstellationPanel();
    } else {
      uiState.companyMatrixOpen = false;
    }
    renderChromePills();
    renderRolePerspectivePopover();
    syncOverlayVisibility();
    return spec;
  }

  function canCreatePerspectivePermalink() {
    return store.adapter?.transientRepository !== true &&
      store.adapter?.getCapabilities?.()?.transientRepository !== true;
  }

  function getCurrentPerspectivePermalink() {
    return canCreatePerspectivePermalink() ? store.buildCurrentPermalink() : null;
  }

  function renderRolePerspectivePopover() {
    if (!popoverRolePerspective || !uiState.roleMenuOpen) return;
    popoverRolePerspective.replaceChildren();
    const activeRoleId = store.activeRolePerspective || 'engineer';
    const currentLink = getCurrentPerspectivePermalink();

    const head = el('div', 'pop-header');
    head.appendChild(el('span', 'pop-title', currentLink ? 'Role Perspectives & Permalinks' : 'Role Perspectives'));
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close role perspectives');
    closeBtn.addEventListener('click', () => openRoleMenu(false));
    head.appendChild(closeBtn);
    popoverRolePerspective.appendChild(head);

    const roleSec = el('div', 'pop-section');
    roleSec.appendChild(el('div', 'pop-label', 'Role-Adaptive Presets (1-Click)'));
    const roleList = el('div', 'role-preset-list');
    for (const rp of ROLE_PERSPECTIVES) {
      const isAct = rp.id === activeRoleId;
      const btn = el('button', `role-preset-btn${isAct ? ' is-active' : ''}`);
      btn.type = 'button';
      btn.dataset.rolePreset = rp.id;
      btn.setAttribute('aria-pressed', String(isAct));
      const top = el('div', 'item-top');
      top.appendChild(el('span', 'item-name', rp.label));
      top.appendChild(el('span', `gov-pill ${isAct ? 'is-accent' : 'is-muted'} mono`, rp.shortLabel));
      btn.appendChild(top);
      btn.appendChild(el('div', 'gov-subline', rp.summary));
      btn.addEventListener('click', () => {
        applyRolePerspectiveUI(rp.id);
        openRoleMenu(false);
      });
      roleList.appendChild(btn);
    }
    roleSec.appendChild(roleList);
    popoverRolePerspective.appendChild(roleSec);


    const savedSec = el('div', 'pop-section');
    savedSec.appendChild(el('div', 'pop-label', 'Saved Perspectives'));
    const chipWrap = el('div', 'amnion-suggestions');
    for (const sp of SAVED_PERSPECTIVE_PRESETS) {
      const chip = el('button', 'amnion-chip', sp.label);
      chip.type = 'button';
      chip.dataset.savedPerspective = sp.id;
      chip.title = sp.description;
      chip.addEventListener('click', async () => {
        const link = serializePerspectivePermalink(sp.state);
        if (sp.state.scale === 'galaxy' && !store.fleetConstellation) {
          await store.loadFleetConstellation();
        }
        store.applyPerspectivePermalink(link.canonical_hash);
        if (sp.state.scale === 'galaxy') {
          uiState.companyMatrixOpen = true;
          renderCompanyConstellationPanel();
        }
        openRoleMenu(false);
      });
      chipWrap.appendChild(chip);
    }
    for (const custom of store.savedPerspectives || []) {
      const chip = el('button', 'amnion-chip is-custom', custom.name);
      chip.type = 'button';
      chip.dataset.customPerspective = custom.id;
      chip.addEventListener('click', () => {
        store.applyPerspectivePermalink(custom.permalink);
        openRoleMenu(false);
      });
      chipWrap.appendChild(chip);
    }
    savedSec.appendChild(chipWrap);


    popoverRolePerspective.appendChild(savedSec);
    if (!currentLink) return;

    const linkRow = el('div', 'permalink-bar');
    linkRow.setAttribute('data-secret-free', 'true');
    const permBar = createMachinedCopyBar({
      doc,
      win,
      text: currentLink.canonical_hash,
      kind: 'receipt',
      compact: true,
      codeClass: 'permalink-code',
      buttonLabel: 'Copy Link',
      copiedLabel: 'Copied',
      buttonDataset: { perspectiveAction: 'copy_permalink' },
      canCopy: () => canCreatePerspectivePermalink(),
      onCopy: (res) => {
        if (!canCreatePerspectivePermalink()) return;
        if (res?.ok && win?.history?.replaceState) {
          try { win.history.replaceState(null, '', currentLink.canonical_hash); } catch {}
        }
        uiState.permalinkNotice = res?.ok ? 'Copied secret-free perspective permalink.' : currentLink.canonical_hash;
        renderRolePerspectivePopover();
      },
    });
    linkRow.appendChild(permBar);

    const saveBtn = el('button', 'ghost-btn', 'Bookmark');
    saveBtn.type = 'button';
    saveBtn.dataset.perspectiveAction = 'bookmark_perspective';
    saveBtn.addEventListener('click', () => {
      if (!canCreatePerspectivePermalink()) return;
      store.saveCustomPerspective(`${store.getActiveRolePerspective().label} View`);
      uiState.permalinkNotice = 'Saved perspective bookmark (session memory, zero local storage).';
      renderRolePerspectivePopover();
    });
    linkRow.appendChild(saveBtn);
    savedSec.appendChild(linkRow);

    if (uiState.permalinkNotice) {
      savedSec.appendChild(el('div', 'gov-subline', uiState.permalinkNotice));
    }
  }

  function openRoleMenu(open) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'roleMenu' : null);
    uiState.roleMenuOpen = next;
    if (uiState.roleMenuOpen) renderRolePerspectivePopover();
    syncOverlayVisibility();
  }





  function renderIntentPlaneDrawer() {
    if (!drawerIntentPlane || !uiState.intentPlaneOpen) return;
    drawerIntentPlane.replaceChildren();
    const model = store.model;
    const remoteReadOnly = Boolean(store.isRemoteReadOnly?.());
    const canSubmit = Boolean(store.canSubmitIntentIntake?.());
    const pipeline = buildPipelineIntentRecords(model);

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Pipeline-Native Intent Plane'));
    if (remoteReadOnly) {
      const roBadge = el('span', 'gov-pill is-warn', 'Remote Read-Only');
      roBadge.setAttribute('data-remote-read-only', 'true');
      titleWrap.appendChild(roBadge);
    }
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close Intent Plane');
    closeBtn.addEventListener('click', () => openIntentPlane(false));
    head.appendChild(closeBtn);
    drawerIntentPlane.appendChild(head);

    const boundary = el(
      'div',
      'sdlc-authority-note',
      'Compatible with decapod.intent.intake.v1 (GitHub Issues, Jira, Linear, GitLab, Shortcut, Manual, Amnion). Read-only observation never establishes proof.',
    );
    boundary.setAttribute('data-grants-readiness', 'false');
    drawerIntentPlane.appendChild(boundary);

    const body = el('div', 'ext-drawer-body');


    const provSec = el('section', 'ext-section');
    provSec.appendChild(el('div', 'pop-label', `Intent Intake Providers (${INTENT_INTAKE_PROVIDERS.length})`));
    const provRow = el('div', 'day0-chip-row');
    for (const p of INTENT_INTAKE_PROVIDERS) {
      const chip = el('span', 'day0-chip mono', p.label);
      chip.dataset.intakeProvider = p.id;
      provRow.appendChild(chip);
    }
    provSec.appendChild(provRow);
    body.appendChild(provSec);


    if (canSubmit) {
      const formSec = el('section', 'ext-section');
      formSec.appendChild(el('div', 'pop-label', 'Submit New Intent (Loopback Session-Gated)'));
      const form = el('form', 'intent-intake-form');
      form.dataset.intentSubmitForm = 'true';

      const provSel = el('select', 'estate-search-input');
      provSel.setAttribute('aria-label', 'Intent intake source');
      for (const p of INTENT_INTAKE_PROVIDERS) {
        const opt = el('option', '', p.label);
        opt.value = p.id;
        provSel.appendChild(opt);
      }
      form.appendChild(provSel);

      const titleIn = el('input', 'estate-search-input');
      titleIn.type = 'text';
      titleIn.placeholder = 'Engineering intent prompt or ticket title...';
      titleIn.setAttribute('aria-label', 'Intent title');
      form.appendChild(titleIn);

      const refIn = el('input', 'estate-search-input');
      refIn.type = 'text';
      refIn.placeholder = 'Optional external ref (e.g. GH-262, LIN-41, JIRA-18)...';
      refIn.setAttribute('aria-label', 'External reference');
      form.appendChild(refIn);

      const submitBtn = el('button', 'primary-btn', uiState.intentBusy ? 'Submitting...' : 'Submit Intent');
      submitBtn.type = 'submit';
      submitBtn.disabled = uiState.intentBusy;
      submitBtn.dataset.intentAction = 'submit';
      form.appendChild(submitBtn);

      form.addEventListener('submit', async (ev) => {
        ev.preventDefault();
        if (!titleIn.value.trim() || uiState.intentBusy) return;
        uiState.intentBusy = true;
        uiState.intentNotice = '';
        renderIntentPlaneDrawer();
        try {
          const res = await store.submitIntentIntake({
            title: titleIn.value,
            sourceProvider: provSel.value,
            externalRef: refIn.value,
          });
          uiState.intentNotice = res.ok
            ? `Intent queued (${res.source_provider}${res.external_ref ? ` · ${res.external_ref}` : ''}).`
            : (res.message || res.error || 'Submission blocked.');
        } finally {
          uiState.intentBusy = false;
          renderIntentPlaneDrawer();
        }
      });
      formSec.appendChild(form);
      if (uiState.intentNotice) {
        formSec.appendChild(el('div', 'ext-notice', uiState.intentNotice));
      }
      body.appendChild(formSec);
    } else if (remoteReadOnly) {
      const guard = el('div', 'ext-remote-guard', 'Remote read-only mode: intent intake submission requires local loopback session authentication.');
      guard.setAttribute('data-remote-guarded', 'true');
      body.appendChild(guard);
    }


    const flowSec = el('section', 'ext-section');
    flowSec.appendChild(el('div', 'pop-label', `Intent-to-Proof Custody Flow (${pipeline.items.length} · ${pipeline.status})`));
    if (pipeline.items.length === 0) {
      flowSec.appendChild(el('p', 'dim', 'No active plans or linked tasks observed in this repository yet.'));
    } else {
      for (const item of pipeline.items) {
        const card = el('div', 'gov-item-card');
        card.dataset.intentItem = item.id;
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', item.title));
        const stCls = item.stage === 'verified' ? 'is-ok' : (item.stage === 'executing' ? 'is-accent' : 'is-warn');
        top.appendChild(el('span', `gov-pill ${stCls}`, `${item.source_provider} · ${item.stage}`));
        card.appendChild(top);
        if (item.external_ref) {
          card.appendChild(el('div', 'gov-subline mono', `External Ref: ${item.external_ref}`));
        }
        card.appendChild(el('div', 'gov-subline mono', `Execution: ${item.execution_state} · Specs: ${item.spec_state}`));
        card.appendChild(el('div', 'gov-subline mono', `Proof custody: ${item.proof_denominator} (${item.proof_posture})`));
        flowSec.appendChild(card);
      }
    }
    body.appendChild(flowSec);
    drawerIntentPlane.appendChild(body);
  }

  function openIntentPlane(open) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'intentPlane' : null);
    uiState.intentPlaneOpen = next;
    if (uiState.intentPlaneOpen) renderIntentPlaneDrawer();
    syncOverlayVisibility();
  }





  function renderPRWorkbenchDrawer() {
    if (!drawerPRWorkbench || !uiState.prWorkbenchOpen) return;
    drawerPRWorkbench.replaceChildren();
    const wb = store.prWorkbench;
    const remoteReadOnly = Boolean(store.isRemoteReadOnly?.() || wb?.remote_view_read_only);

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Agent-PR Review Workbench'));
    if (remoteReadOnly) {
      const roBadge = el('span', 'gov-pill is-warn', 'Remote Read-Only Preview');
      roBadge.setAttribute('data-remote-read-only', 'true');
      titleWrap.appendChild(roBadge);
    }
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close PR Review Workbench');
    closeBtn.addEventListener('click', () => openPRWorkbench(false));
    head.appendChild(closeBtn);
    drawerPRWorkbench.appendChild(head);

    const boundary = el(
      'div',
      'sdlc-authority-note',
      wb?.authority_boundary || 'Read-only evidence review workbench (grants_readiness=false). Never bypasses Decapod validation gates.',
    );
    boundary.setAttribute('data-grants-readiness', 'false');
    drawerPRWorkbench.appendChild(boundary);

    const body = el('div', 'ext-drawer-body');
    if (uiState.prWorkbenchBusy && !wb) {
      body.appendChild(el('p', 'dim', 'Loading candidate blast radius, living-spec diff, and proof denominators...'));
      drawerPRWorkbench.appendChild(body);
      return;
    }
    if (!wb) {
      body.appendChild(el('p', 'dim', 'PR Review Workbench telemetry is unavailable for this repository adapter.'));
      drawerPRWorkbench.appendChild(body);
      return;
    }


    const ancSec = el('section', 'ext-section');
    ancSec.setAttribute('data-workbench-anchors', 'true');
    ancSec.appendChild(el('div', 'pop-label', `Revision Anchors (${wb.diff_status || 'observed'})`));
    const fmtAnc = (a) => [
      a?.branch || a?.ref_label || 'ref',
      String(a?.commit_sha || 'unobserved').slice(0, 12),
      a?.hash_alg || '',
      a?.tag ? `tag:${a.tag}` : '',
    ].filter(Boolean).join(' · ');
    ancSec.appendChild(el('div', 'gov-subline mono', `Candidate: ${fmtAnc(wb.candidate_anchor)}`));
    ancSec.appendChild(el('div', 'gov-subline mono', `Base:      ${fmtAnc(wb.base_anchor)}`));
    body.appendChild(ancSec);


    const br = wb.blast_radius || {};
    const brSec = el('section', 'ext-section');
    brSec.setAttribute('data-workbench-blast-radius', 'true');
    const brHead = el('div', 'gov-chasm-head');
    brHead.appendChild(el('span', 'pop-label', `Structural Blast Radius (${(br.touched_components || []).length} comps)`));
    const hlBtn = el('button', 'ghost-btn', 'Highlight on Mesh');
    hlBtn.type = 'button';
    hlBtn.dataset.workbenchAction = 'highlight_blast_radius';
    hlBtn.addEventListener('click', () => {
      store.highlightPRBlastRadiusOnMesh();
    });
    brHead.appendChild(hlBtn);
    brSec.appendChild(brHead);

    brSec.appendChild(el('div', 'gov-subline mono', `Files: ${(br.touched_files || []).length} (+${br.total_additions || 0} / -${br.total_deletions || 0}) · Callers: ${(br.transitive_callers || []).length} · Callees: ${(br.transitive_callees || []).length}`));
    if ((br.touched_components || []).length > 0) {
      const chips = el('div', 'day0-chip-row');
      for (const comp of br.touched_components) {
        const btn = el('button', 'day0-chip is-stack mono', comp);
        btn.type = 'button';
        btn.addEventListener('click', () => {
          store.selectSubject('component_node', comp, store.activePaneId);
        });
        chips.appendChild(btn);
      }
      brSec.appendChild(chips);
    }
    if ((br.affected_migrations || []).length > 0) {
      for (const mig of br.affected_migrations) {
        const cls = mig.classification === 'breaking_wire_or_lock' ? 'is-danger' : 'is-ok';
        const row = el('div', 'gov-card-row');
        row.appendChild(el('span', 'gov-card-key mono', mig.path));
        const pill = el('span', `gov-pill ${cls}`, mig.classification);
        pill.dataset.migrationClass = mig.classification;
        row.appendChild(pill);
        brSec.appendChild(row);
      }
    }
    const traj = br.trajectory_coverage || {};
    if (traj.observed) {
      const gapCount = (traj.modified_without_inspection || []).length;
      brSec.appendChild(el(
        'div',
        gapCount > 0 ? 'gov-blocker-line mono' : 'gov-subline mono',
        `Trajectory: ${(traj.inspected_files || []).length} inspected / ${(traj.modified_files || []).length} modified (${gapCount} modified without inspection)`,
      ));
    }
    body.appendChild(brSec);


    const ls = wb.living_specs || {};
    const lsSec = el('section', 'ext-section');
    lsSec.setAttribute('data-workbench-specs', 'true');
    const lsTop = el('div', 'gov-item-top');
    lsTop.appendChild(el('span', 'pop-label', 'Living-Spec Material Diff'));
    lsTop.appendChild(el('span', `gov-pill ${ls.material_changed ? 'is-ok' : (ls.fingerprint_only_risk ? 'is-danger' : 'is-warn')}`, ls.material_changed ? 'Material Updated' : (ls.fingerprint_only_risk ? 'Fingerprint Only Risk' : 'Unchanged')));
    lsSec.appendChild(lsTop);
    lsSec.appendChild(el('div', 'gov-subline mono', `spec_material_hash: ${String(ls.spec_material_hash || 'unobserved').slice(0, 24)}`));
    for (const sf of (ls.spec_files || []).filter((x) => x.changed)) {
      lsSec.appendChild(el('div', 'gov-subline mono', `${sf.path} (+${sf.additions}/-${sf.deletions}) · prose_changed=${sf.material_prose_changed}`));
    }
    body.appendChild(lsSec);


    const pc = wb.proof_checklist || {};
    const pcSec = el('section', 'ext-section');
    pcSec.setAttribute('data-workbench-proofs', 'true');
    const hasDenom = pc.applicable_total !== null && pc.applicable_total !== undefined;
    const denomText = hasDenom ? `${pc.applicable_verified}/${pc.applicable_total}` : 'unobserved';
    const pcTop = el('div', 'gov-item-top');
    pcTop.appendChild(el('span', 'pop-label', 'Candidate Proof Checklist'));
    pcTop.appendChild(el('span', `gov-pill ${pc.posture === 'exact_head_verified' ? 'is-ok' : (pc.posture === 'unobserved' ? 'is-muted' : 'is-warn')} mono`, `${denomText} · ${pc.posture || 'unobserved'}`));
    pcSec.appendChild(pcTop);
    pcSec.appendChild(el('div', 'gov-subline mono', `stale=${pc.stale_count || 0} · wrong_sha=${pc.wrong_candidate_count || 0} · contradicted=${pc.contradicted_count || 0} · cbom_weak=${pc.cbom_weak_findings || 0}`));
    for (const blk of pc.blockers || []) {
      pcSec.appendChild(el('div', 'gov-blocker-line mono', `Blocker: ${blk}`));
    }
    for (const assump of traj.unresolved_assumptions || []) {
      pcSec.appendChild(el('div', 'gov-subline', `Assumption: ${assump}`));
    }
    body.appendChild(pcSec);


    const rd = wb.review_disposition || {};
    const rdSec = el('section', 'ext-section');
    rdSec.setAttribute('data-workbench-disposition', 'true');
    rdSec.appendChild(el('div', 'pop-label', 'Cryptographic Review Disposition Preview'));
    const dispRow = el('div', 'day0-chip-row');
    for (const d of rd.supported_dispositions || ['Approve', 'RequestRevision', 'Escalate']) {
      const active = (rd.selected_disposition || uiState.prWorkbenchDisposition) === d;
      const btn = el('button', `mesh-lens-btn${active ? ' is-active' : ''}`, d);
      btn.type = 'button';
      btn.dataset.dispositionOption = d;
      btn.setAttribute('aria-pressed', String(active));
      btn.addEventListener('click', async () => {
        uiState.prWorkbenchDisposition = d;
        uiState.prWorkbenchBusy = true;
        renderPRWorkbenchDrawer();
        await store.loadPRWorkbench({ disposition: d });
        uiState.prWorkbenchBusy = false;
        renderPRWorkbenchDrawer();
      });
      dispRow.appendChild(btn);
    }
    rdSec.appendChild(dispRow);
    rdSec.appendChild(el('div', 'gov-subline mono', `Binding SHA-256: ${String(rd.binding_digest_sha256 || '').slice(0, 32)}...`));
    rdSec.appendChild(el('div', 'gov-subline mono', `Bound commit: ${String(rd.bound_commit_sha || '').slice(0, 12)} · tree: ${String(rd.bound_tree_sha || '').slice(0, 12)}`));
    rdSec.appendChild(el('div', 'gov-subline mono', `grants_readiness=false · bypasses_decapod_validate=false`));
    if (remoteReadOnly) {
      const guard = el('div', 'ext-remote-guard', 'Remote read-only mode: review dispositions are strictly read-only previews.');
      guard.setAttribute('data-remote-guarded', 'true');
      rdSec.appendChild(guard);
    } else if ((rd.approval_blocked_reasons || []).length > 0) {
      rdSec.appendChild(el('div', 'gov-blocker-line mono', `Blocked: ${rd.approval_blocked_reasons.join(', ')}`));
    }
    body.appendChild(rdSec);

    drawerPRWorkbench.appendChild(body);
  }

  async function openPRWorkbench(open, opts = {}) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'prWorkbench' : null);
    uiState.prWorkbenchOpen = next;
    if (next) {
      uiState.prWorkbenchBusy = true;
      renderPRWorkbenchDrawer();
      syncOverlayVisibility();
      await store.loadPRWorkbench({ disposition: opts.disposition || uiState.prWorkbenchDisposition, ...opts });
      uiState.prWorkbenchBusy = false;
      renderPRWorkbenchDrawer();
    }
    syncOverlayVisibility();
  }





  function formatConvergenceLabel(raw) {
    const key = String(raw || '').trim();
    switch (key) {
      case 'aligned': return 'Aligned';
      case 'aligned_head': return 'Aligned';
      case 'drifted_behind': return 'Drift behind HEAD';
      case 'stale_behind_head': return 'Stale behind HEAD';
      case 'verified_current': return 'Verified';
      case 'incompatible': return 'Incompatible';
      case 'unverified': return 'Unverified';
      case 'unobserved': return 'Unobserved';
      case 'observe_only': return 'Observe only';
      default: return key ? key.replace(/_/g, ' ') : 'Unobserved';
    }
  }

  function formatCleanRepoName(raw, fallback = '') {
    const candidate = String(raw || '').trim();
    const fb = String(fallback || '').trim();
    if (candidate && !/^checkout-[0-9a-f]{16,}$/i.test(candidate)) return candidate;
    if (fb && !/^checkout-[0-9a-f]{16,}$/i.test(fb)) return fb;
    if (/^checkout-[0-9a-f]{16,}$/i.test(candidate)) return `checkout-${candidate.slice(9, 17)}`;
    return candidate || fb || 'repository';
  }

  function renderCompanyConstellationPanel() {
    if (!companyConstellationPanel) return;
    const visible = Boolean(uiState.companyMatrixOpen && store.scaleMode === 'galaxy');
    companyConstellationPanel.classList.toggle('hidden', !visible);
    if (!visible) {
      companyConstellationPanel.replaceChildren();
      return;
    }

    companyConstellationPanel.replaceChildren();
    companyConstellationPanel.setAttribute('data-atomic-global-snapshot', 'false');
    companyConstellationPanel.setAttribute('data-grants-readiness', 'false');

    const fleet = store.fleetConstellation;
    const repoLabelById = new Map();
    const registerRepoLabel = (id, label) => {
      const k = String(id || '').trim();
      const v = String(label || '').trim();
      if (k && v && !/^checkout-[0-9a-f]{16,}$/i.test(v)) repoLabelById.set(k, v);
    };
    for (const r of fleet?.release_train_matrix?.rows || []) {
      registerRepoLabel(r.repo_id, r.name || r.repository);
    }
    for (const r of store.getConstellationRepos?.() || []) {
      const lbl = r.repository || r.github_slug || r.label || r.name;
      registerRepoLabel(r.repo_key, lbl);
      registerRepoLabel(r.repo_id, lbl);
      registerRepoLabel(r.id, lbl);
    }
    for (const r of store.estate || []) {
      const lbl = r.repository || r.github_slug || r.label || r.name;
      registerRepoLabel(r.repo_key, lbl);
      registerRepoLabel(r.repo_id, lbl);
      registerRepoLabel(r.id, lbl);
    }
    const resolveRepoName = (repoId) => repoLabelById.get(String(repoId || '').trim()) || formatCleanRepoName(repoId);

    const head = el('div', 'pop-header company-panel-head');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Company Tech-Stack & Repo-Group Constellation'));
    titleWrap.appendChild(el('span', 'gov-pill is-muted', 'Independent repo watermarks'));
    if (fleet?.single_repo_scoped) {
      const sc = el('span', 'gov-pill is-warn', 'Single-Repo Scoped');
      sc.setAttribute('data-single-repo-scoped', 'true');
      titleWrap.appendChild(sc);
    }
    head.appendChild(titleWrap);

    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close Company Constellation Panel');
    closeBtn.addEventListener('click', () => openCompanyMatrix(false));
    head.appendChild(closeBtn);
    companyConstellationPanel.appendChild(head);

    if (!fleet) {
      companyConstellationPanel.appendChild(el(
        'p',
        'dim',
        hasFleetConstellationBacking()
          ? 'Loading company constellation, cross-repo dependency ribbons, and Release-Train Matrix...'
          : 'Company Constellation Matrix is unavailable on this host adapter.',
      ));
      return;
    }

    if (fleet.scope_disclosure) {
      companyConstellationPanel.appendChild(el('div', 'ext-remote-guard', fleet.scope_disclosure));
    }

    const body = el('div', 'company-panel-body');


    const ctrlRow = el('div', 'company-ctrl-row');
    if ((fleet.groups || []).length > 0) {
      const grpWrap = el('div', 'day0-chip-row');
      for (const g of fleet.groups) {
        const active = !store.activeFleetGroup || store.activeFleetGroup === g.id;
        const repoUnit = g.repo_ids.length === 1 ? 'repo' : 'repos';
        const gBtn = el('button', `mesh-lens-btn${active ? ' is-active' : ''}`, `${g.name} · ${g.repo_ids.length} ${repoUnit} · ${formatConvergenceLabel(g.ceiling_state)}`);
        gBtn.type = 'button';
        gBtn.dataset.constellationGroup = g.id;
        gBtn.addEventListener('click', async () => {
          store.setActiveFleetGroup(g.id);
          await store.loadFleetConstellation({ group: g.id });
          renderCompanyConstellationPanel();
        });
        grpWrap.appendChild(gBtn);
      }
      ctrlRow.appendChild(grpWrap);
    }

    const ovRow = el('div', 'day0-chip-row');
    for (const ov of fleet.fleet_overlays || []) {
      const active = store.activeFleetOverlay === ov.overlay_id;
      const cleanOvLabel = String(ov.label || '').replace(/\s*\(null_never_zero\)/gi, '');
      const countText = ov.unobserved_count > 0
        ? `${ov.observed_count} observed · ${ov.unobserved_count} unobserved`
        : `${ov.observed_count} observed`;
      const oBtn = el('button', `mesh-lens-btn sdlc-chip${active ? ' is-active' : ''}`, `${cleanOvLabel} (${countText})`);
      oBtn.type = 'button';
      oBtn.dataset.fleetOverlay = ov.overlay_id;
      oBtn.addEventListener('click', () => {
        store.setActiveFleetOverlay(ov.overlay_id);
        renderCompanyConstellationPanel();
      });
      ovRow.appendChild(oBtn);
    }
    ctrlRow.appendChild(ovRow);
    body.appendChild(ctrlRow);


    const matrix = fleet.release_train_matrix;
    if (matrix && (matrix.rows || []).length > 0) {
      const matSec = el('section', 'ext-section');
      matSec.setAttribute('data-release-train-matrix', 'true');
      const matHead = el('div', 'gov-item-top');
      matHead.appendChild(el('span', 'pop-label', `Release-Train Convergence Matrix (${matrix.rows.length} repos)`));
      const overallPill = el('span', `gov-pill ${convergenceTone(matrix.overall_ceiling_state)}`, `Status: ${formatConvergenceLabel(matrix.overall_ceiling_state)}`);
      overallPill.dataset.overallCeiling = matrix.overall_ceiling_state;
      matHead.appendChild(overallPill);
      matSec.appendChild(matHead);

      const tblWrap = el('div', 'rt-matrix-scroll');
      const tbl = el('table', 'rt-matrix-table');
      const thead = el('thead');
      const hr = el('tr');
      hr.appendChild(el('th', '', 'Repository'));
      hr.appendChild(el('th', '', 'Posture'));
      for (const col of matrix.columns || []) {
        const th = el('th', '');
        th.appendChild(el('div', '', col.label));
        th.appendChild(el('div', 'rt-col-ceil', formatConvergenceLabel(col.ceiling_state)));
        hr.appendChild(th);
      }
      thead.appendChild(hr);
      tbl.appendChild(thead);

      const tbody = el('tbody');
      for (const row of matrix.rows) {
        const tr = el('tr');
        tr.dataset.matrixRepo = row.repo_id;
        const repoTd = el('td', 'rt-repo-cell');
        const drillBtn = el('button', 'rt-repo-btn', row.name || resolveRepoName(row.repo_id));
        drillBtn.type = 'button';
        drillBtn.addEventListener('click', () => {
          uiState.companyMatrixOpen = false;
          activateRepositorySelection(row.repo_id, { repo_key: row.repo_id, repository: row.name });
        });
        repoTd.appendChild(drillBtn);
        const anc = row.anchor || {};
        repoTd.appendChild(el('div', 'gov-subline mono', `${anc.branch || 'main'} · ${String(anc.commit_sha || '').slice(0, 8)}${anc.tag ? ` · ${anc.tag}` : ''}`.trim()));
        tr.appendChild(repoTd);

        const ceilTd = el('td');
        const ceilPill = el('span', `gov-pill ${convergenceTone(row.row_ceiling_state)}`, formatConvergenceLabel(row.row_ceiling_state));
        ceilPill.dataset.rowCeiling = row.row_ceiling_state;
        ceilTd.appendChild(ceilPill);
        tr.appendChild(ceilTd);

        for (const cell of row.cells || []) {
          const td = el('td', `rt-cell is-${cell.convergence_state}`);
          td.dataset.cellState = cell.convergence_state;
          const valText = cell.unobserved
            ? 'Unobserved'
            : (cell.version_or_tag || formatConvergenceLabel(cell.convergence_state));
          td.appendChild(el('div', 'rt-cell-val', valText));
          if (cell.provenance_file) {
            td.appendChild(el('div', 'rt-cell-prov mono', `${cell.provenance_file}:${cell.provenance_line || 1}`));
          } else if (cell.detail) {
            td.appendChild(el('div', 'rt-cell-prov', formatConvergenceLabel(cell.detail)));
          }
          tr.appendChild(td);
        }
        tbody.appendChild(tr);
      }
      tbl.appendChild(tbody);
      tblWrap.appendChild(tbl);
      matSec.appendChild(tblWrap);
      body.appendChild(matSec);
    }


    const ribSec = el('section', 'ext-section');
    ribSec.setAttribute('data-constellation-ribbons', 'true');
    ribSec.appendChild(el('div', 'pop-label', `Cross-Repo Dependency Ribbons (${(fleet.ribbons || []).length})`));
    if ((fleet.ribbons || []).length === 0) {
      ribSec.appendChild(el('p', 'dim', 'No cross-repo dependency ribbons observed in current scope.'));
    } else {
      for (const rib of fleet.ribbons) {
        const card = el('div', 'gov-item-card');
        card.dataset.ribbonState = rib.convergence_state;
        card.dataset.fromRepoId = rib.from_repo_id || '';
        card.dataset.toRepoId = rib.to_repo_id || '';
        const top = el('div', 'gov-item-top');
        const fromLabel = resolveRepoName(rib.from_repo_id);
        const toLabel = resolveRepoName(rib.to_repo_id);
        top.appendChild(el('span', 'gov-item-title', `${fromLabel} \u2192 ${toLabel} · ${rib.contract_name}`));
        top.appendChild(el('span', `gov-pill ${convergenceTone(rib.convergence_state)}`, formatConvergenceLabel(rib.convergence_state)));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline', rib.drift_summary || `${String(rib.kind || '').replace(/_/g, ' ')} (${String(rib.provenance_source || '').replace(/_/g, ' ')})`));
        if (rib.boundary_component) {
          const portalBtn = el('button', 'ghost-btn', `Inspect Boundary Portal (${rib.boundary_component})`);
          portalBtn.type = 'button';
          portalBtn.addEventListener('click', async () => {
            uiState.companyMatrixOpen = false;
            await activateRepositorySelection(rib.from_repo_id);
            store.selectSubject('component_node', rib.boundary_component, store.activePaneId);
          });
          card.appendChild(portalBtn);
        }
        ribSec.appendChild(card);
      }
    }
    body.appendChild(ribSec);


    const activeOvSeries = (fleet.fleet_overlays || []).find((o) => o.overlay_id === store.activeFleetOverlay) || (fleet.fleet_overlays || [])[0];
    if (activeOvSeries) {
      const ovSec = el('section', 'ext-section');
      const cleanSeriesLabel = String(activeOvSeries.label || '').replace(/\s*\(null_never_zero\)/gi, '');
      ovSec.appendChild(el('div', 'pop-label', `Active Overlay: ${cleanSeriesLabel}`));
      for (const v of activeOvSeries.values || []) {
        const row = el('div', 'gov-card-row');
        row.appendChild(el('span', 'gov-card-key', resolveRepoName(v.repo_id)));
        const stCls = v.status === 'observed' ? 'is-ok' : (v.status === 'unobserved' ? 'is-muted' : 'is-warn');
        row.appendChild(el('span', `gov-pill ${stCls}`, v.value === null || v.value === undefined ? 'null (unobserved)' : v.label));
        ovSec.appendChild(row);
      }
      body.appendChild(ovSec);
    }

    if ((fleet.agent_fleet_overlay || []).length > 0) {
      const afSec = el('section', 'ext-section');
      afSec.setAttribute('data-agent-fleet-overlay', 'true');
      afSec.appendChild(el('div', 'pop-label', `Agent Fleet Overlay (${fleet.summary?.active_agents_total || 0} active agents)`));
      for (const a of fleet.agent_fleet_overlay) {
        const row = el('div', 'gov-card-row');
        row.appendChild(el('span', 'gov-card-key', `${resolveRepoName(a.repo_id)} (${String(a.anchor?.commit_sha || '').slice(0, 8)})`));
        row.appendChild(el('span', 'gov-pill is-accent mono', `${a.active_agent_count} agents · ${a.active_lease_count} leases · ${a.open_tasks_count} open`));
        afSec.appendChild(row);
      }
      body.appendChild(afSec);
    }

    const provenanceNote = el(
      'div',
      'company-provenance-foot mono',
      `Provenance: each repository is independently anchored (atomic_global_snapshot: false · advisory read-only · unobserved values are never coerced to zero).`,
    );
    provenanceNote.title = fleet.non_atomic_disclosure || 'Each repository is independently anchored (atomic_global_snapshot: false).';
    body.appendChild(provenanceNote);

    companyConstellationPanel.appendChild(body);
  }

  function convergenceTone(state) {
    if (state === 'aligned') return 'is-ok';
    if (state === 'incompatible') return 'is-danger';
    if (state === 'drifted_behind' || state === 'unverified') return 'is-warn';
    return 'is-muted';
  }

  async function openCompanyMatrix(open) {
    const next = Boolean(open);
    const myGen = ++companyConstellationGen;
    const startRepoId = store.activeRepoId || '';
    uiState.companyMatrixOpen = next;
    if (next) {
      if (!store.fleetConstellation) {
        await store.loadFleetConstellation();
      }
      if (myGen !== companyConstellationGen || (store.scaleMode === 'repo' && (store.activeRepoId || '') !== startRepoId)) {
        return;
      }
      if (store.scaleMode !== 'galaxy') {
        store.setScaleMode('galaxy');
      }
      renderCompanyConstellationPanel();
    } else {
      renderCompanyConstellationPanel();
    }
    syncOverlayVisibility();
  }

  async function enterCompanyConstellation(opts = {}) {
    const myGen = ++companyConstellationGen;
    const startRepoId = store.activeRepoId || '';
    if (hasFleetConstellationBacking()) {
      await store.loadFleetConstellation({ group: opts.group || '', repos: opts.repos || [] });
    }
    if (myGen !== companyConstellationGen || (store.scaleMode === 'repo' && (store.activeRepoId || '') !== startRepoId)) {
      return store.fleetConstellation;
    }
    store.setScaleMode('galaxy');
    uiState.companyMatrixOpen = Boolean(opts.openMatrix !== false && hasFleetConstellationBacking() && store.fleetConstellation);
    renderCompanyConstellationPanel();
    renderChromePills();
    syncOverlayVisibility();
    return store.fleetConstellation;
  }





  function formatU64OrUnobserved(v) {
    if (v === null || v === undefined || v === '') return 'unobserved';
    return String(v);
  }

  function complianceVerdictTone(verdict) {
    if (verdict === 'Satisfied') return 'is-ok';
    if (verdict === 'Partial') return 'is-warn';
    if (verdict === 'Unsatisfied') return 'is-danger';
    return 'is-muted';
  }

  function makeWave3BTabs(tabs, activeId, onSelect) {
    const bar = el('div', 'wave3b-tabbar');
    bar.setAttribute('role', 'tablist');
    const scopeKey = `wave3b:${tabs.map((t) => t.id).join('|')}`;
    let activeBtn = null;
    for (const t of tabs) {
      const isAct = activeId === t.id;
      const btn = el('button', `wave3b-tab-btn${isAct ? ' is-active' : ''}`, t.label);
      btn.type = 'button';
      btn.setAttribute('role', 'tab');
      btn.dataset.cockpitTab = t.id;
      btn.setAttribute('aria-selected', String(isAct));
      btn.addEventListener('click', () => onSelect(t.id));
      bar.appendChild(btn);
      if (isAct) activeBtn = btn;
    }
    if (typeof win?.requestAnimationFrame === 'function') {
      win.requestAnimationFrame(() => glidingPills.sync(bar, activeBtn, { scopeKey, doc }));
    } else {
      glidingPills.sync(bar, activeBtn, { scopeKey, doc, immediate: true });
    }
    return bar;
  }


  function renderSecurityLensDrawer() {
    if (!drawerSecurityLens) return;
    drawerSecurityLens.replaceChildren();
    drawerSecurityLens.setAttribute('data-zero-secret-values', 'true');
    drawerSecurityLens.setAttribute('data-grants-readiness', 'false');
    drawerSecurityLens.setAttribute('data-lens-tab', uiState.securityLensTab);

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Security Lenses'));
    titleWrap.appendChild(el('span', 'gov-pill is-ok mono', 'zero_secret_values=true'));
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close Security Lenses');
    closeBtn.addEventListener('click', () => openSecurityLens(false));
    head.appendChild(closeBtn);
    drawerSecurityLens.appendChild(head);

    const data = store.securityLens;
    if (uiState.securityLensBusy && !data) {
      drawerSecurityLens.appendChild(el('p', 'dim', 'Loading Secret/IAM topology, Post-Quantum CBOM Frontier, 6-Hop Supply Chain, and Data Lineage...'));
      return;
    }
    if (!data) {
      drawerSecurityLens.appendChild(el('p', 'dim', 'Security Lenses unavailable on this host adapter.'));
      return;
    }

    drawerSecurityLens.appendChild(el('div', 'sdlc-authority-note', data.authority_boundary || 'Read-only metadata projection (grants_readiness=false, zero_secret_values=true).'));
    const anc = data.anchor || {};
    drawerSecurityLens.appendChild(el('div', 'gov-subline mono', `Anchor: ${anc.repo_id || data.repository || ''} @ ${String(anc.commit_sha || '').slice(0, 12)} (${anc.hash_alg || 'sha1'}) · ${anc.branch || 'main'}`));

    drawerSecurityLens.appendChild(makeWave3BTabs([
      { id: 'secrets', label: 'Secrets & IAM' },
      { id: 'cbom', label: 'PQ CBOM' },
      { id: 'supply_chain', label: '6-Hop CVE' },
      { id: 'data_lineage', label: 'Data Lineage' },
    ], uiState.securityLensTab, (nextTab) => {
      uiState.securityLensTab = nextTab;
      renderSecurityLensDrawer();
    }));

    const body = el('div', 'ext-body');
    const tab = uiState.securityLensTab;

    if (tab === 'secrets') {
      const st = data.secret_topology || {};
      const sum = st.summary || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-security-secrets', 'true');
      sec.appendChild(el('div', 'pop-label', `Secret & IAM Blast-Radius (${st.schema_version || 'darkmatter.secret_topology.v1'})`));
      sec.appendChild(el('div', 'gov-subline mono', `slots=${sum.slots_count || 0} · stores=${sum.stores_count || 0} · over_scoped=${sum.over_scoped_count || 0} · missing_target=${sum.missing_in_target_count || 0} · rotation_risk=${sum.rotation_at_risk_count || 0}`));
      for (const b of st.bindings || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.secretSlot = b.slot_name;
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', b.slot_name));
        const pTone = b.scope_posture === 'over_scoped' || b.scope_posture === 'missing_in_target' ? 'is-danger' : 'is-ok';
        top.appendChild(el('span', `gov-pill ${pTone} mono`, `${b.scope_posture || 'scoped'} · blast=${b.blast_radius_count || 0}`));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `store=${b.store_provider || 'env'} · rotation=${b.rotation_state || 'unobserved'} · zero_plaintext_held=${String(b.zero_plaintext_held !== false)}`));
        if (b.source_path) {
          card.appendChild(el('div', 'gov-subline mono', `${b.component_id || 'repo'} · ${b.source_path}:${b.line || 1}`));
        }
        if ((b.principals || []).length > 0) {
          card.appendChild(el('div', 'gov-subline mono', `Principals: ${b.principals.join(', ')}`));
        }
        sec.appendChild(card);
      }
      if ((st.bindings || []).length === 0) {
        sec.appendChild(el('p', 'dim', 'No secret slot references observed in this repository.'));
      }
      body.appendChild(sec);
    } else if (tab === 'cbom') {
      const cb = data.cbom_frontier || {};
      const sum = cb.summary || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-security-cbom', 'true');
      sec.appendChild(el('div', 'pop-label', `Post-Quantum CBOM Frontier (${cb.schema_version || 'decapod.cbom.v1'})`));
      sec.appendChild(el('div', 'gov-subline mono', `FIPS-203 ML-KEM=${sum.fips_203_mlkem_detected || 0} · FIPS-204 ML-DSA=${sum.fips_204_mldsa_detected || 0} · FIPS-205 SLH-DSA=${sum.fips_205_slhdsa_detected || 0}`));
      sec.appendChild(el('div', 'gov-subline mono', `pq_ready=${sum.pq_ready_count || 0} · hybrid=${sum.hybrid_pq_count || 0} · hndl_risk=${sum.classical_hndl_risk_count || 0} · weak=${sum.weak_deprecated_count || 0}`));
      for (const e of cb.entries || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.cbomTier = e.migration_tier;
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', `${e.algorithm}${e.fips_standard ? ` (${e.fips_standard})` : ''}`));
        const tone = e.quantum_safe ? 'is-ok' : (e.migration_tier === 'weak_deprecated' ? 'is-danger' : 'is-warn');
        top.appendChild(el('span', `gov-pill ${tone} mono`, e.migration_tier));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `${e.component_id || 'repo'} · ${e.path}:${e.line || 1}${e.target_algorithm ? ` -> target ${e.target_algorithm}` : ''}`));
        sec.appendChild(card);
      }
      body.appendChild(sec);
    } else if (tab === 'supply_chain') {
      const sc = data.supply_chain || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-security-supply-chain', 'true');
      sec.appendChild(el('div', 'pop-label', `6-Hop Supply-Chain Lineage (${sc.observed_hops_count || 0}/${sc.total_hops_count || 6} observed)`));
      const hopGrid = el('div', 'wave3b-hop-grid');
      for (const h of sc.six_hop_chain || []) {
        const chip = el('div', `wave3b-hop-card is-${h.status || 'unobserved'}`);
        chip.dataset.hopStage = h.stage;
        chip.dataset.hopStatus = h.status;
        chip.appendChild(el('div', 'wave3b-hop-head mono', `${h.hop_index}. ${h.stage}`));
        chip.appendChild(el('div', 'wave3b-hop-status mono', h.status));
        if (h.detail) chip.appendChild(el('div', 'gov-subline', h.detail));
        hopGrid.appendChild(chip);
      }
      sec.appendChild(hopGrid);
      if ((sc.unobserved_gap_reasons || []).length > 0) {
        sec.appendChild(el('div', 'gov-blocker-line mono', `Unobserved gaps: ${sc.unobserved_gap_reasons.join(', ')}`));
      }
      const tc = sc.tier_counts || {};
      sec.appendChild(el('div', 'gov-subline mono', `prod_vuln=${tc.prod_running_vulnerable || 0} · staging_vuln=${tc.staging_running_vulnerable || 0} · built=${tc.built_not_deployed || 0} · dev=${tc.dev_only_transitive || 0} · vex=${tc.vex_not_reachable || 0} · patched=${tc.patched_verified || 0} · unobserved=${tc.stale_unobserved || 0}`));
      for (const p of (sc.packages || []).slice(0, 20)) {
        const card = el('div', 'gov-item-card');
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', `${p.name}@${p.version}`));
        const tone = p.provenance_tier === 'prod_running_vulnerable' ? 'is-danger' : (p.provenance_tier === 'staging_running_vulnerable' ? 'is-warn' : 'is-muted');
        top.appendChild(el('span', `gov-pill ${tone} mono`, p.provenance_tier));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `${p.purl} · cve=${p.cve_status}${(p.advisory_ids || []).length ? ` (${p.advisory_ids.join(', ')})` : ''}`));
        sec.appendChild(card);
      }
      body.appendChild(sec);
    } else if (tab === 'data_lineage') {
      const dl = data.data_lineage || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-security-data-lineage', 'true');
      sec.appendChild(el('div', 'pop-label', `Data & Schema Lineage (${dl.total_schemas || 0} assets)`));
      sec.appendChild(el('div', 'gov-subline mono', `zero_row_data_sampled=${String(dl.zero_row_data_sampled !== false)} · breaking=${dl.breaking_migrations || 0} · rls_missing=${dl.rls_missing_count || 0} · pii_schemas=${dl.pii_schema_count || 0}`));
      for (const a of dl.assets || []) {
        const card = el('div', 'gov-item-card');
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', a.path));
        const tone = a.compatibility === 'breaking' || a.rls_posture === 'rls_missing' ? 'is-danger' : 'is-ok';
        top.appendChild(el('span', `gov-pill ${tone} mono`, `${a.compatibility} · ${a.rls_posture}`));
        card.appendChild(top);
        if (a.compat_reason) card.appendChild(el('div', 'gov-subline', a.compat_reason));
        card.appendChild(el('div', 'gov-subline mono', `egress=${a.egress_boundary || 'internal_only'}${(a.pii_field_names || []).length ? ` · pii_fields=${a.pii_field_names.join(',')}` : ''}`));
        sec.appendChild(card);
      }
      if ((dl.assets || []).length === 0) {
        sec.appendChild(el('p', 'dim', 'No SQL, Protobuf, OpenAPI, or GraphQL schemas detected in committed tree.'));
      }
      body.appendChild(sec);
    }

    drawerSecurityLens.appendChild(body);
  }

  async function openSecurityLens(open, opts = {}) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'securityLens' : null);
    uiState.securityLensOpen = next;
    if (opts.tab) uiState.securityLensTab = String(opts.tab);
    if (next) {
      uiState.securityLensBusy = true;
      renderSecurityLensDrawer();
      syncOverlayVisibility();
      await store.loadSecurityLens(opts);
      uiState.securityLensBusy = false;
      renderSecurityLensDrawer();
    }
    syncOverlayVisibility();
  }


  function renderInquisitionCockpitDrawer() {
    if (!drawerInquisitionCockpit) return;
    drawerInquisitionCockpit.replaceChildren();
    drawerInquisitionCockpit.setAttribute('data-grants-readiness', 'false');
    drawerInquisitionCockpit.setAttribute('data-cockpit-tab', uiState.inquisitionTab);

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Inquisition Cockpit'));
    titleWrap.appendChild(el('span', 'gov-pill is-warn mono', 'Read-Only'));
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close Inquisition Cockpit');
    closeBtn.addEventListener('click', () => openInquisitionCockpit(false));
    head.appendChild(closeBtn);
    drawerInquisitionCockpit.appendChild(head);

    const data = store.inquisitionCockpit;
    if (uiState.inquisitionCockpitBusy && !data) {
      drawerInquisitionCockpit.appendChild(el('p', 'dim', 'Loading Agent Fleet Workforce, Causal Incident Backtrace, Worldlines, and AI/ML Pareto Lens...'));
      return;
    }
    if (!data) {
      drawerInquisitionCockpit.appendChild(el('p', 'dim', 'Inquisition Cockpit unavailable on this host adapter.'));
      return;
    }

    drawerInquisitionCockpit.appendChild(el('div', 'sdlc-authority-note', data.authority_boundary || 'Read-only Inquisition Cockpit (grants_readiness=false).'));
    drawerInquisitionCockpit.appendChild(makeWave3BTabs([
      { id: 'fleet', label: 'Agent Fleet' },
      { id: 'backtrace', label: 'Incident Backtrace' },
      { id: 'worldlines', label: 'Worldlines & FinOps' },
      { id: 'aiml', label: 'AI/ML Pareto' },
    ], uiState.inquisitionTab, (nextTab) => {
      uiState.inquisitionTab = nextTab;
      renderInquisitionCockpitDrawer();
    }));

    const body = el('div', 'ext-body');
    const tab = uiState.inquisitionTab;

    if (tab === 'fleet') {
      const af = data.agent_fleet || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-inquisition-fleet', 'true');
      sec.appendChild(el('div', 'pop-label', `Agent Fleet Workforce (${af.active_agents_count || 0} active / ${af.total_agents_observed || 0} observed)`));
      sec.appendChild(el('div', 'gov-subline mono', `leases=${af.active_leases_count || 0} · stale_capsules=${af.stale_capsules_count || 0} · zero_transcript_handoff=${String(af.zero_transcript_handoff !== false)}`));
      for (const b of af.beacons || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.agentRuntime = b.runtime_family;
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', `${b.agent_id} (${b.runtime_family})`));
        const tone = b.capsule_staleness === 'stale_behind_head' ? 'is-warn' : 'is-ok';
        top.appendChild(el('span', `gov-pill ${tone} mono`, `${b.status} · ${b.capsule_staleness}`));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `task=${b.current_task_id || 'none'} · branch=${b.workspace_branch || 'none'} · lease_gen=${b.lease_generation || 0}`));
        if (b.handoff_summary) card.appendChild(el('div', 'gov-subline', b.handoff_summary));
        sec.appendChild(card);
      }
      for (const arc of af.contention_arcs || []) {
        sec.appendChild(el('div', 'gov-blocker-line mono', `Contention: ${arc.from_agent_id} <-> ${arc.to_agent_id} on ${arc.component_id} (${arc.reason})`));
      }
      for (const d of af.fleet_disputes || []) {
        const card = el('div', 'gov-item-card');
        card.setAttribute('data-fleet-dispute', d.dispute_id);
        card.appendChild(el('div', 'gov-item-title mono', `FleetDispute · ${d.kind}`));
        card.appendChild(el('div', 'gov-subline', d.summary));
        if (d.counterexample) card.appendChild(el('div', 'gov-blocker-line mono', `Counterexample: ${d.counterexample}`));
        sec.appendChild(card);
      }
      body.appendChild(sec);
    } else if (tab === 'backtrace') {
      const ib = data.incident_backtrace || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-inquisition-backtrace', 'true');
      sec.setAttribute('data-cause-unknown', String(Boolean(ib.cause_unknown)));
      const top = el('div', 'gov-item-top');
      top.appendChild(el('span', 'pop-label', `Causal Incident Backtrace (${ib.schema_version || 'decapod.incident-attribution.v1'})`));
      top.appendChild(el('span', `gov-pill ${ib.cause_unknown ? 'is-warn' : 'is-ok'} mono`, ib.attribution_verdict || 'CauseUnknown'));
      sec.appendChild(top);
      if (ib.abstention_reason) {
        sec.appendChild(el('div', 'ext-remote-guard', ib.abstention_reason));
      }
      for (const h of ib.hypotheses || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.hypothesisStatus = h.status;
        const ht = el('div', 'gov-item-top');
        ht.appendChild(el('span', 'gov-item-title', `#${h.rank} ${h.title}`));
        ht.appendChild(el('span', `gov-pill ${h.retracted ? 'is-danger' : 'is-warn'} mono`, h.status));
        card.appendChild(ht);
        if ((h.supporting_evidence || []).length > 0) {
          card.appendChild(el('div', 'gov-subline mono', `Supporting: ${h.supporting_evidence.join(', ')}`));
        }
        if ((h.contradicting_evidence || []).length > 0) {
          card.appendChild(el('div', 'gov-blocker-line mono', `Contradicting: ${h.contradicting_evidence.join(', ')}`));
        }
        if ((h.trace_chain || []).length > 0) {
          card.appendChild(el('div', 'gov-subline mono', h.trace_chain.map((s) => `${s.stage_kind}:${s.status}`).join(' -> ')));
        }
        sec.appendChild(card);
      }
      if ((ib.retracted_branches || []).length > 0) {
        sec.appendChild(el('div', 'gov-subline mono', `Retracted branches: ${ib.retracted_branches.join(', ')}`));
      }
      body.appendChild(sec);
    } else if (tab === 'worldlines') {
      const wl = data.worldlines || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-inquisition-worldlines', 'true');
      sec.appendChild(el('div', 'pop-label', 'Verification & FinOps Worldlines (Exact u64 Denominators)'));
      sec.appendChild(el('div', 'gov-subline mono', `null_never_zero=${String(wl.null_never_zero !== false)} · neutral_reporting=${String(wl.neutral_reporting !== false)} · zero_employee_surveillance=${String(wl.zero_employee_surveillance !== false)}`));
      for (const pt of wl.verification_points || []) {
        const card = el('div', 'gov-item-card');
        card.appendChild(el('div', 'gov-item-title mono', `${String(pt.commit_sha || '').slice(0, 12)} (${pt.branch || 'main'})`));
        card.appendChild(el('div', 'gov-subline mono', `checks=${formatU64OrUnobserved(pt.verified_checks_u64)}/${formatU64OrUnobserved(pt.total_checks_u64)} · flaky=${formatU64OrUnobserved(pt.flaky_retries_u64)} · mutation=${formatU64OrUnobserved(pt.mutation_killed_u64)}/${formatU64OrUnobserved(pt.mutation_total_u64)} · p99_ms=${formatU64OrUnobserved(pt.p99_latency_ms_u64)}`));
        sec.appendChild(card);
      }
      for (const dr of wl.dr_chaos_orbitals || []) {
        const row = el('div', 'gov-card-row');
        row.appendChild(el('span', 'gov-card-key mono', `DR · ${dr.target_service} (${dr.environment})`));
        const tone = dr.freshness_state === 'verified_fresh' ? 'is-ok' : (dr.freshness_state === 'failed_drill' ? 'is-danger' : (dr.freshness_state === 'unobserved' ? 'is-muted' : 'is-warn'));
        row.appendChild(el('span', `gov-pill ${tone} mono`, dr.freshness_state));
        sec.appendChild(row);
      }
      for (const fp of wl.finops_points || []) {
        const card = el('div', 'gov-item-card');
        card.appendChild(el('div', 'gov-item-title mono', `FinOps · ${String(fp.commit_sha || '').slice(0, 12)} (${fp.status || 'unobserved'})`));
        card.appendChild(el('div', 'gov-subline mono', `tokens=${formatU64OrUnobserved(fp.agent_tokens_u64)} · ci_sec=${formatU64OrUnobserved(fp.ci_compute_seconds_u64)} · spend_micro_usd=${formatU64OrUnobserved(fp.cloud_spend_micro_usd_u64)} · outcomes=${formatU64OrUnobserved(fp.verified_outcomes_u64)}`));
        sec.appendChild(card);
      }
      body.appendChild(sec);
    } else if (tab === 'aiml') {
      const ml = data.aiml_pareto || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-inquisition-aiml', 'true');
      sec.setAttribute('data-silent-model-routing', String(Boolean(ml.silent_model_routing)));
      sec.setAttribute('data-auto-promotion-enabled', String(Boolean(ml.auto_promotion_enabled)));
      sec.appendChild(el('div', 'pop-label', 'AI/ML Systems Lineage & Pareto Frontier'));
      sec.appendChild(el('div', 'gov-subline mono', `silent_model_routing=${String(Boolean(ml.silent_model_routing))} · auto_promotion_enabled=${String(Boolean(ml.auto_promotion_enabled))} · grants_readiness=false`));
      if (ml.non_optimality_disclosure) {
        sec.appendChild(el('div', 'sdlc-authority-note', ml.non_optimality_disclosure));
      }
      for (const w of ml.stale_index_warnings || []) {
        sec.appendChild(el('div', 'gov-blocker-line mono', `Stale index: ${w}`));
      }
      for (const p of ml.pareto_points || []) {
        const card = el('div', 'gov-item-card');
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', `${p.label} (${p.candidate_id})`));
        top.appendChild(el('span', `gov-pill ${p.pareto_optimal ? 'is-ok' : 'is-muted'} mono`, p.pareto_optimal ? 'pareto_optimal' : 'dominated'));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `quality_bps=${p.quality_score_bps} · latency_ms=${p.latency_ms_u64} · cost_micro_usd=${p.cost_micro_usd_u64} · cohort=${p.eval_cohort || 'n/a'}`));
        sec.appendChild(card);
      }
      body.appendChild(sec);
    }

    drawerInquisitionCockpit.appendChild(body);
  }

  async function openInquisitionCockpit(open, opts = {}) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'inquisitionCockpit' : null);
    uiState.inquisitionCockpitOpen = next;
    if (opts.tab) uiState.inquisitionTab = String(opts.tab);
    if (next) {
      uiState.inquisitionCockpitBusy = true;
      renderInquisitionCockpitDrawer();
      syncOverlayVisibility();
      await store.loadInquisitionCockpit(opts);
      uiState.inquisitionCockpitBusy = false;
      renderInquisitionCockpitDrawer();
    }
    syncOverlayVisibility();
  }


  function renderSteeringCockpitDrawer() {
    if (!drawerSteeringCockpit) return;
    drawerSteeringCockpit.replaceChildren();
    drawerSteeringCockpit.setAttribute('data-grants-readiness', 'false');
    drawerSteeringCockpit.setAttribute('data-bypasses-decapod-validate', 'false');
    drawerSteeringCockpit.setAttribute('data-selection-is-context-only', 'true');
    drawerSteeringCockpit.setAttribute('data-mutating-action-executed', 'false');
    drawerSteeringCockpit.setAttribute('data-cockpit-tab', uiState.steeringTab);

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Governed Delivery Steering'));
    titleWrap.appendChild(el('span', 'gov-pill is-warn mono', 'grants_readiness=false'));
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close Governed Delivery Steering');
    closeBtn.addEventListener('click', () => openSteeringCockpit(false));
    head.appendChild(closeBtn);
    drawerSteeringCockpit.appendChild(head);

    const data = store.steeringOverview;
    if (uiState.steeringCockpitBusy && !data) {
      drawerSteeringCockpit.appendChild(el('p', 'dim', 'Loading InterventionPreview, Amnion Multi-Repo Loop, Compliance Auditor Room, and Executive Perspective...'));
      return;
    }
    if (!data) {
      drawerSteeringCockpit.appendChild(el('p', 'dim', 'Governed Delivery Steering unavailable on this host adapter.'));
      return;
    }

    drawerSteeringCockpit.appendChild(el('div', 'sdlc-authority-note', data.authority_boundary || 'SelectionIsContextOnly=true · MutatingActionExecuted=false · grants_readiness=false · bypasses_decapod_validate=false.'));
    drawerSteeringCockpit.appendChild(makeWave3BTabs([
      { id: 'preview', label: 'Intervention Preview' },
      { id: 'amnion', label: 'Amnion Loop' },
      { id: 'compliance', label: 'Compliance Room' },
      { id: 'executive', label: 'Executive' },
    ], uiState.steeringTab, (nextTab) => {
      uiState.steeringTab = nextTab;
      renderSteeringCockpitDrawer();
    }));

    const body = el('div', 'ext-body');
    const tab = uiState.steeringTab;
    const remoteReadOnly = Boolean(store.isRemoteReadOnly?.() || data.remote_view_read_only);

    if (tab === 'preview') {
      const ip = data.intervention_preview || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-steering-preview', 'true');
      sec.appendChild(el('div', 'pop-label', `InterventionPreview (Policy: ${ip.effective_mode || 'observe_only'})`));
      sec.appendChild(el('div', 'gov-subline mono', `mutations_allowed=${String(Boolean(ip.mutations_allowed))} · hooks_allowed=${String(Boolean(ip.hooks_allowed))} · kill_switch=${String(Boolean(ip.kill_switch_active))} · adapters=${ip.adapter_count || 0}`));
      for (const c of ip.candidates || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.interventionKind = c.kind;
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', c.title));
        top.appendChild(el('span', `gov-pill ${c.kind === 'continue_observing' ? 'is-ok' : 'is-warn'} mono`, c.delivery_policy_mode || 'observe_only'));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline', c.counterfactual_summary || ''));
        card.appendChild(el('div', 'gov-subline mono', `Continue Observing: ${c.continue_observing_option || 'Active baseline'}`));
        card.appendChild(el('div', 'gov-subline mono', `Routed via: ${c.routed_via || 'fresh_governed_intent'}`));
        sec.appendChild(card);
      }
      body.appendChild(sec);
    } else if (tab === 'amnion') {
      const al = data.amnion_loop || buildFleetInitiativeDraft([], store);
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-steering-amnion', 'true');
      sec.appendChild(el('div', 'pop-label', `Amnion Multi-Repo Loop (${al.schema_version || 'darkmatter.fleet_initiative_draft.v1'})`));
      sec.appendChild(el('div', 'gov-subline mono', `zero_transcript=${String(al.zero_transcript !== false)} · target_repos=${(al.target_repos || []).join(', ') || data.repository}`));
      if (remoteReadOnly || !store.canAuthorDecapodTodos?.()) {
        const guard = el('div', 'ext-remote-guard', al.overseer_read_only_notice || 'Remote read-only mode: queueing governed tasks is disabled.');
        guard.setAttribute('data-remote-guarded', 'true');
        sec.appendChild(guard);
      }
      if (uiState.steeringNotice) {
        sec.appendChild(el('div', 'gov-subline mono', uiState.steeringNotice));
      }
      for (const d of al.todo_drafts || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.findingKind = d.finding_kind;
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', d.title));
        top.appendChild(el('span', 'gov-pill is-accent mono', `${d.priority || 'medium'} · ${d.finding_kind}`));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `scope=${d.scope || d.repo_id} · ref=${d.ref || ''}`));
        card.appendChild(el('div', 'gov-subline', d.handoff_prompt || ''));
        if (!remoteReadOnly && store.canAuthorDecapodTodos?.()) {
          const qBtn = el('button', 'ghost-btn', 'Queue as Governed Task');
          qBtn.type = 'button';
          qBtn.dataset.queueFindingDraft = d.draft_id || d.ref;
          qBtn.addEventListener('click', async () => {
            const res = await queueEvidenceFindingAsTask(store, d);
            uiState.steeringNotice = res.ok ? `Queued governed task ${res.id}` : (res.message || res.error || 'Unable to queue task.');
            renderSteeringCockpitDrawer();
          });
          card.appendChild(qBtn);
        }
        sec.appendChild(card);
      }
      body.appendChild(sec);
    } else if (tab === 'compliance') {
      const cr = data.compliance_room || {};
      const vc = cr.verdict_counts || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-steering-compliance', 'true');
      sec.setAttribute('data-compliance-pack-schema', cr.pack_schema || 'decapod.compliance_pack.v1');
      sec.setAttribute('data-offline-verifiable', String(Boolean(cr.offline_verifiable)));
      const top = el('div', 'gov-item-top');
      top.appendChild(el('span', 'pop-label', `Compliance Auditor Room (${cr.pack_schema || 'decapod.compliance_pack.v1'})`));
      top.appendChild(el('span', 'gov-pill is-ok mono', cr.offline_verifiable ? 'offline_verifiable=true' : 'unverified'));
      sec.appendChild(top);
      sec.appendChild(el('div', 'wave3b-merkle-box mono', `Merkle Root SHA-256: ${cr.merkle_root_sha256 || 'unavailable'}`));
      sec.appendChild(el('div', 'gov-subline mono', `Satisfied=${vc.satisfied || 0} · Partial=${vc.partial || 0} · Unsatisfied=${vc.unsatisfied || 0} · Unobserved=${vc.unobserved || 0} · NotApplicable=${vc.not_applicable || 0}`));
      const allowedVerdicts = new Set(COMPLIANCE_VERDICT_STATES);
      for (const ctrl of cr.controls || []) {
        const verdict = allowedVerdicts.has(ctrl.verdict) ? ctrl.verdict : 'Unobserved';
        const card = el('div', 'gov-item-card');
        card.dataset.controlId = ctrl.control_id;
        card.dataset.complianceVerdict = verdict;
        const ct = el('div', 'gov-item-top');
        ct.appendChild(el('span', 'gov-item-title mono', `${ctrl.control_id} · ${ctrl.framework}`));
        ct.appendChild(el('span', `gov-pill ${complianceVerdictTone(verdict)} mono`, verdict));
        card.appendChild(ct);
        card.appendChild(el('div', 'gov-subline', ctrl.title));
        if (ctrl.gap_summary) card.appendChild(el('div', 'gov-blocker-line', ctrl.gap_summary));
        card.appendChild(el('div', 'gov-subline mono', `leaf=${String(ctrl.merkle_leaf_sha256 || '').slice(0, 16)} · refs=${(ctrl.evidence_refs || []).join(', ') || 'none'}`));
        sec.appendChild(card);
      }
      body.appendChild(sec);
    } else if (tab === 'executive') {
      const ex = data.executive_perspective || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-steering-executive', 'true');
      sec.setAttribute('data-zero-source-code-clutter', String(ex.zero_source_code_clutter !== false));
      sec.setAttribute('data-zero-employee-surveillance', String(ex.zero_employee_surveillance !== false));
      sec.appendChild(el('div', 'pop-label', 'Executive Perspective (Outcome-Level Roll-Up)'));
      sec.appendChild(el('div', 'gov-subline mono', `zero_source_code_clutter=${String(ex.zero_source_code_clutter !== false)} · zero_employee_surveillance=${String(ex.zero_employee_surveillance !== false)} · grants_readiness=false`));
      if (ex.headline) sec.appendChild(el('div', 'gov-item-card', ex.headline));
      const kpis = [
        ['Verified Outcomes', `${formatU64OrUnobserved(ex.verified_outcomes)} / ${formatU64OrUnobserved(ex.total_tracked_outcomes)}`],
        ['Compliance Satisfied', `${ex.compliance_satisfied_count || 0} / ${ex.compliance_total_count || 0}`],
        ['PQ CBOM Ready', `${ex.pq_cbom_ready_count || 0} / ${ex.pq_cbom_total_count || 0}`],
        ['Active Prod Risks', String(ex.active_prod_risk_count || 0)],
        ['Environment Drift', String(ex.drift_count || 0)],
        ['Unobserved Blind Spots', String(ex.blind_spot_count || 0)],
        ['Outcome Cost Posture', ex.unit_economics_status || 'unobserved'],
      ];
      for (const [k, v] of kpis) {
        const row = el('div', 'gov-card-row');
        row.appendChild(el('span', 'gov-card-key', k));
        row.appendChild(el('span', 'gov-pill is-accent mono', v));
        sec.appendChild(row);
      }
      body.appendChild(sec);
    }

    drawerSteeringCockpit.appendChild(body);
  }

  async function openSteeringCockpit(open, opts = {}) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'steeringCockpit' : null);
    uiState.steeringCockpitOpen = next;
    if (opts.tab) uiState.steeringTab = String(opts.tab);
    if (next) {
      uiState.steeringCockpitBusy = true;
      renderSteeringCockpitDrawer();
      syncOverlayVisibility();
      await store.loadSteeringOverview(opts);
      uiState.steeringCockpitBusy = false;
      renderSteeringCockpitDrawer();
    }
    syncOverlayVisibility();
  }


  function renderIdentityCockpitDrawer() {
    if (!drawerIdentityCockpit) return;
    drawerIdentityCockpit.replaceChildren();
    drawerIdentityCockpit.setAttribute('data-zero-plaintext-credentials', 'true');
    drawerIdentityCockpit.setAttribute('data-grants-readiness', 'false');
    drawerIdentityCockpit.setAttribute('data-cockpit-tab', uiState.identityTab);

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Enterprise Identity Cockpit'));
    titleWrap.appendChild(el('span', 'gov-pill is-ok mono', 'zero_plaintext_credentials=true'));
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close Enterprise Identity Cockpit');
    closeBtn.addEventListener('click', () => openIdentityCockpit(false));
    head.appendChild(closeBtn);
    drawerIdentityCockpit.appendChild(head);

    const data = store.identityCockpit;
    if (uiState.identityCockpitBusy && !data) {
      drawerIdentityCockpit.appendChild(el('p', 'dim', 'Loading Federated IdPs, Directory/OU RBAC/ABAC/ReBAC Blast Radius, NHI Agents, and JIT Elevation Ledger...'));
      return;
    }
    if (!data) {
      drawerIdentityCockpit.appendChild(el('p', 'dim', 'Enterprise Identity Cockpit unavailable on this host adapter.'));
      return;
    }

    drawerIdentityCockpit.setAttribute('data-per-viewer-scoped', String(Boolean(data.per_viewer_scoped)));
    drawerIdentityCockpit.appendChild(el('div', 'sdlc-authority-note', data.authority_boundary || 'Strictly read-only identity cockpit (zero_plaintext_credentials=true, grants_readiness=false).'));
    if (data.scope_disclosure) {
      drawerIdentityCockpit.appendChild(el('div', 'gov-subline mono', data.scope_disclosure));
    }

    drawerIdentityCockpit.appendChild(makeWave3BTabs([
      { id: 'federation', label: 'Federation' },
      { id: 'directory', label: 'Directory & RBAC' },
      { id: 'nhi', label: 'NHI Agents' },
      { id: 'jit', label: 'JIT & Kill-Switch' },
    ], uiState.identityTab, (nextTab) => {
      uiState.identityTab = nextTab;
      renderIdentityCockpitDrawer();
    }));

    const body = el('div', 'ext-body');
    const tab = uiState.identityTab;
    const remoteReadOnly = Boolean(store.isRemoteReadOnly?.() || data.remote_view_read_only);

    if (tab === 'federation') {
      const fed = data.federation || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-identity-federation', 'true');
      sec.appendChild(el('div', 'pop-label', `Bidirectional Identity Federation (zero_static_credentials=${String(fed.zero_static_credentials !== false)})`));
      for (const idp of fed.inbound_idps || []) {
        const card = el('div', 'gov-item-card');
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', idp.display_name || idp.provider));
        top.appendChild(el('span', `gov-pill ${idp.sync_state === 'synced' ? 'is-ok' : 'is-warn'} mono`, `${idp.sync_state} · SCIM=${String(Boolean(idp.scim_enabled))}`));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `protocols=${(idp.protocols || []).join(', ')} · instant_revoke=${String(Boolean(idp.instant_revocation_supported))} · revoked=${idp.revoked_principals_count || 0}`));
        sec.appendChild(card);
      }
      for (const lease of fed.outbound_leases || []) {
        const card = el('div', 'gov-item-card');
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', `${lease.principal_id} (${lease.protocol})`));
        top.appendChild(el('span', `gov-pill ${lease.status === 'active' ? 'is-ok' : 'is-danger'} mono`, `${lease.status} · TTL ${lease.ttl_seconds || 0}s`));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `${lease.subject_uri} · token_values_omitted=${String(lease.token_values_omitted !== false)}`));
        sec.appendChild(card);
      }
      body.appendChild(sec);
    } else if (tab === 'directory') {
      const dir = data.directory || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-identity-directory', 'true');
      sec.appendChild(el('div', 'pop-label', `Directory / OU & RBAC/ABAC/ReBAC Blast Radius`));
      sec.appendChild(el('div', 'gov-subline mono', `humans=${dir.human_count || 0} · nhi=${dir.non_human_agent_count || 0} · over_privileged=${dir.over_privileged_count || 0} · revoked=${dir.revoked_principal_count || 0}`));
      for (const n of dir.nodes || []) {
        const row = el('div', 'gov-card-row');
        row.appendChild(el('span', 'gov-card-key mono', `${n.kind}: ${n.name}`));
        row.appendChild(el('span', 'gov-pill is-muted mono', `${n.member_count || 0} members${n.delivery_mode ? ` · ${n.delivery_mode}` : ''}`));
        sec.appendChild(row);
      }
      for (const perm of dir.effective_permissions || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.permissionModel = perm.model;
        card.dataset.overPrivileged = String(Boolean(perm.over_privileged));
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', `${perm.principal_id} · ${perm.model}:${perm.role_or_relation}`));
        top.appendChild(el('span', `gov-pill ${perm.over_privileged ? 'is-danger' : 'is-ok'} mono`, perm.over_privileged ? 'over_privileged' : perm.delivery_mode || 'observe_only'));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `target=${perm.target_repo_id}/${perm.target_environment} (${perm.target_resource}) · caps=${(perm.capabilities || []).join(',')}`));
        if (perm.blast_radius_reason) card.appendChild(el('div', 'gov-blocker-line', perm.blast_radius_reason));
        sec.appendChild(card);
      }
      body.appendChild(sec);
    } else if (tab === 'nhi') {
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-identity-nhi', 'true');
      sec.appendChild(el('div', 'pop-label', `Non-Human Agent Identities (${(data.nhi_agents || []).length})`));
      for (const a of data.nhi_agents || []) {
        const card = el('div', 'gov-item-card');
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', `${a.agent_id} (${a.runtime_family})`));
        top.appendChild(el('span', `gov-pill ${a.revocation_state === 'active' ? 'is-ok' : 'is-danger'} mono`, a.revocation_state));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `delegated_by=${a.delegating_identity || 'unassigned'} · zero_static_keys=${String(a.zero_static_keys !== false)}`));
        card.appendChild(el('div', 'gov-subline mono', `uri=${a.subject_uri} · mode=${a.max_delivery_mode || 'observe_only'}`));
        sec.appendChild(card);
      }
      if ((data.nhi_agents || []).length === 0) {
        sec.appendChild(el('p', 'dim', 'No non-human agent identities observed in current scope.'));
      }
      body.appendChild(sec);
    } else if (tab === 'jit') {
      const jit = data.jit_ledger || {};
      const ks = jit.kill_switch || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-identity-jit', 'true');
      sec.appendChild(el('div', 'pop-label', `JIT Elevation Audit Ledger & Kill-Switch Posture`));
      if (remoteReadOnly || jit.remote_view_read_only) {
        const guard = el('div', 'ext-remote-guard', 'Remote read-only mode: JIT approvals and emergency revocations are strictly disabled in browser view.');
        guard.setAttribute('data-remote-guarded', 'true');
        sec.appendChild(guard);
      }
      sec.appendChild(el('div', 'gov-subline mono', `pending=${jit.pending_count || 0} · active=${jit.active_count || 0} · expired=${jit.expired_count || 0} · revoked=${jit.revoked_count || 0}`));
      sec.appendChild(el('div', 'gov-subline mono', `kill_switch=${String(Boolean(ks.delivery_kill_switch_active))} · scim_revoke_ready=${String(Boolean(ks.scim_instant_revoke_ready))} · revoked_sessions=${ks.revoked_remote_sessions_count || 0} · custody=${ks.custody_route || 'decapod_custody'}`));
      for (const rec of jit.records || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.jitStatus = rec.status;
        card.dataset.canApproveInDarkmatter = String(Boolean(rec.can_approve_in_darkmatter));
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', `${rec.request_id} · ${rec.requester_principal}`));
        const tone = rec.status === 'active' ? 'is-ok' : (rec.status === 'pending_peer' ? 'is-warn' : 'is-muted');
        top.appendChild(el('span', `gov-pill ${tone} mono`, rec.status));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `role=${rec.requested_role} · env=${rec.target_environment} · ttl=${rec.ttl_seconds}s · rem=${formatU64OrUnobserved(rec.remaining_seconds)} · aal=${rec.aal_posture || 'AAL2'}`));
        card.appendChild(el('div', 'gov-subline mono', `routing=${rec.approval_routing || 'decapod_custody_only'} · can_approve_in_darkmatter=false`));
        sec.appendChild(card);
      }
      body.appendChild(sec);
    }

    drawerIdentityCockpit.appendChild(body);
  }

  async function openIdentityCockpit(open, opts = {}) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'identityCockpit' : null);
    uiState.identityCockpitOpen = next;
    if (opts.tab) uiState.identityTab = String(opts.tab);
    if (next) {
      uiState.identityCockpitBusy = true;
      renderIdentityCockpitDrawer();
      syncOverlayVisibility();
      await store.loadIdentityCockpit(opts);
      uiState.identityCockpitBusy = false;
      renderIdentityCockpitDrawer();
    }
    syncOverlayVisibility();
  }





  function renderWarRoomDrawer() {
    if (!drawerWarRoom) return;
    drawerWarRoom.replaceChildren();
    drawerWarRoom.setAttribute('data-grants-readiness', 'false');
    drawerWarRoom.setAttribute('data-bypasses-decapod-validate', 'false');
    drawerWarRoom.setAttribute('data-zero-repo-writes', 'true');
    drawerWarRoom.setAttribute('data-wave4a-tab', uiState.warRoomTab);

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Multiplayer War-Room'));
    const ses = store.warRoomActiveSession;
    titleWrap.appendChild(el('span', `gov-pill ${ses?.cause_unknown ? 'is-warn' : 'is-ok'} mono`, ses?.attribution_verdict || 'CauseUnknown'));
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close War-Room');
    closeBtn.addEventListener('click', () => openWarRoom(false));
    head.appendChild(closeBtn);
    drawerWarRoom.appendChild(head);

    if (uiState.warRoomBusy && !ses) {
      drawerWarRoom.appendChild(el('p', 'dim', 'Loading live War-Room session, hypotheses, mitigations, and presence...'));
      return;
    }
    if (!ses) {
      drawerWarRoom.appendChild(el('p', 'dim', 'War-Room surface unavailable on this host adapter.'));
      return;
    }

    const remoteGuarded = Boolean(ses.remote_view_read_only || !ses.can_mutate_local || store.isRemoteReadOnly?.());
    drawerWarRoom.setAttribute('data-remote-guarded', String(remoteGuarded));
    drawerWarRoom.appendChild(el('div', 'sdlc-authority-note', ses.authority_boundary || 'Zero repo writes (grants_readiness=false).'));
    if (uiState.warRoomNotice) {
      drawerWarRoom.appendChild(el('div', 'gov-subline mono', uiState.warRoomNotice));
    }

    drawerWarRoom.appendChild(makeWave3BTabs([
      { id: 'overview', label: 'Live Focus & Presence' },
      { id: 'hypotheses', label: 'Hypotheses' },
      { id: 'mitigations', label: 'Mitigations' },
      { id: 'postmortem', label: 'Postmortem Export' },
    ], uiState.warRoomTab, (nextTab) => {
      uiState.warRoomTab = nextTab;
      renderWarRoomDrawer();
    }));

    const body = el('div', 'ext-body');
    const tab = uiState.warRoomTab;

    if (tab === 'overview') {
      const cam = ses.camera || {};
      const focusSec = el('section', 'ext-section');
      focusSec.setAttribute('data-warroom-focus', 'true');
      focusSec.appendChild(el('div', 'pop-label', `${ses.title} (${ses.severity || 'P1'})`));
      focusSec.appendChild(el('div', 'gov-subline mono', `anchor=${ses.repo_id}@${String(ses.anchor?.commit_sha || 'unobserved').slice(0, 12)} · repr=${cam.representation || 'mesh'} · follow=${String(Boolean(cam.follow_mode))} · leader=${cam.leader_participant_id || 'none'}`));
      focusSec.appendChild(el('div', 'gov-subline mono', `seq=${ses.latest_seq || 0} · zero_chat_bloat=true · can_mutate_local=${String(!remoteGuarded)}`));
      body.appendChild(focusSec);

      const presSec = el('section', 'ext-section');
      presSec.setAttribute('data-warroom-presence', 'true');
      presSec.appendChild(el('div', 'pop-label', `Participants (${(ses.participants || []).length} humans + agents)`));
      for (const p of ses.participants || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.participantKind = p.kind;
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', `${p.display_name || p.participant_id} (${p.role || p.kind})`));
        top.appendChild(el('span', `gov-pill ${p.status === 'active' ? 'is-ok' : 'is-muted'} mono`, p.status || 'active'));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `kind=${p.kind}${p.runtime_family ? ` · runtime=${p.runtime_family}` : ''}`));
        presSec.appendChild(card);
      }
      body.appendChild(presSec);

      const annSec = el('section', 'ext-section');
      annSec.appendChild(el('div', 'pop-label', `Commit-Anchored Annotations (${(ses.annotations || []).length})`));
      for (const a of ses.annotations || []) {
        const card = el('div', 'gov-item-card');
        card.appendChild(el('div', 'gov-item-title', `[${a.kind}] ${a.summary}`));
        card.appendChild(el('div', 'gov-subline mono', `by=${a.author_id} (${a.author_kind}) · ${a.path || a.component_id || ses.repo_id}${a.line ? `:${a.line}` : ''} · sha=${String(a.anchor?.commit_sha || '').slice(0, 12)}`));
        annSec.appendChild(card);
      }
      if (!remoteGuarded) {
        const row = el('div', 'wave4a-form-row');
        const input = el('input', 'wave4a-input');
        input.type = 'text';
        input.placeholder = 'Pin commit-anchored finding (no secrets)...';
        const btn = el('button', 'mesh-lens-btn', 'Pin Note');
        btn.type = 'button';
        btn.addEventListener('click', async () => {
          const txt = String(input.value || '').trim();
          if (!txt) return;
          if (detectClientPlaintextSecret(txt)) {
            uiState.warRoomNotice = 'Plaintext secret pattern blocked fail-closed.';
            renderWarRoomDrawer();
            return;
          }
          const res = await store.appendWarRoomEvent({ kind: 'annotation_added', annotation_kind: 'observation', summary: txt });
          uiState.warRoomNotice = res?.ok ? 'Annotation appended to War-Room timeline.' : (res?.message || res?.error || 'Annotation failed.');
          renderWarRoomDrawer();
        });
        row.appendChild(input);
        row.appendChild(btn);
        annSec.appendChild(row);
      } else {
        annSec.appendChild(el('div', 'gov-subline mono', 'Remote / preview view is strictly read-only; local mutations require loopback + X-Amnion-Token.'));
      }
      body.appendChild(annSec);
    } else if (tab === 'hypotheses') {
      const hypSec = el('section', 'ext-section');
      hypSec.setAttribute('data-cause-unknown', String(Boolean(ses.cause_unknown)));
      hypSec.appendChild(el('div', 'pop-label', `Competing Incident Hypotheses (verdict=${ses.attribution_verdict || 'CauseUnknown'})`));
      if (ses.abstention_reason) {
        hypSec.appendChild(el('div', 'gov-subline', ses.abstention_reason));
      }
      for (const h of ses.hypotheses || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.hypothesisStatus = h.status;
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', `#${h.rank || 1} ${h.title}`));
        top.appendChild(el('span', `gov-pill ${h.ruled_out ? 'is-muted' : (h.status === 'cause_unknown' ? 'is-warn' : 'is-ok')} mono`, h.status));
        card.appendChild(top);
        if (h.ruled_out_reason) {
          card.appendChild(el('div', 'gov-subline', `Ruled out: ${h.ruled_out_reason}`));
        }
        card.appendChild(el('div', 'gov-subline mono', `supporting=${(h.supporting_evidence || []).length} · contradicting=${(h.contradicting_evidence || []).length} · reach=${h.counterfactual_reach || 0}`));
        hypSec.appendChild(card);
      }
      body.appendChild(hypSec);
    } else if (tab === 'mitigations') {
      const mitSec = el('section', 'ext-section');
      mitSec.appendChild(el('div', 'pop-label', `Active Mitigation Checklist (${(ses.mitigations || []).length})`));
      for (const m of ses.mitigations || []) {
        const card = el('div', 'gov-item-card');
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', m.title));
        top.appendChild(el('span', `gov-pill ${m.status === 'verified' ? 'is-ok' : 'is-warn'} mono`, m.status));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `kind=${m.kind} · owner=${m.owner_id || 'unassigned'} · routed_via=${m.routed_via || 'governed'} · grants_readiness=false`));
        if (m.delivery_receipt_id) {
          card.appendChild(el('div', 'gov-subline mono', `delivery_receipt=${m.delivery_receipt_id}`));
        }
        mitSec.appendChild(card);
      }
      body.appendChild(mitSec);
    } else if (tab === 'postmortem') {
      const pm = ses.postmortem || {};
      const pmSec = el('section', 'ext-section');
      pmSec.setAttribute('data-postmortem-schema', pm.schema_version || 'decapod.postmortem.v1');
      pmSec.setAttribute('data-zero-transcript', String(pm.zero_transcript !== false));
      pmSec.setAttribute('data-remote-guarded', String(remoteGuarded));
      pmSec.appendChild(el('div', 'pop-label', 'One-Click Zero-Transcript Postmortem Bundle (decapod.postmortem.v1)'));
      pmSec.appendChild(el('div', 'wave3b-merkle-box mono', `Bundle SHA-256: ${pm.bundle_digest_sha256 || 'unobserved'} · blameless=true · zero_transcript=true · grants_readiness=false`));
      pmSec.appendChild(el('div', 'gov-subline mono', `pinned=${(pm.pinned_hypotheses || []).length} · ruled_out=${(pm.ruled_out_hypotheses || []).length} · claims=${(pm.regression_claims || []).length} · todos=${(pm.amnion_todo_drafts || []).length}`));
      for (const c of pm.regression_claims || []) {
        const card = el('div', 'gov-item-card');
        card.appendChild(el('div', 'gov-item-title', c.statement));
        card.appendChild(el('div', 'gov-subline mono', `claim=${c.claim_id} · falsifier=${c.falsifier}`));
        pmSec.appendChild(card);
      }
      const drafts = buildPostmortemTodoDrafts(pm, store);
      for (const d of drafts) {
        const card = el('div', 'gov-item-card');
        card.appendChild(el('div', 'gov-item-title', d.title));
        card.appendChild(el('div', 'gov-subline mono', `ref=${d.ref} · zero_transcript=true · can_queue_local=${String(d.can_queue_local)}`));
        const qBtn = el('button', 'mesh-lens-btn', d.can_queue_local ? 'Queue via Amnion' : 'Read-Only Preview');
        qBtn.type = 'button';
        qBtn.disabled = !d.can_queue_local;
        qBtn.addEventListener('click', async () => {
          const res = await queueEvidenceFindingAsTask(store, d);
          uiState.warRoomNotice = res.ok ? `Queued postmortem todo ${res.id}` : (res.message || res.error || 'Read-only view.');
          renderWarRoomDrawer();
        });
        card.appendChild(qBtn);
        pmSec.appendChild(card);
      }
      body.appendChild(pmSec);
    }

    drawerWarRoom.appendChild(body);
  }

  async function openWarRoom(open, opts = {}) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'warRoom' : null);
    uiState.warRoomOpen = next;
    if (opts.tab) uiState.warRoomTab = String(opts.tab);
    if (next) {
      uiState.warRoomBusy = true;
      renderWarRoomDrawer();
      syncOverlayVisibility();
      const list = await store.loadWarRoomSessions();
      const sid = opts.sessionId || list?.sessions?.[0]?.session_id || '';
      await store.loadWarRoomSession({ sessionId: sid });
      uiState.warRoomBusy = false;
      renderWarRoomDrawer();
    }
    syncOverlayVisibility();
  }

  function renderScorecardsDrawer() {
    if (!drawerScorecards) return;
    drawerScorecards.replaceChildren();
    drawerScorecards.setAttribute('data-grants-readiness', 'false');
    drawerScorecards.setAttribute('data-bypasses-decapod-validate', 'false');
    drawerScorecards.setAttribute('data-null-never-zero', 'true');
    drawerScorecards.setAttribute('data-wave4a-tab', uiState.scorecardsTab);

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Maturity Scorecards & Briefings'));
    const ov = store.scorecardsOverview;
    titleWrap.appendChild(el('span', `wave4a-tier-pill tier-${ov?.fleet_ceiling_tier || 'unobserved'} mono`, `Ceiling: ${ov?.fleet_ceiling_tier || 'unobserved'}`));
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close Scorecards');
    closeBtn.addEventListener('click', () => openScorecards(false));
    head.appendChild(closeBtn);
    drawerScorecards.appendChild(head);

    if (uiState.scorecardsBusy && !ov) {
      drawerScorecards.appendChild(el('p', 'dim', 'Evaluating 6-dimension Maturity Scorecards and Executive Briefing...'));
      return;
    }
    if (!ov) {
      drawerScorecards.appendChild(el('p', 'dim', 'Maturity Scorecards unavailable on this host adapter.'));
      return;
    }

    drawerScorecards.setAttribute('data-scorecard-schema', ov.schema_version || 'decapod.scorecard.v1');
    drawerScorecards.setAttribute('data-fleet-ceiling', ov.fleet_ceiling_tier || 'unobserved');
    drawerScorecards.appendChild(el('div', 'sdlc-authority-note', ov.authority_boundary || 'Evidence-backed scorecards (grants_readiness=false).'));
    if (uiState.scorecardsNotice) {
      drawerScorecards.appendChild(el('div', 'gov-subline mono', uiState.scorecardsNotice));
    }

    drawerScorecards.appendChild(makeWave3BTabs([
      { id: 'matrix', label: 'Repo Rubric Matrix' },
      { id: 'groups', label: 'Group Ceilings' },
      { id: 'briefing', label: 'Boardroom Briefing' },
    ], uiState.scorecardsTab, (nextTab) => {
      uiState.scorecardsTab = nextTab;
      renderScorecardsDrawer();
      if (nextTab === 'briefing' && !store.scorecardsBriefing) {
        void store.loadScorecardsBriefing();
      }
    }));

    const body = el('div', 'ext-body');
    const tab = uiState.scorecardsTab;

    if (tab === 'matrix') {
      const sec = el('section', 'ext-section');
      sec.appendChild(el('div', 'pop-label', `Fleet Maturity Matrix (${(ov.repos || []).length} repo(s) · 6 rubric dimensions)`));
      sec.appendChild(el('div', 'wave3b-merkle-box mono', `Evidence SHA-256: ${ov.evidence_digest_sha256 || 'unobserved'} · null_never_zero=true · zero_employee_surveillance=true`));
      for (const rc of ov.repos || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.repoTier = rc.overall_tier;
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', `${rc.name || rc.repo_id}`));
        top.appendChild(el('span', `wave4a-tier-pill tier-${rc.overall_tier} mono`, `${rc.overall_tier} · ${rc.exact_ratio_label || 'unobserved (0/0)'}`));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline mono', `sha=${String(rc.anchor?.commit_sha || 'unobserved').slice(0, 12)} · branch=${rc.anchor?.branch || 'unobserved'} · dims=${rc.observed_dimensions_count}/${rc.total_dimensions_count}`));
        for (const d of rc.dimensions || []) {
          const row = el('div', 'gov-subline mono', `${d.dimension_id}: ${d.tier} (${d.ratio_label || 'unobserved (0/0)'})`);
          card.appendChild(row);
        }
        sec.appendChild(card);
      }
      const remDrafts = buildScorecardRemediationDrafts(ov, store);
      if (remDrafts.length > 0) {
        sec.appendChild(el('div', 'pop-label', `Remediation Handoffs (${remDrafts.length})`));
        for (const d of remDrafts.slice(0, 4)) {
          const card = el('div', 'gov-item-card');
          card.appendChild(el('div', 'gov-item-title', d.title));
          const btn = el('button', 'mesh-lens-btn', d.can_queue_local ? 'Queue Remediation Todo' : 'Read-Only Preview');
          btn.type = 'button';
          btn.disabled = !d.can_queue_local;
          btn.addEventListener('click', async () => {
            const res = await queueEvidenceFindingAsTask(store, d);
            uiState.scorecardsNotice = res.ok ? `Queued remediation todo ${res.id}` : (res.message || res.error || 'Read-only view.');
            renderScorecardsDrawer();
          });
          card.appendChild(btn);
          sec.appendChild(card);
        }
      }
      body.appendChild(sec);
    } else if (tab === 'groups') {
      const sec = el('section', 'ext-section');
      sec.appendChild(el('div', 'pop-label', `Repo-Group Strict Min-Tier Ceilings (${(ov.groups || []).length})`));
      for (const g of ov.groups || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.groupCeiling = g.ceiling_tier;
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', `${g.name} (${g.group_id})`));
        top.appendChild(el('span', `wave4a-tier-pill tier-${g.ceiling_tier} mono`, g.ceiling_tier));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline', g.min_tier_explanation || 'Strict min-tier ceiling active.'));
        card.appendChild(el('div', 'gov-subline mono', `observed=${g.observed_repos_count} · unobserved=${g.unobserved_repos_count} · failing=${g.failing_repos_count}`));
        sec.appendChild(card);
      }
      body.appendChild(sec);
    } else if (tab === 'briefing') {
      const brief = store.scorecardsBriefing;
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-briefing-schema', brief?.schema_version || 'darkmatter.executive_briefing.v1');
      sec.setAttribute('data-zero-source-code-clutter', 'true');
      sec.setAttribute('data-zero-employee-surveillance', 'true');
      sec.appendChild(el('div', 'pop-label', 'One-Click Boardroom / Executive Technical Briefing'));
      if (!brief) {
        sec.appendChild(el('p', 'dim', 'Compiling secret-free executive technical briefing...'));
      } else {
        sec.appendChild(el('div', 'wave3b-merkle-box mono', `Briefing SHA-256: ${brief.briefing_digest_sha256} · ceiling=${brief.fleet_ceiling_tier} · checks=${brief.verified_ratio_label} · secret_free=true`));
        sec.appendChild(el('div', 'gov-subline mono', `permalink=${brief.permalink_hash} · grants_readiness=false · zero_source_code_clutter=true · zero_employee_surveillance=true`));
        const mdBlock = el('pre', 'wave4a-code-block mono', brief.markdown || '');
        sec.appendChild(mdBlock);
      }
      body.appendChild(sec);
    }

    drawerScorecards.appendChild(body);
  }

  async function openScorecards(open, opts = {}) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'scorecards' : null);
    uiState.scorecardsOpen = next;
    if (opts.tab) uiState.scorecardsTab = String(opts.tab);
    if (next) {
      uiState.scorecardsBusy = true;
      renderScorecardsDrawer();
      syncOverlayVisibility();
      await Promise.all([
        store.loadScorecardsOverview(opts),
        store.loadScorecardsBriefing(opts),
      ]);
      uiState.scorecardsBusy = false;
      renderScorecardsDrawer();
    }
    syncOverlayVisibility();
  }

  function renderMarketplaceDrawer() {
    if (!drawerMarketplace) return;
    drawerMarketplace.replaceChildren();
    drawerMarketplace.setAttribute('data-grants-readiness', 'false');
    drawerMarketplace.setAttribute('data-zero-static-secrets', 'true');
    drawerMarketplace.setAttribute('data-never-mutates-decapod', 'true');
    drawerMarketplace.setAttribute('data-wave4a-tab', uiState.marketplaceTab);

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Extension Marketplace & Wizards'));
    titleWrap.appendChild(el('span', 'gov-pill is-ok mono', 'Zero-Static-Secret'));
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close Marketplace');
    closeBtn.addEventListener('click', () => openMarketplace(false));
    head.appendChild(closeBtn);
    drawerMarketplace.appendChild(head);

    const cat = store.marketplaceCatalog;
    if (uiState.marketplaceBusy && !cat) {
      drawerMarketplace.appendChild(el('p', 'dim', 'Loading curated Extension Marketplace catalog and Trust Badges...'));
      return;
    }
    if (!cat) {
      drawerMarketplace.appendChild(el('p', 'dim', 'Extension Marketplace unavailable on this host adapter.'));
      return;
    }

    drawerMarketplace.setAttribute('data-marketplace-schema', cat.schema_version || 'darkmatter.marketplace_catalog.v1');
    drawerMarketplace.appendChild(el('div', 'sdlc-authority-note', cat.authority_boundary || 'Zero static secrets; fail-closed trust badges.'));
    if (uiState.marketplaceNotice) {
      drawerMarketplace.appendChild(el('div', 'gov-subline mono', uiState.marketplaceNotice));
    }

    drawerMarketplace.appendChild(makeWave3BTabs([
      { id: 'catalog', label: `Catalog (${cat.matched_count || (cat.extensions || []).length})` },
      { id: 'wizard', label: `Guided Wizard (${uiState.marketplaceSelectedExt})` },
    ], uiState.marketplaceTab, (nextTab) => {
      uiState.marketplaceTab = nextTab;
      renderMarketplaceDrawer();
      if (nextTab === 'wizard' && store.marketplaceWizard?.extension?.id !== uiState.marketplaceSelectedExt) {
        void store.loadMarketplaceWizard({ extensionId: uiState.marketplaceSelectedExt });
      }
    }));

    const body = el('div', 'ext-body');
    const tab = uiState.marketplaceTab;

    if (tab === 'catalog') {
      const sec = el('section', 'ext-section');
      sec.appendChild(el('div', 'pop-label', `Curated Ecosystem Extensions (${(cat.extensions || []).length} verified)`));
      for (const ext of cat.extensions || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.extensionId = ext.id;
        card.dataset.trustStatus = ext.trust?.trust_status || 'unverified_fail_closed';
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title', `${ext.name} (${ext.vendor})`));
        top.appendChild(el('span', `gov-pill ${ext.trust?.trust_status === 'verified' ? 'is-ok' : 'is-warn'} mono`, ext.execution_posture));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline', ext.summary));
        card.appendChild(el('div', 'gov-subline mono', `runtime=${ext.runtime} · auth=${ext.auth_mechanism} · egress=${(ext.allowed_egress_hosts || []).join(', ') || 'zero_egress'}`));
        const badgeRow = el('div', 'wave4a-badge-row');
        for (const b of ext.trust?.verified_badges || []) {
          badgeRow.appendChild(el('span', `gov-pill ${b === 'Unverified' ? 'is-warn' : 'is-muted'} mono`, b));
        }
        card.appendChild(badgeRow);
        const wizBtn = el('button', 'mesh-lens-btn', 'Launch Zero-Secret Wizard');
        wizBtn.type = 'button';
        wizBtn.dataset.wizardLaunch = ext.id;
        wizBtn.addEventListener('click', async () => {
          uiState.marketplaceSelectedExt = ext.id;
          uiState.marketplaceTab = 'wizard';
          uiState.marketplaceNotice = '';
          await store.loadMarketplaceWizard({ extensionId: ext.id });
          renderMarketplaceDrawer();
        });
        card.appendChild(wizBtn);
        sec.appendChild(card);
      }
      body.appendChild(sec);
    } else if (tab === 'wizard') {
      const wiz = store.marketplaceWizard;
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-wizard-schema', wiz?.schema_version || 'darkmatter.marketplace_wizard.v1');
      sec.setAttribute('data-never-writes-static-secrets', 'true');
      sec.appendChild(el('div', 'pop-label', `Guided Zero-Static-Secret Wizard: ${wiz?.extension?.name || uiState.marketplaceSelectedExt}`));
      if (!wiz) {
        sec.appendChild(el('p', 'dim', 'Select an extension to generate OIDC / WIF / JWT templates...'));
      } else {
        sec.appendChild(el('div', 'wave3b-merkle-box mono', `canary_safety_check=${String(Boolean(wiz.canary_safety_check?.passed))} · static_secrets_permitted=false · writes_to_disk=false · mutates_decapod_dir=false`));
        sec.appendChild(el('div', 'pop-label', 'extensions.toml (0600 Host Config)'));
        sec.appendChild(el('pre', 'wave4a-code-block mono', wiz.extensions_toml || ''));
        sec.appendChild(el('div', 'pop-label', wiz.provider_policy_title || 'Provider Policy Template'));
        sec.appendChild(el('pre', 'wave4a-code-block mono', wiz.provider_policy_template || ''));
        for (const st of wiz.steps || []) {
          const card = el('div', 'gov-item-card');
          card.appendChild(el('div', 'gov-item-title', `${st.step_number}. ${st.title}`));
          card.appendChild(el('div', 'gov-subline', st.detail));
          sec.appendChild(card);
        }
      }
      body.appendChild(sec);
    }

    drawerMarketplace.appendChild(body);
  }

  async function openMarketplace(open, opts = {}) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'marketplace' : null);
    uiState.marketplaceOpen = next;
    if (opts.tab) uiState.marketplaceTab = String(opts.tab);
    if (opts.extensionId) uiState.marketplaceSelectedExt = String(opts.extensionId);
    if (next) {
      uiState.marketplaceBusy = true;
      renderMarketplaceDrawer();
      syncOverlayVisibility();
      await store.loadMarketplaceCatalog(opts);
      await store.loadMarketplaceWizard({ extensionId: uiState.marketplaceSelectedExt });
      uiState.marketplaceBusy = false;
      renderMarketplaceDrawer();
    }
    syncOverlayVisibility();
  }





  function renderSandboxDrawer() {
    if (!drawerSandbox) return;
    drawerSandbox.replaceChildren();
    drawerSandbox.setAttribute('data-authoritative', 'false');
    drawerSandbox.setAttribute('data-grants-readiness', 'false');
    drawerSandbox.setAttribute('data-bypasses-decapod-validate', 'false');
    drawerSandbox.setAttribute('data-zero-repo-writes', 'true');
    drawerSandbox.setAttribute('data-epistemic-label', 'CounterfactualEstimate');
    drawerSandbox.setAttribute('data-wave4b-tab', uiState.sandboxTab);

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Counterfactual What-If Sandbox'));
    titleWrap.appendChild(el('span', 'gov-pill is-warn mono', 'CounterfactualEstimate'));
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close Counterfactual Sandbox');
    closeBtn.addEventListener('click', () => openSandbox(false));
    head.appendChild(closeBtn);
    drawerSandbox.appendChild(head);

    const ov = store.sandboxOverview;
    const rep = store.sandboxReport || ov?.default_preview_report || null;
    if (uiState.sandboxBusy && !ov && !rep) {
      drawerSandbox.appendChild(el('p', 'dim', 'Loading zero-write counterfactual topology baseline...'));
      return;
    }
    if (!ov && !rep) {
      drawerSandbox.appendChild(el('p', 'dim', 'Counterfactual sandbox unavailable on this host adapter.'));
      return;
    }

    const remoteGuarded = Boolean(ov?.remote_view_read_only || !ov?.can_simulate_local || store.isRemoteReadOnly?.());
    drawerSandbox.setAttribute('data-remote-guarded', String(remoteGuarded));
    drawerSandbox.setAttribute('data-sandbox-schema', rep?.schema_version || ov?.schema_version || 'decapod.simulation-report.v1');

    const banner = el('div', 'wave4b-counterfactual-banner');
    banner.setAttribute('data-epistemic-distinction', 'translucent_dashed');
    banner.textContent = `HYPOTHETICAL CounterfactualEstimate (authoritative=false, grants_readiness=false, zero_repo_writes=true). Confidence=${rep?.confidence || 'unobserved'} | Risk=${rep?.overall_risk_level || 'unobserved'}.`;
    drawerSandbox.appendChild(banner);
    if (uiState.sandboxNotice) {
      drawerSandbox.appendChild(el('div', 'gov-subline mono', uiState.sandboxNotice));
    }

    drawerSandbox.appendChild(makeWave3BTabs([
      { id: 'blast', label: 'Blast Radius' },
      { id: 'deltas', label: 'IAM / SQL / PQ' },
      { id: 'presets', label: 'Scenarios' },
    ], uiState.sandboxTab, (nextTab) => {
      uiState.sandboxTab = nextTab;
      renderSandboxDrawer();
    }));

    const body = el('div', 'ext-body');
    const tab = uiState.sandboxTab;

    if (tab === 'blast' && rep) {
      const br = rep.blast_radius || {};
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-sandbox-blast-radius', 'true');
      sec.appendChild(el('div', 'pop-label', `${rep.title || 'Counterfactual Scenario'} (direct=${br.direct_count || 0}, transitive=${br.transitive_count || 0})`));
      sec.appendChild(el('div', 'gov-subline mono', `anchor=${rep.repo_id}@${String(rep.anchor?.commit_sha || 'unobserved').slice(0, 12)} · hops=${br.max_observed_hops || 0} · digest=${String(rep.simulation_digest_sha256 || '').slice(0, 12)}`));
      for (const gn of br.ghost_nodes || []) {
        const card = el('div', 'gov-item-card');
        card.dataset.overlayStyle = gn.overlay_style || 'translucent_dashed';
        const top = el('div', 'gov-item-top');
        top.appendChild(el('span', 'gov-item-title mono', gn.component_id));
        top.appendChild(el('span', 'gov-pill is-warn mono', `hop ${gn.hop_distance} · ${gn.impact_kind}`));
        card.appendChild(top);
        card.appendChild(el('div', 'gov-subline', gn.detail || 'Simulated counterfactual node'));
        sec.appendChild(card);
      }
      if (rep.historical_priors?.disclosure) {
        sec.appendChild(el('div', 'gov-subline mono', `Priors (${rep.historical_priors.prior_basis}): ${rep.historical_priors.disclosure}`));
      }
      for (const d of rep.unobserved_disclosures || []) {
        sec.appendChild(el('div', 'gov-subline', `Unobserved disclosure: ${d}`));
      }
      const drafts = buildSandboxRemediationDrafts(rep, store);
      if (drafts.length > 0 && !remoteGuarded) {
        const qBtn = el('button', 'mesh-lens-btn', `Queue ${drafts.length} Remediation Task(s)`);
        qBtn.type = 'button';
        qBtn.addEventListener('click', async () => {
          const res = await queueEvidenceFindingAsTask(store, drafts[0]);
          uiState.sandboxNotice = res?.ok ? `Queued remediation task ${res.id}` : (res?.message || res?.error || 'Read-only view.');
          renderSandboxDrawer();
        });
        sec.appendChild(qBtn);
      }
      body.appendChild(sec);
    } else if (tab === 'deltas' && rep) {
      const sec = el('section', 'ext-section');
      const iam = rep.secret_iam_delta || {};
      const mig = rep.migration_impact || {};
      const pq = rep.pq_cbom_delta || {};
      const sc = rep.scorecard_shift || {};

      const iamCard = el('div', 'gov-item-card');
      iamCard.appendChild(el('div', 'gov-item-title', `IAM & Secret Boundary Delta (${iam.drift_classification || 'unobserved'})`));
      iamCard.appendChild(el('div', 'gov-subline mono', `zero_secret_values=${String(Boolean(iam.zero_secret_values))} · over_scoped=${iam.baseline_over_scoped || 0}->${iam.projected_over_scoped || 0}`));
      sec.appendChild(iamCard);

      const migCard = el('div', 'gov-item-card');
      migCard.appendChild(el('div', 'gov-item-title', `SQL Migration Lock Impact (risk=${mig.overall_lock_risk || 'none'})`));
      migCard.appendChild(el('div', 'gov-subline mono', `breaking=${mig.breaking_lock_count || 0} · additive_safe=${mig.additive_safe_count || 0}`));
      for (const f of mig.findings || []) {
        migCard.appendChild(el('div', 'gov-subline', `${f.path}: ${f.compatibility_class} (${f.lock_risk}) - ${f.reason}`));
      }
      sec.appendChild(migCard);

      const pqCard = el('div', 'gov-item-card');
      pqCard.appendChild(el('div', 'gov-item-title', `PQ-CBOM Delta (${pq.delta_direction || 'unobserved'})`));
      pqCard.appendChild(el('div', 'gov-subline mono', `weak=${pq.baseline_weak_count ?? 'null'}->${pq.projected_weak_count ?? 'null'} · pq_ready=${pq.baseline_pq_ready_count ?? 'null'}->${pq.projected_pq_ready_count ?? 'null'}`));
      sec.appendChild(pqCard);

      const scCard = el('div', 'gov-item-card');
      scCard.appendChild(el('div', 'gov-item-title', `Scorecard Tier Shift (${sc.baseline_overall_tier || 'unobserved'} -> ${sc.projected_overall_tier || 'unobserved'})`));
      if ((sc.impacted_controls || []).length > 0) {
        scCard.appendChild(el('div', 'gov-subline mono', `Impacted controls: ${sc.impacted_controls.join(', ')}`));
      }
      sec.appendChild(scCard);
      body.appendChild(sec);
    } else {
      const sec = el('section', 'ext-section');
      sec.appendChild(el('div', 'pop-label', `Counterfactual Scenarios (${(ov?.presets || []).length})`));
      if (remoteGuarded) {
        sec.appendChild(el('div', 'gov-subline mono', 'Remote / preview mode uses read-only counterfactual preview; loopback POST requires local desktop session.'));
      }
      for (const p of ov?.presets || []) {
        const card = el('div', 'gov-item-card');
        card.appendChild(el('div', 'gov-item-title', p.title));
        card.appendChild(el('div', 'gov-subline', p.summary));
        const runBtn = el('button', 'mesh-lens-btn', remoteGuarded ? 'Preview What-If' : 'Run Simulation');
        runBtn.type = 'button';
        runBtn.addEventListener('click', async () => {
          uiState.sandboxBusy = true;
          renderSandboxDrawer();
          const res = await store.runSandboxSimulation({
            scenarioId: p.preset_id,
            title: p.title,
            mutations: p.mutations,
          });
          uiState.sandboxBusy = false;
          uiState.sandboxNotice = res?.ok ? `Simulated "${p.title}" (CounterfactualEstimate, zero writes).` : (res?.message || res?.error || 'Simulation failed.');
          uiState.sandboxTab = 'blast';
          renderSandboxDrawer();
        });
        card.appendChild(runBtn);
        sec.appendChild(card);
      }
      body.appendChild(sec);
    }

    drawerSandbox.appendChild(body);
  }

  async function openSandbox(open, opts = {}) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'sandbox' : null);
    uiState.sandboxOpen = next;
    if (opts.tab) uiState.sandboxTab = String(opts.tab);
    if (next) {
      uiState.sandboxBusy = true;
      renderSandboxDrawer();
      syncOverlayVisibility();
      await store.loadSandboxOverview();
      uiState.sandboxBusy = false;
      renderSandboxDrawer();
    }
    syncOverlayVisibility();
  }

  function renderDiligenceDrawer() {
    if (!drawerDiligence) return;
    drawerDiligence.replaceChildren();
    drawerDiligence.setAttribute('data-grants-readiness', 'false');
    drawerDiligence.setAttribute('data-bypasses-decapod-validate', 'false');
    drawerDiligence.setAttribute('data-zero-source-code-exposed', 'true');
    drawerDiligence.setAttribute('data-zero-secret-values', 'true');
    drawerDiligence.setAttribute('data-wave4b-tab', uiState.diligenceTab);

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'M&A Diligence & Sovereign Air-Gap'));
    const ag = store.diligenceAirGap;
    if (ag?.air_gap_enforced) {
      titleWrap.appendChild(el('span', 'wave4b-airgap-badge mono', ag.sovereign_region_badge || 'AIR-GAP'));
    }
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close Diligence Room');
    closeBtn.addEventListener('click', () => openDiligence(false));
    head.appendChild(closeBtn);
    drawerDiligence.appendChild(head);

    const room = store.diligenceRoom;
    const partner = store.diligencePartnerView;
    if (uiState.diligenceBusy && !room && !ag) {
      drawerDiligence.appendChild(el('p', 'dim', 'Compiling redacted source-free diligence room and air-gap posture...'));
      return;
    }

    drawerDiligence.appendChild(el('div', 'sdlc-authority-note', room?.authority_boundary || ag?.authority_boundary || 'Zero source code exposed, zero secret values, grants_readiness=false.'));
    if (uiState.diligenceNotice) {
      drawerDiligence.appendChild(el('div', 'gov-subline mono', uiState.diligenceNotice));
    }

    drawerDiligence.appendChild(makeWave3BTabs([
      { id: 'room', label: 'M&A Room' },
      { id: 'airgap', label: 'Sovereign Air-Gap' },
      { id: 'partner', label: 'Partner View' },
    ], uiState.diligenceTab, (nextTab) => {
      uiState.diligenceTab = nextTab;
      renderDiligenceDrawer();
      if (nextTab === 'airgap' && !store.diligenceAirGap) void store.loadDiligenceAirGap();
      if (nextTab === 'partner' && !store.diligencePartnerView) void store.loadDiligencePartnerView();
    }));

    const body = el('div', 'ext-body');
    const tab = uiState.diligenceTab;

    if (tab === 'room') {
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-diligence-schema', room?.schema_version || 'darkmatter.diligence_room.v1');
      if (!room) {
        sec.appendChild(el('p', 'dim', 'M&A diligence room unavailable on this host adapter.'));
      } else {
        sec.appendChild(el('div', 'wave3b-merkle-box mono', `zero_source=${String(Boolean(room.zero_source_code_exposed))} · zero_secrets=${String(Boolean(room.zero_secret_values))} · ceiling=${room.fleet_ceiling_tier} · merkle=${String(room.aggregated_merkle_root_sha256 || '').slice(0, 14)}`));
        for (const r of room.repos || []) {
          const card = el('div', 'gov-item-card');
          const top = el('div', 'gov-item-top');
          top.appendChild(el('span', 'gov-item-title', `${r.name || r.repo_id} (${r.maturity_tier})`));
          top.appendChild(el('span', `wave4a-tier-pill tier-${r.maturity_tier || 'unobserved'} mono`, r.exact_checks_ratio_label || 'unobserved'));
          card.appendChild(top);
          card.appendChild(el('div', 'gov-subline mono', `topology: ${r.architecture?.component_count || 0} comps, ${r.architecture?.edge_count || 0} edges, ${r.architecture?.iac_resource_count || 0} IaC`));
          card.appendChild(el('div', 'gov-subline mono', `sbom: ${r.dependency_sbom?.observed_packages_total || 0} pkgs · license=${r.dependency_sbom?.license_posture || 'unobserved'} · cve=${r.dependency_sbom?.cve_feed_status || 'unobserved'}`));
          card.appendChild(el('div', 'gov-subline mono', `pq_debt=${r.pq_cbom_debt?.debt_severity || 'unobserved'} · bus_factor=${r.bus_factor?.concentration_band || 'unobserved'} (zero_pii=true)`));
          card.appendChild(el('div', 'gov-subline mono', `compliance_merkle=${String(r.compliance_merkle?.merkle_root_sha256 || '').slice(0, 16)} (${r.compliance_merkle?.total_controls || 0} controls)`));
          sec.appendChild(card);
        }
        sec.appendChild(el('div', 'gov-subline mono', `Redacted artifacts: ${(room.redacted_artifacts || []).join(', ')}`));
      }
      body.appendChild(sec);
    } else if (tab === 'airgap') {
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-airgap-schema', ag?.schema_version || 'darkmatter.airgap_status.v1');
      if (!ag) {
        sec.appendChild(el('p', 'dim', 'Sovereign Air-Gap status unavailable on this host adapter.'));
      } else {
        sec.appendChild(el('div', 'wave3b-merkle-box mono', `air_gap_enforced=${String(Boolean(ag.air_gap_enforced))} · egress_allowed=${String(Boolean(ag.external_network_egress_allowed))} · region=${ag.sovereign_region_badge} · control_plane=${ag.customer_hosted_control_plane}`));
        const ob = ag.offline_bundle || {};
        const bCard = el('div', 'gov-item-card');
        bCard.appendChild(el('div', 'gov-item-title', `Offline Bundle Sync (${ob.status || 'ready_awaiting_bundle'})`));
        bCard.appendChild(el('div', 'gov-subline mono', `schema=${ob.schema_version || 'dactyl.bundle_sync.v1'} · matched=${String(Boolean(ob.digest_matched))} · sha256=${String(ob.computed_sha256 || 'none').slice(0, 16)}`));
        bCard.appendChild(el('div', 'gov-subline', ob.verification_disclosure || ''));
        sec.appendChild(bCard);

        sec.appendChild(el('div', 'pop-label', `Connector Air-Gap Posture (supported=${ag.supported_in_air_gap_count || 0}, unsupported=${ag.unsupported_in_air_gap_count || 0})`));
        for (const c of ag.connectors || []) {
          const card = el('div', 'gov-item-card');
          card.dataset.airgapStatus = c.status;
          const top = el('div', 'gov-item-top');
          top.appendChild(el('span', 'gov-item-title mono', c.connector_id));
          top.appendChild(el('span', `gov-pill ${c.status === 'unsupported_in_air_gap' ? 'is-warn' : 'is-ok'} mono`, c.status));
          card.appendChild(top);
          card.appendChild(el('div', 'gov-subline', c.reason));
          sec.appendChild(card);
        }
      }
      body.appendChild(sec);
    } else {
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-partner-schema', partner?.schema_version || 'darkmatter.partner_view.v1');
      if (!partner) {
        sec.appendChild(el('p', 'dim', 'Scoped Cross-Org Partner view unavailable on this host adapter.'));
      } else {
        sec.appendChild(el('div', 'wave3b-merkle-box mono', `partner=${partner.partner_org_id} · expires=${partner.expires_at} · revoked=${String(Boolean(partner.revoked))} · zero_cross_tenant=${String(Boolean(partner.zero_cross_tenant_leakage))}`));
        sec.appendChild(el('div', 'gov-subline mono', `Allowlisted slices (${PARTNER_ALLOWED_SLICES.length} max): ${(partner.granted_slices || []).join(', ')}`));
        sec.appendChild(el('div', 'gov-subline mono', `Redacted fields: ${(partner.redacted_fields || []).join(', ')}`));
        for (const pr of partner.repos || []) {
          const card = el('div', 'gov-item-card');
          card.appendChild(el('div', 'gov-item-title mono', `${pr.repo_id}@${String(pr.anchor?.commit_sha || '').slice(0, 12)}`));
          card.appendChild(el('div', 'gov-subline mono', `tier=${pr.maturity_tier || 'withheld'} · merkle=${String(pr.compliance_merkle?.merkle_root_sha256 || 'withheld').slice(0, 14)}`));
          sec.appendChild(card);
        }
      }
      body.appendChild(sec);
    }

    drawerDiligence.appendChild(body);
  }

  async function openDiligence(open, opts = {}) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'diligence' : null);
    uiState.diligenceOpen = next;
    if (opts.tab) uiState.diligenceTab = String(opts.tab);
    if (next) {
      uiState.diligenceBusy = true;
      renderDiligenceDrawer();
      syncOverlayVisibility();
      await Promise.all([
        store.loadDiligenceRoom(),
        store.loadDiligenceAirGap(),
        store.loadDiligencePartnerView(),
      ]);
      uiState.diligenceBusy = false;
      renderDiligenceDrawer();
    }
    syncOverlayVisibility();
  }

  function renderFormalDrawer() {
    if (!drawerFormal) return;
    drawerFormal.replaceChildren();
    drawerFormal.setAttribute('data-grants-readiness', 'false');
    drawerFormal.setAttribute('data-bypasses-decapod-validate', 'false');
    drawerFormal.setAttribute('data-zero-employee-surveillance', 'true');
    drawerFormal.setAttribute('data-wave4b-tab', uiState.formalTab);

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Formal Proofs, PQ Graph & Outcomes'));
    const strata = store.formalStrata;
    const sum = strata?.summary || {};
    titleWrap.appendChild(el('span', 'gov-pill is-accent mono', `discharged=${sum.discharged_count ?? 'null'}/${sum.total_obligations ?? 'null'}`));
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close Formal Verification Drawer');
    closeBtn.addEventListener('click', () => openFormal(false));
    head.appendChild(closeBtn);
    drawerFormal.appendChild(head);

    const pq = store.formalPQGraph;
    const out = store.formalOutcomes;
    if (uiState.formalBusy && !strata && !pq && !out) {
      drawerFormal.appendChild(el('p', 'dim', 'Loading formal verification strata, federated PQ seals, and strategic outcomes...'));
      return;
    }

    drawerFormal.appendChild(el('div', 'sdlc-authority-note', strata?.authority_boundary || 'Strict 5-way formal verdict honesty (grants_readiness=false); SolverTimeout and SolverUnavailable never count as proved.'));
    if (uiState.formalNotice) {
      drawerFormal.appendChild(el('div', 'gov-subline mono', uiState.formalNotice));
    }

    drawerFormal.appendChild(makeWave3BTabs([
      { id: 'strata', label: 'Proof Strata' },
      { id: 'pq', label: 'PQ Attestation Graph' },
      { id: 'outcomes', label: 'Strategic Outcomes' },
    ], uiState.formalTab, (nextTab) => {
      uiState.formalTab = nextTab;
      renderFormalDrawer();
      if (nextTab === 'pq' && !store.formalPQGraph) void store.loadFormalPQGraph();
      if (nextTab === 'outcomes' && !store.formalOutcomes) void store.loadFormalOutcomes();
    }));

    const body = el('div', 'ext-body');
    const tab = uiState.formalTab;

    if (tab === 'strata') {
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-formal-schema', strata?.schema_version || 'decapod.formal-proof.v1');
      if (!strata) {
        sec.appendChild(el('p', 'dim', 'Formal proof strata unavailable on this host adapter.'));
      } else {
        sec.appendChild(el('div', 'wave3b-merkle-box mono', `discharged=${sum.discharged_count ?? 'null'} · counterexample=${sum.counterexample_count ?? 'null'} · timeout=${sum.solver_timeout_count ?? 'null'} · unavailable=${sum.solver_unavailable_count ?? 'null'} · drift_invalidated=${sum.invalidated_by_digest_drift_count || 0}`));
        const remoteGuarded = Boolean(strata.remote_view_read_only || store.isRemoteReadOnly?.());
        for (const ob of strata.obligations || []) {
          const card = el('div', 'gov-item-card');
          card.dataset.prover = ob.prover;
          card.dataset.effectiveVerdict = ob.effective_verdict;
          card.dataset.dischargedVerified = String(isFormalProofDischarged(ob));
          const top = el('div', 'gov-item-top');
          top.appendChild(el('span', 'gov-item-title', `[${ob.prover}] ${ob.title}`));
          const vClass = ob.effective_verdict === 'ProofObligationDischarged'
            ? 'verdict-discharged'
            : (ob.effective_verdict === 'CounterexampleFound' ? 'verdict-counterexample' : 'verdict-timeout');
          top.appendChild(el('span', `wave4b-verdict-pill ${vClass} mono`, ob.effective_verdict));
          card.appendChild(top);
          card.appendChild(el('div', 'gov-subline mono', `${ob.component_id} · ${ob.spec_path}${ob.line ? `:${ob.line}` : ''} · drift_invalidated=${String(Boolean(ob.invalidated_by_digest_drift))}`));
          if (ob.counterexample) {
            const ceBox = el('div', 'wave4a-code-block mono');
            ceBox.setAttribute('data-counterexample-trace', 'true');
            ceBox.textContent = `Violated: ${ob.counterexample.invariant_violated} (${ob.counterexample.path}:${ob.counterexample.line || 0})\n${(ob.counterexample.steps || []).join('\n')}`;
            card.appendChild(ceBox);
          }
          sec.appendChild(card);
        }
        const ceDrafts = buildFormalCounterexampleTodoDrafts(strata, store);
        if (ceDrafts.length > 0 && !remoteGuarded) {
          const ceBtn = el('button', 'mesh-lens-btn', `Queue ${ceDrafts.length} Counterexample Task(s)`);
          ceBtn.type = 'button';
          ceBtn.addEventListener('click', async () => {
            const res = await queueEvidenceFindingAsTask(store, ceDrafts[0]);
            uiState.formalNotice = res?.ok ? `Queued counterexample todo ${res.id}` : (res?.message || res?.error || 'Read-only view.');
            renderFormalDrawer();
          });
          sec.appendChild(ceBtn);
        }
      }
      body.appendChild(sec);
    } else if (tab === 'pq') {
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-pq-schema', pq?.schema_version || 'decapod.crypto-agility.v1');
      if (!pq) {
        sec.appendChild(el('p', 'dim', 'Federated PQ attestation graph unavailable on this host adapter.'));
      } else {
        const s = pq.summary || {};
        sec.appendChild(el('div', 'wave3b-merkle-box mono', `FIPS-203=${s.fips_203_mlkem_count ?? 'null'} · FIPS-204=${s.fips_204_mldsa_count ?? 'null'} · FIPS-205=${s.fips_205_slhdsa_count ?? 'null'} · 30yr_sealed=${s.archival_30yr_sealed_count ?? 'null'} · weak_links=${s.classical_weak_link_count ?? 'null'}`));
        for (const seal of pq.seals || []) {
          const card = el('div', 'gov-item-card');
          card.dataset.archivalCustody = seal.archival_custody_30yr;
          card.dataset.weakLink = String(Boolean(seal.is_classical_weak_link));
          const top = el('div', 'gov-item-top');
          top.appendChild(el('span', 'gov-item-title mono', seal.subject_id));
          top.appendChild(el('span', `gov-pill ${seal.is_classical_weak_link ? 'is-danger' : (seal.quantum_safe ? 'is-ok' : 'is-warn')} mono`, seal.archival_custody_30yr));
          card.appendChild(top);
          card.appendChild(el('div', 'gov-subline mono', `KEM=${seal.kem_algorithm} · Sig=${seal.signature_algorithm} · FIPS=${(seal.fips_standards || []).join(',') || 'none'}`));
          card.appendChild(el('div', 'gov-subline', seal.disclosure || ''));
          sec.appendChild(card);
        }
      }
      body.appendChild(sec);
    } else {
      const sec = el('section', 'ext-section');
      sec.setAttribute('data-outcomes-schema', out?.schema_version || 'darkmatter.strategic_outcomes.v1');
      if (!out) {
        sec.appendChild(el('p', 'dim', 'Strategic outcome steering unavailable on this host adapter.'));
      } else {
        sec.appendChild(el('div', 'wave3b-merkle-box mono', `overall=${out.exact_overall_ratio_label || 'unobserved (0/0)'} · zero_employee_surveillance=${String(Boolean(out.zero_employee_surveillance))} · null_never_zero=true`));
        for (const initItem of out.initiatives || []) {
          const card = el('div', 'gov-item-card');
          const top = el('div', 'gov-item-top');
          top.appendChild(el('span', 'gov-item-title', initItem.title));
          top.appendChild(el('span', 'gov-pill is-accent mono', `${initItem.exact_ratio_label || 'unobserved'} · ${initItem.horizon}`));
          card.appendChild(top);
          card.appendChild(el('div', 'gov-subline mono', `invariant=${initItem.architectural_invariant} · status=${initItem.status}`));
          card.appendChild(el('div', 'gov-subline', initItem.economic_risk_indicator || ''));
          sec.appendChild(card);
        }
        sec.appendChild(el('div', 'pop-label', `Autonomous Maintenance Fleet Waves (${(out.autonomous_fleet_waves || []).length})`));
        for (const wv of out.autonomous_fleet_waves || []) {
          const card = el('div', 'gov-item-card');
          card.appendChild(el('div', 'gov-item-title', `${wv.label} (${wv.exact_ratio_label})`));
          card.appendChild(el('div', 'gov-subline', wv.disclosure));
          sec.appendChild(card);
        }
      }
      body.appendChild(sec);
    }

    drawerFormal.appendChild(body);
  }

  async function openFormal(open, opts = {}) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'formal' : null);
    uiState.formalOpen = next;
    if (opts.tab) uiState.formalTab = String(opts.tab);
    if (next) {
      uiState.formalBusy = true;
      renderFormalDrawer();
      syncOverlayVisibility();
      await Promise.all([
        store.loadFormalStrata(),
        store.loadFormalPQGraph(),
        store.loadFormalOutcomes(),
      ]);
      uiState.formalBusy = false;
      renderFormalDrawer();
    }
    syncOverlayVisibility();
  }





  function renderControlPlaneDrawer() {
    if (!drawerControlPlane) return;
    drawerControlPlane.replaceChildren();
    if (!uiState.controlPlaneOpen) return;

    const manifest = store.controlPlaneManifest;
    const agentCfg = store.controlPlaneAgentConfig;
    const activeRole = manifest?.principal?.role || store.controlPlaneRole || 'org_admin';
    const activeAAL = manifest?.principal?.aal || store.controlPlaneAAL || 'aal1';
    const remoteLocked = Boolean(manifest?.remote_view_read_only || manifest?.principal?.read_only_locked);
    const isObserver = activeRole === 'overseer' || remoteLocked;
    const isContributor = activeRole === 'contributor' && !remoteLocked;
    const isAdmin = activeRole === 'org_admin' && !remoteLocked;

    drawerControlPlane.setAttribute('data-cp-role', activeRole);
    drawerControlPlane.setAttribute('data-cp-aal', activeAAL);
    drawerControlPlane.setAttribute('data-cp-tab', uiState.controlPlaneTab);
    drawerControlPlane.setAttribute('data-cp-domain', uiState.controlPlaneDomain);
    drawerControlPlane.setAttribute('data-cp-readonly', String(isObserver));
    drawerControlPlane.setAttribute('data-cp-admin-controls-omitted', String(!isAdmin));

    const head = el('div', 'ext-head');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Control & Access Plane'));
    const roleLabel = isAdmin ? 'Org Admin' : (isContributor ? 'Contributor' : 'Observer');
    titleWrap.appendChild(el('span', 'gov-pill is-accent mono', roleLabel));
    if (isObserver) {
      const obsPill = el('span', 'cp-aal-badge is-readonly mono', 'observe_only');
      obsPill.setAttribute('data-cp-observe-only', 'true');
      titleWrap.appendChild(obsPill);
    }
    if (manifest?.source_free) {
      const sfPill = el('span', 'gov-pill mono', 'source_free');
      sfPill.setAttribute('data-cp-source-free', 'true');
      titleWrap.appendChild(sfPill);
    }
    head.appendChild(titleWrap);

    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close Control and Access Plane');
    closeBtn.addEventListener('click', () => openControlPlane(false));
    head.appendChild(closeBtn);
    drawerControlPlane.appendChild(head);

    if (uiState.controlPlaneBusy && !manifest) {
      drawerControlPlane.appendChild(el('p', 'dim', 'Loading role-aware control-plane manifest and effective runtime configuration...'));
      return;
    }

    drawerControlPlane.appendChild(el(
      'div',
      'sdlc-authority-note',
      manifest?.authority_boundary || 'Zero plaintext secrets (ZeroSecretGate enforced), role-scoped access, AAL2 step-up on Org Admin mutations, grants_readiness=false.',
    ));


    const roleBar = el('div', 'cp-role-bar');
    const switcher = el('div', 'cp-role-switcher');
    switcher.setAttribute('data-cp-role-switcher', 'true');
    const roleMeta = [
      { id: 'org_admin', label: 'Org Admin' },
      { id: 'contributor', label: 'Contributor' },
      { id: 'overseer', label: 'Observer' },
    ];
    for (const rm of roleMeta) {
      const rBtn = el('button', `cp-role-btn${activeRole === rm.id ? ' is-active' : ''}`, rm.label);
      rBtn.type = 'button';
      rBtn.dataset.cpSelectRole = rm.id;
      rBtn.setAttribute('aria-pressed', String(activeRole === rm.id));
      if (manifest?.remote_view_read_only && rm.id !== 'overseer') {
        rBtn.disabled = true;
      }
      rBtn.addEventListener('click', async () => {
        if (manifest?.remote_view_read_only) return;
        uiState.controlPlaneNotice = '';
        uiState.controlPlaneStepUpPrompt = null;
        uiState.goldenKeyRevokeConfirmOpen = false;
        uiState.goldenKeyRevokeReason = '';
        store.controlPlaneRole = rm.id;
        await Promise.all([
          store.loadControlPlaneManifest({ role: rm.id, aal: store.controlPlaneAAL }),
          store.loadControlPlaneAgentConfig({ role: rm.id, aal: store.controlPlaneAAL }),
        ]);
        renderControlPlaneDrawer();
      });
      switcher.appendChild(rBtn);
    }
    roleBar.appendChild(switcher);

    const statusMeta = el('div', 'cp-input-row');
    statusMeta.appendChild(el('span', 'gov-pill mono', manifest?.runtime_mode || 'local_mode'));
    if (isAdmin) {
      const aalVerified = activeAAL === 'aal2' || activeAAL === 'aal3';
      const aalBadge = el(
        'span',
        `cp-aal-badge${aalVerified ? ' is-verified' : ''} mono`,
        aalVerified ? 'AAL2 Verified' : 'AAL1 · Step-Up Required',
      );
      aalBadge.setAttribute('data-cp-aal-badge', activeAAL);
      statusMeta.appendChild(aalBadge);
      const stepBtn = el('button', 'ext-action-btn', aalVerified ? 'Drop to AAL1' : 'Step Up AAL2');
      stepBtn.type = 'button';
      stepBtn.dataset.cpStepUp = aalVerified ? 'aal1' : 'aal2';
      stepBtn.addEventListener('click', async () => {
        const nextAAL = aalVerified ? 'aal1' : 'aal2';
        store.controlPlaneAAL = nextAAL;
        if (nextAAL === 'aal2') uiState.controlPlaneStepUpPrompt = null;
        uiState.controlPlaneNotice = nextAAL === 'aal2'
          ? 'AAL2 step-up active for session (CLI equivalent: decapod auth step-up).'
          : 'Returned to AAL1 (Org Admin mutations require AAL2 step-up).';
        await Promise.all([
          store.loadControlPlaneManifest({ role: 'org_admin', aal: nextAAL }),
          store.loadControlPlaneAgentConfig({ role: 'org_admin', aal: nextAAL }),
        ]);
        renderControlPlaneDrawer();
      });
      statusMeta.appendChild(stepBtn);
    } else if (isContributor) {
      const cBadge = el('span', 'cp-aal-badge is-readonly mono', 'Contributor Scoped');
      cBadge.setAttribute('data-cp-contributor-badge', 'true');
      statusMeta.appendChild(cBadge);
    } else {
      const oBadge = el('span', 'cp-aal-badge is-readonly mono', 'Read-Only Observer');
      oBadge.setAttribute('data-cp-observer-badge', 'true');
      statusMeta.appendChild(oBadge);
    }
    roleBar.appendChild(statusMeta);
    drawerControlPlane.appendChild(roleBar);

    if (uiState.controlPlaneNotice) {
      const noteEl = el('div', 'gov-subline mono', uiState.controlPlaneNotice);
      noteEl.setAttribute('data-cp-notice', 'true');
      drawerControlPlane.appendChild(noteEl);
    }

    const domains = Array.isArray(manifest?.domains) ? manifest.domains : [];
    const tabBar = makeWave3BTabs([
      { id: 'domains', label: `Domains (${domains.length || CONTROL_PLANE_DOMAINS.length})` },
      { id: 'agent_config', label: 'Agent Config (CLI)' },
      { id: 'receipts', label: `Receipts (${(manifest?.recent_receipts || []).length})` },
    ], uiState.controlPlaneTab, (nextTab) => {
      uiState.controlPlaneTab = nextTab;
      renderControlPlaneDrawer();
      if (nextTab === 'agent_config' && !store.controlPlaneAgentConfig) {
        void store.loadControlPlaneAgentConfig({ role: activeRole, aal: activeAAL });
      }
    });
    drawerControlPlane.appendChild(tabBar);

    const body = el('div', 'ext-body');
    let mutationControlsRendered = 0;

    if (uiState.controlPlaneTab === 'domains') {
      const gridSec = el('div', 'ext-section');
      gridSec.setAttribute('data-cp-domains-grid', 'true');
      gridSec.appendChild(el(
        'div',
        'gov-subline mono',
        `local_effective=${manifest?.local_effective_count ?? 0} · hosted_only_unavailable=${manifest?.hosted_only_count ?? 0} · role=${activeRole}`,
      ));

      const grid = el('div', 'cp-domain-grid');
      for (const dom of domains) {
        const selected = uiState.controlPlaneDomain === dom.domain_id;
        const tabBtn = el('button', `cp-domain-tab${selected ? ' is-active' : ''}`);
        tabBtn.type = 'button';
        tabBtn.dataset.cpDomainTab = dom.domain_id;
        tabBtn.setAttribute('aria-pressed', String(selected));
        tabBtn.appendChild(el('span', 'cp-domain-tab-title', dom.title));
        const availTag = dom.hosted_only_unavailable ? 'hosted_only_unavailable' : dom.availability;
        const accessTag = dom.read_only ? 'read_only' : dom.access_level;
        tabBtn.appendChild(el('span', 'cp-domain-tab-meta mono', `${availTag} · ${accessTag}`));
        tabBtn.addEventListener('click', () => {
          uiState.controlPlaneDomain = dom.domain_id;
          uiState.controlPlaneNotice = '';
          uiState.controlPlaneStepUpPrompt = null;
          uiState.goldenKeyRevokeConfirmOpen = false;
          uiState.goldenKeyRevokeReason = '';
          renderControlPlaneDrawer();
          void store.loadControlPlaneDomain(dom.domain_id, { role: activeRole, aal: activeAAL });
        });
        grid.appendChild(tabBtn);
      }
      gridSec.appendChild(grid);
      body.appendChild(gridSec);

      const activeDom = domains.find((d) => d.domain_id === uiState.controlPlaneDomain) || domains[0] || null;
      if (activeDom) {
        const detailSec = el('div', 'ext-section');
        detailSec.setAttribute('data-cp-active-domain', activeDom.domain_id);
        detailSec.appendChild(el('div', 'pop-label', activeDom.title));
        detailSec.appendChild(el('p', 'dim', activeDom.description));

        const pillsRow = el('div', 'cp-input-row');
        pillsRow.appendChild(el('span', 'gov-pill mono', `availability=${activeDom.availability}`));
        pillsRow.appendChild(el('span', 'gov-pill mono', `access=${activeDom.access_level}`));
        if (activeDom.admin_fields_redacted) {
          const redPill = el('span', 'gov-pill mono', 'admin_fields_omitted');
          redPill.setAttribute('data-cp-admin-redacted', 'true');
          pillsRow.appendChild(redPill);
        }
        detailSec.appendChild(pillsRow);

        const GOLDEN_KEY_ACTION_SET = new Set([
          'issue_golden_key',
          'verify_golden_key_target',
          'rotate_golden_key',
          'revoke_golden_key',
        ]);

        if (activeDom.domain_id === 'cloud_kms_pq') {
          const gk = (activeDom.effective_config && typeof activeDom.effective_config.golden_key === 'object' && activeDom.effective_config.golden_key)
            ? activeDom.effective_config.golden_key
            : {
                scope_id: '',
                repository_key: store.repoKey || 'default',
                protection_state: 'not_configured',
                active_epoch: 0,
                key_id: '',
                sig_alg: '',
                public_key_fingerprint: '',
                public_key_b64: '',
                target_verified_at: '',
                epoch_history: [],
                last_verified_admission: null,
              };
          const gkState = ['not_configured', 'pending_target_verification', 'protected', 'revoked', 'suspended'].includes(String(gk.protection_state || ''))
            ? String(gk.protection_state)
            : 'not_configured';
          const gkBadgeMeta = {
            not_configured: { label: 'Not configured', tone: 'is-muted' },
            pending_target_verification: { label: 'Pending target verification', tone: 'is-warn' },
            protected: { label: 'Protected', tone: 'is-ok' },
            revoked: { label: 'Revoked', tone: 'is-danger' },
            suspended: { label: 'Suspended', tone: 'is-warn' },
          }[gkState];
          const gkRepoKey = String(gk.repository_key || store.repoKey || 'default');
          const gkEpoch = Number.isInteger(gk.active_epoch) ? gk.active_epoch : 0;

          const makeGoldenKeyIdempotencyKey = (actionName, epochVal) => {
            uiState.goldenKeyIdemCounter += 1;
            const slug = gkRepoKey.replace(/[^a-zA-Z0-9._-]/g, '_').slice(0, 32) || 'repo';
            const randHex = Math.floor(Math.random() * 0xffffffff).toString(16).padStart(8, '0');
            return `gk-${actionName}-${slug}-e${epochVal}-${uiState.goldenKeyIdemCounter}-${randHex}`;
          };

          const handleGoldenKeyResponse = (actionName, res) => {
            if (res?.ok) {
              uiState.controlPlaneStepUpPrompt = null;
              uiState.goldenKeyRevokeConfirmOpen = false;
              uiState.goldenKeyRevokeReason = '';
              uiState.controlPlaneNotice = `Applied ${actionName} (receipt ${res.receipt?.receipt_id || 'recorded'}, grants_readiness=false).`;
            } else {
              if (res?.error === 'AAL2_STEP_UP_REQUIRED' || res?.step_up_required) {
                uiState.controlPlaneStepUpPrompt = {
                  action: actionName,
                  command: res?.step_up_command || 'decapod auth step-up',
                  message: res?.message || 'Org Admin golden-key mutations require AAL2 step-up.',
                };
              } else {
                uiState.controlPlaneStepUpPrompt = null;
              }
              uiState.controlPlaneNotice = `${res?.error || 'REFUSED'}: ${res?.message || 'Golden-key action refused.'}`;
            }
            renderControlPlaneDrawer();
          };

          const gkPanel = el('div', 'gk-panel');
          gkPanel.setAttribute('data-gk-panel', 'true');
          gkPanel.setAttribute('data-gk-state', gkState);

          const gkHead = el('div', 'cockpit-card-top');
          gkHead.appendChild(el('span', 'cockpit-card-title', 'Repository Golden Key'));
          const statusBadge = el('span', `gk-status-badge ${gkBadgeMeta.tone} mono`, gkBadgeMeta.label);
          statusBadge.setAttribute('data-gk-status-badge', gkState);
          gkHead.appendChild(statusBadge);
          gkPanel.appendChild(gkHead);

          if (gkState === 'pending_target_verification') {
            const pendNote = el(
              'div',
              'gov-subline',
              'Target negative-control verification is pending. Repository is not yet protected.',
            );
            pendNote.setAttribute('data-gk-pending-note', 'true');
            gkPanel.appendChild(pendNote);
          }

          if (uiState.controlPlaneStepUpPrompt && isAdmin) {
            const stepBanner = el('div', 'gk-aal2-banner');
            stepBanner.setAttribute('data-gk-aal2-banner', 'true');
            stepBanner.appendChild(el('div', 'cockpit-card-title', 'AAL2 Step-Up Required'));
            stepBanner.appendChild(el('div', 'cockpit-card-desc', uiState.controlPlaneStepUpPrompt.message));
            const stepRow = el('div', 'cp-input-row');
            stepRow.appendChild(el('span', 'gov-pill mono', uiState.controlPlaneStepUpPrompt.command));
            const inlineStepBtn = el('button', 'ext-action-btn', 'Step Up AAL2');
            inlineStepBtn.type = 'button';
            inlineStepBtn.setAttribute('data-gk-aal2-step-up', 'true');
            inlineStepBtn.addEventListener('click', async () => {
              store.controlPlaneAAL = 'aal2';
              uiState.controlPlaneStepUpPrompt = null;
              uiState.controlPlaneNotice = 'AAL2 step-up active for session (CLI equivalent: decapod auth step-up).';
              await Promise.all([
                store.loadControlPlaneManifest({ role: 'org_admin', aal: 'aal2' }),
                store.loadControlPlaneAgentConfig({ role: 'org_admin', aal: 'aal2' }),
              ]);
              renderControlPlaneDrawer();
            });
            stepRow.appendChild(inlineStepBtn);
            stepBanner.appendChild(stepRow);
            gkPanel.appendChild(stepBanner);
          }

          const readback = el('div', 'gk-meta-grid');
          readback.setAttribute('data-gk-readback', 'true');
          const addMetaRow = (label, value, dataAttr) => {
            const row = el('div', 'gk-meta-row');
            row.appendChild(el('span', 'gk-meta-label', label));
            const valEl = el('span', 'gk-meta-value mono', value);
            if (dataAttr) valEl.setAttribute(dataAttr, String(value));
            row.appendChild(valEl);
            readback.appendChild(row);
          };
          addMetaRow('Repository', gkRepoKey, 'data-gk-repo');
          addMetaRow('Key ID', gk.key_id || 'Not issued', 'data-gk-key-id');
          addMetaRow('Algorithm', gk.sig_alg || 'ed25519 (default)', 'data-gk-sig-alg');
          addMetaRow('Active Epoch', String(gkEpoch), 'data-gk-epoch');
          const adm = gk.last_verified_admission;
          const admText = (adm && typeof adm === 'object' && adm.verified_at)
            ? `epoch ${adm.epoch} · ${adm.key_id || gk.key_id} · ${adm.verified_at} · unauthorized_rejected=${String(Boolean(adm.unauthorized_candidates_rejected))}`
            : 'None observed';
          addMetaRow('Last Verified Admission', admText, 'data-gk-last-admission');
          gkPanel.appendChild(readback);

          if (gk.public_key_fingerprint) {
            const fpWrap = el('div', 'gk-fp-wrap');
            fpWrap.setAttribute('data-gk-fingerprint', gk.public_key_fingerprint);
            fpWrap.appendChild(createMachinedCopyBar({
              doc,
              win,
              text: String(gk.public_key_fingerprint),
              displayText: String(gk.public_key_fingerprint),
              kind: 'fingerprint',
              label: 'Public key fingerprint',
              compact: true,
              buttonDataset: { gkCopyFingerprint: 'true' },
              ariaLabel: `Copy public key fingerprint ${gk.public_key_fingerprint}`,
              onCopy: () => {
                uiState.controlPlaneNotice = 'Copied public key fingerprint.';
                const existingNotice = drawerControlPlane?.querySelector?.('[data-cp-notice="true"]');
                if (existingNotice) existingNotice.textContent = uiState.controlPlaneNotice;
              },
            }));
            gkPanel.appendChild(fpWrap);
          } else {
            const noFp = el('div', 'gov-subline mono', 'Public key fingerprint: Not issued');
            noFp.setAttribute('data-gk-fingerprint', '');
            gkPanel.appendChild(noFp);
          }

          const history = Array.isArray(gk.epoch_history) ? gk.epoch_history : [];
          const histSec = el('div', 'gk-history-wrap');
          histSec.setAttribute('data-gk-epoch-history', 'true');
          histSec.appendChild(el('div', 'gk-meta-label', `Epoch History (${history.length})`));
          if (history.length === 0) {
            histSec.appendChild(el('div', 'gov-subline', 'No key epochs issued yet.'));
          } else {
            const histList = el('div', 'gk-history-list');
            for (const rec of history) {
              const item = el('div', 'gk-history-item mono');
              item.setAttribute('data-gk-history-epoch', String(rec.epoch));
              item.setAttribute('data-gk-history-status', String(rec.status || 'active'));
              const fpShort = String(rec.public_key_fingerprint || '').slice(0, 20);
              const detailParts = [
                `Epoch ${rec.epoch}`,
                String(rec.status || 'active'),
                String(rec.sig_alg || ''),
                String(rec.key_id || ''),
                fpShort,
              ].filter(Boolean);
              item.appendChild(el('div', 'gk-history-main', detailParts.join(' · ')));
              const subParts = [];
              if (rec.issued_at) subParts.push(`issued=${rec.issued_at}`);
              if (rec.superseded_at) subParts.push(`superseded=${rec.superseded_at}`);
              if (rec.revoked_at) subParts.push(`revoked=${rec.revoked_at}`);
              if (rec.revoke_reason) subParts.push(`reason=${rec.revoke_reason}`);
              if (subParts.length > 0) {
                item.appendChild(el('div', 'gov-subline', subParts.join(' · ')));
              }
              histList.appendChild(item);
            }
            histSec.appendChild(histList);
          }
          gkPanel.appendChild(histSec);

          if (isAdmin) {
            const controlsWrap = el('div', 'gk-controls-wrap');
            controlsWrap.setAttribute('data-gk-controls', 'true');
            const airGapBlocked = Boolean(activeDom.effective_config?.air_gap_enforced);

            if (gkState === 'not_configured') {
              mutationControlsRendered += 1;
              const issueRow = el('div', 'gk-controls-row');
              const algSelect = doc.createElement('select');
              algSelect.className = 'gk-select mono';
              algSelect.setAttribute('data-gk-alg-select', 'true');
              algSelect.setAttribute('aria-label', 'Golden key signature algorithm');
              for (const alg of ['ed25519', 'ecdsa_p256_sha256', 'ed25519+ml-dsa-65']) {
                const opt = doc.createElement('option');
                opt.value = alg;
                opt.textContent = alg;
                if (uiState.goldenKeySelectedAlg === alg) opt.selected = true;
                algSelect.appendChild(opt);
              }
              algSelect.value = uiState.goldenKeySelectedAlg || 'ed25519';
              algSelect.addEventListener('change', () => {
                uiState.goldenKeySelectedAlg = String(algSelect.value || 'ed25519');
              });
              issueRow.appendChild(algSelect);

              const issueBtn = el('button', 'ext-action-btn', 'Issue Golden Key');
              issueBtn.type = 'button';
              issueBtn.setAttribute('data-gk-action', 'issue_golden_key');
              issueBtn.disabled = airGapBlocked;
              issueBtn.addEventListener('click', async () => {
                const sigAlg = String(algSelect.value || uiState.goldenKeySelectedAlg || 'ed25519');
                const res = await store.submitControlPlaneAction({
                  domainId: 'cloud_kms_pq',
                  action: 'issue_golden_key',
                  reason: 'Issue repository golden key',
                  parameters: {
                    repository_key: gkRepoKey,
                    expected_epoch: 0,
                    idempotency_key: makeGoldenKeyIdempotencyKey('issue', 0),
                    sig_alg: sigAlg,
                  },
                  role: activeRole,
                  aal: activeAAL,
                });
                handleGoldenKeyResponse('issue_golden_key', res);
              });
              issueRow.appendChild(issueBtn);
              controlsWrap.appendChild(issueRow);
            } else if (gkState === 'pending_target_verification' || gkState === 'protected') {
              mutationControlsRendered += 2;
              const activeRow = el('div', 'gk-controls-row');

              const rotateBtn = el('button', 'ext-action-btn', 'Rotate Key');
              rotateBtn.type = 'button';
              rotateBtn.setAttribute('data-gk-action', 'rotate_golden_key');
              rotateBtn.disabled = airGapBlocked;
              rotateBtn.addEventListener('click', async () => {
                const res = await store.submitControlPlaneAction({
                  domainId: 'cloud_kms_pq',
                  action: 'rotate_golden_key',
                  reason: 'Rotate repository golden key',
                  parameters: {
                    repository_key: gkRepoKey,
                    expected_epoch: gkEpoch,
                    idempotency_key: makeGoldenKeyIdempotencyKey('rotate', gkEpoch),
                  },
                  role: activeRole,
                  aal: activeAAL,
                });
                handleGoldenKeyResponse('rotate_golden_key', res);
              });
              activeRow.appendChild(rotateBtn);

              const revokeBtn = el('button', 'ext-action-btn is-danger', 'Revoke Key');
              revokeBtn.type = 'button';
              revokeBtn.setAttribute('data-gk-action', 'revoke_golden_key');
              revokeBtn.disabled = airGapBlocked;
              revokeBtn.addEventListener('click', () => {
                uiState.goldenKeyRevokeConfirmOpen = !uiState.goldenKeyRevokeConfirmOpen;
                renderControlPlaneDrawer();
              });
              activeRow.appendChild(revokeBtn);
              controlsWrap.appendChild(activeRow);

              if (uiState.goldenKeyRevokeConfirmOpen) {
                const confirmBox = el('div', 'gk-confirm-box');
                confirmBox.setAttribute('data-gk-revoke-confirm', 'true');
                confirmBox.appendChild(el('div', 'cockpit-card-desc', 'Confirm golden-key revocation. Revoked keys cannot be rotated.'));
                const reasonRow = el('div', 'cp-input-row');
                const reasonInput = doc.createElement('input');
                reasonInput.type = 'text';
                reasonInput.className = 'cp-text-input';
                reasonInput.placeholder = 'Required revocation reason';
                reasonInput.value = uiState.goldenKeyRevokeReason || '';
                reasonInput.setAttribute('data-gk-revoke-reason', 'true');
                reasonInput.setAttribute('aria-label', 'Golden key revocation reason');
                reasonInput.addEventListener('input', () => {
                  uiState.goldenKeyRevokeReason = String(reasonInput.value || '');
                });
                reasonRow.appendChild(reasonInput);

                const confirmBtn = el('button', 'ext-action-btn is-danger', 'Confirm Revoke');
                confirmBtn.type = 'button';
                confirmBtn.setAttribute('data-gk-confirm-revoke', 'true');
                confirmBtn.addEventListener('click', async () => {
                  const trimmedReason = String(reasonInput.value || uiState.goldenKeyRevokeReason || '').trim();
                  if (!trimmedReason) {
                    uiState.controlPlaneNotice = 'INVALID_CONTROL_PLANE_REQUEST: A non-empty revocation reason is required.';
                    renderControlPlaneDrawer();
                    return;
                  }
                  const res = await store.submitControlPlaneAction({
                    domainId: 'cloud_kms_pq',
                    action: 'revoke_golden_key',
                    reason: trimmedReason,
                    parameters: {
                      repository_key: gkRepoKey,
                      expected_epoch: gkEpoch,
                      idempotency_key: makeGoldenKeyIdempotencyKey('revoke', gkEpoch),
                      reason: trimmedReason,
                    },
                    role: activeRole,
                    aal: activeAAL,
                  });
                  handleGoldenKeyResponse('revoke_golden_key', res);
                });
                reasonRow.appendChild(confirmBtn);

                const cancelBtn = el('button', 'ext-action-btn', 'Cancel');
                cancelBtn.type = 'button';
                cancelBtn.setAttribute('data-gk-cancel-revoke', 'true');
                cancelBtn.addEventListener('click', () => {
                  uiState.goldenKeyRevokeConfirmOpen = false;
                  uiState.goldenKeyRevokeReason = '';
                  renderControlPlaneDrawer();
                });
                reasonRow.appendChild(cancelBtn);
                confirmBox.appendChild(reasonRow);
                controlsWrap.appendChild(confirmBox);
              }
            } else if (gkState === 'revoked') {
              const revNote = el('div', 'gov-subline', 'Golden key is revoked. Rotation is refused for revoked keys.');
              revNote.setAttribute('data-gk-revoked-note', 'true');
              controlsWrap.appendChild(revNote);
            } else if (gkState === 'suspended') {
              const suspNote = el('div', 'gov-subline', 'Golden key is suspended. Lifecycle mutations are blocked while suspended.');
              suspNote.setAttribute('data-gk-suspended-note', 'true');
              controlsWrap.appendChild(suspNote);
            }

            if (airGapBlocked) {
              controlsWrap.appendChild(el('div', 'gov-subline mono', 'Air-gap mode active: remote golden-key mutations are blocked fail-closed.'));
            }
            gkPanel.appendChild(controlsWrap);
          }

          detailSec.appendChild(gkPanel);
        }

        const cfgPre = el('pre', 'cp-code-preview', JSON.stringify(activeDom.effective_config || {}, null, 2));
        cfgPre.setAttribute('data-cp-effective-config', activeDom.domain_id);
        detailSec.appendChild(cfgPre);


        const admissibleActions = (!isObserver && Array.isArray(activeDom.actions))
          ? activeDom.actions.filter((a) => (
              (isAdmin ? true : Boolean(a.contributor_allowed))
              && !(activeDom.domain_id === 'cloud_kms_pq' && GOLDEN_KEY_ACTION_SET.has(a.action_id))
            ))
          : [];

        if (isObserver) {
          const roNote = el('div', 'sdlc-authority-note', 'Observer (overseer) perspective is strictly read-only (observe_only). Zero configuration mutations are rendered or permitted.');
          roNote.setAttribute('data-cp-observer-note', 'true');
          detailSec.appendChild(roNote);
        } else if (admissibleActions.length === 0) {
          detailSec.appendChild(el('p', 'dim', 'Read-only visibility for your current role. Organization-wide changes in this domain require Org Admin with AAL2 step-up.'));
        } else {
          const actWrap = el('div', 'ext-list');
          actWrap.setAttribute('data-cp-actions-list', activeDom.domain_id);
          for (const act of admissibleActions) {
            mutationControlsRendered += 1;
            const card = el('div', 'cp-action-card');
            card.dataset.cpActionCard = act.action_id;
            const top = el('div', 'cockpit-card-top');
            top.appendChild(el('span', 'cockpit-card-title', act.label));
            top.appendChild(el('span', 'gov-pill mono', act.requires_aal2 ? 'AAL2' : 'Contributor'));
            card.appendChild(top);
            card.appendChild(el('span', 'cockpit-card-desc', act.description));

            const inputRow = el('div', 'cp-input-row');
            const noteInput = doc.createElement('input');
            noteInput.type = 'text';
            noteInput.className = 'cp-text-input';
            noteInput.placeholder = 'Non-secret parameter or reason (never secrets)';
            noteInput.setAttribute('aria-label', `${act.label} parameter`);
            inputRow.appendChild(noteInput);

            const runBtn = el('button', 'ext-action-btn', act.label);
            runBtn.type = 'button';
            runBtn.dataset.cpRunAction = act.action_id;
            runBtn.addEventListener('click', async () => {
              const rawVal = String(noteInput.value || '').trim();
              const params = {};
              if (act.action_id === 'toggle_kill_switch') {
                params.kill_switch_active = !Boolean(activeDom.effective_config?.kill_switch_active);
              } else if (act.action_id === 'update_delivery_policy') {
                params.mode = rawVal || 'observe_only';
              } else if (act.action_id === 'request_jit_elevation') {
                params.target_environment = rawVal || 'staging';
                params.requested_role = 'operator_execute';
                params.ttl_minutes = 30;
              } else if (act.action_id === 'create_amnion_intent_draft') {
                params.title = rawVal || 'Control-plane intent draft';
              } else if (act.action_id === 'revoke_own_session') {
                params.session_id = rawVal || 'dpop-session-current';
              } else if (act.action_id === 'request_personal_agent_lease') {
                params.agent_label = rawVal || 'repo-agent';
                params.ttl_seconds = 900;
              } else if (rawVal) {
                params.value = rawVal;
              }
              const res = await store.submitControlPlaneAction({
                domainId: activeDom.domain_id,
                action: act.action_id,
                reason: rawVal || act.label,
                parameters: params,
                role: activeRole,
                aal: activeAAL,
              });
              if (res?.ok) {
                uiState.controlPlaneNotice = `Applied ${act.action_id} (receipt ${res.receipt?.receipt_id || 'recorded'}, grants_readiness=false, sync=${res.hosted_sync_status || 'ok'}).`;
              } else {
                uiState.controlPlaneNotice = `${res?.error || 'REFUSED'}: ${res?.message || 'Action refused.'}`;
              }
              renderControlPlaneDrawer();
            });
            inputRow.appendChild(runBtn);
            card.appendChild(inputRow);
            actWrap.appendChild(card);
          }
          detailSec.appendChild(actWrap);
        }
        body.appendChild(detailSec);
      }
    } else if (uiState.controlPlaneTab === 'agent_config') {
      const sec = el('div', 'ext-section');
      sec.setAttribute('data-cp-agent-config', 'true');
      sec.appendChild(el('div', 'pop-label', 'Read-Only Agent Effective Config (decapod.effective-config.v1)'));
      sec.appendChild(el('p', 'dim', 'Exact zero-secret runtime configuration envelope readable by agents via Decapod CLI auth and config commands.'));

      const snippets = agentCfg?.cli_snippets || {
        auth_status: 'decapod auth status --format json',
        auth_whoami: 'decapod auth whoami --format json',
        auth_step_up: 'decapod auth step-up',
        config_effective: 'decapod config effective --format json',
      };
      const snipWrap = el('div', 'ext-list');
      for (const [k, cmd] of Object.entries(snippets)) {
        const card = el('div', 'cp-action-card');
        card.appendChild(createMachinedCopyBar({
          doc,
          win,
          text: String(cmd || ''),
          kind: 'command',
          label: k.replace(/_/g, ' '),
          codeClass: 'cockpit-card-title',
          buttonDataset: { cpCopySnippet: k },
          ariaLabel: `Copy CLI snippet ${k}: ${cmd}`,
          onCopy: () => {
            uiState.controlPlaneNotice = `Copied command: ${cmd}`;
            const existingNotice = drawerControlPlane?.querySelector?.('[data-cp-notice="true"]');
            if (existingNotice) existingNotice.textContent = uiState.controlPlaneNotice;
          },
        }));
        snipWrap.appendChild(card);
      }
      sec.appendChild(snipWrap);

      const jsonPre = el('pre', 'cp-code-preview', JSON.stringify(agentCfg || { schema_version: 'decapod.effective-config.v1', read_only: true }, null, 2));
      jsonPre.setAttribute('data-cp-agent-config-json', 'true');
      sec.appendChild(jsonPre);
      body.appendChild(sec);
    } else {
      const sec = el('div', 'ext-section');
      sec.setAttribute('data-cp-receipts', 'true');
      sec.appendChild(el('div', 'pop-label', `Hash-Chained Audit Receipts (chain_valid=${String(manifest?.receipt_chain_valid !== false)})`));
      const receipts = Array.isArray(manifest?.recent_receipts) ? manifest.recent_receipts : [];
      if (receipts.length === 0) {
        sec.appendChild(el('p', 'dim', 'No control-plane mutation receipts recorded in this session yet.'));
      } else {
        for (const rcpt of receipts) {
          const card = el('div', 'cp-action-card');
          card.appendChild(el('div', 'cockpit-card-title mono', `${rcpt.receipt_id} · ${rcpt.domain_id}/${rcpt.action_id} · ${rcpt.decision}`));
          card.appendChild(el('div', 'gov-subline mono', `actor=${rcpt.actor_principal} (${rcpt.actor_role}/${rcpt.actor_aal}) · sha256=${String(rcpt.receipt_sha256 || '').slice(0, 12)} · grants_readiness=false`));
          if (rcpt.summary) card.appendChild(el('div', 'cockpit-card-desc', rcpt.summary));
          if (rcpt.receipt_id || rcpt.receipt_sha256) {
            card.appendChild(createMachinedCopyBar({
              doc,
              win,
              text: String(rcpt.receipt_sha256 || rcpt.receipt_id),
              displayText: rcpt.receipt_sha256 ? `sha256:${String(rcpt.receipt_sha256).slice(0, 16)}` : String(rcpt.receipt_id),
              kind: 'receipt',
              compact: true,
              ariaLabel: `Copy audit receipt ${rcpt.receipt_id || rcpt.receipt_sha256}`,
            }));
          }
          sec.appendChild(card);
        }
      }
      body.appendChild(sec);
    }

    drawerControlPlane.setAttribute('data-cp-mutation-controls', String(mutationControlsRendered));
    drawerControlPlane.appendChild(body);
  }

  async function openControlPlane(open, opts = {}) {
    const next = Boolean(open);
    closeAllPopovers(next ? 'controlPlane' : null);
    uiState.controlPlaneOpen = next;
    if (opts.tab) uiState.controlPlaneTab = String(opts.tab);
    if (opts.domain && CONTROL_PLANE_DOMAINS.includes(String(opts.domain))) {
      uiState.controlPlaneDomain = String(opts.domain);
    }
    if (opts.role && CONTROL_PLANE_ROLES.includes(String(opts.role))) {
      store.controlPlaneRole = String(opts.role);
    }
    if (opts.aal) {
      store.controlPlaneAAL = String(opts.aal);
    }
    if (next) {
      uiState.controlPlaneBusy = true;
      renderControlPlaneDrawer();
      syncOverlayVisibility();
      await Promise.all([
        store.loadControlPlaneManifest({ role: store.controlPlaneRole, aal: store.controlPlaneAAL }),
        store.loadControlPlaneAgentConfig({ role: store.controlPlaneRole, aal: store.controlPlaneAAL }),
      ]);
      uiState.controlPlaneBusy = false;
      renderControlPlaneDrawer();
    }
    syncOverlayVisibility();
  }

  function hasFleetConstellationBacking() {
    return Boolean(store._adapterMethod?.('fetchFleetConstellation'));
  }

  function hasRolePerspectiveBacking() {
    return Boolean(
      store._adapterMethod?.('fetchFleetConstellation') ||
      store._adapterMethod?.('fetchSDLCObservation') ||
      store._adapterMethod?.('fetchPRWorkbench') ||
      store._adapterMethod?.('fetchSecurityLens'),
    );
  }

  function cockpitCatalog() {
    return [
      {
        group: 'Engineering & Delivery',
        items: [
          { id: 'pr_workbench', label: 'PR Review', desc: 'Blast radius, spec material hash & review disposition', method: 'fetchPRWorkbench', isOpen: () => uiState.prWorkbenchOpen, open: (v) => openPRWorkbench(v) },
          { id: 'intent_plane', label: 'Intents', desc: 'Pipeline-native plans, tasks & ticket intake', method: 'fetchGovernanceScene', isOpen: () => uiState.intentPlaneOpen, open: (v) => openIntentPlane(v) },
          { id: 'extensions', label: 'Extensions', desc: 'Sandboxed scanners, connectors & delivery policy', method: 'fetchSDLCConnectors', isOpen: () => uiState.extensionsOpen, open: (v) => openExtensionsDrawer(v) },
          { id: 'sandbox', label: 'Sandbox', desc: 'Pre-merge counterfactual simulation', method: 'fetchSandboxOverview', isOpen: () => uiState.sandboxOpen, open: (v) => openSandbox(v) },
          { id: 'illumination', label: 'Day-0 Illumination', desc: 'Zero-YAML stack fingerprint & governance readiness', method: 'fetchDiscoveryIllumination', isOpen: () => Boolean(store.model?.discovery && (!store.model.discovery._synthesized || uiState.illuminationManualOpen) && !store.illuminationDismissed && store.scaleMode !== 'galaxy'), open: (v) => openIllumination(v) },
        ],
      },
      {
        group: 'Security & Trust',
        items: [
          { id: 'control_plane', label: 'Control & Access Plane', desc: 'Org Admin, Contributor and Observer 12-domain config, AAL2 step-up, billing, IdP, delivery policy and decapod auth effective config', method: 'fetchControlPlaneManifest', isOpen: () => uiState.controlPlaneOpen, open: (v) => openControlPlane(v) },
          { id: 'security_lens', label: 'Security Lenses', desc: 'IAM topology, CBOM frontier & 6-hop supply chain', method: 'fetchSecurityLens', isOpen: () => uiState.securityLensOpen, open: (v) => openSecurityLens(v) },
          { id: 'identity', label: 'Enterprise Identity', desc: 'Workforce SSO, ReBAC directory & NHI/JIT ledger', method: 'fetchIdentityCockpit', isOpen: () => uiState.identityCockpitOpen, open: (v) => openIdentityCockpit(v) },
          { id: 'formal', label: 'Formal & PQ Strata', desc: 'Proof discharges, federated PQ & strategic outcomes', method: 'fetchFormalStrata', isOpen: () => uiState.formalOpen, open: (v) => openFormal(v) },
        ],
      },
      {
        group: 'Operations & Investigation',
        items: [
          { id: 'inquisition', label: 'Inquisition Cockpit', desc: 'Fleet telemetry, causality & incident forensics', method: 'fetchInquisitionCockpit', isOpen: () => uiState.inquisitionCockpitOpen, open: (v) => openInquisitionCockpit(v) },
          { id: 'warroom', label: 'Live War-Room', desc: 'Multiplayer incident custody & CauseUnknown triage', method: 'fetchWarRoomSessions', isOpen: () => uiState.warRoomOpen, open: (v) => openWarRoom(v) },
          { id: 'steering', label: 'Delivery Steering', desc: 'Preview gates, compliance roll-up & executive posture', method: 'fetchSteeringOverview', isOpen: () => uiState.steeringCockpitOpen, open: (v) => openSteeringCockpit(v) },
        ],
      },
      {
        group: 'Executive & Ecosystem',
        items: [
          { id: 'scorecards', label: 'Maturity Scorecards', desc: 'Min-tier ceilings & secret-free executive briefings', method: 'fetchScorecardsOverview', isOpen: () => uiState.scorecardsOpen, open: (v) => openScorecards(v) },
          { id: 'marketplace', label: 'Extension Marketplace', desc: 'Curated connectors & zero-static-secret wizard', method: 'fetchMarketplaceCatalog', isOpen: () => uiState.marketplaceOpen, open: (v) => openMarketplace(v) },
          { id: 'diligence', label: 'Diligence & Air-Gap', desc: 'Zero-source M&A rooms & sovereign partner views', method: 'fetchDiligenceRoom', isOpen: () => uiState.diligenceOpen, open: (v) => openDiligence(v) },
        ],
      },
    ];
  }

  function availableCockpitItems() {
    const out = [];
    for (const grp of cockpitCatalog()) {
      for (const item of grp.items) {
        if (store._adapterMethod?.(item.method)) {
          out.push({ ...item, group: grp.group });
        }
      }
    }
    return out;
  }

  function activeCockpitEntry(items = availableCockpitItems()) {
    return items.find((item) => item.id !== 'illumination' && item.isOpen()) || null;
  }

  function renderCockpitsPopover() {
    if (!popoverCockpits) return;
    popoverCockpits.replaceChildren();
    if (!uiState.cockpitsMenuOpen) return;

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'ext-head-title');
    titleWrap.appendChild(el('span', 'pop-title', 'Workspace Cockpits'));
    const allAvail = availableCockpitItems();
    titleWrap.appendChild(el('span', 'gov-pill is-accent mono', `${allAvail.length} active`));
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close workspace cockpits');
    closeBtn.addEventListener('click', () => openCockpitsMenu(false));
    head.appendChild(closeBtn);
    popoverCockpits.appendChild(head);

    const body = el('div', 'cockpits-popover-body');
    for (const grp of cockpitCatalog()) {
      const supported = grp.items.filter((it) => store._adapterMethod?.(it.method));
      if (supported.length === 0) continue;
      const sec = el('div', 'cockpits-group');
      sec.appendChild(el('div', 'pop-label', grp.group));
      const grid = el('div', 'cockpits-grid');
      for (const item of supported) {
        const active = item.isOpen();
        const card = el('button', `cockpit-card${active ? ' is-active' : ''}`);
        card.type = 'button';
        card.dataset.cockpitId = item.id;
        card.setAttribute('aria-pressed', String(active));
        const top = el('div', 'cockpit-card-top');
        top.appendChild(el('span', 'cockpit-card-title', item.label));
        if (active) top.appendChild(el('span', 'gov-pill is-accent mono', 'Open'));
        card.appendChild(top);
        card.appendChild(el('span', 'cockpit-card-desc', item.desc));
        card.addEventListener('click', () => {
          openCockpitsMenu(false);
          item.open(!active);
        });
        grid.appendChild(card);
      }
      sec.appendChild(grid);
      body.appendChild(sec);
    }
    popoverCockpits.appendChild(body);
  }

  function openCockpitsMenu(open) {
    const next = Boolean(open);
    if (next) closeAllPopovers('cockpitsMenu');
    uiState.cockpitsMenuOpen = next;
    renderCockpitsPopover();
    syncOverlayVisibility();
    for (const entry of mountedPanes.values()) {
      const p = store.getPane(entry.paneEl?.dataset?.paneId);
      if (p) renderPaneLensBar(entry.lensBarEl, p, entry.controller);
    }
  }





  function renderDay0IlluminationPanel() {
    if (!day0Panel) return;
    const model = store.model;
    const disc = model?.discovery || null;
    const activeRepr = store.getActivePane?.()?.representation || 'mesh';
    const obstructedBySurface = (activeRepr !== 'mesh' && !uiState.illuminationManualOpen) || Boolean(
      uiState.amnionOpen ||
      uiState.companyMatrixOpen ||
      uiState.treeOpen ||
      uiState.extensionsOpen ||
      uiState.roleMenuOpen,
    );
    const narrowViewportAutoHide = Number(win?.innerWidth || 1440) <= 900 && !uiState.illuminationManualOpen;
    const visible = Boolean(
      disc &&
      (!disc._synthesized || uiState.illuminationManualOpen) &&
      !store.illuminationDismissed &&
      store.scaleMode !== 'galaxy' &&
      !obstructedBySurface &&
      !narrowViewportAutoHide,
    );
    day0Panel.classList.toggle('hidden', !visible);
    if (!visible) {
      day0Panel.replaceChildren();
      return;
    }

    day0Panel.replaceChildren();
    day0Panel.setAttribute('data-zero-yaml', 'true');
    day0Panel.setAttribute('data-grants-readiness', 'false');

    const head = el('div', 'day0-head');
    const left = el('div', 'day0-title-wrap');
    left.appendChild(el('span', 'day0-title', 'Day-0 Illumination'));
    left.appendChild(el('span', 'gov-pill is-accent', 'Zero-YAML'));
    if (Number.isFinite(disc.compute_ms) && disc.compute_ms >= 0) {
      left.appendChild(el('span', 'day0-meta mono', `${disc.compute_ms}ms`));
    }
    head.appendChild(left);

    const dismissBtn = el('button', 'pop-close', '\u00d7');
    dismissBtn.type = 'button';
    dismissBtn.dataset.illuminationAction = 'dismiss';
    dismissBtn.title = 'Dismiss illumination panel';
    dismissBtn.setAttribute('aria-label', 'Dismiss Day-0 illumination panel');
    dismissBtn.addEventListener('click', () => store.dismissIllumination(true));
    head.appendChild(dismissBtn);
    day0Panel.appendChild(head);

    const cleanRepoName = formatCleanRepoName(disc.repository, model.repository);
    const sub = el(
      'div',
      'day0-sub mono',
      `${cleanRepoName} · ${String(disc.anchor?.commit_sha || model.headShort).slice(0, 8)} · ${disc.total_committed_files || 0} files`,
    );
    sub.title = String(disc.repository || model.repository || '');
    day0Panel.appendChild(sub);


    if (disc.languages?.length > 0) {
      const langRow = el('div', 'day0-chip-row');
      for (const l of disc.languages.slice(0, 5)) {
        langRow.appendChild(el('span', 'day0-chip mono', `${l.language} ${l.file_count}`));
      }
      day0Panel.appendChild(langRow);
    }


    if (disc.iac_stacks?.length > 0) {
      const stackWrap = el('div', 'day0-block');
      stackWrap.appendChild(el('div', 'day0-label', 'Detected Stacks'));
      const chips = el('div', 'day0-chip-row');
      for (const st of disc.iac_stacks.slice(0, 6)) {
        chips.appendChild(el('span', 'day0-chip is-stack', `${st.label || st.kind} (${st.count})`));
      }
      stackWrap.appendChild(chips);
      day0Panel.appendChild(stackWrap);
    }


    const statsRow = el('div', 'day0-stats-row mono');
    const ciWf = Number(disc.ci_pipelines?.workflow_count || 0);
    statsRow.appendChild(el('span', 'day0-stat', `CI: ${ciWf} wf (${disc.ci_pipelines?.status || 'unconfigured'})`));
    if (disc.migration_count > 0) {
      statsRow.appendChild(el('span', 'day0-stat', `Migrations: ${disc.migration_count}`));
    }
    const cbomSt = disc.cbom_posture?.status || 'none_detected';
    const weakCount = Number(disc.cbom_posture?.weak_findings || 0);
    statsRow.appendChild(el('span', `day0-stat${weakCount > 0 ? ' is-warn' : ''}`, `CBOM: ${cbomSt}${weakCount > 0 ? ` (${weakCount} weak)` : ''}`));
    if (disc.secret_key_references?.length > 0) {
      statsRow.appendChild(el('span', 'day0-stat', `Key slots: ${disc.secret_key_references.length} (names only)`));
    }
    day0Panel.appendChild(statsRow);


    const gov = disc.decapod_governance || {};
    const govBox = el('div', 'day0-gov-box');
    const govTop = el('div', 'gov-item-top');
    govTop.appendChild(el('span', 'day0-label', 'Governance Readiness'));
    govTop.appendChild(el('span', `gov-pill ${gov.initialized ? 'is-ok' : 'is-warn'}`, gov.initialized ? `Initialized (${gov.spec_count || 0} specs)` : 'Uninitialized'));
    govBox.appendChild(govTop);
    if (gov.explanation) govBox.appendChild(el('div', 'day0-note', gov.explanation));
    if (!gov.initialized && gov.cli_handoff) {
      govBox.appendChild(createMachinedCopyBar({
        doc,
        win,
        text: String(gov.cli_handoff),
        kind: 'command',
        compact: true,
        extraClass: 'day0-cli-row',
        codeClass: 'day0-cli-code',
        ariaLabel: `Copy governance setup command: ${gov.cli_handoff}`,
      }));
    }
    day0Panel.appendChild(govBox);


    if (disc.recommended_connectors?.length > 0) {
      const recWrap = el('div', 'day0-block');
      recWrap.appendChild(el('div', 'day0-label', 'Recommended Read-Only Connectors'));
      for (const rc of disc.recommended_connectors.slice(0, 3)) {
        const row = el('div', 'day0-conn-row');
        const stackHint = rc.detected_stack || (Array.isArray(rc.detected_evidence) && rc.detected_evidence[0]) || rc.category || 'stack';
        const rcHealth = String(rc.health || rc.status || 'unconfigured');
        row.appendChild(el('span', 'day0-conn-name', `${rc.display_name || rc.connector_id} (${stackHint})`));
        const stCls = (rcHealth === 'active_fresh' || rcHealth === 'healthy') && rc.configured ? 'is-ok' : 'is-muted';
        row.appendChild(el('span', `gov-pill ${stCls}`, rcHealth));
        recWrap.appendChild(row);
      }
      const openExtBtn = el('button', 'ghost-btn day0-open-ext', 'Review Connectors & Delivery Policy');
      openExtBtn.type = 'button';
      openExtBtn.dataset.illuminationAction = 'open_extensions';
      openExtBtn.addEventListener('click', () => openExtensionsDrawer(true));
      recWrap.appendChild(openExtBtn);
      day0Panel.appendChild(recWrap);
    }

    day0Panel.appendChild(el(
      'div',
      'day0-foot',
      disc.remote_view_read_only
        ? 'Remote read-only discovery · Zero repo writes · Does not establish Decapod proof'
        : 'Zero-egress read-only discovery · Zero repo writes · Does not establish Decapod proof',
    ));
  }

  function openIllumination(open) {
    uiState.illuminationManualOpen = Boolean(open);
    store.dismissIllumination(!open);
    renderDay0IlluminationPanel();
  }

  function openGovernanceSummary() {
    const model = store.model;
    if (!model) return;
    const gt = model.governanceTruth;
    const ps = gt?.proofSummary || {};
    const denom = ps.applicable_total !== null && ps.applicable_total !== undefined
      ? `${ps.applicable_verified}/${ps.applicable_total} verified`
      : 'unobserved';
    const rec = {
      primitive_id: `${store.activePaneId}::governance_plan::summary`,
      primitive_kind: 'governance_plan',
      pane_id: store.activePaneId,
      title: gt?.plans?.[0]?.title || `${model.repository} Governance State`,
      subtitle: `${gt?.plans?.length || 0} plans · ${gt?.claims?.length || 0} claims · ${gt?.leases?.length || 0} leases · Proof ${denom}`,
      epistemic_class: ps.posture === 'exact_head_verified'
        ? 'verified_current'
        : (ps.posture === 'stale_behind_head' ? 'proven_stale' : 'governance_binding_overlay'),
      revision_clock: {
        source_rev: model.headSha,
        source_clock: model.headClock || '',
        governance_rev: ps.candidate_sha || '',
        governance_clock: ps.receipt_id || '',
      },
      summary_facts: [
        `Proof posture: ${ps.posture || 'unobserved'} (${denom})`,
        `Plans: ${gt?.plans?.length || 0} · Claims: ${gt?.claims?.length || 0} · Decisions: ${gt?.decisions?.length || 0}`,
        `Leases: ${gt?.leases?.length || 0} · Living Specs: ${gt?.livingSpecs?.length || 0} · Uncommitted worktrees: ${gt?.uncommittedWorktrees?.length || 0}`,
      ],
      subject_refs: [],
      metadata: { summary: true },
    };
    store.selectRecord(rec);
  }





  function refreshWorkspaceAfterTodo() {
    Promise.resolve(store.loadEstate?.()).catch(() => {});
  }

  function currentRoutingRepoKey() {
    // Empty string represents unselected All Workspaces (estate) scope; never fabricate a "workspace" repo ID (#76/#942).
    return String(store.activeRepoId || store.model?.repoId || '').trim();
  }

  function buildSpatialPromptContext() {
    const repoKey = currentRoutingRepoKey();
    const org = String(uiState.galaxyOrgFilter || store.activeRepo?.org || store.activeRepo?.owner || '').trim();
    const rawRepoName = String(
      store.model?.repository || store.activeRepo?.full_name || store.activeRepo?.name || repoKey || '',
    ).trim();
    const repoName = rawRepoName ? formatCleanRepoName(rawRepoName) : '';
    const pane = typeof store.getActivePane === 'function' ? store.getActivePane() : null;
    const isHistorical = Boolean(pane?.epochId);
    const revision = String(pane?.epochId || store.model?.headSha || store.activeRepo?.head_sha || '').trim();
    const rec = store.selectedRecord || null;
    const component = rec
      ? {
          id: String(rec.primitive_id || rec.id || ''),
          name: String(rec.label || rec.name || rec.primitive_id || ''),
          kind: String(rec.primitive_kind || rec.kind || ''),
          path: String(rec.source_path || rec.path || ''),
        }
      : null;
    const rawLine = Number(rec?.line || rec?.start_line || store.selectedLine || 0);
    const line = Number.isFinite(rawLine) && rawLine > 0 ? Math.floor(rawLine) : undefined;
    const pinned = Array.isArray(uiState.pinnedAmnionContext)
      ? uiState.pinnedAmnionContext.map((p) => ({ ...p, pinned: true }))
      : [];
    let granularity = 'estate';
    if (pinned.length > 1) {
      granularity = 'multi';
    } else if (line && component?.path) {
      granularity = 'line';
    } else if (component && (component.id || component.name)) {
      granularity = 'component';
    } else if (repoName) {
      granularity = 'repo';
    } else if (org) {
      granularity = 'org';
    }
    const parts = [];
    if (org) parts.push(`org:${org}`);
    if (repoName) parts.push(`repo:${repoName}`);
    if (component && component.name) parts.push(`component:${component.name}`);
    if (line) parts.push(`line:${line}`);
    if (parts.length === 0) parts.push('scope:estate');
    const estateRepos = Array.isArray(store.repos) ? store.repos : (Array.isArray(store.constellation?.repos) ? store.constellation.repos : []);
    return {
      granularity,
      selected_repo: Boolean(repoKey),
      historical: isHistorical,
      revision: revision || undefined,
      org: org || undefined,
      repo: repoName || undefined,
      component: component || undefined,
      line,
      visible_estate: {
        repo_count: estateRepos.length,
        org_filter: org || undefined,
      },
      focused_subject: {
        granularity,
        org: org || undefined,
        repo: repoName || undefined,
        revision: revision || undefined,
        component: component || undefined,
        line,
        historical: isHistorical,
        pinned: false,
      },
      pinned_context: pinned,
      label: parts.join(' / '),
    };
  }

  function pinCurrentSpatialContext() {
    const snap = buildSpatialPromptContext();
    const key = snap.label || 'scope:estate';
    const existing = Array.isArray(uiState.pinnedAmnionContext) ? uiState.pinnedAmnionContext : [];
    if (existing.some((x) => x.key === key)) return existing;
    const entry = {
      key,
      granularity: snap.granularity,
      label: snap.label,
      org: snap.org,
      repo: snap.repo,
      revision: snap.revision,
      component: snap.component,
      line: snap.line,
      historical: snap.historical,
      pinned: true,
    };
    uiState.pinnedAmnionContext = [...existing, entry].slice(-8);
    return uiState.pinnedAmnionContext;
  }

  function removePinnedSpatialContext(key) {
    uiState.pinnedAmnionContext = (uiState.pinnedAmnionContext || []).filter((x) => x.key !== key);
    return uiState.pinnedAmnionContext;
  }

  function formatRouteLabel(slot) {
    const h = String(slot?.harness || 'antigravity').trim();
    const m = String(slot?.model || '').trim();
    const match = (uiState.amnionRouting.available_harnesses || []).find((x) => x.id === h);
    const hLabel = match ? match.label : h;
    return m ? `${hLabel} · ${m}` : hLabel;
  }

  function redactAmnionText(input, { apiKey = '', promptText = '' } = {}) {
    let out = String(input ?? '').replace(/<[^>]{1,200}>/g, ' ').replace(/\s+/g, ' ').trim();
    if (!out) return '';
    for (const [secret, repl] of [[apiKey, '[REDACTED_CREDENTIAL]'], [promptText, '[REDACTED_PROMPT]']]) {
      const clean = String(secret || '').trim();
      if (clean.length >= 4) {
        const esc = clean.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
        out = out.replace(new RegExp(esc, 'gi'), repl);
      }
    }
    out = out
      .replace(/\b(Bearer|Basic)\s+[A-Za-z0-9._~+/=-]{4,}/gi, '$1 [REDACTED]')
      .replace(/\b(X-Amnion-Token|Authorization)\s*[:=]\s*[^\s,;]+/gi, '$1: [REDACTED]')
      .replace(/\b(?:nvapi|sk-(?:proj-|ant-|or-v1-|live-|test-)?|gh[pousr]_|github_pat_|AIza|xox[baprs]-)[A-Za-z0-9._-]{6,}\b/g, '[REDACTED_KEY]')
      .replace(/\b(api[_-]?key|access[_-]?token|refresh[_-]?token|session[_-]?token|secret|password)\s*[:=]\s*["']?[^\s"',;}{]+["']?/gi, '$1=[REDACTED]');
    return out.length > 260 ? out.slice(0, 257) + '...' : out;
  }

  function normalizeAmnionFailure(res, { fallbackCategory = 'service_unavailable', apiKey = '', promptText = '' } = {}) {
    const category = String(res?.category || fallbackCategory || 'service_unavailable');
    const code = String(res?.code || category);
    const error = redactAmnionText(res?.error || res?.message || 'Amnion request failed.', { apiKey, promptText });
    const message = redactAmnionText(res?.message || res?.error || 'Amnion request failed.', { apiKey, promptText });
    const defaultGuidance = category === 'session_expired'
      ? 'Refresh the local Amnion session and try again.'
      : (category === 'provider_rejected'
        ? 'Verify your provider endpoint and API key, then save and retry.'
        : (category === 'unknown_dispatch_outcome'
          ? 'Check status before retrying to avoid duplicate work. Do not automatically resend.'
          : 'Check local Amnion runtime availability and retry.'));
    const guidance = redactAmnionText(res?.guidance || defaultGuidance, { apiKey, promptText });
    return {
      category,
      code,
      error,
      message,
      guidance,
      action: String(res?.action || (category === 'unknown_dispatch_outcome' ? 'check_status' : 'retry')),
      provider: redactAmnionText(res?.provider || '', { apiKey, promptText }),
      may_have_been_accepted: Boolean(res?.may_have_been_accepted || category === 'unknown_dispatch_outcome'),
      auto_retry_safe: false,
    };
  }

  async function loadAmnionRouting(repoId) {
    const key = String(repoId || currentRoutingRepoKey());
    if (typeof store.adapter?.fetchAmnionRouting !== 'function') return;
    let remote = null;
    try {
      remote = await Promise.resolve(store.adapter.fetchAmnionRouting(key));
    } catch (err) {
      uiState.amnionRoutingError = normalizeAmnionFailure({ category: 'service_unavailable', message: err?.message });
      if (uiState.amnionOpen) renderAmnionHorizon();
      return;
    }
    if (remote && remote.ok !== false && remote.effective && remote.effective.harness) {
      uiState.amnionRoutingError = null;
      uiState.amnionRouting = {
        ...uiState.amnionRouting,
        ...remote,
      };
    } else if (remote && remote.ok === false) {
      uiState.amnionRoutingError = normalizeAmnionFailure(remote);
    }
    if (uiState.amnionOpen) renderAmnionHorizon();
  }

  async function saveAmnionRoutingOverride(harness, model, reset = false) {
    const key = currentRoutingRepoKey();
    const prevRouting = uiState.amnionRouting;
    const hasRemoteSave = typeof store.adapter?.saveAmnionRouting === 'function';
    const nextPayload = (reset || !harness)
      ? { repo: key, reset: true }
      : { repo: key, harness: String(harness).trim(), model: String(model || '').trim() };

    if (!hasRemoteSave) {
      if (reset || !harness) {
        const fallbackPrimary = prevRouting.repo_defaults?.primary || { harness: 'antigravity', model: 'latest' };
        uiState.amnionRouting = {
          ...prevRouting,
          repo_id: key,
          local_override: null,
          effective: { ...fallbackPrimary },
          effective_source: 'repo_config',
        };
      } else {
        const ov = { harness: nextPayload.harness, model: nextPayload.model };
        uiState.amnionRouting = {
          ...prevRouting,
          repo_id: key,
          local_override: ov,
          effective: { ...ov },
          effective_source: 'local_override',
        };
      }
      uiState.amnionRoutingError = null;
      uiState.amnionRouteMenuOpen = false;
      renderAmnionHorizon();
      return;
    }

    let remote = null;
    try {
      remote = await Promise.resolve(store.adapter.saveAmnionRouting(nextPayload));
    } catch (err) {
      uiState.amnionRouting = prevRouting;
      uiState.amnionRoutingError = normalizeAmnionFailure({ category: 'service_unavailable', message: err?.message });
      uiState.amnionRouteMenuOpen = true;
      renderAmnionHorizon();
      return;
    }

    if (!remote || remote.ok === false) {
      uiState.amnionRouting = prevRouting;
      uiState.amnionRoutingError = normalizeAmnionFailure(remote || { category: 'service_unavailable', error: 'Unable to save routing override.' });
      uiState.amnionRouteMenuOpen = true;
      renderAmnionHorizon();
      return;
    }

    uiState.amnionRoutingError = null;
    if (remote.effective) {
      uiState.amnionRouting = { ...prevRouting, ...remote };
    } else if (reset || !harness) {
      const fallbackPrimary = prevRouting.repo_defaults?.primary || { harness: 'antigravity', model: 'latest' };
      uiState.amnionRouting = {
        ...prevRouting,
        repo_id: key,
        local_override: null,
        effective: { ...fallbackPrimary },
        effective_source: 'repo_config',
      };
    } else {
      const ov = { harness: nextPayload.harness, model: nextPayload.model };
      uiState.amnionRouting = {
        ...prevRouting,
        repo_id: key,
        local_override: ov,
        effective: { ...ov },
        effective_source: 'local_override',
      };
    }
    uiState.amnionRouteMenuOpen = false;
    renderAmnionHorizon();
  }

  function renderStashedTray() {
    if (!stashedTrayWrap || !btnStashedTray || !stashedTrayCount || !popoverStashedTray) return;
    const items = uiState.stashedIntents || [];
    stashedTrayWrap.classList.toggle('hidden', items.length === 0);
    stashedTrayCount.textContent = String(items.length);
    const hasQuestion = items.some((it) => it.state === 'question');
    const hasActive = items.some((it) => it.state === 'ack');
    if (stashedTrayDot) {
      stashedTrayDot.dataset.state = hasQuestion ? 'question' : (hasActive ? 'ack' : 'result');
    }
    btnStashedTray.setAttribute('aria-expanded', String(Boolean(uiState.stashedTrayOpen)));
    popoverStashedTray.classList.toggle('hidden', !uiState.stashedTrayOpen || items.length === 0);
    if (!uiState.stashedTrayOpen || items.length === 0) return;

    popoverStashedTray.replaceChildren();
    const head = el('div', 'dm-stashed-head');
    head.appendChild(el('span', 'dm-stashed-title', `Stashed Intents (${items.length})`));
    const clearBtn = el('button', 'ghost-btn dm-stashed-clear', 'Clear');
    clearBtn.type = 'button';
    clearBtn.addEventListener('click', () => {
      uiState.stashedIntents = [];
      uiState.stashedTrayOpen = false;
      uiState.stashedTrayPinned = false;
      renderStashedTray();
    });
    head.appendChild(clearBtn);
    popoverStashedTray.appendChild(head);

    const list = el('div', 'dm-stashed-list');
    for (let idx = 0; idx < Math.min(items.length, 10); idx++) {
      const item = items[idx];
      const slotNum = idx + 1;
      const card = el('div', `dm-stashed-card${uiState.activeThreadIntentId === item.id ? ' is-selected' : ''}`);
      card.dataset.intentState = item.state;
      const top = el('div', 'dm-stashed-card-top');
      const leftMeta = el('div', 'dm-stashed-top-left');
      leftMeta.appendChild(el('span', 'dm-stashed-slot mono', `⌘${slotNum}`));
      const stateBadge = el('span', `dm-stashed-state is-${item.state}`, item.state.toUpperCase());
      leftMeta.appendChild(stateBadge);
      const routeMeta = el('span', 'dm-stashed-route mono', item.routeLabel || formatRouteLabel(uiState.amnionRouting.effective));
      top.appendChild(leftMeta);
      top.appendChild(routeMeta);
      card.appendChild(top);
      card.appendChild(el('div', 'dm-stashed-prompt', item.prompt));
      const detailText = item.state === 'question'
        ? (item.question || item.summary || 'Needs clarification')
        : (item.result || item.summary || 'Ack');
      card.appendChild(el('div', 'dm-stashed-summary', detailText));
      if (item.guidance && item.guidance !== detailText) {
        const guideEl = el('div', 'dm-stashed-guidance', item.guidance);
        if (item.errorCategory) guideEl.setAttribute('data-amnion-error-category', item.errorCategory);
        card.appendChild(guideEl);
      }
      if (item.authError) {
        const authErrEl = el('div', 'dm-stashed-error', `${item.authError.message} ${item.authError.guidance}`.trim());
        authErrEl.setAttribute('role', 'alert');
        authErrEl.setAttribute('data-amnion-error-category', item.authError.category || 'provider_rejected');
        card.appendChild(authErrEl);
      }
      if (item.state === 'question' && item.authAction === 'api_key') {
        const keyForm = el('form', 'dm-stashed-auth-form');
        const keyInput = el('input', 'dm-route-select');
        keyInput.type = 'password';
        keyInput.autocomplete = 'off';
        keyInput.placeholder = `Paste ${item.authProvider || 'provider'} API key...`;
        keyInput.setAttribute('aria-label', `${item.authProvider || 'Provider'} API key`);
        const saveKeyBtn = el('button', 'primary-btn dm-stashed-act-btn', 'Save & retry');
        saveKeyBtn.type = 'submit';
        keyForm.appendChild(keyInput);
        keyForm.appendChild(saveKeyBtn);
        keyForm.addEventListener('submit', async (ev) => {
          ev.preventDefault();
          const secretVal = keyInput.value.trim();
          if (!secretVal) return;
          keyInput.value = '';
          let keyRes = null;
          try {
            keyRes = await Promise.resolve(store.adapter?.saveAmnionProviderKey?.({
              provider: item.authProvider || 'nvidia',
              api_key: secretVal,
            }));
          } catch (err) {
            keyRes = { ok: false, category: 'service_unavailable', message: err?.message || 'Unable to save provider key.' };
          }
          if (!keyRes || keyRes.ok === false) {
            item.authError = normalizeAmnionFailure(keyRes || { category: 'provider_rejected', error: 'Provider key setup failed.' }, {
              fallbackCategory: 'provider_rejected',
              apiKey: secretVal,
              promptText: item.prompt,
            });
            renderStashedTray();
            return;
          }
          item.authError = null;
          dispatchAmnionIntent(item.prompt, item.source || 'text');
        });
        card.appendChild(keyForm);
      }
      const cardActions = el('div', 'dm-stashed-actions');
      if (item.state === 'unknown') {
        const checkBtn = el('button', 'ghost-btn dm-stashed-act-btn', 'Check status');
        checkBtn.type = 'button';
        checkBtn.dataset.amnionAction = 'check-status';
        checkBtn.title = 'Inspect recent runs or stashed intents before sending again';
        checkBtn.addEventListener('click', () => {
          uiState.stashedTrayOpen = true;
          renderStashedTray();
        });
        cardActions.appendChild(checkBtn);
      }
      if (item.state === 'question') {
        const replyBtn = el('button', 'ghost-btn dm-stashed-reply-btn', 'Answer');
        replyBtn.type = 'button';
        replyBtn.addEventListener('click', () => {
          uiState.stashedTrayOpen = false;
          uiState.stashedTrayPinned = false;
          renderStashedTray();
          openAmnion(true, `Following up on "${item.prompt.slice(0, 48)}": `);
        });
        cardActions.appendChild(replyBtn);
      }
      const statusBtn = el('button', 'ghost-btn dm-stashed-act-btn', 'Status');
      statusBtn.type = 'button';
      statusBtn.title = 'Ask orchestrator for a concise status update on this workstream';
      statusBtn.addEventListener('click', () => {
        dispatchAmnionIntent(`Give a concise status update on "${item.prompt.slice(0, 64)}"`, 'text');
      });
      cardActions.appendChild(statusBtn);

      const handoffBtn = el('button', 'ghost-btn dm-stashed-act-btn', 'Wrap up / Hand off');
      handoffBtn.type = 'button';
      handoffBtn.title = 'Checkpoint current work and hand off to the next route in primary -> secondary -> tertiary';
      handoffBtn.addEventListener('click', () => {
        dispatchAmnionIntent(`Wrap up and checkpoint "${item.prompt.slice(0, 64)}" cleanly and hand off remaining work to the next available route`, 'text');
      });
      cardActions.appendChild(handoffBtn);
      card.appendChild(cardActions);
      list.appendChild(card);
    }
    popoverStashedTray.appendChild(list);
  }

  function shortThreadTitle(item) {
    if (!item) return '';
    const raw = String(item.title || item.prompt || item.input || '').trim().replace(/\s+/g, ' ');
    return raw.length > 28 ? `${raw.slice(0, 27)}\u2026` : raw;
  }

  function syncActiveThreadBadge() {
    if (amnionThreadBadge) {
      const active = uiState.activeThreadIndex > 0 && Boolean(uiState.activeThreadTitle);
      amnionThreadBadge.classList.toggle('hidden', !active);
      amnionThreadBadge.textContent = active ? `#${uiState.activeThreadIndex} · ${uiState.activeThreadTitle}` : '';
    }
    if (liveCallPill) {
      liveCallPill.classList.toggle('hidden', !uiState.liveCallActive);
      if (liveCallLabel) {
        liveCallLabel.textContent = uiState.activeThreadIndex > 0
          ? `Live #${uiState.activeThreadIndex}`
          : 'Live Call';
      }
    }
  }

  function getBufferedDiscussions() {
    const stashed = uiState.stashedIntents || [];
    if (stashed.length > 0) return stashed;
    return store.amnionHistory || [];
  }

  function selectBufferedDiscussion(slotIndex) {
    const idx = Number(slotIndex) || 0;
    if (idx <= 0) {
      uiState.activeThreadIndex = 0;
      uiState.activeThreadIntentId = '';
      uiState.activeThreadTitle = '';
      syncActiveThreadBadge();
      renderStashedTray();
      return false;
    }
    const list = getBufferedDiscussions();
    const target = list[idx - 1] || null;
    if (!target) return false;
    uiState.activeThreadIndex = idx;
    uiState.activeThreadIntentId = String(target.id || `hist_${idx}`);
    uiState.activeThreadTitle = shortThreadTitle(target);
    syncActiveThreadBadge();
    renderStashedTray();
    return true;
  }

  function cycleBufferedDiscussion() {
    const list = getBufferedDiscussions();
    if (list.length === 0) {
      selectBufferedDiscussion(0);
      return false;
    }
    const maxSlots = Math.min(list.length, 9);
    const next = uiState.activeThreadIndex >= maxSlots ? 0 : uiState.activeThreadIndex + 1;
    selectBufferedDiscussion(next);
    return true;
  }

  async function dispatchAmnionIntent(text, source = 'text') {
    const rawPrompt = String(text || '').trim();
    if (!rawPrompt) return null;
    const threadIndex = uiState.activeThreadIndex || 0;
    // Immutable snapshot at submission time so subsequent navigation never retargets or duplicates work (#76/#942).
    const spatial = buildSpatialPromptContext();
    const submittedContext = Object.freeze(JSON.parse(JSON.stringify(spatial)));
    const pinnedContext = Array.isArray(submittedContext.pinned_context) ? submittedContext.pinned_context : [];
    const threadPrefix = threadIndex > 0 && uiState.activeThreadTitle
      ? `[Thread #${threadIndex}: ${uiState.activeThreadTitle}] `
      : '';
    const prompt = `${threadPrefix}${rawPrompt}`;
    const repoKey = currentRoutingRepoKey();
    const eff = uiState.amnionRouting.effective || { harness: 'antigravity', model: 'latest' };
    const routeLabel = formatRouteLabel(eff);
    const localId = `intent_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 6)}`;
    const hasLiveBridge = typeof store.adapter?.dispatchAmnionIntent === 'function';
    const activeThreads = threadIndex === 0
      ? getBufferedDiscussions().slice(0, 9).map((t, idx) => ({
          slot: idx + 1,
          id: String(t.id || `hist_${idx + 1}`),
          title: shortThreadTitle(t),
          repo: String(t.repoId || ''),
          state: String(t.state || 'result'),
        }))
      : undefined;
    const stashedItem = {
      id: localId,
      repoId: repoKey,
      selectedRepo: Boolean(repoKey),
      scopeGranularity: submittedContext.granularity || 'estate',
      prompt: rawPrompt,
      title: shortThreadTitle({ prompt: rawPrompt }),
      threadIndex,
      parentIntentId: uiState.activeThreadIntentId || '',
      spatialContext: submittedContext,
      submittedContext,
      pinnedContext,
      todoIds: [],
      proofRefs: [],
      outcomeKind: hasLiveBridge ? 'execution' : 'disconnected',
      persistenceTarget: hasLiveBridge ? 'decapod_db' : 'inspection_only',
      source,
      routeLabel,
      // Never fabricate "ack" before the orchestrator actually responds (#76/#942).
      state: hasLiveBridge ? 'submitted' : 'offline',
      summary: hasLiveBridge
        ? `Submitted · ${threadIndex > 0 ? `Thread #${threadIndex}` : 'Thread 0'} · ${routeLabel}`
        : 'Inspection only · Connect local Darkmatter + Pincher for live agent execution',
      question: '',
      result: '',
      createdAt: new Date().toISOString(),
    };
    uiState.stashedIntents = [stashedItem, ...(uiState.stashedIntents || [])].slice(0, 20);
    renderStashedTray();

    // Primary path: live Amnion/Pincher bridge (handles All Workspaces estate scope AND repo/component/line scope!)
    if (hasLiveBridge) {
      try {
        const res = await Promise.resolve(store.adapter.dispatchAmnionIntent({
          repo: repoKey,
          selected_repo: Boolean(repoKey),
          scope_granularity: submittedContext.granularity || 'estate',
          prompt,
          source,
          thread_index: threadIndex,
          parent_intent_id: uiState.activeThreadIntentId || undefined,
          spatial_context: submittedContext,
          submitted_context: submittedContext,
          pinned_context: pinnedContext.length > 0 ? pinnedContext : undefined,
          active_threads: activeThreads,
        }));
        if (res && res.ok !== false && res.intent) {
          if (res.intent.id) stashedItem.id = res.intent.id;
          if (res.intent.state) stashedItem.state = res.intent.state;
          if (res.intent.outcome_kind || res.outcome_kind) stashedItem.outcomeKind = res.intent.outcome_kind || res.outcome_kind;
          if (res.intent.summary) stashedItem.summary = res.intent.summary;
          if (res.intent.question) stashedItem.question = res.intent.question;
          if (res.intent.result) stashedItem.result = res.intent.result;
          if (Array.isArray(res.intent.todo_ids)) stashedItem.todoIds = res.intent.todo_ids;
          if (Array.isArray(res.intent.proof_refs)) stashedItem.proofRefs = res.intent.proof_refs;
          if (res.persistence_target) stashedItem.persistenceTarget = res.persistence_target;
          const bridgeReply = {
            ok: stashedItem.state !== 'failed' && stashedItem.state !== 'blocked',
            intent: `bridge_${stashedItem.outcomeKind || stashedItem.state}`,
            state: stashedItem.state,
            outcome_kind: stashedItem.outcomeKind,
            needsClarification: stashedItem.state === 'question',
            question: stashedItem.question || undefined,
            title: stashedItem.scopeGranularity === 'estate' ? 'All Workspaces · Amnion' : `Amnion · ${submittedContext.label}`,
            summary: stashedItem.summary,
            todo_ids: stashedItem.todoIds,
            proof_refs: stashedItem.proofRefs,
            submitted_context: submittedContext,
          };
          uiState.lastAmnionReply = { input: rawPrompt, reply: bridgeReply };
          store.recordAmnionExchange?.(rawPrompt, bridgeReply);
          renderStashedTray();
          return bridgeReply;
        }

        const failure = normalizeAmnionFailure(
          res && typeof res === 'object'
            ? res
            : { category: 'unknown_dispatch_outcome', error: 'Dispatch outcome could not be confirmed.' },
          { fallbackCategory: 'unknown_dispatch_outcome', promptText: rawPrompt },
        );
        stashedItem.errorCategory = failure.category;
        stashedItem.guidance = failure.guidance;
        stashedItem.mayHaveBeenAccepted = failure.may_have_been_accepted;
        if (failure.category === 'unknown_dispatch_outcome') {
          stashedItem.state = 'unknown';
          stashedItem.outcomeKind = 'unknown_dispatch_outcome';
          stashedItem.summary = failure.message;
        } else if (failure.category === 'provider_rejected') {
          stashedItem.state = 'question';
          stashedItem.outcomeKind = 'provider_rejected';
          stashedItem.authAction = 'api_key';
          stashedItem.authProvider = failure.provider || eff.harness || 'provider';
          stashedItem.question = failure.message;
          stashedItem.summary = failure.error;
        } else if (failure.category === 'session_expired') {
          stashedItem.state = 'failed';
          stashedItem.outcomeKind = 'session_expired';
          stashedItem.summary = failure.message;
        } else if (failure.category === 'service_unavailable') {
          stashedItem.state = 'offline';
          stashedItem.outcomeKind = 'service_unavailable';
          stashedItem.summary = failure.message;
        } else {
          stashedItem.state = 'failed';
          stashedItem.outcomeKind = failure.code || 'dispatch_failed';
          stashedItem.summary = failure.message;
        }
        const errReply = {
          ok: false,
          intent: `bridge_${failure.category}`,
          state: stashedItem.state,
          category: failure.category,
          code: failure.code,
          action: failure.action,
          outcome_kind: stashedItem.outcomeKind,
          needsClarification: stashedItem.state === 'question',
          question: stashedItem.question || undefined,
          may_have_been_accepted: failure.may_have_been_accepted,
          auto_retry_safe: false,
          title: failure.category === 'unknown_dispatch_outcome'
            ? 'Dispatch Outcome Unknown'
            : (failure.category === 'provider_rejected'
              ? 'Provider Key Required'
              : (failure.category === 'session_expired' ? 'Amnion Session Expired' : 'Amnion Dispatch Unavailable')),
          summary: `${stashedItem.summary} ${failure.guidance}`.trim(),
          guidance: failure.guidance,
          submitted_context: submittedContext,
        };
        uiState.lastAmnionReply = { input: rawPrompt, reply: errReply };
        store.recordAmnionExchange?.(rawPrompt, errReply);
        renderStashedTray();
        return errReply;
      } catch (err) {
        const failure = normalizeAmnionFailure(
          {
            category: 'unknown_dispatch_outcome',
            code: 'unknown_dispatch_outcome',
            error: 'Dispatch outcome could not be confirmed.',
            message: 'The dispatch request was sent, but an error occurred before confirmation. Check status before retrying to avoid duplicate work.',
            detail: err?.message || '',
          },
          { fallbackCategory: 'unknown_dispatch_outcome', promptText: rawPrompt },
        );
        stashedItem.state = 'unknown';
        stashedItem.outcomeKind = 'unknown_dispatch_outcome';
        stashedItem.errorCategory = failure.category;
        stashedItem.mayHaveBeenAccepted = true;
        stashedItem.summary = failure.message;
        stashedItem.guidance = failure.guidance;
        const catchReply = {
          ok: false,
          intent: 'bridge_unknown_dispatch_outcome',
          state: 'unknown',
          category: failure.category,
          code: failure.code,
          action: 'check_status',
          outcome_kind: 'unknown_dispatch_outcome',
          may_have_been_accepted: true,
          auto_retry_safe: false,
          title: 'Dispatch Outcome Unknown',
          summary: `${failure.message} ${failure.guidance}`.trim(),
          guidance: failure.guidance,
          submitted_context: submittedContext,
        };
        uiState.lastAmnionReply = { input: rawPrompt, reply: catchReply };
        store.recordAmnionExchange?.(rawPrompt, catchReply);
        renderStashedTray();
        return catchReply;
      }
    }

    // Fallback when no live bridge is mounted (hosted gallery / inspection-only surface)
    try {
      const reply = await executeAmnionDirective(store, rawPrompt);
      uiState.lastAmnionReply = { input: rawPrompt, reply };
      const answer = [reply?.title, reply?.summary].filter(Boolean).join('. ') || 'Done.';
      if (reply?.needsClarification || reply?.state === 'question') {
        stashedItem.state = 'question';
        stashedItem.outcomeKind = 'clarification';
        stashedItem.question = reply.question || answer;
        stashedItem.summary = 'Needs your input';
      } else if (reply?.state === 'offline') {
        stashedItem.state = 'offline';
        stashedItem.outcomeKind = reply.outcome_kind || 'disconnected';
        stashedItem.summary = answer;
      } else if (reply?.ok === false) {
        stashedItem.state = 'failed';
        stashedItem.summary = answer;
      } else {
        stashedItem.state = 'result';
        stashedItem.result = answer;
        stashedItem.summary = answer;
      }
      if (reply?.ok && reply.intent === 'decapod_todo_created') {
        refreshWorkspaceAfterTodo();
      }
      renderStashedTray();
      return reply;
    } catch {
      stashedItem.state = 'failed';
      stashedItem.summary = 'Could not complete intent right now.';
      renderStashedTray();
      return null;
    }
  }

  async function runAmnionPrompt(text) {
    const prompt = String(text || '').trim();
    if (!prompt || uiState.amnionBusy) return null;
    uiState.amnionBusy = true;
    renderAmnionHorizon();
    try {
      return await dispatchAmnionIntent(prompt, 'text');
    } finally {
      uiState.amnionBusy = false;
      renderAmnionHorizon();
    }
  }

  async function runQueueDecapodTodo(text) {
    const prompt = String(text || '').trim();
    if (!prompt || uiState.amnionBusy) return null;
    uiState.amnionBusy = true;
    renderAmnionHorizon();
    try {
      const reply = await submitDecapodTodoFromAmnion(store, prompt);
      store.recordAmnionExchange(prompt, reply);
      uiState.lastAmnionReply = { input: prompt, reply };
      if (reply?.ok) {
        refreshWorkspaceAfterTodo();
      }
      return reply;
    } finally {
      uiState.amnionBusy = false;
      renderAmnionHorizon();
    }
  }

  function renderAmnionHorizon(prefillText = null) {
    if (!uiState.amnionOpen) return;
    const prevInput = amnionHorizon.querySelector('.amnion-input');
    const currentVal = prefillText !== null ? prefillText : (prevInput ? prevInput.value : '');

    stopVoice();
    amnionHorizon.replaceChildren();
    amnionHorizon.classList.toggle('is-compact', Boolean(uiState.amnionCompact));

    const head = el('div', 'pop-header');
    const titleWrap = el('div', 'amnion-title-wrap');
    const headOrb = el('span', 'amnion-orb amnion-head-orb');
    headOrb.setAttribute('aria-hidden', 'true');
    titleWrap.appendChild(headOrb);
    titleWrap.appendChild(el('span', 'pop-title amnion-head-title', 'Amnion'));
    if (uiState.activeThreadIndex > 0 && uiState.activeThreadTitle) {
      const tPill = el('button', 'dm-thread-badge', `#${uiState.activeThreadIndex} · ${uiState.activeThreadTitle} ×`);
      tPill.id = 'dm-amnion-thread-pill';
      tPill.type = 'button';
      tPill.title = 'Click to return to Thread 0 (master orchestrator)';
      tPill.addEventListener('click', () => {
        selectBufferedDiscussion(0);
        renderAmnionHorizon(input.value);
      });
      titleWrap.appendChild(tPill);
    } else {
      const spatial = buildSpatialPromptContext();
      const friendlyScope = spatial.label === 'scope:estate'
        ? 'All Workspaces'
        : String(spatial.label || '').replace(/\b(org|repo|component|line):/g, '');
      const scopeLabel = friendlyScope ? `Thread 0 · ${friendlyScope}` : 'Thread 0';
      const t0 = el('span', 'dm-thread-badge is-default', scopeLabel);
      t0.id = 'dm-amnion-thread-pill';
      t0.title = `Thread 0 master orchestrator (${spatial.label || 'scope:estate'})`;
      titleWrap.appendChild(t0);
    }
    head.appendChild(titleWrap);
    const headActions = el('div', 'amnion-head-actions');
    const routeLabel = formatRouteLabel(uiState.amnionRouting.effective);
    const isRouteOverride = uiState.amnionRouting.effective_source === 'local_override';
    const routeBtn = el('button', `dm-amnion-route-pill${isRouteOverride ? ' is-override' : ''}`);
    routeBtn.id = 'dm-amnion-route-btn';
    routeBtn.type = 'button';
    routeBtn.title = `${routeLabel} · ${isRouteOverride ? 'Local route override active (click to adjust)' : 'Primary orchestrator route (.decapod/config.toml default; click to override locally)'}`;
    routeBtn.textContent = routeLabel;
    routeBtn.addEventListener('click', () => {
      uiState.amnionRouteMenuOpen = !uiState.amnionRouteMenuOpen;
      renderAmnionHorizon(input.value);
    });
    headActions.appendChild(routeBtn);

    const headControls = el('div', 'amnion-head-controls');
    const expandBtn = el('button', 'pop-close amnion-head-icon-btn', uiState.amnionCompact ? '\u2922' : '\u2921');
    expandBtn.id = 'dm-amnion-expand-btn';
    expandBtn.type = 'button';
    expandBtn.title = uiState.amnionCompact ? 'Expand to full Amnion interface (⌘C)' : 'Switch to compact prompt bar (C)';
    expandBtn.setAttribute('aria-label', uiState.amnionCompact ? 'Expand Amnion chat interface' : 'Compact Amnion prompt');
    expandBtn.addEventListener('click', () => {
      uiState.amnionCompact = !uiState.amnionCompact;
      renderAmnionHorizon(input.value);
    });
    headControls.appendChild(expandBtn);

    const minBtn = el('button', 'pop-close amnion-head-icon-btn', '\u2013');
    minBtn.id = 'dm-amnion-minimize-btn';
    minBtn.type = 'button';
    minBtn.title = 'Stash to tray';
    minBtn.setAttribute('aria-label', 'Minimize Amnion to stashed tray');
    minBtn.addEventListener('click', () => {
      openAmnion(false);
      if ((uiState.stashedIntents || []).length > 0) {
        uiState.stashedTrayOpen = true;
        renderStashedTray();
      }
    });
    headControls.appendChild(minBtn);

    const close = el('button', 'pop-close amnion-head-icon-btn amnion-close-btn', '×');
    close.type = 'button';
    close.setAttribute('aria-label', 'Close Amnion');
    close.addEventListener('click', () => openAmnion(false));
    headControls.appendChild(close);
    headActions.appendChild(headControls);
    head.appendChild(headActions);
    amnionHorizon.appendChild(head);

    if (uiState.amnionRouteMenuOpen) {
      const routePanel = el('div', 'dm-amnion-route-panel');
      routePanel.id = 'dm-amnion-route-panel';
      const rd = uiState.amnionRouting.repo_defaults || {};
      const chainText = [rd.primary, rd.secondary, rd.tertiary]
        .filter((s) => s && s.harness)
        .map((s) => (s.model ? `${s.harness}/${s.model}` : s.harness))
        .join(' \u2192 ');
      const chainRow = el('div', 'dm-amnion-route-chain');
      chainRow.appendChild(el('span', 'dm-amnion-route-chain-label', 'Repo default'));
      chainRow.appendChild(el('span', 'dm-amnion-route-chain-path mono', chainText || 'antigravity/latest'));
      routePanel.appendChild(chainRow);

      const controls = el('div', 'dm-amnion-route-controls');
      const harnesses = uiState.amnionRouting.available_harnesses || [];
      const hSelect = el('select', 'dm-route-select');
      hSelect.id = 'dm-route-harness-select';
      hSelect.setAttribute('aria-label', 'Agent harness');
      const curH = uiState.amnionRouting.effective?.harness || 'antigravity';
      for (const hOpt of harnesses) {
        const opt = doc.createElement('option');
        opt.value = hOpt.id;
        opt.textContent = hOpt.label;
        if (hOpt.id === curH) opt.selected = true;
        hSelect.appendChild(opt);
      }

      const mSelect = el('select', 'dm-route-select');
      mSelect.id = 'dm-route-model-select';
      mSelect.setAttribute('aria-label', 'Agent model');
      const populateModels = (harnessId, preferredModel) => {
        mSelect.replaceChildren();
        const found = harnesses.find((x) => x.id === harnessId) || harnesses[0];
        const models = found ? found.models : ['latest'];
        for (const mName of models) {
          const opt = doc.createElement('option');
          opt.value = mName;
          opt.textContent = mName;
          if (mName === preferredModel) opt.selected = true;
          mSelect.appendChild(opt);
        }
      };
      populateModels(curH, uiState.amnionRouting.effective?.model || '');
      hSelect.addEventListener('change', () => populateModels(hSelect.value, ''));

      const applyBtn = el('button', 'primary-btn dm-route-apply-btn', 'Apply');
      applyBtn.id = 'dm-route-apply-btn';
      applyBtn.type = 'button';
      applyBtn.addEventListener('click', () => saveAmnionRoutingOverride(hSelect.value, mSelect.value, false));

      const resetBtn = el('button', 'ghost-btn dm-route-reset-btn', 'Repo default');
      resetBtn.id = 'dm-route-reset-btn';
      resetBtn.type = 'button';
      resetBtn.addEventListener('click', () => saveAmnionRoutingOverride('', '', true));

      const routeActions = el('div', 'dm-amnion-route-actions');
      routeActions.appendChild(applyBtn);
      routeActions.appendChild(resetBtn);

      controls.appendChild(hSelect);
      controls.appendChild(mSelect);
      controls.appendChild(routeActions);
      routePanel.appendChild(controls);
      if (uiState.amnionRoutingError) {
        const rErr = uiState.amnionRoutingError;
        const errBox = el('div', 'dm-amnion-route-error', `${rErr.message} ${rErr.guidance}`.trim());
        errBox.setAttribute('role', 'alert');
        errBox.setAttribute('data-amnion-error-category', rErr.category || 'service_unavailable');
        routePanel.appendChild(errBox);
      }
      amnionHorizon.appendChild(routePanel);
    }

    const form = el('form', 'amnion-input-row');
    const fieldLine = el('div', 'amnion-composer-field');
    fieldLine.appendChild(el('span', 'amnion-orb'));
    const input = el('input', 'amnion-input');
    input.type = 'text';
    input.value = currentVal;
    input.placeholder = uiState.amnionCompact
      ? 'Drop an intent or press V to speak...'
      : 'Ask about architecture, proof, risk, or intent...';
    input.setAttribute('aria-label', 'Ask Amnion');
    fieldLine.appendChild(input);
    form.appendChild(fieldLine);

    const actionBar = el('div', 'amnion-composer-bar');
    const leftGroup = el('div', 'amnion-composer-left');
    const inlineMicBtn = el('button', 'ghost-btn dm-amnion-inline-mic');
    inlineMicBtn.id = 'dm-amnion-inline-mic';
    inlineMicBtn.type = 'button';
    inlineMicBtn.title = 'Speak into Amnion (V)';
    inlineMicBtn.setAttribute('aria-label', 'Speak into Amnion');
    inlineMicBtn.appendChild(createWorkspaceIconSvg(doc, WORKSPACE_MIC_ICON_SHAPES, 13));
    inlineMicBtn.appendChild(el('span', 'dm-amnion-mic-text', 'Voice'));
    inlineMicBtn.appendChild(el('kbd', 'kbd-hint', 'V'));
    inlineMicBtn.addEventListener('click', () => {
      if (btnAmnionMic) btnAmnionMic.click();
    });
    leftGroup.appendChild(inlineMicBtn);
    if (!uiState.amnionCompact) {
      leftGroup.appendChild(voiceControls(input, uiState.lastAmnionReply || store.amnionHistory[0]));
    }
    actionBar.appendChild(leftGroup);

    const rightGroup = el('div', 'amnion-composer-right');
    const submit = el('button', 'primary-btn amnion-run-btn', uiState.amnionBusy ? 'Running\u2026' : 'Run');
    submit.type = 'submit';
    submit.disabled = uiState.amnionBusy;
    if (!uiState.amnionCompact) {
      const inqBtn = el('button', 'ghost-btn', 'Inquisition');
      inqBtn.type = 'button';
      inqBtn.dataset.cmdkAction = 'run_inquisition';
      inqBtn.title = 'Compile deterministic inquisition query plan (zero hallucination)';
      inqBtn.addEventListener('click', () => {
        const val = input.value.trim();
        uiState.lastInquisition = parseInquisitionQuery(val, store);
        renderAmnionHorizon(val);
      });
      rightGroup.appendChild(inqBtn);
    }
    if (!uiState.amnionCompact && store.canAuthorDecapodTodos?.()) {
      const todoBtn = el('button', 'ghost-btn amnion-todo-btn', uiState.amnionBusy ? 'Creating\u2026' : 'Create Todo');
      todoBtn.type = 'button';
      todoBtn.disabled = uiState.amnionBusy;
      todoBtn.setAttribute('data-amnion-action', 'queue-decapod-todo');
      todoBtn.title = 'Save this task as a Decapod todo linked to the current selection';
      todoBtn.addEventListener('click', async () => {
        const val = input.value.trim();
        if (!val) return;
        const reply = await runQueueDecapodTodo(val);
        if (reply?.ok) {
          const nextInput = amnionHorizon.querySelector('.amnion-input');
          if (nextInput) nextInput.value = '';
        }
      });
      rightGroup.appendChild(todoBtn);
    }
    rightGroup.appendChild(submit);
    actionBar.appendChild(rightGroup);
    form.appendChild(actionBar);
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      if (listening) return;
      const val = input.value.trim();
      if (!val) return;
      uiState.lastInquisition = parseInquisitionQuery(val, store);
      await runAmnionPrompt(val);
    });
    input.addEventListener('keydown', (ev) => {
      if (ev.key === 'ArrowUp' && !input.value.trim() && store.amnionHistory.length > 0) {
        ev.preventDefault();
        input.value = store.amnionHistory[0]?.input || '';
      }
    });
    amnionHorizon.appendChild(form);
    if (uiState.amnionCompact) {
      requestAnimationFrame(() => input.focus());
      return;
    }


    const searchSec = el('div', 'cmdk-universal-results');
    searchSec.setAttribute('data-cmdk-results', 'true');
    const populateCmdkMatches = (qText) => {
      searchSec.replaceChildren();
      const qTrim = String(qText || '').trim();
      if (!qTrim) return;
      const ql = qTrim.toLowerCase();
      const cockpitHits = availableCockpitItems()
        .filter((it) => it.label.toLowerCase().includes(ql) || it.desc.toLowerCase().includes(ql) || it.group.toLowerCase().includes(ql))
        .map((it) => ({
          kind: 'cockpit',
          title: it.label,
          subtitle: it.desc,
          category: 'Cockpit',
          badge: it.isOpen() ? 'Open' : it.group.split(' ')[0],
          onRun: () => it.open(true),
        }));
      const hits = [...cockpitHits, ...searchWorkspaceUniverse(store, qTrim)].slice(0, 8);
      if (hits.length === 0) {
        searchSec.appendChild(el('div', 'dm-spotlight-empty', 'No observed matches in universe (explicit no_match).'));
        return;
      }
      for (const h of hits) {
        const row = el('button', 'dm-spotlight-row');
        row.type = 'button';
        row.dataset.cmdkHitKind = h.kind;
        const main = el('div', 'dm-spotlight-main');
        main.appendChild(el('span', 'dm-spotlight-name', h.title));
        if (h.subtitle) main.appendChild(el('span', 'dm-spotlight-path mono', h.subtitle));
        row.appendChild(main);
        const meta = el('div', 'dm-spotlight-meta');
        meta.appendChild(el('span', 'dm-spotlight-chip', h.category));
        if (h.badge) meta.appendChild(el('span', 'dm-spotlight-chip mono', h.badge));
        row.appendChild(meta);
        row.addEventListener('click', () => {
          if (typeof h.onRun === 'function') h.onRun();
          else executeUniverseAction(h.action);
          openAmnion(false);
        });
        searchSec.appendChild(row);
      }
    };
    populateCmdkMatches(currentVal);
    input.addEventListener('input', () => populateCmdkMatches(input.value));
    amnionHorizon.appendChild(searchSec);


    const perspSec = el('div', 'cmdk-perspectives-shelf');
    perspSec.setAttribute('data-cmdk-perspectives', 'true');
    const perspHead = el('div', 'amnion-persp-head');
    perspHead.appendChild(el('div', 'pop-label', 'Saved Perspectives & Role Presets'));
    if (canCreatePerspectivePermalink()) {
      const copyLinkBtn = el('button', 'amnion-chip amnion-permalink-btn', 'Copy Permalink');
      copyLinkBtn.type = 'button';
      copyLinkBtn.dataset.cmdkAction = 'copy_permalink';
      copyLinkBtn.addEventListener('click', async () => {
        const link = getCurrentPerspectivePermalink();
        if (!link) return;
        await copyTextWithFallback(link.canonical_hash, { doc, win });
        copyLinkBtn.textContent = 'Permalink Copied';
      });
      perspHead.appendChild(copyLinkBtn);
    }
    perspSec.appendChild(perspHead);
    const perspRow = el('div', 'amnion-suggestions');
    for (const sp of SAVED_PERSPECTIVE_PRESETS) {
      const chip = el('button', 'amnion-chip', sp.label);
      chip.type = 'button';
      chip.dataset.cmdkPerspective = sp.id;
      chip.title = sp.description;
      chip.addEventListener('click', async () => {
        const link = serializePerspectivePermalink(sp.state);
        if (sp.state.scale === 'galaxy' && hasFleetConstellationBacking() && !store.fleetConstellation) {
          await store.loadFleetConstellation();
        }
        store.applyPerspectivePermalink(link.canonical_hash);
        if (sp.state.scale === 'galaxy') {
          uiState.companyMatrixOpen = Boolean(hasFleetConstellationBacking() && store.fleetConstellation);
          renderCompanyConstellationPanel();
        }
        openAmnion(false);
      });
      perspRow.appendChild(chip);
    }
    perspSec.appendChild(perspRow);
    amnionHorizon.appendChild(perspSec);


    if (uiState.lastInquisition) {
      const iq = uiState.lastInquisition;
      const iqCard = el('div', 'amnion-reply inquisition-plan-card');
      iqCard.setAttribute('data-inquisition-status', iq.status);
      iqCard.setAttribute('data-grants-readiness', 'false');
      const iqTop = el('div', 'item-top');
      iqTop.appendChild(el('span', 'item-name mono', iq.op));
      const stCls = iq.status === 'matched' ? 'is-ok' : (iq.status === 'unobserved' ? 'is-warn' : 'is-muted');
      iqTop.appendChild(el('span', `gov-pill ${stCls} mono`, iq.status));
      iqCard.appendChild(iqTop);
      iqCard.appendChild(el('div', 'amnion-recipe mono', iq.query_plan));
      iqCard.appendChild(el('p', 'insp-prose', iq.summary));
      if (iq.sources_inspected?.length > 0) {
        iqCard.appendChild(el('div', 'gov-subline mono', `Sources: ${iq.sources_inspected.join(', ')}`));
      }
      if (iq.matches?.length > 0) {
        const ul = el('ul', 'insp-facts');
        for (const m of iq.matches.slice(0, 6)) {
          ul.appendChild(el('li', 'mono', `${m.title} (${m.detail})`));
        }
        iqCard.appendChild(ul);
      }
      amnionHorizon.appendChild(iqCard);
    }


    const sugLabel = el('div', 'pop-label', 'Suggested');
    amnionHorizon.appendChild(sugLabel);
    const sugWrap = el('div', 'amnion-suggestions');
    for (const s of getSuggestedDirectives(store)) {
      const chip = el('button', 'amnion-chip', s.label);
      chip.type = 'button';
      chip.title = s.command;
      chip.addEventListener('click', async () => {
        input.value = s.command;
        await runAmnionPrompt(s.command);
      });
      sugWrap.appendChild(chip);
    }
    amnionHorizon.appendChild(sugWrap);


    const latest = uiState.lastAmnionReply || store.amnionHistory[0] || null;
    if (latest?.reply) {
      const r = latest.reply;
      const card = el('div', 'amnion-reply');

      const rTop = el('div', 'item-top');
      rTop.appendChild(el('span', 'item-name', r.title || 'Result'));
      card.appendChild(rTop);

      card.appendChild(el('p', 'insp-prose', r.summary || ''));

      if (r.intent === 'decapod_todo_created' && r.data?.agent_prompt) {
        const handoff = el('div', 'amnion-todo-handoff dl-affective');
        handoff.setAttribute('data-amnion-todo-handoff', r.data.id || 'true');
        const hHead = el('div', 'item-top');
        hHead.appendChild(el('span', 'pop-label', 'Agent Handoff Prompt'));
        if (r.data.backend?.label) {
          hHead.appendChild(el('span', 'insp-badge mono', r.data.backend.label));
        }
        handoff.appendChild(hHead);
        handoff.appendChild(createMachinedCopyBar({
          doc,
          win,
          text: String(r.data.agent_prompt),
          kind: 'prompt',
          multiline: true,
          codeClass: 'amnion-recipe',
          buttonLabel: 'Copy Agent Prompt',
          copiedLabel: 'Copied Agent Prompt',
          buttonAttrs: { 'data-amnion-action': 'copy-agent-prompt' },
          ariaLabel: 'Copy agent handoff prompt',
        }));
        card.appendChild(handoff);
      }

      if (Array.isArray(r.actions_taken) && r.actions_taken.length > 0) {
        const actSec = el('div', 'pop-section');
        actSec.appendChild(el('div', 'pop-label', 'Actions'));
        const ul = el('ul', 'insp-facts');
        for (const a of r.actions_taken) ul.appendChild(el('li', '', a));
        actSec.appendChild(ul);
        card.appendChild(actSec);
      }

      const navigableCits = (Array.isArray(r.citations) ? r.citations : []).filter(
        (c) => !String(c).startsWith('repo:') && !String(c).startsWith('rev:'),
      );
      if (navigableCits.length > 0) {
        const citSec = el('div', 'pop-section');
        citSec.appendChild(el('div', 'pop-label', 'References'));
        const chips = el('div', 'ref-chips');
        const notice = el('p', 'amnion-epistemic');
        notice.setAttribute('role', 'status');
        notice.hidden = true;
        for (const c of navigableCits) {
          if ((r.observedContext && !/^(component|edge|matrix_cell):/.test(c)) || (!r.observedContext && !isNavigableCitation(c))) {
            chips.appendChild(el('span', 'ref-chip is-static mono', c));
            continue;
          }
          const btn = el('button', 'ref-chip mono', c);
          btn.type = 'button';
          btn.addEventListener('click', () => {
            if (r.observedContext) {
              if (!followHistoricalAmnionCitation(store, r.observedContext, c)) {
                notice.textContent = 'This citation is unavailable in its original observed pane.';
                notice.hidden = false;
                return;
              }
              uiState.amnionCitationVisit = { entry: latest, citationPrimitive: store.selectedRecord.primitive_id };
              renderInspector();
            } else {
              handleCitationClick(c);
            }
            openAmnion(false);
          });
          chips.appendChild(btn);
        }
        citSec.append(chips, notice);
        card.appendChild(citSec);
      }

      if (r.recipe || r.epistemic_note) {
        const trace = el('details', 'insp-details');
        trace.appendChild(el('summary', 'insp-details-summary', 'Details'));
        if (r.recipe) trace.appendChild(el('div', 'amnion-recipe mono', r.recipe));
        if (r.epistemic_note) trace.appendChild(el('div', 'amnion-epistemic', r.epistemic_note));
        card.appendChild(trace);
      }
      amnionHorizon.appendChild(card);

      if (store.amnionHistory.length > 1) {
        const histSec = el('div', 'amnion-history');
        const hHead = el('div', 'amnion-history-head');
        hHead.appendChild(el('span', 'pop-label', `Recent (${store.amnionHistory.length})`));
        const clrBtn = el('button', 'ghost-btn', 'Clear');
        clrBtn.type = 'button';
        clrBtn.addEventListener('click', () => {
          store.amnionHistory = [];
          uiState.lastAmnionReply = null;
          renderAmnionHorizon('');
        });
        hHead.appendChild(clrBtn);
        histSec.appendChild(hHead);
        const hList = el('div', 'amnion-history-list');
        for (const item of store.amnionHistory.slice(0, 4)) {
          const isCur = item === latest;
          const hBtn = el('button', `amnion-history-chip${isCur ? ' active' : ''}`, item.input || item.reply?.title || 'Query');
          hBtn.type = 'button';
          hBtn.addEventListener('click', () => {
            uiState.lastAmnionReply = item;
            renderAmnionHorizon(item.input || '');
          });
          hList.appendChild(hBtn);
        }
        histSec.appendChild(hList);
        amnionHorizon.appendChild(histSec);
      }
    }

    requestAnimationFrame(() => input.focus());
  }





  function openEstateMenu(open) {
    closeAllPopovers(open ? 'estate' : null);
    uiState.estateOpen = Boolean(open);
    syncOverlayVisibility();
    if (uiState.estateOpen) renderEstatePopover();
  }

  function renderIsolatePopover() {
    if (!popoverIsolate || !uiState.isolateOpen) return;
    const prevActive = doc.activeElement;
    const preserveSearchFocus = Boolean(prevActive && prevActive.id === 'dm-isolate-search-input');
    const prevSelStart = preserveSearchFocus ? prevActive.selectionStart : null;
    const prevSelEnd = preserveSearchFocus ? prevActive.selectionEnd : null;

    popoverIsolate.replaceChildren();
    const f = store.constellationFilter;
    const allRepos = store.getConstellationRepos();
    const filteredRepos = store.getFilteredConstellationRepos();
    const isFiltered = store.isConstellationFiltered();
    const pulses = store.constellation.livePulses;


    const searchWrap = el('div', 'dm-isolate-search-wrap');
    const input = el('input', 'dm-isolate-search');
    input.id = 'dm-isolate-search-input';
    input.type = 'search';
    input.value = f.query || '';
    input.placeholder = `Filter ${allRepos.length} repos across orgs...`;
    input.setAttribute('aria-label', 'Filter organizations and repositories');
    input.addEventListener('input', () => {
      store.setConstellationFilter({ query: input.value });
    });
    searchWrap.appendChild(input);
    const close = el('button', 'pop-close', '\u00d7');
    close.type = 'button';
    close.setAttribute('aria-label', 'Close isolator');
    close.addEventListener('click', () => {
      uiState.isolateOpen = false;
      syncOverlayVisibility();
    });
    searchWrap.appendChild(close);
    popoverIsolate.appendChild(searchWrap);


    const signalRow = el('div', 'dm-isolate-signals');
    const liveBtn = el('button', `dm-iso-chip${f.onlyLive ? ' is-active' : ''}`);
    liveBtn.type = 'button';
    liveBtn.appendChild(el('span', 'dm-iso-live-dot'));
    liveBtn.appendChild(el('span', '', 'Live updates'));
    liveBtn.addEventListener('click', () => store.setConstellationFilter({ onlyLive: !f.onlyLive }));
    signalRow.appendChild(liveBtn);

    const tasksBtn = el('button', `dm-iso-chip${f.onlyOpenTasks ? ' is-active' : ''}`, 'Open tasks');
    tasksBtn.type = 'button';
    tasksBtn.addEventListener('click', () => store.setConstellationFilter({ onlyOpenTasks: !f.onlyOpenTasks }));
    signalRow.appendChild(tasksBtn);

    if (isFiltered) {
      const clearBtn = el('button', 'dm-iso-reset', 'Reset');
      clearBtn.type = 'button';
      clearBtn.addEventListener('click', () => store.clearConstellationFilter());
      signalRow.appendChild(clearBtn);
    }
    popoverIsolate.appendChild(signalRow);


    const orgCounts = new Map();
    for (const r of allRepos) {
      const oid = r.organization_id || r.organization_slug || 'workspace';
      if (!orgCounts.has(oid)) {
        orgCounts.set(oid, { id: oid, label: r.organization_name || r.organization_slug || oid, count: 0, live: 0 });
      }
      const o = orgCounts.get(oid);
      o.count++;
      if (pulses.has(r.repo_key) || Number(r.active_agent_count || 0) > 0) o.live++;
    }
    const orgs = [...orgCounts.values()].sort((a, b) => b.count - a.count || a.label.localeCompare(b.label));
    if (orgs.length > 0) {
      const orgSec = el('div', 'dm-isolate-section');
      const orgHead = el('div', 'dm-isolate-sec-head');
      orgHead.appendChild(el('span', 'pop-label', `Organizations (${orgs.length})`));
      if (f.orgIds.size > 0) {
        orgHead.appendChild(el('span', 'dm-iso-count mono', `${f.orgIds.size} selected`));
      }
      orgSec.appendChild(orgHead);

      const pillGrid = el('div', 'dm-iso-org-grid');
      for (const org of orgs) {
        const active = f.orgIds.has(org.id);
        const pill = el('button', `dm-iso-org-pill${active ? ' is-active' : ''}`);
        pill.type = 'button';
        pill.setAttribute('aria-pressed', String(active));
        pill.appendChild(el('span', 'dm-iso-org-name', org.label));
        pill.appendChild(el('span', 'dm-iso-org-num mono', String(org.count)));
        pill.addEventListener('click', () => store.toggleConstellationOrgFilter(org.id));
        pillGrid.appendChild(pill);
      }
      orgSec.appendChild(pillGrid);
      popoverIsolate.appendChild(orgSec);
    }


    const repoSec = el('div', 'dm-isolate-section');
    const repoHead = el('div', 'dm-isolate-sec-head');
    repoHead.appendChild(el('span', 'pop-label', 'Repositories'));
    repoHead.appendChild(el('span', 'dm-iso-count mono', `${filteredRepos.length} of ${allRepos.length}`));
    repoSec.appendChild(repoHead);

    const qTerms = String(f.query || '').trim().toLowerCase().split(/[\s,]+/).filter(Boolean);
    const listCandidates = allRepos
      .filter((r) => {
        if (qTerms.length === 0) return true;
        const hay = `${r.repository || ''} ${r.organization_name || ''} ${r.organization_slug || ''}`.toLowerCase();
        return qTerms.every((t) => hay.includes(t));
      })
      .sort((a, b) => {
        const pa = f.repoKeys.has(a.repo_key) ? 1 : 0;
        const pb = f.repoKeys.has(b.repo_key) ? 1 : 0;
        if (pb !== pa) return pb - pa;
        const la = pulses.has(a.repo_key) ? 1 : 0;
        const lb = pulses.has(b.repo_key) ? 1 : 0;
        if (lb !== la) return lb - la;
        return String(a.repository || '').localeCompare(String(b.repository || ''));
      });

    const repoList = el('div', 'dm-iso-repo-list');
    const visibleRepos = listCandidates.slice(0, 60);
    for (const r of visibleRepos) {
      const pinned = f.repoKeys.has(r.repo_key);
      const viaOrg = f.orgIds.has(r.organization_id) || f.orgIds.has(r.organization_slug);
      const isLive = pulses.has(r.repo_key) || Number(r.active_agent_count || 0) > 0;
      const row = el('button', `dm-iso-repo-row${pinned ? ' is-pinned' : (viaOrg ? ' is-org-included' : '')}`);
      row.type = 'button';
      row.setAttribute('aria-pressed', String(pinned));

      const left = el('div', 'dm-iso-repo-left');
      left.appendChild(el('span', `dm-iso-pin-dot${pinned ? ' is-pinned' : (isLive ? ' is-live' : '')}`));
      left.appendChild(el('span', 'dm-iso-repo-name', r.repository || r.repo_key));
      row.appendChild(left);

      const right = el('div', 'dm-iso-repo-right mono');
      if (r.module_count) right.appendChild(el('span', '', `${r.module_count}m`));
      if (pinned) right.appendChild(el('span', 'dm-iso-check', '\u2713'));
      row.appendChild(right);

      row.addEventListener('click', () => store.toggleConstellationRepoFilter(r.repo_key));
      repoList.appendChild(row);
    }
    if (listCandidates.length > visibleRepos.length) {
      repoList.appendChild(el('div', 'dm-iso-overflow', `Showing ${visibleRepos.length} of ${listCandidates.length} matches. Type to narrow.`));
    } else if (visibleRepos.length === 0) {
      repoList.appendChild(el('div', 'dm-iso-overflow', 'No matching repositories.'));
    }
    repoSec.appendChild(repoList);
    popoverIsolate.appendChild(repoSec);


    const foot = el('div', 'dm-isolate-footer');
    foot.appendChild(el('span', 'dm-iso-hint', 'Tip: Shift+click any star or galaxy in 3D to pin'));
    popoverIsolate.appendChild(foot);

    if (preserveSearchFocus) {
      input.focus({ preventScroll: true });
      if (prevSelStart !== null && prevSelEnd !== null) {
        try { input.setSelectionRange(prevSelStart, prevSelEnd); } catch {}
      }
    }
  }

  function openIsolateMenu(open) {
    const canOpen = Boolean(open) && store.scaleMode === 'galaxy' && store.getConstellationRepos().length >= 2;
    closeAllPopovers(canOpen ? 'isolate' : null);
    uiState.isolateOpen = canOpen;
    syncOverlayVisibility();
    if (uiState.isolateOpen) {
      renderIsolatePopover();
      const inp = popoverIsolate?.querySelector('#dm-isolate-search-input');
      if (inp) setTimeout(() => inp.focus({ preventScroll: true }), 0);
    }
  }

  function openSliceMenu(open) {
    closeAllPopovers(open ? 'slice' : null);
    uiState.sliceOpen = Boolean(open);
    syncOverlayVisibility();
    if (uiState.sliceOpen) renderSlicePopover();
  }

  function openInvestigations(open) {
    closeAllPopovers(open ? 'investigations' : null);
    uiState.investigationsOpen = Boolean(open);
    syncOverlayVisibility();
    if (uiState.investigationsOpen) {
      renderInvestigationsPopover();
      store.loadInvestigations().then(() => renderInvestigationsPopover());
    }
  }

  function openHostMenu(open) {
    const canOpen = Boolean(open) && visibleHostMenuActions().length > 0;
    closeAllPopovers(canOpen ? 'hostMenu' : null);
    uiState.hostMenuOpen = canOpen;
    syncOverlayVisibility();
    if (canOpen) {
      renderHostMenuPopover();
      popoverHostMenu.querySelector('.pop-close')?.focus();
    } else {
      btnHostMenu?.focus();
    }
  }

  listen(win, 'blur', () => {
    if ((listening && !listening.native) || speaking) amnionHorizon.querySelector('.dm-voice')?.dispatchEvent(new Event('darkmatter:stop-voice'));
  });
  listen(win, 'focus', () => {
    if (surface === 'local_desktop' && proState.awaitingBrowserReturn && !proState.loading && !proState.airGapBlocked) {
      refreshProStatus();
    }
  });
  if (surface === 'local_desktop') restoreGitHubAccountSession();
  listen(win, 'darkmatter:settings', () => {
    if (surface === 'local_desktop' && appRoot.isConnected && !appRoot.closest?.('[hidden]') && !hasOpenHostModal()) {
      if (!uiState.settingsOpen) openSettingsModal(true, 'account');
    }
  });

  function openTree(open) {
    const restoreFocus = !open && drawerTree.contains(doc.activeElement);
    closeAllPopovers(open ? 'tree' : null);
    uiState.treeOpen = Boolean(open);
    syncOverlayVisibility();
    if (uiState.treeOpen) {
      renderTreeDrawer();
      drawerTree.querySelector('#primitive-tree-search').focus({ preventScroll: true });
    } else if (restoreFocus) btnTree.focus({ preventScroll: true });
  }

  function openAmnion(open, prefill = null, opts = {}) {
    closeAllPopovers(open ? 'amnion' : null);
    uiState.amnionOpen = Boolean(open);
    if (typeof opts.compact === 'boolean') {
      uiState.amnionCompact = opts.compact;
    } else if (open) {
      uiState.amnionCompact = false;
    }
    syncOverlayVisibility();
    if (uiState.amnionOpen) {
      loadAmnionRouting(currentRoutingRepoKey()).catch(() => {});
      renderAmnionHorizon(prefill);
    }
  }





  const toggleEstateMenu = () => openEstateMenu(!uiState.estateOpen);
  listen(btnBrand, 'click', toggleEstateMenu);
  listen(btnEstate, 'click', toggleEstateMenu);
  listen(estateRev, 'click', () => {
    if (estateRev.disabled || !store.model || store.isGalaxyMode()) return;
    const rev = estateRev.dataset.fullSha || store.model.headSha || '';
    const branch = estateRev.dataset.branch || store.model.defaultBranch || '';
    store.openSourceRevision({ rev, branch, fromPaneId: store.activePaneId });
  });
  if (btnConstellation) {
    btnConstellation.addEventListener('click', () => {
      closeAllPopovers(null);
      syncOverlayVisibility();
      enterCompanyConstellation({ openMatrix: hasFleetConstellationBacking() });
    });
  }
  if (btnRolePerspective) {
    btnRolePerspective.addEventListener('click', () => openRoleMenu(!uiState.roleMenuOpen));
  }
  btnSlice.addEventListener('click', () => openSliceMenu(!uiState.sliceOpen));
  if (btnIsolate) btnIsolate.addEventListener('click', () => openIsolateMenu(!uiState.isolateOpen));
  if (btnIsolateClear) {
    btnIsolateClear.addEventListener('click', (e) => {
      e.stopPropagation();
      store.clearConstellationFilter();
    });
  }
  btnInvestigations.addEventListener('click', () => openInvestigations(!uiState.investigationsOpen));
  btnTree.addEventListener('click', () => openTree(!uiState.treeOpen));
  if (btnHostMenu) {
    btnHostMenu.addEventListener('click', () => {
      if (adapter?.openSettingsOnAvatarClick === true) {
        const actions = visibleHostMenuActions();
        const directSettings = actions.find((a) => a.id === 'open_settings');
        if (directSettings && !directSettings.disabled && typeof directSettings.onSelect === 'function') {
          closeAllPopovers(null);
          syncOverlayVisibility();
          directSettings.onSelect();
          return;
        }
        openSettingsModal(true, 'account');
        return;
      }
      openHostMenu(!uiState.hostMenuOpen);
    });
  }
  if (btnShortcuts) btnShortcuts.addEventListener('click', () => openShortcuts(!uiState.shortcutsOpen));
  btnAmnion.addEventListener('click', () => openAmnion(!uiState.amnionOpen));

  if (stashedTrayWrap && btnStashedTray) {
    btnStashedTray.addEventListener('click', (ev) => {
      ev.stopPropagation();
      uiState.stashedTrayPinned = !uiState.stashedTrayPinned;
      uiState.stashedTrayOpen = uiState.stashedTrayPinned;
      renderStashedTray();
    });
    stashedTrayWrap.addEventListener('mouseenter', () => {
      if ((uiState.stashedIntents || []).length > 0) {
        uiState.stashedTrayOpen = true;
        renderStashedTray();
      }
    });
    stashedTrayWrap.addEventListener('mouseleave', () => {
      if (!uiState.stashedTrayPinned) {
        uiState.stashedTrayOpen = false;
        renderStashedTray();
      }
    });
  }

  if (amnionThreadBadge) {
    amnionThreadBadge.addEventListener('click', () => selectBufferedDiscussion(0));
  }

  let startHandsFreeVoice = null;
  let stopHandsFreeVoice = null;

  if (liveCallPill) {
    liveCallPill.addEventListener('click', () => {
      uiState.liveCallActive = false;
      syncActiveThreadBadge();
      if (typeof stopHandsFreeVoice === 'function') stopHandsFreeVoice();
    });
  }

  if (btnAmnionMic) {
    const setWhisper = (msg) => {
      if (!amnionVoiceWhisper) return;
      amnionVoiceWhisper.textContent = msg || '';
      amnionVoiceWhisper.classList.toggle('hidden', !msg);
    };
    const setMicActive = (active) => {
      btnAmnionMic.classList.toggle('is-active', Boolean(active));
      btnAmnionMic.setAttribute('aria-pressed', String(Boolean(active)));
      if (amnionMicLabel) amnionMicLabel.textContent = active ? (uiState.liveCallActive ? 'Live' : 'Listening') : 'Speak';
    };
    const describeSpeechError = (errCode) => {
      switch (String(errCode || '').toLowerCase()) {
        case 'not-allowed':
        case 'service-not-allowed':
          return 'Mic blocked: allow microphone & dictation access';
        case 'audio-capture':
          return 'No microphone detected';
        case 'network':
          return 'Browser speech service unavailable (press C to type)';
        case 'no-speech':
          return 'No speech detected';
        case 'aborted':
          return '';
        default:
          return 'Voice unavailable (press C to type)';
      }
    };
    const playAgentVoiceReply = async (answer, onComplete) => {
      const done = () => {
        setMicActive(false);
        if (typeof onComplete === 'function') onComplete();
      };
      if (typeof store.adapter?.synthesizeSpeechONNX === 'function') {
        try {
          const audioRes = await store.adapter.synthesizeSpeechONNX(answer);
          if (audioRes && audioRes.url && typeof win.Audio === 'function') {
            const audio = new win.Audio(audioRes.url);
            audio.onended = done;
            audio.onerror = done;
            await audio.play();
            return;
          }
        } catch {}
      }
      const synth = win.speechSynthesis;
      const Utterance = win.SpeechSynthesisUtterance;
      if (synth && Utterance) {
        try { synth.cancel?.(); } catch {}
        const u = new Utterance(answer);
        u.onend = done;
        u.onerror = done;
        try { synth.speak?.(u); } catch { done(); }
      } else {
        done();
      }
    };
    const runHandsFreePrompt = async (spokenText) => {
      const clean = String(spokenText || '').trim();
      if (!clean) {
        setWhisper('');
        setMicActive(false);
        return;
      }
      const threadTag = uiState.activeThreadIndex > 0 ? `#${uiState.activeThreadIndex} ` : '';
      setWhisper(`Ack ${threadTag}: ${clean.slice(0, 64)}`);
      try {
        const reply = await dispatchAmnionIntent(clean, uiState.liveCallActive ? 'live_call' : 'voice');
        const answer = [reply?.title, reply?.summary].filter(Boolean).join('. ') || 'Done.';
        setWhisper(answer.slice(0, 96));
        await playAgentVoiceReply(answer, () => {
          if (uiState.liveCallActive && typeof startHandsFreeVoice === 'function') {
            setTimeout(() => {
              if (uiState.liveCallActive && !listening) startHandsFreeVoice();
            }, 250);
          }
        });
      } catch {
        setWhisper('Amnion could not answer right now.');
        setMicActive(false);
      }
    };
    stopHandsFreeVoice = () => {
      stopVoice();
      setMicActive(false);
      setWhisper('');
    };
    startHandsFreeVoice = () => {
      const Recognition = win.SpeechRecognition || win.webkitSpeechRecognition;
      const nativeMic = surface === 'local_desktop' && win.webkit?.messageHandlers?.workspaceDictation;
      if (nativeMic) {
        const mic = {
          native: true,
          stop: () => nativeMic.postMessage('finish'),
          abort: () => nativeMic.postMessage('cancel'),
        };
        listening = mic;
        setMicActive(true);
        setWhisper(uiState.activeThreadIndex > 0 ? `Listening (#${uiState.activeThreadIndex})\u2026` : 'Listening\u2026');
        nativeMic.postMessage('start').then((words) => {
          if (mic !== listening) return;
          listening = null;
          setMicActive(false);
          runHandsFreePrompt(words);
        }).catch(() => {
          if (mic !== listening) return;
          listening = null;
          setMicActive(false);
          setWhisper('Voice unavailable');
        });
        return;
      }
      if (!Recognition) {
        setWhisper('Voice recognition unavailable in this browser (press C to type)');
        return;
      }
      const rec = new Recognition();
      rec.lang = (win.navigator && win.navigator.language) || 'en-US';
      rec.continuous = false;
      rec.interimResults = true;
      let gotFinal = false;
      let lastInterim = '';
      listening = rec;
      setMicActive(true);
      setWhisper(uiState.activeThreadIndex > 0 ? `Listening (#${uiState.activeThreadIndex})\u2026` : 'Listening\u2026');
      rec.onresult = (ev) => {
        if (listening !== rec) return;
        let finalText = '';
        let interimText = '';
        const results = ev?.results || [];
        for (let i = 0; i < results.length; i++) {
          const item = results[i];
          const text = item?.[0]?.transcript || '';
          if (item?.isFinal || (results.length === 1 && item?.isFinal === undefined)) {
            finalText += text;
          } else {
            interimText += text;
          }
        }
        if (interimText.trim()) {
          lastInterim = interimText.trim();
          setWhisper(lastInterim.slice(0, 72));
        }
        if (finalText.trim()) {
          gotFinal = true;
          listening = null;
          setMicActive(false);
          runHandsFreePrompt(finalText.trim());
        }
      };
      rec.onerror = (ev) => {
        if (listening !== rec) return;
        listening = null;
        setMicActive(false);
        setWhisper(describeSpeechError(ev?.error));
      };
      rec.onend = () => {
        if (listening === rec) {
          listening = null;
          setMicActive(false);
          if (!gotFinal && lastInterim) {
            const pending = lastInterim;
            lastInterim = '';
            runHandsFreePrompt(pending);
          } else if (!gotFinal) {
            setWhisper('');
          }
        }
      };
      try { rec.start(); } catch {
        listening = null;
        setMicActive(false);
        setWhisper('Voice unavailable (press C to type)');
      }
    };
    btnAmnionMic.addEventListener('click', () => {
      if (listening) {
        stopHandsFreeVoice();
        return;
      }
      startHandsFreeVoice();
    });
  }

  if (btnCameraPresets) {
    listen(btnCameraPresets, 'click', (ev) => {
      ev?.stopPropagation?.();
      openCameraPresets(!uiState.cameraPresetsOpen);
    });
  }

  if (btnViewLayers) {
    listen(btnViewLayers, 'click', (ev) => {
      ev?.stopPropagation?.();
      openViewLayers(!uiState.viewLayersOpen);
    });
  }

  if (btnViewGuide && popoverViewGuide) {
    const scheduleCloseGuide = () => {
      if (uiState.viewGuidePinned) return;
      if (viewGuideHoverTimer) clearTimeout(viewGuideHoverTimer);
      viewGuideHoverTimer = setTimeout(() => {
        openViewGuide(false);
      }, 220);
    };
    const cancelCloseGuide = () => {
      if (viewGuideHoverTimer) { clearTimeout(viewGuideHoverTimer); viewGuideHoverTimer = null; }
    };
    listen(btnViewGuide, 'pointerenter', (ev) => {
      if (ev.pointerType === 'touch') return;
      cancelCloseGuide();
      if (!uiState.viewGuideOpen) openViewGuide(true, { pinned: false });
    });
    listen(btnViewGuide, 'pointerleave', (ev) => {
      if (ev.pointerType === 'touch') return;
      scheduleCloseGuide();
    });
    listen(popoverViewGuide, 'pointerenter', () => cancelCloseGuide());
    listen(popoverViewGuide, 'pointerleave', (ev) => {
      if (ev.pointerType === 'touch') return;
      scheduleCloseGuide();
    });
    listen(btnViewGuide, 'click', (ev) => {
      ev?.stopPropagation?.();
      if (uiState.viewGuideOpen && uiState.viewGuidePinned) {
        openViewGuide(false);
      } else {
        openViewGuide(true, { pinned: true });
      }
    });
  }

  if (popoverLensExplorer) {
    listen(popoverLensExplorer, 'pointerenter', () => cancelLensHoverClose());
    listen(popoverLensExplorer, 'pointerleave', (ev) => {
      if (ev?.pointerType === 'touch') return;
      scheduleLensHoverClose();
    });
  }

  function wireHoverPopover(triggerEl, popoverEl, isOpenFn, openFn, closeFn) {
    if (!triggerEl || !popoverEl) return;
    let hoverTimer = null;
    let openedByHover = false;
    const cancel = () => { if (hoverTimer) { clearTimeout(hoverTimer); hoverTimer = null; } };
    const scheduleClose = () => {
      if (!openedByHover) return;
      cancel();
      hoverTimer = setTimeout(() => {
        if (openedByHover && isOpenFn()) {
          openedByHover = false;
          closeFn();
        }
      }, 240);
    };
    listen(triggerEl, 'pointerenter', (ev) => {
      if (ev?.pointerType === 'touch') return;
      cancel();
      if (!isOpenFn()) {
        openedByHover = true;
        openFn();
      }
    });
    listen(triggerEl, 'pointerleave', (ev) => {
      if (ev?.pointerType === 'touch') return;
      scheduleClose();
    });
    listen(triggerEl, 'click', () => {
      cancel();
      openedByHover = false;
    });
    listen(popoverEl, 'pointerenter', () => cancel());
    listen(popoverEl, 'pointerleave', (ev) => {
      if (ev?.pointerType === 'touch') return;
      scheduleClose();
    });
  }

  wireHoverPopover(btnEstate, popoverEstate, () => uiState.estateOpen, () => openEstateMenu(true), () => openEstateMenu(false));
  wireHoverPopover(btnViewLayers, popoverViewLayers, () => uiState.viewLayersOpen, () => openViewLayers(true), () => openViewLayers(false));
  wireHoverPopover(btnCameraPresets, popoverCameraPresets, () => uiState.cameraPresetsOpen, () => openCameraPresets(true), () => openCameraPresets(false));
  if (btnStashedTray && popoverStashedTray) {
    wireHoverPopover(btnStashedTray, popoverStashedTray, () => uiState.stashedTrayOpen, () => {
      closeAllPopovers('stashedTray');
      uiState.stashedTrayOpen = true;
      renderStashedTray();
      syncOverlayVisibility();
    }, () => {
      uiState.stashedTrayOpen = false;
      syncOverlayVisibility();
    });
  }
  if (btnHostMenu && popoverHostMenu && adapter?.openSettingsOnAvatarClick !== true) {
    wireHoverPopover(btnHostMenu, popoverHostMenu, () => uiState.hostMenuOpen, () => openHostMenu(true), () => openHostMenu(false));
  }


  listen(stageGrid, 'pointerdown', () => {
    if (
      uiState.estateOpen ||
      uiState.sliceOpen ||
      uiState.isolateOpen ||
      uiState.investigationsOpen ||
      uiState.hostMenuOpen ||
      uiState.settingsOpen ||
      uiState.treeOpen ||
      uiState.extensionsOpen ||
      uiState.roleMenuOpen ||
      uiState.intentPlaneOpen ||
      uiState.prWorkbenchOpen ||
      uiState.securityLensOpen ||
      uiState.inquisitionCockpitOpen ||
      uiState.steeringCockpitOpen ||
      uiState.identityCockpitOpen ||
      uiState.warRoomOpen ||
      uiState.scorecardsOpen ||
      uiState.marketplaceOpen ||
      uiState.sandboxOpen ||
      uiState.diligenceOpen ||
      uiState.formalOpen ||
      uiState.controlPlaneOpen ||
      uiState.companyMatrixOpen ||
      uiState.cockpitsMenuOpen ||
      uiState.viewGuideOpen ||
      uiState.viewLayersOpen ||
      uiState.cameraPresetsOpen ||
      uiState.lensExplorerOpen
    ) {
      closeAllPopovers(null);
      syncOverlayVisibility();
      for (const entry of mountedPanes.values()) {
        const p = store.getPane(entry.paneEl?.dataset?.paneId);
        if (p) renderPaneLensBar(entry.lensBarEl, p, entry.controller);
      }
    }
  });

  btnCompare.addEventListener('click', () => store.splitCompare());
  btnAddPane.addEventListener('click', () => addThirdPane());
  btnReintegrate.addEventListener('click', () => store.reintegrate('mesh'));

  amnionBackdrop.addEventListener('click', (e) => {
    if (e.target === amnionBackdrop) openAmnion(false);
  });
  spotlightBackdrop.addEventListener('click', (e) => {
    if (e.target === spotlightBackdrop) openSpotlight(false);
  });
  shortcutsBackdrop.addEventListener('click', (e) => {
    if (e.target === shortcutsBackdrop) openShortcuts(false);
  });
  if (settingsBackdrop) {
    settingsBackdrop.addEventListener('click', (e) => {
      if (e.target === settingsBackdrop) openSettingsModal(false);
    });
  }

  function hasOpenHostModal() {
    const dialogs = doc.querySelectorAll?.('[role="dialog"]:not([hidden]), [popover]:popover-open');
    if (!dialogs) return false;
    for (const d of dialogs) {
      if (appRoot.contains(d)) continue;

      if (d.closest?.('[hidden]') || d.classList?.contains('hidden')) continue;
      if (d.hasAttribute?.('popover') && typeof d.matches === 'function' && !d.matches(':popover-open')) continue;
      if (typeof win.getComputedStyle === 'function') {
        const cs = win.getComputedStyle(d);
        if (cs && (cs.display === 'none' || cs.visibility === 'hidden')) continue;
      }
      return true;
    }
    return false;
  }

  // Hold a direction to fly. A tap still gets one step between animation frames.
  const flightKeys = new Set();
  let flightPane = null;
  const flightMap = new Map([
    ['w', 'up'], ['s', 'down'], ['a', 'left'], ['d', 'right'],
    ['q', 'ccw'], ['e', 'cw'], ['arrowleft', 'ccw'], ['arrowright', 'cw'],
    ['arrowup', 'in'], ['arrowdown', 'out'], ['+', 'in'], ['=', 'in'], ['-', 'out'],
  ]);
  function stopFlight() {
    flightKeys.clear();
    flightPane = null;
  }
  function canvasActive() {
    const active = doc.activeElement;
    return appRoot.isConnected && !appRoot.closest?.('[hidden]') && !doc.hidden &&
      !uiState.amnionOpen && !uiState.shortcutsOpen && !uiState.spotlightOpen &&
      !uiState.hostMenuOpen && !uiState.settingsOpen && !uiState.estateOpen && !uiState.treeOpen &&
      (!active || active === doc.body || active === appRoot ||
       (appRoot.contains?.(active) && !active.isContentEditable &&
        (active.tagName === 'CANVAS' || active.closest?.('.pill-bottom-center'))));
  }
  function flightInput(paneId) {
    if (!flightPane || flightPane !== paneId) return null;
    if (paneId !== store.activePaneId || !canvasActive()) {
      stopFlight();
      return null;
    }
    return flightKeys;
  }
  listen(win, 'blur', stopFlight);
  listen(doc, 'visibilitychange', stopFlight);
  listen(win, 'pointerdown', stopFlight);
  listen(doc, 'focusin', () => { if (!canvasActive()) stopFlight(); });
  listen(win, 'keyup', (e) => {
    const key = e.key.toLowerCase();
    flightKeys.delete(flightMap.get(key) || key);
    if (flightKeys.size === 0) stopFlight();
  });
  function commandAmnion(event) {
    if (!canvasActive() || hasOpenHostModal() || win.getSelection?.()?.isCollapsed === false) return;
    event.preventDefault();
    stopFlight();
    if (!event.repeat) openAmnion(true);
  }
  listen(win, 'darkmatter:amnion', commandAmnion);

  listen(win, 'keydown', (e) => {
    if (!appRoot.isConnected || appRoot.closest?.('[hidden]') || hasOpenHostModal()) return;
    const tag = (doc.activeElement?.tagName || '').toLowerCase();
    const inInput = tag === 'input' || tag === 'textarea' || tag === 'select' || doc.activeElement?.isContentEditable;
    if (e.defaultPrevented || e.isComposing) return;
    const wsMode = workstationCommands.getState().mode;
    const isHostEscape = e.key === 'Escape' && e.shiftKey && (e.ctrlKey || e.metaKey || e.altKey);
    const isWorkstationModChord = (e.metaKey || e.ctrlKey) && (e.shiftKey || e.key === '\\');
    if (
      wsMode === COMMAND_MODES.TERMINAL ||
      wsMode === COMMAND_MODES.BROWSER ||
      wsMode === COMMAND_MODES.HINTS ||
      isHostEscape ||
      isWorkstationModChord
    ) {
      const wsEarly = workstationCommands.handleKeyDown(e, { activeElement: doc.activeElement });
      if (wsEarly?.handled) {
        if (wsEarly.action === 'host_escape_to_normal') {
          const active = doc.activeElement;
          if (active && (active.closest?.('#dm-terminal-dock') || active.closest?.('#dm-browser-dock'))) {
            try { active.blur(); } catch {}
          }
        }
        return;
      }
      if (wsMode === COMMAND_MODES.TERMINAL || wsMode === COMMAND_MODES.BROWSER) {
        // Strict focus arbitration (#119): never steal literal keys (including Esc/backtick/j/k) from live terminal or browser
        return;
      }
    }
    const key = e.key.toLowerCase();
    if (e.metaKey && !e.shiftKey && !e.altKey && !e.ctrlKey && key === 'a') {
      if (!inInput) commandAmnion(e);
      return;
    }
    if (e.metaKey || e.ctrlKey || e.altKey || key === 'escape' || key === 'r') stopFlight();
    if (!inInput && !e.metaKey && !e.ctrlKey && !e.altKey && canvasActive()) {
      const camera = mountedPanes.get(store.activePaneId)?.controller;
      if (!e.shiftKey && camera?.browseTarget && !doc.activeElement?.closest?.('button, a, [role="button"]') &&
          (key === '[' || key === ']' || key === 'enter')) {
        e.preventDefault();
        stopFlight();
        if (key === 'enter') {
          if (!e.repeat) camera.activateTarget();
        } else camera.browseTarget(key === ']' ? 1 : -1);
        return;
      }
      if (e.shiftKey && key === 'r' && camera?.returnFromFlight) {
        e.preventDefault();
        stopFlight();
        camera.returnFromFlight();
        return;
      }
      if (key === 'shift' || key === 'z') flightKeys.add(key);
      if (flightMap.has(key) && camera?.flyCamera) {
        e.preventDefault();
        if (e.repeat) return;
        flightPane = store.activePaneId;
        if (e.shiftKey && key !== '+') flightKeys.add('shift');
        flightKeys.add(flightMap.get(key));
        camera.flyCamera(flightKeys, 1 / 40);
        return;
      }
    }

    if (e.altKey && (e.code === 'Space' || e.key === ' ') && btnAmnionMic) {
      e.preventDefault();
      btnAmnionMic.click();
      return;
    }

    // Cmd/Ctrl+Space: cycle linearly through buffered discussions (#1 -> #2 -> ... -> default)
    if ((e.metaKey || e.ctrlKey) && !e.altKey && !e.shiftKey && (e.code === 'Space' || e.key === ' ')) {
      if (cycleBufferedDiscussion()) {
        e.preventDefault();
        return;
      }
    }

    // Cmd/Ctrl+1..9: Tiling-WM buffered discussion switcher (zero 3D canvas disruption; lights up #N badge on mic pill)
    if ((e.metaKey || e.ctrlKey) && !e.altKey && !e.shiftKey && /^[0-9]$/.test(String(e.key || ''))) {
      const slotNum = Number(e.key);
      if (slotNum === 0) {
        e.preventDefault();
        selectBufferedDiscussion(0);
        return;
      }
      if (selectBufferedDiscussion(slotNum)) {
        e.preventDefault();
        return;
      }
    }

    // Cmd/Ctrl+V outside text inputs: toggle Live Call mode (ONNX TTS playback + continuous voice)
    if ((e.metaKey || e.ctrlKey) && !e.altKey && !e.shiftKey && String(e.key || '').toLowerCase() === 'v') {
      e.preventDefault();
      uiState.liveCallActive = !uiState.liveCallActive;
      syncActiveThreadBadge();
      if (uiState.liveCallActive) {
        if (!listening && typeof startHandsFreeVoice === 'function') startHandsFreeVoice();
      } else if (typeof stopHandsFreeVoice === 'function') {
        stopHandsFreeVoice();
      }
      return;
    }

    // Cmd/Ctrl+C outside text inputs (when nothing is selected, preserving normal Copy): open full expanded Amnion
    if ((e.metaKey || e.ctrlKey) && !e.altKey && !e.shiftKey && String(e.key || '').toLowerCase() === 'c') {
      const selText = typeof win.getSelection === 'function' ? String(win.getSelection()?.toString?.() || '').trim() : '';
      if (!selText) {
        e.preventDefault();
        openAmnion(true, null, { compact: false });
        return;
      }
    }

    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
      e.preventDefault();
      openAmnion(!uiState.amnionOpen);
      return;
    }

    if (e.key === 'Escape') {
      if (wsCommandPaletteOpen) {
        e.preventDefault?.();
        openCommandPalette(false);
        return;
      }
      if (workstationCommands.getState().mode === COMMAND_MODES.HINTS) {
        e.preventDefault?.();
        closeTargetHints({ restoreFocus: true });
        return;
      }
      if (actionGuidanceOpen) {
        e.preventDefault?.();
        closeActionGuidancePopover({ restoreFocus: true });
        return;
      }
      if (listening || speaking) {
        amnionHorizon.querySelector('.dm-voice')?.dispatchEvent(new Event('darkmatter:stop-voice'));
        return;
      }
      if (uiState.settingsOpen) {
        openSettingsModal(false);
        return;
      }
      if (uiState.hostMenuOpen) {
        openHostMenu(false);
        return;
      }
      if (uiState.treeOpen) {
        openTree(false);
      } else if (uiState.extensionsOpen) {
        openExtensionsDrawer(false);
      } else if (uiState.intentPlaneOpen) {
        openIntentPlane(false);
      } else if (uiState.prWorkbenchOpen) {
        openPRWorkbench(false);
      } else if (uiState.securityLensOpen) {
        openSecurityLens(false);
      } else if (uiState.inquisitionCockpitOpen) {
        openInquisitionCockpit(false);
      } else if (uiState.steeringCockpitOpen) {
        openSteeringCockpit(false);
      } else if (uiState.identityCockpitOpen) {
        openIdentityCockpit(false);
      } else if (uiState.warRoomOpen) {
        openWarRoom(false);
      } else if (uiState.scorecardsOpen) {
        openScorecards(false);
      } else if (uiState.marketplaceOpen) {
        openMarketplace(false);
      } else if (uiState.sandboxOpen) {
        openSandbox(false);
      } else if (uiState.diligenceOpen) {
        openDiligence(false);
      } else if (uiState.formalOpen) {
        openFormal(false);
      } else if (uiState.controlPlaneOpen) {
        openControlPlane(false);
      } else if (uiState.companyMatrixOpen) {
        openCompanyMatrix(false);
      } else if (uiState.cockpitsMenuOpen) {
        openCockpitsMenu(false);
      } else if (uiState.roleMenuOpen) {
        openRoleMenu(false);
      } else if (
        uiState.amnionOpen ||
        uiState.spotlightOpen ||
        uiState.shortcutsOpen ||
        uiState.estateOpen ||
        uiState.sliceOpen ||
        uiState.isolateOpen ||
        uiState.investigationsOpen ||
        uiState.hostMenuOpen ||
        uiState.viewGuideOpen ||
        uiState.viewLayersOpen ||
        uiState.cameraPresetsOpen ||
        uiState.lensExplorerOpen
      ) {
        closeAllPopovers(null);
        syncOverlayVisibility();
        for (const entry of mountedPanes.values()) {
          const p = store.getPane(entry.paneEl?.dataset?.paneId);
          if (p) renderPaneLensBar(entry.lensBarEl, p, entry.controller);
        }
      } else if (mountedPanes.get(store.activePaneId)?.controller?.clearTarget?.()) {
        return;
      } else if (mountedPanes.get(store.activePaneId)?.controller?.returnFromComponentFocus?.()) {
        const restoreFocus = doc.activeElement?.classList.contains('camera-focus-action');
        renderInspector();
        if (restoreFocus) {
          const target = inspectorPanel.querySelector('.camera-focus-action') || inspectorPanel.querySelector('.pop-close');
          target?.focus({ preventScroll: true });
        }
      } else if (store.selectedRecord) {
        store.selectRecord(null);
      }
      return;
    }

    if (inInput) return;
    if (e.metaKey || e.ctrlKey || e.altKey) return;

    if (e.key === '/') {
      e.preventDefault();
      openSpotlight(!uiState.spotlightOpen);
      return;
    }

    if ((e.key === 'f' || e.key === 'F') && store.scaleMode === 'galaxy') {
      e.preventDefault();
      openIsolateMenu(!uiState.isolateOpen);
      return;
    }

    if (e.key === '?') {
      e.preventDefault();
      openShortcuts(!uiState.shortcutsOpen);
      return;
    }

    if ((e.key === 'v' || e.key === 'V') && !e.metaKey && !e.ctrlKey && !e.altKey) {
      e.preventDefault();
      if (e.shiftKey) {
        openViewLayers(!uiState.viewLayersOpen);
        return;
      }
      if (e.repeat) return;
      if (uiState.voiceKeyMode === 'hold') {
        if (!listening && typeof startHandsFreeVoice === 'function') startHandsFreeVoice();
      } else if (btnAmnionMic) {
        btnAmnionMic.click();
      }
      return;
    }

    if (e.key === 'l' || e.key === 'L') {
      const activeKey = store.getActiveViewKey?.() || 'mesh';
      if (activeKey !== 'source') {
        e.preventDefault();
        store.cycleLabelMode?.(activeKey);
      }
      return;
    }

    if (e.shiftKey) {
      const shiftDigitMap = { Digit1: 0, Digit2: 1, Digit3: 2, Digit4: 3, Digit5: 4, '!': 0, '@': 1, '#': 2, '$': 3, '%': 4, '1': 0, '2': 1, '3': 2, '4': 3, '5': 4 };
      const camIdx = shiftDigitMap[e.code] ?? shiftDigitMap[e.key];
      if (Number.isInteger(camIdx)) {
        e.preventDefault();
        applyActiveCameraPreset(camIdx);
        return;
      }
    }

    if (e.key === 'i' || e.key === 'I') {
      e.preventDefault();
      openViewGuide(!uiState.viewGuideOpen, { pinned: !uiState.viewGuideOpen });
      return;
    }

    if (e.key === 'r' || e.key === 'R') {
      e.preventDefault();
      mountedPanes.get(store.activePaneId)?.controller?.resetCamera?.();
      return;
    }

    if (e.key === 't' || e.key === 'T') {
      store.toggleTheme();
      return;
    }

    const wsKeyResult = workstationCommands.handleKeyDown(e, { activeElement: doc.activeElement });
    if (wsKeyResult?.handled) {
      return;
    }

    if (e.key === 'o' || e.key === 'O') {
      if (store.scaleMode !== 'galaxy') {
        e.preventDefault();
        openTree(!uiState.treeOpen);
      }
      return;
    }

    if ((e.key === 'c' || e.key === 'C') && !e.metaKey && !e.ctrlKey && !e.altKey && !e.shiftKey) {
      e.preventDefault();
      if (uiState.amnionOpen && uiState.amnionCompact) {
        openAmnion(false);
      } else {
        openAmnion(true, null, { compact: true });
      }
      return;
    }

    const num = Number(e.key);
    if (num >= 1 && num <= REPRESENTATIONS.length && store.scaleMode !== 'galaxy') {
      store.setPaneRepresentation(store.activePaneId, REPRESENTATIONS[num - 1].id);
    }
  });

  listen(win, 'keyup', (e) => {
    if ((e.key === 'v' || e.key === 'V') && uiState.voiceKeyMode === 'hold' && listening && typeof listening.stop === 'function') {
      try { listening.stop(); } catch {}
    }
  });





  store.subscribe((snap, meta) => {
    if (meta.type === 'theme_changed') {
      appRoot.dataset.theme = snap.theme;
      syncAccountSurfaces();
      if (typeof onThemeChange === 'function') {
        try { onThemeChange(snap.theme); } catch (_) {}
      }
    }

    loadingVeil.classList.toggle('hidden', !snap.loading);
    renderLocalTeamSharingBanner();
    if (snap.loading) {
      const targetKey = String(meta?.repoKey || snap.loadingRepoKey || snap.repoKey || '').trim();
      const constellationRepos = typeof store.getConstellationRepos === 'function' ? store.getConstellationRepos() : [];
      const estateRepos = Array.isArray(store.estate) ? store.estate : [];
      const matchRepo = (list) => list.find((r) => r && (
        r.repo_key === targetKey ||
        r.id === targetKey ||
        r.repo_id === targetKey ||
        r.project_id === targetKey ||
        r.repository === targetKey ||
        r.github_slug === targetKey
      ));
      const matched = matchRepo(constellationRepos) || matchRepo(estateRepos);
      const repoName = matched?.repository || matched?.github_slug || matched?.label || matched?.name || targetKey || 'repository';
      loadingText.textContent = `Loading ${repoName}\u2026`;
    }

    if (meta.type === 'hover') {

      for (const entry of mountedPanes.values()) {
        if (typeof entry.controller?.updateHover === 'function') {
          entry.controller.updateHover();
        } else {
          entry.controller?.update?.();
        }
      }
      return;
    }

    if (meta.type === 'view_update') {
      renderViewGuide();
      return;
    }

    if (meta.type === 'view_filters_changed') {
      renderViewLayers();
      renderViewGuide();
      if (uiState.lensExplorerOpen) renderLensExplorer();
      for (const entry of mountedPanes.values()) {
        if (!SPATIAL_REPR_SET.has(entry.representation)) {
          entry.controller?.update?.();
        }
      }
      return;
    }

    if (meta.type === 'sdlc_overlays_changed' || meta.type === 'sdlc_refreshed' || meta.type === 'sdlc_refresh_failed') {
      for (const pane of store.panes) {
        const entry = mountedPanes.get(pane.paneId);
        if (entry) renderPaneLensBar(entry.lensBarEl, pane, entry.controller);
      }
      renderViewGuide();
      renderInspector();
      if (uiState.extensionsOpen) renderExtensionsDrawer();
      renderDay0IlluminationPanel();
      return;
    }

    if (meta.type === 'illumination_changed') {
      for (const pane of store.panes) {
        const entry = mountedPanes.get(pane.paneId);
        if (entry) renderPaneLensBar(entry.lensBarEl, pane, entry.controller);
      }
      renderDay0IlluminationPanel();
      return;
    }

    if (meta.type === 'role_perspective_changed' || meta.type === 'perspective_permalink_applied') {
      renderChromePills();
      syncStagePanes(meta);
      for (const pane of store.panes) {
        const entry = mountedPanes.get(pane.paneId);
        if (entry) renderPaneLensBar(entry.lensBarEl, pane, entry.controller);
      }
      renderCompanyConstellationPanel();
      renderViewGuide();
      renderInspector();
      if (uiState.roleMenuOpen) renderRolePerspectivePopover();
      syncOverlayVisibility();
      return;
    }

    if (meta.type === 'pr_workbench_loaded') {
      if (uiState.prWorkbenchOpen) renderPRWorkbenchDrawer();
      return;
    }

    if (meta.type === 'security_lens_loaded') {
      if (uiState.securityLensOpen) renderSecurityLensDrawer();
      return;
    }

    if (meta.type === 'inquisition_cockpit_loaded') {
      if (uiState.inquisitionCockpitOpen) renderInquisitionCockpitDrawer();
      return;
    }

    if (meta.type === 'steering_overview_loaded') {
      if (uiState.steeringCockpitOpen) renderSteeringCockpitDrawer();
      return;
    }

    if (meta.type === 'identity_cockpit_loaded') {
      if (uiState.identityCockpitOpen) renderIdentityCockpitDrawer();
      return;
    }

    if (meta.type === 'warroom_sessions_loaded' || meta.type === 'warroom_session_loaded') {
      if (uiState.warRoomOpen) renderWarRoomDrawer();
      return;
    }

    if (meta.type === 'scorecards_loaded' || meta.type === 'scorecards_briefing_loaded') {
      if (uiState.scorecardsOpen) renderScorecardsDrawer();
      return;
    }

    if (meta.type === 'marketplace_catalog_loaded' || meta.type === 'marketplace_wizard_loaded') {
      if (uiState.marketplaceOpen) renderMarketplaceDrawer();
      return;
    }

    if (meta.type === 'sandbox_overview_loaded' || meta.type === 'sandbox_report_loaded') {
      if (uiState.sandboxOpen) renderSandboxDrawer();
      return;
    }

    if (meta.type === 'diligence_room_loaded' || meta.type === 'diligence_airgap_loaded' || meta.type === 'diligence_partner_loaded') {
      if (uiState.diligenceOpen) renderDiligenceDrawer();
      return;
    }

    if (meta.type === 'formal_strata_loaded' || meta.type === 'formal_pq_graph_loaded' || meta.type === 'formal_outcomes_loaded') {
      if (uiState.formalOpen) renderFormalDrawer();
      return;
    }

    if (
      meta.type === 'control_plane_manifest_loaded' ||
      meta.type === 'control_plane_domain_loaded' ||
      meta.type === 'control_plane_agent_config_loaded' ||
      meta.type === 'control_plane_mutation_applied'
    ) {
      if (uiState.controlPlaneOpen) renderControlPlaneDrawer();
      return;
    }

    if (meta.type === 'fleet_constellation_loaded' || meta.type === 'fleet_overlay_changed' || meta.type === 'fleet_group_changed') {
      renderChromePills();
      renderCompanyConstellationPanel();
      return;
    }

    if (meta.type === 'repo_loaded') {
      uiState.loadError = '';
      renderLoadErrorOverlay();
    }
    renderChromePills();
    renderTelemetryPulse();
    renderCapabilityBanner();
    syncStagePanes(meta);
    if (meta.type === 'repo_loaded') {
      uiState.amnionCitationVisit = null;
      uiState.treeQuery = '';
      uiState.treePages.clear();
      for (const pane of store.panes) {
        mountedPanes.get(pane.paneId)?.controller?.restoreCameraPose?.(pane.camera);
      }
    }
    renderInspector();
    renderViewGuide();
    renderViewLayers();
    renderCameraPresets();
    if (uiState.lensExplorerOpen) {
      const specPane = store.getPane(uiState.lensExplorerSpec?.paneId);
      const specRepr = uiState.lensExplorerSpec?.key?.split('_')[0];
      const curRepr = store.scaleMode === 'galaxy' ? 'galaxy' : (specPane?.representation === 'governance' ? 'custody' : specPane?.representation);
      if (specRepr && curRepr && specRepr !== curRepr) {
        uiState.lensExplorerOpen = false;
        uiState.lensExplorerSpec = null;
        syncOverlayVisibility();
      } else {
        renderLensExplorer();
      }
    }
    renderDay0IlluminationPanel();

    if (uiState.estateOpen) renderEstatePopover();
    if (uiState.sliceOpen) renderSlicePopover();
    if (uiState.isolateOpen) renderIsolatePopover();
    if (uiState.investigationsOpen) renderInvestigationsPopover();
    if (uiState.treeOpen) renderTreeDrawer();
    if (uiState.extensionsOpen) renderExtensionsDrawer();
    if (uiState.securityLensOpen) renderSecurityLensDrawer();
    if (uiState.inquisitionCockpitOpen) renderInquisitionCockpitDrawer();
    if (uiState.steeringCockpitOpen) renderSteeringCockpitDrawer();
    if (uiState.identityCockpitOpen) renderIdentityCockpitDrawer();
    if (uiState.warRoomOpen) renderWarRoomDrawer();
    if (uiState.scorecardsOpen) renderScorecardsDrawer();
    if (uiState.marketplaceOpen) renderMarketplaceDrawer();
    if (uiState.sandboxOpen) renderSandboxDrawer();
    if (uiState.diligenceOpen) renderDiligenceDrawer();
    if (uiState.formalOpen) renderFormalDrawer();
    if (uiState.controlPlaneOpen) renderControlPlaneDrawer();
    if (uiState.amnionOpen && meta.type !== 'amnion_reply') renderAmnionHorizon();
  });





  const wsTabstripEl = appRoot.querySelector('#dm-workstation-tabstrip');
  const wsTerminalDockEl = appRoot.querySelector('#dm-terminal-dock');
  const wsBrowserDockEl = appRoot.querySelector('#dm-browser-dock');
  const wsModePillEl = appRoot.querySelector('#dm-workstation-mode-pill');
  const wsHintsLayerEl = appRoot.querySelector('#dm-target-hints-layer');
  const wsPaletteBackdropEl = appRoot.querySelector('#dm-command-palette-backdrop');
  const wsPaletteCardEl = appRoot.querySelector('#dm-command-palette-card');
  let wsCommandPaletteOpen = false;
  let wsPaletteReturnFocus = null;
  let wsBrowserOpen = false;

  const terminalSurface = createTerminalSurfaceController({
    onOpenHyperlink: (safeUrl) => {
      if (win && typeof win.open === 'function') {
        win.open(safeUrl, '_blank', 'noopener,noreferrer');
      }
    },
    onStateChange: () => renderWorkstationTerminalDock(),
  });
  const isolatedBrowser = createIsolatedBrowserController({
    nativeBridge: win?.webkit?.messageHandlers?.isolatedBrowser || null,
    darkmatterLoopbackPort: win?.location?.port ? Number(win.location.port) : null,
    onOpenExternal: (url) => {
      if (win && typeof win.open === 'function') {
        win.open(url, '_blank', 'noopener,noreferrer');
      }
    },
    onStateChange: () => renderWorkstationBrowserDock(),
  });

  const workstationPerf = createWorkstationPerfMonitor();
  const workstationShell = createComposableWorkspaceController({
    initialScope: {
      localUserKey: typeof win?.darkmatterDesktopBuild === 'string' ? 'desktop-local' : '',
      accountKey: '',
      canonicalRepoId: initialRepo || store.repoKey || '',
      isNativeHost: Boolean(win?.webkit?.messageHandlers || typeof win?.darkmatterDesktopBuild === 'string'),
      isTemporaryView: Boolean(adapter?.transientRepository),
      isHostedGuest: Boolean(adapter?.capabilities?.hosted && !adapter?.capabilities?.authenticated),
    },
    onSurfaceSuspend: (pane) => {
      if (pane?.surfaceKind === 'terminal') return;
      mountedPanes.get(pane?.paneId)?.controller?.setSuspended?.(true);
    },
    onSurfaceMount: (pane, opts) => {
      if (opts?.resumed) {
        mountedPanes.get(pane?.paneId)?.controller?.setSuspended?.(false);
      }
    },
  });

  function applyWorkspaceVisibilitySuspension(hidden) {
    const nextHidden = Boolean(hidden);
    if (workspaceVisibilitySuspended === nextHidden) return;
    workspaceVisibilitySuspended = nextHidden;
    if (nextHidden) {
      visibilitySuspendCount += 1;
      stopFlight();
      suspendSpacetimePlaybackForVisibility();
      for (const entry of mountedPanes.values()) {
        entry.controller?.setSuspended?.(true);
      }
      if (wsBrowserOpen) {
        isolatedBrowser.setVisible(false);
      }
      // Trim non-active derived caches while preserving active workspace state
      // and NEVER terminating live user terminal sessions (#124).
      store.reclaimDerivedCaches({ preserveActive: true });
      return;
    }
    visibilityResumeCount += 1;
    for (const entry of mountedPanes.values()) {
      entry.controller?.setSuspended?.(false);
      entry.controller?.update?.();
    }
    if (wsBrowserOpen) {
      isolatedBrowser.setVisible(true);
    }
    resumeSpacetimePlaybackAfterVisibility();
  }

  listen(doc, 'visibilitychange', () => {
    applyWorkspaceVisibilitySuspension(Boolean((doc && doc.hidden === true) || appRoot.hidden === true));
  });

  function renderWorkstationTabstrip() {
    if (!wsTabstripEl) return;
    const st = workstationShell.getState();
    const showStrip = st.tabs.length > 1 || st.activeTab.panes.length > 1 || st.focusMode || st.terminalDockOpen;
    wsTabstripEl.classList.toggle('hidden', !showStrip);
    while (wsTabstripEl.firstChild) wsTabstripEl.removeChild(wsTabstripEl.firstChild);
    if (!showStrip) return;
    for (const tab of st.tabs) {
      const btn = el('button', `dm-ws-tab-btn${tab.tabId === st.activeTabId ? ' is-active' : ''}`, tab.title);
      btn.type = 'button';
      btn.setAttribute('role', 'tab');
      btn.setAttribute('aria-selected', tab.tabId === st.activeTabId ? 'true' : 'false');
      btn.dataset.wsTabId = tab.tabId;
      btn.addEventListener('click', () => workstationShell.activateTab(tab.tabId));
      wsTabstripEl.appendChild(btn);
    }
    const splitBadge = el('span', 'dm-ws-layout-badge mono', st.focusMode ? 'focus' : st.activeTab.layoutMode);
    wsTabstripEl.appendChild(splitBadge);
  }

  function renderWorkstationTerminalDock() {
    if (!wsTerminalDockEl) return;
    const st = workstationShell.getState();
    const ts = terminalSurface.getState();
    wsTerminalDockEl.classList.toggle('hidden', !st.terminalDockOpen);
    wsTerminalDockEl.dataset.repoKey = store.repoKey || st.scope.canonicalRepoId || '';
    if (!st.terminalDockOpen) return;
    const rawRepoLabel = String(store.model?.repo_name || store.model?.name || store.model?.repository || store.repoKey || 'No active repository');
    const repoLabel = rawRepoLabel.startsWith('checkout-') && rawRepoLabel.length > 24
      ? `${rawRepoLabel.slice(0, 17)}…`
      : rawRepoLabel;
    const authorityText = ts.session?.authority_profile === 'managed_agent_execution'
      ? 'Managed Agent'
      : 'Local Human Shell · No Governed Proof';
    if (!wsTerminalDockEl.firstChild) {
      const hdr = el('div', 'dm-ws-terminal-header');
      const titleEl = el('span', 'dm-ws-terminal-title mono', `Terminal · ${repoLabel}`);
      titleEl.title = rawRepoLabel;
      hdr.appendChild(titleEl);
      hdr.appendChild(el('span', 'dm-ki-badge dm-ws-term-authority', authorityText));
      const actions = el('div', 'dm-ws-terminal-actions');
      const termBtn = el('button', 'dm-ws-terminal-close', 'Terminate');
      termBtn.type = 'button';
      termBtn.addEventListener('click', () => { void terminalSurface.terminateSession(); });
      const closeBtn = el('button', 'dm-ws-terminal-close', 'Hide (Ctrl+Shift+Esc)');
      closeBtn.type = 'button';
      closeBtn.addEventListener('click', () => toggleTerminalSurface(false));
      actions.appendChild(termBtn);
      actions.appendChild(closeBtn);
      hdr.appendChild(actions);
      wsTerminalDockEl.appendChild(hdr);
      const body = el('div', 'dm-ws-terminal-body');
      body.setAttribute('data-terminal-slot', 'true');
      wsTerminalDockEl.appendChild(body);
    } else {
      const title = wsTerminalDockEl.querySelector('.dm-ws-terminal-title');
      if (title) {
        title.textContent = `Terminal · ${repoLabel}${ts.session?.state ? ` (${ts.session.state})` : ''}`;
        title.title = rawRepoLabel;
      }
      const auth = wsTerminalDockEl.querySelector('.dm-ws-term-authority');
      if (auth) auth.textContent = authorityText;
    }

    const existingGuard = wsTerminalDockEl.querySelector('[data-terminal-paste-guard="true"]');
    if (ts.pendingPaste) {
      const guard = existingGuard || el('div', 'dm-ws-terminal-paste-guard');
      guard.setAttribute('data-terminal-paste-guard', 'true');
      guard.setAttribute('role', 'alert');
      while (guard.firstChild) guard.removeChild(guard.firstChild);
      const summary = el(
        'span',
        'dm-ws-terminal-paste-msg',
        `Confirm paste (${ts.pendingPaste.lineCount} lines, ${ts.pendingPaste.byteLength} bytes${ts.pendingPaste.breakoutAttemptsStripped > 0 ? `, ${ts.pendingPaste.breakoutAttemptsStripped} breakout stripped` : ''}${ts.pendingPaste.controlCharsStripped > 0 ? `, ${ts.pendingPaste.controlCharsStripped} controls stripped` : ''}): ${ts.pendingPaste.sanitizedPreview}`,
      );
      guard.appendChild(summary);
      const btns = el('div', 'dm-ws-terminal-actions');
      const confirmBtn = el('button', 'dm-ws-terminal-close', 'Paste Sanitized');
      confirmBtn.type = 'button';
      confirmBtn.setAttribute('data-terminal-paste-action', 'confirm');
      confirmBtn.addEventListener('click', () => { terminalSurface.confirmPendingPaste(); });
      const cancelBtn = el('button', 'dm-ws-terminal-close', 'Cancel Paste');
      cancelBtn.type = 'button';
      cancelBtn.setAttribute('data-terminal-paste-action', 'cancel');
      cancelBtn.addEventListener('click', () => { terminalSurface.cancelPendingPaste(); });
      btns.appendChild(confirmBtn);
      btns.appendChild(cancelBtn);
      guard.appendChild(btns);
      if (!existingGuard) {
        const bodySlot = wsTerminalDockEl.querySelector('[data-terminal-slot="true"]');
        if (bodySlot) wsTerminalDockEl.insertBefore(guard, bodySlot);
        else wsTerminalDockEl.appendChild(guard);
      }
    } else if (existingGuard) {
      existingGuard.remove();
    }
  }

  function renderWorkstationBrowserDock() {
    if (!wsBrowserDockEl) return;
    const bs = isolatedBrowser.getState();
    wsBrowserDockEl.classList.toggle('hidden', !wsBrowserOpen);
    while (wsBrowserDockEl.firstChild) wsBrowserDockEl.removeChild(wsBrowserDockEl.firstChild);
    if (!wsBrowserOpen) {
      isolatedBrowser.setVisible(false);
      return;
    }
    const bar = el('div', 'dm-ws-browser-bar');
    const backBtn = el('button', 'dm-ws-terminal-close', 'Back');
    backBtn.type = 'button';
    backBtn.disabled = !bs.activeTab?.canGoBack;
    backBtn.addEventListener('click', () => isolatedBrowser.goBack());
    const fwdBtn = el('button', 'dm-ws-terminal-close', 'Fwd');
    fwdBtn.type = 'button';
    fwdBtn.disabled = !bs.activeTab?.canGoForward;
    fwdBtn.addEventListener('click', () => isolatedBrowser.goForward());
    const reloadBtn = el('button', 'dm-ws-terminal-close', 'Reload');
    reloadBtn.type = 'button';
    reloadBtn.addEventListener('click', () => isolatedBrowser.reload());
    const urlInput = doc.createElement('input');
    urlInput.type = 'url';
    urlInput.className = 'dm-ws-browser-url';
    urlInput.value = bs.activeTab?.url || '';
    urlInput.placeholder = 'Enter a secure web URL or search query';
    urlInput.setAttribute('aria-label', 'Isolated browser URL');
    urlInput.addEventListener('keydown', (ev) => {
      if (ev.key === 'Enter') {
        ev.preventDefault();
        isolatedBrowser.navigate(urlInput.value);
      }
    });
    const extBtn = el('button', 'dm-ws-terminal-close', 'External');
    extBtn.type = 'button';
    extBtn.addEventListener('click', () => {
      if (bs.activeTab?.url) isolatedBrowser.openExternal(bs.activeTab.url);
    });
    const closeBtn = el('button', 'dm-ws-terminal-close', 'Close');
    closeBtn.type = 'button';
    closeBtn.addEventListener('click', () => toggleBrowserSurface(false));
    bar.appendChild(backBtn);
    bar.appendChild(fwdBtn);
    bar.appendChild(reloadBtn);
    bar.appendChild(urlInput);
    bar.appendChild(extBtn);
    bar.appendChild(closeBtn);
    wsBrowserDockEl.appendChild(bar);

    const viewport = el('div', 'dm-ws-browser-viewport');
    viewport.setAttribute('data-isolated-browser-viewport', 'true');
    if (bs.nativeIsolated) {
      viewport.appendChild(el('div', 'dm-ki-mono', 'Isolated native WKWebView surface active (zero Darkmatter IPC privileges).'));
      if (typeof viewport.getBoundingClientRect === 'function') {
        isolatedBrowser.setVisible(true);
        isolatedBrowser.syncBounds(viewport.getBoundingClientRect());
      }
    } else {
      viewport.appendChild(el('div', 'dm-ki-mono', bs.notice || 'Native isolated browser requires packaged macOS host; arbitrary cross-origin iframes are disabled for security.'));
    }
    wsBrowserDockEl.appendChild(viewport);
  }

  function toggleBrowserSurface(explicit = null, initialUrl = '') {
    const next = explicit === null ? !wsBrowserOpen : Boolean(explicit);
    wsBrowserOpen = next;
    if (next) {
      if (initialUrl && isolatedBrowser.getState().tabs.length === 0) {
        isolatedBrowser.openTab(initialUrl);
      }
      workstationCommands.setMode(COMMAND_MODES.BROWSER, { focusTarget: doc.activeElement || null });
    } else {
      isolatedBrowser.setVisible(false);
      workstationCommands.exitToNormal({ restoreFocus: true });
    }
    renderWorkstationBrowserDock();
    renderWorkstationModePill();
    return wsBrowserOpen;
  }

  function renderWorkstationModePill() {
    if (!wsModePillEl) return;
    const cs = workstationCommands.getState();
    const ws = workstationShell.getState();
    const parts = [];
    if (cs.mode !== COMMAND_MODES.NORMAL) parts.push(cs.mode.toUpperCase());
    if (cs.sequenceBuffer) parts.push(`chord:${cs.sequenceBuffer}`);
    if (ws.focusMode) parts.push('FOCUS');
    wsModePillEl.textContent = parts.join(' · ');
    wsModePillEl.classList.toggle('hidden', parts.length === 0);
  }

  function renderTargetHintsOverlay() {
    if (!wsHintsLayerEl) return;
    const cs = workstationCommands.getState();
    const show = cs.mode === COMMAND_MODES.HINTS;
    wsHintsLayerEl.classList.toggle('hidden', !show);
    while (wsHintsLayerEl.firstChild) wsHintsLayerEl.removeChild(wsHintsLayerEl.firstChild);
    if (!show) return;
    const matches = workstationCommands.getMatchingHints();
    const card = el('div', 'dm-ws-hints-card');
    card.appendChild(el('div', 'dm-ws-hints-header', `Target Hints (${matches.length}) · Filter: ${cs.hintFilter || '(type hint key)'} · Esc to cancel`));
    const list = el('div', 'dm-ws-hints-list');
    for (const item of matches.slice(0, 24)) {
      const row = el('button', 'dm-ws-hint-row');
      row.type = 'button';
      row.dataset.hintCode = item.hint;
      row.appendChild(el('kbd', 'dm-ws-hint-kbd', item.hint));
      row.appendChild(el('span', 'dm-ws-hint-label', item.displayLabel));
      row.addEventListener('click', () => {
        closeTargetHints({ restoreFocus: false });
        item.activate?.(item);
      });
      list.appendChild(row);
    }
    card.appendChild(list);
    wsHintsLayerEl.appendChild(card);
  }

  function renderCommandPalette(query = '') {
    if (!wsPaletteBackdropEl || !wsPaletteCardEl) return;
    wsPaletteBackdropEl.classList.toggle('hidden', !wsCommandPaletteOpen);
    while (wsPaletteCardEl.firstChild) wsPaletteCardEl.removeChild(wsPaletteCardEl.firstChild);
    if (!wsCommandPaletteOpen) return;
    const input = doc.createElement('input');
    input.type = 'search';
    input.id = 'dm-command-palette-input';
    input.className = 'dm-ws-palette-input';
    input.placeholder = 'Run a workspace command...';
    input.value = query;
    input.setAttribute('aria-label', 'Command palette search');
    wsPaletteCardEl.appendChild(input);

    const list = el('div', 'dm-ws-palette-list');
    list.setAttribute('role', 'listbox');
    const renderItems = (q) => {
      while (list.firstChild) list.removeChild(list.firstChild);
      const items = workstationCommands.listCommands(q);
      for (const item of items.slice(0, 18)) {
        const row = el('button', `dm-ws-palette-item${item.enabled ? '' : ' is-disabled'}`);
        row.type = 'button';
        row.setAttribute('role', 'option');
        row.dataset.commandId = item.id;
        row.appendChild(el('span', 'dm-ws-palette-title', item.title));
        if (!item.enabled && item.disabledReason) {
          row.appendChild(el('span', 'dm-ws-palette-reason', item.disabledReason));
        }
        if (item.chord) {
          row.appendChild(el('kbd', 'kbd-hint', item.chord));
        }
        row.addEventListener('click', () => {
          if (!item.enabled) return;
          openCommandPalette(false);
          workstationCommands.executeCommand(item.id);
        });
        list.appendChild(row);
      }
    };
    renderItems(query);
    input.addEventListener('input', () => renderItems(input.value));
    input.addEventListener('keydown', (ev) => {
      if (ev.key === 'Escape') {
        ev.preventDefault();
        openCommandPalette(false);
      } else if (ev.key === 'Enter') {
        ev.preventDefault();
        const firstEnabled = workstationCommands.listCommands(input.value).find((c) => c.enabled);
        if (firstEnabled) {
          openCommandPalette(false);
          workstationCommands.executeCommand(firstEnabled.id);
        }
      }
    });
    wsPaletteCardEl.appendChild(list);
    if (typeof input.focus === 'function') input.focus({ preventScroll: true });
  }

  function collectVisibleHintTargets() {
    const out = [];
    const seen = new Set();
    const recs = workspaceTreeRecords(store) || [];
    for (let i = 0; i < recs.length && out.length < 240; i += 1) {
      const r = recs[i];
      if (!r || !r.primitive_id || seen.has(r.primitive_id)) continue;
      seen.add(r.primitive_id);
      out.push({
        id: r.primitive_id,
        name: r.title || r.primitive_id,
        repo: store.model?.repository || store.repoKey || '',
        module: r.metadata?.componentId || r.metadata?.path || r.representation || '',
        kind: r.primitive_kind || 'record',
        authorized: true,
        visible: true,
        x: (i % 12) * 80,
        y: Math.floor(i / 12) * 32,
        activate: () => store.selectRecord(r),
      });
    }
    return out;
  }

  function openCommandPalette(open = true, initialQuery = '') {
    const next = Boolean(open);
    if (next && !wsCommandPaletteOpen) {
      wsPaletteReturnFocus = doc.activeElement || null;
      workstationCommands.setMode(COMMAND_MODES.PALETTE, { focusTarget: wsPaletteReturnFocus });
    } else if (!next && wsCommandPaletteOpen) {
      workstationCommands.exitToNormal({ restoreFocus: true });
    }
    wsCommandPaletteOpen = next;
    renderCommandPalette(initialQuery);
    renderWorkstationModePill();
  }

  function openTargetHints(targets = null) {
    const resolved = Array.isArray(targets) ? targets : collectVisibleHintTargets();
    workstationCommands.setMode(COMMAND_MODES.HINTS, {
      focusTarget: doc.activeElement || null,
      targets: resolved,
    });
    renderTargetHintsOverlay();
    renderWorkstationModePill();
    return workstationCommands.getMatchingHints();
  }

  function closeTargetHints({ restoreFocus = true } = {}) {
    workstationCommands.exitToNormal({ restoreFocus });
    renderTargetHintsOverlay();
    renderWorkstationModePill();
  }

  function toggleTerminalSurface(explicit = null) {
    const res = workstationShell.toggleTerminalDock(explicit, {
      previousFocusId: doc.activeElement?.id || null,
    });
    if (res.open) {
      workstationCommands.setMode(COMMAND_MODES.TERMINAL, { focusTarget: doc.activeElement || null });
    } else {
      terminalSurface.detachUI();
      workstationCommands.exitToNormal({ restoreFocus: true });
    }
    renderWorkstationTerminalDock();
    renderWorkstationTabstrip();
    renderWorkstationModePill();
    if (res.open && wsTerminalDockEl) {
      const slot = wsTerminalDockEl.querySelector('[data-terminal-slot="true"]');
      if (slot && typeof win?.WebSocket === 'function') {
        void terminalSurface.mountInto(slot, {
          repoId: store.repoKey || 'default',
          theme: store.theme || 'dark',
        });
      }
    }
    return res;
  }

  const workstationCommands = createModalCommandSystem({
    getContext: () => ({
      scaleMode: store.scaleMode,
      repoKey: store.repoKey,
      hasModel: Boolean(store.model),
      reducedMotion: Boolean(win?.matchMedia?.('(prefers-reduced-motion: reduce)')?.matches),
      visibleTargets: collectVisibleHintTargets(),
    }),
    onModeChange: () => {
      renderTargetHintsOverlay();
      renderWorkstationModePill();
    },
    onFocusRestore: (target) => {
      if (target && typeof target.focus === 'function') {
        try { target.focus({ preventScroll: true }); } catch {}
      }
    },
  });

  workstationCommands.registerCommand({
    id: 'palette.open',
    title: 'Open Command Palette',
    category: 'Navigation',
    defaultChord: ':',
    run: () => openCommandPalette(true),
  });
  workstationCommands.registerCommand({
    id: 'palette.open_mod',
    title: 'Command Palette (Modifier)',
    category: 'Navigation',
    defaultChord: 'Mod+Shift+p',
    allowInTerminal: true,
    allowInBrowser: true,
    allowInInput: true,
    run: () => openCommandPalette(true),
  });
  workstationCommands.registerCommand({
    id: 'terminal.toggle',
    title: 'Toggle Repository Terminal',
    category: 'Terminal',
    defaultChord: '`',
    run: () => toggleTerminalSurface(),
  });
  workstationCommands.registerCommand({
    id: 'browser.toggle',
    title: 'Toggle Isolated Browser Surface',
    category: 'Browser',
    defaultChord: 'Mod+Shift+b',
    allowInTerminal: true,
    allowInBrowser: true,
    allowInInput: true,
    run: () => toggleBrowserSurface(),
  });
  workstationCommands.registerCommand({
    id: 'workspace.hints',
    title: 'Show Keyboard Target Hints',
    category: 'Navigation',
    defaultChord: 'f',
    enabled: (ctx) => ctx.scaleMode !== 'galaxy'
      ? { ok: true }
      : { ok: false, reason: 'In All Workspaces galaxy view, f opens Isolate; use Shift+F or palette for target hints' },
    run: () => openTargetHints(),
  });
  workstationCommands.registerCommand({
    id: 'workspace.tab_new',
    title: 'Open New Workspace Tab',
    category: 'Workspace',
    defaultChord: 'Mod+Shift+t',
    run: () => workstationShell.openTab({ surfaceKind: 'mesh', repoKey: store.repoKey }),
  });
  workstationCommands.registerCommand({
    id: 'workspace.tab_next',
    title: 'Next Workspace Tab',
    category: 'Workspace',
    defaultChord: 'gt',
    run: () => workstationShell.cycleTab(1),
  });
  workstationCommands.registerCommand({
    id: 'workspace.tab_prev',
    title: 'Previous Workspace Tab',
    category: 'Workspace',
    defaultChord: 'gT',
    run: () => workstationShell.cycleTab(-1),
  });
  workstationCommands.registerCommand({
    id: 'workspace.split_horizontal',
    title: 'Split Workspace Horizontally',
    category: 'Workspace',
    defaultChord: 'Mod+\\',
    run: () => workstationShell.splitActiveTab('source', 'split-horizontal'),
  });
  workstationCommands.registerCommand({
    id: 'workspace.focus_mode',
    title: 'Toggle Focus Mode',
    category: 'Workspace',
    defaultChord: 'z',
    enabled: (ctx) => ctx.scaleMode !== 'galaxy'
      ? { ok: true }
      : { ok: false, reason: 'Focus mode applies inside a repository workspace' },
    run: () => workstationShell.toggleFocusMode(),
  });
  workstationCommands.registerCommand({
    id: 'nav.down',
    title: 'Next Target / Row',
    category: 'Navigation',
    defaultChord: 'j',
    run: () => mountedPanes.get(store.activePaneId)?.controller?.browseTarget?.(1),
  });
  workstationCommands.registerCommand({
    id: 'nav.up',
    title: 'Previous Target / Row',
    category: 'Navigation',
    defaultChord: 'k',
    run: () => mountedPanes.get(store.activePaneId)?.controller?.browseTarget?.(-1),
  });
  workstationCommands.registerCommand({
    id: 'nav.top',
    title: 'Jump to Top / Reset Framing',
    category: 'Navigation',
    defaultChord: 'gg',
    run: () => mountedPanes.get(store.activePaneId)?.controller?.resetCamera?.(),
  });
  workstationCommands.registerCommand({
    id: 'nav.bottom',
    title: 'Jump to Latest Evidence / End',
    category: 'Navigation',
    defaultChord: 'G',
    run: () => {
      if (store.scaleMode !== 'galaxy') store.setPaneRepresentation(store.activePaneId, 'spacetime');
    },
  });

  function renderReturnToWorkBriefingDrawer() {
    if (!drawerReturnBriefing) return;
    drawerReturnBriefing.replaceChildren();
    const head = el('div', 'vg-head');
    const titleWrap = el('div', 'vg-title-wrap');
    titleWrap.appendChild(el('span', 'vg-title', 'Return-to-Work Briefing'));
    titleWrap.appendChild(el('span', 'vg-stat mono', 'read-only · grants_authority=false'));
    head.appendChild(titleWrap);
    const closeBtn = el('button', 'pop-close', '\u00d7');
    closeBtn.type = 'button';
    closeBtn.setAttribute('aria-label', 'Close return-to-work briefing');
    closeBtn.addEventListener('click', () => openReturnToWorkBriefing(false));
    head.appendChild(closeBtn);
    drawerReturnBriefing.appendChild(head);

    if (uiState.returnBriefingLoading) {
      drawerReturnBriefing.appendChild(el('p', 'vg-summary', 'Loading canonical return-to-work briefing...'));
      return;
    }
    if (uiState.returnBriefingError) {
      drawerReturnBriefing.appendChild(el('p', 'vg-summary', `Briefing unavailable: ${uiState.returnBriefingError}`));
      return;
    }
    const b = uiState.returnBriefingData;
    if (!b || typeof b !== 'object') {
      drawerReturnBriefing.appendChild(el('p', 'vg-summary', 'No canonical briefing loaded yet.'));
      return;
    }
    if (b.access_state === 'revoked') {
      drawerReturnBriefing.appendChild(el('p', 'vg-summary', 'Principal authorization revoked; briefing withheld fail-closed with zero leaked items or counts.'));
      return;
    }
    const summary = b.summary || {};
    drawerReturnBriefing.appendChild(el('p', 'vg-summary',
      `Posture: ${summary.posture || 'unknown'} · Execution: ${b.execution_state || 'unknown'} · Attention required: ${summary.requires_actor_attention_count ?? 0}`));

    const appendBucket = (label, items, attrKey) => {
      const list = Array.isArray(items) ? items : [];
      const sec = el('div', 'vg-section');
      sec.setAttribute('data-briefing-section', attrKey);
      sec.appendChild(el('div', 'vg-section-title', `${label} (${list.length})`));
      if (list.length === 0) {
        sec.appendChild(el('div', 'vg-hint', 'None observed.'));
      } else {
        for (const item of list.slice(0, 8)) {
          const row = el('div', 'vg-update-row');
          row.appendChild(el('span', 'vg-update-text', `${item.title || item.id || 'item'}${item.summary ? `: ${item.summary}` : ''}`));
          sec.appendChild(row);
        }
      }
      drawerReturnBriefing.appendChild(sec);
    };

    appendBucket('Governing-Surface Proposals', b.governing_surface_proposals, 'governing_surface_proposals');
    appendBucket('Waiting for Authority', b.waiting_for_authority, 'waiting_for_authority');
    appendBucket('Typed External Prerequisites', b.typed_external_prerequisites, 'typed_external_prerequisites');
    appendBucket('Unresolved Obligations', b.unresolved_obligations, 'unresolved_obligations');
    appendBucket('Independently Qualified', b.independently_qualified, 'independently_qualified');
    appendBucket('Agent-Reported Done (Unqualified)', b.agent_reported_done, 'agent_reported_done');

    const knowledgeList = Array.isArray(b.experiential_knowledge) ? b.experiential_knowledge : [];
    const kSec = el('div', 'vg-section');
    kSec.setAttribute('data-briefing-section', 'experiential_knowledge');
    kSec.appendChild(el('div', 'vg-section-title',
      `Experiential Knowledge (accepted: ${summary.experiential_knowledge_accepted_count ?? 0}, provisional: ${summary.experiential_knowledge_provisional_count ?? 0})`));
    if (knowledgeList.length === 0) {
      kSec.appendChild(el('div', 'vg-hint', 'No knowledge records observed.'));
    } else {
      for (const k of knowledgeList.slice(0, 8)) {
        const row = el('div', 'vg-update-row');
        const demotedTag = k.self_approval_demoted ? ' [self-approval demoted]' : '';
        row.appendChild(el('span', 'vg-update-text', `[${k.epistemic_tier || 'provisional_advisory'}] ${k.title || k.id}${demotedTag}`));
        kSec.appendChild(row);
      }
    }
    drawerReturnBriefing.appendChild(kSec);
  }

  async function openReturnToWorkBriefing(open = true, opts = {}) {
    const nextOpen = Boolean(open);
    if (!nextOpen) {
      uiState.returnBriefingOpen = false;
      syncOverlayVisibility();
      return null;
    }
    closeAllPopovers('returnBriefing');
    uiState.returnBriefingOpen = true;
    uiState.returnBriefingLoading = true;
    uiState.returnBriefingError = '';
    renderReturnToWorkBriefingDrawer();
    syncOverlayVisibility();
    if (typeof adapter?.fetchReturnToWorkBriefing !== 'function') {
      uiState.returnBriefingLoading = false;
      uiState.returnBriefingData = null;
      uiState.returnBriefingError = 'Adapter does not expose fetchReturnToWorkBriefing.';
      renderReturnToWorkBriefingDrawer();
      return null;
    }
    try {
      const payload = await adapter.fetchReturnToWorkBriefing({
        repo: opts.repo ?? (store.repoKey && store.repoKey !== 'all' ? store.repoKey : ''),
        sinceSeq: opts.sinceSeq,
        sinceRevision: opts.sinceRevision,
        baselineRef: opts.baselineRef,
        windowId: opts.windowId,
      });
      uiState.returnBriefingData = payload || null;
      uiState.returnBriefingError = '';
    } catch (err) {
      uiState.returnBriefingData = null;
      uiState.returnBriefingError = err?.message || 'Unable to fetch return-to-work briefing.';
    } finally {
      uiState.returnBriefingLoading = false;
      renderReturnToWorkBriefingDrawer();
      syncOverlayVisibility();
    }
    return uiState.returnBriefingData;
  }

  workstationCommands.registerCommand({
    id: 'workspace.return_to_work_briefing',
    title: 'Open Return-to-Work Briefing',
    category: 'Governance',
    defaultChord: 'gb',
    run: () => openReturnToWorkBriefing(!uiState.returnBriefingOpen),
  });

  workstationShell.subscribe(() => {
    renderWorkstationTabstrip();
    renderWorkstationTerminalDock();
    renderWorkstationModePill();
  });

  if (wsPaletteBackdropEl) {
    wsPaletteBackdropEl.addEventListener('click', (ev) => {
      if (ev.target === wsPaletteBackdropEl) openCommandPalette(false);
    });
  }

  workstationPerf.markInteractive();

  const api = {
    getWorkstationShell: () => workstationShell,
    getCommandSystem: () => workstationCommands,
    getWorkstationPerf: () => workstationPerf,
    getTerminalSurface: () => terminalSurface,
    getIsolatedBrowser: () => isolatedBrowser,
    getResourceState: () => {
      const panes = [];
      for (const [paneId, entry] of mountedPanes.entries()) {
        const res = entry.controller?.getResourceState?.() || {
          paneId,
          running: false,
          suspended: workspaceVisibilitySuspended,
        };
        panes.push(res);
      }
      return {
        visibilitySuspended: workspaceVisibilitySuspended,
        visibilitySuspendCount,
        visibilityResumeCount,
        spacetimePlaybackActive: spacetimePlayTimer !== null,
        spacetimePlaybackSuspended: spacetimeSuspendedByVisibility,
        panes,
        derivedCaches: store.getDerivedCacheStats(),
        terminal: terminalSurface.getState(),
        browser: isolatedBrowser.getState(),
        workstationShell: workstationShell.getState(),
        perf: workstationPerf.snapshot(),
      };
    },
    reclaimDerivedCaches: (opts) => store.reclaimDerivedCaches(opts),
    openCommandPalette,
    openReturnToWorkBriefing,
    openTargetHints,
    closeTargetHints,
    toggleTerminalSurface,
    toggleBrowserSurface,
    store,
    getCapabilityDisclosure: () => store.getCapabilityDisclosure(),
    executeAmnion: async (text) => {
      const reply = await executeAmnionDirective(store, text);
      uiState.lastAmnionReply = { input: String(text || ''), reply };
      if (uiState.amnionOpen) renderAmnionHorizon();
      return reply;
    },
    openAmnion: (open) => openAmnion(Boolean(open)),
    openTree: (open) => openTree(Boolean(open)),
    openExtensionsDrawer: (open) => openExtensionsDrawer(Boolean(open)),
    openIllumination: (open) => openIllumination(Boolean(open)),
    openGovernanceSummary: () => openGovernanceSummary(),
    applyRolePerspective: (roleId) => applyRolePerspectiveUI(roleId),
    openRoleMenu: (open) => openRoleMenu(Boolean(open)),
    openIntentPlane: (open) => openIntentPlane(Boolean(open)),
    openPRWorkbench: (open, opts) => openPRWorkbench(Boolean(open), opts),
    openSecurityLens: (open, opts) => openSecurityLens(Boolean(open), opts),
    openInquisitionCockpit: (open, opts) => openInquisitionCockpit(Boolean(open), opts),
    openSteeringCockpit: (open, opts) => openSteeringCockpit(Boolean(open), opts),
    openIdentityCockpit: (open, opts) => openIdentityCockpit(Boolean(open), opts),
    openWarRoom: (open, opts) => openWarRoom(Boolean(open), opts),
    openScorecards: (open, opts) => openScorecards(Boolean(open), opts),
    openMarketplace: (open, opts) => openMarketplace(Boolean(open), opts),
    openSandbox: (open, opts) => openSandbox(Boolean(open), opts),
    openDiligence: (open, opts) => openDiligence(Boolean(open), opts),
    openFormal: (open, opts) => openFormal(Boolean(open), opts),
    openControlPlane: (open, opts) => openControlPlane(Boolean(open), opts),
    enterCompanyConstellation: (opts) => enterCompanyConstellation(opts),
    openCompanyMatrix: (open) => openCompanyMatrix(Boolean(open)),
    runInquisition: (query) => {
      const plan = parseInquisitionQuery(query, store);
      uiState.lastInquisition = plan;
      if (uiState.amnionOpen) renderAmnionHorizon(String(query || ''));
      return plan;
    },
    getPermalink: getCurrentPerspectivePermalink,
    applyPermalink: (hashStr) => store.applyPerspectivePermalink(hashStr),
    toggleSDLCOverlay: (id) => store.toggleSDLCOverlay(id),
    getSDLCOverlays: () => store.getSDLCOverlays(),
    openSliceMenu: (open) => openSliceMenu(Boolean(open)),
    openInvestigations: (open) => openInvestigations(Boolean(open)),
    openHostMenu: (open) => openHostMenu(Boolean(open)),
    openSettings: (open, tab) => openSettingsModal(Boolean(open), tab),
    openEstateMenu: (open) => openEstateMenu(Boolean(open)),
    getSharedAccessState: () => sharedAccessCoordinator.getState(),
    reconcileSharedAccess: (payload) => applySharedAccessPayload(payload),
    openActionGuidance: (opts) => openActionGuidancePopover(opts),
    closeActionGuidance: (opts) => closeActionGuidancePopover(opts),
    requestContributorAccess: (opts = { explicitHumanClick: true }) => triggerContributorAccessRequest(opts),
    setHostMenuActions: (nextActions) => {
      currentHostMenuActions = normalizeHostActions(nextActions);
      syncHostMenuTrigger();
    },
    setEstateSwitchers: (nextSwitchers) => {
      currentEstateSwitchers = normalizeEstateSwitchers(nextSwitchers, { fallbackToAdapter: nextSwitchers === undefined });
      if (uiState.estateOpen) renderEstatePopover();
    },
    setHostIdentity: (nextIdentity) => {
      if (nextIdentity === undefined) {
        hasExplicitHostIdentity = false;
        explicitHostIdentity = null;
      } else if (nextIdentity === null) {
        hasExplicitHostIdentity = true;
        explicitHostIdentity = null;
      } else {
        hasExplicitHostIdentity = true;
        explicitHostIdentity = normalizeHostIdentity(nextIdentity);
      }
      syncHostMenuTrigger();
    },
    setOnAddRepositories: (handler) => {
      currentOnAddRepositories = typeof handler === 'function' ? handler : null;
      if (uiState.estateOpen) renderEstatePopover();
    },
    setBuildInfo: (nextBuildInfo) => {
      currentBuildInfo = normalizeBuildInfo(nextBuildInfo);
      if (uiState.settingsOpen) renderSettingsModal();
      if (uiState.shortcutsOpen) renderShortcutsModal();
    },
    setTheme: (nextTheme) => store.setTheme(nextTheme),
    setThemePreference: (pref) => applyThemePreference(pref),
    updateConstellation: (payload) => store.updateConstellation(payload),
    triggerViewUpdateBeacon: (viewKey, summary, opts) => store.triggerViewUpdateBeacon(viewKey, summary, opts),
    getViewFilters: (viewKey) => store.getViewFilters(viewKey),
    setViewFilter: (viewKey, patch) => store.setViewFilter(viewKey, patch),
    cycleLabelMode: (viewKey) => store.cycleLabelMode(viewKey),
    resetViewFilters: (viewKey) => store.resetViewFilters(viewKey),
    openViewLayers: (open) => openViewLayers(Boolean(open)),
    openCameraPresets: (open) => openCameraPresets(Boolean(open)),
    applyCameraPreset: (presetIdOrIndex, opts) => applyActiveCameraPreset(presetIdOrIndex, opts),
    getCameraPresets: (viewKey) => getCameraPresetsForView(viewKey || activeCameraViewKey()),
    enterGalaxyView: () => store.setScaleMode('galaxy'),
    getAudit: () => store.registry.runConformanceAudit(),
    getGalaxyTarget: (paneId, kind, id) => exposeDiagnostics
      ? mountedPanes.get(paneId)?.controller?.getGalaxyTarget?.(kind, id) ?? null : null,
    getPaneMetrics: () => {
      const out = {};
      for (const [pid, entry] of mountedPanes.entries()) {
        out[pid] = entry.controller?.getMetrics?.() || { paneId: pid, representation: entry.representation };
      }
      return out;
    },
    snapCameras: () => {
      for (const entry of mountedPanes.values()) {
        entry.controller?.snapCamera?.();
      }
    },
    setPaneCamera: (paneId, yaw, pitch, dist) => {
      const entry = mountedPanes.get(paneId || store.activePaneId);
      entry?.controller?.setCameraAngles?.(yaw, pitch, dist);
    },
    openTrajectoryReplay: (trajectory = null, opts = {}) => {
      if (trajectoryReplayMount) {
        trajectoryReplayMount.destroy();
        trajectoryReplayMount = null;
      }
      if (!trajectoryReplayHost) {
        trajectoryReplayHost = doc.createElement('section');
        trajectoryReplayHost.id = 'dm-trajectory-replay-drawer';
        trajectoryReplayHost.className = 'glass-popover dm-replay-drawer';
        trajectoryReplayHost.setAttribute('role', 'region');
        trajectoryReplayHost.setAttribute('aria-label', 'Trajectory Decision Replay');
        appRoot.appendChild(trajectoryReplayHost);
      }
      trajectoryReplayHost.classList.remove('hidden');
      const ctrl = createTrajectoryReplayController(trajectory || createSyntheticEvidenceChangeFixture(), opts);
      trajectoryReplayMount = mountTrajectoryReplayPanel({
        container: trajectoryReplayHost,
        controller: ctrl,
        doc,
        onHighlightModules: (modules) => {
          uiState.replayHighlightedModules = Array.isArray(modules) ? [...modules] : [];
        },
        onClose: () => {
          if (trajectoryReplayMount) {
            trajectoryReplayMount.destroy();
            trajectoryReplayMount = null;
          }
          if (trajectoryReplayHost) trajectoryReplayHost.classList.add('hidden');
          uiState.replayHighlightedModules = [];
        },
      });
      return trajectoryReplayMount;
    },
    getTrajectoryReplayState: () => trajectoryReplayMount?.controller?.getState?.() || null,
    get ready() {
      const s = store.getState();
      return Boolean((s.scaleMode === 'galaxy' || s.model) && s.panes.length > 0 && mountedPanes.size > 0);
    },
  };





  if (exposeDiagnostics && win) win.__DARKMATTER_WORKSPACE__ = api;

  async function boot() {
    loadRuntimeHealthMeta();
    renderChromePills();
    syncHostMenuTrigger();
    renderTelemetryPulse();
    renderCapabilityBanner();
    renderViewGuide();
    renderViewLayers();
    renderCameraPresets();
    await store.loadEstate();
    if (lifecycle.signal.aborted) return;
    renderCapabilityBanner();
    renderObserverAccessBanner();
    renderLocalTeamSharingBanner();
    await store.loadConstellation();
    if (lifecycle.signal.aborted) return;
    renderCapabilityBanner();
    if (store.scaleMode === 'galaxy' && !initialRepo) {
      renderChromePills();
      renderTelemetryPulse();
      syncStagePanes({ type: 'scale_mode_changed' });
      renderViewGuide();
      renderViewLayers();
      renderCameraPresets();
      return;
    }
    await store.loadRepo(initialRepo || store.repoKey || 'default');
    if (lifecycle.signal.aborted) return;
    if (win?.location?.hash && String(win.location.hash).startsWith('#dm=')) {
      const restored = store.applyPerspectivePermalink(String(win.location.hash));
      if (restored.ok && restored.state?.workbench) {
        openPRWorkbench(true);
      }
    }
  }

  const booted = boot().catch((err) => {
    loadingVeil.classList.add('hidden');
    uiState.loadError = err?.message || 'Unable to load repository telemetry.';
    renderLoadErrorOverlay();
    renderTelemetryPulse();
    if (win?.console) win.console.error('[Darkmatter Workspace boot error]', err);
  });

  return {
    ...api,
    get ready() { return api.ready; },
    booted,
    setVisible(visible) {
      const show = Boolean(visible);
      appRoot.hidden = !show;
      applyWorkspaceVisibilitySuspension(Boolean(!show || (doc && doc.hidden === true)));
    },
    destroy() {
      stopVoice();
      stopSpacetimePlayback();
      if (buildCopyTimer) { clearTimeout(buildCopyTimer); buildCopyTimer = null; }
      if (viewGuideHoverTimer) { clearTimeout(viewGuideHoverTimer); viewGuideHoverTimer = null; }
      if (viewGuideAckTimer) { clearTimeout(viewGuideAckTimer); viewGuideAckTimer = null; }
      cancelLensHoverClose();
      store.abortInFlightRequests?.();
      terminalSurface.destroy();
      isolatedBrowser.clearIsolatedData('workspace_destroy');
      glidingPills.destroy();
      affectiveSurfaces.destroy();
      if (inspectorRevealCtrl) {
        try { inspectorRevealCtrl.destroy(); } catch (_) {}
        inspectorRevealCtrl = null;
      }
      if (trajectoryReplayMount) {
        try { trajectoryReplayMount.destroy(); } catch (_) {}
        trajectoryReplayMount = null;
      }
      trajectoryReplayHost = null;
      lifecycle.abort();
      for (const entry of mountedPanes.values()) {
        try { entry.controller?.destroy?.(); } catch (_) {}
      }
      mountedPanes.clear();
      if (exposeDiagnostics && win && win.__DARKMATTER_WORKSPACE__ === api) win.__DARKMATTER_WORKSPACE__ = undefined;
      while (rootEl.firstChild) rootEl.removeChild(rootEl.firstChild);
    },
  };
}



export const WORKSPACE_CHROME_PROFILE = Object.freeze({
  default_mode: 'quiet',
  max_visible_panes: 4,
  max_persistent_chrome_bars: 1,
  preserve_selection_on_layout_change: true,
});

export function composeAdaptiveWorkspaceLayout({
  panes = [],
  activeSliceId = '',
  selectedSubjectId = '',
  chromeMode = 'quiet',
} = {}) {
  const normalizedPanes = Array.isArray(panes) ? panes.slice(0, WORKSPACE_CHROME_PROFILE.max_visible_panes) : [];
  const count = normalizedPanes.length;
  const grid = count <= 1 ? 'single' : count === 2 ? 'split_2' : count === 3 ? 'triage_3' : 'quad_4';
  return Object.freeze({
    grid,
    chrome_mode: chromeMode === 'expanded' ? 'expanded' : WORKSPACE_CHROME_PROFILE.default_mode,
    persistent_chrome_bars: WORKSPACE_CHROME_PROFILE.max_persistent_chrome_bars,
    pane_count: count,
    active_slice_id: String(activeSliceId || ''),
    preserved_selection_id: WORKSPACE_CHROME_PROFILE.preserve_selection_on_layout_change ? String(selectedSubjectId || '') : '',
    panes: Object.freeze(normalizedPanes.map((p, idx) => Object.freeze({
      id: String(p?.id || `pane_${idx + 1}`),
      representation: String(p?.representation || 'mesh'),
      slice_id: String(p?.slice_id || activeSliceId || ''),
    }))),
  });
}



export const SPATIAL_WORKSPACE_CONTRACT = Object.freeze({
  version: 'v5.spatial_workspace.v1',
  representations: Object.freeze(['mesh', 'matrix', 'tree', 'source', 'history']),
  single_reality_substrate: true,
  composable_slices: true,
});

export function verifyOneRealityRepresentationBinding({
  repository = '',
  revisionSha = '',
  panes = [],
} = {}) {
  const list = Array.isArray(panes) ? panes : [];
  const mismatched = list.filter((p) => p?.revision_sha && revisionSha && p.revision_sha !== revisionSha && !p?.explicit_historical_clock);
  const unknownRepr = list.filter((p) => p?.representation && !SPATIAL_WORKSPACE_CONTRACT.representations.includes(p.representation));
  return Object.freeze({
    contract: SPATIAL_WORKSPACE_CONTRACT.version,
    repository: String(repository || ''),
    revision_sha: String(revisionSha || ''),
    pane_count: list.length,
    coherent: mismatched.length === 0 && unknownRepr.length === 0,
    mismatched_pane_ids: Object.freeze(mismatched.map((p) => String(p?.id || ''))),
    unknown_representations: Object.freeze(unknownRepr.map((p) => String(p?.representation || ''))),
  });
}

export function mountTrajectoryReplayPanel({
  container,
  controller = null,
  doc = null,
  onHighlightModules = null,
  onClose = null,
} = {}) {
  if (!container) throw new Error('mountTrajectoryReplayPanel requires a container element');
  const documentRef = doc || container.ownerDocument || (typeof document !== 'undefined' ? document : null);
  if (!documentRef) throw new Error('mountTrajectoryReplayPanel requires a document');
  const ctrl = controller || createTrajectoryReplayController(createSyntheticEvidenceChangeFixture());

  const makeEl = (tag, className = '', text = '') => {
    const node = documentRef.createElement(tag);
    if (className) node.className = className;
    if (text !== '') node.textContent = String(text);
    return node;
  };

  const panel = makeEl('div', 'dm-replay-panel');
  panel.setAttribute('data-trajectory-replay', 'true');
  panel.setAttribute('tabindex', '0');
  panel.setAttribute('role', 'region');
  panel.setAttribute('aria-label', 'Decision Trajectory Replay');

  const onPanelKeyDown = (ev) => {
    const handled = ctrl.handleKeyDown(ev);
    if (handled) {
      const next = ctrl.getState();
      if (next.selectedEventId) {
        const rowBtn = panel.querySelector?.(`[data-replay-event-id="${next.selectedEventId}"]`);
        rowBtn?.focus?.();
      }
    }
  };
  panel.addEventListener('keydown', onPanelKeyDown);

  function render(state) {
    while (panel.firstChild) panel.removeChild(panel.firstChild);

    if (typeof onHighlightModules === 'function') {
      try { onHighlightModules(state.highlightedModules); } catch (_) {}
    }

    const header = makeEl('div', 'dm-replay-header');
    const titleWrap = makeEl('div', 'dm-replay-title-wrap');
    titleWrap.appendChild(makeEl('span', 'dm-replay-title', 'Trajectory Replay'));
    titleWrap.appendChild(makeEl('span', 'dm-replay-badge dm-replay-readonly', 'Read-only'));
    header.appendChild(titleWrap);

    const revGroup = makeEl('div', 'dm-replay-rev-group');
    revGroup.setAttribute('role', 'group');
    revGroup.setAttribute('aria-label', 'Revision switcher');
    for (const [key, rev] of Object.entries(state.revisions || {})) {
      const btn = makeEl('button', `dm-replay-btn${state.activeRevision?.key === key ? ' is-active' : ''}`, rev.label || key);
      btn.type = 'button';
      btn.setAttribute('data-replay-revision', key);
      btn.setAttribute('aria-pressed', state.activeRevision?.key === key ? 'true' : 'false');
      if (rev.revision_sha) btn.setAttribute('title', rev.revision_sha);
      btn.addEventListener('click', () => ctrl.setRevision(key));
      revGroup.appendChild(btn);
    }
    if (state.hasPriorSelection) {
      const retBtn = makeEl('button', 'dm-replay-btn dm-replay-return-btn', 'Return to prior selection');
      retBtn.type = 'button';
      retBtn.setAttribute('data-replay-return', 'true');
      retBtn.addEventListener('click', () => {
        const restored = ctrl.returnToPriorSelection();
        if (restored.selectedEventId) {
          const targetRow = panel.querySelector?.(`[data-replay-event-id="${restored.selectedEventId}"]`);
          targetRow?.focus?.();
        }
      });
      revGroup.appendChild(retBtn);
    }
    if (typeof onClose === 'function') {
      const closeBtn = makeEl('button', 'dm-replay-btn', 'Close');
      closeBtn.type = 'button';
      closeBtn.setAttribute('data-replay-close', 'true');
      closeBtn.addEventListener('click', () => onClose());
      revGroup.appendChild(closeBtn);
    }
    header.appendChild(revGroup);
    panel.appendChild(header);

    const revMeta = makeEl('div', 'dm-replay-rev-meta mono');
    revMeta.setAttribute('data-replay-active-revision', state.activeRevision?.key || '');
    const revShort = state.activeRevision?.revision_sha ? state.activeRevision.revision_sha.slice(0, 12) : 'unpinned';
    revMeta.textContent = `${state.activeRevision?.label || 'Revision'} (${revShort})`;
    panel.appendChild(revMeta);

    const controls = makeEl('div', 'dm-replay-controls');
    const startBtn = makeEl('button', 'dm-replay-btn', 'Start');
    startBtn.type = 'button';
    startBtn.setAttribute('data-replay-action', 'start');
    startBtn.disabled = !state.canStepPrev;
    startBtn.addEventListener('click', () => ctrl.scrubToStart());

    const prevBtn = makeEl('button', 'dm-replay-btn', 'Previous');
    prevBtn.type = 'button';
    prevBtn.setAttribute('data-replay-action', 'prev');
    prevBtn.disabled = !state.canStepPrev;
    prevBtn.addEventListener('click', () => ctrl.stepPrev());

    const stepStatus = makeEl(
      'span',
      'dm-replay-step-status mono',
      state.stepCount > 0 ? `Step ${state.stepIndex + 1} of ${state.stepCount}` : 'No recorded steps',
    );
    stepStatus.setAttribute('data-replay-step-status', 'true');

    const nextBtn = makeEl('button', 'dm-replay-btn', 'Next');
    nextBtn.type = 'button';
    nextBtn.setAttribute('data-replay-action', 'next');
    nextBtn.disabled = !state.canStepNext;
    nextBtn.addEventListener('click', () => ctrl.stepNext());

    const scrubber = makeEl('input', 'dm-replay-scrubber');
    scrubber.type = 'range';
    scrubber.setAttribute('min', '0');
    scrubber.setAttribute('max', String(Math.max(0, state.stepCount - 1)));
    scrubber.value = String(state.stepIndex);
    scrubber.setAttribute('aria-label', 'Scrub trajectory step');
    scrubber.setAttribute('data-replay-scrubber', 'true');
    scrubber.addEventListener('input', (ev) => ctrl.scrubTo(Number(ev.target?.value ?? 0)));

    controls.appendChild(startBtn);
    controls.appendChild(prevBtn);
    controls.appendChild(stepStatus);
    controls.appendChild(nextBtn);
    controls.appendChild(scrubber);
    panel.appendChild(controls);

    const modWrap = makeEl('div', 'dm-replay-modules');
    modWrap.setAttribute('data-replay-highlighted-modules', 'true');
    modWrap.appendChild(makeEl('span', 'dm-replay-label', 'Affected modules'));
    const modList = makeEl('div', 'dm-replay-module-chips');
    for (const mod of state.highlightedModules) {
      const chip = makeEl('button', `dm-replay-module-chip mono${state.selectedModuleId === mod ? ' is-selected' : ''}`, mod);
      chip.type = 'button';
      chip.setAttribute('data-replay-module', mod);
      chip.addEventListener('click', () => ctrl.selectModule(mod));
      modList.appendChild(chip);
    }
    modWrap.appendChild(modList);
    panel.appendChild(modWrap);

    const list = makeEl('div', 'dm-replay-list');
    list.setAttribute('role', 'listbox');
    list.setAttribute('aria-label', 'Recorded decisions and observations');
    for (const ev of state.events) {
      const isActiveStep = ev.step === state.stepIndex;
      const isSelected = state.detailsOpen && state.selectedEventId === ev.id;
      const row = makeEl(
        'button',
        `dm-replay-row${isActiveStep ? ' is-current' : ''}${isSelected ? ' is-selected' : ''}`,
      );
      row.type = 'button';
      row.setAttribute('role', 'option');
      row.setAttribute('aria-selected', isSelected ? 'true' : 'false');
      row.setAttribute('data-replay-event-id', ev.id);
      row.setAttribute('data-replay-step', String(ev.step));
      row.setAttribute('data-replay-link-kind', ev.link_kind);
      row.setAttribute('data-replay-review-suggested', ev.review_suggested ? 'true' : 'false');

      const rowHead = makeEl('div', 'dm-replay-row-head');
      rowHead.appendChild(makeEl('span', 'dm-replay-row-title', `${ev.step + 1}. ${ev.title}`));
      row.appendChild(rowHead);

      const badges = makeEl('div', 'dm-replay-badges');
      badges.appendChild(makeEl(
        'span',
        `dm-replay-badge ${ev.link_kind === 'recorded_observation' ? 'dm-replay-link-recorded' : 'dm-replay-link-inferred'}`,
        ev.link_kind === 'recorded_observation' ? 'Recorded observation' : 'Inferred link',
      ));
      if (ev.review_suggested) {
        const revBadge = makeEl('span', 'dm-replay-badge dm-replay-review-suggested', 'review suggested');
        revBadge.setAttribute('data-review-suggested-badge', 'true');
        badges.appendChild(revBadge);
      }
      if (ev.signed) {
        const obsBadge = makeEl('span', 'dm-replay-badge dm-replay-signed-obs', 'Signed observation (not authorization)');
        obsBadge.setAttribute('data-signed-observation-badge', 'true');
        badges.appendChild(obsBadge);
      }
      if (ev.uncertainty) {
        const uncBadge = makeEl('span', 'dm-replay-badge dm-replay-uncertainty', `Evidence: ${ev.evidence_status}`);
        uncBadge.setAttribute('data-uncertainty-badge', ev.evidence_status);
        badges.appendChild(uncBadge);
      }
      row.appendChild(badges);

      row.addEventListener('click', () => {
        if (state.detailsOpen && state.selectedEventId === ev.id) {
          ctrl.toggleCurrentDetails();
        } else {
          ctrl.selectEvent(ev.id, { openDetails: true, focus: `event:${ev.id}` });
        }
      });
      list.appendChild(row);
    }
    panel.appendChild(list);

    if (state.detailsOpen && state.selectedEvent && state.selectedEvent.details) {
      const sel = state.selectedEvent;
      const det = sel.details;
      const detailsBox = makeEl('section', 'dm-replay-details');
      detailsBox.setAttribute('data-replay-details', sel.id);
      detailsBox.setAttribute('aria-label', 'Selected decision details');
      detailsBox.appendChild(makeEl('div', 'dm-replay-label', 'Recorded reason'));
      detailsBox.appendChild(makeEl('p', 'dm-replay-reason', det.recorded_reason || 'No recorded reason.'));

      if (det.correction_reason) {
        detailsBox.appendChild(makeEl('div', 'dm-replay-label', 'Supporting evidence change'));
        detailsBox.appendChild(makeEl('p', 'dm-replay-correction', det.correction_reason));
      }
      if (det.uncertainty_note) {
        const uncNote = makeEl('p', 'dm-replay-uncertainty-note', det.uncertainty_note);
        uncNote.setAttribute('data-replay-uncertainty-note', sel.evidence_status);
        detailsBox.appendChild(uncNote);
      }
      if (sel.signed) {
        detailsBox.appendChild(makeEl('p', 'dm-replay-signed-note', 'Signed observation (not authorization).'));
      }
      if (sel.has_recorded_action) {
        const actNote = makeEl('p', 'dm-replay-action-note', sel.recorded_action_label);
        actNote.setAttribute('data-replay-action-readonly', 'true');
        detailsBox.appendChild(actNote);
      }
      if (Array.isArray(det.evidence_refs) && det.evidence_refs.length > 0) {
        detailsBox.appendChild(makeEl('div', 'dm-replay-refs mono', `Evidence refs: ${det.evidence_refs.join(', ')}`));
      }
      panel.appendChild(detailsBox);
    }

    if (state.hasRestrictedDetails) {
      const notice = makeEl('p', 'dm-replay-restricted-note', 'Restricted details unavailable.');
      notice.setAttribute('data-replay-restricted', 'true');
      panel.appendChild(notice);
    }
  }

  container.appendChild(panel);
  const unsub = ctrl.subscribe(render);
  render(ctrl.getState());

  return Object.freeze({
    panel,
    controller: ctrl,
    destroy() {
      unsub();
      panel.removeEventListener('keydown', onPanelKeyDown);
      if (panel.parentNode === container) container.removeChild(panel);
    },
  });
}

export function renderKnowledgeInspectionSection(container, projection, options = {}) {
  if (!container || !projection || typeof projection !== 'object') return null;
  const doc = options.doc || container.ownerDocument || (typeof document !== 'undefined' ? document : null);
  if (!doc || typeof doc.createElement !== 'function') return null;

  const mk = (tag, cls, text) => {
    const node = doc.createElement(tag);
    if (cls) node.className = cls;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  };

  const reducedMotion = Boolean(
    options.reducedMotion === true
    || (typeof globalThis.matchMedia === 'function' && globalThis.matchMedia('(prefers-reduced-motion: reduce)')?.matches)
  );
  const visibleLimit = Math.min(
    Math.max(1, Number(options.visibleLimit || projection.interaction_budget?.initial_visible_limit || KNOWLEDGE_INSPECTION_INTERACTION_LIMITS.defaultVisibleLimit)),
    KNOWLEDGE_INSPECTION_INTERACTION_LIMITS.maxVisibleLimit
  );

  const root = mk('section', 'dm-knowledge-inspection');
  root.setAttribute('role', 'region');
  root.setAttribute('aria-label', 'Authorized Knowledge Inspection');
  root.setAttribute('data-knowledge-inspection', 'true');
  root.setAttribute('data-readonly', 'true');
  root.setAttribute('data-authorization-scope', String(projection.authorization_scope || 'local_readonly'));
  root.setAttribute('data-reduced-motion', reducedMotion ? 'true' : 'false');

  const header = mk('div', 'dm-ki-header');
  const titleEl = mk('h4', 'dm-ki-title', 'Knowledge Inspection');
  titleEl.tabIndex = -1;
  header.appendChild(titleEl);
  const posturePill = mk('span', 'dm-ki-badge is-observation', 'Read-only · Observations != Permissions');
  header.appendChild(posturePill);
  root.appendChild(header);

  const guardBanner = mk(
    'div',
    'dm-ki-banner',
    'Read-only inspection: recorded use is separated from inference; observations never grant permissions; no execution or approval via replay.'
  );
  guardBanner.setAttribute('data-ki-readonly-banner', 'true');
  root.appendChild(guardBanner);

  // Fail-closed revoked access state: zero IDs, counts, labels, topology, search hints, or payloads.
  if (projection.authorization_scope === 'revoked' || projection.access_restricted === true || !projection.decision) {
    const revBox = mk('div', 'dm-ki-revoked');
    revBox.setAttribute('data-knowledge-revoked', 'true');
    revBox.appendChild(mk('span', 'dm-ki-badge is-revoked', 'Access Revoked'));
    revBox.appendChild(mk('p', 'dm-ki-empty', String(projection.access_notice || 'Access revoked or unavailable for this scope. Unauthorized records are omitted.')));
    revBox.appendChild(mk('p', 'dm-ki-uncertainty', String(projection.coverage?.disclosure || 'Coverage unavailable because access to this scope is revoked; absence is not implied.')));
    root.appendChild(revBox);
    container.appendChild(root);
    return root;
  }

  // Decision summary & coverage vs absence disclosure
  const decBox = mk('div', 'dm-ki-decision');
  decBox.setAttribute('data-ki-decision-id', projection.decision.id);
  const decTop = mk('div', 'dm-ki-row-top');
  decTop.appendChild(mk('strong', 'dm-ki-decision-title', projection.decision.title));
  if (projection.decision.revision_sha) {
    decTop.appendChild(mk('span', 'dm-ki-mono', `@${projection.decision.revision_sha.slice(0, 12)}`));
  }
  decBox.appendChild(decTop);
  if (projection.decision.chosen) {
    decBox.appendChild(mk('div', 'dm-ki-meta', `Chosen: ${projection.decision.chosen}`));
  }
  if (projection.decision.signed_observation) {
    decBox.appendChild(mk('span', 'dm-ki-badge is-observation', 'Signed observation (not permission)'));
  }
  root.appendChild(decBox);

  const cov = projection.coverage || {};
  const covBox = mk('div', 'dm-ki-coverage');
  covBox.setAttribute('data-ki-coverage-status', String(cov.status || 'complete'));
  covBox.setAttribute('data-ki-observed-zero', cov.is_observed_zero ? 'true' : 'false');
  const covBadgeCls = cov.cache_stale ? 'is-stale' : (cov.partial_or_missing ? 'is-conflict' : 'is-recorded');
  covBox.appendChild(mk('span', `dm-ki-badge ${covBadgeCls}`, `Coverage: ${cov.status || 'complete'}`));
  covBox.appendChild(mk('span', 'dm-ki-meta', String(cov.disclosure || '')));
  root.appendChild(covBox);

  // Link filter bar (All / Recorded use / Inferred) with keyboard navigation
  let activeFilter = 'all';
  const filterBar = mk('div', 'dm-ki-filters');
  filterBar.setAttribute('role', 'tablist');
  filterBar.setAttribute('aria-label', 'Filter knowledge links by provenance');
  const filterButtons = [];
  const filterDefs = [
    { id: 'all', label: `All (${(projection.recorded_use_vs_inference?.recorded_count || 0) + (projection.recorded_use_vs_inference?.inferred_count || 0)})` },
    { id: 'recorded_use', label: `Recorded use (${projection.recorded_use_vs_inference?.recorded_count || 0})` },
    { id: 'inferred', label: `Inferred (${projection.recorded_use_vs_inference?.inferred_count || 0})` },
  ];

  const detailsList = [];
  const sectionsHost = mk('div', 'dm-ki-sections');

  const matchesFilter = (item) => {
    if (activeFilter === 'all') return true;
    return item?.link_kind === activeFilter;
  };

  const renderBoundedList = (parent, items, renderItem, emptyText) => {
    let shown = visibleLimit;
    const listWrap = mk('div', 'dm-ki-list');
    const repaint = () => {
      listWrap.textContent = '';
      if (!items.length) {
        listWrap.appendChild(mk('div', 'dm-ki-empty', emptyText));
        return;
      }
      const slice = items.slice(0, shown);
      for (const item of slice) {
        listWrap.appendChild(renderItem(item));
      }
      if (items.length > shown) {
        const remaining = items.length - shown;
        const step = Math.min(visibleLimit, remaining);
        const moreBtn = mk('button', 'dm-ki-more-btn', `Show ${step} more (${remaining} remaining)`);
        moreBtn.type = 'button';
        moreBtn.setAttribute('data-ki-show-more', 'true');
        moreBtn.addEventListener('click', () => {
          shown = Math.min(items.length, shown + visibleLimit);
          repaint();
        });
        listWrap.appendChild(moreBtn);
      }
    };
    repaint();
    parent.appendChild(listWrap);
  };

  const buildProgressiveSection = (sectionId, summaryText, bodyBuilder) => {
    const det = mk('details', 'dm-ki-details');
    det.open = false;
    det.setAttribute('data-ki-section', sectionId);
    const sum = mk('summary', 'dm-ki-summary', summaryText);
    sum.tabIndex = 0;
    det.appendChild(sum);
    const body = mk('div', 'dm-ki-body');
    bodyBuilder(body);
    det.appendChild(body);
    detailsList.push(det);
    return det;
  };

  const renderSections = () => {
    sectionsHost.textContent = '';
    detailsList.length = 0;

    // 1. Source Revisions
    const filteredSources = (projection.source_revisions || []).filter(matchesFilter);
    sectionsHost.appendChild(buildProgressiveSection(
      'source_revisions',
      `Source Revisions (${filteredSources.length})`,
      (body) => {
        renderBoundedList(body, filteredSources, (src) => {
          const row = mk('div', 'dm-ki-row');
          row.setAttribute('data-ki-source-id', src.source_id);
          row.setAttribute('data-ki-link-kind', src.link_kind);
          const top = mk('div', 'dm-ki-row-top');
          top.appendChild(mk('span', 'dm-ki-row-title', src.label));
          top.appendChild(mk('span', `dm-ki-badge ${src.link_kind === 'recorded_use' ? 'is-recorded' : 'is-inferred'}`, src.link_kind === 'recorded_use' ? 'Recorded use' : 'Inferred'));
          row.appendChild(top);
          const metaParts = [];
          if (src.revision_sha) metaParts.push(`rev ${src.revision_sha.slice(0, 12)}`);
          if (src.path) metaParts.push(src.path);
          if (src.observation_status) metaParts.push(src.observation_status);
          if (metaParts.length > 0) row.appendChild(mk('div', 'dm-ki-mono', metaParts.join(' · ')));
          if (src.signed_observation) {
            row.appendChild(mk('span', 'dm-ki-badge is-observation', 'Signed observation (not permission)'));
          }
          if (src.cache_stale) {
            row.appendChild(mk('span', 'dm-ki-badge is-stale', 'Stale cache'));
          }
          return row;
        }, 'No authorized source revisions match the current filter.');
      }
    ));

    // 2. Dependencies & Alternatives
    const filteredDeps = (projection.dependencies || []).filter(matchesFilter);
    const filteredAlts = (projection.alternatives || []).filter(matchesFilter);
    sectionsHost.appendChild(buildProgressiveSection(
      'dependencies_alternatives',
      `Dependencies (${filteredDeps.length}) & Alternatives (${filteredAlts.length})`,
      (body) => {
        renderBoundedList(body, filteredDeps, (dep) => {
          const row = mk('div', 'dm-ki-row');
          row.setAttribute('data-ki-dep-id', dep.id);
          row.setAttribute('data-ki-link-kind', dep.link_kind);
          const top = mk('div', 'dm-ki-row-top');
          top.appendChild(mk('span', 'dm-ki-row-title', dep.label));
          top.appendChild(mk('span', `dm-ki-badge ${dep.link_kind === 'recorded_use' ? 'is-recorded' : 'is-inferred'}`, dep.link_kind === 'recorded_use' ? 'Recorded use' : 'Inferred'));
          if (dep.review_suggested) {
            top.appendChild(mk('span', 'dm-ki-badge is-conflict', 'Review suggested'));
          }
          row.appendChild(top);
          row.appendChild(mk('div', 'dm-ki-meta', `Status: ${dep.status}${dep.revision_sha ? ` · rev ${dep.revision_sha.slice(0, 12)}` : ''}`));
          return row;
        }, 'No authorized dependencies match the current filter.');
        if (filteredAlts.length > 0) {
          body.appendChild(mk('div', 'dm-ki-subheading', 'Considered Alternatives'));
          renderBoundedList(body, filteredAlts, (alt) => {
            const row = mk('div', 'dm-ki-row');
            row.setAttribute('data-ki-alt-id', alt.id);
            const top = mk('div', 'dm-ki-row-top');
            top.appendChild(mk('span', 'dm-ki-row-title', alt.label));
            top.appendChild(mk('span', 'dm-ki-badge', alt.disposition));
            row.appendChild(top);
            if (alt.rationale) row.appendChild(mk('div', 'dm-ki-meta', alt.rationale));
            return row;
          }, '');
        }
      }
    ));

    // 3. Conflicts & Subsequent Corrections
    const filteredConflicts = (projection.conflicts || []).filter(matchesFilter);
    const filteredCorrections = (projection.subsequent_corrections || []).filter(matchesFilter);
    sectionsHost.appendChild(buildProgressiveSection(
      'conflicts_corrections',
      `Conflicts (${filteredConflicts.length}) & Corrections (${filteredCorrections.length})`,
      (body) => {
        renderBoundedList(body, filteredConflicts, (cf) => {
          const row = mk('div', 'dm-ki-row');
          row.setAttribute('data-ki-conflict-id', cf.id);
          const top = mk('div', 'dm-ki-row-top');
          top.appendChild(mk('span', 'dm-ki-row-title', cf.kind));
          top.appendChild(mk('span', 'dm-ki-badge is-conflict', cf.resolution_status));
          row.appendChild(top);
          if (cf.claim_a || cf.claim_b) {
            row.appendChild(mk('div', 'dm-ki-meta', `Claim A: ${cf.claim_a || 'n/a'} | Claim B: ${cf.claim_b || 'n/a'}`));
          }
          row.appendChild(mk('div', 'dm-ki-uncertainty', cf.uncertainty_note));
          return row;
        }, 'No conflicts recorded for this filter.');
        if (filteredCorrections.length > 0) {
          body.appendChild(mk('div', 'dm-ki-subheading', 'Subsequent Corrections'));
          renderBoundedList(body, filteredCorrections, (corr) => {
            const row = mk('div', 'dm-ki-row');
            row.setAttribute('data-ki-correction-id', corr.id);
            const top = mk('div', 'dm-ki-row-top');
            top.appendChild(mk('span', 'dm-ki-row-title', corr.summary));
            if (corr.revision_sha) top.appendChild(mk('span', 'dm-ki-mono', `@${corr.revision_sha.slice(0, 12)}`));
            row.appendChild(top);
            if (corr.signed_observation) {
              row.appendChild(mk('span', 'dm-ki-badge is-observation', 'Signed observation (not permission)'));
            }
            return row;
          }, '');
        }
      }
    ));

    // 4. Affected Work
    const filteredAffected = (projection.affected_work || []).filter(matchesFilter);
    sectionsHost.appendChild(buildProgressiveSection(
      'affected_work',
      `Affected Work (${filteredAffected.length})`,
      (body) => {
        renderBoundedList(body, filteredAffected, (aw) => {
          const row = mk('div', 'dm-ki-row');
          row.setAttribute('data-ki-affected-id', aw.id);
          row.setAttribute('data-ki-link-kind', aw.link_kind);
          const top = mk('div', 'dm-ki-row-top');
          top.appendChild(mk('span', 'dm-ki-row-title', aw.label));
          top.appendChild(mk('span', `dm-ki-badge ${aw.link_kind === 'recorded_use' ? 'is-recorded' : 'is-inferred'}`, aw.relationship));
          if (aw.review_suggested) {
            top.appendChild(mk('span', 'dm-ki-badge is-conflict', 'Review suggested'));
          }
          row.appendChild(top);
          return row;
        }, 'No affected work items match the current filter.');
      }
    ));

    // 5. Evidence-Supported Patterns (progressive disclosure, denominator + missing data + uncertainty)
    const patterns = projection.patterns || {};
    const patternMeta = [
      { key: 'recurring_mistakes', label: 'Recurring Mistakes' },
      { key: 'rediscovered_solutions', label: 'Rediscovered Solutions' },
      { key: 'evidence_concentration', label: 'Evidence Concentration' },
      { key: 'transferable_lessons', label: 'Transferable Lessons' },
      { key: 'measured_outcomes', label: 'Measured Outcomes' },
    ];
    const supportedCount = patternMeta.filter((pm) => patterns[pm.key]?.supported).length;
    sectionsHost.appendChild(buildProgressiveSection(
      'evidence_patterns',
      `Evidence-Supported Patterns (${supportedCount}/5 supported)`,
      (body) => {
        for (const pm of patternMeta) {
          const bucket = patterns[pm.key];
          if (!bucket) continue;
          const card = mk('div', 'dm-ki-row');
          card.setAttribute('data-ki-pattern-kind', pm.key);
          card.setAttribute('data-ki-pattern-status', bucket.status);
          const top = mk('div', 'dm-ki-row-top');
          top.appendChild(mk('span', 'dm-ki-row-title', pm.label));
          top.appendChild(mk('span', `dm-ki-badge ${bucket.supported ? 'is-recorded' : ''}`, bucket.status));
          card.appendChild(top);
          if (bucket.denominator?.label) {
            card.appendChild(mk('div', 'dm-ki-meta', `Denominator: ${bucket.denominator.label}`));
          }
          if (Array.isArray(bucket.missing_data) && bucket.missing_data.length > 0) {
            card.appendChild(mk('div', 'dm-ki-meta', `Missing data: ${bucket.missing_data.join(', ')}`));
          }
          if (bucket.uncertainty) {
            card.appendChild(mk('div', 'dm-ki-uncertainty', `Uncertainty: ${bucket.uncertainty}`));
          }
          body.appendChild(card);
        }
      }
    ));
  };

  for (let i = 0; i < filterDefs.length; i++) {
    const def = filterDefs[i];
    const btn = mk('button', `dm-ki-filter-btn${def.id === activeFilter ? ' is-active' : ''}`, def.label);
    btn.type = 'button';
    btn.setAttribute('role', 'tab');
    btn.setAttribute('aria-selected', def.id === activeFilter ? 'true' : 'false');
    btn.setAttribute('aria-pressed', def.id === activeFilter ? 'true' : 'false');
    btn.setAttribute('data-ki-filter', def.id);
    btn.addEventListener('click', () => {
      activeFilter = def.id;
      for (const fb of filterButtons) {
        const on = fb.getAttribute('data-ki-filter') === activeFilter;
        fb.classList.toggle('is-active', on);
        fb.setAttribute('aria-selected', on ? 'true' : 'false');
        fb.setAttribute('aria-pressed', on ? 'true' : 'false');
      }
      renderSections();
    });
    btn.addEventListener('keydown', (e) => {
      if (e.key === 'ArrowRight' || e.key === 'ArrowLeft') {
        e.preventDefault?.();
        const delta = e.key === 'ArrowRight' ? 1 : -1;
        const nextIdx = (i + delta + filterButtons.length) % filterButtons.length;
        filterButtons[nextIdx]?.focus?.();
      }
    });
    filterButtons.push(btn);
    filterBar.appendChild(btn);
  }
  root.appendChild(filterBar);

  renderSections();
  root.appendChild(sectionsHost);

  // Keyboard navigation across progressive-disclosure summaries + Escape collapse
  root.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      let collapsedAny = false;
      for (const det of detailsList) {
        if (det.open) {
          det.open = false;
          collapsedAny = true;
        }
      }
      if (collapsedAny) {
        e.preventDefault?.();
        titleEl.focus?.();
      }
      return;
    }
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      const summaries = detailsList.map((d) => d.children?.[0]).filter(Boolean);
      const idx = summaries.indexOf(e.target);
      if (idx >= 0) {
        e.preventDefault?.();
        const delta = e.key === 'ArrowDown' ? 1 : -1;
        const next = summaries[(idx + delta + summaries.length) % summaries.length];
        next?.focus?.();
      }
    }
  });

  container.appendChild(root);
  return root;
}

export function renderFleetActivityInspectionPanel(container, projection, options = {}) {
  if (!container || !projection || typeof projection !== 'object') return null;
  const doc = container.ownerDocument || (typeof document !== 'undefined' ? document : null);
  if (!doc) return null;

  const mk = (tag, className, text) => {
    const el = doc.createElement(tag);
    if (className) el.className = className;
    if (text !== undefined && text !== null) el.textContent = String(text);
    return el;
  };

  const clearEl = (el) => {
    if (!el) return;
    if (typeof el.replaceChildren === 'function') {
      el.replaceChildren();
    } else {
      el.textContent = '';
    }
  };

  clearEl(container);
  const root = mk('section', 'dm-ki-panel dm-fa-panel');
  root.setAttribute('role', 'region');
  root.setAttribute('aria-label', 'Fleet Activity and Coordination Overhead Inspection (Read-Only)');
  root.setAttribute('data-fa-schema', projection.schema || '');
  root.setAttribute('data-fa-readonly', 'true');
  root.setAttribute('data-fa-scope', projection.authorization_scope || 'unknown');

  if (projection.access_restricted === true || projection.authorization_scope === 'revoked') {
    const banner = mk('div', 'dm-ki-restricted', projection.access_notice || 'Access revoked or unauthorized.');
    banner.setAttribute('role', 'status');
    banner.setAttribute('data-fa-restricted', 'true');
    root.appendChild(banner);
    container.appendChild(root);
    return root;
  }

  const header = mk('header', 'dm-ki-header');
  const titleEl = mk('h3', 'dm-ki-title', 'Fleet Activity & Coordination Overhead');
  titleEl.setAttribute('tabindex', '-1');
  header.appendChild(titleEl);
  header.appendChild(mk('span', 'dm-ki-badge is-readonly', 'Read-Only Inspection'));
  header.appendChild(mk('span', 'dm-ki-badge', `Raw commits: ${projection.raw_activity?.total_commits || 0}`));
  header.appendChild(mk('span', 'dm-ki-badge is-recorded', `Verified outcomes: ${projection.deduplicated_outcomes?.verified_count || 0}`));
  header.appendChild(mk('span', 'dm-ki-badge is-conflict', `Unresolved: ${projection.deduplicated_outcomes?.unresolved_count || 0}`));
  root.appendChild(header);

  const antiVol = mk('div', 'dm-ki-banner', projection.anti_volume_invariants?.disclosure || 'Commit volume never implies productivity.');
  antiVol.setAttribute('data-fa-anti-volume', 'true');
  root.appendChild(antiVol);

  const telemetryBanner = mk('div', 'dm-ki-meta', projection.telemetry_quality?.disclosure || '');
  telemetryBanner.setAttribute('data-fa-telemetry', 'true');
  root.appendChild(telemetryBanner);

  const covBanner = mk('div', 'dm-ki-meta', projection.coverage?.disclosure || '');
  covBanner.setAttribute('data-fa-coverage', projection.coverage?.status || 'unknown');
  root.appendChild(covBanner);

  const drilldownHost = mk('div', 'dm-fa-drilldown');
  drilldownHost.setAttribute('data-fa-drilldown-host', 'true');

  const list = mk('div', 'dm-ki-list');
  const items = Array.isArray(projection.deduplicated_outcomes?.items) ? projection.deduplicated_outcomes.items : [];
  for (const item of items.slice(0, 20)) {
    const row = mk('div', 'dm-ki-row');
    row.setAttribute('data-fa-outcome-id', item.outcome_id);
    row.setAttribute('data-fa-outcome-state', item.state);
    const top = mk('div', 'dm-ki-row-top');
    top.appendChild(mk('span', 'dm-ki-row-title', `${item.outcome_id} (${item.state})`));
    top.appendChild(mk('span', 'dm-ki-badge', `${item.commit_count} commit(s), ${item.retry_count} retry(s)`));
    const inspectBtn = mk('button', 'dm-ki-filter-btn', 'Inspect');
    inspectBtn.type = 'button';
    inspectBtn.setAttribute('data-fa-inspect-outcome', item.outcome_id);
    inspectBtn.addEventListener('click', () => {
      const detail = drillDownFleetOutcome(projection, item.outcome_id);
      if (!detail) return;
      clearEl(drilldownHost);
      drilldownHost.appendChild(mk('div', 'dm-ki-row-title', `Drill-down: ${detail.outcome_id} (${detail.state})`));
      drilldownHost.appendChild(mk('div', 'dm-ki-meta', `Harnesses: ${detail.harnesses.join(', ') || 'unknown'} | Proof refs: ${detail.proof_refs.join(', ') || 'none'}`));
      options.onDrillDown?.(detail);
    });
    top.appendChild(inspectBtn);
    row.appendChild(top);
    list.appendChild(row);
  }
  root.appendChild(list);
  root.appendChild(drilldownHost);

  container.appendChild(root);
  return root;
}

export function renderAmnionShippedBriefingPanel(container, briefing, options = {}) {
  if (!container || !briefing || typeof briefing !== 'object') return null;
  const doc = container.ownerDocument || (typeof document !== 'undefined' ? document : null);
  if (!doc) return null;

  const mk = (tag, className, text) => {
    const el = doc.createElement(tag);
    if (className) el.className = className;
    if (text !== undefined && text !== null) el.textContent = String(text);
    return el;
  };

  const controller = options.controller || createAmnionFocusReturnController(options.initialContext || { mode: 'text' });

  const clearEl = (el) => {
    if (!el) return;
    if (typeof el.replaceChildren === 'function') {
      el.replaceChildren();
    } else {
      el.textContent = '';
    }
  };

  clearEl(container);
  const root = mk('section', 'dm-ki-panel dm-sb-panel');
  root.setAttribute('role', 'region');
  root.setAttribute('aria-label', 'Amnion Shipped and Evidence Inspection Briefing (Read-Only)');
  root.setAttribute('data-sb-schema', briefing.schema || '');
  root.setAttribute('data-sb-readonly', 'true');
  root.setAttribute('data-sb-scope', briefing.authorization_scope || 'unknown');

  if (briefing.access_restricted === true || briefing.authorization_scope === 'revoked') {
    const banner = mk('div', 'dm-ki-restricted', briefing.access_notice || 'Access revoked or unauthorized.');
    banner.setAttribute('role', 'status');
    banner.setAttribute('data-sb-restricted', 'true');
    root.appendChild(banner);
    container.appendChild(root);
    return root;
  }

  const meta = briefing.context_metadata || {};
  const header = mk('header', 'dm-ki-header');
  const titleEl = mk('h3', 'dm-ki-title', briefing.question || 'What shipped?');
  titleEl.setAttribute('tabindex', '-1');
  header.appendChild(titleEl);
  header.appendChild(mk('span', 'dm-ki-badge is-readonly', 'Read-Only · Data Only'));
  header.appendChild(mk('span', 'dm-ki-badge', `TZ: ${meta.timezone || 'UTC'}`));
  header.appendChild(mk('span', 'dm-ki-badge', `Scope: ${meta.scope_label || 'local_readonly'}`));
  header.appendChild(mk('span', 'dm-ki-badge', `Freshness: ${meta.freshness_status || 'unknown'}`));
  root.appendChild(header);

  const focusBar = mk('div', 'dm-sb-focus-bar');
  focusBar.setAttribute('data-sb-focus-bar', 'true');
  const renderFocusBar = () => {
    clearEl(focusBar);
    const st = controller.getState();
    if (!st.focused) return;
    focusBar.appendChild(mk('span', 'dm-ki-badge is-recorded', `Focused: ${st.focused.outcome_id} (${st.focused.delivery_stage}) @ ${st.focused.revision_sha || 'unknown'}`));
    const returnBtn = mk('button', 'dm-ki-filter-btn', 'Return to Briefing (Esc)');
    returnBtn.type = 'button';
    returnBtn.setAttribute('data-sb-return-btn', 'true');
    returnBtn.addEventListener('click', () => {
      const ret = controller.returnToPreviousContext();
      if (ret.ok) options.onReturnContext?.(ret.restored);
      renderFocusBar();
    });
    focusBar.appendChild(returnBtn);
  };
  root.appendChild(focusBar);

  const renderOutcomeRow = (item) => {
    const row = mk('div', 'dm-ki-row');
    row.setAttribute('data-sb-outcome-id', item.outcome_id);
    row.setAttribute('data-sb-stage', item.delivery_stage);
    row.setAttribute('data-sb-attention', item.attention_class);
    const top = mk('div', 'dm-ki-row-top');
    top.appendChild(mk('span', 'dm-ki-row-title', `${item.title} (${item.outcome_id})`));
    top.appendChild(mk('span', 'dm-ki-badge', item.delivery_stage));
    if (item.revision_sha) {
      top.appendChild(mk('span', 'dm-ki-badge', `rev:${item.revision_sha.slice(0, 12)}`));
    }
    const focusBtn = mk('button', 'dm-ki-filter-btn', 'Focus in Estate');
    focusBtn.type = 'button';
    focusBtn.setAttribute('data-sb-focus-outcome', item.outcome_id);
    focusBtn.addEventListener('click', () => {
      const res = controller.focusOutcome(briefing, item.outcome_id);
      if (res.ok) options.onFocusOutcome?.(res.focused);
      renderFocusBar();
    });
    top.appendChild(focusBtn);
    row.appendChild(top);
    if (item.controlling_decision) {
      row.appendChild(mk('div', 'dm-ki-meta', `Controlling decision: ${item.controlling_decision.decision_id} (${item.controlling_decision.title})`));
    }
    if (item.authorized_proofs?.length > 0) {
      row.appendChild(mk('div', 'dm-ki-meta', `Proofs: ${item.authorized_proofs.map((p) => `${p.receipt_id} (${p.status})`).join(', ')}`));
    }
    if (item.historical_instructions?.length > 0) {
      const dataNote = mk('div', 'dm-ki-meta', `Historical instruction (data only, non-executable): ${item.historical_instructions[0].text}`);
      dataNote.setAttribute('data-sb-historical-data', 'true');
      row.appendChild(dataNote);
    }
    return row;
  };

  const renderSection = (sectionId, title, items, emptyText) => {
    const sec = mk('div', 'dm-sb-section');
    sec.setAttribute('data-sb-section', sectionId);
    sec.appendChild(mk('h4', 'dm-ki-row-title', title));
    if (!items || items.length === 0) {
      sec.appendChild(mk('div', 'dm-ki-meta', emptyText));
    } else {
      for (const item of items) sec.appendChild(renderOutcomeRow(item));
    }
    root.appendChild(sec);
  };

  renderSection('shipped', `Shipped (${briefing.shipped?.count || 0})`, briefing.shipped?.items || [], 'No shipped outcomes in authorized scope.');
  renderSection('unverified', `Unverified / Regressed (${briefing.unverified?.count || 0})`, briefing.unverified?.items || [], 'No unverified or regressed items.');
  renderSection('human_decisions', `Where You Need Me: Genuine Human Decisions (${briefing.where_you_need_me?.human_decision_count || 0})`, briefing.where_you_need_me?.human_decisions || [], 'No genuine human decisions pending.');
  renderSection('agent_recoverable', `Agent-Recoverable Failures (${briefing.where_you_need_me?.agent_recoverable_count || 0})`, briefing.where_you_need_me?.agent_recoverable_failures || [], 'No agent-recoverable failures.');

  root.addEventListener('keydown', (e) => {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp' || e.key === 'Enter' || e.key === 'Escape' || e.key === 'Backspace') {
      const res = controller.handleKeyboardEvent(e.key, briefing);
      if (res.ok) {
        e.preventDefault?.();
        if (res.focused) options.onFocusOutcome?.(res.focused);
        if (res.restored) options.onReturnContext?.(res.restored);
        renderFocusBar();
      }
    }
  });

  container.appendChild(root);
  return root;
}

export function renderCrossHarnessExecutionPanel(container, projection, options = {}) {
  if (!container || !projection || typeof projection !== 'object') return null;
  const doc = container.ownerDocument || (typeof document !== 'undefined' ? document : null);
  if (!doc) return null;

  const mk = (tag, className, text) => {
    const el = doc.createElement(tag);
    if (className) el.className = className;
    if (text !== undefined && text !== null) el.textContent = String(text);
    return el;
  };
  const clearEl = (el) => {
    if (!el) return;
    if (typeof el.replaceChildren === 'function') el.replaceChildren();
    else el.textContent = '';
  };

  clearEl(container);
  const root = mk('section', 'dm-ki-panel dm-ch-panel');
  root.setAttribute('role', 'region');
  root.setAttribute('aria-label', 'Cross-Harness Execution Inspection (Read-Only)');
  root.setAttribute('data-ch-schema', projection.schema || 'darkmatter.cross_harness_sessions.v1');
  root.setAttribute('data-ch-readonly', 'true');
  root.setAttribute('data-ch-authority-boundary', 'read_only_observation_never_authorizes_work');
  root.setAttribute('data-ch-scope', projection.authorization_scope || 'unknown');

  if (projection.access_restricted === true || projection.authorization_scope === 'revoked') {
    const restricted = mk('div', 'dm-ki-restricted', projection.access_notice || 'Access revoked or unauthorized.');
    restricted.setAttribute('role', 'status');
    restricted.setAttribute('data-ch-restricted', 'true');
    root.appendChild(restricted);
    container.appendChild(root);
    return root;
  }

  const sessions = Array.isArray(projection.sessions) ? projection.sessions : [];
  let selectedSessionIdx = 0;
  let viewMode = options.initialView === 'chronological' ? 'chronological' : 'waterfall';
  let filterText = '';
  let windowOffset = 0;
  const WINDOW_SIZE = Math.max(10, Math.min(80, Number(options.windowSize) || 60));
  let selectedSpanIdx = 0;
  const expandedSpans = new Set();
  const collapsedParents = new Set();
  const priorSelection = options.priorSelection || null;

  const header = mk('header', 'dm-ki-header dm-ch-header');
  const titleEl = mk('h3', 'dm-ki-title', 'Cross-Harness Execution');
  titleEl.setAttribute('tabindex', '-1');
  header.appendChild(titleEl);
  header.appendChild(mk('span', 'dm-ki-badge is-readonly', 'Observation Only · Never Authorizes Work'));
  header.appendChild(mk('span', 'dm-ki-badge', projection.opt_in_enabled ? 'Host Opt-In: On' : 'Host Opt-In: Off'));
  root.appendChild(header);

  const controls = mk('div', 'dm-ch-controls');
  const filterInput = mk('input', 'dm-ch-filter-input');
  filterInput.type = 'search';
  filterInput.placeholder = 'Filter spans, tools, harnesses (/ to jump)';
  filterInput.setAttribute('aria-label', 'Filter cross-harness spans');
  filterInput.setAttribute('data-ch-filter-input', 'true');
  controls.appendChild(filterInput);

  const modeChronoBtn = mk('button', 'dm-ki-filter-btn', 'Chronological');
  modeChronoBtn.type = 'button';
  modeChronoBtn.setAttribute('data-ch-mode', 'chronological');
  const modeWfBtn = mk('button', 'dm-ki-filter-btn', 'Causal Waterfall');
  modeWfBtn.type = 'button';
  modeWfBtn.setAttribute('data-ch-mode', 'waterfall');
  controls.appendChild(modeChronoBtn);
  controls.appendChild(modeWfBtn);

  const copyRefBar = createMachinedCopyBar({
    doc,
    win: doc?.defaultView || globalThis.window,
    text: String(sessions[0]?.stable_ref || ''),
    displayText: String(sessions[0]?.stable_ref || 'No session ref'),
    kind: 'receipt',
    compact: true,
    buttonLabel: 'Copy Redacted Ref (c)',
    copiedLabel: 'Copied',
    buttonAttrs: { 'data-ch-copy-ref': 'true' },
    ariaLabel: 'Copy redacted cross-harness session reference',
    onCopy: (_res, ref) => {
      statusLine.textContent = ref ? `Copied redacted reference: ${ref}` : 'No session selected.';
      options.onCopyRef?.(ref);
    },
  });
  controls.appendChild(copyRefBar);

  const returnBtn = mk('button', 'dm-ki-filter-btn', 'Return to Prior Selection (Esc)');
  returnBtn.type = 'button';
  returnBtn.setAttribute('data-ch-return-selection', 'true');
  controls.appendChild(returnBtn);
  root.appendChild(controls);

  const statusLine = mk('div', 'dm-ki-meta dm-ch-status-line');
  statusLine.setAttribute('data-ch-status', 'true');
  root.appendChild(statusLine);

  const bodyHost = mk('div', 'dm-ch-body');
  root.appendChild(bodyHost);

  const chPills = createGlidingPillController({ win: doc?.defaultView || globalThis.window });

  const fmtMetric = (m, prefix = '') => {
    if (!m || m.value === null || m.value === undefined || m.status === 'unknown') return 'unknown';
    return `${prefix}${m.value} [${m.status}]`;
  };

  const renderBody = () => {
    clearEl(bodyHost);
    modeChronoBtn.className = `dm-ki-filter-btn${viewMode === 'chronological' ? ' is-active' : ''}`;
    modeWfBtn.className = `dm-ki-filter-btn${viewMode === 'waterfall' ? ' is-active' : ''}`;

    if (sessions.length === 0) {
      bodyHost.appendChild(mk('div', 'dm-ki-meta', 'No cross-harness sessions observed in current scope.'));
      return;
    }

    const sessionBar = mk('div', 'dm-ch-session-tabs');
    let activeSessionBtn = null;
    sessions.forEach((s, idx) => {
      const btn = mk('button', `dm-ki-filter-btn${idx === selectedSessionIdx ? ' is-active' : ''}`, `${s.harness} · ${s.model} (${s.session_id})`);
      btn.type = 'button';
      btn.setAttribute('data-ch-select-session', s.session_id);
      btn.addEventListener('click', () => {
        selectedSessionIdx = idx;
        windowOffset = 0;
        selectedSpanIdx = 0;
        renderBody();
      });
      sessionBar.appendChild(btn);
      if (idx === selectedSessionIdx) activeSessionBtn = btn;
    });
    bodyHost.appendChild(sessionBar);
    chPills.sync(sessionBar, activeSessionBtn, { scopeKey: 'ch-session-tabs', doc });

    const active = sessions[selectedSessionIdx] || sessions[0];
    if (copyRefBar?.dlCopyBar) {
      copyRefBar.dlCopyBar.setText(String(active?.stable_ref || ''), String(active?.stable_ref || 'No session ref'));
    }
    const ver = active.verification || {};
    const usage = active.usage || {};

    const splitGrid = mk('div', 'dm-ch-split-boundary');

    const actBox = mk('div', 'dm-ch-boundary-card dm-ch-boundary-card--activity');
    actBox.setAttribute('data-ch-activity-boundary', 'true');
    actBox.appendChild(mk('div', 'dm-ki-row-title', 'Execution Activity (Not Verification or Admission)'));
    actBox.appendChild(mk('div', 'dm-ki-meta', `Harness: ${active.harness} (${active.provider} / ${active.model}) | Adapter: ${active.adapter_id} | Binding: ${active.binding_state} (${active.revision_match})`));
    actBox.appendChild(mk('div', 'dm-ki-meta', `Time: ${fmtMetric(usage.duration_ms)} ms | Tokens in/out/cache: ${fmtMetric(usage.input_tokens)} / ${fmtMetric(usage.output_tokens)} / ${fmtMetric(usage.cache_read_tokens)}`));
    actBox.appendChild(mk('div', 'dm-ki-meta', `Resource cost: ${fmtMetric(usage.cost_usd, '$')} (${usage.cost_basis || 'unknown'}) | ${usage.cost_disclosure || ''}`));
    if (Array.isArray(active.source_gaps) && active.source_gaps.length > 0) {
      actBox.appendChild(mk('div', 'dm-ki-uncertainty', `Source gaps: ${active.source_gaps.map((g) => `${g.code}: ${g.summary}`).join(' | ')}`));
    }
    splitGrid.appendChild(actBox);

    const verBox = mk('div', 'dm-ch-boundary-card dm-ch-boundary-card--verification');
    verBox.setAttribute('data-ch-verification-boundary', 'true');
    verBox.appendChild(mk('div', 'dm-ki-row-title', `Decapod Verification Authority: ${ver.decapod_verification_status || 'unknown'}`));
    verBox.appendChild(mk('div', 'dm-ki-meta', `Eligible candidate: ${ver.eligible_candidate_sha || 'none'} | Exact verified: ${ver.exact_candidate_verified ? 'yes' : 'no'}`));
    verBox.appendChild(mk('div', 'dm-ki-meta', ver.explanation || 'Execution activity never proves completion.'));
    if (Array.isArray(ver.unresolved_checks) && ver.unresolved_checks.length > 0) {
      verBox.appendChild(mk('div', 'dm-ki-meta', `Unresolved checks: ${ver.unresolved_checks.map((c) => `${c.label} (${c.status})`).join(', ')}`));
    }
    if (Array.isArray(ver.authority_evidence_gaps) && ver.authority_evidence_gaps.length > 0) {
      verBox.appendChild(mk('div', 'dm-ki-uncertainty', `Authority/evidence gaps: ${ver.authority_evidence_gaps.map((g) => `${g.code}: ${g.summary}`).join(' | ')}`));
    }
    splitGrid.appendChild(verBox);
    bodyHost.appendChild(splitGrid);

    const rawSourceList = viewMode === 'waterfall'
      ? (active._all_waterfall || active.waterfall_spans || active.spans || [])
      : (active._all_chronological || active.spans || []);

    const qLow = filterText.trim().toLowerCase();
    const visibleAll = [];
    for (const sp of rawSourceList) {
      if (viewMode === 'waterfall' && sp.parent_span_id && collapsedParents.has(sp.parent_span_id)) continue;
      if (qLow && !`${sp.span_id} ${sp.kind} ${sp.title} ${sp.tool_name || ''} ${sp.harness || ''}`.toLowerCase().includes(qLow)) continue;
      visibleAll.push(sp);
    }

    const total = visibleAll.length;
    const maxStart = Math.max(0, total - WINDOW_SIZE);
    if (windowOffset > maxStart) windowOffset = maxStart;
    const end = Math.min(total, windowOffset + WINDOW_SIZE);
    const slice = visibleAll.slice(windowOffset, end);

    const navBar = mk('div', 'dm-ch-window-bar');
    navBar.setAttribute('data-ch-virtual-window', 'true');
    navBar.appendChild(mk('span', 'dm-ki-mono', `Showing ${total === 0 ? 0 : windowOffset + 1}-${end} of ${total} spans (total observed: ${active.span_total || total})`));
    const prevBtn = mk('button', 'dm-ki-filter-btn', 'Prev');
    prevBtn.type = 'button';
    prevBtn.disabled = windowOffset <= 0;
    prevBtn.addEventListener('click', () => { windowOffset = Math.max(0, windowOffset - WINDOW_SIZE); renderBody(); });
    const nextBtn = mk('button', 'dm-ki-filter-btn', 'Next');
    nextBtn.type = 'button';
    nextBtn.disabled = end >= total;
    nextBtn.addEventListener('click', () => { windowOffset = Math.min(maxStart, windowOffset + WINDOW_SIZE); renderBody(); });
    navBar.appendChild(prevBtn);
    navBar.appendChild(nextBtn);
    bodyHost.appendChild(navBar);

    const listEl = mk('div', 'dm-ch-span-list');
    listEl.setAttribute('data-ch-span-list', viewMode);
    slice.forEach((sp, localIdx) => {
      const globalIdx = windowOffset + localIdx;
      const row = mk('div', `dm-ki-row dm-ch-span-row${globalIdx === selectedSpanIdx ? ' is-selected' : ''}`);
      row.setAttribute('data-ch-span-id', sp.span_id);
      row.setAttribute('data-ch-span-kind', sp.kind);
      row.setAttribute('data-ch-depth', String(sp.depth || 0));
      const top = mk('div', 'dm-ki-row-top');
      if (viewMode === 'waterfall' && sp.has_children) {
        const expBtn = mk('button', 'dm-ki-filter-btn', collapsedParents.has(sp.span_id) ? '+' : '-');
        expBtn.type = 'button';
        expBtn.setAttribute('data-ch-toggle-children', sp.span_id);
        expBtn.addEventListener('click', () => {
          if (collapsedParents.has(sp.span_id)) collapsedParents.delete(sp.span_id);
          else collapsedParents.add(sp.span_id);
          renderBody();
        });
        top.appendChild(expBtn);
      }
      top.appendChild(mk('span', 'dm-ki-badge', sp.kind));
      top.appendChild(mk('span', 'dm-ki-row-title', sp.title));
      top.appendChild(mk('span', 'dm-ki-mono', `${fmtMetric(sp.duration_ms)} ms`));
      if (sp.independently_verified) {
        top.appendChild(mk('span', 'dm-ki-badge is-recorded', `Verified Proof (${sp.proof_ref})`));
      } else {
        top.appendChild(mk('span', 'dm-ki-badge', 'Activity Only'));
      }
      row.appendChild(top);
      row.addEventListener('click', () => {
        selectedSpanIdx = globalIdx;
        if (expandedSpans.has(sp.span_id)) expandedSpans.delete(sp.span_id);
        else expandedSpans.add(sp.span_id);
        renderBody();
      });
      if (expandedSpans.has(sp.span_id)) {
        const det = mk('div', 'dm-ki-meta dm-ch-span-detail');
        det.setAttribute('data-ch-span-detail', sp.span_id);
        det.textContent = `Ref: ${sp.stable_ref} | Tokens: ${fmtMetric(sp.input_tokens)}/${fmtMetric(sp.output_tokens)} | Cost: ${fmtMetric(sp.cost_usd, '$')} (${sp.cost_basis || 'unknown'})`;
        row.appendChild(det);
      }
      listEl.appendChild(row);
    });
    bodyHost.appendChild(listEl);
  };

  modeChronoBtn.addEventListener('click', () => { viewMode = 'chronological'; renderBody(); });
  modeWfBtn.addEventListener('click', () => { viewMode = 'waterfall'; renderBody(); });
  filterInput.addEventListener('input', (e) => { filterText = String(e.target?.value || ''); windowOffset = 0; renderBody(); });
  const handleCopyRef = () => {
    const active = sessions[selectedSessionIdx];
    const ref = active?.stable_ref || '';
    if (copyRefBar?.dlCopyBar) {
      copyRefBar.dlCopyBar.setText(ref, ref || 'No session ref');
      void copyRefBar.dlCopyBar.copy();
    } else {
      statusLine.textContent = ref ? `Copied redacted reference: ${ref}` : 'No session selected.';
      options.onCopyRef?.(ref);
    }
  };
  const handleReturnSelection = () => {
    statusLine.textContent = 'Returned to prior source/evidence selection.';
    options.onReturnSelection?.(priorSelection);
  };
  returnBtn.addEventListener('click', handleReturnSelection);

  root.addEventListener('keydown', (e) => {
    if (e.key === '/') {
      e.preventDefault?.();
      filterInput.focus?.();
    } else if (e.key === 'j' || e.key === 'ArrowDown') {
      e.preventDefault?.();
      selectedSpanIdx += 1;
      renderBody();
    } else if (e.key === 'k' || e.key === 'ArrowUp') {
      e.preventDefault?.();
      selectedSpanIdx = Math.max(0, selectedSpanIdx - 1);
      renderBody();
    } else if (e.key === 'c') {
      handleCopyRef();
    } else if (e.key === 'Escape') {
      handleReturnSelection();
    }
  });

  renderBody();
  container.appendChild(root);
  return root;
}
