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
| Notifications and push | The Notifications API; `pushManager` (shaped like the Push API's `PushManager`) and `notifications` in `@ternkit/tern/device`; package `push` on the server | `UNUserNotificationCenter` with APNs; `NotificationManager` with UnifiedPush (see milestone 4) | 4 |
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

## Milestone 3: app config, permissions and native modules

Implemented in December 2026: the app config in tern.json's `mobile` section, generated icons and launch screens, permissions that modules extend, and native modules, with secure storage as the first. See [App config](../native.md#app-config) and [Native modules](../native.md#native-modules).

### App config

tern.json's `mobile` section is the whole native configuration, as Expo's `app.json` is: name, bundle id (and Android's `applicationId`), version and build (and `versionCode`), icon, launch screen, orientation, permissions, modules, and an escape hatch (`ios.info` for Info.plist values, `android.manifest` and `android.application` for XML). The keys of the previous milestones keep their meaning.

- **Generated, not edited.** There are still no native project files in an app. The build writes the Info.plist, an asset catalog, the manifest and `res/` from the config each time; an app that needs more uses the escape hatch, not a checked-in project.
- **Icons in Go.** One square image of at least 1024 pixels is scaled with `golang.org/x/image/draw` (Catmull-Rom) to the iOS set and Android's densities, legacy and adaptive. No ImageMagick, `sips` or Android Studio asset tool, so the build stays a Go program plus the platform SDKs. An opaque icon without a background color gets its corner color as Android's adaptive background, so iOS-style icons look right in any launcher mask without a second image.
- **Launch screens without storyboards.** iOS gets `UILaunchScreen` (a color set and an image set); Android gets a launch theme (a layer list before Android 12, the splash screen attributes from 12 on). Neither needs a storyboard, AndroidX or a splash library.
- **Checked early.** The config is validated before anything is built, with errors that name the key (`mobile.version`, `mobile.icon`, `mobile.permissions.<name>`), including JSON type errors and malformed escape-hatch XML. A mistake costs a second, not a failed xcodebuild.

### Native modules

A module is a Go package that exports a `module.Module`. Its logic is Go, registered with `Setup.Func` (any JSON-able parameters and results, errors with a name) and `Setup.Event`; it calls its platform glue with `Ctx.Native`, and the glue answers and emits events back. The glue is a Swift subclass of `TernModule` and a Java subclass of `land.tern.host.TernModule`, in the package's `ios/` and `android/` folders. tern.json's `mobile.modules` lists the packages.

- **The manifest is Go code.** `var Module = &module.Module{Name, Permissions, IOS, Android, Setup}`: the JavaScript name, the permissions with their default reasons, Info.plist and manifest entries, the glue classes, and the functions and events. This is how Tern declares server plugins (`kit.Plugin` with a `Setup`), so a module reads like one. It is type-checked, goes through `go get` and `go.mod` like any dependency, and tests use the same value the app does. A separate manifest file (JSON or YAML next to the package) would duplicate the function list, drift from the code, and need its own loader and schema. The cost: the build has to run Go to read it. It generates a small program that imports each module and prints its description (`go run`), which also gives the TypeScript types by reflection and catches setup mistakes (a parameter that can't be JSON, a name used twice) at build time.
- **Platform files by convention.** The glue lives in `ios/` and `android/` next to the Go code, and the build adds those folders to the Xcode project and the javac sources. Naming the class in the manifest is enough for the host to find it: the build writes `TernModules` into the Info.plist and `land.tern.module.<name>` meta-data into the manifest, and the hosts make the class by name on first use. No registration code in the app, no annotation processing.
- **One protocol for everything.** A call from JavaScript is a host-function call (`module`), run on a goroutine and settled at a tick, like `fetch`. A glue call from Go is a `device` patch with a negative id, answered through `Bridge.Answer`, the same path the device APIs of milestone 2 take. Glue events come in through `Bridge.Emit`. Listening is counted in Go: the glue hears the first listener of an event and the last, so it watches the platform only while someone listens. Both engines (the compiled bundle and QuickJS) share it, because it lives below them in package `mobile`.
- **Typed from Go.** `.tern/native/modules.d.ts` augments `NativeModules` in `@ternkit/tern/device` with each module's functions and events, from the Go signatures; `nativeModule('battery')` is then fully typed. In a browser the same object exists, with `available` false and calls rejecting with `NotSupportedError`.
- **Secure storage dogfoods it.** `secureStorage` in `@ternkit/tern/device` is a module (`mobile/modules/securestorage`) that every app includes: Go checks keys, values and sizes and emits change events; the glue only touches the Keychain or the Keystore. The simulator build is now signed ad hoc, because the Keychain refuses unsigned apps.

### Alternatives considered

- **Expo Modules API style: modules in Swift and Kotlin with a DSL.** Expo's modules declare their functions in each platform's language (`Function("get") { ... }`), and the JavaScript side calls them through JSI. That puts the module's logic twice, once per platform, and leaves Go out, while Tern's point is one implementation in Go next to the app's server code. It would also need a JavaScript engine bridge in release builds, which have none. We kept the idea of a declarative definition with typed functions and events, and of config plugins being part of the module (permissions, plist and manifest entries), but put the definition in Go.
- **Pure Swift and Kotlin (or Java) modules called straight from JavaScript.** The host could expose platform methods to the renderer without Go. Simpler for thin wrappers, but each module would be two implementations with their own validation and their own bugs, untestable without a device; and the hosts would grow a second call path besides patches. Thin wrappers are still possible: a Go function can pass its arguments to the glue as they are.
- **gomobile-exported Go APIs that the glue calls directly.** Each module would add exported functions to the gomobile package. gomobile's type restrictions (no slices of structs, no maps) and one global package make that awkward; JSON over the existing bridge is enough for the sizes modules exchange.
- **A manifest file.** Discussed above: it would be easier to read without Go, but Go is already required, and the code is the source of truth either way.

### Consequences

- Adding a module means `go get` and a line in tern.json; the next build compiles its glue in. `tern native dev` builds its dev host again at its next start when a module's Go or glue changed, so editing a module is slower than editing a component (a restart and seconds, not milliseconds).
- A module's glue runs in the app's process with the app's permissions; listing a module is trusting it, like any dependency.
- Not yet: modules with native views (a map, a camera preview) as elements, modules that need CocoaPods, Swift packages or Maven dependencies, and Android's runtime permission requests from glue beyond what the host's device APIs do. Each module asks for runtime permissions itself.

## Milestone 4: notifications and push

Implemented in December 2026: local notifications through the web's Notification API, scheduled notifications, push on iOS (APNs) and Android (UnifiedPush), and package `push`, which sends to browsers and both apps with one API. See [Notifications and push](../native.md#notifications-and-push) and [Push notifications](../push.md).

### Decisions

- **Local notifications are the web's `Notification`.** `Notification.requestPermission()`, `Notification.permission` (synchronous, from a value the host keeps current), `new Notification(title, { body, tag, data, silent })` with its `show`, `click`, `close` and `error` events, and `close()`. iOS shows them in the foreground too, as a browser does for a page's own notifications. `tag` replaces a shown notification with the same tag on both platforms, as the spec has it. The build declares a `notifications` permission (Android 13's `POST_NOTIFICATIONS`), which `mobile.permissions` can turn off.
- **Scheduled notifications are in `@ternkit/tern/device`.** The web has no API for them (the Notification Triggers proposal was dropped), so `notifications.schedule({ at, title, body, tag, data, url })`, `scheduled()` and `cancel(tag)` are Tern's. In a browser `schedule` rejects with `NotSupportedError` and `scheduled` is empty. iOS uses a calendar trigger; Android an exact-enough alarm (`setAndAllowWhileIdle`), which needs no permission but may be late in Doze and is lost at a reboot.
- **Push is shaped like the Push API, but is not a service worker.** Natively there is no `navigator.serviceWorker` and no worker that runs without the app. Pretending there is one would mean a JavaScript runtime that the system wakes in the background, which release builds don't have (the bundle is Go) and which iOS wouldn't give it reliable time for. Instead:
  - `pushManager` in `@ternkit/tern/device` has the Push API's `subscribe({ userVisibleOnly, applicationServerKey })`, `getSubscription()` and `permissionState()`; a subscription has `endpoint`, `expirationTime`, `options`, `getKey()`, `toJSON()` and `unsubscribe()`. In a browser it is the service worker registration's own `pushManager`.
  - The endpoint says where the server sends. On iOS it is APNs' device URL, `https://api.push.apple.com/3/device/<token>` (or `api.sandbox.push.apple.com` for the development environment): the token is the path, and the URL is the request APNs takes. It has no keys, since APNs payloads aren't end-to-end encrypted. On Android it is the UnifiedPush distributor's Web Push endpoint, with real `p256dh` and `auth` keys.
  - The events a service worker would get arrive in the app: `notifications.on('push')` while it runs and `notifications.on('notificationclick')` for taps, including the tap that started the app (kept until the first listener). In a browser `notifications.on` hears what the app's service worker forwards with `postMessage({ tern: type, … })`.
  - The system shows a push with a title, on both platforms, in the foreground too. `userVisibleOnly` must be true, as Chrome requires: a data-only push reaches only a running app, and nothing runs in the background on its behalf.
  - A tap navigates to the payload's `url` in an app with pages (`goto`), unless a listener calls `preventDefault()`. That is what a typical service worker's `notificationclick` does with `clients.openWindow`.
- **One payload.** `{ title, body, tag, url, data }` is Tern's notification payload everywhere. Web Push carries it encrypted, as the JSON a service worker reads with `event.data.json()`; APNs carries it as `aps.alert` plus a `tern` object, which the iOS host turns back into the same JSON. Local notifications store the same fields, so a tap on any notification gives the same event.
- **Android: UnifiedPush, not FCM.** FCM's client is the Firebase SDK in Google Play services, delivered through Gradle and AndroidX; Tern's Android host builds with the SDK's tools alone. Using FCM without its SDK isn't possible: the registration goes through Play services' private intents, and Google supports only the SDK. UnifiedPush is a small open protocol of broadcasts between the app and a distributor app (ntfy, NextPush, or self-hosted ones); its endpoints are Web Push endpoints and its messages Web Push messages. The host implements the connector side in two Java classes, keeps the subscription's Web Push keys in the app's files (0600), and Go decrypts each message (RFC 8291) with package `push/webpush`. The server sends to Android exactly as to a browser, with the same VAPID keys. The cost is honest: a user needs a distributor installed, and without one `subscribe` rejects with `NotSupportedError` naming the reason. An app that needs FCM writes a native module that registers with Firebase and hands the server an FCM endpoint; package `push` sends FCM HTTP v1 for it.
- **The server half is package `push`.** `push.Sender.Send(ctx, subscription, message)` picks the protocol from the endpoint: APNs over HTTP/2 with token authentication (an ES256 JWT from the `.p8` key, signed with the standard library and renewed every 50 minutes), FCM HTTP v1 (a service-account JWT exchanged for an OAuth token), or Web Push (VAPID and `aes128gcm`). Keys are `settings.Secret`s from the environment (`PUSH_APNS_KEY`, `PUSH_VAPID_PRIVATE_KEY`, …), never code. Web Push endpoints come from clients, so they go through `safehttp` (public addresses, port 443, no redirects); APNs and FCM requests go only to Apple's and Google's hosts. A gone subscription is `push.ErrGone`; `push.Job` sends through a jobs queue with retries. Its tests run against local HTTP/2 servers.
- **Configuration.** `mobile.push: true` (development) or `{ "environment": "production" }` turns push on: the `aps-environment` entitlement, `remote-notification` in `UIBackgroundModes` and `TernPushEnvironment` on iOS, the UnifiedPush receiver and distributor query on Android. Without it, notifications work and `subscribe` rejects with `NotSupportedError`.

### Deviations from the standards

- No service worker, no `navigator.serviceWorker`, no `ServiceWorkerRegistration.showNotification`; `pushManager` and `notifications` come from `@ternkit/tern/device` rather than a registration.
- An iOS subscription's `getKey('p256dh')` and `getKey('auth')` are null and `toJSON().keys` is empty: APNs has no message encryption. The server must not send such a subscription through Web Push; package `push` recognizes the endpoint.
- `applicationServerKey` is ignored on iOS (APNs authenticates the server with its own key) and passed to the distributor as the VAPID key on Android.
- `icon`, `image`, `actions` and `requireInteraction` are ignored: both platforms show the app's icon.
- Android has no "not asked yet" state of its own: `Notification.permission` is `default` until the app asked, and `denied` after a refusal, although Android asks a second time before it stops asking. iOS reports its own state.
- `onclick` on a `Notification` object works only in the run of the app that made it; across launches, `notificationclick` is the only way, as with a service worker.

### Alternatives considered

- **A JavaScript service worker natively.** Would need a JavaScript engine in release builds and background execution that iOS grants only for seconds and not reliably; and it would be a second runtime with its own lifecycle. Rejected; the app receives the events instead.
- **`navigator.serviceWorker.ready` returning a fake registration.** Code checking for a service worker would think it has one and then find `install`, `fetch` and caching missing. A separate, honestly named object is clearer, and the web fallback still uses the real registration.
- **FCM on Android.** Not possible without Play services' SDK, Gradle and AndroidX. A Firebase module is possible later, outside the host.
- **Android push left out, local notifications only.** Considered; UnifiedPush gives real push with no Google dependency and costs two small classes plus Web Push decryption that package `push/webpush` already has for its tests.
- **Push in a native module.** Push touches the app delegate, entitlements, the manifest and the permission prompt, and every app with a server wants it; it belongs in the host, like the device APIs.

### Consequences

- An app sends notifications with the same code in a browser and natively; a server sends to all three platforms through one `Send`.
- On iOS, push needs the App ID's Push Notifications capability and `mobile.push`; development and production environments are separate (an endpoint names its host, so the server needs no setting for it).
- On Android, push depends on the user having a UnifiedPush distributor. Many don't. Apps for which that is unacceptable need the Firebase route, as a module.
- Verified: on the iOS Simulator, the permission prompt, local and scheduled notifications, `simctl push` in the foreground (`push` event and banner), in the background and at a cold start, and taps that open the right screen; on the Android emulator, the permission prompt, local and scheduled notifications, taps, and `subscribe` without a distributor. Not verified on a device: a real APNs registration and delivery (that needs Apple's servers and a team), and a UnifiedPush distributor delivering to Android; the Go side of both (APNs requests, Web Push encryption and the host's decryption) is covered by tests.
- Not yet: notification actions and categories, images, badges from JavaScript, rich notifications (iOS notification service extensions, which would also allow encrypted APNs payloads), Live Activities, and scheduled notifications that survive an Android reboot.

## Milestone 5: release builds and store signing

Implemented in December 2026: store builds for both platforms, the store checklist, the privacy manifest and uploads, all run locally. Tern's answer to `eas build` and `eas submit`, without a build service. See [Releasing to the stores](../native.md#releasing-to-the-stores).

### Decisions

- **One flag, two platforms.** `tern native build -release` is the store build: for iOS an `.xcarchive` (`xcodebuild archive`, Release, for devices, bitcode off, dSYMs kept) and an `.ipa` exported from it with a generated `ExportOptions.plist` (`-method app-store-connect`, `ad-hoc`, `development` or `enterprise`, written as Xcode 15.3's names); for Android, with `-android`, an App Bundle and an APK signed with the upload key. Plain `tern native build` stays the quick build for the Simulator, a device or the emulator. Version and build come from tern.json; `-build-number` overrides the build for CI.
- **Signing with what the developer holds, checked first.** Automatic signing takes a team; manual signing an identity and a profile (UUID, name or file). Before anything is compiled, Tern reads the keychain (`security find-identity`, and each certificate's team from its subject) and the profiles on the Mac, and fails with what is missing and a list of what is there: the right certificate kind for the method, a profile of the right kind for the bundle identifier that includes the certificate, isn't expired and has the push entitlement when the app needs it. `xcodebuild` never talks to Apple's developer services unless `-allow-provisioning-updates` says so; Tern creates no certificates, profiles or App IDs.
- **Release binaries have no dev code.** QuickJS and the dev client are in `mobile/dev`, which only the dev host's generated package imports. The build checks the archived executable and the Android library for the packages' names and fails if they are there.
- **The App Bundle without bundletool.** An `.aab` is a zip of protobuf-format resources in a fixed layout. aapt2, already used for APKs, writes the manifest and resources in that format (`link --proto-format`); Tern moves them into `base/`, adds the dex and the library, and writes the two small protobuf files the format needs (`BundleConfig.pb` with the bundletool version, `native.pb` with the library's ABI) with a few lines of wire encoding. `jarsigner` signs it. bundletool is a Java tool of its own, not in the SDK, and would be a download; Play runs it on its side anyway. Checked: `aapt2 dump` reads the bundle's base module, and the base module converted to an APK with `aapt2 convert` installs and runs.
- **The upload key stays out of tern.json and command lines.** Keystore, alias and passwords come from the environment or the app's `.env`, read into `settings.Secret`s; the passwords reach `keytool`, `apksigner` and `jarsigner` as environment variables (`env:` and `:env` options), so they show in no process list, log or error. `tern native keystore` makes an upload key (PKCS12, RSA 4096, 30 years) and says to back it up.
- **16 KB pages.** Google Play requires apps for Android 15 and newer to load on 16 KB-page devices. The NDK's linker aligned Go's library to 4 KB; `gomobile bind` now links with `-z max-page-size=16384`, for every Android build, and store builds check the library's segments.
- **A privacy manifest for every iOS build.** Tern declares the required-reason APIs its host and Go's runtime use (UserDefaults, file timestamps, `mach_absolute_time`, as `nm` shows in a release binary), modules declare theirs (`module.IOS.PrivacyAPIs`) and apps theirs and their collected data (`mobile.ios.privacy`).
- **Store checks before the stores.** `tern native doctor` (and every store build) checks what App Review and Play reject or flag: icons, usage descriptions against the APIs the source uses, debug flags, App Transport Security, push in the wrong APNs environment, required-reason APIs in the app's Swift that the manifest lacks, build numbers that didn't go up since the last store build, and signing. Errors stop a store build; warnings and notes are printed.
- **Uploads with each store's supported route.** iOS: `xcrun altool --upload-package` with an App Store Connect API key, after a lookup of the app in App Store Connect's API with an ES256 token Tern signs itself. Android: the Android Publisher API's edits (insert, `bundles.upload`, the track's release, commit) with a service account's RS256 JWT signed with the standard library, no Google client library. Credentials come from the environment or `.env` only. `-dry-run` checks the file and the credentials and sends nothing.

### Alternatives considered

- **bundletool for the AAB.** The reference tool, but a separate download Tern's builds otherwise don't need. The bundle format is small and stable; the check that matters, that Play's bundletool accepts the bundle, can only be done by an upload, which this milestone doesn't do.
- **Gradle's signing and bundle tasks.** Would bring back the download and the project tree that the Android build avoids.
- **Transporter's command line (`iTMSTransporter`) or App Store Connect's build upload API.** altool with an API key is what Xcode ships and documents for uploads; the newer upload API is an option once it is worth the extra code.
- **Passwords as flags.** Convenient, but visible in `ps` and shell history. Rejected.
- **Managing certificates and profiles (as EAS and fastlane match do).** That means storing developers' signing keys, or creating them in their accounts. Out of scope; Tern checks and explains instead.

### Consequences

- A store build needs nothing beyond Xcode and XcodeGen on a Mac, or the Android SDK and a JDK, plus the developer's own certificates and keys.
- Verified on this Mac (December 2026): `examples/native-todo` archives unsigned (`-unsigned`) with its privacy manifest and dSYMs; it archives and exports a development-signed `.ipa` with automatic signing and no provisioning updates (with push turned off, since no profile on the Mac has the push entitlement for its bundle identifier); the release binary has no QuickJS. The Android store build makes a 10.3 MB AAB and a 10.8 MB APK signed with a test upload key; `apksigner verify` and `jarsigner -verify` accept them, the APK runs in the emulator, and the bundle's base module, converted with `aapt2 convert`, installs and runs too.
- Not verified: an App Store export (the Mac has no Apple Distribution certificate), an upload to either store and Play's processing of the bundle (no uploads in this milestone; the clients are tested against fake servers), and Apple's ITMS checks of the privacy manifest.
- Not yet: Android minification (R8), more ABIs than arm64, metadata and screenshots, submitting for review, promoting between tracks, and keeping certificates and keys in a shared store.
