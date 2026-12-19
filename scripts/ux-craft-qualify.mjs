import { spawn } from 'node:child_process';
import { mkdir, writeFile } from 'node:fs/promises';
import { join } from 'node:path';

const CHROME = '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
const TARGET_URL = process.env.DM_URL || 'http://127.0.0.1:18899/';
const OUT_DIR = process.env.OUT_DIR || '/tmp/dm88-audit';
const CDP_PORT = Number(process.env.CDP_PORT || 9231);

await mkdir(OUT_DIR, { recursive: true });

async function waitForHttp(url, timeoutMs = 15000) {
  const start = Date.now();
  while (Date.now() - start < timeoutMs) {
    try {
      const res = await fetch(url);
      if (res.ok) return true;
    } catch {}
    await new Promise(r => setTimeout(r, 200));
  }
  throw new Error(`Timed out waiting for ${url}`);
}

const userDataDir = join(OUT_DIR, '.chrome-profile');
await mkdir(userDataDir, { recursive: true });

const chrome = spawn(CHROME, [
  '--headless=new',
  '--disable-gpu',
  '--no-sandbox',
  `--remote-debugging-port=${CDP_PORT}`,
  `--user-data-dir=${userDataDir}`,
  'about:blank',
], { stdio: 'ignore' });

try {
  await waitForHttp(`http://127.0.0.1:${CDP_PORT}/json/list`, 15000);
  const tabs = await (await fetch(`http://127.0.0.1:${CDP_PORT}/json/list`)).json();
  const wsUrl = tabs[0].webSocketDebuggerUrl;

  const ws = new WebSocket(wsUrl);
  let msgId = 0;
  const pending = new Map();
  ws.onmessage = (ev) => {
    const msg = JSON.parse(ev.data);
    if (msg.id && pending.has(msg.id)) {
      const { resolve, reject } = pending.get(msg.id);
      pending.delete(msg.id);
      if (msg.error) reject(new Error(msg.error.message));
      else resolve(msg.result);
    }
  };
  await new Promise((resolve, reject) => {
    ws.onopen = resolve;
    ws.onerror = reject;
  });

  const send = (method, params = {}) => new Promise((resolve, reject) => {
    const id = ++msgId;
    pending.set(id, { resolve, reject });
    ws.send(JSON.stringify({ id, method, params }));
  });

  const evalJs = async (expression) => {
    const res = await send('Runtime.evaluate', { expression, returnByValue: true, awaitPromise: true });
    if (res.exceptionDetails) {
      throw new Error(`JS error: ${res.exceptionDetails.text || JSON.stringify(res.exceptionDetails)}`);
    }
    return res.result?.value;
  };

  const snap = async (name) => {
    const { data } = await send('Page.captureScreenshot', { format: 'png' });
    await writeFile(join(OUT_DIR, `${name}.png`), Buffer.from(data, 'base64'));
  };

  const auditDom = () => evalJs(`(() => {
    const parseColor = (str) => {
      const m = /rgba?\\((\\d+),\\s*(\\d+),\\s*(\\d+)(?:,\\s*([\\d.]+))?\\)/.exec(str || '');
      if (!m) return null;
      return { r: +m[1], g: +m[2], b: +m[3], a: m[4] === undefined ? 1 : +m[4] };
    };
    const lum = (c) => {
      const f = (v) => { v /= 255; return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4); };
      return 0.2126 * f(c.r) + 0.7152 * f(c.g) + 0.0722 * f(c.b);
    };
    const blend = (fg, bg) => ({
      r: Math.round(fg.r * fg.a + bg.r * (1 - fg.a)),
      g: Math.round(fg.g * fg.a + bg.g * (1 - fg.a)),
      b: Math.round(fg.b * fg.a + bg.b * (1 - fg.a)),
      a: 1,
    });
    const contrast = (fg, bg) => {
      const l1 = lum(fg), l2 = lum(bg);
      return Number(((Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05)).toFixed(2));
    };
    const effectiveBg = (el) => {
      const chain = [];
      let cur = el;
      while (cur && cur.nodeType === 1) {
        const c = parseColor(getComputedStyle(cur).backgroundColor);
        if (c && c.a > 0) chain.push(c);
        cur = cur.parentElement;
      }
      let base = { r: 7, g: 11, b: 19, a: 1 };
      for (let i = chain.length - 1; i >= 0; i--) {
        base = blend(chain[i], base);
      }
      return base;
    };

    const vw = window.innerWidth, vh = window.innerHeight;
    const isVisible = (el) => {
      const st = getComputedStyle(el);
      if (st.display === 'none' || st.visibility === 'hidden' || parseFloat(st.opacity) === 0) return false;
      const r = el.getBoundingClientRect();
      return r.width > 1 && r.height > 1;
    };

    const controls = [];
    const selector = 'button, a[href], [role="tab"], [role="button"], [role="menuitem"], select, input:not([type="hidden"])';
    for (const el of document.querySelectorAll(selector)) {
      if (!isVisible(el)) continue;
      const st = getComputedStyle(el);
      const r = el.getBoundingClientRect();
      const fg = parseColor(st.color);
      const bg = effectiveBg(el);
      const ratio = fg ? contrast(fg, bg) : null;
      const clipped = (el.scrollWidth > el.clientWidth + 2 && st.overflowX !== 'visible' && st.textOverflow !== 'ellipsis') ||
                      (el.scrollHeight > el.clientHeight + 2 && st.overflowY !== 'visible');
      const offscreen = r.right > vw + 1 || r.left < -1 || r.bottom > vh + 1 || r.top < -1;
      controls.push({
        tag: el.tagName.toLowerCase(),
        id: el.id || null,
        cls: (el.className && typeof el.className === 'string') ? el.className.trim().slice(0, 80) : null,
        text: (el.innerText || el.getAttribute('aria-label') || el.getAttribute('title') || '').trim().replace(/\\s+/g, ' ').slice(0, 48),
        w: Math.round(r.width),
        h: Math.round(r.height),
        x: Math.round(r.left),
        y: Math.round(r.top),
        bg: st.backgroundColor,
        color: st.color,
        border: st.borderColor,
        radius: st.borderRadius,
        fontSize: st.fontSize,
        lineHeight: st.lineHeight,
        pad: st.padding,
        contrast: ratio,
        clipped,
        offscreen,
      });
    }

    const overlays = [];
    for (const el of document.querySelectorAll('[role="dialog"], [role="menu"], [role="listbox"], [popover], .ws-popover, .ws-modal, .ws-dropdown, .ws-tooltip, .dm-modal, .dm-popover, .dm-dropdown, .dm-menu')) {
      if (!isVisible(el)) continue;
      const r = el.getBoundingClientRect();
      overlays.push({
        id: el.id || null,
        cls: (el.className && typeof el.className === 'string') ? el.className.trim().slice(0, 80) : null,
        rect: { x: Math.round(r.left), y: Math.round(r.top), w: Math.round(r.width), h: Math.round(r.height), right: Math.round(r.right), bottom: Math.round(r.bottom) },
        overflowsViewport: r.left < 0 || r.top < 0 || r.right > vw || r.bottom > vh,
        zIndex: getComputedStyle(el).zIndex,
      });
    }

    const bgBuckets = {};
    const heightBuckets = {};
    const radiusBuckets = {};
    const lowContrast = [];
    for (const c of controls) {
      bgBuckets[c.bg] = (bgBuckets[c.bg] || 0) + 1;
      heightBuckets[c.h] = (heightBuckets[c.h] || 0) + 1;
      radiusBuckets[c.radius] = (radiusBuckets[c.radius] || 0) + 1;
      if (c.contrast !== null && c.contrast < 4.5 && c.text) {
        lowContrast.push({ id: c.id, cls: c.cls, text: c.text, contrast: c.contrast, color: c.color, bg: c.bg });
      }
    }

    return {
      viewport: { vw, vh },
      docOverflowX: document.documentElement.scrollWidth > vw,
      theme: document.querySelector('.workspace-app')?.getAttribute('data-theme') || document.querySelector('.dm-root')?.getAttribute('data-theme') || 'default',
      totalVisibleControls: controls.length,
      distinctButtonBgs: Object.keys(bgBuckets).length,
      bgBuckets,
      heightBuckets,
      radiusBuckets,
      lowContrastCount: lowContrast.length,
      lowContrast: lowContrast.slice(0, 30),
      clippedControls: controls.filter(c => c.clipped).slice(0, 20),
      offscreenControls: controls.filter(c => c.offscreen).slice(0, 20),
      visibleOverlays: overlays,
      sampleControls: controls.slice(0, 40),
    };
  })()`);

  await send('Page.enable');
  await send('Runtime.enable');

  const results = {};

  // 1. Desktop Dark Default (1440x900)
  await send('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 2, mobile: false });
  await send('Page.navigate', { url: TARGET_URL });
  await new Promise(r => setTimeout(r, 2500));
  await snap('01_desktop_dark_default');
  results.desktop_dark_default = await auditDom();

  // 2. Open Source / Inspector / Drawers if buttons exist
  const tabIds = await evalJs(`Array.from(document.querySelectorAll('button[id]')).map(b => ({ id: b.id, text: (b.innerText||'').trim().slice(0, 30), visible: b.offsetParent !== null })).filter(b => b.visible)`);
  results.visible_button_ids = tabIds;

  // Try clicking Settings button if present
  const openedSettings = await evalJs(`(() => {
    const btn = document.querySelector('#btn-settings, #ws-settings-btn, button[aria-label*="Settings" i], button[title*="Settings" i]');
    if (!btn) return false;
    btn.click();
    return true;
  })()`);
  if (openedSettings) {
    await new Promise(r => setTimeout(r, 700));
    await snap('02_desktop_dark_settings');
    results.desktop_dark_settings = await auditDom();
    await evalJs(`document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))`);
    await new Promise(r => setTimeout(r, 300));
  }

  // Try clicking Source / History / Drawer buttons
  const openedSource = await evalJs(`(() => {
    const btn = document.querySelector('#tab-btn-source, #estate-rev, button[data-tab="source"], button[aria-label*="Source" i]');
    if (!btn) return false;
    btn.click();
    return true;
  })()`);
  if (openedSource) {
    await new Promise(r => setTimeout(r, 800));
    await snap('03_desktop_dark_source');
    results.desktop_dark_source = await auditDom();
  }

  // Try clicking Amnion button if present
  const openedAmnion = await evalJs(`(() => {
    const btn = document.querySelector('#tab-btn-amnion, #ws-amnion-toggle, button[aria-label*="Amnion" i], button[title*="Amnion" i]');
    if (!btn) return false;
    btn.click();
    return true;
  })()`);
  if (openedAmnion) {
    await new Promise(r => setTimeout(r, 800));
    await snap('04_desktop_dark_amnion');
    results.desktop_dark_amnion = await auditDom();
  }

  // 3. Switch to Light theme if toggle exists or set data-theme="light"
  await evalJs(`(() => {
    const root = document.querySelector('.workspace-app') || document.querySelector('.dm-root');
    if (root) root.setAttribute('data-theme', 'light');
  })()`);
  await new Promise(r => setTimeout(r, 500));
  await snap('05_desktop_light_default');
  results.desktop_light_default = await auditDom();

  // Restore dark theme
  await evalJs(`(() => {
    const root = document.querySelector('.workspace-app') || document.querySelector('.dm-root');
    if (root) root.setAttribute('data-theme', 'dark');
  })()`);

  // 4. Narrow viewport (390x844)
  await send('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 2, mobile: true });
  await new Promise(r => setTimeout(r, 800));
  await snap('06_mobile_dark_default');
  results.mobile_dark_default = await auditDom();

  // 5. Hosted Darkmatter baseline (read-only)
  await send('Emulation.setDeviceMetricsOverride', { width: 1440, height: 900, deviceScaleFactor: 2, mobile: false });
  await send('Page.navigate', { url: 'https://decapodlabs.ai/darkmatter/' });
  await new Promise(r => setTimeout(r, 2500));
  await snap('07_hosted_darkmatter');
  results.hosted_darkmatter = await auditDom();

  await writeFile(join(OUT_DIR, 'audit.json'), JSON.stringify(results, null, 2));
  console.log(JSON.stringify({
    outDir: OUT_DIR,
    desktop_dark_default: {
      totalVisibleControls: results.desktop_dark_default.totalVisibleControls,
      distinctButtonBgs: results.desktop_dark_default.distinctButtonBgs,
      lowContrastCount: results.desktop_dark_default.lowContrastCount,
      clippedCount: results.desktop_dark_default.clippedControls.length,
      offscreenCount: results.desktop_dark_default.offscreenControls.length,
      heightBuckets: results.desktop_dark_default.heightBuckets,
      radiusBuckets: results.desktop_dark_default.radiusBuckets,
    },
    desktop_light_default: {
      lowContrastCount: results.desktop_light_default.lowContrastCount,
      clippedCount: results.desktop_light_default.clippedControls.length,
    },
    mobile_dark_default: {
      docOverflowX: results.mobile_dark_default.docOverflowX,
      offscreenCount: results.mobile_dark_default.offscreenControls.length,
      clippedCount: results.mobile_dark_default.clippedControls.length,
    },
    hosted_darkmatter: {
      totalVisibleControls: results.hosted_darkmatter.totalVisibleControls,
      lowContrastCount: results.hosted_darkmatter.lowContrastCount,
      clippedCount: results.hosted_darkmatter.clippedControls.length,
    },
    visible_button_ids: results.visible_button_ids.slice(0, 30),
  }, null, 2));

  ws.close();
} finally {
  chrome.kill('SIGTERM');
}
