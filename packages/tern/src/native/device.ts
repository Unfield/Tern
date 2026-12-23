// @ternkit/tern/device in a native build: nativeModules (build.ts)
// resolves the web's module to this one. The API is the same.
import { record } from './renderer.js';
import type { CrashReport, Crashes, Haptics, ImpactStyle, NotificationType } from '../device/types.js';
import type { AuthSession, AuthSessionOptions, Biometrics, QRScanAvailability, QRScanModule, ScanQROptions, SecureStorage } from '../device/modules.js';
import { nativeModule } from './modules.js';
import { host } from './timers.js';
import type { DeviceInfo } from '../device/info.js';
import { openFile as open, saveToPhotos as save, type OpenFileOptions } from './webapis.js';

export { pan } from '../device/pan.js';
export type { DeviceInfo } from '../device/info.js';
export type { PanEvent, PanHandler } from '../device/pan.js';
export type { Crashes, CrashReport, Haptics, ImpactStyle, NotificationType } from '../device/types.js';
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
} from '../device/notifications.js';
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
} from '../device/modules.js';

/** Whether the app runs natively (Tern Native): true here. */
export const native: boolean = true;

let device: DeviceInfo | null = null;

/**
 * The device the app runs on, as the host said it (see
 * @ternkit/tern/device). A run without a host (a headless test) has
 * platform ios, or mac with a desktop's navigator, and empty fields.
 */
export function deviceInfo(): DeviceInfo {
	if (device) return { ...device };
	let d: Partial<DeviceInfo> | undefined;
	let mac = false;
	try {
		const env = JSON.parse(String(host('env'))) as { device?: Partial<DeviceInfo>; platform?: string };
		d = env.device;
		mac = env.platform === 'MacIntel';
	} catch {
		// no host: a test
	}
	const platform = d?.platform === 'ios' || d?.platform === 'android' || d?.platform === 'mac' ? d.platform : mac ? 'mac' : 'ios';
	device = { platform, model: d?.model ?? '', systemName: d?.systemName ?? '', systemVersion: d?.systemVersion ?? '' };
	if (d?.appVersion) device.appVersion = d.appVersion;
	if (d?.appBuild) device.appBuild = d.appBuild;
	return { ...device };
}

/** Haptic feedback, played by the host (see @ternkit/tern/device). */
export const haptics: Haptics = {
	impact(style: ImpactStyle = 'medium') {
		record([19, 0, style === 'light' || style === 'heavy' ? style : 'medium']);
	},
	selection() {
		record([19, 0, 'selection']);
	},
	notification(type: NotificationType = 'success') {
		record([19, 0, type === 'warning' || type === 'error' ? type : 'success']);
	},
};

/** Secure storage: the Keychain, the Android Keystore (see @ternkit/tern/device). */
export const secureStorage: SecureStorage = nativeModule<SecureStorage>('secureStorage');

/** Biometric authentication: LocalAuthentication, BiometricPrompt (see @ternkit/tern/device). */
export const biometrics: Biometrics = nativeModule<Biometrics>('biometrics');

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
	return nativeModule<QRScanModule>('qrscanner').availability();
}

export type { OpenFileOptions } from './webapis.js';

/**
 * Shows a file in the system's preview: Quick Look on iOS, where the
 * user can share, print or save it to Files (the share sheet for a type
 * Quick Look can't show); on Android the app that opens its type, or the
 * share sheet when there is none. source is a Blob or File, or a URL the
 * app fetches as fetch does, with its cookies. In a browser it downloads
 * the file (see @ternkit/tern/device).
 */
export function openFile(source: Blob | string | URL, options?: OpenFileOptions): Promise<void> {
	return open(source, options);
}

/** Saves a photo or a video to the photo library (see @ternkit/tern/device). */
export function saveToPhotos(source: Blob | string | URL, options?: OpenFileOptions): Promise<void> {
	return save(source, options);
}

/** Crash reports of earlier runs: Go keeps them in the app's data directory (see @ternkit/tern/device). */
export const crashes: Crashes = {
	async pending() {
		const json = host('crash', 'list');
		return typeof json === 'string' ? (JSON.parse(json) as CrashReport[]) : [];
	},
	async remove(id: string) {
		host('crash', 'remove', String(id));
	},
};
