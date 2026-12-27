/**
 * Device APIs that the web has no standard for (experimental). Tern apps
 * use web standards where there are some: `navigator.vibrate`, the
 * `contextmenu` event, Pointer Events, and Tern Native implements them
 * natively. What has no web equivalent is here, with a fallback for the
 * browser. A native build resolves this module to its native version
 * (`@ternkit/tern/native`'s device.ts). See docs/native/ and ADR 0035.
 *
 * ```svelte
 * <script>
 *   import { haptics, pan } from '@ternkit/tern/device';
 * </script>
 * <button onclick={() => haptics.impact('light')}>Tap</button>
 * <div {@attach pan((e) => (x = e.dx))}>Drag me</div>
 * ```
 *
 * Notifications use the web's Notification API. Push follows the Push
 * API: pushManager (natively without a service worker: APNs on iOS,
 * UnifiedPush on Android) and notifications, where the service worker's
 * push and notificationclick events arrive, plus notifications scheduled
 * for later.
 *
 * Native modules (Go packages with Swift and Java glue, listed in
 * tern.json's mobile.modules) are nativeModule(name); in a browser their
 * calls reject with NotSupportedError.
 */
export { pan } from './pan.js';
export type { DeviceInfo } from './info.js';
export type { PanEvent, PanHandler } from './pan.js';
export type { Crashes, CrashReport, Haptics, ImpactStyle, NotificationType } from './types.js';
export { call, nativeModule } from './modules.js';
export { notifications, pushManager } from './notifications.js';
export type {
	NotificationAction,
	NotificationClickEvent,
	NotificationEvents,
	NotificationInfo,
	Notifications,
	PendingNotification,
	PushEvent,
	PushMessageData,
	PushSubscribeOptions,
	PushSubscriptionChangeEvent,
	PushSubscriptionJSON,
	ScheduledNotification,
	TernPushManager,
	TernPushSubscription,
} from './notifications.js';
export type {
	AuthSessionOptions,
	AuthenticateOptions,
	BiometricAvailability,
	BiometricKind,
	Biometrics,
	NativeModuleBase,
	NativeModuleError,
	NativeModules,
	QRScanAvailability,
	QRScanModule,
	ScanQROptions,
	SecureStorage,
	SecureStorageChange,
	SecureStorageGetOptions,
	SecureStorageSetOptions,
	Unlisten,
	UntypedModule,
} from './modules.js';
import type { Crashes, Haptics } from './types.js';
import { nativeModule } from './modules.js';
import { parseUserAgent, type DeviceInfo, type UADataLike } from './info.js';
import type { AuthSession, AuthSessionOptions, Biometrics, QRScanAvailability, QRScanModule, ScanQROptions, SecureStorage } from './modules.js';

/** Whether the app runs natively (Tern Native): false in a browser. */
export const native: boolean = false;

/**
 * The device the app runs on: its platform, model, system and the app's
 * version. Natively the host says it: `{ platform: 'ios', model: 'iPhone 15 Pro', systemName: 'iOS',
 * systemVersion: '18.2', appVersion: '1.4.0', appBuild: '42' }`. In a browser platform is 'web'
 * and the rest comes from the user agent and navigator.userAgentData, which tell less: browsers freeze
 * or hide the model and version, and what they hide is "" (see DeviceInfo). On the server, everything
 * but platform is "".
 */
export function deviceInfo(): DeviceInfo {
	if (typeof navigator === 'undefined') return { platform: 'web', model: '', systemName: '', systemVersion: '' };
	const nav = navigator as Navigator & { userAgentData?: UADataLike };
	return parseUserAgent(nav.userAgent ?? '', nav.userAgentData);
}

/**
 * Haptic feedback: an impact, a selection change, or the outcome of a
 * task. In a browser it does nothing (Tern Native: UIKit's feedback
 * generators on iOS, the view's haptic feedback on Android).
 */
export const haptics: Haptics = {
	impact() {},
	selection() {},
	notification() {},
};

/**
 * Secure storage for small secrets, such as tokens: the iOS Keychain, and
 * on Android values encrypted with a key in the Android Keystore. In a
 * browser every call rejects with NotSupportedError (available is false):
 * a page has nowhere to keep a secret its scripts can't read.
 */
export const secureStorage: SecureStorage = nativeModule<SecureStorage>('secureStorage');

/**
 * Biometric authentication: Face ID, Touch ID, a fingerprint. In a
 * browser every call rejects with NotSupportedError (available is false);
 * WebAuthn's passkeys are the web's way to ask for them.
 */
export const biometrics: Biometrics = nativeModule<Biometrics>('biometrics');

/** OpenFileOptions name the file and its type: the preview shows the name, and the type picks the app. */
export interface OpenFileOptions {
	/** The file's name, such as "invoice.pdf". Default: the File's name, else the URL's last segment, else one for its type ("image.jpg"); a name without an extension gets its type's. */
	name?: string;
	/** Its MIME type. Default: the Blob's, else the response's Content-Type. */
	type?: string;
}

/**
 * Shows a file in the system's preview. Natively: Quick Look on iOS, where
 * the user can share, print or save it to Files (the share sheet for a
 * type Quick Look can't show); on Android the app that opens its type, or
 * the share sheet when there is none. source is a Blob or File, or a URL
 * the app fetches as fetch does, with its cookies. In a browser it
 * downloads the file, as a link with download does: a URL of the same
 * origin downloads under options.name, another opens in a new tab.
 */
export async function openFile(source: Blob | string | URL, options: OpenFileOptions = {}): Promise<void> {
	if (typeof document === 'undefined') throw new DOMException('openFile runs in a browser', 'NotSupportedError');
	const blob = source instanceof Blob;
	const href = blob ? URL.createObjectURL(options.type && options.type !== source.type ? new Blob([source], { type: options.type }) : source) : String(source);
	const a = document.createElement('a');
	a.href = href;
	a.download = options.name ?? (source instanceof File ? source.name : '');
	if (!blob && new URL(href, location.href).origin !== location.origin) {
		a.target = '_blank';
		a.rel = 'noopener';
	}
	a.style.display = 'none';
	document.body.append(a);
	a.click();
	a.remove();
	if (blob) setTimeout(() => URL.revokeObjectURL(href), 60_000);
}

/**
 * Saves a photo or a video to the device's photo library: natively to Photos on iOS (it asks to add to the
 * library the first time; tern.json's mobile.permissions names "photos") and to the Pictures or Movies
 * collection on Android 10 and later. source is a Blob or File, an object URL (URL.createObjectURL), a data:
 * URL, or an http(s) URL or path the app fetches as fetch does; a file without a name is named for its type
 * (image.jpg). It
 * rejects with NotAllowedError when the user doesn't allow it, NotSupportedError for a type that isn't an
 * image or a video, or on Android 9 and earlier. In a browser it downloads the file, as openFile does.
 */
export async function saveToPhotos(source: Blob | string | URL, options: OpenFileOptions = {}): Promise<void> {
	return openFile(source, options);
}

/**
 * Opens url, a sign-in page such as an OAuth authorization URL, in the
 * system's browser and resolves to the URL it redirected to with
 * callbackScheme (such as "shelf://auth?code=..."), or null when the user
 * closed it without signing in. The browser shares the browser's cookies
 * unless options.ephemeral. callbackScheme is one of tern.json's
 * mobile.scheme and mobile.schemes. iOS: ASWebAuthenticationSession;
 * Android: a Custom Tab, or the default browser. It rejects with
 * InvalidStateError while another is open, NotSupportedError in a browser
 * (a web app redirects to the sign-in page instead).
 */
export function openAuthSession(url: string, callbackScheme: string, options?: AuthSessionOptions): Promise<string | null> {
	return nativeModule<AuthSession>('authsession').open(url, callbackScheme, options);
}

/**
 * Opens a full-screen camera view and resolves to the text of the first
 * QR code it reads, such as an invite link, or null when the user closed
 * it. iOS: AVFoundation's metadata output; the first scan asks for the
 * camera (tern.json's mobile.permissions.camera is the reason). It
 * rejects with NotFoundError when the device has no camera (the iOS
 * Simulator), NotAllowedError when the user or tern.json said no,
 * InvalidStateError while another scanner is open, and NotSupportedError
 * on Android and in a browser: Tern UI's QRScanner then uses the
 * browser's camera with BarcodeDetector, or a field to paste the link.
 */
export function scanQR(options?: ScanQROptions): Promise<string | null> {
	return nativeModule<QRScanModule>('qrscanner').scan(options);
}

/**
 * Whether scanQR can open the scanner: { available: true }, or a reason
 * why not (noCamera, notAllowed, notSupported). In a browser and on
 * Android: notSupported.
 */
export function scanQRAvailability(): Promise<QRScanAvailability> {
	return Promise.resolve({ available: false, reason: 'notSupported' });
}

/**
 * Crash reports of earlier runs of a native app: a Go panic or a crash in
 * the Swift or Java host leaves one, which the next start can send to the
 * app's own server (or tern.json's mobile.crashReports posts them by
 * itself). A browser has none.
 *
 * ```js
 * for (const r of await crashes.pending()) {
 *   const res = await fetch('/native/crashes', { method: 'POST', body: JSON.stringify(r) });
 *   if (res.ok) await crashes.remove(r.id);
 * }
 * ```
 */
export const crashes: Crashes = {
	async pending() {
		return [];
	},
	async remove() {},
};
