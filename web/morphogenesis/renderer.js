import { mountSuperstructure } from './superstructure_controller.js';
import { createLocalHttpAdapter } from './local_http_adapter.js';

let activeHandle = null;

function bootDesktopSuperstructure() {
  if (activeHandle || typeof document === 'undefined') return;
  const rootEl = document.getElementById('dm-app');
  if (!rootEl) return;

  const adapter = createLocalHttpAdapter();
  activeHandle = mountSuperstructure({
    rootEl,
    adapter,
    initialOptions: {
      syncUrlHash: true,
      syncDocumentTheme: true,
    },
  });

  if (typeof window !== 'undefined') {
    window.__DM_DIAGNOSTICS__ = activeHandle.diagnostics;
    const cleanup = () => {
      if (activeHandle) {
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
