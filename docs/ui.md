# Tern UI

`@ternkit/tern/ui` is a set of accessible Svelte 5 components with Tern's own look: calm surfaces, crisp borders, a deep sea-teal accent, and a clear focus ring. They follow the WAI-ARIA patterns, work with the keyboard, and are audited with [axe](https://github.com/dequelabs/axe-core) in CI, in light and dark mode. They need no CSS framework.

```svelte
<!-- src/routes/+layout.svelte -->
<script lang="ts">
	import '@ternkit/tern/ui/theme.css';
	import { Toaster } from '@ternkit/tern/ui';

	let { children } = $props();
</script>

{@render children()}
<Toaster />
```

```svelte
<script lang="ts">
	import { Button, Field, Input, toast } from '@ternkit/tern/ui';
</script>

<Field label="Project name" description="Shown on your status page.">
	<Input name="name" />
</Field>
<Button onclick={() => toast.success('Saved')}>Save</Button>
```

See [examples/ui](../examples/ui) for every component, and a form validated by a Go action.

## Components

| Component | Accessibility |
|---|---|
| `Button` | a native `<button>`, or `<a>` with `href`. `loading` sets `aria-busy` and blocks clicks but keeps focus. `variant="danger-outline"` is a quieter destructive button, a red label and border on the surface, for an action repeated on every row such as Remove; `danger` stays the filled one for a single destructive action |
| `Field` with `Input`, `Textarea` or `Select` | the label, description and error are wired to the control with `for`, `aria-describedby` and `aria-invalid`. The error is announced. `FieldRow` puts fields and a button in one row: labels above, every control at one height on one line, a button level with the controls (an error under one field moves nothing), and on phones each field on its own line with the buttons sharing the last |
| `Checkbox`, `RadioGroup`, `Select` | native inputs, styled: arrow keys and screen readers behave as users expect. `RadioGroup` is a `fieldset` with a `legend`; `inline` puts short options in a row, and `columns={2}` (or more) lays options with descriptions out in equal columns, read row by row, one column on phones |
| `Switch` | `role="switch"` with `aria-checked`. It posts `on`/`off` with `name` |
| `ListGroup`, `ListRow` | grouped rows like a phone's settings: the group is a labelled `group` named by its header, its rows a list. Each row is one control: a link, a button, a `role="switch"` checkbox labelled by the row, or a text field labelled by the row; a disabled row is disabled for the keyboard and screen readers too |
| `Combobox` | the ARIA combobox with a list: typing filters (or calls `onsearch` for server results), arrow keys move, Enter picks, Escape closes and then clears. Leaving it with other text keeps the chosen option |
| `MultiCombobox` | the ARIA combobox for several values, such as people: chosen ones show as chips in the field, each with a "Remove Ada Lovelace" button. Picking an option adds it, clears the text and keeps the list open; chosen options are left out of the list. Backspace or Left in the empty field focuses the last chip's remove button, and a second Backspace removes it. Adds and removals are announced |
| `FilterBar` | faceted filters as chips ("Status: Failed, Error"), each with a "Remove filter Status" button. "Add filter" is a menu button; a filter's values are a listbox, multi-select with `multiple`, with arrow keys, type-ahead and Escape back to the chip. Each value posts as a field named by its filter's key, so a `method="get"` form yields `?status=failed&region=fra`, and `filtersFromQuery` reads it back. Changes are announced |
| `SearchBox`, `Highlight` | a `role="search"` GET form that works without JavaScript; with `search`, an ARIA combobox whose results are links: arrow keys move, Enter opens, Escape closes and then clears, and the number of results is announced. `Highlight` marks matches with `<mark>` ([Search](search.md)) |
| `SelectMenu` | the ARIA select-only combobox, for options with descriptions and groups: type-ahead open or closed, Home, End and Page keys |
| `Command` | a filtered list of commands with groups, keywords and shortcuts. With `dialog` and `hotkey="k"`, a modal palette opened with ⌘K or Ctrl+K. An item takes an `icon` snippet and a `hint`, muted text after the label that is searched too. Labels that start with what is typed come first, then matches inside labels, then hints and keywords. For thousands of items, `limit` shows only the best matches and says how many more there are, and `searchOnly` leaves an item out until something is typed |
| `Calendar`, `DatePicker` | the ARIA date grid: arrow keys by day and week, Home and End for the week, Page keys by month and Shift+Page by year. Days are labelled in full and today is `aria-current`. Values are ISO dates (`2026-11-10`) that Go parses with `time.Parse(time.DateOnly, …)`; ranges take a start and an end |
| `TimePicker` | `DatePicker`'s sibling for a time of day: a button that says the time and opens columns of hours, minutes and, on a 12-hour clock, AM and PM. Each column is an ARIA listbox with a roving tabindex: Up and Down choose, Left and Right move between columns, Home and End jump, Enter closes. `step` (minutes, 5 by default), `min` and `max` limit the options; `hour12` or the locale picks the clock. It posts an ISO time (`14:30`) that Go parses with `time.Parse("15:04", …)` |
| `DateRangePicker` | a button that says the range ("Last 7 days", or "Mar 3 – Mar 9, 2026") and opens a dialog with presets beside a range `Calendar`. Arrow keys, Home and End move through the presets, the chosen one is `aria-pressed`, and the value changes only once a whole range is picked. It posts `name` (the start) and `name_end` as ISO dates, like `DatePicker`'s range mode. `presets` replaces the defaults with `{ label, days }` or `{ label, range }` |
| `Slider` | `role="slider"` thumbs with values, text and limits. A range has two thumbs that never cross. Arrow, Page, Home and End keys, and the pointer |
| `ColorPicker` | a button with a swatch and the hex value, opening a saturation and brightness area (`role="slider"`, arrow keys, Shift for bigger steps), a hue slider, swatch buttons (`aria-pressed`, named by `label` or their hex) and a hex field. `area={false}` keeps swatches and the field only. It posts `#rrggbb` |
| `Rating` | a radio group of stars over native radio buttons, so arrow keys and screen readers work as in any radio group ("4 stars"). Each star is a target of at least 24px. `half` adds half stars: arrow keys step by halves, and a tap on the chosen star takes half a star off. `readonly` turns it into an image named "Rated 4.3 out of 5". It posts the number of stars: an integer, or with `half` a number such as `3.5` |
| `ToggleGroup`, `Toggle` | a single-choice group is a radio group with arrow keys; a multiple-choice group and `Toggle` are buttons with `aria-pressed` |
| `PasswordInput` | a native password input with a "Show password" button (`aria-pressed`) inside it. Password managers and `autocomplete` keep working |
| `InputOTP` | one real input with `autocomplete="one-time-code"`, drawn as boxes, so pasting and filling the code from a text message work. `oncomplete` runs once it's full |
| `InputGroup`, `ButtonGroup`, `Label` | an Input with text or buttons inside its border; joined buttons in a labelled `group`; a label for layouts without `Field` |
| `Dialog` | a native modal `<dialog>`: the page behind is inert, Escape closes it, focus returns to the opener, and Tab cycles inside. It is labelled by its title and described by its description. A click on the backdrop closes it until something in it is edited, so a stray click doesn't lose what was typed; `dismissable={false}` never closes on the backdrop, `dismissable="always"` closes even after an edit |
| `Tabs` | the ARIA tabs pattern: arrow keys, Home and End, roving tabindex, and disabled tabs skipped. A row with more tabs than fit scrolls sideways, keeps the selected tab in view and fades at the edge that has more; `wrap` puts the tabs on as many lines as they need instead, as pills |
| `Menu` | the ARIA menu button pattern: Enter, Space and the arrow keys open it, type-ahead jumps, Escape returns focus, and Tab and clicks outside close it. Items can have submenus, checkboxes, radio items, shortcuts and labelled groups. With `icon` the button is a square for an icon alone, such as `…`, without the chevron and as tall as buttons of its size; give it a `label`. Only one menu is open at a time: opening one, or a context menu, closes the other. `chevron={false}` drops the chevron from a button with text or an avatar; `header` puts content that isn't an item above the items, and `bind:open` opens it from outside. A `MenuItem` takes an `icon` snippet (items without one keep the icon column, so the labels line up), `target` for a link (`"_blank"` adds `rel="noopener noreferrer"`), `current` (`aria-current="page"` and a check at the end, as in an app switcher) and `detail`, short text at the end such as the chosen language. A `row` with an `icon` is a setting: its label at the start and its items at the end |
| `Menubar` | the ARIA menubar pattern: arrow keys move along the bar and between open menus, with a roving tabindex |
| `ContextMenu` | opens on right-click, a long press, Shift+F10 or the menu key, at the pointer or the focused element, and returns focus. An item with `row` puts items side by side, such as quick reactions: a labelled group that ArrowLeft and ArrowRight move along, and ArrowUp and ArrowDown leave. The browser's own menu stays in text fields, on links (to open them in a new tab or copy them; `links` gives links the app's menu), on selected text and with Shift held. `contextMenu(items, { label, links })` is the same as an attachment, with no element around the target, for table rows and list items: `<tr {@attach contextMenu(actions)}>`, with the same items as the row's ⋯ `Menu`; in Tern Native it adds `NativeMenu`'s markup inside the element, so a long press opens the platform's menu. Items may be a function, `contextMenu(() => items)`, for a live list such as a chat or logs: it reads them as the menu opens, and the open menu follows them. Changed items never close an open menu, with an array either: it updates in place and keeps focus on the same item, as `Menu` does. |
| `Popover` | a non-modal `role="dialog"` labelled by its title, opened by a trigger with `aria-expanded`. Focus moves in; Escape, clicks outside and tabbing away close it |
| `HoverCard` | a preview on hover or focus, linked as the trigger's description; Escape hides it. With `interactive`, a non-modal `role="dialog"` named by `label`, and the trigger gets `aria-haspopup="dialog"` and `aria-expanded`: Tab from the trigger moves into the card, Escape closes it and gives focus back to the trigger, and leaving it by Tab closes it. On a touch screen a tap opens it as a popover, or a bottom sheet on a phone |
| `PersonCard` | a `group` named by the person's name. The avatar and its presence dot are hidden from screen readers; the presence is read from its text ("Busy"). Contact rows are a list named "Contact", each with a visible label; email, phone and mobile are `mailto:` and `tel:` links. The manager row is a button when `onperson` is set. While `loading`, it is `aria-busy` with a "Loading profile…" status |
| `AlertDialog` | `role="alertdialog"` for confirmations. Focus starts on Cancel, so Enter doesn't confirm by accident; Enter in a text field inside it confirms once `confirmDisabled` is false, as in a form. The confirm button waits for an async `onconfirm`. In Tern Native an `AlertDialog` without fields is the system alert, which closes on the tap: `onconfirm` runs after it, and the alert shows again if it rejects. What you put inside, such as a field and an alert, stacks with the panel's gap |
| `Sheet`, `Drawer` | modal dialogs against an edge, with `Dialog`'s `dismissable`. A `Drawer` is a bottom sheet that closes when dragged down, edited or not |
| `Tooltip` | `role="tooltip"`, linked to its trigger with `aria-describedby`. It shows on hover and focus, Escape hides it, and it can sit on any `side` |
| `Accordion` | buttons with `aria-expanded` inside headings of the level you choose, and labelled regions |
| `Toaster` and `toast()` | a labelled notifications region. Errors and `important` toasts are announced at once, the rest politely. Timers pause while the stack is open (hover, focus or a tap). Alt+T moves the focus to the newest toast and Escape closes the focused one. See [Toasts](#toasts) |
| `Alert` | with `live`, `role="alert"` (danger, warning) or `role="status"`. An `action` snippet puts a button at the end, or under the text in a narrow alert. The `info` tone is blue (`--tern-info`, `--tern-info-soft`), apart from the accent, in `Alert`, `Banner` and toasts |
| `Banner` | a notice across the top of the page in a tone, with an icon and text, so the tone isn't color alone. It isn't a live region unless `announce` is set (`role="status"`). `dismissible` adds a labelled close button; with an `id`, the dismissal is kept in localStorage and a script in `<head>` hides the server-rendered banner before the page paints on later visits |
| `Progress` | `role="progressbar"` with values; with no value, it is indeterminate |
| `Stepper` | the steps of a form or wizard as an ordered list with `aria-current="step"`, each read as "Domain, step 2 of 4, current" (done, upcoming, or needs attention with `error`). With `linear={false}`, done steps are buttons or links back to them. Back, Next and Finish (`footer`, `canNext`, `onfinish`) move focus to the new step's heading. Horizontal steppers become a "Step 2 of 4: Domain" bar in a narrow container |
| `Checklist` | an onboarding card whose heading is a disclosure button that shows and hides the items. "2 of 5 done" and a progress bar sum it up; done items have a check and are read as done, and the next open item is marked and read as next. Items with `href` are links over the whole row; items with `action` have a button. Once all are done, `ondismiss` adds a Dismiss button |
| `UsageMeter` | `role="meter"` with `aria-valuetext` such as "82 of 100 GB, Near limit". From `warn` (0.8) and `critical` (0.95) of `max` it shows a tone with an icon and the words "Near limit", then "Limit reached" or "Over limit", never color alone. `compact` fits a table cell; `segments` break the used part down with a legend |
| `Spinner` | `role="status"` with a hidden label |
| `Header` | a `<header>` bar across the top that stays there while the page scrolls: `brand`, the links in a labelled `<nav>` (mark the current one with `aria-current="page"`) and `actions`. Every size in it is a whole pixel (see [Sticky and fixed bars](#sticky-and-fixed-bars)). `translucent` blurs the page behind it; the bar is then fixed, with a spacer under it. On phones the links scroll sideways |
| `Sidebar` | an app shell: a labelled navigation with groups, badges and sub-links, that collapses to icons and becomes a sheet on phones. Groups with `collapsible` fold ([below](#sidebar-groups-that-fold)). `user` shows the signed-in user at the bottom, with a sign-out button that posts to `signOut` (`/logout`). The link where the user is is marked: the one whose href is the URL (`aria-current="page"`) or, on a page under it such as `/audit/42`, the most specific one whose href is a folder of the URL (`aria-current="true"`), and its group of sub-links opens. For pages whose URL is under no link, such as a project's service at `/services/svc_1`, pass `current` with the href to mark instead (`current="/projects/prj_1"`). `belowAppBar` puts it under an `AppBar`: it starts below the bar (`--tern-appbar-height`) and has no header; on phones it has no bar of its own, and the AppBar's menu button opens it as a drawer through `bind:open` (bind both to the same state). Collapsing and the `footer` work as without it; the collapse button sits at the bottom, above the footer. In Tern Native, where the AppBar is hidden, it keeps its own bar on phones |
| `AppBar` | the bar of an app that is one of several, a `<header>`: a menu button for the sidebar (`menu`), a switcher between the `apps` (`{ id, label, href, icon? }`, `current` checked, left out with fewer than two), the `brand` linking `home`, a `start` slot such as a workspace picker, and on the right `search`, `actions` and the account menu. The account menu has the `user`'s name and email at the top, then the app's `account` items, Appearance (`theme`: light, dark, system), Language (`locale`, a submenu), and Sign out last (it posts to `signOut`, `/logout`; a function is called instead, and the item is disabled until its promise settles: show your own error if it rejects; `false` leaves it out). Without `theme`, `locale` or `user` that part is left out. It is 56px plus the iPhone's top safe area, sticky, on whole pixels and without a backdrop filter, so Safari doesn't make it twitch; `--tern-appbar-height` is that height, for sticky things under it. It lays out by its own width with container queries, so it fits beside a panel: under 48rem the menu button shows (`menu="always"` shows it at every width), under 40rem the search field hides behind a search button that opens it across the bar (Escape closes it), and under 30rem the `start` slot is left out (offer the same choice in `account`). Tern Native hides it (`display: none` under `display-mode: native`), as the app has the platform's bars |
| `NavigationMenu` | site navigation with dropdown panels of links, built on the disclosure pattern (links don't belong in an ARIA menu). ArrowDown enters a panel, Escape returns |
| `Breadcrumb`, `Pagination` | labelled `nav`s with `aria-current="page"` (a `Breadcrumb` with `current={false}` lists only the pages above, all links, and marks none). Long breadcrumbs fold their middle into a menu; pagination can render links (`href`) so it works without JavaScript |
| `DataTable`, `Table` | semantic tables with captions. `DataTable` sorts (`aria-sort`), searches, selects with checkboxes and pages, on the client or through `onquery` on the server, and announces what it shows. `stack="phone"` makes each row a card on phones, each value beside its column's name; the names are hidden from screen readers, which read the column headers as in any table, and a `DataTable` keeps its sort buttons and select-all box above the cards. `Table` takes an `actions` snippet for buttons at the end of each row, as `DataTable` does |
| `LineChart`, `AreaChart`, `BarChart`, `DonutChart` | a figure with a heading, a legend for two or more series, a hover readout, arrow keys that read values aloud, and a "Show data" table. Colors are checked for color blindness in both modes |
| `Stat`, `Sparkline` | a headline number with a signed change (whose color knows whether up is good) and a trend |
| `Heatmap` | an activity calendar as an ARIA grid: a column per week, a row per weekday, a roving tabindex, and arrow keys by day and week (Home and End along the row, Ctrl+Home and Ctrl+End to the first and last day). Each day is named, such as "12 deploys on March 3, 2026", a tooltip shows it on hover and focus, Escape hides it, and "Show data" lists every day with activity. Five steps of one hue; each filled step is at least 3:1 against the surface in light and dark mode |
| `Kanban` | columns of cards in labelled regions. A card moves by dragging its handle (Pointer Events, so it works natively too), by the keyboard (focus the handle, Space picks it up, arrow keys move it between positions and columns, Space drops it, Escape puts it back, each step announced) and by its menu ("Move up", "Move to Done"). `onmove` gets the card's id, the columns it left and entered, and its new index. A column's `limit` shows "3/4" and warns when exceeded |
| `SortableList` | a labelled list whose rows you reorder. Each row has a handle, a button named with the row and its place ("Move Design, position 2 of 5"): Space or Enter picks the row up, the arrow keys, Home and End move it, Space or Enter drops it and Escape puts it back, each step announced. A mouse drags a row from anywhere once it moves a few pixels, so a click still reaches the row's links and buttons, and the drop clicks nothing. On a touch screen the handle drags at once; elsewhere a row is held and then moved, so a swipe still scrolls. A row wrapped in `ContextMenu` opens its menu on a long press that doesn't move; moving after the hold drags the row and closes the menu. Dragging near the edge of the scrolling container or the window scrolls it. The list never reorders `items`: it shows the move while dragging and calls `onreorder` on the drop |
| `ChatThread` | a thread of messages on a `VirtualList` of measured rows, so a conversation of thousands stays fast: day separators, consecutive messages of an author grouped under one name, your own on the other side, sending and failed states, replies with a quote that jumps to the original and highlights it, reactions as toggle buttons (`aria-pressed`, "👍, 2 reactions"), read markers ("Read by Ada, Grace"), edited and deleted messages, and who is typing. Each message has an action bar, a `toolbar` named "Actions for Ada's message" that shows at the top of the message's bubble, on the bubble's outer side (the end for yours, the start for others'), when the message is hovered or has focus: a button per quick reaction ("React with 👍", pressed when you gave it), a button for the emoji picker, Reply, and More (`Menu` with `icon`) with "Add reaction…", Edit, Copy text and Delete. The bar is one tab stop; the arrow keys, Home and End move along it. Right-click, Shift+F10 or the menu key opens the same actions as a context menu, with a row of the quick reactions and the picker at the top. Touch screens get no bar: a long press opens the context menu, and the picker opens as a bottom sheet (the bar stays for screen readers). Times: by default (`times="pause"`) a time shows under the last message before the conversation pauses for more than `gap` minutes (5), so a quick exchange shows one time; `times="group"` shows one under each author's group (the earlier behaviour), and `times="every"` under every message. Any message's time shows beside its bubble while a pointer hovers it, and under it after a tap on a touch screen in a browser (another tap hides it); screen readers hear each message's author and time. Touch screens add reactions from the long-press menu, so the add-reaction button by the reactions is drawn only for a pointer (it stays for screen readers). The thread scrolls only up and down: long words and URLs wrap inside their bubble, code in a message's own `<pre>` scrolls inside it, and quotes, files and rows of reactions stay as wide as the message's column. On screens narrower than 40rem it is edge to edge, without its border and rounded corners (`flush="phone"`, the default; `flush` always, `flush={false}` never): place it at the screen's edges, out of your page's padding. It keeps to the newest message unless the reader scrolled up; then a "2 new messages" (or "Latest messages") button jumps down: on a desktop, in a strip across the foot of the thread, over the composer, and in the phone look (below) a round ↓ button floating at the thread's bottom end, with the count of new messages as a badge. Scrolling up calls `onloadolder` and keeps the message in view where it was; while a load takes longer than a moment, a small spinner shows at the very top of the thread ("Loading earlier messages" for screen readers). An image or video alone is the bubble itself, with the time on it; an image over text sits at the top of the bubble, edge to edge (see [Phone look](#phone-look)). Under your last message it says "Delivered" or "Read" from its `status` (`status="every"` under each, `"never"` not at all). New messages from others are read out by a polite log of their own, so scrolling never reads the thread aloud. With `onsend`, a `Composer`. With `authorCard`, others' avatars and names open a card about the author, and the name is a button (see [Profile cards](#profile-cards)). It takes plain props: feed it from a `socket()` or `stream()` (see [Realtime](guide.md#realtime)) |
| `Composer` | a message field one line tall that grows with its text up to `maxHeight` (`9rem`, about six lines) and then scrolls, with the send button as tall as one line and on the field's last line; the placeholder stays on one line and ends with "…" where it doesn't fit (it is drawn over the field and given to screen readers as `aria-placeholder`). Enter sends and Shift+Enter adds a line (or `enter="newline"`: Ctrl or Cmd+Enter sends), and a rejected promise puts the text and files back. `triggers` suggest after characters such as `@`, `#` or `:`; the field keeps focus and points at the active suggestion with `aria-activedescendant`, arrow keys move, Enter or Tab inserts, Escape closes, and the count is announced. With `onattach`, files come from the attach button, a drop or a paste and show as removable chips. `attachOptions` (`MenuItem[]`, as `Menu` takes) turns the attach button into a "+" that opens a menu: "Photo or file…" (with `onattach`) and your items, such as Location or Poll. In the phone look the send button is inside the field's capsule, at its end, and shows only once there is something to send. `replying` and `editing` show a banner that Escape or × cancels; editing fills the field and send becomes Save, and the draft comes back after |
| `EmojiPicker` | a search box ("Search emoji"), category tabs (`tablist`: arrow keys, Home and End) and a `grid` of emoji buttons named by their localized names, with one tab stop each: arrow keys move in the grid, Home and End go to the row's ends, Page Up and Down jump four rows, Enter or Space picks, and typing in the grid searches. Down in the search box enters the grid, Enter there picks the first match, and Escape clears the search, then closes the popover or sheet and gives focus back. The number of matches is announced. The skin tones are a `radiogroup`. Names and search follow the page's locale (German or English), and English words always match |
| `NotificationInbox` | notifications grouped by day, unread ones marked and counted, each with a "Mark as read" button, a "Mark all as read" button and `Empty` when there are none. `variant="popover"` is a bell whose name says how many are unread ("Notifications, 2 unread"), opening the list in a `Popover`; `inline` shows the list in the page |
| `EventCalendar` | events in a month, week or day view (`views`), with Today and previous and next buttons and the period as a heading that is announced as it changes. In the month view, events over several days span them as bars and "+3 more" opens the day; the days are buttons with arrow keys, Home, End and Page keys. The week and day views place events on a grid of 15 minutes, at least half an hour tall so they can be tapped, overlapping ones side by side (or, where that would make them narrower than a finger, overlapping with each one indented a little), with an all-day lane and a line at the time now; their half hours are buttons with a roving tabindex. An event's name is its title followed by when it is. `onevent` gets a clicked event, `onslot` an empty day or half hour |
| `SwipeRow` | a list row with actions behind it: swiping toward the end reveals `leading`, toward the start `trailing`; a full swipe runs the first one. It isn't gesture-only: the row's menu has every action, and Escape closes revealed actions. Natively the platform's swipe actions draw them, with icons |
| `PullToRefresh` | pull a list down past `threshold` and `onrefresh` runs; a `Spinner` and a status ("Refreshing…", "Updated") show until its promise settles. A Refresh button does the same for the keyboard, screen readers and the pointer; it's visible with a mouse and kept for screen readers on touch screens. Natively the platform's refresh control (`UIRefreshControl`, Android's indicator) does it |
| `Resizable` | two panes with a focusable splitter (`role="separator"`) moved by pointer or arrow keys |
| `Carousel` | `aria-roledescription` carousel and slides, previous and next buttons, slides out of view made inert, and a stop button when it plays by itself. It pauses on hover and focus |
| `Collapsible`, `ScrollArea`, `AspectRatio`, `Empty`, `Item` | a disclosure; a focusable, labelled scroll region; a fixed ratio box; an empty state (an `icon` in a round badge, or a wide `illustration`, such as an inline SVG, at its own width without the badge); a list row whose whole area is its link |
| `Card`, `Badge`, `Avatar`, `Skeleton`, `Separator`, `Kbd` | semantic elements. `Card` takes a heading `level` and `as` (section, article). `Avatar` falls back to initials labelled with the name, on a calm colour of its own: one of eight (`--tern-avatar-1-bg`/`-fg` to `-8-`), picked from a hash of the name (`avatarTone(name)`), so a person has the same colour everywhere, on the web and natively. Each pair reads at 4.5:1 or more, light and dark. `color` sets one instead |
| `AvatarGroup` | a group chat's picture: up to `max` (1 to 4, default 2) of `people` (`{ name, src? }`) overlapping in one circle of `size`. With `more`, the last circle is "+N" for the rest. A missing or broken `src` shows the initials. One image for screen readers, named by `label` or the people's names. The ring between faces is the page colour; set `--tern-avatar-group-ring` when the group sits on a card |
| `Page`, `Section`, `KeyValueList` | the frame of an app's pages, so pages don't each repeat their own spacing. `Page` has the h1, a `lead`, `crumbs` (the pages above, as links; the h1 under them says where the user is, so the title isn't repeated as the last crumb unless `currentCrumb` is set, which marks it `aria-current="page"`), `actions` that wrap under the title on narrow screens and share that row in equal widths on phones (a label too long for its share gets a row of its own instead of wrapping, so every action stays one height), and a `width`: `narrow` (48rem) for settings and forms, `default` (72rem) or `full`. Its children stack with one gap. `Section` is a named region (`aria-labelledby` its heading, `level` 2 by default) with a `description`, `actions` beside the heading that wrap under it when there's no room, a `footer` aligned to the end for Save, `tone="danger"` for destructive actions, and `flush` for a table edge to edge. `KeyValueList` is a `<dl>`: labels beside values, or above them on phones and with `layout="stacked"`. Pass `items`, or `KeyValueItem`s with `value` or any content; `mono` for IDs and URLs, which wrap anywhere, and `copy` adds a copy button named "Copy Project ID"; a value with badges and a button wraps onto more lines instead of running out of the list. An `Empty` in a `Section` has no frame of its own, as the section is one |

`ChatThread` takes messages and calls `onsend`; where they come from is up to the app. Over a WebSocket ([Realtime](guide.md#realtime)), a page keeps the list and sends what the composer gives it:

```svelte
<script lang="ts">
	import { socket } from '@ternkit/tern';
	import { ChatThread, type ChatMessage } from '@ternkit/tern/ui';

	let { data } = $props();
	let messages = $state<ChatMessage[]>(data.messages);
	const chat = socket<ChatMessage, { text: string }>('/api/chat', {
		onMessage: (m) => messages.push(m)
	});
</script>

<ChatThread {messages} me={data.user.id} label="Support" onsend={(text) => chat.send({ text })} />
```

### Threads and feeds

A thread loads older messages as the reader scrolls up, and the messages around one it jumps to. The app keeps a window of the conversation; `ChatThread` asks for more and keeps the reader's place:

```svelte
<script lang="ts">
	import { ChatThread, type ChatMessage, type ChatRead } from '@ternkit/tern/ui';

	let { data } = $props();
	let messages = $state<ChatMessage[]>(data.messages);
	let reads = $state<ChatRead[]>(data.reads);
	let more = $state(true);

	async function older() {
		const page = await fetch(`/api/messages?before=${messages[0]!.id}`).then((r) => r.json());
		more = page.length > 0;
		messages.unshift(...page);
	}
</script>

<ChatThread
	{messages}
	{reads}
	me={data.user.id}
	label="Support"
	typing={['Ada']}
	onloadolder={older}
	hasOlder={more}
	onsend={(text, { replyTo, files }) => send(text, replyTo?.id, files)}
	onreact={(m, key) => toggle(m.id, key)}
	onedit={(m, text) => edit(m.id, text)}
	ondelete={(m) => remove(m.id)}
/>
```

A message can carry `replyTo` (an id, or `{ id, author, text }` for one that isn't loaded), `reactions` (`{ key, count, mine, by }`), `edited`, `deleted` and `pinned`. `scrollToMessage(id)` (with `bind:this`) scrolls to a message and highlights it; for one that isn't loaded it calls `onjump(id)`, which loads the messages around it and sets `hasNewer`, and `onloadnewer` and `onlatest` walk back to the present. `actions` replaces the action bar with a snippet of your own (the context menu stays), `menu(message, items, where)` changes the items of More (`where` is `'more'`) and of the context menu (`'context'`), `quickReactions` sets the bar's reactions (👍 ❤️ 😂 🎉 😮 🙏 with `emoji`, else 👍 ❤️ 😂 🎉 😮 😢), `onreply` is called on Reply besides setting `replyingTo`, and `addReaction` replaces the add-reaction button under the reactions. `bind:draft` holds the composer's text, to keep a draft per room or fill it in. `oninput(text)` is called each time the user changes that text, and not when your code sets it, so it can send your own "is typing":

```svelte
<ChatThread {messages} me={me.id} bind:draft={drafts[room]} oninput={(text) => typingNotice(room, text !== '')} onsend={send} />
```

Delete shows on your own messages and deletes at once. `canDelete(message)` widens it, such as to others' messages for a moderator; on another's message the item is "Remove…", which asks "Remove Ada's message?" with an optional reason, and `ondelete(message, reason)` gets the reason, or `undefined` when none was given. `onpin(message)` adds Pin, or Unpin for a message whose `pinned` is true, to the messages `canPin(message)` allows (all by default):

```svelte
<ChatThread {messages} me={me.id} canDelete={(m) => m.author.id === me.id || isModerator} ondelete={(m, reason) => redact(m.id, reason)} onpin={(m) => togglePin(m.id)} />
```

A media message (an image or video alone, or one over text) has no Edit, and no Copy text when the file name is all its text. `onsave(message)` adds Save and `onshare(message)` adds Share to a media message's menu, for the app to save the file to the device's photos (`saveToPhotos` from `@ternkit/tern/device`, see [Device APIs](native/device-apis.md#saving-to-photos)) and to share it (`navigator.share` with the file):

```svelte
<ChatThread
	{messages}
	me={me.id}
	onsave={(m) => saveToPhotos(photos[m.id].url, { name: photos[m.id].name })}
	onshare={async (m) => navigator.share({ files: [new File([await (await fetch(photos[m.id].url)).blob()], photos[m.id].name)] })}
/>
```

(`photos` is where the app keeps each message's file.)

In Tern Native a long press on a bubble opens the platform's own context menu: on iOS the bubble lifts out of the dimmed thread with a `UIMenu` of the quick reactions as a palette on top (iOS 17 and later; the ones you gave are selected) and the actions under it with SF Symbols (Reply, Copy text, Edit, Save, Share, Pin, Delete in red), and on Android a popup card by the bubble, on its side, with the reactions as its top row. "Add reaction…" is the first action and opens the picker as a sheet. In a browser the context menu lines up with the bubble's side, under it or over it: the end for yours, the start for others'. A touch doesn't focus its first item, so no focus ring shows; the keyboard still does.

Media bubbles have a hairline over their edge (`--tern-chat-media-ring`, the separators' colour by default), so a light image keeps its rounded corners on a light thread, and in the phone look a media bubble's time sits above its reaction badges.

### Phone look

On a phone a thread looks like a phone's chat app; on a desktop as before. `look="auto"` (the default) gives Tern Native and touch screens (`pointer: coarse`) the phone look, `look="phone"` gives it to every screen and `look="desktop"` to none. In the phone look:

- **Reactions** are small badges over the bubble's bottom edge, at its outer corner.
- **The last bubble** of an author's group has a sharper corner on the author's side, as a tail.
- **Latest messages** is a round ↓ button over the thread with an unread badge, not a strip.
- **The composer's** send button sits inside the field and shows once there is text or a file; the attach button is a "+".

Both looks share the rest. An image or video alone is the bubble: rounded, no frame, its time small at the bottom over a scrim. With text under it, the coloured bubble stays and the image fills its top. `ChatThread` finds a message snippet (`message`) that draws only `<img>`, `<video>` or `<picture>`, or starts with one; set `media: true` on a message to say so yourself, `media: 'top'` for an image over text, and `media: false` to turn the finding off. Avatars sit at the bottom of their bubble, and names show over others' groups only when more than one other person writes (`authors="auto"`; `"always"` or `"never"`).

```svelte
{#snippet body(m)}
	{#if m.image}<img src={m.image} alt={m.alt} width="240" height="180" />{/if}
	{#if m.text}<span>{m.text}</span>{/if}
{/snippet}

<ChatThread {messages} me={me.id} message={body} onsend={send} attachOptions={[{ label: 'Location', onselect: shareLocation }]} />
```

The colours and shapes are tokens, on the thread or any parent:

| Token | What it sets |
| --- | --- |
| `--tern-chat-bg` | the thread's background |
| `--tern-chat-own-bg`, `--tern-chat-own-fg` | your bubbles (the accent) |
| `--tern-chat-other-bg`, `--tern-chat-other-fg` | others' bubbles |
| `--tern-chat-radius` | a bubble's corners (`1rem`) |
| `--tern-chat-joined` | the corners where an author's bubbles meet (`0.375rem`) |
| `--tern-chat-tail` | the last bubble's corner on the author's side (phone: `0.3125rem`) |
| `--tern-chat-reaction-bg` | a reaction's badge |
| `--tern-chat-reaction-overlap` | how far reactions reach over the bubble (phone: `0.625rem`) |
| `--tern-chat-chip-height` | a reaction badge's height (phone: `1.625rem`) |

`Composer` is the thread's field, and works alone. A trigger says what a character suggests, how a suggestion looks and what it inserts:

```svelte
<script lang="ts">
	import { Composer, type ComposerTrigger } from '@ternkit/tern/ui';

	const triggers: ComposerTrigger[] = [
		{
			char: '@',
			search: (q) => fetch(`/api/people?q=${encodeURIComponent(q)}`).then((r) => r.json()),
			label: (p) => p.name,
			insert: (p) => `@${p.handle}`
		},
		{ char: ':', minLength: 1, search: (q) => emoji.filter((e) => e.name.startsWith(q)), label: (e) => `${e.char} :${e.name}:`, insert: (e) => e.char }
	];
	let files = $state<File[]>([]);
</script>

<Composer {triggers} bind:files onattach={(added) => added.every((f) => f.size < 10_000_000)} onsend={(text, { files }) => post(text, files)} />
```

`VirtualList` alone is a feed of rows of any height. Give rows a `key`, and prepend older ones in `onreachstart`:

```svelte
<VirtualList items={posts} key={(p) => p.id} estimatedRowHeight={80} height="100%" label="Posts" onreachstart={loadOlder}>
	{#snippet row(post)}<Post {post} />{/snippet}
</VirtualList>
```

Tables use `<table class="tern-table">`, and `.tern-sr-only` hides text visually while keeping it for screen readers.

### Emoji picker

`EmojiPicker` shows the system's emoji as text, no images. Names and search are in German on German pages (`de`, `de-AT`, …) and in English elsewhere; English words, shortcodes such as `:+1:` and emoticons such as `:D` match everywhere, and so does `fröhlich` for `frohlich`. It has a "Recently used" tab and category tabs, and leaves out emoji newer than the system's font can draw, so none shows as a box or "?": in a browser it draws one emoji of each Emoji version on a canvas, in Tern Native it measures them with the system's fonts; it checks once per page. Its labels ("Search emoji", the categories, the skin tones, "No emoji found") are in English and German. The footer, which names the emoji under the pointer or focus, leaves out that preview on touch and narrow screens.

The data loads when a picker first opens, or when an embedded one scrolls into view, as chunks of their own: 57 kB gzipped, plus 36 kB of German names on German pages. The picker's own code is about 7 kB gzipped, and only in apps that import it. It comes from [emojibase-data](https://github.com/milesj/emojibase) 18.0.0 (MIT; the license is in `@ternkit/tern/dist/ui/emojibase/LICENSE`), trimmed to the English and German names, tags and shortcodes by `packages/tern/scripts/emoji-data.mjs`.

```svelte
<script lang="ts">
	import { Button, EmojiPicker } from '@ternkit/tern/ui';
	let status = $state('');
</script>

<!-- Part of the page -->
<EmojiPicker label="Status emoji" onpick={(emoji) => (status = emoji)} />

<!-- A popover next to its button; a bottom sheet on phones -->
<EmojiPicker skinTones onpick={(emoji) => (status = emoji)}>
	{#snippet trigger(props)}<Button variant="secondary" {...props}>Set status</Button>{/snippet}
</EmojiPicker>
```

- **Where it opens:** with `trigger`, it is a popover next to the button on wide screens and a bottom sheet on screens up to 40rem wide; `sheet={true}` always uses the sheet, `sheet={false}` never. Without a trigger, `anchor` (an element, or a point) and `bind:open` open it next to anything, such as a context menu's target. With neither, it is part of the page.
- **Picking:** `onpick(emoji, { name, tone, entry })` gets the emoji in the chosen skin tone. A popover or sheet closes after a pick (`closeOnPick={false}` keeps it open) and focus goes back to what opened it.
- **Recents and skin tone:** kept in localStorage (`tern.emoji.recent`, `tern.emoji.tone`) and shared by the pickers on the page. To store them yourself, such as in the user's profile, bind them: `bind:recent={user.emoji}` and `bind:skinTone={user.tone}`, or pass them with `onrecent` and `onskintone`. `storage={false}` keeps them for the page only. Recents hold emoji without skin tones and show them in the current one; `recentLimit` (24) caps them.
- **Skin tones:** `skinTones` shows the choice: default, then light to dark. Emoji without tones stay as they are.
- **Quick reactions:** `quickReactions` is 👍 ❤️ 😂 🎉 😮 🙏, for a row of buttons or a menu.

`Composer` and `ChatThread` take the picker as `emoji={EmojiPicker}`, or `emoji={{ picker: EmojiPicker, skinTones: true }}` with its props. The composer gets an emoji button that inserts at the caret; in the thread, the action bar's picker button, "Add reaction…" in More and in the context menu, and the add-reaction button open the picker, and its composer gets the button. They take the component rather than importing it, so an app that doesn't pass it doesn't load it:

```svelte
<script lang="ts">
	import { ChatThread, EmojiPicker } from '@ternkit/tern/ui';
</script>

<ChatThread {messages} me={me.id} onsend={send} onreact={(m, key) => toggle(m.id, key)} emoji={EmojiPicker} />
```

In a `ContextMenu`, put the quick reactions in a `row` and open the picker from an item with `anchor` set to the menu's target:

```svelte
<script lang="ts">
	import { ContextMenu, EmojiPicker, quickReactions, type MenuItem } from '@ternkit/tern/ui';
	let target = $state<HTMLElement>();
	let picking = $state(false);
	const items: MenuItem[] = [
		{
			label: 'Reactions',
			row: [
				...quickReactions.map((k) => ({ label: k, ariaLabel: `React with ${k}`, onselect: () => react(k) })),
				// After the menu has closed and given focus back.
				{ label: 'More reactions…', icon: smile, onselect: () => setTimeout(() => (picking = true)) }
			]
		},
		{ separator: true },
		{ label: 'Copy text', onselect: copy }
	];
</script>

{#snippet smile()}<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16">…</svg>{/snippet}

<ContextMenu label="Message actions" {items}><div bind:this={target} tabindex="-1">…</div></ContextMenu>
{#if target}<EmojiPicker anchor={target} bind:open={picking} onpick={react} />{/if}
```

`searchEmoji(data, query)` and `loadEmojiData(locale)` search the same data for UI of your own, such as a `:` trigger in a `Composer`.

### People pickers

`MultiCombobox` picks several values, such as the people for a new chat. Chosen ones show as chips inside the field, before the text, and wrap onto more lines; `bind:value` is a `string[]` in the order they were picked. With `name`, each value posts as a hidden input, which Go reads as `[]string`. In a `Field` it takes the label, description, error and `required`, as `Combobox` does.

```svelte
<script lang="ts">
	import { api } from '$api';
	import { Field, MultiCombobox, type Option } from '@ternkit/tern/ui';

	let found = $state<Option[]>([]);
	let to = $state<string[]>([]);
	async function search(q: string) {
		const people = await api('GET /api/people', { query: { q } });
		found = people.map((p) => ({ value: p.id, label: p.name, description: p.address, avatar: p.avatarURL ?? '' }));
	}
</script>

<Field label="To">
	<MultiCombobox options={found} bind:value={to} onsearch={search} placeholder="Search people" name="to" />
</Field>
```

- **Options:** the `Option` type of `Combobox`: `label`, a `description` line (such as a Matrix address), `group` and `disabled`. `avatar` shows an `Avatar` before the label, in the list and on the chip: an image URL, or `''` for the label's initials. The `leading` snippet, `Snippet<[Option]>`, draws something else before an option in the list instead, such as a presence dot.
- **Searching:** without `onsearch` it filters `options` as you type. With `onsearch(query)`, it calls it `debounce` milliseconds (200) after typing stops, and you set `options` from the results; it says "Searching…" until they arrive. Opening the list while `options` is empty calls it too, and after a pick the text clears and `onsearch('')` runs: return suggestions for an empty query, or none.
- **Chosen options are left out of the list,** rather than shown as selected, so the list only offers people you can still add.
- **Labels of chosen values:** a chip keeps its option's label after a new search drops the option. For values the component hasn't seen, such as an initial value, pass their options as `selected`, or a `labelOf(value)` function; without either, the chip shows the value.
- **Keyboard:** ArrowUp and ArrowDown move in the list, Enter adds the active option, Escape closes the list and then clears the text. In the empty field, Backspace or Left focuses the last chip's remove button (the chip is ringed and a screen reader reads "Remove Ada Lovelace"); a second Backspace or Delete removes it and goes back to the field. Left and Right move among the chips, Home goes to the first, Right from the last, End or Escape go back to the field, and typing a letter on a chip types it into the field. The remove buttons are out of the Tab order, so Tab leaves the control in one step.
- **`max`:** once that many are chosen, the field is read-only and the list says "You can choose up to 2." instead of offering options.
- **Other props:** `placeholder` (shown while nothing is chosen), `empty` (the text when nothing matches), `disabled`, `size`, `label` outside a Field, `id` for the text input, and `onchange(value, selected)` with the chosen options.

**On a phone, in a sheet,** `inline` puts the list in the flow under the field instead of in a popover. It is always shown, and in a `Sheet` it fills the sheet's free height, with the field above it and the footer below; a bottom sheet then opens at its full height, so it doesn't grow and shrink as the list filters. Escape clears the text first, then closes the sheet.

```svelte
<Sheet bind:open side="bottom" title="New chat" initialFocus={() => document.getElementById('new-chat-to')}>
	<MultiCombobox id="new-chat-to" label="People" options={found} bind:value={to} onsearch={search} inline />
	{#snippet footer()}<Button disabled={to.length === 0} onclick={start}>Start chat</Button>{/snippet}
</Sheet>
```

### Keyboard shortcuts

`hotkey(combo, handler, options?)` listens for a shortcut on the whole page and returns a function that stops, for `$effect`:

```svelte
<script lang="ts">
	import { hotkey } from '@ternkit/tern/ui';
	$effect(() => hotkey('mod+alt+n', () => (newChat = true)));
	$effect(() => hotkey('c', () => (newChat = true)));
</script>
```

- **Combos:** modifiers and a key joined by `+`, in any case. `mod` is ⌘ on Apple devices and Ctrl elsewhere; `ctrl`, `alt`, `shift` and `meta` are themselves. The key is `e.key`'s name: `k`, `/`, `?`, `Escape`, `ArrowUp`, `+` (or `plus`). A combo needs exactly its modifiers. Shift counts for letters and named keys; a symbol such as `?` matches whether or not the layout needs Shift for it. With `alt`, on a Mac the physical key (`e.code`) matches too, as Option changes `e.key` (Option+N is a dead key).
- **While typing:** a combo without `mod`, `ctrl`, `meta` or `alt`, such as `c` or `/`, doesn't fire while focus is in an input, textarea, select or contenteditable, so it can be typed. `whileTyping: true` fires there anyway, `false` never does.
- It ignores keys while an input method composes text (`e.isComposing`), and repeats while a key is held unless `repeat: true`. It calls `preventDefault` when it fires, unless `preventDefault: false`. `target` listens somewhere other than `window`.
- **Combos the page never gets:** browsers keep some for themselves, such as Ctrl/⌘+N, ⌘T, ⌘W, ⌘Q, Ctrl+Tab and Ctrl+Shift+T, and some systems take others. For a new chat, use `mod+alt+n`, or a single key such as `c` that is ignored while typing.

`parseHotkey(combo)`, `matchesHotkey(event, parsed)` and `isEditable(target)` are the same checks, for a handler of your own. `Command`'s `hotkey` prop uses it: ⌘ or Ctrl with the key.

### Sortable lists

`SortableList` shows `items` in their order and calls `onreorder({ key, from, to })` when a row is dropped somewhere else: `to` is the row's index in the reordered list. Move the row in `onreorder` right away, with `reorder`; until `items` changes, the row goes back to where it was. `key` is a field's name (`key="id"`) or a function, and `itemLabel` names a row in its handle and the announcements:

```svelte
<script lang="ts">
	import { SortableList, reorder } from '@ternkit/tern/ui';

	let { data } = $props();
	let rooms = $state(data.rooms);
</script>

<SortableList items={rooms} key="id" label="Favourites" itemLabel={(r) => r.name} onreorder={({ from, to }) => (rooms = reorder(rooms, from, to))}>
	{#snippet row(room)}<a href="/rooms/{room.id}">{room.name}</a>{/snippet}
</SortableList>
```

Matrix keeps a room's place under a tag such as `m.favourite` as an `order` from 0 to 1. `moveOrder(orders, from, to)` gives the moved room an order between its new neighbours', so a move writes one room's tag; `orderBetween(prev, next)` is the same for two orders (a missing `prev` is 0, a missing `next` 1). When no number lies between, such as two rooms with the same order or about fifty moves into the same gap, both throw a `RangeError`: write fresh orders for the whole list from `evenOrders(count)`.

```ts
import { evenOrders, moveOrder, reorder, type SortableMove } from '@ternkit/tern/ui';

function moved({ from, to }: SortableMove) {
	const next = reorder(rooms, from, to);
	try {
		const order = moveOrder(rooms.map((r) => r.order), from, to);
		next[to] = { ...next[to], order };
		setTag(next[to].id, 'm.favourite', order);
	} catch {
		const orders = evenOrders(next.length);
		next.forEach((r, i) => setTag(r.id, 'm.favourite', orders[i]));
	}
	rooms = next;
}
```

`disabled` turns reordering off, such as while a move is saved. With reduced motion the other rows jump to their places instead of sliding.

`gap` sets the space between rows (`0.25rem` by default), such as `gap="0.5rem"`. `handle={false}` hides the handles: the whole row drags, with the mouse once it moves a few pixels and on a touch screen after a hold, and a row's handle shows only while the keyboard focuses it, to move the row by keys. A row dragged past the end of the list, or below it, lands last, and one dragged above it lands first.

#### Edit mode

`editing` (bindable, `false` by default) puts the list in the reorder mode of a phone's list, as Mail's and Reminders' edit mode or a chat list's "Edit Pins". The page turns it on and off from its own controls, such as a "Reorder" item in the bar's menu and a "Done" bar button; `onreorder` is the same as for a drag:

```svelte
<script lang="ts">
	import { SortableList, reorder } from '@ternkit/tern/ui';

	let { data } = $props();
	let chats = $state(data.chats);
	let editing = $state(false);
</script>

{#if editing}
	<button data-native-bar onclick={() => (editing = false)}>Done</button>
{:else}
	<div data-native-bar="menu" data-native-icon="ellipsis.circle">
		<button data-native-icon="arrow.up.arrow.down" onclick={() => (editing = true)}>Reorder</button>
	</div>
{/if}

<SortableList items={chats} key="id" label="Chats" itemLabel={(c) => c.name} bind:editing onreorder={({ from, to }) => (chats = reorder(chats, from, to))}>
	{#snippet row(chat)}<a href="/chats/{chat.id}">{chat.name}</a>{/snippet}
</SortableList>
```

- **In Tern Native** each row gets the platform's grip at its trailing edge: a row is dragged by it, lifted, the other rows slide aside, with haptics, and the list scrolls near its edges. Taps on the rows do nothing while editing (links in them don't navigate), and their swipe actions and context menus are off. VoiceOver and TalkBack read each row as one element with the actions Move up, Move down, Move to top and Move to bottom, in the app's language. Without `editing` the native list shows no handles; rows move through their menu, as the gallery's Move submenu does. How it works, and the markup for a list of your own: [Reordering](native/gestures.md#reordering).
- **In a browser** rows drag as always, so `editing` only shows the handles of a list with `handle={false}`, which a keyboard or mouse user then sees. Links and menus keep working.

`disabled` ends edit mode without changing `editing`.

### QR codes

`QRCode` draws `value`, such as an invite or sign-in link, as a QR code. It encodes in the page (`encodeQR`, byte mode, versions 1 to 40, the mask with the lowest penalty), so it needs no server round trip, in a browser or in Tern Native, and draws one SVG path: crisp at any size, and native shapes in the app. `QRScanner` reads one: on iOS in Tern Native with [`scanQR()`](native/device-apis.md#scanning-qr-codes), in a browser with the camera and `BarcodeDetector`, and everywhere it offers a field to paste the link.

```svelte
<script lang="ts">
	import { goto } from '@ternkit/tern';
	import { QRCode, QRScanner } from '@ternkit/tern/ui';

	let { data } = $props(); // data.invite: https://chat.example.com/join/3f6c1b0e

	// A scanned or pasted text is untrusted: follow only your own links.
	function joinFrom(text: string) {
		const url = URL.canParse(text) ? new URL(text) : null;
		if (url?.origin === 'https://chat.example.com') goto(url.pathname + url.search);
	}
</script>

<QRCode value={data.invite} label="QR code for joining Acme" />

<QRScanner onscan={joinFrom} />
```

| `QRCode` prop | |
|---|---|
| `value` | The text; its UTF-8 bytes go in the code. Up to 2331 bytes at level M; a longer text shows a message instead |
| `label` | The accessible name (required): the code is an image named for screen readers, such as "QR code for joining Acme" |
| `size` | Width and height in pixels, the quiet zone included. Default: 192 |
| `level` | Error correction, `L`, `M`, `Q` or `H`: about 7, 15, 25 or 30 % of the code can be covered or damaged and it still reads. Default: `M`. A higher level makes a denser code |
| `color`, `background` | Default: black on white |
| `quietZone` | The light margin, in modules. Default: 4, as the standard asks; scanners find a code without one less reliably |
| `logo` | A snippet in the middle, such as the app's icon on a light square. It raises the level to `H`, which reads with the covered modules |

The code stays black on white in dark mode on purpose: many phone cameras and scanner apps don't read a light code on a dark ground, and every one needs the quiet zone lighter than the code. Choose other colors only with strong contrast and a light background.

`QRScanner` calls `onscan(text)` with what it read or what was pasted, trimmed; check it as untrusted input (it may be any link). What it shows depends on the device:

- **Tern Native on iOS:** "Scan QR code" opens the full-screen scanner (`scanQR()`).
- **A browser with `BarcodeDetector`** (Chrome and Edge on Android and macOS, Samsung Internet): the camera's picture with a viewfinder in the page, through `getUserMedia`, and "Choose a picture" to read a photo or screenshot. The camera stops (its tracks end) when a code is read, on "Stop scanning", and when the component goes away.
- **Elsewhere** (Firefox, Safari, Chrome on Windows and Linux, Tern Native on Android, the iOS Simulator): a note that it can't scan here, or that the device has no camera. Tern doesn't decode QR codes from the camera itself.

When the camera is refused, missing or busy, a message says so in a status region, and the paste field ("Or paste the link") stays. `paste={false}` leaves the field out; `label`, `pasteLabel`, `placeholder` and `prompt` (the native scanner's line) change the texts. `scanProblem(error)` maps a camera or `scanQR` error to `denied`, `noCamera`, `busy`, `unsupported` or `failed` for UI of your own.

### Profile cards

`PersonCard` shows a person: their avatar with a presence dot, name, "Title · Department", company, presence and a status line, buttons of your own, contact rows and who they report to. It takes a `PersonCardData`; only `id` and `name` are needed, and a field that is missing or empty leaves its row out:

```svelte
<script lang="ts">
	import { Button, PersonCard, type PersonCardData } from '@ternkit/tern/ui';

	const ada: PersonCardData = {
		id: 'ada',
		name: 'Ada Lovelace',
		avatar: '/avatars/ada.jpg',
		presence: 'busy',
		title: 'Staff Engineer',
		department: 'Platform',
		company: 'Analytical Engines',
		status: 'In a meeting until 14:00',
		email: 'ada@example.com',
		phone: '+49 30 1234-567',
		mobile: '+49 170 555 0101',
		office: 'Berlin, 3rd floor',
		manager: { id: 'grace', name: 'Grace Hopper', title: 'Engineering Manager' }
	};
</script>

<PersonCard person={ada} onperson={(p) => goto(`/people/${p.id}`)}>
	{#snippet actions(p)}
		<Button size="sm" onclick={() => message(p)}>Send message</Button>
		<Button size="sm" variant="secondary" href="tel:+49301234567">Call</Button>
	{/snippet}
</PersonCard>
```

- **Presence:** one of `available` (green), `busy` (red: in a call or a meeting), `do-not-disturb` (red with a bar: notifications muted), `away` (amber: idle or stepped out) and `offline` (a hollow ring). The dot on the avatar is decoration; the presence is also written out under the name. `presences` lists them.
- **Contact rows:** email is a `mailto:` link; phone and mobile are `tel:` links that dial the digits with a leading `+` (`+49 (30) 1234-567` dials `+49301234567`), showing the number as written; the office is text.
- **Manager:** a row with their avatar, name and title. With `onperson`, it is a button that calls `onperson(manager)`, such as to show their card; without it, plain text.
- **Loading:** `loading` shows placeholders in the card's shape, marked `aria-busy`.
- **Frame:** on its own it is a card with a border. Inside a `HoverCard` it leaves the frame to the hover card; `frame` sets it either way.

On a name or an avatar, put it in an interactive `HoverCard`:

```svelte
<HoverCard interactive label={ada.name}>
	{#snippet trigger(props)}<a href="/people/ada" {...props}>Ada Lovelace</a>{/snippet}
	<PersonCard person={ada} />
</HoverCard>
```

`ChatThread` takes `authorCard`, a snippet of a message's author and the message, and shows it as an interactive hover card on others' avatars and names. The name becomes a button that opens it, for the keyboard; without `authorCard` the thread looks and reads as before:

```svelte
<ChatThread {messages} me={me.id} onsend={send}>
	{#snippet authorCard(author)}<PersonCard person={profiles[author.id] ?? author} onperson={openProfile} />{/snippet}
</ChatThread>
```

A tap on the avatar or name opens the card; a long press on the message, the name included, still opens the message's context menu instead.

### Grouped lists

`ListGroup` and `ListRow` make a settings page: rounded groups of rows with a header and a footer, as in iOS Settings.

```svelte
<script lang="ts">
	import { ListGroup, ListRow, Avatar } from '@ternkit/tern/ui';
	let notify = $state(true);
	let name = $state('Ada Lovelace');
</script>

<ListGroup>
	<ListRow label="Ada Lovelace" description="Account, devices and sign-in" href="/account">
		{#snippet leading()}<Avatar src="/avatar.png" name="Ada Lovelace" size="3.75rem" />{/snippet}
	</ListRow>
</ListGroup>
<ListGroup header="Notifications" footer="Previews show a message's text on the lock screen.">
	<ListRow label="Allow notifications" bind:checked={notify} iconColor="#ff3b30">
		{#snippet icon()}<BellIcon />{/snippet}
	</ListRow>
	<ListRow label="Language" value="English" href="/language" />
</ListGroup>
<ListGroup header="Profile">
	<ListRow label="Name" bind:text={name} autocomplete="name" />
</ListGroup>
<ListGroup>
	<ListRow label="Sign out" destructive onclick={signOut} />
</ListGroup>
```

What a row is follows from its props:

| Props | The row |
|---|---|
| `href` | A link, with a chevron. |
| `onclick` | A button, with a chevron unless it is `destructive`. |
| `checked` (bind it) | A switch: the whole row toggles it, and screen readers read one switch named by the label. `onchange` gets the new state; `name` posts `on` in a form. |
| `text` (bind it) | An inline text field after the label, labelled by it; `placeholder`, `type`, `inputmode`, `autocomplete` and `name` go to the input. |
| none of these | Text: the label and its `value`. |

Every row takes `description` (a second line), `value` (text at the end, such as the current setting), `icon` (a snippet in a coloured tile, `iconColor`), `leading` (anything before the label, such as an `Avatar`), `trailing` (anything before the chevron, such as a `Badge`), `chevron` to show or hide the chevron, `destructive` (red) and `disabled`.

On the web the groups are rounded cards with hairline separators that start after the icon. In [Tern Native](native/ui.md) they take the iOS look: system grouped background colours (`--tern-grouped-*`), inset-grouped rows with the platform's switch, and the larger corners of iOS 26. On Android they are Material lists: no separators or chevrons, section headers in the accent colour, round icons. Give the page the grouped background with `background: var(--tern-grouped-bg)` on the page or its body.

### Overlays

Popovers, menus, tooltips and hover cards open in the browser's top layer, through the Popover API. A scrolling container or a `z-index` never clips them, and they flip and shift to stay on screen. Choose where they go with `side` (`top`, `bottom`, `left`, `right`) and `align` (`start`, `center`, `end`).

Every floating surface (menus and context menus, `SelectMenu`, `Combobox` and `MultiCombobox` lists, popovers, `DatePicker` and `TimePicker`, tooltips, hover cards, `NavigationMenu` panels and `FilterBar` values) opens out of what it's anchored to: a fade, a scale from 0.96 and a 4px slide from that side, with `transform-origin` toward it. It closes the same way back, a little faster. Closing never waits for the motion: focus returns and Escape is done at once, and the closing surface takes no clicks and is hidden from screen readers right away. The timing comes from `--tern-duration` and `--tern-ease-out` for opening and `--tern-duration-exit` and `--tern-ease-in` for closing. With `prefers-reduced-motion` they appear and go at once. Your own floating element gets the same motion with class `tern-float` and `data-side` set to the side of its anchor it opens on (`bottom` when unset); when an `{#if}` removes it, `out:floatOut` from `@ternkit/tern/ui` plays the exit.

Triggers are your own elements. The component passes the attributes they need through a snippet, so spread them on:

```svelte
<Popover title="Dimensions">
	{#snippet trigger(props)}<Button variant="secondary" {...props}>Set width</Button>{/snippet}
	<Field label="Width"><Input bind:value={width} /></Field>
</Popover>
```

Menus take items:

```ts
const items: MenuItem[] = [
	{ label: 'New file', shortcut: '⌘N', onselect: create },
	{ label: 'Open recent', items: recent.map((f) => ({ label: f.name, onselect: () => open(f) })) },
	{ separator: true },
	{ heading: 'View' },
	{ label: 'Word wrap', type: 'checkbox', checked: wrap, onselect: () => (wrap = !wrap) },
	{ label: 'Delete', danger: true, onselect: remove }
];
```

A `HoverCard` opens after `openDelay` (500 ms) of hovering, at once on focus, and closes `closeDelay` (200 ms) after the pointer leaves it and its trigger; Escape closes it. It goes on `side` if it fits there, else on the other side, and a card taller than the room it has scrolls, so it never covers its trigger.

- **Plain** (the default): a short preview, linked as the trigger's description, so a screen reader reads it with the trigger. Keep links and buttons out of it.
- **`interactive`:** for a card with links or buttons, such as a `PersonCard`. It stays open while the pointer moves from the trigger to it, across the gap between them. The trigger is marked `aria-haspopup="dialog"` and `aria-expanded`, and the card is a non-modal `role="dialog"` named by `label`. The keyboard way in: focus on the trigger opens the card, and Tab moves into it, as it comes next in the page; Escape in it closes it and puts focus back on the trigger, and tabbing out of it closes it. A click on a trigger that isn't a link, such as a button, opens it at once.
- **Touch:** on a touch screen (a touch press, or a device without hover) and in Tern Native, a tap on the trigger opens the card as a `Popover` next to it, and on a narrow screen (under 40rem) as a bottom `Sheet` titled `label`; a second tap, a tap outside or Escape closes it. The tap doesn't follow a link trigger, so put the link inside the card as well. `sheet` is `'auto'` by default; `true` always uses the sheet, `false` never.
- **Triggers:** spread the props onto a link or a button, after its own attributes, as they include `onclick` and pointer handlers. The card is a `<div>` next to the trigger: put the `HoverCard` in a `<div>` or `<span>`, not inside a `<p>`.

An item can have an `icon` (a snippet) before its label, and an `ariaLabel` when its label says too little. `row` puts items side by side on one line, each showing its icon or label, such as reactions: `{ label: 'Reactions', row: [{ label: '👍', ariaLabel: 'React with 👍', type: 'checkbox', checked: mine, onselect }] }`.

### Toasts

Put one `Toaster` in the root layout and call `toast()` from anywhere. Toasts stack like cards: the newest in front, at most `visibleToasts` of them, the older ones smaller and peeking out behind it. Hovering, focusing or tapping the stack opens it into a list. A toast swiped toward the toaster's edge flies off; a shorter or slower drag snaps back.

```svelte
<script lang="ts">
	import { Button, toast } from '@ternkit/tern/ui';

	async function save() {
		toast.promise(api.save(draft), {
			loading: 'Saving…',
			success: (r) => `Saved ${r.name}`,
			error: (e) => `Could not save: ${(e as Error).message}`
		});
	}
</script>

<Button onclick={save}>Save</Button>
<Button onclick={() => toast('Message archived', { action: { label: 'Undo', onClick: restore } })}>Archive</Button>
```

| Call | Shows |
|---|---|
| `toast(message, options?)` | a neutral toast; returns its id |
| `toast.success`, `toast.error`, `toast.warning`, `toast.info` | a toast in that tone, with its icon |
| `toast.loading(message, options?)` | a spinner; it stays until it is updated by its id or dismissed |
| `toast.promise(promise, { loading, success, error, description?, finally? })` | a loading toast that turns into the success or the error toast. `success` and `error` may be functions of the result or the error. Without `error`, a rejection closes it. Takes a promise or a function that returns one |
| `toast.custom(snippet, options?)` | a toast drawn by a snippet, which gets `{ id, dismiss }` |
| `toast.dismiss(id?)`, `dismiss(id?)` | closes one toast, or all of them without an id |

The options:

| Option | Meaning |
|---|---|
| `id` | an id of your own. A toast with the id of one that is shown updates it in place, and its timer starts again |
| `description` | a second line |
| `tone` | `neutral`, `success`, `danger`, `warning`, `info` or `loading` |
| `duration` | milliseconds; `0` or `Infinity` keeps it until it is dismissed. By default 5 s, 8 s for errors, or the Toaster's `duration` |
| `action`, `cancel` | `{ label, onClick }`: a button, and a quieter one beside it. A click runs `onClick` and closes the toast, unless `onClick` calls `event.preventDefault()` |
| `icon` | text such as an emoji, a snippet, or `null` for none, instead of the tone's icon |
| `important` | announced at once (`aria-live="assertive"`), as errors are |
| `dismissible` | `false`: no close button, swipe or Escape |
| `closeButton`, `richColors` | this toast's own value of the Toaster's prop |
| `onDismiss(t)`, `onAutoClose(t)` | run when it is closed by a button, a swipe, Escape or `dismiss()`, or when its time is up |

`Toaster`'s props:

| Prop | Default | Meaning |
|---|---|---|
| `position` | `bottom-right` | `top-left`, `top-center`, `top-right`, `bottom-left`, `bottom-center` or `bottom-right`. New toasts come in from that edge |
| `expand` | `false` | always show the list, not the stack |
| `richColors` | `false` | backgrounds tinted in the tone; otherwise a neutral surface with a coloured icon |
| `closeButton` | `true` | a close button on each toast. On by default, so a toast can be closed without a swipe or a keyboard |
| `visibleToasts` | `3` | how many show at once; the rest wait, and their timers with them |
| `duration` | | the time for toasts that don't give their own |
| `gap` | `14` | pixels between toasts in the open list |
| `offset` | `1.5rem` | the distance from the screen's edges, in pixels or any CSS length |
| `hotkey` | `alt+t` | the keys that move the focus to the toasts (see [Keyboard shortcuts](#keyboard-shortcuts)), or `false` |

Under 600px the toasts span the screen, `1rem` from its edges. With `prefers-reduced-motion` they fade in and out instead of moving. A toast's timer waits while the stack is open, while one is dragged and while the page is hidden.

The look is tokens, on the Toaster or any parent:

| Token | What it sets |
|---|---|
| `--tern-toast-width` | a toast's width (`356px`) |
| `--tern-toast-offset`, `--tern-toast-offset-mobile` | the distance from the edges (`1.5rem`, and `1rem` under 600px) |
| `--tern-toast-gap` | set from `gap` |
| `--tern-toast-bg`, `--tern-toast-fg`, `--tern-toast-muted`, `--tern-toast-border` | the surface, its text, the description and close button, and the border |
| `--tern-toast-radius`, `--tern-toast-shadow` | the corners and the shadow |
| `--tern-toast-success`, `-danger`, `-warning`, `-info` | the icons' colours (success, danger, warning, accent) |
| `--tern-toast-success-bg`, `-fg` (and for `danger`, `warning`, `info`) | the rich colours |
| `--tern-toast-action-bg`, `--tern-toast-action-fg`, `--tern-toast-cancel-bg` | the action and cancel buttons |

[examples/ui](../examples/ui)'s Toasts page (`/toasts`, under More in the app) shows every kind, position and option.

### Charts

```svelte
<LineChart
	title="Traffic"
	data={days}
	x="day"
	series={[{ key: 'pageviews', label: 'Pageviews' }, { key: 'visitors', label: 'Visitors' }]}
/>
```

- **Data:** rows of plain objects. `x` may hold dates (`Date` or ISO strings, which get a time axis), numbers or categories.
- **Colors:** series take `--tern-chart-1` to `--tern-chart-8` in order. The palette is validated for color vision deficiencies on Tern's surfaces in light and dark mode. A ninth series is a sign to fold the rest into "Other", as `DonutChart` does.
- **Reading values:** hover shows every series at that point. Focus the chart and use the arrow keys to hear them. "Show data" shows them all as a table.

## Forms

`Form` checks the rules of a [`kit.FormAction`](guide.md#validating-forms) as the user types, and shows the server's errors after a post:

```svelte
<Form rules={forms.default} {form} bind:submitting>
	<Field label="Email" name="email" description="We'll only email you about your account.">
		<Input type="email" autocomplete="email" />
	</Field>
	<Checkbox name="terms">I accept the terms</Checkbox>
	<Button type="submit" loading={submitting}>Create account</Button>
</Form>
```

- **`name` on `Field`:** the control inside posts under it, the Field shows its error and knows whether it's required, and the control refills with what was posted after a failure without JavaScript.
- **When it checks:** a field once the user has changed and left it, then as they type; everything on submit, without posting while anything is wrong. The first problem gets focus and a status line says how many there are.
- **Server errors:** `kit.FieldError` and the rules' own messages land on their fields; `kit.FormError` shows above the form.
- **Without JavaScript:** the controls are ordinary form elements, so the browser posts and Go answers with the same errors.

Outside a `Form`, pass `error` to a `Field` yourself.

## Developer tools

For dashboards that show developers their own systems, such as deployments, logs and settings ([ADR 0031](adr/0031-tern-ui-for-developer-tools.md)):

| Component | |
|---|---|
| `CodeBlock` | code highlighted on the server for Go, JavaScript and TypeScript, JSON, YAML, shell, SQL, HTML, Svelte and CSS, with `lineNumbers`, `marked` lines (`'3-5,8'`), a `title` and a copy button. It is a focusable scrolling region |
| `CopyButton` | copies `text`, or what a function returns, and says "Copied" to screen readers. It works on pages served without HTTPS too |
| `Diff` | the lines that changed between `before` and `after`, highlighted like `CodeBlock`, as `<ins>` and `<del>` that screen readers hear as added and removed. Unchanged runs fold away, with a button to show them |
| `StatusDot` | a state with its label, never color alone. `pulse` for something in progress; `hideLabel` keeps the label for screen readers only |
| `Timeline` | the steps of a process as an ordered list: done, current (`aria-current="step"`), error, pending or skipped, read out with each step. `horizontal` lays them side by side |
| `RelativeTime` | a `<time datetime>` saying "3 minutes ago" or "in 2 hours" in the current locale, with the exact time in a tooltip on hover and keyboard focus. All of them share one timer that redraws every 10 seconds under a minute, every minute under an hour, then hourly. `now` fixes the reference time |
| `Duration` | a length of time from `ms` or `seconds`, as "380 ms", "4.2 s", "1m 42s", "2h 5m" or "3d 4h", in a `<time datetime="PT1M42S">`. Screen readers hear it in words, such as "1 minute 42 seconds". `formatDuration` formats one in code |
| `CronInput` | a text input for a schedule that accepts exactly what `jobs.ParseSchedule` accepts: five fields with ranges, steps, lists and names, the macros, and `@every`. It describes the schedule in words ("At 09:00 on Monday") and lists the next runs in `timeZone`, the scheduler's `Location`. An invalid expression sets `aria-invalid`, a custom validity message and an announced error once the field is left. A presets menu fills common schedules |
| `NumberInput` | a native number input, so arrow keys, `min`, `max` and `step` work and it posts without JavaScript, with buttons that step and keep stepping while held, and a `unit` |
| `TagsInput` | several values under one `name`, which Go reads as `[]string`. Enter or a comma adds one, Backspace takes the last one back, pasting a list adds each, and adds and removals are announced |
| `FileUpload` | a drop zone around a native file input, so picking and dropping work without JavaScript. It lists the files with previews of images, checks `accept`, `maxSize` and `maxFiles`, and removes files from what posts. Check them again in Go with `storage.Receive` |
| `KeyValueEditor` | pairs such as environment variables, posted as `name_key` and `name_value` in the same order. `masked` hides values behind a show button, keys are checked against `keyPattern`, and pasting a `.env` file into a key adds every line |
| `VirtualList` | renders only the rows in view, for lists of thousands. With `rowHeight` every row has that height, the fastest; without it rows are measured as they render (`ResizeObserver`) and their offsets kept in a Fenwick tree. `key` gives rows an identity: adding rows above keeps the row in view where it was, so a feed can load older items at the top. `onreachstart` and `onreachend` load more near either end (a returned promise holds the next call, and after it the next waits for the rows at that end to change or for the reader to leave and come back, so a loader with nothing new is not called in a loop), `scrollToIndex` and `scrollToKey` align a row to the start, center, end or nearest edge, correcting as rows on the way are measured, and `follow` keeps it at the end as rows are added or the last row grows, until the user scrolls up |
| `LogViewer` | a `VirtualList` of log lines with ANSI colors, line numbers, times, levels, a search that narrows the lines and marks matches, Follow, "Jump to latest" and copying |
| `Tree` | the ARIA tree view: arrow keys, Home and End, type-ahead, `*` to open a level, and a roving tabindex. Items with `href` open their page; `meta` shows a size or count |
| `JsonViewer` | a JSON `value` as an ARIA tree with the keys of `Tree`. Each row is named "key: value", objects and arrays by their count ("{ 4 keys }"), and values are colored by type with their text unchanged. The focused or hovered row has buttons that copy its value and its path (`$.items[0].id`). Long arrays and objects show `pageSize` entries, then a "Show N more" row |
| `TraceWaterfall` | the `spans` of a trace as an ARIA tree, nested by `parentId`, each with a bar on a shared time axis. Rows are named like "GET /items, api, error, 42 ms, starts at 3 ms", in the order they show it. A service's color comes from the chart palette in a fixed order (`services`, then first appearance) and its name is always shown; an error has an icon and the word, not only a color. Enter or a click chooses a span (`selected`) and shows its attributes in a panel, which `detail` replaces |
| `Snippet` | a shell command with a copy button. The `$` prompt is hidden from screen readers and not copied. `variants` show as ARIA tabs; the choice applies to every Snippet in the same `group` and is remembered in localStorage, across visits and tabs. A command too long to fit scrolls sideways and then takes focus, so keys can scroll it |
| `Terminal` | a command line, not a terminal emulator: there is no cursor addressing, so full-screen programs don't run. The prompt is an input named "Command", with ArrowUp and ArrowDown for history, Ctrl+L to clear and Ctrl+C to cancel (`oncancel`). `oncommand` may return lines, a Promise, or an async iterable whose lines stream in while the prompt shows it is busy. The output is a `role="log"` region with ANSI colors that follows new lines unless scrolled up; new output is read out politely in batches, its first lines and a count of the rest, so a stream doesn't flood a screen reader. `write()` and `clear()` add and remove output from outside |

```svelte
<LogViewer title="Build output" lines={data.lines} />
<KeyValueEditor label="Environment variables" name="env" masked bind:value={env} />
```

```go
type Settings struct {
	Keys    []string `form:"env_key"`
	Values  []string `form:"env_value"`
	Domains []string `form:"domains"`
}
```

### Code editor

`CodeEditor` edits code with [CodeMirror 6](https://codemirror.net) ([ADR 0032](adr/0032-tern-ui-for-platforms.md)). It comes from its own entry, so apps that don't edit code bundle none of CodeMirror, and it loads in the browser only on pages that have one:

```svelte
<script>
	import { Field } from '@ternkit/tern/ui';
	import { CodeEditor } from '@ternkit/tern/ui/editor';
</script>

<Field label="tern.json" name="config" error={form?.errors?.config}>
	<CodeEditor language="json" bind:value={config} diagnostics={form?.problems} />
</Field>
```

| Component | |
|---|---|
| `CodeEditor` | a `<textarea>` that posts the code, with the code highlighted beside it on the server; CodeMirror takes over in the browser, and without JavaScript the textarea edits. Its editable element takes the Field's label and description. Tab indents; Escape, then Tab, moves focus on, which a hint tells screen readers. Search (⌘F / Ctrl+F), folding, bracket matching and ⌘/ to comment. `diagnostics` mark problems by line and column, underlined and listed for screen readers. Languages: Go, JavaScript, TypeScript, JSON, YAML, SQL, CSS, HTML, Svelte, Markdown, shell, `.env`, TOML and Dockerfile, each loaded when first used |

## Blocks

Whole screens, wired to Tern's plugins:

| Block | |
|---|---|
| `SignIn` | buttons for `plugins/oauth` providers, a "Sign in with a passkey" button for the `accounts` package (`passkey`), an email and password `Form` for your own action, "Keep me signed in", and the error `plugins/oauth` sends back in `?error=` |
| `SignUp` | name, email, password (its hint comes from the action's `min` rule), an optional confirmation and terms checkbox |
| `ForgotPassword` | asks for the email to send a reset link to, then says it's on its way |
| `ResetPassword` | a new password, and its confirmation, for the token in the email's link; or, for an expired link, a way to ask for another |
| `Devices` | the devices a user is signed in on, from `acc.Sessions`, with a sign-out button on each and one for all the others |
| `LinkedAccounts` | the providers connected to an account, from `acc.Identities`, with Disconnect, and Connect buttons for the others |
| `TwoStep` | two-step sign-in on an account page: a QR code and the secret while setting up, the recovery codes once, and turning it off |
| `TwoStepCode` | the code page after a password sign-in: six boxes that post when full, or a recovery code |
| `Passkeys` | a user's passkeys, from `acc.Passkeys`: add one (the browser asks for a fingerprint, face or screen lock), see when each was last used, remove one |
| `ActivityLog` | the audit log, from `acc.Activity` (a user's own) or `acc.TeamActivity` (with `showActor`): what happened, when, from which device and address, with failed sign-ins marked. `labels` words the app's own actions |
| `NewTeam` | the page that makes a team, for `acc.CreateTeam` |
| `TeamSwitcher` | a menu of the user's teams, from `acc.Teams`, that switches the current one, with a link to make a new team. It fits a `Sidebar`'s header |
| `TeamMembers` | a team's members, from `acc.Members`, with their roles, a role menu where the user's own role allows changing it, Remove, and Leave on the user's own row. The last owner isn't offered Leave |
| `TeamInvitations` | an invite form, by email and role, and the pending invitations with Cancel. Admins aren't offered the owner role |
| `TeamSettings` | renaming the team, and deleting it after typing its name, for its owners |
| `AcceptInvitation` | the page an invitation email links to: join, or sign up or in with the invited address first, or sign out of another account |
| `PricingTable` | the plans from `billing`, by month or year with the yearly saving, each with its price, trial, limits and features, and a button that posts to a checkout action, or links to sign up |
| `BillingSettings` | the plan that applies, when it renews, ends or its trial does, a failed payment, how much of each limit is used, and buttons for Stripe's portal and the pricing page |
| `Admin` | the `admin` package's screens, from `admin.Load`: a menu of resources, lists with search, filters, sorting and pages, and forms to create, edit and delete records ([Admin screens](admin.md)) |
| `ConsentScreen` | the approval page for `plugins/oidc`, showing who is signed in and what the app may do. It posts the decision back to the plugin, which checks the request again |

```svelte
<SignIn providers={data.providers} rules={forms.default} {form} error={data.error} signUpHref="/signup" />
```

For `ConsentScreen`, set `ConsentURL: "/consent"` in the `plugins/oidc` options and return the request from the page's load:

```go
func Load(ctx *kit.Ctx) (oidc.Consent, error) { return provider.ConsentRequest(ctx) }
```

`ConsentRequest` checks the client and its redirect address, sends signed-out users to sign in, and stops other sites from framing the page.

## Sizes

Controls come in three sizes: `sm` (28px), `md` (36px, the default) and `lg` (44px). That covers Button, Menu, Toggle, ToggleGroup, ButtonGroup, Input, Select, SelectMenu, Combobox, DatePicker, TimePicker, ColorPicker, DateRangePicker, NumberInput, PasswordInput, InputGroup, TagsInput, SearchBox, FilterBar and Pagination. A size sets the height, the text and the padding, so controls of one size line up in a row.

Set the size once on the row, not on each control:

```svelte
<div class="toolbar tern-size-sm">
	<Input type="search" aria-label="Search deployments" />
	<Menu items={actions}>More</Menu>
	<Button>Redeploy</Button>
</div>
```

- **One control:** pass `size`, such as `<Button size="sm">`. It wins over the row's size.
- **Groups:** `ButtonGroup` and `ToggleGroup` take `size` for everything in them.
- **Overlays:** a Dialog or Popover opened from a small toolbar starts at `md` again.
- **Your own controls:** use `--tern-control-height`, `--tern-control-font`, `--tern-control-pad` and `--tern-field-pad`, and they follow the size too. `--tern-control-height-sm`, `-md` and `-lg` change the scale.
- **Input and Select:** their `size` is the control size, not HTML's width-in-characters or rows. Set a width with CSS.

## Sidebar groups that fold

A group with `collapsible` gets a button as its label, which folds its links away. `closedGroups` has the ids of the folded groups; bind it to keep them. A group's id is its `id`, or its `label` without one, so give translated labels an `id`.

Kept in a cookie, the server renders the groups as the user left them, and nothing moves as the page loads:

```go
// layout.server.go
type Data struct {
	Closed []string `json:"closed"`
}

func LayoutLoad(ctx *kit.Ctx) (Data, error) {
	d := Data{Closed: []string{}} // for new visitors: everything open
	v, _ := ctx.Cookie("closed_groups")
	if v, err := url.QueryUnescape(v); err == nil && v != "" {
		d.Closed = strings.Split(v, ",")
	}
	return d, nil
}
```

```svelte
<script lang="ts">
	import { untrack } from 'svelte';
	import { Sidebar, type SidebarGroup } from '@ternkit/tern/ui';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
	const groups: SidebarGroup[] = [
		{ items: [{ label: 'Overview', href: '/' }] },
		{ label: 'Services', id: 'services', collapsible: true, items: [{ label: 'Email', href: '/email' }] }
	];
	let closed = $state(untrack(() => data.closed));
	$effect(() => {
		document.cookie = `closed_groups=${encodeURIComponent(closed.join(','))}; path=/; max-age=31536000; samesite=lax`;
	});
</script>

<Sidebar {groups} bind:closedGroups={closed}>{@render children()}</Sidebar>
```

The group with the link where the user is is open when a page loads, on the server too, and arriving in a folded group opens it and takes it out of `closedGroups`. The user can fold it again; its label is then marked as the link would be (`aria-current="true"`). Links in a folded group can't be focused. Collapsed to icons, the sidebar shows every link, and the drawer on phones shares the folded groups. Groups without `collapsible` or without a `label` don't fold.

## Sticky and fixed bars

A header, sidebar or toolbar with `position: sticky` or `fixed` twitches by a pixel while the page scrolls when it or anything in it sits between pixels. Browsers round such a bar to the screen's pixels differently from frame to frame. It happens with sizes that don't come out whole: `padding: 0.6rem` is 9.6px, `font-size: 0.95rem` with `line-height: 1.5` makes a 22.8px line.

In a bar, and in everything inside it:

- **Sizes in whole pixels:** heights, paddings, gaps, font sizes and line heights in `px`, or in `rem` that come out whole (`0.75rem` is 12px).
- **Line heights in `px`**, not unitless: `line-height: 20px`, not `1.5`.
- **No blur behind a sticky bar:** Safari twitches it too. Make a blurred bar `position: fixed`, with a spacer of its height under it.

`Header` and `Sidebar` follow these rules. In `tern dev`, the page measures its sticky and fixed bars after it loads and warns, in the browser's console, in the terminal and at `/__tern/dev/logs`, about each one that is off the pixel grid, naming the element and the file and line it's written in. `tern check` warns about such sizes in the sticky or fixed rules themselves.

## Owning a component

Most apps import the components and theme them with CSS variables. To change one beyond that, copy it into the project:

```
$ go tool tern ui add DataTable
  ✓ src/lib/ui/Checkbox.svelte
  ✓ src/lib/ui/DataTable.svelte
  ...
```

- **What it copies:** the component and the components and helpers it uses, from the installed `@ternkit/tern`, into `src/lib/ui` (`-dir` changes it). Imports of Tern's runtime point at `@ternkit/tern`.
- **Importing:** import from `$lib/ui/DataTable.svelte` instead. The copy is yours: updating Tern doesn't change it.
- **Running it again:** files already there are kept; `-force` replaces them. `tern ui list` lists the components.

## Theming

Every color, radius and shadow is a CSS custom property, so a theme is a few overrides:

```css
:root {
	--tern-accent: oklch(0.55 0.2 290);
	--tern-accent-hover: oklch(0.49 0.2 290);
	--tern-accent-soft: oklch(0.95 0.04 290);
	--tern-ring: oklch(0.62 0.18 290);
	--tern-radius: 14px;
}
```

- **Dark mode:** it follows the system. Set `data-theme="dark"` or `"light"` on `<html>` to choose.
- **Part of a page:** overrides on any element apply to the components inside it.
- **Motion:** `--tern-duration` (140ms) and `--tern-ease-out` for things that appear, `--tern-duration-exit` (100ms) and `--tern-ease-in` for things that leave. Under `prefers-reduced-motion` both durations are 0.
- **Tones:** `--tern-danger`, `--tern-success`, `--tern-warning` and `--tern-info`, each with a `-soft` background. Info is a blue apart from the accent; its text on its soft background has 4.5:1 or more in light and dark.
- **The full list:** see [theme.css](../packages/tern/src/ui/theme.css).

## Native

The components run in [Tern Native](native/README.md) apps unchanged, as native iOS and Android views: the same Svelte code, the same props, the same Go actions. [examples/ui](../examples/ui) is the gallery for both; its `tern.json` has a `mobile` section, so `go tool tern native dev` runs it on the iOS Simulator and `-android` in the emulator, with five tabs and the other pages under More. Screenshots, light and dark, are in [examples/ui/screenshots](../examples/ui/screenshots) (`native-*.png`).

Where a platform has its own control, the component becomes it (see [Tern UI on native](native/ui.md) for how):

| On the web | Natively |
|---|---|
| `AlertDialog` without fields | The system alert (`UIAlertController`, `AlertDialog`). `data-native-role="cancel"` and `"destructive"` (or class `danger`) on its buttons set their roles |
| `Dialog`, `Sheet`, `Drawer`, `AlertDialog` with a field | A bottom sheet with a grabber, sized to its content; swiping it down closes it as Escape does. A side `Sheet` is a bottom sheet too |
| `Menu`, `DropdownMenu`, `Popover`, `Combobox`, `SelectMenu`, `DatePicker` and other popovers | Without the web's open and close motion (`tern-float`): the component's own popover above the page, placed next to its anchor (flipped and shifted to stay on screen); a tap outside closes it. Not `UIMenu`/`PopupMenu`: the items are the component's markup, with checkboxes, radios, separators and submenus |
| `ContextMenu` | A long press opens the platform's context menu (`UIContextMenuInteraction`, Android's popup menu) with its items as `NativeMenu` writes them: separators and headings start sections, a `row` is a palette, an item with `items` is a submenu with its `nativeIcon`, and a checked item is selected; no shortcuts (see [Gestures](native/gestures.md#submenus)). The long press doesn't click what is under the finger |
| `Toaster` | Fixed above the tab bar, over the page, as a stack that a tap opens; a swipe toward the edge uses the platform's pan gesture. New toasts are announced by VoiceOver and TalkBack |
| `SwipeRow` | The platform's swipe actions (with icons and a haptic when a full swipe arms), from the row's `data-native-swipe` markup ([gestures](native/gestures.md)) |
| `PullToRefresh` | `UIRefreshControl` on iOS, Android's circular indicator, on the list's scroll view (`onrefresh`) |
| `Select` | The platform's menu of options, as for any `<select>` |
| `Tabs` | The component's segmented tabs, not `UISegmentedControl`: the panels and keyboard handling are the component's |
| `Tooltip` | Not shown: it opens on hover, which phones don't have. Its text stays in the trigger's accessible description |
| `HoverCard` | A tap on the trigger opens it: a bottom sheet on a phone, the component's popover on a wider screen |

The theme's custom properties and dark mode resolve natively: an app follows the phone's appearance, as `prefers-color-scheme` does in a browser.

VoiceOver and TalkBack read the components from the same ARIA as on the web: roles, names, checked, selected, expanded and pressed states, slider values (adjustable with the screen reader's gestures), descriptions and errors as hints, a checkbox or radio button as its label, buttons and rows as one element. Dialogs and popovers take the focus and give it back when they close, toasts and `announce()` are spoken, and text follows the phone's text size (`rem` and `em` scale; screenshots at the largest size are `native-a11y-*.png`). See [Tern Native: accessibility](native/accessibility.md).

### What works natively

Each component was checked in the gallery: on the iOS Simulator and the Android emulator for the pages shown in the screenshots and the More pages (Layout, Data, Developer tools, Dashboards, Inspect, Account), and for every page by `examples/ui`'s headless test (`TestNative`), which opens each one through both engines without a script error. The nine components added later (`TimePicker`, `ColorPicker`, `Rating`, `Kanban`, `ChatThread`, `NotificationInbox`, `EventCalendar`, `SwipeRow`, `PullToRefresh`) were checked on the Inputs, Time and Apps pages. **Works**: 113. **Works with gaps**: 18. **Broken**: 0. **Web-only**: 1. **Not checked**: 6.

| Component | Natively | Notes |
|---|---|---|
| `Accordion`, `Collapsible` | Works | |
| `Alert`, `Banner`, `Badge`, `StatusDot`, `Kbd`, `Label`, `Separator`, `Skeleton`, `Spinner`, `Empty` | Works | the spinner turns |
| `AlertDialog` | Works | the system alert without fields, a sheet with them |
| `AspectRatio`, `ScrollArea`, `Header`, `Sidebar`, `NavigationMenu`, `Breadcrumb`, `Pagination`, `Item`, `Page`, `Section` | Works | |
| `Avatar` | Works | the initials when the image fails, on the same colour per name as on the web; `decorative` (no alt text, initials drawn by CSS) wasn't checked natively |
| `AppBar` | Hidden | the platform's navigation bar and tab bar take its place; a `Sidebar` with `belowAppBar` keeps its own bar on phones |
| `AvatarGroup` | Not checked | opens the Profile cards page |
| `Button`, `ButtonGroup`, `CopyButton`, `Toggle`, `ToggleGroup` | Works | `loading` shows the spinner; copying uses the clipboard |
| `Calendar`, `DatePicker`, `DateRangePicker`, `CronInput`, `Duration`, `RelativeTime` | Works | the pickers are popovers |
| `TimePicker` | Works with gaps | a popover of columns; the chosen hour isn't scrolled into view when it opens, as scripts can't scroll yet |
| `ColorPicker` | Works with gaps | the area is a grid of cells and the hue a row of segments, as native gradients show one color; dragging moves from where the thumb is rather than jumping to the finger |
| `Rating` | Works | |
| `Kanban` | Works with gaps | cards drag by their handle and move through their menu; the drop place is worked out from the board's sizes (no element measurements natively), the board doesn't scroll by itself near its edge, and a dragged card passes under the next column |
| `SortableList` | Works with gaps | with `editing`, the platform's reorder mode: a grip on each row drags it, with haptics and autoscroll, and VoiceOver and TalkBack get Move actions (see [Edit mode](#edit-mode)). Without it rows don't drag natively (no element measurements); they move through a menu |
| `ChatThread` | Works with gaps | it opens at the newest message and keeps to it, loads older messages and jumps to one; it has the phone look: reactions over the bubble's edge, images as bubbles with their time on them, a round ↓ button with the unread count; Return adds a line, so the send button sends; each message's actions button is always shown, as there is no hover |
| `Composer` | Works with gaps | Return adds a line, so the send button sends; suggestions are tapped, as there are no arrow keys; the attach button is the system's picker (`<input type="file">`), and with `attachOptions` a "+" that opens a Tern menu over the bar, not a system menu; the send button is in the field and shows once there is text; the bar is not translucent; there is no drop or paste of files |
| `NotificationInbox`, `SwipeRow`, `PullToRefresh` | Works | the bell's list is a popover; swipe actions and pull to refresh are the platform's |
| `EventCalendar` | Works with gaps | month, week and day views on CSS grid; the week view doesn't scroll to `scrollToHour` |
| `Card`, `Stat`, `UsageMeter`, `Stepper`, `Checklist`, `KeyValueList`, `KeyValueItem` | Works | |
| `Checkbox`, `RadioGroup`, `Switch`, `Slider` | Works | |
| `CodeBlock`, `Diff`, `Snippet`, `JsonViewer`, `Tree`, `LogViewer`, `VirtualList`, `Terminal`, `Highlight` | Works | |
| `Combobox`, `SelectMenu`, `Command`, `SearchBox`, `TagsInput`, `FilterBar` | Works | lists as popovers at least as wide as their field |
| `ContextMenu`, `Menu`, `MenuList`, `Menubar`, `Popover`, `TeamSwitcher` | Works | popovers; a long press opens a context menu |
| `DataTable`, `Table` | Works | sorting, selection and row menus |
| `Dialog`, `Drawer`, `Sheet` | Works | bottom sheets |
| `Field`, `Form`, `Input`, `InputGroup`, `InputOTP`, `NumberInput`, `PasswordInput`, `Select`, `Textarea`, `KeyValueEditor`, `FileUpload` | Works | errors from the Go action, the platform's keyboard and pickers |
| `AuthCard`, `SignIn`, `SignUp`, `ForgotPassword`, `ResetPassword`, `TwoStepCode`, `ConsentScreen` | Works | |
| `AccountSection`, `Devices`, `TwoStep`, `BillingSettings`, `PricingTable`, `TeamMembers`, `TeamInvitations`, `TeamSettings`, `NewTeam`, `AcceptInvitation`, `ActivityLog` | Works | |
| `Tabs` | Works | |
| `Toaster` | Works | the stack, its transitions and swipe to dismiss as on the web; a tap opens it, and a tap on the stack or on a button or link elsewhere closes it (a tap on plain text doesn't); no Alt+T |
| `AreaChart`, `BarChart`, `LineChart`, `DonutChart`, `Heatmap` | Works with gaps | drawn as native shapes, with "Show data"; the values on hover are web-only |
| `ChartFrame`, `Sparkline` | Works | |
| `Progress` | Works with gaps | the indeterminate bar stands still (only rotating animations run) |
| `Carousel` | Works with gaps | the track scrolls sideways without snapping; Previous and Next do nothing, as scripts can't scroll yet |
| `Resizable` | Works with gaps | the panes show; dragging the handle isn't checked |
| `CodeEditor` | Works with gaps | a plain text area: no highlighting, line numbers or completion |
| `Passkeys` | Works with gaps | the list and Remove work; adding a passkey needs WebAuthn, which the hosts don't have, so it says so |
| `LinkedAccounts` | Works with gaps | Connect goes through the provider's web sign-in |
| `Timeline` | Works | vertical and `horizontal` |
| `TraceWaterfall` | Works | the tree, the bars on the time axis and the attributes panel |
| `QRCode` | Works | one native shape per code, checked on the iOS Simulator and in `TestNative`; a `logo` sits on it as a view |
| `QRScanner` | Works with gaps | on iOS "Scan QR code" opens `scanQR()`'s scanner (the Simulator has no camera: it says so); on Android it shows the paste field only, as there is no scanner yet |
| `Tooltip` | Web-only | opens on hover |
| `HoverCard` | Not checked | a tap opens it as a bottom sheet on a phone and a popover on a tablet; `TestNative` taps the Overlays page's card open as a sheet in the native router, but it wasn't tried on a simulator or emulator |
| `PersonCard` | Not checked | `TestNative` opens the Profile cards page; not yet tried on a simulator or emulator |
| `Admin` | Not checked | not in the gallery |
| `MultiCombobox` | Not checked | not yet opened natively; the gallery's People picker page opens in `TestNative` |
| `EmojiPicker` | Works | on the iOS Simulator: a bottom sheet with German labels, search, skin tones and no preview; emoji newer than the system draws are left out, found by measuring one emoji per Emoji version with the system's fonts. Not yet tried on the Android emulator |

Native layout has CSS grid (see [Tern Native: styling and layout](native/styling.md)): `Timeline` and `TraceWaterfall`, which need grid columns, work since it does. Screenshots: `examples/ui/screenshots/native-grid-*.png`.
