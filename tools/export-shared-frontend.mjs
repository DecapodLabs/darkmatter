#!/usr/bin/env node







import crypto from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

import {
  SUPERSTRUCTURE_ENGINE_CONTRACT,
  SUPERSTRUCTURE_VERSION,
} from '../web/morphogenesis/webgl2_engine.js';

export const MANIFEST_FILENAME = 'darkmatter-superstructure-manifest.json';
export const MANIFEST_SCHEMA_VERSION = 'darkmatter.shared_frontend.manifest.v1';

export const SHARED_FRONTEND_ALLOWLIST = Object.freeze([
  'topology_layout.js',
  'spatial_query.js',
  'reasoning_algebra.js',
  'reasoning_program.js',
  'design_space.js',
  'split_comparator.js',
  'morphogenesis.js',
  'webgl2_engine.js',
  'superstructure_controller.js',
  'preview_adapter.js',
  'superstructure.css',
  'workspace_substrate.js',
  'workspace_mesh3d.js',
  'workspace_planar.js',
  'workspace_amnion.js',
  'workspace_shell.js',
  'workspace.css',
]);

const FORBIDDEN_PATTERNS = Object.freeze([
  { id: 'unsafe_innerHTML', re: /\binnerHTML\b/ },
  { id: 'unsafe_outerHTML', re: /\bouterHTML\b/ },
  { id: 'unsafe_insertAdjacentHTML', re: /\binsertAdjacentHTML\b/ },
  { id: 'unsafe_document_write', re: /\bdocument\.write\s*\(/ },
  { id: 'unsafe_eval', re: /\beval\s*\(/ },
  { id: 'unsafe_new_Function', re: /\bnew\s+Function\s*\(/ },
  { id: 'unsafe_localStorage', re: /\blocalStorage\b/ },
  { id: 'unsafe_serviceWorker', re: /\bserviceWorker\b/ },
  { id: 'external_url', re: /https?:\/\//i },
  { id: 'em_dash_u2014', re: /\u2014/ },
  { id: 'confidential_repo_locator', re: /DecapodLabs\/darkmatter/i },
  { id: 'confidential_author', re: /[a-z0-9_.+-]+@(?![a-z0-9.-]+\.invalid\b)[a-z0-9.-]+\.[a-z]{2,}|\/Users\/[^/]+\/|\/home\/[^/]+\//i },
  { id: 'confidential_supabase', re: /supabase/i },
  { id: 'confidential_cloudflare', re: /cloudflare/i },
  { id: 'confidential_free_tier', re: /free-tier/i },
  { id: 'confidential_propodus', re: /propodus/i },
  { id: 'confidential_darkmatter_path', re: /\b[a-z0-9_-]+\/darkmatter\b/i },
  { id: 'confidential_economic_model', re: /\b(?:gross\s+margin|contribution\s+margin|profitability\s+model|marginal\s+cost|cost_basis_status|conservative_unverified|\d{4}_\d{2}_\d{2}_econ|fixed\s+infrastructure\s+(?:cost|expenditure)|break[- ]even\s+(?:unit|threshold|cohort)|unit\s+economics)\b/i },
  { id: 'forbidden_api_route', re: /\/api\// },
  { id: 'forbidden_amnion_ui_ref', re: /\/amnion-ui\.js/ },
  { id: 'forbidden_cli_command', re: /\bdecapod\s+(todo|workspace|session|validate|govern|rpc\s+--op|init)\b/ },
]);

export function auditSharedFrontendFile(filename, content) {
  const findings = [];
  const text = String(content ?? '');

  const restrictedIdentity = '5b745165ad920154a711fb9c6e783007e0b9f80784e9affecaf27b776e8c7ac3';
  for (const token of new Set(text.toLowerCase().match(/[a-z0-9-]{10,}/g) ?? [])) {
    if (crypto.createHash('sha256').update(token).digest('hex') === restrictedIdentity) {
      findings.push(`${filename}: restricted account identifier`);
      break;
    }
  }

  for (const rule of FORBIDDEN_PATTERNS) {
    if (rule.re.test(text)) {
      findings.push(`${filename}: forbidden pattern [${rule.id}]`);
    }
  }

  if (filename.endsWith('.js')) {
    const staticImportRe = /(?:^|\n)\s*import\s+(?:[^'"]*?\s+from\s+)?['"]([^'"]+)['"]/g;
    let m;
    while ((m = staticImportRe.exec(text)) !== null) {
      const spec = m[1];
      if (!spec.startsWith('./') || !spec.endsWith('.js') || spec.includes('..')) {
        findings.push(`${filename}: non-relative or disallowed import specifier "${spec}"`);
      }
    }
    const dynamicImportRe = /\bimport\s*\(\s*['"]([^'"]+)['"]\s*\)/g;
    while ((m = dynamicImportRe.exec(text)) !== null) {
      const spec = m[1];
      if (!spec.startsWith('./') || !spec.endsWith('.js') || spec.includes('..')) {
        findings.push(`${filename}: non-relative dynamic import specifier "${spec}"`);
      }
    }
  }

  if (filename === 'webgl2_engine.js') {
    if (!text.includes('export const SUPERSTRUCTURE_ENGINE_CONTRACT')) {
      findings.push('webgl2_engine.js: missing export SUPERSTRUCTURE_ENGINE_CONTRACT');
    }
    if (!text.includes('export const SUPERSTRUCTURE_VERSION')) {
      findings.push('webgl2_engine.js: missing export SUPERSTRUCTURE_VERSION');
    }
    if (!text.includes('darkmatter.superstructure.webgl2.pbr.v1')) {
      findings.push('webgl2_engine.js: missing engine_id darkmatter.superstructure.webgl2.pbr.v1');
    }
  }

  return { ok: findings.length === 0, findings };
}

function resolveGitHead(repoRoot) {
  try {
    return execFileSync('git', ['rev-parse', 'HEAD'], { cwd: repoRoot, encoding: 'utf8' }).trim();
  } catch (_) {
    return 'unknown';
  }
}

export function exportSharedFrontend({
  repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..'),
  outDir = null,
  sourceCommit = null,
  writeFiles = true,
} = {}) {
  const srcDir = path.join(repoRoot, 'web', 'morphogenesis');
  const resolvedOutDir = outDir ? path.resolve(outDir) : path.join(repoRoot, 'dist', 'shared-frontend');
  const commit = sourceCommit || resolveGitHead(repoRoot);

  const buffers = new Map();
  const allFindings = [];
  const filesMeta = {};

  for (const filename of SHARED_FRONTEND_ALLOWLIST) {
    const srcPath = path.join(srcDir, filename);
    if (!fs.existsSync(srcPath)) {
      allFindings.push(`${filename}: missing required allowlisted source file`);
      continue;
    }
    const buf = fs.readFileSync(srcPath);
    const text = buf.toString('utf8');
    const audit = auditSharedFrontendFile(filename, text);
    if (!audit.ok) {
      allFindings.push(...audit.findings);
      continue;
    }
    const sha256 = crypto.createHash('sha256').update(buf).digest('hex');
    buffers.set(filename, buf);
    filesMeta[filename] = {
      sha256,
      bytes: buf.length,
    };
  }

  if (allFindings.length > 0) {
    const err = new Error(`Shared frontend export blocked by fail-closed audit:\n- ${allFindings.join('\n- ')}`);
    err.findings = allFindings;
    throw err;
  }

  const manifest = {
    schema_version: MANIFEST_SCHEMA_VERSION,
    darkmatter_version: SUPERSTRUCTURE_VERSION,
    source_commit: commit,
    engine_contract: {
      schema_version: SUPERSTRUCTURE_ENGINE_CONTRACT.schema_version,
      engine_id: SUPERSTRUCTURE_ENGINE_CONTRACT.engine_id,
      renderer_family: SUPERSTRUCTURE_ENGINE_CONTRACT.renderer_family,
      min_version: SUPERSTRUCTURE_ENGINE_CONTRACT.min_version,
      capabilities: [...SUPERSTRUCTURE_ENGINE_CONTRACT.capabilities],
    },
    allowlist: [...SHARED_FRONTEND_ALLOWLIST],
    files: filesMeta,
  };

  const manifestJson = JSON.stringify(manifest, null, 2) + '\n';
  const manifestSha256 = crypto.createHash('sha256').update(manifestJson, 'utf8').digest('hex');

  if (writeFiles) {
    fs.mkdirSync(resolvedOutDir, { recursive: true });
    for (const [filename, buf] of buffers.entries()) {
      fs.writeFileSync(path.join(resolvedOutDir, filename), buf);
    }
    fs.writeFileSync(path.join(resolvedOutDir, MANIFEST_FILENAME), manifestJson, 'utf8');
  }

  return {
    status: 'ok',
    outDir: resolvedOutDir,
    manifestPath: path.join(resolvedOutDir, MANIFEST_FILENAME),
    manifestSha256,
    manifest,
  };
}

function parseCliArgs(argv) {
  let outDir = null;
  let sourceCommit = null;
  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === '--out-dir' && argv[i + 1]) {
      outDir = argv[i + 1];
      i += 1;
    } else if (arg.startsWith('--out-dir=')) {
      outDir = arg.slice('--out-dir='.length);
    } else if (arg === '--source-commit' && argv[i + 1]) {
      sourceCommit = argv[i + 1];
      i += 1;
    } else if (arg.startsWith('--source-commit=')) {
      sourceCommit = arg.slice('--source-commit='.length);
    }
  }
  return { outDir, sourceCommit };
}

const isMain = process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url);
if (isMain) {
  try {
    const { outDir, sourceCommit } = parseCliArgs(process.argv.slice(2));
    const res = exportSharedFrontend({ outDir, sourceCommit, writeFiles: true });
    process.stdout.write(JSON.stringify({
      status: res.status,
      outDir: res.outDir,
      manifestPath: res.manifestPath,
      manifestSha256: res.manifestSha256,
      darkmatter_version: res.manifest.darkmatter_version,
      source_commit: res.manifest.source_commit,
      fileCount: Object.keys(res.manifest.files).length,
      files: res.manifest.files,
    }, null, 2) + '\n');
  } catch (err) {
    process.stderr.write(`${err?.message || String(err)}\n`);
    process.exit(1);
  }
}
