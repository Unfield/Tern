# Notifications and push

Notifications in a Tern Native app are the web's Notification API. Push has no service worker natively, so `@ternkit/tern/device` has the closest honest mapping: `pushManager`, shaped like the Push API's `PushManager`, and `notifications`, where the events a service worker would get (`push`, `notificationclick`, `pushsubscriptionchange`) arrive in the app, plus notifications scheduled for later.

The server half is package `push`, which sends to browsers, APNs, FCM and UnifiedPush with one API: see [Push notifications](../push.md). The design and where it deviates from the web are recorded in [ADR 0035, milestone 4](../adr/0035-native-gestures-and-device-apis.md#milestone-4-notifications-and-push).

## An example

```svelte
<script>
  import { notifications, pushManager } from '@ternkit/tern/device';

  let { data } = $props(); // data.vapidKey from the page's load, see push.md
  let permission = $state(Notification.permission); // default, granted or denied
  let last = $state('');

  async function ask() {
    permission = await Notification.requestPermission();
  }

  function now() {
    const n = new Notification('Todos', { body: '2 open', tag: 'todos', data: { url: '/todos' } });
    n.onclick = () => console.log('tapped while this run of the app still holds n');
  }

  async function later() {
    await notifications.schedule({
      at: Date.now() + 60_000,
      title: 'Reminder',
      body: 'A minute has passed',
      tag: 'later',
      data: { url: '/todos' },
    });
  }

  async function subscribe() {
    const sub = await pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: data.vapidKey });
    await fetch('/push/subscribe', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(sub),
    });
  }

  // A tap on any notification, also one that started the app.
  $effect(() => notifications.on('notificationclick', (e) => (last = `tapped ${e.notification.title} → ${e.url}`)));
  // A push while the app runs.
  $effect(() => notifications.on('push', (e) => (last = `push: ${e.data?.json().title}`)));
  // A new APNs or FCM token or UnifiedPush endpoint: tell the server.
  $effect(() =>
    notifications.on('pushsubscriptionchange', (e) =>
      fetch('/push/subscribe', { method: 'POST', body: JSON.stringify(e.newSubscription) }),
    ),
  );
</script>

<p>Permission: {permission}</p>
<button onclick={ask}>Allow notifications</button>
<button onclick={now} disabled={permission !== 'granted'}>Notify now</button>
<button onclick={later} disabled={permission !== 'granted'}>In a minute</button>
<button onclick={subscribe}>Subscribe to push</button>
<p>{last}</p>
```

`notifications.on` returns the function that stops listening, so returning it from `$effect` removes the listener with the component.

## What maps to what

| API | iOS | Android |
|---|---|---|
| `Notification.requestPermission()`, `Notification.permission` | `UNUserNotificationCenter`'s authorization (alert, sound, badge) | The `POST_NOTIFICATIONS` runtime permission on Android 13 and later; granted before |
| `new Notification(title, { body, tag, data, silent, actions, image, icon })`, `close()`; `show`, `click`, `close`, `error` events | A notification request, shown at once, in the foreground too; `tag` is its identifier, so a new one replaces an old one with the same tag | `NotificationManager` with a channel `tern` of high importance; `tag` is the notification's tag |
| `notifications.schedule({ at, title, body, tag, data, actions, image, icon })`, `scheduled()`, `cancel(tag)` | `UNCalendarNotificationTrigger` | `AlarmManager.setExactAndAllowWhileIdle` where the app may set exact alarms, else `setAndAllowWhileIdle`; set again after a reboot |
| `notifications.canScheduleExact()`, `requestScheduleExact()` | Always `true` | `AlarmManager.canScheduleExactAlarms`; the Alarms & reminders setting (`ACTION_REQUEST_SCHEDULE_EXACT_ALARM`) |
| `notifications.on('notificationclick')` | `UNUserNotificationCenterDelegate`'s response | The notification's `PendingIntent` opens the activity |
| `image`, `icon` | `image` is a `UNNotificationAttachment`; `icon` is ignored | `image` is a `BigPictureStyle` picture; `icon` the large icon |
| `navigator.setAppBadge(n)`, `clearAppBadge()` | The app icon's badge (`setBadgeCount`) | The number of notifications shown afterwards; launchers show a dot or that number |
| `actions` (buttons, a text field) | A `UNNotificationCategory` with `UNNotificationAction`s and `UNTextInputNotificationAction`s | `Notification.Action`s, with `RemoteInput` for a text field |
| `pushManager.subscribe`, `getSubscription`, `permissionState`, a subscription's `unsubscribe` | APNs (`registerForRemoteNotifications`); the endpoint is `https://api.push.apple.com/3/device/<token>`, or `api.sandbox.push.apple.com` in the development environment | With `mobile.android.fcm`, [Firebase Cloud Messaging](#android-fcm-or-unifiedpush) where Google Play services is installed: the endpoint is `https://fcm.googleapis.com/v1/projects/<project>/messages:send#<token>`. Otherwise [UnifiedPush](https://unifiedpush.org): a distributor app such as ntfy gives a Web Push endpoint, and the app's own keys decrypt its messages |
| `notifications.on('push')` | The push, in the foreground; in the background iOS shows it | An FCM message's data field `tern`, or a distributor's message, decrypted in Go; shown when it has a title |

## Showing notifications

`new Notification(title, options)` shows a notification at once, also while the app is in the foreground. Of the options, `body`, `tag`, `data` (anything JSON can hold), `silent`, `actions`, `image` and `icon` are used.

- `requireInteraction` and `renotify`'s effect aren't supported.
- `close()` takes the notification off the screen and out of the notification center.
- `onclick` (or a `click` listener) on the `Notification` object fires only while that object still exists, in the same run of the app. For taps in general, listen to `notificationclick` (below).

### Permission

`Notification.permission` is synchronous, as on the web, and follows the system setting when the app comes back to the front. `requestPermission()` asks the first time and afterwards answers at once. `new Notification` without permission fires `error`, as browsers do, rather than throwing.

The build declares the permission (Android's `POST_NOTIFICATIONS`); `"notifications": false` in `mobile.permissions` leaves it out (see [Permissions](app-config.md#permissions)). iOS asks without a reason text.

### Scheduling

`notifications.schedule({ at, title, body, tag, data })` shows a notification later, even if the app isn't running then. `at` is a `Date` or milliseconds since 1970. It needs the permission already granted (else `NotAllowedError`). A scheduled notification with the tag of a pending one replaces it.

```js
import { notifications } from '@ternkit/tern/device';

await notifications.schedule({ at: new Date(Date.now() + 3600_000), title: 'Stand up', tag: 'standup' });
console.log(await notifications.scheduled()); // [{ tag: 'standup', title: 'Stand up', body: '', at: … }]
await notifications.cancel('standup'); // cancel() without a tag cancels all
```

The web has no API for this, so in a browser `schedule` rejects with `NotSupportedError` and `scheduled()` returns an empty list.

**On time.** iOS shows a scheduled notification on time. Android does when the app may set exact alarms; otherwise it may hold the alarm back, by minutes while the phone is idle (Doze). Whether the app may:

| Android | `"exactAlarms": "schedule"` (the default) | `"use"` | `"none"` |
|---|---|---|---|
| 11 | Exact | Exact | Inexact |
| 12, 13 | Exact, unless the user turned it off in the settings | Exact | Inexact |
| 14 and later | Inexact until the user allows it in the settings (new installs) | Exact | Inexact |

`mobile.android.exactAlarms` in tern.json picks the permission (see [App config](app-config.md#keys)): `"schedule"` declares `SCHEDULE_EXACT_ALARM`, which the user grants under *Alarms & reminders*; `"use"` declares `USE_EXACT_ALARM`, granted at install, which Google Play allows only for alarm clocks, timers and calendars; `"none"` declares neither.

`notifications.canScheduleExact()` says whether scheduled notifications are on time now. `notifications.requestScheduleExact()` opens the *Alarms & reminders* setting for the app and resolves with the answer when the user comes back; the notifications already scheduled become exact then. Ask when the user schedules something that must be on time, and say why first: Android shows the setting without a reason.

```js
if (!(await notifications.canScheduleExact())) {
  if (confirm('Allow reminders on the minute?')) await notifications.requestScheduleExact();
}
```

**After a reboot.** Android forgets alarms when the phone restarts. Tern keeps the scheduled notifications in the app's files and sets their alarms again when the phone has started (`BOOT_COMPLETED`) and after the app is updated; one whose time passed while the phone was off shows then. iOS keeps scheduled notifications itself. Android doesn't start apps the user force-stopped (in the app's settings) until they open it again: their notifications wait until then.

## Images

`image` is a picture in the notification, as Chrome shows it: a URL, a path on the app's server (`/covers/7.jpg`, made absolute as an `<img>`'s `src` is), or a `data:` URL.

```js
new Notification('Trip', { body: 'The photos are in', image: '/photos/42/thumb.jpg', icon: '/avatars/ana.png' });
```

The host downloads the picture before it shows the notification, so the notification comes as long after as the download takes; it waits at most 20 seconds and takes at most 10 MB. If the download fails, the notification shows without the picture. A scheduled notification's picture is downloaded when it is shown: on Android when the alarm goes off, on iOS when it is scheduled.

- **iOS** shows the picture as a thumbnail beside the text, and large when the notification is expanded. `icon` is ignored: iOS always shows the app's icon.
- **Android** shows the picture large when the notification is expanded (`BigPictureStyle`), and small beside the text before. `icon` is the large icon beside the text (a sender's avatar, for example); the small icon in the status bar is always the app's.

Pictures in pushes are the payload's `image` and `icon` (see [The payload](#the-payload)). On iOS the service extension downloads them.

In a browser, `image` and `icon` are the browser's: Chrome shows both, Safari and Firefox only `icon`.

## The badge

`navigator.setAppBadge(count)` and `navigator.clearAppBadge()` are the web's Badging API: the number on the app's icon.

```js
await navigator.setAppBadge(unread); // 0 clears it, as clearAppBadge() does
```

The count is a whole number from 0; a fraction is cut off, and a negative number or `NaN` is a `TypeError`. Both need the notification permission, and reject with `NotAllowedError` without it, as Safari does. A push sets the badge with its payload's `badge`.

- **iOS** shows the number on the icon until the app changes it: it doesn't go down when the user reads notifications. `setAppBadge()` without a number, which browsers show as a dot, is 1, as iOS shows only numbers.
- **Android** has no badge an app sets. Launchers show a dot on the icon while the app has notifications (unless the user turned dots off), and some (Samsung's, for example) show a number, which they take from the notifications. Tern sets the badge's count as the number of the notifications the app shows after `setAppBadge`, and on those a push shows. A notification shown before keeps its number; `clearAppBadge()` takes the number off the next ones but doesn't remove the dot, which goes away with the notifications. Pixel's launcher shows only the dot.

In a browser, `setAppBadge` is the browser's: installed web apps in Chrome, Edge and Safari.

## Actions

`actions` puts buttons on a notification, as `showNotification` does on the web. Each has an `action` (the id the click gets) and a `title`; `Notification.maxActions` is 3, and more are dropped. `type: 'text'` makes a text field ("Reply"), whose text comes with the click as `reply`, as in Chrome; `placeholder` is its hint.

```js
new Notification('New message', {
  body: 'Are you coming tonight?',
  tag: 'chat',
  data: { room: 7 },
  actions: [
    { action: 'done', title: 'Done' },
    { action: 'reply', title: 'Reply', type: 'text', placeholder: 'Message' },
  ],
});

notifications.on('notificationclick', (e) => {
  if (e.action === 'reply') e.waitUntil(sendReply(e.notification.data.room, e.reply));
  else if (e.action === 'done') e.waitUntil(markRead(e.notification.data.room));
});
```

Two fields are Tern's own:

- `foreground: true` opens the app, as a tap on the notification does. Without it, an action runs without bringing the app to the front.
- `destructive: true` shows the button as destructive (red on iOS).

`schedule` takes `actions` too, and so does a push (see [The payload](#the-payload)).

**Actions in the background.** An action without `foreground` reaches the app wherever it is. If the app isn't running, the host starts it without its screens (a background run): the Go side and the components run, the app gets `notificationclick`, and nothing is drawn. Pass the work to `e.waitUntil(promise)`: the host keeps the app awake until the promises settle, for at most 25 seconds, and then lets the system suspend it. In a background run the notification APIs, `fetch`, `localStorage` and the other web APIs work; native modules and secure storage don't (they reject with `NotSupportedError`), and `notificationclick` doesn't navigate. When the user opens the app later, it starts normally. The dev host (`tern native dev`) has no background runs: actions there need the app running.

After an action the notification goes away. A tap on the notification itself still has `action` `''`.

**iOS.** Actions belong to a notification category. Tern names one for each set of actions (`tern.` and a hash of them), registers it before showing the notification, and keeps up to 64. A push with actions needs the Notification Service Extension that registers its category; Tern's build adds one when `mobile.push` is on (see [The service extension](#the-service-extension)). A push can also name a category the app has registered, with `aps.category`.

**Android.** Each action is a `Notification.Action`; a text action has a `RemoteInput`. Android shows at most three actions. The labels show only when the notification is expanded, which Android does for the newest one.

**In a browser** `new Notification` with `actions` throws a `TypeError`, as browsers do: show them from the service worker with `registration.showNotification`, whose `notificationclick` has `action` and `reply`.

## Taps

A tap on a notification brings the app to the front, or starts it, and fires `notificationclick`. The event has `notification` (`title`, `body`, `tag`, `data`), `action` and `url`: the push's `url`, or `data.url` of a notification the app showed or scheduled. (Put the URL in `data.url`: `schedule` has no `url` field of its own.)

In an app with pages, Tern then navigates to `url` with `goto`, unless a listener called `preventDefault()`:

```js
notifications.on('notificationclick', (e) => {
  if (e.notification.tag === 'chat') {
    e.preventDefault(); // handle it here instead of opening e.url
    openChat(e.notification.data.room);
  }
});
```

A tap that started the app waits for the first `notificationclick` listener; up to five such taps are kept.

## Push

### Turning push on

Push needs `mobile.push` in tern.json:

```json
{ "mobile": { "push": true } }
```

`true` is APNs' development environment (the sandbox); `{ "environment": "production" }` is the one for App Store and TestFlight builds.

- **iOS:** the build adds the `aps-environment` entitlement, `remote-notification` to `UIBackgroundModes` and `TernPushEnvironment` to the Info.plist. The App ID needs the Push Notifications capability, and the provisioning profile must include it (see [Release builds and signing](release-builds.md)).
- **Android:** the build adds UnifiedPush's receiver and the `<queries>` entry for distributors. With `mobile.android.fcm` it also builds in Firebase Cloud Messaging: see [Android: FCM or UnifiedPush](#android-fcm-or-unifiedpush).

Without `mobile.push`, local notifications still work and `pushManager.subscribe` rejects with `NotSupportedError`.

### Subscribing

`pushManager.subscribe({ userVisibleOnly: true, applicationServerKey })` asks for the notification permission first if it was never asked, then subscribes. `userVisibleOnly` must be `true`, as in Chrome (anything else rejects with `NotAllowedError`). `applicationServerKey` is the server's VAPID public key, as a base64url string or bytes: browsers and UnifiedPush need it, APNs and FCM ignore it.

The subscription has the Push API's shape: `endpoint`, `expirationTime`, `getKey('p256dh' | 'auth')` and `toJSON()`. Send `toJSON()` (or the subscription itself through `JSON.stringify`) to your server, which stores it and sends with package `push`. `getSubscription()` returns the current one or `null`; `subscription.unsubscribe()` ends it.

When the APNs token, the FCM token or the UnifiedPush endpoint changes, `pushsubscriptionchange` fires with `oldSubscription` and `newSubscription`: send the new one to the server. FCM may change the token while the app isn't running; the host then starts the app without its screens, as for a [background push](#background-pushes), and the event waits for the first listener. `e.waitUntil(promise)` keeps the app awake until the server has the new subscription, for at most 25 seconds.

### The payload

Tern's push payload is the same JSON on every platform:

```json
{
  "title": "New todo", "body": "Buy milk", "tag": "todos", "url": "/todos", "data": { "id": 42 },
  "actions": [{ "action": "done", "title": "Done" }], "image": "https://example.com/milk.jpg",
  "icon": "https://example.com/ada.png", "badge": 3, "background": true
}
```

Package `push` builds it from a `push.Message` and sends it as APNs' `{"aps": {"alert": …}, "tern": {…}}`, as FCM's data field `tern`, or as an encrypted Web Push message (see [Push notifications (server)](../push.md#messages) for the fields). The hosts turn either back into the payload, so `e.data.json()` in a `push` listener is the same object everywhere.

```go
badge := 3
err := sender.Send(ctx, sub, push.Message{
	Title: "New todo", Body: "Buy milk", URL: "/todos", Data: map[string]int{"id": 42},
	Image:   "https://example.com/milk.jpg",
	Actions: []push.Action{{Action: "done", Title: "Done"}, {Action: "reply", Title: "Reply", Type: "text"}},
	Badge:   &badge,
})
```

- A push with a title is shown by the system, in the foreground too; a tap on it is a `notificationclick`. The `push` event's `shown` says whether the system shows it.
- A push without a title (data-only), or with `"background": true`, also reaches an app that isn't running: see [Background pushes](#background-pushes).
- `badge` sets the app icon's badge (`0` clears it), as `setAppBadge` does.

### Background pushes

A data-only push wakes the app: the system starts it without its screens (or wakes it, if it is suspended), Tern runs the app as for an action handled in the background, and the app's `push` listeners get the payload. `e.waitUntil(promise)` keeps the app awake until the promise settles, for at most 25 seconds; then the system may suspend it again.

```js
notifications.on('push', (e) => {
  if (e.shown) return;
  e.waitUntil(syncTodos(e.data.json().data)); // fetch what changed, update localStorage
});
```

A background run has no screens: of the device APIs only notifications, push, `localStorage` and `fetch` work; native modules and secure storage reject with `NotSupportedError`. A listener can show a notification of its own (`new Notification(…)`) with what it fetched.

**iOS** delivers it as a push with `"content-available": 1` and no alert (package `push` sends a `Message` without a title this way, with `apns-push-type: background` and priority 5). iOS treats these as hints, not as commands:

- It throttles them: a few an hour is fine, more are held back and delivered together or dropped. iOS also holds them back in Low Power Mode and when the app is rarely used.
- It doesn't wake an app that the user closed from the app switcher, until the user opens it again.
- The app gets about 30 seconds; Tern ends the run after 25.

For a message the user must see, send a title: a shown push always arrives. With `"background": true` (`push.Message`'s `Background`), a push with a title shows and also wakes the app, with the same limits.

**Android** with UnifiedPush: the distributor's broadcast starts the app's receiver, which runs the app without its screens. A data-only push or one with `background` does that whenever the app isn't running; while it runs, every push reaches the listeners. Android gives the receiver less than a minute (10 seconds for a broadcast the distributor sends with high priority); Tern ends the run within that. Battery optimization doesn't hold back UnifiedPush messages, but the distributor must be running: ntfy keeps a connection open itself.

**Android** with FCM: Google Play services starts the app's messaging service, the same way, for every message: package `push` sends Tern's payload as a data message, so the app shows it itself, in the background too. FCM gives the service about 20 seconds per message; Tern ends the run within that. A message with a title goes with high priority, which FCM delivers at once, also in Doze; a data-only one with normal priority, which Android may hold back until the phone wakes up. An app the user stopped with Force stop in the settings gets no messages until it is opened again; one swiped away from the recent apps does.

### The service extension

With `mobile.push` on, the iOS build adds a Notification Service Extension: a second target in the Xcode project, built into the app as `PlugIns/NotificationService.appex`, with the bundle ID `<app bundle ID>.NotificationService`. iOS runs it for each push with `mutable-content`, before showing it, and gives it about 30 seconds; Tern's extension registers the category for the push's `actions` and downloads its `image`, so a push with either needs `"mutable-content": 1` in `aps`. If the time runs out, iOS shows the push as it came.

Signing works as for the app: on the Simulator and in development builds Xcode signs both. A store build with automatic signing needs a provisioning profile for both bundle IDs; with manual signing, pass the extension's profile with `-extension-profile` (see [Release builds and signing](release-builds.md)). `"push": { "serviceExtension": false }` leaves the extension out; push actions then work only with categories the app registered, and pushes show no pictures.

### Android: FCM or UnifiedPush

Android has two ways to push to an app that isn't running, and Tern supports both:

- **Firebase Cloud Messaging**, Google's service, which every phone with Google Play services has. It needs a Firebase project and its client library, which the build adds when `mobile.android.fcm` is set.
- **[UnifiedPush](https://unifiedpush.org)**, which needs a distributor app on the phone (ntfy or NextPush, for example). The app registers with it by plain broadcasts and gets a Web Push endpoint; the subscription has Web Push keys (`p256dh`, `auth`) that live in the app's files. The server encrypts with them, the distributor carries the message, and Go decrypts it. One set of VAPID keys covers browsers and UnifiedPush. Every Android build has it.

`pushManager.subscribe` picks FCM when the app was built with `mobile.android.fcm` and Google Play services is installed and enabled; otherwise UnifiedPush, if a distributor is installed. Without either it rejects with `NotSupportedError` and says why. A subscription stays with what it was made with: subscribing again after Play services was removed switches to UnifiedPush, and an FCM subscription ends the app's UnifiedPush registration. The dev host (`tern native dev`) has no Firebase, so it always uses UnifiedPush.

#### Turning FCM on

1. In the [Firebase console](https://console.firebase.google.com), add an Android app with the app's application ID (`bundleId`, or `android.applicationId`) to a Firebase project, and download its `google-services.json`.
2. Give it to the build in tern.json, as the file's path or as the four values from it:

   ```json
   { "mobile": { "push": true, "android": { "fcm": "google-services.json" } } }
   ```

   ```json
   { "mobile": { "push": true, "android": { "fcm": {
     "projectId": "shelf-1a2b3", "appId": "1:123456789012:android:0a1b2c3d4e5f6789",
     "apiKey": "AIza…", "senderId": "123456789012" } } } }
   ```

   These values identify the app to Firebase; they aren't secrets, and Firebase ships them in every app that uses it.
3. Give the server the project's service account (`PUSH_FCM_SERVICE_ACCOUNT`, see [Push notifications](../push.md#settings)), so package `push` can send to the FCM endpoints the app subscribes with.

The app's subscription is `{"endpoint": "https://fcm.googleapis.com/v1/projects/<project>/messages:send#<token>", "expirationTime": null, "keys": {}}`; the server stores and sends to it like any other.

#### What the build adds

- **The libraries.** The first build with `mobile.android.fcm` downloads `com.google.firebase:firebase-messaging` 26.0.3 and the libraries it needs at runtime (about 9 MB, 60 files) from Google's Maven repository and Maven Central into Tern's cache, `tern/native/android/firebase-messaging-26.0.3` in the user's cache folder (`~/Library/Caches` on macOS, `~/.cache` on Linux). Every file is pinned by size and SHA-256 in Tern itself; a file that doesn't match isn't used. Later builds use the cache and need no network. Offline, the first build stops and says what it needs; copying the folder from another machine works too.
- **Code.** Tern's messaging service (`TernFcmService`) and the libraries, shrunk with R8 (from the Android SDK's build tools) to what Tern's code, the manifest and the libraries' own rules keep. Names aren't obfuscated, so stack traces stay readable. The APK grows by about 0.7 MB.
- **The manifest.** The libraries' services, receivers, provider and permissions (`WAKE_LOCK`, `com.google.android.c2dm.permission.RECEIVE` among them), merged as Gradle would, plus a `<queries>` entry for Google Play services. FCM's automatic start is off: the app gets an FCM token and contacts Firebase only once it subscribes, and unsubscribing deletes the token and turns it off again.
- **Resources.** The Firebase values as string resources (`google_app_id`, `gcm_defaultSenderId`, `google_api_key`, `project_id`), as the Google services Gradle plugin writes them, and the libraries' resources.

Left out: Firebase's delivery metrics export (the `transport` libraries, which FCM uses only when BigQuery export is turned on in the app) and Kotlin's multiplatform stub libraries, which have no classes. Apps without `mobile.android.fcm` build exactly as before: no download, no Firebase code.

#### Messages

Package `push` sends to an FCM endpoint a data message whose field `tern` is Tern's payload, with no FCM `notification`. FCM then hands every message to the app, in the foreground and in the background, and the host treats it as a UnifiedPush message: it shows those with a title, with their image, actions and badge, and gives every one to the `push` listeners (see [Background pushes](#background-pushes)). A message from another sender that uses FCM's `notification` reaches the app only while it is in the foreground (in the background FCM shows it itself, without Tern), and becomes a payload of its title, body, image and data.

When FCM gives the app a new token, the host stores it and fires `pushsubscriptionchange`, also when the app isn't running.

## In a browser

The same component runs on the web:

- `Notification` is the browser's own.
- `pushManager` is the service worker registration's `pushManager`, so it needs a service worker that the app registered (`navigator.serviceWorker.register`); without one, `subscribe` rejects with `NotSupportedError`.
- `notifications.available` is `false`. `notifications.on` hears what the service worker forwards with `postMessage({ tern: type, … })`, and `schedule` rejects with `NotSupportedError`.

A service worker that shows each push and forwards pushes and taps to the page:

```ts
/// <reference lib="webworker" />
const sw = self as unknown as ServiceWorkerGlobalScope;

sw.addEventListener('push', (event) => {
	const msg = event.data?.json() ?? {};
	event.waitUntil(
		sw.registration.showNotification(msg.title, {
			body: msg.body, tag: msg.tag, data: { ...msg.data, url: msg.url },
			actions: msg.actions, image: msg.image, icon: msg.icon,
		}).then(async () => {
			if (msg.badge !== undefined) await navigator.setAppBadge?.(msg.badge);
			for (const c of await sw.clients.matchAll()) c.postMessage({ tern: 'push', shown: true, data: msg });
		}),
	);
});

sw.addEventListener('notificationclick', (event) => {
	const { title, body, tag, data } = event.notification;
	event.notification.close();
	event.waitUntil(
		sw.clients.matchAll({ type: 'window' }).then((all) => {
			if (!all.length) return sw.clients.openWindow(data?.url ?? '/');
			all[0].postMessage({ tern: 'notificationclick', notification: { title, body, tag, data }, url: data?.url });
			return all[0].focus();
		}),
	);
});
```

## Testing

**iOS Simulator.** `xcrun simctl push <udid> <bundle id> payload.apns` delivers a push without APNs. A payload in Tern's shape:

```json
{ "aps": { "alert": { "title": "New todo", "body": "Buy milk" } }, "tern": { "url": "/todos", "data": { "tab": "todos" } } }
```

In the foreground it fires `push` and shows the banner; in the background iOS shows it, and a tap opens the app and fires `notificationclick`.

`simctl push` doesn't run the service extension, so a pushed `tern.actions` or `tern.image` shows nothing there. To try a push's actions on the Simulator, show a local notification with the same actions first, so that the app registers their category, and name it in `aps.category` (the system log shows it as the notification's `categoryIdentifier`, `tern.` and a hash). To see a banner's actions on the Simulator, drag the banner down. Subscribing on the Simulator registers with Apple's sandbox, which needs the network and a team with the push capability.

`simctl push` refuses a push with no alert and doesn't wake the app for `content-available`, so background pushes can't be tried with it. examples/native-todo's `-silentPush N` launch argument hands the app delegate one N seconds after the start, as iOS does with one from APNs (`xcrun simctl launch --console-pty <udid> <bundle id> -silentPush 5` prints when the listeners are done).

**Android emulator.** Local notifications and taps work as on a phone. UnifiedPush needs a distributor installed in the emulator. FCM needs an emulator image with Google Play (or Google APIs) and a Firebase project; without one, `subscribe` rejects and names the Firebase values to check. Messages can be tried without Firebase: on an emulator image that allows `adb root`, a broadcast to the library's receiver delivers one as Google Play services would, in the foreground, the background, or with the app not running:

```sh
adb root
adb shell am broadcast -a com.google.android.c2dm.intent.RECEIVE \
  -n <application id>/com.google.firebase.iid.FirebaseInstanceIdReceiver \
  --es from <senderId> --es google.message_id test-1 \
  --es tern '{"title":"New todo","body":"Buy milk","badge":2,"data":{"tab":"todos"}}'
```

A new token arrives the same way, with `-a com.google.firebase.messaging.NEW_TOKEN --es token <token>`. Images in notifications must come over HTTPS (or be `data:` URLs): release builds refuse plain HTTP.

Screenshots: `examples/native-todo/screenshots/push-ios-*.png` (`permission`, `local`, `tap`, `foreground`, `background`, `background-tap`, `coldstart`) and `push-android-*.png` (`permission`, `local`, `tap`, `subscribe`, `fcm`).

## Limits

- No `requireInteraction`. On iOS the icon is always the app's; on Android the small icon is.
- On Android a scheduled notification is on time only with exact alarms, which Android 14 and later ask the user for; without them it may come minutes late.
- On Android the badge is the launcher's: a dot while there are notifications, a number only where the launcher shows the notifications' number.
- Pictures are downloaded before the notification shows: at most 20 seconds (in a push on iOS, the extension's 30) and 10 MB.
- At most three actions; action icons aren't shown. Background runs have no native modules or secure storage, and last at most 25 seconds.
- iOS throttles background pushes and doesn't deliver them to an app the user closed from the app switcher (see [Background pushes](#background-pushes)).
- Android push needs Google Play services and a Firebase project (FCM, with `mobile.android.fcm`) or a UnifiedPush distributor on the phone. FCM isn't in the dev host.
- FCM's data-only messages go with normal priority, which Android may delay in Doze; Android doesn't deliver FCM messages to an app the user force-stopped.
