// What QRScanner needs besides its markup: whether the browser can scan
// (a camera through getUserMedia, and BarcodeDetector reading QR codes),
// what a camera or scanner error means for the user, a scan loop over a
// video's frames, and stopping the camera. Tern doesn't decode QR codes
// itself in the browser: where BarcodeDetector is missing (Firefox,
// desktop Safari, Chrome on Windows and Linux), QRScanner offers a field
// to paste the link.

/** Why scanning didn't start or stopped. */
export type ScanProblem =
	/** The user or the browser's settings said no to the camera. */
	| 'denied'
	/** There is no camera. */
	| 'noCamera'
	/** The camera is in use by another app, or failed to start. */
	| 'busy'
	/** Nothing here can scan: no BarcodeDetector, no camera API, or no scanner on this platform. */
	| 'unsupported'
	/** A chosen picture has no QR code that could be read. */
	| 'notFound'
	| 'failed';

/** Maps a getUserMedia, BarcodeDetector or scanQR error to a ScanProblem. */
export function scanProblem(e: unknown): ScanProblem {
	const name = typeof e === 'object' && e !== null && 'name' in e ? String((e as { name: unknown }).name) : '';
	switch (name) {
		case 'NotAllowedError':
		case 'PermissionDeniedError':
		case 'SecurityError':
			return 'denied';
		case 'NotFoundError':
		case 'DevicesNotFoundError':
		case 'OverconstrainedError':
			return 'noCamera';
		case 'NotReadableError':
		case 'TrackStartError':
		case 'AbortError':
		case 'InvalidStateError':
			return 'busy';
		case 'NotSupportedError':
		case 'TypeError':
			return 'unsupported';
		default:
			return 'failed';
	}
}

/** What the browser offers for scanning. */
export interface ScanSupport {
	/** getUserMedia is there (it needs a secure context: https or localhost). */
	camera: boolean;
	/** BarcodeDetector is there; whether it reads QR codes, qrDetector says. */
	detector: boolean;
}

type Env = {
	navigator?: { mediaDevices?: { getUserMedia?: unknown } };
	isSecureContext?: boolean;
	BarcodeDetector?: unknown;
};

/** What env (the window) offers for scanning; nothing on the server. */
export function scanSupport(env: Env | undefined = typeof window === 'undefined' ? undefined : (window as unknown as Env)): ScanSupport {
	if (!env) return { camera: false, detector: false };
	return {
		camera: env.isSecureContext !== false && typeof env.navigator?.mediaDevices?.getUserMedia === 'function',
		detector: typeof env.BarcodeDetector === 'function',
	};
}

/** The part of BarcodeDetector QRScanner uses. */
export interface QRDetector {
	detect(source: CanvasImageSource | ImageBitmapSource): Promise<{ rawValue: string; format?: string }[]>;
}

type DetectorClass = {
	new (o: { formats: string[] }): QRDetector;
	getSupportedFormats?: () => Promise<string[]>;
};

/** A BarcodeDetector for QR codes, or null where the browser has none that reads them. */
export async function qrDetector(env: Env | undefined = typeof window === 'undefined' ? undefined : (window as unknown as Env)): Promise<QRDetector | null> {
	const D = env?.BarcodeDetector as DetectorClass | undefined;
	if (typeof D !== 'function') return null;
	try {
		if (D.getSupportedFormats && !(await D.getSupportedFormats()).includes('qr_code')) return null;
		return new D({ formats: ['qr_code'] });
	} catch {
		return null;
	}
}

/** A scanned or pasted text, trimmed; null when nothing is left. */
export function cleanScan(text: string | null | undefined): string | null {
	if (text == null) return null;
	// eslint-disable-next-line no-control-regex
	const t = String(text).replace(/\u0000/g, '').trim();
	return t ? t : null;
}

/** The first QR code's text among a detector's results. */
export function firstQR(results: { rawValue: string; format?: string }[]): string | null {
	for (const r of results) {
		if (r.format && r.format !== 'qr_code') continue;
		const t = cleanScan(r.rawValue);
		if (t) return t;
	}
	return null;
}

/** Stops every track of a camera stream, which turns the camera (and its light) off. */
export function stopStream(stream: { getTracks(): { stop(): void }[] } | null | undefined): void {
	for (const t of stream?.getTracks() ?? []) t.stop();
}

/**
 * Calls detect every interval milliseconds until it finds a text or
 * signal aborts: the text, or null. A failed detect (a frame that isn't
 * ready yet) is tried again.
 */
export function scanLoop(detect: () => Promise<string | null>, signal: AbortSignal, interval = 200): Promise<string | null> {
	return new Promise((resolve) => {
		let timer: ReturnType<typeof setTimeout> | undefined;
		const stop = () => {
			clearTimeout(timer);
			resolve(null);
		};
		if (signal.aborted) return stop();
		signal.addEventListener('abort', stop, { once: true });
		const tick = async () => {
			let text: string | null = null;
			try {
				text = await detect();
			} catch {
				text = null;
			}
			if (signal.aborted) return;
			if (text) {
				signal.removeEventListener('abort', stop);
				resolve(text);
				return;
			}
			timer = setTimeout(tick, interval);
		};
		void tick();
	});
}
