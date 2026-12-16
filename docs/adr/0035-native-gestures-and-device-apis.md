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
