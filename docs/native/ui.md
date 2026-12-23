# Tern UI on native

[Tern UI](../ui.md), Tern's component library, runs in Tern Native apps unchanged: the same Svelte components, props and Go actions, drawn as native iOS and Android views. Where a platform has its own presentation, such as an alert or a bottom sheet, the component becomes it. Nothing in the hosts knows a component: the native renderer implements the DOM the components use, and the layout engine their CSS. [ADR 0036](../adr/0036-tern-ui-on-tern-native.md) has the reasoning.

## Try the gallery

[examples/ui](../../examples/ui), the components' gallery, is also a native app. Its `tern.json` has a `mobile` section with five tabs (Components, Inputs, Overlays, Form and More); the other pages are under More:

```bash
cd examples/ui
go tool tern dev                   # the gallery's server, on 127.0.0.1:5173
go tool tern native dev            # in a second terminal: the iOS Simulator
go tool tern native dev -android   # or the Android emulator
```

Screenshots, light and dark, are in [examples/ui/screenshots](../../examples/ui/screenshots) (`native-*.png`). The [native template](getting-started.md) (`tern new -template native`) is styled with Tern UI too.

## What becomes native

| On the web | Natively |
|---|---|
| `AlertDialog` without fields | The system alert (`UIAlertController` on iOS, `AlertDialog` on Android) |
| `Dialog`, `Sheet`, `Drawer`, and `AlertDialog` with a field | A bottom sheet sized to its content, with the system's grabber on iOS; swiping it down closes it as Escape does. A side `Sheet` is a bottom sheet too |
| `Menu`, `DropdownMenu`, `Popover`, `Combobox`, `SelectMenu`, `DatePicker` and other popovers | The component's own popover above the page, next to its anchor (flipped and shifted to stay on screen); a tap outside closes it |
| `ContextMenu` | The platform's context menu on a long press: `UIContextMenuInteraction` on iOS, a popup menu at the finger on Android. A long press doesn't click the link or button under the finger |
| `Toaster` | Fixed above the tab bar, over the page; the stack, its transitions and swipe to dismiss run as on the web. New toasts are announced by VoiceOver and TalkBack |
| `SwipeRow` | The platform's swipe actions, with the actions' icons and a haptic when a full swipe arms (the row's `data-native-swipe` markup, see [Gestures and haptics](gestures.md)) |
| `PullToRefresh` | `UIRefreshControl` on iOS and the host's circular indicator on Android, on the list's own scroll view (`onrefresh`); the component's indicator is hidden |
| `Select` | The platform's menu of options, as for any `<select>` |
| `Tabs` | The component's segmented tabs |
| `Tooltip` | Not shown: it opens on hover, which phones don't have. Its text stays in the trigger's accessible description |
| `HoverCard` | A tap on the trigger opens it: a bottom sheet on a phone, the component's popover on a wider screen |

## The top layer

What a browser shows above the page, the top layer, is where the platforms have presentations of their own. The renderer implements `dialog.showModal()`, `show()`, `close()` and `requestClose()`, the Popover API (`showPopover()`, `hidePopover()`, `togglePopover()`, the `popover` and `popovertarget` attributes) and the anchoring of `@ternkit/tern/ui`'s floating helper (`float()`). After layout, Go turns each open element into a layer:

- **Alert.** A modal dialog with `role="alertdialog"` and no fields is the system alert. Its title is the element `aria-labelledby` names, its message the one `aria-describedby` names, and its actions are its buttons. A button with `data-native-role="cancel"` is the cancel action; one with `data-native-role="destructive"`, or the class `danger` or `destructive`, is destructive; a disabled button is a disabled action. Choosing an action closes the alert, as `UIAlertController` and Android's `AlertDialog` close on a tap, then clicks its button, so the component's own handler runs. If the dialog element stays open after the handler, the alert shows again. Tern UI's `AlertDialog` closes on the tap and runs an async `onconfirm` after it, so `onconfirm` may navigate (`goto`, `history.back()`) and the alert doesn't wait with a spinner; if the promise rejects, the alert shows again.
- **Sheet.** Any other modal dialog is a bottom sheet: iOS's page sheet with a detent of the content's height, on Android a dialog at the bottom with rounded corners. The dialog's views are in it, laid out at the screen's width.
- **Popover.** An open popover with an anchor is placed by Go as `float()` places it in a browser: on its side, aligned, flipped when it doesn't fit and shifted to stay on screen. With `matchWidth` it is at least as wide as its anchor. A popover whose anchor is in a sheet shows in the sheet. One with `pointer-events: none`, or a tooltip (`role="tooltip"`), lets taps through. A field's list (`role="listbox"`, as `Combobox` and `MultiCombobox` open) lets taps outside it through to what they land on, such as a dialog's close button or the field itself, and the list gets a `pointerdown` on that element, so it closes as in a browser unless the tap was in its field.
- **Fixed.** An element with `position: fixed`, such as the toaster, stays on screen over the page while it scrolls. On iOS, where the page runs under the bars, it keeps its distance to the nearer edge of the area between them.

A layer closes when its element leaves the document, as in a browser: a dialog that goes with its `{#if}` block, or with its page when the router leaves it, takes its sheet or alert with it.

Your own components get the same treatment from the same markup. An alert written by hand:

```svelte
<script>
	let dialog;
	let { onconfirm } = $props();
</script>

<button onclick={() => dialog.showModal()}>Delete list</button>

<dialog bind:this={dialog} role="alertdialog" aria-labelledby="del-title" aria-describedby="del-text">
	<h2 id="del-title">Delete this list?</h2>
	<p id="del-text">Its 12 items are removed too.</p>
	<button data-native-role="cancel" onclick={() => dialog.close()}>Cancel</button>
	<button data-native-role="destructive" onclick={() => { dialog.close(); onconfirm(); }}>Delete</button>
</dialog>
```

In a browser this is an ordinary modal dialog; natively it is `UIAlertController` or `AlertDialog` with a cancel and a destructive action. Add an `<input>` to it and it becomes a sheet instead.

### Closing from the platform

When the user closes a layer the platform's way (swiping a sheet down, tapping outside a popover, the system's back on Android), the host tells the app, and the renderer does what a browser would:

- A modal dialog gets `cancel` and then closes, unless the `cancel` event is canceled (`preventDefault()`), as Escape does on the web.
- A popover gets a `pointerdown` on the document and an Escape `keydown`, then hides, which is what menus and listboxes listen for.

Closing a dialog or popover gives the focus back to the element whose tap opened it.

## DOM support

What the components use from the DOM works on the native nodes:

- `classList`, `dataset`, `instanceof` with the element classes (`HTMLInputElement`, `HTMLDialogElement`, …), `document.addEventListener`, and `window` and `self` as the global object.
- `querySelector()`, `querySelectorAll()`, `closest()`, `matches()`, `contains()`, `getAttribute()` and friends, `focus()`, `click()`, `requestSubmit()` and `reset()`.
- The constraint validation API: `setCustomValidity()`, `validity`, `validationMessage`, `checkValidity()` and `reportValidity()`. The native controls show no browser bubbles; Tern UI shows its own errors.

Measuring and scrolling answer from Go's layout: `getBoundingClientRect()`, the `client`, `offset` and `scroll` sizes, `scrollTo()`, `scrollBy()`, `scrollIntoView()`, `ResizeObserver` and `IntersectionObserver` (see [How it works](how-it-works.md#measuring-and-scrolling)). `MutationObserver` never calls back.

## The theme

`@ternkit/tern/ui/theme.css`'s custom properties, `color-mix()` and `oklch()` resolve natively, and its `prefers-color-scheme: dark` rules follow the phone's appearance (see [Styling and layout](styling.md#dark-mode)). `data-theme="dark"` or `"light"` on `<html>` picks one, as on the web.

## Native-only adjustments

Some components have native-only code, in markup and CSS that browsers ignore:

- `Dialog` drops its card frame in a sheet with `@media (display-mode: native)`: the sheet is the panel, with the system's grabber instead of the drawer's handle.
- `CodeEditor` keeps its plain `<textarea>` natively, as it does in a browser when CodeMirror can't load.
- `ColorPicker` draws its area as two stacked gradients, one each, which native views draw as the web does, and works out a drag from the thumb's place and the area's size (it was written before `getBoundingClientRect()` answered natively).
- `Kanban`'s handle is a box rather than a button natively, because a native button takes no drag; the card's menu moves it for VoiceOver and TalkBack. The drop place comes from the board's column and card sizes.
- `SwipeRow` and `PullToRefresh` hand their gestures to the host (see above) and hide their own.

## What isn't mapped

- Menus (`Menu`, `DropdownMenu`) stay the component's popover rather than `UIMenu` or `PopupMenu`: their items are markup, with checkboxes, radios, separators, shortcuts and submenus, which the platform menus can't hold. `ContextMenu` is the exception: a long press opens the platform's menu, with its separators and headings as sections, a `row` as a palette, a submenu's items as a titled section, and checked items selected (shortcuts aren't shown; see [Gestures and haptics](gestures.md#sections-palettes-and-selected-items)). For a menu in the navigation bar, use `data-native-bar="menu"` (see [Pages and navigation](navigation.md)); for a long-press menu on a row, `data-native-contextmenu` (see [Gestures and haptics](gestures.md)).
- `Tabs` stay the component's segmented tabs rather than `UISegmentedControl`: the panels and keyboard handling are the component's.
- `Tooltip` opens on hover, so it never opens on a phone. `HoverCard` opens on a tap instead, as a sheet or popover.
- Toasts are the component's own, as neither platform has an in-app banner. The stack's transforms and opacity are CSS transitions, which run as native animations (with Reduce Motion, toasts only fade). A swipe is the toast's pointer events, so it gets the platform's pan recognizer (see [Gestures and haptics](gestures.md#drags)). There is no hover, so a tap opens the stack; a tap on the stack, or on a button or link elsewhere, closes it, but a tap on plain text doesn't, as only taps on tap targets reach the app. Alt+T and the hover pause are web-only. Host-test steps can't drag, so `tests/native/13-toasts.txt` checks the text, the action button and Dismiss all; swiping was checked by hand. Screenshots: `examples/ui/screenshots/native-{ios,android}-{light,dark}-toasts-{stack,rich,action,promise}.png`.

## Accessibility

VoiceOver and TalkBack read the components from the same ARIA as on the web: roles, names, checked, selected, expanded and pressed states, slider values (adjustable with the screen reader's gestures), descriptions and errors as hints, a checkbox or radio button as its label, buttons and rows as one element. Dialogs and popovers take the focus and give it back when they close, and toasts and `announce()` are spoken. Text follows the phone's text size. See [Accessibility](accessibility.md).

## Support matrix

Each component was checked in the gallery: on the iOS Simulator and the Android emulator for the pages shown in the screenshots and the More pages (Layout, Data, Developer tools, Dashboards, Inspect, Account), and every page by examples/ui's headless test (`TestNative`), which opens each one through both engines without a script error. The nine components added later (`TimePicker`, `ColorPicker`, `Rating`, `Kanban`, `ChatThread`, `NotificationInbox`, `EventCalendar`, `SwipeRow`, `PullToRefresh`) were checked on the gallery's Inputs, Time and Apps pages, on both. Works: 113. Works with gaps: 17. Broken: 0. Web-only: 1. Not checked: 4.

| Component | Natively | Notes |
|---|---|---|
| `Accordion`, `Collapsible` | Works | |
| `Alert`, `Banner`, `Badge`, `StatusDot`, `Kbd`, `Label`, `Separator`, `Skeleton`, `Spinner`, `Empty` | Works | the spinner turns |
| `AlertDialog` | Works | the system alert without fields, a sheet with them |
| `AspectRatio`, `ScrollArea`, `Header`, `Sidebar`, `NavigationMenu`, `Breadcrumb`, `Pagination`, `Item`, `Page`, `Section` | Works | |
| `Avatar` | Works | the initials when the image fails, on the same colour per name as on the web |
| `AvatarGroup` | Not checked | opens the Profile cards page |
| `Button`, `ButtonGroup`, `CopyButton`, `Toggle`, `ToggleGroup` | Works | `loading` shows the spinner; copying uses the clipboard |
| `Calendar`, `DatePicker`, `DateRangePicker`, `CronInput`, `Duration`, `RelativeTime` | Works | the pickers are popovers |
| `Rating`, `NotificationInbox` | Works | the bell's list is a popover |
| `ListGroup`, `ListRow` | Works | inset-grouped rows in the system grouped colours on iOS, a Material list on Android; a switch row is the platform's switch and a tap anywhere on the row toggles it (checked on the iOS Simulator and the Android emulator, light and dark, with the gallery's Settings page) |
| `SwipeRow` | Works | the platform's swipe actions; the row's menu has every action too |
| `PullToRefresh` | Works | the platform's refresh control on the list's scroll view |
| `Card`, `Stat`, `UsageMeter`, `Stepper`, `Checklist`, `KeyValueList`, `KeyValueItem` | Works | |
| `Checkbox`, `RadioGroup`, `Switch`, `Slider` | Works | |
| `CodeBlock`, `Diff`, `Snippet`, `JsonViewer`, `Tree`, `LogViewer`, `VirtualList`, `Terminal`, `Highlight` | Works | |
| `Combobox`, `SelectMenu`, `Command`, `SearchBox`, `TagsInput`, `FilterBar` | Works | lists as popovers as wide as their field; a tap outside a list reaches what is there and closes the list |
| `ContextMenu`, `Menu`, `MenuList`, `Menubar`, `Popover`, `TeamSwitcher` | Works | popovers; `ContextMenu`'s long press opens the platform's context menu |
| `DataTable`, `Table` | Works | sorting, selection and row menus |
| `Dialog`, `Drawer`, `Sheet` | Works | bottom sheets |
| `Field`, `Form`, `Input`, `InputGroup`, `InputOTP`, `NumberInput`, `PasswordInput`, `Select`, `Textarea`, `KeyValueEditor`, `FileUpload` | Works | errors from the Go action, the platform's keyboard and pickers |
| `AuthCard`, `SignIn`, `SignUp`, `ForgotPassword`, `ResetPassword`, `TwoStepCode`, `ConsentScreen` | Works | `SignIn`'s `passkey` button uses the platform's passkey sheet (see [Passkeys](device-apis.md#passkeys)) |
| `AccountSection`, `Devices`, `TwoStep`, `BillingSettings`, `PricingTable`, `TeamMembers`, `TeamInvitations`, `TeamSettings`, `NewTeam`, `AcceptInvitation`, `ActivityLog` | Works | |
| `Tabs` | Works | |
| `Toaster` | Works | stacked, with swipe to dismiss; a tap opens the stack |
| `ChartFrame`, `Sparkline` | Works | |
| `Timeline` | Works | vertical and `horizontal` |
| `TraceWaterfall` | Works | the tree, the bars on the time axis and the attributes panel |
| `AreaChart`, `BarChart`, `LineChart`, `DonutChart`, `Heatmap` | Works with gaps | drawn as native shapes, with their axis and value labels as native text (SVG `<text>`) and "Show data"; charts that measure their width (`LineChart`, `BarChart`) draw at their real width; the values on hover are web-only |
| `Progress` | Works | |
| `Carousel` | Works with gaps | the track scrolls sideways without snapping; Previous and Next scroll it |
| `Resizable` | Works with gaps | the panes show; dragging the handle isn't checked |
| `CodeEditor` | Works with gaps | a plain text area: no highlighting, line numbers or completion |
| `Passkeys` | Works | adding a passkey uses the platform's passkey sheet; the app must be associated with the domain (see [Passkeys](device-apis.md#passkeys)); on Android 13 and older it says the device can't add one |
| `LinkedAccounts` | Works with gaps | Connect goes through the provider's web sign-in |
| `TimePicker` | Works with gaps | it scrolls the chosen time into view with `scrollIntoView()`, which works natively now, but that hasn't been checked on a device yet |
| `ColorPicker` | Works with gaps | a drag moves the thumb from where it is, so a tap alone doesn't jump to the finger |
| `Kanban` | Works with gaps | cards drag by the handle (checked on both) and move by their menu; the drop place is estimated from the board's sizes, the board doesn't scroll by itself near its edge, and a dragged card passes under the next column |
| `ChatThread` | Works with gaps | it opens at the newest message and keeps to it, also when the keyboard opens, as a `VirtualList` of rows measured with `ResizeObserver`; scrolling up loads older messages and keeps the place, and a jump loads the messages around one; Return adds a line: the send button sends; each message's actions button is always shown, as there is no hover; a message's time is in its accessible name and under the last message before a pause, and a tap on a bubble shows it, as in a browser on a phone; it has the phone look of `ChatThread` (`look="auto"`): the "Latest messages" button is a round ↓ button at the thread's bottom end with the count of new messages, reactions are small badges over the bubble's bottom edge, an image alone is its own rounded bubble with its time on it and an image over text fills the top of its bubble, and a small spinner at the top shows while older messages load; edge to edge on a phone (`flush`) (checked on the iOS Simulator and the Android emulator with the gallery's Chat page). |
| `Composer` | Works with gaps | Return adds a line: the send button sends; the field is one line tall and grows to about six lines, with the send button on its last line, and its placeholder stays on one line (checked on the iOS Simulator); suggestions after `@`, `#` or `:` are tapped, as there are no arrow keys; the send button is inside the field and shows once there is text; the attach button is the system's picker (`<input type="file">`), and with `attachOptions` a "+" that opens a Tern menu above the bar (not a system menu); the bar is opaque, as there is no `backdrop-filter` natively; there is no drop or paste of files |
| `EventCalendar` | Works | the three views on CSS grid, taps on events and empty half hours, the week view opens at `scrollToHour`, and long titles end with "…" |
| `QRCode` | Works | one native shape per code, black on white in dark mode too; checked on the iOS Simulator and in `TestNative` |
| `QRScanner` | Works with gaps | on iOS "Scan QR code" opens `scanQR()`'s full-screen scanner (the Simulator has no camera, which it reports); on Android only the paste field, as Android has no scanner yet (see [Scanning QR codes](device-apis.md#scanning-qr-codes)) |
| `Tooltip` | Web-only | opens on hover |
| `HoverCard` | Not checked | a tap opens it as a bottom sheet on a phone and a popover on a tablet; `TestNative` taps the Overlays page's card open as a sheet, but it wasn't tried on a simulator or emulator |
| `PersonCard` | Not checked | `TestNative` opens the Profile cards page; not yet tried on a simulator or emulator |
| `Admin` | Not checked | not in the gallery |

`Timeline` and `TraceWaterfall` need grid columns, which native layout has (see [Styling and layout](styling.md#grid)). Screenshots: `examples/ui/screenshots/native-grid-*.png`.

## Testing

`TestNative` in examples/ui drives the gallery headless in QuickJS against its server: sheets, the system alert and its toast, a sheet with a field, a menu with its shadow, the combobox list as wide as its field, the calendar, the sign-up form's Go action, and every page under More. With the bundle compiled to Go, the compiled bundle and QuickJS are checked to make the same patches over the whole flow:

```bash
cd examples/ui
go tool tern native bundle -o internal/nativebundle
go test -tags nativebundle -run TestEnginesMatch .
```
