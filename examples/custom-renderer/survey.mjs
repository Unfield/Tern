// Compiles every .svelte file in the repository for a custom renderer and
// counts what fails, by Svelte's error code: node survey.mjs
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { compile } from 'svelte/compiler';

const here = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(here, '../..');
const files = [];
const walk = (dir) => {
	for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
		if (['node_modules', 'dist', '.tern', '.git', '.claude', 'build', 'testdata'].includes(e.name) || e.name.startsWith('.')) continue;
		const p = path.join(dir, e.name);
		if (e.isDirectory()) walk(p);
		else if (e.name.endsWith('.svelte')) files.push(p);
	}
};
walk(root);
const byArea = {};
const byCode = {};
for (const f of files) {
	const rel = path.relative(root, f);
	const area = rel.startsWith('packages/tern/src/ui') ? 'Tern UI' : rel.startsWith('examples/') ? 'examples' : rel.startsWith('website/') ? 'tern.land' : 'other';
	const a = (byArea[area] ??= { total: 0, ok: 0 });
	a.total++;
	const source = fs.readFileSync(f, 'utf8');
	if (/<script[^>]*lang=["']go["']/.test(source)) {
		(byCode['goscript (skipped)'] ??= []).push(rel);
		continue;
	}
	try {
		compile(source, { filename: f, generate: 'client', experimental: { customRenderer: path.join(here, 'src/tree.js') } });
		a.ok++;
	} catch (e) {
		const code = e.code === 'incompatible_with_custom_renderer' ? e.message.split('\n')[0].replace(/ is not supported.*$/, '').slice(0, 70) : (e.code ?? 'other');
		(byCode[code] ??= []).push(rel);
	}
}
console.log('compiles for a custom renderer, by area:');
for (const [k, v] of Object.entries(byArea)) console.log(`  ${k}: ${v.ok} of ${v.total}`);
console.log('first error per failing file, by code:');
for (const [k, v] of Object.entries(byCode).sort((a, b) => b[1].length - a[1].length)) console.log(`  ${k}: ${v.length}  e.g. ${v.slice(0, 2).join(', ')}`);
