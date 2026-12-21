# Tern Native

Tern Native runs a Svelte 5 app, made of ordinary HTML elements and CSS, as a native iOS or Android app. There is no web view, and a release build has no JavaScript engine: the Svelte code is compiled to Go, Go lays the elements out with CSS, and a small host shows the result as UIKit views on iOS and Android views on Android.

## Status

Tern Native is **experimental**. Nothing in `kit` depends on it, its APIs and its protocol between Go and the hosts change without notice, and it has gaps (each page lists its own). [ADR 0034](../adr/0034-tern-native.md) records the decision, [ADR 0035](../adr/0035-native-gestures-and-device-apis.md) gestures, device APIs, notifications and store builds, [ADR 0036](../adr/0036-tern-ui-on-tern-native.md) Tern UI on native and [ADR 0037](../adr/0037-native-accessibility.md) accessibility.

Use it for apps you can test on the platforms you ship to, and expect to adapt your app when Tern changes. The [roadmap to 1.0](roadmap.md) says what it needs before it is stable, [Stable API](api.md) what 1.0 will cover, and [Upgrading](upgrading.md) what changed since the first release. It runs on iOS 17 and Android 11 and newer: see [Supported versions](platforms.md#supported-versions).

## How it differs from React Native and Expo

React Native runs your JavaScript in an engine (Hermes) on the phone and draws with React components made for it (`<View>`, `<Text>`, `FlatList`), styled with a JavaScript subset of CSS. Tern Native takes the components you already write for the web, `<div>`, `<button>`, `<input>`, `<a href>` and a stylesheet, and compiles them ahead of time to Go, which runs as part of the app's binary next to the layout engine. A Tern app with pages runs natively as it is: its routes become screens, and each screen loads its data from the same Go `Load` functions and posts its forms to the same actions as the web. Where Expo offers a build service, over-the-air updates and store metadata, Tern builds and uploads on your own machine or CI runner, with credentials you hold, and has no over-the-air updates. [Compared with React Native](react-native.md) measures both on the same app.

## What works today

- One Svelte component, or a whole Tern app with pages, on iOS 17+ and Android 11+ (arm64; see [Supported versions](platforms.md#supported-versions)), from the same source as the web app.
- Block, inline, flex, grid and table layout, `position`, inline SVG, system fonts, dark mode and the phone's text size.
- A navigation stack per tab, a tab bar, large titles, navigation bar items, links, `goto` and the rest of `@ternkit/tern`'s navigation API, and deep links (a URL scheme, universal links, App Links).
- Page data, with streamed values, preloading and a cache that shows each page's last data when the server can't be reached (also at start); form actions with `use:enhance`, session cookies and sign-in, `fetch`, timers and `localStorage`.
- Native controls for `<select>`, `<textarea>`, date and time inputs, range sliders and switches, and file inputs with the photo picker and camera; fields stay above the keyboard.
- Scrolling and measuring from script (`scrollIntoView`, `getBoundingClientRect`, `ResizeObserver`, `IntersectionObserver`) from Go's layout.
- Long lists of thousands of rows: only what is on screen gets views.
- Swipe actions, context menus, pull to refresh, drags and haptics, written as markup and DOM events.
- Geolocation, the clipboard, the share sheet, notifications and push, secure storage, and native modules of your own in Go with Swift and Java glue.
- Tern UI's components, including dialogs as sheets and alerts, and screen readers (VoiceOver, TalkBack) from the markup's ARIA.
- `tern native dev` with a reload in well under a second on the Simulator, emulator or a phone, and store builds, checks and uploads with `tern native build -release`, `doctor` and `submit`.

## The docs

**Start**

- [Getting started](getting-started.md): requirements, a new app from `tern new -template native`, the Simulator, the emulator, a phone and a first release build.
- [How it works](how-it-works.md): the renderer, the compiler, layout, views and patches, and the development engine.

**Building apps**

- [App config](app-config.md): tern.json's `mobile` section, icons, the launch screen and permissions.
- [Pages and navigation](navigation.md): routes as screens, links, tabs, titles and navigation bar items.
- [Data, forms and sign-in](data.md): page data, actions, cookies, CSRF, `fetch` and timers.
- [Styling and layout](styling.md): the CSS that is supported, and what isn't.
- [Controls and forms](controls.md): inputs, `bind:`, selects, text areas, switches, sliders and dates.
- [Long lists](lists.md): windowed views and progressive rendering.
- [Images](images.md): `<img>`, loading, caching and sizes.
- [Web views](web-views.md): `<iframe>` as a native web view, messages with its page.
- [Gestures and haptics](gestures.md): swipe actions, context menus, pull to refresh, drags and haptic feedback.
- [Device APIs](device-apis.md): geolocation, clipboard, sharing, files and the camera, storage and the network.
- [Notifications and push](notifications.md): local notifications, scheduling and push on both platforms.
- [Native modules](modules.md): your own Go modules with Swift and Java glue, and secure storage.
- [Tern UI on native](ui.md): which components map to what.
- [Accessibility](accessibility.md): roles, names, states, focus and live regions for VoiceOver and TalkBack.
- [iOS and Android](platforms.md): where the platforms differ, and native variants of components.
- [Mac apps](macos.md): the app on macOS with Mac Catalyst (`tern native dev -mac`, `tern native build -mac -sign`): hover, keys and menus, signing and notarization, and the gaps.

**Shipping**

- [Development](development.md): `tern native dev`, the dev host, hot reload and devices.
- [Release builds and signing](release-builds.md): builds for iOS and Android, certificates and the upload key.
- [App stores](app-stores.md): `tern native doctor`, the privacy manifest, `tern native submit` and CI.

**Reference**

- [CLI reference](cli.md): every `tern native` command and flag.
- [Stable API](api.md): what 1.0 covers under semantic versioning, and what is internal.
- [Upgrading](upgrading.md): from v1.31.0 to the current API, and the behaviour an app may notice.
- [Performance](performance.md): current numbers and how they are measured.
- [Compared with React Native](react-native.md): the same app measured in both.
- [Internals](internals.md): where the code is, the patch protocol, launch arguments and the tests.

## Examples

- [examples/native-todo](../../examples/native-todo): one component with a native entry, a native module, an icon and a launch screen; the app the measurements use.
- [examples/shelf](../../examples/shelf): the [tutorial](../tutorial/README.md)'s app with accounts, which runs natively with a `mobile` section and two tabs.
- [examples/ui](../../examples/ui): Tern UI's gallery, natively too.
- `tern new -template native`: a starter for the web, iOS and Android (see [Getting started](getting-started.md)).
