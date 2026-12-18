import { mountSuperstructure } from './superstructure_controller.js';
import { createLocalHttpAdapter } from './local_http_adapter.js';

export function createLocalTeamSharing(doc, hostAdapter) {
  const make = (tag, id, text) => {
    const node = doc.createElement(tag);
    if (id) node.id = id;
    if (text) node.textContent = text;
    return node;
  };
  const dialog = make('dialog', 'dm-local-team-sharing');
  dialog.setAttribute('aria-labelledby', 'dm-team-sharing-title');
  const title = make('h2', 'dm-team-sharing-title', 'Pick up the work together');
  title.tabIndex = -1;
  const explanation = make('p', '', 'Team sharing gives authorized teammates and their agents access to the same decisions and checks. You can keep working locally for free.');
  const details = make('details');
  const learn = make('summary', 'dm-team-sharing-learn', 'Learn more');
  const sample = make('section');
  sample.setAttribute('data-team-sharing-sample', '');
  sample.append(
    make('h3', '', 'Sample project'),
    make('p', '', 'A teammate’s agent finds the decision to use UTC for imported timestamps and checks that the timezone test passed at Revision B.'),
  );
  details.append(
    learn,
    make('p', 'dm-team-sharing-paid-detail', 'Personal work is free. With Darkmatter Pro, you pay for access to your team’s hosted workspace.'),
    sample,
    make('p', '', 'If you choose to connect a repository online, you review what to share and who can read it before sharing begins.'),
  );
  const actions = make('div');
  actions.className = 'dm-team-sharing-actions';
  let opener = null;
  let handedOff = false;
  let policyCheck = null;
  const informationURL = hostAdapter?.getTeamSharingInformationURL?.();
  const online = informationURL && typeof hostAdapter?.fetchHealth === 'function'
    ? make('a', 'dm-team-sharing-online', 'View team options')
    : null;
  if (online) {
    online.hidden = true;
    online.target = '_blank';
    online.rel = 'noopener noreferrer';
    online.addEventListener('click', event => {
      if (online.hidden || handedOff || !dialog.open) {
        event.preventDefault();
        return;
      }
      handedOff = true;
      dialog.close();
    });
    actions.append(online);
  }
  function resetOnlineAction() {
    policyCheck?.abort();
    policyCheck = null;
    if (online) {
      online.hidden = true;
      online.removeAttribute('href');
    }
  }
  async function checkOnlineAvailability(signal) {
    let health;
    try {
      health = await hostAdapter.fetchHealth({ signal });
    } catch {
      return;
    }
    if (signal.aborted || !dialog.open || health?.status !== 'ok' ||
        health.air_gap_enforced !== false || health.remote_view_enabled) return;
    online.href = informationURL;
    online.hidden = false;
  }
  const dismiss = make('button', 'dm-team-sharing-dismiss', 'Keep working locally');
  dismiss.type = 'button';
  actions.append(dismiss);
  dialog.append(title, explanation, details, actions);
  doc.body.appendChild(dialog);

  dialog.addEventListener('keydown', event => event.stopPropagation());
  dialog.addEventListener('close', () => {
    if (dialog.open) return;
    resetOnlineAction();
    opener?.focus({ preventScroll: true });
    opener = null;
  });
  dismiss.addEventListener('click', () => dialog.close());

  return {
    open(trigger) {
      if (dialog.open) return;
      const surface = trigger?.closest?.('.workspace-app, .dm-superstructure-root');
      if (surface?.querySelector('#loading-veil:not(.hidden)')) return;
      const theme = surface?.getAttribute('data-theme') || doc.documentElement?.getAttribute('data-theme');
      dialog.setAttribute('data-theme', theme === 'light' ? 'light' : 'dark');
      resetOnlineAction();
      opener = trigger;
      handedOff = false;
      details.open = false;
      dialog.showModal();
      title.focus({ preventScroll: true });
      if (online) {
        policyCheck = new AbortController();
        void checkOnlineAvailability(policyCheck.signal);
      }
    },
    destroy() {
      resetOnlineAction();
      dialog.remove();
    },
  };
}

let activeHandle = null;

function bootDesktopSuperstructure() {
  if (activeHandle || typeof document === 'undefined') return;
  const rootEl = document.getElementById('dm-app');
  if (!rootEl) return;

  const adapter = createLocalHttpAdapter();
  const sharing = createLocalTeamSharing(document, adapter);
  activeHandle = mountSuperstructure({
    rootEl,
    adapter,
    initialOptions: {
      syncUrlHash: true,
      syncDocumentTheme: true,
      onLocalTeamSharing: sharing.open,
      hostMenuActions: [...adapter.getHostMenuActions(), {
        id: 'local-team-sharing',
        label: 'Share with team',
        onSelect: () => sharing.open(document.getElementById('btn-host-menu') || document.getElementById('dm-app-menu-btn')),
      }],
    },
  });

  if (typeof window !== 'undefined') {
    window.__DM_DIAGNOSTICS__ = activeHandle.diagnostics;
    const cleanup = () => {
      if (activeHandle) {
        sharing.destroy();
        activeHandle.unmount();
        activeHandle = null;
      }
    };
    window.addEventListener('pagehide', cleanup, { once: true });
    window.addEventListener('beforeunload', cleanup, { once: true });
  }
}

if (typeof document !== 'undefined') {
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', bootDesktopSuperstructure, { once: true });
  } else {
    bootDesktopSuperstructure();
  }
}
