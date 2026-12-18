// Experimental: part of Tern Native.
//
// Notifications and push, natively (ADR 0035, milestone 4):
//
//   Notification        the web's API: permission, requestPermission(),
//                       new Notification(title, options), click and close;
//                       UNUserNotificationCenter, Android's
//                       NotificationManager
//   pushManager         the Push API's PushManager without a service
//                       worker: subscriptions whose endpoint is APNs (iOS)
//                       or UnifiedPush (Android)
//   notifications       the service worker's notificationclick, push and
//                       pushsubscriptionchange events, delivered to the
//                       app, and notifications scheduled for later
//   navigator.setAppBadge, clearAppBadge
//                       the Badging API: the app icon's badge
//
// Requests are device patches (requests.ts); what happens to notifications
// comes with the host's tick ({k: "notify", body}), from package mobile's
// notify.go. Evaluated after webapis.ts, whose DOMException it uses.
import type {
	NotificationAction,
	NotificationClickEvent,
	NotificationEvents,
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
import type { Unlisten } from '../device/modules.js';
import { fromBase64, toBase64 } from './blob.js';
import { ask, answerError, type DeviceAnswer } from './requests.js';
import { record } from './renderer.js';
import { host } from './timers.js';

const g = globalThis as Record<string, unknown>;

type Permission = 'default' | 'granted' | 'denied';

function domError(name: string, message: string): Error {
	return answerError({ error: name, message });
}

function failure(a: DeviceAnswer): Error {
	return answerError(a);
}

function permission(): Permission {
	try {
		const p = host('notify', 'permission');
		return p === 'granted' || p === 'denied' ? p : 'default';
	} catch {
		return 'default'; // no host: a test
	}
}

// Events: a small EventTarget for Notification objects.

interface Evt {
	type: string;
	target: unknown;
	currentTarget: unknown;
	defaultPrevented: boolean;
	preventDefault(): void;
	stopPropagation(): void;
	[k: string]: unknown;
}

type Handler = (e: Evt) => void;

function makeEvent(type: string, target: unknown, extra: Record<string, unknown> = {}): Evt {
	const e: Evt = {
		type,
		target,
		currentTarget: target,
		defaultPrevented: false,
		preventDefault() {
			e.defaultPrevented = true;
		},
		stopPropagation() {},
		...extra,
	};
	return e;
}

// Notifications the app showed in this run, by id, for their click and
// close events.
const shown = new Map<number, TernNotification>();
let nextNotification = 1;

function dataJSON(data: unknown): string {
	if (data === undefined || data === null) return '';
	try {
		return JSON.stringify(data) ?? '';
	} catch {
		throw domError('DataCloneError', 'Notification: data must be something JSON can hold');
	}
}

function dataURL(data: unknown): string | null {
	const u = data && typeof data === 'object' ? (data as { url?: unknown }).url : undefined;
	return typeof u === 'string' ? u : null;
}

/**
 * imageURL makes an image's URL absolute: a path is the app's server's,
 * as an img's src is. data: URLs and absolute URLs stay as they are.
 * Experimental.
 */
export function imageURL(u: unknown): string {
	if (u === undefined || u === null || u === '') return '';
	const s = String(u);
	if (/^[a-z][a-z0-9+.-]*:/i.test(s)) return s;
	try {
		return new URL(s, String((g.location as { href?: string } | undefined)?.href ?? 'http://localhost/')).href;
	} catch {
		return s;
	}
}

/** The most actions a notification shows (Android's limit; iOS's too, in Tern). */
const maxActions = 3;

/** An action as the host gets it. */
interface HostAction {
	action: string;
	title: string;
	type: 'button' | 'text';
	placeholder: string;
	foreground: boolean;
	destructive: boolean;
}

/**
 * actions checks and normalizes a notification's actions, as browsers do
 * for showNotification: each needs an action and a title; past maxActions
 * they are dropped. Experimental.
 */
export function normalizeActions(list: unknown): HostAction[] {
	if (list === undefined || list === null) return [];
	if (typeof list !== 'object' || typeof (list as { length?: unknown }).length !== 'number') {
		throw new TypeError('Notification: actions must be a list');
	}
	const out: HostAction[] = [];
	for (const a of Array.from(list as ArrayLike<Partial<NotificationAction>>)) {
		if (!a || typeof a !== 'object' || a.action === undefined || a.title === undefined) {
			throw new TypeError('Notification: each action needs an action and a title');
		}
		const type = a.type === undefined ? 'button' : a.type;
		if (type !== 'button' && type !== 'text') throw new TypeError(`Notification: action type ${String(type)}: use button or text`);
		out.push({
			action: String(a.action),
			title: String(a.title),
			type,
			placeholder: a.placeholder === undefined ? '' : String(a.placeholder),
			foreground: !!a.foreground,
			destructive: !!a.destructive,
		});
	}
	return out.slice(0, maxActions);
}

/** Options for new Notification: NotificationOptions' common part. */
interface NotificationOptions {
	actions?: NotificationAction[];
	image?: string;
	body?: string;
	tag?: string;
	data?: unknown;
	icon?: string;
	silent?: boolean | null;
	lang?: string;
	dir?: string;
	badge?: string;
	requireInteraction?: boolean;
	renotify?: boolean;
	timestamp?: number;
}

/** The web's Notification. Experimental. */
export class TernNotification {
	static get permission(): Permission {
		return permission();
	}
	/** Asks for the permission the first time; afterwards answers at once. */
	static async requestPermission(callback?: (p: Permission) => void): Promise<Permission> {
		let p = permission();
		if (p === 'default') {
			const a = await ask('notify.request');
			p = a.value === 'granted' || a.value === 'denied' ? (a.value as Permission) : permission();
		}
		callback?.(p);
		return p;
	}
	static readonly maxActions = maxActions;

	readonly title: string;
	readonly body: string;
	readonly tag: string;
	readonly data: unknown;
	readonly icon: string;
	readonly image: string;
	readonly silent: boolean | null;
	readonly lang: string;
	readonly dir: string;
	readonly badge: string;
	readonly requireInteraction: boolean;
	readonly renotify: boolean;
	readonly timestamp: number;
	readonly actions: readonly NotificationAction[];
	onclick: Handler | null = null;
	onshow: Handler | null = null;
	onerror: Handler | null = null;
	onclose: Handler | null = null;
	/** @internal */
	_id: number;
	/** @internal */
	_listeners = new Map<string, Handler[]>();
	/** @internal */
	_closed = false;

	constructor(title: string, options: NotificationOptions = {}) {
		if (title === undefined) throw new TypeError('Notification: 1 argument required, but only 0 present.');
		const o = options ?? {};
		this.title = String(title);
		this.body = o.body === undefined ? '' : String(o.body);
		this.tag = o.tag === undefined ? '' : String(o.tag);
		this.data = o.data === undefined ? null : o.data;
		this.icon = o.icon === undefined ? '' : String(o.icon);
		this.image = o.image === undefined ? '' : String(o.image);
		this.silent = o.silent ?? null;
		this.lang = o.lang ?? '';
		this.dir = o.dir ?? 'auto';
		this.badge = o.badge ?? '';
		this.requireInteraction = !!o.requireInteraction;
		this.renotify = !!o.renotify;
		this.timestamp = o.timestamp ?? Date.now();
		if (this.renotify && !this.tag) throw new TypeError('Notification: renotify needs a tag');
		const actions = normalizeActions(o.actions);
		this.actions = Object.freeze(actions.map((a) => Object.freeze({ ...a })));
		const data = dataJSON(this.data);
		this._id = nextNotification++;
		if (permission() !== 'granted') {
			// As in browsers: no permission is an error event, not an exception.
			setTimeout(() => this._fire('error'), 0);
			return;
		}
		shown.set(this._id, this);
		void ask('notify.show', {
			id: this._id,
			title: this.title,
			body: this.body,
			tag: this.tag,
			icon: imageURL(this.icon),
			image: imageURL(this.image),
			silent: this.silent === true,
			data,
			url: dataURL(this.data) ?? '',
			actions,
		}).then((a) => {
			if (a.error) {
				shown.delete(this._id);
				this._fire('error');
			} else if (!this._closed) this._fire('show');
		});
	}

	/** Takes the notification away (from the screen and the notification center). */
	close(): void {
		if (this._closed) return;
		this._closed = true;
		if (shown.delete(this._id)) record([21, 0, 'notify.close', JSON.stringify({ id: this._id, tag: this.tag })]);
		this._fire('close');
	}

	addEventListener(type: string, fn: Handler | { handleEvent: Handler } | null): void {
		if (!fn) return;
		const f = typeof fn === 'function' ? fn : (e: Evt) => fn.handleEvent(e);
		const list = this._listeners.get(type) ?? [];
		list.push(f);
		this._listeners.set(type, list);
	}

	removeEventListener(type: string, fn: Handler): void {
		const list = this._listeners.get(type);
		if (list) this._listeners.set(type, list.filter((f) => f !== fn));
	}

	dispatchEvent(e: Evt): boolean {
		const on = (this as unknown as Record<string, unknown>)['on' + e.type];
		if (typeof on === 'function') on.call(this, e);
		for (const f of [...(this._listeners.get(e.type) ?? [])]) f(e);
		return !e.defaultPrevented;
	}

	/** @internal */
	_fire(type: string): Evt {
		const e = makeEvent(type, this);
		try {
			this.dispatchEvent(e);
		} catch (err) {
			console.error(err);
		}
		return e;
	}
}

g.Notification = TernNotification;

// The app icon's badge: the Badging API's navigator.setAppBadge and
// clearAppBadge.

/**
 * badgeCount checks setAppBadge's contents as the Badging API does
 * ([EnforceRange] unsigned long long): undefined is a flag (-1), a
 * fraction is cut off, and NaN, infinities and negative numbers are a
 * TypeError. 0 clears the badge. Experimental.
 */
export function badgeCount(contents: unknown): number {
	if (contents === undefined) return -1;
	const n = Number(contents);
	if (!Number.isFinite(n) || n < 0 || n > Number.MAX_SAFE_INTEGER) {
		throw new TypeError(`setAppBadge: ${String(contents)} is not a count (a whole number from 0)`);
	}
	return Math.trunc(n);
}

async function setAppBadge(contents?: number): Promise<void> {
	const count = badgeCount(contents);
	if (permission() !== 'granted') throw domError('NotAllowedError', 'The badge needs the notification permission: ask with Notification.requestPermission()');
	const a = await ask('notify.badge', { count });
	if (a.error) throw failure(a);
}

{
	const nav = (g.navigator ??= {}) as Record<string, unknown>;
	nav.setAppBadge = setAppBadge;
	nav.clearAppBadge = () => setAppBadge(0);
}

// The service worker's events, delivered to the app.

type AnyListener = (e: unknown) => void;
const listeners = new Map<string, Set<AnyListener>>();
// Taps no one listened to yet (the tap that launched the app, before a
// page that listens has opened): the first listener gets them.
let unclaimed: { e: NotificationClickEvent; wait?: number; w: { settled(): Promise<unknown> } }[] = [];
let opener: ((url: string) => void) | null = null;

/**
 * Sets what a tap's url opens when no listener prevents it: the native
 * router's goto, for an app with pages. Experimental.
 */
export function setNotificationOpener(fn: ((url: string) => void) | null): void {
	opener = fn;
}

function emit(type: string, e: unknown): boolean {
	const set = listeners.get(type);
	if (!set || set.size === 0) return false;
	for (const f of [...set]) {
		try {
			f(e);
		} catch (err) {
			console.error(err);
		}
	}
	return true;
}

function messageData(text: string): PushMessageData {
	return {
		text: () => text,
		json: () => JSON.parse(text),
		arrayBuffer: () => {
			const b = new TextEncoder().encode(text);
			return b.buffer.slice(b.byteOffset, b.byteOffset + b.byteLength) as ArrayBuffer;
		},
	};
}

/** What notify.go sends JavaScript. */
interface Notice {
	kind: 'click' | 'push' | 'pushsubscriptionchange';
	id?: number;
	action?: string;
	reply?: string;
	/**
	 * The host waits for this run of the listeners (a background action or
	 * push): the app tells it, with notify.done, when their waitUntil
	 * promises have settled.
	 */
	wait?: number;
	title?: string;
	body?: string;
	tag?: string;
	url?: string;
	data?: unknown;
	payload?: string;
	shown?: boolean;
	oldSubscription?: PushSubscriptionJSON;
	newSubscription?: PushSubscriptionJSON;
}

/** A waitUntil that collects the promises the host waits for. */
function waiter(): { waitUntil(p: PromiseLike<unknown>): void; settled(): Promise<unknown> } {
	const waits: PromiseLike<unknown>[] = [];
	return {
		waitUntil(p) {
			waits.push(p);
		},
		settled: () => Promise.allSettled(waits),
	};
}

/** done tells the host that the listeners it waits for (wait) are done. */
function done(wait: number | undefined, w: { settled(): Promise<unknown> }): void {
	if (!wait) return;
	void w.settled().then(() => record([21, 0, 'notify.done', JSON.stringify({ wait })]));
}

// Pushes and subscription changes the host waits for that came before
// any listener (a push or a new FCM token that started the app in the
// background): the first listener of their type gets them.
let unclaimedPushes: { e: PushEvent; wait: number; w: ReturnType<typeof waiter> }[] = [];
let unclaimedChanges: { e: PushSubscriptionChangeEvent; wait: number; w: ReturnType<typeof waiter> }[] = [];

/** Delivers what happened to a notification (JSON, from the host's tick). Experimental. */
export function notify(body: string): void {
	const n = JSON.parse(body) as Notice;
	if (n.kind === 'push') {
		const w = waiter();
		const e: PushEvent = { type: 'push', data: n.payload ? messageData(n.payload) : null, shown: !!n.shown, waitUntil: w.waitUntil };
		if (!emit('push', e) && n.wait) {
			unclaimedPushes = [...unclaimedPushes.slice(-4), { e, wait: n.wait, w }];
			return;
		}
		done(n.wait, w);
		return;
	}
	if (n.kind === 'pushsubscriptionchange') {
		const w = waiter();
		const e: PushSubscriptionChangeEvent = {
			type: 'pushsubscriptionchange',
			oldSubscription: n.oldSubscription ?? null,
			newSubscription: n.newSubscription ?? null,
			waitUntil: w.waitUntil,
		};
		if (!emit('pushsubscriptionchange', e) && n.wait) {
			unclaimedChanges = [...unclaimedChanges.slice(-4), { e, wait: n.wait, w }];
			return;
		}
		done(n.wait, w);
		return;
	}
	if (n.kind !== 'click') return;
	const data = n.data === undefined ? null : n.data;
	let prevented = false;
	// The Notification the app showed in this run, if it's that one: its
	// click event is for taps on it, not on its actions.
	const mine = n.id ? shown.get(n.id) : undefined;
	if (mine) {
		if (!n.action) {
			const ce = mine._fire('click');
			if (ce.defaultPrevented) prevented = true;
		}
		shown.delete(mine._id);
	}
	const w = waiter();
	const e: NotificationClickEvent = {
		type: 'notificationclick',
		notification: { title: n.title ?? '', body: n.body ?? '', tag: n.tag ?? '', data },
		action: n.action ?? '',
		reply: typeof n.reply === 'string' ? n.reply : null,
		url: n.url || dataURL(data),
		get defaultPrevented() {
			return prevented;
		},
		preventDefault() {
			prevented = true;
		},
		waitUntil: w.waitUntil,
	};
	const heard = emit('notificationclick', e);
	if (!heard) unclaimed = [...unclaimed.slice(-4), { e, wait: n.wait, w }];
	else done(n.wait, w);
	// A background action doesn't open the app, so not its url either.
	if (!prevented && e.url && opener && !n.wait) {
		try {
			opener(e.url);
		} catch (err) {
			console.error(err);
		}
	}
}

function on(type: string, listener: AnyListener): Unlisten {
	let set = listeners.get(type);
	if (!set) {
		set = new Set();
		listeners.set(type, set);
	}
	const wrapped: AnyListener = (e) => listener(e);
	set.add(wrapped);
	if (type === 'notificationclick' && unclaimed.length) {
		const taps = unclaimed;
		unclaimed = [];
		// After the caller's setup, as an event would come.
		setTimeout(() => {
			for (const t of taps) {
				try {
					wrapped(t.e);
				} catch (err) {
					console.error(err);
				}
				done(t.wait, t.w);
			}
		}, 0);
	}
	if (type === 'pushsubscriptionchange' && unclaimedChanges.length) {
		const changes = unclaimedChanges;
		unclaimedChanges = [];
		setTimeout(() => {
			for (const c of changes) {
				try {
					wrapped(c.e);
				} catch (err) {
					console.error(err);
				}
				done(c.wait, c.w);
			}
		}, 0);
	}
	if (type === 'push' && unclaimedPushes.length) {
		const pushes = unclaimedPushes;
		unclaimedPushes = [];
		setTimeout(() => {
			for (const p of pushes) {
				try {
					wrapped(p.e);
				} catch (err) {
					console.error(err);
				}
				done(p.wait, p.w);
			}
		}, 0);
	}
	return () => {
		listeners.get(type)?.delete(wrapped);
	};
}

function time(at: Date | number): number {
	const t = at instanceof Date ? at.getTime() : Number(at);
	if (!Number.isFinite(t)) throw new TypeError('notifications.schedule: give at as a Date or milliseconds');
	return t;
}

/** The service worker's events and scheduled notifications (see @ternkit/tern/device). */
export const notifications: Notifications = {
	available: true,
	on(type, listener) {
		return on(type, listener as AnyListener);
	},
	async schedule(n: ScheduledNotification) {
		if (!n || typeof n !== 'object' || n.title === undefined) throw new TypeError('notifications.schedule: give at and a title');
		const at = time(n.at);
		if (permission() !== 'granted') throw domError('NotAllowedError', 'Notifications are not allowed: ask with Notification.requestPermission()');
		const data = dataJSON(n.data);
		const a = await ask('notify.show', {
			id: 0,
			title: String(n.title),
			body: n.body === undefined ? '' : String(n.body),
			tag: n.tag === undefined ? '' : String(n.tag),
			data,
			url: dataURL(n.data) ?? '',
			actions: normalizeActions(n.actions),
			image: imageURL(n.image),
			icon: imageURL(n.icon),
			at,
		});
		if (a.error) throw failure(a);
	},
	async scheduled(): Promise<PendingNotification[]> {
		const a = await ask('notify.pending');
		if (a.error) throw failure(a);
		return (a.value as PendingNotification[] | null) ?? [];
	},
	async cancel(tag?: string) {
		const a = await ask('notify.cancel', { tag: tag === undefined ? '' : String(tag) });
		if (a.error) throw failure(a);
	},
	async canScheduleExact() {
		const a = await ask('notify.exact');
		if (a.error) throw failure(a);
		return a.value === true;
	},
	async requestScheduleExact() {
		const a = await ask('notify.requestExact');
		if (a.error) throw failure(a);
		return a.value === true;
	},
};

// Push.

function b64url(bytes: Uint8Array): string {
	return toBase64(bytes).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

function fromB64url(s: string): Uint8Array {
	let t = s.replace(/-/g, '+').replace(/_/g, '/');
	while (t.length % 4) t += '=';
	return fromBase64(t);
}

function buffer(b: Uint8Array): ArrayBuffer {
	return b.buffer.slice(b.byteOffset, b.byteOffset + b.byteLength) as ArrayBuffer;
}

/** The application server key as base64url ('' for none). */
function serverKey(k: PushSubscribeOptions['applicationServerKey']): string {
	if (k === undefined || k === null) return '';
	if (typeof k === 'string') {
		if (!/^[A-Za-z0-9_-]+=*$/.test(k)) throw domError('InvalidCharacterError', 'applicationServerKey: not base64url');
		return k.replace(/=+$/, '');
	}
	const bytes = k instanceof ArrayBuffer ? new Uint8Array(k) : new Uint8Array(k.buffer, k.byteOffset, k.byteLength);
	return b64url(bytes);
}

class Subscription implements TernPushSubscription {
	readonly endpoint: string;
	readonly expirationTime: number | null;
	readonly options: { userVisibleOnly: boolean; applicationServerKey: ArrayBuffer | null };
	/** @internal */
	_keys: { p256dh?: string; auth?: string };
	constructor(j: PushSubscriptionJSON & { applicationServerKey?: string }) {
		this.endpoint = j.endpoint;
		this.expirationTime = j.expirationTime ?? null;
		this._keys = j.keys ?? {};
		this.options = {
			userVisibleOnly: true,
			applicationServerKey: j.applicationServerKey ? buffer(fromB64url(j.applicationServerKey)) : null,
		};
	}
	getKey(name: 'p256dh' | 'auth'): ArrayBuffer | null {
		const k = this._keys[name];
		return k ? buffer(fromB64url(k)) : null;
	}
	toJSON(): PushSubscriptionJSON {
		const keys: { p256dh?: string; auth?: string } = {};
		if (this._keys.p256dh) keys.p256dh = this._keys.p256dh;
		if (this._keys.auth) keys.auth = this._keys.auth;
		return { endpoint: this.endpoint, expirationTime: this.expirationTime, keys };
	}
	async unsubscribe(): Promise<boolean> {
		const a = await ask('push.unsubscribe');
		if (a.error) throw failure(a);
		return a.value === true;
	}
}

/** The Push API's PushManager, natively (see @ternkit/tern/device). */
export const pushManager: TernPushManager = {
	async subscribe(options: PushSubscribeOptions = {}) {
		if (options.userVisibleOnly !== true) {
			// Chrome's rule: every push shows a notification, which is what
			// APNs' alerts and the Android host do.
			throw domError('NotAllowedError', 'pushManager.subscribe: userVisibleOnly must be true');
		}
		const key = serverKey(options.applicationServerKey);
		if (permission() === 'default') await TernNotification.requestPermission();
		if (permission() !== 'granted') throw domError('NotAllowedError', 'Notifications are not allowed');
		const a = await ask('push.subscribe', { applicationServerKey: key, userVisibleOnly: true });
		if (a.error) throw failure(a);
		return new Subscription(a.value as PushSubscriptionJSON & { applicationServerKey?: string });
	},
	async getSubscription() {
		const a = await ask('push.get');
		if (a.error) throw failure(a);
		return a.value ? new Subscription(a.value as PushSubscriptionJSON & { applicationServerKey?: string }) : null;
	},
	async permissionState() {
		const p = permission();
		return p === 'default' ? 'prompt' : p;
	},
};

export type { NotificationEvents };
