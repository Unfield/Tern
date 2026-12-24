# Stable API

Tern Native is experimental today. This page says what its 1.0 will cover under [semantic versioning](../stability.md), what stays internal, and what was renamed or removed on the way. It is the result of the API review of [step 6 of the roadmap](roadmap.md#6-stability-done-except-the-label).

From 1.0, what this page lists as **stable** follows Tern's [stability policy](../stability.md): no minor or patch release breaks it, and a removal is first marked deprecated for at least one minor release, with the replacement named. What it lists as **internal** may change in any release. Anything this page doesn't list is internal.

Until 1.0, the stable parts change only with a deprecated alias where an app might use the old name, and every change is in the [changelog](../../CHANGELOG.md) and the [upgrade guide](upgrading.md).

## What counts as a breaking change

- **Breaking:** removing or renaming a tern.json key, a command, a flag, an exported name, a data attribute or a header; changing what a valid value means; making a valid config or call an error; raising the lowest supported iOS or Android version outside the [policy](platforms.md#supported-versions).
- **Not breaking:** adding keys, flags, functions, events, fields of a crash report or of a JSON value; supporting more CSS or more of the web's APIs; layout, look and motion that come closer to a browser's or to the platform's (a bug fix, even when a screen changes); new checks in `tern native doctor` (it reports, it doesn't build); error messages, log lines and the commands' printed output (exit codes are stable).

Layout follows CSS. When Tern Native lays out a page differently from a browser, the browser is right, and the fix ships in a minor or patch release.

## tern.json: the `mobile` section

Every key of [App config](app-config.md) is stable, with its defaults and checks:

| Keys | Decision |
|---|---|
| `name`, `bundleId`, `entry`, `props`, `server`, `version`, `build` | Keep. |
| `icon` (a path, or `image`, `background`, `dark`, `tinted`, `monochrome` and `small`), `splash` (`background`, `darkBackground`, `image`, `imageWidth`), `orientation`, `dir` | Keep. |
| `appearance` (`system`, `dark`, `light`), `tint`, `navbar` (`visible`, `inline`, `hidden`, `transparent`), `locales` | Keep. |
| `tabs` (`path`, `title`, `icon`), `offlineBanner`, `crashReports` | Keep. |
| `permissions` with the built-in `location`, `camera` and `notifications`, and modules' names | Keep. |
| `modules`, `scheme`, `links`, `push` (`true`, or `environment` and `serviceExtension`) | Keep. |
| `ios.team`, `ios.deploymentTarget`, `ios.sources`, `ios.info`, `ios.privacy` (`accessedAPIs`, `collectedDataTypes`, `tracking`, `trackingDomains`) | Keep. `deploymentTarget` below 17.0 is now an error: the host is built and tested for iOS 17 and later. |
| `android.applicationId`, `android.versionCode`, `android.certFingerprints`, `android.sources`, `android.permissions`, `android.exactAlarms`, `android.manifest`, `android.application` | Keep. |

The Info.plist keys Tern writes itself, and refuses in `ios.info`, are stable as a list; their values (`TernSetup`, `TernModules`, `TernDevURL`, `TernPushEnvironment`) are internal, as is the manifest's `land.tern.module.<name>` meta-data.

## The `tern native` command

Every command and flag in the [CLI reference](cli.md) is stable: `dev`, `build`, `doctor`, `submit`, `keystore`, `bundle` and `test`, their flags and defaults, the environment variables, the exit codes (0, 1, and 2 for usage errors) and the output paths under `dist/`. A test in `cmd/tern` checks that the reference lists exactly the flags each command's `-h` prints.

| Item | Decision |
|---|---|
| `tern native keystore -alias` | Renamed `-key-alias`, as `tern native build -key-alias` and `TERN_ANDROID_KEY_ALIAS` name it. `-alias` works with a warning until 1.0. |
| `tern native dev -device id` and `tern native build -device` | Kept as they are: both mean "an iPhone, not the Simulator"; `dev` needs to know which one, `build` doesn't. |
| The `tests/native/*.txt` script steps of `tern native test` | Stable (the table in [Host tests](development.md#host-tests)). The way they reach the host, `-TernScript`, is internal. |
| `.tern/native/` (generated projects, the gomobile package, `modules.d.ts`, the bundle) | Internal: regenerated on every build. Keep `.tern/` in `.gitignore`. |
| `tern native bundle -o dir` | The command is stable; the generated package's API (`New`, `CSS`) is the internal `mobile` package's, see below. |

## Markup and CSS

| Item | Decision |
|---|---|
| `data-native-bar`, with `leading` and `menu` | Keep ([Navigation bar items](navigation.md#navigation-bar-items)). |
| `data-native-tabs="hidden"` | Keep ([Hiding the tab bar](navigation.md#hiding-the-tab-bar)). |
| `data-native-navbar` with `visible`, `inline`, `hidden` and `transparent` | Keep ([The navigation bar](navigation.md#the-navigation-bar)). |
| `data-native-fill="none"` on `<html>` or `<body>` | Keep: the home indicator's area and the navigation bar's area don't take the page's colors at its edges ([platforms](platforms.md)). |
| `env(safe-area-inset-top)`, `-right`, `-bottom`, `-left` | Keep: how far the status bar and a transparent bar reach into the page (the status bar alone under a hidden bar). |
| `data-native-presentation="sheet"` / `"fullscreen"`, `goto`'s `presentation` option | Keep ([Sheets and full-screen pages](navigation.md#sheets-and-full-screen-pages)). |
| `data-native-icon` (SF Symbol names; Android maps them to Material icons, and the list of mapped names grows) | Keep. |
| `data-native-swipe` (with `leading`), `data-native-contextmenu`, `data-native-color` | Keep ([Gestures](gestures.md)). |
| `data-native-role` with `destructive` and `cancel` | Keep. |
| The `refresh` event (`onrefresh`, `event.waitUntil`) | Keep. |
| `@media (display-mode: native)`, and `display-mode: standalone` matching | Keep ([Styling](styling.md#display-mode-native)). |
| `.native.svelte` variants, `+page.native.svelte`, `.native.ts` and `.native.js` variants, the `tern-native` export condition | Keep ([Native variants](platforms.md#native-variants)). |
| `<title>` as the screen's title, the first `<h1>` as its large title | Keep. |
| `data-tern-preload` (with `off`), `data-tern-replacestate` and the router's other attributes | Tern's web API, stable there; natively they mean the same. |
| `data-tern-title` | Internal: Go sets it on the `<h1>` that became the large title. |
| The native build's rewrites ([What the native build rewrites](platforms.md#what-the-native-build-rewrites)) | Keep: markup that compiles natively today keeps compiling. |

## JavaScript

**`@ternkit/tern/native`**

| Export | Decision |
|---|---|
| `createNativeApp(App, { root, global })`, `NativeAppOptions` | Keep. |
| `createNativeRouter(manifest, { start, tabs, offlineBanner, routes })`, `NativeRouterOptions`, `NativeTab`, `NativeRoute` | Keep. The native build calls it for an app with pages; an app calls it only from its own entry. `routes` is `.tern/generated/native-routes.js`'s `routes` ([Pages without a server](navigation.md#pages-without-a-server)); the shape of its entries is internal. |
| `onOpenURL`, `OpenURLEvent` (`url`, `path`), `OpenURLListener` | Keep ([Handling a link in script](navigation.md#handling-a-link-in-script)). |
| `goto`, `invalidate`, `invalidateAll` | Keep. They are `@ternkit/tern`'s, which the native build points at the native router; import them from `@ternkit/tern`. |
| `NativeApp` | Internal: the calls the host makes into the bundle. Still exported as a type. |
| `renderer`, `dispatch`, `drain`, `nodes`, `NativeNode`, and the types `NativeEvent`, `NativeHandler`, `NativeNodeType`, `NativeOp` | **Removed** from this entry: they are the renderer's internals, which no app calls. They stay in `@ternkit/tern/native/renderer`, which is internal. |
| `stackURLs` | **Removed**: nothing called it; Go keeps the navigation stacks for a reload. |

**`@ternkit/tern/device`**: all of it is stable: `native`, `haptics`, `pan`, `nativeModule`, `call`, `secureStorage`, `biometrics`, `openAuthSession`, `crashes`, `notifications`, `pushManager`, and their types (`NativeModules`, `NativeModuleBase`, `NativeModuleError`, `UntypedModule`, `Unlisten`, `SecureStorage`, `SecureStorageChange`, `SecureStorageGetOptions`, `SecureStorageSetOptions`, `Biometrics`, `BiometricAvailability`, `BiometricKind`, `AuthenticateOptions`, `AuthSessionOptions`, `Crashes`, `CrashReport`, `Haptics`, `ImpactStyle`, `NotificationType`, `PanEvent`, `PanHandler`, and the notification and push types, among them `NotificationAction`; the `actions`, `image` and `icon` options of `Notification` and `schedule`, `notifications.canScheduleExact` and `requestScheduleExact`, and `reply` and `waitUntil` on `notificationclick`, and `waitUntil` on `pushsubscriptionchange`). `call(name, fn, ...args)` is the untyped form of `nativeModule(name)[fn](...args)`.

`scanQR` and `scanQRAvailability`, with `ScanQROptions`, `QRScanAvailability` and `QRScanModule`, are new and experimental: their Android side may change when Android gets a scanner.

`openFile` with `OpenFileOptions` is new and experimental. `setLocale` from `@ternkit/tern` in a native app (the app's own language) is new too; its native behaviour may change.

**`@ternkit/tern`**: `page.stale` and `page.cachedAt` (the page cache) are stable, as is the rest of `@ternkit/tern` under Tern's policy.

**The web's APIs.** What [Device APIs](device-apis.md), [Data](data.md) and the other pages list as supported (`fetch`, `crypto.getRandomValues`, `crypto.randomUUID`, `navigator.geolocation`, `navigator.share`, `navigator.credentials`, `Notification`, `navigator.setAppBadge`, `localStorage`, the observers, scrolling and measuring, …) is stable in the sense of the standards: it keeps behaving as the standard says. Lists of what is not supported shrink over time.

**Internal:** `@ternkit/tern/native/build` (`buildNative`, `watchNative`, the rewrites and plugins: `tern native` drives it) and `@ternkit/tern/native/renderer` (the custom renderer and its operations).

## Go

**`github.com/Unfield/Tern/mobile/module`**, the native module API ([Native modules](modules.md)):

| Name | Decision |
|---|---|
| `Module`, `Permission`, `IOS`, `Android` and their fields | Keep. |
| `Setup` with `Func`, `Event`, `OnListen`, `Handle` | Keep. |
| `Ctx` with `Native`, `NativeInto`, `Emit`, `DataDir`, `Module` | Keep. |
| `Error`, `Errorf` | Keep. |
| `Register`, `MustRegister`, `Unregister`, `Lookup`, `Registered.Call`, `Registered.Handle`, `Host`, `NewCtx` | Keep: tests use them to run a module without a phone. |
| `Registered.Has`, `Registered.Listen`, `Registered.Handles`, `Describe`, `DescFunc`, `DescEvent`, `DescribeModule`, `TSType` | Internal: for the app's runtime and the build. Their doc comments say so. |

**`github.com/Unfield/Tern/mobile/modules/securestorage`**, **`.../biometrics`** and **`.../authsession`**: their import paths are stable (they are always included, as is the experimental **`.../qrscanner`**); their Go APIs are internal, their JavaScript APIs (`secureStorage` with its `biometrics` and `passcode` options, `biometrics`, `openAuthSession`) stable.

**Internal:** the packages `github.com/Unfield/Tern/mobile` (the runtime: `App`, `Bridge`, `Engine`, `Options`, views, patches, crash reports, cookies) and `github.com/Unfield/Tern/mobile/dev` (QuickJS and the dev protocol), and the generated gomobile package `ternnative`. Headless tests such as examples/shelf's `TestNative` use them, and have to follow their changes.

## Swift and Java

The hosts are compiled into each app as source, so Swift's `public` and Java's `public` don't separate what an app may use. What it may use:

| Item | iOS | Android | Decision |
|---|---|---|---|
| Module glue | `TernModule`: `name`, `host`, `call(_:_:_:)`, `listen(_:_:)`, `reset()`, `emit(_:_:)`; `TernReply`: `value(_:)`, `fail(_:_:)` | `land.tern.host.TernModule`: `name`, `host`, `activity`, `call`, `listen`, `reset`, `stop`, `emit`; `TernModule.Reply`: `value`, `fail` | Keep. Android has `stop` and `activity` because its activity can be destroyed while the process lives; iOS has no equivalent. |
| Host setup | A class `TernSetup` in `ios.sources` that conforms to `TernAppSetup` (`static func setUp(_ host: TernHostController)`) | A class `TernSetup` in no package in `android.sources` that implements `land.tern.host.TernAppSetup` (`setUp(TernHost host)`) | Keep. |
| The host's settings | `TernHostController`: `props`, `verbose`, `server`, `onStart`, `log(_:)` | `TernHost`: `props`, `verbose`, `server`, `onStart`, `log`, `arguments()`, `argument(name)` | Keep. |
| Everything else in `mobile/ios/TernNative` and `mobile/android/TernNative` | View classes, `ViewSpec`, the patch loop, `TernModules`, `TernCrashes`, `SystemFonts`, … | The same in `land.tern.host` | Internal. |

Launch arguments ([Development](development.md#launch-arguments)):

| Argument | Decision |
|---|---|
| `-TernServer URL` / `--es TernServer URL` | Keep. |
| `-TernVerbose YES` / `--ez TernVerbose true` | Keep. |
| Other arguments / `--es args "…"`, for the app's `TernSetup` | Keep. |
| `-TernScript` / `TernScript` | Internal: use `tern native test`. Ignored by store builds. |
| `-TernDevURL` / `TernDevURL` | Internal: the dev host's. |

## The server

What a Tern server answers for its native app, which old app versions in the stores keep relying on:

| Item | Decision |
|---|---|
| Page data (`__data.json`) and form actions (`x-tern-action`), as the web client uses them | Tern's own protocol between its client and `kit`, not documented as API. From 1.0, a server keeps answering apps built with an earlier Tern of the same major version: an installed app can't be updated with the server. |
| `Tern-Native-Cache: no-store` on a data response | Keep. kit sets it for routes that say `no-store`; a handler of your own may set it too ([What is kept](data.md#what-is-kept-and-for-whom)). |
| `/.well-known/apple-app-site-association` and `/.well-known/assetlinks.json` | Keep: served from tern.json, for every path, with `webcredentials` and `get_login_creds` ([What the server must serve](navigation.md#what-the-server-must-serve)). `kit.AppLinks` is filled in by `tern gen` and is part of the generated-code interface; `Ctx.NativeOrigins()` is stable. |
| Crash reports posted to `mobile.crashReports` | Keep: a JSON object per report with the fields in [What a report contains](device-apis.md#what-a-report-contains); a 2xx answer removes it. Fields may be added. |
| Push subscriptions (`subscription.toJSON()`) and package `push` | Keep ([Notifications and push](notifications.md)). |

## Internal

For reference, what is internal and changes without notice: the operations between the renderer and Go, the host calls (`NativeApp`), the views, patches and device patches between Go and the hosts ([Internals](internals.md)), the dev protocol and the dev host, the generated gomobile package, Xcode project and Android build, the files under `.tern/native/`, the hosts' classes beyond those above, and the exact look of system controls, which follows the platform.

## Changed in this review

| Before | Now | Why |
|---|---|---|
| `tern native keystore -alias name` | `-key-alias name` (`-alias` deprecated, with a warning) | The same key is `-key-alias` for `build` and `TERN_ANDROID_KEY_ALIAS` in the environment. |
| `mobile.ios.deploymentTarget` below 17.0 accepted | An error | The host is built and tested for iOS 17 and later only; see [Supported versions](platforms.md#supported-versions). |
| `@ternkit/tern/native` exported `renderer`, `dispatch`, `drain`, `nodes`, `NativeNode`, their types and `stackURLs` | Not exported | Internals of the renderer and the router; nothing outside Tern used them. |
| `tern -h` listed `native dev \| build` "as a native iOS app" | `native <command>`, for iOS and Android | It has seven commands and two platforms. |

The [upgrade guide](upgrading.md) has what an app changes for each.
