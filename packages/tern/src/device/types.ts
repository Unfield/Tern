/** The strength of an impact: UIImpactFeedbackGenerator's styles. */
export type ImpactStyle = 'light' | 'medium' | 'heavy';

/** The outcome of a task: UINotificationFeedbackGenerator's types. */
export type NotificationType = 'success' | 'warning' | 'error';

/** Haptic feedback (see @ternkit/tern/device). */
export interface Haptics {
	/** A physical impact, such as a view snapping into place. Default: medium. */
	impact(style?: ImpactStyle): void;
	/** A selection that changed, such as a picker's value. */
	selection(): void;
	/** A task that succeeded, warns or failed. Default: success. */
	notification(type?: NotificationType): void;
}

// Elements' attributes for Tern Native's gestures, for svelte-check:
// pull to refresh is an event of its own, the rest are DOM events or
// data- attributes.
declare module 'svelte/elements' {
	export interface DOMAttributes<T extends EventTarget> {
		/**
		 * Pull to refresh (Tern Native): fires when the nearest scroll view
		 * at or above the element, or the page, is pulled down. Return a
		 * promise, or pass it to event.waitUntil, to keep the spinner until
		 * it settles. Browsers never fire it.
		 */
		onrefresh?: ((event: Event & { currentTarget: EventTarget & T; waitUntil(promise: PromiseLike<unknown>): void }) => unknown) | null;
		/**
		 * A row moved in reorder mode (Tern Native, data-native-reorder):
		 * detail.from is the row's index among the list's element children
		 * and detail.to its index in the reordered list. The list doesn't
		 * move the row: move it in the app's array. Browsers never fire it.
		 */
		onreorder?: ((event: CustomEvent<{ from: number; to: number }> & { currentTarget: EventTarget & T }) => unknown) | null;
	}
}

/**
 * A crash of an earlier run of the app (Tern Native): a Go panic, in the
 * app's compiled code or in Tern, or a crash in the Swift or Java host.
 * Nothing in it identifies the user or the phone beyond its model; the
 * message is what the code that crashed put there.
 */
export interface CrashReport {
	/** Names the report, for crashes.remove. */
	id: string;
	/** When the app crashed, as an ISO 8601 time in UTC. */
	time: string;
	/** Where: Go (which includes the app's compiled code), the Swift host or the Java host. */
	kind: 'go' | 'swift' | 'java';
	/** The panic's or exception's message, or the signal, such as "panic: runtime error: index out of range [3] with length 2". */
	message: string;
	/** The stack trace: every goroutine's for Go, the crashing thread's for a host. */
	stack: string;
	/** The app's name, version and build number when it crashed. */
	app: string;
	version: string;
	build: string;
	/** The system and its version, such as "iOS 18.2" or "Android 15 (API 35)". */
	os: string;
	/** The phone's model, such as "iPhone16,1" or "Google Pixel 8". */
	device: string;
}

/** The crash reports of earlier runs (see @ternkit/tern/device). */
export interface Crashes {
	/** The reports not yet removed, oldest first: at most the last 20. In a browser, none. */
	pending(): Promise<CrashReport[]>;
	/** Deletes a report, such as after sending it to the app's server. */
	remove(id: string): Promise<void>;
}
