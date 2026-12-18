import test from 'node:test';
import assert from 'node:assert/strict';

import {
  PROGRAM_SCHEMA_VERSION,
  COUNTERFACTUAL_BANNER_TEXT,
  COUNTERFACTUAL_RECESS_Y,
  STAGE_FILAMENT_CAP,
  validateReasoningProgram,
  wendlandC2,
  buildWendlandKernelField,
  buildCounterfactualVisualOverlay,
  buildStageLineageFilaments,
  buildMFASCounterfactualProgram,
  buildArticulationFulcrumProgram,
} from './reasoning_program.js';

test('validateReasoningProgram enforces bounds, acyclicity, stratum safety, and explicit narrow', () => {

  const cyc = validateReasoningProgram({
    stratum: 'code_graph',
    stages: [
      { id: 'step_1', kind: 'expr', expr: { op: 'stage_ref', stage_id: 'step_2' } },
      { id: 'step_2', kind: 'expr', expr: { op: 'stage_ref', stage_id: 'step_1' } },
    ],
  });
  assert.equal(cyc.ok, false);
  assert.match(cyc.error, /cyclic/i);


  const mix = validateReasoningProgram({
    stratum: 'code_graph',
    stages: [
      { id: 'step_1', kind: 'expr', stratum: 'code_graph', expr: { op: 'entity', ids: ['a'] } },
      { id: 'step_2', kind: 'expr', stratum: 'full_graph', expr: { op: 'entity', ids: ['b'] } },
      {
        id: 'step_3',
        kind: 'expr',
        expr: {
          op: 'intersect',
          children: [
            { op: 'stage_ref', stage_id: 'step_1' },
            { op: 'stage_ref', stage_id: 'step_2' },
          ],
        },
      },
    ],
  });
  assert.equal(mix.ok, false);
  assert.match(mix.error, /stratum mismatch/i);


  const badCF = validateReasoningProgram({
    stratum: 'code_graph',
    stages: [
      { id: 'step_1', kind: 'counterfactual', perturbation: { op: 'omit_edge', from: 'a', to: 'b' } },
      {
        id: 'step_2',
        kind: 'expr',
        expr: {
          op: 'intersect',
          children: [
            { op: 'stage_ref', stage_id: 'step_1' },
            { op: 'entity', ids: ['a'] },
          ],
        },
      },
    ],
  });
  assert.equal(badCF.ok, false);
  assert.match(badCF.error, /EntitySet/);


  const valid = validateReasoningProgram({
    schema_version: PROGRAM_SCHEMA_VERSION,
    stratum: 'code_graph',
    stages: [
      { id: 'step_1', kind: 'surgical', surgical: { mode: 'mfas', max_k: 4 } },
      { id: 'step_2', kind: 'counterfactual', perturbation: { op: 'omit_edge', from: 'c', to: 'a' } },
      { id: 'step_3', kind: 'narrow', narrow: { stage_id: 'step_2', field: 'freed_from_scc' } },
      {
        id: 'step_4',
        kind: 'expr',
        expr: {
          op: 'intersect',
          children: [
            { op: 'stage_ref', stage_id: 'step_3' },
            { op: 'four_reality', state: 'observed_unproven' },
          ],
        },
      },
    ],
  });
  assert.equal(valid.ok, true);
  assert.deepEqual(valid.executionOrder, ['step_1', 'step_2', 'step_3', 'step_4']);
  assert.equal(valid.typesByStage.step_1.hypotheticalDerived, false);
  assert.equal(valid.typesByStage.step_2.kind, 'CounterfactualDelta');
  assert.equal(valid.typesByStage.step_3.hypotheticalDerived, true);
  assert.equal(valid.typesByStage.step_4.hypotheticalDerived, true);
});

test('Wendland C2 kernel compact support, counterfactual ghost overlay, and bounded stage filaments', () => {
  assert.equal(wendlandC2(0, 1.5), 1.0);
  assert.ok(wendlandC2(0.75, 1.5) > 0 && wendlandC2(0.75, 1.5) < 1);
  assert.equal(wendlandC2(1.5, 1.5), 0.0);
  assert.equal(wendlandC2(2.0, 1.5), 0.0);

  const field = buildWendlandKernelField([
    { id: 'a', x: 1.0, z: -0.5, weight: 0.8 },
    { id: 'b', x: -1.2, z: 0.4, weight: 0.4 },
  ], 1.65);
  assert.equal(field.count, 2);
  assert.equal(field.sigma, 1.65);
  assert.equal(field.packed[2], 1.0);
  assert.equal(field.packed[6], 0.5);

  const posMap = new Map([
    ['mod::a', [0, 0.5, 0]],
    ['mod::b', [1, 0.5, 0]],
    ['mod::c', [0.5, 0.5, 1]],
  ]);
  const overlay = buildCounterfactualVisualOverlay({
    epistemic_class: 'hypothetical_structural_perturbation_copy',
    removed_edges: [{ from: 'a', to: 'b' }],
    affected_modules: ['a', 'b'],
    delta: { delta_scc_count: -1 },
  }, posMap);
  assert.equal(overlay.bannerText, COUNTERFACTUAL_BANNER_TEXT);
  assert.equal(overlay.mutatesRepository, false);
  assert.equal(overlay.severedEdges.length, 1);
  assert.equal(overlay.shearCollars.length, 2);
  assert.equal(overlay.recessedPlinths.length, 2);
  assert.equal(overlay.recessedPlinths[0].recessY, COUNTERFACTUAL_RECESS_Y);


  const stages = [];
  for (let i = 1; i <= 8; i++) {
    stages.push({
      id: `step_${i}`,
      depends_on: i > 1 ? [`step_${i - 1}`] : [],
      result_ids: ['mod::a', 'mod::b'],
      hypothetical_derived: i >= 3,
    });
  }
  const filaments = buildStageLineageFilaments({ stages }, posMap);
  assert.equal(filaments.length, 7);
  assert.ok(filaments.length <= STAGE_FILAMENT_CAP);


  const mfasProg = buildMFASCounterfactualProgram({
    mfas: { sccs: [{ cut_edges: [{ from: 'src/error', to: 'src/budget' }, { from: 'src/error', to: 'src/contract' }] }] },
  });
  assert.equal(validateReasoningProgram(mfasProg).ok, true);

  const apProg = buildArticulationFulcrumProgram({
    articulation_and_bridges: { articulation_points: [{ module_id: 'src/core', cb_dir: 0 }] },
  });
  assert.equal(validateReasoningProgram(apProg).ok, true);
});
