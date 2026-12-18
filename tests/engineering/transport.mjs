import { join } from 'node:path';
import { decoy, digest, git, mobile, target } from './estate.mjs';

export function transport({ root, manifest }) {
  const { repositories, revisions, records } = manifest;
  const repo = join(root, mobile);
  const commits = git(repo, '', 'log', '--format=%H|%T|%P|%s|%cI').split('\n').map(row => {
    const [sha, tree_sha, parent_sha, title, date] = row.split('|');
    return { sha, tree_sha, parent_sha, title, date };
  });

  const snapshots = new Map(commits.map(revision => {
    const files = git(repo, '', 'ls-tree', '-r', '--name-only', revision.sha).split('\n').filter(p => p.endsWith('.mjs'));
    const components = [];
    const edges = [];
    for (const file of files) {
      const id = file.split('/')[0];
      const canonical = mobile + '::' + id;
      const source = git(repo, '', 'show', revision.sha + ':' + file);
      const source_bytes = Number(git(repo, '', 'cat-file', '-s', revision.sha + ':' + file));
      components.push({ id, name:id, canonical_id:canonical, path:id, language:'javascript', files:[file],
        file_count:1, layer:'domain', source_bytes });
      for (const [, path] of source.matchAll(/from '([^']+)'/g)) {
        const to = path.split('/').at(-2);
        edges.push({ from:id, to, edge_id:id + ':' + to, from_canonical_id:canonical,
          to_canonical_id:mobile + '::' + to, edge_kind:'import', basis:'explicit_fk', weight:1, evidence_refs:[file] });
      }
    }
    return [revision.sha, { repository:mobile, revision, components, edges,
      coverage:{ edge_status:edges.length ? 'recorded' : 'none_recorded' } }];
  }));
  const contributions = commits.map(c => ({
    epistemic_class: 'unlinked_observed', id: c.sha, title: c.title, task_id: Object.values(records).find(r => r.sha === c.sha)?.task, source_rev: c.sha, source_short: c.sha.slice(0, 8),
    component_ids: c.title === 'Update credits' ? [] : ['audio'], author: 'Fin Edge',
    source_clock: c.date, additions: 1, deletions: c.parent_sha ? 1 : 0,
  }));

  const groups = [];
  for (const commit of commits.toReversed()) {
    if (groups.at(-1)?.at(-1).title === 'Update credits') groups.at(-1).push(commit);
    else groups.push([commit]);
  }
  const epochs = groups.map(group => {
    const first = group[0];
    const last = group.at(-1);
    const graph = snapshots.get(last.sha);
    return { epoch_id:'epoch_' + last.sha, label:last.sha.slice(0,8), to_sha:last.sha, from_sha:first.sha,
      commit_count:group.length, to_short:last.sha.slice(0,8), from_short:first.sha.slice(0,8),
      first_time:first.date, last_time:last.date, date_start:first.date, date_end:last.date,
      contributions:contributions.filter(r => group.some(c => c.sha === r.source_rev)),
      architecture_transformation:{ revision_sha:last.sha, component_states:Object.fromEntries(
        graph.components.map(c => [c.id, { canonical_id:c.canonical_id, files_at_epoch:c.file_count,
          bytes_at_epoch:c.source_bytes }])) } };
  });
  const entities = Object.values(records).map(record => ({
    canonical_id: 'task::' + record.task, entity_kind: 'task', id: record.task, title: record.instruction,
    candidate_binding: { candidate_sha: record.sha, tree_sha: record.tree_sha, matches_head_sha: record.sha === revisions.C.sha },
  }));
  if (manifest.profile === 'large') {
    while (entities.length < 1200) entities.push({ canonical_id: 'task::catalog-' + entities.length,
      entity_kind: 'task', id: 'catalog-' + entities.length, title: 'Refresh catalog ' + entities.length });
  }
  const events = Array.from({ length: manifest.profile === 'large' ? 25000 : 32 }, (_, i) =>
    ({ id: 'event-' + i, agent: 'ingest-' + i % 32, task_id: entities[i % entities.length].id, timestamp: commits[0].date }));
  return url => {
    const p = url.searchParams;
    const key = p.get('repo');
    const endpoint = url.pathname.split('/').at(-1);
    if (endpoint === 'repositories' || endpoint === 'constellation') return { repositories };
    if (endpoint === 'health') return { status: 'ok' };
    const rev = p.get('sha') || p.get('rev') || 'HEAD';


    if (key === decoy) {
      const revision = repositories.find(row => row.repo_key === key).revision;
      if (endpoint !== 'mesh' || (rev !== 'HEAD' && rev !== revision.sha)) return null;
      const bytes = git(join(root, key), '', 'cat-file', '-s', revision.sha + ':' + target);
      const component = { id: 'audio', name: 'audio', canonical_id: key + '::audio', path: 'audio',
        language: 'javascript', files: [target], file_count: 1, layer: 'domain', source_bytes: Number(bytes) };
      return { repository: key, revision, components: [component], edges: [] };
    }
    if (key !== mobile) return null;
    if (p.get('pinned_head') && p.get('pinned_head') !== commits[0].sha) return null;
    const revision = rev === 'HEAD' ? commits[0] : commits.find(c => c.sha === rev);
    if (!revision) return null;
    switch (endpoint) {
      case 'mesh': return snapshots.get(revision.sha);
      case 'epoch': return epochs.find(ep => ep.epoch_id === p.get('epoch_id')) || null;
      case 'epochs': return { head_sha: commits[0].sha, epochs, contributions };
      case 'history': return { head_sha: commits[0].sha, commits };
      case 'activity': return { events: events.slice(0, 32), total_count: events.length, has_more: events.length > 32 };
      case 'v1': return { entities, source: { organization_id: 'lantern-audio', watermark: 'observed-1', observed_head_sha: commits[0].sha } };
      case 'trajectory': {
        const subject = p.get('subject');
        const record = Object.values(records).find(r => subject === 'task::' + r.task);
        if (!record) return null;
        const scope = { organization_id: 'lantern-audio', repo_id: key, revision_sha: record.sha,
          tree_sha: record.tree_sha, parent_sha: record.parent, object_id: record.sha, watermark: 'observed-1' };
        const decision = { ...scope, decision_id: record.grant, task_id: record.task, task_revision: 1,
          issuer_id: record.contributor, eligibility: { issuer_id: record.contributor, organization_id: 'lantern-audio',
            repo_id: key, role: 'contributor', starts_at: '2024-10-01' },
          decision: 'granted', issued_at: '2024-12-31', executed_at: record.date,
          instruction_ref: record.task, instruction_version: 1, instruction_text: record.instruction,
          attestation_id: 'fixture-' + record.task, fencing_generation: 1,
          instruction_digest: 'sha256:' + digest(record.instruction), operation: 'update', resource: record.path,
          agent_id: record.agent, assignee_id: record.agent, attempt_id: 'attempt-' + record.task,
          reviewer_id: record.reviewer, committer_id: record.committer };
        return { ...scope, subject_canonical_id: subject, decision_coverage: 'observed',
          decision_trail: [decision], milestones: record.checks.map(input => ({
            event_id: record.task + '-' + input, proof_candidate: record.sha, proof_attempt: decision.attempt_id,
            proof_input_scope:'individual', proof_run_id:record.task + '-' + input,
            proof_input_digest: input + '-' + digest(input), proof_state: 'fixture',
            proof_outcome: 'passed', proof_applicability: 'observed', attestation_id: 'fixture-' + record.task,
          })) };
      }
      case 'source': {
        const path = p.get('path');
        if (!snapshots.get(revision.sha).components.some(c => c.files.includes(path))) return null;
        const content = git(repo, '', 'show', revision.sha + ':' + path);
        return { repository:key, path, revision:revision.sha, focus_line:1, total_lines:content.split('\n').length, start_line:1, content };
      }
      case 'diff': {
        const diff = git(repo, '', 'show', '--format=', revision.sha);
        return { ...revision, repo_id: key, repo_key: key, repository: key, diff,
          parent: revision.parent_sha, comparison: revision.parent_sha ? 'first_parent' : 'root', total_lines: diff.split('\n').length };
      }
      case 'component-detail': {
        const id = p.get('component');
        const component = snapshots.get(revision.sha).components.find(c=>c.id === id);
        if (!component) return null;
        return { repository: key, revision, component_id:id, inventory:true, after:p.get('after') || '',
          files:component.files.map(file_path=>({ file_path })) };
      }
      default: return null;
    }
  };
}
