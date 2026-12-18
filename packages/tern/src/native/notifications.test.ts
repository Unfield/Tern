import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('svelte/renderer', () => ({ createRenderer: (o: unknown) => o }));
import { drain } from './renderer.js';
import { fireTimer } from './timers.js';
import { settleDevice } from './requests.js';
import './webapis.js';
import { badgeCount, imageURL, notifications, notify, pushManager, setNotificationOpener, TernNotification } from './notifications.js';
import { notifications as webNotifications, pushManager as webPush } from '../device/notifications.js';

// A fake host: Notification.permission comes from Go.
let perm = 'default';
let timers: number[] = [];
(globalThis as Record<string, unknown>).__tern_host = (kind: string, ...args: unknown[]) => {
	if (kind === 'notify' && args[0] === 'permission') return perm;
	if (kind === 'timer') timers.push(args[0] as number);
	if (kind === 'env') return JSON.stringify({ languages: ['en-US'], online: true });
	return undefined;
};

type Req = [number, string, string];

function requests(): Req[] {
	const flat = drain();
	const ARGS = [2, 2, 1, 1, 3, 1, 2, 3, 2, 2, 2, 3, 1, 2, 1, 2, 2, 2, 1, 2, 1, 3];
	const out: Req[] = [];
	for (let i = 0; i < flat.length; ) {
		const k = flat[i] as number;
		if (k === 21) out.push([flat[i + 1] as number, flat[i + 2] as string, flat[i + 3] as string]);
		i += 1 + ARGS[k]!;
	}
	return out;
}

// Fires the timers set so far, as the host's tick would.
function tick() {
	const t = timers;
	timers = [];
	for (const id of t) fireTimer(id);
}

async function settle() {
	for (let i = 0; i < 10; i++) await Promise.resolve();
}

const N = (globalThis as unknown as { Notification: typeof TernNotification }).Notification;

describe('native notifications', () => {
	beforeEach(() => {
		drain();
		perm = 'default';
		setNotificationOpener(null);
	});

	it('is the global Notification, with the permission from Go', async () => {
		expect(N).toBe(TernNotification);
		expect(N.permission).toBe('default');
		const p = N.requestPermission();
		const [[id, api]] = requests() as [Req];
		expect(api).toBe('notify.request');
		perm = 'granted';
		settleDevice(id, '{"value":"granted"}');
		expect(await p).toBe('granted');
		// Granted: answered at once, without asking.
		expect(await N.requestPermission()).toBe('granted');
		expect(requests()).toEqual([]);
	});

	it('shows a notification, and fires show, click and close', async () => {
		perm = 'granted';
		const events: string[] = [];
		const n = new N('Hallo', { body: 'Welt', tag: 't1', data: { url: '/todos/2', n: 1 } });
		n.onshow = () => events.push('show');
		n.addEventListener('click', () => events.push('click'));
		n.onclose = () => events.push('close');
		const [[id, api, arg]] = requests() as [Req];
		expect(api).toBe('notify.show');
		const a = JSON.parse(arg);
		expect(a).toMatchObject({ title: 'Hallo', body: 'Welt', tag: 't1', url: '/todos/2', data: '{"url":"/todos/2","n":1}' });
		settleDevice(id, '{"value":null}');
		await settle();
		expect(events).toEqual(['show']);

		// The tap, as notify.go delivers it; the opener gets data.url.
		const opened: string[] = [];
		setNotificationOpener((u) => opened.push(u));
		const clicks: unknown[] = [];
		const off = notifications.on('notificationclick', (e) => clicks.push([e.notification.tag, e.notification.data, e.url, e.action]));
		notify(JSON.stringify({ kind: 'click', id: a.id, title: 'Hallo', body: 'Welt', tag: 't1', data: { url: '/todos/2', n: 1 } }));
		expect(events).toEqual(['show', 'click']);
		expect(clicks).toEqual([['t1', { url: '/todos/2', n: 1 }, '/todos/2', '']]);
		expect(opened).toEqual(['/todos/2']);
		off();

		const m = new N('Zwei');
		const [[, , arg2]] = requests() as [Req];
		m.close();
		const close = requests();
		expect(close.map((r) => r[1])).toEqual(['notify.close']);
		expect(JSON.parse(close[0]![2]).id).toBe(JSON.parse(arg2).id);
	});

	it('fires error without the permission, and prevents the default', async () => {
		perm = 'denied';
		const n = new N('Nope');
		let err = false;
		n.onerror = () => (err = true);
		expect(requests()).toEqual([]);
		tick();
		expect(err).toBe(true);

		const opened: string[] = [];
		setNotificationOpener((u) => opened.push(u));
		const off = notifications.on('notificationclick', (e) => e.preventDefault());
		notify(JSON.stringify({ kind: 'click', url: '/x' }));
		expect(opened).toEqual([]);
		off();
	});

	it('keeps a tap no one listened to for the first listener', async () => {
		notify(JSON.stringify({ kind: 'click', title: 'Launch', url: '/launch' }));
		const got: string[] = [];
		notifications.on('notificationclick', (e) => got.push(e.notification.title + ' ' + e.url));
		tick();
		expect(got).toEqual(['Launch /launch']);
	});

	it('asks whether scheduled notifications are exact', async () => {
		const can = notifications.canScheduleExact();
		const req = notifications.requestScheduleExact();
		const [[a, api1], [b, api2]] = requests() as [Req, Req];
		expect([api1, api2]).toEqual(['notify.exact', 'notify.requestExact']);
		settleDevice(a, '{"value":false}');
		settleDevice(b, '{"value":true}');
		expect(await can).toBe(false);
		expect(await req).toBe(true);
		expect(await webNotifications.canScheduleExact()).toBe(false);
	});

	it('sets the app badge, as the Badging API does', async () => {
		const nav = globalThis.navigator as unknown as { setAppBadge(n?: number): Promise<void>; clearAppBadge(): Promise<void> };
		perm = 'denied';
		await expect(nav.setAppBadge(3)).rejects.toMatchObject({ name: 'NotAllowedError' });
		perm = 'granted';
		const set = nav.setAppBadge(3.7);
		const [[id, api, arg]] = requests() as [Req];
		expect(api).toBe('notify.badge');
		expect(JSON.parse(arg)).toEqual({ count: 3 });
		settleDevice(id, '{"value":null}');
		await set;
		void nav.clearAppBadge();
		void nav.setAppBadge();
		expect(requests().map((r) => JSON.parse(r[2]).count)).toEqual([0, -1]);
		expect(() => badgeCount(-1)).toThrow(TypeError);
		expect(() => badgeCount(NaN)).toThrow(TypeError);
		expect(() => badgeCount(Infinity)).toThrow(TypeError);
		expect(badgeCount(undefined)).toBe(-1);
	});

	it('sends image and icon as absolute URLs', async () => {
		perm = 'granted';
		const base = (globalThis as { location?: { href: string } }).location?.href ?? 'http://localhost/';
		new N('Picture', { image: '/img/cat.jpg', icon: 'https://cdn.example/i.png' });
		const [[id, , arg]] = requests() as [Req];
		const sent = JSON.parse(arg);
		expect(sent.image).toBe(new URL('/img/cat.jpg', base).href);
		expect(sent.icon).toBe('https://cdn.example/i.png');
		settleDevice(id, '{"value":null}');
		expect(imageURL('data:image/png;base64,AA')).toBe('data:image/png;base64,AA');
		expect(imageURL(undefined)).toBe('');
	});

	it('shows actions, and a click on one has its action and reply', async () => {
		perm = 'granted';
		expect(N.maxActions).toBe(3);
		const n = new N('Chat', {
			tag: 'chat',
			actions: [
				{ action: 'done', title: 'Done' },
				{ action: 'reply', title: 'Reply', type: 'text', placeholder: 'Message' },
				{ action: 'open', title: 'Open', foreground: true },
				{ action: 'fourth', title: 'Dropped' },
			],
		});
		expect(n.actions.map((a) => a.action)).toEqual(['done', 'reply', 'open']);
		const [[id, , arg]] = requests() as [Req];
		expect(JSON.parse(arg).actions).toEqual([
			{ action: 'done', title: 'Done', type: 'button', placeholder: '', foreground: false, destructive: false },
			{ action: 'reply', title: 'Reply', type: 'text', placeholder: 'Message', foreground: false, destructive: false },
			{ action: 'open', title: 'Open', type: 'button', placeholder: '', foreground: true, destructive: false },
		]);
		settleDevice(id, '{"value":null}');
		expect(() => new N('Bad', { actions: [{ title: 'no id' } as never] })).toThrow(TypeError);
		expect(() => new N('Bad', { actions: [{ action: 'a', title: 'A', type: 'slider' } as never] })).toThrow(TypeError);

		// An action in the background: no click event on the Notification,
		// no navigation, and notify.done once waitUntil's promise settles.
		let clicked = false;
		n.onclick = () => (clicked = true);
		const opened: string[] = [];
		setNotificationOpener((u) => opened.push(u));
		let finish!: () => void;
		const got: unknown[] = [];
		const off = notifications.on('notificationclick', (e) => {
			got.push([e.action, e.reply]);
			e.waitUntil(new Promise<void>((r) => (finish = r)));
		});
		notify(JSON.stringify({ kind: 'click', id: JSON.parse(arg).id, action: 'reply', reply: 'On my way', wait: 7, tag: 'chat', url: '/chat' }));
		expect(got).toEqual([['reply', 'On my way']]);
		expect(clicked).toBe(false);
		expect(opened).toEqual([]);
		await settle();
		expect(requests()).toEqual([]);
		finish();
		await settle();
		expect(requests()).toEqual([[0, 'notify.done', '{"wait":7}']]);
		// A tap on the notification itself has no reply.
		notify(JSON.stringify({ kind: 'click', title: 'Chat' }));
		expect(got[1]).toEqual(['', null]);
		off();
	});

	it('keeps a push that woke the app for the first push listener', async () => {
		notify(JSON.stringify({ kind: 'push', payload: '{"data":{"sync":1}}', wait: 3 }));
		await settle();
		expect(requests()).toEqual([]);
		const got: unknown[] = [];
		const off = notifications.on('push', (e) => got.push(e.data?.json()));
		tick();
		await settle();
		expect(got).toEqual([{ data: { sync: 1 } }]);
		expect(requests()).toEqual([[0, 'notify.done', '{"wait":3}']]);
		off();
	});

	it('waits for the listeners of a new FCM token that woke the app', async () => {
		const sub = (endpoint: string) => ({ endpoint, expirationTime: null, keys: {} });
		const fcm = 'https://fcm.googleapis.com/v1/projects/tern-test/messages:send#';
		notify(JSON.stringify({ kind: 'pushsubscriptionchange', oldSubscription: sub(fcm + 'a'), newSubscription: sub(fcm + 'b'), wait: 5 }));
		await settle();
		expect(requests()).toEqual([]);
		let finish = () => {};
		const got: unknown[] = [];
		const off = notifications.on('pushsubscriptionchange', (e) => {
			got.push(e.oldSubscription?.endpoint, e.newSubscription?.endpoint);
			e.waitUntil(new Promise<void>((r) => (finish = r)));
		});
		tick();
		await settle();
		expect(got).toEqual([fcm + 'a', fcm + 'b']);
		expect(requests()).toEqual([]);
		finish();
		await settle();
		expect(requests()).toEqual([[0, 'notify.done', '{"wait":5}']]);
		// While the app runs, a change without wait needs no answer.
		notify(JSON.stringify({ kind: 'pushsubscriptionchange', oldSubscription: null, newSubscription: sub(fcm + 'c') }));
		await settle();
		expect(got.length).toBe(4);
		expect(requests()).toEqual([]);
		off();
	});

	it('delivers pushes', () => {
		const got: unknown[] = [];
		const off = notifications.on('push', (e) => got.push(e.data?.json(), e.shown));
		notify(JSON.stringify({ kind: 'push', payload: '{"title":"Neu","url":"/x"}', shown: true }));
		expect(got).toEqual([{ title: 'Neu', url: '/x' }, true]);
		off();
		notify(JSON.stringify({ kind: 'push', payload: '{}' }));
		expect(got.length).toBe(2);
	});

	it('subscribes to push as the Push API does', async () => {
		await expect(pushManager.subscribe({ userVisibleOnly: false })).rejects.toMatchObject({ name: 'NotAllowedError' });
		perm = 'granted';
		const p = pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: new Uint8Array([1, 2, 255]) });
		await settle();
		const [[id, api, arg]] = requests() as [Req];
		expect(api).toBe('push.subscribe');
		expect(JSON.parse(arg)).toEqual({ applicationServerKey: 'AQL_', userVisibleOnly: true });
		settleDevice(id, JSON.stringify({ value: { endpoint: 'https://api.sandbox.push.apple.com/3/device/abcd', expirationTime: null, keys: {} } }));
		const sub = await p;
		expect(sub.toJSON()).toEqual({ endpoint: 'https://api.sandbox.push.apple.com/3/device/abcd', expirationTime: null, keys: {} });
		expect(sub.getKey('p256dh')).toBeNull();
		expect(JSON.stringify(sub)).toContain('api.sandbox.push.apple.com');
		expect(await pushManager.permissionState()).toBe('granted');

		const q = pushManager.getSubscription();
		const [[gid, gapi]] = requests() as [Req];
		expect(gapi).toBe('push.get');
		settleDevice(gid, JSON.stringify({ value: { endpoint: 'https://up.example/x', expirationTime: null, keys: { p256dh: 'AQI', auth: 'Aw' } } }));
		const s2 = (await q)!;
		expect(new Uint8Array(s2.getKey('p256dh')!)).toEqual(new Uint8Array([1, 2]));
		const u = s2.unsubscribe();
		const [[uid, uapi]] = requests() as [Req];
		expect(uapi).toBe('push.unsubscribe');
		settleDevice(uid, '{"value":true}');
		expect(await u).toBe(true);
	});

	it('schedules', async () => {
		perm = 'granted';
		const at = new Date(Date.now() + 60_000);
		const p = notifications.schedule({ at, title: 'Später', tag: 's' });
		const [[id, api, arg]] = requests() as [Req];
		expect(api).toBe('notify.show');
		expect(JSON.parse(arg)).toMatchObject({ title: 'Später', tag: 's', at: at.getTime() });
		settleDevice(id, '{"value":null}');
		await p;
		perm = 'denied';
		await expect(notifications.schedule({ at, title: 'x' })).rejects.toMatchObject({ name: 'NotAllowedError' });
	});
});

describe('notifications in a browser', () => {
	it('rejects what needs a service worker or Tern Native', async () => {
		expect(webNotifications.available).toBe(false);
		await expect(webNotifications.schedule({ at: 0, title: 'x' })).rejects.toMatchObject({ name: 'NotSupportedError' });
		await expect(webPush.subscribe({ userVisibleOnly: true })).rejects.toMatchObject({ name: 'NotSupportedError' });
		expect(await webPush.getSubscription()).toBeNull();
		expect(webNotifications.on('push', () => {})).toBeTypeOf('function');
	});
});
