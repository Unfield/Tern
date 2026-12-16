# Tern Native (experimental)

Tern Native runs an ordinary Svelte 5 app, made of HTML elements and a subset of CSS, as a native iOS or Android app. There is no web view, and a release build has no JavaScript engine. The Svelte code is compiled to Go, Go lays out the elements with CSS, and a small host shows the result as native views: UIKit views from a Swift host on iOS, Android views from a Java host on Android (see [Android](#android)).

In development, `tern native dev` runs the same code in a JavaScript engine (QuickJS, in Go) inside a dev host app, so a change shows in about 80 ms without a native build.

A Tern app with pages runs natively too: its route tree becomes a stack of native screens in a `UINavigationController`, and each page gets its `data` from the same Tern server the web uses, through the same endpoints, and posts its forms to the same actions. `examples/shelf`, the tutorial app, runs on iOS and Android unchanged.

Everything here is experimental. Nothing in `kit` depends on it, and its APIs change without notice. [ADR 0034](adr/0034-tern-native.md) records the decision. `examples/native-todo` is the reference app for one component; `examples/shelf` for an app with pages.

## How it works

```
Svelte component
  └─ @ternkit/tern/native (custom renderer, bind: rewrite)    JS bundle
       └─ Tern's JS→Go compiler                                 Go package
            └─ package mobile: element tree → CSS layout → views → patches
                 └─ mobile/ios/TernNative (Swift): UIKit views
```

1. **Svelte.** The component is compiled for a custom renderer (`@ternkit/tern/native`). The renderer records each change it makes as an operation, for example "create element", "insert", "set attribute" or "set text".
2. **Go.** `buildNative` bundles the app with esbuild. Tern's JS→Go compiler turns the bundle into a Go package. Svelte's runtime, reactivity and the app's code run as Go code.
3. **Layout.** Package `mobile` applies the operations to an element tree and lays the tree out with `internal/layout`, which is the CSS layouter that `pdf` also uses. It then compares the result with what the host already shows and sends only the differences, as patches.
4. **Host.** The Swift host in `mobile/ios/TernNative` applies the patches to a tree of UIKit views. It sends taps, text input, checkbox changes, the return key and scroll offsets back to Go.

Go runs on the main thread, inside each call from Swift. A tap that changes one row takes well under a millisecond in Go (see Numbers).

## Layout of the code

| Where | What |
|---|---|
| `packages/tern/src/native/` | `@ternkit/tern/native`: the renderer, `createNativeApp(App)`, the native router (`router.svelte.ts`) and forms (`forms.ts`), `fetch` and friends (`web.ts`) and timers (`timers.ts`). `@ternkit/tern/native/build`: `buildNative()`, the `bind:` rewrite and the compatibility rewrites (`compat.ts`). |
| `internal/layout/` | The CSS layouter: cascade, box tree, block, inline, flex and table layout. Used by `pdf` (pages) and by `mobile` (live layout, see below). |
| `mobile/` | The Go side: `App` (operations, screens, events, layout, view diff), `Bridge`, which is the small API an app exposes to gomobile, the host function behind `fetch` and timers (`runtime.go`), the device APIs' requests, storage and uploads (`device.go`), native modules' calls and events (`modules.go`), notifications' events and Android's Web Push keys (`notify.go`) and the cookie jar (`cookies.go`). |
| `mobile/module/` | The native module API: `Module`, `Setup`, `Ctx` and the registry (see [Native modules](#native-modules)). Standard library only. |
| `mobile/modules/` | Tern's own native modules: `securestorage` (Go, `ios/` Swift, `android/` Java). |
| `mobile/ios/TernNative/` | The Swift host: `TernHostController` (the navigation stack), `TernScreen` (one screen's views), the view classes and the image loader (`TernViews.swift`), and `SystemFonts`, the device APIs (`TernDevice.swift`), notifications and push (`TernNotifications.swift`) and native modules' base class and registry (`TernModules.swift`). An app's Xcode project compiles these files. |
| `mobile/android/TernNative/` | The Java host for Android (package `land.tern.host`): `TernActivity`, `TernHost` (the stacks, bars and tabs), `TernScreen` (one screen's views), the view classes (`TernViews.java`, `AbsLayout`, `Frames`), the patch parser, `SystemFonts`, the image loader, the device APIs (`TernDevice.java`), notifications (`TernNotifications.java`, `TernNotificationReceiver`, `TernPushReceiver` for UnifiedPush), native modules' base class and registry (`TernModule.java`, `TernModules.java`) and the Material icons for SF Symbol names. Every APK compiles these files. See [Android](#android). |
| `mobile/dev/` | Development: the QuickJS engine, the dev protocol's client and the dev host's Go side. |
| `mobile/ios/TernApp/` | The app entry every app shares: a window with a `TernHostController`. |
| `internal/nativeapp/` | `tern native dev`, `build`, `doctor`, `submit`, `keystore` and `bundle`: the dev server, Vite, the app config's checks, project generation (Info.plist, asset catalog, manifest, resources, icons in `assets.go`, the privacy manifest in `privacy.go`), native modules (`modules.go`), gomobile, XcodeGen and xcodebuild, and for Android the APK build with the SDK's tools and `adb`. Store builds: archiving, export and signing checks (`ios_release.go`), the App Bundle (`aab.go`), the upload key (`android_release.go`), the store checks (`doctor.go`) and uploads (`submit.go`). |
| `examples/native-todo/` | An app that uses all of the above: Svelte source, `tern.json` with an icon and a launch screen, a native module (`native/battery`), `core` (headless runs of the compiled bundle), `ios/NativeTodo` and `android` (a `TernSetup` for measurements on each). |

## An app

### Getting started

`tern new` has a template for an app that runs on the web, iOS and Android:

```bash
go tool tern new -template native my-app     # or: npm create tern@latest my-app -- -template native
cd my-app
npm install
npm run dev                                  # the web app and its server, on 127.0.0.1:5173
go tool tern native dev                      # in a second terminal: the iOS Simulator
go tool tern native dev -android             # or the Android emulator
```

It is a Tern app with pages, styled with [Tern UI](#tern-ui): a list of notes loaded in Go, a note's page (`notes/id.param.integer`) with a delete action, a form with its rules and action in Go that redirects to the list, and an About page. Its `tern.json` has a `mobile` section with the app's name, a `com.example.` bundle ID to replace with your own, the dev server as `server`, and three tabs (Notes, New and About). It follows the rules below: each tab's first page has an `<h1>` for its large title and a `<title>` for pushed screens, the layout hides its web header with `@media (display-mode: native)`, and Tern UI's theme follows the phone's dark mode. Its `.gitignore` has `.tern/` and `dist/`, where the native builds go. CI builds and tests the web app (`scripts/test-template.sh native`); the native app is checked by hand with `tern native dev` in the iOS Simulator and the Android emulator: the list, a note's page, the form's validation, saving a note (back on the Notes tab, the note first) and dark mode.

An app is either one component with a native entry, or a Tern app with pages (`src/routes`), which needs no entry: see [Apps with pages](#apps-with-pages). An app with one component has a native entry, a small JS file:

```js
// src/native.js
import { createNativeApp } from '@ternkit/tern/native';
import App from './App.svelte';
createNativeApp(App);
```

The entry must not export anything: in development it runs as a script.

Its native settings are the `mobile` section of `tern.json` (all of it in [App config](#app-config)):

```json
{
  "mobile": {
    "name": "Todos",
    "bundleId": "com.example.todos",
    "entry": "src/native.js",
    "props": { "todos": [] },
    "server": "https://todos.example.com",
    "icon": "assets/icon.png"
  }
}
```

The app's go.mod needs Tern as a tool, as for `tern dev`. `tern native build` and `tern native dev` also need Xcode, [XcodeGen](https://github.com/yonaskolb/XcodeGen) and Node with `@ternkit/tern` installed. They add nothing to the app's go.mod: gomobile runs in a generated module.

To add a native app to an existing Tern project with pages, add a `mobile` section to `tern.json`, and `.tern/` and `dist/` to `.gitignore` if they aren't there. For an app of one component, add `src/native.js` too. A new app can start from `tern new`'s native template instead: see [Getting started](#getting-started).

An app needs no Swift. Every app is the Swift host (`mobile/ios/TernNative`) plus a small app entry (`mobile/ios/TernApp`) that shows one `TernHostController`. To set the host up, for example to pick props from launch arguments or to log, an app adds Swift sources (`ios.sources`) with a class named `TernSetup`:

```swift
import Foundation

final class TernSetup: NSObject, TernAppSetup {
    static func setUp(_ host: TernHostController) {
        host.verbose = ProcessInfo.processInfo.arguments.contains("-verbose")
    }
}
```

## App config

Everything about the app as an app, its name, version, icon, launch screen, permissions and native modules, is in tern.json's `mobile` section. The build turns it into the Info.plist, the asset catalog, `AndroidManifest.xml` and Android's resources; there are no native project files to edit. A complete example:

```json
{
  "mobile": {
    "name": "Todos",
    "bundleId": "com.example.todos",
    "version": "1.2.0",
    "build": "7",
    "icon": { "image": "assets/icon.png", "background": "#3a4ce0" },
    "splash": { "background": "#3a4ce0", "darkBackground": "#101114", "image": "assets/splash.png", "imageWidth": 160 },
    "orientation": "portrait",
    "permissions": {
      "location": "Shows the shops near you.",
      "camera": false,
      "bluetooth": "Finds your scanner."
    },
    "modules": ["example.com/todos/native/scanner"],
    "ios": {
      "team": "ABCDE12345",
      "deploymentTarget": "17.0",
      "sources": ["ios/Extra"],
      "info": { "ITSAppUsesNonExemptEncryption": false }
    },
    "android": {
      "applicationId": "com.example.todos",
      "versionCode": 10207,
      "sources": ["android/Extra"],
      "permissions": ["android.permission.RECORD_AUDIO"],
      "manifest": ["<uses-feature android:name=\"android.hardware.camera\" android:required=\"false\" />"],
      "application": ["<meta-data android:name=\"com.example.key\" android:value=\"1\" />"]
    }
  }
}
```

| Key | Meaning |
|---|---|
| `name` | The name on the home screen. Default: the directory's name. |
| `bundleId` | The bundle identifier, such as `com.example.todos`. `tern native build` needs it. Android's application ID is the same with `-` as `_`, unless `android.applicationId` says otherwise. |
| `entry` | The native entry. Default: `src/native.js` if it exists; otherwise, for an app with pages, a generated entry that starts the native router. |
| `props` | The root component's props. |
| `server` | The app's server: pages load their data and post their forms there, and `fetch` resolves relative URLs against it. A release build uses it; the launch argument `-TernServer URL` overrides it. `tern native dev` uses its `-server` flag, then this, then tern dev's address on the Mac (`http://127.0.0.1:5173`, or the Mac's LAN address for `-device`). |
| `version` | The version users see: `CFBundleShortVersionString` and Android's `versionName`. One to three numbers, such as `1.2.0`. Default: `1.0`. |
| `build` | The build number: `CFBundleVersion`, and Android's `versionCode` unless `android.versionCode` is set. A whole number, or dotted (`1.2.3`, iOS only, which then needs `android.versionCode`). Default: `1`. |
| `icon` | The app icon: a path, or `{ "image", "background" }`. See [Icons and the launch screen](#icons-and-the-launch-screen). |
| `splash` | The launch screen: `background`, `darkBackground`, `image` and `imageWidth` (points, default 200). |
| `orientation` | `portrait` (the default), `landscape` or `all`. |
| `permissions` | The reason for each permission, or `false` to leave it out. See [Permissions](#permissions). |
| `modules` | The app's native modules, as Go import paths. See [Native modules](#native-modules). |
| `push` | `true` (APNs' development environment) or `{ "environment": "production" }`: push notifications. See [Notifications and push](#notifications-and-push). |
| `tabs` | An app with pages only: a tab bar, as a list of `{ "path", "title", "icon" }` (see [Tabs](#tabs)). |
| `ios.team` | The Apple developer team that signs builds for an iPhone. `-team` overrides it. |
| `ios.deploymentTarget` | The lowest iOS version. Default: `17.0`. |
| `ios.sources` | The app's own Swift files or folders, if any (see [An app](#an-app)). |
| `ios.info` | Info.plist entries of the app's own, as JSON values (strings, numbers, booleans, lists, objects). |
| `ios.privacy` | What the app adds to its privacy manifest: `accessedAPIs`, `collectedDataTypes`, `tracking`, `trackingDomains`. See [The privacy manifest](#the-privacy-manifest). |
| `android.applicationId` | The application ID, if not `bundleId`. |
| `android.versionCode` | The `versionCode`, if not `build`. |
| `android.sources` | The app's own Java files or folders, if any. |
| `android.permissions` | Manifest permissions of the app's own, by full name. |
| `android.manifest` | XML elements for `<manifest>`, such as `<uses-feature>` and `<queries>`. |
| `android.application` | XML elements for `<application>`, such as `<meta-data>`, services and receivers. |

`ios.info`, `android.manifest` and `android.application` are the escape hatch: whatever the config has no key for goes there, as Info.plist values and XML. The build checks that they are well-formed and refuses Info.plist keys Tern writes itself (`CFBundleIdentifier`, `CFBundleShortVersionString`, the usage descriptions, `UILaunchScreen`, …), naming the key to use instead.

**Checks.** `tern native build` and `tern native dev` check the config before they build, and each error names the key: `tern.json: mobile.version "1.2.3.4": use up to three numbers with dots, such as 1.2.3 (stores take no letters)`, `tern.json: mobile.icon "assets/icon.png": 512×512 pixels: an icon must be at least 1024×1024 (the App Store's size)`, `tern.json: mobile.permissions: no permission bluetoth; the app's are bluetooth, camera, location (a module adds its own)`. A value of the wrong type is reported with its key, not as a JSON decoding error.

### Icons and the launch screen

The icon is one square PNG or JPEG of at least 1024×1024 pixels. The build scales it in Go, with no other tools, to every size the platforms ask for:

- **iOS.** An `AppIcon` set in the asset catalog: 20, 29, 40 and 60 points at 2x and 3x, and the 1024-pixel App Store icon. iOS shows no transparency, so transparent parts are filled with `icon.background` (default white).
- **Android.** A legacy launcher icon at every density (48 dp), and an adaptive icon for Android 8 and newer: the image in the 72 dp the launcher's mask shows, on a background layer. The background is `icon.background`; without one, an opaque, square icon (an iOS-style icon) gets the color of its corners, so a squircle or teardrop mask shows no seam, and an icon with transparency gets white.

The launch screen is `splash.background` with `splash.image` in its middle, `imageWidth` points wide; `darkBackground` is its color in dark mode. On iOS it is the Info.plist's `UILaunchScreen` with a color set and an image set in the asset catalog. On Android before 12 it is the launch theme's window background, a layer list of the color and the image; from Android 12 on it is the system's splash screen with the same color and the image as its icon. Without `splash.image` iOS shows the color only and Android 12 the app icon, as the system draws it.

Screenshots: `examples/native-todo/screenshots/modules-ios-home.png`, `modules-ios-splash.png`, `modules-android-icon.png` and `modules-android-splash.png`.

### Permissions

iOS shows the app's reason in its prompt (the Info.plist's usage descriptions); Android asks without one. The build declares what the app's APIs and modules need, each with a plain default reason; `permissions` replaces the reason, or `false` leaves the permission out (the API then fails with a permission error). Permissions come from two places: the built-in ones the web APIs use, and those native modules declare (see [Native modules](#native-modules)). An unknown name is an error that lists the known ones. The dev host declares them all.

```json
{
  "mobile": {
    "permissions": {
      "location": "Shows the shops near you.",
      "camera": false
    }
  }
}
```

| Permission | iOS | Android |
|---|---|---|
| `location` | `NSLocationWhenInUseUsageDescription` | `ACCESS_FINE_LOCATION`, `ACCESS_COARSE_LOCATION`, asked for at first use; the user may give only the approximate location |
| `camera` | `NSCameraUsageDescription` | none: the camera app takes the photo |
| `notifications` | none: iOS asks without a reason | `POST_NOTIFICATIONS`, asked for by `Notification.requestPermission()` (Android 13 and later) |
| (always) | none: the photo picker runs outside the app | `INTERNET`, `VIBRATE`, `ACCESS_NETWORK_STATE`, granted at install |
| a module's | its Info.plist key | its manifest permissions |

## Development: tern native dev

```bash
go tool tern native dev                    # the booted iPhone Simulator
go tool tern native dev -sim "iPhone 17"   # a Simulator by name or UDID
go tool tern native dev -device "My iPhone" -team ABCDE12345
```

`tern native dev` starts a dev server, builds the bundle with Vite in watch mode, and runs the **dev host** on the Simulator or an iPhone. Save a component and the app shows the change about 60–90 ms later, without a native build:

1. Vite rebuilds the bundle (25–40 ms) and the server tells the dev host, over server-sent events.
2. The dev host fetches the bundle (`GET /__tern/native/bundle`, with the CSS, a source map and the props), starts it in a new QuickJS VM, mounts it, and swaps it for the running app (Go, 30–40 ms).
3. The host replaces its views with the new app's (`reset` patch).

The window size, the fonts and each screen's scroll offset stay. In an app with pages the navigation stack stays too: the new app opens the same screens, each loaded afresh, and they keep their scroll offsets. A scroll view keeps its offset if the new app has a scroll view at the same place in the tree. Component state starts over.

The dev host runs the bundle in [QuickJS](https://pkg.go.dev/modernc.org/quickjs), a JavaScript engine written in Go, instead of compiled Go. Both run behind the same interface (`mobile.Engine`), so layout, patches and the Swift host are the same as in a release build, and `examples/native-todo/core` checks that both engines make the same patches for the same steps. QuickJS is slower (see Numbers), which is fine for development.

The dev host is generic: it has no app in it. `tern native dev` builds it once into the user cache directory (`~/Library/Caches/tern/native/devhost`), signed with your team for an iPhone, and builds it again only when Tern's sources change. The first build takes a minute or two; after that, `tern native dev` starts in a few seconds. `-rebuild-host` forces a build, `-build-host` only builds. Its bundle identifier is `land.tern.devhost`, plus the team for an iPhone (bundle identifiers are unique across teams); `-host-id` sets another.

Errors show on a red screen in the app and in the terminal:

- A build error (Svelte, Vite) with its file, line and the lines around it. The app keeps running underneath; the next build that works replaces it.
- An exception in the app's JavaScript, at mount or in an event handler, with the message, the component's file and line, and the stack, mapped through the source map.

`console.log`, `warn` and `error` in the app go to the terminal. So does a line for each reload, with its time.

On an iPhone the dev host reaches the Mac over the local network: `tern native dev` listens on all interfaces and passes the Mac's address (`-lan` overrides it). iOS asks once for permission to use the local network. The port is fixed (`-port`, default 8790), so the dev host also finds the server when it's opened from the home screen: at the address of its last launch by `tern native dev`, or else at the Mac's Bonjour name (`scutil --get LocalHostName`), `<name>.local:8790`. It loads the bundle off the main thread and, while `tern native dev` doesn't answer, shows how to start it; it starts the app as soon as the server is there. If the iPhone is locked, `tern native dev` installs the dev host, keeps running and asks you to open it.

## Release builds: tern native build

```bash
go tool tern native build                              # the Simulator: dist/ios/iphonesimulator/Todos.app
go tool tern native build -device -team ABCDE12345     # an iPhone: dist/ios/iphoneos/Todos.app and Todos.ipa
```

It runs these steps, in `.tern/native/ios`:

1. Vite builds the bundle (`buildNative`), and Tern's JS→Go compiler compiles it to a Go package, `bundle`.
2. It generates a Go module (`ternnativeapp`, with Tern replaced by the app's copy), the gomobile package `ternnative` with tern.json's props, and an XcodeGen `project.yml` with the Swift host, the app entry and `ios.sources`.
3. `gomobile bind` builds `Ternnative.xcframework`, for this Mac's architecture on the Simulator. If Xcode's path has a space in it, which gomobile can't handle, it goes through an `xcrun` that names Xcode by a link without one.
4. XcodeGen and `xcodebuild` build the app, Release by default (`-debug`), with automatic signing for a device.

An `.ipa` for a device is the app zipped in `Payload/`, as for ad hoc and development installs. Install with `xcrun devicectl device install app --device <id> dist/ios/iphoneos/Todos.app`. For the App Store, `-release` archives and exports instead: see [Releasing to the stores](#releasing-to-the-stores).

`tern native bundle -o core/bundle` runs only step 1, into a package of the app's, for headless tests and measurements: `bundle.go` (`New`), `css.go` (`CSS`), `app.css` and `app.js`. `examples/native-todo/core` uses it.

## Android

The same apps run on Android, again as native views with no web view. Go is the same: the bundle, the layout, the router and the patches. Only the host differs. It lives in `mobile/android/TernNative` (Java, package `land.tern.host`) and uses the platform's own views, with no AndroidX or Gradle.

```bash
go tool tern native build -android         # dist/android/Todos.apk, debug-signed
go tool tern native dev -android           # the emulator or phone adb lists
go tool tern native dev -android -serial emulator-5554
```

### Requirements

- The Android SDK (`ANDROID_HOME` or `ANDROID_SDK_ROOT`, else `~/Library/Android/sdk`) with a platform of API 36 or newer, build tools, platform tools and an NDK (gomobile builds Go for Android with it). Tern takes the newest of each.
- A JDK 17 or newer (`JAVA_HOME`, else the one `/usr/libexec/java_home` names). Android Studio's works.
- An arm64 emulator or phone with Android 11 (API 30) or newer.

### Release builds

`tern native build -android` runs in `.tern/native/android`:

1. Vite and the JS→Go compiler build the bundle, as for iOS.
2. It generates the Go module, the gomobile package and an `AndroidManifest.xml` (no XcodeGen project).
3. `gomobile bind -target android/arm64` builds `ternnative.aar`.
4. `javac` compiles the host, the gomobile classes' callers and the app's own Java (`mobile.android.sources` in tern.json), `d8` makes the dex, `aapt2 link` the APK, which gets the dex and `libgojni.so`, and `zipalign` and `apksigner` finish it.

The APK is signed with a debug key that Tern makes once in the user cache (`~/Library/Caches/tern/native/android/debug.keystore`, with `keytool`). It installs with `adb install -r dist/android/Todos.apk`. For Google Play, `-release` makes an App Bundle and an APK signed with the app's upload key: see [Releasing to the stores](#releasing-to-the-stores).

The build uses the SDK's tools directly instead of Gradle. A Gradle build would download Gradle, the Android Gradle plugin and their dependencies on first use, a few hundred megabytes, and needs a project tree per app. The direct build needs nothing beyond the SDK and takes 2–3 seconds after `gomobile bind`.

The application ID is `mobile.bundleId` with `-` as `_` (Android doesn't allow `-`), or `mobile.android.applicationId`. `mobile.server` on `127.0.0.1` or `localhost` means this Mac: in the emulator the host uses `10.0.2.2` instead, the Mac's loopback as the emulator sees it.

### Development

`tern native dev -android` builds the Android dev host once (`land.tern.devhost`, in `~/Library/Caches/tern/native/devhost/android-*`), installs it with `adb` and starts it with the dev server's URL. In the emulator the URL is `http://10.0.2.2:8790`; on a phone over USB, `tern native dev` forwards the port with `adb reverse` and the URL is `http://127.0.0.1:8790`. The app's server gets the same treatment: `127.0.0.1:5173` becomes `10.0.2.2:5173` in the emulator and is forwarded for a phone. It doesn't start emulators; start one first (`emulator -avd NAME`).

The dev host loads the bundle on a background thread. While it loads, events are dropped, and ticks, scheme changes and size changes wait. When the dev server doesn't answer, it shows how to start it and retries, as on iOS. A save shows in the emulator 160–200 ms after Vite's build started (fetch 80–90 ms, start 30 ms, views 1–2 ms).

Launch extras replace iOS's launch arguments: `--es TernServer URL`, `--ez TernVerbose true`, `--es TernScript "step;step"` (the same steps) and `--es args "-bench"` for an app's setup class.

### How it maps

| Go view | Android |
|---|---|
| box, button, page | `AbsLayout`, a `ViewGroup` that places its children at the frames Go computed, with a drawable for the background, borders and radius |
| text run | `TernLabel`, a view that draws the run at its baseline with a `TextPaint` |
| `<input>` | `EditText` with the CSS box, input type and autofill hints from `type` and `autocomplete` |
| `<textarea>` | A multi-line `EditText` that grows with its text |
| `<select>` | A view showing the value and a chevron; a tap opens a `PopupMenu` with the options |
| `checkbox switch` | `Switch`, at its own size, centered in its box |
| `range` | `SeekBar`, the width of its box and its own height |
| `date`, `time`, `datetime-local` | A pill with the value; a tap opens `DatePickerDialog` and `TimePickerDialog` |
| checkbox, radio | Drawn by the host, as the layout describes them |
| scroll | `ScrollView` or `HorizontalScrollView`, with only the visible rows' views (the same windowing as iOS) |
| `<img>` | `ImageView`, loaded in the background, cached in memory and on disk (`HttpResponseCache`) |
| `<svg>` shapes | Views drawing `android.graphics.Path`s |
| screen | A view per route, pushed and popped with a slide; the system back button or gesture goes back (`OnBackInvokedCallback`) |
| navigation bar | The host's own top bar: a back arrow, the title (large on a stack's first screen), and the bar items |
| tabs | The host's own bottom bar with an icon and title per tab, the selected one in a pill |

Text is measured as on iOS: Go calls the host's `Fonts.width` for the system font, which the host answers with `Paint.measureText` in Roboto, at every weight in normal and italic, so lines break where Android draws them.

The app is edge to edge. The host pads its bars by the status bar's and navigation bar's insets, and the page by the keyboard's, so a focused field scrolls above the keyboard without the layout changing size. Dark mode follows the phone (`uiMode` without restarting the activity) as on iOS: Go lays out again with `prefers-color-scheme: dark`, and the bars and controls take the scheme's colors.

### Icons

`data-native-icon` and the tabs' `icon` name SF Symbols. On Android the host draws Material icons instead (Apache 2.0, the path data is in `Icons.java`):

| SF Symbol | Material icon |
|---|---|
| `house` | home |
| `magnifyingglass` | search |
| `person.crop.circle`, `person.circle`, `person` | account_circle |
| `ellipsis.circle`, `ellipsis` | more_vert |
| `list.bullet`, `list.dash`, `checklist` | list |
| `checkmark.circle` | check_circle |
| `square.and.pencil`, `pencil` | edit |
| `plus`, `plus.circle` | add |
| `books.vertical`, `book` | library_books |
| `trash` | delete |
| `checkmark` | check |
| `circle` | radio_button_unchecked |
| `arrow.uturn.backward`, `arrow.uturn.left`, `arrow.counterclockwise` | undo |
| `arrow.up.to.line` | vertical_align_top |
| `square.and.arrow.up` | share |
| `archivebox`, `tray.and.arrow.down` | archive |
| `star` | star |
| `heart` | favorite |
| `bell` | notifications |
| `calendar` | calendar_today |
| `doc.text`, `doc` | description |
| `square.grid.2x2` | grid_view |
| `rectangle.portrait.and.arrow.right`, `arrow.right.square` | logout |
| `slider.horizontal.3` | tune |
| `rectangle.stack`, `square.stack` | layers |
| `gear`, `gearshape` | settings |
| `chevron.left`, `arrow.left` | arrow_back |

The `.fill` variants of these names map to the same icon. A bar item with an unknown name shows its text instead; a tab with an unknown name shows only its title.

### Differences from iOS

- The large title is drawn by the host above the page (Android's bar has none): it scrolls with the page, and the bar's own title fades in as it goes under the bar, as iOS's large title collapses. The page's scroll offsets that Go sees don't include it.
- Pushing a screen slides it in from the end over the one below, which moves a quarter of the way and dims; popping reverses it. On Android 14 and newer the back gesture previews the pop (`OnBackAnimationCallback`): the screen shrinks and follows the finger with rounded corners, the one below shows behind it, and letting go finishes or cancels the pop. Older versions get the pop's slide after the gesture.
- Leading bar items (`data-native-bar="leading"`) show at the end of the bar, before the others: the bar's start holds the back arrow and the title.
- A bar menu is a `PopupMenu`, with the menu's title as its first, disabled item.
- A context menu is the floating context menu without icons, and without its title (Android shows titles only in dialog context menus). Swipe actions and pull to refresh are drawn by the host, since Android has them only in AndroidX.
- Selects use `PopupMenu` with radio items, not a wheel or `UIMenu`.
- Only arm64 builds: emulators on Apple silicon and current phones. x86_64 emulators aren't supported.
- minSdk is 30 (Android 11).
- Memory is the process's PSS, which counts the Android runtime's share of the zygote, so it is not comparable one to one with iOS's footprint.

Not done on Android: release signing and App Bundles, the gomobile build for other ABIs, and haptics. The dev host can't open from the launcher without a prior `tern native dev`, which passes it the URL (it keeps the last one).

## Releasing to the stores

`tern native build -release` makes what the stores take, `tern native doctor` checks the app against what they reject, and `tern native submit` uploads. Everything runs on your machine or your CI runner, with your certificates and keys; there is no build service. [ADR 0035, milestone 5](adr/0035-native-gestures-and-device-apis.md#milestone-5-release-builds-and-store-signing) records the design.

```bash
go tool tern native doctor                         # both stores; -ios or -android for one
go tool tern native build -release                 # dist/ios/release: Todos.xcarchive and Todos.ipa (App Store Connect)
go tool tern native build -release -method ad-hoc  # the .ipa for ad hoc installs
go tool tern native build -android -release        # dist/android/release: Todos.aab and Todos.apk, signed with the upload key
go tool tern native submit -dry-run                # checks the .ipa and the API key, uploads nothing
go tool tern native submit                         # the .ipa to App Store Connect (TestFlight)
go tool tern native submit -android                # the .aab to Google Play's internal track
```

Version and build number come from tern.json: `mobile.version` is `CFBundleShortVersionString` and `versionName`, `mobile.build` is `CFBundleVersion` and, unless `android.versionCode` is set, `versionCode`. Both stores take each build number once, so raise `mobile.build` for every upload, or pass `-build-number` (CI's run number, for example), which replaces both for that build.

### iOS: signing setup

A store build archives the app (`xcodebuild archive`: Release, for devices, bitcode off, dSYMs kept) and exports the `.ipa` (`xcodebuild -exportArchive` with a generated `ExportOptions.plist`: method, team, signing, `uploadSymbols`, the build number left as tern.json has it). The entitlements come from tern.json (`aps-environment` for `mobile.push`), and the app gets a privacy manifest (below).

You need, once:

1. A membership in the Apple Developer Program and the team's ID (Membership details), in `mobile.ios.team` or `-team`.
2. An App ID for `mobile.bundleId`, with Push Notifications turned on if the app uses `mobile.push`, and the app's record in App Store Connect (Apps, +, New App).
3. A distribution certificate (Apple Distribution) with its private key in the login keychain, from Xcode (Settings, Accounts, Manage Certificates) or developer.apple.com. Development builds (`-method development`) use an Apple Development certificate instead.
4. A provisioning profile of the method's kind (App Store, Ad Hoc, Development) for the App ID on this Mac.

Signing is automatic or manual:

- **Automatic**, with a team: `tern native build -release -team ABCDE12345`. Xcode picks the certificate and profile on this Mac. Tern doesn't let `xcodebuild` talk to Apple's developer services unless you pass `-allow-provisioning-updates`, which lets it create certificates and profiles with the account signed in to Xcode.
- **Manual**, with a named identity and profile: `-identity "Apple Distribution: Jane Doe (ABCDE12345)" -profile 1a2b3c4d-…` (a profile's UUID, name or `.mobileprovision` file, which Tern copies to where Xcode looks for it). Use a profile you made at developer.apple.com: Xcode refuses its own managed profiles for manual signing.

Before the build, Tern checks the keychain (`security find-identity -v -p codesigning`, with each certificate's team) and the profiles on this Mac, and stops with what is missing and what is there:

```
error no distribution certificate of team ABCDE12345 in the keychain, which automatic signing for app-store-connect needs. Create one in Xcode (Settings › Accounts › Manage Certificates) or at developer.apple.com, and install it with its private key.
      The keychain has:
        Apple Development: Jane Doe (QWERTY1234) (team ABCDE12345)
```

For manual signing it also checks that the profile is for the bundle identifier, of the method's kind, not expired, includes the identity's certificate, and has the push entitlement if the app uses push.

`-method` is the export method: `app-store-connect` (the default; App Store and TestFlight), `ad-hoc`, `development` or `enterprise`. `-unsigned` archives without signing and doesn't export: CI without certificates uses it to check that the app archives.

A store build fails if the binary contains the dev host's code: QuickJS and the dev client (`mobile/dev`) are only in the dev host, and the check looks for them in the archived executable.

### Android: the upload key

Google Play signs the APKs it delivers with the app's signing key, which Play keeps (Play App Signing). You sign what you upload with your **upload key**. Make one once:

```bash
export TERN_ANDROID_KEYSTORE_PASSWORD='a long password'
go tool tern native keystore -o ~/keys/todos-upload.p12 -dname "CN=Jane Doe, O=Example"
```

It is a PKCS12 keystore with an RSA 4096 key named `upload`, valid for 30 years, made with the JDK's `keytool`. Tern warns if it lands in a git repository without being ignored.

**Back up the keystore and its password now**, somewhere other than this machine (a password manager, an encrypted backup). If it is lost, Play's support has to reset the upload key before the app can be updated again; until then you can't ship.

Builds read the key from the environment, or from the app's `.env` (which `.gitignore` should list):

| Variable | Meaning |
|---|---|
| `TERN_ANDROID_KEYSTORE` | The keystore file (or `-keystore`). |
| `TERN_ANDROID_KEY_ALIAS` | The key's alias (or `-key-alias`). Default: `upload`. |
| `TERN_ANDROID_KEYSTORE_PASSWORD` | The keystore's password. |
| `TERN_ANDROID_KEY_PASSWORD` | The key's password, if not the same (PKCS12 keystores have one). |

The passwords are `settings.Secret`s: they never show in output or errors, never go in tern.json, and reach `keytool`, `apksigner` and `jarsigner` through their environment, not their command line. Before the build, `keytool -list` checks that the keystore opens and has the alias, and that the key isn't a debug key.

`tern native build -android -release` then makes, in `dist/android/release`:

- **`Todos.aab`**, the App Bundle for Play. aapt2 links the manifest and resources in protobuf format (`--proto-format`), and Tern assembles the bundle's layout itself, in Go: `base/manifest/AndroidManifest.xml`, `base/dex/classes.dex`, `base/res/`, `base/resources.pb`, `base/lib/arm64-v8a/libgojni.so`, `base/native.pb` (the library's ABI) and `BundleConfig.pb`. There is no bundletool or Gradle; Play runs bundletool on its side. `jarsigner` signs it (SHA-256 with RSA), as Play wants.
- **`Todos.apk`**, the same app as an APK signed with the upload key (`apksigner`, v3 signature): to install with `adb install` or hand out yourself.

The native library is built for 16 KB memory pages, which Play requires of apps for Android 15 and later, and the build checks it (and that it has no dev host code). Only arm64 is built; R8 and minification are not done.

### Store checks: tern native doctor

`tern native doctor` builds nothing. It resolves the native modules, generates the native files into `.tern/native/doctor` and checks them; `tern native build -release` runs the same checks and stops at errors. It exits with 1 when there are errors.

| Rule | Level | What it checks |
|---|---|---|
| `bundle-id` | error | `com.example.*` identifiers. |
| `icon` | error (iOS), warning (Android) | An icon at all; every generated size at its pixel size; the App Store icon opaque. |
| `permissions` | error | The app's source uses an API (`navigator.geolocation`, `<input capture>`, `Notification`, `pushManager`) whose permission is turned off; an empty usage description in `ios.info`. |
| `permissions` | warning, info | Location or camera turned off on iOS while the host links the API (App Store Connect's ITMS-90683); default reasons, which App Review may find too vague. |
| `debug` | error | `android:debuggable` or `android:testOnly` in the manifest; the dev host's `TernDevURL`. |
| `ats` | warning | `NSAllowsArbitraryLoads`; a plain-HTTP `mobile.server`. |
| `push` | error | `mobile.push` in APNs' development environment for an App Store, ad hoc or enterprise build. |
| `privacy` | error | The app's Swift (`ios.sources`) or a module's glue uses a required-reason API the privacy manifest doesn't declare (ITMS-91053). |
| `version` | warning | The build number isn't higher than the last store build's in `dist/*/release` (the archive's `CFBundleVersion`, the bundle's `versionCode`). |
| `encryption` | info | `ITSAppUsesNonExemptEncryption` isn't set; an app that only uses HTTPS is exempt (`false`). |
| `signing` | warning | No distribution certificate for the team in the keychain; the upload key's settings missing. |

### The privacy manifest

Every iOS build has a `PrivacyInfo.xcprivacy`. Apple rejects uploads that use a "required reason" API without declaring it. Tern declares what its host and Go's runtime use:

| Category | Reason | Why |
|---|---|---|
| `NSPrivacyAccessedAPICategoryUserDefaults` | `CA92.1` | The host's launch arguments, the push subscription, pending notification taps. |
| `NSPrivacyAccessedAPICategoryFileTimestamp` | `C617.1` | `File.lastModified` of picked files (copied into the app's cache); Go's `os.Stat` on the app's files. |
| `NSPrivacyAccessedAPICategorySystemBootTime` | `35F9.1` | Go's runtime measures time with `mach_absolute_time`. |

A module adds its own (`module.IOS.PrivacyAPIs`, a category to its reasons), and an app its own and what it collects and tracks:

```json
{
  "mobile": {
    "ios": {
      "privacy": {
        "accessedAPIs": { "NSPrivacyAccessedAPICategoryDiskSpace": ["E174.1"] },
        "collectedDataTypes": [
          { "NSPrivacyCollectedDataType": "NSPrivacyCollectedDataTypeEmailAddress", "NSPrivacyCollectedDataTypeLinked": true,
            "NSPrivacyCollectedDataTypeTracking": false, "NSPrivacyCollectedDataTypePurposes": ["NSPrivacyCollectedDataTypePurposeAppFunctionality"] }
        ],
        "tracking": false,
        "trackingDomains": []
      }
    }
  }
}
```

### Submitting: tern native submit

**App Store Connect.** Make an API key (Users and Access, Integrations, App Store Connect API, with the App Manager or Developer role) and set:

| Variable | Meaning |
|---|---|
| `APP_STORE_CONNECT_ISSUER_ID` | The issuer ID shown above the keys. |
| `APP_STORE_CONNECT_KEY_ID` | The key's ID. |
| `APP_STORE_CONNECT_KEY` | The `.p8` file's path, or its contents (for CI secrets). |

`tern native submit` checks the `.ipa` (bundle identifier, signed with an App Store profile, not a development or ad hoc one) and the key (an ES256 token it signs and verifies), looks the app up in App Store Connect's API, and uploads with `xcrun altool --upload-package` and the key (`--p8-file-path`; a key given as contents goes into a temporary file of its own for the upload, removed afterwards). The build then shows in TestFlight once App Store Connect has processed it.

**Google Play.** Make a service account in Google Cloud with the Android Publisher API enabled, create a JSON key for it, and invite its email in Play Console (Users and permissions) with permission to release. Set `GOOGLE_PLAY_SERVICE_ACCOUNT` to the key file's path or its contents. The first upload of a new app has to go through Play Console by hand; after that:

```bash
go tool tern native submit -android                         # the internal track, completed
go tool tern native submit -android -track beta
go tool tern native submit -android -status draft           # for an app Play hasn't published yet
```

It checks the bundle (layout, the package against tern.json, signed, not debuggable), signs the service account's JWT (RS256, with the standard library) for an access token, and runs one edit of the Android Publisher API: insert, upload the bundle, set the track's release to the bundle's `versionCode`, commit. If a step fails, it deletes the edit and says which step and what Google answered.

`-dry-run` does everything up to the first request: it checks the file and the credentials and prints what it would upload, where, and the file's SHA-256.

### In CI

```yaml
# Android, on any runner with the Android SDK, NDK and a JDK 17
- run: echo "$UPLOAD_KEYSTORE_BASE64" | base64 -d > "$RUNNER_TEMP/upload.p12"
- run: go tool tern native build -android -release -build-number ${{ github.run_number }}
  env:
    TERN_ANDROID_KEYSTORE: ${{ runner.temp }}/upload.p12
    TERN_ANDROID_KEYSTORE_PASSWORD: ${{ secrets.UPLOAD_KEYSTORE_PASSWORD }}
- run: go tool tern native submit -android
  env:
    GOOGLE_PLAY_SERVICE_ACCOUNT: ${{ secrets.GOOGLE_PLAY_SERVICE_ACCOUNT }}

# iOS, on a macOS runner with Xcode and XcodeGen; the certificate and profile installed first
- run: go tool tern native build -release -identity "Apple Distribution: Example (ABCDE12345)" -profile ci/Todos_App_Store.mobileprovision -build-number ${{ github.run_number }}
- run: go tool tern native submit
  env:
    APP_STORE_CONNECT_ISSUER_ID: ${{ secrets.ASC_ISSUER_ID }}
    APP_STORE_CONNECT_KEY_ID: ${{ secrets.ASC_KEY_ID }}
    APP_STORE_CONNECT_KEY: ${{ secrets.ASC_KEY }}
```

On a CI Mac, import the distribution certificate (a `.p12` from Keychain Access) into a temporary keychain with `security import` before the build; manual signing with a profile file is the predictable choice there. Without certificates, `-unsigned` still checks that the app archives.

### Compared with EAS

What Tern does: store builds on your machine or CI, signing with certificates, profiles and keys you hold, checks before the build, the privacy manifest, uploads to TestFlight and a Play track, a dry run.

What it doesn't, and EAS does: build servers (a Mac in the cloud for iOS), creating and storing certificates, profiles and keystores for you, over-the-air updates, store metadata and screenshots, submitting for review, promoting between tracks, and Android minification. Credentials stay yours: Tern never stores them, and it talks to Apple's and Google's services only in `submit` and with `-allow-provisioning-updates`.

## Apps with pages

A Tern app with pages (`src/routes/**/+page.svelte`, loads in `*.server.go`, form actions) runs natively as it is. Without `src/native.js`, the native build generates an entry (`.tern/native/entry.js`) that starts the **native router** on the app's route tree: the client manifest `tern gen` writes, which `tern native dev` and `build` regenerate first.

### Navigation

The app is a stack of screens in a `UINavigationController`. Each screen is one page with its layouts, as on the web, mounted on a root of its own, with its own views, layout and scroll offset.

| What happens | Native |
|---|---|
| The app starts | It opens `/`, and follows the server's redirects (Shelf sends a signed-out user to `/login?next=%2F`). |
| A tap on `<a href>` to another path, or `goto(path)` | Pushes a screen. The back button and the back swipe are UIKit's. |
| A link to the same path with another query (`?show=read`), or `goto(url, { replaceState: true })` | Renders the page in place. |
| A link to a path that is lower in the stack | Pops back to it. |
| A redirect after a form action (`303` to `/`) | Replaces the screen with the action's form. |
| Back (button or swipe) | Pops the screen. A lower screen that an action made stale (`invalidateAll`) loads its data again when it is shown. |
| A link to another site, or with `target="_blank"`, `download` or `rel="external"` | Opens in the system browser. |

The first screen of a stack has a large title; pushed screens have a small one. The rule:

- **The first screen's large title is the page's first `<h1>`**, and the page doesn't draw that `<h1>` natively (the bar shows it, as an iOS app would). Shelf's list shows "Your shelf" as its large title, where the web shows "Shelf" in the header and "Your shelf" below it.
- **Other screens, and a first screen without an `<h1>`, use the page's `<svelte:head><title>`**, without the app's name: `Your shelf · Shelf` shows as `Your shelf` when `mobile.name` is `Shelf` (a ` · `, ` | ` or ` - ` before the name is dropped). A pushed page's `<h1>` stays in the page, where it is usually more than a title (Shelf's link page shows the link's title and its address under it).

A first screen without either has no navigation bar. The `<h1>` rule needs nothing in the page, keeps the web's heading where it is, and puts in the bar what the page itself calls its heading, which the `<title>` often isn't (it is usually written for a browser tab).

`goto`, `invalidate`, `invalidateAll`, `preloadData`, `applyAction`, `page`, `navigating`, `beforeNavigate`, `afterNavigate` and `onNavigate` come from `@ternkit/tern` as on the web: the native build swaps the web router for the native one wherever it is imported, in the app, in Tern's UI components and in Tern itself.

### Tabs

An app with pages gets a tab bar from `tern.json`:

```json
{
  "mobile": {
    "tabs": [
      { "path": "/", "title": "Shelf", "icon": "books.vertical" },
      { "path": "/search", "title": "Search", "icon": "magnifyingglass" }
    ]
  }
}
```

Each tab is a `UITabBarController` tab with a navigation stack of its own; `icon` is an SF Symbol's name. The first tab opens at the start; another opens its page the first time it is shown. Navigation stays in the tab it happens in, with two exceptions: a link (or `goto`) to another tab's page (its path, and its query if the tab's path has one) shows that tab, popped to its first screen, and a form action's redirect to a tab's page (signing in, for example) does the same, in the tab of the form too. A stack that an action made stale loads again when its tab is shown. A reload in the dev host keeps every tab's stack and the tab shown.

The tabs are in `tern.json` rather than in a layout because they are about the app, not about a page: the web has no tab bar to derive them from, the host needs them before the first page loads, and `tern.json`'s `mobile` section is where the app's other native settings are. The web output doesn't change.

### The navigation bar's items

An element with `data-native-bar` puts its links and buttons into the screen's navigation bar and isn't drawn in the page natively (the web ignores the attribute):

| Attribute | Native |
|---|---|
| `data-native-bar` | Each link or button is a bar button, on the trailing side, in document order. |
| `data-native-bar="leading"` | The same, on the leading side. |
| `data-native-bar="menu"` | One bar button with a menu of the links and buttons. The element's other text (Shelf: the user's name) is the menu's title, `data-native-icon` the button's SF Symbol (default `ellipsis.circle`). |

A link or button is labeled by its `aria-label`, else its text; with `data-native-icon="name"` it shows that SF Symbol instead. A disabled button is a disabled item. A tap on an item is a click on its element: a link navigates, a submit button submits its form (Shelf's "Sign out" posts to `/logout`). The element can sit anywhere in a layout or a page; the items belong to the screen that renders it, and they follow it when it changes (signed in, signed out).

Shelf's account links are a `<nav>` in the layout's header:

```svelte
<nav aria-label="Account" data-native-bar="menu" data-native-icon="person.crop.circle">
	{#if data.user}
		<span class="who">{data.user.name}</span>
		<form method="POST" action="/logout"><Button type="submit">Sign out</Button></form>
	{:else}
		<a href="/login">Sign in</a>
	{/if}
</nav>
```

### Data

A screen loads its page's data from the server, from the endpoint the web client uses for client-side navigation: `GET <path>/__data.json<query>` with `Accept: application/json`. The page's component gets `data` (and its layouts theirs) exactly as on the web, including redirects, errors (the app's `+error.svelte`, or Tern's default) and streamed data. A server that can't be reached shows the error page with status 503.

### Actions

A `<form method="post">` posts to its action with `x-tern-action: true`, as `use:enhance` does on the web, and the page gets `form` from the result. `use:enhance` with a callback works as on the web (`formData`, `cancel`, `update`, `applyAction`). A form without `use:enhance` behaves as if it had it: a native app has no full page load to fall back to. The submit button, the return key in a field of a form, and `requestSubmit()` submit. A `GET` form navigates with its fields as the query.

### Sign-in, cookies and CSRF

The app talks to the server with Go's `net/http` and a cookie jar, so Tern accounts' session cookies work as in a browser: Shelf's sign-in and sign-out work unchanged. Session cookies live as long as the app's process. Persistent cookies ("Keep me signed in", which sets `Max-Age`) are kept in `cookies.json` in the app's Application Support directory, which only the app can read, and are read again at the next start.

Tern's CSRF protection (Go's `http.CrossOriginProtection`) rejects cross-origin browser requests: those with a `Sec-Fetch-Site` of `cross-site`, or an `Origin` that isn't the server's. The native app sends neither header, like `curl` or any other non-browser client, so its posts pass without any change on the server and without an allowance for native apps. Nothing about the web's defaults changes. A server behind `WithTrustedOrigins` or other origin checks of its own needs nothing for the app either.

### Native variants

A component that can't work natively can have a native variant next to it: `Card.native.svelte` replaces `Card.svelte` in the native build, and `+page.native.svelte` a page. Shelf needs none.

Before Svelte compiles for the native renderer, the build also rewrites what a custom renderer rejects, so that pages written for the web compile: `<svelte:head>` becomes an element the layout hides (its `<title>` names the screen), `<svelte:window>`, `<svelte:document>` and `<svelte:body>` are dropped, as are `transition:`, `in:`, `out:` and `animate:`, `{@html x}` shows `x`'s text without its tags, `on:event` becomes `onevent`, and element bindings other than `bind:value`, `bind:checked`, `bind:group` and `bind:this` become one-way attributes (measuring ones such as `bind:clientWidth` are dropped).

## fetch, timers and the host function

Both engines get the same web APIs: `fetch` (with `Headers`, `Request`, `Response`, `FormData`, `URLSearchParams` bodies and `AbortController`), `setTimeout`, `setInterval`, `setImmediate`, `requestAnimationFrame` (every 16 ms) and their `clear` functions, plus a `location` and a small `document` for code that expects them.

They are backed by one host function, `__tern_host`, which package `mobile` binds in both engines: QuickJS's `RegisterHostFunc` in the dev host, and the compiled bundle's realm in a release build. Requests run on Go's `net/http` in the background and timers on Go's timers; when one finishes, Go calls the host's waker from another thread, and the host calls `Tick` on the main thread, which delivers the results to the app and returns patches. Relative URLs resolve against the app's server; only `http` and `https` URLs are allowed, and a response is read up to 32 MB. `redirect: "manual"` gets the redirect itself.

`examples/native-todo/core` checks that a fetch and a timer make the same patches in both engines (`TestEnginesFetchAndTimers`).

## Images

`<img src>` becomes a `UIImageView`. The host loads `http`, `https` and `data:` URLs in the background through `URLSession` (with a 100 MB disk cache), decodes them off the main thread and keeps them in a memory cache; relative URLs resolve against the app's server. `object-fit` (`fill`, `contain`, `cover`, `none`, `scale-down`) and `alt` (the accessibility label) work.

The layout doesn't wait for images, so it can't know their size: give an image its size with `width` and `height` attributes (CSS pixels, which are points) or CSS. An image without either is 0 × 0. A tappable image (`onclick`, or inside a link) is a tap target.

## Shelf, natively

`examples/shelf` runs natively with a `mobile` section and nothing else:

```json
{
  "mobile": { "name": "Shelf", "bundleId": "land.tern.spike.shelf", "server": "http://127.0.0.1:5173" }
}
```

```bash
cd examples/shelf
go tool tern dev                          # the server, on 127.0.0.1:5173
go tool tern native dev                   # the dev host on the Simulator, against it
go tool tern native build                 # or a release build
xcrun simctl install booted dist/ios/iphonesimulator/Shelf.app
xcrun simctl launch booted land.tern.spike.shelf -TernServer http://127.0.0.1:5173
```

For an iPhone, the server has to be reachable on the local network: `go tool tern dev -host 0.0.0.0` (or the built binary on the Mac's LAN address), and `-TernServer http://<mac>:5173`. A release build for an `http` server allows local-network HTTP in its Info.plist; use `https` for anything else.

The app opens on the sign-in page (Shelf redirects there), signs in or up, shows the shelf with its search box, the add form and the filters, pushes a link's page, and marks it read or deletes it with the page's actions; back shows the list loaded again. Screenshots from the Simulator are in `examples/shelf/screenshots/`: `native-*.png` from before Phase 2, `native-p2m1-*.png` with positioning, SVG icons and the header rule below (sign-in, list, the search dropdown, a link's page, and the list with the phone in dark mode), and `native-p2m2-*.png` with tabs, the account menu in the bar, large titles and dark mode (the list light and dark, the search tab dark, a link's page light and dark). On Android, `native-p2m3-android-*.png` from the emulator: sign-in, the list light and dark, a link marked read, the account menu, and the search tab dark with results.

### The app's header and the navigation bar

The navigation bar shows the screen's title, the tab bar the app's sections, and the bar's items the account links. An app's own top bar would repeat them. The rule: hide or slim it natively in CSS with `@media (display-mode: native)`. Tern Native matches that query, and browsers never do (`native` isn't a display mode they know), so the web output doesn't change. Shelf's account links are in the bar (`data-native-bar="menu"`), so its header goes entirely:

```css
@media (display-mode: native) {
	header { display: none; }
	main { margin-top: 1rem; }
}
```

Links back to a list, such as Shelf's "← Your shelf" on a link's page, go the same way: the bar has a back button. A component that differs a lot natively can still have a `.native.svelte` variant.

`TestNative` in examples/shelf runs this flow headless in QuickJS against the app's server (it builds the bundle with Node, and needs `go tool tern build` first, as Shelf's other tests do): sign up, save a link, open it, mark it read, reload the bundle with the screens kept, go back, sign out and in with "Keep me signed in", and start again signed in from the kept cookies.

Launch arguments of the host, for any app: `-TernServer URL`, `-TernVerbose YES` (timings, and the time to the first screen) and `-TernScript "step;step"` (steps a second apart, for screenshots and smoke tests: `fill:N=text`, `tap:Text`, `tap:Text@N` for the Nth match, `back`, `tab:N`, `bar:Text` for a bar item or menu item, `swipe:Text` and `lead:Text` to open the trailing or leading swipe actions of the row that shows Text, `refresh` to pull to refresh, `scroll:Y` to scroll the page to Y points (`scroll:end` to its end), `wait:S`, `log:what`).

## Dark mode

The app follows the phone's appearance. The host watches the window's `userInterfaceStyle` (`registerForTraitChanges`) and tells Go (`SetDark`); `prefers-color-scheme: dark` then matches, every screen is laid out and styled again, and Go answers with a `scheme` patch that the navigation bar, tab bar, status bar and native controls follow. An app whose CSS has no `prefers-color-scheme: dark` rule stays light, bars included, as it does in a browser: a dark bar over a page that stays light would show white titles on a light page. Tern's UI theme has dark rules, so Shelf follows the phone; native-todo has a dark block of its own. The user agent's own styles have dark colors for fields and buttons, as browsers do.

## Controls

Form fields are UIKit controls, with the page's CSS for their box (size, border, background, font, padding):

| Element | Native | Events |
|---|---|---|
| `<select>` | A button that shows the selected option and opens a menu of the options (`UIMenu`); `<optgroup>`s are flattened | `change` and `input`; `bind:value` |
| `<textarea>` | A `UITextView` that grows with its text from its `min-height` (two lines by default), with the placeholder | `input`; `bind:value` |
| `<input type="range">` | A `UISlider` with `min`, `max` and `step` | `input` while sliding, `change` at the end; `bind:value` |
| `<input type="checkbox" switch>` | A `UISwitch` (the `switch` attribute is Safari's) | `change`; `bind:checked` |
| `<input type="checkbox">`, `radio` | Drawn by the layout as before (a box, a ring) | `change`; `bind:checked`, `bind:group` |
| `<input type="date">`, `time`, `datetime-local` | A compact `UIDatePicker` with `min` and `max`; values are `YYYY-MM-DD`, `HH:MM` and `YYYY-MM-DDTHH:MM` | `input` and `change`; `bind:value` |

native-todo's "Formular" tab has one of each. Android uses its own widgets for them (see [How it maps](#how-it-maps)). Screenshots from the Android emulator are in `examples/native-todo/screenshots/native-p2m3-android-*.png`: the todos, the 1000 rows and the form, each light and dark.

## Gestures

Gestures beyond a tap use each platform's recognizers, and are written as ordinary markup and DOM events, so the same component works in a browser ([ADR 0035](adr/0035-native-gestures-and-device-apis.md)). `examples/native-todo` uses all of them: swipe to delete or tick a todo, a long-press menu, pull to refresh, and a card to drag on the form tab.

**Swipe actions.** An element with `data-native-swipe` holds the swipe actions of its parent: its links and buttons, at the trailing edge, or with `data-native-swipe="leading"` at the leading edge. Natively the element isn't drawn; a horizontal drag on the row reveals the actions behind it, a tap on one (or a full swipe, for the first) is a click on its element. In a browser the element is ordinary markup: the todo app shows its delete button there, and hides the leading action with `hidden`.

```svelte
<li>
  <button onclick={() => toggle(todo)}>{todo.text}</button>
  <span data-native-swipe>
    <button aria-label="Delete" data-native-icon="trash" data-native-role="destructive" onclick={() => remove(todo)}>×</button>
  </span>
  <span hidden data-native-swipe="leading">
    <button data-native-icon="checkmark" data-native-color="#16a34a" onclick={() => toggle(todo)}>Done</button>
  </span>
</li>
```

An action is labeled by its `aria-label`, else its text; `data-native-icon` names its SF Symbol (a Material icon on Android, see [Icons](#icons)), `data-native-role="destructive"` makes it red (a destructive action slides the row out before its click), `data-native-color` sets its color, and a disabled button is a disabled action. A row shows the icon alone when it is lower than 56 points, as UIKit does. Submit buttons submit their forms: Shelf's list has hidden forms that post to a link's `?/read` and `?/delete` actions.

**Context menus.** An element with `data-native-contextmenu` holds the items of its parent's context menu, which a long press opens: its links and buttons are the items (labeled, with icons and roles as swipe actions), its other text the menu's title. A `<menu hidden data-native-contextmenu>` stays out of the way in a browser. A long press also fires `contextmenu` on an element that listens for it, the event a long press or a right click fires in a browser, with `clientX` and `clientY`; an element with a listener and no items gets the event and a haptic, so an app can show its own menu.

**Pull to refresh.** `onrefresh` on an element gives the nearest scroll view at or above it (an element with `overflow: auto` or `scroll`), or else the page, pull to refresh. The handler may return a promise, or pass one to `event.waitUntil`; the spinner stops when it settles. Browsers never fire `refresh`; the type of `onrefresh` comes with `@ternkit/tern/device` (`import type {} from '@ternkit/tern/device'` if nothing else imports it).

```svelte
<main class="list" onrefresh={() => invalidateAll()}>…</main>
```

**Drags.** `pointerdown`, `pointermove`, `pointerup` and `pointercancel` listeners on an element give it the platform's pan recognizer, which fires them as Pointer Events (`clientX`, `clientY`, `pointerId`, `pointerType: "touch"`, `timeStamp`). `pan` from `@ternkit/tern/device` turns them into a drag with translation and velocity, in a browser too:

```svelte
<script>
  import { pan } from '@ternkit/tern/device';
  let x = $state(0);
</script>
<div style="left: {x}px" use:pan={(e) => (x = e.phase === 'end' ? 0 : e.dx)}>Drag me</div>
```

Each `PanEvent` has `phase` (`start`, `move`, `end`, `cancel`), `x`, `y`, the translation `dx`, `dy` and the velocity `vx`, `vy` in pixels per second over the last 100 ms. `pan` sets `touch-action: none` and captures the pointer in a browser.

| Gesture | iOS | Android | Browser |
|---|---|---|---|
| Swipe actions | A `UIPanGestureRecognizer` on the row, buttons behind it as `UIContextualAction`s look (those exist only for table cells); an impact when a full swipe arms | The row's own touch handling with the touch slop; the `GESTURE_THRESHOLD_ACTIVATE` haptic (Android 14+) when a full swipe arms | The element, as markup |
| Context menu | `UIContextMenuInteraction` with a `UIMenu` (SF Symbols, destructive and disabled items); the row lifts | The floating context menu at the finger (`View.showContextMenu`), after `LONG_PRESS` feedback; destructive items in red | `contextmenu` on right click or long press; the items as markup |
| Pull to refresh | `UIRefreshControl` | A Material circular indicator drawn by the scroll view (no AndroidX) | Not fired |
| Drag | `UIPanGestureRecognizer` → Pointer Events | Touch events → Pointer Events | Pointer Events |

Open swipe actions close when the list scrolls, another row is touched, or the row changes. A scroll view nested in the page takes a pull from its top, rather than the page.

Screenshots: `examples/native-todo/screenshots/gestures-ios-*.png` (`swipe`, `swipe-leading`, `contextmenu`, `refresh`, `drag`) and `gestures-android-*.png`.

## Haptics

`navigator.vibrate(pattern)` vibrates in apps as it does in Android's browsers: Core Haptics plays the pattern on iOS (on an iPhone with haptics; the Simulator plays nothing), `Vibrator` on Android (the build adds the `VIBRATE` permission, granted at install). `navigator.vibrate(0)` or `[]` stops it.

`haptics` from `@ternkit/tern/device` plays the platforms' haptic feedback, which the web has no standard for; in a browser it does nothing:

```svelte
<script>
  import { haptics } from '@ternkit/tern/device';
</script>
<button onclick={() => haptics.impact('light')}>Tap</button>
```

| Call | iOS | Android |
|---|---|---|
| `haptics.impact('light' \| 'medium' \| 'heavy')` (default medium) | `UIImpactFeedbackGenerator` | `KEYBOARD_TAP`, `VIRTUAL_KEY`, `LONG_PRESS` |
| `haptics.selection()` | `UISelectionFeedbackGenerator` | `CLOCK_TICK` |
| `haptics.notification('success' \| 'warning' \| 'error')` (default success) | `UINotificationFeedbackGenerator` | `CONFIRM`, `LONG_PRESS`, `REJECT` |

Android plays them through `View.performHapticFeedback`, which follows the user's touch feedback setting. `native` from the same module is true in the app and false in a browser. Swipe actions and context menus play the platforms' own feedback without any call.

## Device APIs

Apps use the web's own APIs for the device; the host implements them with each platform's system API, so the same component runs in a browser unchanged ([ADR 0035](adr/0035-native-gestures-and-device-apis.md)). They follow the specs' shapes: promises, `GeolocationPositionError` with its codes, and `DOMException`s such as `NotAllowedError` and `AbortError`.

```svelte
<script>
  let where = $state('');
  let photo = $state(null);
  let count = $state(Number(localStorage.getItem('count') ?? 0));

  function locate() {
    navigator.geolocation.getCurrentPosition(
      (p) => (where = `${p.coords.latitude}, ${p.coords.longitude}`),
      (e) => (where = e.code === e.PERMISSION_DENIED ? 'No access' : e.message),
      { enableHighAccuracy: true, timeout: 15000 },
    );
  }
  async function share() {
    try {
      await navigator.share({ title: 'Tern', url: 'https://tern.land' });
    } catch (e) {
      if (e.name !== 'AbortError') throw e; // AbortError: dismissed
    }
  }
  function picked(e) {
    const file = e.currentTarget.files[0];
    if (file) photo = URL.createObjectURL(file);
  }
  async function upload(file) {
    const body = new FormData();
    body.append('photo', file);
    await fetch('/upload', { method: 'POST', body });
  }
</script>

<button onclick={locate}>Where am I?</button> {where}
<button onclick={() => navigator.clipboard.writeText(where)}>Copy</button>
<button onclick={share}>Share</button>
<input type="file" accept="image/*" onchange={picked} />
<input type="file" accept="image/*" capture="environment" onchange={picked} />
{#if photo}<img src={photo} alt="" />{/if}
<button onclick={() => localStorage.setItem('count', String(++count))}>{count}</button>
```

| API | iOS | Android |
|---|---|---|
| `navigator.geolocation`: `getCurrentPosition`, `watchPosition`, `clearWatch`; `enableHighAccuracy`, `timeout`, `maximumAge` | Core Location, When In Use; `kCLLocationAccuracyBest` for high accuracy, else a hundred meters | `LocationManager` (no Play services): every provider that is on (GPS, fused, network), the first fix answers |
| `navigator.clipboard.writeText`, `readText` | `UIPasteboard`; iOS asks before a paste from another app, and a refusal is `NotAllowedError` | `ClipboardManager` |
| `navigator.share({ title, text, url })`, `navigator.canShare` | `UIActivityViewController`; dismissed is `AbortError` | The share sheet (`ACTION_SEND` chooser); without a chosen target, `AbortError` |
| `<input type="file">` with `accept`, `multiple`, `capture` | `PHPickerViewController` for images and videos, the camera (`UIImagePickerController`) for `capture` where there is one, the document picker for other types | The photo picker (`ACTION_PICK_IMAGES`), `ACTION_GET_CONTENT` for other types, the camera app (`ACTION_IMAGE_CAPTURE`) for `capture` |
| `localStorage`, `sessionStorage` | Go: `localStorage.json` in the app's data directory | the same |
| `navigator.onLine`, `online` and `offline` events | `NWPathMonitor` | `ConnectivityManager`'s default network |
| `navigator.language`, `navigator.languages` | `Locale.preferredLanguages` | `LocaleList` |
| `matchMedia(query)` with `matches` and `change` | Go's media queries; `prefers-reduced-motion` from Reduce Motion, `prefers-contrast` from Increase Contrast | `prefers-reduced-motion` when animations are off, `prefers-contrast` from the contrast setting |

**Geolocation.** The first request asks for the permission, as a browser does; a refusal fails every waiting request with code 1 (`PERMISSION_DENIED`). `timeout` runs in JavaScript, as the spec has it; `maximumAge` answers from the last position the app got, or else the platform's last fix. A watch reports each fix until `clearWatch`, and stops with the app.

**Files.** A tap on a file input, on its `<label>`, or `input.click()` opens the picker; the chosen files become the input's `files` (`File` objects with `name`, `type`, `size`, `lastModified`, `arrayBuffer()`, `text()`, `slice()`), then `input` and `change` fire. Canceling fires `cancel`. `bind:files` works. The host copies picked files into the app's cache (emptied at the next launch), and they stay there: JavaScript reads one only when it asks (`arrayBuffer()`, `FileReader`), up to 64 MB. `URL.createObjectURL(file)` is a `file://` URL that `<img>` decodes at about the screen's size, so a 48-megapixel photo doesn't take 200 MB. `FormData` with files posts as `multipart/form-data`, through `fetch` or a form with `enctype="multipart/form-data"`; Go streams the file from disk, so an upload doesn't load it into memory. Only files the user picked can be read or posted. Photos come as JPEG (HEIC is converted, as Safari does); a hidden file input (`hidden`) is the usual way to put the picker behind a styled button, and one styled `opacity: 0` over a drop zone (Tern UI's `FileUpload`) stays invisible and opens the picker when the zone is tapped, as in a browser. `navigator.share` doesn't share files yet (`canShare({ files })` is false).

**Storage.** `localStorage` keeps its strings in `localStorage.json` in the app's data directory, written after each turn of the app's JavaScript (not on each `setItem`) and off the main thread; its quota is 5 million UTF-16 code units, as in browsers, past which `setItem` throws `QuotaExceededError`. `sessionStorage` lasts as long as the process. Keys are readable as properties (`localStorage.count`). An app has one window, so the `storage` event, which reports changes from other windows, never fires.

**Permissions.** The build declares what these APIs need, `location` and `camera`, with default reasons that tern.json can replace or turn off: see [Permissions](#permissions).

Screenshots: `examples/native-todo/screenshots/webapis-ios-*.png` (`geolocation`, `watch`, `clipboard`, `share`, `picker`, `photo`, `storage`) and `webapis-android-*.png` (the same, plus `permission`, `camera`, `camera-photo` and `offline`).

## Notifications and push

Notifications are the web's Notification API, natively too. Push has no service worker natively, so `@ternkit/tern/device` has the closest honest mapping: `pushManager`, shaped like the Push API's `PushManager`, and `notifications`, where the events a service worker would get (`push`, `notificationclick`) arrive in the app. The design and its deviations are in [ADR 0035, milestone 4](adr/0035-native-gestures-and-device-apis.md#milestone-4-notifications-and-push); the server half is package `push` ([Push notifications](push.md)).

```svelte
<script>
  import { notifications, pushManager } from '@ternkit/tern/device';

  let permission = $state(Notification.permission); // default, granted or denied

  async function ask() {
    permission = await Notification.requestPermission();
  }
  function now() {
    const n = new Notification('Todos', { body: '2 offen', tag: 'todos', data: { url: '/todos' } });
    n.onclick = () => console.log('tapped while running');
  }
  async function later() {
    await notifications.schedule({ at: Date.now() + 60_000, title: 'Erinnerung', body: 'Eine Minute ist um', tag: 'later' });
  }
  async function subscribe() {
    const sub = await pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: data.vapidKey });
    await fetch('/push/subscribe', { method: 'POST', body: JSON.stringify(sub) });
  }

  // A tap on any notification, also one that launched the app.
  $effect(() => notifications.on('notificationclick', (e) => console.log(e.url, e.notification.data)));
  // A push while the app runs (iOS shows it as a banner too).
  $effect(() => notifications.on('push', (e) => console.log(e.data?.json())));
</script>
```

| API | iOS | Android |
|---|---|---|
| `Notification.requestPermission()`, `Notification.permission` | `UNUserNotificationCenter`'s authorization (alert, sound, badge) | The `POST_NOTIFICATIONS` runtime permission on Android 13 and later; granted before |
| `new Notification(title, { body, tag, data, silent })`, `close()`, `show`, `click`, `close`, `error` events | A notification request, shown at once, in the foreground too; `tag` is the identifier, so a new one replaces the old | `NotificationManager` with a channel `tern` (high importance), tag as the notification's tag |
| `notifications.schedule({ at, title, body, tag, data, url })`, `scheduled()`, `cancel(tag)` | `UNCalendarNotificationTrigger` | `AlarmManager.setAndAllowWhileIdle`: inexact (it can be minutes late in Doze), and lost at a reboot |
| `notifications.on('notificationclick')` | `UNUserNotificationCenterDelegate`'s response | The notification's `PendingIntent` opens the activity |
| `pushManager.subscribe`, `getSubscription`, `unsubscribe` | APNs: `registerForRemoteNotifications`; the endpoint is `https://api.push.apple.com/3/device/<token>` (`api.sandbox.push.apple.com` for development builds) | [UnifiedPush](https://unifiedpush.org): a distributor app, such as ntfy, gives a Web Push endpoint, and the app's keys decrypt its messages |
| `notifications.on('push')` | The push, in the foreground; in the background iOS shows it | A distributor's message, decrypted in Go; shown when it has a title |

**Options.** `icon` is ignored: both platforms show the app's icon (Android a monochrome one made from it). `requireInteraction`, `actions` and `image` aren't supported.

**Permission.** `Notification.permission` is synchronous, as on the web, and follows the system setting when the app comes back to the front. `new Notification` without permission fires `error`, as browsers do. The build declares the permission (Android's `POST_NOTIFICATIONS`); `"notifications": false` in `mobile.permissions` leaves it out. `pushManager.subscribe` asks for the permission first when it was never asked.

**Taps.** A tap brings the app to the front, or starts it, and fires `notificationclick` with the notification's title, body, tag and `data`, and `url`: the push's `url`, or `data.url` of a notification the app showed. In an app with pages, Tern then navigates to `url` with `goto`, unless a listener called `preventDefault()`. A tap that started the app waits until the first listener; up to five are kept. `onclick` on the `Notification` object fires only while the object still exists, in the same run of the app.

**Push.** Tern's payload is the same JSON on every platform: `{ title, body, tag, url, data }`. Package `push` builds it from a `push.Message` and sends it as APNs' `{"aps": {"alert": …}, "tern": {…}}` or as an encrypted Web Push message; the hosts turn either back into the payload, so `e.data.json()` is the same object everywhere. A push with a title is shown by the system, in the foreground too; a tap on it is a `notificationclick`. A push without a title (data-only) reaches only a running app. `userVisibleOnly` must be true, as in Chrome.

**Turning push on.** `mobile.push` in tern.json:

```json
{ "mobile": { "push": true } }
```

`true` is APNs' development environment; `{ "environment": "production" }` is the one for App Store and TestFlight builds. On iOS the build then adds the `aps-environment` entitlement (in `App.entitlements`), `remote-notification` to `UIBackgroundModes` and `TernPushEnvironment` to the Info.plist; the app's App ID needs the Push Notifications capability. On Android it adds the UnifiedPush receiver and the query for distributors. Without `mobile.push`, local notifications still work and `pushManager.subscribe` rejects with `NotSupportedError`.

**Android without Firebase.** Tern's Android host has no Play services, AndroidX or Gradle, and FCM needs all three (or at least its client library). Push on Android goes through UnifiedPush: the user installs a distributor (ntfy or NextPush, for example), and the app registers with it by plain broadcasts. Its endpoint is a Web Push endpoint, and Tern's subscription has Web Push keys (`p256dh`, `auth`) that live in the app's files; the server encrypts with them, the distributor carries the message, Go decrypts it. One set of VAPID keys covers browsers and Android. Without a distributor, `subscribe` rejects with `NotSupportedError` and says so. An app that needs FCM can register with Firebase in a native module and give the server an FCM endpoint (`https://fcm.googleapis.com/v1/projects/<project>/messages:send#<token>`), which package `push` sends to.

**In a browser.** `Notification` is the browser's own. `pushManager` is the service worker registration's, so it needs a registered service worker (`NotSupportedError` otherwise). `notifications.on` hears what the service worker forwards, and `schedule` rejects with `NotSupportedError`, since the web has no API for it. A service worker that shows pushes and forwards them:

```ts
sw.addEventListener('push', (event) => {
	const msg = event.data?.json() ?? {};
	event.waitUntil(
		sw.registration.showNotification(msg.title, { body: msg.body, tag: msg.tag, data: { ...msg.data, url: msg.url } }).then(async () => {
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

**Testing on the Simulator.** `xcrun simctl push <udid> <bundle id> payload.apns` delivers a push without APNs:

```json
{ "aps": { "alert": { "title": "Neues Todo", "body": "Milch kaufen" } }, "tern": { "url": "/todos", "data": { "tab": "todos" } } }
```

In the foreground it fires `push` and shows the banner; in the background iOS shows it, and a tap opens the app and fires `notificationclick`. Subscribing on the Simulator registers with Apple's sandbox, which needs the network and a team's push capability. On the Android emulator, local notifications and taps work as on a phone; push needs a distributor installed.

Screenshots: `examples/native-todo/screenshots/push-ios-*.png` (`permission`, `local`, `tap`, `foreground`, `background`, `background-tap`, `coldstart`) and `push-android-*.png` (`permission`, `local`, `tap`, `subscribe`).

## Native modules

When an app needs something neither the web's APIs nor `@ternkit/tern/device` cover, it writes a native module: a Go package with the module's logic, plus a little Swift and Java glue that calls the system API on each platform. The logic is written once, in Go, and tested with `go test`; the glue only reads or does what the platform offers and reports back. A module declares the permissions it needs, so the build adds its Info.plist reasons and manifest entries. The design and its alternatives are in [ADR 0035, milestone 3](adr/0035-native-gestures-and-device-apis.md#milestone-3-app-config-permissions-and-native-modules).

From Svelte a module is an object with async functions and events:

```svelte
<script>
  import { nativeModule } from '@ternkit/tern/device';

  const battery = nativeModule('battery');
  let power = $state(null);

  $effect(() => {
    battery.state().then((s) => (power = s));
    return battery.on('change', (s) => (power = s)); // on returns the unlisten function
  });
</script>

{#if power}{power.percent} %{power.charging ? ', charging' : ''}{/if}
```

Each function returns a promise of its Go function's result, and rejects with an `Error` whose `name` is the one the module chose (`TypeError`, `NotAllowedError`, …). `on(event, fn)` listens to an event and returns a function that stops listening. `available` is false in a browser, where every call rejects with `NotSupportedError` and `on` never calls back, so a component that uses a module still renders on the web. The build writes `.tern/native/modules.d.ts` with each module's functions and events typed from its Go signatures; the generated tsconfig includes it, so `battery.state()` is a `Promise<{ level: number; percent: number; charging: boolean; status: string; low: boolean }>` in the editor, and a typo is a type error. Without the generated types, `nativeModule<T>(name)` takes the type as a parameter.

### Write your own module

This walks through `examples/native-todo/native/battery`, a module with a Go part and a part per platform: the battery's level and state, and an event when they change. The glue reports what the platform says; Go turns that into one `State` for both platforms and decides when the battery is low.

**1. The package.** A module is a Go package that exports a `Module`, with the glue in `ios/` and `android/` next to it:

```
native/battery/
  battery.go                 package battery: var Module = &module.Module{...}
  battery_test.go
  ios/BatteryModule.swift    class BatteryModule: TernModule
  android/BatteryModule.java class land.tern.example.BatteryModule extends TernModule
```

It can live in the app's own Go module, as here, or in a module of its own that the app adds with `go get`. Its only Tern dependency is `github.com/Unfield/Tern/mobile/module`, which uses nothing but the standard library.

**2. The Go side.** The `Module` value is the manifest: the name JavaScript uses, the glue classes, the permissions, and a `Setup` that registers functions and events. This is the Tern way to declare things, the same as a web [plugin](guide.md#plugins)'s `kit.Plugin`, whose `Setup` registers routes and hooks: Go code that the compiler checks and that tests can use, not a separate file.

```go
package battery

import (
	"encoding/json"
	"math"

	"github.com/Unfield/Tern/mobile/module"
)

type State struct {
	Level    float64 `json:"level"`   // 0 to 1, or -1 when the phone doesn't say
	Percent  int     `json:"percent"` // -1 when unknown
	Charging bool    `json:"charging"`
	Status   string  `json:"status"` // unknown, unplugged, charging or full
	Low      bool    `json:"low"`    // under 20 percent without a charger
}

// reading is what the glue reports.
type reading struct {
	Level  float64 `json:"level"`
	Status string  `json:"status"`
}

func state(r reading) State { /* clamp, round, decide Charging and Low */ }

var Module = &module.Module{
	Name:    "battery",
	IOS:     module.IOS{Class: "BatteryModule"},
	Android: module.Android{Class: "land.tern.example.BatteryModule"},
	Setup: func(s *module.Setup) {
		s.Func("state", func(c *module.Ctx) (State, error) {
			var r reading
			if err := c.NativeInto(&r, "read"); err != nil { // calls the glue's "read"
				return State{}, err
			}
			return state(r), nil
		})
		s.Event("change", State{})
		s.Handle("change", func(c *module.Ctx, raw json.RawMessage) { // the glue's event
			var r reading
			if json.Unmarshal(raw, &r) == nil {
				c.Emit("change", state(r)) // to JavaScript
			}
		})
	},
}
```

The pieces:

- `s.Func(name, fn)` registers a function. `fn` may take a `*module.Ctx` first, then any number of JSON-decodable parameters (numbers, strings, slices, maps, structs, pointers for values that may be `null`), and returns nothing, a value, an error, or a value and an error. JavaScript's arguments are decoded into the parameters in order; missing ones are zero values, extra ones a `TypeError`. A function runs on its own goroutine, so it may block, on I/O or on the glue. A panic is an error, not a crash.
- Errors: `module.Errorf("NotAllowedError", "…")` rejects the promise with that `name`; any other error is a plain `Error`. Errors from the glue keep the name the glue gave.
- `c.Native(method, args...)` and `c.NativeInto(&out, method, args...)` call the glue's `method` on the main thread and wait for its answer. `c` is a `context.Context` that ends when the app does.
- `s.Event(name, example)` declares an event and the type of its value (for the TypeScript types). `c.Emit(name, value)` sends it to JavaScript's listeners, and does nothing when nobody listens.
- `s.Handle(event, fn)` handles an event the glue emits, in Go; without a handler the glue's events go to JavaScript as they are. `s.OnListen(fn)` hears the first listener of an event arrive and the last one leave, for a module whose Go side watches something itself. The glue hears them too (`listen`).
- `c.DataDir()` is the app's data directory, for a module that keeps files.
- `Permissions` declares what the module needs: `[]module.Permission{{Name: "bluetooth", Reason: "Connects to your scanner.", IOS: "NSBluetoothAlwaysUsageDescription", Android: []string{"android.permission.BLUETOOTH_CONNECT"}}}`. The app can replace the reason or turn it off in `mobile.permissions`, like the built-in ones. `IOS.Info` adds other Info.plist keys (such as `UIBackgroundModes`), `Android.Permissions`, `Android.Manifest` and `Android.Application` other manifest entries.

**3. The Swift glue.** A subclass of `TernModule` (in `mobile/ios/TernNative`) whose `call` answers the Go side's calls on the main thread, through a `TernReply`, once: `reply.value(json)` with a JSON-able value (dictionaries, arrays, strings, numbers, booleans, `nil`) or `reply.fail(name, message)`. A reply may come later, from a callback; it is dropped if the app was reloaded meanwhile.

```swift
import UIKit

final class BatteryModule: TernModule {
    private var observers: [NSObjectProtocol] = []

    override func call(_ method: String, _ args: [Any], _ reply: TernReply) {
        guard method == "read" else { return super.call(method, args, reply) } // NotSupportedError
        UIDevice.current.isBatteryMonitoringEnabled = true
        reply.value(reading())
    }

    /// The first listener of an event, and the last one going.
    override func listen(_ event: String, _ on: Bool) {
        guard event == "change" else { return }
        if !on { return reset() }
        UIDevice.current.isBatteryMonitoringEnabled = true
        for name in [UIDevice.batteryLevelDidChangeNotification, UIDevice.batteryStateDidChangeNotification] {
            observers.append(NotificationCenter.default.addObserver(forName: name, object: nil, queue: .main) { [weak self] _ in
                guard let self else { return }
                self.emit("change", self.reading()) // to Go's handler
            })
        }
    }

    /// A reload or the app's end: stop watching.
    override func reset() {
        observers.forEach(NotificationCenter.default.removeObserver)
        observers.removeAll()
        UIDevice.current.isBatteryMonitoringEnabled = false
    }

    private func reading() -> [String: Any] { /* level and state from UIDevice */ }
}
```

`host` is the `TernHostController`, for a module that presents a view controller. Glue classes are made when first used, one per app.

**4. The Java glue.** The same in Java: a public class with a constructor without arguments that extends `land.tern.host.TernModule`, with `activity` and `host` set. `call` runs on the main thread with the arguments as a `JSONArray`; `Reply.value` takes what `org.json` encodes (`JSONObject`, `JSONArray`, strings, numbers, booleans, `null`); `stop` runs when the activity is destroyed.

```java
package land.tern.example;

public final class BatteryModule extends TernModule {
    private BroadcastReceiver receiver;

    @Override
    public void call(String method, JSONArray args, Reply reply) {
        if (!method.equals("read")) { super.call(method, args, reply); return; }
        // A sticky broadcast: registering without a receiver returns the last one.
        Intent last = activity.registerReceiver(null, new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
        reply.value(reading(last));
    }

    @Override
    public void listen(String event, boolean on) {
        if (!event.equals("change")) return;
        if (on && receiver == null) {
            receiver = new BroadcastReceiver() {
                @Override public void onReceive(Context c, Intent in) { emit("change", reading(in)); }
            };
            activity.registerReceiver(receiver, new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
        } else if (!on) {
            reset();
        }
    }

    @Override public void reset() { if (receiver != null) { activity.unregisterReceiver(receiver); receiver = null; } }
    @Override public void stop() { reset(); }

    private static JSONObject reading(Intent in) { /* EXTRA_LEVEL / EXTRA_SCALE and EXTRA_STATUS */ }
}
```

A module without glue on a platform (or with only a Go part) leaves `IOS.Class` or `Android.Class` empty; its `c.Native` calls then fail with `NotSupportedError`.

**5. Register it.** List the package in tern.json:

```json
{ "mobile": { "modules": ["nativetodo/native/battery"] } }
```

`tern native build` resolves the import paths with `go list` from the app's directory, generates the gomobile package with the modules registered, compiles each module's `ios/` Swift into the Xcode project and its `android/` Java into the APK, adds the permissions and manifest entries, and names the glue classes in the Info.plist (`TernModules`) and the manifest (`land.tern.module.<name>` meta-data). It describes the modules by running a small generated Go program, which checks each `Setup` (a function that can't take JSON, a name used twice) and writes the TypeScript types; a mistake there fails the build with the module's name. `tern native dev` does the same for its dev host: when it starts, it builds the dev host again if the modules or their Go, Swift or Java changed since the last build (restart it after editing a module); the app's own edits still reload in under a second.

**6. Test it.** The Go side is ordinary Go. `module.NewCtx(ctx, name, host)` with a fake `module.Host` (its `Native` answers the glue's calls, `Emit` records events) calls a registered module's functions as the app would:

```go
func TestState(t *testing.T) {
	if got := state(reading{Level: 0.15, Status: "unplugged"}); !got.Low || got.Percent != 15 {
		t.Fatalf("%+v", got)
	}
}
```

`examples/native-todo/core/modules_test.go` runs the Gerät tab's module cards headless in both engines, with the glue faked in Go, and checks they make the same patches.

**How a call travels.** `battery.state()` calls the host function with the module, function and JSON arguments; Go runs the function on a goroutine and settles the promise at the next tick, as `fetch` does. `c.Native` queues a glue call that the next tick turns into a `device` patch (`module`), which the host hands to the glue's `call`; the reply comes back through `Bridge.Answer`, which wakes the waiting goroutine. Glue events come in through `Bridge.Emit`. The same path runs in the compiled release bundle and in QuickJS in the dev host.

### Secure storage

`secureStorage` in `@ternkit/tern/device` keeps small secrets, such as tokens, in the platform's secure store. It is a native module itself (`github.com/Unfield/Tern/mobile/modules/securestorage`), which every app includes:

```js
import { secureStorage } from '@ternkit/tern/device';

await secureStorage.set('token', token);
const token = await secureStorage.get('token'); // string | null
await secureStorage.remove('token');
const keys = await secureStorage.keys();
await secureStorage.clear();
secureStorage.on('change', ({ key, op }) => {}); // op: set, remove or clear
```

| | iOS | Android |
|---|---|---|
| Store | The Keychain: generic passwords of the service `<bundle id>.tern.secure`, readable after the first unlock, on this device only (not in backups to another phone) | `SharedPreferences` (`tern.secure`), each value encrypted with AES-256-GCM by a key in the Android Keystore, which never leaves it |
| After a reinstall | Kept (the Keychain outlives the app) | Gone |

Go checks keys and values before the glue sees them: a key is 1 to 256 characters without control characters, a value at most 64 KB of text (`QuotaExceededError` above). A value the Keystore can't decrypt any more (its key was deleted) reads as `null` and is removed. In a browser every call rejects with `NotSupportedError`: a web app keeps secrets on its server, in a session. The simulator build is signed ad hoc so the Keychain works there.

Screenshots: `examples/native-todo/screenshots/modules-ios-device.png`, `modules-ios-dev.png` (the dev host) and `modules-android-device.png`.

## Tern UI

[Tern UI](ui.md) runs natively unchanged: [examples/ui](../examples/ui), the components' gallery, is also a native app (`go tool tern native dev` in it, `-android` for the emulator), with five tabs from its tern.json and the other pages under More. The audit of every component is in [docs/ui.md](ui.md#native); [ADR 0036](adr/0036-tern-ui-on-tern-native.md) has the reasoning.

Nothing in the hosts knows a component. The renderer implements the DOM the components use, and the layout the CSS:

- **The top layer.** `dialog.showModal()`, `show()`, `close()` and `requestClose()`, the Popover API (`showPopover`, `hidePopover`, `togglePopover`, `popover` and `popovertarget`), and `float()`'s anchoring (`anchorTo` in `@ternkit/tern/ui`'s floating helper) mark elements with `tern-modal`, `tern-popover-open` and `tern-anchor`. After layout, Go turns each into a layer, a `layer` patch:
  - **alert**: a modal `role="alertdialog"` without fields: the system alert. Its title is the element `aria-labelledby` names, its message `aria-describedby`'s, its actions its buttons. A button with `data-native-role="cancel"` is the cancel action, one with `data-native-role="destructive"` or class `danger` destructive, and a disabled one is disabled. Choosing an action clicks its button.
  - **sheet**: any other modal dialog: a bottom sheet (iOS's page sheet with a detent of the content's height; on Android a `Dialog` at the bottom with rounded corners), with the dialog's views in it.
  - **popover**: an open popover with an anchor, placed by Go as `float()` places it in a browser: on its side, aligned, flipped when it doesn't fit and shifted to stay on screen; with `matchWidth`, at least as wide as its anchor (`tern-min-width`). A popover whose anchor is in a sheet shows in the sheet.
  - **fixed**: an element with `position: fixed`, such as the toaster: it stays on screen over the page. On iOS, where the page runs under the bars, it keeps its distance to the nearer edge of the area between them.
- **Closing from the platform.** Swiping a sheet down or tapping outside a popover sends `dismiss`. The renderer does what a browser would: a modal dialog gets `cancel` and then closes, unless the `cancel` event is canceled; a popover gets a `pointerdown` on the document and an Escape `keydown`, then hides. A tooltip (`role="tooltip"`) lets taps through.
- **The DOM.** `classList`, `dataset`, `instanceof` for the element classes, `document.addEventListener`, `window` and `self` as the global object, the constraint validation API (`setCustomValidity`, `validity`, `checkValidity`, `reportValidity`; the native controls show no bubbles), and `scrollTo`/`scrollBy`/`scrollIntoView`, which do nothing yet.
- **The theme.** `@ternkit/tern/ui/theme.css`'s custom properties, `color-mix()` and `oklch()` resolve in the native style pipeline, and its `prefers-color-scheme: dark` rules follow the phone (see [Dark mode](#dark-mode)).
- **Native-only adjustments in markup.** `Dialog` drops its card frame in a sheet with `@media (display-mode: native)`. `CodeEditor` keeps its textarea natively, as it does when CodeMirror can't load.

What isn't mapped: menus stay the component's popover rather than `UIMenu` or `PopupMenu` (their items are markup: checkboxes, radios, separators, shortcuts, submenus); `Tabs` stay the component's segmented tabs rather than `UISegmentedControl`; `Tooltip` and `HoverCard` open on hover and so never open on a phone; toasts are the component's own, as neither platform has an in-app banner.

VoiceOver and TalkBack read the components from their ARIA, as screen readers do in a browser (see [Accessibility](#accessibility)).

## Accessibility

Go computes what a screen reader needs from the markup, and the hosts map it to the platform ([ADR 0037](adr/0037-native-accessibility.md)). Code with correct ARIA for the web is accessible natively; nothing is native-specific.

- **Roles.** Explicit `role`, or the element's implicit one: `button`, `a[href]` (link), `h1`–`h6` (heading, with `aria-level`), `img` (image), checkbox, radio, switch, `progress` and range inputs, text fields and search fields, `select` (combobox), lists and list items, `dialog`, tabs, menus, options, `alert` and `status`. A box with a `click` listener and no role is a button.
- **Names.** `aria-labelledby`, `aria-label`, `<label for>` and a wrapping `<label>`, `alt`, a `legend`, `figcaption` or `caption`, the text of a button, link, tab, option, menu item or heading, then `title`. A control named by its label and itself (`aria-labelledby="label self"`, as a date picker's button) reads the label as its name and what it shows as its value. `aria-describedby`, and `aria-errormessage` when `aria-invalid`, are the hint.
- **States.** `aria-checked` (with mixed), `checked`, `aria-selected` (also on a grid cell around a button), `aria-expanded`, `aria-pressed` (a toggle button), `disabled` and `aria-disabled` (also from a disabled `fieldset`), `aria-invalid`, `required` and `aria-required`, `aria-current`.
- **Values.** Sliders and progress bars read `aria-valuetext` or their value (a progress bar as a percentage) with their range; a slider with `role="slider"` is adjustable: VoiceOver's swipe up and down and TalkBack's scroll actions send the arrow keys a keyboard would, so the component's own key handler moves it. A combobox reads its shown choice.
- **Grouping.** A button, link, heading, list item without controls, or a block of text is read as one element, not span by span. A checkbox or radio button inside its `<label>` is read as the label (Tern UI hides the input and draws its own), and activating the label toggles it, as a click on a label does in a browser. `aria-hidden`, `inert`, decorative images (`alt=""`), a `<label for>` (read as its field's name) and text that names a control through `aria-labelledby` aren't read on their own.
- **Order.** The reading order is the layout's: top to bottom, then left to right, as the platforms sort views.
- **Dialogs.** Sheets and alerts are the platform's presentations, which keep the screen reader inside. A dialog or popover over the page takes the focus when it opens; on iOS a modal one also hides the page and the bars from VoiceOver. Closing one gives the focus back to the element whose tap opened it. VoiceOver's escape gesture closes sheets and dismissable popovers.
- **Focus.** `element.focus()` and `autofocus` (also in a dialog opened with `showModal()`) move VoiceOver's or TalkBack's focus; a text field also gets the keyboard. A tab switch or a pushed screen is announced (`.screenChanged` on iOS, the screen's pane title on Android).
- **Live regions.** `aria-live` (polite, assertive), `role="alert"`, `status` and `log` regions are announced when their text changes: what was added or changed, the whole text with `aria-atomic`. A region's first appearance is silent, except an alert's. Buttons and links in a region (a toast's "Dismiss") aren't read. Tern UI's toasts and `announce()` are read this way.
- **Text size.** The root font size follows the phone's text size (iOS Dynamic Type, Android's font scale), between 0.8 and 2 times the default, so `rem` and `em` sizes scale and `px` sizes don't. A change while the app runs lays every screen out again.
- **Motion and contrast.** `prefers-reduced-motion` follows Reduce Motion (iOS) and the animator duration scale (Android, off means reduce); sheets present without animation on iOS then. `prefers-contrast: more` follows Increase Contrast (iOS, "Darker colors") and Android 14's contrast setting.

A view's spec has `role`, `a11y` (the name), `ax` (flags: element 1, hidden 2, modal 4, checked 8, mixed 16, selected 32, expanded 64, collapsed 128, pressed 256, toggle 512, disabled 1024, invalid 2048, required 4096, current 8192, adjustable 16384, vertical 32768), `lv` (a heading's level), `av` (the value), `ad` (the hint), `ar` ("min max now") and `as` (an item's "position size", "0 size" for a list). `announce` patches carry the text and `polite` or `assertive`; `focus` patches with type `a11y` move only the accessibility focus.

iOS maps these to `UIAccessibilityTraits` (button, link, header, image, selected, not enabled, adjustable, static text, toggle button, updates frequently), `accessibilityValue`, `accessibilityHint`, container types and, on iOS 18, the expanded status. Android uses a `View.AccessibilityDelegate`: class names (`Button`, `ToggleButton`, `CheckBox`, `Switch`, `RadioButton`, `SeekBar`, `ProgressBar`, `Spinner`, `ImageView`, `ActionBar$Tab`, `TabWidget`, `ListView`), checkable and checked, selected, enabled, heading, hint text, state description (mixed, expanded or collapsed, current, required, the value), `RangeInfo`, `CollectionInfo`, `CollectionItemInfo`, scroll actions for sliders and expand or collapse; an element's box keeps its children out of the tree.

A heading's level: iOS has the header trait (VoiceOver's headings rotor), the level as the value ("level 2") and as `accessibilityTextHeadingLevel` on the label; Android's `AccessibilityNodeInfo` has no level, so it is heading with "level 2" in the state description. iOS has no "required" state: "Required" starts the hint. A modal element over the page that isn't a sheet (`aria-modal="true"` on a fixed element) hides the page, the bars and the other layers from VoiceOver (`accessibilityViewIsModal`) and TalkBack (`IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS`). On Android a slider without a native seek bar (Tern UI's range slider) takes TalkBack's set-progress action too, by stepping with arrow keys, and reports its new value; a view TalkBack's focus is on isn't reused for another element while the list scrolls.

Not done yet: a name that comes from another element updates when the named element's own view changes; rotor navigation by landmarks.

The dev hosts' scripts have `ax` (log what VoiceOver or TalkBack reads, in order) and `activate:Label`, `increment:Label` and `decrement:Label` (iOS and Android: what VoiceOver's or TalkBack's actions do), for checks without a screen reader running.

## What is supported

The CSS and HTML are those of [PDF documents](pdf.md), plus the following:

- **Elements.** Block, inline, flex and table layout, lists, `<button>`, `<input>` (text, number, email, url, password, checkbox, radio, range, date, time; hidden inputs take no space), `<textarea>` and `<select>` (see [Controls](#controls)), file inputs (see [Device APIs](#device-apis)), `<img>` (see Images), and `<a href>`, which is a tap target. Other elements lay out like `<div>` or `<span>`. `display: contents` gives an element no box: its children are its parent's (a `<dl>` grid with `<div>` wrappers around each pair).
- **CSS grid.** `display: grid` and `inline-grid` with the layout of [PDF documents](pdf.md#grid): track lists (lengths, percentages, `fr`, `auto`, `min-content`, `max-content`, `minmax()`, `fit-content()`, `repeat()` with a count, `auto-fill` and `auto-fit`), implicit tracks (`grid-auto-rows`, `grid-auto-columns`), auto-placement (`grid-auto-flow` row, column and `dense`), placement by line numbers, `span` and negative lines, `grid-template-areas` with `grid-area: name`, gaps, and the `justify-*`, `align-*` and `place-*` alignment of items and tracks. A grid item that changes lays out its grid again; a grid whose items don't change is reused like any other box. Not supported: subgrid, masonry and named lines (`[name]` in a track list is skipped, and a line named in placement is `auto`).
- **Events.** `onclick` on any element, `oncontextmenu`, `onrefresh` and Pointer Events (see [Gestures](#gestures)), `oninput` and `onchange` on inputs, `onkeydown` with `key: "Enter"` for the return key, `onfocus` and `onblur`, `onsubmit` on forms, and `addEventListener` (for `use:` actions). `element.focus()` gives a field the keyboard. The DOM methods components commonly use work on the native nodes: `querySelector(All)`, `closest`, `matches`, `getAttribute` and friends, `contains`, `requestSubmit`, `reset`.
- **Media queries.** `@media` with `screen`, `min-width`/`max-width`, `min-height`/`max-height`, `orientation`, `pointer: coarse`, `hover: none`, `prefers-color-scheme` (the phone's appearance, see [Dark mode](#dark-mode)), `prefers-reduced-motion` and `prefers-contrast` (the phone's settings, see [Accessibility](#accessibility)) and `display-mode: standalone` match the screen as a phone's browser would. `display-mode: native` matches only in the native app (see [The app's header](#the-apps-header-and-the-navigation-bar)).
- **Colors.** Hex, `rgb()`, `hsl()`, names, `oklch()`, `oklab()` and `color-mix()`, as Tern's UI theme uses them.
- **`bind:`.** `bind:value`, `bind:checked` and `bind:group` work on `<input>`, `<textarea>` and `<select>`. Svelte doesn't allow `bind:` on elements when it compiles for a custom renderer, so the native build rewrites these bindings into an attribute and an event handler before Svelte sees them. The same component keeps real bindings on the web. `bind:this` works as it does on the web. Other bindings, such as `bind:clientWidth`, are rejected.
- **Viewport units.** `vw`, `vh`, `vmin` and `vmax` refer to the safe area of the screen. Use `height: 100vh` on the app's outer element to fill the screen.
- **`overflow`.** An element with `overflow: auto` or `scroll` (also `overflow-x` and `overflow-y`) becomes a `UIScrollView`. In a flex column it shrinks to the space that is left, so `flex: 1; overflow-y: auto` makes a scrolling list under a fixed header. `overflow: hidden` clips its children.
- **Boxes.** Background color, borders (UIKit borders when all sides match, otherwise per side), `border-radius` (per corner, in lengths or percentages) and `opacity`. `box-shadow` draws its largest outer shadow (on Android only under an opaque background and without a positive spread; a view that clips shows none on iOS). A gradient background shows its first color, and a hairline pattern (a color up to 2px, then `transparent`, as grid lines are drawn) shows none.
- **More CSS for components.** `::before` and `::after` with `content`, the state pseudo-classes `:checked`, `:disabled`, `:enabled`, `:open`, `:modal` and `:popover-open`, `translate` and `transform: translate*()`, percentage heights against a definite height, `min()`, `max()` and `clamp()`, `var()` with fallbacks, and `appearance: none` on a `<select>`. An infinite animation whose keyframes rotate the element turns its view natively (a spinner). These are parsed only for apps; PDF output is unchanged.
- **`position`.** `relative` moves the element's view by `top`/`left` (or `bottom`/`right`) after layout; the flow stays as it was. `absolute` takes the element out of the flow and places it against the padding box of its nearest positioned ancestor (or the screen): `top`, `right`, `bottom`, `left`, `inset`, `calc(100% + 6px)` and percentages; without a width it shrinks to its content, with `left` and `right` it stretches. Without offsets on an axis it stays where it would have been: in a flex container, aligned as the container's only item (the search box's icon). `z-index` orders siblings (negative, then the flow, then positioned, then positive), and a positive `z-index` lifts the ancestors that aren't stacking contexts, so a dropdown with `z-index: 50` shows over what follows its field and gets its taps. `pointer-events: none` passes taps through. `fixed` is laid out against the screen and stays there, over the page, as a layer (see [Tern UI](#tern-ui)); `sticky` stays in the flow without sticking. Limits: an absolute element whose containing block is a further ancestor of unknown height can't use that height (`bottom`, percentage `top`), and such subtrees are laid out again on every change; inline boxes have no view of their own, so an absolute element inside one belongs to the nearest block.
- **Inline SVG.** An `<svg>` is a view the size of its `width` and `height` (attributes or CSS, else from `viewBox`), and each shape a `CAShapeLayer`: `path` (all commands, arcs included), `circle`, `ellipse`, `rect` (with `rx`/`ry`), `line`, `polyline`, `polygon` and `g`, with `viewBox` (`preserveAspectRatio` `xMidYMid meet` or `none`), `transform`, and `fill`, `stroke`, `stroke-width`, `stroke-linecap`, `stroke-linejoin`, `fill-rule`, `fill-opacity`, `stroke-opacity` and `opacity` as attributes or CSS, with `currentColor`. Not supported: `<text>`, `<use>`, gradients, patterns, clip paths, masks, markers and dashes.
- **Baselines.** An inline block sits on the baseline of its last line and an inline flex box on its first's, as in browsers, so a button inside a `<form>` lines up with the text beside the form (pages still use the bottom edge). `align-items: baseline` (and `align-self`) in a flex row lines up the items' first baselines, so text of different sizes side by side shares a baseline (Shelf's link titles and their domains); an item without text uses its bottom margin edge. Pages keep the start alignment for it, so PDF output doesn't change.
- **Fonts.** `font-family: system-ui` and `-apple-system` use the system font (SF Pro on iOS) at every weight, in normal and italic. Go measures the text through a CoreText callback in the host, so lines break where UIKit draws them. Other families use the Go fonts, which the host registers. Headless runs without a host measure the system font with the Go fonts.

Not supported yet: sticky positioning, subgrid, transforms other than translations, animations other than rotation, transitions, scrolling from script (`scrollTo` and `scrollBy` do nothing), `<select multiple>` and color inputs. Android has its own list of gaps (see [Android](#android)).

## Incremental layout

Layout keeps each element's box between updates. When an element's attributes, text or children change, `mobile` marks it dirty. The next layout pass lays out again only the dirty elements and their ancestors. Each box remembers its last result for the width it was given, so a clean subtree is reused as it was, and siblings below a changed element are moved, not laid out again. Computed styles are shared between elements that have the same parent style and the same attributes.

Typing in a field on a screen with 1000 rows lays out about 40 µs of work instead of 9 ms. Two things lay out more than the changed element:

- A change that can affect a structural selector (`:nth-child`, `:first-child`, `+`, `~`) or an `<ol>`'s numbering marks the element's siblings dirty too.
- A change to the viewport size lays out everything again.

`TestIncrementalMatchesFull` in `mobile` applies random edits (insert, remove, move, restyle, text, scroll) to a tree and checks after each one that the views match a full layout of the same tree.

## Views and patches

The host's views are nested like the elements. Each view's frame is relative to its parent. Every element that is laid out as a box (block, flex item, table cell, button, input) gets a view. Inline elements such as `<span>` don't: their text runs, underlines and backgrounds become views inside the view of the box that contains them.

A patch is one of the following:

| Patch | Effect |
|---|---|
| `add` | Creates a view under a parent, after a sibling. |
| `set` | Changes a view's properties. |
| `del` | Removes a view and its children. |
| `move` | Moves a view to another position among its siblings. |
| `shift` | Moves a run of siblings by the same offset. |
| `page` | Sets the page size and background, and `n`, the node the page's pull to refresh fires on (0: none). |
| `reset` | Removes every view and screen: a reload in the dev host. The new app opens its screens again. |
| `offset` | Scrolls a scroll view, or the page (no key), after a reload. |
| `screen` | Opens a screen (`s`) for a URL: pushed on the navigation stack. |
| `close` | Closes a screen: popped. |
| `title` | Sets a screen's title (the first `<h1>` on a stack's first screen, else the `<title>`). |
| `bar` | Sets a screen's navigation bar items (`bar`: buttons and menus that tap a node). |
| `tabs` | Shows the tab bar with its tabs (path, title, SF Symbol). |
| `tab` | Shows a tab (the router switched to it). A `screen` patch names its tab. |
| `scheme` | The app's colors are light or dark now (`title`: `light` or `dark`); the bars and controls follow. |
| `url` | A screen shows another URL now (a filter rendered in place). |
| `focus` | Gives a text field the keyboard. |
| `open` | Opens a URL in the system browser. |
| `haptic` | Plays haptic feedback (`title`: `light`, `medium`, `heavy`, `selection`, `success`, `warning`, `error`). |
| `vibrate` | Vibrates in a pattern (`title`: milliseconds on, off, on, …; empty stops). |
| `refreshed` | Ends the pull to refresh that fired on node `n`. |
| `layer` | Shows an element in the top layer (`k` the layer, `n` the element; see [Tern UI](#tern-ui)): `title` is `sheet`, `alert` (`arg`: title, message and actions as JSON), `popover` or `fixed`; `dx`, `dy`, `w` and `h` place it, `type` is `dismiss` (a tap outside closes it) or `pass` (taps go through), `p` a sheet it shows in, `bg` a sheet's background. Sent again when it moves or changes size. |
| `unlayer` | Closes a layer. |

A view's look includes `sh`, a `box-shadow` ("x y blur spread r g b a"), `sp`, the seconds of one turn of a spinner, and `pl`, a `<select>` with `appearance: none` (no chevron). `role`, `a11y`, `ax`, `lv`, `av`, `ad`, `ar` and `as` say what screen readers read (see [Accessibility](#accessibility)).

A view carries its gestures: `sw` (swipe actions) and `cm` (context menu items) as lines of tab-separated fields (see `mobile/gestures.go`), `lp` for a `contextmenu` listener, `pan` for pointer listeners and, on a scroll view, `rf`, the node its pull to refresh fires on.

Every patch of a view names its screen (`s`). Keys are unique across screens.

When a row is deleted from a list of 500, the rows below it don't each get a patch. One `shift` moves them all, and the delete costs about 11 patches in total.

## Long lists

Inside a scroll view, only rows that are visible, plus a margin of one screen height above and below, get views. While the user scrolls, the host reports the scroll offset to Go every quarter screen. Go then adds views for rows that come into view and removes views for rows that have left. A list of 1000 rows has about 210 views, and at most about 320 while scrolling. No attribute or component is needed: any element with `overflow: auto` or `scroll` works this way. The host reuses removed views.

A scroll view that has just appeared (or the page, at start) first gets views only for what is on screen; the margin follows in the next tick, after that frame is committed. Opening a screen then costs what it shows.

Long arrays render progressively. An `{#each}` block over an array of more than 40 items renders its first 20 items in the update that creates it, and the rest after it, 40 per host timer, until it has them all; from then on the block is Svelte's own, and later changes to the array render at once. React Native's `FlatList` does the same with its first rows and its batches. Keys, indices, bindings and `{:else}` are unchanged, since the block sees a prefix of the array, but code that counts the rendered rows right after the block appears sees only the first ones. Blocks with `animate:` and blocks inside a `<select>` render everything at once. This is done by the native build resolving `svelte/internal/client` to `@ternkit/tern/native`'s `each.ts`, which wraps Svelte's `each`.

The iOS host runs ticks (timers, responses, the rest of a list) when the main run loop is about to sleep, after Core Animation committed the frame: work queued for later, such as `setTimeout(fn, 0)`, never holds back the frame of the event that queued it. On Android, ticks are messages on the main looper, and frames go first there anyway.

## Numbers

A comparison with React Native on the same app, measured the same way on the iOS Simulator and the Android emulator, is in [native-vs-react-native.md](native-vs-react-native.md).

### Development

Save to visible in `tern native dev` on the iOS Simulator (M4 Mac, native-todo, from the start of Vite's build to the views on screen): 55–90 ms. Vite's build takes 25–40 ms; in the app, fetching the bundle (230 KB, plus its source map) takes 5–12 ms, starting QuickJS and mounting 15–30 ms, and replacing the views 5–10 ms. The first start of `tern native dev` with a built dev host takes a few seconds; building the dev host takes 10–20 s with Go's build cache warm, a few minutes cold.

The bundle in QuickJS compared with compiled Go, headless on the M4 (`go test -bench Engines ./core` in examples/native-todo, layout included):

| | Compiled Go | QuickJS |
|---|---|---|
| Tick a todo in a list of 500 | 0.22 ms | 1.6 ms |
| Type in the field on the 1000-row screen | 0.04 ms | 0.09 ms |
| Mount 500 todos | 5.2 ms | 50 ms |

### Release

These numbers come from `examples/native-todo`. The todo screen has 500 todos and the list screen has 1000 rows. "Before" means layout from scratch on every change, which is what Phase 0 did; `go run ./cmd/headless -full` measures it.

Headless on an M4 Mac (`go run ./cmd/headless -n 500`):

| | Before | Now |
|---|---|---|
| Toggle a todo | 8.5 ms | 0.77 ms |
| Type in the todo field | 15 ms | 0.12 ms |
| Add a todo | 10.7 ms | 3.0 ms |
| Delete the first todo | 12.4 ms (1310 patches in Phase 0) | 4.5 ms, 11 patches |
| Type in the field on the 1000-row screen | 9.7 ms | 0.12 ms |
| Tick a row on the 1000-row screen | 10.9 ms | 0.93 ms |
| Scroll the 1000 rows by 120 pt | | 0.05 ms, about 20 patches |
| Mount 500 todos | 47 ms | 56 ms (JS 41 ms) |

iOS Simulator (iPhone 17, Release build, `-bench`):

| | |
|---|---|
| First frame | 350–430 ms after process start (3 and 500 todos) |
| Memory | 24 MB (3 todos), 66 MB (500 todos), 119 MB with the 1000-row screen open |
| Type on the 1000-row screen | 0.47 ms in Go, 0.69 ms with UIKit |
| Delete the first of 500 todos | 4.6 ms in Go, 12 patches |
| Scroll the 1000 rows top to bottom and back in 8 s | 480 frames at 60 Hz, 0 dropped |

The simulator runs at 60 Hz, so it can't show whether scrolling holds 120 Hz on ProMotion. Device numbers (iPhone 15 Pro) for this milestone are still to be measured; `examples/native-todo/SPIKE.md` says how.

Most of the remaining time when a list is mounted or filtered is Svelte's own work running as compiled Go (the "js" column). For example, showing all 500 todos again after filtering spends 14 ms of its 21 ms there.

### Milestone 3 (navigation, data, Shelf)

iOS Simulator (iPhone 17, Release, M4 Mac; warm starts):

| | |
|---|---|
| native-todo: first frame after process start (3 todos) | 338–347 ms |
| Shelf: first screen after process start, including the server's redirect and the sign-in page's data (two requests to the local server) | 339–372 ms (430 ms once) |
| native-todo `-bench`: type on the 1000-row screen | 0.47 ms median in Go (3.6 ms max), 0.72 ms with UIKit |
| native-todo `-bench`: scroll the 1000 rows down and up in 8 s | 480 frames at 60 Hz, 0 dropped, at most 364 views, 1.8 ms work per frame (median) |

iPhone 15 Pro (Release build of native-todo, `-bench`, unlocked, 15 December 2026):

| | |
|---|---|
| Launch to first frame | 108 ms (3 todos, 20 MB); 163 ms with the 1000-row props (71 MB) |
| Type on the 1000-row screen | 0.60 ms median in Go (5.5 ms max), 0.94 ms with UIKit (6.6 ms max) |
| Tick a row | 1.85 ms median in Go (5.2 ms max) |
| Toggle a todo / delete the first | 1.09 ms / 5.9 ms median in Go |
| Scroll the 1000 rows down and up in 8 s | 960 frames at 120 Hz, 0 dropped, worst frame 8.37 ms (refresh 8.34 ms), at most 353 views |
| Memory after the bench | 143 MB |

The gates hold on the device: launch under 400 ms, typing under 4 ms (median; single keystrokes reach 5.5 ms), and 120 Hz scrolling without a dropped frame. Memory is the number to watch.

### Phase 2, milestone 1 (memory)

Where the 1000-row app's memory went: almost all of it is Go's heap (live objects, plus garbage and freed spans that Go hadn't returned to the system); UIKit's views are a small part, as windowing keeps about 360 of them. On the Go side the biggest items were a copy of a flex item's computed style (about 1 KB) per row, a 312-byte drawing record embedded in every frame child, maps per box, 192-byte JavaScript objects, the renderer's per-node objects and per-operation arrays, and substrings that kept the operations' JSON alive. What changed: flex items and anonymous blocks share their derived styles, frames share their paint (`Look`), memos are small slices, JS objects are 128 bytes and grow their slots by what their shape needs, class constructors make their body function once, the renderer sends one flat array of operations and keeps rare node fields on the prototype, the bundle drops Svelte's dev-only code, and a bridge runs Go's GC at `GOGC=50`, turns the heap profiler off and returns freed memory to iOS a moment after a call that allocated a lot (`Bridge.Memory` reports the heap). `TestMemory` in native-todo keeps the 1000-row screen under 30 MB of Go heap (21 MB now).

| native-todo, 1000-row screen | Before | After |
|---|---|---|
| Go heap, live, after opening the rows (headless, M4) | 51.7 MB | 24.9 MB |
| Go spans in use / process `Sys` (headless) | 85.5 / 129–154 MB | 36.6 / 68–81 MB |
| Simulator (Release), footprint at first frame | 70.0 MB | 48.2 MB |
| Simulator, rows open | 146.2 MB | 70.0 MB |
| Simulator, after the bench / 2 s later | 155.7 MB / – | 74.4 MB / 65.0 MB |
| Open the 1000 rows (headless) | 71 ms | 55 ms |

Typing (0.10 ms headless, 0.43 ms median on the Simulator), ticking (0.83 ms headless) and scrolling (480 frames, 0 dropped) are as fast as before. The phone reported itself as unavailable to `devicectl` during this milestone, so there is no device number yet. On the device the bench measured 143 MB before. If the Simulator-to-device ratio from Phase 1 holds (0.92), the device lands at 60–68 MB after the bench, around the 60 MB target.

### Phase 2, milestone 2 (dark mode, tabs, bar items, controls)

native-todo's bench on the Simulator (Release, iPhone 17 simulator), after milestone 2: first frame 383 ms after process start, 48.2 MB at the first frame, 72.5 MB with the 1000 rows open, 77.0 MB after the bench and 65.3 MB two seconds later (milestone 1: 74.4 and 65.0 MB). Typing on the rows screen 0.43 ms median in Go (0.66 ms with the patches applied), ticking 1.45 ms, scrolling 42,242 points in 8 s with 480 frames, 0 dropped, 1.7 ms work per frame. The app now has a third tab with the form controls, which it doesn't show during the bench. The iPhone 15 Pro was unavailable to `devicectl` again, so there are no device numbers.

### Phase 2, milestone 3 (Android)

native-todo's bench in the Android emulator (`tern36`: Android 16, API 36, arm64, Pixel 8 profile, 60 Hz, on an Apple silicon MacBook Air), release APK, `--es args -bench`, three warm runs:

| | Android emulator | iOS Simulator (milestone 2) |
|---|---|---|
| First frame after process start (500 todos) | 187–218 ms | 383 ms |
| Typing on the 1000-row screen, Go (median / max) | 0.48–0.62 / 2.5–5.0 ms | 0.43 ms median |
| Typing, with the patches applied (median) | 0.93–1.17 ms | 0.66 ms |
| Ticking a row, Go (median) | 1.31–1.46 ms | 1.45 ms |
| Toggling a todo, Go (median, 500 todos) | 0.80–1.27 ms | |
| Deleting the first of 500 todos, Go (median) | 5.2–5.8 ms | |
| Opening the 1000 rows, Go | 125 ms | |
| Scroll the 1000 rows down and up in 8 s | 481 frames at 60 Hz, 0 dropped, 0.7–0.8 ms work per frame (median), at most 347 views | 480 frames at 60 Hz, 0 dropped, 1.7 ms |
| Memory at the first frame | 62–64 MB PSS | 48.2 MB footprint |
| Memory with the 1000 rows open | 95 MB PSS | 72.5 MB |
| Memory after the bench | 99–103 MB PSS | 77.0 MB |
| Memory 2 s after the bench | 99–101 MB PSS | 65.3 MB |

The Go side is the same code, and its numbers are close to the Simulator's. Memory is not comparable one to one: PSS counts the app's share of the Android runtime and the zygote's memory, which every app carries, and iOS's footprint counts different things. Go's own heap after the bench is 35–42 MB (`Memory()`), 25 MB of it live. Unlike on iOS, PSS doesn't drop two seconds after the bench: Go returns memory to the OS, but the Java heap of the views and their drawables stays until Android collects it. The emulator is not a phone; there are no Android device numbers yet.

### Polish: Android memory and deleting in long lists

Why Android's PSS didn't drop after the bench: Go returns freed heap pages with `MADV_FREE` when `GOOS` is `android` (its `MADV_DONTNEED` default covers only `linux`), and the kernel takes such pages back only under memory pressure, so they kept counting to the app's PSS (about 11 MB of `LazyFree` in `smaps` after the bench). Android builds now link `madvdontneed=1` as the binary's default `GODEBUG`. The hosts also give memory back when the system asks: Android's `onTrimMemory` drops the views kept for reuse and returns the Go heap's free memory, iOS's `didReceiveMemoryWarning` does the latter. native-todo in the emulator (`tern36`), release APK, `-bench`, three runs each:

| | Before | After |
|---|---|---|
| Memory with the 1000 rows open | 77–78 MB PSS | 76–77 MB PSS |
| Memory after the bench | 102–107 MB PSS | 95–108 MB PSS |
| Memory 2 s after the bench | 96–102 MB PSS | 85–96 MB PSS |
| Go heap 2 s after the bench (live / kept) | 25.9 / 37–39 MB | 25.9 / 37–39 MB |

What is left is mostly the same as on iOS: about 26 MB of live Go heap for the 1000-row screen and 18 MB of mapped code (`libgojni.so`), plus Android's own native heap (about 26 MB after scrolling: render nodes and text layouts of up to 350 views) and the Java heap (5 MB).

Deleting a todo from 500 is almost all JavaScript: Svelte's `splice` through the `$state` proxy (a `has`, `get` and `set` trap for each of the 499 todos after it) and the effects and deriveds it reruns; layout and diffing take 0.1 ms. Svelte's dependency tracking searches arrays of up to a thousand signals with `includes` once for each signal (`update_reaction`, `prune_edges`), which made `Array.prototype.includes` the single hottest function. It now compares an object with the elements' two machine words, four elements a step (2.8 times faster on 1000 elements). Headless on an M4 (`BenchmarkDelete500`, count 5): the delete takes 3.13 ms instead of 3.54 ms; Type1000, Toggle500, Scroll1000 and MountTodos are unchanged, MountRows and OpenRows 3% faster. In the emulator the delete's Go time is 4.4–6.1 ms (median of five, three runs) before and after: the emulator's noise is larger than the gain. The rest is the cost of each trap call in the compiled engine.

### Faster compiled JavaScript

Profiling the delete (`go test -bench Delete500 -cpuprofile`, the delete step labeled with `pprof.Do`) showed where a delete's 3.1 ms went: about 48,000 JavaScript calls at 16 ns each before the callee did anything, 82,000 property reads through the inline caches at 8 ns, 5,000 proxy traps that looked their handler up by name, 33,000 allocations (a quarter of them boxing Svelte's flag numbers after `ToInt32` went through `math.Mod`, more for array iterator results, the keys of moved elements, and `Map`'s Go map growing), and `includes`/`indexOf` scanning Svelte's reaction arrays (0.2 ms). What changed, all generic:

- Calls copy their arguments to the realm's stack without `append`'s checks (16 to 8 ns for a call), and `fn.call(this, …)` calls `fn` without `Function.prototype.call`'s own frame (Svelte calls `includes` and `indexOf` that way).
- `GetIC` and `SetIC` answer an own data property themselves (8 to 1.7 ns) and keep a second shape for sites that see two kinds of objects (Svelte's sources and deriveds); a method one prototype up is found without walking the chain; fresh arrays and objects without own properties are cached by their prototype's root shape; proxies go straight to their trap, and the trap's lookup on the handler is cached.
- `js.Box` gives small integers from a table and other numbers from a 4096-entry cache of immutable boxes, so most numbers box without allocating; `ToInt32` and the bitwise operators take int32s directly, `%` of integers skips `fmod`, `++`/`--` box once, and `typeof` returns a preallocated string.
- The compiler emits direct checks for comparisons with literals (`=== null`, `=== undefined`, `== null`, numbers, strings, booleans, `typeof x === "…"`), `(a & b) === n` and `if (a & b)`, and makes object literals with a cached shape and inline slots.
- `Map` and `Set` are an insertion-ordered table with open addressing (entries in a slice, a hash table of indices, tombstones compacted when it grows); `for…of` over them and over arrays steps without result objects, and built-in iterators share one `next` on their prototype.

`internal/native/testdata/conformance/fast_paths.js` checks each of these against Node: comparisons with every kind of value, int32 edges, `-0` from `%`, shapes that change under a cache, replaced prototype methods and a replaced `Function.prototype.call`, proxy handlers that change, iterators with a replaced `next`, and `Map`/`Set` with `NaN`, `-0`, deletes, iteration while changing and 900 entries.

Headless on an M4 (`go test -bench . ./core` in examples/native-todo, five alternating runs of main and the change, medians):

| | Before | After | Allocations before / after |
|---|---|---|---|
| Delete the first of 500 todos (the delete step) | 3.12 ms | 1.87 ms | 33,374 / 10,176 per run |
| Delete500 (delete, add again, layout) | 4.79 ms | 2.98 ms | |
| Type1000 | 104 µs | 63 µs | 1,467 / 368 |
| Toggle500 | 413 µs | 272 µs | 3,688 / 1,992 |
| Scroll1000 | 22.1 µs | 22.0 µs | 174 / 174 |
| MountTodos | 2.30 ms | 2.07 ms | 31,681 / 26,689 |
| MountRows | 88.4 ms | 67.5 ms | 803k / 576k |
| OpenRows | 159 ms | 128 ms | 1.48M / 1.15M |

On the iOS Simulator ("Tern Native Spike", Release, `-bench`, five alternating runs each) the delete's Go time is 2.28–2.42 ms instead of 3.37–3.75 ms (one run of main at 11.6 ms left out), ticking a row 0.50–0.54 ms instead of 0.76–0.84 ms and typing 0.10 ms instead of 0.14–0.15 ms. In the Android emulator (`tern36`, release APK) the delete takes 2.55–3.04 ms instead of 3.57–4.89 ms, toggling a todo 0.67–0.77 ms instead of 0.81–1.08 ms.

The delete is 1.7 times faster, not 2. What is left is Svelte's own work, now at close to the engine's floor per operation: the `splice` through the `$state` proxy runs a `has`, `get` and `set` trap for each of the 499 todos after the deleted one, and each `set` updates a source, which reruns the row's effects and their dependency tracking. Of the delete's CPU time, entering and leaving calls is 18%, the inline caches themselves 10%, scanning the reaction arrays with `includes` and `indexOf` 13% and `Map` lookups 7%; Svelte makes about 440 new source objects per delete for the indices that move; and Go's garbage collector costs about 5% (the delete is that much faster with `GOGC=off`). Making calls cheaper still would need the compiler to call known functions directly instead of through `invoke`, which is a larger change.

### Calls, built-in methods and caches

A second round, guided by a yardstick against Hermes on the same bundle (`bench/hermes-yardstick`, which has the details and the numbers after each change):

- `invoke` has no `defer` and no atomic load: an interrupt is checked on a fuel counter every 1024 calls (and at the depth limit), and `Try`, promise jobs and generators restore the call stack themselves when a panic passes through them.
- The compiler calls top-level functions that nothing assigns as Go methods, with fixed parameters, when they don't use `arguments`, `new.target`, `yield` or `await`.
- A method call finds `Array.prototype.includes`, `indexOf`, `push`, `splice` and `Map`/`Set` `get`, `set`, `has`, `add` and `delete` after the receiver's shape check and calls them directly; a method replaced on the prototype or the object, a proxy or a subclass with its own method takes the normal path.
- Property caches keep the slot where an own property was found (objects built alike keep it, whatever is added after it) and up to four receiver shapes for a prototype property. `Object.prototype`, `Function.prototype`, `String.prototype` and the iterator prototypes had dictionary shapes since setup, which no cache keeps; they don't any more.
- The renderer marks only the removed node of a removed subtree, not every node in it.

Headless on an M4 (`go test -bench . ./core` in examples/native-todo, count 6, medians, JavaScript of the step): deleting the first of 500 todos 1.38 ms instead of 1.77 ms, opening the 1000-row screen 2.5 ms instead of 5.2 ms, ticking a todo 165 µs instead of 186 µs, rendering the rest of the 1000 rows 52.5 ms instead of 61.1 ms with layout. Server-side rendering with the same runtime is 2–5% faster (`benchmarks/vs-sveltekit/tern`). `internal/native/testdata/conformance/calls.js` checks the new paths against Node: exceptions and `finally` through calls, deep recursion, generators resumed deeper in the stack, direct calls with `this`, defaults, rest, `arguments`, shadowing and reassignment, built-ins replaced before and during a loop, proxies, subclasses, getters, and caches over many shapes; `native/js` tests that an interrupt fires in a tight loop and in deep recursion.

## Tests

Everything runs headless with `go test`. No simulator is needed.

- `mobile`: random edits compared with a full layout, deleting the first of 500 rows (at most 6 patches besides the deleted row's), windowing a 1000-row list while scrolling, and the operation parser.
- `internal/layout` and `pdf`: the layouter's tests. `pdf` produces the same files it did before the layout was moved out of it.
- `examples/native-todo/core`: the app's flow through the compiled bundle (add with `bind:value`, toggle, filter, delete, the 1000-row screen, typing, ticking), plus benchmarks (`go test -bench . ./core`).
- `examples/native-todo/core`: the same steps with the compiled bundle and with the bundle in QuickJS make the same patches (`TestEnginesMatch`), and the app keeps a bounded number of nodes while todos come and go (`TestNodesBounded`). `make test` and CI run them.
- `mobile`: `Bridge.Reload` with a reset, scroll offsets kept and a failing bundle that leaves the old app running.
- `mobile/dev`: the QuickJS engine, errors mapped through a source map, and the dev protocol end to end (start, change notification, reload, failed build, reload report).
- `internal/nativeapp`: the generated go.mod, gomobile package and project.yml against golden files, the dev host's package compiled against Tern, and tern.json's `mobile` section.
- `packages/tern/src/native/bind.test.ts`: the `bind:` rewrite, including a component compiled for both the web and native, and its source map. `compat.test.ts`: the compatibility rewrites, and that their result compiles for the native renderer.
- `internal/layout`: `position` (relative, absolute against a positioned ancestor, the static position in flex and block containers, shrink-to-fit, `calc(100% + …)`, absolute inside inline elements, fixed and sticky, z-index order and lifting, `pointer-events`, incremental layout equal to a full one), grid centering, inline-flex baselines, inline SVG (sizes, `viewBox`, CSS against attributes, inheritance through `g`, path data with arcs and smooth curves, transforms), `display-mode: native`, frames that share their look and fit in 128 bytes. `mobile`: SVG shape views and a positioned icon in front of its input (`TestSVGViews`), flat operations and trimming (`TestParseFlatOps`, `TestTrim`).
- `mobile`: the host function's HTTP (methods, headers, bodies, relative URLs, redirects followed and manual, refused schemes, connection errors) and timers against an `httptest` server (`TestHostHTTP`, `TestHostTimers`), cookies that persist across jars and go when the server clears them (`TestCookiesPersist`), image views (sizes from attributes and CSS, URLs, `object-fit`, `alt`) and link taps (`TestImageViews`), and screens: opening, titles, focus, URL changes, external URLs, navigation state and closing (`TestScreens`).
- `examples/native-todo/core`: a `fetch` and a timer in both engines make the same patches (`TestEnginesFetchAndTimers`).
- `examples/shelf`: the router, page data, actions, back with reloading, a hot reload that keeps the stack, sign-in and kept cookies, end to end against the app's server (`TestNative`, see Shelf, natively). It isn't part of `make test`: Shelf's tests need `go tool tern build` first.
- `internal/layout`: intrinsic widths with a percentage `max-width`, and a single-line flex container that fills its `min-height`.
- `internal/layout`: `align-items: baseline` in live layout with text of different sizes (`TestFlexBaseline`; the `pdf` tests show pages unchanged); `prefers-color-scheme` against `Media.Dark` (`TestDarkMedia`).
- `internal/layout`: CSS grid (`TestGrid*` in `grid_test.go`): track sizing with fixed, `fr`, intrinsic and percentage tracks, `fr` against min-content, spanning items, placement and auto-placement, implicit tracks, areas, alignment, `auto-fill` and `auto-fit`, grid in flex and flex in grid, a grid laid out again after a change (`TestGridIncremental`), and pages (`TestGridPages`); `display: contents` (`TestDisplayContents`).
- `mobile`: the large-title rule, `<title>` on pushed screens and the `<h1>` not drawn (`TestLargeTitle`), bar items, leading items, menus with icons and titles, and taps (`TestBarItems`), tabs, the screen's tab and navigation state per tab (`TestTabs`), dark mode switching the styles and making a `scheme` patch, and pages without dark styles staying light (`TestDark`), the controls' views (`TestControls`, `TestSelectDefault`).
- `examples/native-todo/core`: the form tab through the compiled bundle: a select, a growing textarea, a range, a switch, a checkbox and a date, each with its binding (`TestForm`).
- `mobile`: swipe actions and context menu items from markup, their labels, icons, roles and colors, updates and removal (`TestSwipeAndMenu`), pull to refresh on a list and on the page and the `refreshed` patch (`TestRefresh`), haptic and vibrate patches and the long-press and drag flags (`TestFeedback`).
- `examples/native-todo/core`: the gestures through both engines: swipe actions, ticking with a success haptic, the context menu's items and "Nach oben", deleting through the swipe action, pull to refresh ending after the app's promise, and the drag card's Pointer Events with its velocity (`TestGestures`). `packages/tern/src/native/renderer.test.ts`: `refresh` with a promise and `waitUntil`, listener operations, haptics and `navigator.vibrate`, and `pan`.
- `examples/shelf`: `TestNative` also marks a link read and deletes one through their swipe actions.
- `internal/nativeapp`: store builds. `ExportOptions.plist` for automatic and manual signing and the privacy manifest against golden files; the signing checks against fake keychains and profiles (every error lists what is there); provisioning profiles and identities parsed; the App Bundle's layout, `BundleConfig.pb` and `native.pb` byte for byte, and its manifest read back; with the Android SDK, aapt2's proto output bundled, a keystore made with `keytool`, checked (right and wrong password and alias) and the bundle signed with `jarsigner` (`TestAABWithSDK`); the upload key's settings, whose password never prints; 16 KB pages and dev code in binaries; the store checks (`TestStoreChecks`, `TestStoreChecksAndroid`, `TestIconChecks`); and `submit` against fake Google and App Store Connect servers: the JWTs' claims and signatures, the edit's requests in order, the uploaded bytes, a refused step that deletes the edit, altool's arguments with the key as a file, and dry runs that send nothing (`TestSubmitPlay`, `TestSubmitASC`).
- `mobile`: the top layer: a fixed element, an alert's title, message and actions with their roles, closing it, a sheet's size and background, a popover next to its anchor that closes on a tap outside (`TestLayers`), and the document element (`TestDocumentElement`). `internal/layout`: `box-shadow` and `appearance: none` (`TestLiveShadowAppearance`). `internal/native`: number literals beyond a double's range (`TestNumberLiteralOverflow`). `packages/tern/src/native/renderer.test.ts`: dialogs and popovers, `cancel` and `dismiss`, anchoring, `classList`, `dataset`, `instanceof`, constraint validation and the scrolling methods.
- `examples/ui`: the gallery natively, against its server (`TestNative`): sheets, the system alert and its toast, a sheet with a field, a menu with its shadow, the combobox list as wide as its field, the calendar, the sign-up form's Go action, and every page under More. With the bundle compiled to Go (`go tool tern native bundle -o internal/nativebundle`, then `go test -tags nativebundle -run TestEnginesMatch .`), the compiled bundle and QuickJS make the same patches over the whole flow.
- `examples/shelf`: `TestNative` covers the tabs (the search tab opening on first show, switching back after a search, a reload keeping both stacks), the large title, the account menu in the bar and "Sign out" through it, and the add form emptied after saving.
- `mobile`: accessibility from markup (`TestAccessibility`, `TestAccessibilityLabels`): implicit and explicit roles, names from `aria-labelledby`, `aria-label`, labels, `alt` and content, states, heading levels, values and ranges, list positions, grouping, hidden content, a label read as its checkbox or radio button, and a control named by its label and itself; changes of state making only that view's patch (`TestAccessibilityUpdates`); live regions announcing added and changed text, atomic regions, alerts and not a toast's button (`TestLiveRegions`); a dialog taking the focus and giving it back to its opener (`TestLayerFocus`); the text size scaling `rem` and not `px`, capped, and a runtime change (`TestPreferences`). `packages/tern/src/native/renderer.test.ts`: `autofocus` in a modal dialog, a label's click toggling its checkbox.
