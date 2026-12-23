// Toasts: short messages that confirm what happened, shown by <Toaster />.

import type { Snippet } from 'svelte';

export type Tone = 'neutral' | 'success' | 'danger' | 'warning' | 'info' | 'loading';

/** A toast's id: a number toast() picks, or one of your own. */
export type ToastId = number | string;

/** A button on a toast: an action, or the cancel button beside it. */
export interface ToastButton {
	label: string;
	/** Runs on a click; the toast then closes unless the handler calls `event.preventDefault()`. */
	onClick?: (event: MouseEvent) => void;
}

/** What a custom toast's snippet gets. */
export interface ToastHandle {
	id: ToastId;
	/** Closes this toast. */
	dismiss: () => void;
}

export interface Toast {
	id: ToastId;
	message: string;
	description?: string;
	tone: Tone;
	/** How long it stays, in milliseconds; 0 or Infinity keeps it until dismissed. Loading toasts always stay. */
	duration: number;
	/** A button that does something about the toast, such as Undo. */
	action?: ToastButton;
	/** A quieter button beside the action, such as Cancel. */
	cancel?: ToastButton;
	/** Replaces the tone's icon: text (an emoji), a snippet, or null for none. */
	icon?: string | Snippet | null;
	/** Announced at once (aria-live="assertive"), as errors are. */
	important?: boolean;
	/** false: no close button, no swipe and no Escape; it goes by its timer or dismiss(). */
	dismissible?: boolean;
	/** Overrides the Toaster's closeButton for this toast. */
	closeButton?: boolean;
	/** Overrides the Toaster's richColors for this toast. */
	richColors?: boolean;
	/** Draws the whole toast from a snippet (toast.custom). */
	custom?: Snippet<[ToastHandle]>;
	/** Runs when it is closed by its button, a swipe, Escape or dismiss(). */
	onDismiss?: (t: Toast) => void;
	/** Runs when its timer closes it. */
	onAutoClose?: (t: Toast) => void;
	/** Set while it animates out, before it leaves `toasts`. */
	removing?: boolean;
	/** Counts updates by id, so the Toaster restarts its timer. */
	version: number;
	/** No duration was given, so the Toaster's `duration` applies. */
	defaultDuration: boolean;
}

/** What toast() and its variants take besides the message. */
export type ToastOptions = Partial<Omit<Toast, 'message' | 'removing' | 'version' | 'defaultDuration'>>;

type Variant = Omit<ToastOptions, 'tone'>;

/** How long a toast animates out before it leaves `toasts`. */
const EXIT_MS = 200;

let next = 1;
export const toasts = $state<Toast[]>([]);

function find(id: ToastId) {
	return toasts.find((t) => t.id === id);
}

/** Shows a toast and returns its id. With the id of a toast that is shown, updates it in place. */
export function toast<I extends ToastId = number>(message: string, opts: ToastOptions & { id?: I } = {}): I {
	opts = Object.fromEntries(Object.entries(opts).filter(([, v]) => v !== undefined)) as typeof opts;
	const old = opts.id !== undefined ? find(opts.id) : undefined;
	if (old && !old.removing) {
		const tone = opts.tone ?? old.tone;
		const set: Partial<Toast> = { ...opts, message, tone, version: old.version + 1 };
		if (opts.duration === undefined && old.defaultDuration) set.duration = tone === 'danger' ? 8000 : 5000;
		else if (opts.duration !== undefined) set.defaultDuration = false;
		Object.assign(old, set);
		return old.id as I;
	}
	if (old) toasts.splice(toasts.indexOf(old), 1);
	const tone = opts.tone ?? 'neutral';
	const t: Toast = {
		tone,
		duration: tone === 'danger' ? 8000 : 5000,
		...opts,
		id: opts.id ?? next++,
		message,
		version: 0,
		defaultDuration: opts.duration === undefined
	};
	toasts.push(t);
	return t.id as I;
}

function close(t: Toast, auto: boolean) {
	if (t.removing) return;
	t.removing = true;
	(auto ? t.onAutoClose : t.onDismiss)?.(t);
	setTimeout(() => {
		const i = toasts.indexOf(t);
		if (i >= 0) toasts.splice(i, 1);
	}, EXIT_MS);
}

/** Closes a toast, or every toast without an id. */
export function dismiss(id?: ToastId) {
	if (id === undefined) {
		for (const t of [...toasts]) close(t, false);
		return;
	}
	const t = find(id);
	if (t) close(t, false);
}

/** Closes a toast whose time is up, with its onAutoClose. The Toaster calls it. */
export function expire(id: ToastId) {
	const t = find(id);
	if (t) close(t, true);
}

/** Messages of toast.promise: a text, or a function of the result or error. */
export interface ToastPromiseMessages<T> {
	loading: string;
	success: string | ((value: T) => string);
	/** Leave it out to close the toast when the promise rejects. */
	error?: string | ((error: unknown) => string);
	description?: string;
	/** Runs once the promise settles. */
	finally?: () => void;
}

toast.success = <I extends ToastId = number>(message: string, opts?: Variant & { id?: I }) => toast<I>(message, { ...opts, tone: 'success' });
toast.error = <I extends ToastId = number>(message: string, opts?: Variant & { id?: I }) => toast<I>(message, { ...opts, tone: 'danger' });
toast.warning = <I extends ToastId = number>(message: string, opts?: Variant & { id?: I }) => toast<I>(message, { ...opts, tone: 'warning' });
toast.info = <I extends ToastId = number>(message: string, opts?: Variant & { id?: I }) => toast<I>(message, { ...opts, tone: 'info' });
/** A toast with a spinner that stays until it is updated by its id or dismissed. */
toast.loading = <I extends ToastId = number>(message: string, opts?: Variant & { id?: I }) => toast<I>(message, { ...opts, tone: 'loading' });
/** A toast drawn by a snippet, which gets the toast's id and a dismiss function. */
toast.custom = <I extends ToastId = number>(snippet: Snippet<[ToastHandle]>, opts?: ToastOptions & { id?: I }) => toast<I>('', { ...opts, custom: snippet });
toast.dismiss = dismiss;

/**
 * A loading toast that turns into a success or an error toast when the
 * promise settles. Returns the toast's id; the promise is returned as is.
 */
toast.promise = <T, I extends ToastId = number>(promise: Promise<T> | (() => Promise<T>), msgs: ToastPromiseMessages<T>, opts?: Variant & { id?: I }): I => {
	const id = toast.loading<I>(msgs.loading, { ...opts, description: msgs.description });
	const p = typeof promise === 'function' ? promise() : promise;
	const rest: Variant = { ...opts, id };
	p.then(
		(v) => {
			toast(typeof msgs.success === 'function' ? msgs.success(v) : msgs.success, { ...rest, tone: 'success' });
		},
		(e) => {
			if (msgs.error === undefined) dismiss(id);
			else toast(typeof msgs.error === 'function' ? msgs.error(e) : msgs.error, { ...rest, tone: 'danger' });
		}
	).finally(() => msgs.finally?.());
	return id;
};
