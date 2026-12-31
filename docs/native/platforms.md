# iOS and Android

The same Svelte code runs on iOS and Android: the compiled bundle, the layout, the router and the patches are one Go code base. Only the host differs, a Swift host with UIKit views on iOS and a Java host with the platform's own views on Android. This page covers how each host draws the app, where the two differ, and how to give a component a native variant when it can't be shared.

## Requirements in short

| | iOS | Android |
|---|---|---|
| Build machine | A Mac with Xcode and [XcodeGen](https://github.com/yonaskolb/XcodeGen) | The Android SDK with a platform of API 36 or newer, build tools, platform tools and an NDK; a JDK 17 or newer |
| Runs on | iOS 17 or newer (`mobile.ios.deploymentTarget` can raise it) | Android 11 (API 30) or newer, arm64 (x86_64 for emulators) |
| Host | `mobile/ios/TernNative`, Swift and UIKit | `mobile/android/TernNative`, Java (package `land.tern.host`) and platform views, without AndroidX, Material Components, Kotlin or Gradle |

Both need Node with `@ternkit/tern` installed and the app's Go toolchain. The full setup is in [Getting started](getting-started.md).

The iOS host also runs on macOS with Mac Catalyst, experimental: see [Mac apps](macos.md).

## Supported versions

| | Supported | Where it is set |
|---|---|---|
| iOS | 17.0 and newer, on iPhone (arm64). The Simulator on the Mac's own architecture. | `MinIOS` in `internal/nativeapp/config.go`: the default of `mobile.ios.deploymentTarget`, and a lower one is an error. |
| Android | 11 (API 30) and newer, on `arm64-v8a`. `x86_64` builds (`-abi x86_64`) for emulators on Intel and AMD machines. No 32-bit ABIs (`armeabi-v7a`, `x86`). | `androidMinSDK` in `internal/nativeapp/android.go`: the APK's and the bundle's `minSdkVersion`, and gomobile's `-androidapi`. |
| Android target | API 36 (`targetSdkVersion`), built against a platform of API 36 or newer. | `androidTargetSDK` in the same file. |
| Build machine | A Mac with Xcode for iOS; the Android SDK, an NDK and a JDK 17 or newer for Android, on macOS or Linux. Go and Node as for Tern. | |

Some features need a newer system than the floor, and are left out below it rather than raising it. On Android: passkeys need Android 14 (`navigator.credentials` is undefined before), the photo picker Android 13 (older versions get `ACTION_GET_CONTENT`), landmarks' container titles for TalkBack and the back gesture's preview Android 14. On iOS: `excludeCredentials` of a passkey request needs iOS 17.4, and VoiceOver's expanded and collapsed state iOS 18.

**Policy.**

- **When a floor rises.** Only in a minor release of Tern, never in a patch release, and only when it buys something the hosts need (an API, or dropping a workaround). A rise is announced in the changelog's Deprecated section, and on this page, at least three months and one minor release before the release that makes it. Apps already in the stores keep working; only new builds need the new floor.
- **How long a version is kept.** On iOS, at least the four newest major versions (today 17, 18, 26 and 27): iOS 17 is supported at least until the release after iOS 28 ships. On Android, a version at least five years after its release; Android 11 (2020) is past that, and no rise is planned.
- **The target API.** Google Play raises the target API it accepts once a year. Tern raises `targetSdkVersion` in a minor release before Play's deadline, with the behaviour changes it brings in the changelog. That isn't a floor change: it doesn't drop phones.
- **Tools.** Tern builds with the Xcode the App Store requires for uploads at the time, and newer, and with the Android SDK platform it targets. A Tern release may need a newer Xcode or SDK than the previous one; the changelog says so.

## How the views map

Go decides what each element is and where it goes; the host only creates and updates views. Every element laid out as a box (block, flex item, table cell, button, input) gets a view; inline elements such as `<span>` don't, and their text runs, underlines and backgrounds become views inside the box that contains them.

| Element or view | iOS | Android |
|---|---|---|
| A box, button or page | `UIView` with the background, borders, radius and shadow | `AbsLayout`, a `ViewGroup` that places its children at the frames Go computed, with a drawable for background, borders and radius |
| A run of text | `UILabel` | `TernLabel`, a view that draws the run at its baseline with a `TextPaint` |
| `<input>` | `UITextField` with the CSS box, and the keyboard, return key, autocorrection and autofill from `type`, `inputmode`, `enterkeyhint` and `autocomplete` | `EditText` with the CSS box, input type, IME action and autofill hints from the same attributes |
| `<textarea>` | A `UITextView` that grows with its text | A multi-line `EditText` that grows with its text |
| `<select>` | A button showing the value; a tap opens a `UIMenu` of the options | A view showing the value and a chevron; a tap opens a `PopupMenu` with radio items |
| `<select multiple>` | A button; a menu that stays open and toggles options | A view; a dialog with a checkbox per option |
| `<input type="color">` | A swatch; `UIColorPickerViewController` | A swatch; the host's palette dialog |
| `<input type="checkbox" switch>` or `role="switch"` | `UISwitch` | `Switch`, at its own size, centered in its box |
| `<input type="range">` | `UISlider` | `SeekBar`, the width of its box |
| `date`, `time`, `datetime-local` | A compact `UIDatePicker` | A pill with the value; a tap opens `DatePickerDialog` and `TimePickerDialog` |
| Checkbox, radio | Drawn by the host, as the layout describes them | The same |
| `overflow: auto` or `scroll` | `UIScrollView`, with only the visible rows' views ([Long lists](lists.md)) | `ScrollView` or `HorizontalScrollView`, with the same windowing |
| `<img>` | `UIImageView`, loaded through `URLSession` with a disk cache | `ImageView`, loaded in the background, cached in memory and on disk (`HttpResponseCache`) |
| `<iframe>` | `WKWebView`, inspectable in Safari outside store builds ([Web views](web-views.md)) | `android.webkit.WebView`, inspectable in `chrome://inspect` outside store builds |
| `<svg>` shapes | A view per shape, drawn by its `CAShapeLayer` | Views drawing `android.graphics.Path`s |
| A screen | A view controller pushed on a `UINavigationController` | A view per route, pushed and popped with a slide; the system back button or gesture goes back (`OnBackInvokedCallback`) |
| Navigation bar | `UINavigationBar`, with large titles on a stack's first screen | The host's own top bar: a back arrow, the title (large on a stack's first screen) and the bar items |
| Tabs | `UITabBarController` | The host's own bottom bar with an icon and title per tab, the selected one in a pill |
| Sheets, alerts, popovers | Page sheets, `UIAlertController`, overlay views | A `Dialog` at the bottom, `AlertDialog`, overlay views |

Controls are covered in [Controls and forms](controls.md), the top layer (sheets, alerts, popovers) in [Tern UI on native](ui.md).

## Text and fonts

Go breaks lines, so it has to measure text exactly as the platform will draw it. For `font-family: system-ui` and `-apple-system`, Go asks the host for the system font's widths:

- **iOS** measures San Francisco with Core Text, at every weight, normal and italic.
- **Android** measures Roboto with `Paint.measureText`, at every weight, normal and italic.

Lines therefore break where the platform draws them. Other families use the Go fonts, which the host registers. Headless runs without a host (tests, `tern native bundle`) measure the system font with the Go fonts.

The root font size follows the phone's text size (iOS Dynamic Type, Android's font scale): see [Accessibility](accessibility.md).

## Screen edges, bars and the keyboard

- **iOS.** The page runs under the translucent navigation bar and tab bar, as UIKit apps do.
- **Android.** The app is edge to edge. The host pads its bars by the status bar's and navigation bar's insets, and the page by the keyboard's (the IME inset).
- **The viewport.** `100vh` and an element fixed at `bottom: 0` reach from below the navigation bar (below the expanded large title on a stack's first screen, below the small bar on the others) down to the tab bar, or to the home indicator's area (the bottom safe area) when there is no tab bar. The home indicator's area isn't the page's: the screen's background, which is the page's, shows there, unless an element fixed at the viewport's bottom (a chat's composer, a toolbar) reaches it. Then the host paints that area in the color the element shows at its bottom edge, as a native toolbar reaches down to the screen's edge, on both platforms (Android's navigation bar area). The same goes for a page no taller than the viewport whose last element is in the flow, such as a chat room laid out as a `height: 100dvh` column with the composer at its end: the area takes the color the page paints across its bottom edge (a scroll container counts with its own background, not its content's). At the top, the navigation bar's area and what a pull past the page's top shows take the color the page paints across its top edge, such as a grouped list's background. `data-native-fill="none"` on `<html>` or `<body>` turns both off. A page needs no `env(safe-area-inset-bottom)` padding of its own for this: the viewport already ends above the home indicator. A scroll container that ends at the viewport's bottom while the page itself doesn't scroll (a pushed page of `ListGroup`s whose root is `height: 100dvh; overflow-y: auto`, or the scrolling row of a `height: 100dvh` grid under a header) reaches past the viewport down to the screen's bottom edge, as a table view does: its rows scroll under the home indicator (on iOS also under a tab bar; on Android under the navigation bar when there is no tab bar), and its end stops above them. A box around it that clips (`overflow: hidden`) keeps it inside. Its scroll position, as scripts see it, is unchanged.
- **The keyboard, on both.** The host tells Go how much of the page the keyboard covers: the keyboard's height less what the page already leaves free at the bottom (the home indicator's area, or the tab bar). Go lays the page out in what is left, as a phone's browser does, so a layout as tall as the viewport (a chat with its composer at the bottom) ends right on top of the keyboard (on iOS its color goes on behind the keyboard's round top corners), and scrolls the focused field into view, through its scroll views and the page. Focusing another field while the keyboard is up scrolls that one into view. Don't add `env(keyboard-inset-height)` or a spacer of your own: the room would be there twice.

Dark mode follows the phone on both: Go lays out again with `prefers-color-scheme: dark`, and the bars and controls take the scheme's colors. On Android a change of `uiMode` doesn't restart the activity. See [Styling and layout](styling.md).

## Icons

`data-native-icon` on bar items, swipe actions and context menu items, and the `icon` of tern.json's tabs, name [SF Symbols](https://developer.apple.com/sf-symbols/). iOS shows the symbol. Android has no SF Symbols, so the host draws a Material icon for the names below (Material Design Icons, Apache License 2.0; the path data is in [`Icons.java`](../../mobile/android/TernNative/Icons.java)):

| SF Symbol names | Material icon |
|---|---|
| `house`, `house.fill` | home |
| `magnifyingglass` | search |
| `person.crop.circle`, `person.crop.circle.fill`, `person.circle`, `person.circle.fill`, `person`, `person.fill` | account_circle |
| `ellipsis.circle`, `ellipsis.circle.fill`, `ellipsis` | more_vert |
| `list.bullet`, `list.dash`, `checklist` | list |
| `checkmark.circle`, `checkmark.circle.fill` | check_circle |
| `square.and.pencil`, `pencil` | edit |
| `plus`, `plus.circle`, `plus.circle.fill` | add |
| `books.vertical`, `books.vertical.fill`, `book`, `book.fill` | library_books |
| `trash`, `trash.fill` | delete |
| `checkmark` | check |
| `circle` | radio_button_unchecked |
| `arrow.uturn.backward`, `arrow.uturn.left`, `arrow.counterclockwise` | undo |
| `arrow.up.to.line` | vertical_align_top |
| `square.and.arrow.up` | share |
| `archivebox`, `archivebox.fill`, `tray.and.arrow.down` | archive |
| `star`, `star.fill` | star |
| `heart`, `heart.fill` | favorite |
| `bell`, `bell.fill` | notifications |
| `calendar` | calendar_today |
| `doc.text`, `doc.text.fill`, `doc` | description |
| `square.grid.2x2`, `square.grid.2x2.fill` | grid_view |
| `rectangle.portrait.and.arrow.right`, `arrow.right.square` | logout |
| `slider.horizontal.3` | tune |
| `rectangle.stack`, `square.stack` | layers |
| `gear`, `gearshape`, `gearshape.fill` | settings |
| `chevron.left`, `arrow.left` | arrow_back |
| `lock`, `lock.fill`, `lock.shield`, `lock.shield.fill` | lock |
| `phone`, `phone.fill` | call |
| `video`, `video.fill` | videocam |
| `info.circle`, `info.circle.fill` | info |
| `arrowshape.turn.up.left`, `arrowshape.turn.up.left.fill`, `arrowshape.left` | reply |
| `doc.on.doc`, `doc.on.doc.fill`, `doc.on.clipboard` | content_copy |
| `square.and.arrow.down`, `arrow.down.to.line`, `arrow.down.circle` | download |
| `face.smiling`, `face.smiling.fill` | mood |
| `pin.slash`, `pin.slash.fill` | push_pin, struck through |
| `chevron.right`, `chevron.forward` | chevron_right |
| `arrow.up.arrow.down`, `arrow.up.and.down` | swap_vert |
| `arrow.up` | arrow_upward |
| `arrow.down` | arrow_downward |

Only the names listed match; a `.fill` variant that isn't in the table has no icon. A bar item or swipe action with an unknown name shows its text instead, and a tab with an unknown name shows only its title. Pick names from this table if the app should look the same on both platforms.

## Differences from iOS

- **Large titles.** Android's bar has none, so the host draws the large title above the page: it scrolls with the page, and the bar's own title fades in as it goes under the bar, as iOS's large title collapses. The page's scroll offsets that Go sees don't include it.
- **Pushing and popping.** A pushed screen slides in from the end over the one below, which moves a quarter of the way and dims; popping reverses it. On Android 14 and later the back gesture previews the pop (`OnBackAnimationCallback`): the screen shrinks and follows the finger with rounded corners, the one below shows behind it, and letting go finishes or cancels the pop. Older versions get the pop's slide after the gesture.
- **Leading bar items** (`data-native-bar="leading"`) show at the end of the bar, before the others: the bar's start holds the back arrow and the title.
- **Bar menus** are a `PopupMenu`, with the menu's title as its first, disabled item.
- **Context menus** are the floating context menu, without icons and without a title (Android shows titles only in dialog context menus).
- **Swipe actions and pull to refresh** are drawn by the host, since Android has them only in AndroidX. See [Gestures and haptics](gestures.md).
- **Selects** use a `PopupMenu` with radio items rather than iOS's `UIMenu`.
- **Push** goes through UnifiedPush rather than Firebase, and scheduled notifications are inexact. See [Notifications and push](notifications.md).
- **Secure storage** doesn't survive a reinstall on Android, by design: its Keystore key is deleted with the app. The iOS Keychain keeps it. See [Secure storage](modules.md#secure-storage).
- **Architectures.** arm64 is built: current phones and emulators on Apple silicon. `tern native build -abi x86_64` builds for x86_64 emulators (Intel and AMD machines), as `tern native test` does on them; the dev host is arm64 only.
- **Transforms** have no skew on Android: a `skew()` (or a skewed `matrix()`) is left out, while scale and rotation apply.
- **Animations** run in a `ValueAnimator` on the main thread; a `slide` resizes its view's clip each frame rather than animating a mask as Core Animation does.
- **Memory** is reported as the process's PSS, which counts the app's share of the Android runtime and the zygote, so it doesn't compare one to one with iOS's footprint. See [Performance](performance.md).
- **The dev host** can't be opened from the launcher before `tern native dev` has started it once, since that passes it the dev server's URL (it keeps the last one). See [Development](development.md).

Release signing, App Bundles and haptics work on Android as on iOS: see [Release builds and signing](release-builds.md) and [Gestures and haptics](gestures.md#haptics).

## Native variants

When a component or a module can't work natively as it is, give it a native variant next to it: `Card.native.svelte` replaces `Card.svelte` in the native build wherever `Card.svelte` is imported, and `+page.native.svelte` replaces a route's `+page.svelte`. The web build never sees the variants.

```
src/lib/Map.svelte           a web map (a canvas library)
src/lib/Map.native.svelte    natively: a list of the places, with links
```

```svelte
<!-- src/lib/Map.native.svelte -->
<script>
  let { places } = $props();
</script>

<ul>
  {#each places as p (p.id)}
    <li><a href={`/places/${p.id}`}>{p.name}</a></li>
  {/each}
</ul>
```

The variant takes the same props as the original, since the same parent imports it.

Scripts have variants too: `crypto.native.ts` (or `crypto.native.js`) replaces `crypto.ts` (or `crypto.js`) wherever the app imports it, by a relative path or through `$lib`, and `store.native.svelte.ts` replaces `store.svelte.ts`. Use one for a module the native build can't compile or run, such as one that loads WebAssembly with `import.meta.url`. The variant should export the same names. It may import the module it replaces, to wrap it. Only the app's own files have script variants: files under `node_modules` keep their `.native.js` files to themselves, as packages for React Native ship such files.

```ts
// src/lib/crypto.ts             the web: a WebAssembly build
// src/lib/crypto.native.ts      natively: a native module, or pure JavaScript
export { encrypt, decrypt } from './crypto-js.js';
```

A package, or the app's `package.json` `"imports"`, can choose its native entry point by the export condition `tern-native`, which the native build resolves (the web build doesn't):

```json
{
  "imports": {
    "#crypto": { "tern-native": "./src/lib/crypto-js.ts", "default": "./src/lib/crypto-wasm.ts" }
  }
}
```

The native build resolves `svelte-custom-renderer` and `production` as well; those are Svelte's and Vite's, and may change. Use `tern-native` for your own entry points.

Most apps need no variants: hide or reshape web-only parts with `@media (display-mode: native)` in CSS first (see [Styling and layout](styling.md)), and keep variants for components whose code, not just their look, doesn't fit.

## What the native build rewrites

Svelte rejects some markup when it compiles for a custom renderer such as Tern Native's. So that pages written for the web compile unchanged, the native build rewrites these before Svelte sees them (the web build is untouched):

| Markup | Natively |
|---|---|
| `<svelte:head>…</svelte:head>` | An element the host doesn't show; its `<title>` names the screen (see [Pages and navigation](navigation.md)) |
| `<svelte:window>`, `<svelte:document>`, `<svelte:body>` | Removed. To listen on `window` or `document`, call `addEventListener` in an `$effect` |
| `transition:`, `in:`, `out:`, `animate:` | Attributes the renderer runs as native animations (see [Motion](styling.md#motion)); `|global` and `|local` are dropped |
| `{@html x}` | `x`'s text without its tags |
| `on:click={f}` | `onclick={f}`; modifiers are dropped, and an `on:` without a handler (event forwarding) is removed |
| `bind:value`, `bind:checked`, `bind:group`, `bind:files` | An attribute and an event handler, so the binding works both ways (see [Controls and forms](controls.md)) |
| `bind:this` | Kept: it works as on the web |
| Other element bindings, such as `bind:open` | A one-way attribute |
| Size bindings: `bind:clientWidth`, `clientHeight`, `offsetWidth`, `offsetHeight`, `contentRect`, the box-size bindings | Measured with Go's layout after each layout that changes the size |
| Bindings of the window and media: `scrollX`, `scrollY`, `innerWidth`, `innerHeight`, `outerWidth`, `outerHeight`, `online`, `focused`, the media bindings, `naturalWidth`, `naturalHeight` | Removed |

The rewrites live in [`packages/tern/src/native/compat.ts`](../../packages/tern/src/native/compat.ts) and [`bind.ts`](../../packages/tern/src/native/bind.ts). Code that depends on what was removed (a measured width, a transition's `introend`/`outroend` events) needs a native variant or a fallback.

The native build also swaps Tern's web router, forms and `@ternkit/tern/device` for their native versions wherever they are imported, in the app, in Tern UI and in Tern itself, so `goto`, `page`, `enhance` and the device APIs need no change.
