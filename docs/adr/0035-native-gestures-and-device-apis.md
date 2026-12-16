# 0035. Tern Native: gestures and device APIs, web standards first

- Status: Proposed
- Date: 2026-12-16

## Context

Tern Native ([ADR 0034](0034-tern-native.md)) runs an ordinary Svelte app as native iOS and Android views. Apps now need what phones do beyond taps and forms: swipe actions on list rows, pull to refresh, long-press menus, drags, haptics, and later the device itself (location, camera, clipboard, sharing, notifications, passkeys, secure storage) and code of their own in Swift or Java.

React Native and Expo answer this with a module per capability (`expo-haptics`, `expo-location`, `expo-clipboard`, `react-native-gesture-handler`, …). Each has its own API, and code written against them doesn't run in a browser without a web implementation of that module. Tern's premise is the opposite: a Tern app is a web app, and the same components run in a browser and as an app.

The web already has standards for much of this: `navigator.vibrate`, `navigator.geolocation`, `navigator.clipboard`, `navigator.share`, `<input type="file" capture>`, `localStorage`, the Notifications and Push APIs, WebAuthn (passkeys), the `contextmenu` event and Pointer Events. Some things have none: haptic feedback styles, swipe actions, pull to refresh, secure storage.

## Decision

**Web standards first.** Where a web standard exists, the native host implements it, and apps use the standard API. The same code then runs in a browser and in the app.

**`@ternkit/tern/device` for the rest.** What has no web equivalent goes into one module, `@ternkit/tern/device`, and every export has a web fallback: a no-op, the closest web behavior, or an answer that says it isn't available. A native build resolves the module to its native version, as it does for the router and forms. It is small on purpose: an API moves out of it when the web gets a standard for it.

**Markup and DOM events for gestures.** Gestures are attributes and events on ordinary elements, not components or actions that only work natively, so they degrade to markup and events a browser understands:

- **Swipe actions**: an element with `data-native-swipe` (or `="leading"`) holds the row's actions as links and buttons. Natively it isn't drawn and its buttons become the swipe actions; in a browser it is ordinary markup (a delete button, or hidden). A tap on an action is a click on its element, so Svelte handlers and form submissions work unchanged.
- **Context menus**: `data-native-contextmenu` does the same for a long-press menu, and a long press fires the standard `contextmenu` event, which a browser fires on right click or long press.
- **Pull to refresh**: an `onrefresh` event on a scroll container or the page. The handler returns a promise (or passes one to `event.waitUntil`, as service workers do) and the spinner stops when it settles. Browsers never fire it.
- **Drags**: Pointer Events (`pointerdown`, `pointermove`, `pointerup`, `pointercancel`) from the platform's pan recognizer, and a `pan` action in `@ternkit/tern/device` that turns them into translation and velocity on both.

We considered Svelte components (`<SwipeRow>`, `<Refreshable>`) and actions (`use:swipe`). Components would need a web implementation of each gesture to degrade well, and would tie the layout to them; actions can't be serialized to the host before the element renders. Attributes are what `data-native-bar` already uses for the navigation bar, Go reads them when it lays out the views, and the host gets them with the view.

**The platforms' own recognizers and look.** iOS uses `UIPanGestureRecognizer`, `UIContextMenuInteraction` with `UIMenu`, `UIRefreshControl` and UIKit's feedback generators. Android uses its floating context menu and `View.performHapticFeedback`; it has swipe actions and pull to refresh only in AndroidX, which the host does without, so the host draws them in Material's manner. The platforms' own haptics at gesture thresholds come with them.

**Native modules: logic in Go, glue in Swift and Java.** When an app needs something neither the web nor `@ternkit/tern/device` covers, a native module puts its logic in Go once, callable from the app like the host function `fetch` uses, with thin Swift and Java glue per platform for the system API. A module declares the permissions it needs.

### The planned surface

| Capability | API | Native | Milestone |
|---|---|---|---|
| Swipe actions, context menus, pull to refresh, drags | `data-native-swipe`, `data-native-contextmenu`, `contextmenu`, `onrefresh`, Pointer Events, `pan` | Platform recognizers | 1 (this ADR) |
| Haptics | `haptics.impact`, `selection`, `notification` in `@ternkit/tern/device`; no-op on the web | UIKit feedback generators, `performHapticFeedback` | 1 |
| Vibration | `navigator.vibrate` | Core Haptics, `Vibrator` | 1 |
| Location | `navigator.geolocation` | Core Location, `LocationManager` | 2 |
| Clipboard | `navigator.clipboard` | `UIPasteboard`, `ClipboardManager` | 2 |
| Sharing | `navigator.share` | `UIActivityViewController`, the share sheet | 2 |
| Photos and files | `<input type="file" accept capture>` | `PHPickerViewController`, the camera, the system file pickers | 2 |
| Storage | `localStorage`, `sessionStorage` | Files in the app's container | 2 |
| Secure storage | `secureStorage` in `@ternkit/tern/device`; on the web an error, or a server-side store | Keychain, Keystore | 3 |
| Permissions | tern.json `mobile.permissions`, with the reason text the stores require | `Info.plist` usage strings, manifest permissions; requested at first use, as browsers do | 3 |
| Native modules | Go packages with Swift and Java glue, registered in tern.json | gomobile | 3 |
| Notifications and push | The Notifications API and the Push API (`PushManager`) | `UNUserNotificationCenter` with APNs, Firebase Cloud Messaging | 4 |
| Passkeys | WebAuthn (`navigator.credentials`), as Tern's accounts already use it | `ASAuthorizationController`, Credential Manager | 4 |
| Release signing | `tern native build` for the App Store and Play | Distribution certificates, Play app signing | 5 |

## Alternatives considered

**Expo-style modules everywhere.** A module per capability with an API designed for phones, as `expo-*` does. It is easy to add one at a time and it can expose everything a platform has. But every app then has two code paths, or no web version, and the modules need a web implementation each to keep Tern's premise. Where a web standard exists, it already is that API, it is documented, and developers know it. We keep modules for what has no standard.

**Gesture components.** See above: they need web implementations to degrade, and attributes fit how Go and the host already work.

**AndroidX on Android.** `SwipeRefreshLayout` and `RecyclerView`'s `ItemTouchHelper` would give Android's stock pull to refresh and swipes. The host builds with the SDK's tools without Gradle or AndroidX, which keeps builds fast and dependencies few; drawing the two gestures is a few hundred lines.

## Consequences

- An app's gestures and haptics are markup, events and one small module. The web version of an app keeps working, unchanged: native-todo shows its delete button in a browser, and Shelf's swipe actions are hidden forms that post to the same actions as its link pages.
- The host implements web APIs on its side, so their behavior has to match the standard closely enough, including permission prompts and errors. That is more work per API than a module with its own semantics.
- Some platform features won't fit a standard and will wait for `@ternkit/tern/device` or a native module.
- **Over-the-air updates don't map directly.** Expo's EAS Update replaces an app's JavaScript bundle. Tern's release builds compile the bundle to Go and have no JavaScript engine, so there is no bundle to replace; an update is a new build through the stores. Server-rendered data and actions still change without one, since they come from the app's server. A later option is to ship a QuickJS engine (as the dev host does) for apps that want updates, at its speed cost.
- **Cloud builds are out of scope for Tern itself.** `tern native build` runs on the developer's machine or their CI; a hosted build service, like EAS Build, would be a separate product.

## Milestone 2: web-standard device APIs

Implemented in December 2026: geolocation, the clipboard, sharing, file inputs (photos, the camera, files), `localStorage` and `sessionStorage`, and the cheap ones: `navigator.onLine` with the `online` and `offline` events, `navigator.language(s)` and `matchMedia` with `prefers-reduced-motion`. All are the web's APIs; nothing new went into `@ternkit/tern/device`. See [Device APIs](../native.md#device-apis).

- **Protocol.** Asynchronous APIs are a renderer operation (`[21, id, api, args]`) that Go turns into a `device` patch; the host answers once (or, for a watch, until stopped) through `Bridge.Answer(id, json)`, which Go delivers at the next tick. Synchronous ones (storage, file reads, `navigator`, `matchMedia`) are calls of the host function, answered by Go. The host drops answers to an app a reload replaced.
- **Files stay on disk.** The host copies a picked file into the app's cache and Go hands JavaScript a description; the bytes are read only on request, and uploads stream from the file. Only paths the host answered with can be read. `URL.createObjectURL` of a picked file is a `file://` URL that the hosts decode at screen size.
- **Permissions, minimal.** tern.json `mobile.permissions` has `location` and `camera`, each a reason string (iOS's usage description) or `false` to leave it out; defaults are plain sentences, so a new app builds and prompts without configuration. The photo pickers need no permission on either platform, and Android's camera app needs none, so no `CAMERA` or photo-library permission is declared. Android always gets `ACCESS_NETWORK_STATE` (install-time) for `navigator.onLine`. The general design (all permissions, native modules declaring theirs) stays milestone 3.
- **Android without Play services.** `LocationManager` asks every enabled provider (GPS, fused, network) and takes the first fix, rather than Google's fused location client. The camera writes into a MediaStore entry the app creates and deletes after copying it, which needs no `FileProvider` (AndroidX). Dismissing the share sheet is detected by the chooser's callback not firing within 300 ms of the result.
- **Not yet.** Sharing files (`navigator.share({ files })`), `capture` for audio, the `storage` event (one window, so never), `navigator.permissions.query`, and the Clipboard API's `read`/`write` of non-text items.
