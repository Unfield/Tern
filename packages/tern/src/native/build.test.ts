import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { afterAll, describe, expect, it } from 'vitest';
import { NATIVE_CONDITION, nativeModules, nativeVariant } from './build.js';

const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'tern-native-variants-'));
afterAll(() => fs.rmSync(dir, { recursive: true, force: true }));

function file(name: string): string {
	const f = path.join(dir, name);
	fs.mkdirSync(path.dirname(f), { recursive: true });
	fs.writeFileSync(f, '');
	return f;
}

// resolve runs the plugin's resolveId the way Vite does, with Vite's own
// resolution of source being the file in dir.
async function resolve(source: string, importer?: string): Promise<string | null> {
	const plugin = nativeModules(dir) as { resolveId: (this: unknown, s: string, i: string | undefined, o: object) => Promise<{ id: string } | string | null> };
	const ctx = { resolve: async (s: string) => ({ id: path.resolve(dir, s), external: false }) };
	const r = await plugin.resolveId.call(ctx, source, importer, {});
	return r === null ? null : typeof r === 'string' ? r : r.id;
}

describe('native variants', () => {
	it('swaps a component for its .native.svelte', () => {
		const card = file('lib/Card.svelte');
		const native = file('lib/Card.native.svelte');
		expect(nativeVariant(card)).toBe(native);
		expect(nativeVariant(native)).toBeNull();
		expect(nativeVariant(file('lib/Plain.svelte'))).toBeNull();
	});

	it('swaps a script for its .native.ts or .native.js', () => {
		const crypto = file('lib/crypto.ts');
		const native = file('lib/crypto.native.ts');
		expect(nativeVariant(crypto)).toBe(native);
		expect(nativeVariant(native)).toBeNull();
		// A .js module with a .native.ts variant, and the other way.
		const util = file('lib/util.js');
		const utilNative = file('lib/util.native.ts');
		expect(nativeVariant(util)).toBe(utilNative);
		const wasm = file('lib/wasm.ts');
		const wasmNative = file('lib/wasm.native.js');
		expect(nativeVariant(wasm)).toBe(wasmNative);
		expect(nativeVariant(file('lib/none.ts'))).toBeNull();
	});

	it('swaps a .svelte.ts module for its .native.svelte.ts', () => {
		const store = file('lib/store.svelte.ts');
		const native = file('lib/store.native.svelte.ts');
		expect(nativeVariant(store)).toBe(native);
		// Not for the plain .native.ts.
		const other = file('lib/other.svelte.ts');
		file('lib/other.native.ts');
		expect(nativeVariant(other)).toBeNull();
	});

	it("leaves packages' .native.js alone", () => {
		const pkg = file('node_modules/some-rn-lib/index.js');
		file('node_modules/some-rn-lib/index.native.js');
		expect(nativeVariant(pkg)).toBeNull();
	});

	it('resolves relative and $lib imports to the variant', async () => {
		file('lib/keys.ts');
		const native = file('lib/keys.native.ts');
		expect(await resolve('lib/keys.ts', path.join(dir, 'routes/+page.svelte'))).toBe(native);
		// The variant may import the module it replaces.
		expect(await resolve('lib/keys.ts', native)).toBe(path.join(dir, 'lib/keys.ts'));
	});

	it('names its export condition', () => {
		expect(NATIVE_CONDITION).toBe('tern-native');
	});
});
