// Native modules (experimental; ADR 0035, milestone 3): Go packages with
// Swift and Java glue that an app lists in tern.json (mobile.modules).
// This is the browser's side: there are no native modules, so calls reject
// with NotSupportedError and listeners never hear anything. A native build
// resolves @ternkit/tern/device to native/device.ts, which calls Go.

/**
 * The app's native modules, by name: tern native writes their types into
 * .tern/native/modules.d.ts from the modules' Go functions, which augments
 * this interface, so that nativeModule('battery') is typed.
 */
// eslint-disable-next-line @typescript-eslint/no-empty-object-type
export interface NativeModules {}

/** Stops listening: what on returns. */
export type Unlisten = () => void;

/** What every native module has besides its functions. */
export interface NativeModuleBase<Events extends Record<string, unknown> = Record<string, unknown>> {
	/**
	 * Listens to one of the module's events, which its Go code or glue
	 * emits; returns a function that stops. The module hears when the
	 * first listener comes and the last goes.
	 */
	on<E extends keyof Events & string>(event: E, listener: (value: Events[E]) => void): Unlisten;
	/** Whether the module is there: false in a browser. */
	readonly available: boolean;
}

/** A module without generated types: any function, any event. */
export type UntypedModule = NativeModuleBase & Record<string, (...args: any[]) => Promise<any>>;

/** An error a native module rejects with, as browsers' DOMException: name says what went wrong. */
export interface NativeModuleError extends Error {
	name: string;
}

function notSupported(what: string): Error {
	const D = (globalThis as { DOMException?: new (m: string, n: string) => Error }).DOMException;
	const message = `${what}: native modules run only in Tern Native`;
	if (D) return new D(message, 'NotSupportedError');
	const e = new Error(message);
	e.name = 'NotSupportedError';
	return e;
}

/**
 * Calls function fn of native module name with args; the promise has its
 * result. In a browser it rejects with NotSupportedError.
 */
export function call(name: string, fn: string, ...args: unknown[]): Promise<any> {
	void args;
	return Promise.reject(notSupported(`${name}.${fn}`));
}

/**
 * Returns native module name: its functions return promises, on listens
 * to its events. In a browser every call rejects with NotSupportedError
 * and available is false.
 *
 * ```ts
 * const battery = nativeModule('battery');
 * const { level } = await battery.state();
 * const off = battery.on('change', (s) => (level = s.level));
 * ```
 */
export function nativeModule<K extends keyof NativeModules>(name: K): NativeModules[K];
export function nativeModule<T = UntypedModule>(name: string): T;
export function nativeModule(name: string): unknown {
	return moduleProxy(name, false, (fn, args) => call(name, fn, ...args), () => () => {});
}

/** A module object: its functions through callFn, on through listen. */
export function moduleProxy(
	name: string,
	available: boolean,
	callFn: (fn: string, args: unknown[]) => Promise<unknown>,
	listen: (event: string, listener: (value: unknown) => void) => Unlisten,
): unknown {
	const fns = new Map<string, (...args: unknown[]) => Promise<unknown>>();
	return new Proxy(
		{},
		{
			get(_, prop) {
				if (prop === 'on') return listen;
				if (prop === 'available') return available;
				// Not a thenable, so that awaiting the module is the module.
				if (typeof prop !== 'string' || prop === 'then' || prop === 'toJSON') return undefined;
				let f = fns.get(prop);
				if (!f) {
					f = (...args: unknown[]) => callFn(prop, args);
					fns.set(prop, f);
				}
				return f;
			},
			has(_, prop) {
				return prop === 'on' || prop === 'available' || typeof prop === 'string';
			},
			set() {
				throw new TypeError(`native module ${name} is read-only`);
			},
		},
	);
}

/** Secure storage's change event: a key was set or removed, or all were (clear). */
export interface SecureStorageChange {
	key: string;
	op: 'set' | 'remove' | 'clear';
}

/**
 * Secure storage: small secrets, such as tokens, in the iOS Keychain and,
 * on Android, encrypted with a key in the Android Keystore. Values are
 * strings, up to 64 KB, keys up to 256 characters. It is a native module
 * (mobile/modules/securestorage), so it dogfoods the module API. In a
 * browser every call rejects with NotSupportedError: a page has nowhere
 * to keep a secret that its scripts can't read; keep it on the server.
 */
export interface SecureStorage extends NativeModuleBase<{ change: SecureStorageChange }> {
	/**
	 * The value of key, or null. An item set with biometrics asks for them
	 * first, with options' texts; it rejects as biometrics.authenticate
	 * does (AbortError when the user cancels). A biometrics-only item that a
	 * newly enrolled face or finger made unreadable is removed: null.
	 */
	get(key: string, options?: SecureStorageGetOptions): Promise<string | null>;
	/**
	 * Stores value under key. With { biometrics: true }, reading it asks
	 * for Face ID, Touch ID or a fingerprint (also the device passcode,
	 * with passcode: true); setting doesn't ask. It rejects with
	 * NotEnrolledError when the device has none set up.
	 */
	set(key: string, value: string, options?: SecureStorageSetOptions): Promise<void>;
	/** Removes key. */
	remove(key: string): Promise<void>;
	/** The keys, in no particular order. */
	keys(): Promise<string[]>;
	/** Removes every key. */
	clear(): Promise<void>;
}

/** secureStorage.set's options. */
export interface SecureStorageSetOptions {
	/**
	 * Reading the item asks for biometrics: on iOS a Keychain item with an
	 * access control (the enrolled faces or fingers, .biometryCurrentSet),
	 * on Android a value whose key a Keystore key that needs strong
	 * biometrics unlocks. A face or finger enrolled later makes it
	 * unreadable, unless passcode is set.
	 */
	biometrics?: boolean;
	/** The device passcode can stand in for biometrics (iOS: .userPresence). Needs biometrics. */
	passcode?: boolean;
}

/** secureStorage.get's options: the prompt's texts, for an item set with biometrics. */
export interface SecureStorageGetOptions {
	/** Why the app asks: iOS shows it with Touch ID and the passcode (Face ID shows the usage description), Android under the title. */
	reason?: string;
	/** Android's prompt title. Default: the app's name. */
	title?: string;
	/** The cancel button's label. Default: the system's. */
	cancel?: string;
}

/** The kind of biometrics a device has: Face ID, Touch ID, Optic ID on iOS; a fingerprint, face or iris on Android (the first it has, in that order); none. */
export type BiometricKind = 'faceId' | 'touchId' | 'opticId' | 'fingerprint' | 'face' | 'iris' | 'none';

/** What biometrics.availability says. */
export interface BiometricAvailability {
	/** The kind of biometrics the device has, enrolled or not. */
	kind: BiometricKind;
	/** Whether authenticate can ask for them now. */
	available: boolean;
	/**
	 * Why not, when available is false: no biometrics on the device,
	 * none enrolled, locked out after failed tries (iOS; Android says so
	 * when authenticate rejects), or the app may not use them
	 * (mobile.permissions.biometrics is false, or the user turned the
	 * app's Face ID off in Settings).
	 */
	reason?: 'notSupported' | 'notEnrolled' | 'lockedOut' | 'notAllowed';
	/** Whether the device has a passcode, which { passcode: true } falls back to. */
	passcode: boolean;
}

/** biometrics.authenticate's options. */
export interface AuthenticateOptions extends SecureStorageGetOptions {
	/** Why the app asks (required). */
	reason: string;
	/** The device passcode can stand in for biometrics, and is offered after failed tries or when locked out. */
	passcode?: boolean;
}

/**
 * Biometric authentication: Face ID, Touch ID or Optic ID on iOS
 * (LocalAuthentication), a fingerprint, face or iris on Android
 * (BiometricPrompt, strong biometrics). It is a native module
 * (mobile/modules/biometrics). In a browser every call rejects with
 * NotSupportedError and available is false.
 */
export interface Biometrics extends NativeModuleBase {
	/** What the device has and whether authenticate can ask now. */
	availability(): Promise<BiometricAvailability>;
	/**
	 * Asks for biometrics (or the passcode, with passcode: true); resolves
	 * when the user is recognized. It rejects with an error whose name says
	 * why: AbortError (the user canceled, or the system did),
	 * NotEnrolledError (none set up), LockedOutError (too many failed
	 * tries), AuthenticationError (not recognized, and the prompt gave
	 * up), NotAllowedError (the app may not use them), NotSupportedError
	 * (no biometrics), OperationError (anything else).
	 */
	authenticate(options: AuthenticateOptions): Promise<void>;
}

/** openAuthSession's options. */
export interface AuthSessionOptions {
	/**
	 * A browser session that shares no cookies with the browser and keeps
	 * none, so the user signs in afresh: iOS's
	 * prefersEphemeralWebBrowserSession; on Android, Custom Tabs'
	 * ephemeral browsing where the browser has it (others ignore it).
	 */
	ephemeral?: boolean;
}

/** The browser sign-in module (mobile/modules/authsession), behind openAuthSession. */
export interface AuthSession extends NativeModuleBase {
	open(url: string, callbackScheme: string, options?: AuthSessionOptions): Promise<string | null>;
}

/** scanQR's options: the scanner's texts. */
export interface ScanQROptions {
	/** The line under the viewfinder. Default: "Point the camera at a QR code." */
	prompt?: string;
	/** The close button's accessible name. Default: "Cancel". */
	cancel?: string;
}

/** What scanQRAvailability says. */
export interface QRScanAvailability {
	/** Whether scanQR can open the scanner now; the first scan may still ask for the camera. */
	available: boolean;
	/**
	 * Why not, when available is false: the device has no camera (the iOS
	 * Simulator), the app may not use it (the user said no, or tern.json's
	 * mobile.permissions.camera is false), or there is no scanner here
	 * (Android, a browser).
	 */
	reason?: 'noCamera' | 'notAllowed' | 'notSupported';
}

/** The QR scanner module (mobile/modules/qrscanner), behind scanQR. */
export interface QRScanModule extends NativeModuleBase {
	scan(options?: ScanQROptions): Promise<string | null>;
	availability(): Promise<QRScanAvailability>;
}
