import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { compile, preprocess } from 'svelte/compiler';
import { afterAll, describe, expect, it } from 'vitest';
import { NativeBindError, nativeBind, rewriteBinds } from './bind.js';
import { rendererPath } from './build.js';

const E = '__tern_e';

describe('native bind: rewrite', () => {
	it('leaves a component without form bindings alone', () => {
		expect(rewriteBinds('<input value={x} />')).toBeNull();
		expect(rewriteBinds('<div bind:clientWidth={w}></div>')).toBeNull();
		expect(rewriteBinds('<input bind:this={el} />')).toBeNull();
		expect(rewriteBinds('<Field bind:value={x} />')).toBeNull();
	});

	it('bind:value on input and textarea listens to input', () => {
		expect(rewriteBinds('<input bind:value={name} />')).toBe(`<input value={name} oninput={(${E}) => { name = ${E}.target.value; }} />`);
		expect(rewriteBinds('<textarea bind:value={note.body}></textarea>')).toBe(
			`<textarea value={note.body} oninput={(${E}) => { note.body = ${E}.target.value; }}></textarea>`,
		);
	});

	it('bind:value is short for bind:value={value}', () => {
		expect(rewriteBinds('<input bind:value />')).toBe(`<input value={value} oninput={(${E}) => { value = ${E}.target.value; }} />`);
	});

	it('bind:value on select listens to change', () => {
		expect(rewriteBinds('<select bind:value={c}><option>a</option></select>')).toBe(
			`<select value={c} onchange={(${E}) => { c = ${E}.target.value; }}><option>a</option></select>`,
		);
	});

	it('reads a number from type number and range', () => {
		for (const type of ['number', 'range']) {
			expect(rewriteBinds(`<input type="${type}" bind:value={n} />`)).toBe(
				`<input type="${type}" value={n} oninput={(${E}) => { n = ${E}.target.value === '' ? null : +${E}.target.value; }} />`,
			);
		}
	});

	it('bind:checked listens to change', () => {
		expect(rewriteBinds('<input type="checkbox" bind:checked={todo.done} />')).toBe(
			`<input type="checkbox" checked={todo.done} onchange={(${E}) => { todo.done = ${E}.target.checked; }} />`,
		);
	});

	it('bind:files listens to change', () => {
		expect(rewriteBinds('<input type="file" accept="image/*" bind:files={photos} />')).toBe(
			`<input type="file" accept="image/*"  onchange={(${E}) => { photos = ${E}.target.files; }} />`,
		);
	});

	it('bind:group on radios and checkboxes', () => {
		expect(rewriteBinds('<input type="radio" value="a" bind:group={pick} />')).toBe(
			`<input type="radio" value="a" checked={pick === "a"} onchange={(${E}) => { if (${E}.target.checked) pick = "a"; }} />`,
		);
		expect(rewriteBinds('<input type="checkbox" value={tag.id} bind:group={tags} />')).toBe(
			`<input type="checkbox" value={tag.id} checked={tags.includes((tag.id))} onchange={(${E}) => { tags = ${E}.target.checked ? [...tags, (tag.id)] : tags.filter((__tern_v) => __tern_v !== (tag.id)); }} />`,
		);
	});

	it('runs an existing handler after the assignment', () => {
		expect(rewriteBinds('<input oninput={save} bind:value={x} />')).toBe(`<input oninput={(${E}) => { x = ${E}.target.value; (save)?.(${E}); }} value={x} />`);
		expect(rewriteBinds('<input bind:value={x} {oninput} />')).toBe(`<input value={x} oninput={(${E}) => { x = ${E}.target.value; (oninput)?.(${E}); }} />`);
		expect(rewriteBinds('<input type="checkbox" bind:checked={c} onchange={(e) => log(e)} />')).toBe(
			`<input type="checkbox" checked={c} onchange={(${E}) => { c = ${E}.target.checked; ((e) => log(e))?.(${E}); }} />`,
		);
	});

	it('supports function bindings', () => {
		expect(rewriteBinds('<input bind:value={() => v, (x) => (v = x.trim())} />')).toBe(
			`<input value={(() => v)()} oninput={(${E}) => { ((x) => (v = x.trim()))(${E}.target.value); }} />`,
		);
	});

	it('rewrites inside blocks and keeps TypeScript and styles', () => {
		const src = `<script lang="ts">
	let todos: { done: boolean }[] = $state([]);
</script>

{#each todos as todo (todo)}
	{#if todo}<input type="checkbox" bind:checked={todo.done} />{/if}
{/each}

<style lang="scss">
	.a { .b { color: red; } }
</style>`;
		const out = rewriteBinds(src)!;
		expect(out).toContain(`checked={todo.done} onchange={(${E}) => { todo.done = ${E}.target.checked; }}`);
		expect(out).toContain('let todos: { done: boolean }[] = $state([]);');
		expect(out).toContain('.a { .b { color: red; } }');
	});

	it('binds a multiple select to an array of the selected values', () => {
		const out = rewriteBinds('<select multiple bind:value={xs}></select>')!;
		expect(out).toContain('value={xs}');
		expect(out).toContain('Array.from(');
		expect(out).toContain('.target.selectedOptions');
		expect(out).toContain('onchange=');
	});

	it('reports bindings it cannot rewrite, with their position', () => {
		expect(() => rewriteBinds('<input type="radio" bind:group={g} />', 'A.svelte')).toThrow(NativeBindError);
		expect(() => rewriteBinds('<input type="radio" bind:group={g} />', 'A.svelte')).toThrow(/A\.svelte:1:21: bind:group needs a value/);
		expect(() => rewriteBinds('<p></p>\n<input type={t} value="a" bind:group={g} />')).toThrow(/:2:27: bind:group needs <input type="radio">/);
		expect(() => rewriteBinds('<input type="radio" value="a{b}" bind:group={g} />')).toThrow(/needs a value/);
		expect(() => rewriteBinds('<input bind:value={x} oninput="go()" />')).toThrow(/oninput must be a \{handler\}/);
	});
});

// A component with every kind of binding the rewrite handles.
const fixture = `<script lang="ts">
	let text: string = $state('');
	let count: number | null = $state(0);
	let done = $state(false);
	let color = $state('red');
	let tags: string[] = $state([]);
	let log: string[] = $state([]);
	let todos = $state([{ title: 'a', done: false }]);
</script>

<input class="text" bind:value={text} oninput={() => log.push('input')} />
<input class="count" type="number" bind:value={count} />
<input class="done" type="checkbox" bind:checked={done} />
<input class="red" type="radio" value="red" bind:group={color} />
<input class="blue" type="radio" value="blue" bind:group={color} />
<input class="x" type="checkbox" value="x" bind:group={tags} />
<input class="y" type="checkbox" value="y" bind:group={tags} />
{#each todos as todo}
	<input class="todo" type="checkbox" bind:checked={todo.done} />
{/each}
<p class="out">{JSON.stringify({ text, count, done, color, tags, log, todos })}</p>
`;

describe('native bind: compiling', () => {
	const renderer = rendererPath();

	it('compiles for the custom renderer only after the rewrite', async () => {
		expect(() => compile(fixture, { filename: 'Fixture.svelte', experimental: { customRenderer: renderer } })).toThrow(/bind:.*customRenderer/s);
		const { code } = await preprocess(fixture, [nativeBind()], { filename: 'Fixture.svelte' });
		expect(code).not.toContain('bind:');
		const js = compile(code, { filename: 'Fixture.svelte', experimental: { customRenderer: renderer } }).js.code;
		expect(js).toContain(`import $renderer from '${renderer}'`);
	});

	it('the same component compiles unchanged for the web', () => {
		const js = compile(fixture, { filename: 'Fixture.svelte' }).js.code;
		expect(js).toContain('bind_value');
		expect(js).toContain('bind_group');
	});
});

// Runs the rewritten component with the native renderer in a Node process
// resolving the svelte-custom-renderer condition, as the native build does.
describe('native bind: behavior', () => {
	const pkg = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
	const dir = fs.mkdtempSync(path.join(pkg, 'node_modules', '.tern-native-bind-'));
	afterAll(() => fs.rmSync(dir, { recursive: true, force: true }));

	it('updates the bound state from events', async () => {
		const renderer = rendererPath();
		const { code } = await preprocess(fixture, [nativeBind()], { filename: 'Fixture.svelte' });
		const js = compile(code, { filename: 'Fixture.svelte', experimental: { customRenderer: renderer } }).js.code;
		fs.writeFileSync(path.join(dir, 'Fixture.js'), js);
		fs.writeFileSync(
			path.join(dir, 'run.js'),
			`import { mount, flushSync } from 'svelte';
import renderer, { dispatch } from ${JSON.stringify(renderer)};
import Fixture from './Fixture.js';

const root = renderer.createElement('body');
mount(Fixture, { target: root, renderer });
flushSync();
const all = [];
(function walk(n) { for (let c = n.first; c; c = c.next) { all.push(c); walk(c); } })(root);
const by = (cls) => all.find((n) => n.attrs.class === cls);
const out = () => JSON.parse(by('out').first.text);
const steps = {};
const send = (cls, type, detail) => { dispatch(by(cls).id, type, detail); flushSync(); };
steps.initial = { state: out(), red: by('red').checked, blue: by('blue').checked };
send('text', 'input', { value: 'abc' });
send('count', 'input', { value: '42' });
send('done', 'change', { checked: true });
send('blue', 'change', { checked: true });
send('y', 'change', { checked: true });
send('x', 'change', { checked: true });
send('y', 'change', { checked: false });
send('todo', 'change', { checked: true });
steps.after = { state: out(), text: by('text').value, red: by('red').checked, blue: by('blue').checked, x: by('x').checked, done: by('done').checked };
console.log(JSON.stringify(steps));
`,
		);
		// The renderer's sources import each other as './x.js', as the built
		// package does; from the sources, Node finds './x.ts' instead.
		fs.writeFileSync(
			path.join(dir, 'hooks.mjs'),
			`export async function resolve(specifier, context, next) {
	try {
		return await next(specifier, context);
	} catch (err) {
		if (specifier.startsWith('.') && specifier.endsWith('.js')) return next(specifier.slice(0, -3) + '.ts', context);
		throw err;
	}
}
`,
		);
		fs.writeFileSync(
			path.join(dir, 'register.mjs'),
			`import { register } from 'node:module';\nregister('./hooks.mjs', import.meta.url);\n`,
		);
		const stdout = execFileSync(
			process.execPath,
			['--conditions=svelte-custom-renderer', '--import', path.join(dir, 'register.mjs'), path.join(dir, 'run.js')],
			{ encoding: 'utf8' },
		);
		const steps = JSON.parse(stdout.trim().split('\n').at(-1)!);
		expect(steps.initial).toEqual({
			state: { text: '', count: 0, done: false, color: 'red', tags: [], log: [], todos: [{ title: 'a', done: false }] },
			red: true,
			blue: false,
		});
		expect(steps.after).toEqual({
			state: { text: 'abc', count: 42, done: true, color: 'blue', tags: ['x'], log: ['input'], todos: [{ title: 'a', done: true }] },
			text: 'abc',
			red: false,
			blue: true,
			x: true,
			done: true,
		});
	});
});

describe('native bind: source map', () => {
	it('maps the rewritten component back to its lines', async () => {
		const src = '<script>\n\tlet name = $state("");\n</script>\n\n<input bind:value={name} />\n<p>{name}</p>\n';
		const out = await preprocess(src, [nativeBind()], { filename: 'A.svelte' });
		const map = out.map as { sources: string[]; mappings: string };
		expect(map.sources).toEqual(['A.svelte']);
		// Every line of the component, before and after the rewritten one, is mapped.
		const lines = map.mappings.split(';');
		expect(lines.length).toBeGreaterThanOrEqual(6);
		expect(lines.slice(0, 6).every((l) => l !== '')).toBe(true);
		const c = compile(out.code, { filename: 'A.svelte', sourcemap: out.map as never });
		expect(c.js.map.sources).toEqual(['A.svelte']);
	});
});
