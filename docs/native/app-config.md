# App config

Everything about the app as an app (its name, version, icon, launch screen, permissions, tabs and native modules) is in the `mobile` section of `tern.json`. The build turns it into the Info.plist, the asset catalog, `AndroidManifest.xml` and Android's resources; there are no native project files to edit or commit.

## A complete example

```json
{
  "mobile": {
    "name": "Todos",
    "bundleId": "com.example.todos",
    "server": "https://todos.example.com",
    "version": "1.2.0",
    "build": "7",
    "icon": { "image": "assets/icon.png", "background": "#3a4ce0" },
    "splash": { "background": "#3a4ce0", "darkBackground": "#101114", "image": "assets/splash.png", "imageWidth": 160 },
    "orientation": "portrait",
    "tabs": [
      { "path": "/", "title": "Todos", "icon": "checklist" },
      { "path": "/settings", "title": "Settings", "icon": "gearshape" }
    ],
    "permissions": {
      "location": "Shows the shops near you.",
      "camera": false,
      "bluetooth": "Finds your scanner."
    },
    "modules": ["example.com/todos/native/scanner"],
    "push": { "environment": "production" },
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
      "application": ["<meta-data android:name=\"com.example.key\" android:value=\"1\" />"],
      "fcm": "google-services.json"
    }
  }
}
```

Most apps need far less. The `tern new -template native` starter has only a name, a bundle ID, the dev server and three tabs:

```json
{
  "mobile": {
    "name": "Notes",
    "bundleId": "com.example.notes",
    "server": "http://127.0.0.1:5173",
    "tabs": [
      { "path": "/", "title": "Notes", "icon": "list.bullet" },
      { "path": "/new", "title": "New", "icon": "square.and.pencil" },
      { "path": "/about", "title": "About", "icon": "doc.text" }
    ]
  }
}
```

A project without a `mobile` section (or without `tern.json`) gets the defaults below, so `tern native dev` works on any Tern app; `tern native build` needs at least `bundleId`.

## Keys

A key the section doesn't know is an error that names it, so a typo doesn't go unnoticed. Keys match without regard to case.

| Key | Meaning |
|---|---|
| `name` | The name on the home screen. Default: the directory's name. The Xcode project and executable are named after it, keeping only ASCII letters and digits (`App` if nothing is left). |
| `bundleId` | The bundle identifier, such as `com.example.todos`: letters, digits, hyphens and dots, at least two parts. `tern native build` needs it. |
| `entry` | The native entry, a JS file that calls `createNativeApp`. Default: `src/native.js` if it exists; otherwise, for an app with pages, a generated entry (`.tern/native/entry.js`) that starts the [native router](navigation.md). |
| `props` | The root component's props, as JSON. Only used by an app of one component (an `entry` that calls `createNativeApp`). |
| `server` | The app's server, an `http` or `https` URL. Pages load their data and post their forms there, and `fetch` resolves relative URLs against it. Optional when every page renders on the device. See [The app's server](#the-apps-server). |
| `version` | The version users see: `CFBundleShortVersionString` on iOS, `versionName` on Android. One to three numbers with dots, such as `1.2.0`. Default: `1.0`. |
| `build` | The build number: `CFBundleVersion`, and Android's `versionCode` unless `android.versionCode` is set. One to three numbers with dots. A dotted build number needs `android.versionCode`, since `versionCode` is one integer. Default: `1`. `tern native build -build-number` replaces it for one build. |
| `icon` | The app icon: a path, or `{ "image", "background", "dark", "tinted", "monochrome", "small" }`. See [Icon](#icon). |
| `splash` | The launch screen: `background`, `darkBackground`, `image` and `imageWidth`. See [Launch screen](#launch-screen). |
| `orientation` | `portrait` (the default), `landscape` or `all`. |
| `dir` | The app's direction: `ltr` (the default), `rtl`, or `auto`, right to left when the phone's first language is written right to left (Arabic, Hebrew, Persian, Urdu and others). Every screen's `<html>` gets `dir="rtl"`, and the host mirrors its bars. See [Right to left](styling.md#right-to-left). |
| `appearance` | `system` (the default) follows the phone's light or dark setting; `dark` or `light` keeps the app in that one whatever the phone says. The bars, the status bar, alerts, sheets, menus and the controls take it, and `prefers-color-scheme` in the app's CSS always answers it. See [Dark mode](styling.md#dark-mode). |
| `tint` | The app's accent color, a CSS hex color (`#rgb`, `#rgba`, `#rrggbb` or `#rrggbbaa`), such as `#8b7cff`: bar buttons, the back arrow, the selected tab, and the accent of the system's controls: switches (on iOS too, where a `UISwitch` is green unless told), sliders, checkboxes and radio buttons, the date and time pickers, the text fields' cursor, selection and handles, alerts' and dialogs' buttons, and Android's menus. iOS 26 draws a menu's checkmark and the date picker's selected day in the label color, whatever the tint. Default: the platform's (blue on iOS, the host's accent on Android). |
| `navbar` | An app with pages only: the navigation bar's default for every screen, `visible` (the default), `inline` (a small title, also on a stack's first screen), `hidden` (the page draws its own header) or `transparent`. A screen changes it with `data-native-navbar`. See [The navigation bar](navigation.md#the-navigation-bar). |
| `locales` | The languages the app is in, as BCP 47 tags such as `["de", "en", "pt-BR"]`. Default: the locales of `src/locales`. See [Languages](#languages). |
| `tabs` | An app with pages only: a tab bar, as a list of `{ "path", "title", "icon" }`. See [Tabs](navigation.md#tabs). |
| `offlineBanner` | An app with pages only: `false` leaves out the banner a screen shows when its data came from the cache because the server couldn't be reached. Default: `true`. See [When the server can't be reached](data.md#when-the-server-cant-be-reached). |
| `crashReports` | A path on the app's server, such as `/native/crashes`: every start posts the reports of earlier crashes there as JSON, and removes those the server took. Default: none; the app reads them with `crashes.pending()`. See [Crash reports](device-apis.md#crash-reports). |
| `permissions` | The reason for each permission, or `false` to leave it out. See [Permissions](#permissions). |
| `modules` | The app's [native modules](modules.md), as Go import paths. Secure storage, biometrics, the browser sign-in and the QR scanner (`github.com/Unfield/Tern/mobile/modules/securestorage`, `.../biometrics`, `.../authsession`, `.../qrscanner`) are always included. |
| `scheme` | The app's own URL scheme, such as `shelf`: `shelf://books/3` opens the route `/books/3`. Lowercase letters, digits, `+`, `-` and `.`, starting with a letter; not one the system has (`http`, `mailto`, …). See [Deep links](navigation.md#deep-links). |
| `schemes` | More URL schemes the app opens, such as an OAuth client's callback scheme `com.example.shelf`: their links open the app as `scheme`'s do, and [`openAuthSession`](device-apis.md#signing-in-with-a-browser) takes them as callback schemes. The same rules as `scheme`, each once. |
| `links` | Web domains whose `https` links open the app at the same path, such as `["example.com", "*.example.com"]`: universal links on iOS (the Associated Domains entitlement) and App Links on Android. The server serves the files that allow it. See [Deep links](navigation.md#deep-links). |
| `push` | `true` (APNs' development environment) or `{ "environment": "production" }`: push notifications. `"serviceExtension": false` in the object leaves out the iOS notification service extension that the build adds for push (needed for actions and images in pushes). See [Notifications and push](notifications.md). Local notifications need no setting. |
| `ios.team` | The Apple developer team that signs builds for an iPhone. The `-team` flag overrides it. |
| `ios.deploymentTarget` | The lowest iOS version the app runs on. Default: `17.0`, which is also the lowest Tern supports: a lower one is an error (see [Supported versions](platforms.md#supported-versions)). |
| `ios.sources` | Swift files or folders of the app's own, relative to the app. See [Setting up the host](#setting-up-the-host). |
| `ios.frameworks` | Prebuilt `.xcframework`s the app's own Swift uses: a path relative to the app, or `{ "path" }` or `{ "url", "sha256" }`, with `"swift"`, Swift files shipped beside it. Release builds only. See [Prebuilt libraries](modules.md#prebuilt-libraries). |
| `ios.info` | Info.plist entries of the app's own, as JSON values (strings, numbers, booleans, lists, objects). See [The escape hatch](#the-escape-hatch). |
| `ios.privacy` | What the app adds to its privacy manifest: `accessedAPIs`, `collectedDataTypes`, `tracking`, `trackingDomains`. See [The privacy manifest](app-stores.md#the-privacy-manifest). |
| `mac.windowSize`, `mac.minWindowSize` | The Mac app's first window size and smallest size in points, such as `[900, 640]` (experimental). See [Mac apps](macos.md#settings). |
| `mac.category` | The Mac app's `LSApplicationCategoryType`, such as `public.app-category.productivity`. |
| `mac.files` | What a sandboxed Mac build may open of the user's files: `readwrite` (the default), `read` or `none`. |
| `android.applicationId` | The application ID, if not `bundleId`. Parts of letters, digits and underscores, each starting with a letter. |
| `android.certFingerprints` | The SHA-256 fingerprints of the certificates that sign the app, such as `14:6D:…:E5`, for App Links: the server lists them in `/.well-known/assetlinks.json`. |
| `android.versionCode` | The `versionCode`, if not `build`. A positive integer. |
| `android.sources` | Java files or folders of the app's own. |
| `android.libraries` | Prebuilt `.aar`s and `.jar`s the app's own Java uses: a path relative to the app, or `{ "path" }` or `{ "url", "sha256" }`. Release builds only. See [Prebuilt libraries](modules.md#prebuilt-libraries). |
| `android.permissions` | Manifest permissions of the app's own, by full name, such as `android.permission.RECORD_AUDIO`. |
| `android.exactAlarms` | How scheduled notifications get exact alarms: `"schedule"` (`SCHEDULE_EXACT_ALARM`, which the user allows in the settings on Android 14 and later), `"use"` (`USE_EXACT_ALARM`, granted at install; Google Play allows it only for alarm clocks, timers and calendars) or `"none"` (inexact). Default: `"schedule"`. Left out with `"notifications": false` in `permissions`. See [Scheduling](notifications.md#scheduling). |
| `android.manifest` | XML elements for `<manifest>`, such as `<uses-feature>` and `<queries>`. |
| `android.application` | XML elements for `<application>`, such as `<meta-data>`, services and receivers. |
| `android.fcm` | Push through Firebase Cloud Messaging, besides UnifiedPush: the path of the Firebase app's `google-services.json` (relative to the app, also as `{"googleServices": path}`), or its values `{"projectId", "appId", "apiKey", "senderId"}`. The file must list the app's application ID. Needs `push`. The first build with it downloads the Firebase libraries into Tern's cache. Release builds only: the dev host has no Firebase. See [Android: FCM or UnifiedPush](notifications.md#android-fcm-or-unifiedpush). |

Android's application ID is `bundleId` with `-` replaced by `_`, since Java package names don't allow hyphens. A bundle ID whose parts start with a digit, such as `com.example.2do`, isn't a valid application ID; the build then asks for `android.applicationId`.

## Languages

iOS and Android need to know which languages an app is in. Without that, iOS takes the app for English only: the system's views inside it (the text menu's Copy, Paste and AutoFill, the camera, alerts' default buttons) are in English on a German phone, and the Settings app offers no language for it.

The build lists the app's languages: the locales of `src/locales` (see [Translations](../guide.md#translations)), or `mobile.locales` for an app that translates its texts another way:

```json
{ "mobile": { "locales": ["de", "en"] } }
```

- **iOS.** `CFBundleLocalizations` in Info.plist, and an `.lproj` folder for each language with the app's name in `InfoPlist.strings`: iOS counts an app's languages by these folders. `CFBundleDevelopmentRegion`, the language iOS falls back to, is `i18n.defaultLocale` in tern.json, else `src/locales`' default (`en` if it has one), else the first of `mobile.locales`.
- **Android.** `res/xml/locales_config.xml`, which the manifest names as `android:localeConfig`: Android 13 and later offer the languages in the app's language setting.

The dev host serves every app, so it lists none. The app can also choose its language itself, such as its user's account's: see [The app's language](device-apis.md#the-apps-language).

## The app's server

`mobile.server` is where an app with pages gets its data and where `fetch('/api/…')` goes. Which server an app talks to depends on how it runs:

| Run | Server |
|---|---|
| `tern native dev` | The `-server` flag, else `mobile.server`, else, for an app with a page that needs the server, `tern dev`'s address on this Mac: `http://127.0.0.1:5173`, or the Mac's LAN address with `-device`. An app whose pages all render on the device gets none. |
| A built app | The launch argument `-TernServer URL` (iOS) or the `TernServer` extra (Android), else `mobile.server`. |

An app needs no server when every page renders on the device: pages without a `Load`, actions, layout load or restricting Access rule (see [Pages without a server](navigation.md#pages-without-a-server)), and native apps without pages. Such an app reaches other servers with absolute `fetch` URLs and does its own work in [native modules](modules.md). When a page does need the server and `mobile.server` is empty, `tern native build` stops and `tern native doctor` reports it (rule `server`), naming the pages:

```
tern.json has no mobile.server, but this page /feed loads data, posts forms or checks access on the app's server: set mobile.server, …
```

On Android, a server on `127.0.0.1` or `localhost` means the Mac: in the emulator the host uses `10.0.2.2`, which is the Mac's loopback as the emulator sees it.

A release build whose server is plain `http://` allows it: iOS gets `NSAllowsLocalNetworking` (local network addresses only) and a local network usage description, Android `usesCleartextTraffic`. Use `https` for a server on the internet; `tern native doctor` warns about a plain-HTTP server (see [App stores](app-stores.md)).

## Icon

The icon is one square PNG or JPEG of at least 1024×1024 pixels. The build scales it in Go, with no other tools, to every size the platforms ask for:

- **iOS.** An `AppIcon` set in the asset catalog: 20, 29, 40 and 60 points at 2x and 3x, and the 1024-pixel App Store icon. iOS shows no transparency, so transparent parts are filled with `icon.background` (default white).
- **Android.** A launcher icon at every density (48 dp, from mdpi to xxxhdpi), and an adaptive icon for Android 8 and newer: the image in the 72 dp the launcher's mask shows, on a 108 dp background layer. The background is `icon.background`; without one, an opaque, square icon (an iOS-style icon) gets the color of its corners, so a round or squircle mask shows no seam, and an icon with transparency gets white.

```json
{ "mobile": { "icon": "assets/icon.png" } }
```

```json
{ "mobile": { "icon": { "image": "assets/icon.png", "background": "#3a4ce0" } } }
```

### Dark, tinted, themed and small icons

Four optional images change the icon where the system asks for something else. Each is a square PNG or JPEG, relative to the app's directory, and each needs `icon.image`. Without them the build writes the same files as before.

| Key | Used for | Size |
| --- | --- | --- |
| `dark` | iOS 18 and newer, home screen set to Dark. Transparent parts stay transparent: the system draws its dark background behind the icon. | At least 1024×1024 |
| `tinted` | iOS 18 and newer, home screen set to Tinted. The build makes it grayscale, keeping transparency, and the system tints it. | At least 1024×1024 |
| `monochrome` | Android 13 and newer with themed icons on: the adaptive icon's `<monochrome>` layer. Only its alpha counts; the system colors it. It is placed like the icon, in the 72 dp the mask shows of 108 dp, so leave a margin in the image for a smaller glyph. | At least 288×288 |
| `small` | The smallest sizes, where detail is lost: iOS's 20 and 29 points at 2x and 3x (notifications and Settings), and Android's legacy launcher icon at mdpi and hdpi (48 and 72 pixels). | At least 87×87 |

```json
{
  "mobile": {
    "icon": {
      "image": "assets/icon.png",
      "background": "#3a4ce0",
      "dark": "assets/icon-dark.png",
      "tinted": "assets/icon-tinted.png",
      "monochrome": "assets/icon-monochrome.png",
      "small": "assets/icon-small.png"
    }
  }
}
```

On iOS, `dark` and `tinted` are 1024-pixel entries of the `AppIcon` set with a `luminosity` appearance, as Xcode writes them (`icon-dark-1024.png`, `icon-tinted-1024.png`); iOS scales them to every size. Without them, iOS 18 makes its own dark and tinted versions of `icon.image`. `small` replaces the default appearance only; at 40 points (Spotlight) and up iOS uses `icon.image`, and in dark and tinted mode iOS scales `dark` and `tinted`.

On Android, the system launcher shows the adaptive icon on every version Tern supports (Android 11 and newer), so `small` reaches only launchers that use the legacy icon. Without `monochrome`, Android 13 shows the app's normal icon when themed icons are on.

[`examples/native-todo`](../../examples/native-todo) sets all four.

### Checks

Without an icon the app gets the platform's default; `tern native doctor` reports that as an error for the App Store and a warning for Google Play. `tern.json` is checked when it is read: every icon image must exist, be a PNG or JPEG, be square and be at least its size above. The doctor also checks the generated files: every iOS size, the dark and tinted icons, and Android's legacy and themed icons at every density.

## Launch screen

The launch screen is `splash.background` with `splash.image` in its middle, `imageWidth` points (dp) wide. `darkBackground` is its color in dark mode.

| Key | Meaning |
|---|---|
| `background` | A color, `#rgb`, `#rrggbb` or `#rrggbbaa`. Default: white. |
| `darkBackground` | The color in dark mode. Default: `background`. |
| `image` | A PNG or JPEG, relative to the app. |
| `imageWidth` | The image's width on screen, in points, 1 to 1000. Default: 200. |

On iOS the launch screen is the Info.plist's `UILaunchScreen` with a color set and an image set in the asset catalog. On Android before 12 it is the launch theme's window background, a layer list of the color and the image; from Android 12 on it is the system's splash screen with the same color and the image as its icon. Without `splash.image`, iOS shows the color only and Android 12 and newer show the app's icon, as the system draws it.

Screenshots: [`examples/native-todo/screenshots/`](../../examples/native-todo/screenshots) (`modules-ios-home.png`, `modules-ios-splash.png`, `modules-android-icon.png`, `modules-android-splash.png`).

## Permissions

iOS shows the app's reason in its permission prompt (the Info.plist's usage descriptions); Android asks without one. The build declares what the app's APIs and modules need, each with a plain default reason. In `mobile.permissions`, a string replaces the reason, and `false` leaves the permission out: the API then fails with a permission error, as it does when the user says no.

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

The built-in permissions, used by the [device APIs](device-apis.md), [biometrics](device-apis.md#biometrics) and [notifications](notifications.md):

| Permission | Default reason | iOS | Android |
|---|---|---|---|
| `location` | "The app shows your location when you ask for it." | `NSLocationWhenInUseUsageDescription` | `ACCESS_COARSE_LOCATION` and `ACCESS_FINE_LOCATION`, asked for at first use; the user may give only the approximate location |
| `camera` | "The app uses the camera when you ask it to take a photo or scan a code." | `NSCameraUsageDescription`, asked for by a capture file input or the first [`scanQR()`](device-apis.md#scanning-qr-codes); with `false`, `scanQR` rejects with `NotAllowedError` | none: the system camera app takes the photo. When `mobile.permissions` names `camera`, `CAMERA` too, which a [web view](web-views.md#camera-microphone-and-media) page's `getUserMedia` needs |
| `microphone` | "The app records audio when you ask for it." | `NSMicrophoneUsageDescription` | `RECORD_AUDIO` and `MODIFY_AUDIO_SETTINGS`. Only when `mobile.permissions` names it: a [web view](web-views.md#camera-microphone-and-media) page's `getUserMedia` |
| `notifications` | "The app shows notifications you allow." | none: iOS asks without a reason | `POST_NOTIFICATIONS`, asked for by `Notification.requestPermission()` (Android 13 and later) |
| `biometrics` | "The app uses Face ID to confirm it's you." | `NSFaceIDUsageDescription`, shown the first time the app asks for Face ID | `USE_BIOMETRIC`, granted at install |
| `photos` | "The app saves photos and videos to your library when you ask it to." | `NSPhotoLibraryAddUsageDescription` (adding only, no reading), asked for by the first [`saveToPhotos()`](device-apis.md#saving-to-photos). Only when `mobile.permissions` names it: without it, `saveToPhotos` rejects with `NotAllowedError` | none: `MediaStore` takes the file (Android 10 and later) |

Every Android app also gets `INTERNET`, `VIBRATE` and `ACCESS_NETWORK_STATE`, which are granted at install. Picking photos needs no permission on either platform: the system's picker runs outside the app.

A [native module](modules.md) declares its own permissions (`module.Permission`, with a name, a default reason, an Info.plist key and manifest permissions), and they work the same way: `mobile.permissions.bluetooth` replaces a module's `bluetooth` reason or turns it off. Two modules that declare the same name share one entry.

A name that is neither built in nor a module's is an error that lists the known ones:

```
tern.json: mobile.permissions: no permission bluetoth; the app's are bluetooth, camera, location, microphone, notifications (a module adds its own)
```

The dev host declares every permission, whatever `mobile.permissions` says, since it runs every app.

## The escape hatch

What the config has no key for goes in `ios.info` (Info.plist values), `android.manifest` (elements of `<manifest>`) and `android.application` (elements of `<application>`):

```json
{
  "mobile": {
    "ios": {
      "info": {
        "ITSAppUsesNonExemptEncryption": false,
        "LSApplicationQueriesSchemes": ["maps"],
        "UIBackgroundModes": ["audio"]
      }
    },
    "android": {
      "permissions": ["android.permission.RECORD_AUDIO"],
      "manifest": ["<queries><package android:name=\"com.google.android.apps.maps\" /></queries>"],
      "application": ["<meta-data android:name=\"com.example.key\" android:value=\"1\" />"]
    }
  }
}
```

`ios.info` values are written as given, except `UIBackgroundModes`, whose entries are added to the modes Tern sets (`remote-notification` with `push`). The XML must be well-formed elements; the `android:` and `tools:` namespaces are declared for you.

Tern writes some Info.plist keys itself and refuses them in `ios.info`, naming the key to use instead:

| Key | Instead |
|---|---|
| `CFBundleIdentifier` | `mobile.bundleId` |
| `CFBundleDisplayName` | `mobile.name` |
| `CFBundleShortVersionString` | `mobile.version` |
| `CFBundleVersion` | `mobile.build` |
| `CFBundleExecutable` | the build names the executable |
| `UILaunchScreen` | `mobile.splash` |
| `UISupportedInterfaceOrientations` | `mobile.orientation` |
| `UIApplicationSceneManifest` | the host is the app's one scene |
| `TernSetup`, `TernModules`, `TernDevURL`, `TernPushEnvironment` | Tern's own (`mobile.modules`, `mobile.push`) |

The usage descriptions are set from `mobile.permissions`, and an `ios.info` entry with the same key replaces them (`tern native doctor` reports an empty one as an error).

`ios.info`, `ios.sources`, `android.sources`, `android.permissions`, `android.manifest`, `android.application` and `android.fcm` apply to `tern native build`. The dev host is one app for every project, so it has none of them; it has your native modules, which `tern native dev` builds into it.

## Setting up the host

An app needs no Swift or Java. Every app is Tern's host (`mobile/ios/TernNative` on iOS, `mobile/android/TernNative` on Android) plus a small app entry. To set the host up before it starts, for example to choose props from launch arguments or to log, add a class named `TernSetup` to the app's own sources.

On iOS, in a folder listed in `ios.sources`:

```swift
import Foundation

final class TernSetup: NSObject, TernAppSetup {
    static func setUp(_ host: TernHostController) {
        host.verbose = ProcessInfo.processInfo.arguments.contains("-verbose")
        host.onStart = { host.log("first screen is up") }
    }
}
```

On Android, in a folder listed in `android.sources`, in no package:

```java
import land.tern.host.TernAppSetup;
import land.tern.host.TernHost;

public final class TernSetup implements TernAppSetup {
    @Override
    public void setUp(TernHost host) {
        host.verbose = host.arguments().contains("-verbose");
    }
}
```

The host has `props` (the root component's props as JSON, `""` for tern.json's), `verbose` (timings in the log), `server` (the app's server), `onStart` (called when the first screen is on screen) and `log`. On Android, `host.arguments()` and `host.argument(name)` read the `args` launch extra (`adb shell am start … --es args "-verbose"`). `examples/native-todo` has a `TernSetup` for each platform ([iOS](../../examples/native-todo/ios/NativeTodo/TernSetup.swift), [Android](../../examples/native-todo/android/TernSetup.java)) that picks its props for measurements.

## Checks

`tern native build`, `tern native dev` and `tern native doctor` check the config before they build, and each error names the key and says what it takes. A value of the wrong type is reported with its key, not as a JSON decoding error. Some of the messages:

```
tern.json: mobile.version "1.2.3.4": use up to three numbers with dots, such as 1.2.3 (stores take no letters)
tern.json: mobile.build "1.2": Android's versionCode is one number; use one, or set mobile.android.versionCode
tern.json: mobile.icon "assets/icon.png": 512×512 pixels: an icon must be at least 1024×1024 (the App Store's size)
tern.json: mobile.server "example.com": use an http or https URL, such as https://example.com
tern.json: mobile.tabs[1]: give a "path" that starts with / and a "title", such as {"path": "/", "title": "Home", "icon": "house"}
tern.json: mobile.orientation "up": use portrait, landscape or all
tern.json: mobile.appearance "night": use system, dark or light
tern.json: mobile.tint "violet": use a hex color such as #8b7cff
tern.json: mobile.ios.deploymentTarget "16.4": Tern Native needs iOS 17.0 or newer; leave it out, or raise it
tern.json: mobile.splash.background "blue": use a color such as #ffffff
tern.json: mobile.ios.info.CFBundleVersion: Tern sets it; use mobile.build
tern.json: mobile.android.manifest[0]: "uses-feature": give an XML element, such as <uses-feature android:name="android.hardware.camera" />
```

Image paths are relative to the app's directory, and must be PNG or JPEG; an icon must be square. Colors are `#rgb`, `#rrggbb` or `#rrggbbaa`. Module paths are Go import paths (not `./native/x`). `tern native doctor` goes further, with the checks the stores apply: see [App stores](app-stores.md).
