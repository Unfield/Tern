// Notifications and push (experimental; ADR 0035, milestone 4). Showing a
// notification is the web's Notification API, natively too. Push has no
// service worker natively, so @ternkit/tern/device has the closest honest
// mapping: pushManager (the Push API's PushManager, whose subscriptions'
// endpoints are APNs on iOS and UnifiedPush on Android) and
// notifications, where the service worker's push and notificationclick
// events arrive, and notifications scheduled for later, which the web has
// no standard for. This is the browser's side; a native build resolves
// @ternkit/tern/device to native/device.ts.

import type { Unlisten } from './modules.js';

/** What subscribe takes: the Push API's PushSubscriptionOptionsInit. */
export interface PushSubscribeOptions {
	/** Must be true: every push shows a notification (as Chrome requires). */
	userVisibleOnly?: boolean;
	/**
	 * The server's VAPID public key, base64url or bytes. Browsers and
	 * UnifiedPush need it; APNs ignores it (the server authenticates with
	 * its own key).
	 */
	applicationServerKey?: string | ArrayBuffer | ArrayBufferView | null;
}

/** A subscription's JSON, which the app sends its server: PushSubscriptionJSON. */
export interface PushSubscriptionJSON {
	endpoint: string;
	expirationTime: number | null;
	keys: { p256dh?: string; auth?: string };
}

/**
 * A push subscription: the Push API's PushSubscription. Its endpoint is
 * where the server sends to: a push service's URL in a browser, an APNs
 * device URL (https://api.push.apple.com/3/device/<token>) on iOS, a
 * UnifiedPush endpoint on Android. Send toJSON() to the server; package
 * push sends to all three.
 */
export interface TernPushSubscription {
	readonly endpoint: string;
	readonly expirationTime: number | null;
	readonly options: { userVisibleOnly: boolean; applicationServerKey: ArrayBuffer | null };
	getKey(name: 'p256dh' | 'auth'): ArrayBuffer | null;
	toJSON(): PushSubscriptionJSON;
	unsubscribe(): Promise<boolean>;
}

/** The Push API's PushManager, natively without a service worker. */
export interface TernPushManager {
	/** Subscribes, asking for the notification permission first if need be. */
	subscribe(options?: PushSubscribeOptions): Promise<TernPushSubscription>;
	/** The current subscription, or null. */
	getSubscription(): Promise<TernPushSubscription | null>;
	/** granted, denied or prompt. */
	permissionState(options?: PushSubscribeOptions): Promise<'granted' | 'denied' | 'prompt'>;
}

/**
 * A button on a notification: the web's NotificationAction, with what
 * Tern adds. type 'text' is a text field (Reply) whose text comes with
 * the click as reply, as in Chrome.
 */
export interface NotificationAction {
	/** The id the click's action gets. */
	action: string;
	/** The button's label. */
	title: string;
	/** Ignored natively: neither platform shows an action's icon. */
	icon?: string;
	/** 'button' (the default) or 'text': a text field, whose text is the click's reply. */
	type?: 'button' | 'text';
	/** The text field's placeholder (type 'text'). */
	placeholder?: string;
	/**
	 * Natively: true opens the app, as a tap on the notification does. By
	 * default the app handles the action without coming to the front (in
	 * the background, started without its screens if it wasn't running).
	 */
	foreground?: boolean;
	/** Natively: shown as destructive (red on iOS). */
	destructive?: boolean;
}

declare global {
	// What Tern Native's Notification takes besides lib.dom's options. In a
	// browser, new Notification with actions throws: show them from the
	// service worker (registration.showNotification).
	interface NotificationOptions {
		actions?: NotificationAction[];
		/** A picture shown large in the notification (natively a path on the app's server or a URL). */
		image?: string;
	}
}

/** A notification as an event describes it (the parts of Notification that survive a relaunch). */
export interface NotificationInfo {
	title: string;
	body: string;
	tag: string;
	data: unknown;
}

/**
 * A tap on a notification: the service worker's NotificationEvent. url is
 * Tern's: the push payload's url, or data.url of a notification the app
 * showed. Natively, when no listener calls preventDefault, an app with
 * pages navigates to it.
 */
export interface NotificationClickEvent {
	readonly type: 'notificationclick';
	readonly notification: NotificationInfo;
	/** The action's id (NotificationAction.action), or '' for a tap on the notification itself. */
	readonly action: string;
	/** What the user typed into a text action ('text'), else null: Chrome's reply. */
	readonly reply: string | null;
	readonly url: string | null;
	readonly defaultPrevented: boolean;
	preventDefault(): void;
	/**
	 * Natively, for an action handled in the background: the app may be
	 * suspended once the promises settle (iOS gives it about 30 seconds).
	 */
	waitUntil(promise: PromiseLike<unknown>): void;
}

/** A push's data: the Push API's PushMessageData. */
export interface PushMessageData {
	text(): string;
	json(): any;
	arrayBuffer(): ArrayBuffer;
}

/**
 * A push that arrived while the app runs: the service worker's PushEvent.
 * data is Tern's payload, {title, body, tag, url, data}, as package push
 * sends it. shown says whether the system shows a notification for it
 * (natively it does for pushes with a title; the app doesn't have to).
 */
export interface PushEvent {
	readonly type: 'push';
	readonly data: PushMessageData | null;
	readonly shown: boolean;
	waitUntil(promise: PromiseLike<unknown>): void;
}

/** The subscription changed (a new APNs token or endpoint): send the new one to the server. */
export interface PushSubscriptionChangeEvent {
	readonly type: 'pushsubscriptionchange';
	readonly oldSubscription: PushSubscriptionJSON | null;
	readonly newSubscription: PushSubscriptionJSON | null;
	waitUntil(promise: PromiseLike<unknown>): void;
}

/** The events notifications.on listens to. */
export interface NotificationEvents {
	notificationclick: NotificationClickEvent;
	push: PushEvent;
	pushsubscriptionchange: PushSubscriptionChangeEvent;
}

/** A notification for later (notifications.schedule). */
export interface ScheduledNotification {
	/** When: a Date or a time in milliseconds since 1970. */
	at: Date | number;
	title: string;
	body?: string;
	/** Replaces a pending or shown notification with the same tag; cancel takes it. */
	tag?: string;
	/** Anything JSON can hold; the click's notification.data. */
	data?: unknown;
	/** Buttons, as new Notification's actions. */
	actions?: NotificationAction[];
	/** A picture, as new Notification's image. */
	image?: string;
	/** Android: the large icon beside the text, as new Notification's icon. */
	icon?: string;
}

/** A scheduled notification that hasn't been shown yet. */
export interface PendingNotification {
	tag: string;
	title: string;
	body: string;
	/** When, in milliseconds since 1970. */
	at: number;
}

/**
 * What a service worker would get, delivered to the app, and what the web
 * has no standard for. In a browser, on hears what the app's service
 * worker forwards (postMessage({ tern: type, ... }), see docs/native/notifications.md),
 * and schedule rejects with NotSupportedError.
 */
export interface Notifications {
	/** Whether the events and schedule work here: false in a browser. */
	readonly available: boolean;
	/** Listens to taps, pushes and subscription changes; returns a function that stops. */
	on<E extends keyof NotificationEvents>(type: E, listener: (event: NotificationEvents[E]) => void): Unlisten;
	/** Shows a notification at a time, even if the app isn't running then. */
	schedule(n: ScheduledNotification): Promise<void>;
	/** The scheduled notifications not shown yet. */
	scheduled(): Promise<PendingNotification[]>;
	/** Cancels the scheduled notification with tag, or all of them. */
	cancel(tag?: string): Promise<void>;
	/**
	 * Whether scheduled notifications show on time. Always on iOS; on
	 * Android when the app may set exact alarms (Android 14 and later ask
	 * the user, see requestScheduleExact); otherwise Android may show them
	 * minutes late. false in a browser.
	 */
	canScheduleExact(): Promise<boolean>;
	/**
	 * On Android, opens the system setting that allows the app exact alarms,
	 * and resolves with canScheduleExact's answer when the user comes back;
	 * scheduled notifications become exact then. Elsewhere it resolves at
	 * once.
	 */
	requestScheduleExact(): Promise<boolean>;
}

function domError(message: string, name: string): Error {
	const D = (globalThis as { DOMException?: new (m: string, n: string) => Error }).DOMException;
	if (D) return new D(message, name);
	const e = new Error(message);
	e.name = name;
	return e;
}

interface ServiceWorkerish {
	getRegistration(): Promise<{ pushManager: TernPushManager } | undefined>;
	addEventListener(type: 'message', fn: (e: { data: unknown }) => void): void;
	removeEventListener(type: 'message', fn: (e: { data: unknown }) => void): void;
}

function serviceWorker(): ServiceWorkerish | undefined {
	return (globalThis as { navigator?: { serviceWorker?: ServiceWorkerish } }).navigator?.serviceWorker;
}

async function registration(): Promise<{ pushManager: TernPushManager } | undefined> {
	const sw = serviceWorker();
	if (!sw || typeof (globalThis as { PushManager?: unknown }).PushManager === 'undefined') {
		throw domError('Push needs a browser with service workers and the Push API', 'NotSupportedError');
	}
	return sw.getRegistration();
}

/**
 * The Push API's PushManager. In a browser it is the pushManager of the
 * page's service worker registration, which the app registers itself
 * (navigator.serviceWorker.register); without one, subscribe rejects
 * with NotSupportedError. Natively, the platform's push service.
 */
export const pushManager: TernPushManager = {
	async subscribe(options) {
		const reg = await registration();
		if (!reg) throw domError('Register a service worker for push first (navigator.serviceWorker.register)', 'NotSupportedError');
		return reg.pushManager.subscribe(options);
	},
	async getSubscription() {
		const reg = await registration().catch(() => undefined);
		return reg ? reg.pushManager.getSubscription() : null;
	},
	async permissionState(options) {
		const reg = await registration().catch(() => undefined);
		if (reg) return reg.pushManager.permissionState(options);
		const p = (globalThis as { Notification?: { permission: string } }).Notification?.permission;
		return p === 'granted' ? 'granted' : p === 'denied' ? 'denied' : 'prompt';
	},
};

function noop(): void {}

/**
 * The service worker's events, delivered to the app, and scheduled
 * notifications. In a browser, the events are what the app's service
 * worker forwards with postMessage({ tern: 'notificationclick' |
 * 'push' | 'pushsubscriptionchange', ... }); schedule rejects with
 * NotSupportedError.
 */
export const notifications: Notifications = {
	available: false,
	on(type, listener) {
		const sw = serviceWorker();
		if (!sw) return noop;
		const fn = (e: { data: unknown }) => {
			const d = e.data as Record<string, unknown> | null;
			if (!d || typeof d !== 'object' || d.tern !== type) return;
			listener(forwarded(type, d) as never);
		};
		sw.addEventListener('message', fn);
		return () => sw.removeEventListener('message', fn);
	},
	schedule() {
		return Promise.reject(domError('Scheduled notifications need Tern Native; the web has no API for them', 'NotSupportedError'));
	},
	async scheduled() {
		return [];
	},
	async cancel() {},
	async canScheduleExact() {
		return false;
	},
	async requestScheduleExact() {
		return false;
	},
};

/** An event from what a service worker posted. */
function forwarded(type: keyof NotificationEvents, d: Record<string, unknown>): NotificationEvents[keyof NotificationEvents] {
	const waitUntil = noop;
	if (type === 'push') {
		const text = typeof d.data === 'string' ? d.data : JSON.stringify(d.data ?? null);
		return { type, shown: !!d.shown, waitUntil, data: messageData(text) };
	}
	if (type === 'pushsubscriptionchange') {
		return {
			type,
			waitUntil,
			oldSubscription: (d.oldSubscription as PushSubscriptionJSON) ?? null,
			newSubscription: (d.newSubscription as PushSubscriptionJSON) ?? null,
		};
	}
	const n = (d.notification ?? {}) as Partial<NotificationInfo>;
	let prevented = false;
	const data = n.data ?? null;
	const url = typeof d.url === 'string' ? d.url : data && typeof (data as { url?: unknown }).url === 'string' ? (data as { url: string }).url : null;
	return {
		type,
		notification: { title: n.title ?? '', body: n.body ?? '', tag: n.tag ?? '', data },
		action: typeof d.action === 'string' ? d.action : '',
		reply: typeof d.reply === 'string' ? d.reply : null,
		url,
		get defaultPrevented() {
			return prevented;
		},
		preventDefault() {
			prevented = true;
		},
		waitUntil,
	};
}

/** PushMessageData of text. */
export function messageData(text: string): PushMessageData {
	return {
		text: () => text,
		json: () => JSON.parse(text),
		arrayBuffer: () => {
			const b = new TextEncoder().encode(text);
			return b.buffer.slice(b.byteOffset, b.byteOffset + b.byteLength) as ArrayBuffer;
		},
	};
}
