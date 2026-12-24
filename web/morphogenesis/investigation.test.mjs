import test from 'node:test';
import assert from 'node:assert/strict';
import { WorkspaceStore, normalizeCorpus, SliceEngine } from './workspace_substrate.js';

test('287 [P0/evidence integrity] Prevent a receipt for C from marking a saved revision B verified in the shared workspace', async () => {
  const B='b'.repeat(40), C='c'.repeat(40), tree='a'.repeat(40)
  const store=new WorkspaceStore({initialRepo:'fixture',adapter:{
    fetchCodebaseMesh:async()=>({components:[],revision:{sha:B,tree_sha:tree}}),
    fetchGovernanceScene:async req=>{

      return {source:{observed_head_sha:C},entities:[{
        key:{kind:'task_verification',id:'test'},epistemic_state:'verified',
        candidate_binding:{candidate_sha:C,matches_head_sha:true,receipt_id:'c-only'}
      }]}
    }
  }})
  await store.loadRepo('fixture',null,{revision:B,tree})
  const m=store.model
  assert.equal(m.governanceTruth.proofSummary.posture,'stale_behind_head')
  assert.equal(m.governanceTruth.verifications[0].observed_head_sha,C)
  assert.equal(m.governanceTruth.verifications[0].matches_head,false)
  assert.notEqual(m.sdlc.delivery.custody_arc.find(x=>x.stage==='validation').status,'verified')
})

test('288 [Spacetime] Keep deleted and moved components reachable when the full historical graph is available', async () => {
  const comp = id => ({id,canonical_id:'repo::codebase_component::'+id,file_count:1})
  const C = 'c'.repeat(40), B = 'b'.repeat(40), consumers=['src/book','src/interview']
  const meshB = {repository:'repo',revision:{sha:B},coverage:{edge_status:'recorded'},
    components:[...consumers,'src/old'].map(comp),
    edges:consumers.map(from=>({from,to:'src/old',from_canonical_id:comp(from).canonical_id,
      to_canonical_id:comp('src/old').canonical_id,weight:1,basis:'explicit_fk',edge_kind:'import'}))}
  const model=normalizeCorpus({repo_key:'repo',head_sha:C,
    mesh:{components:[...consumers,'src/new'].map(comp),edges:[]}})
  const s=new WorkspaceStore({initialRepo:'repo',adapter:{fetchCodebaseMesh:async()=>meshB}})
  s.model=model
  s.slices=[SliceEngine.createRepositorySlice(model)]
  s.panes[0].epochId='e'
  const g=await s._readHistoricalDependencies('repo',model,B)
  s.getEpochDetail=()=>({historicalDependencies:g,architecture_transformation:{
    component_states:Object.fromEntries(meshB.components.map(c=>[c.id,{...c,
      status:'transformed_in_epoch',files_at_epoch:1}]))}})
  const v=s.getPaneHistoricalDependencies('pane_1'), m=s.getPaneHistoricalMatrix('pane_1')
  assert.equal(v.edges.length,2)
  assert.equal(m.edgeByKey.size,2)
  assert.equal(m.components.size,3)
})

test('289 [Source] Open files beyond the 16-path mesh sample and trace two imports inside a single component', async () => {
  const files = Array.from({length:16},(_,i)=>'src/lib/A'+i+'.mjs')
  const target='src/lib/ZExporter.mjs', rev='a'.repeat(40)
  let calls=0
  const id='src/lib'
  const s=new WorkspaceStore({initialRepo:'fixture',adapter:{
    fetchFileSource:async()=>{ throw Error("no content expected") },
    fetchComponentDetail:async()=>{calls++;return {repository:'fixture',revision:{sha:rev},component_id:id,
      files:files.concat(target).map(file_path=>({file_path}))}}
  }})
  s.model=normalizeCorpus({repo_key:'fixture',head_sha:rev,
    mesh:{components:[{id,files,file_count:17}]}})
  s.slices=[SliceEngine.createRepositorySlice(s.model)]
  const result=await s.fetchSourceComponent('pane_1',id)
  assert.equal(s.model.compById.get(id).fileCount,17)
  assert.equal(calls,1)
  assert.ok(result.files.some(x=>x.file_path===target))
})

test('290 [Architecture] Distinguish imports from CI, infrastructure and specification references in dependency analysis', async () => {
  function model(ids,edges) {
    return normalizeCorpus({repo_key:'test',head_sha:'a'.repeat(40),
      mesh:{components:ids.map(id=>({id,file_count:1})),edges}})
  }
  const ids=['src/book','src/interview','infra/storage','.github/workflows','src/shared']
  const kinds=['import','import','infra_provisions','ci_validates']
  const m=model(ids, kinds.map((edge_kind,i)=>({from:ids[i],to:ids[4],edge_kind})))
  const pair=ids.slice(0,2)
  const n=model(pair,pair.map((from,i)=>({from,to:pair[1-i],edge_kind:'spec_ref'})))
  assert.equal(m.compById.get(ids[4]).ca,2)
  assert.equal(SliceEngine.createRepositorySlice(n).sccCount,0)
  assert.equal(n.compById.get(pair[0]).inScc,false)
})

test('287 exact coverage is scoped to required checks on the selected target', () => {
  const sha = 'b'.repeat(40), tree = 'e'.repeat(40);
  const row = (binding={}, epistemic_state='verified') => ({
    key:{kind:'task_verification',id:'test'}, epistemic_state,
    candidate_binding:{candidate_sha:sha,receipt_id:'test',matches_head_sha:true,...binding}
  });
  const read = (entities,summary) => normalizeCorpus({repo_key:'repo',head_sha:sha,
    mesh:{revision:{sha,tree_sha:tree},components:[]},
    governance_scene:{source:{observed_head_sha:sha},entities,validation_constellation:{summary}}
  }).governanceTruth;
  assert.ok(read([row()]).isExactHead);
  assert.ok(read([row(),row({required:false},'failed')]).isExactHead);
  for (const binding of [{candidate_sha:''},{candidate_sha:sha.slice(0,12)},{tree_sha:sha},
    {repo_id:'other'},{matches_head_sha:false},{revoked:true},{superseded:true},{synthetic_receipt:true},{custody_retired:true},
    {policy_mismatch:true},{task_mismatch:true},{lease_mismatch:true},{observed_head_sha:tree},{receipt_id:''}]) {
    assert.equal(read([row(binding)]).isExactHead,false, JSON.stringify(binding));
  }
  const aggregate={applicable_verified:1,applicable_total:1};
  assert.equal(read([],aggregate).isExactHead,false);
  assert.equal(read([row({policy_id:'one'}),row({policy_id:'two'})]).isExactHead,false);
  const mixed=read([row(),row({},'failed'),{...row(),key:{kind:'governance_artifact',id:'governance.json'}}],aggregate);
  assert.equal(mixed.proofSummary.posture,'failed');
  assert.equal(mixed.proofSummary.applicable_verified,1);
  assert.equal(mixed.proofSummary.applicable_total,2);
});

test('285 validate comparison before caching, including after a scope change',async()=>{
  const sha='b'.repeat(40), parent='a'.repeat(40);
  const good={sha,tree_sha:'e'.repeat(40),parent_sha:parent,comparison:'first_parent',repo_id:'demo',repository:'demo',diff:'test'};
  let answer, calls=0;
  const s=new WorkspaceStore({initialRepo:'demo',adapter:{
    fetchCommitDiff:async()=>{calls++;return answer}
  }});
  for(const change of [{sha:parent},{repo_id:'elsewhere'},{parent_sha:sha},{comparison:'root'},{parent_sha:null}]){
    answer={...good,...change};
    assert.ok((await s.fetchDiff(sha,{parentSha:parent})).error);
    assert.equal(s.diffCache.size,0);
  }
  answer=good;
  assert.equal((await s.fetchDiff(sha,{parentSha:parent})).sha,sha);
  await s.fetchDiff(sha,{parentSha:parent});
  assert.equal(calls,6);
  s.model={contributions:[{source_rev:sha,parent_sha:parent,tree_sha:good.tree_sha}]};
  for (const bad of [{tree_sha:'f'.repeat(40)},{parent_sha:'c'.repeat(40)},{tree_sha:null},{next_offset:400}]) {
    s.diffCache.clear();
    answer={...good,...bad};
    assert.ok((await s.fetchDiff(sha)).error);
    assert.equal(s.diffCache.size,0);
  }
  answer=good;
  const previous=s.adapter;
  const delayed=s.fetchDiff(sha);
  s.adapter={fetchCommitDiff:async()=>good};
  assert.ok((await delayed).error);
  assert.equal(s.diffCache.size,0);
  s.adapter=previous;
  const pending=s.fetchDiff(sha);
  s.repoKey='other';
  assert.ok((await pending).error);
  assert.equal(s.diffCache.size,0);
})

import {parseComparison, verificationFact} from './workspace_substrate.js';
test('286 hunk content, paths and no-newline metadata retain side coordinates',()=>{
  const rows=parseComparison({diff:'--- a/before\n+++ b/after\n@@ -6,2 +9,2 @@\n---old\n\\ No newline at end of file\n+++new\n context'});
  assert.deepEqual(rows.map(x=>x.gutter),['','','@@','-6','','+9','10']);
  assert.equal(rows[3].oldPath,'before');
  assert.equal(rows[5].newPath,'after');
  assert.throws(()=>parseComparison({diff:'@@@ combined'}));
});

test('291 distinguish a set digest, an individual run and an unknown scope without losing a failed outcome',()=>{
  const check={proof_input_digest:'d',proof_outcome:false,proof_applicability:'observed'};
  assert.deepEqual(verificationFact(check),['Input (scope unknown) d','failed · observed']);
  for (const scope of ['other','individual']) {
    assert.deepEqual(verificationFact({...check,proof_input_scope:scope}),verificationFact(check));
  }
  assert.deepEqual(verificationFact({...check,proof_input_scope:'set',proof_outcome:true}),
    ['Input set d','passed · observed']);
  assert.deepEqual(verificationFact({...check,proof_input_scope:'individual',proof_run_id:'R1'}),
    ['Input d','failed · observed · run R1']);
  assert.deepEqual(verificationFact({...check,proof_outcome:null}),['Input (scope unknown) d','unknown · observed']);
});

test('291 require the selected commit, task, assigned Contributor and explicit in-force decision together',async()=>{
  const sha='b'.repeat(40), tree='f'.repeat(40), parent='a'.repeat(40);
  const scope={revision_sha:sha,tree_sha:tree,parent_sha:parent,object_id:sha,organization_id:'org',repo_id:'repo',watermark:'w'};
  const grant={...scope,decision_id:'G',task_id:'T',task_revision:1,issuer_id:'editor',
    eligibility:{role:'contributor',issuer_id:'editor',organization_id:'org',repo_id:'repo',starts_at:'2025-01-01'},
    decision:'granted',issued_at:'2025-02-01',executed_at:'2025-02-02',agent_id:'executor',
    assignee_id:'executor',attempt_id:'a',instruction_ref:'scope',instruction_version:1,
    attestation_id:'A',fencing_generation:1,instruction_text:'abc',
    instruction_digest:'sha256:ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad',operation:'update',resource:'exporter'};
  const good={...scope,subject_canonical_id:'task::T',decision_coverage:'observed',decision_trail:[grant],
    milestones:['a','b'].map(proof_attempt=>({proof_attempt,proof_candidate:sha,attestation_id:'A',event_id:'E',proof_input_digest:'input'}))};
  let reply=good;
  const store=new WorkspaceStore({initialRepo:'repo',adapter:{fetchGovernanceTrajectory:async req=>{
    assert.equal(req.rev,sha);assert.equal(req.treeSha,tree);assert.equal(req.parentSha,parent);
    return reply;
  }}});
  const read=()=>store.fetchGovernanceTrajectory('task::T',{source_rev:sha,tree_sha:tree,parent_sha:parent,
    organization_id:'org',governance_watermark:'w'});
  assert.equal((await read()).checks.length,1);
  for (const status of ['partial','withheld','unavailable','unresolved','conflicting']) {
    reply={...good,object_id:null,parent_sha:null,decision_coverage:status};
    assert.deepEqual(await read(),{status});
  }
  const attestation={attestation_id:'A',task_revision:1,fencing_generation:1,producer:'executor'};
  reply={...good,candidate_attestations:[attestation]};
  assert.equal((await read()).status,'observed');
  for(const candidate_attestations of [[],[attestation,attestation],[{...attestation,producer:'other'}],
    [{...attestation,task_revision:2}],[{...attestation,fencing_generation:2}]]){
    reply={...good,candidate_attestations};
    assert.deepEqual(await read(),{status:'conflicting'});
  }
  for (const change of [{redacted:true},{withheld:true},{eligibility:{...grant.eligibility,redacted:true}}]){
    reply={...good,decision_trail:[{...grant,...change}]};
    assert.deepEqual(await read(),{status:'withheld'});
  }
  const check={...good.milestones[0],proof_outcome:'passed'};
  for (const [status,changes] of [
    ['withheld',[{redacted:true},{withheld:true}]],
    ['conflicting',[{repo_id:'wrong'},{organization_id:'other'},{task_id:'other'},{task_revision:2},
      {fencing_generation:9},{tree_sha:parent},{candidate_tree:parent},{candidate_commit:parent},
      {attempt_id:'b'},{watermark:'old'},{revision_sha:parent},{parent_sha:sha}]],
    ['incomplete',[{event_id:' '},{proof_input_digest:' '}]],
  ]) {
    for (const change of changes) {
      reply={...good,milestones:[{...check,...change}]};
      const observed=await read();
      assert.equal(observed.status,'observed');
      assert.deepEqual(observed.checks,[],JSON.stringify(change));
      assert.equal(observed.checks_status,status);
    }
  }
  const run={...check,proof_input_scope:'individual',proof_run_id:'R1',proof_output_hash:'same'};
  const second={...run,event_id:'E2',proof_input_digest:'input2',proof_run_id:'R2',proof_outcome:false};
  reply={...good,milestones:[run,second]};
  assert.deepEqual((await read()).checks,[run,second]);
  for (const change of [{proof_input_scope:'set'},{proof_run_id:'R3'},{proof_output_hash:'different'}]) {
    const conflict={...run,...change};
    for (const milestones of [[run,second,conflict],[conflict,second,run]]) {
      reply={...good,milestones};
      const result=await read();
      assert.equal(result.checks_status,'conflicting');
      assert.deepEqual(result.checks,[second]);
    }
  }

  const failed={...check,event_id:'E2',proof_outcome:'failed'};
  for(const records of [[check,failed],[failed,check]]) {
    reply={...good,milestones:records};
    assert.deepEqual((await read()).checks,records);
    for(const [change,expected] of [[{proof_outcome:'failed'},'conflicting'],[{withheld:true},'withheld']]) {
      const other={...check,...change};
      for(const milestones of [[...records,other],[other,...records]]) {
        reply={...good,milestones};
        const result=await read();
        assert.equal(result.checks_status,expected);
        assert.deepEqual(result.checks,[failed]);
      }
    }
  }
  for(const obscured of [{event_id:'E',attestation_id:'A',withheld:true},
      {event_id:'E',attestation_id:'A',redacted:true}]) {
    for(const milestones of [[obscured,check],[check,obscured]]) {
      reply={...good,milestones};
      const result=await read();
      assert.equal(result.checks_status,'withheld');
      assert.deepEqual(result.checks,[]);
    }
  }
  reply={...good,milestones:[{...check,withheld:true},{...failed,tree_sha:parent}]};
  const partial=await read();
  assert.deepEqual(partial.checks,[]);
  assert.deepEqual(partial.checks_limits,['conflicting','withheld']);
  assert.equal(partial.checks_status,'partial');
  reply={...good,milestones:[check,check]};
  assert.equal((await read()).checks.length,1);
  reply={...good,milestones:undefined};
  assert.equal((await read()).checks_status,'incomplete');
  for (const change of [{task_id:'other'},{attempt_id:'other'},{candidate_tree:parent},{candidate_commit:parent}]) {
    reply={...good,candidate_attestations:[{...attestation,...change}]};
    assert.deepEqual(await read(),{status:'conflicting'});
  }
  reply={...good,milestones:good.milestones.map(m=>({...m,attestation_id:'other'}))};
  assert.equal((await read()).checks.length,0);
  reply={...good,decision_trail:[{...grant,instruction_text:undefined}]};
  assert.equal((await read()).status,'observed');
  for (const change of [{instruction_text:'edited'}, {instruction_digest:'malformed'},
    {attempt_id:''},{task_revision:'0'},{task_revision:-1},{instruction_version:0},{attestation_id:''},{fencing_generation:0},{decision:'denied'},{revoked_at:'2025-01-01'},{expires_at:'2025-02-02'},
    {superseded_at:'2024-01-01'},{issuer_id:''},{task_id:'other'},{agent_id:'reviewer'},
    {eligibility:{...grant.eligibility,role:'overseer'}},{eligibility:{...grant.eligibility,starts_at:'2025-03-01'}}]){
    reply={...good,decision_trail:[{...grant,...change}]};
    assert.equal((await read()).decision,undefined);
  }
  for (const change of [{revision_sha:tree},{repo_id:'other'},{organization_id:'other'},{parent_sha:sha},
    {watermark:'later'},{decision_trail:[grant,grant]},{decision_coverage:'withheld'}]){
    reply={...good,...change};
    assert.equal((await read()).decision,undefined);
  }
  reply={...good,decision_trail:[{...grant,revoked_at:'2025-03-01'}]};
  assert.equal((await read()).status,'observed');
  const pending=read();
  store.repoKey='different';
  assert.equal((await pending).status,'stale');
});

test('287 swapped auxiliary metrics and overlay cannot populate historical component proof',async()=>{
  const B='b'.repeat(40), C='c'.repeat(40), tree='e'.repeat(40);
  const store=new WorkspaceStore({initialRepo:'repo',adapter:{
    fetchCodebaseMesh:async()=>({repository:'repo',revision:{sha:B,tree_sha:tree},components:[{id:'core',canonical_id:'repo::codebase_component::core',file_count:1}]}),
    fetchCodebaseMetrics:async()=>({revision:{sha:C},four_reality:{verified_current:{count:1,entity_ids:['repo::codebase_component::core']}}}),
    fetchCodebaseOverlay:async()=>({status:'verified',revision_sha:C,bindings:[{component_id:'core',status:'verified'}]}),
  }});
  const model=await store.loadRepo('repo',null,{revision:B,tree});
  assert.equal(model.fourReality.verified_current.count,0);
  assert.equal(model.raw.overlay.bindings.length,0);
  assert.equal(model.raw.verification_status.validation.status,"unavailable");
});

import {comparisonAnchor} from './workspace_substrate.js';

test('291 replay binds the historical tree even outside the retained history window', async () => {
  const sha='b'.repeat(40), treeSha='e'.repeat(40), parentSha='a'.repeat(40);
  const saved={sha,treeSha,parentSha,path:'',offset:200,side:'old',number:79,file:'lib/old.js'};
  let tree='f'.repeat(40);
  const s=new WorkspaceStore({initialRepo:'repo',adapter:{
    fetchCommitDiff:async()=>({sha,repo_id:'repo',tree_sha:tree,parent_sha:parentSha,
      comparison:'first_parent',offset:200,diff:'-removed'})
  }});
  assert.ok((await s.fetchDiff(sha,saved)).error);
  assert.equal(s.diffCache.size,0);
  tree=treeSha;
  assert.equal((await s.fetchDiff(sha,saved)).tree_sha,treeSha);
  assert.deepEqual(comparisonAnchor({...saved,instruction:'omit'}),saved);
  for (const change of [{treeSha:null},{parentSha:sha},{path:'../other'},{file:'/other'},
    {offset:4200000},{number:10000001},{file:'x'.repeat(1025)}]) {
    assert.throws(()=>comparisonAnchor({...saved,...change}), /Invalid saved comparison/);
  }
});

test('287 conflicting receipts, wrong scope and missing obligations cannot certify a selection',()=>{
  const sha='b'.repeat(40),tree='e'.repeat(40);
  const row={key:{kind:'task_verification',id:'check'},epistemic_state:'verified',
    candidate_binding:{candidate_sha:sha,receipt_id:'r1',tree_sha:tree}};
  const receipt={...row,key:{kind:'governance_artifact',id:'governance.json'}};
  const collection={table:'task_verification',returned_rows:1,total_rows:1,coverage:'observed',repo_scope:'repo'};
  const read=(entities,extra={})=>normalizeCorpus({repo_key:'repo',repository:'repo',head_sha:sha,
    mesh:{revision:{sha,tree_sha:tree},components:[]},governance_scene:{
      source:{observed_head_sha:sha},entities,collections:[collection],...extra}}).governanceTruth;
  assert.equal(read([row,receipt]).isExactHead,true);
  for(const pair of [[receipt,{...receipt,epistemic_state:'failed'}],[{...receipt,epistemic_state:'failed'},receipt]]){
    assert.equal(read([row,...pair]).proofSummary.posture,'contradictory');
  }
  for(const delta of [{repo_scope:'wrong'},{total_rows:2,returned_rows:2},{total_rows:0,returned_rows:0}]) {
    assert.equal(read([row],{collections:[{...collection,...delta}]}).isExactHead,false);
  }
  for(const delta of [{receipt_id:'  '},{custody_state:'revoked'},{binding_source:'none'}]){
    assert.equal(read([{...row,candidate_binding:{...row.candidate_binding,...delta}}]).isExactHead,false);
  }
  assert.equal(read([row,row],{collections:[]}).isExactHead,false);
  assert.equal(read([row],{source:{observed_head_sha:sha,observed_tree_sha:'d'.repeat(40)}}).isExactHead,false);
});

test('291 durable restore preserves a deleted row and cannot override a later user selection',async()=>{
  const sha='c'.repeat(40), tree='d'.repeat(40);
  const locator={sha:'b'.repeat(40),parentSha:'a'.repeat(40),treeSha:'e'.repeat(40),
    path:'',side:'old',file:'retired.js',number:17,offset:0};
  let release, saved;
  const adapter={
    fetchRepositories:async()=>({repositories:[{id:'repo',name:'repo'}]}),
    fetchCodebaseMesh:async()=>({repository:'repo',components:[],revision:{sha,tree_sha:tree}}),
    investigations:{
      mode:'local_durable', list:async()=>saved?[saved]:[],
      save:async({repository,title,rev,workspace_tree,workspace})=>{
        saved=structuredClone({investigation_id:'id',repository,title,rev,tree_sha:workspace_tree,workspace});
        return {investigation:saved};
      },
      reopen:()=>new Promise(resolve=>{
        release=()=>resolve({investigation:saved,reproduced:true,verified_rev:sha,verified_tree_sha:tree});
      }),
    },
  };
  const first=new WorkspaceStore({adapter});
  await first.loadEstate();
  await first.loadRepo('repo');
  Object.assign(first.getPane('pane_1'),{representation:'source',comparison:{...locator,instruction:'do not persist'}});
  await first.saveInvestigation('row');
  assert.deepEqual(saved.workspace.panes[0].comparison,locator);
  const next=new WorkspaceStore({adapter});
  await next.loadEstate();
  await next.loadInvestigations();
  const reopening=next.restoreInvestigation('id');
  release();
  await reopening;
  assert.deepEqual(next.getPane('pane_1').comparison,locator);
  const delayed=next.restoreInvestigation('id');
  await next.loadRepo('repo');
  release();
  await assert.rejects(delayed,/superseded/);
  assert.equal(next.getPane('pane_1').comparison,undefined);
});

test('290 legacy all-link metrics do not override import-only counts or mark CI as a code violation',()=>{
  const sha='a'.repeat(40);
  const model=normalizeCorpus({repo_key:'repo',head_sha:sha,
    mesh:{components:['src','ci','lib'].map(id=>({id})),edges:[
      {from:'ci',to:'lib',edge_kind:'ci_validates'}, {from:'src',to:'lib',edge_kind:'import'}]},
    metrics:{code_graph:{edge_filter_rule:'all recorded static edges',e_dir:2,
      modules:[{id:'lib',ca:2,ce:0}],sdp_violations:[{from:'ci',to:'lib',delta_i:1}]}}});
  assert.equal(model.compById.get('lib').ca,1);
  assert.equal(model.codeGraph.e_dir,1);
  assert.equal(model.codeGraph.edge_filter_rule,'imports.v1: edge_kind == "import"');
  assert.equal(model.edgeByKey.get('ci->lib:ci_validates').isSdpViolation,false);
});

test('290 matrix geometry, cycle membership and typed citations are independent', async()=>{
  const {matrixCellPresentation,computeTarjanOrder} = await import('./workspace_substrate.js');
  const observe=(edges)=>normalizeCorpus({repo_key:'repo',head_sha:'a'.repeat(40),mesh:{
    components:['one','two'].map(id=>({id})),edges}});
  const link=(from,to,edge_kind)=>({from,to,edge_kind,weight:1,evidence_refs:[edge_kind+':'+from]});
  const other=[link('one','two','ci_validates'),link('two','one','spec_ref')];
  const ids=['one','two'];
  const nonCode=observe(other);
  const unrelated=computeTarjanOrder(nonCode,ids);
  assert.equal(unrelated.aboveDiagonalCount,1);
  assert.equal(unrelated.cycleCellCount,0);
  assert.equal(unrelated.feedbackRatio,0);
  for (const cell of unrelated.cells) {
    const view=matrixCellPresentation(cell,nonCode.edgeByKey);
    assert.equal(view.importKey,null);
    assert.equal(view.cycle,false);
  }
  const code=observe([...other,link('one','two','import'),link('two','one','import')]);
  const connected=computeTarjanOrder(code,ids);
  assert.equal(connected.cycleCellCount,2);
  assert.equal(connected.feedbackRatio,1);
  for (const cell of connected.cells) {
    const view=matrixCellPresentation(cell,code.edgeByKey);
    assert.equal(view.importKey,cell.from+'->'+cell.to+':import');
    assert.equal(view.cycle,true);
    assert.equal(view.evidence.length,2);
  }
});

test('289 consume serialized first inventory page and reject repeated paths, cursor drift or foreign rows',async()=>{
  const sha='b'.repeat(40), tree='d'.repeat(40);
  const page={repository:'repo',revision:{sha,tree_sha:tree},component_id:'src',
    inventory:true,files:[{file_path:'src/a.js'},{file_path:'src/b.js'}],next_path:'src/b.js'};
  let reply=page;
  const store=new WorkspaceStore({initialRepo:'repo',adapter:{
    fetchFileSource:async()=>{throw Error('unexpected file read')},
    fetchComponentDetail:async()=>reply,
  }});
  store.model=normalizeCorpus({repo_key:'repo',head_sha:sha,mesh:{revision:page.revision,components:[{id:'src',file_count:3}]}});
  store.slices=[SliceEngine.createRepositorySlice(store.model)];
  const read=(after='')=>store.fetchSourceComponent('pane_1','src',{inventory:true,after});
  assert.deepEqual(await read(),page);
  for(const change of [{files:[page.files[1],page.files[1]]},{files:[...page.files].reverse()},
    {files:[{file_path:'../bad'}]},{next_path:'other'},{after:'src/a.js'},{inventory:false},
    {revision:{sha}},{component_id:'decoy'},{files:[],next_path:'src/b.js'}]) {
    reply={...page,...change};
    assert.ok((await read()).error,JSON.stringify(change));
  }
  reply={...page,after:'src/b.js',next_path:undefined,files:[{file_path:'src/c.js'}]};
  assert.deepEqual(await read('src/b.js'),reply);
  reply={...reply,files:[{file_path:'src/b.js'}]};
  assert.ok((await read('src/b.js')).error);
});

test('283 stale first animation frame cannot create negative galaxy ripple radii',async()=>{
  const {galaxyPulsePhase}=await import('./workspace_mesh3d.js');

  for(const key of ['a','b','repo','org/project']){
    const initial=galaxyPulsePhase(0,key);
    for (const elapsed of [-5,-1.3,-0.75,-0.002,0,0.001,1.2,86400]) {
      const phase=galaxyPulsePhase(elapsed,key);
      if(elapsed<0) assert.equal(phase,initial);
      assert.ok(phase>=0 && phase<1);
      assert.ok(5+phase*16>=5);
    }
    assert.notEqual(galaxyPulsePhase(0.25,key),initial);
  }
});

test('issue #14: action_witness and request_dedupe remain strictly separated in governanceTruth', () => {
  const sha = 'b'.repeat(40);
  const model = normalizeCorpus({
    repo_key: 'demo',
    head_sha: sha,
    mesh: { revision: { sha }, components: [] },
    governance_scene: {
      source: { observed_head_sha: sha },
      entities: [
        {
          key: { kind: 'action_witness', id: 'action_execution_witness:w1' },
          label: 'Authorized execution witness',
          epistemic_state: 'verified',
          fields: { action: 'apply_patch', status: 'verified', receipt_id: 'rcpt-1', witness_authority: 'authorized_action_witness', is_request_dedupe: false },
        },
        {
          key: { kind: 'request_dedupe', id: 'request_dedupe:ack1' },
          label: 'Dedupe ack 1',
          epistemic_state: 'acknowledged',
          fields: { action: 'submit', status: 'acknowledged', receipt_id: 'ack-1' },
        },
        {
          key: { kind: 'action_witness', id: 'ack:disguised' },
          label: 'Disguised ack',
          epistemic_state: 'acknowledged',
          fields: { action: 'submit', status: 'acknowledged', acknowledgement_only: true },
        },
      ],
    },
  });
  assert.equal(model.governanceTruth.actionWitnesses.length, 1);
  assert.equal(model.governanceTruth.actionWitnesses[0].id, 'action_execution_witness:w1');
  assert.equal(model.governanceTruth.actionWitnesses[0].authorized_witness, true);
  assert.equal(model.governanceTruth.requestDedupes.length, 2);
  assert.ok(model.governanceTruth.requestDedupes.every((r) => r.kind === 'request_dedupe' && r.authorized_witness === false));
});

test('issue #14: custody navigation resolves repo, full commit, parent, path, and hunk; rejects title or contributor only', async () => {
  const { resolveCustodyNavigationTarget } = await import('./workspace_substrate.js');
  const sha = 'b'.repeat(40);
  const parentSha = 'a'.repeat(40);
  const treeSha = 'c'.repeat(40);
  const hunk = '@@ -10,4 +10,5 @@';

  // Title and contributor alone are insufficient.
  assert.equal(resolveCustodyNavigationTarget({ title: 'Update exporter', contributor: 'alex' }).ok, false);
  assert.equal(resolveCustodyNavigationTarget({ repo: 'demo', sha: sha.slice(0, 8), parentSha, file: 'src/a.js', hunk }).ok, false);
  assert.equal(resolveCustodyNavigationTarget({ repo: 'demo', sha, parentSha: sha, file: 'src/a.js', hunk }).ok, false);
  assert.equal(resolveCustodyNavigationTarget({ repo: 'demo', sha, parentSha, file: 'src/a.js', hunk: '' }).ok, false);
  assert.equal(resolveCustodyNavigationTarget({ repo: 'demo', sha, parentSha, file: '../escape.js', hunk }).ok, false);

  const ok = resolveCustodyNavigationTarget({
    repo: 'demo',
    sha,
    parentSha,
    treeSha,
    path: 'src/a.js',
    file: 'src/a.js',
    hunk,
    side: 'new',
    number: 12,
    title: 'Update exporter',
    contributor: 'alex',
  });
  assert.equal(ok.ok, true);
  assert.equal(ok.matched_by_title_or_contributor_only, false);
  assert.equal(ok.target.repo, 'demo');
  assert.equal(ok.target.sha, sha);
  assert.equal(ok.target.parentSha, parentSha);
  assert.equal(ok.target.hunk, hunk);
});

test('issue #14: custody separates task revision, original intent, and execution; distinguishes missing instruction, denied evidence, conflicting attempt; order-independent repeated event IDs', async () => {
  const sha = 'b'.repeat(40);
  const tree = 'f'.repeat(40);
  const parent = 'a'.repeat(40);
  const scope = { revision_sha: sha, tree_sha: tree, parent_sha: parent, object_id: sha, organization_id: 'org', repo_id: 'repo', watermark: 'w' };
  const grant = {
    ...scope,
    decision_id: 'G',
    task_id: 'T',
    task_revision: 3,
    issuer_id: 'editor',
    eligibility: { role: 'contributor', issuer_id: 'editor', organization_id: 'org', repo_id: 'repo', starts_at: '2025-01-01' },
    decision: 'granted',
    issued_at: '2025-02-01',
    executed_at: '2025-02-02',
    agent_id: 'executor',
    assignee_id: 'executor',
    attempt_id: 'att-1',
    instruction_ref: 'scope',
    instruction_version: 2,
    attestation_id: 'A',
    fencing_generation: 4,
    instruction_text: 'abc',
    instruction_digest: 'sha256:ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad',
    operation: 'update',
    resource: 'exporter',
  };
  let reply;
  const store = new WorkspaceStore({
    initialRepo: 'repo',
    adapter: { fetchGovernanceTrajectory: async () => reply },
  });
  const read = () => store.fetchGovernanceTrajectory('task::T', {
    source_rev: sha,
    tree_sha: tree,
    parent_sha: parent,
    organization_id: 'org',
    governance_watermark: 'w',
  });

  // Separate task_revision, original_intent, and execution sections.
  const passEvt = { proof_attempt: 'att-1', proof_candidate: sha, attestation_id: 'A', event_id: 'E1', proof_input_digest: 'in1', proof_outcome: 'passed' };
  reply = { ...scope, subject_canonical_id: 'task::T', decision_coverage: 'observed', decision_trail: [grant], milestones: [passEvt] };
  const obs = await read();
  assert.equal(obs.status, 'observed');
  assert.equal(obs.custody_sections.task_revision.task_revision, 3);
  assert.equal(obs.custody_sections.original_intent.instruction_version, 2);
  assert.equal(obs.custody_sections.original_intent.instruction_text, 'abc');
  assert.equal(obs.custody_sections.execution.attempt_id, 'att-1');

  // Distinguish missing instruction, denied evidence, and conflicting attempt.
  reply = { ...scope, subject_canonical_id: 'task::T', decision_coverage: 'observed', decision_trail: [{ ...grant, instruction_missing: true }], milestones: [] };
  assert.equal((await read()).status, 'missing_instruction');

  reply = { ...scope, subject_canonical_id: 'task::T', decision_coverage: 'denied', decision_trail: [grant], milestones: [] };
  assert.equal((await read()).status, 'denied');

  reply = {
    ...scope,
    subject_canonical_id: 'task::T',
    decision_coverage: 'observed',
    decision_trail: [grant],
    candidate_attestations: [{ attestation_id: 'A', task_revision: 3, fencing_generation: 4, producer: 'executor', attempt_id: 'att-conflict' }],
    milestones: [],
  };
  assert.equal((await read()).status, 'conflicting');

  // Repeated event IDs with different outcomes in BOTH orders and 3-row permutations with withheld.
  const failEvt = { ...passEvt, proof_outcome: 'failed' };
  const withheldEvt = { event_id: 'E1', attestation_id: 'A', withheld: true };
  for (const pair of [[passEvt, failEvt], [failEvt, passEvt]]) {
    reply = { ...scope, subject_canonical_id: 'task::T', decision_coverage: 'observed', decision_trail: [grant], milestones: pair };
    const res = await read();
    assert.equal(res.checks_status, 'conflicting');
    assert.deepEqual(res.checks, []);
  }
  const perms = [
    [withheldEvt, passEvt, failEvt],
    [withheldEvt, failEvt, passEvt],
    [passEvt, withheldEvt, failEvt],
    [passEvt, failEvt, withheldEvt],
    [failEvt, withheldEvt, passEvt],
    [failEvt, passEvt, withheldEvt],
  ];
  for (const milestones of perms) {
    reply = { ...scope, subject_canonical_id: 'task::T', decision_coverage: 'observed', decision_trail: [grant], milestones };
    const res = await read();
    assert.equal(res.checks_status, 'partial');
    assert.deepEqual(res.checks_limits, ['conflicting', 'withheld']);
    assert.deepEqual(res.checks, []);
  }
});

test('issue #14: navigate B -> C -> B restores exact file, hunk, pane, selection, viewport, and focus and cancels delayed reply from prior visit', async () => {
  const sha = 'b'.repeat(40);
  const parentSha = 'a'.repeat(40);
  const treeSha = 'c'.repeat(40);
  const hunk = '@@ -22,3 +22,4 @@';
  let releaseDelayed;
  const store = new WorkspaceStore({
    initialRepo: 'repo',
    adapter: {
      fetchGovernanceTrajectory: () => new Promise((resolve) => {
        releaseDelayed = () => resolve({
          repo_id: 'repo',
          organization_id: 'org',
          revision_sha: sha,
          tree_sha: treeSha,
          parent_sha: parentSha,
          object_id: sha,
          watermark: 'w',
          subject_canonical_id: 'task::T',
          decision_coverage: 'observed',
          decision_trail: [],
          milestones: [],
        });
      }),
    },
  });
  store.panes[0].representation = 'source';
  const savedSelection = { primitive_id: 'file_record:pane_1:src/exporter.js' };
  store.selectedRecord = savedSelection;

  // B -> C
  const visit = store.beginCustodyVisit({
    paneId: 'pane_1',
    repo: 'repo',
    sha,
    parentSha,
    treeSha,
    path: 'src/exporter.js',
    file: 'src/exporter.js',
    hunk,
    side: 'new',
    number: 24,
    offset: 0,
    selection: savedSelection,
    viewport: { scrollTop: 340, scrollLeft: 12 },
    focusId: 'diff-line-new-24',
  });
  assert.equal(visit.ok, true);
  assert.equal(store.getPane('pane_1').representation, 'governance');

  // Start an async fetch bound to visit.signal, then return C -> B before it replies.
  const inFlight = store.fetchGovernanceTrajectory('task::T', {
    source_rev: sha,
    tree_sha: treeSha,
    parent_sha: parentSha,
    organization_id: 'org',
    governance_watermark: 'w',
    signal: visit.signal,
  });

  // C -> B
  const back = store.returnFromCustodyVisit('pane_1');
  assert.equal(back.ok, true);
  assert.equal(back.restored, true);
  assert.equal(back.paneId, 'pane_1');
  assert.equal(back.representation, 'source');
  assert.equal(store.getPane('pane_1').representation, 'source');
  assert.equal(back.file, 'src/exporter.js');
  assert.equal(back.hunk, hunk);
  assert.deepEqual(back.selection, savedSelection);
  assert.deepEqual(back.viewport, { scrollTop: 340, scrollLeft: 12 });
  assert.equal(back.focusId, 'diff-line-new-24');
  assert.equal(visit.signal.aborted, true);

  // Release delayed reply from the cancelled visit: MUST be discarded as stale.
  releaseDelayed();
  const delayedOutcome = await inFlight;
  assert.equal(delayedOutcome.status, 'stale');
});

test('issue #8: reject swapped responses, identical commit+label across repos, merge parents, root, access revocation, warm cache recheck, and advancing HEAD', async () => {
  const sha = 'b'.repeat(40);
  const p1 = '1'.repeat(40);
  const p2 = '2'.repeat(40);
  const tree = 'e'.repeat(40);
  const head2 = 'c'.repeat(40);

  // 1. Two repositories with the SAME commit SHA and SAME display label, differentiated ONLY by stable repo_id.
  let responseForCall = null;
  let callCount = 0;
  let pendingResolve = null;
  const adapter = {
    id: 'local_desktop',
    fetchCommitDiff: async (req) => {
      callCount++;
      if (typeof responseForCall === 'function') return responseForCall(req);
      return responseForCall;
    },
  };
  const store = new WorkspaceStore({ initialRepo: 'repo-alpha', adapter });
  store.model = {
    repoKey: 'repo-alpha',
    repository: 'lantern/shared-label',
    headSha: sha,
    contributions: [{ source_rev: sha, parent_sha: p1, parents: [p1, p2], tree_sha: tree }],
  };

  // Pre-dispatch guards: reject short/ambiguous commit, short parent, non-parent, or bad path BEFORE calling adapter.
  assert.ok((await store.fetchDiff(sha.slice(0, 8))).error);
  assert.ok((await store.fetchDiff(sha, { parentSha: p1.slice(0, 8) })).error);
  assert.ok((await store.fetchDiff(sha, { parentSha: '9'.repeat(40) })).error);
  assert.ok((await store.fetchDiff(sha, { parentSha: p1, path: '../escape.go' })).error);
  assert.equal(callCount, 0, 'invalid/ambiguous pre-dispatch requests must not hit adapter');

  // Swapped response from repo-beta with SAME sha and SAME display label 'lantern/shared-label' MUST be rejected before caching.
  responseForCall = {
    host: 'local_desktop', repo_id: 'repo-beta', repository: 'lantern/shared-label',
    sha, tree_sha: tree, parent_sha: p1, parents: [p1, p2], comparison: 'first_parent',
    offset: 0, path: 'pkg/a.go', total_lines: 4,
    diff: 'diff --git a/pkg/a.go b/pkg/a.go\n--- a/pkg/a.go\n+++ b/pkg/a.go\n@@ -1,1 +1,1 @@\n-old\n+beta',
  };
  const swappedRepo = await store.fetchDiff(sha, { parentSha: p1, treeSha: tree, path: 'pkg/a.go' });
  assert.ok(swappedRepo.error, 'swapped repo_id with identical commit and display label must be rejected');
  assert.equal(store.diffCache.size, 0);

  // Swapped host MUST be rejected before caching.
  responseForCall = { ...responseForCall, repo_id: 'repo-alpha', host: 'remote_host' };
  const swappedHost = await store.fetchDiff(sha, { parentSha: p1, treeSha: tree, path: 'pkg/a.go' });
  assert.ok(swappedHost.error, 'swapped host must be rejected');
  assert.equal(store.diffCache.size, 0);

  // Subsequent correct response for Parent 1 succeeds and caches.
  responseForCall = {
    host: 'local_desktop', repo_id: 'repo-alpha', repository: 'lantern/shared-label',
    sha, tree_sha: tree, parent_sha: p1, parents: [p1, p2], comparison: 'first_parent',
    offset: 0, path: 'pkg/a.go', total_lines: 6,
    diff: 'diff --git a/pkg/a.go b/pkg/a.go\n--- a/pkg/a.go\n+++ b/pkg/a.go\n@@ -1,1 +1,1 @@\n-old\n+alpha_p1',
  };
  const goodP1 = await store.fetchDiff(sha, { parentSha: p1, treeSha: tree, path: 'pkg/a.go' });
  assert.equal(goodP1.error, undefined);
  assert.equal(goodP1.parent_sha, p1);
  assert.equal(store.diffCache.size, 1);

  // Merge commit Parent 2 MUST succeed with its own distinct patch (not falsely rejected by first-parent index).
  responseForCall = {
    host: 'local_desktop', repo_id: 'repo-alpha', repository: 'lantern/shared-label',
    sha, tree_sha: tree, parent_sha: p2, parents: [p1, p2], comparison: 'selected_parent',
    offset: 0, path: 'pkg/a.go', total_lines: 6,
    diff: 'diff --git a/pkg/a.go b/pkg/a.go\n--- a/pkg/a.go\n+++ b/pkg/a.go\n@@ -1,1 +1,1 @@\n-side\n+alpha_p2',
  };
  const goodP2 = await store.fetchDiff(sha, { parentSha: p2, treeSha: tree, path: 'pkg/a.go' });
  assert.equal(goodP2.error, undefined);
  assert.equal(goodP2.parent_sha, p2);
  assert.equal(goodP2.comparison, 'selected_parent');

  // Explicit root commit comparison works when commit has no parents, and rejects mismatched parent_sha.
  const rootSha = '0'.repeat(40);
  const rootTree = 'd'.repeat(40);
  responseForCall = {
    host: 'local_desktop', repo_id: 'repo-alpha', repository: 'lantern/shared-label',
    sha: rootSha, tree_sha: rootTree, parent_sha: '', parents: [], comparison: 'root',
    offset: 0, path: '', total_lines: 5,
    diff: 'diff --git a/init.go b/init.go\n--- /dev/null\n+++ b/init.go\n@@ -0,0 +1,1 @@\n+package init',
  };
  const rootOk = await store.fetchDiff(rootSha, { parentSha: '', treeSha: rootTree });
  assert.equal(rootOk.error, undefined);
  assert.equal(rootOk.comparison, 'root');

  // Revoking access (account scope change) invalidates warm cache and blocks delayed response from repopulating cache.
  const delayedResponse = { ...goodP1 };
  responseForCall = () => new Promise((resolve) => { pendingResolve = () => resolve(delayedResponse); });
  store.diffCache.clear();
  const pendingRead = store.fetchDiff(sha, { parentSha: p1, treeSha: tree, path: 'pkg/a.go' });
  store.setAccountScope('revoked-or-switched-account');
  pendingResolve();
  const afterRevoke = await pendingRead;
  assert.equal(afterRevoke.superseded, true);
  assert.equal(store.diffCache.size, 0, 'delayed response after access revocation must not repopulate cache');

  // Historical selection remains usable after branch HEAD advances to head2.
  store.model = {
    ...store.model,
    headSha: head2,
    contributions: [
      { source_rev: head2, parent_sha: sha, parents: [sha], tree_sha: 'f'.repeat(40) },
      { source_rev: sha, parent_sha: p1, parents: [p1, p2], tree_sha: tree },
    ],
  };
  responseForCall = goodP1;
  const historicalStillOk = await store.fetchDiff(sha, { parentSha: p1, treeSha: tree, path: 'pkg/a.go' });
  assert.equal(historicalStillOk.error, undefined);
  assert.equal(historicalStillOk.sha, sha);
  assert.equal(historicalStillOk.parent_sha, p1);
});

test('issue #9: traverse rows 199-201 in both directions, reject missing continuation and swapped sides, bound cache/requests/cancellation, and zero reads when source disabled', async () => {
  const sha = '9'.repeat(40);
  const parent = '8'.repeat(40);
  const tree = '7'.repeat(40);

  // Build synthetic >200-row diff with split hunk across 199/200/201, long line, blank line, missing final newline, and rename.
  const diffLines = [
    'diff --git a/old_name.go b/new_name.go',
    'similarity index 80%',
    'rename from old_name.go',
    'rename to new_name.go',
    '--- a/old_name.go',
    '+++ b/new_name.go',
    '@@ -1,210 +1,210 @@',
  ];
  for (let i = 1; i <= 210; i++) {
    if (i === 198) diffLines.push(' '); // blank context line
    else if (i === 199) diffLines.push('+' + 'L'.repeat(4096)); // long line at row ~200
    else if (i === 200) diffLines.push('-old_row_200');
    else if (i === 201) diffLines.push('+new_row_201');
    else diffLines.push(' context_' + i);
  }
  diffLines.push('\\ No newline at end of file');

  // Compute exact continuation at offset 200.
  const fullParsed = parseComparison({ diff: diffLines.join('\n') });
  const page0Text = diffLines.slice(0, 200).join('\n');
  const page1Text = diffLines.slice(200).join('\n');
  // Compute old_line / new_line entering row 200 (index 200):
  let cOld = 1, cNew = 1;
  for (const ln of diffLines.slice(7, 200)) {
    if (ln.startsWith(' ') || ln.startsWith('-')) cOld++;
    if (ln.startsWith(' ') || ln.startsWith('+')) cNew++;
  }

  // Missing continuation at offset 200 MUST throw / be rejected.
  assert.throws(
    () => parseComparison({ offset: 200, diff: page1Text }),
    /Missing comparison continuation/,
  );

  // Swapped sides MUST be rejected.
  assert.throws(
    () => parseComparison({ diff: 'diff --git a/x b/x\n--- b/x\n+++ a/x\n@@ -1,1 +1,1 @@\n-a\n+b' }),
    /Swapped comparison file headers/,
  );
  assert.throws(
    () => parseComparison({ diff: '@@ +1,1 -1,1 @@\n-a\n+b' }),
    /Swapped comparison hunk sides/,
  );

  // Valid page 0 and page 200 match exact line numbers & rename paths across 199, 200, 201!
  const p0Rows = parseComparison({ offset: 0, diff: page0Text });
  const p1Rows = parseComparison({
    offset: 200,
    old_line: cOld,
    new_line: cNew,
    old_path: 'old_name.go',
    new_path: 'new_name.go',
    hunk: '@@ -1,210 +1,210 @@',
    diff: page1Text,
  });
  assert.equal(p0Rows[198].gutter, fullParsed[198].gutter);
  assert.equal(p0Rows[199].gutter, fullParsed[199].gutter);
  assert.equal(p1Rows[0].gutter, fullParsed[200].gutter);
  assert.equal(p1Rows[0].oldPath, 'old_name.go');
  assert.equal(p1Rows[0].newPath, 'new_name.go');
  assert.equal(p1Rows[0].hunk, '@@ -1,210 +1,210 @@');
  assert.equal(p1Rows.at(-1).line, '\\ No newline at end of file');
  assert.equal(p1Rows.at(-1).gutter, '');

  // Exercise store pagination, cancellation, cache cap (max 8 entries), and rejection of missing continuation / swapped sides.
  let requests = 0;
  let abortedSignals = 0;
  let mode = 'good';
  const store = new WorkspaceStore({
    initialRepo: 'repo-large',
    adapter: {
      id: 'local_desktop',
      fetchCommitDiff: async ({ offset, signal }) => {
        requests++;
        if (signal) signal.addEventListener('abort', () => { abortedSignals++; });
        if (mode === 'missing_cont') {
          return {
            repo_id: 'repo-large', sha, tree_sha: tree, parent_sha: parent,
            comparison: 'first_parent', offset, diff: page1Text, total_lines: diffLines.length,
          };
        }
        if (mode === 'swapped_sides') {
          return {
            repo_id: 'repo-large', sha, tree_sha: tree, parent_sha: parent,
            comparison: 'first_parent', offset: 0, diff: '--- b/x\n+++ a/x\n@@ -1,1 +1,1 @@\n-a\n+b', total_lines: 5,
          };
        }
        if (mode === 'slow') {
          return new Promise((resolve, reject) => {
            signal?.addEventListener('abort', () => {
              const err = new Error('aborted'); err.name = 'AbortError'; reject(err);
            });
          });
        }
        const slice = offset === 0 ? page0Text : page1Text;
        return {
          repo_id: 'repo-large', sha, tree_sha: tree, parent_sha: parent,
          comparison: 'first_parent', offset,
          next_offset: offset === 0 ? 200 : undefined,
          truncated: offset === 0,
          old_line: offset === 0 ? 0 : cOld,
          new_line: offset === 0 ? 0 : cNew,
          old_path: offset === 0 ? '' : 'old_name.go',
          new_path: offset === 0 ? '' : 'new_name.go',
          hunk: offset === 0 ? '' : '@@ -1,210 +1,210 @@',
          total_lines: diffLines.length,
          diff: slice,
        };
      },
    },
  });

  // Missing continuation and swapped sides rejected by store BEFORE caching.
  mode = 'missing_cont';
  assert.ok((await store.fetchDiff(sha, { parentSha: parent, treeSha: tree, offset: 200 })).error);
  assert.equal(store.diffCache.size, 0);

  mode = 'swapped_sides';
  assert.ok((await store.fetchDiff(sha, { parentSha: parent, treeSha: tree, offset: 0 })).error);
  assert.equal(store.diffCache.size, 0);

  // Forward 0 -> 200 -> backward 0 (warm cache hit = 0 extra requests!).
  mode = 'good';
  const beforeReqs = requests;
  const r0 = await store.fetchDiff(sha, { parentSha: parent, treeSha: tree, offset: 0 });
  const r200 = await store.fetchDiff(sha, { parentSha: parent, treeSha: tree, offset: 200 });
  const r0Again = await store.fetchDiff(sha, { parentSha: parent, treeSha: tree, offset: 0 });
  assert.equal(r0.error, undefined);
  assert.equal(r200.error, undefined);
  assert.equal(r0Again.diff, r0.diff);
  assert.equal(requests - beforeReqs, 2, 'returning to cached page 0 must not issue an extra request');

  // Cancellation on rapid page switch via AbortController.
  mode = 'slow';
  const ac = new AbortController();
  const slowReq = store.fetchDiff(sha, { parentSha: parent, treeSha: tree, offset: 400, signal: ac.signal });
  ac.abort();
  const cancelled = await slowReq;
  assert.equal(cancelled.superseded, true);
  assert.ok(abortedSignals >= 1);

  // Cache stays bounded to <= 8 entries even across 12 distinct pages (constant 200-row page size).
  mode = 'good';
  for (let i = 0; i < 12; i++) {
    const off = i * 200;
    await store.fetchDiff(sha, { parentSha: parent, treeSha: tree, offset: off });
  }
  assert.ok(store.diffCache.size <= 8, 'diffCache must remain bounded to <= 8 pages');

  // Source-disabled (sourceFree) view MUST make ZERO patch requests.
  let disabledCalls = 0;
  const disabledStore = new WorkspaceStore({
    initialRepo: 'repo-disabled',
    adapter: { sourceFree: true, fetchCommitDiff: async () => { disabledCalls++; return {}; } },
  });
  const blocked = await disabledStore.fetchDiff(sha, { parentSha: parent, treeSha: tree, offset: 0 });
  assert.ok(blocked.error);
  assert.equal(disabledCalls, 0);
});
