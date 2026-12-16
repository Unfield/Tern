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
	}
}
