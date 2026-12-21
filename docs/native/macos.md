# Mac apps (experimental)

`tern native build -mac` builds a Tern Native app as a Mac app with Mac Catalyst: the iOS host, its UIKit views and the app's compiled Go, running on macOS in a resizable window. It is a development build for trying an app on a Mac, not a store build, and it is more experimental than the iOS and Android targets.

## Build and run

On a Mac with Xcode and XcodeGen, as for iOS:

```bash
go tool tern native build -mac          # Release configuration
go tool tern native build -mac -debug   # Debug configuration
open dist/macos/<Name>.app
```

| | |
|---|---|
| Output | `dist/macos/<Name>.app` (`-o` puts it elsewhere) |
| Project | `.tern/native/macos`, next to the iOS project in `.tern/native/ios` |
| Architecture | the Mac's own (arm64 on Apple silicon) |
| macOS | 14 or newer: Catalyst's match for iOS 17, the default `mobile.ios.deploymentTarget` |
| Signing | signed to run locally (`CODE_SIGN_IDENTITY=-`); no team or provisioning profile |
| Idiom | the Mac idiom ("Optimize Interface for Mac"): controls at the Mac's size, unscaled |

`-mac` goes with `-debug`, `-o`, `-v` and `-build-number`. It doesn't go with `-device`, `-android` or `-release`: there is no Mac store build yet. `tern native dev` and `tern native test` don't run on the Mac yet.

To see the app's log, run its binary from a terminal (`dist/macos/<Name>.app/Contents/MacOS/<Name>`), or read it with `log stream --predicate 'subsystem == "<bundleId>"'`.

Prebuilt frameworks (`binaries` in a module's manifest) need a `ios-arm64-maccatalyst` slice (or `ios-arm64_x86_64-maccatalyst`); the build says so when one is missing.

## What works

Checked with `examples/native-todo` and `examples/native-offline` on macOS 27:

- The app starts and lays out as on iOS, in a window with the Mac's title bar. Tabs (`mobile.tabs`) show as a segmented control in the window's toolbar.
- **Window size.** The layout follows the window as it is resized, down to 320×480 points.
- **Mouse and trackpad.** A click is a tap. Scroll events (the scroll wheel; a trackpad sends the same) scroll pages and long lists, and windowed lists keep only the visible rows.
- **Text input.** Typing in fields and text areas, and Return in a field (it submits, as on iOS).
- **Controls** are Mac controls: switches show as checkboxes, `<select>` as a pop-up button, date inputs as a Mac date picker, range inputs as a slider.
- **Menu bar.** UIKit's default: the app, File, Edit, View, Window and Help menus, with Edit's text commands (Cut, Copy, Paste, Select All) for the focused field. The host takes out Format, and View's toolbar and sidebar items, which do nothing in a Tern app.
- **Dark mode.** The app follows the Mac's appearance through the same trait the host watches on iOS (checked in dark mode; switching while the app runs wasn't).
- **Device APIs:** the clipboard; the share sheet, as a popover; the camera, through the Mac's camera; `localStorage`; haptics, which do nothing on a Mac rather than fail.

Added for the Mac and built, but not yet checked by hand: **⌘[** goes back a screen, as the back button does; the share popover points at the button that opened it; crash reports name the Mac's model and macOS instead of iOS.

## Known gaps

| Gap | Cause |
|---|---|
| **Hover.** `:hover` never matches, and there are no `pointerenter`, `pointerleave` or `mouseover` events. | Go's layout has no hover state (it never had a pointer), and the host sends no hover events. Both are needed: a `UIHoverGestureRecognizer` in the host, and `:hover` in the layout's selector matching. |
| **Push notifications** don't register; the notification service extension isn't built. | A run-locally signature can't carry the `aps-environment` entitlement, and macOS refuses to start an app whose signature claims it without a provisioning profile. The build leaves push out. |
| **Universal links** (`mobile.links`) and passkeys on those domains. | The same: associated domains need a provisioning profile. URL scheme links are unaffected. |
| **Secure storage.** A value saved isn't read back. | The iOS-style Keychain on a Mac needs the app's `application-identifier`, which only a signature with a team and profile gives. |
| **The first window** opens at 1024×768 points, UIKit's default for a Catalyst window. | Catalyst has no API for a window's first size. Holding the scene at another size while the window opens, and `requestGeometryUpdate`, didn't take in testing. macOS remembers the size the user gives the window after that. |
| **Keyboard navigation.** Tab between fields, and shortcuts other than ⌘[ and the standard menu items, weren't checked. | The host has no keyboard-shortcut path yet; ⌘[ is the only command it adds. |
| **Location** wasn't checked. | It asks for permission with a system prompt, which the test run didn't answer. |
| **One window.** The app can't open a second window. | `UIApplicationSupportsMultipleScenes` is off, as on iOS, and the host keeps one app state. |
| **No `tern native dev -mac`** with reloads, and no `tern native test` on the Mac. | Not built yet. The dev host would connect to the dev server on the same Mac, so it needs no network setup. |

## What a Mac store app still needs

- **Signing and notarization.** A Developer ID signature or a Mac App Store profile, the App Sandbox (with network client, and the files the app opens), hardened runtime and notarization. With a team, push, associated domains and the Keychain work too.
- **A store build.** An archive for macOS and its export, and the Mac's checks in `tern native doctor` (the Mac App Store's icon sizes, the sandbox, the category).
- **The menu bar for the app.** App menus and commands from the app's own markup, and keyboard shortcuts for them.
- **Hover and the pointer:** `:hover`, pointer events, the pointing-hand cursor on links and buttons, tooltips (`title`), right-click context menus from `oncontextmenu`.
- **Several windows,** with their own navigation state.
- **Desktop layouts.** Tern Native's layouts are made for phones. A Mac app wants wider layouts, a sidebar instead of tabs, and the content held to a readable width.
- **AppKit-only behaviour** that Catalyst doesn't give: the Dock menu, the status bar, Services, a document model with File's Open and Save.
