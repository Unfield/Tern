# Development

`tern native dev` runs your app in the **dev host**, a generic app on the iOS Simulator, an iPhone, the Android emulator, an Android phone or (experimental) the Mac, and reloads it in a fraction of a second every time you save. No native build runs after the first one.

## Start it

Run the app's server first, as for the web, then `tern native dev` in a second terminal, in the app's directory:

```bash
go tool tern dev                                  # the app's server, on 127.0.0.1:5173
go tool tern native dev                           # the booted iPhone Simulator
```

The other targets:

```bash
go tool tern native dev -sim "iPhone 17"          # a Simulator by name or UDID (booted for you if it isn't)
go tool tern native dev -device "My iPhone" -team ABCDE12345   # an iPhone (devicectl's name or identifier)
go tool tern native dev -android                  # the only emulator or phone adb lists
go tool tern native dev -android -serial emulator-5554
go tool tern native dev -mac                      # this Mac, with Mac Catalyst (experimental)
```

An app of one component (with `src/native.js`) and no server of its own needs only `tern native dev`. Every flag is in the [CLI reference](cli.md#tern-native-dev).

When it is running, the terminal shows the dev server's URL and the app's server, then a line per build and per reload:

```
  ✓ bundle v3 built in 31 ms
  ↻ v3 on screen 84 ms after the build started (in the app 41 ms: fetch 9, start 28, views 4)
```

Ctrl-C stops it. The dev host stays installed.

## What happens on a save

1. Vite rebuilds the bundle in watch mode (the output goes to `.tern/native/dev`). For an app with pages, `tern native dev` regenerates the route manifest first, as `tern gen` does.
2. The dev server (`http://127.0.0.1:8790` by default) tells the dev host about the new version over server-sent events (`/__tern/native/events`).
3. The dev host fetches the bundle (`/__tern/native/bundle`: the JavaScript, the CSS, the source map and the props), starts it in a new QuickJS VM off the main thread, and mounts it.
4. The host replaces its views with the new app's (a `reset` patch, then the new views).

QuickJS is a JavaScript engine written in Go; it runs behind the same interface as the compiled bundle of a release build, so layout, patches and the hosts are the same code in development and release (see [How it works](how-it-works.md)). It is slower than compiled Go, which doesn't matter for development: see [Performance](performance.md).

### What a reload keeps

- The window size, the fonts and each screen's scroll offset. A scroll view keeps its offset if the new app has a scroll view at the same place in the element tree.
- In an app with pages, the navigation stack and, with tabs, every tab's stack and the tab shown: the new app opens the same screens, each loaded afresh from the server.
- Not component state: `$state` starts over, as after a full page load in a browser.

If the new bundle fails to start, the old app keeps running underneath the error.

## Errors and logs

Errors show in the terminal and on a red screen in the app:

- **A build error** (Svelte, Vite) with its file, line and column and the lines around it. The app keeps running; the next build that works replaces the error.
- **An exception in the app's JavaScript**, while the bundle's modules run, at mount, in an event handler, an effect, a timer or a response, with its message, the component's file and line, and the stack, mapped through the source map.
- **A promise that is rejected and that nothing handles**, wherever it was rejected (a timer, a response, an effect, a promise an event handler dropped), as `Uncaught (in promise)` with the reason's stack.

As in a browser, the app goes on after an exception in a handler, an effect or a microtask, and after an unhandled rejection: what ran before the error shows, and later taps, timers and responses work once the red screen is dismissed. Both engines report the same errors: QuickJS in `tern native dev` and the compiled bundle of a release build (where they go to the device's log only).

A tap dismisses the red screen; the next reload that works removes it too.

`console.log`, `console.info`, `console.warn` and `console.error` in the app print in the terminal, as `console.log …`, `console.warn …` and `app error …` lines. An `async` event handler whose promise rejects is logged as an `Uncaught (in promise)` error.

### The device's log

The app's log also goes to the system's log, in `tern native dev` and in every build, release and store builds included: the console, every error a call into the app returns (an exception at start), and every error the app reports and goes on after (an exception in an event handler, an effect, a timer or a response, an unhandled rejection as `Uncaught (in promise)`), at the error level and with the stack. A release build has no red screen for an exception in a handler: the app keeps running, as a web page does, and the error is in the log. If the app can't start at all, it shows a plain error screen with the message.

On iOS the subsystem is the app's bundle identifier and the category `tern`; the lines are public (no `<private>`):

```bash
# the Simulator: as the app logs
xcrun simctl spawn booted log stream \
  --predicate 'subsystem == "land.tern.example" AND category == "tern"'
# what the system kept (the app's process name is its target, such as OfflineNotes)
xcrun simctl spawn booted log show --last 10m --predicate 'process == "OfflineNotes"'
# or with the app's standard output, which has the same lines
xcrun simctl launch --console-pty booted land.tern.example
```

`log stream` writes to a pipe or file in blocks: redirected, its lines show when it ends. Console.app shows the same for a Simulator or a connected iPhone (filter on the subsystem). On Android the tag is `tern`:

```bash
adb logcat -s tern
```

The levels:

| | iOS (`os_log`) | Android (Logcat) |
|---|---|---|
| `console.log`, `console.info` | default: `log stream` and `log show` print it without options, and the system keeps it | `I` |
| `console.warn` | error | `W` |
| `console.error`, errors and unhandled rejections | error | `E` |
| `console.debug` | debug: only `log stream --level debug`, and the system doesn't keep it (`log show` never has it) | `D` |
| The host's own lines (timings with `TernVerbose`) | default | `I` | An exception the compiled bundle can't handle natively, such as JavaScript the compiler doesn't support (listed by `tern native build`), is an `InternalError` your code can catch, and it is logged as any other error.

## The dev host

The dev host is the same Swift or Java host as a release build, plus the QuickJS engine and the dev protocol's client. It has no app in it, so one build serves every app with the same native modules.

- **Where.** `tern native dev` builds it into the user cache directory: on macOS `~/Library/Caches/tern/native/devhost/<hash>` for iOS and `…/devhost/android-<hash>` for Android.
- **When.** Once per Tern version, target (Simulator, iPhone, Android), team, bundle identifier and set of native modules. It is built again when any Go, Swift or Java source it is made of changes: Tern's own packages and hosts, and the app's native modules with their `ios/` and `android/` glue. The first build takes a few minutes with a cold Go build cache; after that `tern native dev` starts in a few seconds.
- **Name.** It is called "Tern Dev" on the home screen. Its bundle identifier is `land.tern.devhost` on the Simulator and Android, and `land.tern.devhost.<team>` on an iPhone (bundle identifiers are unique across teams). `-host-id` sets another.
- **Flags.** `-rebuild-host` builds it again even if it is up to date; `-build-host` only builds it (for Android without a device connected) and stops; `-v` shows the tools' output.

Native modules are compiled into the dev host. After editing a module's Go, Swift or Java, restart `tern native dev`: it sees the change and rebuilds the dev host. Edits to the app's Svelte and JavaScript reload without a rebuild. See [Native modules](modules.md).

On iOS the dev host's Info.plist allows plain HTTP to the local network (it talks to your Mac over HTTP) and declares every permission, so the APIs work while you develop.

## The app's server

Pages load their data and post their forms to the app's server, and `fetch` resolves relative URLs against it. `tern native dev` picks it in this order:

1. `-server URL`
2. `mobile.server` in tern.json
3. `tern dev`'s default address on this Mac: `http://127.0.0.1:5173` (on an iPhone, the Mac's LAN address with port 5173)

On Android, a server on this Mac's loopback (`127.0.0.1`, `localhost` or `::1`) is rewritten for the device: in the emulator its host becomes `10.0.2.2`, the Mac's loopback as the emulator sees it; on a phone over USB, `tern native dev` forwards the port with `adb reverse` and the URL stays as it is. Servers elsewhere are passed unchanged.

## iPhone

```bash
go tool tern native dev -device "My iPhone" -team ABCDE12345
```

- The dev host is signed with your team (`-team`, else `mobile.ios.team`); a device without a team is an error. The build uses Xcode's automatic signing and passes `-allowProvisioningUpdates`, so Xcode may create a development profile with the account signed in to Xcode.
- `tern native dev` listens on all interfaces and passes the dev host the Mac's address on the local network (the first IPv4 address, `en0` first). `-lan` sets another address. Without a local network it stops with "no local network address: connect to Wi-Fi, or pass -lan".
- The iPhone and the Mac need the same network, and iOS asks once for permission to use the local network.
- The app's server has to be reachable from the iPhone too: run `go tool tern dev -host 0.0.0.0`, or pass `-server` with an address the phone can reach.
- If the iPhone is locked, `tern native dev` installs the dev host, keeps running and asks you to open Tern Dev.

The port is fixed (`-port`, default 8790), so the dev host finds `tern native dev` when you open it from the home screen: first at the URL of its last launch by `tern native dev`, else at the Mac's Bonjour name (`scutil --get LocalHostName`), `http://<name>.local:8790`. While nothing answers it shows "Waiting for tern native dev" with the command to run, and starts the app as soon as the server answers.

## Android emulator and phone

```bash
emulator -avd Pixel_8 &                 # tern native dev doesn't start emulators
go tool tern native dev -android
```

- `tern native dev -android` installs the Android dev host with `adb install` and starts it with the dev server's URL (`--es TernDevURL …`). A dev host signed with another key is uninstalled first.
- In the emulator the dev server is `http://10.0.2.2:8790`; on a phone over USB, `tern native dev` runs `adb reverse tcp:8790 tcp:8790` and the URL is `http://127.0.0.1:8790`.
- With one device connected it uses that one; with several, `-serial` picks one.
- The dev host loads the bundle on a background thread; while it loads, events are dropped and ticks, appearance and size changes wait.
- A save shows in the emulator about 160–200 ms after Vite's build started (fetch 80–90 ms, start 30 ms, views 1–2 ms).
- Opened from the launcher, it uses the URL of its last launch, else `http://10.0.2.2:8790` in an emulator, else the Mac's Bonjour name.

The Android SDK, NDK and a JDK are needed, as for builds: see [Getting started](getting-started.md).

## Mac

```bash
go tool tern native dev -mac
```

- `tern native dev -mac` builds the dev host for Mac Catalyst and starts its binary with the dev server's URL on `127.0.0.1` (`-TernDevURL`), so no local network is involved. Its log goes to the terminal.
- Stopping `tern native dev` quits the app; quitting the app stops `tern native dev`.
- A save shows in the window under a second after Vite's build started (fetch about 15 ms, start 70 ms, views 3–4 ms).
- What the Mac adds and lacks (hover, keys, menus, one window) is in [Mac apps](macos.md).

## Launch arguments

The host reads these at launch, in the dev host and in release builds. On iOS they are launch arguments (`xcrun simctl launch booted <bundle id> -TernServer http://…`); on Android they are intent extras (`adb shell am start -n <id>/land.tern.host.TernActivity --es TernServer http://…`).

| iOS | Android | Meaning |
|---|---|---|
| `-TernServer URL` | `--es TernServer URL` | The app's server, instead of `mobile.server`. |
| `-TernVerbose YES` | `--ez TernVerbose true` | Logs timings and the time to the first screen. |
| `-TernScript "step;step"` | `--es TernScript "step;step"` | Runs steps one second apart, as `tern native test` does (see [Host tests](#host-tests)). Not in store builds. |
| `-TernDevURL URL` | `--es TernDevURL URL` | The dev host only: where `tern native dev` is. `tern native dev` passes it. |
| any other argument | `--es args "-a -b"` | For the app's own `TernSetup` class (`ios.sources`, `android.sources`). |

`TernServer`, `TernVerbose` and the app's own arguments are [stable](api.md#swift-and-java); `TernScript` and `TernDevURL` are how `tern native test` and `tern native dev` reach the host, and may change.

## Headless runs: tern native bundle

`tern native bundle -o dir` compiles the native bundle to a Go package and stops: no Xcode, no Android SDK. The directory's name is the package's. It writes `bundle.go` (`New`), `css.go` (`CSS`, embedding `app.css`), `app.css` and `app.js`.

```bash
go tool tern native bundle -o core/bundle
```

Tests and benchmarks then run the app through package `mobile` with `go test`, with no simulator: `examples/native-todo/core` does this, and checks that the compiled bundle and QuickJS make the same patches (`TestEnginesMatch`). If the bundle uses a JavaScript construct the compiler doesn't support, `tern native bundle` prints it as a warning ("not supported: …"); running it throws an `InternalError`, which the app can catch and the [device log](#the-devices-log) shows.

## Host tests

`tern native test` runs the app on the iOS Simulator, an Android emulator or phone, or the Mac, and drives it through the host, as a user would: it taps buttons and links, types into fields, switches tabs, goes back, and checks what VoiceOver or TalkBack reads on the screen. The checks see the real native views, so a test catches a host that crashes, a view that doesn't show, and a tap that goes nowhere.

```bash
go tool tern native test                                      # the booted iPhone Simulator
go tool tern native test -android                             # the only emulator or phone adb lists
go tool tern native test -mac                                 # this Mac (experimental)
go tool tern native test -server http://127.0.0.1:5181        # against another server
```

It builds the app as `tern native build` does (`-app` takes one already built), uninstalls and installs it, so it starts with no data, and launches it once for each script in `tests/native/*.txt`, in name order. The app keeps its data from one script to the next: a script can sign in and the next start signed in. On an emulator of an Intel or AMD machine it builds for x86_64.

A script is a step a line; `#` starts a comment:

```text
# tests/native/1-todos.txt
expect:Release v1.30 schreiben
fill:0=Host-Test im CI
tap:Hinzufügen
expect:Host-Test im CI
tap:Formular
absent:Host-Test im CI
```

| Step | Does |
|---|---|
| `tap:Text`, `tap:Text@N` | Taps the button or link that shows Text (the Nth, from 0). On iOS the step fails when a finger on the text would not reach it, such as a view inside the button taking the touch. |
| `fill:N=text` | Puts text into the Nth text field or text area of the screen at once, without the keyboard. |
| `type:Text` | Types Text into the focused field a letter at a time, as the keyboard does (`focus:N` first). Fails when the field loses the keyboard on the way. |
| `touch:Text` | Taps the text Text where it is on the screen, on a control or not. |
| `keyboard:open`, `keyboard:closed` | Checks whether a text field has the keyboard. |
| `focus:N` | Focuses the Nth text field or text area of the screen, which shows the keyboard (the software keyboard: in the Simulator, without I/O > Keyboard > Connect Hardware Keyboard). |
| `expect:Text` | Waits until something on the screen reads Text: an element's label, value or hint, as VoiceOver or TalkBack read it, contains it. |
| `absent:Text` | Waits until nothing reads Text. |
| `tab:N`, `back`, `bar:Text` | Shows tab N, goes back, taps a navigation bar item or menu item. |
| `alert:Text` | Taps the button Text of the system alert the screen shows (an `AlertDialog` without fields), which closes it, as a finger does. |
| `bottom:Label` | Checks that the element read as Label ends at the bottom of the page's visible area (above the keyboard while it is open): at most 32 points above it and 8 below it. On iOS also that the color the host paints below the page starts there. |
| `edge:Label` | Checks that the scroll container around the element read as Label runs on to the screen's bottom edge, under the home indicator or Android's navigation bar, with its end kept clear of it. |
| `press:Text` | Scrolls the text Text (or an image whose alt text holds it) into view and long-presses it, as a finger would: the context menu of the box around it (iOS logs its items), or `contextmenu` on the text's element. |
| `item:Label` | Checks that the context menu the last `press` opened has an item Label (on iOS, where a script can't open a `UIMenu`, the menu the press would open). `item:-` closes the menu on Android. |
| `search:Text`, `search:Text\n` | Types Text into the screen's [search field](navigation.md#search-in-the-navigation-bar); with a backslash and n at the end it also presses Search. |
| `swipe:Text`, `lead:Text`, `refresh`, `scroll:Y`, `scroll:end` | Opens a row's swipe actions, pulls to refresh, scrolls the page. |
| `activate:Label`, `increment:Label`, `decrement:Label` | Does what the screen reader's actions do, such as checking a checkbox. |
| `drag:Text=N`, `lift:Text=N`, `drop`, `action:Label=Name` | In a list in [reorder mode](gestures.md#reordering): drags the row that shows Text by its grip N rows down (up when N is negative) and drops it, as a finger does; `lift` holds it there, raised, until `drop` (a script that ends lifted shows the drag in its screenshot). `action` does the screen reader's custom action Name, such as Move to top, on the element read as Label. |
| `wait:S`, `ax` | Waits S seconds more; logs what the screen reader reads. |
| `hover:Text`, `key:combo`, `menu:Text`, `shot:path` | On a Mac: points the mouse at Text, presses keys (`key:mod+k`), clicks a menu item, saves a screenshot. See [Mac apps](macos.md#develop). |
| `crash:go`, `crash:host` | Crashes the app with a Go panic, or in Swift or Java: for testing [crash reports](device-apis.md#crash-reports). A script that ends this way passes when the app stops. |

Steps run a second apart. A step that finds nothing to act on, or a check that doesn't hold yet, tries again for up to 10 seconds, then fails: the test logs it with what the screen reader read at that moment, and the script goes on. A script passes when no step failed and the app didn't stop on its own; it fails after `-timeout` (3 minutes). Each script's log and a screenshot of where it ended go to `.tern/native/test`; the command exits with 1 if any script failed. A step can't contain a `;`.

Store builds (`-release`) ignore scripts, so another app can't drive yours through them on Android, where the launch arguments are intent extras. All flags are in the [CLI reference](cli.md#tern-native-test). Tern's own CI runs the examples' scripts on every change (see [Internals](internals.md#tests)).

Script paths after the flags run only those scripts: `go tool tern native test -android tests/native/1-todos.txt`. `scripts/native-host-tests.sh`, which runs the examples' scripts as CI does, skips `examples/native-todo`'s crash scripts (and the ones that read the reports they leave) on iOS and the Mac when `CI` is unset: an app that crashes in the Simulator or on the Mac opens macOS's "quit unexpectedly" dialog in front of whoever uses the Mac. CI and Android run them all.

## Troubleshooting

| Message | What to do |
|---|---|
| `no iPhone Simulator is booted: boot one, or pass -sim NAME` | Boot one in Simulator.app, or name one with `-sim`. |
| `no Simulator "…" (xcrun simctl list devices)` | The name or UDID doesn't match an available Simulator. |
| `tern native dev's port 8790: … (is it running already?)` | Another `tern native dev` runs; stop it, or use `-port` (the dev host then can't find it from the home screen). |
| `running on a device needs a team to sign the dev host: -team TEAMID or mobile.ios.team in tern.json` | Pass your Apple team's ID. |
| `no local network address: connect to Wi-Fi, or pass -lan` | The Mac has no LAN address for the iPhone to reach. |
| `no Android device or emulator is connected: start an emulator (emulator -avd NAME) or connect a phone with USB debugging` | Start one; `adb devices` must list it as `device`. |
| `several Android devices are connected (…): pass -serial` | Pick one. |
| `@ternkit/tern is not installed: run your package manager's install command (npm install, pnpm install, …) first` | Run `npm install` in the app. |
| `the app's go.mod doesn't require Tern` | The app's go.mod needs Tern as a tool: `go get -tool github.com/Unfield/Tern/cmd/tern`. |
| `XcodeGen is not installed (…; brew install xcodegen)` | Install XcodeGen. |
| `the first build of the bundle took longer than 2 minutes` | Run with `-v` and look at Vite's output. |
| "Waiting for tern native dev" in the app | `tern native dev` isn't running, or the phone can't reach the Mac: same Wi-Fi, Local Network access for Tern Dev (Settings, Privacy & Security, Local Network). |
| A 503 error page in the app | The app's server isn't reachable from the device: is `tern dev` running, and on `0.0.0.0` for an iPhone? |
