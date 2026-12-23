# Mac apps (experimental)

`tern native build -mac` builds a Tern Native app as a Mac app with Mac Catalyst: the iOS host, its UIKit views and the app's compiled Go, running on macOS in a resizable window. `tern native dev -mac` runs it with reloads while you work, `tern native test -mac` runs its host test scripts, and `-sign` makes a signed, sandboxed build to hand out. The Mac target is more experimental than the iOS and Android targets: there is no Mac App Store build yet, and the layouts are the phone's.

## Develop

```bash
go tool tern native dev -mac      # the dev host on this Mac, with reloads
go tool tern native test -mac     # tests/native/*.txt against a Mac build
```

`tern native dev -mac` builds the dev host for Mac Catalyst once (in the user cache, as for iOS), starts it with the dev server's URL on `127.0.0.1`, and reloads it when you save, as on a phone. No local network or Bonjour is involved. Stopping `tern native dev` quits the app, and quitting the app stops `tern native dev`. The app's log goes to the terminal.

`tern native test -mac` builds the app as `tern native build -mac` does and runs each script with it on this Mac. The window starts at `mobile.mac.windowSize`, and each script's last screenshot is the window's contents (the title bar and toolbar aren't in it). Besides the steps of [Testing on the host](development.md#host-tests), a Mac script can use:

| Step | Does |
|---|---|
| `hover:Text` | Points the mouse at the element that reads Text: `:hover` and pointer events follow. `hover:` with nothing moves the pointer out of the window. |
| `key:combo` | Presses a key with modifiers, as `hotkey()` names them: `key:mod+k`, `key:/`, `key:escape`, `key:tab`, `key:shift+tab`. A combo a menu item has clicks the item. |
| `menu:Text` | Clicks the app's menu item that reads Text. |
| `shot:path` | Saves a screenshot of the window to path. |

## Build and hand out

```bash
go tool tern native build -mac                          # runs on this Mac only
go tool tern native build -mac -sign development        # the team's Macs (Apple Development)
go tool tern native build -mac -sign developer-id       # any Mac, outside the App Store
go tool tern native build -mac -sign developer-id -notary-profile NAME   # notarized and stapled
open dist/macos/<Name>.app
```

| | |
|---|---|
| Output | `dist/macos/<Name>.app` (`-o` puts it elsewhere); with `-notary-profile` also `<Name>.zip` with the stapled app |
| Project | `.tern/native/macos`, next to the iOS project in `.tern/native/ios` |
| Architecture | the Mac's own (arm64 on Apple silicon) |
| macOS | 14 or newer: Catalyst's match for iOS 17, the default `mobile.ios.deploymentTarget` |
| Idiom | the Mac idiom ("Optimize Interface for Mac"): controls at the Mac's size, unscaled |

How each build is signed:

| Build | Certificate | Sandbox | Hardened runtime | Push and associated domains |
|---|---|---|---|---|
| `-mac` | none: signed to run locally (`CODE_SIGN_IDENTITY=-`) | no | no | no |
| `-mac -sign development` | Apple Development | yes | no | no |
| `-mac -sign development -allow-provisioning-updates` | Apple Development, automatic signing | yes | no | yes: Xcode creates a profile with the account in Xcode |
| `-mac -sign developer-id` | Developer ID Application | yes | yes | no |

- **The certificate** comes from the keychain (`security find-identity -v -p codesigning`), and the team from the certificate. With several of a kind, name one with `-identity` (its name or SHA-1) or `-team`. Tern writes neither into the project's files.
- **The App Sandbox** allows outgoing network connections, the files the user picks (`mobile.mac.files`), and the camera, microphone and location when the app's permissions include them. An unsandboxed build keeps its data in folders named by the bundle identifier under `~/Library/Application Support` and `~/Library/Caches`; a sandboxed one in its container.
- **Notarization.** `-notary-profile NAME` names a notarytool keychain profile you stored once with `xcrun notarytool store-credentials NAME`. The build zips the app, submits it with `xcrun notarytool submit --keychain-profile NAME --wait`, staples the ticket (`xcrun stapler staple`) and zips it again. Only a notarized build is signed with a secure timestamp, since that asks Apple's timestamp server. Without notarization, Gatekeeper on other Macs refuses the app.
- **Signed builds run no test scripts** and take no `-TernScript` arguments, as store builds on iOS.

`-mac` goes with `-debug`, `-o`, `-v`, `-build-number` and the signing flags above. It doesn't go with `-device`, `-android` or `-release`: there is no Mac App Store build yet.

`tern native doctor -mac` checks the Mac app: the icon at the Mac's sizes, `mobile.mac.category`, what the sandbox allows, push and links that need a profile, and which certificates the keychain has for `-sign`.

Prebuilt frameworks (`binaries` in a module's manifest) need a `ios-arm64-maccatalyst` slice (or `ios-arm64_x86_64-maccatalyst`); the build says so when one is missing.

## Settings

`mobile.mac` in `tern.json`:

```json
{
  "mobile": {
    "mac": {
      "windowSize": [900, 640],
      "minWindowSize": [380, 480],
      "category": "public.app-category.productivity",
      "files": "readwrite"
    }
  }
}
```

| Key | Default | |
|---|---|---|
| `windowSize` | 1024×768, UIKit's | The window's size in points the first time the app opens. macOS remembers the size the user gives it after that. |
| `minWindowSize` | 320×480 | The smallest size the user can give the window. |
| `category` | none | `LSApplicationCategoryType`, such as `public.app-category.productivity`. The Mac App Store needs one. |
| `files` | `readwrite` | What a sandboxed build may open of the user's files: `readwrite` (files the user picks, and saves), `read`, or `none`. |

## Pointer, keyboard and menus

**Hover.** The element under the mouse matches `:hover`, as do its ancestors. Only the elements whose state changed are styled again. `(hover: hover)` and `(pointer: fine)` match on a Mac and not on phones, so hover styles can sit in `@media (hover: hover)` and phones never see them. Elements get `pointerover`, `pointerenter`, `pointerout`, `pointerleave` and their `mouse` twins in a browser's order, with `clientX` and `clientY`. `pointermove` and `mousemove` arrive while the pointer moves over an element that listens for them. Hover events reach JavaScript only when an element entered or left listens for one, so an app without listeners pays nothing.

**Cursor.** `cursor: pointer` shows the pointing hand, as links (`<a href>`) do by default. `text`, `grab`, `grabbing`, `crosshair`, `not-allowed` and the resize cursors work too. `cursor` is inherited, as on the web.

**Tooltips.** An element's `title` shows as the Mac's tooltip.

**Right-click** sends `contextmenu` to an element that listens for it, and opens the element's context menu (`data-native-contextmenu`, see [Gestures](gestures.md#context-menus)) when it has one, as a long press does on a phone.

**Keys.** `keydown` and `keyup` reach the focused element, else the screen, and then `window`'s listeners, so `hotkey()` from `@ternkit/tern/ui` works: `mod` is ⌘ on a Mac (`navigator.platform` is `MacIntel`). Keys reach JavaScript when they have ⌘ or ⌃, or are Escape, or when no field has focus. Typing in a field stays in the field. **Tab** and **Shift-Tab** move between fields and text areas in reading order. **⌘R** refreshes a page or list that has pull to refresh (`onrefresh`): UIKit has no pull to refresh in the Mac idiom.

**Menu bar.** An element with `data-native-menu="Title"` puts its buttons into the menu bar, under that title. A button's `data-native-shortcut` is its key equivalent, in `hotkey()`'s form. Its `aria-label` or text is the item's title, `data-native-icon` its SF Symbol, and choosing the item clicks the button. The element itself isn't shown, so it can be a hidden list of the screen's commands:

```svelte
<div data-native-menu="Todos" hidden>
  <button data-native-shortcut="mod+n" onclick={newTodo}>New Todo</button>
  <button data-native-shortcut="mod+1" onclick={() => (filter = 'all')}>Show All</button>
  <button disabled={!selected} onclick={remove}>Delete</button>
</div>
```

The menus follow the screen on top: when it changes, the menu bar changes with it. A menu titled File, Edit, View, Window or Help adds its items at the top of that standard menu; other titles are new menus after View. A disabled button is a disabled item. On iOS and Android, `data-native-menu` elements aren't shown and do nothing.

## What works

Checked on macOS 27 with `examples/native-todo`, `examples/native-offline`, `examples/shelf` and the UI gallery (`examples/ui`), through `tern native test -mac` scripts and their screenshots:

- **Development.** `tern native dev -mac` builds and starts the dev host, and a saved change reloads it in under a second. Stopping `tern native dev` quits the app.
- **Host tests.** `scripts/native-host-tests.sh mac` runs the examples' scripts on the Mac: `native-todo`'s (its crash scripts only with `CI` set, as a crash opens macOS's dialog), `shelf`'s and the UI gallery's pass, but the gallery's QR script, which expects a device without a camera. `native-offline`'s pass too. `native-modules` is left out: its prebuilt test framework has no Mac Catalyst slice. CI runs `native-todo`'s on its macOS runner.
- **Hover.** `:hover` styles the row under the pointer; `onpointerenter` and `onpointerleave` handlers run; moving out clears both.
- **Keys and menus.** `hotkey('mod+k')` and `hotkey('/')` run; a `data-native-menu` item runs from its shortcut and from the menu; Tab and Shift-Tab move between fields.
- **Window size.** The window opens at `mobile.mac.windowSize`, and the layout follows it as it is resized, down to `mobile.mac.minWindowSize`.
- **Signed builds.** `-sign development` and `-sign developer-id` build, pass `codesign --verify --deep --strict`, carry the sandbox's entitlements (and the hardened runtime for Developer ID), and start and show their first screen.
- **The basics.** The app lays out as on iOS, in a window with the Mac's title bar. Tabs (`mobile.tabs`) show as a segmented control in the window's toolbar. A click is a tap; the scroll wheel and trackpad scroll pages and long lists. Typing in fields and Return work. Controls are Mac controls (switches as checkboxes, `<select>` as a pop-up button, date pickers, sliders). UIKit's standard menus are there, without Format and View's toolbar and sidebar items. Dark mode follows the Mac's appearance. The clipboard, the share sheet (as a popover), the camera and `localStorage` work; haptics do nothing.

Built, with Go and JavaScript tests, but not checked by hand: the cursor shapes and tooltips (the test Mac's screen was locked, so the real pointer couldn't be driven; hover was driven by the host test's `hover:` step); right-click's `contextmenu`; `pointermove`; `-allow-provisioning-updates` with push and associated domains (it would create profiles in the team's account); notarization (`-notary-profile` was never run); **⌘[** to go back; crash reports naming the Mac's model.

## Known gaps

| Gap | Cause |
|---|---|
| **No Mac App Store build.** | No archive and export for macOS yet, and Apple Distribution and Mac Installer certificates weren't at hand to check one. `-sign developer-id` makes a build to hand out outside the store. |
| **Push notifications** and **universal links** need `-sign development -allow-provisioning-updates`; the notification service extension isn't built for the Mac. | The entitlements need a provisioning profile, which Tern doesn't make without your say. A Developer ID profile isn't supported. |
| **Secure storage.** A value saved isn't read back. | The iOS-style Keychain on a Mac needs the app's `application-identifier`, which only a signature with a provisioning profile gives. Not checked with `-allow-provisioning-updates`. |
| **One window.** The app can't open a second window. | `UIApplicationSupportsMultipleScenes` is off, as on iOS, and the host keeps one app state for one window. |
| **Phone layouts.** No sidebar instead of tabs, and content isn't held to a readable width unless the app's CSS does it. | Not built yet. An app can use `@media (min-width: …)` and `(hover: hover)` for its Mac layout. |
| **Location** wasn't checked. | It asks for permission with a system prompt, which the test run didn't answer. |
| **AppKit-only behaviour** Catalyst doesn't give: the Dock menu, the status bar, Services, a document model with File's Open and Save. | Not in UIKit. |

To see a release build's log, run its binary from a terminal (`dist/macos/<Name>.app/Contents/MacOS/<Name>`), or read it with `log stream --predicate 'subsystem == "<bundleId>"'`.
