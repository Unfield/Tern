import { describe, expect, it } from 'vitest';
import { parseUserAgent } from './info.js';

describe('parseUserAgent', () => {
	it('reads an iPhone and an iPad', () => {
		expect(parseUserAgent('Mozilla/5.0 (iPhone; CPU iPhone OS 17_2_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.2 Mobile/15E148 Safari/604.1')).toEqual({
			platform: 'web',
			model: 'iPhone',
			systemName: 'iOS',
			systemVersion: '17.2.1'
		});
		expect(parseUserAgent('Mozilla/5.0 (iPad; CPU OS 18_1 like Mac OS X) AppleWebKit/605.1.15')).toMatchObject({ model: 'iPad', systemName: 'iPadOS', systemVersion: '18.1' });
	});
	it('reads an Android phone that names its model', () => {
		expect(parseUserAgent('Mozilla/5.0 (Linux; Android 14; Pixel 8 Build/AP1A.240405.002) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Mobile Safari/537.36')).toEqual({
			platform: 'web',
			model: 'Pixel 8',
			systemName: 'Android',
			systemVersion: '14'
		});
	});
	it("leaves Chromium's reduced Android user agent empty", () => {
		expect(parseUserAgent('Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36', { platform: 'Android', mobile: true })).toEqual({
			platform: 'web',
			model: '',
			systemName: 'Android',
			systemVersion: ''
		});
	});
	it("leaves a Mac's frozen version empty", () => {
		expect(parseUserAgent('Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15')).toEqual({
			platform: 'web',
			model: 'Mac',
			systemName: 'macOS',
			systemVersion: ''
		});
	});
	it('names desktop systems without a model', () => {
		expect(parseUserAgent('Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36')).toEqual({ platform: 'web', model: '', systemName: 'Windows', systemVersion: '' });
		expect(parseUserAgent('Mozilla/5.0 (X11; Linux x86_64) Gecko/20100101 Firefox/133.0').systemName).toBe('Linux');
		expect(parseUserAgent('Mozilla/5.0 (X11; CrOS x86_64 14541.0.0) Chrome/131.0').systemName).toBe('ChromeOS');
	});
	it('falls back to userAgentData, then to nothing', () => {
		expect(parseUserAgent('Mozilla/5.0', { platform: 'Chrome OS' }).systemName).toBe('ChromeOS');
		expect(parseUserAgent('')).toEqual({ platform: 'web', model: '', systemName: '', systemVersion: '' });
	});
});
