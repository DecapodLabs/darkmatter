import { parseComparison, comparisonAnchor, resolveCustodyNavigationTarget, matrixCellRecord, verificationFact } from './workspace_substrate.js';










import {
  contributionActivity,
  SCALAR_FIELDS, SCALAR_FIELD_BY_ID, DEFAULT_VIEW_FILTERS, isTestModuleId, matchesWorkspaceSourceRead, stripCanonicalPrefix, workspaceSourceRecord,
  createKineticPulseController,
  createMachinedCopyBar,
  copyTextWithFallback,
} from './workspace_substrate.js';





function el(tag, className = '', text = null) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== null && text !== undefined) node.textContent = String(text);
  return node;
}

function getPalette(theme) {
  if (theme === 'light') {
    return {
      isLight: true,
      bg: '#f5f2ea',
      bgPanel: '#faf8f3',
      bgSubtle: '#ede8dc',
      gridLine: 'rgba(20, 27, 41, 0.08)',
      gridStrong: 'rgba(20, 27, 41, 0.16)',
      diagBg: 'rgba(20, 27, 41, 0.045)',
      text: '#141b29',
      textMuted: '#536178',
      textFaint: 'rgba(20, 27, 41, 0.42)',
      acyclic: '#0e7c7b',
      acyclicFill: (t) => `rgba(14, 124, 123, ${(0.22 + 0.64 * t).toFixed(3)})`,
      scc: '#c92a3e',
      sccFill: (t) => `rgba(201, 42, 62, ${(0.58 + 0.36 * t).toFixed(3)})`,
      sccHalo: 'rgba(201, 42, 62, 0.18)',
      sdp: '#b86b0e',
      sdpFill: (t) => `rgba(184, 107, 14, ${(0.38 + 0.48 * t).toFixed(3)})`,
      violet: '#6d28d9',
      violetSoft: 'rgba(109, 40, 217, 0.14)',
      emerald: '#15803d',
      emeraldSoft: 'rgba(21, 128, 61, 0.16)',
      cyan: '#0369a1',
      cyanSoft: 'rgba(3, 105, 161, 0.14)',
      amber: '#b4690e',
      slate: '#64748b',
      crosshair: 'rgba(14, 124, 123, 0.09)',
      crosshairHover: 'rgba(14, 124, 123, 0.16)',
      hoverStroke: '#0e7c7b',
      selectStroke: '#141b29',
      contourMinor: 'rgba(20, 27, 41, 0.24)',
      contourMajor: 'rgba(20, 27, 41, 0.56)',
      gradientVec: 'rgba(20, 27, 41, 0.28)',
      gold: '#9a6700',
      vermilion: '#c23620',
      vermilionSoft: 'rgba(194, 54, 32, 0.20)',
    };
  }
  return {
    isLight: false,
    bg: '#070709',
    bgPanel: '#0c0c0f',
    bgSubtle: '#121216',
    gridLine: 'rgba(255, 255, 255, 0.08)',
    gridStrong: 'rgba(255, 255, 255, 0.18)',
    diagBg: 'rgba(255, 255, 255, 0.045)',
    text: '#f4f4f6',
    textMuted: '#9898a3',
    textFaint: 'rgba(244, 244, 246, 0.38)',
    acyclic: '#38bdf8',
    acyclicFill: (t) => `rgba(56, 189, 248, ${(0.24 + 0.62 * t).toFixed(3)})`,
    scc: '#f45b69',
    sccFill: (t) => `rgba(244, 91, 105, ${(0.64 + 0.32 * t).toFixed(3)})`,
    sccHalo: 'rgba(244, 91, 105, 0.22)',
    sdp: '#eab054',
    sdpFill: (t) => `rgba(234, 176, 84, ${(0.40 + 0.48 * t).toFixed(3)})`,
    violet: '#a78bfa',
    violetSoft: 'rgba(167, 139, 250, 0.18)',
    emerald: '#4ade80',
    emeraldSoft: 'rgba(74, 222, 128, 0.16)',
    cyan: '#45d3c5',
    cyanSoft: 'rgba(69, 211, 197, 0.16)',
    amber: '#eab054',
    slate: '#64748b',
    crosshair: 'rgba(240, 91, 55, 0.09)',
    crosshairHover: 'rgba(240, 91, 55, 0.16)',
    hoverStroke: '#f05b37',
    selectStroke: '#f8fafc',
    contourMinor: 'rgba(226, 238, 252, 0.22)',
    contourMajor: 'rgba(226, 238, 252, 0.54)',
    gradientVec: 'rgba(226, 238, 252, 0.24)',
    gold: '#eab054',
    vermilion: '#f05b37',
    vermilionSoft: 'rgba(240, 91, 55, 0.24)',
  };
}

function postureColor(posture, pal) {
  if (posture === 'verified_current') return pal.emerald;
  if (posture === 'proven_stale') return pal.amber;
  if (posture === 'intended_unobserved') return pal.violet;
  return pal.cyan;
}

function truncateText(str, maxChars) {
  const s = String(str || '');
  if (s.length <= maxChars) return s;
  if (maxChars <= 5) return s.slice(0, maxChars);
  const parts = s.split('/');
  if (parts.length >= 2) {
    const tail = parts[parts.length - 1];
    if (tail.length + 3 <= maxChars) {
      return `../${tail}`;
    }
  }
  return `${s.slice(0, maxChars - 1)}…`;
}

function setupHiDPICanvas(canvas, width, height) {
  const dpr = Math.min(2, window.devicePixelRatio || 1);
  const w = Math.max(120, Math.floor(width));
  const h = Math.max(120, Math.floor(height));
  if (canvas.width !== Math.floor(w * dpr) || canvas.height !== Math.floor(h * dpr)) {
    canvas.width = Math.floor(w * dpr);
    canvas.height = Math.floor(h * dpr);
  }
  canvas.style.width = `${w}px`;
  canvas.style.height = `${h}px`;
  const ctx = canvas.getContext('2d');
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  return { ctx, w, h, dpr };
}

function hoveredCompId(store) {
  const h = store.hoveredSubject;
  if (!h) return null;
  if (h.kind === 'component_node' || h.kind === 'scalar_field_locus') return stripCanonicalPrefix(h.id);
  return null;
}

function hoveredEdgeEndpoints(store) {
  const h = store.hoveredSubject;
  if (!h) return null;
  if (h.kind === 'dependency_edge' || h.kind === 'scc_cycle' || h.kind === 'sdp_violation' || h.kind === 'matrix_cell') {
    const raw = String(h.id || '');
    const arrow = raw.indexOf('->');
    if (arrow > 0) {
      const from = stripCanonicalPrefix(raw.slice(0, arrow));
      const rest = raw.slice(arrow + 2);
      const colon = rest.indexOf(':');
      const to = stripCanonicalPrefix(colon > 0 ? rest.slice(0, colon) : rest);
      return { from, to };
    }
  }
  return null;
}

function selectedCompId(store) {
  const r = store.selectedRecord;
  if (!r) return null;
  if (r.metadata?.shortId) return stripCanonicalPrefix(r.metadata.shortId);
  if (r.metadata?.componentId) return stripCanonicalPrefix(r.metadata.componentId);
  return null;
}

function buildComponentRecord(model, comp, paneId, repr, extra = {}) {
  return {
    primitive_id: `${extra.kind || 'component_node'}:${paneId}:${comp.shortId}`,
    primitive_kind: extra.kind || 'component_node',
    title: extra.title || comp.shortId,
    subtitle: extra.subtitle || `${comp.layer} · ${comp.fileCount} files`,
    subject_refs: [
      `component:${comp.shortId}`,
      `repo:${model.repository}`,
      `rev:${model.headShort}`,
      ...(extra.extraRefs || []),
    ],
    revision_clock: {
      source_rev: model.headSha,
      governance_rev: comp.binding?.revision_sha || null,
      source_clock: comp.lastTouchedClock || model.extractedAt,
      governance_clock: comp.binding ? model.extractedAt : null,
    },
    derivation: extra.derivation || {
      formula_or_method: `Direct component projection in ${repr} representation`,
      parameters: { ca: comp.ca, ce: comp.ce, instability: comp.instability, cb_dir: comp.cb_dir },
      is_computed_representation: false,
    },
    epistemic_class: extra.epistemic_class || comp.fourRealityPosture,
    coverage_and_limits:
      extra.coverage_and_limits ||
      'Static committed module boundary at HEAD; static dependency metrics do not imply runtime call frequencies.',
    summary_facts: extra.summary_facts || [
      `Files: ${comp.fileCount} | Size: ${(comp.sourceBytes / 1024).toFixed(1)} KB | Layer: ${comp.layer}`,
      `Coupling: Ca=${comp.ca}, Ce=${comp.ce}, I=${comp.instability === null ? 'n/a' : comp.instability.toFixed(2)}, C_B=${comp.cb_dir.toFixed(4)}`,
      `Posture: ${comp.fourRealityPosture} | Tarjan SCC: ${comp.inScc ? comp.sccMembers.join(', ') : 'acyclic'}`,
    ],
    representation: repr,
    pane_id: paneId,
    drilldown_available: { isolate_neighborhood: true, open_source: true, amnion: true },
    metadata: {
      shortId: comp.shortId,
      componentId: comp.shortId,
      communityId: comp.communityId,
      ...(extra.metadata || {}),
    },
  };
}





function displayUnavailableHistoricalProjection(stage, canvas, bar, theme, label) {
  const rect = stage.getBoundingClientRect();
  const { ctx, w, h } = setupHiDPICanvas(canvas, rect.width, rect.height);
  ctx.fillStyle = getPalette(theme).bg;
  ctx.fillRect(0, 0, w, h);
  if (bar.textContent !== label) {
    const status = el('span', 'planar-stat-pill', label);
    status.setAttribute('role', 'status');
    bar.replaceChildren(status);
  }
}

function createMatrixView(containerEl, store, paneId) {
  const root = el('div', 'planar-root planar-matrix');
  const bar = el('div', 'planar-subbar');
  const stage = el('div', 'planar-canvas-wrap');
  const canvas = el('canvas', 'planar-canvas');
  const tip = el('div', 'planar-hover-tip hidden');
  stage.appendChild(canvas);
  stage.appendChild(tip);
  root.appendChild(bar);
  root.appendChild(stage);
  containerEl.replaceChildren(root);

  let layoutState = null;
  let renderedCount = 0;
  let lastOrderKey = '';
  let cellPickMap = new Map();
  let rowPickMap = new Map();
  let localHover = null;
  let lastPulseKey = '';
  const matrixPulse = createKineticPulseController({
    durationMs: 1250,
    onFrame: () => draw(),
  });

  function registerPrimitives(model, order, historical) {
    store.registry.clearPane(paneId);
    cellPickMap = new Map();
    rowPickMap = new Map();
    renderedCount = 0;

    for (let i = 0; i < order.orderedIds.length; i++) {
      const cid = order.orderedIds[i];
      const comp = model.compById.get(cid);
      const record = historical
        ? store.historicalMatrixRecord(paneId, 'component_node', cid, historical)
        : comp && buildComponentRecord(model, comp, paneId, 'matrix', {
          subtitle: `DSM Row ${i + 1} · Layer ${order.layerOfId.get(cid) ?? 0} · ${comp.fileCount} files`,
          derivation: {
            formula_or_method: 'Tarjan Condensation-DAG topological ordering for Design Structure Matrix',
            parameters: { dsm_index: i, dag_layer: order.layerOfId.get(cid) ?? 0, in_scc: comp.inScc },
            is_computed_representation: false,
          },
          metadata: { dsmIndex: i },
        });
      if (!record) continue;
      const pickId = store.registry.register(record);
      store.registry.markRendered(pickId);
      rowPickMap.set(cid, pickId);
      renderedCount++;
    }

    for (const cell of order.cells) {
      if (historical) {
        const record = store.historicalMatrixRecord(paneId, 'matrix_cell', cell.historicalId, historical);
        if (!record) continue;
        const pickId = store.registry.register(record);
        store.registry.markRendered(pickId);
        cellPickMap.set(cell.key, pickId);
        renderedCount++;
        continue;
      }
      const pickId = store.registry.register(matrixCellRecord(cell, model, paneId));
      store.registry.markRendered(pickId);
      cellPickMap.set(cell.key, pickId);
      renderedCount++;
    }
  }

  function renderSubbar(slice, order, historical) {
    bar.replaceChildren();
    const left = el('div', 'planar-subbar-group');
    left.appendChild(el('span', 'planar-stat-pill accent', `Dependency Matrix · ${order.orderedIds.length}x${order.orderedIds.length}`));
    left.appendChild(el('span', 'planar-stat-pill', `${order.cells.length} links`));
    if (historical) {
      left.appendChild(el('span', 'planar-stat-pill', `${historical.hypothetical ? 'Simulated' : 'Observed'} · ${historical.revision.slice(0, 8)}`));
    }
    if (order.cycleCellCount > 0) {
      left.appendChild(el('span', 'planar-stat-pill danger', `${order.cycleCellCount} cells in import cycles`));
    } else if (!historical) {
      left.appendChild(el('span', 'planar-stat-pill ok', 'No import cycles'));
    }
    const sdpCount = order.cells.filter((c) => c.isSdp).length;
    if (sdpCount > 0) {
      left.appendChild(el('span', 'planar-stat-pill warn', `${sdpCount} fragile`));
    }
    if (slice.is_hypothetical) {
      left.appendChild(el('span', 'planar-stat-pill violet', `Simulation · ${slice.cutEdges.length} cut`));
    }
    bar.appendChild(left);

    const legend = el('div', 'planar-legend');
    const items = [
      ['acyclic', 'Dependency'],
      ['scc', 'Cycle'],
    ];
    if (!historical) items.push(['sdp', 'Fragile link']);
    for (const [cls, label] of items) {
      const it = el('span', 'planar-legend-item');
      it.appendChild(el('i', `legend-swatch ${cls}`));
      it.appendChild(document.createTextNode(label));
      legend.appendChild(it);
    }
    bar.appendChild(legend);
  }

  function draw() {
    const model = store.model;
    const pane = store.getPane(paneId);
    if (!model || !pane) return;
    const historical = pane.epochId ? store.getPaneHistoricalMatrix(paneId) : null;
    if (pane.epochId && historical?.status !== 'observed') {
      if (lastOrderKey) store.registry.clearPane(paneId);
      lastOrderKey = '';
      layoutState = null;
      cellPickMap.clear();
      rowPickMap.clear();
      renderedCount = 0;
      localHover = null;
      tip.classList.add('hidden');
      displayUnavailableHistoricalProjection(stage, canvas, bar, store.theme,
        historical?.status === 'loading' ? 'Loading historical dependencies' : 'Historical dependency matrix unavailable');
      return;
    }
    const slice = store.getSlice(pane.sliceId);
    if (!slice) return;
    const order = historical?.order || store.getTarjanOrder(slice.id);
    if (!order) return;

    const orderKey = JSON.stringify([model.repoKey, model.headSha, historical?.revision, slice.id,
      order.orderedIds.length, order.cells.length]);
    if (orderKey !== lastOrderKey) {
      localHover = null;
      tip.classList.add('hidden');
      registerPrimitives(model, order, historical);
      renderSubbar(slice, order, historical);
      lastOrderKey = orderKey;
    }

    const rect = stage.getBoundingClientRect();
    const { ctx, w, h } = setupHiDPICanvas(canvas, rect.width, rect.height);
    const pal = getPalette(store.theme);

    ctx.fillStyle = pal.bg;
    ctx.fillRect(0, 0, w, h);

    const n = order.orderedIds.length;
    if (n === 0) {
      ctx.fillStyle = pal.textMuted;
      ctx.font = '500 14px -apple-system, BlinkMacSystemFont, "Inter", sans-serif';
      ctx.textAlign = 'center';
      ctx.fillText(historical ? 'No observed components at this revision.' : 'Active slice contains 0 components (mathematically empty set).', w * 0.5, h * 0.48);
      ctx.font = '12px ui-monospace, Menlo, monospace';
      ctx.fillStyle = pal.textFaint;
      ctx.fillText(slice.expression || '', w * 0.5, h * 0.48 + 24);
      layoutState = null;
      return;
    }


    const labelW = Math.min(200, Math.max(96, Math.min(w * 0.27, n <= 16 ? 184 : 148)));
    const topH = Math.min(132, Math.max(66, Math.min(h * 0.24, n <= 18 ? 116 : 92)));
    const padR = 24;
    const padB = 26;
    const availW = Math.max(80, w - labelW - padR);
    const availH = Math.max(80, h - topH - padB);
    const gridSide = Math.min(availW, availH);
    const cellSize = gridSide / n;
    const ox = Math.floor(labelW + (availW - gridSide) * 0.5);
    const oy = Math.floor(topH + (availH - gridSide) * 0.5);

    layoutState = { ox, oy, cellSize, n, gridSide, order };


    const extComp = hoveredCompId(store);
    const extEdge = hoveredEdgeEndpoints(store);
    const selComp = selectedCompId(store);
    const selMeta = store.selectedRecord?.metadata || null;

    let activeRow = localHover?.row ?? -1;
    let activeCol = localHover?.col ?? -1;
    if (activeRow < 0 && activeCol < 0 && extEdge) {
      const r = order.indexById.get(extEdge.from);
      const c = order.indexById.get(extEdge.to);
      if (r !== undefined) activeRow = r;
      if (c !== undefined) activeCol = c;
    } else if (activeRow < 0 && activeCol < 0 && extComp) {
      const idx = order.indexById.get(extComp);
      if (idx !== undefined) {
        activeRow = idx;
        activeCol = idx;
      }
    }

    let selRow = -1;
    let selCol = -1;
    if (selMeta?.from && selMeta?.to) {
      selRow = order.indexById.get(selMeta.from) ?? -1;
      selCol = order.indexById.get(selMeta.to) ?? -1;
    } else if (selComp) {
      const idx = order.indexById.get(selComp);
      if (idx !== undefined) {
        selRow = idx;
        selCol = idx;
      }
    }


    ctx.fillStyle = pal.bgPanel;
    ctx.fillRect(ox, oy, gridSide, gridSide);


    ctx.save();
    ctx.beginPath();
    ctx.moveTo(ox, oy);
    ctx.lineTo(ox + gridSide, oy);
    ctx.lineTo(ox + gridSide, oy + gridSide);
    ctx.closePath();
    ctx.fillStyle = pal.isLight ? 'rgba(201, 42, 62, 0.024)' : 'rgba(244, 91, 105, 0.032)';
    ctx.fill();
    ctx.restore();


    if (activeRow >= 0 && activeRow < n) {
      ctx.fillStyle = pal.crosshairHover;
      ctx.fillRect(ox, oy + activeRow * cellSize, gridSide, cellSize);
    }
    if (activeCol >= 0 && activeCol < n) {
      ctx.fillStyle = pal.crosshairHover;
      ctx.fillRect(ox + activeCol * cellSize, oy, cellSize, gridSide);
    }


    for (let i = 0; i < n; i++) {
      const x = ox + i * cellSize;
      const y = oy + i * cellSize;
      ctx.fillStyle = pal.diagBg;
      ctx.fillRect(x, y, cellSize, cellSize);

      const comp = historical ? historical.components.get(order.orderedIds[i]) : model.compById.get(order.orderedIds[i]);
      if (comp) {
        const cx = x + cellSize * 0.5;
        const cy = y + cellSize * 0.5;
        const r = Math.max(2, Math.min(cellSize * 0.24, 5.5));
        ctx.beginPath();
        ctx.arc(cx, cy, r, 0, Math.PI * 2);
        ctx.fillStyle = historical ? pal.textMuted : postureColor(comp.fourRealityPosture, pal);
        ctx.fill();
        if (comp.isGoverned && cellSize >= 10) {
          ctx.beginPath();
          ctx.arc(cx, cy, r + 2.2, 0, Math.PI * 2);
          ctx.strokeStyle = pal.gold;
          ctx.lineWidth = 1.25;
          ctx.stroke();
        }
      }
    }


    ctx.strokeStyle = pal.gridLine;
    ctx.lineWidth = 1;
    ctx.beginPath();
    for (let i = 0; i <= n; i++) {
      const p = Math.round(i * cellSize) + 0.5;
      ctx.moveTo(ox + p, oy);
      ctx.lineTo(ox + p, oy + gridSide);
      ctx.moveTo(ox, oy + p);
      ctx.lineTo(ox + gridSide, oy + p);
    }
    ctx.stroke();


    ctx.strokeStyle = pal.gridStrong;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(ox, oy);
    ctx.lineTo(ox + gridSide, oy + gridSide);
    ctx.stroke();


    for (const blk of order.sccBlocks) {
      const bx = ox + blk.startIndex * cellSize;
      const by = oy + blk.startIndex * cellSize;
      const bs = blk.size * cellSize;
      ctx.save();
      ctx.fillStyle = pal.sccHalo;
      ctx.fillRect(bx, by, bs, bs);
      ctx.strokeStyle = pal.scc;
      ctx.lineWidth = 1.6;
      ctx.setLineDash([4, 3]);
      ctx.strokeRect(bx + 0.5, by + 0.5, bs - 1, bs - 1);
      ctx.restore();
    }


    if (slice.is_hypothetical && slice.cutEdges.length > 0) {
      for (const ce of slice.cutEdges) {
        const r = order.indexById.get(ce.from);
        const c = order.indexById.get(ce.to);
        if (r === undefined || c === undefined) continue;
        const x = ox + c * cellSize;
        const y = oy + r * cellSize;
        const m = Math.max(2, cellSize * 0.16);
        ctx.save();
        ctx.fillStyle = pal.violetSoft;
        ctx.fillRect(x + 1, y + 1, cellSize - 2, cellSize - 2);
        ctx.strokeStyle = pal.violet;
        ctx.lineWidth = 1.8;
        ctx.beginPath();
        ctx.moveTo(x + m, y + m);
        ctx.lineTo(x + cellSize - m, y + cellSize - m);
        ctx.moveTo(x + cellSize - m, y + m);
        ctx.lineTo(x + m, y + cellSize - m);
        ctx.stroke();
        ctx.restore();
      }
    }


    const maxWeight = Math.max(1, ...order.cells.map((c) => c.weight));
    const padCell = Math.max(1.2, Math.min(3.2, cellSize * 0.14));
    for (const cell of order.cells) {
      const x = ox + cell.col * cellSize + padCell;
      const y = oy + cell.row * cellSize + padCell;
      const s = Math.max(2.5, cellSize - padCell * 2);
      const t = Math.min(1, Math.log2(cell.weight + 1) / Math.log2(maxWeight + 2));

      if (cell.isScc) {

        if (cell.isAboveDiagonal) {
          ctx.fillStyle = pal.sccHalo;
          ctx.fillRect(x - 1.5, y - 1.5, s + 3, s + 3);
        }
        ctx.fillStyle = pal.sccFill(t);
        ctx.fillRect(x, y, s, s);
        if (cell.isSdp && s >= 6) {

          ctx.fillStyle = pal.sdp;
          ctx.beginPath();
          ctx.moveTo(x + s, y);
          ctx.lineTo(x + s, y + s * 0.48);
          ctx.lineTo(x + s * 0.52, y);
          ctx.closePath();
          ctx.fill();
        }
      } else if (cell.isSdp) {
        ctx.fillStyle = pal.sdpFill(t);
        ctx.fillRect(x, y, s, s);
      } else {
        ctx.fillStyle = pal.acyclicFill(t);
        ctx.fillRect(x, y, s, s);
      }

      if (cell.row === activeRow && cell.col === activeCol) {
        ctx.strokeStyle = pal.hoverStroke;
        ctx.lineWidth = 2;
        ctx.strokeRect(x - 1, y - 1, s + 2, s + 2);
      }
      if (cell.row === selRow && cell.col === selCol) {
        ctx.strokeStyle = pal.selectStroke;
        ctx.lineWidth = 2;
        ctx.strokeRect(x - 1, y - 1, s + 2, s + 2);
      }
    }


    ctx.strokeStyle = pal.gridStrong;
    ctx.lineWidth = 1;
    ctx.strokeRect(ox + 0.5, oy + 0.5, gridSide - 1, gridSide - 1);

    const cycleComponents = historical?.cycleComponents;


    const fontSize = Math.max(8.5, Math.min(11.5, cellSize * 0.68));
    const labelStride = cellSize < 10.5 ? 2 : 1;
    const maxChars = n > 32 ? 18 : n > 18 ? 22 : 26;
    ctx.font = `500 ${fontSize}px ui-monospace, "SF Mono", Menlo, monospace`;
    const charWidth = ctx.measureText('0').width;
    const rowWidth = Math.max(1, ox - 14);
    const rowChars = Math.min(maxChars, Math.floor(rowWidth / charWidth));
    const angle = Math.PI * 0.24;


    ctx.textBaseline = 'middle';
    ctx.textAlign = 'right';
    for (let i = 0; i < n; i++) {
      const isHot = i === activeRow || i === selRow;
      if (!isHot && i % labelStride !== 0) continue;
      const cid = order.orderedIds[i];
      const inCycle = cycleComponents ? cycleComponents.has(cid) : model.compById.get(cid)?.inScc;
      const y = oy + (i + 0.5) * cellSize;
      ctx.fillStyle = isHot
        ? pal.text
        : inCycle
          ? pal.scc
          : pal.textMuted;
      ctx.fillText(truncateText(cid, rowChars), ox - 8, y, rowWidth);
    }


    ctx.textBaseline = 'middle';
    ctx.textAlign = 'left';
    for (let j = 0; j < n; j++) {
      const isHot = j === activeCol || j === selCol;
      if (!isHot && j % labelStride !== 0) continue;
      const cid = order.orderedIds[j];
      const inCycle = cycleComponents ? cycleComponents.has(cid) : model.compById.get(cid)?.inScc;
      const x = ox + (j + 0.5) * cellSize;
      ctx.save();
      ctx.translate(x, oy - 7);
      ctx.rotate(-angle);
      ctx.fillStyle = isHot
        ? pal.text
        : inCycle
          ? pal.scc
          : pal.textMuted;
      const columnWidth = Math.max(1, Math.min((w - x - 6) / Math.cos(angle), (oy - 16) / Math.sin(angle)));
      const columnChars = Math.min(18, maxChars, Math.floor(columnWidth / charWidth));
      ctx.fillText(truncateText(cid, columnChars), 0, 0, columnWidth);
      ctx.restore();
    }


    ctx.fillStyle = pal.textFaint;
    ctx.font = '600 9.5px -apple-system, BlinkMacSystemFont, "Inter", sans-serif';
    ctx.textAlign = 'left';
    ctx.textBaseline = 'bottom';
    ctx.fillText('ROWS: CONSUMER (FROM) · COLS: PROVIDER (TO)', ox, oy + gridSide + 18);

    const pulseKey = selRow >= 0 && selCol >= 0 ? `${selRow}:${selCol}` : '';
    if (pulseKey !== lastPulseKey) {
      lastPulseKey = pulseKey;
      if (pulseKey) matrixPulse.trigger(pulseKey);
      else matrixPulse.stop();
    }
    const pState = matrixPulse.getState();
    if (pState.active && selRow >= 0 && selCol >= 0) {
      const cx = ox + (selCol + 0.5) * cellSize;
      const cy = oy + (selRow + 0.5) * cellSize;
      ctx.save();
      for (const pkt of pState.packets) {
        const pxRow = ox + (cx - ox) * pkt.t;
        const pyCol = oy + (cy - oy) * pkt.t;
        ctx.fillStyle = pal.vermilion;
        ctx.globalAlpha = 0.85 * pkt.alpha;
        ctx.beginPath();
        ctx.arc(pxRow, cy, Math.max(2.4, Math.min(4.2, cellSize * 0.22)), 0, Math.PI * 2);
        ctx.fill();
        ctx.fillStyle = pal.emerald;
        ctx.beginPath();
        ctx.arc(cx, pyCol, Math.max(2.4, Math.min(4.2, cellSize * 0.22)), 0, Math.PI * 2);
        ctx.fill();
      }
      if (pState.ringAlpha > 0.01) {
        ctx.strokeStyle = pal.vermilion;
        ctx.lineWidth = 1.75;
        ctx.globalAlpha = 0.72 * pState.ringAlpha;
        ctx.beginPath();
        ctx.arc(cx, cy, Math.max(6, cellSize * 0.55) * pState.ringScale, 0, Math.PI * 2);
        ctx.stroke();
      }
      ctx.restore();
    }
  }

  function hitTest(clientX, clientY) {
    if (!layoutState) return null;
    const rect = canvas.getBoundingClientRect();
    const x = clientX - rect.left;
    const y = clientY - rect.top;
    const { ox, oy, cellSize, n, gridSide, order } = layoutState;


    if (x >= ox && x <= ox + gridSide && y >= oy && y <= oy + gridSide) {
      const col = Math.min(n - 1, Math.max(0, Math.floor((x - ox) / cellSize)));
      const row = Math.min(n - 1, Math.max(0, Math.floor((y - oy) / cellSize)));
      const cell = order.cells.find((c) => c.row === row && c.col === col) || null;
      return { zone: 'grid', row, col, cell, x, y };
    }

    if (x < ox && x >= 0 && y >= oy && y <= oy + gridSide) {
      const row = Math.min(n - 1, Math.max(0, Math.floor((y - oy) / cellSize)));
      return { zone: 'row', row, col: row, cell: null, x, y };
    }

    if (x >= ox && x <= ox + gridSide && y < oy && y >= 0) {
      const col = Math.min(n - 1, Math.max(0, Math.floor((x - ox) / cellSize)));
      return { zone: 'col', row: col, col, cell: null, x, y };
    }
    return null;
  }

  function showTip(hit) {
    if (!hit || !layoutState) {
      tip.classList.add('hidden');
      return;
    }
    const { order } = layoutState;
    const rowId = order.orderedIds[hit.row];
    const colId = order.orderedIds[hit.col];
    if (hit.cell) {
      const tag = hit.cell.isScc ? 'IN CYCLE' : hit.cell.isSdp ? 'SDP VIOLATION' : 'ACYCLIC';
      tip.textContent = `${rowId} -> ${colId} · w=${hit.cell.weight} · ${tag}`;
    } else if (hit.row === hit.col) {
      tip.textContent = `${rowId} (click to inspect component)`;
    } else {
      tip.textContent = `${rowId} -> ${colId} · no direct static edge`;
    }
    tip.classList.remove('hidden');
    const tx = Math.min(stage.clientWidth - 260, Math.max(10, hit.x + 14));
    const ty = Math.min(stage.clientHeight - 36, Math.max(10, hit.y - 28));
    tip.style.transform = `translate(${tx}px, ${ty}px)`;
  }

  function onPointerMove(e) {
    const hit = hitTest(e.clientX, e.clientY);
    if (!hit) {
      if (localHover) {
        localHover = null;
        tip.classList.add('hidden');
        store.setHover(null);
        draw();
      }
      return;
    }
    localHover = { row: hit.row, col: hit.col };
    showTip(hit);
    const { order } = layoutState;
    if (hit.cell) {
      store.setHover({
        kind: 'matrix_cell',
        id: `${hit.cell.from}->${hit.cell.to}`,
        label: `${hit.cell.from} -> ${hit.cell.to}`,
        fromPaneId: paneId,
      });
    } else {
      const cid = order.orderedIds[hit.zone === 'col' ? hit.col : hit.row];
      if (cid) {
        store.setHover({ kind: 'component_node', id: cid, label: cid, fromPaneId: paneId });
      }
    }
    draw();
  }

  function onPointerLeave() {
    localHover = null;
    tip.classList.add('hidden');
    if (store.hoveredSubject?.fromPaneId === paneId) {
      store.setHover(null);
    }
    draw();
  }

  function onClick(e) {
    store.setActivePane(paneId);
    const hit = hitTest(e.clientX, e.clientY);
    if (!hit || !layoutState) return;
    if (hit.cell) {
      const pickId = cellPickMap.get(hit.cell.key);
      const rec = pickId ? store.registry.resolve(pickId) : null;
      if (rec) store.selectRecord(rec);
      return;
    }
    const cid = layoutState.order.orderedIds[hit.zone === 'col' ? hit.col : hit.row];
    const pickId = cid ? rowPickMap.get(cid) : null;
    const rec = pickId ? store.registry.resolve(pickId) : null;
    if (rec) store.selectRecord(rec);
  }

  canvas.addEventListener('pointermove', onPointerMove);
  canvas.addEventListener('pointerleave', onPointerLeave);
  canvas.addEventListener('click', onClick);

  const ro = new ResizeObserver(() => draw());
  ro.observe(stage);

  draw();

  return {
    update: () => draw(),
    resize: () => draw(),
    destroy: () => {
      matrixPulse.destroy();
      ro.disconnect();
      canvas.removeEventListener('pointermove', onPointerMove);
      canvas.removeEventListener('pointerleave', onPointerLeave);
      canvas.removeEventListener('click', onClick);
      store.registry.clearPane(paneId);
    },
    getMetrics: () => ({
      paneId,
      representation: 'matrix',
      width: stage.clientWidth,
      height: stage.clientHeight,
      matrixOrder: layoutState?.n ?? 0,
      matrixCells: layoutState?.order?.cells?.length ?? 0,
      aboveDiagonalCount: layoutState?.order?.aboveDiagonalCount ?? 0,
      renderedPrimitivesCount: renderedCount,
    }),
  };
}





function renderTrackedContextCard(container, store, paneId, { rev = '', parentSha = '', signal = undefined, heading = 'Tracked .decapod Context' } = {}) {
  container.replaceChildren();
  const targetRev = String(rev || store.pinnedRevision || store.model?.headSha || '').trim();
  if (!targetRev || typeof store.fetchTrackedContext !== 'function') {
    container.hidden = true;
    return;
  }
  container.hidden = false;
  const head = el('div', 'tracked-context-head');
  head.appendChild(el('strong', '', `${heading} · ${targetRev.slice(0, 8)}`));
  head.appendChild(el('span', 'tracked-context-meta mono', 'Loading tracked context\u2026'));
  container.appendChild(head);

  store.fetchTrackedContext(targetRev, { parentSha, signal }).then((ctx) => {
    if (signal?.aborted || !container.isConnected) return;
    container.replaceChildren();
    if (!ctx || ctx.unavailable) {
      container.hidden = true;
      return;
    }
    const hdr = el('div', 'tracked-context-head');
    hdr.appendChild(el('strong', '', `${heading} · ${String(ctx.short_sha || targetRev.slice(0, 8))}`));
    const metaLabel = ctx.parent_sha
      ? `${ctx.comparison === 'selected_parent' ? 'Selected parent' : 'Parent'} ${String(ctx.parent_sha).slice(0, 8)} · ${ctx.history_completeness || 'complete'}`
      : `Root baseline · ${ctx.history_completeness || 'complete'}`;
    hdr.appendChild(el('span', 'tracked-context-meta mono', metaLabel));
    container.appendChild(hdr);

    if (ctx.error) {
      const errBox = el('div', 'gov-empty-box', String(ctx.error));
      errBox.setAttribute('role', 'status');
      container.appendChild(errBox);
      return;
    }

    container.appendChild(el('div', 'tracked-context-meta', ctx.disclosure || 'Tracked Git files only; untracked local databases are excluded and tracked statements never grant authorization.'));

    if (Array.isArray(ctx.diagnostics) && ctx.diagnostics.length > 0) {
      for (const diag of ctx.diagnostics) {
        const dRow = el('div', 'tracked-context-row');
        dRow.appendChild(el('span', 'mono', `${diag.kind || 'notice'}: ${diag.path || '.decapod/'}`));
        dRow.appendChild(el('span', '', diag.message || ''));
        container.appendChild(dRow);
      }
    }

    if (!ctx.has_tracked_context) {
      const empty = el('div', 'gov-empty-box', ctx.empty_reason || 'No tracked .decapod governance or specification files exist at this revision.');
      empty.setAttribute('role', 'status');
      container.appendChild(empty);
      return;
    }

    if (ctx.plan?.present) {
      const planRow = el('div', 'tracked-context-row');
      const planLeft = el('div', '');
      planLeft.appendChild(el('strong', '', ctx.plan.title || 'Tracked Plan'));
      if (ctx.plan.intent) planLeft.appendChild(el('div', 'tracked-context-meta', ctx.plan.intent));
      planRow.appendChild(planLeft);
      planRow.appendChild(el('span', 'planar-stat-pill', `${ctx.plan.state || 'recorded'}${ctx.plan.changed ? ' · changed' : ''}`));
      container.appendChild(planRow);
    }

    const counts = el('div', 'planar-subbar-group');
    counts.appendChild(el('span', 'planar-stat-pill', `${ctx.tracked_files_count || 0} tracked files`));
    counts.appendChild(el('span', 'planar-stat-pill', `${(ctx.changed_files || []).length} changed`));
    counts.appendChild(el('span', 'planar-stat-pill', `${(ctx.claims || []).length} claims`));
    counts.appendChild(el('span', 'planar-stat-pill', `${(ctx.checkpoints || []).length} checkpoints`));
    container.appendChild(counts);

    const list = el('div', 'tracked-context-list');
    for (const ch of (ctx.changed_files || []).slice(0, 6)) {
      const row = el('div', 'tracked-context-row');
      const label = ch.previous_path ? `${ch.status} ${ch.previous_path} -> ${ch.path}` : `${ch.status} ${ch.path}`;
      row.appendChild(el('span', 'mono', label));
      const openBtn = el('button', 'planar-mini-btn', 'Source');
      openBtn.type = 'button';
      openBtn.addEventListener('click', () => {
        store.openSourceRevision({ rev: ctx.sha || targetRev, path: ch.path, parentSha: ctx.parent_sha || '', fromPaneId: paneId, mode: 'files' });
      });
      row.appendChild(openBtn);
      list.appendChild(row);
    }
    for (const rp of (ctx.resolved_paths || []).slice(0, 6)) {
      if ((ctx.changed_files || []).some((ch) => ch.path === rp.path)) continue;
      const row = el('div', 'tracked-context-row');
      const statusTag = rp.exists_at_rev ? (rp.renamed_from ? `renamed from ${rp.renamed_from}` : rp.role) : `${rp.role} · absent at rev`;
      row.appendChild(el('span', 'mono', `${rp.path} (${statusTag})`));
      const btns = el('div', 'planar-subbar-group');
      if (rp.exists_at_rev) {
        const srcBtn = el('button', 'planar-mini-btn', 'Source');
        srcBtn.type = 'button';
        srcBtn.addEventListener('click', () => {
          store.openSourceRevision({ rev: ctx.sha || targetRev, path: rp.path, parentSha: ctx.parent_sha || '', fromPaneId: paneId, mode: 'files' });
        });
        btns.appendChild(srcBtn);
      }
      if (rp.component_id) {
        const custBtn = el('button', 'planar-mini-btn', 'Custody');
        custBtn.type = 'button';
        custBtn.addEventListener('click', () => {
          store.setPaneRepresentation(paneId, 'governance');
        });
        btns.appendChild(custBtn);
      }
      row.appendChild(btns);
      list.appendChild(row);
    }
    if (list.childElementCount > 0) container.appendChild(list);
  });
}

function createSpacetimeView(containerEl, store, paneId) {
  const root = el('div', 'planar-root planar-spacetime');
  const bar = el('div', 'planar-subbar');
  const availability = el('p', 'gov-empty-box');
  availability.setAttribute('role', 'status');
  availability.hidden = true;
  const trackedBox = el('section', 'tracked-context-card');
  trackedBox.setAttribute('aria-label', 'Tracked Decapod context at selected revision');
  trackedBox.hidden = true;
  let trackedCtxAbort = null;
  let lastTrackedCtxKey = '';
  const stage = el('div', 'planar-canvas-wrap');
  const canvas = el('canvas', 'planar-canvas');
  const tip = el('div', 'planar-hover-tip hidden');
  stage.appendChild(canvas);
  stage.appendChild(tip);
  root.appendChild(bar);
  root.appendChild(availability);
  root.appendChild(trackedBox);
  root.appendChild(stage);
  containerEl.replaceChildren(root);

  let layoutState = null;
  let renderedCount = 0;
  let lastRegKey = '';
  let lastModel = null;
  let epochPickMap = new Map();
  let lanePickMap = new Map();
  let deltaPickMap = new Map();
  let genesisPickId = null;
  let localHover = null;
  let lastEpochPulseKey = '';
  const spacetimePulse = createKineticPulseController({
    durationMs: 1300,
    onFrame: () => draw(),
  });

  function buildLanes(model, slice) {
    const comps = slice.componentIds.map((id) => model.compById.get(id)).filter(Boolean);
    if (comps.length <= 20) {
      const sorted = [...comps].sort((a, b) => (a.dagLayer - b.dagLayer) || (a.communityIndex - b.communityIndex) || (a.shortId < b.shortId ? -1 : 1));
      return {
        mode: 'components',
        lanes: sorted.map((c) => ({
          id: c.shortId,
          label: c.shortId,
          kind: 'component_node',
          memberIds: [c.shortId],
          comp: c,
          comm: null,
        })),
      };
    }
    const memberSet = new Set(slice.componentIds);
    const lanes = model.communities
      .map((cm) => {
        const members = cm.componentIds.filter((id) => memberSet.has(id));
        if (members.length === 0) return null;
        return {
          id: cm.id,
          label: `${cm.label} (${members.length})`,
          kind: 'formation_domain',
          memberIds: members,
          comp: null,
          comm: cm,
        };
      })
      .filter(Boolean);
    return { mode: 'formations', lanes };
  }

  function registerPrimitives(model, slice, pane, lanePack) {
    store.registry.clearPane(paneId);
    epochPickMap = new Map();
    lanePickMap = new Map();
    deltaPickMap = new Map();
    genesisPickId = null;
    renderedCount = 0;


    if (model.anchor) {
      genesisPickId = store.registry.register({
        primitive_id: `genesis_anchor:${paneId}:${model.repoKey}`,
        primitive_kind: 'genesis_anchor',
        title: `Decapod Genesis Anchor (${model.anchor.anchor_short_sha || 'init'})`,
        subtitle: model.anchor.anchor_date ? model.anchor.anchor_date.slice(0, 10) : 'Genesis boundary',
        subject_refs: [
          `repo:${model.repository}`,
          `commit:${model.anchor.anchor_short_sha || model.headShort}`,
        ],
        revision_clock: {
          source_rev: model.anchor.anchor_sha || model.headSha,
          governance_rev: null,
          source_clock: model.anchor.anchor_date || null,
          governance_clock: null,
        },
        derivation: {
          formula_or_method: `Earliest verifiable Decapod commit via ${model.anchor.basis || 'decapod_config_toml'}`,
          parameters: {
            pre_decapod_commit_count: model.anchor.pre_decapod_commit_count ?? 0,
            governed_commit_count: model.anchor.governed_commit_count ?? model.historyEpochs.total_governed_commits_exact,
          },
          is_computed_representation: false,
        },
        epistemic_class: 'historical_anchor_boundary',
        coverage_and_limits:
          model.anchor.disclosure ||
          'Marks the earliest verifiable Decapod anchor; earlier Git history remains pre_window_baseline and is never attributed to Decapod agents.',
        summary_facts: [
          `Anchor commit: ${model.anchor.anchor_short_sha || 'unknown'} (${model.anchor.anchor_subject || 'init'})`,
          `Git commits from anchor: ${model.anchor.governed_commit_count ?? model.historyEpochs.total_governed_commits_exact ?? 'unknown'}`,
          `Pre-Decapod commits: ${model.anchor.pre_decapod_commit_count ?? 0}`,
        ],
        representation: 'spacetime',
        pane_id: paneId,
        metadata: { anchor: model.anchor },
      });
      store.registry.markRendered(genesisPickId);
      renderedCount++;
    }


    for (const ep of model.epochs) {
      const detail = store.getEpochDetail(ep.epoch_id);
      const arch = detail?.architecture_transformation || null;
      const sum = arch?.summary || null;
      const facts = model.sourceFree ? ['Published structural projection', `Revision: ${ep.to_sha}`]
        : [
        `Span: ${ep.source_clock_span} (${ep.from_short}..${ep.to_short})`,
        `Commits: ${ep.commit_count} (checkpoint trailers=${ep.checkpoint_count}, pr_linked=${ep.pr_linked_count}, unlinked=${ep.unlinked_count})`,
        `Headline: ${ep.headline || 'commit'}`,
      ];
      if (sum && !model.sourceFree) {
        facts.push(
          `Resolved git ls-tree: born=${sum.born_in_epoch}, transformed=${sum.transformed_in_epoch}, absent=${sum.absent_at_epoch}, unchanged=${sum.preexisting_unchanged}`,
        );
        facts.push(
          `DAG coverage: first_parent=${arch.first_parent_commits_in_epoch} vs full_dag=${arch.full_dag_commits_in_epoch} (${arch.coverage_mode})`,
        );
      }
      const pickId = store.registry.register({
        primitive_id: `epoch_stratum:${paneId}:${ep.epoch_id}`,
        primitive_kind: 'epoch_stratum',
        title: ep.label,
        subtitle: model.sourceFree ? `Published revision · ${ep.to_short}` : `${ep.from_short}..${ep.to_short} · ${ep.commit_count} commits`,
        subject_refs: [`epoch:${ep.epoch_id}`, `commit:${ep.from_short}`, `commit:${ep.to_short}`],
        revision_clock: {
          source_rev: ep.to_sha,
          governance_rev: null,
          source_clock: ep.date_end,
          governance_clock: null,
        },
        derivation: {
          formula_or_method: model.sourceFree ? 'Authorized source-free structural projection' : detail
            ? 'Resolved git ls-tree epoch stratum with first-parent vs full-DAG commit audit'
            : 'Bounded chronological partition from Decapod Genesis Anchor to HEAD',
          parameters: {
            index: ep.index,
            commit_count: ep.commit_count,
            checkpoint_count: ep.checkpoint_count,
            resolved: Boolean(detail),
          },
          is_computed_representation: false,
        },
        epistemic_class: ep.epistemic_class === 'unlinked_observed' ? 'unlinked_observed' : 'historical_epoch_stratum',
        coverage_and_limits: model.sourceFree ? 'Published project structure with no source access or inferred custody.' :
          arch?.epistemic_disclosure ||
          detail?.coverage_disclosure ||
          'Click epoch column to resolve exact git ls-tree transformation on demand; unlinked commits remain unattributed.',
        summary_facts: facts,
        representation: 'spacetime',
        pane_id: paneId,
        drilldown_available: { resolve_epoch: true, morph_mesh: true, amnion: true },
        metadata: { epochId: ep.epoch_id, index: ep.index },
      });
      store.registry.markRendered(pickId);
      epochPickMap.set(ep.epoch_id, pickId);
      renderedCount++;


      if (arch?.component_states) {
        for (const lane of lanePack.lanes) {
          const states = lane.memberIds
            .map((mid) => arch.component_states[mid])
            .filter(Boolean);
          const born = states.filter((s) => s.status === 'born_in_epoch');
          const transformed = states.filter((s) => s.status === 'transformed_in_epoch');
          if (born.length > 0 || transformed.length > 0) {
            const dominant = born.length > 0 ? 'born_in_epoch' : 'transformed_in_epoch';
            const filesDelta = states.reduce((acc, s) => acc + (s.files_delta_from_prev || 0), 0);
            const bytesDelta = states.reduce((acc, s) => acc + (s.bytes_delta_from_prev || 0), 0);
            const deltaKey = `${ep.epoch_id}|${lane.id}`;
            const dPick = store.registry.register({
              primitive_id: `architectural_delta:${paneId}:${ep.epoch_id}:${lane.id}`,
              primitive_kind: 'architectural_delta',
              title: `${lane.label} @ ${ep.label.split(' ')[0]}`,
              subtitle: `${dominant.replace(/_/g, ' ')} · ${filesDelta >= 0 ? '+' : ''}${filesDelta} files`,
              subject_refs: [
                `epoch:${ep.epoch_id}`,
                `commit:${ep.to_short}`,
                ...lane.memberIds.slice(0, 6).map((m) => `component:${m}`),
              ],
              revision_clock: {
                source_rev: ep.to_sha,
                governance_rev: null,
                source_clock: ep.date_end,
                governance_clock: null,
              },
              derivation: {
                formula_or_method: 'Exact git ls-tree diff between previous epoch boundary and epoch tip revision',
                parameters: {
                  status: dominant,
                  born_count: born.length,
                  transformed_count: transformed.length,
                  files_delta: filesDelta,
                  bytes_delta: bytesDelta,
                },
                is_computed_representation: false,
              },
              epistemic_class: ep.epistemic_class === 'unlinked_observed' ? 'unlinked_observed' : 'historical_epoch_stratum',
              coverage_and_limits:
                'Measured strictly over committed HEAD component path mappings at the resolved epoch revision.',
              summary_facts: [
                `Epoch: ${ep.label} (${ep.from_short}..${ep.to_short})`,
                `Status: ${dominant} (born=${born.length}, transformed=${transformed.length})`,
                `Delta vs prev epoch: ${filesDelta >= 0 ? '+' : ''}${filesDelta} files, ${bytesDelta >= 0 ? '+' : ''}${(bytesDelta / 1024).toFixed(1)} KB`,
              ],
              representation: 'spacetime',
              pane_id: paneId,
              drilldown_available: { morph_mesh: true, amnion: true },
              metadata: {
                epochId: ep.epoch_id,
                shortId: lane.comp ? lane.comp.shortId : null,
                communityId: lane.comm ? lane.comm.id : lane.comp?.communityId || null,
                status: dominant,
              },
            });
            store.registry.markRendered(dPick);
            deltaPickMap.set(deltaKey, dPick);
            renderedCount++;
          }
        }
      }
    }


    for (const lane of lanePack.lanes) {
      let pickId;
      if (lane.comp) {
        pickId = store.registry.register(buildComponentRecord(model, lane.comp, paneId, 'spacetime'));
      } else if (lane.comm) {
        const cm = lane.comm;
        pickId = store.registry.register({
          primitive_id: `formation_domain:${paneId}:${cm.id}`,
          primitive_kind: 'formation_domain',
          title: `Formation: ${cm.label}`,
          subtitle: `${lane.memberIds.length} components · ${cm.totalFiles} files`,
          subject_refs: [
            `formation:${cm.id}`,
            `repo:${model.repository}`,
            ...lane.memberIds.slice(0, 8).map((m) => `component:${m}`),
          ],
          revision_clock: {
            source_rev: model.headSha,
            governance_rev: null,
            source_clock: model.extractedAt,
            governance_clock: null,
          },
          derivation: {
            formula_or_method: 'Architectural formation aggregate lane in Spacetime evolution river',
            parameters: { member_count: lane.memberIds.length, layer: cm.layer },
            is_computed_representation: true,
          },
          epistemic_class: 'computed_structural_representation',
          coverage_and_limits:
            'Aggregated formation lane for compact multi-epoch legibility; isolate formation slice to inspect individual component lanes.',
          summary_facts: [
            `Formation: ${cm.label} (${lane.memberIds.length} components, ${cm.totalFiles} files)`,
            `Governed members: ${cm.governedCount} | SCC members: ${cm.sccMemberCount}`,
          ],
          representation: 'spacetime',
          pane_id: paneId,
          drilldown_available: { isolate_community: true, amnion: true },
          metadata: { communityId: cm.id },
        });
      }
      if (pickId) {
        store.registry.markRendered(pickId);
        lanePickMap.set(lane.id, pickId);
        renderedCount++;
      }
    }
  }

  function renderSubbar(model, pane) {
    bar.replaceChildren();
    const left = el('div', 'planar-subbar-group');
    const epochs = model.epochs || [];
    const retainedObs = model.historyEpochs?.retained_observations || [];
    const activeEp = pane.epochId
      ? (epochs.find((e) => e.epoch_id === pane.epochId) || retainedObs.find((o) => o.epoch_id === pane.epochId))
      : null;
    const detail = pane.epochId ? store.getEpochDetail(pane.epochId) : null;

    const coverage = model.historyEpochs.coverage;
    left.appendChild(el('span', 'planar-stat-pill accent', epochs.length ? `Spacetime · ${epochs.length} Epochs` : 'Spacetime'));
    const missingPred = Array.isArray(coverage.missing_predecessors) && coverage.missing_predecessors.length
      ? coverage.missing_predecessors[0].slice(0, 7)
      : '';
    const notices = {
      not_published: 'A structural history projection has not been published for this repository.',
      unpublished_revision: 'No structural projection has been published for the pinned revision.',
      transport_unavailable: 'The history projection service is temporarily unavailable.',
      unavailable: 'Historical coverage is unavailable in this workspace.',
      partial: coverage.source_free
        ? (missingPred
            ? `Partial history: predecessor ${missingPred} has no published overview. Valid older observations remain inspectable without invented parent edges. Full Git history is available in Desktop.`
            : 'Partial history: a predecessor projection is unavailable. Valid older observations remain inspectable without invented parent edges. Full Git history is available in Desktop.')
        : 'Showing the available portion of this history.',
    };
    const message = notices[coverage.status] || (coverage.source_free
      ? 'Showing authorized published projections. Full Git history is available in Desktop.'
      : epochs.length ? '' : 'The observed history contains no indexed epochs.');
    availability.textContent = message;
    availability.hidden = !message;
    if (activeEp) {
      left.appendChild(el('span', 'planar-stat-pill ok', `Active: ${activeEp.label}`));
      if (detail?.architecture_transformation && !coverage.source_free) {
        const a = detail.architecture_transformation;
        left.appendChild(
          el(
            'span',
            'planar-stat-pill',
            `1st-parent ${a.first_parent_commits_in_epoch} / DAG ${a.full_dag_commits_in_epoch} · born ${a.summary.born_in_epoch} · Δ ${a.summary.transformed_in_epoch}`,
          ),
        );
      }
    } else if (epochs.length) {
      left.appendChild(el('span', 'planar-stat-pill', coverage.source_free
        ? 'Choose a published epoch'
        : `Genesis -> HEAD (${model.headShort}) · click any epoch to resolve`));
    }
    bar.appendChild(left);

    const actions = el('div', 'planar-subbar-group');
    if (retainedObs.length > 0) {
      actions.appendChild(el('span', 'planar-stat-pill', `Retained (${retainedObs.length})`));
      for (const obs of retainedObs) {
        const btn = el('button', 'planar-mini-btn', obs.short_sha || obs.label);
        btn.type = 'button';
        btn.title = 'Inspect retained published observation without inventing a parent edge';
        btn.addEventListener('click', () => {
          store.setPaneEpoch(paneId, obs.epoch_id);
        });
        actions.appendChild(btn);
      }
    }
    if (activeEp) {
      if (store.panes.length > 1) {
        const syncBtn = el('button', 'planar-mini-btn', 'Sync Panes');
        syncBtn.type = 'button';
        syncBtn.addEventListener('click', async () => {
          for (const p of store.panes) {
            await store.setPaneEpoch(p.paneId, activeEp.epoch_id);
          }
        });
        actions.appendChild(syncBtn);
      }
      const headBtn = el('button', 'planar-mini-btn', 'HEAD');
      headBtn.type = 'button';
      headBtn.addEventListener('click', () => {
        store.setPaneEpoch(paneId, null);
      });
      actions.appendChild(headBtn);
    }
    bar.appendChild(actions);

    const revTarget = detail?.commit_sha || activeEp?.commit_sha || model.headSha || '';
    const ctxKey = `${model.repoKey}:${revTarget}:${pane.epochId || 'HEAD'}`;
    if (ctxKey !== lastTrackedCtxKey) {
      lastTrackedCtxKey = ctxKey;
      trackedCtxAbort?.abort();
      trackedCtxAbort = new AbortController();
      renderTrackedContextCard(trackedBox, store, paneId, {
        rev: revTarget,
        signal: trackedCtxAbort.signal,
        heading: 'Tracked .decapod Context (Spacetime)',
      });
    }
  }

  function draw() {
    const model = store.model;
    const pane = store.getPane(paneId);
    if (!model || !pane) return;
    const slice = store.getSlice(pane.sliceId);
    if (!slice) return;

    const lanePack = buildLanes(model, slice);
    const resolvedSig = model.epochs.map((e) => (store.getEpochDetail(e.epoch_id) ? '1' : '0')).join('');
    const regKey = `${model.repoKey}:${model.headShort}:${slice.id}:${pane.epochId || 'HEAD'}:${resolvedSig}`;
    if (regKey !== lastRegKey || model !== lastModel) {
      registerPrimitives(model, slice, pane, lanePack);
      renderSubbar(model, pane);
      lastRegKey = regKey;
      lastModel = model;
    }

    const rect = stage.getBoundingClientRect();
    const { ctx, w, h } = setupHiDPICanvas(canvas, rect.width, rect.height);
    const pal = getPalette(store.theme);
    ctx.fillStyle = pal.bg;
    ctx.fillRect(0, 0, w, h);

    const epochs = model.epochs || [];
    if (epochs.length === 0) {
      layoutState = null;
      return;
    }

    const labelW = Math.min(208, Math.max(152, w * 0.25));
    const genesisW = model.anchor ? 54 : 0;
    const padR = 24;
    const cadenceTop = 26;
    const cadenceH = Math.min(82, Math.max(54, h * 0.16));
    const riverTop = cadenceTop + cadenceH + 34;
    const riverBot = h - 36;
    const riverH = Math.max(90, riverBot - riverTop);
    const gridX = labelW + genesisW;
    const gridW = Math.max(120, w - gridX - padR);
    const colW = gridW / epochs.length;
    const lanes = lanePack.lanes;
    const rowH = lanes.length > 0 ? riverH / lanes.length : riverH;

    layoutState = { labelW, genesisW, gridX, gridW, colW, cadenceTop, cadenceH, riverTop, riverBot, riverH, rowH, epochs, lanes, model, pane };

    const extComp = hoveredCompId(store);
    const activeEpochId = pane.epochId;


    if (model.anchor) {
      const gx = labelW;
      ctx.save();
      ctx.fillStyle = pal.isLight ? 'rgba(180, 105, 14, 0.08)' : 'rgba(234, 176, 84, 0.075)';
      ctx.fillRect(gx + 4, cadenceTop, genesisW - 10, riverBot - cadenceTop);
      ctx.strokeStyle = pal.gold;
      ctx.lineWidth = localHover?.zone === 'genesis' ? 2.2 : 1.4;
      ctx.beginPath();
      ctx.moveTo(gx + genesisW - 6, cadenceTop);
      ctx.lineTo(gx + genesisW - 6, riverBot);
      ctx.stroke();

      ctx.translate(gx + genesisW * 0.44, riverTop + riverH * 0.5);
      ctx.rotate(-Math.PI * 0.5);
      ctx.fillStyle = pal.gold;
      ctx.font = '600 10px ui-monospace, "SF Mono", Menlo, monospace';
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      const preCount = model.anchor?.pre_decapod_commit_count ?? 0;
      const shaTxt = model.anchor?.anchor_short_sha || 'GENESIS';
      ctx.fillText(`GENESIS · ${shaTxt} · PRE-DECAPOD ${preCount}`, 0, 0);
      ctx.restore();
    }


    const maxCommits = Math.max(1, ...epochs.map((e) => {
      const det = store.getEpochDetail(e.epoch_id);
      return Math.max(e.commit_count || 1, det?.architecture_transformation?.full_dag_commits_in_epoch || 0);
    }));

    ctx.fillStyle = pal.textFaint;
    ctx.font = '600 9.5px -apple-system, BlinkMacSystemFont, "Inter", sans-serif';
    ctx.textAlign = 'left';
    ctx.textBaseline = 'top';
    ctx.fillText(model.sourceFree ? 'PUBLISHED STRUCTURAL EPOCHS' : 'COMMIT CADENCE & CUSTODY', 14, cadenceTop + 4);
    ctx.font = '500 9px ui-monospace, Menlo, monospace';
    if (!model.sourceFree) ctx.fillText('Amber: Git trailer · Sky: PR/task mention · Slate: Unlinked', 14, cadenceTop + 20);

    for (let j = 0; j < epochs.length; j++) {
      const ep = epochs[j];
      const detail = store.getEpochDetail(ep.epoch_id);
      const arch = detail?.architecture_transformation || null;
      const cx = gridX + j * colW;
      const isSelected = ep.epoch_id === activeEpochId;
      const isHovered = localHover?.col === j;

      if (isSelected || isHovered) {
        ctx.fillStyle = isSelected
          ? (pal.isLight ? 'rgba(14, 124, 123, 0.085)' : 'rgba(69, 211, 197, 0.09)')
          : pal.crosshair;
        ctx.fillRect(cx, cadenceTop, colW, riverBot - cadenceTop);
      }


      ctx.strokeStyle = isSelected ? pal.cyan : pal.gridLine;
      ctx.lineWidth = isSelected ? 1.4 : 1;
      ctx.beginPath();
      ctx.moveTo(Math.round(cx) + 0.5, cadenceTop);
      ctx.lineTo(Math.round(cx) + 0.5, riverBot);
      ctx.stroke();


      const barPad = Math.max(4, colW * 0.18);
      const bw = Math.max(6, colW - barPad * 2);
      const bx = cx + (colW - bw) * 0.5;
      const baseY = cadenceTop + cadenceH;


      if (arch && arch.full_dag_commits_in_epoch > ep.commit_count) {
        const fullH = Math.max(4, (arch.full_dag_commits_in_epoch / maxCommits) * (cadenceH - 12));
        ctx.strokeStyle = pal.textFaint;
        ctx.lineWidth = 1;
        ctx.setLineDash([2, 2]);
        ctx.strokeRect(bx - 1, baseY - fullH, bw + 2, fullH);
        ctx.setLineDash([]);
      }

      const totalH = Math.max(5, (ep.commit_count / maxCommits) * (cadenceH - 12));
      const cpFrac = (ep.checkpoint_count || 0) / Math.max(1, ep.commit_count);
      const prFrac = (ep.pr_linked_count || 0) / Math.max(1, ep.commit_count);
      const unFrac = Math.max(0, 1 - cpFrac - prFrac);

      let curY = baseY;

      const hCp = totalH * cpFrac;
      if (hCp > 0.5) {
        ctx.fillStyle = pal.amber;
        ctx.fillRect(bx, curY - hCp, bw, hCp);
        curY -= hCp;
      }

      const hPr = totalH * prFrac;
      if (hPr > 0.5) {
        ctx.fillStyle = pal.acyclic;
        ctx.fillRect(bx, curY - hPr, bw, hPr);
        curY -= hPr;
      }

      const hUn = totalH * unFrac;
      if (hUn > 0.5) {
        ctx.fillStyle = pal.isLight ? 'rgba(100, 116, 139, 0.55)' : 'rgba(139, 155, 180, 0.45)';
        ctx.fillRect(bx, curY - hUn, bw, hUn);
      }


      const shortTag = `E${String(j + 1).padStart(2, '0')}`;
      ctx.fillStyle = isSelected ? pal.cyan : isHovered ? pal.text : pal.textMuted;
      ctx.font = `${isSelected ? '700' : '600'} 10px ui-monospace, "SF Mono", Menlo, monospace`;
      ctx.textAlign = 'center';
      ctx.textBaseline = 'top';
      ctx.fillText(shortTag, cx + colW * 0.5, baseY + 6);

      ctx.fillStyle = pal.textFaint;
      ctx.font = '500 8.5px ui-monospace, Menlo, monospace';
      ctx.fillText(ep.date_start ? ep.date_start.slice(5, 10) : ep.from_short, cx + colW * 0.5, baseY + 19);
    }


    ctx.strokeStyle = pal.gridStrong;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(12, riverTop - 4);
    ctx.lineTo(w - padR, riverTop - 4);
    ctx.stroke();


    const epochTouchedMap = epochs.map((ep) => {
      const s = new Set((ep.component_ids || []).map((id) => stripCanonicalPrefix(id)));
      return s;
    });

    for (let i = 0; i < lanes.length; i++) {
      const lane = lanes[i];
      const ry = riverTop + (i + 0.5) * rowH;
      const isLaneHovered =
        localHover?.row === i ||
        (extComp && lane.memberIds.includes(extComp));

      if (isLaneHovered) {
        ctx.fillStyle = pal.crosshairHover;
        ctx.fillRect(10, riverTop + i * rowH, w - 10 - padR, rowH);
      }


      ctx.strokeStyle = pal.gridLine;
      ctx.lineWidth = 1;
      ctx.beginPath();
      ctx.moveTo(gridX, Math.round(riverTop + (i + 1) * rowH) + 0.5);
      ctx.lineTo(gridX + gridW, Math.round(riverTop + (i + 1) * rowH) + 0.5);
      ctx.stroke();


      ctx.fillStyle = isLaneHovered ? pal.text : pal.textMuted;
      ctx.font = `${isLaneHovered ? '600' : '500'} ${Math.max(9.5, Math.min(11.5, rowH * 0.52))}px ui-monospace, "SF Mono", Menlo, monospace`;
      ctx.textAlign = 'right';
      ctx.textBaseline = 'middle';
      ctx.fillText(truncateText(lane.label, 22), labelW - 10, ry);


      let prevPt = null;
      for (let j = 0; j < epochs.length; j++) {
        const ep = epochs[j];
        const detail = store.getEpochDetail(ep.epoch_id);
        const arch = detail?.architecture_transformation || null;
        const cx = gridX + (j + 0.5) * colW;

        let state = 'indexed_idle';
        let touchCount = 0;
        if (arch?.component_states) {
          let born = 0;
          let transformed = 0;
          let observed = 0;
          let present = 0;
          for (const mid of lane.memberIds) {
            const st = arch.component_states[mid];
            if (!st) continue;
            if (st.status === 'born_in_epoch') { born++; present++; }
            else if (st.status === 'transformed_in_epoch') { transformed++; present++; }
            else if (st.status === 'observed_at_epoch') { observed++; present++; }
            else if (st.status === 'preexisting_unchanged') { present++; }
          }
          if (present === 0) state = 'absent_at_epoch';
          else if (born > 0) state = 'born_in_epoch';
          else if (transformed > 0) state = 'transformed_in_epoch';
          else if (observed > 0) state = 'observed_at_epoch';
          else state = 'preexisting_unchanged';
          touchCount = born + transformed;
        } else {
          const touchedSet = epochTouchedMap[j];
          for (const mid of lane.memberIds) {
            if (touchedSet.has(mid)) touchCount++;
          }
          state = touchCount > 0 ? 'indexed_touched' : 'indexed_idle';
        }


        if (prevPt) {
          ctx.save();
          ctx.beginPath();
          const midX = (prevPt.x + cx) * 0.5;
          ctx.moveTo(prevPt.x, prevPt.y);
          ctx.bezierCurveTo(midX, prevPt.y, midX, ry, cx, ry);
          if (state === 'absent_at_epoch') {
            ctx.setLineDash([3, 4]);
            ctx.strokeStyle = pal.textFaint;
            ctx.lineWidth = 1;
          } else if (state === 'born_in_epoch' || state === 'transformed_in_epoch' || state === 'observed_at_epoch' || state === 'indexed_touched') {
            ctx.strokeStyle = state === 'born_in_epoch' ? pal.emerald : pal.cyan;
            ctx.lineWidth = isLaneHovered ? 2.4 : 1.75;
          } else {
            ctx.strokeStyle = pal.gridStrong;
            ctx.lineWidth = 1.1;
          }
          ctx.stroke();
          ctx.restore();
        }
        prevPt = { x: cx, y: ry };


        const rBase = Math.max(3, Math.min(rowH * 0.28, 7.5));
        if (state === 'born_in_epoch') {

          ctx.save();
          ctx.translate(cx, ry);
          ctx.rotate(Math.PI * 0.25);
          ctx.fillStyle = pal.emerald;
          ctx.fillRect(-rBase, -rBase, rBase * 2, rBase * 2);
          ctx.strokeStyle = pal.bg;
          ctx.lineWidth = 1.2;
          ctx.strokeRect(-rBase, -rBase, rBase * 2, rBase * 2);
          ctx.restore();
        } else if (state === 'transformed_in_epoch') {
          ctx.beginPath();
          ctx.arc(cx, ry, rBase, 0, Math.PI * 2);
          ctx.fillStyle = pal.cyan;
          ctx.fill();
          ctx.strokeStyle = pal.bg;
          ctx.lineWidth = 1.2;
          ctx.stroke();
        } else if (state === 'observed_at_epoch') {
          const r = Math.max(3.2, Math.min(rBase * 0.78, 5.2));
          ctx.beginPath();
          ctx.arc(cx, ry, r, 0, Math.PI * 2);
          ctx.fillStyle = pal.cyan;
          ctx.fill();
          ctx.strokeStyle = pal.bg;
          ctx.lineWidth = 1.1;
          ctx.stroke();
        } else if (state === 'absent_at_epoch') {
          ctx.beginPath();
          ctx.arc(cx, ry, Math.max(2.2, rBase * 0.5), 0, Math.PI * 2);
          ctx.strokeStyle = pal.textFaint;
          ctx.lineWidth = 1;
          ctx.stroke();
        } else if (state === 'indexed_touched') {
          const r = Math.min(rBase, 3.2 + Math.sqrt(touchCount) * 1.4);
          ctx.beginPath();
          ctx.arc(cx, ry, r, 0, Math.PI * 2);
          ctx.fillStyle = pal.amber;
          ctx.fill();
        } else if (state === 'preexisting_unchanged') {
          ctx.beginPath();
          ctx.arc(cx, ry, 2.6, 0, Math.PI * 2);
          ctx.fillStyle = pal.slate;
          ctx.fill();
        } else if (state === 'indexed_idle') {
          ctx.beginPath();
          ctx.arc(cx, ry, 2.4, 0, Math.PI * 2);
          ctx.fillStyle = pal.isLight ? 'rgba(100, 116, 139, 0.45)' : 'rgba(148, 163, 184, 0.45)';
          ctx.fill();
        }
      }
    }


    ctx.fillStyle = pal.textFaint;
    ctx.font = '500 9.5px ui-monospace, Menlo, monospace';
    ctx.textAlign = 'left';
    ctx.textBaseline = 'bottom';
    ctx.fillText(
      'Click an epoch to inspect · Green: added · Cyan: changed · Dashed: absent',
      gridX,
      h - 10,
      Math.max(120, gridW),
    );

    const epPulseKey = activeEpochId || '';
    if (epPulseKey !== lastEpochPulseKey) {
      lastEpochPulseKey = epPulseKey;
      if (epPulseKey) spacetimePulse.trigger(epPulseKey);
      else spacetimePulse.stop();
    }
    const spState = spacetimePulse.getState();
    if (spState.active && activeEpochId) {
      const epIdx = epochs.findIndex((e) => e.epoch_id === activeEpochId);
      if (epIdx >= 0) {
        const cx = gridX + (epIdx + 0.5) * colW;
        ctx.save();
        ctx.strokeStyle = pal.vermilion;
        ctx.lineWidth = 1.6;
        ctx.globalAlpha = 0.55 * spState.ringAlpha;
        ctx.beginPath();
        ctx.moveTo(cx, cadenceTop);
        ctx.lineTo(cx, riverBot);
        ctx.stroke();
        for (const pkt of spState.packets) {
          const py = cadenceTop + (riverBot - cadenceTop) * pkt.t;
          ctx.fillStyle = pal.vermilion;
          ctx.globalAlpha = 0.9 * pkt.alpha;
          ctx.beginPath();
          ctx.arc(cx, py, 3.6, 0, Math.PI * 2);
          ctx.fill();
        }
        ctx.strokeStyle = pal.emerald;
        ctx.lineWidth = 1.6;
        ctx.globalAlpha = 0.65 * spState.ringAlpha;
        ctx.beginPath();
        ctx.arc(cx, cadenceTop + cadenceH * 0.5, 10 * spState.ringScale, 0, Math.PI * 2);
        ctx.stroke();
        ctx.restore();
      }
    }
  }

  function hitTest(clientX, clientY) {
    if (!layoutState) return null;
    const rect = canvas.getBoundingClientRect();
    const x = clientX - rect.left;
    const y = clientY - rect.top;
    const { labelW, genesisW, gridX, gridW, colW, cadenceTop, riverTop, riverBot, rowH, epochs, lanes } = layoutState;

    if (x >= labelW && x < gridX && y >= cadenceTop && y <= riverBot) {
      return { zone: 'genesis', x, y };
    }
    if (x < labelW && y >= riverTop && y <= riverBot && lanes.length > 0) {
      const row = Math.min(lanes.length - 1, Math.max(0, Math.floor((y - riverTop) / rowH)));
      return { zone: 'lane', row, col: -1, x, y };
    }
    if (x >= gridX && x <= gridX + gridW && y >= cadenceTop && y <= riverBot) {
      const col = Math.min(epochs.length - 1, Math.max(0, Math.floor((x - gridX) / colW)));
      const row = y >= riverTop && lanes.length > 0
        ? Math.min(lanes.length - 1, Math.max(0, Math.floor((y - riverTop) / rowH)))
        : -1;
      return { zone: row >= 0 ? 'cell' : 'epoch', row, col, x, y };
    }
    return null;
  }

  function onPointerMove(e) {
    const hit = hitTest(e.clientX, e.clientY);
    if (!hit) {
      if (localHover) {
        localHover = null;
        tip.classList.add('hidden');
        if (store.hoveredSubject?.fromPaneId === paneId) store.setHover(null);
        draw();
      }
      return;
    }
    localHover = hit;
    const { epochs, lanes } = layoutState;
    if (hit.zone === 'genesis') {
      tip.textContent = `Decapod Genesis Anchor · pre-Decapod commits: ${store.model?.anchor?.pre_decapod_commit_count ?? 0}`;
    } else if (hit.zone === 'lane') {
      const lane = lanes[hit.row];
      tip.textContent = `${lane.label} (click to inspect)`;
      store.setHover({ kind: lane.kind, id: lane.id, label: lane.label, fromPaneId: paneId });
    } else {
      const ep = epochs[hit.col];
      const lane = hit.row >= 0 ? lanes[hit.row] : null;
      tip.textContent = store.model.sourceFree ? `${ep.label} · ${lane?.label || 'Published projection'}` : lane
        ? `${ep.label} · ${lane.label} (${ep.commit_count} commits · click to resolve)`
        : `${ep.label} · ${ep.commit_count} commits (${ep.checkpoint_count} trailers, ${ep.unlinked_count} unlinked)`;
      if (lane) {
        store.setHover({ kind: lane.kind, id: lane.id, label: lane.label, fromPaneId: paneId });
      }
    }
    tip.classList.remove('hidden');
    const tx = Math.min(stage.clientWidth - 280, Math.max(10, hit.x + 14));
    const ty = Math.min(stage.clientHeight - 36, Math.max(10, hit.y - 28));
    tip.style.transform = `translate(${tx}px, ${ty}px)`;
    draw();
  }

  function onPointerLeave() {
    localHover = null;
    tip.classList.add('hidden');
    if (store.hoveredSubject?.fromPaneId === paneId) store.setHover(null);
    draw();
  }

  async function onClick(e) {
    store.setActivePane(paneId);
    const hit = hitTest(e.clientX, e.clientY);
    if (!hit || !layoutState) return;
    if (hit.zone === 'genesis' && genesisPickId) {
      const rec = store.registry.resolve(genesisPickId);
      if (rec) store.selectRecord(rec);
      return;
    }
    if (hit.zone === 'lane') {
      const lane = layoutState.lanes[hit.row];
      const pid = lanePickMap.get(lane.id);
      const rec = pid ? store.registry.resolve(pid) : null;
      if (rec) store.selectRecord(rec);
      return;
    }
    const ep = layoutState.epochs[hit.col];
    if (!ep) return;
    const lane = hit.row >= 0 ? layoutState.lanes[hit.row] : null;
    const existingDelta = lane ? deltaPickMap.get(`${ep.epoch_id}|${lane.id}`) : null;
    if (existingDelta) {
      const rec = store.registry.resolve(existingDelta);
      if (rec) store.selectRecord(rec);
    } else {
      const epPick = epochPickMap.get(ep.epoch_id);
      const rec = epPick ? store.registry.resolve(epPick) : null;
      if (rec) store.selectRecord(rec);
    }
    try {
      await store.setPaneEpoch(paneId, ep.epoch_id);
      lastRegKey = '';
      draw();

      const refreshedDelta = lane ? deltaPickMap.get(`${ep.epoch_id}|${lane.id}`) : null;
      const refreshedEp = epochPickMap.get(ep.epoch_id);
      const targetPick = refreshedDelta || refreshedEp;
      if (targetPick) {
        const rec = store.registry.resolve(targetPick);
        if (rec) store.selectRecord(rec);
      }
    } catch {}
  }

  canvas.addEventListener('pointermove', onPointerMove);
  canvas.addEventListener('pointerleave', onPointerLeave);
  canvas.addEventListener('click', onClick);

  const ro = new ResizeObserver(() => draw());
  ro.observe(stage);

  draw();

  return {
    update: () => draw(),
    resize: () => draw(),
    destroy: () => {
      spacetimePulse.destroy();
      ro.disconnect();
      canvas.removeEventListener('pointermove', onPointerMove);
      canvas.removeEventListener('pointerleave', onPointerLeave);
      canvas.removeEventListener('click', onClick);
      store.registry.clearPane(paneId);
    },
    getMetrics: () => ({
      paneId,
      representation: 'spacetime',
      width: stage.clientWidth,
      height: stage.clientHeight,
      epochsCount: layoutState?.epochs?.length ?? 0,
      lanesCount: layoutState?.lanes?.length ?? 0,
      renderedPrimitivesCount: renderedCount,
    }),
  };
}





function sampleColorRamp(t, isLight) {
  const v = Math.max(0, Math.min(1, t));
  const stops = isLight
    ? [
        [0.0, [242, 239, 231]],
        [0.25, [205, 224, 235]],
        [0.52, [58, 134, 168]],
        [0.78, [201, 122, 46]],
        [1.0, [184, 50, 64]],
      ]
    : [
        [0.0, [8, 14, 26]],
        [0.24, [15, 58, 78]],
        [0.52, [34, 152, 146]],
        [0.78, [224, 166, 76]],
        [1.0, [239, 86, 98]],
      ];
  for (let i = 0; i < stops.length - 1; i++) {
    const [t0, c0] = stops[i];
    const [t1, c1] = stops[i + 1];
    if (v <= t1) {
      const u = (v - t0) / Math.max(1e-6, t1 - t0);
      return [
        Math.round(c0[0] + (c1[0] - c0[0]) * u),
        Math.round(c0[1] + (c1[1] - c0[1]) * u),
        Math.round(c0[2] + (c1[2] - c0[2]) * u),
      ];
    }
  }
  return stops[stops.length - 1][1];
}

function getNormalizedMetricValue(comp, fieldId, model) {
  if (fieldId === 'betweenness_cb') {
    const maxV = Math.max(1e-6, model.scalarRanges?.betweenness_cb?.max || 0.25);
    return { val: Math.min(1, (comp.cb_dir || 0) / maxV), raw: comp.cb_dir || 0, display: (comp.cb_dir || 0).toFixed(4) };
  }
  if (fieldId === 'sdp_instability') {
    if (comp.instability === null || comp.instability === undefined) {
      return { val: 0.15, raw: null, display: 'n/a' };
    }
    return { val: Math.max(0, Math.min(1, comp.instability)), raw: comp.instability, display: comp.instability.toFixed(2) };
  }
  if (fieldId === 'observed_churn') {
    const maxC = Math.max(1, model.scalarRanges?.observed_churn?.max || 1);
    return { val: Math.min(1, (comp.churnCount || 0) / maxC), raw: comp.churnCount || 0, display: `${comp.churnCount || 0} units` };
  }

  const map = {
    verified_current: 0.92,
    proven_stale: 0.62,
    intended_unobserved: 0.45,
    observed_unproven: 0.24,
  };
  return {
    val: map[comp.fourRealityPosture] ?? 0.24,
    raw: comp.fourRealityPosture,
    display: comp.fourRealityPosture,
  };
}

function createFieldView(containerEl, store, paneId) {
  const root = el('div', 'planar-root planar-field');
  const bar = el('div', 'planar-subbar');
  const stage = el('div', 'planar-canvas-wrap');
  const canvas = el('canvas', 'planar-canvas');
  const tip = el('div', 'planar-hover-tip hidden');
  stage.appendChild(canvas);
  stage.appendChild(tip);
  root.appendChild(bar);
  root.appendChild(stage);
  containerEl.replaceChildren(root);

  let fieldCacheKey = '';
  let fieldGrid = null;
  let cachedRasterKey = '';
  let cachedRasterCanvas = null;
  let screenNodes = [];
  let locusPickMap = new Map();
  let renderedCount = 0;
  let contourSegmentsCount = 0;
  let localHoverId = null;
  let lastMetricPulseComp = '';
  const metricsPulse = createKineticPulseController({
    durationMs: 1350,
    onFrame: () => draw(),
  });

  function renderSubbar(pane) {
    bar.replaceChildren();
    const left = el('div', 'planar-subbar-group');
    for (const f of SCALAR_FIELDS) {
      const btn = el('button', `planar-pill-btn${pane.fieldId === f.id ? ' active' : ''}`, f.shortLabel);
      btn.type = 'button';
      btn.addEventListener('click', () => {
        store.setActivePane(paneId);
        store.setPaneField(paneId, f.id);
      });
      left.appendChild(btn);
    }
    bar.appendChild(left);

    const fMeta = SCALAR_FIELD_BY_ID[pane.fieldId] || SCALAR_FIELDS[0];
    const right = el('div', 'planar-subbar-group');
    right.appendChild(el('span', 'planar-stat-pill', fMeta.title));
    bar.appendChild(right);
  }

  function registerLoci(model, slice, fieldId) {
    store.registry.clearPane(paneId);
    locusPickMap = new Map();
    renderedCount = 0;
    const fMeta = SCALAR_FIELD_BY_ID[fieldId] || SCALAR_FIELDS[0];
    const layout = store.getSliceLayout(slice.id);

    for (const cid of slice.componentIds) {
      const comp = model.compById.get(cid);
      if (!comp) continue;
      const m = getNormalizedMetricValue(comp, fieldId, model);
      const pos = layout?.positions?.get(cid) || comp.pos || [0, 0, 0];
      const pickId = store.registry.register({
        primitive_id: `scalar_field_locus:${paneId}:${fieldId}:${cid}`,
        primitive_kind: 'scalar_field_locus',
        title: `${cid} · ${fMeta.shortLabel}`,
        subtitle: `${fMeta.title}: ${m.display}`,
        subject_refs: [`component:${cid}`, `repo:${model.repository}`, `rev:${model.headShort}`],
        revision_clock: {
          source_rev: model.headSha,
          governance_rev: comp.binding?.revision_sha || null,
          source_clock: comp.lastTouchedClock || model.extractedAt,
          governance_clock: comp.binding ? model.extractedAt : null,
        },
        derivation: {
          formula_or_method: `Inverse-distance harmonic potential & marching-squares iso-contour over Laplacian (X,Z) for ${fMeta.title}`,
          parameters: {
            field_id: fieldId,
            normalized_potential: Number(m.val.toFixed(4)),
            raw_value: m.raw,
            laplacian_xz: [Number(pos[0].toFixed(3)), Number(pos[2].toFixed(3))],
          },
          is_computed_representation: true,
        },
        epistemic_class: 'computed_structural_representation',
        coverage_and_limits:
          `COMPUTED STRUCTURAL FIELD: Interpolated surface between discrete module loci does NOT represent unobserved files. ${fMeta.limits}`,
        summary_facts: [
          `Locus: ${cid} (${comp.fileCount} files, layer=${comp.layer})`,
          `Measured ${fMeta.label}: ${m.display} (normalized=${m.val.toFixed(3)})`,
          `Coupling: Ca=${comp.ca}, Ce=${comp.ce}, I=${comp.instability === null ? 'n/a' : comp.instability.toFixed(2)}, C_B=${comp.cb_dir.toFixed(4)}`,
        ],
        representation: 'field',
        pane_id: paneId,
        drilldown_available: { isolate_neighborhood: true, open_source: true, amnion: true },
        metadata: { shortId: cid, componentId: cid, fieldId, value: m.val, display: m.display },
      });
      store.registry.markRendered(pickId);
      locusPickMap.set(cid, pickId);
      renderedCount++;
    }
  }

  function evaluateFieldGrid(model, slice, fieldId) {
    const layout = store.getSliceLayout(slice.id);
    const pts = [];
    let minX = Infinity;
    let maxX = -Infinity;
    let minZ = Infinity;
    let maxZ = -Infinity;

    for (const cid of slice.componentIds) {
      const comp = model.compById.get(cid);
      if (!comp) continue;
      const pos = layout?.positions?.get(cid) || comp.pos || [0, 0, 0];
      const m = getNormalizedMetricValue(comp, fieldId, model);
      pts.push({ id: cid, comp, x: pos[0], z: pos[2], val: m.val, display: m.display });
      if (pos[0] < minX) minX = pos[0];
      if (pos[0] > maxX) maxX = pos[0];
      if (pos[2] < minZ) minZ = pos[2];
      if (pos[2] > maxZ) maxZ = pos[2];
    }

    if (pts.length === 0) return { pts: [], gx: 0, gz: 0 };

    const spanX = Math.max(4, maxX - minX);
    const spanZ = Math.max(4, maxZ - minZ);
    const padX = spanX * 0.24 + 1.8;
    const padZ = spanZ * 0.24 + 1.8;
    minX -= padX;
    maxX += padX;
    minZ -= padZ;
    maxZ += padZ;

    const gx = 88;
    const gz = 58;
    const values = new Float32Array(gx * gz);
    const support = new Float32Array(gx * gz);
    const sigma = Math.max(1.4, Math.hypot(maxX - minX, maxZ - minZ) * 0.13);
    const twoSigma2 = 2 * sigma * sigma;
    const r02 = (sigma * 0.28) * (sigma * 0.28);

    for (let j = 0; j < gz; j++) {
      const z = minZ + (j / (gz - 1)) * (maxZ - minZ);
      for (let i = 0; i < gx; i++) {
        const x = minX + (i / (gx - 1)) * (maxX - minX);
        let num = 0;
        let den = 0;
        let supSum = 0;
        for (let k = 0; k < pts.length; k++) {
          const p = pts[k];
          const dx = x - p.x;
          const dz = z - p.z;
          const d2 = dx * dx + dz * dz;
          const g = Math.exp(-d2 / twoSigma2);
          const w = g / (d2 + r02);
          num += w * p.val;
          den += w;
          supSum += g;
        }
        const env = 1 - Math.exp(-supSum * 1.45);
        const idx = j * gx + i;
        values[idx] = den > 1e-9 ? (num / den) * env : 0;
        support[idx] = env;
      }
    }

    return { pts, gx, gz, minX, maxX, minZ, maxZ, values, support };
  }

  function draw() {
    const model = store.model;
    const pane = store.getPane(paneId);
    if (!model || !pane) return;
    if (pane.epochId) {
      if (fieldCacheKey) store.registry.clearPane(paneId);
      fieldCacheKey = '';
      fieldGrid = null;
      screenNodes = [];
      locusPickMap.clear();
      renderedCount = 0;
      contourSegmentsCount = 0;
      localHoverId = null;
      tip.classList.add('hidden');
      displayUnavailableHistoricalProjection(stage, canvas, bar, store.theme, 'Historical dependency field unavailable');
      return;
    }
    const slice = store.getSlice(pane.sliceId);
    if (!slice) return;

    const key = `${model.repoKey}:${model.headShort}:${slice.id}:${pane.fieldId}`;
    if (key !== fieldCacheKey) {
      fieldGrid = evaluateFieldGrid(model, slice, pane.fieldId);
      registerLoci(model, slice, pane.fieldId);
      renderSubbar(pane);
      fieldCacheKey = key;
    }

    const rect = stage.getBoundingClientRect();
    const { ctx, w, h } = setupHiDPICanvas(canvas, rect.width, rect.height);
    const pal = getPalette(store.theme);
    ctx.fillStyle = pal.bg;
    ctx.fillRect(0, 0, w, h);

    if (!fieldGrid || fieldGrid.pts.length === 0) {
      ctx.fillStyle = pal.textMuted;
      ctx.font = '500 14px -apple-system, BlinkMacSystemFont, "Inter", sans-serif';
      ctx.textAlign = 'center';
      ctx.fillText('Active slice has 0 components; scalar field is undefined.', w * 0.5, h * 0.5);
      screenNodes = [];
      return;
    }

    const { pts, gx, gz, minX, maxX, minZ, maxZ, values, support } = fieldGrid;
    const padX = 32;
    const padY = 26;
    const drawW = Math.max(80, w - padX * 2);
    const drawH = Math.max(80, h - padY * 2 - 22);
    const worldW = maxX - minX;
    const worldH = maxZ - minZ;
    const scale = Math.min(drawW / worldW, drawH / worldH);
    const plotW = worldW * scale;
    const plotH = worldH * scale;
    const ox = (w - plotW) * 0.5;
    const oy = padY + (drawH - plotH) * 0.5;

    const toScreenX = (wx) => ox + (wx - minX) * scale;
    const toScreenY = (wz) => oy + (wz - minZ) * scale;


    const rasterKey = `${key}:${store.theme}`;
    if (rasterKey !== cachedRasterKey || !cachedRasterCanvas) {
      const off = document.createElement('canvas');
      off.width = gx;
      off.height = gz;
      const octx = off.getContext('2d');
      const img = octx.createImageData(gx, gz);
      const d = img.data;
      const bgRgb = pal.isLight ? [245, 242, 234] : [7, 11, 19];

      for (let idx = 0; idx < gx * gz; idx++) {
        const v = values[idx];
        const sup = support[idx];
        const rgb = sampleColorRamp(v, pal.isLight);
        const a = Math.min(1, sup * 1.15);
        const p4 = idx * 4;
        d[p4] = Math.round(bgRgb[0] + (rgb[0] - bgRgb[0]) * a);
        d[p4 + 1] = Math.round(bgRgb[1] + (rgb[1] - bgRgb[1]) * a);
        d[p4 + 2] = Math.round(bgRgb[2] + (rgb[2] - bgRgb[2]) * a);
        d[p4 + 3] = 255;
      }
      octx.putImageData(img, 0, 0);
      cachedRasterCanvas = off;
      cachedRasterKey = rasterKey;
    }

    ctx.save();
    ctx.imageSmoothingEnabled = true;
    ctx.imageSmoothingQuality = 'high';
    ctx.drawImage(cachedRasterCanvas, ox, oy, plotW, plotH);
    ctx.restore();


    ctx.strokeStyle = pal.gridLine;
    ctx.lineWidth = 1;
    ctx.strokeRect(ox + 0.5, oy + 0.5, plotW - 1, plotH - 1);


    const levels = [0.14, 0.24, 0.34, 0.44, 0.54, 0.64, 0.74, 0.84];
    const cellW = plotW / (gx - 1);
    const cellH = plotH / (gz - 1);
    contourSegmentsCount = 0;

    const edgePt = (eIdx, i, j, v00, v10, v11, v01, thr) => {
      const interp = (a, b) => {
        const denom = b - a;
        if (Math.abs(denom) < 1e-6) return 0.5;
        return Math.max(0, Math.min(1, (thr - a) / denom));
      };
      if (eIdx === 0) return [ox + (i + interp(v00, v10)) * cellW, oy + j * cellH];
      if (eIdx === 1) return [ox + (i + 1) * cellW, oy + (j + interp(v10, v11)) * cellH];
      if (eIdx === 2) return [ox + (i + interp(v01, v11)) * cellW, oy + (j + 1) * cellH];
      return [ox + i * cellW, oy + (j + interp(v00, v01)) * cellH];
    };

    const MS_TABLE = {
      1: [[3, 2]],
      2: [[2, 1]],
      3: [[3, 1]],
      4: [[0, 1]],
      5: [[0, 3], [1, 2]],
      6: [[0, 2]],
      7: [[0, 3]],
      8: [[0, 3]],
      9: [[0, 2]],
      10: [[0, 1], [2, 3]],
      11: [[0, 1]],
      12: [[3, 1]],
      13: [[2, 1]],
      14: [[3, 2]],
    };

    for (let li = 0; li < levels.length; li++) {
      const thr = levels[li];
      const isMajor = li % 2 === 1;
      ctx.strokeStyle = isMajor ? pal.contourMajor : pal.contourMinor;
      ctx.lineWidth = isMajor ? 1.25 : 0.75;
      ctx.beginPath();
      for (let j = 0; j < gz - 1; j++) {
        for (let i = 0; i < gx - 1; i++) {
          const i00 = j * gx + i;
          const v00 = values[i00];
          const v10 = values[i00 + 1];
          const v11 = values[i00 + gx + 1];
          const v01 = values[i00 + gx];
          const mask =
            (v00 >= thr ? 8 : 0) |
            (v10 >= thr ? 4 : 0) |
            (v11 >= thr ? 2 : 0) |
            (v01 >= thr ? 1 : 0);
          const segs = MS_TABLE[mask];
          if (!segs) continue;
          for (const [eA, eB] of segs) {
            const pA = edgePt(eA, i, j, v00, v10, v11, v01, thr);
            const pB = edgePt(eB, i, j, v00, v10, v11, v01, thr);
            ctx.moveTo(pA[0], pA[1]);
            ctx.lineTo(pB[0], pB[1]);
            contourSegmentsCount++;
          }
        }
      }
      ctx.stroke();
    }


    ctx.strokeStyle = pal.gradientVec;
    ctx.lineWidth = 1;
    ctx.beginPath();
    for (let j = 3; j < gz - 3; j += 4) {
      for (let i = 3; i < gx - 3; i += 4) {
        const idx = j * gx + i;
        if (support[idx] < 0.28) continue;
        const dVx = values[idx + 1] - values[idx - 1];
        const dVz = values[idx + gx] - values[idx - gx];
        const mag = Math.hypot(dVx, dVz);
        if (mag < 0.008) continue;
        const len = Math.min(11, 3 + mag * 46);
        const sx = ox + i * cellW;
        const sy = oy + j * cellH;
        const nx = dVx / mag;
        const ny = dVz / mag;
        ctx.moveTo(sx, sy);
        ctx.lineTo(sx + nx * len, sy + ny * len);
      }
    }
    ctx.stroke();


    const extHover = hoveredCompId(store);
    const selComp = selectedCompId(store);
    screenNodes = pts.map((p) => ({
      ...p,
      sx: toScreenX(p.x),
      sy: toScreenY(p.z),
      r: Math.max(4.5, Math.min(10, 4.2 + p.val * 5.2)),
    }));


    const nodeById = new Map(screenNodes.map((n) => [n.id, n]));
    ctx.strokeStyle = pal.isLight ? 'rgba(20, 27, 41, 0.12)' : 'rgba(226, 238, 252, 0.12)';
    ctx.lineWidth = 0.85;
    ctx.beginPath();
    for (const ek of slice.edgeKeys) {
      const e = model.edgeByKey.get(ek);
      if (!e) continue;
      const a = nodeById.get(e.from);
      const b = nodeById.get(e.to);
      if (!a || !b) continue;
      ctx.moveTo(a.sx, a.sy);
      ctx.lineTo(b.sx, b.sy);
    }
    ctx.stroke();

    for (const n of screenNodes) {
      const isHot = n.id === localHoverId || n.id === extHover;
      const isSel = n.id === selComp;
      ctx.beginPath();
      ctx.arc(n.sx, n.sy, n.r + (isHot || isSel ? 3 : 0), 0, Math.PI * 2);
      ctx.fillStyle = isHot || isSel ? pal.hoverStroke : (pal.isLight ? 'rgba(255,255,255,0.9)' : 'rgba(8,14,26,0.88)');
      ctx.fill();
      ctx.lineWidth = isHot || isSel ? 2.2 : 1.5;
      ctx.strokeStyle = isSel ? pal.selectStroke : (n.comp.inScc ? pal.scc : pal.cyan);
      ctx.stroke();

      ctx.beginPath();
      ctx.arc(n.sx, n.sy, Math.max(2, n.r * 0.44), 0, Math.PI * 2);
      ctx.fillStyle = n.comp.inScc ? pal.scc : pal.cyan;
      ctx.fill();
    }

    const metricSelKey = selComp || '';
    if (metricSelKey !== lastMetricPulseComp) {
      lastMetricPulseComp = metricSelKey;
      if (metricSelKey) metricsPulse.trigger(metricSelKey);
      else metricsPulse.stop();
    }
    const mpState = metricsPulse.getState();
    const selNode = selComp ? nodeById.get(selComp) : null;
    if (mpState.active && selNode) {
      ctx.save();
      let pulseEdges = 0;
      for (const ek of slice.edgeKeys) {
        if (pulseEdges >= 24) break;
        const e = model.edgeByKey.get(ek);
        if (!e || (e.from !== selComp && e.to !== selComp)) continue;
        const a = nodeById.get(e.from);
        const b = nodeById.get(e.to);
        if (!a || !b) continue;
        pulseEdges += 1;
        const isOut = e.from === selComp;
        const isCycle = Boolean(a.comp.inScc && b.comp.inScc);
        const col = isCycle ? pal.scc : (isOut ? pal.vermilion : pal.emerald);
        ctx.strokeStyle = col;
        ctx.lineWidth = 1.6;
        ctx.globalAlpha = 0.48 * mpState.ringAlpha;
        ctx.beginPath();
        ctx.moveTo(a.sx, a.sy);
        ctx.lineTo(b.sx, b.sy);
        ctx.stroke();
        for (const pkt of mpState.packets) {
          const px = a.sx + (b.sx - a.sx) * pkt.t;
          const py = a.sy + (b.sy - a.sy) * pkt.t;
          ctx.fillStyle = col;
          ctx.globalAlpha = 0.92 * pkt.alpha;
          ctx.beginPath();
          ctx.arc(px, py, 3.2, 0, Math.PI * 2);
          ctx.fill();
        }
      }
      if (mpState.ringAlpha > 0.01) {
        const ringColor = selNode.comp.fourRealityPosture === 'verified_current' ? pal.emerald : pal.vermilion;
        ctx.strokeStyle = ringColor;
        ctx.lineWidth = 2;
        ctx.globalAlpha = 0.78 * mpState.ringAlpha;
        ctx.beginPath();
        ctx.arc(selNode.sx, selNode.sy, (selNode.r + 6) * mpState.ringScale, 0, Math.PI * 2);
        ctx.stroke();
      }
      ctx.restore();
    }


    const prioritized = [...screenNodes].sort((a, b) => {
      const aPri = (a.id === localHoverId || a.id === extHover ? 10 : 0) + (a.id === selComp ? 8 : 0) + a.val;
      const bPri = (b.id === localHoverId || b.id === extHover ? 10 : 0) + (b.id === selComp ? 8 : 0) + b.val;
      return bPri - aPri;
    });
    const placedBoxes = [];
    ctx.font = '600 10px ui-monospace, "SF Mono", Menlo, monospace';
    ctx.textAlign = 'left';
    ctx.textBaseline = 'middle';

    const humanFieldVal = (val) => ({
      verified_current: 'Verified',
      proven_stale: 'Outdated',
      observed_unproven: 'Unverified',
      intended_unobserved: 'Planned',
    })[val] || val;

    for (const n of prioritized.slice(0, 18)) {
      const label = `${truncateText(n.id, 18)} (${humanFieldVal(n.display)})`;
      const tw = ctx.measureText(label).width + 10;
      const th = 16;
      const lx = Math.min(w - tw - 10, n.sx + n.r + 6);
      const ly = Math.max(14, Math.min(h - 32, n.sy));
      const box = { x0: lx - 2, y0: ly - th * 0.5, x1: lx + tw, y1: ly + th * 0.5 };
      const overlaps = placedBoxes.some(
        (b) => !(box.x1 < b.x0 || box.x0 > b.x1 || box.y1 < b.y0 || box.y0 > b.y1),
      );
      if (overlaps && n.id !== localHoverId && n.id !== extHover && n.id !== selComp) continue;
      placedBoxes.push(box);

      ctx.fillStyle = pal.isLight ? 'rgba(250, 248, 243, 0.88)' : 'rgba(7, 11, 19, 0.82)';
      ctx.fillRect(box.x0, box.y0, tw, th);
      ctx.strokeStyle = n.id === localHoverId || n.id === extHover ? pal.hoverStroke : pal.gridStrong;
      ctx.lineWidth = 1;
      ctx.strokeRect(box.x0 + 0.5, box.y0 + 0.5, tw - 1, th - 1);
      ctx.fillStyle = pal.text;
      ctx.fillText(label, lx + 4, ly + 0.5);
    }


    const rampW = 128;
    const rampH = 8;
    const rx = w - rampW - 18;
    const ry = h - 22;
    for (let k = 0; k < rampW; k++) {
      const rgb = sampleColorRamp(k / (rampW - 1), pal.isLight);
      ctx.fillStyle = `rgb(${rgb[0]},${rgb[1]},${rgb[2]})`;
      ctx.fillRect(rx + k, ry, 1.5, rampH);
    }
    ctx.strokeStyle = pal.gridStrong;
    ctx.strokeRect(rx + 0.5, ry + 0.5, rampW - 1, rampH - 1);
    ctx.fillStyle = pal.textFaint;
    ctx.font = '500 9px ui-monospace, Menlo, monospace';
    ctx.textAlign = 'right';
    ctx.textBaseline = 'bottom';
    ctx.fillText('Low -> High', rx + rampW, ry - 3);
  }

  function findNearestNode(clientX, clientY) {
    const rect = canvas.getBoundingClientRect();
    const x = clientX - rect.left;
    const y = clientY - rect.top;
    let best = null;
    let bestD = 20;
    for (const n of screenNodes) {
      const d = Math.hypot(x - n.sx, y - n.sy);
      if (d < bestD) {
        bestD = d;
        best = { node: n, x, y };
      }
    }
    return best;
  }

  function onPointerMove(e) {
    const hit = findNearestNode(e.clientX, e.clientY);
    if (!hit) {
      if (localHoverId) {
        localHoverId = null;
        tip.classList.add('hidden');
        if (store.hoveredSubject?.fromPaneId === paneId) store.setHover(null);
        draw();
      }
      return;
    }
    localHoverId = hit.node.id;
    tip.textContent = `${hit.node.id} · ${hit.node.display}`;
    tip.classList.remove('hidden');
    const tx = Math.min(stage.clientWidth - 220, Math.max(10, hit.x + 14));
    const ty = Math.min(stage.clientHeight - 36, Math.max(10, hit.y - 26));
    tip.style.transform = `translate(${tx}px, ${ty}px)`;
    store.setHover({
      kind: 'scalar_field_locus',
      id: hit.node.id,
      label: hit.node.id,
      fromPaneId: paneId,
    });
    draw();
  }

  function onPointerLeave() {
    localHoverId = null;
    tip.classList.add('hidden');
    if (store.hoveredSubject?.fromPaneId === paneId) store.setHover(null);
    draw();
  }

  function onClick(e) {
    store.setActivePane(paneId);
    const hit = findNearestNode(e.clientX, e.clientY);
    if (!hit) return;
    const pid = locusPickMap.get(hit.node.id);
    const rec = pid ? store.registry.resolve(pid) : null;
    if (rec) store.selectRecord(rec);
  }

  canvas.addEventListener('pointermove', onPointerMove);
  canvas.addEventListener('pointerleave', onPointerLeave);
  canvas.addEventListener('click', onClick);

  const ro = new ResizeObserver(() => draw());
  ro.observe(stage);

  draw();

  return {
    update: () => draw(),
    resize: () => draw(),
    destroy: () => {
      metricsPulse.destroy();
      ro.disconnect();
      canvas.removeEventListener('pointermove', onPointerMove);
      canvas.removeEventListener('pointerleave', onPointerLeave);
      canvas.removeEventListener('click', onClick);
      store.registry.clearPane(paneId);
    },
    getMetrics: () => ({
      paneId,
      representation: 'field',
      width: stage.clientWidth,
      height: stage.clientHeight,
      lociCount: screenNodes.length,
      isoContourSegments: contourSegmentsCount,
      renderedPrimitivesCount: renderedCount,
    }),
  };
}





// The journal describes repository activity. It cannot award verification to a slice.
function localRunEvidence(store, pane) {
  const model = store.model;
  const truth = model.governanceTruth;
  const source = model.raw?.governance_scene?.source;
  if (pane.epochId || model.sourceFree || store.adapter?.surface !== 'local_desktop' ||
      store.isRemoteReadOnly() || !truth?.available || truth.sourceMode !== 'local_sqlite' ||
      !source || !truth.trajectories?.length || !/^(?:[a-f0-9]{40}|[a-f0-9]{64})$/i.test(model.headSha) ||
      truth.observedHeadSha !== model.headSha.toLowerCase() ||
      !source.repo_scope || source.repo_scope !== (model.repoScope || model.repository) ||
      (source.repository_name && source.repository_name !== model.repository) ||
      (source.repo_id && source.repo_id !== (model.raw.repo_id || model.repoKey)) ||
      (source.observed_tree_sha && source.observed_tree_sha !== model.raw.mesh?.revision?.tree_sha)) return null;
  return truth.trajectories;
}

function appendRecordedRun(list, run) {
  const strings = values => values.filter(value => typeof value === 'string' && value.trim());
  const inspected = new Set(strings(run.inspected_files));
  const modified = [...new Set(strings(run.modified_files))];
  const gaps = modified.filter(path => !inspected.has(path));
  const checks = run.checks;
  const failed = checks.filter(check => check.status === 'failed').length;
  const passed = checks.filter(check => check.status === 'passed').length;
  const card = el('div', 'gov-card');
  card.style.overflowWrap = 'anywhere';
  const top = el('div', 'gov-card-top');
  top.appendChild(el('span', 'gov-card-title', 'Repository run'));
  top.appendChild(el('span', 'gov-clock-chip', run.task_id || run.run_id));
  card.appendChild(top);
  const intent = run.derived_intent || run.original_intent;
  if (intent) card.appendChild(el('div', 'gov-card-note', intent));

  function group(label, rows) {
    if (!rows.length) return;
    const section = el('details', 'gov-mini-details');
    const summary = el('summary', 'gov-mini-summary', label);
    summary.style.listStyle = 'revert';
    section.appendChild(summary);
    for (const row of rows) section.appendChild(el('div', 'gov-subline mono', row));
    card.appendChild(section);
  }

  if (modified.length) {
    const matched = modified.length - gaps.length;
    const label = 'Changed files with a recorded inspection';
    const meter = el('meter');
    meter.max = modified.length;
    meter.value = matched;
    meter.setAttribute('aria-label', label);
    meter.style.width = '100%';
    card.appendChild(el('div', 'gov-card-note', 'Inspection records · ' + matched + ' of ' + modified.length + ' changed files'));
    card.appendChild(meter);
    group('No matching inspection (' + gaps.length + ')', gaps);
    group('Matching inspections (' + matched + ')', modified.filter(path => inspected.has(path)));
  } else {
    card.appendChild(el('div', 'gov-card-note', 'No changed files recorded'));
  }

  if (checks.length) {
    const counts = el('div', 'gov-card-meta');
    for (const [count, label, color] of [[failed, 'failed', 'warn'], [passed, 'passed', 'ok'],
      [checks.length - failed - passed, 'other', 'cyan']]) {
      if (count) counts.appendChild(el('span', 'gov-badge ' + color, count + ' ' + label));
    }
    card.appendChild(counts);
    group('Recorded checks (' + checks.length + ')', checks.map(check => check.status + ' · ' + check.name));
  } else {
    card.appendChild(el('div', 'gov-card-note', 'No checks recorded'));
  }
  group('Unresolved assumptions', strings(run.unresolved_assumptions));
  group('Shortcut warnings', strings(run.shortcut_risk_signals));
  card.appendChild(el('p', 'gov-card-note', 'Journal sample across the repository. Lists may be incomplete. Only independent receipts establish verification.'));
  list.appendChild(card);
}

function createGovernanceView(containerEl, store, paneId) {
  const root = el('div', 'planar-root planar-governance');
  const bar = el('div', 'planar-subbar');
  const cols = el('div', 'gov-columns');
  root.appendChild(bar);
  root.appendChild(cols);
  containerEl.replaceChildren(root);

  let lastKey = '';
  let lastModel = null;
  let renderedCount = 0;
  let cardElements = [];

  function syncHighlight() {
    const extComp = hoveredCompId(store);
    const selId = store.selectedRecord?.primitive_id || null;
    for (const item of cardElements) {
      const hot = Boolean(extComp && item.comps.includes(extComp));
      const sel = Boolean(selId && item.primitiveId === selId);
      item.el.classList.toggle('is-brushed', hot);
      item.el.classList.toggle('is-selected', sel);
    }
  }

  function render() {
    const model = store.model;
    const pane = store.getPane(paneId);
    if (!model || !pane) return;
    const slice = store.getSlice(pane.sliceId);
    if (!slice) return;

    const epochDetail = pane.epochId ? store.getEpochDetail(pane.epochId) : null;
    const runs = localRunEvidence(store, pane);
    const renderKey = `${model.repoKey}:${model.headSha}:${slice.id}:${pane.epochId || 'HEAD'}:${epochDetail ? '1' : '0'}:${Boolean(runs)}`;
    if (renderKey === lastKey && model === lastModel) {
      syncHighlight();
      return;
    }
    lastKey = renderKey;
    lastModel = model;

    store.registry.clearPane(paneId);
    renderedCount = 0;
    cardElements = [];

    const compSet = new Set(slice.componentIds);
    const overlayAvailable = model.overlay?.status !== 'unavailable' &&
      (!model.sourceFree || (!pane.epochId && model.overlay.coverage?.binding_status === 'observed'));
    const bindings = overlayAvailable
      ? (model.overlay?.bindings || []).filter((b) => compSet.has(stripCanonicalPrefix(b.component_id)))
      : [];
    const contributionCoverage = pane.epochId ? epochDetail?.coverage : model.historyEpochs.coverage;
    const sourceContribs = pane.epochId ? epochDetail?.contributions : model.contributions;
    const attributionAvailable = Array.isArray(sourceContribs) && (model.sourceFree
      ? contributionCoverage?.contribution_status === 'observed'
      : contributionCoverage?.contribution_status !== 'unavailable');
    const sliceContribs = attributionAvailable ? sourceContribs.filter((u) =>
      (u.component_ids || []).some((cid) => compSet.has(stripCanonicalPrefix(cid))),
    ) : [];


    bar.replaceChildren();
    const left = el('div', 'planar-subbar-group');
    left.appendChild(el('span', 'planar-stat-pill accent', 'Custody & Verification'));
    left.appendChild(el('span', 'planar-stat-pill', overlayAvailable ? `${bindings.length} bindings` : 'No overlay bindings'));
    left.appendChild(el('span', 'planar-stat-pill', attributionAvailable
      ? `${sliceContribs.length} commits` : 'No commits loaded'));
    if (epochDetail) {
      left.appendChild(el('span', 'planar-stat-pill ok', `Epoch: ${epochDetail.label}`));
    }
    bar.appendChild(left);

    cols.replaceChildren();


    const col1 = el('section', 'gov-col');
    const h1 = el('div', 'gov-col-head');
    h1.appendChild(el('h3', '', 'Recorded Decapod Intent'));
    if (overlayAvailable) h1.appendChild(el('span', 'gov-col-count', `${bindings.length}`));
    col1.appendChild(h1);
    col1.appendChild(el('p', 'gov-col-desc', 'Co-located governance overlay bindings scoped to the active slice.'));

    const list1 = el('div', 'gov-card-list');
    if (bindings.length === 0) {
      const empty = el('div', 'gov-empty-box');
      empty.setAttribute('role', 'status');
      empty.appendChild(el('strong', '', overlayAvailable
        ? '0 co-located governance bindings in this slice' : 'Governance bindings are unavailable for this observation.'));
      empty.appendChild(
        el(
          'p',
          '',
          overlayAvailable ? 'The supplied overlay has no bindings in this slice.' : 'Structural projections do not establish task or spec links.',
        ),
      );
      list1.appendChild(empty);
    } else {
      for (const b of bindings) {
        const cid = stripCanonicalPrefix(b.component_id);
        const tasks = Array.isArray(b.linked_tasks) ? b.linked_tasks : [];
        const specs = Array.isArray(b.linked_specs) ? b.linked_specs : [];
        const pid = store.registry.register({
          primitive_id: `governance_binding:${paneId}:${cid}`,
          primitive_kind: 'governance_binding',
          title: `Binding: ${cid}`,
          subtitle: `${tasks.length} tasks · ${specs.length} specs`,
          subject_refs: [
            `component:${cid}`,
            `repo:${model.repository}`,
            `rev:${model.headShort}`,
            ...tasks.slice(0, 6).map((t) => `task:${t}`),
          ],
          revision_clock: {
            source_rev: model.headSha,
            governance_rev: b.revision_sha || model.headShort,
            source_clock: model.extractedAt,
            governance_clock: model.extractedAt,
          },
          derivation: {
            formula_or_method: 'Direct co-located Decapod overlay binding from the host-adapter overlay.bindings',
            parameters: { task_count: tasks.length, spec_count: specs.length, status: b.status || 'observed' },
            is_computed_representation: false,
          },
          epistemic_class: 'governance_binding_overlay',
          coverage_and_limits:
            'Reflects recorded Decapod overlay links only; binding does not imply formal verification or runtime soundness.',
          summary_facts: [
            `Component: ${cid}`,
            `Linked tasks: ${tasks.length > 0 ? tasks.join(', ') : 'none'}`,
            `Linked specs: ${specs.length > 0 ? specs.join(', ') : 'none'}`,
          ],
          representation: 'governance',
          pane_id: paneId,
          metadata: { shortId: cid, componentId: cid, tasks, specs },
        });
        store.registry.markRendered(pid);
        renderedCount++;
        const rec = store.registry.resolve(pid);

        const card = el('button', 'gov-card');
        card.type = 'button';
        const top = el('div', 'gov-card-top');
        top.appendChild(el('span', 'gov-card-title mono', cid));
        top.appendChild(el('span', 'gov-badge gold', b.status || 'bound'));
        card.appendChild(top);
        const meta = el('div', 'gov-card-meta');
        meta.appendChild(el('span', '', `Tasks: ${tasks.length}`));
        meta.appendChild(el('span', '', `Specs: ${specs.length}`));
        card.appendChild(meta);
        if (specs.length > 0) {
          card.appendChild(el('div', 'gov-card-foot mono', specs.slice(0, 2).join(' · ')));
        }
        card.addEventListener('click', () => {
          store.setActivePane(paneId);
          store.selectRecord(rec);
          syncHighlight();
        });
        card.addEventListener('pointerenter', () => {
          store.setHover({ kind: 'component_node', id: cid, label: cid, fromPaneId: paneId });
        });
        card.addEventListener('pointerleave', () => {
          if (store.hoveredSubject?.fromPaneId === paneId) store.setHover(null);
        });
        list1.appendChild(card);
        cardElements.push({ el: card, comps: [cid], primitiveId: rec.primitive_id });
      }
    }
    col1.appendChild(list1);
    const trackedHistCard = el('section', 'tracked-context-card');
    trackedHistCard.setAttribute('aria-label', 'Historical tracked Decapod context');
    const histRev = epochDetail?.commit_sha || model.headSha || '';
    renderTrackedContextCard(trackedHistCard, store, paneId, {
      rev: histRev,
      heading: 'Historical Tracked .decapod Context',
    });
    col1.appendChild(trackedHistCard);
    cols.appendChild(col1);


    const col2 = el('section', 'gov-col');
    const h2 = el('div', 'gov-col-head');
    h2.appendChild(el('h3', '', 'Observed Contributions'));
    if (attributionAvailable) h2.appendChild(el('span', 'gov-col-count', `${sliceContribs.length}`));
    col2.appendChild(h2);
    col2.appendChild(el('p', 'gov-col-desc', 'Git changes and commit-message references. Custody and governance time require separate evidence.'));

    const buckets = [
      { key: 'checkpoint_trailer_observed', label: 'Checkpoint Trailer Observed', cls: 'warn' },
      { key: 'pr_linked_no_checkpoint', label: 'PR or Task Mention', cls: 'cyan' },
      { key: 'unlinked_observed', label: 'Unlinked Observed Git Commits', cls: 'slate' },
    ];

    const list2 = el('div', 'gov-card-list');
    if (sliceContribs.length === 0) {
      const empty = el('div', 'gov-empty-box');
      empty.setAttribute('role', 'status');
      empty.appendChild(el('strong', '', attributionAvailable
        ? '0 sampled contributions touch this slice' : 'Contribution attribution is unavailable for this observation.'));
      if (!attributionAvailable) empty.appendChild(el('p', '', 'The supplied structure does not establish who changed it.'));
      list2.appendChild(empty);
    } else {
      for (const bucket of buckets) {
        const items = sliceContribs.filter((u) => {
          if (u.checkpoint_count > 0) return bucket.key === 'checkpoint_trailer_observed';
          const observedClass = u.epistemic_class === 'release_cut' ? 'unlinked_observed' : u.epistemic_class;
          return observedClass === bucket.key;
        });
        if (items.length === 0) continue;

        const grpHead = el('div', 'gov-group-head');
        grpHead.appendChild(el('span', `gov-badge ${bucket.cls}`, bucket.label));
        grpHead.appendChild(el('span', 'gov-group-cnt', `${items.length}`));
        list2.appendChild(grpHead);

        for (const u of items.slice(0, 12)) {
          const isUnlinked = bucket.key === 'unlinked_observed';
          const activity = contributionActivity(u);
          const touchedComps = (u.component_ids || []).map((id) => stripCanonicalPrefix(id));
          const refs = [
            `commit:${u.source_short || u.source_rev}`,
            `repo:${model.repository}`,
            ...touchedComps.slice(0, 6).map((c) => `component:${c}`),
          ];
          const pid = store.registry.register({
            primitive_id: `contribution_record:${paneId}:${u.id}`,
            primitive_kind: 'contribution_record',
            title: `${u.source_short || 'commit'} · ${u.title}`,
            subtitle: `${u.author} · ${u.commit_count} commit(s) · ${activity.delta}`,
            subject_refs: refs,
            revision_clock: {
              source_rev: u.source_rev,
              governance_rev: null,
              source_clock: u.source_clock || null,
              governance_clock: null,
            },
            derivation: {
              formula_or_method: 'Direct Git commit log + Decapod-Checkpoint trailer extraction',
              parameters: {
                checkpoint_count: u.checkpoint_count,
                touches_specs: Boolean(u.touches_specs),
                pr_number: u.pr_number || null,
              },
              is_computed_representation: false,
            },
            epistemic_class: bucket.key,
            coverage_and_limits:
              'Commit-message metadata is an observation of Git history. Custody and governance time are unavailable from this source.',
            summary_facts: [
              `Source clock: ${u.source_short} @ ${(u.source_clock || '').slice(0, 10) || 'unknown'}`,
              ...(u.task_id ? [`Commit-message task mention: ${u.task_id}`] : []),
              `Scope: ${activity.scope} · ${touchedComps.length} linked components (${activity.delta})`,
            ],
            representation: 'governance',
            pane_id: paneId,
            drilldown_available: { open_diff: true, amnion: true },
            metadata: {
              sha: u.source_rev,
              shortSha: u.source_short,
              contributionId: u.id,
              shortId: touchedComps[0] || null,
              epistemicClass: bucket.key,
            },
          });
          store.registry.markRendered(pid);
          renderedCount++;
          const rec = store.registry.resolve(pid);

          const card = el('button', 'gov-card');
          card.type = 'button';
          const top = el('div', 'gov-card-top');
          top.appendChild(el('span', 'gov-card-title', truncateText(u.title, 44)));
          top.appendChild(el('span', 'gov-sha mono', u.source_short));
          card.appendChild(top);

          const clocks = el('div', 'gov-clocks');
          const sc = el('span', 'gov-clock-chip');
          sc.appendChild(el('em', '', 'SRC'));
          sc.appendChild(document.createTextNode((u.source_clock || '').slice(0, 10) || 'n/a'));
          clocks.appendChild(sc);
          card.appendChild(clocks);

          const foot = el('div', 'gov-card-foot');
          const compTail = touchedComps.length > 0 ? ` · ${touchedComps.slice(0, 2).join(', ')}` : '';
          foot.textContent = isUnlinked
            ? `Unlinked · ${activity.delta}${compTail}`
            : `${u.checkpoint_count} checkpoint${u.checkpoint_count === 1 ? '' : 's'} · ${activity.delta}${compTail}`;
          card.appendChild(foot);

          card.addEventListener('click', () => {
            store.setActivePane(paneId);
            store.selectRecord(rec);
            syncHighlight();
          });
          card.addEventListener('pointerenter', () => {
            if (touchedComps[0]) {
              store.setHover({ kind: 'component_node', id: touchedComps[0], label: touchedComps[0], fromPaneId: paneId });
            }
          });
          card.addEventListener('pointerleave', () => {
            if (store.hoveredSubject?.fromPaneId === paneId) store.setHover(null);
          });
          list2.appendChild(card);
          cardElements.push({ el: card, comps: touchedComps, primitiveId: rec.primitive_id });
        }
      }
    }
    col2.appendChild(list2);
    cols.appendChild(col2);


    const col3 = el('section', 'gov-col');
    const h3 = el('div', 'gov-col-head');
    h3.appendChild(el('h3', '', 'Verification'));
    col3.appendChild(h3);
    col3.appendChild(el('p', 'gov-col-desc', 'Module verification posture and active checks for this view.'));


    const frCounts = { verified_current: 0, proven_stale: 0, observed_unproven: 0, intended_unobserved: 0 };
    for (const cid of slice.componentIds) {
      const c = model.compById.get(cid);
      if (c && frCounts[c.fourRealityPosture] !== undefined) frCounts[c.fourRealityPosture]++;
    }
    const frBox = el('div', 'gov-four-reality');
    frBox.appendChild(el('div', 'gov-fr-title', `VERIFICATION POSTURE (${slice.componentIds.length} MODULES)`));
    const frGrid = el('div', 'gov-fr-grid');
    for (const [k, lbl, cls] of [
      ['verified_current', 'Verified', 'ok'],
      ['proven_stale', 'Outdated', 'warn'],
      ['observed_unproven', 'Unverified', 'cyan'],
      ['intended_unobserved', 'Planned', 'violet'],
    ]) {
      const cell = el('div', `gov-fr-cell ${cls}`);
      cell.appendChild(el('strong', '', String(frCounts[k])));
      cell.appendChild(el('span', '', lbl));
      frGrid.appendChild(cell);
    }
    frBox.appendChild(frGrid);
    col3.appendChild(frBox);

    const list3 = el('div', 'gov-card-list');
    for (const run of runs || []) appendRecordedRun(list3, run);
    const allChannels = [
      {
        key: 'validation',
        title: 'Validation',
        subtitle: 'Tests · CI · validation gate',
        data: model.verificationStatus?.validation || { status: 'observed', note: 'Validation telemetry channel.' },
        cls: 'cyan',
      },
      {
        key: 'formal_anneal',
        title: 'Formal Verification',
        subtitle: 'Formal Theorem Proofs',
        data: model.verificationStatus?.formal_anneal || { status: 'provider_not_configured', note: '' },
        cls: 'slate',
      },
      {
        key: 'bounded_anomaly_tear',
        title: 'Bounded Simulation',
        subtitle: 'Bounded State Exploration',
        data: model.verificationStatus?.bounded_anomaly_tear || { status: 'provider_not_configured', note: '' },
        cls: 'slate',
      },
    ];
    const channels = allChannels.filter((ch) => (ch.data?.status || 'provider_not_configured') !== 'provider_not_configured');
    h3.appendChild(el('span', 'gov-col-count', `${channels.length}`));

    for (const ch of channels) {
      const status = ch.data?.status || 'provider_not_configured';
      const pid = store.registry.register({
        primitive_id: `verification_channel:${paneId}:${ch.key}`,
        primitive_kind: 'verification_channel',
        title: ch.title,
        subtitle: `${ch.subtitle} · ${status}`,
        subject_refs: [`repo:${model.repository}`, `rev:${model.headShort}`, `channel:${ch.key}`],
        revision_clock: {
          source_rev: model.headSha,
          governance_rev: model.headShort,
          source_clock: model.extractedAt,
          governance_clock: model.extractedAt,
        },
        derivation: {
          formula_or_method: 'Direct verification channel status from the repository verification_status',
          parameters: { channel: ch.key, status },
          is_computed_representation: false,
        },
        epistemic_class: status === 'provider_not_configured' ? 'observed_unproven' : 'governance_binding_overlay',
        coverage_and_limits:
          ch.data?.note || 'Independent verification channel; never conflated with validation or checkpoint custody.',
        summary_facts: [
          `Channel: ${ch.key}`,
          `Status: ${status}`,
          `Slice verified_current: ${frCounts.verified_current}/${slice.componentIds.length}`,
        ],
        representation: 'governance',
        pane_id: paneId,
        metadata: { channel: ch.key, status },
      });
      store.registry.markRendered(pid);
      renderedCount++;
      const rec = store.registry.resolve(pid);

      const card = el('button', 'gov-card channel-card');
      card.type = 'button';
      const top = el('div', 'gov-card-top');
      top.appendChild(el('span', 'gov-card-title', ch.title));
      top.appendChild(el('span', `gov-badge ${status === 'provider_not_configured' ? 'slate' : ch.cls} mono`, status));
      card.appendChild(top);
      card.appendChild(el('div', 'gov-card-sub', ch.subtitle));
      card.appendChild(el('p', 'gov-card-note', ch.data?.note || ''));
      card.addEventListener('click', () => {
        store.setActivePane(paneId);
        store.selectRecord(rec);
        syncHighlight();
      });
      list3.appendChild(card);
      cardElements.push({ el: card, comps: [], primitiveId: rec.primitive_id });
    }
    col3.appendChild(list3);
    cols.appendChild(col3);

    syncHighlight();
  }

  render();

  return {
    update: () => render(),
    resize: () => {},
    destroy: () => {
      store.registry.clearPane(paneId);
    },
    getMetrics: () => ({
      paneId,
      representation: 'governance',
      width: root.clientWidth,
      height: root.clientHeight,
      cardsRendered: cardElements.length,
      renderedPrimitivesCount: renderedCount,
    }),
  };
}





function createSourceView(containerEl, store, paneId) {
  const root = el('div', 'planar-root planar-source');
  const bar = el('div', 'planar-subbar');
  const gitBar = el('div', 'source-git-toolbar');
  const gitBanner = el('div', 'source-git-banner hidden');
  gitBanner.setAttribute('role', 'status');
  const body = el('div', 'source-split');
  const nav = el('aside', 'source-nav');
  nav.id = `source-navigation-${paneId}`;
  const reader = el('section', 'source-reader');
  body.appendChild(nav);
  body.appendChild(reader);
  root.appendChild(bar);
  root.appendChild(gitBar);
  root.appendChild(gitBanner);
  root.appendChild(body);
  containerEl.replaceChildren(root);

  let navMode = 'files';
  let expandedCompId = null;
  let activeFile = null;
  let activeLine = 1;
  let diffRequest;
  let activeDiffSha = null;
  let activeDiffTitle = '';
  let renderedCount = 0;
  let lastStructureKey = '';
  let loadingToken = 0;
  let modelAtStructure = null;
  let destroyed = false;
  let showCompactFiles = false;
  let sourceFilterQuery = '';
  const expandedFileLimits = new Set();
  let lastLoadedSource = null;
  let gitRefsData = null;
  let gitRefsLoadedKey = '';
  let gitSelectedRef = '';
  let gitCommitsData = null;
  let gitCommitsPage = 1;
  let gitTreePath = '';
  let gitTreeData = null;
  let gitBannerMsg = '';
  let gitBannerIsError = false;
  let gitBannerCanRecover = false;
  let gitRequestAbort = null;

  function setGitBanner(msg = '', { isError = false, canRecover = false } = {}) {
    gitBannerMsg = String(msg || '');
    gitBannerIsError = Boolean(isError);
    gitBannerCanRecover = Boolean(canRecover);
    gitBanner.replaceChildren();
    if (!gitBannerMsg) {
      gitBanner.classList.add('hidden');
      gitBanner.classList.remove('is-error');
      return;
    }
    gitBanner.classList.remove('hidden');
    gitBanner.classList.toggle('is-error', gitBannerIsError);
    gitBanner.appendChild(el('span', '', gitBannerMsg));
    const btnGroup = el('div', 'planar-subbar-group');
    if (gitBannerCanRecover) {
      const recBtn = el('button', 'planar-mini-btn', 'Recover access');
      recBtn.type = 'button';
      recBtn.addEventListener('click', async () => {
        const res = await store.resetGitAccess();
        setGitBanner(res?.ok ? 'Git access reset. Retry your read.' : (res?.error || 'Unable to reset Git access.'), { isError: !res?.ok });
      });
      btnGroup.appendChild(recBtn);
    }
    const dismissBtn = el('button', 'planar-mini-btn', 'Dismiss');
    dismissBtn.type = 'button';
    dismissBtn.addEventListener('click', () => setGitBanner(''));
    btnGroup.appendChild(dismissBtn);
    gitBanner.appendChild(btnGroup);
  }

  async function ensureGitRefsLoaded() {
    const key = `${store.repoKey}:${store.model?.headSha || ''}`;
    if (gitRefsLoadedKey === key && gitRefsData) return;
    gitRefsLoadedKey = key;
    const res = await store.fetchGitRefs();
    if (destroyed || gitRefsLoadedKey !== key) return;
    if (res && !res.error) {
      gitRefsData = res;
      if (!gitSelectedRef) gitSelectedRef = res.default_branch || '';
      renderGitToolbar();
    }
  }

  async function loadGitCommitsPage(ref, page = 1) {
    gitRequestAbort?.abort();
    gitRequestAbort = new AbortController();
    const res = await store.fetchGitCommits({ ref, page, perPage: 25, signal: gitRequestAbort.signal });
    if (destroyed || gitRequestAbort.signal.aborted) return;
    if (res?.error) {
      setGitBanner(res.error, { isError: true, canRecover: /denied|auth|access|permission/i.test(res.error) });
      return;
    }
    gitCommitsData = res;
    gitCommitsPage = page;
    navMode = 'diffs';
    renderNavAndRegistry();
  }

  async function loadGitTree(rev, dirPath = '') {
    gitRequestAbort?.abort();
    gitRequestAbort = new AbortController();
    const res = await store.fetchGitTree({ rev, path: dirPath, signal: gitRequestAbort.signal });
    if (destroyed || gitRequestAbort.signal.aborted) return;
    if (res?.error) {
      setGitBanner(res.error, { isError: true, canRecover: /denied|auth|access|permission/i.test(res.error) });
      return;
    }
    gitTreeData = res;
    gitTreePath = dirPath;
    navMode = 'tree';
    renderNavAndRegistry();
  }

  function renderGitToolbar() {
    gitBar.replaceChildren();
    const basis = store.getPaneSourceBasis(paneId);
    const activeRev = activeDiffSha || basis?.revision || store.model?.headSha || '';

    const refSel = el('select', 'source-git-select mono');
    refSel.setAttribute('aria-label', 'Select branch or tag');
    const defOpt = el('option', '', gitRefsData?.default_branch ? `Branch: ${gitRefsData.default_branch}` : `Ref: ${store.model?.defaultBranch || 'HEAD'}`);
    defOpt.value = gitRefsData?.default_branch || '';
    refSel.appendChild(defOpt);
    for (const b of (gitRefsData?.branches || [])) {
      if (b.name === gitRefsData?.default_branch) continue;
      const opt = el('option', '', `Branch: ${b.name} (${b.short_sha})`);
      opt.value = b.name;
      refSel.appendChild(opt);
    }
    for (const t of (gitRefsData?.tags || [])) {
      const opt = el('option', '', `Tag: ${t.name} (${t.short_sha})`);
      opt.value = t.name;
      refSel.appendChild(opt);
    }
    refSel.value = gitSelectedRef || '';
    refSel.addEventListener('change', () => {
      gitSelectedRef = refSel.value;
      loadGitCommitsPage(gitSelectedRef, 1);
    });
    gitBar.appendChild(refSel);

    const lookupInput = el('input', 'source-git-input mono');
    lookupInput.type = 'search';
    lookupInput.placeholder = 'Full SHA or ref\u2026';
    lookupInput.setAttribute('aria-label', 'Lookup commit SHA or ref');
    const lookupBtn = el('button', 'planar-mini-btn', 'Inspect');
    lookupBtn.type = 'button';
    const runLookup = async () => {
      const q = lookupInput.value.trim();
      if (!q) return;
      gitRequestAbort?.abort();
      gitRequestAbort = new AbortController();
      const res = await store.fetchGitCommit({ ref: q, signal: gitRequestAbort.signal });
      if (destroyed || gitRequestAbort.signal.aborted) return;
      if (res?.error) {
        setGitBanner(res.error, { isError: true, canRecover: /denied|auth|access|permission/i.test(res.error) });
        return;
      }
      setGitBanner('');
      navMode = 'diffs';
      activeDiffSha = res.sha;
      renderNavAndRegistry();
      loadDiffIntoReader(res.sha, res.subject || res.short_sha, { parentSha: res.parents?.[0] || '', treeSha: res.tree_sha || '' });
    };
    lookupBtn.addEventListener('click', runLookup);
    lookupInput.addEventListener('keydown', (e) => {
      if (e.key === 'Enter') {
        e.preventDefault();
        runLookup();
      }
    });
    gitBar.appendChild(lookupInput);
    gitBar.appendChild(lookupBtn);

    const treeBtn = el('button', `planar-mini-btn${navMode === 'tree' ? ' active' : ''}`, 'Tree / .decapod');
    treeBtn.type = 'button';
    treeBtn.addEventListener('click', () => loadGitTree(activeRev, ''));
    gitBar.appendChild(treeBtn);

    const refreshBtn = el('button', 'planar-mini-btn', 'Refresh');
    refreshBtn.type = 'button';
    refreshBtn.title = 'Check latest head without discarding pinned comparison';
    refreshBtn.addEventListener('click', async () => {
      const head = await store.fetchRepoHead();
      if (destroyed) return;
      if (head?.error) {
        setGitBanner(head.error, { isError: true, canRecover: /denied|auth|access|permission/i.test(head.error) });
        return;
      }
      const curSha = store.model?.headSha || '';
      if (head?.sha && curSha && head.sha !== curSha) {
        setGitBanner(`Newer head ${head.sha.slice(0, 8)} is available on ${head.branch || 'default branch'}. Pinned comparison remains preserved.`);
      } else {
        setGitBanner(`Pinned revision ${String(activeRev || curSha).slice(0, 8)} is up to date.`);
      }
      if (activeFile && !activeDiffSha) {
        loadFileIntoReader(activeFile, activeLine, { isRefresh: true, bypassCache: true });
      }
    });
    gitBar.appendChild(refreshBtn);
  }

  function detectCodeLang(filePath) {
    const ext = String(filePath || '').split('.').pop()?.toLowerCase() || '';
    if (ext === 'go') return 'go';
    if (ext === 'rs') return 'rust';
    if (['js', 'mjs', 'cjs', 'ts', 'tsx', 'jsx'].includes(ext)) return 'js';
    if (ext === 'py') return 'py';
    if (ext === 'sql') return 'sql';
    if (ext === 'css' || ext === 'scss') return 'css';
    if (ext === 'json') return 'json';
    if (['md', 'mdx'].includes(ext)) return 'md';
    return 'generic';
  }

  const LANG_KEYWORDS = {
    go: new Set(['package', 'import', 'func', 'type', 'struct', 'interface', 'var', 'const', 'return', 'if', 'else', 'for', 'range', 'switch', 'case', 'default', 'defer', 'go', 'chan', 'select', 'map', 'break', 'continue', 'fallthrough', 'nil', 'true', 'false', 'iota', 'make', 'new', 'len', 'cap', 'append', 'error']),
    rust: new Set(['fn', 'let', 'mut', 'pub', 'struct', 'enum', 'impl', 'trait', 'use', 'mod', 'match', 'if', 'else', 'for', 'in', 'while', 'loop', 'return', 'async', 'await', 'where', 'type', 'const', 'static', 'ref', 'move', 'unsafe', 'crate', 'self', 'Self', 'super', 'true', 'false', 'Some', 'None', 'Ok', 'Err', 'Result', 'Option']),
    js: new Set(['import', 'export', 'from', 'default', 'function', 'const', 'let', 'var', 'return', 'if', 'else', 'for', 'of', 'in', 'while', 'switch', 'case', 'break', 'continue', 'try', 'catch', 'finally', 'throw', 'new', 'class', 'extends', 'async', 'await', 'typeof', 'instanceof', 'null', 'undefined', 'true', 'false', 'this', 'super', 'interface', 'type', 'readonly', 'as']),
    py: new Set(['def', 'class', 'import', 'from', 'as', 'return', 'if', 'elif', 'else', 'for', 'in', 'while', 'try', 'except', 'finally', 'raise', 'with', 'yield', 'async', 'await', 'pass', 'break', 'continue', 'lambda', 'and', 'or', 'not', 'is', 'None', 'True', 'False', 'self']),
    sql: new Set(['SELECT', 'FROM', 'WHERE', 'INSERT', 'INTO', 'VALUES', 'UPDATE', 'SET', 'DELETE', 'CREATE', 'TABLE', 'ALTER', 'DROP', 'INDEX', 'VIEW', 'FUNCTION', 'RETURNS', 'BEGIN', 'END', 'AS', 'JOIN', 'LEFT', 'RIGHT', 'INNER', 'ON', 'AND', 'OR', 'NOT', 'NULL', 'PRIMARY', 'KEY', 'REFERENCES', 'DEFAULT', 'CHECK', 'POLICY', 'SECURITY', 'DEFINER', 'GRANT', 'REVOKE', 'select', 'from', 'where', 'create', 'table', 'function', 'returns', 'begin', 'end', 'as', 'and', 'or', 'not', 'null']),
    css: new Set(['@media', '@keyframes', '@supports', '@import', 'from', 'to', 'important', 'var', 'calc', 'clamp', 'min', 'max', 'color-mix']),
    json: new Set(['true', 'false', 'null']),
    md: new Set(),
    generic: new Set(),
  };

  function appendHighlightedCodeLine(parent, lineText, lang) {
    const text = String(lineText || '');
    if (!text) {
      parent.textContent = ' ';
      return;
    }
    if (lang === 'md') {
      if (/^\s*#{1,6}\s+/.test(text)) {
        parent.appendChild(el('span', 'tok-fn', text));
        return;
      }
      if (/^\s*```/.test(text)) {
        parent.appendChild(el('span', 'tok-com', text));
        return;
      }
      const mdRe = /(`[^`]+`)|(\*\*[^*]+\*\*)|(\[[^\]]+\]\([^)]+\))/g;
      let last = 0;
      let mm;
      while ((mm = mdRe.exec(text)) !== null) {
        if (mm.index > last) parent.appendChild(document.createTextNode(text.slice(last, mm.index)));
        if (mm[1]) parent.appendChild(el('span', 'tok-str', mm[1]));
        else if (mm[2]) parent.appendChild(el('span', 'tok-typ', mm[2]));
        else if (mm[3]) parent.appendChild(el('span', 'tok-fn', mm[3]));
        last = mm.index + mm[0].length;
      }
      if (last < text.length) parent.appendChild(document.createTextNode(text.slice(last)));
      return;
    }
    const kwSet = LANG_KEYWORDS[lang] || LANG_KEYWORDS.generic;
    const isHashComment = lang === 'py';
    const isSqlComment = lang === 'sql';
    const tokenRe = isHashComment
      ? /(#.*$)|("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*')|(\b\d+(?:\.\d+)?\b)|(\b[A-Za-z_][A-Za-z0-9_]*\b)/g
      : isSqlComment
        ? /(--.*$)|('(?:''|[^'])*')|(\b\d+(?:\.\d+)?\b)|(\b[A-Za-z_][A-Za-z0-9_]*\b)/g
        : /(\/\/.*$|\/\*.*?\*\/)|("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|`(?:\\.|[^`\\])*`)|(\b0x[0-9a-fA-F]+\b|\b\d+(?:\.\d+)?\b)|(@?[A-Za-z_][A-Za-z0-9_-]*)/g;

    let lastIdx = 0;
    let m;
    while ((m = tokenRe.exec(text)) !== null) {
      if (m.index > lastIdx) {
        parent.appendChild(document.createTextNode(text.slice(lastIdx, m.index)));
      }
      const [full, com, str, num, ident] = m;
      if (com) {
        parent.appendChild(el('span', 'tok-com', full));
      } else if (str) {
        const afterStr = text.slice(m.index + full.length);
        if (lang === 'json' && /^\s*:/.test(afterStr)) {
          parent.appendChild(el('span', 'tok-fn', full));
        } else {
          parent.appendChild(el('span', 'tok-str', full));
        }
      } else if (num) {
        parent.appendChild(el('span', 'tok-num', full));
      } else if (ident) {
        const nextCh = text[m.index + full.length] || '';
        if (kwSet.has(ident)) {
          parent.appendChild(el('span', 'tok-kw', full));
        } else if (lang !== 'json' && lang !== 'generic' && nextCh === '(') {
          parent.appendChild(el('span', 'tok-fn', full));
        } else if (lang !== 'json' && lang !== 'generic' && /^[A-Z][A-Za-z0-9_]*$/.test(ident) && ident.length > 1) {
          parent.appendChild(el('span', 'tok-typ', full));
        } else {
          parent.appendChild(document.createTextNode(full));
        }
      }
      lastIdx = m.index + full.length;
    }
    if (lastIdx < text.length) {
      parent.appendChild(document.createTextNode(text.slice(lastIdx)));
    }
  }

  function showReader() {
    showCompactFiles = false;
    body.classList.remove('source-files-visible');
  }
  const componentFiles = new Map();
  const details = new Map();
  const symbolsByFile = new Map();
  let lastFilterSig = '';

  function getSourceFilters() {
    return store.getViewFilters?.('source') || DEFAULT_VIEW_FILTERS.source;
  }

  function structureKey(basis) {
    return basis && JSON.stringify([basis.repoKey, basis.revision, basis.epochId, basis.slice.id]);
  }

  function owns(basis) {
    return !destroyed && store.model === modelAtStructure &&
      structureKey(store.getPaneSourceBasis(paneId)) === structureKey(basis);
  }

  function visibleComponents(basis) {
    const vf = getSourceFilters();
    const states = basis.epoch?.architecture_transformation?.component_states;
    return basis.slice.componentIds.map((id) => (basis.epoch?.historicalDependencies?.snapshot || store.model).compById.get(id)).filter((comp) => {
      if (!comp) return false;
      if (vf.hideTests && isTestModuleId(comp.shortId)) return false;
      if (!basis.epoch) return true;
      const state = states?.[comp.shortId];
      return state?.status !== 'absent_at_epoch' && state?.files_at_epoch > 0 &&
        state.canonical_id === comp.canonicalId;
    });
  }

  function canReadSource() {
    return typeof store.canReadSource === 'function' ? store.canReadSource() : !store.model?.sourceFree;
  }

  function filesForComponent(basis, componentId) {
    const vf = getSourceFilters();
    const raw = componentFiles.has(componentId)
      ? componentFiles.get(componentId)
      : (basis?.epoch ? [] : (Array.isArray(store.model?.compById?.get(componentId)?.files) ? store.model.compById.get(componentId).files : []));
    return vf.hideTests ? raw.filter((fp) => !isTestModuleId(fp)) : raw;
  }

  async function openComponent(componentId) {
    const basis = store.getPaneSourceBasis(paneId);
    if (!basis || !visibleComponents(basis).some(({ shortId }) => shortId === componentId)) return;
    expandedCompId = componentId;
    navMode = 'files';
    activeFile = null;
    delete store.getPane(paneId).comparison;
    activeDiffSha = null;
    const token = ++loadingToken;
    renderNavAndRegistry();
    try {
      const staticFiles = !basis.epoch ? store.model.compById.get(componentId)?.files : null;
      const needsFetch = !componentFiles.has(componentId) && (store.adapter?.fetchComponentDetail || basis.epoch || !staticFiles?.length || staticFiles.length < store.model.compById.get(componentId).fileCount);
      if (needsFetch) {
        renderReaderLoading('Reading the observed component files ...');
        const detail = await store.fetchSourceComponent(paneId, componentId, {detail:true});
        if (token !== loadingToken || !owns(basis)) return;
        if (detail.error) {
          renderReaderError(detail.disclosure || detail.error, detail);
          return;
        }
        const paths = detail.files.map(({file_path}) => file_path).filter(Boolean);
        const coverage = detail.coverage;
        const count = Number.isSafeInteger(coverage?.total_component_files)
          ? coverage.total_component_files - (coverage.excluded_binary_files || 0) - (coverage.excluded_generated_files || 0)
          : (basis.epoch?.historicalDependencies?.snapshot || store.model).compById.get(componentId)?.fileCount;
        details.set(componentId,{edges:detail.file_edges || [], coverage:detail.coverage, count,
          more:detail.coverage?.truncated_files > 0 || paths.length < count, after:''});
        componentFiles.set(componentId, paths);
        renderNavAndRegistry();
      }
      const files = filesForComponent(basis, componentId);
      if (files?.[0]) loadFileIntoReader(files[0], 1);
      else renderReaderError('No source files available in this component.');
    } catch (err) {
      if (token === loadingToken && owns(basis)) renderReaderError(String(err));
    }
  }

  function jumpFocusLineInReader(line) {
    activeLine = Math.max(1, Number(line) || 1);
    const rows = reader.querySelectorAll('.code-line');
    let focusEl = null;
    for (const r of rows) {
      const ln = Number(r.dataset.line || 0);
      const isFocus = ln === activeLine;
      r.classList.toggle('focus-line', isFocus);
      if (isFocus) focusEl = r;
    }
    const chips = reader.querySelectorAll('.source-sym-chip');
    for (const ch of chips) {
      ch.classList.toggle('active', Number(ch.dataset.line || 0) === activeLine);
    }
    const metaEl = reader.querySelector('.source-reader-meta');
    if (metaEl && lastLoadedSource?.data) {
      const d = lastLoadedSource.data;
      metaEl.textContent = `${String(d.revision || '').slice(0, 8)} · ${d.total_lines || 0} lines · focus L${activeLine}`;
    }
    if (focusEl) {
      requestAnimationFrame(() => focusEl.scrollIntoView({ block: 'center', behavior: 'smooth' }));
    }
    renderNavAndRegistry();
  }

  let fileRequestAbort = null;

  function markRenderedSourceStale(diag, retryFn) {
    if (!reader.querySelector('.source-code-scroll')) return false;
    reader.dataset.sourceStale = 'true';
    const existing = reader.querySelector('.source-stale-banner');
    if (existing) existing.remove();
    const banner = el('div', 'source-stale-banner');
    banner.dataset.classification = String(diag?.classification || 'unavailable');
    const summaryParts = ['Stale source'];
    if (diag?.classification) summaryParts.push(diag.classification);
    if (diag?.http_status) summaryParts.push(`HTTP ${diag.http_status}`);
    if (diag?.correlation_id) summaryParts.push(`corr:${diag.correlation_id}`);
    banner.appendChild(el('span', 'source-stale-title mono', summaryParts.join(' · ')));
    banner.appendChild(el('span', 'source-stale-msg', diag?.message || 'Refresh failed; showing last rendered source.'));
    if (diag?.retryable && typeof retryFn === 'function') {
      const retryBtn = el('button', 'planar-mini-btn', 'Retry refresh');
      retryBtn.type = 'button';
      retryBtn.addEventListener('click', () => retryFn());
      banner.appendChild(retryBtn);
    }
    reader.prepend(banner);
    return true;
  }

  async function loadFileIntoReader(filePath, line = 1, options = {}) {
    const basis = store.getPaneSourceBasis(paneId);
    if (!filePath || !basis || !owns(basis)) return;
    const targetLine = Math.max(1, Number(line) || 1);
    const isRefresh = Boolean(options?.isRefresh);

    const hasSameRendered = Boolean(
      lastLoadedSource
      && !activeDiffSha
      && lastLoadedSource.path === filePath
      && lastLoadedSource.revision === basis.revision
      && reader.querySelector('.source-code-scroll')
    );

    if (!isRefresh && hasSameRendered) {
      const d = lastLoadedSource.data;
      const startL = Number(d.start_line || 1);
      const endL = startL + String(d.content || '').split('\n').length - 1;
      if (targetLine >= startL && targetLine <= endL) {
        activeFile = filePath;
        jumpFocusLineInReader(targetLine);
        return;
      }
    }
    const previousRendered = hasSameRendered ? lastLoadedSource : null;
    activeFile = filePath;
    activeLine = targetLine;
    delete store.getPane(paneId).comparison;
    activeDiffSha = null;
    const token = ++loadingToken;
    fileRequestAbort?.abort();
    fileRequestAbort = new AbortController();
    const reqSignal = fileRequestAbort.signal;

    const pinnedContext = {
      repo: basis.repoKey || store.repoKey || '',
      ref: basis.revision || '',
      componentId: expandedCompId || '',
      resource: filePath,
      line: activeLine,
      returnPath: expandedCompId || filePath,
    };

    if (!previousRendered) {
      renderReaderLoading(`Reading ${filePath}:${activeLine} ...`);
    }
    try {
      const [srcData, symData] = await Promise.all([
        store.fetchSource(filePath, basis.revision, activeLine, {
          signal: reqSignal,
          bypassCache: Boolean(options?.bypassCache || isRefresh),
          componentId: expandedCompId || '',
          returnPath: pinnedContext.returnPath,
        }),
        symbolsByFile.has(filePath)
          ? Promise.resolve(symbolsByFile.get(filePath))
          : store.fetchSymbols(filePath, basis.revision).catch(() => null),
      ]);
      if (token !== loadingToken || reqSignal.aborted || !owns(basis)) return;
      if (srcData?.superseded) return;
      if (!matchesWorkspaceSourceRead(srcData, filePath, basis)) {
        const diag = srcData?.diagnostic || null;
        if (previousRendered && (isRefresh || diag?.retryable)) {
          lastLoadedSource = previousRendered;
          markRenderedSourceStale(
            diag || { classification: 'unavailable', retryable: true, message: srcData?.error || 'Refresh failed; showing last rendered source.' },
            () => loadFileIntoReader(filePath, activeLine, { isRefresh: true, bypassCache: true }),
          );
          return;
        }
        lastLoadedSource = null;
        renderReaderError(
          srcData?.disclosure || srcData?.error || 'Source response does not match the observed revision.',
          srcData,
          {
            pinnedContext,
            onRetry: diag?.retryable ? () => loadFileIntoReader(filePath, activeLine, { bypassCache: true }) : null,
            onReturn: () => {
              showCompactFiles = true;
              body.classList.add('source-files-visible');
              renderNavAndRegistry();
            },
          },
        );
        return;
      }
      delete reader.dataset.sourceStale;
      const symbols = matchesWorkspaceSourceRead(symData, filePath, basis) ? symData : null;
      if (symbols && Array.isArray(symbols.symbols)) symbolsByFile.set(filePath, symbols);
      lastLoadedSource = { path: filePath, revision: basis.revision, data: srcData };
      renderNavAndRegistry();
      renderSourceContent(srcData, symbols);
    } catch (err) {
      if (token !== loadingToken || reqSignal.aborted || !owns(basis)) return;
      if (previousRendered) {
        lastLoadedSource = previousRendered;
        markRenderedSourceStale(
          { classification: 'unavailable', retryable: true, message: `Unable to refresh ${filePath}: ${String(err?.message || err)}` },
          () => loadFileIntoReader(filePath, activeLine, { isRefresh: true, bypassCache: true }),
        );
        return;
      }
      lastLoadedSource = null;
      renderReaderError(`Unable to load ${filePath}: ${String(err?.message || err)}`, err, {
        pinnedContext,
        onRetry: () => loadFileIntoReader(filePath, activeLine, { bypassCache: true }),
      });
    }
  }

  async function loadDiffIntoReader(sha, title = '', options = {}) {
    const basis = store.getPaneSourceBasis(paneId);
    if (!sha || !basis || !owns(basis)) return;
    if (!options.replay) delete store.getPane(paneId).comparison;
    activeDiffSha = sha;
    activeDiffTitle = title;
    const token = ++loadingToken;

    renderReaderLoading(`Loading unified Git patch for ${sha.slice(0, 8)} ...`);
    try {
      diffRequest?.abort();
      diffRequest = new AbortController();
      const diffData = await store.fetchDiff(sha, {...options, paneId, signal:diffRequest.signal});
      if (token !== loadingToken || !owns(basis)) return;
      if (diffData?.error) {
        renderReaderError(diffData.disclosure || diffData.error, diffData);
        return;
      }
      renderDiffContent(diffData, title);
    } catch (err) {
      if (token !== loadingToken || !owns(basis)) return;
      renderReaderError(`Unable to load diff ${sha.slice(0, 8)}: ${String(err)}`);
    }
  }

  function renderReaderLoading(msg) {
    reader.replaceChildren();
    const box = el('div', 'source-reader-empty', msg);
    reader.appendChild(box);
  }

  function renderReaderError(msg, detail = null, recovery = {}) {
    delete reader.dataset.sourceStale;
    reader.replaceChildren();
    const diag = detail?.diagnostic && typeof detail.diagnostic === 'object' ? detail.diagnostic : null;
    const box = el('div', 'source-reader-empty error');
    if (diag?.classification) {
      box.dataset.classification = diag.classification;
      const badgeParts = [diag.classification];
      if (diag.request_class) badgeParts.push(diag.request_class);
      if (diag.http_status) badgeParts.push(`HTTP ${diag.http_status}`);
      if (diag.correlation_id) badgeParts.push(`corr:${diag.correlation_id}`);
      box.appendChild(el('div', 'source-diag-meta mono', badgeParts.join(' · ')));
    }
    box.appendChild(el('p', '', msg));
    const pinned = recovery?.pinnedContext || diag?.pinned_context || null;
    if (pinned && (pinned.repo || pinned.ref || pinned.resource)) {
      const pinBits = [];
      if (pinned.repo) pinBits.push(`repo:${pinned.repo}`);
      if (pinned.ref) pinBits.push(`ref:${String(pinned.ref).slice(0, 12)}`);
      if (pinned.componentId || pinned.component_id) pinBits.push(`component:${pinned.componentId || pinned.component_id}`);
      if (pinned.resource) pinBits.push(`file:${pinned.resource}:${pinned.line || 1}`);
      if (pinBits.length > 0) {
        box.appendChild(el('div', 'source-pinned-context mono', `Pinned: ${pinBits.join(' · ')}`));
      }
    }
    const actionsRow = el('div', 'source-recovery-actions');
    if (diag?.retryable && typeof recovery?.onRetry === 'function') {
      const retryBtn = el('button', 'planar-pill-btn active', 'Retry read');
      retryBtn.type = 'button';
      retryBtn.addEventListener('click', () => recovery.onRetry());
      actionsRow.appendChild(retryBtn);
    }
    if ((detail?.auth_required || diag?.classification === 'inaccessible') && typeof store.canAuthorizeSource === 'function' && store.canAuthorizeSource()) {
      const authBtn = el('button', 'planar-pill-btn active', 'Refresh GitHub Access');
      authBtn.type = 'button';
      authBtn.addEventListener('click', () => {
        store.requestSourceAuthorization();
      });
      actionsRow.appendChild(authBtn);
    }
    if (typeof recovery?.onReturn === 'function') {
      const backBtn = el('button', 'planar-pill-btn', 'Return to pinned files');
      backBtn.type = 'button';
      backBtn.addEventListener('click', () => recovery.onReturn());
      actionsRow.appendChild(backBtn);
    }
    if (actionsRow.children.length > 0) {
      box.appendChild(actionsRow);
    }
    reader.appendChild(box);
  }

  function renderSourceContent(data, symData) {
    reader.replaceChildren();
    if (!data || data.error) {
      renderReaderError(data?.disclosure || data?.error || 'Source file not found at this revision.', data);
      return;
    }

    const head = el('div', 'source-reader-head');
    const headLeft = el('div', 'source-reader-title-wrap');
    headLeft.appendChild(el('span', 'source-mode-pill', data.source_origin === 'browser_github' ? 'GitHub' : 'Local Git'));
    headLeft.appendChild(createMachinedCopyBar({
      doc: document,
      win: globalThis.window,
      text: String(data.path || ''),
      kind: 'path',
      compact: true,
      codeClass: 'source-file-path',
      buttonClass: 'source-copy-btn',
      buttonLabel: 'Copy path',
      copiedLabel: 'Copied',
      ariaLabel: `Copy file path ${data.path || ''}`,
    }));
    head.appendChild(headLeft);

    const headRight = el('div', 'source-reader-actions');
    headRight.appendChild(
      el(
        'span',
        'source-reader-meta mono',
        `${String(data.revision || '').slice(0, 8)} · ${data.total_lines || 0} lines · focus L${data.focus_line || 1}`,
      ),
    );
    const makeCopyBtn = (label, getText) => {
      const btn = el('button', 'source-copy-btn', label);
      btn.type = 'button';
      btn.addEventListener('click', () => {
        const val = getText();
        copyTextWithFallback(val, { doc: document, win: globalThis.window }).then((res) => {
          if (res.ok) {
            btn.textContent = 'Copied';
            btn.classList.add('is-copied');
            setTimeout(() => {
              btn.textContent = label;
              btn.classList.remove('is-copied');
            }, 1400);
          }
        }).catch(() => {});
      });
      return btn;
    };
    headRight.appendChild(makeCopyBtn('Copy code', () => String(data.content || '')));
    head.appendChild(headRight);
    reader.appendChild(head);


    const vf = getSourceFilters();
    root.classList.toggle('hide-line-numbers', vf.showLineNumbers === false);
    reader.classList.toggle('hide-line-numbers', vf.showLineNumbers === false);
    const syms = vf.showSymbols !== false && Array.isArray(symData?.symbols) ? symData.symbols : [];
    if (syms.length > 0) {
      const symStrip = el('div', 'source-sym-strip');
      for (const s of syms.slice(0, 24)) {
        const chip = el('button', `source-sym-chip${s.line === data.focus_line ? ' active' : ''}`);
        chip.type = 'button';
        chip.dataset.line = String(s.line || 1);
        chip.appendChild(el('span', 'sym-kind', s.kind || 'sym'));
        chip.appendChild(el('span', 'sym-name mono', s.name));
        chip.appendChild(el('span', 'sym-line mono', `:${s.line}`));
        chip.addEventListener('click', () => {
          loadFileIntoReader(data.path, s.line);
          selectSymbolRecord(data.path, s);
        });
        symStrip.appendChild(chip);
      }
      reader.appendChild(symStrip);
    }

    const codeScroll = el('div', 'source-code-scroll');
    const lines = String(data.content || '').split('\n');
    const startLine = Number(data.start_line || 1);
    const focusLine = Number(data.focus_line || 1);
    const lang = detectCodeLang(data.path);
    const useHighlight = vf.syntaxHighlight !== false;
    let focusEl = null;

    for (let i = 0; i < lines.length; i++) {
      const ln = startLine + i;
      const row = el('div', `code-line${ln === focusLine ? ' focus-line' : ''}`);
      row.dataset.line = String(ln);
      const gutter = el('span', 'code-gutter mono', String(ln));
      gutter.addEventListener('click', () => jumpFocusLineInReader(ln));
      row.appendChild(gutter);
      const codeCell = el('span', 'code-text mono');
      if (useHighlight) appendHighlightedCodeLine(codeCell, lines[i], lang);
      else codeCell.textContent = lines[i] || ' ';
      row.appendChild(codeCell);
      if (ln === focusLine) focusEl = row;
      codeScroll.appendChild(row);
    }
    reader.appendChild(codeScroll);

    if (focusEl) {
      requestAnimationFrame(() => {
        focusEl.scrollIntoView({ block: 'center', behavior: 'auto' });
      });
    }
  }

  async function inspectComparison(data, row, button, panel, codeScroll = null, visitController = new AbortController()) {
    const token = loadingToken;
    const basis = store.getPaneSourceBasis(paneId);
    const source = store.model.raw.governance_scene?.source || {};
    const cancelVisit = () => {
      if (visitController && !visitController.signal.aborted) {
        visitController.abort();
      }
    };
    const savedViewport = {
      scrollTop: codeScroll ? codeScroll.scrollTop : 0,
      scrollLeft: codeScroll ? codeScroll.scrollLeft : 0,
    };
    const candidates = [...(basis?.epoch?.contributions || []), ...store.model.contributions]
      .filter(c => c.source_rev === data.sha);
    const tasks = new Set(candidates.flatMap(c => [c.task_id,...(Array.isArray(c.task_ids) ? c.task_ids : [])]).filter(Boolean));
    const back = el('button','planar-pill-btn','Return to Source');
    back.type = 'button';
    back.addEventListener('click',()=>{
      cancelVisit();
      panel.replaceChildren();
      if (codeScroll) {
        codeScroll.scrollTop = savedViewport.scrollTop;
        codeScroll.scrollLeft = savedViewport.scrollLeft;
      }
      if (row) row.classList.add('focus-line');
      button.focus();
    });
    const navCheck = resolveCustodyNavigationTarget({
      repo: data.repository || data.repo_id || store.repoKey || '',
      sha: data.sha || '',
      parentSha: data.parent_sha ?? '',
      treeSha: data.tree_sha || '',
      path: data.path || '',
      file: row?.dataset?.path || '',
      hunk: row?.dataset?.hunk || '',
      side: row?.dataset?.side || '',
      number: Number(row?.dataset?.line || 0),
    });
    panel.replaceChildren(back,el('span','source-reader-meta','Commit associations · line authorship unestablished'));
    if (!navCheck.ok) {
      panel.appendChild(el('p','gov-item-body',navCheck.error));
      return;
    }
    if (!tasks.size) panel.appendChild(el('p','gov-item-body','No recorded task association.'));
    for (const task of tasks) {
      const open = el('button','planar-pill-btn',task);
      open.type = 'button';
      const body = el('div','gov-card');
      panel.appendChild(open);
      panel.appendChild(body);
      let latest = 0;
      const read = async () => {
        const request = ++latest;
        const activeController = visitController;
        if (!activeController || activeController.signal.aborted) return;
        body.replaceChildren(el('span','gov-item-body','Reading historical custody…'));
        const result = await store.fetchGovernanceTrajectory('task::'+task,{
          source_rev:data.sha, parent_sha:data.parent_sha, tree_sha:data.tree_sha,
          organization_id:source.organization_id, governance_watermark:source.watermark || source.governance_watermark,
          signal:activeController.signal,
        });
        if (activeController.signal.aborted || request !== latest || token !== loadingToken || !owns(basis) || !canReadSource() || !body.isConnected) return;
        body.replaceChildren();
        const fact = (key,value) => body.appendChild(el('p','gov-item-body',key+' · '+value));
        if (result.status !== 'observed') { fact('Historical decision',result.status); return; }
        const d = result.decision;
        fact('Task revision',`task ${d.task_id} · rev ${d.task_revision} · fence gen ${d.fencing_generation}`);
        fact('Original intent',`v${d.instruction_version} · ${d.instruction_text || 'Text withheld · '+d.instruction_digest}`);
        fact('Execution',`${d.agent_id} · attempt ${d.attempt_id} · ${d.executed_at}`);
        fact('Decision',d.decision_id+' · '+d.issued_at);
        fact('Scope',d.operation+' · '+d.resource);
        fact('Granting Contributor',d.issuer_id);
        if (d.reviewer_id) fact('Reviewer',d.reviewer_id);
        if (d.committer_id) fact('Committer',d.committer_id);
        if (d.revoked_at) fact('Revoked',d.revoked_at);
        if (d.expires_at) fact('Expires',d.expires_at);
        if (result.checks_status === 'unobserved') fact('Checks','No applicable inputs observed');
        else if (result.checks_status !== 'observed') fact('Check evidence',result.checks_limits?.join(' · ') || result.checks_status);
        for (const check of result.checks) fact(...verificationFact(check));
      };
      open.addEventListener('click',read);
      if (tasks.size === 1) await read();
    }
    return cancelVisit;
  }

  function renderDiffContent(data, title) {
    reader.replaceChildren();
    if (!data || data.error) {
      renderReaderError(data?.error || 'Commit diff not available.');
      return;
    }
    let parsedRows;
    try {
      parsedRows = parseComparison(data);
    } catch (parseErr) {
      renderReaderError(parseErr?.message || 'Comparison unavailable or unsupported.');
      return;
    }

    const head = el('div', 'source-reader-head');
    const headLeft = el('div', 'source-reader-title-wrap');
    headLeft.appendChild(el('span', 'source-mode-pill diff', 'Diff'));
    const repoLabel = data.repository || store.model?.repository || data.repo_id || '';
    if (repoLabel) {
      headLeft.appendChild(el('span', 'source-reader-meta mono', repoLabel));
    }
    if (data.sha) {
      headLeft.appendChild(createMachinedCopyBar({
        doc: document,
        win: globalThis.window,
        text: String(data.sha),
        displayText: String(data.sha).slice(0, 8),
        kind: 'sha',
        compact: true,
        ariaLabel: `Copy commit SHA ${data.sha}`,
      }));
    }
    headLeft.appendChild(el('span', 'source-file-path mono', truncateText(title, 54)));
    head.appendChild(headLeft);
    const offset = data.offset || 0;
    const page = (label, path, start) => {
      const button = el('button', 'planar-pill-btn', label);
      button.type = 'button';
      button.addEventListener('click', () => loadDiffIntoReader(data.sha, title, {path, offset:start, parentSha:data.parent_sha, treeSha:data.tree_sha}));
      head.appendChild(button);
    };
    const parentLabel = data.parent_sha ? `${data.comparison === 'selected_parent' ? 'Parent' : 'First parent'} ${data.parent_sha.slice(0,8)}` : 'Root';
    const rowEnd = Math.min(data.total_lines || (offset + parsedRows.length), offset + parsedRows.length);
    const windowSummary = data.limit
      ? `Unavailable · ${data.limit}`
      : (data.truncated
          ? `Partial comparison · rows ${offset + 1}-${rowEnd} of ${data.total_lines || rowEnd}`
          : `${data.total_lines || parsedRows.length} lines`);
    head.appendChild(el('span', 'source-reader-meta mono', `${parentLabel} · ${windowSummary}`));
    const citationBtn = el('button', 'source-copy-btn', 'Copy citation');
    citationBtn.type = 'button';
    citationBtn.setAttribute('data-diff-action', 'copy-citation');
    citationBtn.addEventListener('click', () => {
      const paneCmp = store.getPane(paneId)?.comparison;
      const citePath = paneCmp?.file || data.path || data.new_path || data.old_path || '';
      const citeLine = paneCmp?.number ? `:${paneCmp.side === 'old' ? '-' : '+'}${paneCmp.number}` : '';
      const citeHunk = paneCmp?.hunk || data.hunk || '';
      const parentPart = data.parent_sha ? `parent:${data.parent_sha}` : 'root';
      const citation = [repoLabel || data.repo_id, data.sha, parentPart, citePath ? citePath + citeLine : '', citeHunk].filter(Boolean).join(' · ');
      copyTextWithFallback(citation, { doc: document, win: globalThis.window }).then((res) => {
        if (res.ok) {
          citationBtn.textContent = 'Copied';
          setTimeout(() => { citationBtn.textContent = 'Copy citation'; }, 1400);
        }
      }).catch(() => {});
    });
    head.appendChild(citationBtn);
    if (activeFile && !data.path) page('Selected file',activeFile,0);
    if (data.path) page('Whole comparison','',0);
    if (offset) page('Previous',data.path,offset-200);
    if (data.truncated && (!data.limit || data.next_offset === offset + 200) && Number.isInteger(data.offset)) page('Next',data.path,offset+200);
    reader.appendChild(head);
    const renamePair = (() => {
      if (data.old_path && data.new_path && data.old_path !== data.new_path) return [data.old_path, data.new_path];
      for (const r of parsedRows) {
        if (r.oldPath && r.newPath && r.oldPath !== r.newPath) return [r.oldPath, r.newPath];
      }
      return null;
    })();
    if (renamePair) {
      const renameBar = el('div', 'source-parent-bar');
      renameBar.setAttribute('data-diff-rename', `${renamePair[0]} -> ${renamePair[1]}`);
      renameBar.appendChild(el('span', 'mono', `Renamed: ${renamePair[0]} -> ${renamePair[1]}`));
      reader.appendChild(renameBar);
    }
    const matchingContrib = (store.model?.contributions || []).find((u) => u.source_rev === data.sha);
    const changedFiles = Array.isArray(matchingContrib?.files_changed) ? matchingContrib.files_changed : [];
    if (!data.path && changedFiles.length > 1) {
      const fileBar = el('div', 'source-parent-bar');
      fileBar.setAttribute('data-diff-files', 'true');
      fileBar.appendChild(el('span', 'mono', `Files (${changedFiles.length}):`));
      for (const fc of changedFiles.slice(0, 12)) {
        const fBtn = el('button', 'planar-mini-btn source-diff-file-pill', fc.path);
        fBtn.type = 'button';
        fBtn.addEventListener('click', () => {
          loadDiffIntoReader(data.sha, title, { path: fc.path, offset: 0, parentSha: data.parent_sha, treeSha: data.tree_sha });
        });
        fileBar.appendChild(fBtn);
      }
      reader.appendChild(fileBar);
    }
    if (Array.isArray(data.parents) && data.parents.length > 1) {
      const parentBar = el('div', 'source-parent-bar');
      parentBar.appendChild(el('span', 'mono', `Merge commit (${data.parents.length} parents):`));
      data.parents.forEach((pSha, idx) => {
        const pBtn = el('button', `planar-mini-btn${pSha === data.parent_sha ? ' active' : ''}`, `Parent ${idx + 1} (${String(pSha).slice(0, 8)})`);
        pBtn.type = 'button';
        pBtn.addEventListener('click', () => {
          loadDiffIntoReader(data.sha, title, { path: data.path || '', offset: 0, parentSha: pSha, treeSha: data.tree_sha });
        });
        parentBar.appendChild(pBtn);
      });
      reader.appendChild(parentBar);
    }
    const codeScroll = el('div', 'source-code-scroll');
    const panel = el('div','comparison-custody');
    reader.appendChild(panel);
    const pane = store.getPane(paneId);
    let cancelActiveVisit = null;
    let restored;
    for (const {line,style,gutter:gutterText,side,number,oldPath,newPath,hunk} of parsedRows) {
      const row = el('div', 'code-line ' + style);
      if (side && number && (side === 'old' ? oldPath : newPath)) {
        row.dataset.side = side;
        row.dataset.line = String(number);
        row.dataset.path = side === 'old' ? oldPath : newPath;
        if (hunk) row.dataset.hunk = hunk;
        const file = row.dataset.path;
        const button = el('button','planar-pill-btn comparison-open','Custody');
        button.type = 'button';
        const select = () => {
          pane.comparison = comparisonAnchor({
            sha:data.sha,treeSha:data.tree_sha,parentSha:data.parent_sha,
            path:data.path || '',offset,side,number,file,
            ...(hunk ? {hunk} : {}),
          });
          for (const other of codeScroll.querySelectorAll('.focus-line')) other.classList.remove('focus-line');
          row.classList.add('focus-line');
        };
        row.addEventListener('click',() => {
          if (cancelActiveVisit) { cancelActiveVisit(); cancelActiveVisit = null; }
          panel.replaceChildren();
          select();
        });
        button.addEventListener('click',event=>{
          event.stopPropagation();
          if (cancelActiveVisit) { cancelActiveVisit(); cancelActiveVisit = null; }
          select();
          const controller = new AbortController();
          cancelActiveVisit = () => controller.abort();
          inspectComparison(data,row,button,panel,codeScroll,controller);
        });
        const saved = pane.comparison;
        if (saved && saved.side === side && saved.number === number && saved.file === file) {
          restored = button;
          row.classList.add('focus-line');
        }
        row.appendChild(button);
      }
      row.appendChild(el('span', 'code-gutter mono', gutterText));
      row.appendChild(el('span', 'code-text mono', line || ' '));
      codeScroll.appendChild(row);
    }
    reader.appendChild(codeScroll);
    if (restored) restored.focus();
    else if (pane.comparison) renderReaderError('Saved comparison row unavailable.');
  }

  function selectSymbolRecord(filePath, symbol) {
    const basis = store.getPaneSourceBasis(paneId);
    if (!basis || !owns(basis) || !expandedCompId) return;
    const files = filesForComponent(basis, expandedCompId);
    if (!files?.includes(filePath)) return;
    const record = workspaceSourceRecord({
      paneId, basis, componentId: expandedCompId, path: filePath, line: symbol.line, symbol,
      sourceClock: basis.epoch?.date_end || store.model.extractedAt,
    });
    const pickId = store.registry.register(record);
    store.registry.markRendered(pickId);
    store.selectRecord(store.registry.resolve(pickId));
  }

  function renderNavAndRegistry() {
    const model = store.model;
    const basis = store.getPaneSourceBasis(paneId);
    if (!basis || !owns(basis)) return;
    const { slice, revision, epoch } = basis;
    const sourceClock = epoch?.date_end || model.extractedAt;

    store.registry.clearPane(paneId);
    renderedCount = 0;


    bar.replaceChildren();
    const left = el('div', 'planar-subbar-group');
    const filesBtn = el('button', `planar-pill-btn${navMode === 'files' ? ' active' : ''}`, 'Files & Symbols');
    filesBtn.type = 'button';
    filesBtn.addEventListener('click', () => {
      navMode = 'files';
      renderNavAndRegistry();
      if (activeFile) loadFileIntoReader(activeFile, activeLine);
    });
    const diffsBtn = el('button', `planar-pill-btn${navMode === 'diffs' ? ' active' : ''}`, 'Commits & Diffs');
    diffsBtn.type = 'button';
    diffsBtn.addEventListener('click', () => {
      navMode = 'diffs';
      renderNavAndRegistry();
    });
    if (store.getSourceVisit(paneId)) {
      const back = el('button', 'planar-pill-btn', 'Back to view');
      back.type = 'button';
      back.addEventListener('click', () => {
        store.setActivePane(paneId);
        store.closePane(paneId);
      });
      left.appendChild(back);
    }
    const readable = canReadSource();
    const filesToggle = el('button', 'planar-pill-btn source-files-toggle', !readable ? (showCompactFiles ? 'View source availability' : 'Browse components')
      : (showCompactFiles ? 'Read source' : 'Browse files'));
    filesToggle.type = 'button';
    filesToggle.setAttribute('aria-expanded', String(showCompactFiles));
    filesToggle.setAttribute('aria-controls', `source-navigation-${paneId}`);
    filesToggle.addEventListener('click', () => {
      showCompactFiles = !showCompactFiles;
      body.classList.toggle('source-files-visible', showCompactFiles);
      filesToggle.textContent = !readable ? (showCompactFiles ? 'View source availability' : 'Browse components')
      : (showCompactFiles ? 'Read source' : 'Browse files');
      filesToggle.setAttribute('aria-expanded', String(showCompactFiles));
    });
    left.appendChild(filesToggle);
    if (!readable) {
      left.appendChild(el('span', 'planar-stat-pill', 'Metadata view'));
    } else {
      left.appendChild(filesBtn);
      left.appendChild(diffsBtn);
    }
    bar.appendChild(left);

    const right = el('div', 'planar-subbar-group');
    const comps = visibleComponents(basis);
    right.appendChild(el('span', 'planar-stat-pill', epoch
      ? `${comps.length} modules · ${revision.slice(0, 8)}`
      : `${comps.length} modules · ${slice.fileCount} files`));
    bar.appendChild(right);

    nav.replaceChildren();
    renderGitToolbar();
    ensureGitRefsLoaded();

    if (navMode === 'tree') {
      const treeRev = gitTreeData?.sha || activeDiffSha || revision;
      const headRow = el('div', 'source-filter-wrap');
      headRow.appendChild(el('span', 'mono', `/${gitTreePath || ''}`));
      if (gitTreePath) {
        const upPath = gitTreePath.includes('/') ? gitTreePath.slice(0, gitTreePath.lastIndexOf('/')) : '';
        const upBtn = el('button', 'planar-mini-btn', 'Up');
        upBtn.type = 'button';
        upBtn.addEventListener('click', () => loadGitTree(treeRev, upPath));
        headRow.appendChild(upBtn);
      }
      nav.appendChild(headRow);
      if (gitTreeData?.partial || gitTreeData?.truncated) {
        nav.appendChild(el('div', 'gov-empty-box', 'Tree listing is partial at this revision.'));
      }
      const entries = gitTreeData?.entries || [];
      if (entries.length === 0) {
        nav.appendChild(el('div', 'gov-empty-box', 'No entries in this directory at the selected revision.'));
      } else {
        for (const entry of entries) {
          const item = el('button', 'source-file-btn mono', `${entry.type === 'tree' ? '[dir] ' : ''}${entry.name}`);
          item.type = 'button';
          item.addEventListener('click', () => {
            if (entry.type === 'tree') {
              loadGitTree(treeRev, entry.path);
            } else {
              activeFile = entry.path;
              activeLine = 1;
              loadFileIntoReader(entry.path, 1);
            }
          });
          nav.appendChild(item);
        }
      }
      return;
    }

    if (navMode === 'diffs' && gitCommitsData?.commits?.length) {
      const pager = el('div', 'source-filter-wrap');
      pager.appendChild(el('span', 'mono', `${gitCommitsData.ref || 'HEAD'} · p.${gitCommitsPage}`));
      if (gitCommitsPage > 1) {
        const prevBtn = el('button', 'planar-mini-btn', 'Prev');
        prevBtn.type = 'button';
        prevBtn.addEventListener('click', () => loadGitCommitsPage(gitSelectedRef, gitCommitsPage - 1));
        pager.appendChild(prevBtn);
      }
      if (gitCommitsData.has_more) {
        const nextBtn = el('button', 'planar-mini-btn', 'Next');
        nextBtn.type = 'button';
        nextBtn.addEventListener('click', () => loadGitCommitsPage(gitSelectedRef, gitCommitsPage + 1));
        pager.appendChild(nextBtn);
      }
      nav.appendChild(pager);
      for (const c of gitCommitsData.commits) {
        const btn = el('button', `source-file-btn${c.sha === activeDiffSha ? ' active' : ''}`, `${c.short_sha} · ${truncateText(c.subject || '', 44)}`);
        btn.type = 'button';
        btn.addEventListener('click', () => {
          activeDiffSha = c.sha;
          renderNavAndRegistry();
          loadDiffIntoReader(c.sha, c.subject || c.short_sha, { parentSha: c.parents?.[0] || '', treeSha: c.tree_sha || '' });
        });
        nav.appendChild(btn);
      }
      return;
    }

    if (navMode === 'files') {
      if (comps.length === 0) {
        nav.appendChild(el('div', 'gov-empty-box', 'Active slice has 0 components.'));
        return;
      }

      const filterWrap = el('div', 'source-filter-wrap');
      const filterInput = el('input', 'source-filter-input');
      filterInput.type = 'search';
      filterInput.placeholder = 'Filter modules or files\u2026';
      filterInput.value = sourceFilterQuery;
      filterInput.setAttribute('aria-label', 'Filter modules or files');
      filterInput.addEventListener('input', () => {
        sourceFilterQuery = filterInput.value;
        const pos = filterInput.selectionStart;
        renderNavAndRegistry();
        const nextInput = nav.querySelector('.source-filter-input');
        if (nextInput) {
          nextInput.focus({ preventScroll: true });
          if (typeof pos === 'number') nextInput.setSelectionRange(pos, pos);
        }
      });
      filterWrap.appendChild(filterInput);
      nav.appendChild(filterWrap);

      const q = sourceFilterQuery.trim().toLowerCase();
      for (const comp of comps) {
        const compFiles = readable ? filesForComponent(basis, comp.shortId) : [];
        const compMatch = !q || comp.shortId.toLowerCase().includes(q) || compFiles.some((fp) => fp.toLowerCase().includes(q));
        if (!compMatch && !details.get(comp.shortId)?.more && compFiles.length >= comp.fileCount) continue;
        const historicalState = epoch?.architecture_transformation?.component_states?.[comp.shortId];
        const compPick = store.registry.register(historicalState
          ? buildComponentRecord({ ...model, headSha: revision, headShort: revision, extractedAt: sourceClock },
            { ...comp, binding: null, lastTouchedClock: null }, paneId, 'source', {
              subtitle: `${historicalState.files_at_epoch} files at the observed revision`,
              epistemic_class: 'observed_unproven',
              summary_facts: [`Files at revision: ${historicalState.files_at_epoch}`],
              derivation: {
                formula_or_method: 'Component presence from the observed committed tree',
                parameters: { revision },
                is_computed_representation: false,
              },
              coverage_and_limits: 'Observed archive membership. Current metrics and governance are separate.',
            })
          : buildComponentRecord(model, comp, paneId, 'source'));
        store.registry.markRendered(compPick);
        renderedCount++;
        const compRec = store.registry.resolve(compPick);

        const isOpen = comp.shortId === expandedCompId;
        const block = el('div', `source-comp-block${isOpen ? ' open' : ''}`);
        const headBtn = el('button', 'source-comp-btn');
        headBtn.type = 'button';
        headBtn.appendChild(el('span', 'source-caret', isOpen ? '▾' : '▸'));
        headBtn.appendChild(el('span', 'source-comp-name mono', comp.shortId));
        headBtn.appendChild(el('span', 'source-comp-cnt', `${historicalState?.files_at_epoch ?? comp.fileCount}`));
        headBtn.addEventListener('click', () => {
          store.setActivePane(paneId);
          store.selectRecord(compRec);
          if (readable) openComponent(comp.shortId);
        });
        headBtn.addEventListener('pointerenter', () => {
          store.setHover({ kind: 'component_node', id: comp.shortId, label: comp.shortId, fromPaneId: paneId });
        });
        headBtn.addEventListener('pointerleave', () => {
          if (store.hoveredSubject?.fromPaneId === paneId) store.setHover(null);
        });
        block.appendChild(headBtn);

        if (isOpen && readable) {
          const fList = el('div', 'source-file-list');
          const allFiles = filesForComponent(basis, comp.shortId);
          const info = details.get(comp.shortId);
          if (info) {
            fList.appendChild(el('div','gov-item-body',info.coverage?.disclosure || 'Static relationships may be incomplete.'));
            const loaded = componentFiles.get(comp.shortId)?.length || 0;
            fList.appendChild(el('div','gov-item-body', loaded + ' of ' + (info.count ?? 'unknown') +
              ' eligible paths loaded' + (info.more ? ' · partial' : '')));
            if (info.more) {
              const more = el('button','source-more-btn', 'Load inventory');
              more.type = 'button';
              more.addEventListener('click',async () => {
                more.disabled = true;
                const token = loadingToken;
                try {
                  const page = await store.fetchSourceComponent(paneId,comp.shortId,{inventory:true,after:info.after});
                  if (token !== loadingToken || !owns(basis)) return;
                  if (page.error || (page.next_path && page.next_path === info.after)) throw Error('Inventory unavailable');
                  const merged = new Set([...componentFiles.get(comp.shortId), ...page.files.map(f=>f.file_path)]);
                  if (Number.isSafeInteger(info.count) && (merged.size > info.count ||
                      (!page.next_path && merged.size !== info.count))) throw Error('Inventory population changed');
                  componentFiles.set(comp.shortId,[...merged].sort());
                  info.more = Boolean(page.next_path);
                  info.after = page.next_path;
                  renderNavAndRegistry();
                } catch {
                  more.textContent = 'Incomplete inventory · retry';
                  more.disabled = false;
                }
              });
              fList.appendChild(more);
            }
          }
          const filteredFiles = q
            ? allFiles.filter((fp) => fp.toLowerCase().includes(q) || comp.shortId.toLowerCase().includes(q))
            : allFiles;
          if (q && !filteredFiles.length && info?.more) {
            fList.appendChild(el('div','gov-item-body','No match in loaded paths. More paths are available.'));
          }
          const fileCap = expandedFileLimits.has(comp.shortId) ? filteredFiles.length : 48;
          const showSymsInTree = getSourceFilters().showSymbols !== false;
          for (const fp of filteredFiles.slice(0, fileCap)) {
            const fd = symbolsByFile.get(fp);
            const syms = showSymsInTree && Array.isArray(fd?.symbols) ? fd.symbols : [];
            const fPick = store.registry.register(workspaceSourceRecord({
              paneId, basis, componentId: comp.shortId, path: fp, sourceClock,
            }));
            store.registry.markRendered(fPick);
            renderedCount++;
            const fRec = store.registry.resolve(fPick);

            const fBtn = el('button', `source-file-btn${activeFile === fp && !activeDiffSha ? ' active' : ''}`);
            fBtn.type = 'button';
            fBtn.appendChild(el('span', 'mono', fp.split('/').pop() || fp));
            if (syms.length > 0) {
              fBtn.appendChild(el('span', 'source-sym-badge', `${syms.length}`));
            }
            fBtn.addEventListener('click', () => {
              showReader();
              store.setActivePane(paneId);
              store.selectRecord(fRec);
              loadFileIntoReader(fp, 1);
            });
            fList.appendChild(fBtn);
            if (activeFile === fp) for (const edge of info?.edges || []) {
              if (edge.kind !== 'static_import' || (edge.from_file !== fp && edge.to_file !== fp)) continue;
              const outbound = edge.from_file === fp;
              const target = outbound ? edge.to_file : edge.from_file;
              if (!allFiles.includes(target)) continue;
              const link = el('button','source-sym-item',(outbound ? 'Imports ' : 'Imported by ') + target);
              link.type = 'button';
              link.title = edge.evidence_ref || 'Static import';
              link.addEventListener('click',()=>loadFileIntoReader(target,1));
              fList.appendChild(link);
            }

            if (activeFile === fp && syms.length > 0) {
              const sList = el('div', 'source-sym-list');
              for (const sym of syms.slice(0, 32)) {
                const sPick = store.registry.register(workspaceSourceRecord({
                  paneId, basis, componentId: comp.shortId, path: fp, line: sym.line, symbol: sym, sourceClock,
                }));
                store.registry.markRendered(sPick);
                renderedCount++;
                const sRec = store.registry.resolve(sPick);

                const sBtn = el('button', `source-sym-item${activeLine === sym.line ? ' active' : ''}`);
                sBtn.type = 'button';
                sBtn.appendChild(el('span', 'sym-kind', sym.kind || 'fn'));
                sBtn.appendChild(el('span', 'sym-name mono', sym.name));
                sBtn.appendChild(el('span', 'sym-line mono', `L${sym.line}`));
                sBtn.addEventListener('click', () => {
                  showReader();
                  store.setActivePane(paneId);
                  store.selectRecord(sRec);
                  loadFileIntoReader(fp, sym.line);
                });
                sList.appendChild(sBtn);
              }
              fList.appendChild(sList);
            }
          }
          if (filteredFiles.length > fileCap) {
            const moreBtn = el('button', 'source-more-btn', `Show all ${filteredFiles.length} files`);
            moreBtn.type = 'button';
            moreBtn.addEventListener('click', () => {
              expandedFileLimits.add(comp.shortId);
              renderNavAndRegistry();
            });
            fList.appendChild(moreBtn);
          }
          block.appendChild(fList);
        }
        nav.appendChild(block);
      }
    } else {

      const compSet = new Set(slice.componentIds);
      const contribs = model.contributions.filter((u) =>
        (u.component_ids || []).some((cid) => compSet.has(stripCanonicalPrefix(cid))),
      );
      if (contribs.length === 0) {
        nav.appendChild(el('div', 'gov-empty-box', '0 recent commits touch this slice.'));
        return;
      }
      for (const u of contribs.slice(0, 24)) {
        const observedClass = u.checkpoint_count > 0 ? 'checkpoint_trailer_observed' : u.epistemic_class;
        const activity = contributionActivity(u);
        const touched = (u.component_ids || []).map((id) => stripCanonicalPrefix(id));
        const refs = [`commit:${u.source_short}`, `repo:${model.repository}`, ...touched.slice(0, 4).map((c) => `component:${c}`)];
        const cPick = store.registry.register({
          primitive_id: `contribution_record:${paneId}:${u.id}`,
          primitive_kind: 'contribution_record',
          title: `${u.source_short} · ${u.title}`,
          subtitle: `${u.author} · ${activity.delta}`,
          subject_refs: refs,
          revision_clock: {
            source_rev: u.source_rev,
            governance_rev: null,
            source_clock: u.source_clock || null,
            governance_clock: null,
          },
          derivation: {
            formula_or_method: 'Direct Git commit & unified patch projection',
            parameters: { checkpoint_count: u.checkpoint_count, files: activity.files },
            is_computed_representation: false,
          },
          epistemic_class: observedClass === 'release_cut' ? 'unlinked_observed' : observedClass,
          coverage_and_limits: 'Observed Git commit patch. Custody and governance time require separate evidence.',
          summary_facts: [
            `Commit: ${u.source_short} (${(u.source_clock || '').slice(0, 10)})`,
            `Changes: ${activity.delta} · ${activity.scope}`,
          ],
          representation: 'source',
          pane_id: paneId,
          metadata: { sha: u.source_rev, shortSha: u.source_short, shortId: touched[0] || null },
        });
        store.registry.markRendered(cPick);
        renderedCount++;
        const cRec = store.registry.resolve(cPick);

        const btn = el('button', `source-diff-btn${activeDiffSha === u.source_rev ? ' active' : ''}`);
        btn.type = 'button';
        const top = el('div', 'source-diff-top');
        top.appendChild(el('span', 'mono', u.source_short));
        top.appendChild(el('span', 'source-diff-stat mono', `${activity.delta}`));
        btn.appendChild(top);
        btn.appendChild(el('div', 'source-diff-title', truncateText(u.title, 44)));
        btn.addEventListener('click', () => {
          showReader();
          store.setActivePane(paneId);
          store.selectRecord(cRec);
          loadDiffIntoReader(u.source_rev, u.title);
        });
        nav.appendChild(btn);
      }
      if (!activeDiffSha && contribs[0]) {
        loadDiffIntoReader(contribs[0].source_rev, contribs[0].title);
      }
    }
  }

  function update() {
    const basis = store.getPaneSourceBasis(paneId);
    const key = structureKey(basis);
    const filterSig = store.getViewFilterSignature?.('source') || '';
    const filterChanged = filterSig !== lastFilterSig;
    lastFilterSig = filterSig;
    const structureChanged = key !== lastStructureKey || store.model !== modelAtStructure;
    if (store.loading || structureChanged) {
      ++loadingToken;
      diffRequest?.abort();
      lastLoadedSource = null;
      componentFiles.clear();
      details.clear();
      symbolsByFile.clear();
      activeFile = null;
      activeDiffSha = null;
      expandedCompId = null;
      if (store.loading) {
        modelAtStructure = null;
        nav.replaceChildren();
        bar.replaceChildren();
        renderReaderLoading('Refreshing source…');
        return;
      }
      lastStructureKey = key;
      modelAtStructure = store.model;
    }
    const vf = getSourceFilters();
    root.classList.toggle('hide-line-numbers', vf.showLineNumbers === false);
    reader.classList.toggle('hide-line-numbers', vf.showLineNumbers === false);
    if (!basis) {
      if (structureChanged) {
        store.registry.clearPane(paneId);
        nav.replaceChildren();
        bar.replaceChildren();
        renderReaderError(!canReadSource()
          ? 'File contents, symbols and patches are available in Desktop.'
          : 'Exact source is unavailable for this view.');
      }
      return;
    }

    if (!canReadSource()) {
      if (activeDiffSha || activeFile) {
        ++loadingToken; diffRequest?.abort(); activeDiffSha=null; activeFile=null; lastLoadedSource=null;
        componentFiles.clear(); details.clear(); symbolsByFile.clear();
        renderReaderError("Source access unavailable.");
        nav.replaceChildren();
      }
      if (structureChanged || filterChanged) {
        renderNavAndRegistry();
        if (structureChanged) {
          if (typeof store.canAuthorizeSource === 'function' && store.canAuthorizeSource()) {
            renderReaderError(
              'Refresh your GitHub session to read source files directly in your browser.',
              { auth_required: true },
            );
          } else {
            renderReaderError('File contents, symbols and patches are available in Desktop.');
          }
        }
      }
      return;
    }

    if (filterChanged && !structureChanged) {
      const comps = visibleComponents(basis);
      const activeHidden = Boolean(
        (expandedCompId && !comps.some((c) => c.shortId === expandedCompId)) ||
        (activeFile && vf.hideTests && isTestModuleId(activeFile)),
      );
      if (activeHidden) {
        if (comps[0]) {
          openComponent(comps[0].shortId);
          return;
        }
        expandedCompId = null;
        activeFile = null;
        renderNavAndRegistry();
        renderReaderError('Filtered · 0 matching non-test modules (adjust View Layers).');
        return;
      }
      renderNavAndRegistry();
      if (lastLoadedSource?.data && !activeDiffSha && lastLoadedSource.path === activeFile) {
        renderSourceContent(lastLoadedSource.data, symbolsByFile.get(activeFile));
      }
      return;
    }

    const revFocus = store.getSourceRevisionFocus(paneId);
    if (revFocus) {
      store.clearSourceRevisionFocus(paneId);
      if (revFocus.branch) gitSelectedRef = revFocus.branch;
      if (revFocus.path) {
        navMode = 'files';
        activeFile = revFocus.path;
        activeLine = revFocus.line || 1;
        renderNavAndRegistry();
        loadFileIntoReader(revFocus.path, activeLine);
        return;
      }
      if (revFocus.rev) {
        navMode = 'diffs';
        activeDiffSha = revFocus.rev;
        renderNavAndRegistry();
        loadDiffIntoReader(revFocus.rev, revFocus.branch || revFocus.rev.slice(0, 8), { parentSha: revFocus.parentSha || '' });
        return;
      }
    }

    const sel = store.selectedRecord;
    const ownsSelection = sel?.pane_id === paneId && sel.revision_clock?.source_rev === basis.revision;
    const selectedFile = ownsSelection ? sel.metadata?.filePath : null;
    const selectedLine = sel?.metadata?.line || 1;
    if (selectedFile && (selectedFile !== activeFile || selectedLine !== activeLine)) {
      navMode = 'files';
      expandedCompId = selectedCompId(store);
      loadFileIntoReader(selectedFile, selectedLine);
      return;
    }
    if (ownsSelection && sel?.primitive_kind === 'contribution_record' &&
        sel.metadata?.sha && navMode === 'diffs' && sel.metadata.sha !== activeDiffSha) {
      loadDiffIntoReader(sel.metadata.sha, sel.title);
      return;
    }

    if (structureChanged) {
      const saved = store.getPane(paneId)?.comparison;
      if (saved) {
        navMode = 'diffs';
        activeDiffSha = saved.sha;
        renderNavAndRegistry();
        loadDiffIntoReader(saved.sha,'Saved comparison',{...saved,replay:true});
        return;
      }
      const replay = store.getSourceReplay(paneId);
      if (replay) {
        expandedCompId = replay.anchor.componentId;
        activeFile = replay.anchor.path;
        activeLine = replay.anchor.line;
        if (replay.componentFiles?.length) componentFiles.set(expandedCompId, replay.componentFiles);
        if (replay.symbols) symbolsByFile.set(activeFile, replay.symbols);
        renderNavAndRegistry();
        renderSourceContent(replay.source, replay.symbols);
        return;
      }
      const requestedComponent = store.getSourceVisit(paneId)?.componentId;
      const comps = visibleComponents(basis);
      const component = comps.find(({ shortId }) => shortId === requestedComponent)
        || comps.find(({ shortId }) => ownsSelection && shortId === selectedCompId(store))
        || comps.find((comp) => basis.epoch || comp.files.length > 0)
        || (canReadSource() ? comps[0] : null);
      if (component) openComponent(component.shortId);
      else {
        renderNavAndRegistry();
        renderReaderError('No source files in the active slice.');
      }
    }
  }

  update();

  return {
    update,
    resize: () => {},
    destroy: () => {
      destroyed = true;
      diffRequest?.abort();
      gitRequestAbort?.abort();
      ++loadingToken;
      store.registry.clearPane(paneId);
    },
    openComponent,
    openFileLine: (fp, line = 1) => {
      navMode = 'files';
      loadFileIntoReader(fp, line);
    },
    openDiff: (sha, title = '') => {
      navMode = 'diffs';
      activeDiffSha = sha;
      renderNavAndRegistry();
      loadDiffIntoReader(sha, title);
    },
    getMetrics: () => ({
      paneId,
      representation: 'source',
      width: root.clientWidth,
      height: root.clientHeight,
      activeFile,
      activeLine,
      activeDiffSha,
      renderedPrimitivesCount: renderedCount,
    }),
  };
}





export function mountPlanarView(containerEl, store, paneId, representation) {
  if (representation === 'matrix') return createMatrixView(containerEl, store, paneId);
  if (representation === 'spacetime') return createSpacetimeView(containerEl, store, paneId);
  if (representation === 'field') return createFieldView(containerEl, store, paneId);
  if (representation === 'governance') return createGovernanceView(containerEl, store, paneId);
  if (representation === 'source') return createSourceView(containerEl, store, paneId);
  throw new Error(`Unsupported planar representation: ${String(representation)}`);
}
