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
| `Button` | a native `<button>`, or `<a>` with `href`. `loading` sets `aria-busy` and blocks clicks but keeps focus |
| `Field` with `Input`, `Textarea` or `Select` | the label, description and error are wired to the control with `for`, `aria-describedby` and `aria-invalid`. The error is announced |
| `Checkbox`, `RadioGroup`, `Select` | native inputs, styled: arrow keys and screen readers behave as users expect. `RadioGroup` is a `fieldset` with a `legend` |
| `Switch` | `role="switch"` with `aria-checked`. It posts `on`/`off` with `name` |
| `Combobox` | the ARIA combobox with a list: typing filters (or calls `onsearch` for server results), arrow keys move, Enter picks, Escape closes and then clears. Leaving it with other text keeps the chosen option |
| `FilterBar` | faceted filters as chips ("Status: Failed, Error"), each with a "Remove filter Status" button. "Add filter" is a menu button; a filter's values are a listbox, multi-select with `multiple`, with arrow keys, type-ahead and Escape back to the chip. Each value posts as a field named by its filter's key, so a `method="get"` form yields `?status=failed&region=fra`, and `filtersFromQuery` reads it back. Changes are announced |
| `SearchBox`, `Highlight` | a `role="search"` GET form that works without JavaScript; with `search`, an ARIA combobox whose results are links: arrow keys move, Enter opens, Escape closes and then clears, and the number of results is announced. `Highlight` marks matches with `<mark>` ([Search](search.md)) |
| `SelectMenu` | the ARIA select-only combobox, for options with descriptions and groups: type-ahead open or closed, Home, End and Page keys |
| `Command` | a filtered list of commands with groups, keywords and shortcuts. With `dialog` and `hotkey="k"`, a modal palette opened with ⌘K or Ctrl+K |
| `Calendar`, `DatePicker` | the ARIA date grid: arrow keys by day and week, Home and End for the week, Page keys by month and Shift+Page by year. Days are labelled in full and today is `aria-current`. Values are ISO dates (`2026-11-10`) that Go parses with `time.Parse(time.DateOnly, …)`; ranges take a start and an end |
| `DateRangePicker` | a button that says the range ("Last 7 days", or "Mar 3 – Mar 9, 2026") and opens a dialog with presets beside a range `Calendar`. Arrow keys, Home and End move through the presets, the chosen one is `aria-pressed`, and the value changes only once a whole range is picked. It posts `name` (the start) and `name_end` as ISO dates, like `DatePicker`'s range mode. `presets` replaces the defaults with `{ label, days }` or `{ label, range }` |
| `Slider` | `role="slider"` thumbs with values, text and limits. A range has two thumbs that never cross. Arrow, Page, Home and End keys, and the pointer |
| `ToggleGroup`, `Toggle` | a single-choice group is a radio group with arrow keys; a multiple-choice group and `Toggle` are buttons with `aria-pressed` |
| `PasswordInput` | a native password input with a "Show password" button (`aria-pressed`) inside it. Password managers and `autocomplete` keep working |
| `InputOTP` | one real input with `autocomplete="one-time-code"`, drawn as boxes, so pasting and filling the code from a text message work. `oncomplete` runs once it's full |
| `InputGroup`, `ButtonGroup`, `Label` | an Input with text or buttons inside its border; joined buttons in a labelled `group`; a label for layouts without `Field` |
| `Dialog` | a native modal `<dialog>`: the page behind is inert, Escape closes it, focus returns to the opener, and Tab cycles inside. It is labelled by its title and described by its description. A click on the backdrop closes it until something in it is edited, so a stray click doesn't lose what was typed; `dismissable={false}` never closes on the backdrop, `dismissable="always"` closes even after an edit |
| `Tabs` | the ARIA tabs pattern: arrow keys, Home and End, roving tabindex, and disabled tabs skipped |
| `Menu` | the ARIA menu button pattern: Enter, Space and the arrow keys open it, type-ahead jumps, Escape returns focus, and Tab and clicks outside close it. Items can have submenus, checkboxes, radio items, shortcuts and labelled groups |
| `Menubar` | the ARIA menubar pattern: arrow keys move along the bar and between open menus, with a roving tabindex |
| `ContextMenu` | opens on right-click, a long press, Shift+F10 or the menu key, at the pointer or the focused element, and returns focus |
| `Popover` | a non-modal `role="dialog"` labelled by its title, opened by a trigger with `aria-expanded`. Focus moves in; Escape, clicks outside and tabbing away close it |
| `HoverCard` | a preview on hover or focus, linked as the trigger's description; Escape hides it |
| `AlertDialog` | `role="alertdialog"` for confirmations. Focus starts on Cancel, so Enter doesn't confirm by accident; Enter in a text field inside it confirms once `confirmDisabled` is false, as in a form. The confirm button waits for an async `onconfirm` |
| `Sheet`, `Drawer` | modal dialogs against an edge, with `Dialog`'s `dismissable`. A `Drawer` is a bottom sheet that closes when dragged down, edited or not |
| `Tooltip` | `role="tooltip"`, linked to its trigger with `aria-describedby`. It shows on hover and focus, Escape hides it, and it can sit on any `side` |
| `Accordion` | buttons with `aria-expanded` inside headings of the level you choose, and labelled regions |
| `Toaster` and `toast()` | a labelled notifications region. Errors are announced at once, the rest politely. Timers pause on hover and focus |
| `Alert` | with `live`, `role="alert"` (danger, warning) or `role="status"`. An `action` snippet puts a button at the end, or under the text in a narrow alert |
| `Banner` | a notice across the top of the page in a tone, with an icon and text, so the tone isn't color alone. It isn't a live region unless `announce` is set (`role="status"`). `dismissible` adds a labelled close button; with an `id`, the dismissal is kept in localStorage and a script in `<head>` hides the server-rendered banner before the page paints on later visits |
| `Progress` | `role="progressbar"` with values; with no value, it is indeterminate |
| `Stepper` | the steps of a form or wizard as an ordered list with `aria-current="step"`, each read as "Domain, step 2 of 4, current" (done, upcoming, or needs attention with `error`). With `linear={false}`, done steps are buttons or links back to them. Back, Next and Finish (`footer`, `canNext`, `onfinish`) move focus to the new step's heading. Horizontal steppers become a "Step 2 of 4: Domain" bar in a narrow container |
| `Checklist` | an onboarding card whose heading is a disclosure button that shows and hides the items. "2 of 5 done" and a progress bar sum it up; done items have a check and are read as done, and the next open item is marked and read as next. Items with `href` are links over the whole row; items with `action` have a button. Once all are done, `ondismiss` adds a Dismiss button |
| `UsageMeter` | `role="meter"` with `aria-valuetext` such as "82 of 100 GB, Near limit". From `warn` (0.8) and `critical` (0.95) of `max` it shows a tone with an icon and the words "Near limit", then "Limit reached" or "Over limit", never color alone. `compact` fits a table cell; `segments` break the used part down with a legend |
| `Spinner` | `role="status"` with a hidden label |
| `Header` | a `<header>` bar across the top that stays there while the page scrolls: `brand`, the links in a labelled `<nav>` (mark the current one with `aria-current="page"`) and `actions`. Every size in it is a whole pixel (see [Sticky and fixed bars](#sticky-and-fixed-bars)). `translucent` blurs the page behind it; the bar is then fixed, with a spacer under it. On phones the links scroll sideways |
| `Sidebar` | an app shell: a labelled navigation with groups, badges and sub-links, that collapses to icons and becomes a sheet on phones. `user` shows the signed-in user at the bottom, with a sign-out button that posts to `signOut` (`/logout`). The link where the user is is marked: the one whose href is the URL (`aria-current="page"`) or, on a page under it such as `/audit/42`, the most specific one whose href is a folder of the URL (`aria-current="true"`), and its group of sub-links opens. For pages whose URL is under no link, such as a project's service at `/services/svc_1`, pass `current` with the href to mark instead (`current="/projects/prj_1"`) |
| `NavigationMenu` | site navigation with dropdown panels of links, built on the disclosure pattern (links don't belong in an ARIA menu). ArrowDown enters a panel, Escape returns |
| `Breadcrumb`, `Pagination` | labelled `nav`s with `aria-current="page"`. Long breadcrumbs fold their middle into a menu; pagination can render links (`href`) so it works without JavaScript |
| `DataTable`, `Table` | semantic tables with captions. `DataTable` sorts (`aria-sort`), searches, selects with checkboxes and pages, on the client or through `onquery` on the server, and announces what it shows |
| `LineChart`, `AreaChart`, `BarChart`, `DonutChart` | a figure with a heading, a legend for two or more series, a hover readout, arrow keys that read values aloud, and a "Show data" table. Colors are checked for color blindness in both modes |
| `Stat`, `Sparkline` | a headline number with a signed change (whose color knows whether up is good) and a trend |
| `Heatmap` | an activity calendar as an ARIA grid: a column per week, a row per weekday, a roving tabindex, and arrow keys by day and week (Home and End along the row, Ctrl+Home and Ctrl+End to the first and last day). Each day is named, such as "12 deploys on March 3, 2026", a tooltip shows it on hover and focus, Escape hides it, and "Show data" lists every day with activity. Five steps of one hue; each filled step is at least 3:1 against the surface in light and dark mode |
| `Resizable` | two panes with a focusable splitter (`role="separator"`) moved by pointer or arrow keys |
| `Carousel` | `aria-roledescription` carousel and slides, previous and next buttons, slides out of view made inert, and a stop button when it plays by itself. It pauses on hover and focus |
| `Collapsible`, `ScrollArea`, `AspectRatio`, `Empty`, `Item` | a disclosure; a focusable, labelled scroll region; a fixed ratio box; an empty state; a list row whose whole area is its link |
| `Card`, `Badge`, `Avatar`, `Skeleton`, `Separator`, `Kbd` | semantic elements. `Card` takes a heading `level` and `as` (section, article). `Avatar` falls back to initials labelled with the name |
| `Page`, `Section`, `KeyValueList` | the frame of an app's pages, so pages don't each repeat their own spacing. `Page` has the h1, a `lead`, `crumbs` (the pages above; the title follows as the current one), `actions` that wrap under the title on narrow screens, and a `width`: `narrow` (48rem) for settings and forms, `default` (72rem) or `full`. Its children stack with one gap. `Section` is a named region (`aria-labelledby` its heading, `level` 2 by default) with a `description`, `actions` beside the heading that wrap under it when there's no room, a `footer` aligned to the end for Save, `tone="danger"` for destructive actions, and `flush` for a table edge to edge. `KeyValueList` is a `<dl>`: labels beside values, or above them on phones and with `layout="stacked"`. Pass `items`, or `KeyValueItem`s with `value` or any content; `mono` for IDs and URLs, which wrap anywhere, and `copy` adds a copy button named "Copy Project ID" |

Tables use `<table class="tern-table">`, and `.tern-sr-only` hides text visually while keeping it for screen readers.

### Overlays

Popovers, menus, tooltips and hover cards open in the browser's top layer, through the Popover API. A scrolling container or a `z-index` never clips them, and they flip and shift to stay on screen. Choose where they go with `side` (`top`, `bottom`, `left`, `right`) and `align` (`start`, `center`, `end`).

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
| `VirtualList` | renders only the rows in view, for lists of thousands. Rows have one height, `rowHeight`. `follow` keeps it at the end as rows are added, until the user scrolls up |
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

Controls come in three sizes: `sm` (28px), `md` (36px, the default) and `lg` (44px). That covers Button, Menu, Toggle, ToggleGroup, ButtonGroup, Input, Select, SelectMenu, Combobox, DatePicker, DateRangePicker, NumberInput, PasswordInput, InputGroup, TagsInput, SearchBox, FilterBar and Pagination. A size sets the height, the text and the padding, so controls of one size line up in a row.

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
- **Motion:** it respects `prefers-reduced-motion`.
- **The full list:** see [theme.css](../packages/tern/src/ui/theme.css).

## Native

The components run in [Tern Native](native.md) apps unchanged, as native iOS and Android views: the same Svelte code, the same props, the same Go actions. [examples/ui](../examples/ui) is the gallery for both; its `tern.json` has a `mobile` section, so `go tool tern native dev` runs it on the iOS Simulator and `-android` in the emulator, with five tabs and the other pages under More. Screenshots, light and dark, are in [examples/ui/screenshots](../examples/ui/screenshots) (`native-*.png`).

Where a platform has its own control, the component becomes it (see [Tern UI in docs/native.md](native.md#tern-ui) for how):

| On the web | Natively |
|---|---|
| `AlertDialog` without fields | The system alert (`UIAlertController`, `AlertDialog`). `data-native-role="cancel"` and `"destructive"` (or class `danger`) on its buttons set their roles |
| `Dialog`, `Sheet`, `Drawer`, `AlertDialog` with a field | A bottom sheet with a grabber, sized to its content; swiping it down closes it as Escape does. A side `Sheet` is a bottom sheet too |
| `Menu`, `DropdownMenu`, `ContextMenu`, `Popover`, `Combobox`, `SelectMenu`, `DatePicker` and other popovers | The component's own popover above the page, placed next to its anchor (flipped and shifted to stay on screen); a tap outside closes it. Not `UIMenu`/`PopupMenu`: the items are the component's markup, with checkboxes, radios, separators and submenus |
| `Toaster` | Fixed above the tab bar, over the page; new toasts are announced by VoiceOver and TalkBack |
| `Select` | The platform's menu of options, as for any `<select>` |
| `Tabs` | The component's segmented tabs, not `UISegmentedControl`: the panels and keyboard handling are the component's |
| `Tooltip`, `HoverCard` | Not shown: they open on hover, which phones don't have. Their text stays in the trigger's accessible description |

The theme's custom properties and dark mode resolve natively: an app follows the phone's appearance, as `prefers-color-scheme` does in a browser.

VoiceOver and TalkBack read the components from the same ARIA as on the web: roles, names, checked, selected, expanded and pressed states, slider values (adjustable with the screen reader's gestures), descriptions and errors as hints, a checkbox or radio button as its label, buttons and rows as one element. Dialogs and popovers take the focus and give it back when they close, toasts and `announce()` are spoken, and text follows the phone's text size (`rem` and `em` scale; screenshots at the largest size are `native-a11y-*.png`). See [Accessibility in docs/native.md](native.md#accessibility).

### What works natively

Each component was checked in the gallery: on the iOS Simulator and the Android emulator for the pages shown in the screenshots and the More pages (Layout, Data, Developer tools, Dashboards, Inspect, Account), and for every page by `examples/ui`'s headless test (`TestNative`), which opens each one through both engines without a script error. **Works**: 105. **Works with gaps**: 11. **Broken**: 2. **Web-only**: 2. **Not checked**: 1.

| Component | Natively | Notes |
|---|---|---|
| `Accordion`, `Collapsible` | Works | |
| `Alert`, `Banner`, `Badge`, `StatusDot`, `Kbd`, `Label`, `Separator`, `Skeleton`, `Spinner`, `Empty` | Works | the spinner turns |
| `AlertDialog` | Works | the system alert without fields, a sheet with them |
| `AspectRatio`, `ScrollArea`, `Header`, `Sidebar`, `NavigationMenu`, `Breadcrumb`, `Pagination`, `Item`, `Page`, `Section` | Works | |
| `Avatar` | Works | the initials when the image fails |
| `Button`, `ButtonGroup`, `CopyButton`, `Toggle`, `ToggleGroup` | Works | `loading` shows the spinner; copying uses the clipboard |
| `Calendar`, `DatePicker`, `DateRangePicker`, `CronInput`, `Duration`, `RelativeTime` | Works | the pickers are popovers |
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
| `Tabs`, `Toaster` | Works | |
| `AreaChart`, `BarChart`, `LineChart`, `DonutChart`, `Heatmap` | Works with gaps | drawn as native shapes, with "Show data"; the values on hover are web-only |
| `ChartFrame`, `Sparkline` | Works | |
| `Progress` | Works with gaps | the indeterminate bar stands still (only rotating animations run) |
| `Carousel` | Works with gaps | the track scrolls sideways without snapping; Previous and Next do nothing, as scripts can't scroll yet |
| `Resizable` | Works with gaps | the panes show; dragging the handle isn't checked |
| `CodeEditor` | Works with gaps | a plain text area: no highlighting, line numbers or completion |
| `Passkeys` | Works with gaps | the list and Remove work; adding a passkey needs WebAuthn, which the hosts don't have, so it says so |
| `LinkedAccounts` | Works with gaps | Connect goes through the provider's web sign-in |
| `Timeline` | Broken | its two grid columns collapse into one, so the line runs through the text |
| `TraceWaterfall` | Broken | its grid columns collapse, so the bars overlap the span names |
| `Tooltip`, `HoverCard` | Web-only | open on hover |
| `Admin` | Not checked | not in the gallery |

The two broken ones need CSS grid tracks (`grid-template-columns` with more than one column), which native layout doesn't have yet: a grid lays out as a single column.
