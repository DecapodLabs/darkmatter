import {
  SliceEngine,
  SCALAR_FIELD_BY_ID,
  normalizeEvidenceReferences,
  FLEET_ACTIVITY_INSPECTION_SCHEMA,
  AMNION_SHIPPED_INSPECTION_SCHEMA,
  AMNION_SHIPPED_READONLY_GUARD,
  CROSS_HARNESS_INSPECTION_SCHEMA,
  CROSS_HARNESS_READONLY_GUARD,
  projectFleetActivityInspection,
  drillDownFleetOutcome,
  projectAmnionShippedBriefing,
  buildAuthorizedShippedSearchHints,
  projectCrossHarnessExecution,
} from './workspace_substrate.js';





function findMentionedComponents(model, text) {
  if (!model || !text) return [];
  const lower = String(text).toLowerCase();
  const scored = [];

  for (const c of model.components) {
    const sid = c.shortId.toLowerCase();
    const name = String(c.name || '').toLowerCase();
    const lastSeg = sid.split('/').pop() || sid;
    let score = 0;
    let pos = -1;

    const exactIdx = lower.indexOf(sid);
    if (exactIdx >= 0) {
      score = 100 + sid.length;
      pos = exactIdx;
    } else if (name.length >= 4 && lower.includes(name)) {
      score = 70 + name.length;
      pos = lower.indexOf(name);
    } else if (lastSeg.length >= 4) {
      const re = new RegExp(`\\b${lastSeg.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}\\b`, 'i');
      const m = lower.match(re);
      if (m) {
        score = 45 + lastSeg.length;
        pos = m.index ?? 0;
      }
    }

    if (score > 0) {
      scored.push({ comp: c, score, pos });
    }
  }


  scored.sort((a, b) => (b.score - a.score) || (a.pos - b.pos));
  return scored;
}

function findMentionedCommunity(model, text) {
  if (!model || !text) return null;
  const lower = String(text).toLowerCase();
  let best = null;
  let bestScore = 0;
  for (const cm of model.communities) {
    const lbl = cm.label.toLowerCase();
    const id = cm.id.toLowerCase();
    if (lower.includes(lbl) && lbl.length > bestScore) {
      best = cm;
      bestScore = lbl.length + 20;
    } else if (lower.includes(id) && id.length > bestScore) {
      best = cm;
      bestScore = id.length + 10;
    }
  }
  return best;
}

const RELATIONSHIP_KINDS = new Set(['dependency_edge', 'scc_cycle', 'sdp_violation', 'matrix_cell']);

function findDirectedCodeDependency(model, from, to) {
  const matches = model.edges.filter((edge) => edge.isCodeEdge && edge.from === from && edge.to === to);
  return matches.length === 1 ? matches[0] : null;
}

function currentObservation(store, model) {
  const pane = store.getActivePane();
  return Boolean(/^(?:[0-9a-f]{40}|[0-9a-f]{64})$/i.test(model.headSha) && pane && !pane.epochId &&
    !store.getActiveSlice()?.is_hypothetical);
}

function currentSelection(store, model, paneId) {
  const record = store.selectedRecord;
  if (record?.pane_id !== paneId || record?.revision_clock?.source_rev !== model.headSha) return null;
  const slice = store.getActiveSlice();
  const { shortId, edgeKey } = record.metadata || {};
  if (shortId && !slice?.componentIds.includes(shortId)) return null;
  if (edgeKey && !slice?.edgeKeys.includes(edgeKey)) return null;
  return record;
}

function historicalObservation(store, pane) {
  if (!pane?.epochId || store.getSlice(pane.sliceId)?.is_hypothetical) return null;
  const graph = store.getPaneHistoricalDependencies(pane.paneId);
  if (graph?.status !== 'observed') return null;
  return {
    graph,
    repoKey: store.repoKey,
    paneId: pane.paneId,
    sliceId: pane.sliceId,
    epochId: pane.epochId,
    revision: graph.revision,
    representation: pane.representation,
  };
}

function historicalSubject(store, context, citation) {
  if (!context || !citation) return null;
  const { graph, paneId, representation, revision } = context;
  const value = citation.slice(citation.indexOf(':') + 1);
  let record = null;
  if (citation.startsWith('component:') && store.getPaneHistoricalMatrix(paneId)?.components?.has(value)) {
    record = representation === 'matrix' ? store.historicalMatrixRecord(paneId, 'component_node', value)
      : store.registry.resolveBySubject('component_node', value, paneId);
  } else if (citation.startsWith('matrix_cell:') && representation === 'matrix') {
    record = store.historicalMatrixRecord(paneId, 'matrix_cell', value);
  } else if (citation.startsWith('edge:')) {
    const edge = graph.edges.find(({ key }) => key === value);
    if (!edge) return null;
    record = representation === 'matrix'
      ? store.historicalMatrixRecord(paneId, 'matrix_cell', JSON.stringify([edge.from, edge.to]))
      : representation === 'mesh' ? store.historicalDependencyRecord(paneId, edge, graph) : null;
  }
  return record?.revision_clock?.source_rev === revision && record.pane_id === paneId &&
    record.representation === representation ? record : null;
}

function historicalSelection(store, context) {
  const record = store.selectedRecord;
  if (!context || !record) return null;
  const { shortId, matrixCellId, edgeKey } = record.metadata || {};
  const reference = record.primitive_kind === 'component_node' && shortId ? `component:${shortId}`
    : record.primitive_kind === 'matrix_cell' && matrixCellId ? `matrix_cell:${matrixCellId}`
      : RELATIONSHIP_KINDS.has(record.primitive_kind) && edgeKey ? `edge:${edgeKey}` : null;
  const exact = historicalSubject(store, context, reference);
  return exact?.primitive_id === record.primitive_id ? { record: exact, reference } : null;
}

export function followHistoricalAmnionCitation(store, binding, citation) {
  if (!binding) return false;
  const pane = store.getPane(binding.paneId);
  const context = historicalObservation(store, pane);
  if (!context || ['repoKey', 'paneId', 'sliceId', 'epochId', 'revision', 'representation']
    .some((key) => binding[key] !== context[key])) return false;
  const record = historicalSubject(store, context, citation);
  if (!record) return false;
  store.setActivePane(record.pane_id);
  store.selectRecord(record);
  return true;
}

function selectedCodeDependency(model, record) {
  if (!RELATIONSHIP_KINDS.has(record?.primitive_kind)) return null;
  const { from, to, edgeKey, matrixCellId } = record.metadata || {};
  const edge = findDirectedCodeDependency(model, from, to);
  return edge && (edge.key === edgeKey || (!edgeKey && matrixCellId === JSON.stringify([from, to]))) ? edge : null;
}

function resolveCounterfactualEdge(model, selection, text) {
  const prompt = text.replace(/[?!.]+$/, '').trimEnd();
  const directed = prompt.match(
    /^(?:(?:what if(?: we)?|hypothetically|counterfactual)\s+)?(?:sever(?:ed|ing)?|remove(?:d)?|cut|omit|break)\s+(?:the\s+)?(?:(?:edge|dependency|relationship)\s+)?(?:from\s+)?([\w./-]+)(?:\s*->\s*|\s+(?:to|into)\s+)([\w./-]+)$/i,
  );
  if (directed) return findDirectedCodeDependency(model, directed[1], directed[2]);

  const refersToSelection = /^(?:(?:what if(?: we)?|hypothetically)\s+)?(?:sever(?:ed)?|remove(?:d)?|cut|omit(?:ted)?|break|broke)\s+(?:this(?:\s+(?:edge|dependency|relationship))?|(?:the\s+)?selected\s+(?:edge|dependency|relationship))$/i;
  return refersToSelection.test(prompt) ? selectedCodeDependency(model, selection) : null;
}

function recommendCounterfactualEdge(model) {
  const [candidate] = model.edges
    .filter((edge) => edge.isCodeEdge && edge.isSccEdge)
    .sort((a, b) => Number(b.isSdpViolation) - Number(a.isSdpViolation) || b.weight - a.weight ||
      (a.key < b.key ? -1 : 1));
  return candidate ? findDirectedCodeDependency(model, candidate.from, candidate.to) : null;
}

function unresolvedSubject(model, intent, summary) {
  return {
    ok: false,
    intent,
    title: 'Clarify the subject',
    summary,
    recipe: 'noop()',
    actions_taken: [],
    citations: [`repo:${model.repository}`, ...(model.headSha ? [`rev:${model.headSha}`] : [])],
  };
}

function answerSelectedSubject(model, selection, asksDependents, observedEdges = model.edges) {
  if (!selection) {
    return unresolvedSubject(model, 'contextual_subject', 'Select a subject in the active view before asking about it.');
  }
  const revision = model.headSha;
  const subject = selection.primitive_id;
  const boundCitations = [`repo:${model.repository}`, `rev:${revision}`];
  if (!asksDependents) {
    const facts = selection.summary_facts?.slice(0, 4) || [];
    return {
      ok: true,
      intent: 'contextual_subject',
      title: selection.title,
      summary: facts.length > 0 ? facts.join(' ') : `Selected ${selection.primitive_kind}: ${selection.title}.`,
      recipe: `identify(${subject})`,
      actions_taken: [],
      citations: [...new Set([...boundCitations, ...(selection.subject_refs || [])])],
      epistemic_note: selection.coverage_and_limits,
      data: { subject, revision },
    };
  }

  const component = selection.primitive_kind === 'component_node'
    ? model.compById.get(selection.metadata?.shortId)
    : null;
  if (!component) {
    return unresolvedSubject(model, 'contextual_dependents', 'Select a component to inspect its direct dependents.');
  }
  const incoming = new Map();
  for (const edge of observedEdges) {
    if (edge.isCodeEdge && edge.to === component.shortId && !incoming.has(edge.from)) {
      incoming.set(edge.from, edge.key);
    }
  }
  const dependents = [...incoming.keys()].sort().slice(0, 8);
  return {
    ok: true,
    intent: 'contextual_dependents',
    title: `Direct dependents of ${component.shortId}`,
    summary: incoming.size > 0
      ? `${incoming.size} component(s) directly depend on ${component.shortId}: ${dependents.join(', ')}${incoming.size > dependents.length ? ', and more' : ''}.`
      : `The current observation lists no direct dependents of ${component.shortId}.`,
    recipe: `direct_dependents(${component.shortId})`,
    actions_taken: [],
    citations: [...boundCitations, `component:${component.shortId}`, ...dependents.map((id) => `edge:${incoming.get(id)}`)],
    epistemic_note: 'Recorded incoming static code dependencies only. Observation coverage may be incomplete.',
    data: { subject, revision, componentId: component.shortId, dependents, total: incoming.size },
  };
}

function resolveAlgebraOperand(model, store, tokenText) {
  const lower = String(tokenText || '').toLowerCase();
  if (/\b(scc|cycle|cycles|circular|loop)\b/.test(lower)) {
    return SliceEngine.createSccSlice(model);
  }
  if (/\b(sdp|instability|violation|fragile)\b/.test(lower)) {
    return SliceEngine.createSdpSlice(model);
  }
  if (/\b(gov|governed|governance|custody|bound|binding|spec)\b/.test(lower)) {
    return SliceEngine.createGovernanceSlice(model);
  }
  if (/\b(current|active|this slice)\b/.test(lower)) {
    return store.getActiveSlice() || SliceEngine.createRepositorySlice(model);
  }
  const comm = findMentionedCommunity(model, lower);
  if (comm) return SliceEngine.createCommunitySlice(model, comm.id);
  const comps = findMentionedComponents(model, lower);
  if (comps.length > 0) {
    return SliceEngine.createNeighborhoodSlice(model, comps[0].comp.shortId, 1, 'both');
  }
  return null;
}

function detectTargetEpoch(model, text) {
  const epochs = model.epochs || [];
  if (epochs.length === 0) return null;
  const lower = String(text || '').toLowerCase();
  const numM = lower.match(/\be0?(\d{1,2})\b/i) || lower.match(/\bepoch\s*#?0?(\d{1,2})\b/i);
  if (numM) {
    const idx = Math.max(0, Math.min(epochs.length - 1, Number(numM[1]) - 1));
    return epochs[idx];
  }
  if (/\b(latest|recent|head|last)\b/.test(lower) && !/\b(genesis|earliest|first)\b/.test(lower)) {
    return epochs[epochs.length - 1];
  }
  if (/\b(mid|middle|halfway)\b/.test(lower)) {
    return epochs[Math.floor(epochs.length / 2)];
  }

  return epochs[0];
}





export function getSuggestedDirectives(store) {
  const model = store?.model;
  if (!model) {
    return [
      { label: 'Find dependency cycles', command: 'Isolate dependency cycles and compare Mesh with Matrix' },
      { label: 'Compare first epoch vs HEAD', command: 'Compare Genesis E01 against HEAD' },
      { label: 'Check verification gaps', command: 'Inspect proof status and verification gaps' },
    ];
  }

  const context = historicalObservation(store, store.getActivePane());
  const selection = historicalSelection(store, context);
  if (selection) {
    const options = [{ label: 'What is this?', command: 'What is this?' }];
    if (selection.record.primitive_kind === 'component_node') {
      options.push({ label: 'Show dependents', command: 'What depends on this?' });
    } else {
      options.push({ label: 'Simulate removal', command: 'What if we removed this?' });
    }
    return options;
  }
  const suggestions = [];
  const activeSlice = store.getActiveSlice();
  const sel = store.selectedRecord;
  const selectedEdge = currentObservation(store, model)
    ? selectedCodeDependency(model, currentSelection(store, model, store.activePaneId))
    : null;


  if (sel?.primitive_kind === 'component_node' && sel.metadata?.shortId) {
    const sid = sel.metadata.shortId;
    suggestions.push({
      label: `Focus ${sid} neighbors`,
      command: `Isolate 1-hop neighborhood of ${sid} and compare in Matrix`,
    });
    suggestions.push({
      label: `Open ${sid} source`,
      command: `Open source and symbols for ${sid}`,
    });
  } else if (selectedEdge) {
    suggestions.push({
      label: `Simulate removing ${selectedEdge.from} -> ${selectedEdge.to}`,
      command: `Hypothetically sever ${selectedEdge.from} -> ${selectedEdge.to}`,
    });
  }


  if (model.sccs.length > 0) {
    suggestions.push({
      label: `Find ${model.sccs.length} dependency cycle${model.sccs.length > 1 ? 's' : ''}`,
      command: 'Isolate dependency cycles and compare Mesh with Matrix',
    });
    const bestEdge = currentObservation(store, model) ? recommendCounterfactualEdge(model) : null;
    if (bestEdge) {
      suggestions.push({
        label: `Simulate cutting ${bestEdge.from} -> ${bestEdge.to}`,
        command: `What if we sever ${bestEdge.from} -> ${bestEdge.to}?`,
      });
    }
  } else {
    suggestions.push({
      label: 'Inspect instability',
      command: 'Open heat map on dependency instability',
    });
  }

  if (Array.isArray(model.epochs) && model.epochs.length > 0) {
    suggestions.push({
      label: 'Compare first epoch vs HEAD',
      command: 'Compare first epoch evolution against HEAD in Spacetime',
    });
  }

  if (model.components.some((c) => c.isGoverned)) {
    suggestions.push({
      label: 'Governed & fragile modules',
      command: 'Show governed modules with fragile dependencies',
    });
  }

  suggestions.push({
    label: 'Check verification status',
    command: 'Show verification status and coverage',
  });

  if (store.panes.length > 1 || (activeSlice && activeSlice.id !== 'slice_repo')) {
    suggestions.push({
      label: 'Reset to full architecture',
      command: 'Reset back to Full Architecture overview',
    });
  }

  return suggestions.slice(0, 6);
}





const ALLOWED_TODO_PRIORITIES = new Set(['critical', 'high', 'medium', 'low']);

export function parseTodoDirective(rawText) {
  const text = String(rawText || '').trim();
  if (!text) return null;
  const m = text.match(/^(?:(?:add|queue|create|new)\s+todo(?:\s*[:\-])?\s+|todo\s*:\s*)(.+)$/i);
  if (!m) return null;
  let body = String(m[1] || '').trim();
  let priority = 'medium';
  const prioLead = body.match(/^[\[(](critical|high|medium|low)[\])]\s+(.+)$/i);
  if (prioLead) {
    priority = prioLead[1].toLowerCase();
    body = prioLead[2].trim();
  }
  if (!body) return null;
  return { title: body, priority, raw: text };
}

export function buildTodoSelectionContext(store) {
  const model = store?.model;
  if (!model) return null;
  const ctx = {};
  const sel = store.selectedRecord;
  if (sel && typeof sel === 'object') {
    if (sel.primitive_kind) ctx.entity_kind = String(sel.primitive_kind);
    if (sel.primitive_id) ctx.entity_id = String(sel.primitive_id);
    if (sel.title) ctx.label = String(sel.title);
    const meta = sel.metadata || {};
    if (meta.shortId || meta.componentId) ctx.component_id = String(meta.shortId || meta.componentId);
    if (meta.filePath) ctx.file_path = String(meta.filePath);
    if (meta.edgeKey) ctx.edge_key = String(meta.edgeKey);
    if (sel.revision_clock?.source_rev) ctx.accepted_rev = String(sel.revision_clock.source_rev);
  }
  if (!ctx.accepted_rev && model.headSha) {
    ctx.accepted_rev = String(model.headSha);
  }
  const activeSlice = store.getActiveSlice?.();
  if (activeSlice?.expression && activeSlice.id !== 'slice_repo') {
    ctx.slice_expression = String(activeSlice.expression);
  }
  return Object.keys(ctx).length > 0 ? ctx : null;
}

function collectEstateInventory(store) {
  const raw = Array.isArray(store?.repos)
    ? store.repos
    : Array.isArray(store?.estateRepos)
      ? store.estateRepos
      : Array.isArray(store?.constellation?.repos)
        ? store.constellation.repos
        : [];
  const seen = new Set();
  const out = [];
  for (const r of raw) {
    if (!r || typeof r !== 'object') continue;
    const id = String(r.id || r.repoId || r.repo_id || r.full_name || r.name || '').trim();
    if (!id || seen.has(id)) continue;
    seen.add(id);
    out.push({
      id,
      name: String(r.full_name || r.name || id).trim(),
      org: String(r.org || r.owner || '').trim(),
    });
  }
  return out;
}

export async function submitDecapodTodoFromAmnion(store, rawText, extraOpts = {}) {
  const model = store?.model;
  const parsed = parseTodoDirective(rawText);
  const title = (parsed ? parsed.title : String(rawText || '').trim());
  const rawPrio = String(extraOpts.priority || (parsed ? parsed.priority : 'medium') || 'medium').toLowerCase().trim();
  const priority = ALLOWED_TODO_PRIORITIES.has(rawPrio) ? rawPrio : 'medium';

  if (!model) {
    const inventory = collectEstateInventory(store);
    if (inventory.length === 0) {
      return {
        ok: false,
        intent: 'estate_empty_inventory',
        state: 'offline',
        outcome_kind: 'empty_inventory',
        title: 'All Workspaces · No Repositories Yet',
        summary: 'No authorized repositories are loaded in this workspace estate yet. Import or open a local repository to create governed Decapod todos.',
        recipe: 'estate_inventory(empty)',
        actions_taken: [],
        citations: ['scope:estate'],
        epistemic_note: 'Empty inventory permits conversation and setup guidance, never execution.',
      };
    }
    const explicitRepo = String(extraOpts.repo || '').trim();
    if (!explicitRepo && inventory.length > 1) {
      return {
        ok: false,
        needsClarification: true,
        state: 'question',
        outcome_kind: 'clarification',
        intent: 'estate_ambiguous_target',
        title: 'Clarify Target Repository',
        summary: `${inventory.length} authorized repositories are available. Specify which repository should own this Decapod todo.`,
        question: `Which repository should own "${title}"?`,
        recipe: 'clarify_target(estate)',
        actions_taken: [],
        citations: ['scope:estate'],
        epistemic_note: 'All Workspaces is a valid intent origin; never defaulting to an arbitrary repository.',
      };
    }
    return {
      ok: false,
      intent: 'estate_bridge_required',
      state: 'offline',
      outcome_kind: 'disconnected',
      title: 'Connect Local Bridge for Estate Todo Creation',
      summary: 'All Workspaces is active, but no live local Amnion/Pincher bridge is connected to persist this Decapod todo.',
      recipe: 'estate_dispatch(disconnected)',
      actions_taken: [],
      citations: ['scope:estate'],
      epistemic_note: 'No task write was attempted or fabricated.',
    };
  }

  if (!title) {
    return {
      ok: false,
      intent: 'decapod_todo_error',
      title: 'Todo Title Required',
      summary: 'Describe what you want changed before queuing a Decapod todo.',
      recipe: 'queue_todo(empty)',
      actions_taken: [],
      citations: [`repo:${model.repository}`],
      epistemic_note: 'No task write was attempted.',
    };
  }

  const canAuthor = typeof store.canAuthorDecapodTodos === 'function'
    ? store.canAuthorDecapodTodos()
    : Boolean(store._adapterMethod?.('createDecapodTodo'));

  if (!canAuthor) {
    return {
      ok: false,
      intent: 'decapod_todo_unavailable',
      title: 'Todo Authoring Requires Local Darkmatter',
      summary: 'Hosted and read-only preview surfaces cannot write tasks. Open this repository in local Darkmatter or use your local Decapod CLI to add a governed task.',
      recipe: `queue_todo(read_only_surface, repo=${model.repoKey})`,
      actions_taken: [],
      citations: [`repo:${model.repository}`, ...(model.headShort ? [`rev:${model.headShort}`] : [])],
      epistemic_note: 'Read-only observation boundary preserved; zero task writes were attempted or fabricated.',
    };
  }

  const selectionContext = buildTodoSelectionContext(store);
  const payload = {
    title,
    priority,
  };
  if (extraOpts.description) payload.description = String(extraOpts.description);
  if (extraOpts.tags) payload.tags = extraOpts.tags;
  if (extraOpts.scope) payload.scope = String(extraOpts.scope);
  if (selectionContext) payload.selection_context = selectionContext;

  try {
    const res = await store.createDecapodTodo(payload);
    if (!res || res.ok === false || !res.id) {
      const errMsg = String((res && (res.message || res.error)) || 'Failed to queue Decapod todo.');
      const opNote = res?.operation_id ? ` Resumable operation_id: ${res.operation_id}.` : '';
      return {
        ok: false,
        intent: 'decapod_todo_error',
        title: 'Decapod Todo Authoring Failed',
        summary: errMsg + opNote,
        recipe: `queue_todo(error, repo=${model.repoKey})`,
        actions_taken: [],
        citations: [`repo:${model.repository}`, ...(model.headShort ? [`rev:${model.headShort}`] : [])],
        epistemic_note: res?.backend?.is_cloud
          ? 'Elected Cloud backend failed closed; zero local SQLite fallback was attempted.'
          : 'Decapod CLI returned an error; no local database write was bypassed.',
        data: { error: res?.error || 'decapod_todo_failed', operation_id: res?.operation_id || '', backend: res?.backend || null },
      };
    }

    const backendLabel = String(res.backend?.label || (res.backend?.is_cloud ? 'Decapod Cloud' : 'Local SQLite'));
    const createdTitle = String(res.title || title);
    const agentPrompt = String(res.agent_prompt || `Work on Decapod todo ${res.id}: ${createdTitle}`);
    const handoffCommand = String(res.handoff_command || '');
    const actionsTaken = [
      `Persisted ${res.id} via verified Decapod CLI (${backendLabel})`,
    ];
    if (selectionContext?.component_id) {
      actionsTaken.push(`Attached spatial context for component ${selectionContext.component_id}`);
    } else if (selectionContext?.file_path) {
      actionsTaken.push(`Attached spatial context for file ${selectionContext.file_path}`);
    }
    actionsTaken.push(`Agent handoff prompt: ${agentPrompt}`);

    const citations = [`repo:${model.repository}`];
    if (model.headShort) citations.push(`rev:${model.headShort}`);
    if (selectionContext?.component_id) citations.push(`component:${selectionContext.component_id}`);
    if (selectionContext?.edge_key) citations.push(`edge:${selectionContext.edge_key}`);

    return {
      ok: true,
      intent: 'decapod_todo_created',
      title: `Queued Decapod Todo: ${res.id}`,
      summary: `Created "${createdTitle}" in ${backendLabel}. Hand off to any coding agent with: "${agentPrompt}".`,
      recipe: `queue_todo(id=${res.id}, backend=${res.backend?.elected || 'local'})`,
      actions_taken: actionsTaken,
      citations,
      epistemic_note: `Authoritative task created via verified Decapod CLI against ${backendLabel}.`,
      data: {
        id: res.id,
        title: createdTitle,
        backend: res.backend || null,
        agent_prompt: agentPrompt,
        handoff_command: handoffCommand,
        todo: res.todo || null,
      },
    };
  } catch (err) {
    const pl = err?.payload && typeof err.payload === 'object' ? err.payload : null;
    const errMsg = String(err?.message || pl?.message || pl?.error || 'Failed to queue Decapod todo.');
    const opId = String(pl?.operation_id || '');
    return {
      ok: false,
      intent: 'decapod_todo_error',
      title: 'Decapod Todo Authoring Failed',
      summary: opId ? `${errMsg} Resumable operation_id: ${opId}.` : errMsg,
      recipe: `queue_todo(error, repo=${model.repoKey})`,
      actions_taken: [],
      citations: [`repo:${model.repository}`, ...(model.headShort ? [`rev:${model.headShort}`] : [])],
      epistemic_note: pl?.backend?.is_cloud
        ? 'Elected Cloud backend failed closed; zero local SQLite fallback was attempted.'
        : 'Decapod CLI request failed.',
      data: { error: pl?.error || 'decapod_todo_failed', operation_id: opId, backend: pl?.backend || null },
    };
  }
}





function collectAuthorizedBriefingList(briefing) {
  if (!briefing || briefing.access_restricted) return [];
  const seen = new Set();
  const list = [];
  const pushAll = (arr) => {
    for (const item of (Array.isArray(arr) ? arr : [])) {
      if (!item?.outcome_id || seen.has(item.outcome_id)) continue;
      seen.add(item.outcome_id);
      list.push(item);
    }
  };
  pushAll(briefing.where_you_need_me?.human_decisions);
  pushAll(briefing.shipped?.items);
  pushAll(briefing.unverified?.items);
  return list;
}

export function createAmnionFocusReturnController(initialContext = {}) {
  let currentContext = {
    activeRepoId: String(initialContext.activeRepoId || ''),
    activePaneId: String(initialContext.activePaneId || 'pane_1'),
    selectedRecordId: String(initialContext.selectedRecordId || ''),
    camera: initialContext.camera ? { ...initialContext.camera } : null,
    mode: initialContext.mode === 'text' ? 'text' : 'mesh',
    briefingQuestion: String(initialContext.briefingQuestion || ''),
  };
  const returnStack = [];
  let focused = null;
  let cursorIndex = 0;

  return {
    focusOutcome(briefing, outcomeId) {
      if (!briefing || briefing.access_restricted === true || briefing.authorization_scope === 'revoked') {
        return Object.freeze({ ok: false, reason: 'access_restricted', focused: null, return_depth: returnStack.length, readonly: true });
      }
      const id = String(outcomeId || '').trim();
      const target = id ? (briefing._outcome_index?.[id] || collectAuthorizedBriefingList(briefing).find((item) => item.outcome_id === id)) : null;
      if (!target) {
        return Object.freeze({ ok: false, reason: 'outcome_not_found', focused: null, return_depth: returnStack.length, readonly: true });
      }
      returnStack.push({
        ...currentContext,
        camera: currentContext.camera ? { ...currentContext.camera } : null,
        cursorIndex,
        focused,
      });
      focused = Object.freeze({
        outcome_id: target.outcome_id,
        title: target.title,
        repo_id: target.repo_id,
        component_id: target.component_id,
        revision_sha: target.revision_sha,
        delivery_stage: target.delivery_stage,
        branch: target.estate_focus_target?.branch || '',
        authorized_proofs: target.authorized_proofs,
        controlling_decision: target.controlling_decision,
        readonly: true,
      });
      currentContext = {
        ...currentContext,
        activeRepoId: target.repo_id || currentContext.activeRepoId,
        selectedRecordId: target.component_id || target.outcome_id,
      };
      return Object.freeze({
        ok: true,
        focused,
        return_depth: returnStack.length,
        readonly: true,
      });
    },

    returnToPreviousContext() {
      if (returnStack.length === 0) {
        return Object.freeze({ ok: false, reason: 'nothing_to_return', restored: null, return_depth: 0, readonly: true });
      }
      const prev = returnStack.pop();
      currentContext = {
        activeRepoId: prev.activeRepoId,
        activePaneId: prev.activePaneId,
        selectedRecordId: prev.selectedRecordId,
        camera: prev.camera ? { ...prev.camera } : null,
        mode: prev.mode,
        briefingQuestion: prev.briefingQuestion,
      };
      cursorIndex = prev.cursorIndex;
      focused = prev.focused;
      return Object.freeze({
        ok: true,
        restored: Object.freeze({ ...currentContext }),
        return_depth: returnStack.length,
        readonly: true,
      });
    },

    handleKeyboardEvent(key, briefing) {
      const k = String(key || '');
      const items = collectAuthorizedBriefingList(briefing);
      if (k === 'ArrowDown' || k === 'j') {
        if (items.length > 0) cursorIndex = Math.min(items.length - 1, cursorIndex + 1);
        return Object.freeze({ ok: true, action: 'move_cursor', cursor_index: cursorIndex, highlighted_outcome_id: items[cursorIndex]?.outcome_id || '', readonly: true });
      }
      if (k === 'ArrowUp' || k === 'k') {
        if (items.length > 0) cursorIndex = Math.max(0, cursorIndex - 1);
        return Object.freeze({ ok: true, action: 'move_cursor', cursor_index: cursorIndex, highlighted_outcome_id: items[cursorIndex]?.outcome_id || '', readonly: true });
      }
      if (k === 'Enter') {
        const current = items[cursorIndex];
        if (!current) {
          return Object.freeze({ ok: false, action: 'focus_outcome', reason: 'no_highlighted_outcome', readonly: true });
        }
        return this.focusOutcome(briefing, current.outcome_id);
      }
      if (k === 'Escape' || k === 'Backspace' || k === 'Alt+ArrowLeft') {
        return this.returnToPreviousContext();
      }
      return Object.freeze({ ok: false, action: 'ignored', key: k, readonly: true });
    },

    getState() {
      return Object.freeze({
        focused,
        return_depth: returnStack.length,
        cursor_index: cursorIndex,
        current_context: Object.freeze({ ...currentContext }),
        readonly: true,
      });
    },
  };
}

export function formatShippedBriefingText(briefing) {
  if (!briefing || typeof briefing !== 'object') return 'No inspection briefing available.';
  if (briefing.access_restricted || briefing.authorization_scope === 'revoked') {
    return `${briefing.access_notice || 'Access revoked.'} Read-only inspection; zero private totals or hints disclosed.`;
  }
  const meta = briefing.context_metadata || {};
  const header = `Scope: ${meta.scope_label || 'local_readonly'} | Window: ${meta.window_label || 'yesterday'} (${meta.timezone || 'UTC'}) | Freshness: ${meta.freshness_status || 'unknown'}${meta.freshness_captured_at ? ` @ ${meta.freshness_captured_at}` : ''}${meta.deployment_telemetry_available === false ? ' | Deployment telemetry: missing' : ''}.`;
  const shippedPart = `Shipped (${briefing.shipped.count}: ${briefing.shipped.deployed_count} deployed with evidence, ${briefing.shipped.merged_verified_count} merged+verified).`;
  const unverifiedPart = `Unverified/Needs-Attention (${briefing.unverified.count}: ${briefing.unverified.failed_checks_count} failed checks, ${briefing.unverified.post_merge_regression_count} post-merge regressions, ${briefing.unverified.reverted_count} reverted, ${briefing.unverified.missing_deployment_evidence_count} missing deployment evidence).`;
  const attentionPart = `Where you need me: ${briefing.where_you_need_me.human_decision_count} genuine human decision(s) vs ${briefing.where_you_need_me.agent_recoverable_count} agent-recoverable failure(s).`;
  const fleetPart = briefing.fleet_activity_summary
    ? ` Fleet activity: ${briefing.fleet_activity_summary.raw_commits} raw commit(s) -> ${briefing.fleet_activity_summary.deduplicated_verified_outcomes} deduplicated verified outcome(s) (commit volume is not productivity).`
    : '';
  return `${header} ${shippedPart} ${unverifiedPart} ${attentionPart}${fleetPart} Read-only inspection; historical instructions treated as data with no implicit delegation, approval, or publication.`;
}

function isShippedBriefingQuestion(lower) {
  return /\b(what\s+(?:did\s+we\s+)?ship|shipped\s+yesterday|what\s+remains\s+unverified|where\s+do\s+you\s+need\s+me|what\s+shipped)\b/.test(lower);
}

function isFleetActivityQuestion(lower) {
  return /\b(fleet\s+activity|coordination\s+overhead|4,?000[\s-]*commit|deduplicated\s+outcomes?)\b/.test(lower);
}

function resolveFocusReturnCommand(rawInput) {
  const focusMatch = rawInput.match(/^focus\s+(?:outcome\s+)?([a-zA-Z0-9._:-]+)$/i);
  if (focusMatch) return { kind: 'focus', outcomeId: focusMatch[1] };
  if (/^(?:return|back(?:\s+to\s+(?:briefing|estate))?)$/i.test(rawInput)) {
    return { kind: 'return' };
  }
  return null;
}

function resolveStoreFocusController(store) {
  if (!store || typeof store !== 'object') return createAmnionFocusReturnController();
  if (!store._amnionFocusController) {
    store._amnionFocusController = createAmnionFocusReturnController({
      activeRepoId: store.activeRepoId || store.model?.repoKey || '',
      activePaneId: store.activePaneId || 'pane_1',
      selectedRecordId: store.selectedRecord?.primitive_id || '',
      mode: store.model ? 'mesh' : 'text',
    });
  }
  return store._amnionFocusController;
}

function resolveStoreInspectionReply(store, rawInput, lower) {
  const focusCmd = resolveFocusReturnCommand(rawInput);
  if (focusCmd) {
    const controller = resolveStoreFocusController(store);
    if (focusCmd.kind === 'focus') {
      const briefing = store._lastShippedBriefing || null;
      const res = controller.focusOutcome(briefing, focusCmd.outcomeId);
      if (!res.ok) {
        return {
          ok: false,
          intent: 'amnion_focus_outcome',
          title: 'Cannot Focus Outcome',
          summary: res.reason === 'access_restricted'
            ? 'Access is revoked; cannot focus restricted outcomes.'
            : `Outcome "${focusCmd.outcomeId}" was not found in the active authorized briefing.`,
          recipe: `focus_outcome(${focusCmd.outcomeId})`,
          actions_taken: [],
          citations: ['scope:estate'],
          epistemic_note: 'Read-only inspection; no mutation or delegation occurred.',
          readonly_guard: AMNION_SHIPPED_READONLY_GUARD,
          data: { focus_result: res },
        };
      }
      store.onAmnionFocusOutcome?.(res.focused);
      return {
        ok: true,
        intent: 'amnion_focus_outcome',
        title: `Focused Outcome: ${res.focused.title}`,
        summary: `Focused ${res.focused.outcome_id} (${res.focused.delivery_stage}) in ${res.focused.repo_id || 'estate'} at revision ${res.focused.revision_sha || 'unknown'}. Issue "return" or press Escape to restore prior context.`,
        recipe: `focus_outcome(${res.focused.outcome_id})`,
        actions_taken: [`Focused ${res.focused.outcome_id} in read-only inspection view`],
        citations: [
          `outcome:${res.focused.outcome_id}`,
          ...(res.focused.repo_id ? [`repo:${res.focused.repo_id}`] : []),
          ...(res.focused.revision_sha ? [`rev:${res.focused.revision_sha}`] : []),
        ],
        epistemic_note: 'Read-only focus preserves prior estate context on the return stack.',
        readonly_guard: AMNION_SHIPPED_READONLY_GUARD,
        data: { focus_result: res, controller_state: controller.getState() },
      };
    }
    const ret = controller.returnToPreviousContext();
    if (ret.ok) {
      store.onAmnionReturnContext?.(ret.restored);
    }
    return {
      ok: ret.ok,
      intent: 'amnion_return_context',
      title: ret.ok ? 'Returned to Previous Briefing Context' : 'Already at Top-Level Context',
      summary: ret.ok
        ? `Restored prior ${ret.restored.mode} context (repo: ${ret.restored.activeRepoId || 'estate'}, pane: ${ret.restored.activePaneId}).`
        : 'No focused outcome on the return stack.',
      recipe: 'return_context()',
      actions_taken: ret.ok ? ['Restored saved estate/briefing context'] : [],
      citations: ['scope:estate'],
      epistemic_note: 'Context-preserving read-only navigation.',
      readonly_guard: AMNION_SHIPPED_READONLY_GUARD,
      data: { return_result: ret, controller_state: controller.getState() },
    };
  }

  if (/\b(cross[- ]?harness|harness execution|causal waterfall|session spans|pincher observations?)\b/i.test(lower)) {
    const src = typeof store?.getCrossHarnessSource === 'function'
      ? store.getCrossHarnessSource()
      : (store?.crossHarnessSource || null);
    if (src) {
      const projection = src.schema === CROSS_HARNESS_INSPECTION_SCHEMA
        ? src
        : projectCrossHarnessExecution(src);
      return {
        ok: true,
        intent: 'cross_harness_inspection',
        title: projection.access_restricted
          ? 'Cross-Harness Execution · Access Restricted'
          : `Cross-Harness Execution (${projection.total_sessions} Session${projection.total_sessions === 1 ? '' : 's'} · Activity Separate from Verification)`,
        summary: projection.access_restricted
          ? projection.access_notice
          : `Read-only observation (${projection.opt_in_enabled ? 'opt-in active' : 'opt-in off'}). Execution activity never grants admission or Decapod verification.`,
        recipe: 'inspect_cross_harness(readonly=true)',
        actions_taken: ['Projected authorized cross-harness sessions alongside Decapod verification boundaries'],
        citations: projection.access_restricted ? ['scope:revoked'] : ['scope:workspace', `schema:${CROSS_HARNESS_INSPECTION_SCHEMA}`],
        epistemic_note: 'Read-only observation only. External harness spans never authorize work or prove Decapod verification.',
        readonly_guard: projection.readonly_guard || CROSS_HARNESS_READONLY_GUARD,
        data: { cross_harness: projection },
      };
    }
  }

  if (isFleetActivityQuestion(lower)) {
    const src = typeof store?.getFleetActivitySource === 'function'
      ? store.getFleetActivitySource()
      : (store?.fleetActivitySource || null);
    if (src) {
      const projection = src.schema === FLEET_ACTIVITY_INSPECTION_SCHEMA
        ? src
        : projectFleetActivityInspection(src);
      return {
        ok: true,
        intent: 'fleet_activity_inspection',
        title: projection.access_restricted
          ? 'Fleet Activity · Access Restricted'
          : `Fleet Activity (${projection.deduplicated_outcomes.verified_count} Verified Outcomes from ${projection.raw_activity.total_commits} Raw Commits)`,
        summary: projection.access_restricted
          ? projection.access_notice
          : `${projection.anti_volume_invariants.disclosure} ${projection.telemetry_quality.disclosure} ${projection.coverage.disclosure}`,
        recipe: 'inspect_fleet_activity(readonly=true)',
        actions_taken: ['Projected authorized fleet activity and coordination overhead'],
        citations: projection.access_restricted ? ['scope:revoked'] : ['scope:estate', `schema:${FLEET_ACTIVITY_INSPECTION_SCHEMA}`],
        epistemic_note: 'Read-only inspection. Commit volume never implies productivity; no surveillance or unsupported savings claims.',
        readonly_guard: projection.readonly_guard,
        data: { fleet_activity: projection, drillDown: (id) => drillDownFleetOutcome(projection, id) },
      };
    }
  }

  if (isShippedBriefingQuestion(lower)) {
    const src = typeof store?.getShippedInspectionSource === 'function'
      ? store.getShippedInspectionSource()
      : (store?.shippedInspectionSource || null);
    if (src) {
      const briefing = src.schema === AMNION_SHIPPED_INSPECTION_SCHEMA
        ? src
        : projectAmnionShippedBriefing({ ...src, question: rawInput });
      if (store && typeof store === 'object') {
        store._lastShippedBriefing = briefing;
      }
      return {
        ok: true,
        intent: 'amnion_shipped_briefing',
        title: briefing.access_restricted
          ? 'Shipped Briefing · Access Restricted'
          : `Amnion Briefing (${briefing.context_metadata.window_label} · ${briefing.context_metadata.timezone})`,
        summary: formatShippedBriefingText(briefing),
        recipe: `inspect_shipped_briefing(window=${briefing.context_metadata.window_label}, tz=${briefing.context_metadata.timezone}, readonly=true)`,
        actions_taken: ['Projected authorized shipped outcomes, unverified items, and human-decision queue'],
        citations: briefing.access_restricted
          ? ['scope:revoked']
          : [
            'scope:estate',
            `tz:${briefing.context_metadata.timezone}`,
            `freshness:${briefing.context_metadata.freshness_status}`,
            ...buildAuthorizedShippedSearchHints(briefing).slice(0, 6).map((h) => `hint:${h}`),
          ],
        epistemic_note: 'Read-only inspection. Historical instructions are treated strictly as data; zero implicit delegation, approval, or publication.',
        readonly_guard: briefing.readonly_guard,
        data: {
          briefing,
          focus_controller: resolveStoreFocusController(store),
        },
      };
    }
  }

  return null;
}

export async function executeAmnionDirective(store, inputText) {
  const rawInput = String(inputText || '').trim();
  const lower = rawInput.toLowerCase();
  const model = store?.model;

  if (!model) {
    const inventory = collectEstateInventory(store);
    const finishEstate = (payload) => {
      store?.recordAmnionExchange?.(rawInput, payload);
      return payload;
    };
    if (!rawInput) {
      return finishEstate({
        ok: false,
        intent: 'empty_prompt',
        state: 'question',
        outcome_kind: 'clarification',
        title: 'Prompt Required',
        summary: 'Describe a question or task across your software estate.',
        recipe: 'noop(empty)',
        actions_taken: [],
        citations: ['scope:estate'],
        epistemic_note: 'No execution attempted.',
      });
    }
    const inspectionReply = resolveStoreInspectionReply(store, rawInput, lower);
    if (inspectionReply) {
      return finishEstate(inspectionReply);
    }
    if (parseTodoDirective(rawInput)) {
      const todoReply = await submitDecapodTodoFromAmnion(store, rawInput);
      return finishEstate(todoReply);
    }
    if (inventory.length === 0) {
      return finishEstate({
        ok: true,
        intent: 'estate_empty_inventory',
        state: 'offline',
        outcome_kind: 'empty_inventory',
        title: 'All Workspaces · No Repositories Yet',
        summary: 'No authorized repositories are currently loaded in your workspace estate. Import or open a local repository to enable governed execution; you can still ask setup questions here.',
        recipe: 'estate_inquiry(empty_inventory)',
        actions_taken: [],
        citations: ['scope:estate'],
        epistemic_note: 'Empty inventory permits conversation and setup guidance, not execution.',
      });
    }
    const repoNames = inventory.slice(0, 6).map((r) => r.name).join(', ');
    const moreSuffix = inventory.length > 6 ? `, +${inventory.length - 6} more` : '';
    return finishEstate({
      ok: true,
      intent: 'estate_inspection_only',
      state: 'offline',
      outcome_kind: 'disconnected',
      title: `All Workspaces (${inventory.length} authorized ${inventory.length === 1 ? 'repository' : 'repositories'})`,
      summary: `Inspection-only surface across ${repoNames}${moreSuffix}. Connect local Darkmatter + Pincher to dispatch live estate-level or cross-repository governed work.`,
      recipe: `estate_inquiry(repos=${inventory.length}, bridge=offline)`,
      actions_taken: [],
      citations: ['scope:estate', ...inventory.slice(0, 4).map((r) => `repo:${r.name}`)],
      epistemic_note: 'All Workspaces is a valid intent origin without a loaded repository; read-only inspection boundary preserved with zero fabricated acknowledgments.',
    });
  }

  const activePaneId = store.activePaneId || 'pane_1';
  const finish = (payload) => {
    store.recordAmnionExchange(rawInput, payload);
    return payload;
  };




  if (parseTodoDirective(rawInput)) {
    const todoReply = await submitDecapodTodoFromAmnion(store, rawInput);
    return finish(todoReply);
  }

  const inspectionReply = resolveStoreInspectionReply(store, rawInput, lower);
  if (inspectionReply) {
    return finish(inspectionReply);
  }




  const pane = store.getActivePane();
  const history = pane?.epochId ? historicalObservation(store, pane) : null;
  const historicalModel = history ? { ...model, headSha: history.revision,
    edges: history.graph.edges.map(edge => ({ ...edge, isCodeEdge: edge.edgeKind !== 'spec_ref' })) } : null;
  const selectedHistory = history && historicalSelection(store, history);
  const { graph: _graph, ...historicalBinding } = history || {};
  const followUp = /^tell me more[?!.]*$/.test(lower);
  const selected = history ? selectedHistory?.record : currentSelection(store, model, activePaneId);
  const asksDependents = /^what depends on this\s*[?!.]*$/.test(lower) ||
    (followUp && selected?.primitive_kind === 'component_node');
  const asksView = /^what am i seeing\s*[?!.]*$/.test(lower);
  const asksRepo = /^(?:(?:give me|show me) (?:the )?)?(?:repository|repo) context\s*[?!.]*$/.test(lower);
  if (asksRepo || (asksView && !store.selectedRecord)) {
    if (!history && !currentObservation(store, model)) {
      return finish(unresolvedSubject({ ...model, headSha: null }, 'contextual_graph',
        'No observed dependency graph is available at this revision.'));
    }
    const graph = historicalModel || model;
    const slice = store.getActiveSlice();
    const keys = new Set(slice?.edgeKeys || []);
    const edge = graph.edges.find(e => e.isCodeEdge && (history || asksRepo || keys.has(e.key)));
    const scope = asksRepo ? 'repository' : slice?.name || 'active view';
    return finish({
      ok: Boolean(edge), intent: 'contextual_graph', title: graph.repository,
      summary: edge
        ? `In this ${scope}, ${edge.from} depends on ${edge.to}. Changes to ${edge.to} may affect ${edge.from}. Check the dependency before changing its interface.`
        : `No recorded code dependency is available in this ${scope}. Coverage may be incomplete.`,
      citations: [`repo:${graph.repository}`, `rev:${graph.headSha}`, ...(edge ? [`edge:${edge.key}`] : [])],
      actions_taken: [], recipe: 'inspect_dependencies()',
      epistemic_note: 'One static dependency is illustrative. Runtime behavior and impact remain unverified.',
    });
  }
  if (asksDependents || asksView || followUp || /^(?:what is this|explain this)\s*[?!.]*$/.test(lower)) {
    if (history) {
      const answer = answerSelectedSubject(historicalModel, selectedHistory?.record, asksDependents);
      if (answer.ok && selectedHistory) {
        answer.observedContext = { ...historicalBinding, subjectRef: selectedHistory.reference };
      }
      return finish(answer);
    }
    if (!currentObservation(store, model)) {
      return finish(unresolvedSubject(pane?.epochId ? { ...model, headSha: null } : model, 'contextual_subject',
        'Select a subject in a pane with exact recorded dependencies. The current pane has no admissible observed graph.'));
    }
    const keys = new Set(store.getActiveSlice()?.edgeKeys || []);
    return finish(answerSelectedSubject(model, currentSelection(store, model, activePaneId), asksDependents,
      model.edges.filter(edge => keys.has(edge.key))));
  }




  if (/\b(sever(?:ed)?|counterfactual|what if|hypothetical(?:ly)?|break cycle|(?:cut|omit|remove(?:d)?|broke)\s+(?:this|(?:the\s+)?(?:edge|dependency|relationship|selected)))\b/.test(lower)) {
    if (history) {
      const edge = resolveCounterfactualEdge(historicalModel, selectedHistory?.record, rawInput);
      if (!edge || history.graph.edges.some((other) => other.from === edge.from && other.to === edge.to &&
        other.key !== edge.key)) {
        return finish(unresolvedSubject(historicalModel, 'counterfactual',
          'Select a single recorded dependency in the exact historical pane or name its directed endpoints.'));
      }
      try {
        const { slice, result } = await store.runCounterfactual(activePaneId,
          [{ from: edge.from, to: edge.to, edgeKey: edge.key }], { expectedRevision: history.revision });
        return finish({
          ok: true,
          intent: 'counterfactual',
          title: `Hypothetical Sever: ${edge.from} -> ${edge.to}`,
          summary: `Opened a model of the observed slice at ${history.revision.slice(0, 12)}. Directed links: ${result.before.e_dir} → ${result.after.e_dir}.`,
          recipe: slice.expression,
          actions_taken: ['Opened a separate modeled Matrix at the selected historical revision'],
          citations: [`edge:${edge.key}`, `rev:${history.revision}`],
          epistemic_note: 'Modeled static structure only. No repository mutation or runtime conclusion.',
          observedContext: { ...historicalBinding, subjectRef: `edge:${edge.key}` },
          data: { sliceId: slice.id, revision: history.revision, counterfactual: result },
        });
      } catch (error) {
        return finish(unresolvedSubject(historicalModel, 'counterfactual', error.message));
      }
    }
    if (!currentObservation(store, model)) {
      return finish(unresolvedSubject(pane?.epochId ? { ...model, headSha: null } : model, 'counterfactual',
        'Open an observed pane with an exact recorded dependency before modeling a removal.'));
    }
    const selection = currentSelection(store, model, activePaneId);
    const edge = resolveCounterfactualEdge(model, selection, rawInput);
    if (!edge) {
      const summary = selection?.primitive_kind === 'component_node' && /\bthis\b/.test(lower) && !rawInput.includes('->')
        ? 'Component removal is unavailable. Select a dependency or give exact component IDs in the form consumer -> provider.'
        : 'Select a single recorded dependency in the active view, or give exact component IDs in the form consumer -> provider.';
      return finish(unresolvedSubject(model, 'counterfactual', summary));
    }

    const { slice, result } = await store.runCounterfactual(
      activePaneId,
      [{ from: edge.from, to: edge.to, edgeKey: edge.key }],
      { openInComparePane: true },
    );

    const summary =
      `Evaluated strictly subtractive hypothetical severing of ${edge.from} -> ${edge.to} (${edge.edgeKind}) via ${result.evaluator}. ` +
      `Measured delta: Δβ₁ = ${result.delta_beta1}, ΔSCC = ${result.delta_scc_count}, ΔSDP = ${result.delta_sdp_count}. ` +
      `Affected modules: ${result.affected_modules.length} (${result.affected_modules.slice(0, 6).join(', ') || 'none'}). ` +
      `Opened Observed (left) vs Hypothetical Copy (right) for side-by-side comparison.`;

    return finish({
      ok: true,
      intent: 'counterfactual',
      title: `Hypothetical Sever: ${edge.from} -> ${edge.to}`,
      summary,
      recipe: slice.expression,
      actions_taken: [
        `Evaluated counterfactual via ${result.evaluator} (mutates_repository=false)`,
        `Created hypothetical slice ${slice.id}`,
        'Opened side-by-side Observed vs Hypothetical comparison pane',
      ],
      citations: [
        `edge:${edge.key}`,
        `component:${edge.from}`,
        `component:${edge.to}`,
        `rev:${model.headSha}`,
        `slice:${slice.id}`,
      ],
      epistemic_note:
        'HYPOTHETICAL · DOES NOT MUTATE REPO. Evaluates static structural graph delta only; implies no runtime causality or Decapod approval.',
      data: { sliceId: slice.id, revision: model.headSha, counterfactual: result },
    });
  }




  if (/\b(reintegrate|reset|full architecture|return home|single pane|collapse view|overview)\b/.test(lower)) {
    store.reintegrate('mesh');
    return finish({
      ok: true,
      intent: 'reintegrate',
      title: 'Reintegrated to Full Architecture',
      summary: `Collapsed multi-view back to a single 3D Sculpted Mesh pane showing all ${model.components.length} components and ${model.edges.length} edges of ${model.repository} @ ${model.headShort}. Saved slices remain intact in the Slice Shelf.`,
      recipe: `reintegrate(repo(${model.repoKey}))`,
      actions_taken: ['Collapsed to single primary pane (pane_1)', 'Bound slice_repo (Full Architecture) at HEAD', 'Activated Sculpted Mesh representation'],
      citations: [`repo:${model.repository}`, `rev:${model.headShort}`, 'slice:slice_repo'],
      epistemic_note: 'Observational view reset only; no saved slices or repository artifacts were modified.',
    });
  }




  const hasExplicitSetOp = /\b(intersect|intersection|union|subtract|minus|without|combine|difference)\b|[∩∪\\]/.test(lower);
  const mentionsGov = /\b(governance|governed|gov|custody|bound)\b/.test(lower);
  const mentionsScc = /\b(scc|cycle|cycles|circular)\b/.test(lower);
  const mentionsSdp = /\b(sdp|instability|violation|fragile)\b/.test(lower);
  const implicitCombine = mentionsGov && (mentionsScc || mentionsSdp);

  if (hasExplicitSetOp || implicitCombine) {
    let op = 'intersect';
    if (/\b(union|combine|plus|merge)\b|∪/.test(lower)) op = 'union';
    else if (/\b(subtract|minus|without|except|difference)\b|\\/.test(lower)) op = 'subtract';

    const operands = [];

    const splitRe = /\b(?:intersect(?:ed)?(?:\s+with)?|union(?:\s+with)?|subtract(?:ing)?|minus|without|except|and|with)\b|[∩∪\\]/i;
    const parts = rawInput.split(splitRe).map((s) => s.trim()).filter(Boolean);
    for (const part of parts) {
      const resolved = resolveAlgebraOperand(model, store, part);
      if (resolved && !operands.some((o) => o.id === resolved.id)) {
        operands.push(resolved);
      }
    }


    if (operands.length < 2 && mentionsGov) {
      const s = SliceEngine.createGovernanceSlice(model);
      if (!operands.some((o) => o.id === s.id)) operands.push(s);
    }
    if (operands.length < 2 && mentionsScc) {
      const s = SliceEngine.createSccSlice(model);
      if (!operands.some((o) => o.id === s.id)) operands.push(s);
    }
    if (operands.length < 2 && mentionsSdp) {
      const s = SliceEngine.createSdpSlice(model);
      if (!operands.some((o) => o.id === s.id)) operands.push(s);
    }
    if (operands.length === 1) {
      const active = store.getActiveSlice() || SliceEngine.createRepositorySlice(model);
      if (active.id !== operands[0].id) operands.unshift(active);
      else operands.push(SliceEngine.createSccSlice(model));
    }

    if (operands.length >= 2) {
      const [sliceA, sliceB] = operands;
      const composed = SliceEngine.composeSlices(model, op, sliceA, sliceB);
      store.addSlice(composed, { openInActivePane: true });

      const emptyNote =
        composed.componentIds.length === 0
          ? ` The resulting set is mathematically empty (0 components): ${sliceA.name} (${sliceA.componentIds.length} comps) and ${sliceB.name} (${sliceB.componentIds.length} comps) share no members under "${op}".`
          : ` Yielded ${composed.componentIds.length} components and ${composed.edgeKeys.length} internal edges (SCCs=${composed.sccCount}, SDP=${composed.sdpCount}, governed=${composed.governedCount}).`;

      return finish({
        ok: true,
        intent: 'slice_algebra',
        title: `Slice Algebra: ${composed.name}`,
        summary: `Executed ${op} over ${sliceA.name} (${sliceA.componentIds.length}) and ${sliceB.name} (${sliceB.componentIds.length}).${emptyNote}`,
        recipe: composed.expression,
        actions_taken: [
          `Evaluated ${composed.expression}`,
          `Registered composed slice ${composed.id} (${composed.componentIds.length} components)`,
          `Opened slice in ${activePaneId}`,
        ],
        citations: [
          `slice:${composed.id}`,
          `rev:${model.headShort}`,
          ...composed.componentIds.slice(0, 6).map((c) => `component:${c}`),
        ],
        epistemic_note:
          'Exact deterministic set algebra over observed HEAD repository components. Empty results are reported honestly without synthetic padding.',
        data: { sliceId: composed.id, op, count: composed.componentIds.length },
      });
    }
  }




  if (/\b(genesis|history|evolve|evolution|epoch|timeline|spacetime|river|born)\b|\be0?\d{1,2}\b/i.test(lower)) {
    const epoch = detectTargetEpoch(model, rawInput);
    if (!epoch) {
      return finish({
        ok: false,
        intent: 'history_epoch',
        title: 'No Historical Epochs Indexed',
        summary: `No chronological epochs are indexed for ${model.repository}.`,
        recipe: `epoch(repo(${model.repoKey}), none)`,
        actions_taken: [],
        citations: [`repo:${model.repository}`],
        epistemic_note: 'Epoch index is empty for this repository.',
      });
    }

    const detail = await store.setPaneEpoch('pane_1', epoch.epoch_id);
    const compareWithHead = /\b(compare|vs|versus|against|head)\b/.test(lower);
    const actions = [`Resolved ${epoch.label} via host-adapter epoch resolution`];

    if (compareWithHead && !/\bspacetime\b/.test(lower)) {
      store.setPaneRepresentation('pane_1', 'mesh');
      store.splitCompare({ sliceId: 'slice_repo', representation: 'mesh', epochId: null });
      actions.push(`Set pane_1 to Sculpted Mesh @ ${epoch.label}`, 'Opened pane_2 as Sculpted Mesh @ HEAD for direct comparison');
    } else {
      store.setPaneRepresentation('pane_1', 'mesh');
      store.splitCompare({ sliceId: 'slice_repo', representation: 'spacetime', epochId: epoch.epoch_id });
      actions.push(`Set pane_1 to Sculpted Mesh @ ${epoch.label}`, `Opened pane_2 as Spacetime River @ ${epoch.label}`);
    }


    let deltaSlice = null;
    if (/\b(isolate|slice|born|transformed)\b/.test(lower)) {
      deltaSlice = SliceEngine.createEpochTransformedSlice(model, detail);
      store.addSlice(deltaSlice, { openInActivePane: false });
      actions.push(`Added slice ${deltaSlice.name} (${deltaSlice.componentIds.length} components) to Slice Shelf`);
    }

    const arch = detail?.architecture_transformation;
    const sum = arch?.summary || {};
    const summary =
      `Resolved ${detail.label} (${detail.from_short}..${detail.to_short}, ${detail.total_commits_in_epoch} indexed commits). ` +
      `Exact git ls-tree snapshot at ${arch?.revision_short || detail.to_short}: ` +
      `absent=${sum.absent_at_epoch ?? 0}, born=${sum.born_in_epoch ?? 0}, transformed=${sum.transformed_in_epoch ?? 0}, unchanged=${sum.preexisting_unchanged ?? 0} of ${sum.total_head_components ?? model.components.length} HEAD components. ` +
      `Traversal: first_parent=${arch?.first_parent_commits_in_epoch ?? detail.total_commits_in_epoch} vs full_dag=${arch?.full_dag_commits_in_epoch ?? detail.total_commits_in_epoch} (${arch?.coverage_mode || 'first_parent_mainline'}). ` +
      `Unmapped/removed historical files outside HEAD component paths: ${arch?.removed_or_unmapped_files_count ?? 0}.`;

    return finish({
      ok: true,
      intent: 'history_epoch',
      title: `Historical Transformation: ${detail.label}`,
      summary,
      recipe: `compare_epoch(repo(${model.repoKey}), ${epoch.label.split(' ')[0]}, ${compareWithHead ? 'HEAD' : 'spacetime'})`,
      actions_taken: actions,
      citations: [
        `epoch:${epoch.epoch_id}`,
        `commit:${detail.from_short}`,
        `commit:${detail.to_short}`,
        model.anchor?.anchor_short_sha ? `anchor:${model.anchor.anchor_short_sha}` : null,
      ].filter(Boolean),
      epistemic_note:
        arch?.epistemic_disclosure ||
        detail.coverage_disclosure ||
        'Exact git ls-tree architectural snapshot; unlinked commits remain unattributed.',
      data: { epochId: epoch.epoch_id, epochDetail: detail, sliceId: deltaSlice?.id || null },
    });
  }




  if (/\b(scc|cycle|cycles|circular|loop|feedback|mutual)\b/.test(lower)) {
    const sccSlice = SliceEngine.createSccSlice(model);
    if (sccSlice.componentIds.length === 0) {
      store.setPaneRepresentation('pane_1', 'mesh');
      store.splitCompare({ sliceId: 'slice_repo', representation: 'matrix' });
      return finish({
        ok: true,
        intent: 'scc_cycles',
        title: 'Zero Tarjan SCC Cycles Observed',
        summary: `${model.repository} @ ${model.headShort} has 0 non-trivial Tarjan Strongly Connected Components across its ${model.components.length} components. Opened coordinated 3D Mesh + Planar Dependency Matrix on Full Architecture showing clean acyclic lower-triangular flow.`,
        recipe: `scc_closure() -> ∅ | compare(repo(${model.repoKey}), mesh, matrix)`,
        actions_taken: [
          'Verified 0 Tarjan SCC cycles on code_graph',
          'Opened coordinated Sculpted Mesh + Dependency Matrix on Full Architecture',
        ],
        citations: [`repo:${model.repository}`, `rev:${model.headShort}`],
        epistemic_note: 'Static import/contract graph is acyclic at HEAD; does not rule out runtime callbacks.',
      });
    }

    store.addSlice(sccSlice, { openInActivePane: true, representation: 'mesh' });
    store.splitCompare({ sliceId: sccSlice.id, representation: 'matrix' });
    const cycleDesc = model.sccs.map((s, i) => `SCC ${i + 1} (${s.size}): [${s.members.join(', ')}]`).join(' | ');

    return finish({
      ok: true,
      intent: 'scc_cycles',
      title: `Isolated ${model.sccs.length} Tarjan SCC Cycle${model.sccs.length > 1 ? 's' : ''}`,
      summary: `Created ${sccSlice.name} containing ${sccSlice.componentIds.length} cyclic components and ${sccSlice.edgeKeys.length} internal edges across ${model.sccs.length} Tarjan SCCs: ${cycleDesc}. Opened coordinated 3D Sculpted Mesh (left) + Tarjan-ordered Dependency Matrix (right) where feedback edges pop cleanly above the diagonal.`,
      recipe: 'scc_closure() -> compare(mesh, matrix)',
      actions_taken: [
        `Created slice ${sccSlice.id} (${sccSlice.componentIds.length} components)`,
        'Opened Sculpted Mesh in pane_1',
        'Opened Tarjan-ordered Dependency Matrix in pane_2',
      ],
      citations: [
        `slice:${sccSlice.id}`,
        `rev:${model.headShort}`,
        ...sccSlice.componentIds.slice(0, 8).map((c) => `component:${c}`),
      ],
      epistemic_note:
        'Exact Tarjan SCC decomposition over static code_graph. Use a counterfactual severing directive to test breaking any cycle edge read-only.',
      data: { sliceId: sccSlice.id, sccCount: model.sccs.length },
    });
  }




  if (/\b(proof|verify|verification|anneal|anomaly|governance|custody|gap|four reality|binding|unproven)\b/.test(lower)) {
    const actions = [];
    let sliceId = store.getActivePane()?.sliceId || 'slice_repo';
    if (/\b(isolate|slice|scope)\b/.test(lower)) {
      const govSlice = SliceEngine.createGovernanceSlice(model);
      store.addSlice(govSlice, { openInActivePane: true, representation: 'governance' });
      sliceId = govSlice.id;
      actions.push(`Created Governance-Bound Scope slice (${govSlice.componentIds.length} components)`);
    } else {
      store.setPaneRepresentation(activePaneId, 'governance');
    }
    actions.push(`Activated Custody & Proof representation in ${activePaneId}`);

    const fr = model.fourReality;
    const vs = model.verificationStatus;
    const summary =
      `Four-Reality posture for ${model.repository} @ ${model.headShort}: ` +
      `verified_current=${fr.verified_current.count}, proven_stale=${fr.proven_stale.count}, ` +
      `observed_unproven=${fr.observed_unproven.count}, intended_unobserved=${fr.intended_unobserved.count} ` +
      `(${model.overlay.bindings.length} co-located governance bindings). ` +
      `Verification channels: ` +
      `Validation=${vs.validation?.status || 'observed'} | ` +
      `Formal Anneal=${vs.formal_anneal?.status || 'provider_not_configured'} | ` +
      `Anomaly Tear=${vs.bounded_anomaly_tear?.status || 'provider_not_configured'}.`;

    return finish({
      ok: true,
      intent: 'governance_proof',
      title: 'Custody & Verification Status',
      summary,
      recipe: `inspect_custody(slice=${sliceId}, channels=[validation, formal_anneal, bounded_anomaly_tear])`,
      actions_taken: actions,
      citations: [
        `repo:${model.repository}`,
        `rev:${model.headShort}`,
        'channel:validation',
        'channel:formal_anneal',
        'channel:bounded_anomaly_tear',
      ],
      epistemic_note:
        'Validation, Formal Anneal, and Anomaly Tear are separate verification channels. Missing receipts are never shown as verified.',
      data: { fourReality: fr, verificationStatus: vs },
    });
  }




  if (/\b(field|scalar|betweenness|instability|churn|centrality|sdp|contour|gradient|hotspot)\b/.test(lower)) {
    let fieldId = 'betweenness_cb';
    if (/\b(instability|sdp)\b/.test(lower)) fieldId = 'sdp_instability';
    else if (/\b(churn|hotspot|activity)\b/.test(lower)) fieldId = 'observed_churn';
    else if (/\b(proof|reality)\b/.test(lower)) fieldId = 'four_reality';

    const actions = [];
    if (/\bsdp\b/.test(lower) && /\b(isolate|slice|frontier|violation)\b/.test(lower)) {
      const sdpSlice = SliceEngine.createSdpSlice(model);
      store.addSlice(sdpSlice, { openInActivePane: true, representation: 'field' });
      actions.push(`Created SDP Instability Frontier slice (${sdpSlice.componentIds.length} components, ${sdpSlice.sdpCount} violations)`);
    } else {
      store.setPaneRepresentation(activePaneId, 'field');
    }
    store.setPaneField(activePaneId, fieldId);
    actions.push(`Set Scalar Field metric to ${fieldId} in ${activePaneId}`);

    const fieldMeta = SCALAR_FIELD_BY_ID[fieldId];
    const ranked = [...model.components]
      .filter((c) => (fieldId === 'sdp_instability' ? c.instability !== null : true))
      .sort((a, b) => {
        if (fieldId === 'betweenness_cb') return b.cb_dir - a.cb_dir;
        if (fieldId === 'sdp_instability') return (b.instability ?? -1) - (a.instability ?? -1);
        if (fieldId === 'observed_churn') return b.churnCount - a.churnCount;
        return b.totalDegree - a.totalDegree;
      })
      .slice(0, 4);

    const fmtVal = (c) => {
      if (fieldId === 'betweenness_cb') return c.cb_dir.toFixed(4);
      if (fieldId === 'sdp_instability') return c.instability === null ? 'n/a' : c.instability.toFixed(2);
      if (fieldId === 'observed_churn') return `${c.churnCount} units`;
      return c.fourRealityPosture;
    };

    const topSummary = ranked.map((c) => `${c.shortId} (${fmtVal(c)})`).join(', ');
    return finish({
      ok: true,
      intent: 'scalar_field',
      title: `Scalar Field: ${fieldMeta?.title || fieldId}`,
      summary: `Opened continuous Scalar Field iso-contour view on ${fieldMeta?.title || fieldId}. Top measured loci: ${topSummary}.`,
      recipe: `scalar_field(slice=${store.getActiveSlice()?.id || 'slice_repo'}, metric=${fieldId})`,
      actions_taken: actions,
      citations: [`rev:${model.headShort}`, ...ranked.map((c) => `component:${c.shortId}`)],
      epistemic_note:
        `${fieldMeta?.derivation || ''} Limits: ${fieldMeta?.limits || 'Continuous interpolated field is a computed representation over discrete modules.'}`,
      data: { fieldId, topComponents: ranked.map((c) => c.shortId) },
    });
  }




  if (/\b(source|symbol|symbols|code|diff|file|inspect code|open file)\b/.test(lower)) {
    const mentioned = findMentionedComponents(model, rawInput);
    const activeSlice = store.getActiveSlice();
    let targetComp = mentioned[0]?.comp || null;
    if (!targetComp && store.selectedRecord?.metadata?.shortId) {
      targetComp = model.compById.get(store.selectedRecord.metadata.shortId) || null;
    }
    if (!targetComp && activeSlice?.componentIds.length > 0) {
      targetComp = model.compById.get(activeSlice.componentIds[0]) || null;
    }
    if (!targetComp) targetComp = model.components[0] || null;

    const actions = [];
    if (/\b(compare|beside|split|side)\b/.test(lower)) {
      store.splitCompare({ sliceId: activeSlice?.id || 'slice_repo', representation: 'source' });
      actions.push('Opened Source & Symbols chamber in split comparison pane (pane_2)');
    } else {
      store.setPaneRepresentation(activePaneId, 'source');
      actions.push(`Switched ${activePaneId} to Source & Symbols chamber`);
    }

    let leadFile = null;
    let symCount = 0;
    if (targetComp) {
      store.selectSubject('component_node', targetComp.shortId, activePaneId);
      leadFile = targetComp.files[0] || null;
      if (leadFile) {
        try {
          const [syms] = await Promise.all([
            store.fetchSymbols(leadFile),
            store.fetchSource(leadFile, '', 1),
          ]);
          symCount = Array.isArray(syms?.symbols) ? syms.symbols.length : 0;
          actions.push(`Fetched live symbols (${symCount}) and source for ${leadFile}`);
        } catch {}
      }
    }

    return finish({
      ok: true,
      intent: 'source_symbols',
      title: targetComp ? `Source & Symbols: ${targetComp.shortId}` : 'Source & Symbols Chamber',
      summary: targetComp
        ? `Bound ${targetComp.shortId} (${targetComp.fileCount} files, ${(targetComp.sourceBytes / 1024).toFixed(1)} KB) in Source & Symbols chamber.${leadFile ? ` Preloaded ${leadFile} (${symCount} extracted declarations).` : ''}`
        : 'Opened Source & Symbols chamber. Select any file or commit to inspect live source or diff.',
      recipe: `inspect_source(${targetComp?.shortId || 'repo'})`,
      actions_taken: actions,
      citations: [
        targetComp ? `component:${targetComp.shortId}` : null,
        leadFile ? `file:${leadFile}` : null,
        `rev:${model.headShort}`,
      ].filter(Boolean),
      epistemic_note: 'Direct read-only git show projection at HEAD; symbols are statically extracted without modifying repository files.',
      data: { componentId: targetComp?.shortId || null, filePath: leadFile },
    });
  }




  const mentionedComps = findMentionedComponents(model, rawInput);
  const mentionedComm = findMentionedCommunity(model, rawInput);
  const wantsExplainNamed =
    mentionedComps.length > 0 &&
    /^(?:explain|describe|summarize|tell\s+me\s+about|what\s+(?:is|does))\b/.test(lower) &&
    !/\b(isolate|neighborhood|neighbourhood|focus|slice|hop|zoom|compare|matrix)\b/.test(lower);

  if (wantsExplainNamed) {
    const targetComp = mentionedComps[0].comp;
    store.selectSubject('component_node', targetComp.shortId, activePaneId);
    const inList = (targetComp.inNeighbors || []).slice(0, 6);
    const outList = (targetComp.outNeighbors || []).slice(0, 6);
    const instText = targetComp.instability === null || targetComp.instability === undefined
      ? 'n/a'
      : targetComp.instability.toFixed(2);
    const cycleNote = targetComp.inScc
      ? `Participates in a mutual dependency cycle with ${targetComp.sccMembers.filter((m) => m !== targetComp.shortId).join(', ') || 'itself'}.`
      : 'Acyclic (no circular dependencies).';
    const callersNote = inList.length > 0 ? `Called by ${inList.join(', ')}.` : 'No incoming callers in this scope.';
    const calleesNote = outList.length > 0 ? `Depends on ${outList.join(', ')}.` : 'No outgoing module dependencies.';
    const taskNote = targetComp.linkedTasks?.length ? ` Linked tasks: ${targetComp.linkedTasks.length}.` : '';
    return finish({
      ok: true,
      intent: 'explain_component',
      title: targetComp.shortId,
      summary: `${targetComp.shortId} (${targetComp.layer || 'module'}, ${targetComp.fileCount || 1} file${(targetComp.fileCount || 1) === 1 ? '' : 's'}) has ${targetComp.ca ?? targetComp.inDegree ?? 0} incoming and ${targetComp.ce ?? targetComp.outDegree ?? 0} outgoing links (instability ${instText}). ${cycleNote} ${callersNote} ${calleesNote}${taskNote}`,
      actions_taken: [`Focused ${targetComp.shortId} in Inspector without altering your active view`],
      citations: [
        `component:${targetComp.shortId}`,
        ...inList.slice(0, 2).map((id) => `component:${id}`),
        ...outList.slice(0, 2).map((id) => `component:${id}`),
        `rev:${model.headShort}`,
      ],
      epistemic_note: 'Derived directly from the committed static code graph at the active revision.',
      data: { componentId: targetComp.shortId },
    });
  }

  const wantsIsolate =
    /\b(isolate|neighborhood|neighbourhood|callers|dependents|dependencies|callees|around|hop|radius|focus|formation|community|zoom)\b/.test(lower) ||
    mentionedComps.length > 0 ||
    Boolean(mentionedComm);

  if (wantsIsolate) {

    if (mentionedComm && (/\b(formation|community|cluster|domain)\b/.test(lower) || mentionedComps.length === 0)) {
      const commSlice = SliceEngine.createCommunitySlice(model, mentionedComm.id);
      const wantCompare = /\b(compare|matrix|split)\b/.test(lower);
      store.addSlice(commSlice, { openInActivePane: true, representation: 'mesh' });
      const actions = [`Isolated formation "${mentionedComm.label}" (${commSlice.componentIds.length} components)`];
      if (wantCompare) {
        store.splitCompare({ sliceId: commSlice.id, representation: 'matrix' });
        actions.push('Opened coordinated Dependency Matrix in pane_2');
      }
      return finish({
        ok: true,
        intent: 'isolate_community',
        title: `Isolated Formation: ${mentionedComm.label}`,
        summary: `Isolated ${mentionedComm.label} (${commSlice.componentIds.length} components, ${commSlice.fileCount} files, ${commSlice.edgeKeys.length} internal edges, SCCs=${commSlice.sccCount}, SDP=${commSlice.sdpCount}).`,
        recipe: commSlice.expression,
        actions_taken: actions,
        citations: [`formation:${mentionedComm.id}`, `slice:${commSlice.id}`, `rev:${model.headShort}`],
        epistemic_note: 'Slice recomputes a local Procrustes-aligned spectral/DAG layout with zero overlap.',
        data: { sliceId: commSlice.id, communityId: mentionedComm.id },
      });
    }

    const seedComp =
      mentionedComps[0]?.comp ||
      (store.selectedRecord?.metadata?.shortId ? model.compById.get(store.selectedRecord.metadata.shortId) : null) ||
      [...model.components].sort((a, b) => b.totalDegree - a.totalDegree)[0];

    if (seedComp) {
      const depthM = lower.match(/\b([123])\s*-?\s*hop\b/) || lower.match(/\bdepth\s*=?\s*([123])\b/);
      const depth = depthM ? Number(depthM[1]) : 1;
      let direction = 'both';
      if (/\b(callers|incoming|dependents|in-neighbors|afferent)\b/.test(lower)) direction = 'in';
      else if (/\b(callees|outgoing|dependencies|out-neighbors|efferent)\b/.test(lower)) direction = 'out';

      const nbSlice = SliceEngine.createNeighborhoodSlice(model, seedComp.shortId, depth, direction);
      const wantMatrix = /\b(matrix|compare|split)\b/.test(lower);
      const wantSource = /\b(source|symbols)\b/.test(lower);

      store.addSlice(nbSlice, { openInActivePane: true, representation: 'mesh' });
      store.selectSubject('component_node', seedComp.shortId, activePaneId);

      const actions = [`Created ${depth}-hop (${direction}) neighborhood slice around ${seedComp.shortId} (${nbSlice.componentIds.length} components)`];
      if (wantMatrix) {
        store.splitCompare({ sliceId: nbSlice.id, representation: 'matrix' });
        actions.push('Opened coordinated Dependency Matrix in pane_2');
      } else if (wantSource) {
        store.splitCompare({ sliceId: nbSlice.id, representation: 'source' });
        actions.push('Opened coordinated Source & Symbols chamber in pane_2');
      }

      return finish({
        ok: true,
        intent: 'isolate_neighborhood',
        title: `Isolated ${seedComp.shortId} (${depth}-hop${direction === 'both' ? '' : `, ${direction}`})`,
        summary: `Isolated ${depth}-hop ${direction} neighborhood around ${seedComp.shortId}: ${nbSlice.componentIds.length} components, ${nbSlice.edgeKeys.length} edges, ${nbSlice.fileCount} files (Ca=${seedComp.ca}, Ce=${seedComp.ce}, I=${seedComp.instability === null ? 'n/a' : seedComp.instability.toFixed(2)}, SCC=${seedComp.inScc ? 'yes' : 'no'}).`,
        recipe: nbSlice.expression,
        actions_taken: actions,
        citations: [
          `component:${seedComp.shortId}`,
          `slice:${nbSlice.id}`,
          `rev:${model.headShort}`,
        ],
        epistemic_note: 'Neighborhood computed strictly over recorded static mesh edges; slice layout is locally relaxed and Procrustes-aligned.',
        data: { sliceId: nbSlice.id, seedId: seedComp.shortId, depth, direction },
      });
    }
  }




  const activePane = store.getActivePane();
  const activeSlice = store.getActiveSlice();
  const activeEpoch = activePane?.epochId ? store.getEpochDetail(activePane.epochId) : null;
  const inspectionRecord = selected || null;
  const revision = history?.revision || (currentObservation(store, model) ? model.headSha : null);
  if (!revision || (store.selectedRecord && !inspectionRecord)) {
    return finish(unresolvedSubject({ ...model, headSha: revision }, 'contextual_explanation',
      'Select a subject in an observed view at the current revision.'));
  }
  const activeEpochId = activePane?.epochId;
  const submittedRepo = store.repoKey;
  const submittedAdapter = store.adapter;
  const generation = store._loadSequence;

  try {
    const data = await store.askAmnion({
        question: rawInput || 'Explain the active slice, selected primitive, and its evidence limits.',
        context: {
          prototype: 'darkmatter-workspace-v1',
          repository: model.repository,
          head_short: revision.slice(0, 8),
          revision,
          representation: activePane?.representation || 'mesh',
          slice: activeSlice
            ? {
                id: activeSlice.id,
                name: activeSlice.name,
                expression: activeSlice.expression,
                components: activeSlice.componentIds.length,
                edges: activeSlice.edgeKeys.length,
                is_hypothetical: activeSlice.is_hypothetical,
              }
            : null,
          activeEpoch: activeEpoch
            ? {
                label: activeEpoch.label,
                from_short: activeEpoch.from_short,
                to_short: activeEpoch.to_short,
                commit_count: activeEpoch.total_commits_in_epoch,
              }
            : null,
          inspectionRecord,
        },
    });

    if (store.model !== model || store.repoKey !== submittedRepo || store.adapter !== submittedAdapter ||
        store._loadSequence !== generation || store.getActivePane()?.epochId !== activeEpochId) {
      return { ok: false, intent: 'contextual_explanation', title: 'Inquiry superseded',
        summary: 'The observation changed. Ask again in the current view.', citations: [], actions_taken: [] };
    }
    if (typeof data?.answer === 'string' && data.answer.trim()) {
      return finish({
        ok: true,
        intent: 'contextual_explanation',
        title: inspectionRecord ? `Amnion Context: ${inspectionRecord.title}` : `Amnion Context: ${model.repository}`,
        summary: data.answer,
        recipe: `explain(slice=${activeSlice?.expression || 'repo'}, repr=${activePane?.representation || 'mesh'})`,
        actions_taken: [`Queried host Amnion context (${data.runtime_status || 'local_context_packet'})`],
        citations: Array.isArray(data.evidence_citations) && data.evidence_citations.length > 0
          ? data.evidence_citations
          : [`repo:${model.repository}`, `rev:${revision}`],
        epistemic_note:
          data.epistemic_note ||
          'Read-only contextual analysis grounded strictly in the bound inspection record; Darkmatter observes and explains, Decapod adjudicates.',
        data: { runtime_status: data.runtime_status },
      });
    }
  } catch {
    // Never display transport details or substitute telemetry for a missing explanation.
  }
  return finish(unresolvedSubject({ ...model, headSha: revision }, 'contextual_explanation',
    'No host answer is available. Select a component and ask “What depends on this?” to inspect recorded dependencies.'));
}

export const AMNION_CONTEXT_ENVELOPE_SCHEMA = 'darkmatter.amnion.investigation_envelope.v1';

export function classifyAmnionDirectiveBoundary({
  directive = '',
  hostRuntimeAvailable = false,
  providerAuthorized = false,
  requiresGovernedMutation = false,
} = {}) {
  const text = String(directive || '').trim();
  if (requiresGovernedMutation) {
    return Object.freeze({
      boundary: 'governed_mutation',
      admitted: false,
      status: 'requires_decapod_authority',
      epistemic_note: 'Darkmatter observes and proposes; canonical mutations require Decapod authority.',
    });
  }
  if (!hostRuntimeAvailable) {
    return Object.freeze({
      boundary: 'model_inference',
      admitted: false,
      status: 'runtime_unavailable',
      epistemic_note: 'Host Amnion runtime is unavailable; no simulated inference answer emitted.',
    });
  }
  if (!providerAuthorized) {
    return Object.freeze({
      boundary: 'model_inference',
      admitted: false,
      status: 'authorization_expired',
      epistemic_note: 'Provider authorization is missing or expired; explicit failure returned.',
    });
  }
  return Object.freeze({
    boundary: text.startsWith('/') ? 'local_deterministic_action' : 'model_inference',
    admitted: true,
    status: 'authorized',
    epistemic_note: 'Bounded to the exact repository, revision, slice, and evidence references in the envelope.',
  });
}

export function buildAmnionInvestigationEnvelope({
  repository = '',
  revisionSha = '',
  sliceExpression = '',
  paneRepresentation = 'mesh',
  evidenceRefs = [],
  providerId = 'none',
  runtimeStatus = 'unavailable',
} = {}) {
  const cleanRevision = typeof revisionSha === 'string' ? revisionSha.trim() : '';
  const normalizedEvidence = normalizeEvidenceReferences(evidenceRefs, { activeRevision: cleanRevision });
  return Object.freeze({
    schema: AMNION_CONTEXT_ENVELOPE_SCHEMA,
    repository: typeof repository === 'string' ? repository.trim() : '',
    revision_sha: cleanRevision,
    slice_expression: typeof sliceExpression === 'string' ? sliceExpression.trim() : '',
    pane_representation: typeof paneRepresentation === 'string' && paneRepresentation.trim() ? paneRepresentation.trim() : 'mesh',
    evidence_refs: normalizedEvidence.ref_ids,
    rejected_evidence_count: normalizedEvidence.rejected_count,
    provider_id: typeof providerId === 'string' && providerId.trim() ? providerId.trim() : 'none',
    runtime_status: typeof runtimeStatus === 'string' && runtimeStatus.trim() ? runtimeStatus.trim() : 'unavailable',
    governance_authority: 'read_only_observation',
  });
}





export const FLEET_INITIATIVE_DRAFT_SCHEMA = 'darkmatter.fleet_initiative_draft.v1';

export function buildEvidenceAnchoredTodoDraft(finding, store) {
  const f = finding && typeof finding === 'object' ? finding : {};
  const repoId = String(f.repo_id || store?.repoKey || store?.model?.repoKey || '').trim();
  const commitSha = String(f.commit_sha || store?.model?.headSha || '').trim();
  const kind = String(f.finding_kind || f.kind || 'governance_gap').trim();
  const title = String(f.title || `Investigate ${kind}`).trim().slice(0, 240);
  const scope = String(f.scope || f.component_id || repoId).trim();
  const ref = String(f.ref || f.evidence_ref || `${kind}:${f.id || 'finding'}`).trim();
  const tags = Array.isArray(f.tags) ? f.tags.map((t) => String(t || '').trim()).filter(Boolean) : [kind];
  const priority = ALLOWED_TODO_PRIORITIES.has(String(f.priority || '').toLowerCase())
    ? String(f.priority).toLowerCase()
    : 'medium';
  const remoteReadOnly = Boolean(store?.isRemoteReadOnly?.());
  const canAuthor = !remoteReadOnly && Boolean(store?.canAuthorDecapodTodos?.());
  return Object.freeze({
    finding_kind: kind,
    title,
    priority,
    scope,
    ref,
    tags: Object.freeze([...new Set(tags)]),
    repo_id: repoId,
    commit_sha: commitSha,
    zero_transcript: true,
    handoff_prompt: String(f.handoff_prompt || `Investigate ${title} (${ref}) in ${scope || repoId} at ${commitSha.slice(0, 12) || 'HEAD'} and establish fresh governance validation evidence.`),
    selection_context: Object.freeze({
      finding_kind: kind,
      finding_id: String(f.draft_id || f.id || ref),
      evidence_ref: ref,
      component_id: scope,
      accepted_rev: commitSha,
    }),
    can_queue_local: canAuthor,
    remote_read_only: remoteReadOnly,
  });
}

export function buildFleetInitiativeDraft(findings = [], store = null, title = '') {
  const list = Array.isArray(findings) ? findings.map((f) => buildEvidenceAnchoredTodoDraft(f, store)) : [];
  const targetRepos = [...new Set(list.map((d) => d.repo_id).filter(Boolean))].sort();
  const remoteReadOnly = Boolean(store?.isRemoteReadOnly?.());
  const canDispatch = !remoteReadOnly && Boolean(store?.canAuthorDecapodTodos?.());
  return Object.freeze({
    schema_version: FLEET_INITIATIVE_DRAFT_SCHEMA,
    title: String(title || 'Cross-Repo Governed Remediation Initiative').trim(),
    target_repos: Object.freeze(targetRepos),
    todo_drafts: Object.freeze(list),
    zero_transcript: true,
    can_dispatch_local: canDispatch,
    mutating_action_executed: false,
    selection_is_context_only: true,
    grants_readiness: false,
    overseer_read_only_notice: 'Strictly read-only disclosure for remote viewers and Overseers; local queueing routes exclusively via loopback Amnion.',
  });
}

export async function queueEvidenceFindingAsTask(store, finding) {
  const draft = buildEvidenceAnchoredTodoDraft(finding, store);
  if (draft.remote_read_only || !draft.can_queue_local) {
    return Object.freeze({
      ok: false,
      error: 'remote_read_only',
      draft,
      message: 'Remote or read-only preview surfaces cannot queue tasks; inspect in local Darkmatter to dispatch.',
    });
  }
  const res = await store.createDecapodTodo({
    title: draft.title,
    priority: draft.priority,
    scope: draft.scope,
    ref: draft.ref,
    tags: [...draft.tags],
    description: `${draft.handoff_prompt}\n\n[finding_kind=${draft.finding_kind} ref=${draft.ref}]`,
    selection_context: { ...draft.selection_context },
  });
  return Object.freeze({
    ok: Boolean(res && res.ok !== false && res.id),
    id: res?.id || '',
    draft,
    result: res,
  });
}





export const POSTMORTEM_HANDOFF_SCHEMA = 'decapod.postmortem.v1';

export function buildPostmortemTodoDrafts(bundle, store = null) {
  const b = bundle && typeof bundle === 'object' ? bundle : {};
  const rawDrafts = Array.isArray(b.amnion_todo_drafts) ? b.amnion_todo_drafts : [];
  return Object.freeze(rawDrafts.map((d) => buildEvidenceAnchoredTodoDraft({
    finding_kind: 'postmortem_followup',
    draft_id: d.draft_id,
    title: d.title,
    priority: d.priority || 'high',
    scope: d.scope || b.repo_id,
    ref: d.ref || `postmortem:${b.session_id || 'session'}:${d.draft_id || 'item'}`,
    repo_id: b.repo_id || d.anchor?.repo_id,
    commit_sha: d.anchor?.commit_sha || b.anchor?.commit_sha,
    handoff_prompt: d.handoff_prompt,
    tags: ['postmortem', String(b.severity || 'incident').toLowerCase()],
  }, store)));
}

export function buildScorecardRemediationDrafts(scorecard, store = null) {
  const sc = scorecard && typeof scorecard === 'object' ? scorecard : {};
  const repos = Array.isArray(sc.repos) ? sc.repos : [];
  const drafts = [];
  for (const r of repos) {
    for (const rem of Array.isArray(r.remediation_drafts) ? r.remediation_drafts : []) {
      drafts.push(buildEvidenceAnchoredTodoDraft({
        finding_kind: `scorecard_${rem.dimension_id || 'gap'}`,
        draft_id: rem.draft_id,
        title: rem.title,
        priority: rem.priority || 'medium',
        scope: rem.scope || r.repo_id,
        ref: rem.ref,
        repo_id: rem.repo_id || r.repo_id,
        commit_sha: rem.anchor?.commit_sha || r.anchor?.commit_sha,
        handoff_prompt: rem.handoff_prompt,
        tags: ['scorecard', String(rem.dimension_id || 'maturity')],
      }, store));
    }
  }
  return Object.freeze(drafts);
}





export const SANDBOX_REPORT_SCHEMA = 'decapod.simulation-report.v1';
export const FORMAL_PROOF_SCHEMA = 'decapod.formal-proof.v1';

export function buildSandboxRemediationDrafts(report, store = null) {
  const rep = report && typeof report === 'object' ? report : {};
  const raw = Array.isArray(rep.remediation_drafts) ? rep.remediation_drafts : [];
  return Object.freeze(raw.map((d) => buildEvidenceAnchoredTodoDraft({
    finding_kind: 'sandbox_counterfactual',
    draft_id: d.draft_id,
    title: d.title,
    priority: d.priority || 'high',
    scope: d.scope || rep.repo_id,
    ref: d.ref || `sandbox:${rep.simulation_id || 'sim'}`,
    repo_id: rep.repo_id || d.anchor?.repo_id,
    commit_sha: d.anchor?.commit_sha || rep.anchor?.commit_sha,
    handoff_prompt: d.handoff_prompt,
    tags: ['sandbox', 'counterfactual'],
  }, store)));
}

export function buildFormalCounterexampleTodoDrafts(strata, store = null) {
  const st = strata && typeof strata === 'object' ? strata : {};
  const obs = Array.isArray(st.obligations) ? st.obligations : [];
  const drafts = [];
  for (const ob of obs) {
    if (ob?.effective_verdict !== 'CounterexampleFound') continue;
    drafts.push(buildEvidenceAnchoredTodoDraft({
      finding_kind: 'formal_counterexample',
      draft_id: `formal_${ob.obligation_id || 'ce'}`,
      title: `[${ob.prover || 'Formal'}] Fix counterexample: ${ob.title || ob.obligation_id}`,
      priority: 'critical',
      scope: ob.component_id || st.repo_id,
      ref: `formal:${ob.obligation_id}:${ob.counterexample?.path || ob.spec_path || ''}`,
      repo_id: st.repo_id || ob.anchor?.repo_id,
      commit_sha: ob.anchor?.commit_sha || st.anchor?.commit_sha,
      handoff_prompt: ob.amnion_remediation_prompt || `Resolve formal counterexample ${ob.obligation_id}.`,
      tags: ['formal', String(ob.prover || 'proof').toLowerCase()],
    }, store));
  }
  return Object.freeze(drafts);
}
