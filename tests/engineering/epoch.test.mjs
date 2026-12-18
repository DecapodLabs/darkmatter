import test from 'node:test';
import assert from 'node:assert/strict';
import { generate, mobile } from './estate.mjs';
import { transport } from './transport.mjs';
import { WorkspaceStore } from '../../web/morphogenesis/workspace_substrate.js';
import { createLocalHttpAdapter } from '../../web/morphogenesis/local_http_adapter.js';

test('epoch boundaries and observed imports follow independent Git trees', async t => {
  const fixture = generate(2);
  t.after(fixture.dispose);
  const {A,B,C} = fixture.manifest.revisions;
  const read = transport(fixture);
  const requests = [];
  const adapter = createLocalHttpAdapter({fetchImpl: async path => {
    const url = new URL(path, 'https://fixture.invalid');
    requests.push(url);
    const data = read(url);
    return {ok:Boolean(data),status:data ? 200 : 404,json:async()=>data};
  }});
  const store = new WorkspaceStore({adapter});
  await store.loadEstate();
  await store.loadRepo(mobile);
  assert.deepEqual(store.model.epochs.map(x => x.commit_count), [1,1,2]);
  assert.equal(store.model.epochs.at(-1).from_sha,C.parent);
  assert.equal(store.model.historyEpochs.coverage_ratio, null, 'a visible sample cannot prove full coverage');
  assert.equal(store.model.historyEpochs.total_governed_commits_exact, null);
  assert.equal(store.model.historyEpochs.total_indexed_commits, null);
  for (const r of [A,B,C,B]) {
    const epoch = store.model.epochs.find(e => e.to_sha === r.sha);
    const result = await store.setPaneEpoch('pane_1',epoch.epoch_id);
    assert.equal(result?.architecture_transformation?.revision_sha,r.sha);
    const graph = store.getPaneHistoricalDependencies('pane_1');
    assert.equal(graph.status,'observed');
    assert.equal(graph.revision,r.sha);
    assert.deepEqual(graph.edges.filter(e => e.to === 'audio').map(e => e.from).sort(),['book','interview']);
  }
  const lookups = requests.filter(url => url.pathname.endsWith('/epoch'));
  assert.equal(lookups.length,3);
  for (const url of lookups) {
    assert.equal(url.searchParams.get('pinned_head'),C.sha);
    url.searchParams.set('pinned_head',B.sha);
    assert.equal(read(url),null);
    url.searchParams.set('pinned_head',C.sha);
    url.searchParams.set('epoch_id','wrong');
    assert.equal(read(url),null);
  }
  fixture.verify();
});
