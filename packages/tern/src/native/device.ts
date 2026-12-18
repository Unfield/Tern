// @ternkit/tern/device in a native build: nativeModules (build.ts)
// resolves the web's module to this one. The API is the same.
import { record } from './renderer.js';
import type { CrashReport, Crashes, Haptics, ImpactStyle, NotificationType } from '../device/types.js';
import type { Biometrics, SecureStorage } from '../device/modules.js';
import { nativeModule } from './modules.js';
import { host } from './timers.js';

export { pan } from '../device/pan.js';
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
	AuthenticateOptions,
	BiometricAvailability,
	BiometricKind,
	Biometrics,
	NativeModuleBase,
	NativeModuleError,
	NativeModules,
	SecureStorage,
	SecureStorageChange,
	SecureStorageGetOptions,
	SecureStorageSetOptions,
	Unlisten,
	UntypedModule,
} from '../device/modules.js';

/** Whether the app runs natively (Tern Native): true here. */
export const native: boolean = true;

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
