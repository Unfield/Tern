# Roadmap to 1.0

Tern Native is experimental. This page says what it needs before it drops that label: what 1.0 promises, the work in the order it is planned, and what stays out of 1.0. Each step ships in an ordinary Tern release when it is done; there is no date for 1.0.

## What 1.0 promises

1.0 is the point where an app team can choose Tern Native for an app it would otherwise build with React Native, and keep it running across Tern releases. That means:

- **A stable API.** The `mobile` section of `tern.json`, the `tern native` commands and flags, the native module API in Go, Swift and Java, and the JavaScript APIs an app calls follow semantic versioning like the rest of Tern. A breaking change waits for a major release and comes with an upgrade note.
- **No known blocker for common apps.** The things nearly every app has (forms with the keyboard up, menus and pickers, signed-in images, lists that scroll to a row, links into the app, text that truncates) work on both platforms.
- **Proven outside our examples.** At least one real app, not written for Tern, ported and run on real phones, iPhone and Android, including an older Android phone, and shipped through TestFlight and a Google Play testing track.
- **Tested in CI.** The iOS and Android hosts are exercised on every change in CI, not only the Go side headless.
- **Documented limits.** Every page's "Not supported" list is what is left after 1.0, and none of it is a surprise in a typical app.

## 1. Blockers for real apps (done)

What a team porting an app hits in its first day. Done in the release after v1.35.0:

| Work | What was done |
|---|---|
| Keyboard avoidance | The hosts tell Go how much of the page the keyboard covers; Go lays the page out above it and scrolls the focused field into view, on both platforms. A chat composer at the bottom of a full-height layout stays above the keyboard. |
| Popovers close on an outside tap | An outside tap closes the popover and later taps keep working (`DatePicker`, `TimePicker`, `ColorPicker`, `Menu`, `Select`-like components). |
| Cookies on image requests | Images on the app's own server load with the session cookies Go holds; images on other hosts, and redirect hops to them, get none. |
| Scrolling from script | `scrollTo`, `scrollBy`, `scrollIntoView` (with `block`, `inline` and smooth scrolling) and `scrollTop`, on the page and on scroll views. `ChatThread` keeps to its newest message, `EventCalendar` opens at `scrollToHour`, `Carousel`'s buttons scroll it. |
| Measuring from script | `getBoundingClientRect()` and the size getters from Go's layout, `ResizeObserver` after layout, `IntersectionObserver` with real visibility, thresholds and `rootMargin`. |
| Deep links | `mobile.scheme`, and `mobile.links` for universal links and App Links, open the matching route at launch and while running; `onOpenURL` can handle a link first; the Tern server serves `apple-app-site-association` and `assetlinks.json` from `tern.json`. |
| Truncating text | `text-overflow: ellipsis` and `-webkit-line-clamp`, in Go's layout. |
| Pressed and focus styles | `:active` while a finger is down on a tappable element, `:focus`, `:focus-visible` and `:focus-within`. |
| Keyboard hints | `inputmode`, `enterkeyhint`, `autocomplete`, `readonly`, `setSelectionRange()` and `select()`. |
| Android fixes | Fields show the start of their text; a drag on a slider while the page still flings goes to the slider. |

Left from this step:

- Universal links and App Links were checked with the generated entitlement, intent filter and served files, but not end to end: that needs a release build signed with a profile that allows Associated Domains, and a public domain. URL scheme links were checked on the iOS Simulator and the Android emulator, at launch and while running.
- A deep link is pushed on the current tab; it can't pick a tab or replace the stack.
- `TimePicker` should now scroll the chosen time into view; it hasn't been checked on a device.
- `selectionStart` and `selectionEnd` read what script set, not what the user selected.
- On Android, a page with a large title shown is laid out as if the keyboard were taller by the title's height, so the focused field can scroll a little further than needed.
- `:hover` never matches (there is no pointer), and measuring bindings such as `bind:clientWidth` are still dropped by the native build.

## 2. Data that survives a bad connection (done)

A store app needs to start and show its last data without a network. Done in the release after step 1:

| Work | What was done |
|---|---|
| Cached page data | The app keeps the last `__data.json` response of each page it showed (per URL, query included), on disk in its cache directory, up to 20 MB. When the server can't be reached, the page gets that copy, `page.stale` and `page.cachedAt` say so, and a banner too (`mobile.offlineBanner: false` turns it off). It loads again when the phone is back online, every 30 seconds while it is shown, and when it is shown again. The cache is one user's: any change of the cookies sent to the server (signing in or out) empties it. A route that says `no-store` itself is never kept. |
| Starting offline | The first screen opens from the cache, following cached redirects, instead of the 503 page. |
| Pages without a server | A page whose route has no `Load`, actions, layout load or restricting Access rule renders on the device from the route table `tern gen` writes, with no request: offline and on the first start. `mobile.server` is optional for an app whose pages all do; the build refuses an app with a page that needs a server and none set. |
| `preloadData` that pays off | A navigation in the next 10 seconds uses what it fetched, as on the web, and a finger down on a link preloads its page. |
| Streamed data | Go hands the router each line of `__data.json` as it arrives, so `kit.Deferred` values resolve one by one. |

Left from this step:

- The cache only answers when the request fails: a server that is slow but up still makes the page wait up to the request's 60-second timeout. There is no "show the copy now, then refresh" mode.
- Only page data is cached. `fetch` from components, images (they have the hosts' own HTTP caches) and form actions need the network; a post while offline gets an error result.
- The cache is plain files in the app's sandbox, not encrypted beyond the phone's own data protection; routes with secrets must opt out with `no-store`.
- A session cookie (no "Keep me signed in") ends with the app's process, so a relaunch without the network finds the cache of a user who is no longer signed in and empties it: such an app starts on the error page.
- The banner's text is English only.

Queuing form posts while offline and syncing them later stays out of 1.0: it needs a conflict story an app has to choose, and a native module can do it today.

## 3. Look and motion (done)

What makes an app feel finished rather than correct. Done in the release after step 2:

| Work | What was done |
|---|---|
| Transitions | Svelte's `transition:`, `in:`, `out:` and `animate:` run as native animations: `fade`, `fly`, `slide`, `scale`, `blur` (as a fade), custom transitions that return `css`, and `flip`. The renderer runs a transition's `css` once against a neutral element and sends the frames; Go reads them for the element's size and the host animates (Core Animation, an Android `ValueAnimator`), with no Go or JavaScript per frame. Outros keep their element until they end; a `slide` takes it out of layout at once and moves what is below with it. CSS `transition` of `opacity`, transforms and `background-color`. Reduce Motion leaves only opacity and color. |
| Sticky positioning | `position: sticky` with `top`, in scroll views and the page: Go sends how far the view may move within its parent, and the host moves it as it scrolls. |
| Fonts | `@font-face` with TrueType files from `static` or imported by the CSS: the build inlines them into the app's CSS, Go measures with them, the hosts register them. |
| Boxes | Linear and radial gradients, `aspect-ratio`, `outline` and `outline-offset`, every `box-shadow`, and scale, rotate, skew and matrix transforms, layout-neutral. |
| SVG | `<text>` and `<tspan>` as native text, `<use>` of symbols and shapes (sprites), and gradient fills. Tern UI's charts show their labels; `ColorPicker` draws real gradients. |

Left from this step:

- A transition's `css` runs against a neutral element (100 points square, opacity 1, no transform), not the element's own computed style, so a transition that reads `getComputedStyle` gets neutral values. Transitions that only use `tick`, and `crossfade`'s `send`/`receive`, don't animate; `introstart`, `introend`, `outrostart` and `outroend` events aren't fired. `|global` is ignored.
- `animate:flip` runs when the keyed list's order or membership changed in that update; a row that moves because something above it changed size jumps.
- During a `slide` intro, siblings that move without their own animation follow the slide's progress, an approximation of the browser's per-frame layout.
- Reduce Motion was checked in Go's tests, not on a device with the setting on.
- `@keyframes` animations other than an infinite rotation still don't run (`Progress`'s indeterminate bar stands still). Done in step 4.
- Sticky `bottom`, `left` and `right` don't stick.
- Fonts: WOFF, WOFF2 and CFF-outline fonts, `unicode-range` and remote fonts aren't loaded; a variable font is used at one weight. `tern native dev` inlines fonts too, but was only checked in tests; the release builds were checked on both platforms.
- Boxes: `inset` shadows, repeating and conic gradients, more than one gradient layer, outline styles other than solid; Android has no skew for views.
- SVG: `textPath`, per-character positions, `letter-spacing` in SVG text, gradient strokes, `gradientTransform`, patterns, clip paths, masks, markers and dashes. A change to a `<symbol>` doesn't redraw the drawings that use it until they change.
- Tern UI's charts are laid out at their default width and scaled to fit, because `bind:clientWidth` isn't measured natively. Done in step 4.

## 4. Platform gaps (done)

Done in the release after step 3:

| Work | What was done |
|---|---|
| Passkeys | `navigator.credentials.create` and `get` with `publicKey`: AuthenticationServices on iOS, the platform's Credential Manager on Android 14 and later. kit serves `webcredentials` and `get_login_creds` in the app-link files, the iOS build adds `webcredentials:` domains, and the accounts package accepts the Android app's origin. Tern UI's `Passkeys` and `SignIn` work unchanged. |
| Sharing files | `navigator.share` with `files`, `navigator.canShare`. |
| Missing controls | `<select multiple>` and `<input type="color">`. |
| Right-to-left layout | `dir` and `direction` in the layout engine (text, inline flow, flex, grid, logical properties); the direction from the phone's language, `mobile.dir` or `<html dir>`; mirrored navigation and back gestures. |
| Accessibility | Landmarks for VoiceOver's rotor (container titles on Android 14 and later); `aria-labelledby` and `aria-describedby` follow the named element. |
| Biometrics | `biometrics.availability()` and `authenticate({ reason, passcode })` in `@ternkit/tern/device`: LocalAuthentication on iOS, the framework's `BiometricPrompt` on Android (strong biometrics, no AndroidX). Secure storage items set with `{ biometrics: true }` open only after the prompt: a Keychain access control on iOS, a Keystore key that needs authentication and a `CryptoObject` on Android; a face or finger enrolled later makes them unreadable. `mobile.permissions.biometrics` gives Face ID's usage description. |
| Hiding the tab bar | `data-native-tabs="hidden"` on an element of a page or layout: the tab bar slides away while that screen is on top, and its room goes to the page. |
| Sheets and full-screen modals | `data-native-presentation="sheet"` or `"fullscreen"` on a link, or `goto(url, { presentation })`: the page opens over the one shown with a stack of its own; back, a swipe down or a link to a page below closes it. |
| Signing in with a browser | `openAuthSession(url, callbackScheme, { ephemeral })`: `ASWebAuthenticationSession` on iOS, a Custom Tab (set up by hand, no AndroidX) on Android, whose callback the module takes before the router. `mobile.schemes` adds URL schemes for callbacks. |
| Secure storage on Android | Kept as it is: values don't survive a reinstall, because the Keystore key that encrypts them never leaves the phone; values a backup restored are removed. Documented in [Native modules](modules.md). |
| Leftovers | `@keyframes` of opacity and transforms; measured `bind:clientWidth` and the other size bindings; `selectionStart`/`selectionEnd`; a deep link opens in its tab. |

Left from this step:

- Passkeys were not made or used end to end: that needs a build signed for an App ID with Associated Domains, a public HTTPS domain serving the two files, and on Android a signed APK whose fingerprint the domain lists. What was checked: the JSON both ways (vitest), the served files and origins (Go tests), that both hosts compile, and the app on the simulator and emulator. No conditional mediation (autofill), no extensions (`prf`, `largeBlob`), nothing below Android 14 (the host doesn't bundle `androidx.credentials`).
- TalkBack has no landmark navigation; Android 14 and later read the container title.
- Right to left: tables, `float`, the start position of horizontal scroll views, and the static position of absolutely positioned boxes still lay out from the left. Left-to-right words in a right-to-left line keep their order, but `<bdi>`, `unicode-bidi` and right-to-left phrases in a left-to-right line rely on the platform's ordering within one run.
- `@keyframes` animate `opacity` and transforms only; other properties (colors, sizes) jump to their end. More than 8 iterations of an `alternate` finite animation are baked as 8.
- Biometrics were checked on the iOS Simulator (Face ID) and the Android emulator (fingerprint), not on a phone. On the Simulator, enrolling again keeps the enrolled set's state, so an item made unreadable by a new face was only seen on Android. Android reports a fingerprint, face or iris by the phone's features, not which one the user set up.
- `openAuthSession` on Android was checked on the emulator up to the browser: the emulator's Chrome stops at its first-run screen, which asks to accept Google's terms, so the test page's redirect was sent to the app with `adb` instead. Ephemeral Custom Tabs depend on the browser version.
- Landmarks, `<select multiple>`, the color picker and the share sheet with files were checked in Go's tests and on the simulator and emulator where noted in the pages, not with VoiceOver or TalkBack turned on.

Done after v1.46.0: native modules with [prebuilt libraries](modules.md#prebuilt-libraries) (`.xcframework`s on iOS, `.aar`s and `.jar`s on Android, by path or by a URL pinned by SHA-256), and [`<iframe>` as a native web view](web-views.md) with messages both ways. Checked on the Simulator and the emulator with `examples/native-modules`; camera and microphone in a web view weren't tried with a real call, and the remote form of a library only with a local test server.

## 5. Proof

None of this is a feature, and all of it is needed before the label goes.

- **A real app ported.** An existing app with sign-in, lists, forms and images, moved to Tern Native by its own team. Every gap it hits becomes an item above.
- **Real phones.** The benchmarks from [Compared with React Native](react-native.md) on a current iPhone and on a real Android phone, including an older, slower one, after the work above has landed.
- **Real store builds.** An app through TestFlight and a Google Play internal track with `tern native build -release` and `tern native submit`, from a distribution certificate to a build testers install.
- **Host tests in CI (done).** The Native hosts workflow builds examples/native-todo, examples/shelf and examples/ui for the iOS Simulator and an x86_64 Android emulator and drives them through the hosts with `tern native test`: taps, typing, tabs, navigation, sheets, a form the server checks, and checks of what VoiceOver or TalkBack reads. A failed step or an unasked-for crash fails it. See [Host tests](development.md#host-tests).
- **Crash reports (done).** A Go panic, an uncaught exception or Swift runtime error in the iOS host, and an uncaught exception in the Android host leave a report; the next start hands it to the app (`crashes.pending()`) or posts it to a path on the app's own server (`mobile.crashReports`). See [Crash reports](device-apis.md#crash-reports).

Left from the two done items:

- The host tests run on pull requests, not as a required check: GitHub's macOS runners can keep the iOS job queued for a long time. The Android job tests x86_64 builds on the emulator; arm64 builds are tested on Apple silicon (the same script on a Mac), not in CI.
- Script checks read the screen reader's view of the screen; there are no pixel comparisons of native screens, and no step for pickers, menus or the keyboard's return key.
- Crash reports don't catch bad memory accesses in Swift or native libraries outside Go (`SIGSEGV`, `SIGBUS`: the Go runtime owns those signals), nor the system killing the app for memory or a watchdog. A Swift runtime error's report says `SIGTRAP` without Swift's message. Stacks aren't symbolicated on the phone: an iOS report has the load address for `atos` and the app's dSYM; Android release builds aren't minified, so Java stacks are readable.

## 6. Stability (done, except the label)

Done in the release after v1.38.0:

| Work | What was done |
|---|---|
| API review | Every public surface (tern.json's `mobile` section, the commands and flags, the module API in Go, Swift and Java, the JavaScript exports, the data attributes and media query, what the server serves) is listed in [Stable API](api.md) as stable or internal. `tern native keystore -alias` became `-key-alias` (the old name warns until 1.0); `@ternkit/tern/native` no longer exports the renderer's internals and `stackURLs`; `tern -h` lists `native <command>` for both platforms. A test checks that the [CLI reference](cli.md) lists exactly the flags each command's `-h` prints. |
| Supported versions | iOS 17 and Android 11 (API 30), with the policy for raising them in [Supported versions](platforms.md#supported-versions). A `mobile.ios.deploymentTarget` below 17.0 is an error; Android's floor was already the build's `minSdkVersion`. |
| Upgrade guide | [Upgrading](upgrading.md): from v1.31.0 to now, every rename and the behaviour an app may notice. |
| The examples' tests | `make check-examples` runs the Go tests CI runs in examples/shelf, examples/ui and examples/native-todo (see CONTRIBUTING.md). |

Left from this step: dropping "experimental", which waits for the proof items of step 5. See [Releasing 1.0](#releasing-10).

## 7. Notifications for real apps (done)

Done in the release after v1.40.0:

| Work | What was done |
|---|---|
| Actions | Up to three buttons on local and push notifications, a text field (`type: 'text'`) whose text comes as `reply`; a tap reaches the app's `notificationclick`, also from a killed app, which runs without its screens. iOS categories, Android `Notification.Action` and `RemoteInput`. |
| Images | `image` (and `icon` on Android) for local notifications and pushes; on iOS a Notification Service Extension, generated with `mobile.push`, downloads a push's picture. |
| Badge | `navigator.setAppBadge` and `clearAppBadge`, and `badge` in pushes; Android has the notifications' number only. |
| Scheduling | Android sets scheduled notifications again after a reboot and an update, with exact alarms where the app may (`mobile.android.exactAlarms`), and `canScheduleExact`/`requestScheduleExact`. |
| Background pushes | A data-only push, or one with `background`, runs the app's `push` listeners when the app isn't running: iOS `content-available`, Android UnifiedPush. |
| Server | Package `push`'s `Message` has `Image`, `Icon`, `Actions`, `Category`, `Badge` and `Background`, sent to Web Push, APNs and FCM. |

Done after v1.41.0: Firebase Cloud Messaging. `mobile.android.fcm` builds it into the Android app, without Gradle: the build downloads `firebase-messaging` 26.0.3 and its runtime libraries once (pinned by SHA-256), merges their manifests and resources and shrinks them with R8 (about 0.7 MB). `pushManager.subscribe` picks FCM where Google Play services is installed, else UnifiedPush; `TernFcmService` hands messages to the same code as `TernPushReceiver`, and a new token fires `pushsubscriptionchange`, also in the background. Package `push` sends FCM data messages, so the app shows every message itself.

Left from this step:

- FCM was checked on the emulator without a Firebase project: the build, the manifest, the app's start with Firebase, `subscribe` failing with the Firebase error, and messages and a new token delivered by `adb` broadcasts to Firebase's receiver in the foreground, the background and with the app not running. A real token and delivery through Google's servers need a Firebase project and weren't tried.
- Pushes with pictures or actions on iOS were checked with the extension's code on macOS and with categories the app registered on the Simulator, not through APNs: `simctl push` doesn't run the extension, and the Simulator doesn't show notification pictures here. Background pushes on iOS were checked through the app delegate's callback, not from APNs, which `simctl push` can't send.
- Android pushes were checked with a stand-in UnifiedPush distributor on the emulator, not with ntfy.

## Releasing 1.0

Everything else is done; what is left is proof and one small commit.

**Proof, before the label goes** (step 5):

- [ ] A real app, not written for Tern, ported by its own team, with every gap it hit either fixed or listed in its page's limits.
- [ ] The benchmarks from [Compared with React Native](react-native.md) on a current iPhone, a current Android phone and an older, slower Android phone, with the numbers in [Performance](performance.md).
- [ ] One app through TestFlight and a Google Play internal track with `tern native build -release` and `tern native submit`, installed by testers.
- [ ] Universal links, App Links and passkeys end to end, with a signed build and a public domain (left from steps 1 and 4).
- [ ] The Native hosts workflow green on `main` for a few weeks, then made a required check if GitHub's macOS queue allows it.

**The commit that drops the label.** These are the places that say "experimental" today (`grep -rni experimental` over the paths below finds them):

| Where | What changes |
|---|---|
| `README.md` | Nothing says experimental; check the Tern Native paragraph still reads right. |
| `docs/native/README.md`, Status | Replace the section: Tern Native is stable from Tern v1.N; [Stable API](api.md) says what that covers. Drop "Use it for apps you can test … expect to adapt". |
| `docs/native/roadmap.md` | The intro ("Tern Native is experimental") and this section: mark it done; keep "Not in 1.0". |
| `docs/native/api.md` | The intro: from "will cover" to "covers"; drop "Until 1.0" and the deprecated `-alias` row. |
| `docs/native/internals.md`, intro | Keep "changes without notice": internals stay internal. |
| `docs/stability.md` | Move Tern Native from "What it does not cover" to "What the promise covers", pointing at [Stable API](api.md). |
| `cmd/tern/main.go` | The `native` command's summary: drop "(experimental)". |
| `cmd/tern/mobile.go` | `nativeUsage`: "Tern Native (experimental):" becomes "Tern Native:". Remove the deprecated `-alias` of `keystore`. |
| `website/internal/docs/docs.go` | The tab's section title "Native (experimental)" becomes "Native". |
| `website/src/routes/+page.svelte` | The homepage's "Experimental" badge next to "Native apps" (and its `.badge-exp` style, if unused). |
| Package docs | `mobile/doc.go`, `mobile/module/module.go`, `mobile/dev/engine.go`, `internal/nativeapp/config.go`; `packages/tern/src/native/index.ts`, `build.ts`, `src/device/index.ts`, `modules.ts`, `notifications.ts`; the header comments of the Swift and Java hosts (`mobile/ios`, `mobile/android`). Say "internal" where api.md does (the `mobile` and `mobile/dev` packages, `build.ts`, the hosts beyond their setup and module classes) instead of "experimental". |
| `CHANGELOG.md` | An entry under Changed: Tern Native is stable, with a link to api.md and upgrading.md. |

Keep an eye on one dependency: Svelte's `experimental.customRenderer` option, which the native build relies on, is itself experimental in Svelte. `@ternkit/tern`'s peer range (`svelte ^5.46.4`) is what Tern Native is tested with; a Svelte minor that changes the option is a Tern patch, not a reason to break apps.

## Not in 1.0

- **Over-the-air updates.** A release build has no JavaScript to swap: the app is compiled Go, and both stores forbid downloading native code. Planned after 1.0, in two steps: stylesheets and assets first, which are data; then signed JavaScript bundles that run in QuickJS, the engine of development builds, as a hotfix until the next store release, with a check that the update fits the installed version and a rollback after a crash. Until then, changes to `load` functions and actions on the server reach every installed app at once; changes to components go through the stores.
- **Build servers.** Builds run on your Mac or your CI runner with credentials you hold. No hosted Mac for iOS builds.
- **Store metadata and review.** Screenshots, descriptions and submitting for review stay in App Store Connect and the Play Console.
- **Tablet layouts.** No layouts or navigation made for iPad and Android tablets.
- **Mac apps.** `tern native build -mac` runs the iOS host on macOS with Mac Catalyst, experimental: `tern native dev -mac` and `tern native test -mac`, hover and the pointer, keys and the app's menus, and signed, sandboxed builds with notarization work. A Mac App Store build, several windows and desktop layouts come later; [Mac apps](macos.md) lists the gaps.
- **Widgets, watch apps, CarPlay and Android Auto.**
- **Offline form queues** (see [Data that survives a bad connection](#2-data-that-survives-a-bad-connection-done)).
