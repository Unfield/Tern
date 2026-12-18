# Upgrading

This page takes an app written for Tern Native as it was in v1.31.0, its first release, to the current API. It lists what was renamed or removed, then the behaviour an app may notice, release by release. The [changelog](../../CHANGELOG.md) has every change; [Stable API](api.md) says what is kept from 1.0 on.

Upgrade Tern as usual, then rebuild the native app:

```bash
go get -tool github.com/Unfield/Tern/cmd/tern@latest
npm install @ternkit/tern@latest      # or pnpm, yarn
go tool tern native doctor             # the store checks
go tool tern native build              # and -android
```

`.tern/native/` is generated again on the next build; there is nothing to migrate in it.

## Renamed and removed

| Before | Now | What to do |
|---|---|---|
| `tern native keystore -alias name` | `-key-alias name` | Rename the flag in scripts. `-alias` still works, with a warning, until Tern Native 1.0. |
| `mobile.ios.deploymentTarget` below `17.0` | An error | Leave it out (the default is 17.0) or set 17.0 or later. Tern builds and tests the host for iOS 17 and later only. |
| `renderer`, `dispatch`, `drain`, `nodes`, `NativeNode`, `NativeEvent`, `NativeHandler`, `NativeNodeType`, `NativeOp` from `@ternkit/tern/native` | Not exported | They are the renderer's internals. Code that drove the renderer by hand (a test, a tool) imports them from `@ternkit/tern/native/renderer`, which is internal and may change. |
| `stackURLs` from `@ternkit/tern/native` | Removed | Nothing to replace: Go keeps the navigation stacks across a reload. |
| docs/native.md | A section of pages, [docs/native/](README.md); the comparison with React Native is [react-native.md](react-native.md) | Update links. tern.land redirects the old addresses. |
| Views' `hdr` and `aria` fields (v1.32.0) | `role`, `a11y`, `ax`, `lv`, `av`, `ad`, `ar`, `as` | Only for code that read the patches; hosts are Tern's. |
| Hosts call `SetReducedMotion` (v1.32.0) | `SetPreferences`; also `SetCacheDir` (v1.37.0) and `SetTimeZone` (v1.37.0) | Only for a host of your own; Tern's hosts do it. |

Nothing in tern.json's `mobile` section was renamed. Keys added since v1.31.0, all optional: `scheme`, `links` and `android.certFingerprints` (v1.36.0), `offlineBanner` (v1.37.0), `dir` (v1.38.0), `crashReports` (after v1.38.0).

## Behaviour an app may notice

### Layout and keyboard (v1.32.0, v1.36.0)

- **The root font size** is `100%` of the system's default as scaled by the phone's text size, not a fixed `16px` (v1.32.0). Sizes in `rem` follow the user's text size.
- **Keyboard avoidance** (v1.36.0). The page is laid out above the keyboard and the focused field scrolls into view, on both platforms. Remove workarounds that made room for the keyboard yourself (a bottom spacer, a `visualViewport` listener, a padding while a field has focus): they now add space twice.
- **A screen is laid out before its components mount** (v1.36.0), so an effect can measure on its first run. Code that waited a tick to measure still works.
- **`:active`, `:focus`, `:focus-visible` and `:focus-within`** match (v1.36.0). Rules with them, which never applied natively, now do.
- **Truncation** (v1.36.0): `text-overflow: ellipsis` and `-webkit-line-clamp` now truncate; text that ran over its box before now ends in an ellipsis.
- **On Android, switching tabs closes the keyboard** of a field in the tab left (after v1.38.0), as on iOS.

### Images and data (v1.36.0, v1.37.0)

- **Images on the app's own server** load with the session cookies (v1.36.0). Images behind sign-in that showed as broken now show; images on other hosts still get no cookies.
- **The page cache** (v1.37.0). The app keeps the last data of each page it showed, up to 20 MB, and shows it when the server can't be reached, also for the first screen at start, instead of the 503 page. `page.stale` and `page.cachedAt` say so, and a banner too (`mobile.offlineBanner: false` turns it off). Signing in or out empties it. Check two things:
  - A route whose data shouldn't be on the phone's disk (recovery codes, secrets) says `no-store`: `const CacheControl = "no-store"` or `ctx.SetHeader("Cache-Control", "no-store")` in its load. kit then sends `Tern-Native-Cache: no-store` and the app neither keeps nor shows a copy.
  - A page that must not show old data offline checks `page.stale`.
- **Page data goes through the host's own request** rather than `fetch` (v1.37.0); `fetch` wrappers of the app don't see it.
- **Streamed data** (`kit.Deferred`) resolves value by value as it arrives (v1.37.0), as on the web, instead of all at once at the end.
- **Preloading** (v1.37.0). A navigation in the next 10 seconds uses what `preloadData` fetched, and a finger down on a link preloads its page. `data-tern-preload="off"` on a link stops it, for a link whose load has side effects.
- **Time zone** (v1.37.0). Dates in release builds use the phone's time zone; before, Go used UTC. Code that compensated for UTC shows the wrong time now.

### Look and motion (v1.37.0, v1.38.0)

- **Transitions run** (v1.37.0). `transition:`, `in:`, `out:` and `animate:` were removed by the native build; they now play as native animations. An element with an outro stays until its animation ends, so code or a test that expected it gone at once waits for it. `introstart`, `introend`, `outrostart` and `outroend` don't fire, `|global` is ignored, and transitions driven by `tick` alone don't animate. Reduce Motion leaves only opacity and color.
- **`@keyframes`** of `opacity` and transforms play (v1.38.0); before, only an infinite rotation did.
- **`position: sticky`** with `top` sticks (v1.37.0), **fonts** from `@font-face` (TrueType, in `static` or imported by the CSS) are bundled and used (v1.37.0), and gradients, `aspect-ratio`, outlines, every `box-shadow` and transforms draw (v1.37.0). A page that relied on these being ignored looks different now: it looks as in the browser.
- **Size bindings** (`bind:clientWidth`, `clientHeight`, `offsetWidth`, `offsetHeight`, `contentRect`) are measured (v1.38.0); they were dropped. Tern UI's charts draw at their real width.
- **Right to left** (v1.38.0): `dir="rtl"`, `direction: rtl` and `mobile.dir` lay out from the right and mirror the bars. An app in a right-to-left language that set `dir` already is now mirrored.

### Links and sign-in (v1.36.0, v1.38.0)

- **Deep links** (v1.36.0): with `mobile.scheme` or `mobile.links`, links open the matching route. `onOpenURL` from `@ternkit/tern/native` can handle one first.
- **App links cover every path.** The Tern server serves `apple-app-site-association` and `assetlinks.json` for every path of the domain (v1.36.0), so a link to an endpoint, a download or a sign-in callback opens the app when it is installed. If a path must stay in the browser, serve the two files yourself from another handler; there is no list of excluded paths yet. The files are served only when `mobile.ios.team` (iOS) or `mobile.android.certFingerprints` (Android) is set.
- **The files also list passkeys** (v1.38.0): `webcredentials` on iOS, `get_login_creds` on Android, and the iOS build adds `webcredentials:` domains. Apps that used `navigator.credentials` before got no passkeys; now they work on iOS and on Android 14 and later.
- **A deep link opens in its tab** (v1.38.0): a link to a tab's path shows that tab, a link under it shows the tab and pushes the page. Before, every link was pushed on the tab shown.
- **Secure storage on Android** removes values a backup restored that the new install can't read (v1.38.0), so `keys()` lists only what `get` returns. Values never survived a reinstall on Android; now the leftovers are gone too.

### Builds, tests and crashes (after v1.38.0)

- **Store builds ignore test scripts.** `tern native build -release` makes an app that ignores `-TernScript` (the `TernScript` intent extra on Android), so another app can't drive yours. Screenshots or smoke tests that launched a store build with a script use a build without `-release`, or `tern native test`.
- **Script steps retry.** A step that finds nothing tries again for up to 10 seconds, then logs `script: FAIL …` and the script goes on; the last line is `script: done, N failed`. `tern native test` runs `tests/native/*.txt` this way.
- **Crash reports.** The hosts install crash handlers: a Go panic, an uncaught exception or Swift runtime error on iOS and an uncaught exception on Android leave a report in the app's data directory (the newest 20), which `crashes.pending()` reads and `mobile.crashReports` can post to the app's own server. Tern's handlers call the handlers installed before them; a crash reporter of your own that installs its handlers later should call the previous ones too, or Tern's reports stop. If you send reports, mention crash data in the app's privacy labels.
- **`tern native build -android -abi x86_64`** builds for emulators on Intel and AMD machines; the default stays arm64.

## Checking the upgrade

1. `go tool tern native doctor` for the store checks, and `go tool tern check` for the web app.
2. Run the app with `tern native dev` on both platforms: forms with the keyboard up, the screens with transitions, and the app with the server stopped (the page cache).
3. Add host test scripts in `tests/native` and run `go tool tern native test` (see [Host tests](development.md#host-tests)), so the next upgrade is checked by them.
