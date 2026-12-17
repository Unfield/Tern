# Compared with React Native

This compares Tern Native with React Native on the same app: `examples/native-todo` and a React Native app written to match it screen for screen, `bench/react-native-todo`. Both run as Release builds on the same iOS Simulator and the same Android emulator, are driven by the same input, and are measured by the same code. Where Tern loses, the tables say so.

Most numbers come from a simulator and an emulator on an M4 Mac, and one set from an iPhone 15 Pro. The Simulator runs at 60 Hz on the Mac's CPU, and the emulator is an arm64 virtual machine at 60 Hz: differences between the two apps there are meaningful, but the absolute times are not what a phone shows. The iPhone runs at 120 Hz (ProMotion), and where it disagrees with the Simulator, the iPhone is the one to believe.

## Short version

| | iPhone 15 Pro | iOS Simulator | Android emulator |
|---|---|---|---|
| Cold start, default app (3 todos) | React Native faster (87 vs 108 ms) | about equal (365 vs 352 ms) | about equal (Fully drawn 117 vs 122 ms) |
| Cold start straight onto the 1000-row screen | React Native faster (98 vs 214 ms; about 129 ms after the changes, preliminary) | about equal (358 vs 374 ms) | React Native slightly faster (Fully drawn 135 vs 126 ms) |
| Opening the 1000-row tab | React Native faster (38 vs 135 ms to commit; about 59 ms after the changes, preliminary) | about equal (34.6 vs 38.2 ms to commit) | about equal (20.5 vs 22.2 ms) |
| Ticking a todo / a row | about equal (12.2 / 19.7 vs 10.7 / 17.8 ms to commit); same frame | Tern faster (2.4 / 3.8 vs 4.8 / 6.5 ms to commit); same frame | Tern faster (todo 24.2 vs 26.4 ms; row 8.2 vs 24.9 ms) |
| Deleting a todo | React Native faster (12.9 vs 29.3 ms to commit; on screen 3 refreshes sooner; still about 26 ms after the changes) | about equal (7.3 vs 7.5 ms to commit); same frame | about equal (25.2 vs 26.2 ms) |
| Typing on the 1000-row screen | Tern faster (13.9 vs 16.3 ms to commit, 27 vs 34 ms to the frame) | Tern faster (8.1 vs 11.0 ms to commit) | Tern faster (11.2 vs 29.1 ms) |
| Scrolling 1000 rows | at 120 Hz: Tern 0 dropped frames, React Native 1 in 7706; no blank rows; Tern uses 13 % of a core, React Native 36 % | no blank rows; React Native 0 dropped frames, Tern 8 in one flick of 30 (0 in two reruns); Tern uses a third of the CPU (6.5 % vs 19.5 % of a core) | both 0 late frames at the UI thread; `gfxinfo` counts more janky frames for Tern (1.5 % vs 0.8 %); Tern uses less CPU (15 % vs 25 %) |
| Memory at idle | React Native lower (14.5 vs 20.4 MB) | React Native lower (19.3 vs 25.9 MB) | Tern lower (44.1 vs 50.2 MB PSS) |
| Memory after the bench | Tern lower (70.9 vs 79.7 MB) | Tern slightly lower (81 vs 85 MB) | Tern lower (93 vs 155 MB PSS) |
| App size | React Native smaller (5.0 vs 5.8 MB zipped) | not comparable (React Native's Simulator build has two architectures) | Tern smaller (9.6 vs 20.1 MB arm64 APK) |
| Clean release build | – | Tern faster (17 vs 43 s) | Tern faster (10 vs 34 s) |
| Incremental release build | – | React Native faster (7.1 vs 14.1 s) | React Native faster (6.1 vs 8.6 s) |
| Save to screen in development | – | about equal (144 vs 158 ms) | not measured |

The Simulator and Android columns are from after the changes described in [Start-up and long lists, before and after](#start-up-and-long-lists-before-and-after); the iPhone column is from before them, with preliminary single runs after them in brackets, because the phone was locked when the full suite was run again.

In this app, neither framework is clearly faster at what a user sees. Both scroll the 1000 rows without visible stutter, at 120 Hz on the iPhone too. Tern's advantages are less CPU while scrolling and typing (a third of React Native's on the iPhone), faster typing on the 1000-row screen, a smaller Android APK, faster clean builds, and less memory after the bench on the iPhone and on Android. React Native's are a faster cold start on the iPhone, a faster start on and switch to a large screen on the iPhone (the gap is now much smaller; on the Simulator and the emulator it is gone), a faster delete in a list of 500 on the iPhone, less memory at idle on iOS, a slightly smaller iPhone app, fewer janky frames in Android's own frame statistics, and faster incremental builds.

## Start-up and long lists, before and after

The first comparison showed Tern losing at opening the 1000-row tab, starting on it, the small cold start on the iPhone, and deleting a todo on the iPhone. These were the costs, from Go's CPU profiles of the headless app (`go test -bench 'OpenRows|MountRows|Delete500' ./core` in `examples/native-todo`, with `-cpuprofile`), Instruments on the Simulator and the phone, and the hosts' own timings (`-verbose`):

- **Opening the 1000-row tab** (135 ms on the iPhone). Svelte rendered all 1000 rows in the tap's update, Go laid out all of them and made views for the rows within a screen of the visible ones (about 210), and the host created those views, all before the first frame. Most of the time was the compiled Svelte bundle: creating the rows' elements and their reactive proxies, and a `filter` over the rows. `Array.isArray` returned false for a Svelte proxy in Tern's JavaScript engine, so array methods on a proxied array took a slow path through the proxy's traps for every element.
- **Starting on the 1000-row tab** (214 ms): the same work inside the first mount, plus measuring the system font's faces (4.5 ms on the main thread on the phone).
- **Tick scheduling.** The iOS host ran queued work (timers, responses) on the main queue as soon as it was queued. Work queued in a tap's update ran before Core Animation committed that update's frame, so the frame waited for it.
- **Deleting a todo** (29 ms on the iPhone, 8 ms on the Simulator). The JavaScript is about 3.4 ms on the M4. Most of it is Svelte's own bookkeeping for a `splice` through the proxy of a 500-item array: every moved element is a reactive write (`set`, `mark_reactions`, the batch's bookkeeping), and Svelte's effect graph is pruned with linear searches. On the phone the same code takes 15–25 ms when the tap comes after the app has been idle for a while, and about 5 ms when taps come back to back: the phone's cores are clocked down and the 500-item structures are no longer in the caches. Garbage collection was not the cause: collecting less often didn't change the time.
- **The small cold start** (108 ms on the iPhone). About 50 ms pass before the app's view controller loads (the dynamic loader, Go's runtime start and UIKit); Tern's own start then takes 12–16 ms (fonts, mounting, applying the views); UIKit's navigation bar and tab bar take the rest before the first commit.

What changed:

- **Long lists render progressively.** An `{#each}` over more than 40 items renders its first 20 in the update that creates it and the rest 40 at a time on later ticks, as `FlatList` renders its first rows and then batches. Later changes to the array render at once, as before. Only the screen's visible rows get views in the first frame; the margin of a screen above and below follows on the next tick. (See [Long lists](lists.md).)
- **Ticks run after the frame.** The iOS host runs queued work when the main run loop is about to sleep, after Core Animation's commit, so a timer set in an update never delays that update's frame.
- **Work moved off the start path.** The bundle's modules run on a background thread while UIKit sets up, and the system font is measured on a background queue.
- **Tern's JavaScript engine.** `Array.isArray` sees through proxies; array methods on a proxy follow the specification's steps instead of copying the array; `includes` and `indexOf` compare objects directly; `Map` and `Set` keys don't allocate. A delete allocates 33 000 objects instead of 53 000.
- **A bug fixed on the way:** a filter that showed no todos removed the list's anchor node, and inserting it again failed ("insert of unknown node").

### Before and after: iOS Simulator

| | Tern before | Tern after | React Native (same run) |
|---|---|---|---|
| Cold start, default: frame since process start | 350 | 365 | 352 |
| Cold start, 1000-row tab: frame since process start | 425 | 358 | 374 |
| Open the 1000-row tab: input to commit | 90.5 | 34.6 | 38.2 |
| Open the 1000-row tab: input to frame | 107 | 58.1 | 54.5 |
| Delete the first todo: input to commit | 8.17 | 7.28 | 7.51 |
| Tick a todo: input to commit | 2.33 | 2.39 | 4.75 |
| Tick a row: input to commit | 4.14 | 3.79 | 6.53 |
| Type a character: input to commit | 9.89 | 8.11 | 11.0 |
| Typing: CPU time per keystroke | 13.4 | 13.2 | 16.2 |
| Scroll: CPU per flick (% of one core) | 8.5 | 6.5 | 19.5 |
| Scroll: dropped frames, all 30 flicks | 0 | 8 (in one flick) | 0 |
| Memory 3 s after start (MB) | 25.9 | 25.9 | 19.3 |
| Memory with the 1000 rows open (MB) | 73.9 | 65.7 | 71.4 |
| Memory after the bench (MB) | 84.1 | 81.0 | 84.7 |
| `.app` zipped (MB) | 5.86 | 5.88 | 9.63 |
| Clean Release build (s) | 15.1 | 16.8 | 42.9 |

Medians, milliseconds unless noted; n as in the full table below. The small cold start moved by 15 ms, within this measurement's spread (p90 414 against 376 ms before); React Native's moved by 12 ms in the same run. The 8 dropped frames were one hitch of 121 ms in the eighth flick of Tern's third run, long after the list had finished rendering; two more runs of Tern's scenario afterwards dropped none in 20 flicks. Build times moved for both apps (React Native's clean build went from 37 to 43 s): the Mac was busier.

### Before and after: Android emulator

| | Tern before | Tern after | React Native (same run) |
|---|---|---|---|
| Cold start, default: Fully drawn | 126 | 117 | 122 |
| Cold start, 1000-row tab: Fully drawn | 231 | 135 | 126 |
| Cold start, 1000-row tab: frame since process start | 199 | 102 | 88 |
| Open the 1000-row tab: input to drawn frame | 103 | 20.5 | 22.2 |
| Delete the first todo: input to drawn frame | 26.5 | 25.2 | 26.2 |
| Tick a todo: input to drawn frame | 28.5 | 24.2 | 26.4 |
| Tick a row: input to drawn frame | 10.2 | 8.18 | 24.9 |
| Type a character: input to drawn frame | 12.6 | 11.2 | 29.1 |
| Typing: CPU time per keystroke | 7.32 | 7.50 | 12.2 |
| Scroll: CPU per flick (% of one core) | 15.2 | 15.3 | 25.4 |
| Scroll: janky frames (`gfxinfo`) | 1.47 % | 1.48 % | 0.81 % |
| Memory 3 s after start (MB PSS) | 43.7 | 44.1 | 50.2 |
| Memory with the 1000 rows open (MB PSS) | 93.1 | 78.1 | 84.5 |
| Memory after the bench (MB PSS) | 101 | 92.8 | 155 |
| APK, arm64-v8a (MB) | 9.53 | 9.56 | 20.1 |
| Clean Release build (s) | 11.6 | 10.2 | 33.9 |

### Before and after: iPhone 15 Pro

The phone was locked when the suite was run again, so `run-ios-device.sh` couldn't launch the apps, and the iPhone table further down is still the one from before. These are the numbers from development runs of the same build with the same XCUITest and probe: one scenario run (n = 10 for the taps), and 10 cold starts each. They are preliminary and will be replaced by a full run.

| | Tern before | Tern after (preliminary) | React Native (before) | Target |
|---|---|---|---|---|
| Cold start, default: frame since process start | 108 | about 110 | 86.8 | ≤ 90 |
| Cold start, 1000-row tab: frame since process start | 214 | 129 | 97.8 | ≤ 120 |
| Open the 1000-row tab: input to commit | 135 | 56–59 | 37.9 | ≤ 50 |
| Delete the first todo: input to commit | 29.3 | 26.1 | 12.9 | ≤ 15 |
| Tick a todo: input to commit | 12.2 | 9.5 | 10.7 | |
| Tick a row: input to commit | 19.7 | 17.1 | 17.8 | |
| Type a character: input to commit | 13.9 | 14.0 | 16.3 | |
| Memory 3 s after start (MB) | 20.4 | 20.0 | 14.5 | |

None of the four targets is reached on the phone:

- **Opening the tab** is now 56–59 ms to commit: about 30 ms of JavaScript in Go (the tab's update, which still destroys the 500 todos' rows and creates the first rows and their proxies), 12 ms applying the 114 patches in Swift (2.6 ms of it decoding them), and the layout. The filter that counts ticked rows still touches all 1000 rows once.
- **Starting on the tab** is 129 ms; the first frame waits for the same work as opening it, inside the mount.
- **The small cold start** didn't change: Tern's own part went from 19 to 12 ms (fonts 4.5 → 0.3 ms, mounting 8.5 → 5.6 ms), but the view controller loads about 50 ms after the process started, and UIKit's tab and navigation bars take about 20 ms before the first commit. React Native's app has no navigation bar.
- **Delete** stays at about 26 ms. The work is Svelte's reactivity for a `splice` through a 500-item proxied array, about 3.4 ms on the M4 and 5 ms on the phone when warm; after the 700 ms pause between the bench's taps the phone takes 15–25 ms for the same code. Closing this would need Svelte to move fewer reactive values per delete (for example a list that isn't a deep proxy, `$state.raw`), which changes the app, not Tern.

## The two apps

`examples/native-todo` (Tern Native) is one Svelte component with three tabs:

- **Todos**: a field, an add button, three filter chips and a list. The bench starts it with 500 todos.
- **1000 Zeilen**: a "Notiz" text field above a scrolling list of 1000 rows, each with a checkbox, a name and a number. The status line beside the field shows the field's length and the number of ticked rows ("0 Zeichen · 143 ✓"). Typing changes that line; it doesn't filter the list.
- **Formular**: a select, a growing text area, a slider, a switch, a checkbox and a date field.

`bench/react-native-todo` is the same app in React Native 0.89.1, made with the plain React Native CLI template (`@react-native-community/cli init`, not Expo), with Hermes and the New Architecture, which the template turns on. It is written the way a React Native developer would write it, without tuning beyond that: both lists are `FlatList`s with `keyExtractor`, `React.memo` rows and stable callbacks; the 1000-row list has `getItemLayout`, since its rows have a fixed height (43 points, as Tern lays them out). The controls that core React Native no longer ships come from the usual community packages: `@react-native-menu/menu` for the select (a `UIMenu` on iOS, a popup menu on Android, as Tern uses), `@react-native-community/slider` and `@react-native-community/datetimepicker`. Safe areas come from `react-native-safe-area-context`. It has the same data, texts, colours, sizes and dark mode.

Paired screenshots (Tern on the left, React Native on the right) are in `bench/native-vs-rn/screenshots/`: `ios-todos.png`, `ios-rows.png`, `ios-form.png`, `android-todos.png`, `android-rows.png`, `android-form.png`. The visible differences: Tern's iOS host leaves more space above the title, the select's chevron glyph differs, and React Native's date field shows the date in English on iOS.

## Versions

| | |
|---|---|
| Mac | MacBook Air, Apple M4, 16 GB |
| Xcode | 27.2 (27B52), iOS 27.2 Simulator runtime, simulator "Tern Native Spike" (iPhone 17) |
| iPhone | iPhone 15 Pro (A17 Pro, 120 Hz ProMotion), iOS 27.2.1, connected over Wi-Fi; both apps signed Release builds for arm64 |
| Android | emulator AVD `tern36`: Android 16 (API 36), Google APIs arm64-v8a image, 1080 × 2400 at 420 dpi, 60 Hz, 2 GB RAM, 4 cores |
| Tern | branch `native` (Tern Native Phase 2, milestone 3), Go 1.27.5, Svelte 5.60.2 |
| React Native | 0.89.1, React 19.3.0, Hermes `hermes-v260318099.0.9` (`hermes-engine` 260318099.0.9, prebuilt), New Architecture (Fabric, TurboModules), the prebuilt React Native core for iOS (the 0.89 default) |
| Android build | Gradle wrapper and Android Gradle plugin from the template, compileSdk 37, NDK 28.2.13676358, Kotlin 2.3.21, JDK 17 (JetBrains Runtime 17.0.14) |
| iOS build | CocoaPods 1.16 on Ruby 3.4.6 |

## Method

Everything runs from `bench/native-vs-rn/`, one command per platform (see [Reproducing](#reproducing)).

### One probe in both apps

The same measuring code is compiled into both apps: `probe/ios/BenchProbe.swift` and `probe/android/BenchProbe.java`. It only does something when the app is launched with `-probe`. It knows nothing about Tern or React Native; it looks at UIKit and at Android's views:

- **Input.** On iOS it hooks `UIApplication.sendEvent`, on Android the window's callback, so it sees each touch when the app receives it, before either framework does. On Android typing is timed from a `TextWatcher` that the probe puts on the focused field: its `beforeTextChanged` is the moment the keyboard changes the text, before the app's own listeners react. On iOS the probe types itself (see below) and starts the clock right before inserting the character.
- **The result.** Both apps show a status line above their list: "333 offen · 500 insgesamt" on the todo screen, "0 Zeichen · 143 ✓" on the 1000-row screen. Ticking, deleting and typing all change it, in the same update as the rest of the change. The probe finds that text in the view tree (a `UILabel`, React Native's paragraph view, an Android `TextView`, React Native's Android text view, or Tern's Android text runs, which carry their text as the content description) and watches it.
- **Where the clock stops.**
  - iOS, "commit": the end of the main run-loop pass in which the status line changed (a `kCFRunLoopBeforeWaiting` observer, where Core Animation commits the frame to the render server). "frame": the target time of the next display refresh after that commit (`CADisplayLink.targetTimestamp`), about when it is on screen.
  - Android, "drawn frame": the pre-draw of the first frame whose view tree shows the change (a `ViewTreeObserver.OnPreDrawListener`), on the UI thread, before the render thread and the GPU. Both apps use the same Android rendering pipeline after that point.
- **Scrolling.** While a finger is down or the largest scroll view moves, the probe counts display refreshes (`CADisplayLink` on iOS, `Choreographer` on Android) and refreshes that came late, and counts the "Zeile N" texts inside the visible part of the list each frame, to find frames where rows that should be visible were missing (blank areas, which a list that renders rows late shows).
- **CPU** is the whole process's CPU time (all threads: for React Native that includes the JavaScript thread), from `getrusage` on iOS and `Process.getElapsedCpuTime` on Android, and on Android also from `/proc/<pid>/stat` read over adb.
- **Memory** on iOS is `phys_footprint` (what the `footprint` tool reports; the cold-start runs record both), on Android the PSS and RSS from `dumpsys meminfo`.

### Input

Both apps get the same steps, with real touches and keys from outside the app where the platform allows:

- **iOS**: an XCUITest (`ios-driver/`) drives either app by its bundle identifier. It taps at coordinates: the tick circle of the first todo (x = 45 pt on the row of the first "×"), the first "×", the "1000 Zeilen" tab, the boxes of rows 2 to 11 (x = 30 pt), the note field, and flicks the list (300 points at 3000 points per second, five up and five down, 2.5 s apart). XCUITest can't type character by character with a timestamp the app can see, so once the note field has the keyboard, the probe inserts "Hallo Welt, 1000 Zeilen" itself, one character every 300 ms, through `UIKeyInput.insertText`, the call the keyboard uses.
- **Android**: `adb shell input` for everything: `input tap` at the same positions (in dp), `input swipe` for the flicks (150 dp each way in 50 ms, ten flicks), and `input text` per character for the typing, through the keyboard. Positions come from `uiautomator dump`.

The scenario, in both: start with 500 todos; tick the first todo 10 times; delete the first todo 10 times; open the 1000-row tab; tick 10 rows; flick 10 times; type 23 characters. Three runs per app, alternating between the apps.

### Cold start

The app's process is killed and launched again, 12 times per app after one warm-up launch (the first launch after an install verifies the code and is slower in both).

- **iOS**: the probe's "frame since process start": from the kernel's start time of the process (`kinfo_proc.p_starttime`) to the display refresh after the first commit that shows the todo list's status line, and "launch command to frame": from `xcrun simctl launch` on the Mac to that frame, on the Mac's clock, which the Simulator shares.
- **Android**: `am start -W`'s `TotalTime` (to the activity's first drawn frame, which for React Native may still be empty), and "Fully drawn": the probe calls `Activity.reportFullyDrawn()` at the first frame that shows the status line, and Android logs the time from the launch intent. Fully drawn is the number to compare.

Two variants: the default app (3 todos, the todo tab) and the 1000-row tab at start (`-todos 500 -tab rows`).

### Builds, size and the development loop

`build.sh` times, per platform: a **clean** Release build (the project's own build output deleted; tool caches warm: Go's build cache, Gradle's caches, CocoaPods' cache, React Native's prebuilt binaries), for Tern also with an **empty Go build cache** (everything Go compiled from source), and an **incremental** build after changing one string in the app's source. React Native's Android build is for arm64-v8a only, as Tern's is; the default four-ABI APK is measured for its size. Gradle's daemon is stopped before the clean build. `pod install` (41 s the first time, with downloads) is not part of the iOS build time.

Size: on iOS the `.app` bundle and the bundle zipped (what an `.ipa` compresses to; App Store thinning and encryption change the real download), on Android the APK.

The development loop (`dev-loop-ios.sh`) saves a change to the status line's text eight times. For Tern: `tern native dev`, from the save to the line "vN on screen" that it prints when the dev host reports the new views applied (which includes that report's trip back to the Mac). For React Native: a Debug build with Metro and Fast Refresh, from the save to the probe's commit of the new text. Both on the Mac's clock.

## iPhone 15 Pro

This section is from before the changes above (see [Before and after: iPhone 15 Pro](#before-and-after-iphone-15-pro) for preliminary numbers after them). Both apps as signed Release builds (team-signed, arm64), installed with `devicectl` over Wi-Fi, driven by the same XCUITest as on the Simulator (it ran reliably over Wi-Fi, so the in-app scripted mode wasn't needed). Both apps' `Info.plist` sets `CADisableMinimumFrameDurationOnPhone`, so `CADisplayLink`, scrolling and animations run at up to 120 Hz in both; the probe asks its display link for 120 Hz. `run-ios-device.sh` builds, installs and measures. Cold starts are launched with `devicectl device process launch --terminate-existing`; the time is the probe's "frame since process start", the same as on the Simulator (the launch command's time isn't comparable over Wi-Fi). There is no `footprint` tool on the phone, so memory is the probe's `phys_footprint`.

| | Tern median | p90 | p95 | React Native median | p90 | p95 | n (each) |
|---|---|---|---|---|---|---|---|
| Cold start, default: frame since process start | 108 | 117 | 125 | 86.8 | 97.9 | 99.6 | 12 |
| Cold start, 1000-row tab: frame since process start | 214 | 224 | 230 | 97.8 | 99.8 | 100 | 12 |
| Tick a todo (500 todos): input to commit | 12.2 | 13.8 | 14.0 | 10.7 | 11.8 | 12.2 | 30 |
| Tick a todo: input to frame | 25.4 | 25.5 | 25.5 | 25.7 | 25.8 | 25.8 | 30 |
| Delete the first todo: input to commit | 29.3 | 31.9 | 32.3 | 12.9 | 14.2 | 15.3 | 30 |
| Delete the first todo: input to frame | 50.4 | 50.5 | 50.5 | 25.8 | 25.8 | 25.8 | 30 |
| Open the 1000-row tab: input to commit | 135 | 137 | 137 | 37.9 | 44.5 | 44.5 | 3 |
| Open the 1000-row tab: input to frame | 145 | 150 | 150 | 46.8 | 59.1 | 59.1 | 3 |
| Tick a row (1000 rows): input to commit | 19.7 | 20.9 | 21.6 | 17.8 | 20.3 | 20.5 | 30 |
| Tick a row: input to frame | 33.9 | 42.2 | 42.2 | 33.7 | 34.0 | 34.0 | 30 |
| Type a character (1000 rows): input to commit | 13.9 | 15.7 | 16.0 | 16.3 | 19.6 | 22.3 | 69 |
| Type a character: input to frame | 27.4 | 31.4 | 32.0 | 33.5 | 43.1 | 45.8 | 69 |
| Typing: CPU time per keystroke | 19.3 | 19.8 | 19.8 | 27.8 | 28.1 | 28.1 | 3 runs |
| Scroll: dropped frames per flick (120 Hz) | 0 | 0 | 0 | 0 | 0 | 0 | 30 flicks |
| Scroll: frames with visible rows missing | 0 | 0 | 0 | 0 | 0 | 0 | 30 flicks |
| Scroll: worst frame interval | 8.34 | 8.37 | 8.37 | 8.37 | 8.37 | 8.37 | 30 flicks |
| Scroll: CPU per flick (% of one core) | 13.1 | 14.2 | 14.3 | 36.1 | 36.9 | 37.2 | 30 flicks |
| Memory 3 s after start, default (MB footprint) | 20.4 | 20.5 | 20.6 | 14.5 | 14.6 | 14.8 | 12 |
| Memory with the 1000 rows open (MB) | 64.0 | 64.3 | 64.3 | 62.3 | 62.6 | 62.6 | 3 |
| Memory after the bench (MB) | 70.9 | 71.5 | 71.5 | 79.7 | 83.2 | 83.2 | 3 |

Over all flicks: Tern 7766 frames at 120 Hz with none dropped; React Native 7706 with one dropped (a 16.7 ms interval in one of 30 flicks).

| | Tern | React Native |
|---|---|---|
| `.app` (signed, arm64) | 15.7 MB | 14.9 MB |
| `.app` zipped | 5.8 MB | 5.0 MB |

On the phone, "input to frame" moves in steps of one refresh (8.3 ms): the commit decides on which refresh the change appears, and the display shows it one or two refreshes after the commit in both apps. A tick shows on the same refresh in both apps; a delete in the list of 500 todos shows three refreshes (25 ms) later in Tern.

How the iPhone differs from the Simulator:

- **Cold start.** On the Simulator the small app started in the same time in both; on the iPhone React Native is 21 ms faster (87 against 108 ms), and on the 1000-row tab twice as fast (98 against 214 ms).
- **Delete.** On the Simulator both took about 8 ms; on the iPhone Tern takes 29 ms against React Native's 13 ms. Tern's commit holds the Svelte update, the layout of the changed list and the view patches, all in the tap's event; React Native's `FlatList` renders only its window of rows. Where Tern's 29 ms go wasn't profiled. The iPhone's cores are slower than the M4's, and the difference shows here and not on the Simulator.
- **Tick.** On the Simulator Tern committed in half React Native's time; on the iPhone the two are within 2 ms and show on the same refresh.
- **Size.** The Simulator build of React Native holds two architectures (arm64 and x86_64, from the prebuilt React Native and Hermes frameworks), so its Simulator size is not comparable. For the phone, React Native's app is 0.8 MB smaller zipped.
- **Memory after the bench.** Equal on the Simulator, 9 MB lower for Tern on the iPhone.
- **CPU while scrolling.** At 120 Hz React Native's share grows to 36 % of a core against Tern's 13 %.

## iOS Simulator

After the changes above. Medians, with p90 and p95; n is the number of samples. Latencies are in milliseconds.

| | Tern median | p90 | p95 | React Native median | p90 | p95 | n (each) |
|---|---|---|---|---|---|---|---|
| Cold start, default: frame since process start | 365 | 414 | 480 | 352 | 398 | 406 | 12 |
| Cold start, default: launch command to frame | 462 | 542 | 633 | 484 | 511 | 562 | 12 |
| Cold start, 1000-row tab: frame since process start | 358 | 382 | 390 | 374 | 385 | 407 | 12 |
| Cold start, 1000-row tab: launch command to frame | 452 | 490 | 504 | 474 | 497 | 521 | 12 |
| Tick a todo (500 todos): input to commit | 2.39 | 6.53 | 8.08 | 4.75 | 5.86 | 6.32 | 30 |
| Tick a todo: input to frame | 16.1 | 16.1 | 16.1 | 16.1 | 16.1 | 16.1 | 30 |
| Delete the first todo: input to commit | 7.28 | 9.95 | 12.0 | 7.51 | 8.25 | 8.38 | 30 |
| Delete the first todo: input to frame | 16.1 | 16.1 | 16.1 | 16.0 | 16.1 | 16.1 | 30 |
| Open the 1000-row tab: input to commit | 34.6 | 52.4 | 52.4 | 38.2 | 62.7 | 62.7 | 3 |
| Open the 1000-row tab: input to frame | 58.1 | 68.9 | 68.9 | 54.5 | 79.1 | 79.1 | 3 |
| Tick a row (1000 rows): input to commit | 3.79 | 4.21 | 4.43 | 6.53 | 7.49 | 7.80 | 30 |
| Tick a row: input to frame | 16.0 | 16.1 | 16.1 | 16.0 | 16.1 | 16.1 | 30 |
| Type a character (1000 rows): input to commit | 8.11 | 14.5 | 19.2 | 11.0 | 17.6 | 21.8 | 69 |
| Type a character: input to frame | 27.3 | 41.7 | 45.7 | 34.2 | 45.3 | 49.3 | 69 |
| Typing: CPU time per keystroke | 13.2 | 16.7 | 16.7 | 16.2 | 19.1 | 19.1 | 3 runs |
| Scroll: dropped frames per flick | 0 | 0 | 1 | 0 | 0 | 0 | 30 flicks |
| Scroll: frames with visible rows missing | 0 | 0 | 0 | 0 | 0 | 0 | 30 flicks |
| Scroll: worst frame interval | 16.7 | 16.7 | 33.3 | 16.7 | 16.7 | 16.7 | 30 flicks |
| Scroll: CPU per flick (% of one core) | 6.5 | 7.6 | 7.7 | 19.5 | 20.8 | 21.5 | 30 flicks |
| Memory 3 s after start, default (MB footprint) | 25.9 | 26.2 | 26.2 | 19.3 | 19.5 | 19.6 | 12 |
| Memory with the 1000 rows open (MB) | 65.7 | 69.6 | 69.6 | 71.4 | 71.7 | 71.7 | 3 |
| Memory after the bench (MB) | 81.0 | 81.4 | 81.4 | 84.7 | 85.2 | 85.2 | 3 |

Over all flicks: Tern 5101 frames scrolled with 8 dropped, all in one flick (a 121 ms hitch in the eighth flick of the third run; two more runs afterwards dropped none), React Native 5145 with none dropped.

Builds, size and development (one build each; development loop: 8 saves):

| | Tern | React Native |
|---|---|---|
| Clean Release build | 16.8 s | 42.9 s |
| Clean, empty Go build cache | 32.4 s | – |
| Incremental build (one string changed) | 14.1 s | 7.1 s |
| `.app` on disk (Simulator) | 15.7 MB (arm64) | 28.6 MB (arm64 and x86_64) |
| `.app` zipped | 5.9 MB | 9.6 MB |
| Save to on screen (median, p90) | 144 ms, 1196 ms | 158 ms, 190 ms |

Tern's p90 in the development loop is the first save after `tern native dev` started (1.2 s); the other seven took 123–153 ms. `tern native dev`'s own figure, from the start of Vite's build, was 102–133 ms for those.

## Android emulator

After the changes above. Medians, with p90 and p95. "Drawn frame" is the pre-draw of the first frame that shows the change.

| | Tern median | p90 | p95 | React Native median | p90 | p95 | n (each) |
|---|---|---|---|---|---|---|---|
| Cold start, default: `am start -W` TotalTime | 85 | 95 | 100 | 90 | 96 | 113 | 12 |
| Cold start, default: Fully drawn | 117 | 129 | 131 | 122 | 135 | 146 | 12 |
| Cold start, default: frame since process start | 84 | 91 | 95 | 86 | 97 | 100 | 12 |
| Cold start, 1000-row tab: `am start -W` TotalTime | 89 | 97 | 116 | 91 | 95 | 96 | 12 |
| Cold start, 1000-row tab: Fully drawn | 135 | 158 | 172 | 126 | 140 | 143 | 12 |
| Cold start, 1000-row tab: frame since process start | 102 | 123 | 147 | 88 | 102 | 107 | 12 |
| Tick a todo (500 todos): input to drawn frame | 24.2 | 33.3 | 53.9 | 26.4 | 33.2 | 55.0 | 30 |
| Delete the first todo: input to drawn frame | 25.2 | 29.9 | 31.4 | 26.2 | 32.4 | 33.3 | 30 |
| Open the 1000-row tab: input to drawn frame | 20.5 | 31.6 | 31.6 | 22.2 | 34.5 | 34.5 | 3 |
| Tick a row (1000 rows): input to drawn frame | 8.2 | 17.1 | 45.8 | 24.9 | 32.7 | 59.7 | 30 |
| Type a character (1000 rows): input to drawn frame | 11.2 | 16.7 | 17.0 | 29.1 | 34.2 | 34.8 | 69 |
| Typing: CPU time per keystroke | 7.5 | 7.7 | 7.7 | 12.2 | 12.5 | 12.5 | 3 runs |
| Scroll: late frames at the UI thread (Choreographer) | 0 | 0 | 0 | 0 | 0 | 0 | 3 runs |
| Scroll: frames with visible rows missing | 0 | 0 | 0 | 0 | 0 | 0 | 3 runs |
| Scroll (`gfxinfo`): frames rendered | 1352 | 1358 | 1358 | 1350 | 1351 | 1351 | 3 runs |
| Scroll (`gfxinfo`): janky frames | 20 (1.48 %) | 21 | 21 | 11 (0.81 %) | 11 | 11 | 3 runs |
| Scroll (`gfxinfo`): frame time p90 / p99 | 18 / 22 | | | 18 / 22 | | | 3 runs |
| Scroll: CPU over the 10 flicks (% of one core) | 16.6 | 16.6 | 16.6 | 27.7 | 27.8 | 27.8 | 3 runs |
| Memory 3 s after start, default (MB PSS) | 44.1 | 44.6 | 44.8 | 50.2 | 50.3 | 50.3 | 12 |
| Memory 3 s after start, default (MB RSS) | 140 | 140 | 140 | 153 | 153 | 153 | 12 |
| Memory with the 1000 rows open (MB PSS) | 78.1 | 78.1 | 78.1 | 84.5 | 84.6 | 84.6 | 3 |
| Memory with the 1000 rows open (MB RSS) | 176 | 177 | 177 | 188 | 190 | 190 | 3 |
| Memory after the bench (MB PSS) | 92.8 | 93.2 | 93.2 | 155 | 156 | 156 | 3 |
| Memory after the bench (MB RSS) | 196 | 197 | 197 | 263 | 264 | 264 | 3 |

`gfxinfo` is reset before the first flick and dumped after the last; it covers the flicks and the 2.5 s pauses between them. Its "janky" counts frames that missed their deadline anywhere in the pipeline, including the render thread; the probe's Choreographer count only sees the UI thread, where neither app was late.

| | Tern | React Native |
|---|---|---|
| Clean Release build | 10.2 s | 33.9 s |
| Clean, empty Go build cache | 25.8 s | – |
| Incremental build (one string changed) | 8.6 s | 6.1 s |
| APK, arm64-v8a | 9.6 MB | 20.1 MB |
| APK, the template's four ABIs | – | 54.8 MB |

`TotalTime` is about the same for both: it ends at the activity's first frame, which for React Native is usually still empty and for Tern already shows the todos. Fully drawn is the comparable number.

## What the numbers measure, and what they don't

- **"Input to commit" and "input to drawn frame" are not "on glass".** They stop when the main thread hands the frame on. On the Simulator, "input to frame" adds the wait for the next display refresh: every tap here lands in the next frame (16.7 ms at 60 Hz) in both apps, so both look the same to a user, and the commit times say how much of the frame budget each framework used.
- **The tick and delete commits differ by a few milliseconds on the Simulator.** At 60 Hz a frame is 16.7 ms, and at 120 Hz 8.3 ms. On the iPhone at 120 Hz the ticks still show on the same refresh in both apps; the delete doesn't (see the iPhone section).
- **Typing on iOS is dominated by UIKit.** Inserting a character into a `UITextField` costs both apps 8–10 ms on the Simulator before either framework runs (the text system, autocorrection, the keyboard). The difference between the frameworks is a small part of the number.
- **Opening the 1000-row tab** is where the designs differ most. Both now render the first rows at once and the rest in batches: `FlatList` 10 rows, then batches; Tern 20 rows, then 40 per tick, on the main thread between frames. Once all rows are rendered, Tern holds all 1000 in its element tree and lays them out, and only the views are windowed (about 210 views at rest, at most about 320 while scrolling); `FlatList` keeps a window of rendered rows.
- **Blank rows.** Neither app showed a frame with visible rows missing during the flicks: `FlatList` kept up with these flicks on the Simulator and the emulator. Faster flings or a slower phone could change that for either app.
- **Memory** on iOS is the footprint (dirty and compressed memory), on Android PSS, which includes the app's share of the runtime's and zygote's memory. React Native's Hermes and Tern's Go heap grow differently: Go keeps freed memory a while before it returns it. The "after the bench" number is taken 2 s after the typing ends.
- **CPU** counts every thread of the process. React Native's includes the JavaScript thread, Tern's the Go runtime's threads.

## Fairness caveats

- Simulator and emulator, apart from the iPhone section. The Simulator's CPU is the Mac's, faster than a phone's; the emulator is a 4-core VM. The iPhone 15 Pro numbers come from one phone, connected over Wi-Fi (installs and log retrieval only; the measurements run on the phone). There are no Android phone numbers.
- React Native's Simulator build contains arm64 and x86_64 code, so its Simulator size overstates the app; use the iPhone sizes for iOS.
- One machine, one run of the whole suite per platform, sequential, with the other platform's emulator or simulator idle. Each scenario ran three times per app, alternating.
- React Native's iOS build uses the prebuilt React Native core, the default since 0.81; with a source build its clean build takes several minutes longer. Tern's clean build relies on a warm Go build cache; the "empty Go build cache" row shows it without.
- React Native's Android build is arm64-only (`-PreactNativeArchitectures=arm64-v8a`), as Tern's. The template's default builds four ABIs: the APK is then 54.8 MB, and the build is longer. The Android Play Store would deliver an arm64 split of an App Bundle, which is close to the arm64 APK.
- No production minification on Android: the template ships `enableProguardInReleaseBuilds = false`; R8 would shrink the React Native APK's dex. Tern's APK has no R8 either.
- The React Native app uses three community packages for controls; each adds native code to the app. A React Native app that needs these controls has them.
- Typing on iOS is inserted by the probe, not by the keyboard process: the same call for both apps, but not the full keyboard path.
- The probe itself costs a little: a run-loop observer or pre-draw listener per frame, and a walk over the visible rows while scrolling. It runs the same in both.

## Where Tern wins, where it loses, and why

**Tern wins**

- **App size on Android**: half React Native's arm64 APK (9.5 against 20.1 MB, neither shrunk with R8). On the iPhone it is the other way round, slightly (see below). Tern's app is the Go code (the compiled Svelte bundle, the layout and the runtime) and a small host. React Native carries Hermes, the React Native core, Fabric's C++ and the JavaScript bundle.
- **Clean builds**: Go compiles and links the app in seconds, and the Android APK is built without Gradle. React Native's builds go through CocoaPods' targets or Gradle with Kotlin, C++ (CMake) and the JS bundler.
- **CPU while scrolling**: less than half of React Native's everywhere, about a third on the iPhone at 120 Hz. Tern's windowing runs in Go on the main thread: the host reports the offset every quarter screen, and Go adds and removes the rows' views. React Native sends scroll events to JavaScript, where `FlatList` computes which rows to render and React renders them, then Fabric mounts the new views.
- **Typing on the 1000-row screen, and small updates on the Simulator and Android**: a typed character commits in 13.9 against 16.3 ms on the iPhone and shows about one refresh sooner; ticking a todo or a row commits in about half of React Native's time on the Simulator (on the iPhone the ticks are within 2 ms); on the Android emulator a ticked row or a typed character is drawn in 10–13 ms against React Native's 27–28 ms. Tern runs the Svelte update, the layout and the view patches synchronously inside the tap's event, in one pass. React Native posts the event to the JavaScript thread, renders, commits the shadow tree and mounts on the main thread in a later run-loop pass.
- **Memory after the bench on the iPhone**: 71 against 80 MB.
- **Memory on Android**: PSS at idle is 44 MB against 50 MB, and after the bench 101 MB against 156 MB. After scrolling and typing, React Native's process holds the rendered rows' shadow nodes, Hermes' heap and the Java views; Tern's Go heap holds the element tree, which it had from the start (with the rows open, Tern is higher: 93 against 85 MB).

**Tern loses**

- **Showing a large screen on the iPhone**: starting on the 1000-row tab and switching to it were both slower, 214 against 98 ms to start and 135 against 38 ms to switch. Tern now renders the first 20 rows of a long list and the rest on later ticks, as `FlatList` does: on the Simulator and the Android emulator Tern now opens the tab as fast as React Native and starts on it as fast or within 10 ms, and on the iPhone it is about 129 and 56–59 ms (preliminary). What remains on the phone is the tab's update in the compiled bundle (destroying the 500 todos' rows, creating the first rows, a filter over all 1000) and applying the views in Swift.
- **Memory at idle on iOS**: 20 MB against 15 MB on the iPhone (26 against 19 MB on the Simulator) for the small app. The Go runtime and its heap, the compiled bundle and the CSS layouter are loaded up front. With the 1000 rows open Tern used to be a little higher too; it is now lower (66 against 71 MB on the Simulator, 78 against 85 MB PSS on Android).
- **Janky frames in Android's `gfxinfo`**: 1.5 % of the frames during the flicks against 0.8 %. The UI thread wasn't late in either app; the difference is later in the pipeline. Why wasn't measured; a render-thread trace (Perfetto) would show it.
- **Deleting from a long list on the iPhone**: 29 against 13 ms to commit in the list of 500 todos, three refreshes later on screen; about 26 ms after the changes. The time is Svelte's reactivity for a `splice` through the 500-item proxied array, and on the phone it triples after the app has been idle (see [Before and after](#start-up-and-long-lists-before-and-after)).
- **Cold start on the iPhone**: 108 against 87 ms for the small app, about the same after the changes. On the Simulator and the Android emulator the two are equal. Tern's own start takes 12 ms of it; the rest is the process start before the view controller loads and UIKit's tab and navigation bars.
- **One hitch while scrolling on the Simulator**: in the run after the changes, one flick of Tern's 30 had a 121 ms frame (8 dropped frames); two more runs had none. Its cause wasn't found.
- **App size on the iPhone**: 5.8 against 5.0 MB zipped, 15.7 against 14.9 MB installed. The Go runtime and the layouter in one binary weigh about as much as Hermes and the React Native core.
- **Incremental builds**: changing one string rebuilds the Go package of the whole bundle and runs `gomobile bind` again (8–13 s); React Native only rebundles the JavaScript (6–7 s). In development the difference doesn't apply: both reload in about 150 ms.
Tern has no JavaScript engine to start, but that isn't an advantage at cold start: starting the Go runtime and mounting the compiled bundle costs as much as Hermes with its precompiled bytecode, or more on the iPhone.

## What wasn't measured

- **Android phones.** Only the emulator.
- **Builds and the development loop on the iPhone.** Build times are the Mac's and don't depend on the target; the development loop was measured on the Simulator only.
- **The development loop on Android.** The emulator's clock isn't the Mac's, so the save-to-screen time would need a clock offset; Tern's own figure for it is in [Development](development.md#android-emulator-and-phone) (160–200 ms).
- **Blank areas under very fast flings**, accessibility, battery, and JavaScript-heavy work such as large JSON parsing.
- **React Native with Expo**: this used the plain CLI template. Expo's prebuild produces a similar native project with more modules.

## Reproducing

```bash
bench/native-vs-rn/setup-toolchain.sh     # once: Ruby, CocoaPods, the NDK, links to the external drive
cd bench/react-native-todo && npm ci && cd ios && bundle exec pod install && cd ../../..
bench/native-vs-rn/run-ios.sh             # builds, measures, writes results/ios-*
$ANDROID_HOME/emulator/emulator -avd tern36 -partition-size 4096 -no-snapshot-save &
bench/native-vs-rn/run-android.sh         # builds, measures, writes results/android-*
DEVICE=<udid> TEAM=<team> bench/native-vs-rn/run-ios-device.sh   # the iPhone, results/ios-device*
bench/native-vs-rn/dev-loop-ios.sh        # the development loop on the Simulator
bench/native-vs-rn/screenshots.sh ios     # the paired screenshots (and android)
```

`env.sh` keeps every cache, toolchain and build output on the external drive (`BENCH_DISK`). `COLD_RUNS` and `SCENARIO_RUNS` change the number of runs; `SKIP_BUILD=1` measures what is built.

The raw results are in `bench/native-vs-rn/results/`: `ios/`, `ios-device/` and `android/` hold the probe's JSON lines per run (and `dumpsys gfxinfo` per Android scenario), `<platform>-samples.csv` every sample, `<platform>-summary.json` the statistics per metric, `<platform>-tables.md` all metrics as a table, `<platform>-build.json` the build times and sizes, and `ios-devloop.jsonl` the development loop.

### What was installed for React Native

Everything went into one cache directory on an external drive (paths below are relative to it) unless noted:

| What | Where | Size |
|---|---|---|
| Ruby 3.4.6 (Homebrew's portable Ruby, from GitHub, SHA-256 checked; no Homebrew) | `rn-bench/ruby` | 38 MB |
| Bundler | `rn-bench/gems` | 3 MB |
| CocoaPods 1.16 and the Gemfile's gems | `bench/react-native-todo/vendor/bundle` (the template's setting) | 27 MB |
| CocoaPods' download cache and specs | `rn-bench/cocoapods-cache`, `cocoapods` | 637 MB |
| React Native's prebuilt iOS binaries (core, Hermes) | `rn-bench/ReactNative-prebuilt`, linked from `~/Library/Caches/ReactNative` (a path React Native hard-codes) | 168 MB |
| Android NDK 28.2.13676358 (the template's) | `rn-bench/android-sdk-extra`, linked into the SDK's `ndk/` | 2.8 GB |
| Gradle, the Android Gradle plugin and dependencies | `gradle` | 2.7 GB |
| npm cache | `npm` | 496 MB |
| `node_modules` | `bench/react-native-todo/node_modules` | 383 MB |
| Pods | `bench/react-native-todo/ios/Pods` | 620 MB |
| DerivedData of all iOS builds | `rn-bench/DerivedData` | 1.5 GB |
