import { describe, expect, it, vi } from 'vitest';

vi.mock('svelte/renderer', () => ({ createRenderer: (o: unknown) => o }));
import { crashes } from './device.js';
import { crashes as webCrashes } from '../device/index.js';

// A fake host: package mobile's "crash" calls (device.go).
const reports = [
	{ id: 'a', time: '2026-12-18T10:00:00Z', kind: 'go', message: 'panic: boom', stack: 'goroutine 1', app: 'Todos', version: '1.0', build: '1', os: 'iOS 18.2', device: 'iPhone16,1' },
];
(globalThis as Record<string, unknown>).__tern_host = (kind: string, op: string, id?: string) => {
	if (kind !== 'crash') throw new Error('unexpected ' + kind);
	if (op === 'list') return JSON.stringify(reports);
	if (op === 'remove') reports.splice(reports.findIndex((r) => r.id === id), 1);
	return undefined;
};

describe('crashes', () => {
	it('lists and removes the reports Go keeps', async () => {
		const got = await crashes.pending();
		expect(got.map((r) => [r.id, r.kind, r.message])).toEqual([['a', 'go', 'panic: boom']]);
		await crashes.remove('a');
		expect(await crashes.pending()).toEqual([]);
	});

	it('has none in a browser', async () => {
		expect(await webCrashes.pending()).toEqual([]);
		await webCrashes.remove('x');
	});
});
