import { describe, expect, it, vi } from 'vitest';
import { cleanScan, firstQR, qrDetector, scanLoop, scanProblem, scanSupport, stopStream } from './qrscan.js';

const err = (name: string) => Object.assign(new Error(name), { name });

describe('scanProblem', () => {
	it('names what went wrong with the camera or the scanner', () => {
		expect(scanProblem(err('NotAllowedError'))).toBe('denied');
		expect(scanProblem(err('SecurityError'))).toBe('denied');
		expect(scanProblem(err('NotFoundError'))).toBe('noCamera');
		expect(scanProblem(err('OverconstrainedError'))).toBe('noCamera');
		expect(scanProblem(err('NotReadableError'))).toBe('busy');
		expect(scanProblem(err('NotSupportedError'))).toBe('unsupported');
		expect(scanProblem(err('OperationError'))).toBe('failed');
		expect(scanProblem('nope')).toBe('failed');
		expect(scanProblem(null)).toBe('failed');
	});
});

describe('scanSupport', () => {
	it('needs getUserMedia in a secure context, and BarcodeDetector', () => {
		const gum = { navigator: { mediaDevices: { getUserMedia: () => {} } } };
		expect(scanSupport(undefined)).toEqual({ camera: false, detector: false });
		expect(scanSupport({})).toEqual({ camera: false, detector: false });
		expect(scanSupport({ ...gum, isSecureContext: true })).toEqual({ camera: true, detector: false });
		expect(scanSupport({ ...gum, isSecureContext: false })).toEqual({ camera: false, detector: false });
		expect(scanSupport({ BarcodeDetector: class {} }).detector).toBe(true);
	});
});

describe('qrDetector', () => {
	it('is null without a BarcodeDetector that reads QR codes', async () => {
		expect(await qrDetector({})).toBeNull();
		class NoQR {
			static async getSupportedFormats() {
				return ['ean_13'];
			}
		}
		expect(await qrDetector({ BarcodeDetector: NoQR })).toBeNull();
		class Throws {
			constructor() {
				throw new TypeError('no');
			}
		}
		expect(await qrDetector({ BarcodeDetector: Throws })).toBeNull();
	});
	it('makes one for qr_code', async () => {
		const made: unknown[] = [];
		class QR {
			constructor(o: unknown) {
				made.push(o);
			}
			static async getSupportedFormats() {
				return ['qr_code', 'ean_13'];
			}
			async detect() {
				return [];
			}
		}
		expect(await qrDetector({ BarcodeDetector: QR })).toBeInstanceOf(QR);
		expect(made).toEqual([{ formats: ['qr_code'] }]);
	});
});

describe('cleanScan and firstQR', () => {
	it('trims, drops NULs and empty texts', () => {
		expect(cleanScan('  https://tern.land \n')).toBe('https://tern.land');
		expect(cleanScan('a\u0000b')).toBe('ab');
		expect(cleanScan(' \n ')).toBeNull();
		expect(cleanScan(null)).toBeNull();
	});
	it('takes the first QR code with text', () => {
		expect(firstQR([])).toBeNull();
		expect(firstQR([{ rawValue: 'x', format: 'ean_13' }, { rawValue: ' ', format: 'qr_code' }, { rawValue: 'go', format: 'qr_code' }])).toBe('go');
		expect(firstQR([{ rawValue: 'any' }])).toBe('any');
	});
});

describe('stopStream', () => {
	it('stops every track', () => {
		const a = { stop: vi.fn() };
		const b = { stop: vi.fn() };
		stopStream({ getTracks: () => [a, b] });
		expect(a.stop).toHaveBeenCalledOnce();
		expect(b.stop).toHaveBeenCalledOnce();
		stopStream(null);
	});
});

describe('scanLoop', () => {
	it('detects until a text comes, through failed frames', async () => {
		const answers = [Promise.reject(new Error('not ready')), Promise.resolve(null), Promise.resolve('https://tern.land')];
		let n = 0;
		const detect = () => answers[n++]!;
		const text = await scanLoop(detect, new AbortController().signal, 1);
		expect(text).toBe('https://tern.land');
		expect(n).toBe(3);
	});
	it('ends with null when aborted', async () => {
		const ac = new AbortController();
		let n = 0;
		const done = scanLoop(async () => (n++, null), ac.signal, 1);
		await new Promise((r) => setTimeout(r, 10));
		ac.abort();
		expect(await done).toBeNull();
		const seen = n;
		await new Promise((r) => setTimeout(r, 10));
		expect(n).toBe(seen);
		expect(await scanLoop(async () => 'x', AbortSignal.abort())).toBeNull();
	});
});
