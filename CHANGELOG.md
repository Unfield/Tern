# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). Before v1.0.0, minor versions may contain breaking changes.

## [Unreleased]

### Fixed

- `Command`, `Dialog` and what builds on it (`Sheet`, `Drawer`, `AlertDialog`): opening it again right after Escape works. The browser reports the close some milliseconds later, and until then `open` was still `true`, so the palette's hotkey closed it instead and a button that opens a dialog did nothing.
- Error pages are styled from the first paint: the HTML of a 404 or a failed `Load` links the stylesheets of the `+error.svelte` it renders, and preloads its code. They came with the JavaScript before, so the page showed unstyled for a moment. In `tern dev` its styles are in the HTML too.

## [1.66.2] - 2027-01-01

### Fixed

- Tern Native on iOS: the color of a bar that sits on the keyboard, such as a chat's composer, goes on behind the keyboard. The page's background showed in the gaps at the keyboard's round top corners.

## [1.66.1] - 2026-12-31

### Fixed

- `invalidate(key)` reruns the loads when the page's address has a `#hash`. It only scrolled to the hash and added a history entry.
- A link to a `#hash` on the same page with `data-tern-replacestate`, `goto('#hash', { replaceState: true })`, and a link to the address already shown replace the history entry instead of adding one.

## [1.66.0] - 2026-12-31

### Added

- Tern Native: the test step `type:Text` types into the focused field a letter at a time, as the keyboard does, and fails when the field loses the keyboard; `touch:Text` taps a text that isn't a control, and `keyboard:open` and `keyboard:closed` check whether a field has the keyboard.

### Changed

- Tern Native: a tap beside a focused text field closes the keyboard, as in a browser. A tap on a button, a link or another control works at once and leaves the keyboard open.

### Fixed

- Tern Native: the keyboard no longer closes after the first letter in `Composer` and `ChatThread`. A focused field keeps the keyboard when its view, or one around it, moves to another place on the screen (iOS and Android).
- Tern Native on iOS: the caret of a `<textarea>` starts where its placeholder does (it sat 5 points beside it, in the first letter, and lines broke 10 points early) and is as tall as the text, also with a larger `line-height` and after a message was sent.
- Tern Native: an empty `<textarea>`, and an empty last line in one, is as tall as a line with text: the field no longer grows with the first letter.

## [1.65.2] - 2026-12-30

### Fixed

- `Dialog`, and `AlertDialog`, `Sheet` and `Drawer`, which build on it, and `Command` as a dialog: opened again right after closing, they no longer close by themselves.

## [1.65.1] - 2026-12-28

### Fixed

- `Tabs`: the selected tab no longer sits partly under the fade at the row's end, and stays in view when the row gets narrower or its tabs wider (a font that loads late), unless the user has scrolled the row away.
- `Empty`: a text link beside a button in `actions` is centred on it, and actions that don't fit side by side wrap.

## [1.65.0] - 2026-12-27

### Added

- `enhance` and `pan` are also attachments: `{@attach enhance}`, `{@attach enhance(submit)}` and `{@attach pan(handler)}`. Svelte 5.62 deprecates `use:`; `use:enhance` and `use:pan` keep working, on the web and in Tern Native.

### Changed

- Tern needs Svelte 5.56.5 or later (before: 5.46.4). Update it with `npm install svelte@latest`.
- Tern UI and the starter templates no longer use `class:`, `use:` and `{@const}`, which Svelte 5.62 deprecates, so `tern check` in a new app has no warnings about them.

## [1.64.2] - 2026-12-27

### Fixed

- Status colors keep their hue in the browser: the title of a warning `Alert` is amber, no longer green in dark mode and wine-red in light mode. The same goes for the text, borders and backgrounds the other components mix from two colors, such as in `Badge`, `Banner`, `Toaster`, `Stepper` and `EventCalendar`. They mix in OKLab now, as Tern Native already did.

## [1.64.1] - 2026-12-27

### Changed

- Updated dependencies, among them `golang.org/x/net`, `golang.org/x/crypto`, `github.com/coder/websocket`, `@codemirror/view` and `@sveltejs/vite-plugin-svelte`. Tern is tested with Svelte 5.63 and Vite 8.4.6.

## [1.64.0] - 2026-12-27

### Added

- `Sidebar`: groups with `collapsible` fold, with their label as the button. `bind:closedGroups` has the ids of the folded ones (a group's `id`, or its `label`), so an app can keep them, such as in a cookie that lets the server render them folded. The group with the current page opens as the user arrives; folded again, its label is marked.

### Fixed

- `Sidebar`: group labels are a whole number of pixels high, so Safari no longer makes the sidebar twitch under a blurred bar as the page scrolls. The ids of the groups are unique when a page has several sidebars or shows the drawer.

## [1.63.2] - 2026-12-27

### Fixed

- Tern Native: long lists take far less memory and time in apps whose CSS has a `:hover`, `:disabled`, `:last-child` or sibling rule anywhere, which `@ternkit/tern/ui` brings along. One such rule gave every element its own computed style; now elements share them again. 1,000 rows of the todo example keep 25 MB instead of 65 MB and are laid out about ten times as fast. A change to a list also no longer lays out all its siblings because of such a rule.
- Tern Native: `:first-child::before` and other sibling selectors on `::before` and `::after` match each element for itself, where all elements styled alike took the first one's match.

## [1.63.1] - 2026-12-27

### Changed

- Compiling the server renderer to Go takes a quarter of the memory it did and a third of the time: on the dashboard example `tern build`'s own process peaks at 530 MB instead of 2 GB. The Go it writes is the same.

## [1.63.0] - 2026-12-27

### Changed

- `tern build` writes the compiled server renderer as several Go packages in `.tern/native/go` instead of one 14 MB file in the main package. On the dashboard example, the largest compile needs 354 MB of memory instead of 2.7 GB, all compilers together at most 830 MB, and the build takes 19 seconds instead of 29. After a change to a page, Go compiles only the packages it touches and takes the others from its build cache. The rendered HTML and its speed are the same.
- Large literals of plain data at a module's top level, such as a locale's messages, compile to JSON the renderer parses once instead of to code.
- The compiled renderer is part of a build only with the build tag `tern_native`, which `tern build` sets. `go test`, `go vet`, `tern dev`, a plain `go build` and editors no longer compile it: `go test` on the dashboard example took 4.5 GB for it. They render with the JavaScript engine; `go test -tags tern_native ./...` uses the compiled renderer.
- Build tags in `GOFLAGS` no longer keep the JavaScript engine in the binary: `tern build` adds its own to them.

### Fixed

- `EventCalendar`'s title no longer makes the page wider than a phone in a week across two years, such as "Dec 27, 2026 – Jan 2, 2027": it wraps.

## [1.62.1] - 2026-12-26

### Fixed

- `NavigationMenu` stays closed when Escape, a click outside or a link closes it right after the pointer reached its button. The hover delay was still running and opened the panel again.

## [1.62.0] - 2026-12-26

### Added

- `Command`: items take `hint` (muted text after the label, searched too and shortened before the label is), `icon` (a snippet before the label) and `searchOnly` (left out until something is typed). `limit` shows at most that many matches, the best ones, and says how many more there are.

### Changed

- `Command` ranks what it finds: labels that start with the query, then labels with it at the start of a word, then inside a word, then keywords, hints and groups. Equal matches keep their order.
- `Command` in a dialog sits near the top of a phone's screen and stays short enough to fit above the keyboard.
- `Command` prepares its search text once per list instead of on every key, so thousands of items stay fast to search.

## [1.61.0] - 2026-12-24

### Added

- Tern Native: `mobile.icon` takes four optional images. `dark` and `tinted` are the icon of iOS 18's dark and tinted home screens (1024-pixel `luminosity` appearances in the `AppIcon` set; transparency kept, the tinted one made grayscale). `monochrome` is Android 13's themed icon, the adaptive icon's `<monochrome>` layer, placed in the same 72 dp as the icon. `small` is the icon at iOS's 20 and 29 points and Android's legacy mdpi and hdpi icons. `tern.json` checks each file exists, is a PNG or JPEG and is square, and `tern native doctor` checks the generated files. Without them the build writes the same files as before.

## [1.60.1] - 2026-12-24

### Fixed

- `Page` actions on a phone: a label too long for an equal share of the row no longer wraps onto two lines and makes its button taller than the others; it takes a row of its own, and every action stays one height.

## [1.60.0] - 2026-12-24

### Added

- `Empty` takes `illustration` for a wide drawing above the title, such as an inline SVG: shown at its own width up to the box, without the icon's round tinted badge, hidden from screen readers. It wins over `icon`.

## [1.59.0] - 2026-12-24

### Added

- `FieldRow`: fields and a button in one row. Labels sit above, every control is the same height on one line, a button lines up with the controls rather than the labels, an error under one field moves nothing, and on phones each field takes the width and the buttons share the last line.
- `Table` and `DataTable`: `stack="phone"` shows each row as a card on phones, each value beside its column's name (hidden from screen readers, which read the column headers). A stacked `DataTable` keeps its sort buttons and select-all box above the cards.
- `Table`: an `actions` snippet for buttons at the end of each row, under a column header screen readers read as Actions, as in `DataTable`.
- `Tabs`: `wrap` puts many tabs on as many lines as they need, as pills, instead of a row that scrolls.
- `Button`: `variant="danger-outline"`, a quieter destructive button with a red label and border, for an action on every row of a table.
- `RadioGroup`: `columns` lays the options out in equal columns, one column on phones.
- `Breadcrumb`: `current={false}` for a trail of only the pages above, all links, without `aria-current`.
- `Page`: `currentCrumb` repeats the title as the last crumb, marked as the current page.
- Theme: `--tern-info` and `--tern-info-soft`, a blue for information, in light and dark.
- `AppBar`: the shared bar of an app among several, with a menu button for the sidebar, an app switcher, the logo linking home, a `start` slot such as a workspace picker, search (behind a button in a narrow bar), `actions` and an account menu with the user, the app's items, Appearance, Language and Sign out. 56px plus the iPhone's top safe area, sticky on whole pixels, laid out by its own width with container queries, its height in `--tern-appbar-height`, and hidden in Tern Native.
- `Sidebar`: `belowAppBar` starts it under an `AppBar` without a header or a phone bar of its own (its collapse button sits at the bottom, above the footer), and `bind:open` opens its phone drawer from outside, such as from the AppBar's menu button.
- `contextMenu(items, { label })`: a context menu as a Svelte attachment, for table rows and list items without a wrapper element, with the same items as a ⋯ `Menu`. In Tern Native it adds `NativeMenu`'s markup inside the element.
- `contextMenu(() => items)`: items as a function, for live lists (chats, logs, deployments). With an array or a function, and in `Menu`, items that change while the menu is open update it in place: it stays open and keeps focus on the same item.
- `contextMenu(items, { links: true })` and `ContextMenu`'s `links`: the app's menu on links inside too, instead of the browser's. By default a link keeps the browser's menu (open in a new tab, copy the link).
- `AppBar`'s `signOut` takes a function, called by the last item, which is disabled until its promise settles.
- `Menu`: `chevron={false}` for a trigger without the chevron, `header` for content above the items, and `bind:open`.
- `MenuItem`: `target` for links (`_blank` gets `rel="noopener noreferrer"`), `current` for the page or app the user is on (`aria-current="page"` and a check), and `detail` for short text at the end. A `row` with an `icon` shows its label at the start, as a setting.
- `Avatar`: `decorative`, for an avatar inside something that already names the person: no alt text, and initials that screen readers and voice control don't read.
- `tern-float` and `floatOut`: the motion of Tern's floating surfaces for your own, with `--tern-duration-exit`, `--tern-ease-out` and `--tern-ease-in`.
- examples/ui: an app shell page (`/shell`) with the AppBar, a Sidebar under it and context menus on table rows and list items, with Playwright tests.
- `SortableList` has an edit mode: `editing` (bindable) puts the list in the platform's reorder mode in Tern Native, as Mail's or a chat list's edit mode. Each row gets a grip at its trailing edge that drags it: the row lifts with a shadow, the other rows slide aside, with haptics on the lift, while crossing rows and on the drop, and the scroll view scrolls near its edges. `onreorder({ key, from, to })` is the same as for a drag on the web. VoiceOver and TalkBack read each row as one element with the actions Move up, Move down, Move to top and Move to bottom, translated (English and German built in). In a browser `editing` shows the handles of a list with `handle={false}`.
- Tern Native: `data-native-reorder` on a list puts its element children in reorder mode, for a plain `<ul>` too; the list gets a `reorder` event with `{ from, to }`, and `data-native-reorder-labels` names the screen reader actions. While a list is in reorder mode its rows' taps, swipe actions, context menus and drags are off. See [Reordering](docs/native/gestures.md#reordering).
- Host test steps `drag:Text=N`, `lift:Text=N`, `drop` and `action:Label=Name`, on iOS and Android: drag a row in reorder mode by its grip, hold it mid-drag for a screenshot, and do a screen reader's custom action.
- The gallery's Sortable list page has Reorder and Sort rooms by name in its bar's menu, and Done while reordering; host test `16-reorder`.

### Changed

- `Page` no longer repeats its title as the last crumb, right above the h1: the crumbs are the pages above, all links. `currentCrumb` brings the old trail back.
- `Page`: on phones the actions take the row under the title and share it in equal columns.
- `Tabs`: a row with more tabs than fit keeps the selected tab in view and fades at the edge that has more tabs.
- `Alert`, `Banner` and toasts: the `info` tone is blue (`--tern-info`) rather than the accent, so a notice doesn't read as a link or a selected state.
- `Empty` inside a `Section` has no frame of its own, as the section is one.
- `KeyValueItem`: a value with badges and a button wraps onto more lines instead of overflowing the list.
- Only one `Menu` or `ContextMenu` is open at a time: opening one closes the other, also when it opens by the keyboard.
- `ContextMenu` leaves the browser's own menu in text fields, on links (open in a new tab, copy the link), on selected text and on Shift+right-click.
- Menus with icons on only some items keep the icon column for all of them, so the labels line up.
- Menus highlight an item in a neutral tone, under the pointer or on keyboard focus only: a menu opened by the pointer focuses its first item without showing it, so nothing looks selected. The accent stays for what is current or checked.
- Floating surfaces open and close with one short motion: menus and context menus, `SelectMenu`, `Combobox` and `MultiCombobox` lists, `Popover` (and so `DatePicker` and `TimePicker`), `Tooltip`, `HoverCard`, `NavigationMenu` and `FilterBar`. They fade, scale from 0.96 and slide 4px out of their anchor's side, and close back the same way, a little faster. Before, menus had no exit and most surfaces no motion out at all. Focus return and Escape don't wait for it, and with `prefers-reduced-motion` there is no motion. Tern Native keeps the platform's own.

### Fixed

- Menus: a menu opened by keyboard under a pointer at rest no longer moves focus to the item under the pointer. That happened when the menu appeared or slid in beneath it, so End then Enter could pick that item instead of the last. Items now follow the pointer only when it moves.
- Tern UI's own texts that were still English in every locale are translated (English and German): `ChartFrame`'s "Show data" and its table's name, `Sidebar`'s "Collapse sidebar" and "Expand sidebar", `Carousel`'s play and stop buttons, its role descriptions and "1 of 5", the charts' role description, keyboard hint, "Other", "total" and "no data", `Stat`'s up, down and default period and its trend's name, `Header`'s navigation name, `Combobox`'s searching spinner, `DataTable`'s row count, selection status, row checkboxes and pagination name, and `Breadcrumb`'s "Show 2 more".

## [1.58.2] - 2026-12-24

### Fixed

- `NotificationInbox`: the list in the bell's popover overflowed it by its 2px of borders, so the popover showed a horizontal scrollbar.
- tern.land: a component preview sized popovers like its own blocks (640px wide), so a popover such as `NotificationInbox`'s opened far off its trigger.

## [1.58.1] - 2026-12-23

### Added

- Tern Native: context menus (`data-native-contextmenu`) have submenus. A `role="menu"` with an `aria-label` is one, with the symbol `data-native-icon` names: a child `UIMenu` on iOS, a submenu of Android's `PopupMenu`, and in the popup card with a palette a row that opens a card of its items. A submenu can sit in a section next to a palette and hold submenus of its own. `NativeMenu` writes a `MenuItem` with `items` as a submenu, so `ContextMenu`'s submenus are the platform's own; before, its items were a section.
- Tern Native on Android: Material icons for `chevron.right`, `arrow.up.arrow.down`, `arrow.up` and `arrow.down`.
- examples/ui: a room's menu in the sortable list has Star and Pin as a palette and a Move submenu, with a Playwright test, a host test (`tests/native/15-menu-submenu.txt`) and a check in `TestNative`.
- examples/ui: a chat with a big photo (`/chat/big`): a 2 MB landscape JPEG (`/landscape.jpg`, made by the server) from a Blob's object URL and from its URL, an app's flex figure, buttons that save it from each kind of source, a host test (`tests/native/14-big-photo.txt`) and checks in `TestNative` of the time pills' hairline and order over their photos.

### Fixed

- Tern Native on Android: a palette's icons are centered in their cells. With few items, such as two, each sat at its cell's left edge.
- Tern Native: `saveToPhotos` saves a `Blob` without a name. The file had no extension, and Photos refused it (`PHPhotosErrorDomain` 3302); it is now named for its type (`image.jpg`), a name without an extension gets one, and iOS also passes the type to Photos. `saveToPhotos` and `openFile` take a `Blob`, a `File`, an object URL, a `data:` URL or an `http(s)` URL, and take no name from a `data:` URL's base64.
- Tern Native: `fetch` reads `data:` URLs and the object URLs `URL.createObjectURL` makes (`data:` for a Blob in memory, `file:` for a picked file), so `res.blob()`, `arrayBuffer()` and `text()` give the bytes back. Before, it sent them to Go, which only takes `http` and `https`. A `blob:` URL rejects with a `TypeError`.
- `ChatThread`: the time's pill over a photo has a light hairline, so it keeps its shape over a dark photo, where the dark scrim alone had no visible edge and only the time showed.
- `ChatThread` in Tern Native: a message whose snippet draws its image later, such as from an object URL once loaded, becomes a media message: the thread looks again once the snippet has drawn the change, as the native `MutationObserver` doesn't call back.

### Changed

- `scripts/native-host-tests.sh` skips native-todo's crash scripts on iOS and the Mac when `CI` is unset, as a crash there opens macOS's crash dialog in front of the Mac's user; it says so when it does. CI and Android run them all.

## [1.58.0] - 2026-12-23

### Added

- Toasts stack like cards: the newest in front and up to `visibleToasts` (3) behind it, smaller and peeking out. Hovering, focusing or tapping the stack opens it into a list, new toasts come in from the toaster's edge and closed ones leave toward it, and with `prefers-reduced-motion` they only fade. A toast swiped toward the edge flies off, and a short or slow drag snaps back. In Tern Native the stack and its transitions run as native animations and the swipe uses the platform's pan recognizer.
- `toast.info`, `toast.loading` (a spinner that stays until updated), `toast.promise(promise, { loading, success, error })` with `success` and `error` as texts or functions of the result, `toast.custom(snippet)`, and `toast.dismiss(id?)`, which closes every toast without an id (so does `dismiss()`). A toast given the `id` of one that is shown updates it in place.
- Toast options: `action` and `cancel` buttons (`{ label, onClick }`), `onDismiss` and `onAutoClose`, `icon` (text, a snippet or `null`), `important` (announced at once, as errors are), `dismissible`, and per-toast `closeButton` and `richColors`. Ids may be strings.
- `Toaster` props: `position` adds `top-center` and `bottom-center`; `expand`, `richColors`, `closeButton` (on by default), `visibleToasts`, `duration`, `gap`, `offset` and `hotkey`. Alt+T moves the focus to the newest toast, and Escape closes the focused one. Under 600px toasts span the screen.
- Icons for the success, error, warning, info and loading tones, and `--tern-toast-*` tokens for the toasts' colours, sizes and buttons (see docs/ui.md, Toasts).
- examples/ui: a Toasts page with every kind, position and option, Playwright tests for the stack, swiping, promises, buttons, updates, Dismiss all, Alt+T, reduced motion and phone widths, and a host test (`tests/native/13-toasts.txt`).

### Changed

- Toasts have a tone icon instead of a coloured left border, and the timers of toasts that wait behind the visible ones don't run until they show.

## [1.57.3] - 2026-12-23

### Added

- Tern Native: context menus (`data-native-contextmenu`) have sections, palettes and selected items. An `<hr>` or `role="separator"` starts a section, a `role="group"` is one titled by its `aria-label`, a group with `data-native-palette` is a row of small items across the menu's top (`UIMenu` with `.displayAsPalette` on iOS 17 and later), and an item with `aria-pressed="true"` or `aria-checked="true"` is selected. On Android a menu with a palette is a popup card by the row, on its side (`data-native-align="start"` or `"end"`), with Material icons; one without stays a `PopupMenu`, now with its sections as groups.
- `NativeMenu` (`@ternkit/tern/ui`) writes a list of `MenuItem`s as that markup, and `MenuItem.nativeIcon` names an item's SF Symbol. `ContextMenu` uses it: its long press now opens the platform's menu with its sections, row and submenus instead of a flat list.
- `ChatThread` in Tern Native: a long press on a bubble opens the platform's own menu, as in a phone's chat app. On iOS the bubble lifts out of the dimmed thread, with the quick reactions as a palette (yours selected) and Reply, Copy text, Edit, Pin and Delete under it with SF Symbols; on Android a popup by the bubble, on its side, with the reactions on top. "Add reaction…" opens the picker as a sheet.
- `ChatThread`: `onsave(message)` and `onshare(message)` add Save and Share to a media message's menu.
- `saveToPhotos(source, options)` in `@ternkit/tern/device` adds an image or a video to the photo library: `PHPhotoLibrary` (add-only) on iOS, with the new `photos` permission in `mobile.permissions`; `MediaStore` on Android 10 and later; a download in a browser.
- Tern Native: Material icons on Android for `arrowshape.turn.up.left`, `doc.on.doc`, `square.and.arrow.down`, `face.smiling` and `pin.slash`.
- Tern Native host tests: the step `item:Label` checks that the menu the last `press:` opened has the item Label (`item:-` closes Android's popup). `press:` also finds an image by its alt text.

### Changed

- `ChatThread`: a media message's menu has no Edit, and no Copy text when its text is only the file name. The context menu in a browser lines up with the bubble's side (the end for your messages, the start for others'), under or over it rather than at the pointer. A long press no longer focuses the menu's first reaction, so no focus ring shows on touch; only the reactions you gave are checked.
- `ChatThread`: a media bubble has a hairline over its edge (`--tern-chat-media-ring`, the separators' colour by default), so a light image keeps its rounded corners on a light thread. In the phone look a media bubble's time sits above its reaction badges instead of under them.

### Fixed

- Tern Native: a scroll container nested in flex boxes on a pushed page that fits the screen, such as a room's details (`height: 100dvh` shell, a flex body, a grid section with `overflow-y: auto`) with a `Toaster` after it, stopped at the home indicator's line with an empty strip under it. It already ran on under the home indicator (fitEdges), but the page's bottom fill, which paints the home indicator's area in the colour along the page's bottom, lay over it there and hid its rows. While a scroll view runs to the screen's edge, the fill now lies under the page, so the rows scroll under the home indicator over the page's colour. The `edge:` host-test step also fails when the fill covers the scroll view.
- Tern Native: `ChatThread`'s add-reaction chip, hidden on touch screens with `clip-path`, which Tern Native doesn't support, still drew its 2rem height, background and ring as a thin white line at a media bubble's edge, by its reactions. It now has no height, background or ring while hidden.
- Tern Native: a box with a context menu or swipe actions in it (`data-native-contextmenu`, `data-native-swipe`), or a `hidden` element with buttons, was no longer read as one block of text: those hidden buttons counted as interactive content, so VoiceOver and TalkBack read a wrapped text line by line. Hidden elements and gesture markup no longer count.

## [1.57.2] - 2026-12-23

### Fixed

- Tern Native on iOS 26: a navigation bar's search field (`data-native-search`) could land in a toolbar at the screen's bottom instead of under the title, when its content replaced another screen's in place, such as a list shown after a sign-in or setup screen. The field now always sits under the title (`searchBarPlacementAllowsToolbarIntegration` is off).

## [1.57.1] - 2026-12-23

### Added

- Tern Native: the host-test steps `press:Text`, which long-presses the text Text as a finger would, and `edge:Label`, which checks that the scroll container around Label runs on to the screen's bottom edge.

### Fixed

- Tern Native: when a screen's content changed in place while a field had the keyboard, such as `{#if signedIn}<Chat />{:else}<SignIn />{/if}` after signing out, the keyboard closed but the page kept its height and stayed cut off at the keyboard's top until the app restarted. The field going away closed the keyboard in the middle of applying the update, and the rest of the update, laid out for the open keyboard, overwrote the new layout. Events and keyboard changes that applying an update causes (the field's `change`, `blur` and `focusout`, the keyboard closing) now reach the app after the update, and the screen on top measures the keyboard again after each update and after loading. On Android a focused field that goes away also closes the keyboard.
- Tern Native: `margin-top: auto` and `margin-bottom: auto` on an item of a flex column were ignored, so a button meant for the bottom of a full-height column sat right under the content above it. Auto margins in a column now take the free height before `justify-content`, as they already did across a row.
- Tern Native: a flex or grid box with `aspect-ratio` and a `max-height` that caps it, such as a `<figure>` 17rem wide with `aspect-ratio: 276 / 1200` and `max-height: 20rem` holding a tall picture, gave its content the uncapped height: a grid figure was as tall as its ratio (1182px instead of 320px), and an image stretched or centered in a flex figure was laid out below its box, leaving the figure empty. The height `aspect-ratio` gives is now clamped by `min-height` and `max-height` before the content is laid out in it, as in a browser: the figure is 17rem × 20rem and the contained picture shows about 4.6rem wide in it.
- Tern Native: a long press on a message in `ChatThread` opened no menu and only toggled the message's time, like a tap, so reply, react, copy, edit and delete couldn't be reached by touch. The host fired `contextmenu` on the box that listens for it (the thread) instead of the element under the finger, so the thread found no message there, and the finger's lift then counted as a tap. A long press now fires `contextmenu` on the element under the finger, from which it bubbles up as in a browser, with `pointerType: "touch"`, and the lift is no tap: the message's menu opens and a short tap still toggles the time. Android does the same.
- Tern Native on Android: a drag inside a scroll container in a box with pointer listeners, such as `ChatThread`'s message list, scrolled nothing: the box took the drag as its own pan. A drag that starts over a scroll container inside the box, along the direction it scrolls, now scrolls it, as on iOS, and what it can't scroll goes on to the page.
- Tern Native: a scroll container that ends at the viewport's bottom without filling the page, such as the scrolling row of a `height: 100dvh` grid under an account page's header, stopped hard at the home indicator's line. A scroll container in a stretched grid row shorter than its content, such as `grid-template-rows: auto minmax(0, 1fr)`, was as tall as its content, so it ran past the viewport and the page clipped it there; it is now the row's height and scrolls, as in a browser. And since 1.56.1 only a container whose top was the page's top and that was as wide as the viewport ran on under the home indicator. Any scroll container that ends at the viewport's bottom while the page doesn't scroll now reaches the screen's bottom edge, with the home indicator's area as its content inset, so its rows scroll under it and its last row scrolls above it. On Android the same goes for the navigation bar when no tab bar shows.
- Tern Native: a text field's `text-align` was ignored, so `ListRow`'s field (`bind:text`) showed its value at the start of the row, next to the label, instead of at its end as in Settings. Text fields and text areas now align their text as `text-align` says (`end` follows the writing direction) on iOS and Android; the web and touch styles already did.
- Tern Native: a text field with a long value, such as a `ListRow` with `bind:text` and a long email address, wrapped its value onto several lines when it was measured, so the row grew taller although the field shows one line, and the value could widen an auto grid column past the screen. A single-line field is now measured as one line, at most 20 characters wide (HTML's default `size`), and its value scrolls sideways inside it, as in a browser, a `UITextField` and Android's single-line field.
- Tern Native: `element.blur()` did nothing on the host, and `document.activeElement` was `null` when nothing had focus. `blur()` on the focused field now closes the keyboard and fires `blur` and `focusout`, as in a browser, and `document.activeElement` is the focused element or `document.body`. A field's own `blur` events from the host also clear `document.activeElement` now.

## [1.57.0] - 2026-12-23

### Added

- `ChatThread` has a phone look, as a phone's chat app: on by default in Tern Native and on touch screens, and `look="phone"` or `"desktop"` chooses it anywhere. Reactions are small badges over the bubble's bottom edge, the last bubble of a group has a tail corner, and the "Latest messages" button is a round ↓ button floating over the thread with the count of new messages, not a strip.
- `ChatThread`: a message that is only an image or a video is the bubble itself, rounded and without a frame, with its time on it; with text under it, the image fills the top of the coloured bubble. The thread finds such a message in the `message` snippet, and `ChatMessage.media` (`true`, `'top'` or `false`) says so itself.
- `ChatThread`: "Delivered" or "Read" under your last message, from `ChatMessage.status` (`'delivered'`, `'read'`); `status="every"` or `"never"` changes that.
- `ChatThread`: `authors="auto"` (the default) names others' groups only when more than one other person writes; `"always"` and `"never"` choose.
- `ChatThread`: tokens for its colours and shapes: `--tern-chat-bg`, `--tern-chat-own-bg`, `--tern-chat-own-fg`, `--tern-chat-other-bg`, `--tern-chat-other-fg`, `--tern-chat-radius`, `--tern-chat-joined`, `--tern-chat-tail`, `--tern-chat-reaction-bg`, `--tern-chat-reaction-overlap` and `--tern-chat-chip-height`.
- `Composer` and `ChatThread`: `attachOptions` (`MenuItem[]`) makes the attach button a "+" that opens a menu of "Photo or file…" and the app's items. In the phone look (`look`), the send button is inside the field and shows once there is something to send.
- `Avatar`: initials are on one of eight calm colours, picked from the name, the same on the web and natively, each at 4.5:1 or more in light and dark (`--tern-avatar-1-bg` to `--tern-avatar-8-fg`, `avatarTone(name)`). `AvatarGroup`'s faces use them too. `color` sets one colour instead.

### Changed

- `ChatThread`: an avatar sits at the bottom of its bubble, not beside the reactions under it.
- `ChatThread`: loading earlier messages shows a small spinner centred at the top of the thread instead of a "Loading earlier messages" pill over the first message. It shows only when the load takes longer than 150 ms; screen readers still hear it.

### Fixed

- `ChatThread`: the loading indicator could stay up after opening another room: a load of the previous conversation that never settled kept it, and the thread wouldn't ask for older messages again. Replacing the messages with another conversation now ends the load, and the indicator also goes when `hasOlder` turns false.
- `VirtualList`: loading earlier rows while at the very top could throw the reader to the end, or to the top of the new rows, when the first row stayed first, such as a day separator shared by the old and new rows. The place is now kept by the row after it. A jump to a row, as `ChatThread`'s `scrollToMessage`, also leaves the end, so rows loaded after it no longer pull the list back down.

## [1.56.2] - 2026-12-22

### Added

- Tern Native: `data-native-search-bar="visible"` or `"hidden"` on a search field (`data-native-search`) chooses whether the navigation bar and its items stay while the user searches. By default they stay in sheets and full-screen pages and move away elsewhere.
- Tern Native: the host-test step `alert:Text` taps a button of the system alert that the screen shows.

### Fixed

- Tern Native on iOS: dragging a chat's message list didn't close the keyboard. Since 1.56.1 a scroll container that fills the page scrolls on its own instead of the page, and only the page's scroll view closed the keyboard on a drag. Every scroll container now does: drag down and the keyboard follows the finger, as in Messages, and the page and its composer settle above where the keyboard ends up. On Android, Back closes the keyboard, as before.
- Tern Native: there was no `history` global, so `history.back()` threw a ReferenceError. `history.back()` and `go(-n)` now go back through the app's screens: back pops the screen on top, and on the first screen of a sheet or full-screen page closes it. `pushState` and `replaceState` change the entry of the screen on top without loading its page, and `back()` returns through those entries first. `forward()` does nothing, `go(0)` loads the page again, and `length` and `state` are the app's. Every way back fires `popstate` on `window`. The web is unchanged.
- Tern Native: an `AlertDialog` with an async `onconfirm` kept the system alert up while `onconfirm` ran, with Cancel greyed out, and the alert got stuck when `onconfirm` navigated. The alert now closes on the tap, as the system's alerts do, and `onconfirm` runs after it; it shows again if the promise rejects. On iOS a sheet that `onconfirm` opens right away waits for the alert to finish closing instead of not opening.
- Tern Native on iOS: in a sheet with navigation bar items and a search field, the bar and its buttons went away while the user searched, so "Add" could only be tapped after cancelling the search. In sheets and full-screen pages they now stay.
- Tern Native: an empty text field without a placeholder, such as a `ListRow` with `bind:text`, was only as tall as its padding (14 points) and hard to tap. It is now a line of its font tall. `ListRow`'s field also fills the row's height, so a tap anywhere beside the label lands in it, and a tap on a label focuses its text field, as in a browser.
- Tern Native: in a bottom `Dialog`, an open list of a `Combobox` or `MultiCombobox`, as after picking a person, kept the dialog's close button from working and took taps meant for what lay beside it. Taps outside the list now reach what they land on, so the close button closes the dialog and the list with it, and a tap outside the list closes it, as in a browser. The list is also as wide as its field, no longer wider by its padding and border. A tap outside an ordinary popover in a sheet on iOS closes it, as on the page.
- Tern Native: the `form` attribute was ignored, so a submit button outside its form, such as `<Button type="submit" form="x">` in a `Dialog`'s footer, did nothing. A submit or reset button with `form="id"` now submits or resets that form, `button.form` returns it, `form.elements` and `FormData` include the controls outside it that name it, and the return key in such a field submits it, as in a browser.
- Tern Native on iOS: a navigation bar button could take two taps when the page changed the bar while the tap was under way, such as when a field's editing ended. Buttons whose enabled state changes are now updated in place, so one tap runs them.
- Tern Native on iOS: a native module whose Swift bindings declare common names, such as UniFFI's `protocol Logger`, failed to build ("'any Logger' cannot be constructed"), because the bindings are built into one module with Tern's Swift. Tern's Swift now names Apple's types with their module (`os.Logger`, `Foundation.Data`, `Foundation.URL`, `UIKit.UIImage` and the like).
- Tern Native on iOS: Xcode 27.2's build service crashes during the explicit-module dependency scan. Every Xcode project that `tern native` generates (the app, the dev host and its tests) now turns explicit modules off (`SWIFT_ENABLE_EXPLICIT_MODULES` and `CLANG_ENABLE_EXPLICIT_MODULES` set to `NO`). These settings will be removed once Xcode fixes the scan.
- Tern Native: `img.src = url` set as a property did nothing, so an image whose `src` a script set, such as `img.src = URL.createObjectURL(blob)`, stayed empty. `src` and `alt` are now properties of elements, as in a browser: setting them sets the attribute and the host loads the image. A Blob's `data:` URL was already correct when set as an attribute (`<img src={url}>`): PNGs of every color type and length from a Blob, `res.blob()` and `FileReader.readAsDataURL` load on iOS and Android.
- Tern Native: an `<img>` without a CSS size took no size from its picture: one with no size at all was 0 × 0, and one styled `width: 100%; height: 100%` in a flex `<figure>` was 0 tall. The host now reports the picture's natural size with the `load` event, and Go lays the image out again with it, as a browser does: an image with no CSS size takes its `width` and `height` attributes or the picture's size, and one with only a width, or a percentage height of an auto-height parent, takes the picture's ratio. Before the picture loads, the `width` and `height` attributes give its size and ratio. `naturalWidth` and `naturalHeight` are set on the element, and an image from the cache fires `load` too.

## [1.56.1] - 2026-12-22

### Added

- Tern Native: the host-test step `bottom:Label` checks that the element read as Label ends at the bottom of the page's visible area (at most 32 points above it and 8 below it), as a composer at the end of a full-height column should.

### Changed

- On touch screens (`pointer: coarse`), controls are as tall as a finger needs: the small and default sizes take the large height (2.75rem, 44px) and 16px text, so iOS doesn't zoom into fields. Set `--tern-control-height-sm` and `--tern-control-height-md` to choose other sizes.
- On touch screens, `Composer`'s buttons are 44px with 24px icons and its field has 17px text (`--tern-composer-height`, `--tern-composer-font`); `ChatThread`'s bubbles use 17px text (`--tern-chat-font`) and its reaction chips are 32px tall, with the gap around them counting as theirs.

### Fixed

- Tern Native on iOS: a screen pushed from one with a search field in its navigation bar (`data-native-search`) got a viewport about the search field's height too short: a composer sat that much too high with an empty strip under it, and a short page ended above a band of the app's background.
- Tern Native: a file input styled `opacity: 0`, such as `Composer`'s paperclip, is read with its label ("Attach files"). On iOS VoiceOver skipped it, as it skips views at an alpha near 0: the input's view now stays at full alpha and draws nothing. On Android TalkBack read "Choose File" instead of its `aria-label`.
- Tern Native: a link or button that carries `data-native-bar="leading"` or `"trailing"` itself, as in the navigation docs' avatar example, is now the bar item. Before, only the links and buttons inside such an element were. An element with `role="button"` counts as a button too.
- Tern Native: a long press on a `ContextMenu` opens the platform's own menu (`UIContextMenuInteraction` on iOS, a popup menu on Android) and no longer fires the click of the link inside it. Before, on iOS the link opened as if tapped. A tap still follows the link. Natively `ContextMenu` no longer listens to pointer events, which also kept a swipe row around it (`SwipeRow`, `data-native-swipe`) from opening on a quick flick: a flick now reveals the actions, as in a table view, and a long swipe runs the first one.
- Tern Native on iOS: a screen pushed while the keyboard of a field on the screen before was up (the search field's) kept the keyboard's height as a band at its bottom until going back. The screen on top now measures the keyboard again once the push ends.
- Tern Native on iOS: a list that replaced the first screen of its stack (`goto` with `replaceState`, as after signing in) showed its `h1` only as a small title, with its search field under it. It now shows a large title with the search field under it, as in Messages.
- Tern Native: an avatar in the navigation bar (`data-native-avatar`) draws its initials in the page's colors for them, the background and color of its circle (`Avatar`'s `--tern-accent-soft` and `--tern-accent`), or `data-native-color` when set, instead of the system blue. The initials shrink to fit the circle instead of being cut off.
- Tern Native on Android: a quick flick on a swipe row (`SwipeRow`, `data-native-swipe`) opens or closes its actions by the flick's direction, as a slow drag past half their width does. Before, a short fast flick snapped back.
- Tern Native: `<input type="checkbox" role="switch">` is the platform's switch, as with the `switch` attribute. Before, it was a checkbox.
- Tern Native on iOS: a scroll container that fills a page (a pushed page whose root is `overflow-y: auto`, such as a page of `ListGroup`s) reaches the screen's bottom edge: its rows scroll under the home indicator and a tab bar, and its end stops above them, as a table view's does. Before, it stopped above the home indicator. The navigation bar's area keeps the color the page paints along its top edge while the container scrolls, instead of the page's background.
- Tern Native: the colors of the navigation bar's and the home indicator's areas also come from a box that reaches past its parent's edges with negative margins, such as a full-page scroll container inside a padded `<main>`.
- Tern Native: `border-radius: calc(… / 2)` took the `/` inside `calc()` for the one between horizontal and vertical radii, and drew square corners.

## [1.56.0] - 2026-12-22

### Added

- Tern Native: an `<input>` with `data-native-search` is the screen's search field in the navigation bar: a `UISearchController` on iOS, a search field under the toolbar on Android. It takes the input's placeholder, `aria-label` and value, and fires `input` as the user types and `search` on the Search key or when cleared, as `<input type="search">` does in a browser. On the web the input is an ordinary one. Host tests type into it with `search:Text` (`search:Text\n` also presses Search).
- Tern Native: a bar item with `data-native-avatar` is a round picture, such as the user's on the leading side of a chat list: the item's first image, or initials on a tinted circle.
- `ListGroup` and `ListRow` in `@ternkit/tern/ui`: grouped rows like a phone's settings, with a header and a footer. A row is a link, a button, a switch (`bind:checked`), an inline text field (`bind:text`) or text, with an optional icon tile, leading snippet, value, description, chevron, destructive style and disabled state. Each row is one control for screen readers. In Tern Native they look like iOS Settings (inset-grouped, the system's grouped colours, the platform's switch) on iOS and like a Material list on Android. New theme tokens `--tern-grouped-*`.
- `deviceInfo()` in `@ternkit/tern/device` returns the platform (`ios`, `android`, `mac` or `web`), the model as a readable name (`iPhone 15 Pro`, `Google Pixel 8`), the system's name and version, and in Tern Native the app's version and build. In a browser it reads what the user agent tells.
- Tern Native: a bar menu (`data-native-bar="menu"`) can have groups (`<hr>` or `role="group"`), submenus (a nested `role="menu"` or `data-native-bar="menu"` with a label), icons beside its items (`data-native-icon`) and checked items (`role="menuitemcheckbox"` or `"menuitemradio"` with `aria-checked`), as a `UIMenu` on iOS and the overflow menu on Android.
- Tern Native: on a page no taller than the screen, the home indicator's area takes the color the page paints across its bottom edge, such as a chat's composer at the end of a full-height column, and not only behind an element with `position: fixed`. The navigation bar's area takes the color across the page's top edge, such as a grouped list's background. `data-native-fill="none"` on `<html>` or `<body>` turns this off.
- The UI gallery has a Chats page (a search field, an avatar and a compose button in the navigation bar) and a Settings page built from `ListGroup` and `ListRow`.

### Changed

- Tern Native: a file input's choice of Photo Library, Take Photo and Choose File is a menu at the input with icons (a `UIMenu` on iOS 17.4 and later, a popup menu on Android), as Messages shows from its paperclip, instead of an action sheet or a sheet from the bottom.
- Tern Native: a tap on a `ChatThread` message shows its time under it, as it does in a browser on a phone. Screen readers still hear every message's author and time.

### Fixed

- Tern Native on Android: a tap in a scrolling list that no element in it takes now reaches the element under the finger and bubbles up to a box around the list that listens to `click`, as in a browser. Before, the scroll view kept it.
- Tern Native on iOS: after a `goto` from a page with a large title or a hidden bar to one with a small title (`data-native-navbar="inline"`), the bar kept the large title's height and the page started about 90 points too low until the app restarted.
- Tern Native: a view added to a parent that is gone, such as a row of a list in a sheet that just closed, no longer lands in the page at the bottom of the screen. After closing `Composer`'s emoji sheet a row of emoji could stay under the composer.
- `Alert` styles a plain `<button>` or link in its `action` snippet as a small secondary button. The gallery's chat room used a raw `<button>` there, which Tern Native drew with the default button look (a grey box with a border); it now uses `Button`.
- Times on a 24-hour clock, in `ChatThread`, `TimePicker` and the other components that use `formatTime`, write the hour with two digits ("03:48") instead of "3:48", in the browser and in Tern Native alike.
- `RelativeTime`'s dotted underline, which says a hover shows the full date, shows only where a pointer can hover. On touch screens and in Tern Native on a phone it read as a link.

## [1.55.0] - 2026-12-22

### Added

- Tern Native on the Mac (experimental): `tern native dev -mac` runs the app on this Mac with reloads, and `tern native test -mac` runs its host test scripts there, with `hover:`, `key:`, `menu:` and `shot:` steps. See [Mac apps](docs/native/macos.md).
- Tern Native on the Mac: the element under the mouse matches `:hover`, `(hover: hover)` and `(pointer: fine)` match, and elements get `pointerenter`, `pointerleave`, `pointerover`, `pointerout`, `pointermove` and their `mouse` twins.
- Tern Native on the Mac: `cursor` sets the mouse pointer (links show the pointing hand), `title` shows as a tooltip, and a right click sends `contextmenu` and opens the element's context menu.
- Tern Native on the Mac: key events reach `window`'s listeners, so `hotkey()` works, and Tab and Shift-Tab move between fields. Buttons inside an element with `data-native-menu="Title"` become menu bar items, with `data-native-shortcut` as their key equivalents.
- Tern Native on the Mac: `mobile.mac` in `tern.json` sets the first window size, the smallest size, the app's category and the files a sandboxed build may open.
- `tern native build -mac -sign development` and `-sign developer-id` make signed Mac builds with the App Sandbox; Developer ID builds have the hardened runtime, and `-notary-profile NAME` notarizes them with a `notarytool` keychain profile and staples the ticket. The Mac app gets the Mac's icon sizes.
- `tern native doctor -mac` checks the Mac app's icon, category, sandbox and signing certificates.
- Tern Native: the build lists the app's languages, from `src/locales` or the new `mobile.locales`: iOS gets `CFBundleLocalizations`, `CFBundleDevelopmentRegion` and an `.lproj` folder per language, Android a `locales_config`. The system's own views in the app (the text menu, the camera, alerts) now speak the phone's language instead of English, and the phone's settings offer a language for the app.
- Tern Native: `setLocale('de')` from `@ternkit/tern` sets the app's own language, also without `src/locales`, and keeps it across restarts; `setLocale('')` goes back to the phone's. `navigator.languages`, `Intl`'s default locale, Tern's own texts, `src/locales` and the server's locale (through `Accept-Language`) follow at once; the system's views follow on Android 13 and later at once, on iOS from the next launch.
- Tern Native: requests to the app's server and `fetch` send `Accept-Language` with the app's and the phone's languages, as a browser does.
- Tern Native: `data-native-navbar="inline"` and `mobile.navbar: "inline"` give a screen a navigation bar with a small title, also on a stack's first screen, for a page whose header is its own. The navigation docs show how to drop the bar for a page that draws its whole header.
- Tern Native: `openFile(blob or url, { name, type })` in `@ternkit/tern/device` shows a file in the system's preview: Quick Look on iOS (the share sheet for other types), the app for its type on Android (else the share sheet). In a browser it downloads the file. A link with `download` to the app's server or an object URL now opens the file the same way instead of in the system browser.
- Tern Native: a menu item in the navigation bar can be destructive (`data-native-role="destructive"`, red), and Android draws icons for the SF Symbols `phone`, `video` and `info.circle`, so a chat's call, video and "…" buttons can go into the bar on both platforms.
- Tern Native: the screen's area below the viewport (the home indicator's on iOS, the navigation bar's on Android) takes the color of an element fixed at the viewport's bottom, such as a composer, so it reaches down to the screen's edge as a native toolbar does.
- Tern Native host tests: `focus:N` focuses a text field or text area, which shows the keyboard; `fill:N=text` now types into text areas too.
- The UI gallery has a Chat room page: a room on the whole screen with Tern UI's `Composer` at the bottom, its call, video and menu buttons in the navigation bar. The room has a long link that wraps in its bubble, and the HTML controls page opens a file and has a download link.
- `ChatThread` takes `times`: which messages show their time under them. The default, `'pause'`, shows a time under the last message before the conversation pauses for more than `gap` minutes, so a quick back-and-forth shows one time instead of one per message; `'group'` keeps the old behaviour (one per author's group) and `'every'` shows each message's time. A message's time also shows beside its bubble while a pointer hovers it, and under it after a tap on a touch screen in a browser. Screen readers still hear every message's author and time.
- `ChatThread` takes `flush`: edge to edge, without its outer border and rounded corners. The default, `'phone'`, does this on screens narrower than 40rem, as a phone's chat app; `true` always, `false` never. The gallery's Chat page and the new Chat edge cases page (long words and URLs, code, a file, many reactions) show it.
- `EmojiPicker` leaves out emoji the system can't draw in Tern Native too, where there is no canvas: it measures one emoji per Emoji version with the system's fonts, once. Before, newer emoji showed as "?" boxes on iPhones.

### Changed

- Tern Native: a file input's menu on Android is a sheet from the bottom with Photo Library, Take Photo, Choose File and Cancel in the app's language, instead of the system's chooser.
- `Composer` is one line tall until the text needs more, as tall as its send button, and grows to about six lines (`maxHeight` is now `9rem`, was `10rem`) before it scrolls; the send button stays on the last line. The placeholder stays on one line and ends with "…" where it doesn't fit. It is drawn over the field and given to screen readers as `aria-placeholder`, so the textarea has no `placeholder` attribute any more. In Tern Native the field was three lines tall when its placeholder wrapped, and long text spilled out of it.
- On touch screens, `ChatThread` no longer draws the add-reaction button next to a message's reactions: the long-press menu adds reactions. It stays for screen readers, and for a mouse or trackpad.
- `EmojiPicker` leaves out its footer's preview of the hovered emoji on touch and narrow screens; the skin tones stay.

### Fixed

- Tern Native on the Mac: an app without the sandbox keeps its data, crash reports and caches in folders named by its bundle identifier. Every Mac build shared `~/Library/Application Support/tern` before.
- Tern Native on the Mac: a page with pull to refresh no longer stops the app on macOS 26, where UIKit throws for a refresh control in the Mac idiom. ⌘R refreshes instead.
- Tern Native on the Mac: a run of text, such as the words after a button in a paragraph, reads to VoiceOver; it read as nothing.
- Tern Native on iOS: a pushed screen's viewport was a large title's height (52 points) too short, which left an empty strip under elements fixed at the bottom of the screen and the same gap between a composer at the bottom and the keyboard. A stack's only screen without a bar no longer loses that height either.
- Tern Native: `overflow-wrap: anywhere` and `word-break: break-all` or `break-word` make a long word as narrow as a letter for sizing, as in a browser. A chat bubble with a long link no longer widened its row past the screen, which cut it off (on the left for one's own messages) and let the list scroll sideways.
- Tern Native: a word broken between letters to fit its line keeps accented letters, flags and emoji with skin tones or joiners whole.
- `Alert` in `@ternkit/tern/ui` breaks a long URL or word in its text (`overflow-wrap: anywhere`) instead of letting it run out of the box.
- Tern Native on iOS 26 and later: a file input's menu showed as a box in the middle of the screen; it now opens from the input's button.
- Tern Native on iOS: a file input's menu opens from the input or the label or button around it, also when the input is invisible over a button (as in `Composer`), where it showed in the middle of the screen.
- Tern Native: `border-radius` with `calc()`, such as `calc(var(--tern-radius) + 2px)`, rounded nothing; it now works in the shorthand and the corner longhands, as `border-spacing` with `calc()` does.
- Tern Native: a `<textarea>` draws its lines at its CSS `line-height`, centered in the line as in a browser, so a one-line composer's text and placeholder sit in the middle of the field instead of above it.
- Tern Native on iOS: a `<textarea>`'s placeholder stays while the empty field has focus, as a text field's does.
- Tern Native on iOS: a button, field or link inside a box that listens to click couldn't be tapped: the box took the tap. Now the tap goes to the element under the finger and bubbles up to the box once, as in a browser, on iOS and Android (where the box's own click went to the box, not to the element tapped).
- Tern Native: VoiceOver and TalkBack read a box that listens to click as one button only when it holds no buttons, links or fields of its own; otherwise they read those each.
- Tern Native: a dialog's sheet or alert stayed on screen when the router left its page; it now closes with the page, as when the dialog is taken out of the document. On iOS a sheet closed while it was still sliding in stayed open; it now closes once it is in.
- Tern Native: `pointer-events` is inherited, as in a browser, and a child with `pointer-events: auto` inside a `pointer-events: none` box takes taps again.
- Tern Native: a `<textarea>` with `overflow: auto` showed no text; it stays a text field that scrolls its own text.
- `ChatThread` no longer grows wider than its box: a long word or URL made the list's rows as wide as the text, so the thread scrolled sideways. Messages, quotes, files and reaction rows now wrap or shrink within the message's column, and code in a message scrolls inside its bubble.
- `ChatThread`'s loading indicators are drawn above the messages; a bubble could cover them.
- `ChatThread`'s "Latest messages" button sits in a strip across the foot of the thread. Floating over the messages, it covered a sender's name. In Tern Native a tap on it, or on a reaction, did nothing: the thread's click listener for showing a message's time took the taps of the buttons inside it, so a tap shows the time only in a browser now.
- In Tern Native, the X of a dialog or sheet, such as the emoji picker's, closes it. The dialog's listener for clicks on its backdrop took the taps of every button in it; the native sheet handles a tap beside it itself, so the dialog listens only in a browser.
- In Tern Native, closing the emoji picker of a `Composer` or `ChatThread` no longer leaves its emoji buttons on screen and in the accessibility tree. The picker was removed together with its open dialog, so the dialog was never closed; it now stays until it has closed.
- `ChatThread`'s reaction chips leave room for the emoji's glyph above the text, so it isn't cut off at the top where text is drawn in a box of the line's height.

## [1.54.1] - 2026-12-21

### Added

- `AvatarGroup` in `@ternkit/tern/ui` draws a group chat's picture: two to four people overlapping in one circle, with "+N" for the rest, initials where a picture is missing, and one label for screen readers. The gallery's Profile cards page shows it.

### Fixed

- `ChatThread`'s action bar shows when the pointer is over a message's bubble (or the bar itself), not anywhere in the message's full-width row. Keyboard focus and the long press on touch screens are unchanged.

## [1.54.0] - 2026-12-21

### Added

- Tern Native (experimental): `tern native build -mac` builds the app as a Mac app with Mac Catalyst, into `dist/macos`, signed to run on this Mac. Itself experimental: the layout follows the window's size, clicks, scrolling, text input and dark mode work; hover, push, universal links, secure storage and a store build don't yet. See [Mac apps](docs/native/macos.md).
- Tern Native's iOS host lays a page out again when its window changes size without changing its safe area, as a Mac window (and an iPad's in Split View) does, and goes back a screen on ⌘[ with a hardware keyboard.
- `MultiCombobox` picks several values, such as people for a new chat: chips inside the field with "Remove …" buttons, async search with `onsearch` and `debounce` or local filtering, `avatar` or a `leading` snippet before each option, `max`, `name` for forms, and `selected` or `labelOf` for the labels of an initial value. Backspace in the empty field focuses the last chip and a second Backspace removes it; Left and Right move among chips. `inline` shows the list in the flow under the field, filling a `Sheet` on a phone.
- `hotkey(combo, handler, options)` for page-wide shortcuts such as `mod+k`, `mod+alt+n` or `c`. `mod` is ⌘ on Apple devices and Ctrl elsewhere; single keys don't fire while typing in a field; composition and held-down repeats are ignored. `parseHotkey`, `matchesHotkey` and `isEditable` are exported too. `Command`'s `hotkey` uses it.
- `Option` takes `avatar`, shown by `MultiCombobox`.
- Tern Native: scripts have native variants, as components do: `crypto.native.ts` (or `.native.js`) replaces `crypto.ts` in the native build wherever the app imports it, by a relative path or through `$lib`, and `store.native.svelte.ts` replaces `store.svelte.ts`. Only the app's own files have them, not those under `node_modules`.
- Tern Native: forms check `required`, `minlength`, `maxlength`, `pattern`, `type="email"`, `type="url"`, and `min` and `max` of numbers before they submit, as in a browser. A form with an invalid field doesn't submit: its fields get `invalid` events, the first gets the keyboard, and the invalid ones match `:user-invalid` and read as invalid to VoiceOver and TalkBack until they're fixed. Before, an empty `required` field didn't stop a submit button. `novalidate` and `formnovalidate` skip the checks.
- Tern Native: a file input without `accept`, or one that accepts images or videos, opens a menu as mobile browsers do: on iOS Photo Library, Take Photo (where there is a camera) and Choose File, on Android a chooser of the photo picker, the camera app and the files. Before, iOS opened the Files app for such a field without `accept`, and both opened only the photo picker for `accept="image/*"`. An `accept` of other types still opens the document picker, and `capture` the camera. The input's Choose File and "{count} files" and the iOS menu's texts are `tern.native.file.*` messages, in the app's locale or, without `src/locales`, the phone's language.
- Tern Native: the native build resolves the export condition `tern-native`, for a package's or the app's `"exports"` and `"imports"`. It's documented and stable, unlike `svelte-custom-renderer`, which is Svelte's.
- `QRCode` in Tern UI draws a QR code for `value`, such as an invite link, as one SVG path with a quiet zone: in the page, with no server round trip, and as native shapes in Tern Native. It takes `label` (its accessible name), `size`, `level` (`L`, `M`, `Q`, `H`; default `M`), `color` and `background` (black on white, also in dark mode, which scanners need), `quietZone` and a `logo` snippet, which raises the level to `H`. The encoder, `encodeQR`, does byte mode, every level and versions 1 to 40, and picks the mask with the lowest penalty; its matrices are checked module by module against rsc.io/qr's.
- `QRScanner` in Tern UI reads a QR code: in Tern Native on iOS with `scanQR()`, in a browser with the camera and `BarcodeDetector` (and "Choose a picture"), and everywhere with a field to paste the link. It says when the camera is refused, missing or busy, and stops the camera when it is done.
- `scanQR()` in `@ternkit/tern/device` opens a full-screen camera scanner on iOS (AVFoundation) and resolves to the code's text, or `null` when closed; `NotFoundError` without a camera, `NotAllowedError` when the camera is refused. `scanQRAvailability()` says beforehand whether it can. Android and browsers answer `NotSupportedError`, and `QRScanner` offers its paste field there. Every app has the module (`mobile/modules/qrscanner`).
- Docs: "Invite links and QR codes" in Tern Native's navigation guide: a server makes the link, a page shows it as a `QRCode`, another device scans or opens it, and the app gets it with its path and query through universal links, App Links or `onOpenURL`. Tests check that links such as `https://chat.example.com/?server=matrix.example.org` and `/join/<token>` keep their query on the way to the page.
- `PersonCard`, a profile card: the avatar with a presence dot (available, busy, do-not-disturb, away, offline), name, "Title · Department", company, a status line such as "In a meeting until 14:00", an `actions` snippet for buttons, contact rows (email as a `mailto:` link, phone and mobile as `tel:` links, the office) and the manager as a row that calls `onperson(manager)`. Missing fields leave their rows out; `loading` shows placeholders. It takes a `PersonCardData`; `presences` lists the presences. Its texts are in English and German (`tern.ui.person.*`).
- `HoverCard` takes `interactive`, for cards with links and buttons: the card stays open while the pointer moves from the trigger to it, Tab from the trigger moves into it, Escape closes it and gives focus back to the trigger, and the trigger is marked `aria-haspopup="dialog"` and `aria-expanded`. A click on a button trigger opens it at once. It also takes `open` (bindable), `label` and `sheet`.
- `ChatThread` takes `authorCard`, a snippet of a message's author and the message, such as a `PersonCard`: others' avatars and names open it as an interactive hover card, and the name becomes a button for the keyboard. A tap opens it on touch screens; a long press still opens the message's context menu. Without it the thread is unchanged.
- The UI gallery has a People picker page and a Profile cards page.

### Changed

- The default camera usage description is "The app uses the camera when you ask it to take a photo or scan a code."
- `HoverCard` opens on a tap on touch screens and in Tern Native, where it didn't open at all: as a popover next to the trigger, and as a bottom sheet on narrow screens. The tap doesn't follow a link trigger. A card that doesn't fit above or below its trigger goes on the side with more room and scrolls, rather than covering the trigger. The trigger's props now include `onclick` and `onpointerdown`: spread them after the trigger's own handlers.

### Fixed

- Tern Native: `flex-direction: row-reverse` and `column-reverse` are laid out reversed. They were laid out as `row` and `column`, so `ChatThread` showed your own messages on the left.
- Tern Native: in a flex column of a definite height, `flex-basis` wins over `height`, as in a browser: a `flex: 1` item with its own `height` (such as a `ChatThread`) takes the room that's left instead of keeping its height. Items with `flex-shrink` shrink down to their minimum size (their content, or `min-height`); before, only scroll containers shrank.
- Tern Native: a percentage height resolves against a flex item's flexed size, and against a stretched item's height in a row of a definite height (CSS Flexbox 9.8): `height: 100%` in a `flex: 1` child of a `height: 100dvh` column fills it. It counted as `auto`. The item's own flex items flex in its flexed size too.
- Tern Native: `autocapitalize` (on a field or its form), `autocorrect` and `spellcheck` reach the platform's text fields and text areas: `autocapitalize="off"` on iOS no longer leaves Shift on.
- `ChatThread`'s "Latest messages" button has a smaller shadow, which the thread's frame no longer cuts off at the bottom.

## [1.53.1] - 2026-12-21

### Added

- `SortableList` takes `gap`, the space between rows (`0.25rem` by default; rows touched before), and `handle={false}` to hide the drag handles: the whole row then drags with the mouse and after a hold on touch, and a row's handle shows only while the keyboard focuses it. Rows have rounded corners.

### Fixed

- Tern Native: `flex-direction: row-reverse` and `column-reverse` are laid out reversed. They were laid out as `row` and `column`, so `ChatThread` showed your own messages on the left.
- Tern Native: in a flex column of a definite height, `flex-basis` wins over `height`, as in a browser: a `flex: 1` item with its own `height` (such as a `ChatThread`) takes the room that's left instead of keeping its height. Items with `flex-shrink` shrink down to their minimum size (their content, or `min-height`); before, only scroll containers shrank.
- Tern Native: a percentage height resolves against a flex item's flexed size, and against a stretched item's height in a row of a definite height (CSS Flexbox 9.8): `height: 100%` in a `flex: 1` child of a `height: 100dvh` column fills it. It counted as `auto`. The item's own flex items flex in its flexed size too.
- Tern Native: `autocapitalize` (on a field or its form), `autocorrect` and `spellcheck` reach the platform's text fields and text areas: `autocapitalize="off"` on iOS no longer leaves Shift on.
- `SortableList`: a row dragged to the end of the list lands last, and one dragged to the start lands first. With rows of the same height it landed one place too high, as the dragged row's middle never passed the last row's.
- `ChatThread`'s action bar sits on the top edge of the message's bubble, at the bubble's outer side: the end for your own messages, the start for others'. It was at the far other side of the row, so on a wide window it showed far from your own messages. The context menu from Shift+F10 or the menu key, and the picker from it, open at the same side of the bubble.

## [1.53.0] - 2026-12-21

### Added

- `ChatThread` takes `canDelete(message)`, so a moderator can delete others' messages too: on another's message the menus show "Remove…", which asks "Remove Ada's message?" with an optional reason, passed to `ondelete(message, reason)`. Your own messages still delete at once.
- `ChatThread` takes `onpin(message)` and `canPin(message)` for Pin and Unpin in the menus, and a message's `pinned` says which.

### Fixed

- A dialog's buttons wrap onto another line when they don't fit on one, such as an `AlertDialog` with a long `confirmLabel`, instead of sticking out past the dialog's edge.

## [1.52.0] - 2026-12-21

### Changed

- `ChatThread`: each message has an action bar instead of the "…" button and its menu with a long list of emoji. The bar is a `toolbar` ("Actions for Ada Lovelace’s message") at the message's top edge, on the side away from its author, shown on hover and when focus is in the message. It has a button per quick reaction ("React with 👍", pressed when it's yours), a button for the emoji picker with `emoji`, Reply, and More, a `Menu` with `icon` holding "Add reaction…" (with `emoji`), Edit, Copy text, Delete and the app's items, but no list of emoji. The bar is one tab stop, and the arrow keys, Home and End move along it. `actions` replaces the bar.
- `ChatThread`'s `quickReactions` are 👍 ❤️ 😂 🎉 😮 🙏 when it has an emoji picker, as `quickReactions` from the picker's module; without one they stay 👍 ❤️ 😂 🎉 😮 😢.
- `ChatThread`'s `menu` callback gets a third argument, `'more'` or `'context'`, for which menu it changes. More leaves out Reply and the reactions, which the bar shows.

### Added

- `ChatThread` messages have a context menu: right-click, Shift+F10 or the menu key, and a long press on touch screens. It starts with a row of the quick reactions and the picker button, then Reply, Edit, Copy text and Delete. "Add reaction…" opens the picker where the menu was, and as a bottom sheet after a long press. Touch screens show no action bar; it stays for screen readers.
- `ChatThread` takes `onreply`, called when the reader chooses Reply; Reply shows when it or `onsend` is set.
- `MenuItem` takes `row`, items side by side on one line with ArrowLeft and ArrowRight moving along it, `icon`, a snippet before the label (alone in a row), and `ariaLabel`.

## [1.51.0] - 2026-12-21

### Added

- `EmojiPicker`: system emoji, drawn as text, with names and search in English and German by the page's locale. English words, shortcodes (`:+1:`) and emoticons (`:D`) match on German pages too. It has category tabs, a "Recently used" tab, optional skin tones (`skinTones`), and full keyboard control: arrow keys in the grid, Enter picks, Escape clears the search and then closes. It works embedded, as a popover from a `trigger` or next to an `anchor`, and as a bottom sheet on phones. Recents and the skin tone are kept in localStorage, or by the app with `bind:recent` and `bind:skinTone`. Emoji the system's font can't draw are left out. The data comes from [emojibase-data](https://github.com/milesj/emojibase) 18.0.0 (MIT), trimmed to English and German, and loads only when a picker first opens, in chunks of their own: 57 kB gzipped for English, 36 kB more on German pages. The picker's own code is 7 kB gzipped, in apps that use it.
- `quickReactions` (👍 ❤️ 😂 🎉 😮 🙏), `searchEmoji`, `loadEmojiData`, `withSkinTone` and `pushRecent` for apps that build their own emoji UI.
- `Composer` and `ChatThread` take `emoji={EmojiPicker}` (or `{ picker: EmojiPicker, skinTones: true }` with the picker's props). The composer gets an emoji button that inserts at the caret; the thread adds reactions with the picker, from the add button and from "More reactions…" in a message's menu, and shows that button in its composer. The picker is passed in rather than imported by them, so apps that don't use it don't load it.
- `Popover` takes `anchor` instead of a `trigger`, to open next to any element or a point, such as where a context menu was. `Sheet` takes `draggable` and `initialFocus`, as `Dialog` does.
- `SortableList`, a list whose rows are reordered by dragging, by the keyboard and on touch screens. A mouse drags a row once it moves a few pixels, so links and buttons in the row keep working and the drop doesn't click them. Each row's handle picks the row up with Space or Enter, moves it with the arrow keys, Home and End, drops it with Space or Enter and puts it back with Escape, and each step is announced. On a touch screen a row is held and then moved (the handle drags at once), so a swipe still scrolls. Dragging near the edge of the scrolling container or the window scrolls it. The list is controlled: it calls `onreorder({ key, from, to })` and the app moves the row, with `reorder`.
- `orderBetween(prev, next)`, `moveOrder(orders, from, to)` and `evenOrders(count)` compute orders from 0 to 1 such as Matrix's `m.tag` order, so a moved room gets an order between its neighbours'. When none is left between them they throw a `RangeError`, and `evenOrders` renumbers the list.
- A `ContextMenu` and a `SortableList` share a long press: holding a row without moving opens the row's menu, and moving after the hold drags the row and closes the menu.

## [1.50.0] - 2026-12-21

### Added

- `Menu` takes `icon` for a square button with an icon alone, such as `…`: no chevron, as wide as it is tall, and as tall as buttons of the same size. Give it a `label` for screen readers.

### Fixed

- What an `AlertDialog` holds, such as a field and an alert, stacks with the gap between the parts of the panel instead of touching.

## [1.49.4] - 2026-12-20

### Fixed

- A `VirtualList` (and so a `ChatThread`) whose `onreachstart` or `onreachend` resolved at once without adding rows froze the page. The list called the loader again as soon as its promise settled, in a loop of microtasks that left the browser no time to render, run timers or answer a network response. A chat app showed it on a room with a short first page right after sign-in, while its loader still had nothing to add. The list now calls a loader again only once the rows at that end have changed or the reader has left that end and come back.

## [1.49.3] - 2026-12-20

### Fixed

- A `goto()` to the URL the router is already navigating to joins that navigation instead of starting another. One click handled twice, by a capturing listener and the link's own handler, used to load the page's data twice and race two navigations to the same place. It now loads once and adds one history entry. Reloads (`invalidate`, `invalidateAll`) and back and forward still start their own.
- In an app whose default locale isn't English, Tern's own texts in the browser (Tern UI's labels, such as the toaster's region and "just now") were in the default locale's language on English pages, while the app's texts and the server-rendered page were English. With `de` as the default and the locale cookie set to `en`, a page mixed German and English. The browser now takes Tern's English for an English locale before the default locale's texts, as the server always did.

## [1.49.2] - 2026-12-19

### Fixed

- On a client navigation, loads, actions and hooks see the page's URL: `ctx.URL()` and `ctx.Request.URL` no longer end in `/__data.json`, so a redirect built from the URL lands on the page instead of its raw data.

## [1.49.1] - 2026-12-19

### Fixed

- Tern UI: a reply quoting your own message is read out as "In reply to your message" (German: "Antwort auf deine Nachricht"), from the new key `tern.ui.chat.inReplyToMine`, instead of "In reply to You".

## [1.49.0] - 2026-12-19

### Added

- Tern UI: `ChatThread` takes `bind:draft` for the composer's text and `oninput(text)`, which `Composer` takes too. It is called when the user changes the text (typing, a picked suggestion), not when the app sets it, so a chat can send its own "is typing".
- Tern's own texts in German: every `tern.` text (Tern UI's labels, the validation messages, the accounts emails and errors, the admin) is built in in German as well as English. An app with a `de` or `de-*` locale gets them without copying them; its own entries for any key still win. The server reads them from `internal/i18n/builtin.de.json`, and the browser loads them with the app's messages for a German locale only, so other pages don't download them. `tern gen` no longer warns about `tern.` keys that a German locale leaves out. A test checks that the German has every English key, with the same placeholders and plural and select options; further languages are a `builtin.<locale>.json` each.

### Changed

- `{fieldLower}` and `{otherLower}` in validation messages, and the admin's resource names in its texts, keep their capitals in German, which capitalizes nouns. Other languages get them lowercased as before.

## [1.48.1] - 2026-12-19

### Fixed

- Tern UI: a `Menu`, `Popover` or other floating content placed in a `Header`'s brand or navigation no longer takes on the bar's link styles and the brand's bold text. Its link items were laid out side by side and its text was bold. Links of the bar itself look as before.

## [1.48.0] - 2026-12-19

### Added

- Tern UI: `VirtualList` takes rows of their own heights. Without `rowHeight` it measures rows as they render (`ResizeObserver`, also in Tern Native) and keeps their offsets in a Fenwick tree (`estimatedRowHeight` until measured). `key` gives rows an identity, so rows added above keep the row in view where it was; `onreachstart` and `onreachend` (with `threshold`) load more near either end; `scrollToIndex` takes `'end'` and corrects as rows on the way are measured, `scrollToKey` and `scrollToStart` are new, `atStart` binds; `follow` also keeps to the end as the last row grows. A fixed `rowHeight` works as before.
- Tern UI: `Composer`, a message field on its own: it grows with its text, Enter sends (or `enter="newline"`), suggestions after trigger characters such as `@`, `#` and `:` (`triggers`, with the keyboard and `aria-activedescendant`), attachments from a button, a drop or a paste (`onattach`, `files`), and a reply or edit banner (`replying`, `editing`) that Escape cancels. `findTrigger` and `applyTrigger` are exported.
- Tern UI: `ChatThread` runs on the new `VirtualList` and loads older messages as the reader scrolls up, keeping their place (`onloadolder`, `hasOlder`), jumps to a message with `scrollToMessage(id)`, loading the ones around it with `onjump` when it isn't loaded (`hasNewer`, `onloadnewer`, `onlatest`), and shows replies (`replyTo`, a quote that jumps to the original), reactions (`reactions`, `onreact`, `quickReactions`, `addReaction`), read markers (`reads`), edited and deleted messages, who is typing (`typing` takes names) and a menu of actions per message (Reply, React, Edit, Delete from `onsend`, `onreact`, `onedit`, `ondelete`; `actions` and `menu` to change it). Its composer is `Composer`, with `triggers`, `onattach`, `accept` and `enter`; `onsend` gets the message replied to and the files as a second argument. The `ChatMessage` fields and props it had work as before.
- The UI gallery has a Chat page (`examples/ui`, `/chat`): a long thread, the composer on its own and a list of rows of their own heights, with end-to-end, screenshot and host tests.
- Tern Native: native modules can use prebuilt libraries: `.xcframework`s on iOS (static or dynamic; dynamic ones are embedded and signed), with the Swift bindings a generator ships beside them, and `.aar`s and `.jar`s on Android, whose classes, JNI libraries per ABI, resources, assets and manifest entries go into the app. A module lists them in `module.IOS.Frameworks` and `module.Android.Libraries`, an app in `mobile.ios.frameworks` and `mobile.android.libraries`, by path or by an `https` URL with its SHA-256, which the build downloads once into Tern's cache and checks. The build stops with a clear error for a missing slice (device or Simulator, architecture), a library Swift can't import, or an `.aar` without the build's ABIs. See [Prebuilt libraries](docs/native/modules.md#prebuilt-libraries).
- Tern Native: `<iframe>` is a native web view (`WKWebView`, Android's `WebView`), laid out like any box (300 by 150 by default): `src`, `srcdoc`, `title`, `allow` (camera, microphone, autoplay, fullscreen), `sandbox`, `loading="lazy"` and `referrerpolicy`; `contentWindow.postMessage` and the page's `window.parent.postMessage` as message events with target origins checked as in a browser; `load`; new windows in the system browser; inspectable outside store builds. See [Web views](docs/native/web-views.md).
- Tern Native: the opt-in `microphone` permission (`mobile.permissions.microphone`), and Android's `CAMERA` when `mobile.permissions` names `camera`, for a web view page's `getUserMedia`.
- `examples/native-modules`: a module that calls C in an `.xcframework` and an `.aar` (built by its `build.sh`), and a web view whose page echoes messages, with host tests that CI runs.

### Changed

- Tern UI: `ChatThread`'s list is a labelled region of the messages in view, and new messages from others are read out by a polite log of their own, so scrolling through a long thread doesn't announce it. When the reader has scrolled up, a "Latest messages" button goes back to the newest message.

### Fixed

- Tern Native and PDFs: a logical property whose name ends in its axis, such as `scroll-padding-block`, `scroll-margin-inline` or `overscroll-behavior-block`, made the layout panic (slice bounds out of range), which stopped the app. It is now kept as it is.

## [1.47.0] - 2026-12-19

### Fixed

- Tern Native: a `fetch` response whose body isn't UTF-8 text (`application/octet-stream`, an encrypted file, an image) lost its bytes: it went through a UTF-8 decoding, so `arrayBuffer()` returned something else and a checksum of a download never matched. The host now sends such a body as bytes; `arrayBuffer()`, the new `bytes()` and `blob()` return them as they came, and `text()` decodes UTF-8. A body is read once, as in browsers (`clone()` to read it twice).
- Tern Native: under a transparent bar (`data-native-navbar="transparent"`), and under the status bar of a screen without one, a page that scrolled ran under the time and the back button with no background, so they sat on its text. They now have none while the page is at its top, as before, and the bar's background once content scrolls under them, as UIKit's scroll edge appearance does: on iOS 26 and later the system's top edge effect, before it the bar's material, and on Android the bar's color.

## [1.46.0] - 2026-12-18

### Added

- Tern Native: `overscroll-behavior: none` (or `overscroll-behavior-y`) on `<html>` or `<body>` stops the page's bounce (iOS) and stretch (Android) at its ends, and on a scroll view's element that view's; `overflow: hidden` (or `overflow-y`) on `<html>` or `<body>` keeps the page from scrolling, as in a browser. See [Scrolling](docs/native/styling.md#scrolling).
- Tern Native: `dvh`, `svh` and `lvh` (and their `w`, `min` and `max` forms) are documented: the same as `vh`. The generated binding package has `SetStatusBar`, which the hosts call with the status bar's height.
- `examples/native-offline`: a document page without the tab bar, with a transparent bar or none, a `min-height: 100vh` column and a cover whose height is a `calc()` with `env()`; the Vault tab's header runs under the status bar.

### Changed

- Tern Native: a screen whose navigation bar is hidden (`data-native-navbar="hidden"`, `mobile.navbar: "hidden"`) runs up to the top of the display, under the status bar, as a transparent one does but without the back button and bar items, as React Native and Apple's own apps without a bar do; `env(safe-area-inset-top)` is the status bar's height there (with the Dynamic Island's area). It used to start below the status bar, which stayed a strip of its own, even under an absolutely placed background. The edge swipe back (iOS) and the Back gesture (Android) work as before, and the status bar's icons follow the appearance. A page that relied on starting below it adds `padding-top: env(safe-area-inset-top)`.
- Tern Native: a screen only scrolls and bounces when its content is taller than it is, on iOS and Android, as native screens do; every page could be dragged and bounced, which looked like a web page. Pages with pull to refresh still bounce.

### Fixed

- Tern Native and PDFs: `calc()` with more than two terms was dropped in every length property but `top`, `right`, `bottom` and `left`, so `height: calc(100vh - env(safe-area-inset-top, 0px) - 80px)` did nothing while `padding: calc(env(safe-area-inset-top) + 12px)` worked. `calc()` now takes any number of terms, `*` and `/` by numbers, parentheses, nested `calc()`, `min()`, `max()` and `clamp()`, and percentages mixed with lengths (`width: calc(100% - 2rem)`), with `env()` and `var()` anywhere in it.
- Tern Native and PDFs: a flex column with a `min-height` and no `height` stayed as tall as its content, with its items at the top: `justify-content: center` didn't center, and a `flex: 1` item in a `min-height: 100vh` column didn't grow. The column is now at least its `min-height` and gives the room its items leave to `flex-grow` and `justify-content`, as browsers do; so does a column that is a growing or stretched flex item. PDFs change only where a document has such a column or such a `calc()`.
- Tern Native: `vh` (and `vw`, `vmin`, `vmax`) is the page's own visible area: from below the bar, or from the top of the display under a transparent or hidden bar, to the tab bar or the home indicator. On iOS it was the whole display on every screen, as the host measured the bar's height before the bar was laid out, so a `height: 100vh` page overflowed and scrolled by the bars' height; on transparent and hidden screens it left out the status bar and the bar the page runs under.
- Tern Native: a pushed screen with `data-native-tabs="hidden"` hides the tab bar as UIKit's `hidesBottomBarWhenPushed` does: on iOS the bar leaves and comes back with the screen it was under, following the edge swipe, and a cancelled swipe leaves it hidden; on Android it slides with the covered screen, and the new screen has the bar's room from its first frame. The bar vanished at once on push and came back with a jump on Back.
- Tern Native: an uncaught exception in an effect, an event handler, a timer, a response or a microtask is reported as a browser reports it, and the app goes on: the operations the call made before the error reach the host, and later events work. Before, a call that threw lost the operations it had made (they came with the next call, or never, when the error was in a microtask after the call), and the two engines differed: the compiled bundle stopped its microtasks at the exception and ran the rest with the next call, QuickJS ran them all. Both now run every microtask and report each exception (`reportError` exists, as in browsers). The error reaches the host as an `error` patch: the dev host shows it on its red screen (and `tern native dev`'s terminal), a release build logs it to the device's log. A component that throws while it mounts still fails the start.
- Tern Native: in `tern native dev`, a promise rejected without a handler outside an event handler (in a timer, a response, an effect) vanished: the dev engine now tracks rejections through QuickJS's host promise rejection tracker and reports each one that still has no handler after the microtasks as `Uncaught (in promise)`, with its stack, on the red screen, as a release build logs it.
- Tern Native: with `mobile.appearance` set to `dark` (or a dark phone and dark CSS), a `<dialog>` or popover without its own colors stayed white with black text, so a sheet was white in a dark app: the user agent's dark styles now give them a browser's dark Canvas color. On Android, the long-press menu and the date and time pickers took the phone's light or dark mode instead of the app's: they now use the app's.
- Tern Native: on iOS, a screen pushed right after its tab was first shown (a quick tap on a link) was closed again in Go while it stayed on screen, so its buttons did nothing: UIKit reported the tab's first screen late, and the host took that for the user going back. Only a pop from a screen above counts as going back now.
- Tern Native: `console.log` and `console.info` of a release build didn't show in `log stream` or `log show` on iOS: they were at the info level, which both leave out unless asked (`--level info`, `--info`) and which the system doesn't keep. They are at the default level now, `console.warn` at the error level as `console.error`; `console.debug` stays at the debug level. The levels and the commands are in the development docs.
- Tern Native: `navigator.clipboard.readText()` on iOS rejected with `NotAllowedError` when another app had copied the text and iOS couldn't show its Allow Paste alert (the Simulator never can: `PBErrorDomain` 13). The host now shows the system's Paste button (`UIPasteControl`) by the element tapped, as Safari does: a tap on it pastes without asking, a tap elsewhere rejects. What the app copied itself it reads at once. `navigator.clipboard.read()` and `write()` with `ClipboardItem`s of `text/plain` work on both platforms.
- Tern Native: in `tern native dev` on Android, the app's local time was UTC: QuickJS's `Date` takes it from musl's `localtime`, which reads `TZ` and zoneinfo files Android doesn't have, so `getTimezoneOffset()` was 0 and the hours were UTC's while a release build had the phone's zone. The dev engine now gives musl the phone's zone as a POSIX `TZ` rule. `Intl.DateTimeFormat()`, `Intl.NumberFormat()` and `Intl.Collator()` without `new` threw a `TypeError` in both engines (and in server rendering); they work as in browsers.
- Tern Native: `mobile.tint` didn't color iOS switches (a `UISwitch` is green unless its `onTintColor` is set), and on Android only the host's own switches, sliders and checkboxes took it: the text fields' cursor and handles, the date and time pickers, the dialogs' buttons and the select menus kept the platform's accent. A built app's theme now has the tint as its accent (`android:colorAccent`), and the host's dialogs, pickers and menus use tinted themes in both schemes.
- Tern Native: a screen lower in the stack read the top screen's `page`: About's `page.url` showed `/document/1` while the document screen was pushed above it. Every screen now has its own `page` (`url`, `params`, `route`, `data`, `form`, `status`, `error`, `state`), which the components on it read; code outside a component reads the top screen's.
- Tern Native's runtime (release builds and server rendering): `Object.seal`, `Object.preventExtensions` and `Reflect.preventExtensions` did nothing, and `Object.isSealed` and `Object.isExtensible` answered as if `Object.isFrozen` had been asked. They follow the spec now: adding a property to an object that isn't extensible, deleting a sealed one's property or redefining it, writing a frozen one's, and `push`, `pop`, `splice` or a `length` change an array's level forbids throw a `TypeError` (strict mode, as bundles run); typed arrays with elements can't be sealed; a Proxy's `preventExtensions` and `isExtensible` traps run, with their invariants. `Object.defineProperty` on an existing property keeps the attributes the descriptor leaves out (it made the property non-configurable), refuses changes a non-configurable property forbids, and an inline cache no longer adds a property to a frozen empty object. In `tern native dev`, `queueMicrotask` with something that isn't a function throws, as in browsers. A conformance case checks both engines against Node.

## [1.45.0] - 2026-12-18

### Added

- Tern Native: the app's log goes to the system's in every build, release and store builds included: `console.log`, `console.warn` and `console.error`, and every error a call into the app returns (an exception in an event handler, a timer, a response, at start), with its stack, at the error level. iOS: os_log with the app's bundle identifier as subsystem and category `tern` (and standard output, which `simctl launch --console-pty` shows); Android: Logcat, tag `tern`. The generated binding package has `SetLogger`, which the hosts call. See [The device's log](docs/native/development.md#the-devices-log).
- Tern Native: a promise of the compiled bundle that is rejected and that nothing handles is logged as `Uncaught (in promise)`, and so is an `async` event handler that rejects, in both engines.
- Tern Native's runtime: `BigInt64Array` and `BigUint64Array`, and `DataView`'s `getBigInt64`, `getBigUint64`, `setBigInt64` and `setBigUint64`, in the compiled bundle (and server rendering), as crypto libraries such as `@noble/hashes` and `@noble/ciphers` use them. They used to fail natively.
- `examples/native-offline`: a JS lab page (BigInt, BigInt typed arrays, `DataView`, private class members, `TextEncoder`, X25519, ChaCha20 and Poly1305 against their RFC vectors) and an onboarding the root layout shows instead of the page, which `TestNative` runs in QuickJS and, with `-tags nativebundle`, compiled.
- `examples/native-offline`: a Formats page (from About) with numbers and dates in the phone's locale and in eight others, which `TestFormats` checks in QuickJS and in the compiled bundle.
- Host binding `SetLocale` (and `mobile.Options.Locale`, `Bridge.SetLocale`): the phone's region format, `Intl`'s default locale. Tern's hosts call it; a host of your own should too.

### Changed

- Tern Native: `font-family: ui-monospace`, `monospace`, `SF Mono` and `SFMono-Regular` are the platform's monospaced system font (SF Mono on iOS, `Typeface.MONOSPACE` on Android) at every weight, measured through the host like `system-ui`; `Menlo` is Menlo on iOS and the monospaced system font on Android. They were Go Mono, which stays for other monospaced names, hosts without the fonts and PDFs. A host font's face has a `Family` (`mobile.FontFace`).
- Tern Native: the global the host calls is `__tern_app` instead of `app` (`createNativeApp`'s and `createNativeRouter`'s default `global`). Rebuild the native bundle with this release; a hand-written entry that set `globalThis.app` sets `globalThis.__tern_app`.
- Tern Native: something the compiled bundle can't do natively (a construct `tern native build` lists, a Go runtime error in a built-in) is an `InternalError` that the app's `catch`, promise rejections and Svelte see, and that is logged, instead of a Go panic that went past every `catch` and left the app's promises unsettled. Server rendering still falls back to the engine there.
- `Intl` in the server renderer and in Tern Native formats with CLDR's data instead of always like `en-US`: `(2762.09).toLocaleString('de-DE', { style: 'currency', currency: 'EUR' })` is `2.762,09 €` (it was `€2,762.09`). `NumberFormat` (currency, percent, compact, scientific, sign and digit options), `DateTimeFormat` (every field combination, `dateStyle`, `timeStyle`, 12 and 24 hours), `PluralRules`, `RelativeTimeFormat`, `ListFormat` and `Collator`, with `formatToParts` and `resolvedOptions`, print what Node 24 prints for en-US, en-GB, de-DE, de-AT, de-CH, fr-FR, es-ES, it-IT, nl-NL, pt-BR and ja-JP, no-break spaces included; other regions of these languages use the language's data. `Number`, `BigInt` and `Date`'s `toLocaleString`, `toLocaleDateString`, `toLocaleTimeString` and `String.prototype.localeCompare` go through it. One implementation and one test suite, checked against Node, serve the web server, `tern native dev` and release builds. In Tern Native the defaults are the phone's region format and time zone (they were `en-US` and UTC in `resolvedOptions`). It adds about 150 KB to the JavaScript bundles and 0.4 MB to a binary. See [Numbers and dates](docs/native/device-apis.md#numbers-and-dates-intl).

### Fixed

- Tern Native and PDFs: a `<button>` taller than its content (`height`, `min-height`, or stretched by its flex container) centers its content vertically, as browsers do; its label sat at the top. A flex or grid button aligns its content as before.
- Tern Native: text with `letter-spacing` is drawn with it on iOS and Android. Go measured it with the spacing and the hosts drew it without, so tight headings (`letter-spacing: -0.6px`) lost their last letter to the clip and loose ones ended short. A text view carries its spacing (`ls`).
- Tern Native, release builds: `flat`, `flatMap`, `concat`, `Array.prototype.toString` and `Object.prototype.toString` treat a Proxy of an array, such as a Svelte `$state` array, as an array. `docs.flatMap((d) => d.tags)` returned the tags' proxies instead of the tags. `concat` reads `Symbol.isConcatSpreadable`, which `Symbol` now has.
- Tern Native, iOS: a tap on a view inside a button, such as the `<span>` of a `display: flex` button or an icon next to its label, clicks the button, as in a browser. The box inside took the touch, and the button never heard it.
- Tern Native, iOS: a view that turned `pointer-events: none` back on, or one the host reused after an outro, takes touches again; it stayed deaf with every view inside it.
- Tern Native: in `tern native dev`, an app whose module had a top-level `app` (such as `export const app = $state({…})`) failed on its first tick with "the bundle has no global app with tick", on every start. The dev host ran the bundle as a global script, so every top-level name of the app's modules became a global, and the app's `app` replaced the one the host calls. The bundle now runs with a module's scope, as the compiled bundle always did, and the host's global is `__tern_app`.
- Tern Native: in `tern native dev`, the bundle ran in sloppy mode; it now runs in strict mode, as a module does in a browser and in a release build.
- Tern Native: in `tern native dev`, `BigInt.asUintN` of a negative BigInt was wrong for 32 bits and more (`BigInt.asUintN(64, -1n)` was `-1n`, a QuickJS bug), which 64-bit arithmetic with BigInts depends on. The dev host replaces it.
- Tern Native: `console.log`, `console.warn` and `console.error` went nowhere in a release build, and errors of event handlers only to standard output: see Added.
- Tern Native: the red error screen of the dev host didn't close on a tap on its text (iOS), or on the space below it (Android).
- Tern Native's runtime: `Object.freeze` of a typed array with elements throws a `TypeError`, as in browsers, instead of freezing nothing silently.

## [1.44.0] - 2026-12-18

### Added

- Tern Native: `mobile.appearance` in tern.json, `system` (the default, as before), `dark` or `light`. A forced appearance holds whatever the phone's setting: `prefers-color-scheme` and `matchMedia` answer it, the user agent's styles follow it, and the navigation bar, tab bar, status bar, alerts, action sheets, sheets, context menus and system controls take it (`UIUserInterfaceStyle` and the window's style on iOS; the app's night mode through `UiModeManager` on Android 12 and later, a configuration override on Android 11, and a dark or light theme). A dark app on a light phone no longer shows a black large title on a dark background. See [Dark mode](docs/native/styling.md#dark-mode).
- Tern Native: `mobile.tint`, a hex color, for bar buttons, the back arrow, the selected tab and the accent of system controls and menus.
- Tern Native: `data-native-navbar="hidden"` or `"transparent"` (and `"visible"`) on an element of a screen, and `mobile.navbar` for every screen's default. A hidden bar leaves the page under the status bar, with the back swipe on iOS and Back on Android still working; a transparent one shows only the back button and bar items over the page, which runs underneath it. Either way the page's first `<h1>` stays in the page instead of becoming the large title. The bar slides in and out with pushes and pops. See [The navigation bar](docs/native/navigation.md#the-navigation-bar).
- Tern Native: `env(safe-area-inset-top)`, `-right`, `-bottom` and `-left` in CSS, also inside `calc()`: how far the status bar and a transparent bar reach into the page.
- `examples/native-offline`: a violet tint, a Vault tab without a navigation bar, and an About tab with a hero and a gradient pill under a transparent bar.

### Fixed

- Tern Native on iOS: a `linear-gradient()` with an angle on a box that isn't square drew the wrong band of colors. Core Animation spreads a gradient over the unit square and stretches it to the box, which tilts the bands: `linear-gradient(135deg, #8b7cff, #3dd6c6)` on a wide, flat pill ran almost top to bottom and showed only its washed-out middle. The end point now accounts for the stretch, so the pill goes from violet at the left to turquoise at the right, as in a browser. Android drew it right already.

## [1.43.0] - 2026-12-18

### Added

- Tern Native: Android push through Firebase Cloud Messaging, so phones with Google Play services get pushes without a UnifiedPush distributor. `mobile.android.fcm` takes the Firebase app's `google-services.json` or its values (`projectId`, `appId`, `apiKey`, `senderId`). The build adds `firebase-messaging` 26.0.3 without Gradle: the first build downloads it and its runtime libraries (about 9 MB) into Tern's cache, every file pinned by SHA-256 in Tern, and R8 shrinks them to what is used (about 0.7 MB in the APK). `pushManager.subscribe` picks FCM where Google Play services is installed, else UnifiedPush; FCM messages show with their image, actions and badge and run the `push` listeners as UnifiedPush messages do, also with the app not running, and a new FCM token fires `pushsubscriptionchange`. Apps without it build as before. See [Android: FCM or UnifiedPush](docs/native/notifications.md#android-fcm-or-unifiedpush).
- Tern Native: `data-native-tabs="hidden"` on an element of a page or layout hides the tab bar while that screen is on top: it slides away with the push and comes back on the way back, and the page gets its room. `examples/native-offline`'s note pages use it from a layout.
- Tern Native: a link with `data-native-presentation="sheet"` or `"fullscreen"`, or `goto(url, { presentation: 'sheet' })`, opens its page over the one shown, in a sheet or a full-screen modal with a navigation stack of its own. Back from its first screen, swiping a sheet down, the close button of a full-screen one, or navigating to a page of the stack below closes it and returns there. Browsers ignore the attribute and the option. `examples/native-offline` writes new notes in one.
- Tern Native: `openAuthSession(url, callbackScheme, { ephemeral })` in `@ternkit/tern/device` signs in with a page in the system's browser (OAuth, OpenID Connect) and resolves to the callback URL, or `null` when the user closes the page: `ASWebAuthenticationSession` on iOS, a Custom Tab or the default browser on Android. A built-in module, `mobile/modules/authsession`. A callback-scheme link while no sign-in waits opens its route as before.
- Tern Native: `mobile.schemes` in tern.json, more URL schemes the app opens (`CFBundleURLTypes`, Android intent filters), such as an OAuth client's callback scheme.
- `examples/native-offline`: signing in with a stand-in page (`go run ./signinpage`) on the About tab.
- Tern Native: biometrics. `biometrics.availability()` (the kind: Face ID, Touch ID, Optic ID, fingerprint, face, iris; whether it can ask now and why not) and `biometrics.authenticate({ reason, passcode, title, cancel })` in `@ternkit/tern/device`, with LocalAuthentication on iOS and the framework's `BiometricPrompt` on Android (strong biometrics). Outcomes are named errors: `AbortError`, `NotEnrolledError`, `LockedOutError`, `AuthenticationError`, `NotAllowedError`, `NotSupportedError`. A built-in module, `mobile/modules/biometrics`, in every app; `mobile.permissions.biometrics` sets Face ID's usage description (`NSFaceIDUsageDescription`) or, with `false`, leaves it and Android's `USE_BIOMETRIC` out.
- Tern Native: secure storage items that need biometrics. `secureStorage.set(key, value, { biometrics: true, passcode })` keeps an item that `secureStorage.get(key, { reason })` reads only after Face ID, Touch ID or a fingerprint (or the device passcode, with `passcode`): a Keychain access control (`.biometryCurrentSet`, `.userPresence`) on iOS, a value whose key an authentication-bound Keystore key wraps, opened in a `BiometricPrompt` `CryptoObject`, on Android. A face or finger enrolled later makes a biometrics-only item unreadable: `get` removes it and returns `null`.
- Tern Native on Android: the `lock` SF Symbols (`lock`, `lock.fill`, `lock.shield`, `lock.shield.fill`) have a Material icon for tabs and bar items.
- `examples/native-offline`: a Vault tab with biometrics and a secret in secure storage that only they open.

### Changed

- Package `push`: FCM messages are data messages, the payload in the data field `tern` without FCM's `notification`, so the app shows every message itself, with actions, also in the background. Priority is high for a message with a title, normal for a data-only one.
- Tern Native: `pushsubscriptionchange` that wakes an app in the background waits for the first listener and for its `waitUntil`, as `push` does.

### Fixed

- Tern Native on Android: the keyboard stayed open after a push or a pop from a page whose text field had focus (for example a form that adds an item and goes to its page). The field on the screen that leaves now loses focus and the keyboard closes, as on iOS.

## [1.42.0] - 2026-12-18

### Added

- Tern Native: pages without a server. A page whose route has no `Load`, actions, layout load or restricting Access rule renders on the device, with `page.params`, `page.route` and `page.url` filled in and no request: offline, on the first start, and in an app with no server at all. `tern gen` writes the route table to `.tern/generated/native-routes.js`, which the native build passes to the router (`createNativeRouter(manifest, { routes })`). Pages that need the server ask it as before. See [Pages without a server](docs/native/navigation.md#pages-without-a-server).
- Tern Native: `mobile.server` is optional for an app whose pages all render on the device; `tern native dev` then gives it no server. `tern native build` stops, and `tern native doctor` reports an error (rule `server`), when a page needs the server and none is set.
- `examples/native-offline`: an app with pages and no server, run headless in the native router by its `TestNative` (in `make check-examples`).
- Tern Native: `crypto.getRandomValues()` and `crypto.randomUUID()` from Go's `crypto/rand`, in release builds and in `tern native dev`, also in a module's top-level code. See [Random values](docs/native/device-apis.md#random-values).

### Changed

- `crypto.getRandomValues` in the server renderer and Tern Native throws `TypeMismatchError` for arrays that aren't integer typed arrays and `QuotaExceededError` above 65536 bytes, as browsers do, and never falls back to `Math.random`: without the engine's secure source it throws.
- `TimePicker`: the hour and minute columns have no scrollbars; a fade at their edges shows there is more to scroll.

### Fixed

- Compiled JavaScript (the server's native renderer and Tern Native release builds): `JSON.stringify` of a Proxy of an array, such as a Svelte `$state` array, wrote an object (`{"0":…}`) instead of an array. Saving a `$state` list to `localStorage` lost it as a list.

## [1.41.0] - 2026-12-18

### Added

- Tern Native: notification actions. `new Notification(title, { actions })`, `notifications.schedule({ actions })` and pushes take up to three buttons, and `type: 'text'` makes a text field whose text comes with `notificationclick` as `reply`, as in Chrome. An action runs in the background by default (`foreground: true` opens the app); if the app isn't running, the host starts it without its screens, and `e.waitUntil` keeps it awake for up to 25 seconds. iOS uses notification categories, Android `Notification.Action` and `RemoteInput`. See [Actions](docs/native/notifications.md#actions).
- Tern Native: notification images. `image` in `new Notification`, `notifications.schedule` and push payloads is a picture (a URL, a path on the app's server, or a `data:` URL), downloaded before the notification shows: a `UNNotificationAttachment` on iOS, `BigPictureStyle` on Android. `icon` is the large icon on Android. A push's picture is downloaded by the iOS service extension. See [Images](docs/native/notifications.md#images).
- Tern Native: the app icon's badge with the Badging API, `navigator.setAppBadge(count)` and `navigator.clearAppBadge()`, and a push payload's `badge`. iOS sets the icon's number; Android, which has no app badge, gives the count to the notifications shown afterwards, and launchers show a dot or that number. See [The badge](docs/native/notifications.md#the-badge).
- Tern Native: scheduled notifications on Android survive a reboot and an update (the app sets their alarms again at `BOOT_COMPLETED` and `MY_PACKAGE_REPLACED`; one missed while the phone was off shows then), and are exact where the app may set exact alarms. `mobile.android.exactAlarms` picks the permission: `"schedule"` (the default, `SCHEDULE_EXACT_ALARM`), `"use"` (`USE_EXACT_ALARM`) or `"none"`. `notifications.canScheduleExact()` and `notifications.requestScheduleExact()` check and ask for it (Android 14 and later ask the user in the settings). See [Scheduling](docs/native/notifications.md#scheduling).
- Tern Native: background pushes. A push without a title, or with `"background": true`, runs the app's `push` listeners when the app isn't running: iOS wakes the app for `content-available`, and the UnifiedPush receiver on Android starts it without its screens. `e.waitUntil` keeps it awake for up to 25 seconds; on iOS the push's completion handler waits for it. See [Background pushes](docs/native/notifications.md#background-pushes), which also says how iOS throttles them.
- Package `push`: `Message` has `Image`, `Icon`, `Actions` (`push.Action`, up to three, with text fields), `Category` and `Background`, and `Badge` now reaches Android and browsers too. Web Push gets them in Tern's payload; APNs gets `mutable-content` (for the service extension), `category` and `content-available`, with the image and actions under `tern`; FCM gets the image and the badge (`notification_count`) in its notification and the whole payload as data. `Send` checks that a message with any of them has a title, and the actions. See [Messages](docs/push.md#messages).
- Tern Native: with `mobile.push`, the iOS build adds a notification service extension (`<bundle ID>.NotificationService`) that sets up a push's actions and downloads its picture before iOS shows it. `"push": { "serviceExtension": false }` leaves it out. Manual store signing takes its profile with `tern native build -extension-profile`.

### Changed

- Tern Native: an Android app that may show notifications declares `RECEIVE_BOOT_COMPLETED` and `SCHEDULE_EXACT_ALARM` (see `mobile.android.exactAlarms` to pick `USE_EXACT_ALARM` or neither), and its notification receiver listens for the boot, the app's update and the exact alarm setting.

### Fixed

- Tern Native: a UnifiedPush message on Android kept only `title`, `body`, `tag`, `url` and `data`; its `image`, `icon`, `actions`, `badge` and `background` now arrive too.

## [1.40.0] - 2026-12-18

### Added

- Tern Native: [Stable API](docs/native/api.md), the result of the review before 1.0: every public surface (tern.json's `mobile` section, the `tern native` commands and flags, the module API in Go, Swift and Java, the JavaScript exports, the data attributes, what the server serves) marked stable or internal, and what counts as a breaking change. [Upgrading](docs/native/upgrading.md) takes an app from v1.31.0 to the current API. [Supported versions](docs/native/platforms.md#supported-versions) states the floors (iOS 17, Android 11) and when and how they rise. The roadmap ends with the checklist for dropping "experimental".
- `make check-examples` runs the Go tests CI runs in examples/shelf, examples/ui (with their headless `TestNative`) and examples/native-todo; it is separate from `make check` as it takes about three minutes more.

### Changed

- Tern Native: a key tern.json's `mobile` section doesn't know (such as `bundleIdentifier` for `bundleId`) is an error that names it, instead of being ignored. Keys match without regard to case, as before.
- Tern Native: a `mobile.ios.deploymentTarget` below `17.0` is an error that says Tern Native needs iOS 17. Before, the build passed it on to Xcode, though the host is built and tested for iOS 17 and later only.
- `tern -h` lists `native <command>` as running, building, testing and shipping the app for iOS and Android; it said `native dev | build` for iOS.

### Deprecated

- `tern native keystore -alias`: use `-key-alias`, the name `tern native build` and `TERN_ANDROID_KEY_ALIAS` use. `-alias` still works, with a warning, until Tern Native 1.0.

### Removed

- `@ternkit/tern/native` no longer exports `renderer`, `dispatch`, `drain`, `nodes`, `NativeNode`, the types `NativeEvent`, `NativeHandler`, `NativeNodeType` and `NativeOp`, and `stackURLs`: they are internals of the renderer and the router. The renderer's are in `@ternkit/tern/native/renderer`, which is internal; `stackURLs` was unused.

## [1.39.0] - 2026-12-18

### Added

- Tern Native: crash reports. A Go panic or fatal error (in the app's compiled code or in Tern), an uncaught exception or Swift runtime error in the iOS host and an uncaught exception in the Android host leave a report on the phone: the message, the stack, the app's version and build, the system and the model, and the time. `crashes.pending()` and `crashes.remove()` in `@ternkit/tern/device` read and delete them on the next start (in a browser there are none), and tern.json's `mobile.crashReports` posts them to a path on the app's own server by itself. Reports never go anywhere else. See [Crash reports](docs/native/device-apis.md#crash-reports), which says what a report contains.
- Tern Native: `tern native test` builds the app, installs it fresh on the Simulator or an Android emulator or phone, and runs the scripts in `tests/native/*.txt` through the host: taps, typing, tabs, going back, and `expect:`/`absent:` checks of what VoiceOver or TalkBack reads. It fails on a failed step, a crash no script asked for, or a timeout, and keeps each script's log and a screenshot. See [Host tests](docs/native/development.md#host-tests).
- Tern Native: `tern native build -android -abi x86_64` (or `arm64-v8a,x86_64`) builds an APK for the emulator on Intel and AMD machines.
- CI: the Native hosts workflow runs examples/native-todo, examples/shelf and examples/ui on the iOS Simulator and an Android emulator with `tern native test` on every pull request.

### Changed

- Tern Native: the hosts' script steps (`-TernScript`) try a step that finds nothing again for up to 10 seconds, then log `script: FAIL …` and go on; the last line is `script: done, N failed`. Store builds (`-release`) ignore `-TernScript`, so another Android app can no longer drive a published app through the launch intent's extras.

### Fixed

- Tern Native: switching tabs on Android closes the keyboard of a field in the tab left, as on iOS. Before, it stayed open over the new tab, and a button below it couldn't be reached. Found by the host tests on a small emulator screen.

### Security

- Tern Native: store builds (`tern native build -release`) ignore the hosts' test scripts. Before, another app on an Android phone could drive a published app through the extras of its launch intent.

## [1.38.0] - 2026-12-18

### Added

- Tern Native: passkeys. `navigator.credentials.create()` and `get()` with `publicKey` use AuthenticationServices on iOS and the platform's Credential Manager on Android 14 and later, so `registerPasskey()`, `signInWithPasskey()` and Tern UI's `Passkeys` and `SignIn` with `passkey` work in the app. On Android 13 and older `navigator.credentials` is undefined. Making and using a passkey end to end was not tested: it needs a signed build and a domain that lists the app. See [Passkeys](docs/native/device-apis.md#passkeys).
- kit: `apple-app-site-association` lists the app under `webcredentials`, and `assetlinks.json` adds the `get_login_creds` relation; `Ctx.NativeOrigins()` returns the Android app's `android:apk-key-hash:` origins. The iOS build adds a `webcredentials:` associated domain for each of `mobile.links`.
- accounts: passkeys made or used by the Android app (origin `android:apk-key-hash:` of a certificate tern.json lists) are accepted.
- Tern Native: `navigator.share` with `files`, and `navigator.canShare`. Picked files and files the app made (`new File(...)`) are shared under their own names.
- Tern Native: `<select multiple>` (a menu that stays open on iOS, a dialog with checkboxes on Android) and `<input type="color">` (`UIColorPickerViewController` on iOS, the host's palette dialog on Android) as native controls.
- Tern Native: right-to-left layout. `dir="rtl"` and `direction: rtl` lay out text, inline flow, flex rows and grids from the right, `text-align: start`/`end` follow, and the logical properties (`margin-inline-start`, `padding-inline`, `inset-inline-start`, `border-inline-*`, `inline-size` and the corner radii) map to physical sides. tern.json's `mobile.dir` makes the whole app right to left (`rtl`), or right to left when the phone's first language is written so (`auto`: Arabic, Hebrew, Persian, Urdu and others); `<html dir>` changes it at run time, and the hosts mirror the navigation bar, tab bar, push and pop and the back gesture. examples/ui has a Right to left page.
- Tern Native: landmarks. `nav`, `main`, `header`, `footer`, `aside`, named `section` and `form`, and the landmark roles are landmarks for VoiceOver's rotor (and container titles for TalkBack on Android 14 and later).
- Tern Native: `@keyframes` animations of `opacity` and transforms play natively, finite or infinite, with `alternate`, delays, fill modes and timing functions; `Progress`'s indeterminate bar moves.
- Tern Native: `bind:clientWidth`, `clientHeight`, `offsetWidth`, `offsetHeight` and `contentRect` are measured after layout, so Tern UI's charts draw at their real width.
- examples/shelf: an account page with the user's passkeys, and a passkey button on the sign-in page.

### Changed

- Tern Native: a deep link opens in the tab it belongs to: a link to a tab's path shows that tab at its first screen, a link under a tab's path (the longest whole-segment prefix; a tab at `/` doesn't count) shows that tab and pushes the page there. Other links are pushed on the tab shown, as before.
- Tern Native: names from `aria-labelledby` (and descriptions from `aria-describedby`) follow the named element when its text changes.
- Tern Native: secure storage on Android removes values a backup restored that the new install's Keystore key can't read, so `keys()` lists only values `get` can read. Values still don't survive a reinstall on Android, by design; see [Secure storage](docs/native/modules.md).

### Fixed

- Tern Native: `selectionStart` and `selectionEnd` of inputs and text areas follow the user's selection; before they only reported what the script set.

## [1.37.0] - 2026-12-18

### Added

- Tern Native: a page cache. The app keeps the last data of each page it showed (per URL, query included) in its cache directory, up to 20 MB, and shows it when the server can't be reached, also for the first screen at start, instead of the 503 page. `page.stale` and `page.cachedAt` (from `@ternkit/tern`; always `false` and `null` on the web) say the data is a copy, and a banner says so unless tern.json's `mobile.offlineBanner` is `false`. The page loads again when the phone is back online, every 30 seconds while it shows stale data, and when it is shown again. The cache belongs to one user: it is emptied whenever the cookies the app sends to its server change (signing in or out). See [When the server can't be reached](docs/native/data.md#when-the-server-cant-be-reached).
- kit: page data of a route that asks for `no-store` itself (`const CacheControl`, or `Cache-Control` set in a load) is marked `Tern-Native-Cache: no-store`, which keeps it out of Tern Native's page cache.
- Tern Native: Svelte's `transition:`, `in:`, `out:` and `animate:` run as native animations (Core Animation, an Android animator) instead of being removed: `fade`, `fly`, `slide`, `scale`, `blur` (as a fade), custom transitions that return `css`, and `flip`. The renderer sends each transition's frames of CSS once; Go turns them into the view's animation, and the host plays it with no Go or JavaScript per frame. An outro keeps its element until it ends; a `slide` takes it out of layout at once and what is below moves along. CSS `transition` of `opacity`, transforms and `background-color` animates too. With Reduce Motion only opacity and colors animate. See [Motion](docs/native/styling.md#motion).
- Tern Native: `position: sticky` with `top` sticks in scroll views and the page; the host moves the view as it scrolls, and the next section's header pushes the last one out.
- Tern Native: `@font-face` fonts bundled in the app: a TrueType file in `static` named by a root-relative URL, or one imported by the CSS. Go measures text with it and the hosts draw with it. The build warns about fonts it can't use (remote URLs, WOFF, CFF outlines).
- Tern Native: `linear-gradient()` and `radial-gradient()` backgrounds, `outline` with `outline-offset`, every `box-shadow` of a list, `aspect-ratio`, and `transform` scale, rotate, skew and matrix (and the `rotate` and `scale` properties), layout-neutral as on the web.
- Tern Native: SVG `<text>` and `<tspan>` as native text views, `<use>` of a `<symbol>` or any shape (icon sprites), and `linearGradient`/`radialGradient` fills. Tern UI's charts show their axis and value labels natively.
- examples/ui: a Look and motion page with the boxes, transitions, a sticky list, a bundled font and SVG.

### Changed

- Tern Native: streamed data (`kit.Deferred`) resolves value by value as it arrives, as on the web, instead of when the whole response is in.
- Tern Native: `preloadData` results are used by a navigation to the same page in the next 10 seconds, and a finger down on a link preloads its page while the tap finishes (`data-tern-preload="off"` stops it).
- Tern Native: page data goes through the host's own request call rather than `fetch`; hosts call the new `SetCacheDir` (Caches on iOS, the cache directory on Android).
- examples/shelf: a link's page lists the user's other links on the same site, streamed in after the page.
- Tern UI: `ColorPicker` draws its area and hue bar as gradients natively too, instead of a grid of colored cells.
- Tern Native: `aspect-ratio` sizes boxes in PDFs as well (the layout engine is shared); PDFs of documents that don't use it are unchanged.
- Tern Native: `box-shadow` on Android draws under any background, and with a spread.

### Fixed

- Tern Native: dates in release builds use the phone's time zone; Go on iOS and Android couldn't read it and used UTC. The hosts pass it at start (`SetTimeZone`).
- `tern native build -android` works when `ANDROID_HOME` (or the NDK path) contains a space. gomobile passes the NDK's compiler to cgo as `CC` with flags, and the go command split it at the space; the build now reaches the NDK through a symbolic link without spaces.

## [1.36.0] - 2026-12-17

### Added

- Tern Native: keyboard avoidance on iOS and Android. The page is laid out above the keyboard and the focused field scrolls into view, so a chat's composer at the bottom of a full-height layout stays visible.
- Tern Native: scrolling from script. `scrollTo()`, `scrollBy()`, `scrollIntoView()` with `block`, `inline` and `behavior: 'smooth'`, and setting `scrollTop` and `scrollLeft`, on the page and on scroll views; a scroll from script fires `scroll`.
- Tern Native: measuring from script. `getBoundingClientRect()` (in viewport coordinates), `clientWidth`, `offsetTop`, `scrollHeight` and the other size getters answer from Go's layout, `ResizeObserver` calls back after layout, and `IntersectionObserver` reports real visibility with thresholds and `rootMargin`.
- Tern Native: deep links. `mobile.scheme` in tern.json registers the app's URL scheme, and `mobile.links` its web domains for universal links (iOS) and App Links (Android); a link opens the matching route at launch and while the app runs. `onOpenURL` from `@ternkit/tern/native` can handle a link first. The Tern server serves `/.well-known/apple-app-site-association` and `/.well-known/assetlinks.json` from the same config (`mobile.ios.team`, `mobile.android.certFingerprints`). See [Deep links](docs/native/navigation.md#deep-links).
- Tern Native: `text-overflow: ellipsis` and `-webkit-line-clamp`.
- Tern Native: `:active` (while a finger is down on a tappable element), `:focus`, `:focus-visible` and `:focus-within` match in native styling.
- Tern Native: `inputmode`, `enterkeyhint` and `autocomplete` pick the keyboard, the return key and autofill; `readonly` stops editing; `setSelectionRange()` and `select()` select a field's text.

### Changed

- Tern Native: images on the app's own server load with the app's session cookies, so images behind sign-in show. Images on other hosts, and redirect hops to them, get no cookies.
- Tern Native: a screen's elements are laid out before its components mount, so an effect can measure on its first run.
- Tern UI: `ChatThread` keeps to its newest message when its size changes (the typing line, the keyboard), not only when a message arrives.

### Fixed

- Tern Native: a tap outside a popover closes it, and taps keep working afterwards (they could stop responding after a `DatePicker`, `TimePicker`, `ColorPicker` or menu closed).
- Tern Native on iOS: a text field styled `opacity: 0` over drawn boxes, as in Tern UI's `InputOTP`, takes taps.
- Tern Native on Android: a field Go fills shows the start of its text, not the end, unless it is being edited.
- Tern Native on Android: a drag on a slider (or another drag control) while the page is still flinging moves the slider, instead of only stopping the fling.

## [1.35.0] - 2026-12-17

### Added

- Tern UI: `TimePicker`, `DatePicker`'s sibling for a time of day: columns of hours, minutes and AM/PM in a popover, ARIA listboxes with arrow keys, `step`, `min` and `max`, a 12- or 24-hour clock from the locale or `hour12`. It posts an ISO time (`14:30`) that Go parses with `time.Parse("15:04", …)`.
- Tern UI: `ColorPicker`: swatches, a hex field and an optional saturation and brightness area with a hue slider, both `role="slider"` with arrow keys. It posts `#rrggbb`.
- Tern UI: `Rating`, a star rating with radio-group semantics, half stars (`half`: a tap on the chosen star takes half a star off) and a read-only mode. Each star is a target of at least 24px. It posts the number of stars.
- Tern UI: `Kanban`, a board of columns and cards. Cards move by dragging their handle (Pointer Events, so also in Tern Native), by the keyboard (Space, arrow keys, Space; Escape cancels; each step announced) and by their menu; `onmove` gets the card, the columns and the new index. Columns can have a `limit`.
- Tern UI: `ChatThread`, a message list with your own and others' bubbles, times, day separators and grouped messages, kept at the newest message unless the reader scrolled up, `aria-live` for new messages, and a composer where Enter sends and Shift+Enter adds a line. It takes plain props and `onsend`, to be fed from `socket()` or `stream()`.
- Tern UI: `NotificationInbox`, notifications grouped by day with read and unread, "Mark as read" and "Mark all as read", and `Empty` when there are none; as a bell with the unread count opening a popover, or inline.
- Tern UI: `EventCalendar`, events in month, week and day views on CSS grid: previous, next and Today, events over several days as bars in the month view, overlapping events side by side in the week view (indented over each other where side by side would be too narrow to tap), events at least half an hour tall, a line at the time now, and `onevent` and `onslot` for clicks on an event or an empty day or half hour.
- Tern UI: `SwipeRow`, a list row with leading and trailing actions revealed by swiping; a full swipe runs the first. The row's menu has every action, so they don't need a swipe. In Tern Native they are the platform's swipe actions.
- Tern UI: `PullToRefresh`, around a scrolling list: a pull past the threshold runs the async `onrefresh` and shows a `Spinner` until it settles; a Refresh button does the same without a pull. In Tern Native it is the platform's refresh control.
- Tern UI: helpers for these components' logic, exported with them: `parseTime`, `formatTime` and `readTime`; `normalizeHex`, `hexToHsv` and `hsvToHex`; `moveCard`.
- The gallery (examples/ui) shows the new components on its Inputs and Time pages and a new Apps page.

### Changed

- Tern Native's documentation is a section of its own on tern.land, with a Native tab in the header and its own sidebar: 23 pages under [docs/native](docs/native/README.md) in place of the single docs/native.md, from getting started to store builds and a CLI reference, each checked against the code. The comparison with React Native moved to [docs/native/react-native.md](docs/native/react-native.md); its old URL, /docs/native-vs-react-native, sends readers on.

### Fixed

- Tern Native on Android: pull to refresh on a scroll view inside the page works. The page's scroll view took the drag down first, so the pull scrolled the page instead.
- Inline scripts in `src/app.html` get the request's nonce, like those in `<svelte:head>`, so they run under the default Content-Security-Policy without `%tern.nonce%`. Before, a theme script there was blocked in every page Tern rendered on request, `tern dev` included; prerendered pages were not affected, as their scripts are allowed by their hashes.

## [1.34.0] - 2026-12-17

### Changed

- Compiled JavaScript (`native/js`, server rendering and Tern Native): calls are cheaper. A call no longer defers its return, reads the interrupt flag atomically (it is checked every 1024 calls and loop turns instead) or clears its arguments as it returns. Code that recovers a panic from compiled JavaScript and keeps using the realm calls the new `Realm.Mark` before and `Realm.Unwind` after, as `Try`, `mobile` and `internal/ssr` do. Deleting the first of 500 todos: 1.66 instead of 1.77 ms of JavaScript (M4).
- Compiled JavaScript: a call by name of a module's top-level function declaration that nothing assigns to is a direct Go call with one parameter per JavaScript parameter, without the function object, the argument stack or an indirect call. It applies to plain functions with plain parameters that don't read `arguments` or `new.target`, called with no more arguments than parameters and no spread; other calls, and the function as a value, are as before. Deleting the first of 500 todos: 1.58 instead of 1.66 ms of JavaScript.
- Compiled JavaScript: `obj.method(…)` finds a method one prototype up without a property lookup, and runs Array's `includes`, `indexOf`, `push` and `splice` and Map's and Set's `get`, `set`, `add`, `has` and `delete` without a call when the receiver is a real array, Map or Set and the method is the built-in one; also through `fn.call(receiver, …)`. A method replaced or deleted on the prototype, an own method, a getter, a subclass's override, proxies, array-likes and WeakMaps take the usual path. Deleting the first of 500 todos: 1.48 instead of 1.58 ms of JavaScript, ticking one 162 instead of 173 µs.
- Compiled JavaScript: property caches serve objects of many shapes. A cache that misses checks whether the property is still an own data property in the slot where it last found it (objects built alike keep a property's slot whatever is added after it), and a method or default on a prototype is cached for up to four kinds of receivers. `Object.prototype`, `Function.prototype`, `String.prototype` and the iterator prototypes no longer have dictionary shapes, which no cache would keep: `fn.call(…)`, string methods and reads of absent properties were looked up from scratch each time. Opening the 1000-row screen: 3.66 instead of 4.67 ms of JavaScript; deleting a todo 1.38 instead of 1.48 ms; server rendering 2–4% faster.
- Tern Native: the renderer marks only the removed node when Svelte removes a subtree, not each node in it, and drops only elements from its id map (only they are in it): a node of a removed subtree counts as removed through its ancestors when it is inserted again. Opening the 1000-row screen, which removes the 500-todo screen: 2.47 instead of 3.66 ms of JavaScript, below Hermes's 3.22 ms on the same bundle.

### Fixed

- Compiled JavaScript: instances of a class that extends `Array` have the subclass's prototype, so its methods and `instanceof` work; before, `new` made a plain array.
- Compiled JavaScript: calling a `Map` or `Set` method on a proxy of one throws a `TypeError`, as in engines, instead of panicking.

## [1.33.0] - 2026-12-16

### Added

- CSS grid in the layout engine, for PDF documents and Tern Native: `display: grid` and `inline-grid`; `grid-template-columns` and `grid-template-rows` with lengths, percentages, `fr`, `auto`, `min-content`, `max-content`, `minmax()`, `fit-content()`, `repeat()` with a count and `repeat(auto-fill | auto-fit, …)`; `grid-auto-rows`, `grid-auto-columns` and `grid-auto-flow` (`row`, `column`, `dense`); `gap`, `row-gap` and `column-gap`; placement with `grid-row`, `grid-column`, their `-start`/`-end` longhands, `grid-area`, `span` and negative lines; `grid-template-areas` with `grid-area: name` and the `grid-template` and `grid` shorthands; `justify-items`, `justify-self`, `align-items`, `align-self`, `justify-content` and `align-content` on grids. Tracks are sized as the CSS Grid algorithm sizes them (content sizes, spanning items, `fr`, stretched `auto` tracks). A grid on pages breaks between rows and moves a row that doesn't fit to the next page, as table rows do. Not supported: subgrid, masonry and named lines (docs/pdf.md, Grid). Tern UI's `Timeline` and `TraceWaterfall` now work natively.
- Layout: `display: contents`: the element has no box, its children are laid out as its parent's.

### Changed

- Layout: `place-items`, `place-self` and `place-content` set their `align-*` and `justify-*` longhands, so `place-items` on a flex container now aligns its items as in browsers. Before, PDF documents ignored it on flex containers.
- Tern Native: a gradient background that only draws hairlines (a color up to 2px, then `transparent`) shows no color instead of its first one.
- Tern Native: the compiled JavaScript runtime is faster, mostly in what Svelte does per item of a long list. Calls pass their arguments without allocating, `fn.call(…)` calls `fn` directly, inline caches answer own properties and methods one prototype up without walking the chain and keep a second shape, proxies' traps are cached, numbers box without allocating for most values, comparisons with literals and `typeof`, bitwise tests and object literals compile to direct code, and `Map`/`Set` are an ordered hash table iterated without result objects. Deleting the first of 500 todos takes 1.9 ms in Go instead of 3.1 ms headless (M4), 2.3 instead of 3.7 ms on the iOS Simulator and 3.0 instead of 3.9 ms in the Android emulator; typing on the 1000-row screen is 40% faster, opening it 20%, and allocations per delete drop from 33k to 10k (docs/native.md, Numbers).

### Fixed

- Tern Native on Android: `<input type="password">` showed its text: the single-line setting replaced the password masking. It is masked as on iOS, also when the type changes at runtime (Tern UI's `KeyValueEditor` show/hide).
- Tern Native: a control styled `opacity: 0` (Tern UI's `FileUpload` input over its drop zone) showed on Android, where file inputs, switches, sliders and shapes ignored `opacity` and `visibility: hidden`, and on iOS it took no taps, as UIKit skips views under 1% alpha, and a press made it visible. Both platforms now keep it invisible and tappable, as browsers do.

## [1.32.0] - 2026-12-16

### Added

- Tern Native: Tern UI runs natively unchanged ([ADR 0036](docs/adr/0036-tern-ui-on-tern-native.md)). A generic top layer: modal dialogs become bottom sheets, an `AlertDialog` without fields the system alert (`data-native-role="cancel"`/`"destructive"` on its buttons), popovers (menus, listboxes, date pickers, popovers) are placed next to their anchors by Go as `float()` places them in a browser, and `position: fixed` elements (the toaster) stay on screen. Swiping a sheet down or tapping outside a popover closes it as Escape would. `layer` and `unlayer` patches on iOS and Android.
- Tern Native: CSS for components: `::before`/`::after`, `:checked`, `:disabled`, `:popover-open`, `:modal`, percentage radii and heights, `translate`, `min()`/`max()`/`clamp()`, `box-shadow`, `appearance: none` on selects, the first color of gradients, and spinning animations. Live layout only; PDF output is unchanged.
- Tern Native: `classList`, `dataset`, `instanceof` for element classes, `document` listeners, `window`/`self`, constraint validation, and no-op `scrollTo`/`scrollBy` in the renderer. Views carry their ARIA role and accessibility (see below).
- Tern Native: accessibility for VoiceOver and TalkBack ([ADR 0037](docs/adr/0037-native-accessibility.md)). Go computes each element's role, name (`aria-labelledby`, `aria-label`, labels, `alt`, content), states (checked and mixed, selected, expanded, pressed, disabled, invalid, required, current), value and range, heading level, list position and hint (`aria-describedby`, `aria-errormessage`), and groups a button's or a row's text into one element; iOS maps them to traits, values, hints and adjustable sliders, Android to an `AccessibilityDelegate` (class names, checkable, state descriptions, `RangeInfo`, collection info, scroll actions). `aria-hidden` and `inert` content is hidden, a checkbox or radio button inside its label is read (and toggled) as the label, dialogs and popovers take the accessibility focus and give it back to their opener, `focus()` and `autofocus` move it, and live regions (`aria-live`, `alert`, `status`, Tern UI's toasts and `announce()`) are announced. Text follows the phone's text size (Dynamic Type, font scale) with a relayout when it changes; `prefers-reduced-motion` and `prefers-contrast` follow the phone. New `SetPreferences` in the generated package and `mobile.Bridge`; `announce` patches; `ax`, `activate`, `increment` and `decrement` steps in the dev hosts' scripts.
- Tern Native: a click on a `<label>` checks its checkbox or radio button, as in a browser.
- Tern Native on Android: the large title scrolls with the page and gives way to the bar's title, as iOS's collapses; pushes and pops slide like the platform's screens, and on Android 14 and newer the back gesture previews the pop (`OnBackAnimationCallback`).
- Tern Native: heading levels for screen readers (iOS: the header trait, the level as value and `accessibilityTextHeadingLevel`; Android: in the state description), "Required" in iOS's hint, a modal element over the page hides the page and the bars from TalkBack, and TalkBack's set-progress action on Tern UI's range slider. The `ax` script step logs what TalkBack reads on Android too.
- Tern Native: the hosts give memory back when the system asks (`onTrimMemory`, `didReceiveMemoryWarning`): Android drops the views kept for reuse, and both return the Go heap's unused memory (`TrimMemory` in the generated package, `Bridge.TrimMemory`).
- `examples/ui` is also a native app (tern.json `mobile`, a More tab, an Account page with the account, team and billing blocks), with a headless test of the whole gallery through both engines and screenshots in `examples/ui/screenshots`. docs/ui.md has a Native section with every component's status.
- `tern new -template native` (and the third choice in `tern new`'s questions): an app for the web, iOS and Android, styled with Tern UI: a list of notes loaded in Go, a note's page with a delete action, a form with a validated Go action that redirects to the list, and an About page, with a `mobile` section in `tern.json` (name, a `com.example.` bundle ID, the dev server, three tabs). Its README says how to run it with `go tool tern native dev` and `-android`. docs/native.md has a Getting started section; CI runs `scripts/test-template.sh native`. New projects' `.gitignore` also has `dist/`.

### Changed

- Tern Native: a view's `hdr` and `aria` fields are replaced by `role`, `a11y`, `ax`, `lv`, `av`, `ad`, `ar` and `as` (docs/native.md, Accessibility). The native user agent's root font size is `100%` of the text-size-scaled default instead of `16px`. `SetReducedMotion` is kept; the hosts call `SetPreferences`.

### Fixed

- Tern Native on iOS: switching to the first tab from the app (a form action's redirect to its page, from another tab) did nothing, as that patch has no tab number.
- Tern Native on Android: memory the Go heap gave back still counted to the app until the system ran short, as Go uses `MADV_FREE` on Android; Android builds now use `madvdontneed=1`. native-todo in the emulator: 90–96 MB PSS two seconds after the bench instead of 101 MB.
- Tern Native: deleting a todo from a list of 500 is about 12% faster (`Array.prototype.includes` and `indexOf` compare objects two words at a time, the loop Svelte's dependency tracking spends its time in).
- Native layout: an `inline-flex` box's baseline is its first item's, so a line with a switch (a label after it) has its strut below, and the next block no longer touches it; `calc()` with more than two terms in `left`/`top` (Tern UI's switch thumb). Live layout only; PDF output is unchanged.
- `tern native`: the iOS build retries from a clean derived-data directory when Xcode's build service crashes on a stale module.
- native-todo's bench deletes todos with the rows' swipe action again (the delete button became one), on iOS and Android.
- Native: number literals beyond a double's range (`1e400`, a minifier's `Infinity`) compiled to `null`, which made `RelativeTime` reschedule its timer forever.
- Native: an exception in a `queueMicrotask` job is reported by the QuickJS dev engine as it is by the compiled bundle.
- Native: the router no longer fails on a reload with a tab whose stack was never opened.
- `Intl.DateTimeFormat` on the server and natively shows only the fields asked for (a weekday alone is "Mon").
- `CodeEditor` keeps its textarea natively instead of loading CodeMirror.

## [1.31.0] - 2026-12-16

### Added

- Tern Native (experimental): Svelte apps as native iOS views. `@ternkit/tern/native` (renderer, `createNativeApp`, `buildNative` with a `bind:` rewrite), package `mobile` (incremental layout, nested views, virtualized scroll views) and the Swift host in `mobile/ios/TernNative`. See docs/native.md.
- Tern Native: `tern native dev` runs the app in a dev host on the iOS Simulator or an iPhone (`-device`) and reloads it about 60–90 ms after a save, without a native rebuild: the bundle runs in QuickJS (package `mobile/dev`) and comes from the dev server. Build and runtime errors show on a red screen and in the terminal, with the component's file and line; `console` goes to the terminal. The dev host is built once per machine and serves every app.
- Tern Native: `tern native build` builds a release `.app` for the Simulator, or with `-device -team TEAMID` a signed `.app` and `.ipa`: the bundle compiled to Go, a generated gomobile package and XcodeGen project, `gomobile bind` and `xcodebuild`. The app's name, bundle id and props are in tern.json's `mobile` section; apps need no Swift of their own (`mobile/ios/TernApp`). `tern native bundle -o dir` compiles the bundle to a Go package for headless tests.
- `mobile.Engine`: the compiled bundle and QuickJS behind one interface; `mobile.Bridge.Reload` swaps the bundle and keeps fonts, viewport and scroll offsets.
- `@ternkit/tern/native/build`: `watchNative`, and `sourcemap` and `ir` options for `buildNative`. The `bind:` rewrite keeps a source map.
- Tern Native: apps with pages. Without `src/native.js`, the native build starts a native router on the app's route tree: each page is a screen in a `UINavigationController` (links and `goto` push, back pops, titles from `<title>`), with its `data` from the server's `__data.json` and its forms posted to the same actions as on the web. `goto`, `invalidateAll`, `applyAction` and `use:enhance` work natively. `examples/shelf` runs on iOS unchanged (`mobile` section in its tern.json, `TestNative`, screenshots in `examples/shelf/screenshots`).
- Tern Native: `fetch`, `setTimeout`, `setInterval` and `requestAnimationFrame` in both engines, backed by Go's `net/http` and timers through one host function; cookies persist in the app's container, so "Keep me signed in" survives a restart. The app needs no CSRF allowance: like any non-browser client it sends no `Origin`.
- Tern Native: `<img>` as `UIImageView` with background loading and caching, sized by `width`/`height` attributes or CSS; `object-fit`; tappable links; `focus()`; screen media queries; `oklch()`, `oklab()` and `color-mix()`; `.native.svelte` variants; rewrites for `<svelte:head>`, `<svelte:window>`, transitions, `{@html}` and `on:` in the native build.
- Tern Native: tern.json `mobile.server`, `tern native dev -server`, and the host's launch arguments `-TernServer`, `-TernVerbose` and `-TernScript` (scripted taps and typing for screenshots and smoke tests). A hot reload keeps the navigation stack.
- Tern Native on Android: plain Android views from a Java host (`mobile/android/TernNative`), built with the SDK's tools without Gradle. `tern native dev -android` runs the dev host in an emulator or on a device; `tern native build -android` builds an APK.
- Tern Native: dark mode follows the system on both platforms; tab bars from tern.json `mobile.tabs`, each with its own navigation stack; `data-native-bar` puts links and buttons in the navigation bar; a page's first `<h1>` becomes its large title.
- Tern Native: `<select>`, growing `<textarea>`, range, checkbox switches and date and time inputs as native controls, all with `bind:value`; `position: absolute` and `relative`; SVG icons drawn natively; `@media (display-mode: native)` for native-only styles.
- Tern Native: long lists (`{#each}` over more than 40 items) render their first 20 rows at once and the rest over the next ticks; the bundle's module code and font measurement run off the main thread at start; on iOS, queued work runs after the frame is committed.
- Tern Native: gestures with each platform's recognizers, written as markup and DOM events so the same components work in a browser ([ADR 0035](docs/adr/0035-native-gestures-and-device-apis.md)): swipe actions on rows (`data-native-swipe`), long-press context menus (`data-native-contextmenu` and the `contextmenu` event), pull to refresh (`onrefresh`, ending when the handler's promise settles) and drags (Pointer Events). `examples/native-todo` swipes to delete and tick, has a long-press menu, pull to refresh and a card to drag; `examples/shelf` swipes to mark a link read or delete it.
- Tern Native: `navigator.vibrate` vibrates on iOS and Android, and `@ternkit/tern/device` has `haptics` (impact, selection, notification), `pan` (drags with translation and velocity) and `native`, with web fallbacks. Android apps get the `VIBRATE` permission.
- Tern Native: the web's device APIs on iOS and Android ([ADR 0035](docs/adr/0035-native-gestures-and-device-apis.md), milestone 2): `navigator.geolocation` (Core Location, `LocationManager`), `navigator.clipboard` text, `navigator.share` and `canShare`, `<input type="file">` with `accept`, `multiple` and `capture` (photo pickers, the camera, the file pickers) with `File`, `Blob`, `FileReader`, `URL.createObjectURL` and multipart `FormData` uploads, `localStorage` and `sessionStorage`, `navigator.onLine` with `online`/`offline` events, `navigator.language(s)` and `matchMedia` (`prefers-reduced-motion` follows the phone). The same code runs in a browser; `examples/native-todo` has a Gerät tab that uses each.
- Tern Native: tern.json `mobile.permissions` (`location`, `camera`): the reason iOS shows, or `false` to leave the permission out. Builds add `NSLocationWhenInUseUsageDescription` and `NSCameraUsageDescription` with default reasons, and on Android `ACCESS_FINE_LOCATION`, `ACCESS_COARSE_LOCATION` (asked for at first use) and `ACCESS_NETWORK_STATE`.
- Tern Native: app config in tern.json's `mobile` section ([ADR 0035](docs/adr/0035-native-gestures-and-device-apis.md), milestone 3; docs/native.md, "App config"): `icon` (one image of at least 1024 pixels, scaled in Go to every iOS size and to Android's legacy and adaptive icons), `splash` (background, dark background, image and its width; iOS `UILaunchScreen`, Android's launch theme and the Android 12 splash screen), `orientation`, `version` as Android's `versionName`, `android.applicationId` and `android.versionCode`, and an escape hatch: `ios.info` (Info.plist values), `android.permissions`, `android.manifest` and `android.application` (XML). The config is checked before a build, with errors that name the key.
- Tern Native: native modules (docs/native.md, "Native modules"): a Go package that exports a `module.Module` (package `mobile/module`) with functions and events, and Swift and Java glue (`TernModule` subclasses) in its `ios/` and `android/` folders. tern.json `mobile.modules` lists them; `tern native build` and `tern native dev` compile them in, add their permissions and manifest entries, and write TypeScript types to `.tern/native/modules.d.ts`. From Svelte, `nativeModule(name)` in `@ternkit/tern/device` returns an object with async functions and `on(event, fn)`, in both engines; in a browser calls reject with `NotSupportedError`. `examples/native-todo` has a battery module (Go, Swift and Java) on its Gerät tab.
- Tern Native: `secureStorage` in `@ternkit/tern/device` (`get`, `set`, `remove`, `keys`, `clear`, a `change` event): the Keychain on iOS, an Android Keystore key encrypting `SharedPreferences` on Android, built as a native module (`mobile/modules/securestorage`) that every app includes.
- Tern Native: store builds and uploads ([ADR 0035](docs/adr/0035-native-gestures-and-device-apis.md), milestone 5; docs/native.md, "Releasing to the stores"). `tern native build -release` archives and exports an `.ipa` (`-method app-store-connect`, `ad-hoc`, `development`, `enterprise`; automatic signing with `-team`, or manual with `-identity` and `-profile`; `-unsigned` for CI), after checking that the keychain and the Mac have a fitting certificate and profile; `-android -release` makes an App Bundle (assembled from aapt2's proto output, without bundletool or Gradle) and an APK, both signed with the upload key from `TERN_ANDROID_KEYSTORE*` settings. `tern native keystore` makes an upload key. `tern native doctor` checks icons, usage descriptions, debug flags, App Transport Security, push environments, build numbers, the privacy manifest and signing; store builds run it too. `tern native submit` uploads the `.ipa` with altool and an App Store Connect API key, or the `.aab` to a Google Play track through the Android Publisher API with a service account; `-dry-run` checks without uploading. `-build-number` sets the build for CI.
- Tern Native: every iOS build has a privacy manifest (`PrivacyInfo.xcprivacy`) with Tern's required-reason APIs, its modules' (`module.IOS.PrivacyAPIs`) and the app's (`mobile.ios.privacy`).
- Tern Native: `mobile.permissions` takes the permissions native modules declare besides `location` and `camera`; an unknown name is an error that lists the known ones.
- Tern Native: notifications and push ([ADR 0035](docs/adr/0035-native-gestures-and-device-apis.md), milestone 4; docs/native.md, "Notifications and push"). The web's `Notification` API natively (`requestPermission`, `permission`, `new Notification` with `tag` and `data`, click events) with `UNUserNotificationCenter` and Android's `NotificationManager` (`POST_NOTIFICATIONS` on Android 13); `notifications` in `@ternkit/tern/device` with `notificationclick` and `push` events and `schedule` for notifications later (the web has no API for it: `NotSupportedError` in a browser); `pushManager`, shaped like the Push API's `PushManager`, whose subscriptions' endpoints are APNs device URLs on iOS and UnifiedPush (Web Push) endpoints on Android, without Firebase. A tap navigates an app with pages to the push's `url`. tern.json `mobile.push` adds the `aps-environment` entitlement and the UnifiedPush receiver. `examples/native-todo` has a Mitteilungen card on its Gerät tab.
- Package `push`: push notifications from the server to browsers (Web Push with VAPID and RFC 8291 encryption, through `safehttp`), iOS (APNs over HTTP/2 with `.p8` token authentication) and Android (UnifiedPush, or FCM HTTP v1 with a service account) through one `Send`; keys as settings secrets (`PUSH_*`), `push.ErrGone` for subscriptions to delete, and `push.Job` for a jobs queue with retries. `push/webpush` encrypts and decrypts Web Push messages. See docs/push.md.
- bench/native-vs-rn: Tern Native measured against a React Native twin of examples/native-todo on the iOS Simulator, the Android emulator and an iPhone 15 Pro. See docs/native-vs-react-native.md.

### Fixed

- Tern Native on Android: the native library is linked for 16 KB memory pages, which Google Play requires of apps for Android 15 and later; it was aligned to 4 KB.
- Tern Native: the `hidden` attribute hides an element, and a boolean attribute Svelte sets to `false` (`disabled={false}`) is removed rather than set to "false", which matched `[disabled]`.
- Tern Native: pseudo-classes about the element alone, such as `:disabled` or `:hover`, no longer turn off the sharing of computed styles, which made a 1000-row list take six times as long and twice the memory.
- Tern Native on Android: `<img>` loads images that aren't in the cache yet (an empty bitmap counted as loaded).
- Tern Native: the renderer and package `mobile` forget removed nodes and emptied fragments, so a long-running app no longer keeps every node it made.
- Native JS runtime: iterating a Proxy of an array, such as a Svelte `$state` list in `{#each}`, no longer copies the whole array on every step.
- Native JS runtime: `Array.isArray` sees through a Proxy of an array, and array methods on a Proxy follow the spec instead of reading one element at a time through the proxy.
- Tern Native: a filtered `{#each}` that shows nothing no longer fails with "insert of unknown node".
- Layout: an intrinsic width no longer takes a percentage `max-width` as 0 (a `max-width: 100%` button in a flex row collapsed), and a single-line flex container fills its `min-height`, so `align-items: center` centers in it.
- Tern Native: `tern native build` signs Simulator builds ad hoc instead of not at all, so the Keychain works there.
- Tern Native: `tern native dev` builds its dev host when the user's cache directory is a symbolic link to another disk; Swift's module scanner crashed on the two paths.

## [1.30.0] - 2026-12-14

### Added

- Native JS runtime: `queueMicrotask`.
- PDF documents: templates in `src/pdfs/` are Svelte components that `app.RenderPDF` and `ctx.PDF` turn into PDF files, with the layout done in Go (no browser, no cgo). `kit.WithPDFOptions` sets fonts, page size, margins and metadata; `/__tern/pdfs` previews templates under `tern dev`. See docs/pdf.md.
- `pdf`: a standalone package that lays out HTML and CSS (blocks, inline text, flex, tables, lists, images, links) on pages and writes PDF 1.7, with repeating headers and footers, page numbers, table headers that repeat on each page, and embedded, subset TrueType fonts. The Go fonts are built in.
- `@ternkit/tern/pdf`: `Document`, `PageHeader`, `PageFooter`, `PageNumber`, `PageCount` and `PageBreak` components for PDF templates.
- examples/dashboard: a project's invoice as a PDF, with a time log over several pages.
- `@ternkit/tern/email`: `Email`, `Section`, `Row`, `Column`, `Heading`, `Text`, `Link`, `Button`, `Image`, `Divider`, `Spacer`, `Code` and `CodeInline` components for email templates. They write table layouts with inline styles and Outlook fallbacks, stack columns on phones, and support dark mode. See docs/email.md.
- The email preview at `/__tern/emails/<Name>` shows the size of the HTML and warns about HTML and CSS that common mail clients don't show as written: over 102 KB (Gmail clips), flexbox and grid, `position`, CSS custom properties, background images, SVG, external stylesheets, and images without `alt` text or a width.
- Email templates can set attributes of `<html>` and `<body>`, and keep Outlook's conditional comments (`<!--[if mso]>`).

### Changed

- accounts: the verification, password reset, email change, new device and team invitation emails are laid out for mail clients like the `@ternkit/tern/email` components: `Email.HTML` is a whole document with a centered card, and the link is a button.
- examples/status and examples/analytics: their emails use the `@ternkit/tern/email` components.

### Fixed

- The plain-text version of an email leaves out hidden elements, such as preview text, and blank layout cells.
- Native JS runtime: mutating array methods (`push`, `pop`, `shift`, `unshift`, `splice`, `reverse`, `sort`, `fill`) work on a Proxy of an array, such as a Svelte `$state` array, instead of crashing.
- `tern dev` picks up an email template added to or removed from `src/emails/` without a restart.
- Native JS runtime: setting an index on a Proxy without a `set` or `defineProperty` trap writes to its target, as the spec says.

## [1.29.0] - 2026-12-11

### Added

- accounts: `HandOff` and `TakeHandOff` give a signed-in session to a native app that signed in through the browser (RFC 8252), with a one-time code bound to a PKCE S256 challenge. See "Signing in native apps" in docs/accounts.md.

### Security

- golang.org/x/net is v0.64.0, which fixes GO-2026-7051: an autocert host whitelist could spend too much CPU on a crafted host name.

## [1.28.0] - 2026-12-10

### Added

- Every control has a size: `sm`, `md` or `lg`, set by its `size` prop or once for a whole row with the `tern-size-sm`, `tern-size-md` or `tern-size-lg` class. This covers Button, Menu, Toggle, ToggleGroup, ButtonGroup, Input, Select, SelectMenu, Combobox, DatePicker, DateRangePicker, NumberInput, PasswordInput, InputGroup, TagsInput, SearchBox and FilterBar. Controls without a `size` take their row's, so a toolbar of small controls lines up. See [Sizes](docs/ui.md#sizes).
- `--tern-control-font`, `--tern-control-pad`, `--tern-field-pad` and `--tern-control-height-sm`, `-md` and `-lg` tokens, for controls of your own that follow the size.

### Changed

- `Button`, `Menu`, `Toggle` and `ToggleGroup` no longer default to `md`: without a `size` they take their row's, which is `md` unless a container sets another.
- `size` on `Input`, `Select`, `NumberInput` and `PasswordInput` is the control size; HTML's `size` attribute (width in characters, or rows of a list) is no longer passed through.
- `FilterBar` and `Pagination` are as tall as the other controls: 36px at the default size, up from 32px for FilterBar's chips.
- `ToggleGroup` is as tall as a Button of the same size; it was 2px taller.

### Fixed

- A `Checkbox` label with a link in it, such as `SignUp`'s "I agree to the terms", reads as one sentence; the link was put on a line of its own.
- A focused `Input` or `CronInput` that holds an error now shows it is focused: its border was red already, and the faint red glow was hard to see. A second red line now marks focus.
- A focused `Slider` thumb shows a solid ring; the soft glow around it was too faint to find.
- A focused `ScrollArea` draws its ring inside its edge, so a `Resizable` pane or a card that clips its content no longer cuts the ring off.
- `Resizable` fits its container: its border was added to its width and height, so it stuck out 2px on each axis.
- A `Banner`'s action row on a phone no longer sticks out past the banner's padding.
- A `Button` whose label is too long for its container, such as on a phone, wraps its label instead of sticking out. It is never wider than its container; a label that fits stays on one line at the control height.

## [1.27.0] - 2026-12-10

### Added

- `Menu` takes `size="sm"`, so its button matches a small `Button` beside it, such as in a page's header.

### Fixed

- A `Button` with `href` is as tall as one without: the link was 2px taller, so a link and a button side by side didn't line up.
- `InputGroup` is as tall as an `Input`; it was 2px taller.

## [1.26.0] - 2026-12-09

### Changed

- `Page`'s `width` is the content column's: `narrow` gives a 48rem column and `default` a 72rem one, with the padding outside. Before, the padding was taken from that width, so the column was 3rem narrower than its name said.

### Fixed

- Visually hidden text inside a scrolling box, such as a table in a `flush` `Section`, a `DataTable` or a `Table`, no longer widens the page on phones. Every scrolling container in Tern UI now contains its absolutely positioned content.

## [1.25.1] - 2026-12-09

### Fixed

- Menus without checkbox or radio items no longer leave an empty column before their labels; the column is there only when an item in the menu can be checked.

## [1.25.0] - 2026-12-09

### Added

- `Sidebar` takes `current`, the href to mark as where the user is, for pages whose URL sits under no link, such as a project's service at `/services/svc_1` under `/projects/prj_1`.

### Fixed

- `Sidebar` marks the link a page belongs to, not only the link whose href is the page: on `/audit/42` it marks Audit with `aria-current="true"` and keeps its group of sub-links open, and the most specific link wins. Before, pages under a link left the sidebar without a current item.

## [1.24.0] - 2026-12-09

### Added

- `Page`, `Section` and `KeyValueList` with `KeyValueItem`: the frame of an app's pages. `Page` has the title, breadcrumbs, actions and a width (`narrow`, `default`, `full`) and stacks its sections; `Section` is a named panel with a description, actions that wrap under the heading, a footer, a `danger` tone and `flush` for tables; `KeyValueList` lists labels and values with optional copy buttons, side by side or stacked on phones.

### Fixed

- `Checklist`'s buttons are centered on their row instead of sitting at the top of a two-line item.

## [1.23.0] - 2026-12-09

### Added

- More Tern UI for platforms ([ADR 0032](docs/adr/0032-tern-ui-for-platforms.md)). Time: `DateRangePicker` with presets, `RelativeTime` that keeps itself current, `Duration`, and `CronInput`, which checks and describes a schedule as `jobs` reads it and shows its next runs. Dashboards: `FilterBar`, whose filters post as a GET query, `UsageMeter` with limit warnings, and a `Heatmap` of activity by day. Inspecting: `JsonViewer`, `TraceWaterfall`, `Snippet` with package manager tabs, and `Terminal`, a command line with history and ANSI colors. Flows: `Stepper`, `Checklist` and a dismissible `Banner` that stays dismissed without a flash. Each works with the keyboard, passes axe in both themes and renders on the server in Go.
- `CodeEditor`, from `@ternkit/tern/ui/editor`, edits code with CodeMirror 6 ([ADR 0032](docs/adr/0032-tern-ui-for-platforms.md)): Go, JavaScript and TypeScript, JSON, YAML, SQL, CSS, HTML, Svelte, Markdown, shell, `.env`, TOML and Dockerfile, each loaded when first used. It posts like a `<textarea>`, which it is without JavaScript and until CodeMirror loads, takes its label from a `Field`, marks `diagnostics` by line and column, and its keyboard isn't trapped: Escape, then Tab, moves focus on. Apps that don't import it bundle none of CodeMirror.
- Tern UI for developer tools and dashboards ([ADR 0031](docs/adr/0031-tern-ui-for-developer-tools.md)): `CodeBlock` with highlighting on the server for Go, JavaScript and TypeScript, JSON, YAML, shell, SQL, HTML, Svelte and CSS; `CopyButton`; `Diff`; `StatusDot`; `Timeline`; `NumberInput`; `TagsInput`, which posts a `[]string`; `FileUpload`, a drop zone that still posts without JavaScript; `KeyValueEditor` for environment variables, with masked values and pasting of `.env` files; `VirtualList`; `LogViewer` with ANSI colors, search and following new lines; and `Tree`, the ARIA tree view. They follow the WAI-ARIA patterns and pass axe in light and dark mode. The theme has `--tern-code-*` colors for code. `LogViewer` takes `level` for its title's heading, like `Card`. `Menu` takes `label` to name a button whose content is only an icon.
- Native rendering compiles CommonJS modules: `require`, `module.exports`, `exports.x` and top-level `this` and `return`, in packages and in an app's own code. ES modules import them as the bundle does, with module.exports as the default export in Node's mode (a `.mjs` file or a `"type": "module"` package) and `exports.default` for a module marked `__esModule` otherwise; `require()` of an ES module gets its exports. Pages that used a CommonJS package rendered with the JavaScript engine before. `svelte/compiler` recorded module by module now compiles natively, its CommonJS dependencies included, the first step of a `tern build` without Node ([ADR 0026](docs/adr/0026-svelte-compiler-in-go.md)).

### Fixed

- A cron schedule in a time zone with daylight saving no longer hangs the scheduler on the day the clocks go forward: `cron.Next` looped forever when the next wall time fell in the skipped hour (such as `@daily` in America/New_York on March 14, 2027).
- Dates and numbers in Tern UI (`Calendar`, `DatePicker`, charts, `Stat`, billing and account screens) follow the app's locale, or English, instead of the browser's: the server rendered them in English and the browser then switched them to its own language, so a German browser showed "128.400" and German month names on an English page. `uiLocale()` gives the locale they use.
- Menus, popovers, hover cards, tooltips and the lists of `SelectMenu` and `Combobox` no longer take the text styles of the element their trigger sits in: a menu in a right-aligned, uppercase or nowrap table cell showed its items that way too.
- `PasswordInput`'s show button fills the field's end on hover, inside its border, instead of a smaller box that left the field showing beside it.

## [1.22.0] - 2026-12-08

`tern deploy` for hosting platforms, smaller binaries, and a render cache that keeps to its size. No upgrade steps.

### Added

- `tern deploy` for hosting platforms ([ADR 0030](docs/adr/0030-deploy-for-platforms.md)). A target with `"build": "output"` is built with `tern build -out` before its provider runs, which gets the directory. A target with `"previews": true` takes `tern deploy <target> -preview [name]` and `-preview -remove`, for a deployment per branch at its own URL. External providers get `"protocol": 2`.

### Changed

- Binaries are smaller: an asset or prerendered page that has a compressed copy is embedded only compressed, and decompressed for the rare client that accepts neither brotli nor gzip. tern.land's binary went from 29.8 to 20.9 MB. The client output in `.tern/output/client` and `tern build -out` keep every file.
- Dependencies: regexp2 2.14.0, go-oidc 3.22.0, modernc.org/sqlite 1.64.0, @sveltejs/vite-plugin-svelte 7.3.3, and the dev dependencies.

### Fixed

- The render cache keeps to its size. A natively rendered page could share a buffer twice its size, which the cache kept alive while counting only the page; under load with many distinct URLs the live heap was about 15% larger than needed.

## [1.21.0] - 2026-12-04

Dialogs keep what was typed: a stray click on the backdrop no longer closes one that has been edited. No upgrade steps; pass `dismissable="always"` for the old behaviour.

### Changed

- A click on the backdrop of a Tern UI `Dialog`, `Sheet` or `Drawer` no longer closes it once something in it has been edited (an `input` or `change` event inside it since it opened), so a stray click doesn't lose a half-filled form. Escape, the close button, the dialog's own buttons and dragging a drawer down still close it. `dismissable` takes `'always'` for the old behaviour; `false` still never closes on the backdrop. The phone sheet of `Sidebar` is navigation and keeps closing on any outside tap.

### Fixed

- A press that starts inside a `Dialog` and ends on the backdrop, such as selecting text in a field and letting go outside, no longer closes it.

## [1.20.1] - 2026-12-03

### Fixed

- Under `tern dev`, the first response of a page includes the styles of components from Svelte libraries in `node_modules`, Tern UI among them, when the library is installed as a copy rather than linked. Before, those components were unstyled until the page's JavaScript loaded.

## [1.20.0] - 2026-11-28

A build output for hosting platforms, and a Content-Security-Policy for prerendered pages. No upgrade steps.

### Added

- `tern build -out <dir>` writes a directory for hosting platforms that serve static files without starting the app: the server binary, the static files under their URL paths, and `tern-output.json`, which lists each static URL with its kind, its compressed versions and the exact headers the app sends with it. The same source gives the same output, byte for byte. See [ADR 0029](docs/adr/0029-build-output.md).
- `tern build` writes a brotli copy (`.br`) next to the gzip one of each compressible asset and prerendered page, and the server sends it to browsers that accept it.
- `jobs.Queue.Next` says when a job or a scheduled run is next due, and how many jobs the process is running, so a platform that stops idle apps knows when to start one again.
- Rate limits can count in a `cache.Store` such as Redis, shared by every instance and kept across restarts: `kit.WithRateLimitStore` for the default limit, `ratelimit.Store` for the plugin. A store counts in fixed windows.
- `cache.TTLCounter` and `cache.IncrTTL`: counters that expire. Memory, Disk and Redis stores implement it.

### Fixed

- Prerendered pages are sent with a Content-Security-Policy. They had none, and their scripts carried the nonce of the request they were rendered for. Their inline scripts are now allowed by hash.
- The same app builds to the same binary. The order of modules in the compiled renderer changed from build to build.

## [1.19.1] - 2026-11-25

### Fixed

- The default `Permissions-Policy` header no longer lists `interest-cohort`. Chrome dropped that feature along with FLoC, and now logs an error for it on every page. The header keeps `camera=(), microphone=(), geolocation=()`.

### Changed

- Dependencies: `regexp2` 2.13.2.

## [1.19.0] - 2026-11-25

Enter confirms an `AlertDialog` from its field. No upgrade steps.

### Changed

- Enter in a text field inside an `AlertDialog` confirms it, as in a form, once the confirm button is enabled. Typing a name to confirm a deletion and pressing Enter used to do nothing. A dialog without fields still starts on Cancel, so Enter there doesn't confirm by accident.
- Dependencies: `golang.org/x/net` 0.63.0, `golang.org/x/tools` 0.53.0, `golang.org/x/vuln` 1.10.0 and `regexp2` 2.13.1.

## [1.18.0] - 2026-11-21

Headers and sidebars that don't twitch while the page scrolls: a `Header` component, and warnings in `tern dev` and `tern check` for bars off the pixel grid. No upgrade steps.

### Added

- `Header` in Tern UI: a bar across the top with the app's name, its links and actions, that stays at the top while the page scrolls. Every size in it is a whole pixel, so it doesn't twitch. `translucent` blurs the page behind it.
- `tern dev` warns about sticky and fixed bars that sit between pixels, which twitch while the page scrolls. After a page loads, it measures each header or sidebar with `position: sticky` or `fixed` and everything inside it, and says which element is off and where it's written: in the browser's console, the terminal and `/__tern/dev/logs`.
- `tern check` warns about sizes off the pixel grid in sticky and fixed rules, such as `padding: 0.6rem` (9.6px) or a unitless line height that comes out fractional. `--fail-on-warnings` fails on them.
- The instructions `tern mcp` gives AI coding tools say to build sticky and fixed bars on whole pixels, and to prefer `Header` and `Sidebar`. [docs/ui.md](docs/ui.md) explains why, under "Sticky and fixed bars".

## [1.17.2] - 2026-11-17

### Fixed

- Tern UI text fields no longer make iOS Safari zoom in when they get focus. On touch screens `Input`, `Textarea`, `Select`, `Combobox`, `PasswordInput`, `SearchBox` and `Command` use 16px text, the size under which Safari zooms in and stays zoomed after the keyboard closes. Desktop keeps 14px.

## [1.17.1] - 2026-11-16

### Fixed

- `tern dev` no longer restarts when a file's permissions or timestamps change without its contents. Git clients, editors and sync apps touch files like that, and each event restarted the server and reloaded the page, up to a loop of restarts.
- `go vet` no longer reports hundreds of "unreachable code" findings in `tern_native.gen.go`. The compiler drops the statements it used to write after a return, a throw or a `break`: the closing `return` of each function and the `fallthrough` between switch cases.

## [1.17.0] - 2026-11-15

Email attachments, and Tern UI that fits phones better. No upgrade steps.

### Added

- Email attachments: `Message.Attach` adds a file, and `Message.Inline` adds an image the HTML shows with `cid:`. Names keep their accents and lose directories and line breaks. Content types are guessed when not set, and messages over 25 MB (`mail.MaxSize`) are refused with an error.
- `Alert` takes an `action` snippet: a button at the end of the alert, centered on its text, or under the text when the alert is narrow.
- `Sidebar` takes a `user` (name, email, image) and shows it at the bottom with an avatar and a sign-out button, which posts to `signOut` (`/logout` unless set; `false` leaves it out). Collapsed, it shows the avatar. The button's label is `tern.ui.sidebar.signOut`.

### Fixed

- Live components across several processes: a process shutting down, as during a deploy, could leave its visitors counted by the others for 30 seconds. A heartbeat sent just before the goodbye could arrive after it; the process now stops its heartbeat and waits for counts already on their way before saying goodbye.
- `Sidebar`: on phones, the bar with the menu button keeps its height on short pages instead of stretching, and the page takes the rest of the screen. The account row sits at the bottom of the navigation sheet, as in the sidebar.
- Dialogs taller than the screen, as on a phone, scroll inside, so their buttons stay reachable. Sheets, menus and the sidebar use the visible height on phones (`dvh`), so the browser's toolbar no longer hides their bottom, and sheets no longer reach under the scrollbar.
- `Tabs` with more tabs than fit scroll sideways instead of widening the page.
- Two-step setup fits a 320 px screen: the code boxes of `InputOTP` shrink when the line is narrow, and a `Field` or `Card` is never wider than where it sits.
- `tern dev` generates code before starting Vite, so a new app's first run no longer fails Vite's dependency scan on `./$forms`; components with `<script lang="go">` no longer fail it either.
- `Tabs`, `Menubar`, `MenuList`, `NavigationMenu`, `Slider` and `ToggleGroup` no longer log Svelte's `binding_property_non_reactive` warning.
- Grids in the SaaS template and the examples no longer force columns wider than a phone screen.
- Account lists (devices, passkeys, members, invitations, linked accounts) no longer squeeze names one letter per line on phones. When the text would get narrower than 12rem, the buttons move to a line of their own, and a badge goes under the name instead of breaking it. In a `Card`, the list drops its own border, and cards have 1rem of padding on phones.

## [1.16.1] - 2026-11-15

### Fixed

- Release builds keep `backdrop-filter` when a rule also sets `-webkit-backdrop-filter`. Vite's CSS minifier dropped the standard property, so blurred headers lost their blur in Chrome and Firefox, and looked different from `tern dev`.

## [1.16.0] - 2026-11-12

Secure by default, and typed SQL. This release turns on protections that apps had to remember before, so upgrading takes a few steps:

1. Run `go tool tern fix access`. Routes with server code now say who may use them, and the build stops at one that doesn't; the command marks each such route `kit.Public`, as it was. Then tighten the ones that should be: `kit.SignedIn`, or `kit.Permission("…")`.
2. If a route uses `kit.SignedIn`, give the app the check: `acc.Guard()` with `accounts`, or `kit.WithSignedIn`. With `kit.Permission`, also `policy.Guard()`.
3. Pages now get a Content-Security-Policy. If they load scripts, frames or connections from other origins, such as analytics, allow them with `kit.WithCSPSources`; `tern dev` shows what's blocked.
4. `storage.Serve` needs `ServeOptions.Signer`, or `Public: true` for files anyone may see.
5. Behind a reverse proxy, name it with `kit.WithTrustedProxies`, so the new rate limit tells clients apart; the app warns until you do.

### Added

- **`tern doctor`** ([docs/deployment.md](docs/deployment.md#before-you-deploy-tern-doctor)) checks a project before a deploy: Go and Node, the Go module's and npm package's versions, code generation, native rendering's fallbacks, the migrations, the target's environment against `.env.example`, HTTPS, security headers and uncommitted changes. It exits 1 when a check fails.
- **Typed SQL** ([ADR 0028](docs/adr/0028-typed-sql.md), [docs/sql.md](docs/sql.md)): queries in `queries/*.sql`, named with `-- name: LinksOf :many`, become typed Go functions in `queries/queries.gen.go`. Parameters are named (`:user_id`) and always bound; their types and the rows' come from the schema the migrations build, checked in a scratch SQLite database at build time, so a renamed column fails `tern check` at every query that used it. The same queries run on SQLite and PostgreSQL. The SaaS starter template keeps its projects this way.
- **Migration checks:** `tern migrate check` and `tern doctor` find migrations that fail or break the app during a deploy: a `NOT NULL` column without a default, dropped or renamed tables and columns, changes to every row, and type changes that lock a PostgreSQL table. A SQLite app's migrations run up, down and up again in a scratch database. `-- safe: <why>` acknowledges a statement; `migrate.Check` runs the checks from Go.
- **`settings`**: an app's settings read from the environment into a struct by `env` tags, with defaults, required settings and minimum lengths; every missing or invalid one is reported at once when the app starts. `settings.Secret` never shows its value in `fmt`, `slog` or JSON.
- **`sealed`**: encrypted columns for personal data, `sealed.String` and `sealed.Bytes`, with AES-256-GCM, rotating keys, `sealed.Blind` hashes to find rows by a value, and `sealed.AllowPlain` for columns being encrypted. Typed SQL can use them.
- **`safehttp`**: an HTTP client for addresses users give, which only connects to public addresses, checked on the address dialed, and limits redirects, ports, time and response size. The `images` plugin and OIDC's client metadata use it.
- **Uploads without photo metadata:** `storage.Upload.Save` removes EXIF (with GPS coordinates), XMP, IPTC and comments from JPEG and PNG images, leaving the pixels as they are; `ReceiveOptions.KeepMetadata` keeps them.
- **Operations in the admin panel** ([docs/admin.md](docs/admin.md#operations)): `acc.UsersAdmin()` and `acc.AuditAdmin()` for accounts and their audit log, `queue.Admin()` for background jobs with Retry, and `admin.Errors(reporter)` for error reports grouped by cause.
- **Actions on records** in the admin panel: `admin.Action` and `admin.DangerAction` add buttons to each record's page that run Go code.
- `acc.SignOutUser` ends every session of an account.
- Shelf's admin panel has its users, audit log and errors.
- The Tern vs SvelteKit benchmark in CI compares each run on `main` with the last one, Tern's binary size included, and warns when Tern is more than 10% slower.

### Changed

- **Secure by default** ([ADR 0027](docs/adr/0027-secure-by-default.md), [docs/security.md](docs/security.md)). These change what a running app sends; each has an option to restore the old behaviour.
  - Every response carries the security headers `plugins/secure` used to add: `X-Frame-Options: DENY`, a strict `Referrer-Policy`, a `Permissions-Policy` that turns off the camera, microphone and location, and `Cross-Origin-Opener-Policy: same-origin`. `plugins/secure` now changes them; `kit.WithoutSecurityHeaders()` drops them.
  - Every page is sent a strict `Content-Security-Policy`: only the app's own scripts run, and inline scripts with the request's nonce, which Tern now also puts on inline scripts in `<svelte:head>`. Svelte's own inline event handler (`this.__e=event`) is allowed by its hash, and apps with Go components in the browser get `'wasm-unsafe-eval'`. `kit.WithCSPSources` allows more origins, such as an analytics script; `kit.WithoutContentSecurityPolicy()` sends none. Under `tern dev`, the overlay shows what the policy blocked and the line that allows it.
  - **Routes are closed by default.** A route with server code declares who may use it, `var Access = kit.Public`, `kit.SignedIn` or `kit.Permission("…")`, and code generation stops at one that doesn't. `SignedIn` and `Permission` apply to the directories below too; Tern checks them before the loads, actions and endpoints run, redirecting pages to sign in and answering 401 from endpoints, and never serves such a route from the page cache. `acc.Guard()` and `policy.Guard()` (or `kit.WithSignedIn` and `kit.WithPermissions`) are the checks. **To upgrade, run `go tool tern fix access`**, which marks each route without a rule `kit.Public`, as it was, then tighten the ones that should be.
  - Form actions and other state-changing requests are limited to 120 a minute per client, in bursts of 60; a client over the limit gets 429 with `Retry-After`. Loopback clients aren't limited, and the app warns when requests come through a proxy `kit.WithTrustedProxies` doesn't name. Adding `plugins/ratelimit` replaces the limit; `kit.WithoutRateLimit()` removes it.
- `tern routes` shows who may use each route, and the MCP server's `new_route` tool asks, defaulting to signed-in users.
- The examples and starter templates declare who may use each route; their signed-in areas use `kit.SignedIn`.
- `storage.Serve` needs `ServeOptions.Signer` or `Public: true`: files are private unless the app says otherwise.
- The `images` plugin fetches originals only from public addresses by default; pass an `HTTPClient` for originals on a private network.
- `tern doctor` checks for options that turn protections off, and says what each costs, instead of checking for `plugins/secure`.
- `tern doctor` looks for known vulnerabilities: govulncheck, built in, on the Go modules and Go version, failing for those the app's code reaches, and `npm audit` or `pnpm audit` on the npm packages, warning for high and critical advisories. `-offline` skips them. Tern's own CI runs both.
- **Smaller binaries with native rendering.** The compiled renderer's function descriptors are static data instead of code that runs at startup, modules' state starts out with a loop instead of one assignment per variable, and a binary without the JavaScript engine leaves out the server bundle it no longer needs. The dashboard example's binary goes from 38.9 to 37.4 MB, and starts faster.

### Fixed

- The SaaS starter template's default app name, used for passkeys and as the email sender, was the literal text `{{.Name}}`.
- **Native rendering:** a `var` declared in a loop or block at a module's top level no longer crashes the compiler; `\p{ID_Start}` and `\p{ID_Continue}` work in regular expressions; and a sticky or global regular expression after non-ASCII text starts where `lastIndex` says, where it started too early before.

## [1.15.0] - 2026-11-12

### Added

- **Admin screens** ([ADR 0024](docs/adr/0024-admin-screens.md), [docs/admin.md](docs/admin.md)): the `admin` package generates screens to manage an app's data from Go structs.
  - For each kind of record, a list with search, filters, sorting and pages, and a form to create, edit and delete one, checked against the struct's `validate` tags and its `Validate` method.
  - `admin.NewTable` keeps records in a SQLite or PostgreSQL table; `admin.Store` is for data kept elsewhere.
  - The `admin` tag marks keys, listed, searchable and filtered fields, read-only fields, references to other resources, and integers that hold times.
  - Tern UI's `Admin` component renders them, in a route of the app's own, so they work without JavaScript.
- Shelf, the tutorial's app, has admin screens for its links and accounts.
- **`tern add`** ([guide](docs/guide.md#plugins)): adds plugins to the app's `main.go`, by name or any Go package with a plugin, keeping its formatting and comments; it gets the module when it isn't Tern's own. **tern.land/plugins** lists Tern's plugins and the community's, from `plugins/registry.json`, where a test checks that every entry compiles.
- **Editors** ([docs/editors.md](docs/editors.md)): `tern lsp` is a language server that goes from a page's `data` to its Go load and back, finds routes as workspace symbols, and shows `tern check`'s errors when files are saved. Extensions for VS Code (with a Routes view) and Zed start it; Neovim and Helix can too.
- **Collaboration in live components** ([docs/live-components.md](docs/live-components.md#collaboration)): `goscript.Room` shows who is looking at the same thing, each with state of their own, such as which field they're in; `goscript.Docs` is a shared record that people change together, merged field by field, loaded and saved through functions of the app's own. Both work across server processes through the broker, and `tern check` types them in the markup.
- The goscript example has a shared note.
- **Feature flags** ([docs/flags.md](docs/flags.md)): the `flags` package turns features on for some users first, decided on the server: a kill switch, users and teams who always get a feature, and a rollout to a share of users, teams or visitors that keeps everyone who had it as it grows. Flags live in the database and are read from memory; `f.Admin()` adds a screen for them to the admin panel, and the dev tools show which flags each page checked.
- Shelf has a `search` flag, on for everyone, and a screen for its flags.
- **Search** ([ADR 0025](docs/adr/0025-search.md), [docs/search.md](docs/search.md)): the `search` package indexes an app's data in SQLite (FTS5), PostgreSQL (`tsvector`) or memory, and finds it as people type: words match as prefixes, without case or accents, within a scope such as one user's documents. Hits come with snippets that mark the matches, as text rather than HTML.
- **`SearchBox` and `Highlight` in Tern UI:** results as the user types, with keyboard navigation and a hotkey, and a results page that works without JavaScript.
- `admin.AfterSave` and `admin.AfterDelete`, to keep a search index or a cache in step with what admins change.
- Shelf searches each user's links.
- **Streaming endpoints** ([guide](docs/guide.md#streaming-endpoints)): `func POST(ctx *kit.Ctx, in Ask, out *kit.Stream[Delta]) error` sends values as they come, such as a model's reply as it's written, as server-sent events. `$api`'s `stream` reads them as a typed async iterator, and throws the server's error as an `ApiError`. Leaving the loop stops the endpoint. The OpenAPI document describes them.
- **Dev tools in `tern dev`** ([docs/dev-tools.md](docs/dev-tools.md)): a button on every page opens a panel with the route, its files at the line of each load, the data each load returned, and each request's spans and logs. Errors from the server, the browser and the build open over the page, with the app's frames, the source around each and a button that opens it in your editor (`TERN_EDITOR`, or Zed, Cursor or VS Code).

### Changed

- **Native renders allocate less:** strings and numbers become values from slabs rather than one box each, on the paths that make most of them (HTML, page data, string helpers). The 100-row table renders with 40% fewer allocations (5,501 to 3,285) and 5% faster (268 to 254 µs).

## [1.14.0] - 2026-11-12

### Added

- **Apps for assistants** ([ADR 0023](docs/adr/0023-apps-over-mcp.md), [docs/mcp-server.md](docs/mcp-server.md)): the `mcp` package serves an app's tools to AI assistants over MCP, at `/mcp`.
  - Tools are Go functions with typed arguments, whose `json` names, `description` tags and `validate` rules become their schema and are checked before they run. They run as the signed-in user.
  - It speaks MCP 2026-07-28 and the 2025 versions on one endpoint, without sessions.
  - With `plugins/oidc`, users approve each assistant on the app's consent screen, and tokens are bound to the MCP server.
- **`plugins/oidc`:** Client ID Metadata Documents (`ClientMetadataDocuments`), so clients such as assistants register themselves, fetched with protection against server-side request forgery. Resource indicators (RFC 8707), with `AccessToken.For` to check a token's audience. Authorization server metadata at `/.well-known/oauth-authorization-server` (RFC 8414).
- `kit.ValidateInput` and `Ctx.UserError`, for code that answers requests its own way.
- **A tutorial** on tern.land that builds a complete app, one step per page: a reading list with a database, validated forms, accounts, tests and a deploy. The finished app is [examples/shelf](examples/shelf).

### Fixed

- **Security:** `plugins/oidc` skipped the consent screen for an app that asked for no scopes, since "every requested scope was approved" was true of none. Consent is now always needed once per app, unless it's `Trusted`.
- `npm test` in a new project works before its first build: it runs `tern build`, which the tests need to render pages, instead of `tern gen`.

## [1.13.0] - 2026-11-12

### Added

- **Smaller binaries:** when every page compiles to Go, `tern build` leaves the JavaScript engine out, about a tenth of the binary. `TERN_KEEP_ENGINE=1` keeps it.
- **Emails render natively,** as pages do, with the engine as the fallback. Live components already did, within their pages.

### Fixed

- Error groups are listed most recent first on Windows too, where two reports moments apart could get the same time.

## [1.12.0] - 2026-11-12

### Added

- **Rendering on demand** ([ADR 0021](docs/adr/0021-rendering-on-demand.md), [docs/caching.md](docs/caching.md)):
  - **Pages:** `const Revalidate = 300` renders a page on its first request and serves it from the cache, rendering it again in the background once it's stale. Cached pages are rendered without the visitor's cookies, so nothing personal can be cached.
  - **Tags:** `c.Tag` names the data a page used, and `c.Revalidate(tags...)` refreshes everything that used it, in every process.
  - **The `cache` package:** in memory, on disk or in Redis (`cache/redis`, with no dependency), with tags, stale-while-revalidate and one call per key at a time. `cache.Get` keeps load results in `c.Cache()`.
  - **Cache headers:** `const CacheControl` sets `Cache-Control` for a route's pages and data, for CDNs.
  - **No JavaScript:** `const CSR = false` sends a page without scripts.

## [1.11.0] - 2026-11-12

### Added

- **Teams in `accounts`** ([ADR 0019](docs/adr/0019-teams.md), [docs/accounts.md](docs/accounts.md#teams)):
  - **Teams:** users make teams, belong to several and switch between them. Each session remembers the current one: `accounts.CurrentTeam` and `acc.RequireTeam`.
  - **Invitations by email:** only the invited address can accept, and accepting verifies it.
  - **Roles:** owner, admin and member are built in, with fixed rules, and a team never loses its last owner. Apps add roles of their own and check them with `rbac` through `accounts.TeamRoles`.
  - **The app's data:** `Options.OnDeleteTeam` deletes it before a team goes.
- **An audit log in `accounts`:** sign-ins and failed ones, password, email and two-step changes, passkeys, sessions, and team and member events, with the IP and device. Users see their own (`acc.Activity`), team admins their team's (`acc.TeamActivity`), and support tools anyone's (`acc.AuditEntries`). Apps add events with `acc.Audit`.
- **Team screens in Tern UI:** `NewTeam`, `TeamSwitcher`, `TeamMembers`, `TeamInvitations`, `TeamSettings`, `AcceptInvitation` and `ActivityLog`.
- **The saas template has teams:** everyone gets a team at sign-up, projects belong to the team, and `/settings/team` has the members, invitations and the team's activity. The security page shows the user's own activity, and the dashboard counts members.
- **Billing with Stripe** ([ADR 0020](docs/adr/0020-billing.md), [docs/billing.md](docs/billing.md)):
  - **Plans in Go**, with Stripe's prices, trials, seats per member, limits and features.
  - **Subscribing:** `b.Checkout` starts Stripe Checkout, and `b.Portal` opens the customer portal.
  - **Webhooks:** verified, recorded once, and processed as jobs that fetch the subscription from Stripe, so repeated, late and out-of-order events are safe.
  - **Limits:** `b.Check` and `b.Has` check a plan's limits and features in loads and actions, with messages for forms and a 402 for endpoints.
  - **Screens:** Tern UI's `PricingTable` and `BillingSettings`.
- **The saas template bills teams:** a free plan with limits and a per-member Pro plan with a trial, a `/pricing` page, `/settings/billing` with the usage, and seats kept in step with members. Without Stripe's key, every team is on the free plan.
- `kittest.Client.Browser` returns a second client of the same app, with no cookies of its own.

### Fixed

- Link buttons in Tern UI's sign-in and account cards kept the cards' link color, so their text was hard to read.
- `scripts/test-template.sh` no longer stops the shell that runs it when a step fails before the server starts.

### Changed

- `accounts.Migrate` creates the teams and audit tables, and adds a `team_id` column to `tern_sessions`.

## [1.10.0] - 2026-11-11

### Added

- **Tracing** ([ADR 0017](docs/adr/0017-tracing.md), [docs/tracing.md](docs/tracing.md)):
  - **Spans:** the `tracing` package records requests as trees of timed spans and exports them over OTLP to any OpenTelemetry backend.
  - **kit:** `kit.WithTracer` makes kit trace each request, with spans for its loads, actions, endpoints and server render, and it continues a trusted `traceparent`.
  - **HTTP and SQL:** `tracing.Transport` traces outgoing HTTP requests and passes the trace on. `tracing.OpenDB` traces SQL queries.
  - **Jobs:** a job runs in the trace it was queued in.
  - **Logs:** records logged inside a span carry its trace and span IDs.
  - **Sampling:** `TERN_TRACE_SAMPLE` keeps a fraction of traces.
- `tern dev` traces every request and shows each one's spans as a waterfall in the log view.
- **Error reports** ([ADR 0018](docs/adr/0018-error-reports.md), [docs/errors.md](docs/errors.md)):
  - **What's reported:** unexpected errors and panics from loads, actions, endpoints, hooks, live components and jobs, plus uncaught errors and unhandled rejections in the browser.
  - **Grouped by cause** and rate-limited, with the stack, request, route, trace, release and user.
  - **Sent to Sentry** or any service that takes its protocol.
  - **Wiring:** `kit.WithReporter` turns it on. `report.WithStack` and `report.Errorf` give returned errors a stack.
  - **In dev:** `tern dev`'s log view lists the groups.
- **Testing** ([docs/testing.md](docs/testing.md)):
  - **Loads and actions:** `kit/kittest` calls loads, actions and endpoints from Go tests, with a request made of options (path, form, JSON, route parameters, layout data) and the app's hooks run. Helpers read redirects, failures and statuses.
  - **A database per test:** `kittest.SQLite` gives each test its own in-memory database, migrated.
  - **Pages:** `kittest.NewClient` runs the whole app and queries its HTML with CSS selectors.
  - **Signed-in users:** `accounts.ActAs` makes a user the signed-in one for a request.
  - **Building blocks:** `kit.App.NewCtx` makes a request's Ctx, which kittest builds on.
- New projects come with tests: Go tests of their pages (`npm test`), and Playwright set up with a browser test of the home page (`npm run test:e2e`).

### Changed

- The `tern_jobs` table has a `trace` column, which `Migrate` adds to existing databases.

## [1.9.0] - 2026-11-11

### Added

- **Logging** ([ADR 0014](docs/adr/0014-logging.md), [docs/logging.md](docs/logging.md)). `logging.New` returns a `*slog.Logger` with these features:
  - Request context: kit gives every request an ID, kept from a trusted `X-Request-Id` or made new, and returns it as `X-Request-Id`. Records logged with the request's context include it, plus `trace_id` and `span_id` from a trusted `traceparent`.
  - `c.Logger()` binds the ID and the route; `c.LogWith` and `logging.With` add attributes of your own.
  - Passwords, tokens, keys, cookies and other secrets are redacted by key, including in headers and URLs, and `logging.Secret` always is.
  - Optional sampling of floods.
  - `TERN_LOG_LEVEL` and `TERN_LOG_FORMAT`.
- Logging sinks that ship records in batches with retries, without blocking: `logging/otlp` (OpenTelemetry over HTTP), `logging/loki`, `logging/datadog` and `logging/file` (JSON lines, rotated). A sink of your own is one method.
- **HTTPS without a proxy:** `kit.WithAutoTLS`, or `TERN_TLS_DOMAINS`, serves HTTPS with certificates from Let's Encrypt, which the app gets and renews itself, and redirects plain HTTP. `kit.WithTLS` takes certificates of your own. HTTP/2 is offered in both cases.
- **Security signals** ([ADR 0015](docs/adr/0015-security-signals.md), [docs/signals.md](docs/signals.md)): `plugins/signals` scores how automated each request looks, with reasons, from:
  - the JA4 TLS fingerprint, an HTTP/2 fingerprint and the order of the headers;
  - how the headers fit the browser the User-Agent claims;
  - an optional client check in the browser: a proof of work and three automation tells.
  It also gives each browser a device ID. `signals.Of(c)` returns them, `Options.Block` refuses scripted form posts, and `signals.Key` makes rate limits per client.
- `accounts`: `Options.NotifyNewDevices` emails users about sign-ins from a device their account hadn't been used on, and `OnNewDevice` is called then.
- kit plugins can wrap connections (`Setup.WrapConn`), see TLS ClientHellos (`Setup.OnClientHello`) and add to a connection's context (`Setup.ConnContext`). `kit.IsHTTPS` and `kit.FromTrustedProxy` are exported.
- **`tern deploy`** ([ADR 0016](docs/adr/0016-tern-deploy.md), [docs/deployment.md](docs/deployment.md#tern-deploy)) deploys to targets named in `tern.json`:
  - `ssh` puts the app on a Linux server under systemd, creating its user and unit, and serves HTTPS itself when the target has domains. Restarts have zero downtime: the new release starts next to the old one on the same port, and the old one stops only once the new one is ready. Releases are kept for `-rollback`, and `-releases` and `-logs` work too.
  - `fly` deploys to Fly.io.
  - `container` builds and pushes an image, then runs the platform's deploy command.
  - Any other provider runs a `tern-deploy-<name>` program with the deployment as JSON.
- kit tells systemd when the app is ready and when it stops (`Type=notify`), and with `TERN_REUSEPORT=1` listens with SO_REUSEPORT, so two releases can share a port.
- `tern build` cross-compiles apps that prerender pages: with GOOS or GOARCH set, it prerenders with a binary for the machine it runs on.
- `tern dev` has a live log view at `/__tern/dev/logs`: the app's records and the requests it serves, filterable by level, text and request.

### Changed

- kit adds the request's attributes to records from loggers it didn't make, and flushes the logger's sinks on shutdown. The saas template and the examples log with `logging.New`.

### Fixed

- `tern dev` serves files from the workspace's `node_modules`, such as fonts from `@fontsource`, in pnpm and npm workspaces. Tern's Vite plugin allowed only the app's own folder.
- `tern dev` no longer shows pages unstyled on their first paint. Vite delivers stylesheets as JavaScript after the HTML; the dev server now puts the CSS of the page's components in the server-rendered HTML, and the client drops that copy once Vite's styles, which hot-reload, are in place.
- Scroll positions: a page opened in a new history entry, from a link elsewhere or the address bar, starts at the top instead of at a position saved for an earlier page. Moving between pages jumps there at once, even where the CSS sets `scroll-behavior: smooth`: the animation used to stop partway as the new page rendered.

## [1.8.0] - 2026-11-11

### Added

- **A full app to start from.** `tern new -template saas`, or "full" when `tern new` and `npm create tern` ask, creates an app with accounts built: sign-up, email verification, password resets, passkeys, two-step sign-in, and sign-in with GitHub or Google when their keys are set. It has a landing page, a dashboard with a getting-started checklist, projects as an example of per-user data in SQLite with a migration, settings for the profile, email address and password, and a security page for two-step sign-in, passkeys, devices and connected accounts. Emails go through SMTP in background jobs, or to the log, link included, in development. The bare templates are as before.
- `tern dev` reads a `.env` file into the app's environment; variables already set win over it.

### Changed

- **Native rendering, phase 2** ([ADR 0013](docs/adr/0013-native-rendering-phase-2.md)): an uncached render of the benchmark's 100-row table takes 272 µs, from 352 µs in v1.7.0, and allocates 352 KB, from 573 KB.
  - Page data reaches native renders as the loads' Go values, made into the same JavaScript values `JSON.parse` would make, without the JSON. Don't change what a load returns after it returns.
  - Svelte's `Renderer.push` and `#collect_content`, and its `attr`, `to_class`, `attr_class`, `stringify` and `ensure_array_like` helpers, run as Go. Each is used only while Svelte's source is the one it was written against, and is checked against Node.
  - The document is written in one pooled buffer instead of being copied at each step.

### Fixed

- Native rendering: String objects have their index properties, so `Object.keys('ab')` is `['0', '1']`.

## [1.7.0] - 2026-11-11

### Added

- **Two-step sign-in** in `accounts`: codes from an authenticator app (TOTP) after the password, with recovery codes. `SetUpTwoStep` returns a QR code, `ConfirmTwoStep` turns it on, `SignIn` returns `ErrTwoStepRequired` and `CompleteSignIn` takes the code. Tern UI's `TwoStep` and `TwoStepCode` blocks show it.
- **Sign in with GitHub, Google or OpenID Connect into `accounts`:** `plugins/oauth` takes `Accounts: acc` in place of `OnLogin`. A provider's sign-in joins the account with the same verified email, or creates one, or connects to the signed-in user; `acc.Identities` and `acc.Unlink` manage them, and Tern UI's `LinkedAccounts` shows them. `acc.SignInWith` does it for any provider.
- `acc.RequestEmailChange` changes a user's email address once they open a link sent to the new one, and tells the old one.
- `accounts` limits attempts per account and per IP, on by default: sign-ins, sign-ups, emails, passkey sign-ins and two-step codes. Past a limit, methods return `ErrTooManyAttempts`; `Options.NoRateLimits` turns them off, for tests.
- A Benchmarks workflow: every push and pull request renders the benchmark app's pages at the commit before and at the new one, and fails on a significant slowdown of more than 10%. Pushes to `main` also run the comparison with SvelteKit.
- `tern routes -json` prints the routes as JSON: pattern, directory, kind, whether it has a load, and its layouts.
- `tern dev` says which routes were added and removed when route directories change.

### Changed

- Page data, action results, typed endpoint output and live component state are encoded by Tern's own JSON encoder: byte for byte what encoding/json writes, with nil slices as `[]`, about 6× faster, without copying the data first. An uncached render of the benchmark's 100-row table takes 17% less time.
- `tern build` compiles the main package, which holds the native renderer, without inlining: the dashboard example's binary is 11% smaller (45 → 40 MB) and builds faster, with renders as fast as before.
- Native rendering builds the page data's objects at their final shape, and property reads that miss their cache no longer allocate.

### Fixed

- Tern UI's `SignIn` said a sign-in had failed when the user cancelled it at the provider: it now matches `plugins/oauth`'s `denied` code.
- Tern UI's `Form` hid the server's error on a field that lost focus without being changed, and two submits in a row raced each other: now the newest submit aborts the older one.

## [1.6.0] - 2026-11-11

### Added

- **User accounts.** The new `accounts` package signs users up and in with a password or a passkey, and keeps their accounts in your database (SQLite or PostgreSQL). See [docs/accounts.md](docs/accounts.md) and [ADR 0012](docs/adr/0012-accounts.md).
  - Email verification and password reset links, sent with `accounts.SendWith(mailer, queue)` or your own `Send`, in the user's language.
  - Sessions in the database: `acc.Sessions` lists the devices a user is signed in on, and `acc.Revoke` and `acc.SignOutOthers` sign them out. Changing or resetting a password signs out the others.
  - Passkeys (WebAuthn, ES256, EdDSA and RS256): `registerPasskey()` and `signInWithPasskey()` from `@ternkit/tern`, over endpoints the plugin mounts.
  - Passwords hashed with argon2id. bcrypt hashes from another system still work and are rehashed at the next sign-in.
  - `accounts.Current(ctx)` and `acc.Require(ctx)` in loads and actions. `accounts.FormError` turns a wrong password or a taken email into a form error.
  - Tern UI blocks for each screen: `ForgotPassword`, `ResetPassword`, `Devices` and `Passkeys`, and a passkey button on `SignIn`.
  - [examples/accounts](examples/accounts) runs every flow, passkeys included, in browser tests.
- **Tern's own texts through `src/locales`.** Tern UI's labels and the validation messages are messages with keys starting with `tern.`, with English built in. Translate them in your locale files like your own messages; what a locale leaves out stays English. `kit.FormAction` and `validate()` translate validation messages for the request's locale, so the server and the browser agree. The guide lists every key.
- Native rendering compiles everything that was left to the JavaScript engine: dynamic `import()`, BigInt, async generators, `for await` and `new.target`. It also has every built-in QuickJS has: `Object.groupBy` and `Map.groupBy`, the Set methods, iterator helpers and `Iterator`, `WeakRef` and `FinalizationRegistry`, `Array.prototype.copyWithin`, `String.prototype.isWellFormed` and `toWellFormed`, `Symbol.keyFor`, `escape` and `unescape`, and the RegExp `d` (match indices) and `v` flags. No example leaves anything to the engine.

### Changed

- A nil Go slice is sent as `[]` instead of `null` in load data, action results, deferred values, typed endpoint output and live component state, so slices are typed `T[]` instead of `T[] | null`.
- `Combobox`, `SelectMenu`, `DatePicker`, `Slider`, `Switch`, `Toggle` and `ToggleGroup` are checked as the user changes them inside a `Form`, like inputs.
- A page whose render throws an error that the JavaScript engine throws too keeps rendering natively. Only a page native rendering can't do goes to the engine from then on.
- Renders are faster: the benchmark table renders in 259 µs, from 320. The page data is only searched for deferred values when it has some, and native renders return their result without encoding it as JSON.

## [1.5.0] - 2026-11-11

### Added

- **Native server rendering.** `tern build` compiles the server renderer (your components, Tern's runtime, Svelte's server runtime and libraries) to Go, so pages render without the JavaScript engine: the benchmark app's 100-row table renders in 0.3 ms instead of 2.9 ms, and serves 12× more uncached requests per second, more than SvelteKit on ten Node processes. Renders run in parallel on every core.
  - The HTML is byte for byte what the JavaScript engine renders. What the compiler doesn't support (async generators, `for await`, dynamic `import()`, BigInt) is listed in `.tern/native/report.txt`; pages that use it, and any page whose native render fails, render with the engine as before.
  - `TERN_NATIVE_VERIFY=1` renders every page both ways, serves the engine's HTML and logs differences. `TERN_NATIVE=0`, `"native": false` in `tern.json` or `kit.WithoutNativeSSR()` turn it off.
  - Add `tern_native.gen.go` to `.gitignore`: it is generated by every build.

### Changed

- Server rendering reuses the page data it parsed instead of copying it, in the browser and the JavaScript engine too.
- `kit.WithSSRWorkers` defaults to one worker per CPU when pages render natively. The JavaScript engine still uses at most 4.

## [1.4.0] - 2026-11-10

### Added

- **Form validation from Go struct tags.** `kit.FormAction` decodes a post into a struct and checks `validate:"required,min=3,email,…"` before the action runs, failing with a `kit.Invalid` of errors by field and the posted values (never passwords). `tern gen` writes the same rules to `./$forms`, `validate()` from `@ternkit/tern` checks them in the browser with the same messages, and Tern UI's new `Form` checks them as the user types and shows each error on its `Field` by `name`. `kit.FieldError` and `kit.FormError` fail with a message on a field or on the whole form. Shared test cases keep Go and TypeScript in step.
- **The complete Tern UI.**
  - Overlays: `Popover`, `HoverCard`, `AlertDialog`, `Sheet`, `Drawer`, `ContextMenu` and `Menubar`. Menus gain submenus, checkbox and radio items, shortcuts and labelled groups.
  - Inputs: `Combobox` (with server search), `SelectMenu`, `Command` (and a ⌘K palette), `Calendar`, `DatePicker` (with ranges), `Slider` (with ranges), `PasswordInput`, `InputOTP`, `Toggle`, `ToggleGroup`, `InputGroup`, `ButtonGroup` and `Label`.
  - Layout and data: `Sidebar`, `NavigationMenu`, `Breadcrumb`, `Pagination`, `DataTable`, `Table`, `Resizable`, `Carousel`, `Collapsible`, `ScrollArea`, `AspectRatio`, `Empty` and `Item`.
  - Charts: `LineChart`, `AreaChart`, `BarChart`, `DonutChart`, `Stat` and `Sparkline`, with a palette validated for color blindness (`--tern-chart-1` to `--tern-chart-8`), values read from the keyboard, and a table view.
  - Blocks: `SignIn` (OAuth providers and a password form), `SignUp` and `ConsentScreen`.
- **`tern ui add <Component>`** copies Tern UI components, and the helpers they use, into `src/lib/ui` to change them; `tern ui list` lists them. The MCP server has it as `ui_add`.
- **`npm create tern@latest`** (the new `create-tern` package) runs the matching `tern new`. `tern new` without a directory asks where to create the project, which template to use, whether to style it with Tern UI, and whether to create a git repository and run `npm install`; `-ui`, `-git` and `-install` do the same without questions, and flags may follow the directory.
- **`examples/analytics`:** a self-hosted, privacy-friendly web analytics app. A cookie-free tracking script, a live dashboard with charts and tables, sign-in, hourly totals and pruning as jobs, a weekly email report, and a stats API, in one binary.
- `ctx.ClientIP()` and `kit.ClientIP(r)` return the client's address. `kit.WithTrustedProxies` names the reverse proxies whose `X-Forwarded-For` is believed, read from the right so clients can't spoof it. The rate limiting plugin uses it.
- `plugins/oidc`: `ConsentURL` sends users to a consent page of the app, and `ConsentRequest` returns what it shows, checked as the authorize endpoint checks it.
- The server renderer's `Intl.NumberFormat` supports `signDisplay` and `compactDisplay: 'long'`, matching Node's `en-US` output.
- The guide has recipes for signing in with a password and for validating forms.

### Changed

- Typed endpoints check `validate` tags on their input, as `kit.FormAction` does, and answer 400 when they fail. Inputs with such tags were accepted unchecked before.
- Tern UI's menus and tooltips open in the top layer and stay on screen, so containers with `overflow` no longer clip them. `Tooltip` takes `left` and `right` too.
- Once `kit.WithTrustedProxies` is set, `X-Forwarded-Proto` is only believed from those proxies.
- Compact numbers during server rendering round like browsers do (`12K`, not `12.3K`; `999,999` is `1M`).

### Fixed

- A `Field` in a stretched grid row no longer grows its label, so controls in a row line up.
- Two compiled `tern` binaries had been committed to the repository by accident; they are removed and ignored.
- The guide's hook example called `sessions.User`, which doesn't exist.

## [1.3.0] - 2026-11-10

### Added

- Live components are supported, with no flag: `<script lang="go" live>` runs a component's Go on the server. See [docs/live-components.md](docs/live-components.md).
  - **Concurrency:** each component runs on its own goroutine, so components run in parallel and a slow Func delays only its own. Work from other goroutines goes through `c.Do`, `c.Go` and `c.Every`.
  - **Funcs:** they may take a `context.Context` and return a value and an error. `goscript.Fail` errors reach the page; other errors and panics are logged and reported generically.
  - **In the markup:**
    - each Func has `.pending`, `.error`, `.optimistic(values, …)` and `.debounce(ms)`
    - `live` gives the connection state, bindings (`bind:value={live.bind.name}` for a State declared with `goscript.Bind`) and props
  - **Props and events:** `goscript.Props[T]` follows the parent's props without remounting, and `c.Emit` calls the parent's `on…` handlers.
  - **Access control:** `c.Reject` refuses a mount, such as for visitors who aren't signed in. It works during server rendering too.
  - **Updates and reconnects:**
    - changes go in one message per batch, with patches for lists and objects
    - pages reconnect with backoff, and `Bind` and `Restore` values survive reconnects and deploys
  - **Sharing across processes:** `goscript.Shared`, `goscript.Presence` and `goscript.Publish`/`Subscribe` reach every process through a broker, set with `kit.WithLiveBroker`. `realtime/pgbroker` is a broker on PostgreSQL LISTEN/NOTIFY.
  - **Limits:** `kit.WithLive` sets limits: instances per page, call rate, send buffer and ping interval.
  - **Testing:** `goscript/livetest` tests components in Go without a browser.
- `tern check` generates code and runs `svelte-check`, with the markup of Go components checked against types generated from their Go code. Starter templates' `npm run check` uses it.
- The status example's admin dashboard is a live component.
- `@ternkit/tern/ui`, a component library with Tern's own design, themeable with CSS custom properties, in light and dark mode. See [docs/ui.md](docs/ui.md).
  - **Components:** Button, Field with Input, Textarea and Select, Checkbox, RadioGroup, Switch, Dialog, Tabs, Menu, Tooltip, Accordion, toasts, Alert, Progress, Spinner, Card, Badge, Avatar, Skeleton, Separator and Kbd.
  - **Accessibility:** they follow the WAI-ARIA patterns and work with the keyboard, and `examples/ui` audits them with axe in CI.
- `tern mcp` serves the Model Context Protocol for AI coding tools. Its tools cover project information, routes and their types, live components, code generation, checks, tests, builds, scaffolding routes, live components and migrations, and Tern's docs for the version in use. New projects include a `.mcp.json`. See [docs/mcp.md](docs/mcp.md).

### Fixed

- Server rendering looped forever on some pages with two-way bindings: the minified server bundle was not strict mode, so a renamed block-level function could shadow a variable. The server and service worker bundles are now strict.

### Changed

- Plugins' hooks run before the app's own hooks, so app hooks can use sessions and other plugin state, as the guide's example does.
- `tern dev` rebuilds the server only when a live component's Go code changed, not on markup edits.
- Breaking, for the experimental Go component API:
  - `GlobalSignal.Get` no longer subscribes; read the signal `Show` or the new `Use` returns.
  - `goscript.MountLive` takes options.
  - `Effect` no longer runs during server rendering.

## [1.2.1] - 2026-11-10

### Changed

- `@ternkit/tern` is published to npm with [trusted publishing](https://docs.npmjs.com/trusted-publishers) and provenance; the release workflow holds no npm token.

## [1.2.0] - 2026-11-10

### Added

- Translated URL paths: `"$routes": {"projects": "projekte"}` in a locale file makes `/de/projekte` match `/lang.optional/projects`, and `route()` builds localized paths when given `lang`.
- Remote images: `<Image src="https://…" width height>` with `plugins/images`, which fetches images from allowed hosts, resizes them to the srcset's widths and caches them.
- `tern new -template blog|api`: a Markdown blog with prerendered posts and an RSS feed, or typed JSON endpoints with OpenAPI and a typed client. CI builds and runs every template.
- [Coming from SvelteKit](docs/migrating-from-sveltekit.md): a guide that maps SvelteKit's files, APIs and modules to Tern's.
- Experimental live Go components, `<script lang="go" live>`: the same `goscript` API running on the server over one WebSocket per page, server-rendered with real state per request (props and `Locals`), with `goscript.Global` state shared across visitors, `OnDestroy` and `Rendering`.
- Experimental `<script lang="go">` (`"experimental": {"goScript": true}` in `tern.json`): component logic in Go with runes (`goscript.State`, `Derived`, `Effect`, `Func`), compiled to one WebAssembly module per app, with build-time initial state for server rendering. See [docs/experimental-go-script.md](docs/experimental-go-script.md) for measurements and limits.
- Server rendering formats `Number.prototype.toLocaleString` and the `Date` locale methods like browsers (en-US), so their output hydrates.
- Typed endpoints: `func GET(ctx *kit.Ctx, in Query) (Out, error)` decodes the query, path parameters (`path:"id"`) or JSON body, runs an optional `Validate()`, and writes the output as JSON. `tern gen` writes an OpenAPI 3.1 document of them (served with `kit.WithOpenAPI`) and a typed client, `api('POST /api/projects', { body })` from `$api`, which throws `ApiError` on failure.
- File storage: the `storage` package stores files on disk or in S3-compatible buckets (SigV4, presigned URLs), receives uploads with size limits and content sniffing (`storage.Receive`), makes unguessable keys, and serves files with expiring signed links, range requests and safe headers (`storage.Serve`).
- `ctx.SetBodyLimit` raises the body limit for one request, such as an upload.
- Email: Svelte components in `src/emails` render on the server into a subject, HTML with the component's styles, and a plain-text version (`app.RenderEmail`). The `mail` package sends them over SMTP (STARTTLS or implicit TLS), with a `Log` transport for development and `mail.Job` for retries. Under `tern dev`, `/__tern/emails` previews every template with its `preview` props.
- `plugins/oauth`: sign in with GitHub, Google or any OpenID Connect provider, with PKCE, state and nonce in an encrypted cookie and verified ID tokens.
- `plugins/oidc`: an OAuth 2.0 authorization server and OpenID Connect provider with discovery, JWKS, consent, the authorization code flow with PKCE, refresh token rotation with reuse detection, client credentials, userinfo, revocation and introspection, RS256 JWT access tokens and `provider.Bearer` for APIs. Its state lives in a `MemoryStore` or a `SQLStore` (SQLite, PostgreSQL).
- `rbac`: roles, permissions with wildcards and included roles, `Require`, `Can` and a hook for whole sections.
- `Setup.Endpoint` (plugin routes with a `Ctx`, after hooks) and `Setup.AllowCrossOrigin`.
- [examples/status](examples/status): a self-hosted status page and uptime monitor (HTTP, TCP, DNS and certificate checks, a live dashboard, a public page with 90-day uptime, incidents, webhook, Slack, Discord and email notifications, and badges) built on migrations, jobs, realtime and sessions.
- Background jobs: the `jobs` package stores jobs in SQLite or PostgreSQL, runs them with retries, backoff, timeouts, delays, unique keys and transactional enqueueing, and runs cron and `@every` schedules once across instances. `q.Stats`, `q.List` and `q.Retry` support admin pages.
- Database migrations: the `migrate` package applies `<version>_<name>.sql` files in transactions on startup (`migrate.Plugin`), detects edited migrations, and supports `-- +down` sections. `tern migrate new <name>` creates a file.
- `Setup.OnStart` for plugins that start work with the server, and `App.Start` for custom servers. Start functions don't run while prerendering.
- Realtime: `ctx.EventStream` for server-sent events and `ctx.WebSocket` for WebSockets (same-origin by default), both ending cleanly on shutdown; the `realtime` package's `Hub` publishes to subscribers through a pluggable `Broker`; `stream()` and `socket()` from `@ternkit/tern` keep the latest message in reactive state and reconnect.
- Markdown pages: a `+page.md` route is rendered to HTML by `tern gen`, with its front matter's `title` and `description` in the page head.
- Content collections: the `content` package reads Markdown from `src/content` with typed YAML front matter, rendered with GitHub-flavored Markdown, heading IDs, footnotes and highlighted code. `src/content` is embedded in the binary; drafts show only under `tern dev`. `ctx.Content()` returns the directory.
- `Entries` may take a `ctx *kit.Ctx`, for example to list a collection's slugs.
- A render cache: server-rendered HTML is cached by the page's data and URL (32 MiB by default, `kit.WithSSRCache`), and concurrent renders of the same page are coalesced.
- Rendering VMs are replaced after 10,000 renders, which bounds memory held by libraries across renders.
- More web APIs while server rendering: `TextEncoder`, `TextDecoder`, `atob`, `btoa`, `crypto.getRandomValues`, `crypto.randomUUID`, `structuredClone`, `Event`, `CustomEvent`, `EventTarget`, `AbortController`, `AbortSignal`, `performance.now()`, and timers that never fire. `fetch` rejects with an explanation.
- A compatibility suite renders 23 popular libraries in Tern on every push and checks the HTML matches Node's.
- `tern({ ssrBrowserBuilds })` bundles a package's browser build for server rendering; `nanoid` uses it by default.

### Changed

- The server bundle resolves libraries without the `node` export condition, so they use portable builds instead of ones needing `Buffer` or `node:crypto`.
- Server rendering defaults to at most 4 workers (`kit.WithSSRWorkers` still overrides it). The VMs share a lock in the C runtime, so more workers rendered slower; uncached throughput is up by half.

### Fixed

- Under `tern dev`, the app's own WebSocket endpoints were proxied to Vite; only Vite's connection is now.
- Server rendering no longer leaks memory. The `URL` polyfill stored its state in a way QuickJS never frees, losing about 5 KB per render; Tern now ships its own `URL` and `URLSearchParams` and no longer depends on core-js.

## [1.1.0] - 2026-11-10

### Added

- Responsive images: `import hero from './hero.jpg?image'` encodes AVIF, WebP and fallback versions at several widths with sharp, and `<Image>` from `@ternkit/tern` renders them as a `<picture>` with width, height, `sizes` and lazy loading. `?w=400,800&image` picks the widths.
- Translations: JSON message files in `src/locales`, `t()` with typed keys and ICU plurals and selects in components, `ctx.Locale()` and `ctx.T()` in Go, locale detection from a `lang` parameter, the `locale` cookie or `Accept-Language`, `setLocale()` to switch without a reload, and `%tern.lang%` in `app.html`. The browser loads only the current locale's messages.
- More built-in plugins: `plugins/sessions` (encrypted cookie sessions with flash messages and secret rotation), `plugins/metrics` (Prometheus metrics labeled by route pattern), `plugins/ratelimit` (per-client token buckets) and `plugins/cors`.
- Service workers: `src/service-worker.ts` is built to `/service-worker.js` after prerendering and registered in production. The `$service-worker` module lists the build's assets, static files and prerendered pages, with a version for cache names. `serviceWorker.register` in `tern.json` turns automatic registration off.
- `Setup.TrustOrigin` for plugins that allow cross-site requests.

### Changed

- `ctx.SetCookie` replaces a cookie set earlier in the same request instead of sending both.

## [1.0.0] - 2026-11-09

Tern 1.0 is stable: the APIs described in [docs/stability.md](docs/stability.md) follow semantic versioning from here on.

### Added

- A plugin system: `kit.WithPlugins` and the `kit.Plugin` interface. A plugin's `Setup` can add hooks, middleware, matchers, HTTP handlers served before routes, HTML in every page's `<head>` (with the CSP nonce), and shutdown work.
- The [stability promise](docs/stability.md), and decision records for selective reloading and plugins.
- Public environment variables: `PUBLIC_` variables in the server's environment are available in components as `env` from `@ternkit/tern`, during server rendering and in the browser.
- Base paths: `{"basePath": "/app"}` in an optional `tern.json` serves the app under a URL prefix. Assets, `%tern.assets%`, `route()`, client routing, prerendering and `kit.Redirect` include it; `ctx.Path` and `ctx.BasePath` help with links built in Go.
- Built-in plugins: `plugins/health` (liveness and readiness with checks), `plugins/requestlog` (structured access logs), `plugins/compress` (gzip that keeps streaming working) and `plugins/secure` (security headers).

## [0.4.0] - 2026-11-09

### Added

- `examples/dashboard`: a shadcn-svelte, Tailwind 4, bits-ui, layerchart and SQLite dashboard with sidebar navigation, dialogs, selects, dropdown menus, toasts, charts, streamed data and dark mode, covered by end-to-end tests.
- GET forms (such as search boxes) navigate on the client, keeping focus and scroll when they filter the current page.
- Server rendering supports libraries that read `process.env` or use `Intl` while loading: `process.env.NODE_ENV` is replaced at build time, and the renderer provides a `process` stub and an `en-US` `Intl` (`NumberFormat`, `DateTimeFormat`, `PluralRules`, `Collator`, `RelativeTimeFormat`, `ListFormat`, `Locale`, `Segmenter`).
- A documentation website at <https://unfield.github.io/Tern/>, built from `docs/` by a small generator in `website/` and deployed by GitHub Actions; a logo.
- Tests: a `tern dev` integration test (rebuilds, the error page, recovery, shutdown), a starter-template test that creates, type-checks, builds and runs a project, client unit tests with Vitest, and benchmarks ([docs/benchmarks.md](docs/benchmarks.md)).
- Typed links: `tern gen` writes a `$routes` module, and `route('/projects/[id]', { id })` builds URLs with the pattern and parameters checked by TypeScript.
- Navigation hooks: `beforeNavigate` (can cancel, including leaving the page), `onNavigate` (can delay rendering, for view transitions) and `afterNavigate`.
- Selective reloading: loads record what they read (`ctx.Param`, `ctx.URL`, `kit.Parent`, and keys from the new `ctx.Depends`). On client navigation, layouts whose inputs did not change are reused instead of rerun, and `invalidate(key)` reruns only the loads that depend on `key`.
- Content Security Policy: `kit.WithContentSecurityPolicy` and `kit.WithContentSecurityPolicyReportOnly` add a per-request nonce to `script-src`.
- Prerendered endpoints: a `GET` endpoint with `const Prerender = true`, such as `sitemap.xml`, becomes a static file at build time.
- A redesigned CLI: colored help, a `tern dev` banner with local and network URLs and timestamped rebuilds, `tern build` steps with spinners and a size summary, and styled `routes`, `gen` and `new` output. Color turns off when output is not a terminal; `NO_COLOR` and `FORCE_COLOR` are honored.
- `tern version` also prints the Go version and platform; untagged builds report `dev`.
- If the server bundle fails to load, the error includes the JavaScript stack trace.
- Generated types include Vite's client types, so CSS and asset imports type-check.

### Fixed

- `tern dev` waits for Vite before serving, so the first pages are server-rendered.
- `tern dev` refuses to start when another `tern dev` is already running for the same project, instead of both overwriting the same build output.
- The Vite plugin uses `server.ws.clientPort` instead of the deprecated `server.hmr.clientPort`.
- An action with an `any` result no longer turns every field of `form` into `unknown`.

## [0.3.1] - 2026-11-09

### Changed

- The npm package is now `@ternkit/tern` (it was never published as `@unfield/tern`). Update imports to `@ternkit/tern` and `@ternkit/tern/vite`.

### Fixed

- Build scratch files from `svelte-package` are no longer committed.

## [0.3.0] - 2026-11-09

The first release. It covers the v0.1, v0.2 and v0.3 milestones of the [roadmap](docs/ROADMAP.md).

### Added

- Route scanning: `+page.svelte`, `+layout.svelte` and `+error.svelte`, plus each route directory's Go package (`Load`, `Actions`, `LayoutLoad`, `GET`, `POST`, …). Dynamic directories use Go-safe names: `slug.param`, `id.param.matcher`, `lang.optional`, `path.rest` and `app.group`. All problems are reported at once, including conflicting routes, and SvelteKit-style names get a suggested rename.
- URL matching by route priority, with correct handling of encoded characters and trailing slashes.
- `tern routes` command to list an app's routes.
- `kit`, the server runtime: concurrent layout and page loads with `kit.Parent`, form actions with `kit.Fail` and enhanced JSON responses, endpoints, hooks, middleware, matchers (`integer` and `uuid` built in), cookies with secure defaults, cross-origin request protection, body limits, panic recovery, immutable asset caching with ETags and gzip, and graceful shutdown.
- `tern gen`: generates `tern.gen.go`, the client route manifest, and TypeScript types for every route from the Go types of its loads and actions. Signatures are checked with errors at the source position.
- `@ternkit/tern`, the client runtime and Vite plugin: client-side routing over `__data.json`, `page` and `navigating` state, `goto`, `invalidateAll`, `preloadData`, `enhance` and `applyAction`, scroll restoration, focus management and route announcements.
- `tern dev`: one port for the app and Vite, hot module replacement, automatic Go rebuilds and browser reloads, and an in-browser error page for build errors.
- `tern build`: a single binary with the client embedded and precompressed.
- `tern new`: a starter project that pins the CLI with `go get -tool`.
- `examples/todos` with Playwright end-to-end tests.
- Streaming: `kit.Defer` starts slow work without holding up the page. The value is a `Promise` in Svelte; it streams as an inline script on full page loads and as newline-delimited JSON on client navigations.
- Prerendering: pages with `const Prerender = true` (and an `Entries` function for dynamic routes) are rendered to static HTML and data by `tern build` and served with ETags.
- `tern new` projects include a multi-stage `Dockerfile` producing a distroless image.
- The [guide](docs/guide.md) and the [deployment guide](docs/deployment.md).
- Server-side rendering with hydration. Pages render in a pool of embedded QuickJS VMs (pure Go, no cgo) with per-render timeouts and memory limits, and fall back to client rendering if a render fails. Development renders through Vite. Opt out per page with `const SSR = false` or app-wide with `kit.WithoutSSR()`; tune with `kit.WithSSRWorkers` and `kit.WithSSRTimeout`.

[Unreleased]: https://github.com/Unfield/Tern/compare/v1.66.2...HEAD
[1.66.2]: https://github.com/Unfield/Tern/compare/v1.66.1...v1.66.2
[1.66.1]: https://github.com/Unfield/Tern/compare/v1.66.0...v1.66.1
[1.66.0]: https://github.com/Unfield/Tern/compare/v1.65.2...v1.66.0
[1.65.2]: https://github.com/Unfield/Tern/compare/v1.65.1...v1.65.2
[1.65.1]: https://github.com/Unfield/Tern/compare/v1.65.0...v1.65.1
[1.65.0]: https://github.com/Unfield/Tern/compare/v1.64.2...v1.65.0
[1.64.2]: https://github.com/Unfield/Tern/compare/v1.64.1...v1.64.2
[1.64.1]: https://github.com/Unfield/Tern/compare/v1.64.0...v1.64.1
[1.64.0]: https://github.com/Unfield/Tern/compare/v1.63.2...v1.64.0
[1.63.2]: https://github.com/Unfield/Tern/compare/v1.63.1...v1.63.2
[1.63.1]: https://github.com/Unfield/Tern/compare/v1.63.0...v1.63.1
[1.63.0]: https://github.com/Unfield/Tern/compare/v1.62.1...v1.63.0
[1.62.1]: https://github.com/Unfield/Tern/compare/v1.62.0...v1.62.1
[1.62.0]: https://github.com/Unfield/Tern/compare/v1.61.0...v1.62.0
[1.61.0]: https://github.com/Unfield/Tern/compare/v1.60.1...v1.61.0
[1.60.1]: https://github.com/Unfield/Tern/compare/v1.60.0...v1.60.1
[1.60.0]: https://github.com/Unfield/Tern/compare/v1.59.0...v1.60.0
[1.59.0]: https://github.com/Unfield/Tern/compare/v1.58.2...v1.59.0
[1.58.2]: https://github.com/Unfield/Tern/compare/v1.58.1...v1.58.2
[1.58.1]: https://github.com/Unfield/Tern/compare/v1.58.0...v1.58.1
[1.58.0]: https://github.com/Unfield/Tern/compare/v1.57.3...v1.58.0
[1.57.3]: https://github.com/Unfield/Tern/compare/v1.57.2...v1.57.3
[1.57.2]: https://github.com/Unfield/Tern/compare/v1.57.1...v1.57.2
[1.57.1]: https://github.com/Unfield/Tern/compare/v1.57.0...v1.57.1
[1.57.0]: https://github.com/Unfield/Tern/compare/v1.56.2...v1.57.0
[1.56.2]: https://github.com/Unfield/Tern/compare/v1.56.1...v1.56.2
[1.56.1]: https://github.com/Unfield/Tern/compare/v1.56.0...v1.56.1
[1.56.0]: https://github.com/Unfield/Tern/compare/v1.55.0...v1.56.0
[1.55.0]: https://github.com/Unfield/Tern/compare/v1.54.1...v1.55.0
[1.54.1]: https://github.com/Unfield/Tern/compare/v1.54.0...v1.54.1
[1.54.0]: https://github.com/Unfield/Tern/compare/v1.53.1...v1.54.0
[1.53.1]: https://github.com/Unfield/Tern/compare/v1.53.0...v1.53.1
[1.53.0]: https://github.com/Unfield/Tern/compare/v1.52.0...v1.53.0
[1.52.0]: https://github.com/Unfield/Tern/compare/v1.51.0...v1.52.0
[1.51.0]: https://github.com/Unfield/Tern/compare/v1.50.0...v1.51.0
[1.50.0]: https://github.com/Unfield/Tern/releases/tag/v1.50.0
[1.49.4]: https://github.com/Unfield/Tern/releases/tag/v1.49.4
[1.49.3]: https://github.com/Unfield/Tern/releases/tag/v1.49.3
[1.49.2]: https://github.com/Unfield/Tern/releases/tag/v1.49.2
[1.49.1]: https://github.com/Unfield/Tern/releases/tag/v1.49.1
[1.49.0]: https://github.com/Unfield/Tern/releases/tag/v1.49.0
[1.48.1]: https://github.com/Unfield/Tern/releases/tag/v1.48.1
[1.48.0]: https://github.com/Unfield/Tern/releases/tag/v1.48.0
[1.47.0]: https://github.com/Unfield/Tern/releases/tag/v1.47.0
[1.46.0]: https://github.com/Unfield/Tern/releases/tag/v1.46.0
[1.45.0]: https://github.com/Unfield/Tern/releases/tag/v1.45.0
[1.44.0]: https://github.com/Unfield/Tern/releases/tag/v1.44.0
[1.43.0]: https://github.com/Unfield/Tern/releases/tag/v1.43.0
[1.42.0]: https://github.com/Unfield/Tern/releases/tag/v1.42.0
[1.41.0]: https://github.com/Unfield/Tern/releases/tag/v1.41.0
[1.40.0]: https://github.com/Unfield/Tern/releases/tag/v1.40.0
[1.39.0]: https://github.com/Unfield/Tern/releases/tag/v1.39.0
[1.38.0]: https://github.com/Unfield/Tern/releases/tag/v1.38.0
[1.37.0]: https://github.com/Unfield/Tern/releases/tag/v1.37.0
[1.36.0]: https://github.com/Unfield/Tern/releases/tag/v1.36.0
[1.35.0]: https://github.com/Unfield/Tern/releases/tag/v1.35.0
[1.34.0]: https://github.com/Unfield/Tern/releases/tag/v1.34.0
[1.33.0]: https://github.com/Unfield/Tern/releases/tag/v1.33.0
[1.32.0]: https://github.com/Unfield/Tern/releases/tag/v1.32.0
[1.31.0]: https://github.com/Unfield/Tern/releases/tag/v1.31.0
[1.30.0]: https://github.com/Unfield/Tern/releases/tag/v1.30.0
[1.29.0]: https://github.com/Unfield/Tern/releases/tag/v1.29.0
[1.28.0]: https://github.com/Unfield/Tern/releases/tag/v1.28.0
[1.27.0]: https://github.com/Unfield/Tern/releases/tag/v1.27.0
[1.26.0]: https://github.com/Unfield/Tern/releases/tag/v1.26.0
[1.25.1]: https://github.com/Unfield/Tern/releases/tag/v1.25.1
[1.25.0]: https://github.com/Unfield/Tern/releases/tag/v1.25.0
[1.24.0]: https://github.com/Unfield/Tern/releases/tag/v1.24.0
[1.23.0]: https://github.com/Unfield/Tern/releases/tag/v1.23.0
[1.22.0]: https://github.com/Unfield/Tern/releases/tag/v1.22.0
[1.21.0]: https://github.com/Unfield/Tern/releases/tag/v1.21.0
[1.20.1]: https://github.com/Unfield/Tern/releases/tag/v1.20.1
[1.20.0]: https://github.com/Unfield/Tern/releases/tag/v1.20.0
[1.19.1]: https://github.com/Unfield/Tern/releases/tag/v1.19.1
[1.19.0]: https://github.com/Unfield/Tern/releases/tag/v1.19.0
[1.18.0]: https://github.com/Unfield/Tern/releases/tag/v1.18.0
[1.17.2]: https://github.com/Unfield/Tern/releases/tag/v1.17.2
[1.17.1]: https://github.com/Unfield/Tern/releases/tag/v1.17.1
[1.17.0]: https://github.com/Unfield/Tern/releases/tag/v1.17.0
[1.16.1]: https://github.com/Unfield/Tern/releases/tag/v1.16.1
[1.16.0]: https://github.com/Unfield/Tern/releases/tag/v1.16.0
[1.15.0]: https://github.com/Unfield/Tern/releases/tag/v1.15.0
[1.14.0]: https://github.com/Unfield/Tern/releases/tag/v1.14.0
[1.13.0]: https://github.com/Unfield/Tern/releases/tag/v1.13.0
[1.12.0]: https://github.com/Unfield/Tern/releases/tag/v1.12.0
[1.11.0]: https://github.com/Unfield/Tern/releases/tag/v1.11.0
[1.10.0]: https://github.com/Unfield/Tern/releases/tag/v1.10.0
[1.9.0]: https://github.com/Unfield/Tern/releases/tag/v1.9.0
[1.8.0]: https://github.com/Unfield/Tern/releases/tag/v1.8.0
[1.7.0]: https://github.com/Unfield/Tern/releases/tag/v1.7.0
[1.6.0]: https://github.com/Unfield/Tern/releases/tag/v1.6.0
[1.5.0]: https://github.com/Unfield/Tern/releases/tag/v1.5.0
[1.4.0]: https://github.com/Unfield/Tern/releases/tag/v1.4.0
[1.3.0]: https://github.com/Unfield/Tern/releases/tag/v1.3.0
[1.2.1]: https://github.com/Unfield/Tern/releases/tag/v1.2.1
[1.2.0]: https://github.com/Unfield/Tern/releases/tag/v1.2.0
[1.1.0]: https://github.com/Unfield/Tern/releases/tag/v1.1.0
[1.0.0]: https://github.com/Unfield/Tern/releases/tag/v1.0.0
[0.4.0]: https://github.com/Unfield/Tern/releases/tag/v0.4.0
[0.3.1]: https://github.com/Unfield/Tern/releases/tag/v0.3.1
[0.3.0]: https://github.com/Unfield/Tern/releases/tag/v0.3.0
