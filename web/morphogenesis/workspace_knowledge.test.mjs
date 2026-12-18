import test from 'node:test';
import assert from 'node:assert/strict';

import {
  KNOWLEDGE_ARTIFACT_KINDS,
  projectInstitutionalLearningApplicability,
} from './workspace_substrate.js';

test('institutional learning projection distinguishes kinds, supersession, scope, and never infers authority from prominence', () => {
  assert.ok(KNOWLEDGE_ARTIFACT_KINDS.includes('reusable_lesson'));
  assert.ok(KNOWLEDGE_ARTIFACT_KINDS.includes('binding_policy'));

  const projected = projectInstitutionalLearningApplicability([
    {
      id: 'lesson_1',
      kind: 'reusable_lesson',
      authority: 'evidence_backed',
      origin_revision: 'rev0',
      scope_components: ['internal/scene'],
      evidence_refs: ['proof:1'],
    },
    {
      id: 'policy_old',
      kind: 'binding_policy',
      authority: 'canonical',
      superseded_by: 'policy_new',
      scope_components: ['internal/scene'],
    },
    {
      id: 'conv_other',
      kind: 'approved_convention',
      authority: 'approved',
      scope_components: ['internal/server'],
    },
  ], { componentId: 'internal/scene', activeRevision: 'rev1' });

  assert.equal(projected[0].applicability_status, 'applicable');
  assert.equal(projected[0].inferred_from_prominence, false);
  assert.equal(projected[1].applicability_status, 'superseded');
  assert.equal(projected[1].superseded_by, 'policy_new');
  assert.equal(projected[2].applicability_status, 'out_of_scope');
});

test('institutional learning projection preserves unknown kind, rejects malformed evidence refs, and flags contradictions', () => {
  const projected = projectInstitutionalLearningApplicability([
    {
      id: 'lesson_unknown_kind',
      kind: 'fabricated_kind',
      scope_components: ['internal/scene'],
      evidence_refs: [null, false, {}, ' ', 'proof:valid'],
    },
    {
      id: 'lesson_contradicted',
      kind: 'reusable_lesson',
      scope_components: ['internal/scene'],
      contradictions: [null, ' ', 'contradicts ADR-12'],
    },
  ], { componentId: 'internal/scene', activeRevision: 'rev1' });

  assert.equal(projected[0].kind, 'unknown');
  assert.deepEqual(projected[0].evidence_refs, ['proof:valid']);
  assert.equal(projected[0].rejected_evidence_count, 4);
  assert.equal(projected[1].applicability_status, 'contradicted');
  assert.deepEqual(projected[1].contradictions, ['contradicts ADR-12']);
});
