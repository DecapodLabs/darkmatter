export const BROWSER_SURFACE_SCHEMA = 'darkmatter.browser_surface.v1';

const BLOCKED_SCHEMES = new Set(['javascript:', 'file:', 'data:', 'blob:', 'vbscript:', 'about:']);
const EXTERNAL_HANDOFF_HOSTS = new Set([
  'accounts.google.com',
  'login.microsoftonline.com',
  'checkout.stripe.com',
  'billing.stripe.com',
]);
const METADATA_HOSTS = new Set([
  '169.254.169.254',
  '100.100.100.200',
  'metadata.google.internal',
  'fd00:ec2::254',
]);

/**
 * Validates and classifies a navigation target for the Native Isolated Browser Surface (#122 / #121).
 * Blocks dangerous schemes, cloud metadata endpoints, and Darkmatter's own loopback origin so
 * untrusted web content can never access privileged local transport, PTY, or Decapod endpoints.
 */
export function classifyBrowserNavigationUrl(rawInput, {
  darkmatterLoopbackPort = null,
  allowedLocalPreviewPorts = [],
} = {}) {
  const trimmed = String(rawInput || '').trim();
  if (!trimmed) {
    return { allowed: false, action: 'deny', reason: 'empty_url', normalizedUrl: '' };
  }

  let candidate = trimmed;
  if (!/^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(candidate)) {
    if (candidate.includes(' ') || !candidate.includes('.')) {
      candidate = `https://duckduckgo.com/?q=${encodeURIComponent(candidate)}`;
    } else {
      candidate = `https://${candidate}`;
    }
  }

  let parsed;
  try {
    parsed = new URL(candidate);
  } catch {
    return { allowed: false, action: 'deny', reason: 'malformed_url', normalizedUrl: '' };
  }

  const scheme = parsed.protocol.toLowerCase();
  if (BLOCKED_SCHEMES.has(scheme)) {
    return { allowed: false, action: 'deny', reason: 'blocked_scheme', normalizedUrl: '' };
  }
  if (scheme !== 'https:' && scheme !== 'http:') {
    return { allowed: false, action: 'deny', reason: 'unsupported_scheme', normalizedUrl: '' };
  }
  if (parsed.username || parsed.password) {
    return { allowed: false, action: 'deny', reason: 'embedded_credentials_denied', normalizedUrl: '' };
  }

  const host = parsed.hostname.toLowerCase();
  if (METADATA_HOSTS.has(host)) {
    return { allowed: false, action: 'deny', reason: 'metadata_endpoint_blocked', normalizedUrl: '' };
  }

  const isLoopback = host === '127.0.0.1' || host === 'localhost' || host === '::1' || host === '[::1]';
  const port = parsed.port ? Number(parsed.port) : (scheme === 'https:' ? 443 : 80);

  if (isLoopback) {
    if (darkmatterLoopbackPort && port === Number(darkmatterLoopbackPort)) {
      return { allowed: false, action: 'deny', reason: 'darkmatter_loopback_isolated', normalizedUrl: '' };
    }
    const allowedSet = new Set(allowedLocalPreviewPorts.map((p) => Number(p)));
    if (!allowedSet.has(port)) {
      return { allowed: false, action: 'deny', reason: 'private_localhost_blocked', normalizedUrl: '' };
    }
  } else if (scheme === 'http:') {
    return { allowed: false, action: 'deny', reason: 'cleartext_remote_http_denied', normalizedUrl: '' };
  }

  // OAuth / payment flows hand off to the system browser instead of embedding
  if (
    EXTERNAL_HANDOFF_HOSTS.has(host)
    || (host === 'github.com' && parsed.pathname.startsWith('/login'))
  ) {
    return { allowed: true, action: 'external_handoff', reason: 'auth_or_checkout_external_handoff', normalizedUrl: parsed.href };
  }

  return { allowed: true, action: 'embed_isolated', reason: 'ok', normalizedUrl: parsed.href };
}

/**
 * Native Isolated Browser Surface controller (#122 / #121).
 * In the packaged macOS host, drives an isolated secondary WKWebView (zero Darkmatter IPC bridges,
 * separate nonPersistent WebsiteDataStore). In browser/hosted mode, refuses arbitrary cross-origin
 * universal iframes and provides honest native-host status + explicit safe external-open fallback.
 */
export function createIsolatedBrowserController({
  nativeBridge = null,
  darkmatterLoopbackPort = null,
  allowedLocalPreviewPorts = [],
  onOpenExternal = null,
  onStateChange = null,
} = {}) {
  let seq = 0;
  const tabs = [];
  let activeTabId = null;
  let findQuery = '';
  let lastNotice = '';
  let visible = false;

  const isNativeIsolatedAvailable = Boolean(nativeBridge && typeof nativeBridge.postMessage === 'function');

  function emit(reason) {
    if (typeof onStateChange === 'function') {
      try { onStateChange(getState(), { reason }); } catch {}
    }
  }

  function sendNative(action, payload = {}) {
    if (!isNativeIsolatedAvailable) return false;
    try {
      nativeBridge.postMessage({ action, ...payload });
      return true;
    } catch {
      return false;
    }
  }

  function openTab(rawUrl = '', { title = '' } = {}) {
    if (!String(rawUrl || '').trim()) {
      const tabId = `btab_${++seq}`;
      const tab = {
        tabId,
        url: '',
        title: title || 'New Tab',
        loading: false,
        canGoBack: false,
        canGoForward: false,
        error: null,
        history: [],
        historyIndex: -1,
      };
      tabs.push(tab);
      activeTabId = tabId;
      emit('tab_opened');
      return { ok: true, external: false, tab };
    }
    const check = classifyBrowserNavigationUrl(rawUrl, { darkmatterLoopbackPort, allowedLocalPreviewPorts });
    if (!check.allowed) {
      lastNotice = `Navigation blocked (${check.reason}).`;
      emit('navigation_blocked');
      return { ok: false, reason: check.reason, tab: null };
    }
    if (check.action === 'external_handoff') {
      lastNotice = 'Authentication or checkout pages open in your default system browser for isolation.';
      openExternal(check.normalizedUrl);
      emit('external_handoff');
      return { ok: true, external: true, reason: check.reason, url: check.normalizedUrl };
    }

    const tabId = `btab_${++seq}`;
    const tab = {
      tabId,
      url: check.normalizedUrl,
      title: title || check.normalizedUrl,
      loading: isNativeIsolatedAvailable,
      canGoBack: false,
      canGoForward: false,
      error: null,
      history: [check.normalizedUrl],
      historyIndex: 0,
    };
    tabs.push(tab);
    activeTabId = tabId;
    lastNotice = isNativeIsolatedAvailable
      ? ''
      : 'Native isolated browser requires the packaged macOS host; use Open External to visit safely without cross-origin iframes.';
    if (isNativeIsolatedAvailable) {
      sendNative('openTab', { tabId, url: tab.url });
    }
    emit('tab_opened');
    return { ok: true, external: false, tab };
  }

  function navigate(rawUrl, tabId = activeTabId) {
    const tab = tabs.find((t) => t.tabId === tabId);
    if (!tab) return openTab(rawUrl);
    const check = classifyBrowserNavigationUrl(rawUrl, { darkmatterLoopbackPort, allowedLocalPreviewPorts });
    if (!check.allowed) {
      tab.error = `Blocked (${check.reason})`;
      lastNotice = tab.error;
      emit('navigation_blocked');
      return { ok: false, reason: check.reason };
    }
    if (check.action === 'external_handoff') {
      openExternal(check.normalizedUrl);
      emit('external_handoff');
      return { ok: true, external: true, reason: check.reason, url: check.normalizedUrl };
    }
    tab.url = check.normalizedUrl;
    tab.error = null;
    tab.loading = isNativeIsolatedAvailable;
    tab.history = tab.history.slice(0, tab.historyIndex + 1);
    tab.history.push(check.normalizedUrl);
    tab.historyIndex = tab.history.length - 1;
    tab.canGoBack = tab.historyIndex > 0;
    tab.canGoForward = false;
    if (isNativeIsolatedAvailable) {
      sendNative('navigate', { tabId: tab.tabId, url: tab.url });
    }
    emit('navigated');
    return { ok: true, tab };
  }

  function goBack(tabId = activeTabId) {
    const tab = tabs.find((t) => t.tabId === tabId);
    if (!tab || tab.historyIndex <= 0) return false;
    tab.historyIndex -= 1;
    tab.url = tab.history[tab.historyIndex];
    tab.canGoBack = tab.historyIndex > 0;
    tab.canGoForward = tab.historyIndex < tab.history.length - 1;
    sendNative('back', { tabId: tab.tabId });
    emit('navigated_back');
    return true;
  }

  function goForward(tabId = activeTabId) {
    const tab = tabs.find((t) => t.tabId === tabId);
    if (!tab || tab.historyIndex >= tab.history.length - 1) return false;
    tab.historyIndex += 1;
    tab.url = tab.history[tab.historyIndex];
    tab.canGoBack = tab.historyIndex > 0;
    tab.canGoForward = tab.historyIndex < tab.history.length - 1;
    sendNative('forward', { tabId: tab.tabId });
    emit('navigated_forward');
    return true;
  }

  function reload(tabId = activeTabId) {
    const tab = tabs.find((t) => t.tabId === tabId);
    if (!tab) return false;
    tab.loading = isNativeIsolatedAvailable;
    sendNative('reload', { tabId: tab.tabId });
    emit('reloaded');
    return true;
  }

  function findInPage(query, tabId = activeTabId) {
    findQuery = String(query || '');
    sendNative('find', { tabId, query: findQuery });
    emit('find_updated');
    return findQuery;
  }

  function closeTab(tabId) {
    const idx = tabs.findIndex((t) => t.tabId === tabId);
    if (idx < 0) return false;
    const [removed] = tabs.splice(idx, 1);
    sendNative('closeTab', { tabId: removed.tabId });
    if (activeTabId === removed.tabId) {
      activeTabId = tabs.length > 0 ? tabs[Math.max(0, idx - 1)].tabId : null;
      if (activeTabId) sendNative('activateTab', { tabId: activeTabId });
    }
    emit('tab_closed');
    return true;
  }

  function activateTab(tabId) {
    if (!tabs.some((t) => t.tabId === tabId)) return false;
    activeTabId = tabId;
    sendNative('activateTab', { tabId });
    emit('tab_activated');
    return true;
  }

  function syncBounds(rect) {
    if (!rect) return;
    sendNative('setBounds', {
      x: Math.round(Number(rect.left ?? rect.x) || 0),
      y: Math.round(Number(rect.top ?? rect.y) || 0),
      width: Math.max(0, Math.round(Number(rect.width) || 0)),
      height: Math.max(0, Math.round(Number(rect.height) || 0)),
      visible: Boolean(visible),
    });
  }

  function setVisible(next) {
    visible = Boolean(next);
    sendNative('setVisible', { visible });
    emit('visibility_changed');
  }

  function clearIsolatedData(reason = 'account_reset') {
    tabs.length = 0;
    activeTabId = null;
    findQuery = '';
    visible = false;
    sendNative('clearData', { reason });
    emit('data_cleared');
  }

  function openExternal(url) {
    const check = classifyBrowserNavigationUrl(url, { darkmatterLoopbackPort, allowedLocalPreviewPorts });
    if (!check.allowed) return false;
    if (isNativeIsolatedAvailable) {
      return sendNative('openExternal', { url: check.normalizedUrl });
    }
    if (typeof onOpenExternal === 'function') {
      onOpenExternal(check.normalizedUrl);
      return true;
    }
    return false;
  }

  function getState() {
    return {
      schemaVersion: BROWSER_SURFACE_SCHEMA,
      nativeIsolated: isNativeIsolatedAvailable,
      usesCrossOriginIframe: false, // Never uses arbitrary cross-origin iframes (#122/#121)
      grantsAuthority: false,
      visible,
      activeTabId,
      activeTab: tabs.find((t) => t.tabId === activeTabId) || null,
      tabs: tabs.map((t) => ({ ...t })),
      findQuery,
      notice: lastNotice,
    };
  }

  return Object.freeze({
    openTab,
    navigate,
    goBack,
    goForward,
    reload,
    findInPage,
    closeTab,
    activateTab,
    syncBounds,
    setVisible,
    clearIsolatedData,
    openExternal,
    getState,
  });
}
