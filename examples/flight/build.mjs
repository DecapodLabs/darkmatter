// Build an offline example. Adapt a temporary copy of the renderer only.
// The shipping client, its keyboard shortcuts and its embedded assets are unchanged.
import { build } from 'esbuild';
import { readFileSync, writeFileSync, mkdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
const root = fileURLToPath(new URL('./', import.meta.url));
const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
function insert(source, original, replacement) {
  if (source.split(original).length !== 2)
    throw new Error('Flight needs a renderer compatibility review near ' + original.trim());
  return source.replace(original, () => replacement);
}
function flightHooks(source) {
  source = insert(
    source,
    '    updateCameraMatrices(dt);',
    '    options.move(cam,dt);\n    updateCameraMatrices(dt);',
  );
  source = insert(
    source,
    '    renderHud(timeSec);\n\n    rafId',
    '    renderHud(timeSec);\n    options.after(cam,cssW,cssH);\n\n    rafId',
  );
  return insert(
    source,
    '    getCameraPose,',
    `
    fly(pos, dist) {
      cam.tTarget = [...pos];
      cam.tDist = dist;
      cam.vTarget = [0,0,0];
      cam.vDist = 0;
      if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) snapCamera();
    },
    points() {
      return Array.from(inspectionGeometry, ([id, g]) => {
        const pos = pickWorldPos.get(g.pickId) || g.origin;
        return {id, pos, rec:store.registry.resolve(g.pickId), ...projectPoint(pos,cam.viewProj,cssW,cssH)};
      });
    },
    getCameraPose,`,
  );
}
const result = await build({
  absWorkingDir: root,
  entryPoints: ['flight.js'],
  bundle: true,
  format: 'iife',
  write: false,
  minify: true,
  plugins: [
    {
      name: 'flight-study',
      setup(ctx) {
        ctx.onLoad({ filter: /workspace_mesh3d\.js$/ }, (args) => ({
          contents: flightHooks(readFileSync(args.path, 'utf8')),
          loader: 'js',
        }));
      },
    },
  ],
});
const html = insert(
  insert(read('index.html'), '<!--STYLE-->', '<style>' + read('flight.css') + '</style>'),
  '<!--SCRIPT-->',
  '<script>' + result.outputFiles[0].text.replace(/<\/script/gi, '<\\/script') + '</script>',
);
const notices = ['LICENSE', 'THIRD_PARTY_NOTICES.md']
  .map((n) => read('../../' + n))
  .join('\n')
  .replaceAll('-->', '-- >');
mkdirSync(new URL('../../dist/', import.meta.url), { recursive: true });
writeFileSync(
  new URL('../../dist/Darkmatter-Flight.html', import.meta.url),
  html + '\n<!--\n' + notices + '\n-->\n',
);
