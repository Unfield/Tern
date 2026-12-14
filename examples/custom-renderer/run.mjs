import fs from 'node:fs';
// Runs the bundle in Node: node --conditions=svelte-custom-renderer run.mjs
import { performance } from 'node:perf_hooks';
await import('./dist/app/app.js');
const { app } = globalThis;
const props = JSON.stringify({ title: 'Heute', tasks: [{ id: 1, title: 'Release v1.30', done: false }, { id: 2, title: 'ADR schreiben', done: true }, { id: 3, title: 'Spike', done: false }] });
let t = performance.now();
app.mount(props);
console.log(`mount ${(performance.now() - t).toFixed(2)} ms`);
console.log(app.text());
const clicks = ['t1', 'filter', 't3', 'add', 'filter', 'clear'];
for (const id of clicks) {
	t = performance.now();
	app.click(id);
	console.log(`\nclick #${id} (${(performance.now() - t).toFixed(3)} ms)\n${app.text()}`);
}
console.log('\nnative:', app.native());
fs.writeFileSync(new URL('./dist/want.txt', import.meta.url), app.text() + '\n' + app.native());
console.log('stats:', app.stats());
console.log('after unmount, nodes left:', app.unmount());
// Warm loop, on a fresh mount.
app.mount(props);
t = performance.now();
for (let i = 0; i < 200; i++) app.click('t1');
console.log(`click warm ${((performance.now() - t) / 200 * 1000).toFixed(1)} µs`);
