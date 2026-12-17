# Roadmap to 1.0

Tern Native is experimental. This page says what it needs before it drops that label: what 1.0 promises, the work in the order it is planned, and what stays out of 1.0. Each step ships in an ordinary Tern release when it is done; there is no date for 1.0.

## What 1.0 promises

1.0 is the point where an app team can choose Tern Native for an app it would otherwise build with React Native, and keep it running across Tern releases. That means:

- **A stable API.** The `mobile` section of `tern.json`, the `tern native` commands and flags, the native module API in Go, Swift and Java, and the JavaScript APIs an app calls follow semantic versioning like the rest of Tern. A breaking change waits for a major release and comes with an upgrade note.
- **No known blocker for common apps.** The things nearly every app has (forms with the keyboard up, menus and pickers, signed-in images, lists that scroll to a row, links into the app, text that truncates) work on both platforms.
- **Proven outside our examples.** At least one real app, not written for Tern, ported and run on real phones, iPhone and Android, including an older Android phone, and shipped through TestFlight and a Google Play testing track.
- **Tested in CI.** The iOS and Android hosts are exercised on every change in CI, not only the Go side headless.
- **Documented limits.** Every page's "Not supported" list is what is left after 1.0, and none of it is a surprise in a typical app.

## 1. Blockers for real apps

What a team porting an app hits in its first day. This comes first.

| Work | Why | Size |
|---|---|---|
| Keyboard avoidance | The iOS keyboard covers fields near the bottom of a screen (a chat composer, a form's last fields). The screen has to shrink or scroll the focused field above the keyboard, on both platforms. | M |
| Popovers close on an outside tap | A tap outside an open popover doesn't close it natively, and later taps can stop responding. Affects `DatePicker`, `TimePicker`, `ColorPicker`, `Menu` and `Select`-like components. | M |
| Cookies on image requests | Images load without the app's cookies, so images behind sign-in don't show. The host should load images with the session the Go side holds. | M |
| Scrolling from script | `scrollTo`, `scrollBy` and `scrollIntoView` do nothing: no "scroll to top", no keeping a chat at its newest message, no jumping to a row. | M |
| Measuring from script | `getBoundingClientRect()` returns zeros and `ResizeObserver` never calls back, which breaks components that position or size themselves. Go knows every box, so both can answer from the layout. | M |
| Deep links | A URL scheme, universal links on iOS and App Links on Android, opening the matching route. | M |
| Truncating text | `text-overflow: ellipsis` and `-webkit-line-clamp`, used by nearly every list row. | S |
| Pressed and focus styles | `:active` and `:focus`/`:focus-visible` never match, so buttons don't show a press and fields don't show focus from CSS. | M |
| Keyboard hints | `autocomplete`, `inputmode` and `enterkeyhint`, and `readonly` that stops editing. | S |
| Android fixes | Key fields show the end of the text instead of the start; the first slider drag after scrolling is lost. | S |

## 2. Data that survives a bad connection

Today every screen asks the server for its data, and a screen that can't reach it shows a 503 page. A store app needs to start and show its last data without a network.

| Work | Why | Size |
|---|---|---|
| Cached page data | Keep the last data of visited pages and show it when the server can't be reached, marked as stale, then refresh. | L |
| Starting offline | The app's first screen opens from the cache instead of an error page. | M |
| `preloadData` that pays off | It fetches today, but the navigation after it doesn't use what it fetched. | S |
| Streamed data | Promises in `Data` resolve when the whole response is in; resolving each as it arrives, as on the web. | M |

Queuing form posts while offline and syncing them later stays out of 1.0: it needs a conflict story an app has to choose, and a native module can do it today.

## 3. Look and motion

What makes an app feel finished rather than correct.

| Work | Why | Size |
|---|---|---|
| Transitions | Svelte's `transition:`, `in:`, `out:` and `animate:flip` are removed from native builds. Run the common ones (`fade`, `fly`, `slide`, `scale`, `flip`) as native animations, and CSS transitions on `opacity` and `transform`. | L |
| Sticky positioning | Section headers in lists, and toolbars that stay on top. | M |
| Fonts | `@font-face` with fonts bundled in the app. | M |
| Boxes | Gradients, `aspect-ratio`, `outline`, more than one shadow, scale and rotate transforms. | M |
| SVG | `<text>` and `<use>`, common in icon sets and charts. | M |

## 4. Platform gaps

| Work | Why | Size |
|---|---|---|
| Passkeys | No WebAuthn natively, so passkey sign-in doesn't work. | M |
| Sharing files | `navigator.share` shares text and URLs but not files. | S |
| Missing controls | `<select multiple>` and `<input type="color">`. | S |
| Right-to-left layout | Arabic and Hebrew apps can't be laid out. | L |
| Accessibility | Landmark navigation with the rotor, and names from `aria-labelledby` that follow the named element. | S |
| Secure storage on Android | Survives a reinstall like the iOS Keychain does, or documents clearly that it doesn't. | S |

## 5. Proof

None of this is a feature, and all of it is needed before the label goes.

- **A real app ported.** An existing app with sign-in, lists, forms and images, moved to Tern Native by its own team. Every gap it hits becomes an item above.
- **Real phones.** The benchmarks from [Compared with React Native](react-native.md) on a current iPhone and on a real Android phone, including an older, slower one, after the work above has landed.
- **Real store builds.** An app through TestFlight and a Google Play internal track with `tern native build -release` and `tern native submit`, from a distribution certificate to a build testers install.
- **Host tests in CI.** The iOS Simulator and an Android emulator run the example apps on every change, and a change that breaks a host fails CI.
- **Crash reports.** A panic in Go or a crash in a host leaves a report the app can send to its own server on the next start.

## 6. Stability

The last step, once the work above is in:

- Review every public API (the `mobile` section of `tern.json`, commands, flags, module API, JavaScript APIs) and remove or rename what shouldn't be kept.
- State the supported OS versions (today iOS 17+ and Android 11+) and how long they are kept.
- An upgrade guide from the last experimental release.
- Drop "experimental" from these docs and the CLI.

## Not in 1.0

- **Over-the-air updates.** A release build has no JavaScript to swap: the app is compiled Go, and both stores forbid downloading native code. Planned after 1.0, in two steps: stylesheets and assets first, which are data; then signed JavaScript bundles that run in QuickJS, the engine of development builds, as a hotfix until the next store release, with a check that the update fits the installed version and a rollback after a crash. Until then, changes to `load` functions and actions on the server reach every installed app at once; changes to components go through the stores.
- **Build servers.** Builds run on your Mac or your CI runner with credentials you hold. No hosted Mac for iOS builds.
- **Store metadata and review.** Screenshots, descriptions and submitting for review stay in App Store Connect and the Play Console.
- **Tablet layouts.** No layouts or navigation made for iPad and Android tablets.
- **Widgets, watch apps, CarPlay and Android Auto.**
- **Offline form queues** (see [Data that survives a bad connection](#2-data-that-survives-a-bad-connection)).
