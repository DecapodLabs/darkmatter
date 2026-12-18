import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { digest, mobile, target } from './estate.mjs';

export function hostScripts(directory, commit) {
  assert.match(commit, /^[0-9a-f]{40}$/, 'HOST_SHA must name a full local commit');
  const files = ['darkmatter-cloud-parity.js', 'darkmatter-superstructure-adapter.js'];
  return new Map(files.map(name => ['/' + name, execFileSync('git',
    ['-C', directory, 'show', commit + ':portal/app/admin/' + name], { maxBuffer: 4 << 20 })]));
}

export function desktop(read, head) {


  let saved;
  const endpoint = '/api/investigations/v1';
  return {
    id: 'local_desktop_http',
    setup: `import { createLocalHttpAdapter } from '/morphogenesis/local_http_adapter.js';
      const adapter = createLocalHttpAdapter();`,
    respond(url, body) {
      if (url.pathname === endpoint) {
        if (!body) return { investigations:saved ? [saved] : [] };
        if (body.repository !== mobile || body.rev !== head.sha || body.workspace_tree !== head.tree_sha) return null;
        saved = { investigation_id:'local-1', repository:mobile, rev:head.sha, tree_sha:head.tree_sha,
          workspace:body.workspace, title:body.title, updated_at:head.date };
        return { investigation:saved };
      }
      if (url.pathname === endpoint + '/local-1/reopen') {
        if (!saved || body?.mode !== 'pinned') return null;
        return { reproduced:true, investigation:saved, verified_rev:head.sha, verified_tree_sha:head.tree_sha };
      }
      return read(url);
    },
  };
}



export function cloud(fixture, read, sourceEnabled) {
  const endpoint = (name, query = '') => read(new URL('https://fixture.invalid/' + name + '?repo=' + mobile + query));
  const repositories = endpoint('repositories').repositories.map(row => ({ ...row, id:row.repo_key, name:row.repo_key }));
  const records = Object.values(fixture.manifest.records);
  const scope = { project_id: mobile, organization_id: 'lantern-audio' };
  const source = { ...scope, repo_id: mobile, watermark: 'observed-1' };
  const decisions = records.map(r => endpoint('trajectory', '&subject=task::' + r.task).decision_trail[0]);
  const proofs = records.map((r, i) => ({
    task_id: r.task, task_revision: 1, attestation_id: decisions[i].attestation_id,
    state: 'independently_verified', candidate_commit: r.sha, candidate_tree: r.tree_sha,
    attempt_id: decisions[i].attempt_id, fencing_generation: 1, producer_principal: r.agent,
    capture_event_id: 'E' + i, input_scope:'set', input_digest: 'sha256:' + digest(r.checks.join(',')), outcome:'passed',
  }));
  const snapshot = {
    source,
    tasks: records.map(r => ({ id:r.task, title:'Timing', scope:target, status:'done' })),
    events: proofs.map((p, i) => ({ subject_id:p.task_id, subject_kind:'proof_capture', stream:'proof',
      event_type:'proof.capture.v1', event_id:p.capture_event_id, candidate_commit:p.candidate_commit,
      attempt_id:p.attempt_id, attestation_id:p.attestation_id, seq:i + 1 })),
    proofs,
    decision_evidence: { schema_version:'decapod.decision_lineage.v1', complete:true, records:decisions },
  };
  const history = endpoint('history').commits.toReversed();
  const inventory = history.map(r => ({ commit_sha:r.sha, tree_sha:r.tree_sha,
    predecessor_sha:r.parent_sha || null, published_at:r.date }));
  const revisions = history.map(r => ({ sha:r.sha, short_sha:r.sha.slice(0,8), timestamp:r.date,
    subject:r.title, tree_sha:r.tree_sha, touched_components:r.title === 'Update credits' ? [] : ['audio'],
    files_changed:1, insertions:1 }));

  function respond(url, body) {
    if (url.pathname === '/git-proxy') {
      const uri = url.searchParams.get('url');
      const sha = uri.split('/').at(-1);
      if (!uri.endsWith('/repos/' + mobile + '/commits/' + sha)) return null;
      const record = records.find(r => r.sha === sha);
      if (!record?.parent) return null;
      const diff = endpoint('diff', '&sha=' + sha).diff;
      return { sha, url:uri, parents:[{ sha:record.parent }], commit:{ tree:{ sha:record.tree_sha } },
        files:[{ filename:target, status:'modified', patch:diff.slice(diff.indexOf('@@ ')) }] };
    }
    if (body?.project_id !== mobile) return { status:'not_published', overview:null };
    if (url.pathname === '/mock/repo-snapshot') return structuredClone(snapshot);
    if (url.pathname !== '/mock/repo-structural-projection') return null;
    const revision = body.commit_sha ? inventory.find(r => r.commit_sha === body.commit_sha) : inventory.at(-1);
    if (!revision) return { status:'not_published', overview:null };
    const data = endpoint('mesh', '&rev=' + revision.commit_sha);
    const overview = { repository:mobile, revisions, commit_sha:revision.commit_sha, tree_sha:revision.tree_sha,
      components:data.components.map(({ id, file_count }) => ({ id, file_count })),
      edges:data.edges.map(({ from, to, edge_kind }) => ({ from, to, kind:edge_kind })) };
    const base = { ...scope, status:'ok', ...revision, completeness:{ status:'complete', partial_coverage:false } };
    if (body.action === 'unit') return { ...base, unit_key:body.unit_key, unit_kind:body.unit_kind, payload:overview };
    return { ...base, overview, available_revisions:inventory };
  }
  return {
    id: 'cloud_source_free', respond,
    setup: `import '/darkmatter-cloud-parity.js';
      import { createCloudSourceFreeAdapter } from '/darkmatter-superstructure-adapter.js';
      const adapter = createCloudSourceFreeAdapter({
        getAuthContext: () => ({ authenticated:true, organizationId:'lantern-audio', sessionEpoch:1,
          repositories:${JSON.stringify(repositories)} }),
        enableBrowserGitHubSource:${sourceEnabled},
        githubFetch: (url, init) => fetch('/git-proxy?url=' + encodeURIComponent(url), init),
        edgePost: (route, body) => fetch('/mock/' + route, { method:'POST', body:JSON.stringify(body) }).then(r => r.json()),
      });`,
  };
}



export function inject(response, fault, task) {
  const rows = response?.decision_trail || response?.decision_evidence?.records;
  const row = rows?.find(r => r.task_id === task);
  if (!row) return false;
  switch (fault) {
    case 'absent': rows.splice(rows.indexOf(row), 1); break;
    case 'overseer': row.eligibility.role = 'overseer'; break;
    case 'issuer': row.issuer_id = 'wrong-issuer'; break;
    case 'revoked': row.revoked_at = row.executed_at; break;
    case 'stale': (response.source || response).watermark = 'old-observation'; break;
    default: return false;
  }
  return true;
}
