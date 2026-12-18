# Getting started

This page takes a new app from `tern new` to the iOS Simulator, the Android emulator, a phone and a first release build. It also shows how to add a native app to a Tern project you already have, and how to run a single component without pages.

## Requirements

Every native build needs what a Tern web app needs, plus the platform's tools:

- **Go** at the version in Tern's `go.mod` (1.26 or newer), and the app's `go.mod` with Tern as a tool (`go get -tool github.com/Unfield/Tern/cmd/tern`), as for `tern dev`. `tern new` sets this up.
- **Node** and the app's npm packages installed (`npm install`): the native bundle is built by `@ternkit/tern/native/build`, which runs in Node from the app's `node_modules`. Without it, the build stops with `@ternkit/tern is not installed`.

Native builds add nothing to your app's `go.mod`. They generate a Go module of their own in `.tern/native/`, which requires gomobile (`golang.org/x/mobile`) as a tool; Go downloads it the first time, like any dependency.

### iOS

- A Mac with **Xcode**, and at least one iPhone Simulator runtime (Xcode, Settings, Components).
- **[XcodeGen](https://github.com/yonaskolb/XcodeGen)** on the `PATH` (`brew install xcodegen`). The build generates its Xcode project with it; without it, it stops with `XcodeGen is not installed`.
- For an iPhone: an Apple developer team that signs the build (`-team TEAMID` or `mobile.ios.team` in tern.json). The Simulator needs no team.

gomobile can't handle a space in Xcode's path. If `xcode-select -p` has one, Tern puts an `xcrun` first on gomobile's `PATH` that names Xcode through a link without the space, so a renamed `Xcode 27.app` works.

### Android

Tern builds the APK with the Android SDK's command-line tools, without Gradle or Android Studio projects. It looks for:

| What | Where Tern looks | If it's missing |
|---|---|---|
| The SDK | `ANDROID_HOME`, then `ANDROID_SDK_ROOT`, then `~/Library/Android/sdk` and `~/Android/Sdk` | install Android Studio's SDK, or set `ANDROID_HOME` |
| A platform of API 36 or newer | `platforms/android-*` in the SDK | `sdkmanager "platforms;android-36"` |
| Build tools (`aapt2`, `d8`, `apksigner`) | the newest in `build-tools/` | `sdkmanager "build-tools;36.0.0"` |
| An NDK, for gomobile's Go build | `ANDROID_NDK_HOME`, else the newest in the SDK's `ndk/` | `sdkmanager "ndk;27.1.12297006"` |
| A JDK 17 or newer | `JAVA_HOME`, else what `/usr/libexec/java_home` names | install one (Android Studio's works) and set `JAVA_HOME` |
| `adb` | the SDK's platform tools | `sdkmanager "platform-tools"` |

Apps run on **arm64** emulators and phones with **Android 11 (API 30)** or newer. On Apple silicon, the emulator's system images are arm64 too; for an x86_64 emulator (an Intel or AMD machine, such as CI), build with `-abi x86_64`.

`tern native dev -android` doesn't start an emulator. Start one first, from Android Studio's Device Manager or with `emulator -avd NAME`.

## Create an app

`tern new` has a template for an app that runs on the web, iOS and Android:

```bash
npm create tern@latest notes -- -template native
# or, without npm: go run github.com/Unfield/Tern/cmd/tern@latest new -template native notes
cd notes
npm install
```

Run without arguments in a terminal, `tern new` asks what to make; the native app is the third choice. What you get is an ordinary Tern app with pages, styled with [Tern UI](ui.md):

```
tern.json                                 the app's name, bundle ID and tabs for iOS and Android
internal/notes/                           the notes, in memory
src/routes/
  +layout.svelte                          a header with links, hidden in the app
  +page.svelte, page.server.go            the list of notes (the Notes tab)
  notes/id.param.integer/                 one note, with a delete action
  new/+page.svelte, page.server.go        a form with its rules and action (the New tab)
  about/+page.svelte                      the About tab
main.go                                   starts the server
```

`tern.json` has the app's native settings in its `mobile` section:

```json
{
  "mobile": {
    "name": "notes",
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

- `name` is the name on the home screen.
- `bundleId` is the iOS bundle identifier and the Android application ID, made from the project's name. Replace `com.example.` with a domain of your own before you ship: `tern native doctor` refuses `com.example.*`.
- `server` is where the app loads its pages' data and posts its forms: here `tern dev` on your Mac.
- `tabs` make the app a tab bar, each tab a navigation stack that starts at `path`; `icon` is an SF Symbol's name (Android draws a matching Material icon). See [Tabs](navigation.md#tabs).

[App config](app-config.md) has every other key. The `.gitignore` already lists `.tern/` and `dist/`, where native builds go.

The pages follow three rules that make them look right in the app without any native code:

- **Titles.** The first `<h1>` of a tab's first page becomes its large title in the navigation bar, and the page doesn't draw it again. Pushed pages, such as a note's page, take their title from `<svelte:head><title>`.
- **The web header goes.** The app has a tab bar and a navigation bar, so the layout hides its own header with a media query that only the app matches:

  ```css
  @media (display-mode: native) {
  	header {
  		display: none;
  	}
  	main {
  		margin-top: 1rem;
  	}
  }
  ```

  Browsers don't know a display mode called `native`, so the web is unchanged. The note's page hides its "← Notes" link the same way, since the bar has a back button.
- **Dark mode.** Tern UI's theme has `prefers-color-scheme: dark` rules, so the app follows the phone's appearance, bars included.

The Go side is the same for both: `Load` in `page.server.go` returns the notes, and the form's action validates and saves a note and redirects to `/`. In the app, that redirect shows the Notes tab. [Pages and navigation](navigation.md) and [Data, forms and sign-in](data.md) explain the rules.

## Run it in the iOS Simulator

The app needs its server, so start the web app first and keep it running:

```bash
npm run dev                     # go tool tern dev: the server on 127.0.0.1:5173
```

Open <http://localhost:5173> to see the web app. Then, in a second terminal:

```bash
go tool tern native dev         # the booted iPhone Simulator
```

`tern native dev` builds the bundle with Vite, starts its own dev server on port 8790, and installs and launches **Tern Dev**, the dev host, on the booted iPhone Simulator (`-sim "iPhone 17"` picks one by name or UDID, and boots it if needed). The dev host is a generic app with no app inside it: it fetches your app's bundle from `tern native dev` and runs it. The first time, Tern builds the dev host, which takes a few minutes; after that it starts in seconds, and is built again only when Tern's sources or your native modules change.

The app opens on the Notes tab. Edit `src/routes/+page.svelte`, save, and the Simulator shows the change a fraction of a second later, without a native build; the screens you had open stay open. `console.log` goes to the terminal, and errors show on a red screen in the app and in the terminal. Go changes (`page.server.go`) restart `tern dev` as they do for the web. See [Development](development.md) for more.

## Run it in the Android emulator

Start an arm64 emulator, then, with `npm run dev` still running:

```bash
go tool tern native dev -android
```

Tern builds the Android dev host once, installs it with `adb` and starts it. In the emulator, the Mac's loopback is `10.0.2.2`, so `tern native dev` gives the dev host `http://10.0.2.2:8790`, and the app's server `http://127.0.0.1:5173` becomes `http://10.0.2.2:5173` there. With several devices connected, pass `-serial` (as `adb devices` lists it).

## Run it on a phone

**An Android phone** works over USB with USB debugging on: `tern native dev -android` forwards both ports with `adb reverse`, so the phone reaches `127.0.0.1:8790` and `127.0.0.1:5173` on your Mac.

**An iPhone** reaches your Mac over the local network. The dev host has to be signed by your team, and the app's server has to listen on the network:

```bash
go tool tern dev -host 0.0.0.0                                    # terminal 1: the server on every interface
go tool tern native dev -device "Jane's iPhone" -team ABCDE12345 \
  -server http://192.168.1.20:5173                               # terminal 2: your Mac's LAN address
```

`-device` takes the iPhone's name or identifier as `xcrun devicectl list devices` shows them. `tern native dev` listens on all interfaces and passes the dev host your Mac's address (`-lan` sets another). iOS asks once for permission to use the local network; allow it. If the iPhone is locked, `tern native dev` installs the dev host and asks you to open it. Tern Dev also finds `tern native dev` when you open it from the home screen later, as long as the port stays the same.

## A first release build

A release build compiles the app's JavaScript to Go and contains no JavaScript engine. For the Simulator:

```bash
go tool tern native build                      # dist/ios/iphonesimulator/notes.app
xcrun simctl install booted dist/ios/iphonesimulator/notes.app
xcrun simctl launch booted com.example.notes
```

The `.app` is named after `mobile.name` with only its letters and digits. The release app talks to `mobile.server`; `-TernServer URL` at launch overrides it (`xcrun simctl launch booted com.example.notes -TernServer http://127.0.0.1:5173`). Because the template's server is plain `http://`, the build allows local-network HTTP in the Info.plist; a server for real users should be `https://`.

For Android:

```bash
go tool tern native build -android             # dist/android/notes.apk, signed with a debug key
adb install -r dist/android/notes.apk
adb shell am start -n com.example.notes/land.tern.host.TernActivity
```

In the emulator, a server on `127.0.0.1` or `localhost` is reached at `10.0.2.2`; on a phone, forward it with `adb reverse tcp:5173 tcp:5173` or use the Mac's address.

For an iPhone, `-device -team ABCDE12345` builds `dist/ios/iphoneos/notes.app` and an `.ipa`. Store builds (`-release`), signing and uploads are in [Release builds and signing](release-builds.md) and [App stores](app-stores.md).

## Add a native app to an existing Tern app

A Tern app with pages needs no native entry and no native code. Add a `mobile` section to `tern.json` with at least a name, a bundle identifier and the server:

```json
{
  "mobile": {
    "name": "Shelf",
    "bundleId": "com.example.shelf",
    "server": "http://127.0.0.1:5173"
  }
}
```

Add `.tern/` and `dist/` to `.gitignore` if they aren't there, and run `go tool tern native dev`. Without `src/native.js`, the native build runs `tern gen` and generates an entry (`.tern/native/entry.js`) that starts the native router on your route tree. Then work through the rules above: an `<h1>` or `<title>` for each screen's title, `@media (display-mode: native)` for the web header, `tabs` if the app has sections, and [`data-native-bar`](navigation.md#navigation-bar-items) for links that belong in the navigation bar. `examples/shelf` is the tutorial's app with exactly that: a `mobile` section with two tabs, an account menu in the bar and a hidden header.

The build tells you about JavaScript it can't compile: `tern native build` lists those constructs ("running one throws an InternalError", which the device log shows: see [Development](development.md#the-devices-log)), and `tern native bundle` reports them as `not supported`.

## An app of one component

An app without pages is one Svelte component with a native entry, a small JavaScript file that must not export anything (in development it runs as a script):

```js
// src/native.js
import { createNativeApp } from '@ternkit/tern/native';
import App from './App.svelte';

createNativeApp(App);
```

```svelte
<!-- src/App.svelte -->
<script>
	let { name = 'world' } = $props();
	let count = $state(0);
</script>

<main>
	<h1>Hello {name}</h1>
	<button onclick={() => count++}>Tapped {count} times</button>
</main>

<style>
	main {
		display: flex;
		flex-direction: column;
		gap: 1rem;
		padding: 1.5rem;
		font-family: system-ui;
	}
	button {
		padding: 0.75rem 1rem;
		border: 0;
		border-radius: 8px;
		background: #3a4ce0;
		color: white;
		font-size: 17px;
	}
</style>
```

```json
{
  "mobile": {
    "name": "Hello",
    "bundleId": "com.example.hello",
    "props": { "name": "Tern" }
  }
}
```

`entry` defaults to `src/native.js` when that file exists, and `props` are the component's props. The project needs `@ternkit/tern`, `svelte` and `vite` in its `package.json` and Tern in its `go.mod`. The same component can be mounted in a browser with Svelte's `mount` from a web entry; [examples/native-todo](../../examples/native-todo) has both (`src/native.js` and `src/web.js`).

## Set up the host from Swift or Java

An app needs no Swift or Java. Every app is Tern's host plus a generated entry. To set the host up yourself, for example to choose props from launch arguments or to log, add sources of your own with a class named `TernSetup`.

On iOS, list Swift files or folders in `mobile.ios.sources`; the build names the class in the Info.plist and calls it before the host is shown:

```swift
// ios/TernSetup.swift
import Foundation

final class TernSetup: NSObject, TernAppSetup {
    static func setUp(_ host: TernHostController) {
        host.verbose = ProcessInfo.processInfo.arguments.contains("-verbose")
    }
}
```

On Android, list Java files or folders in `mobile.android.sources`, with a class `TernSetup` in no package:

```java
// android/TernSetup.java
import land.tern.host.TernAppSetup;
import land.tern.host.TernHost;

public final class TernSetup implements TernAppSetup {
    @Override
    public void setUp(TernHost host) {
        // host.arguments() are the launch's "args" extra, split.
    }
}
```

```json
{ "mobile": { "ios": { "sources": ["ios"] }, "android": { "sources": ["android"] } } }
```

`examples/native-todo`'s `ios/NativeTodo/TernSetup.swift` and `android/TernSetup.java` pick props from launch arguments for its measurements. For anything that calls a platform API from your app, write a [native module](modules.md) instead.

## Next

- [How it works](how-it-works.md), to know what runs where.
- [Styling and layout](styling.md), for the CSS that works natively.
- [Development](development.md), for everything `tern native dev` does.
