import { compile } from 'svelte/compiler';
import { describe, expect, it } from 'vitest';
import { rendererPath } from './build.js';
import { rewriteCompat } from './compat.js';

// What the custom renderer rejects becomes what it runs.
describe('rewriteCompat', () => {
	it('leaves a component without such markup alone', () => {
		expect(rewriteCompat('<p>{x}</p>')).toBeNull();
	});

	it('rewrites head, window, transitions, @html, on: and element bind:', () => {
		const src = [
			'<script>import { fade } from "svelte/transition"; let open = $state(true); let v = $state(""); let w = $state(0);</script>',
			'<svelte:head><title>Hi · App</title></svelte:head>',
			'<svelte:window onkeydown={() => {}} />',
			'{#if open}<p transition:fade>{@html "<b>bold</b>"}</p>{/if}',
			'<button on:click={() => (open = !open)}>Toggle</button>',
			'<input bind:value={v} />',
			'<div bind:clientWidth={w}></div>',
			'<style>p { color: red }</style>',
		].join('\n');
		const out = rewriteCompat(src)!;
		expect(out).toContain('<tern-head><title>Hi · App</title></tern-head>');
		expect(out).not.toMatch(/svelte:window|transition:|@html|on:click|bind:/);
		expect(out).toContain('onclick=');
		expect(out).toContain('value={v}');
		expect(out).toContain('<style>p { color: red }</style>');
		// The custom renderer rejects the source and compiles the result.
		const options = { filename: 'Fixture.svelte', experimental: { customRenderer: rendererPath() } };
		expect(() => compile(src, options)).toThrow();
		expect(() => compile(out, options)).not.toThrow();
	});
});
