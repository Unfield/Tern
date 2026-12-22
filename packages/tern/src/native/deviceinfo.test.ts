import { describe, expect, it, vi } from 'vitest';

vi.mock('svelte/renderer', () => ({ createRenderer: (o: unknown) => o }));
// A fake host: package mobile's "env" call (device.go) with the device
// the host set (Bridge.SetDevice).
(globalThis as Record<string, unknown>).__tern_host = (kind: string) => {
	if (kind !== 'env') throw new Error('unexpected ' + kind);
	return JSON.stringify({
		languages: ['en-US'],
		online: true,
		device: { platform: 'android', model: 'Google Pixel 8', systemName: 'Android', systemVersion: '15', appVersion: '1.4.0', appBuild: '42' }
	});
};
import { deviceInfo } from './device.js';

describe('deviceInfo', () => {
	it('returns what the host said', () => {
		expect(deviceInfo()).toEqual({ platform: 'android', model: 'Google Pixel 8', systemName: 'Android', systemVersion: '15', appVersion: '1.4.0', appBuild: '42' });
		// A copy each time: the app can't change it for others.
		const d = deviceInfo();
		d.model = 'x';
		expect(deviceInfo().model).toBe('Google Pixel 8');
	});
});
