# Styling and layout

A Tern Native app is styled with ordinary CSS. Go applies the stylesheet and lays the page out with Tern's CSS layout engine (`internal/layout`, which [PDF documents](../pdf.md) use too), and the host draws the result as native views. This page lists what the engine supports in an app, and what it doesn't.

## Styles

The CSS is the components' scoped CSS that Svelte writes, plus global styles imported by the app. On top of it come the app's user agent styles: what a browser's defaults add for form controls, and the system font as the default font (`html { font-family: system-ui, -apple-system, sans-serif }`).

Most CSS written for a phone-sized web page works as it is. The rules of thumb:

- Lay screens out with flexbox or grid. Give the app's outer element `height: 100vh` and let a `flex: 1; overflow-y: auto` child scroll (see [A screen with a fixed header](#a-screen-with-a-fixed-header)).
- Give images a size (see [Images](images.md)).
- Write dark styles in `@media (prefers-color-scheme: dark)`, as on the web (see [Dark mode](#dark-mode)).
- Hide or slim web-only parts, such as a site header, with `@media (display-mode: native)` (see [Media queries](#media-queries)).
- Don't rely on `:hover`, or on `@keyframes` that animate anything but opacity and transforms (see [Not supported](#not-supported)). `:active` and `:focus` work (see [Selectors](#selectors)); transitions run natively (see [Motion](#motion)).

## A screen with a fixed header

A header that stays put and a list that scrolls under it. Copy it into a component with a native entry (`createNativeApp(App)`) or into a page:

```svelte
<script>
	let rows = $state(Array.from({ length: 200 }, (_, i) => ({ id: i + 1, title: `Item ${i + 1}`, done: false })));
	let query = $state('');
	const shown = $derived(rows.filter((r) => r.title.toLowerCase().includes(query.toLowerCase())));
	const done = $derived(rows.filter((r) => r.done).length);
</script>

<div class="screen">
	<header>
		<input placeholder="Filter" bind:value={query} />
		<span class="count">{done} of {rows.length} done</span>
	</header>
	<main class="list">
		{#each shown as row (row.id)}
			<label class={['row', { done: row.done }]}>
				<input type="checkbox" bind:checked={row.done} />
				<span class="title">{row.title}</span>
				<span class="id">#{row.id}</span>
			</label>
		{:else}
			<p class="empty">Nothing matches.</p>
		{/each}
	</main>
</div>

<style>
	.screen {
		display: flex;
		flex-direction: column;
		height: 100vh;
		background-color: #f4f5f7;
		color: #1d2330;
	}
	header {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 8px 16px;
		border-bottom: 1px solid #e5e7eb;
	}
	input:not([type]) {
		flex: 1;
		padding: 8px 12px;
		border: 1px solid #d1d5db;
		border-radius: 10px;
		background-color: #fff;
		font-size: 16px;
	}
	.count {
		color: #6b7280;
		font-size: 14px;
	}
	.list {
		flex: 1;
		overflow-y: auto;
		padding: 8px 16px 32px;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 10px 0;
		border-bottom: 1px solid #e5e7eb;
	}
	.title {
		flex: 1;
	}
	.done .title {
		color: #9ca3af;
		text-decoration: line-through;
	}
	.id {
		color: #9ca3af;
		font-variant-numeric: tabular-nums;
	}
	.empty {
		color: #6b7280;
		text-align: center;
	}
	@media (prefers-color-scheme: dark) {
		.screen {
			background-color: #101114;
			color: #e5e7eb;
		}
		header,
		.row {
			border-color: #2a2d35;
		}
		input:not([type]) {
			background-color: #1c1e24;
			border-color: #3a3d46;
			color: #e5e7eb;
		}
	}
</style>
```

`height: 100vh` makes the screen exactly as tall as the page's visible area (see [Units and values](#units-and-values)). In the flex column, the list shrinks to the space the header leaves, and `overflow-y: auto` makes it a native scroll view (a `UIScrollView` or Android `ScrollView`) that only makes views for the rows near the visible area (see [Long lists](lists.md)). `font-variant-numeric` is ignored, which is harmless: unsupported properties are skipped, not errors.

## Elements

| Element | Natively |
|---|---|
| `<div>`, `<p>`, `<section>`, headings, lists and other block or inline elements | Laid out by their `display`, as in a browser; elements Tern has no special case for lay out like `<div>` or `<span>` |
| `<a href>` | An inline block and a tap target; a tap navigates (see [Pages and navigation](navigation.md)) |
| `<button>` | A tap target with the button's CSS box |
| `<input>`, `<textarea>`, `<select>` | Native controls with the page's CSS for their box: see [Controls and forms](controls.md). Hidden inputs take no space |
| `<input type="file">` | Opens the platform's picker: see [Device APIs](device-apis.md) |
| `<img>` | An image view the host loads: see [Images](images.md) |
| `<svg>` | Native shapes: see [Inline SVG](#inline-svg) |
| `<iframe>` | A web view (`WKWebView`, Android's `WebView`), 300 by 150 unless CSS says otherwise: see [Web views](web-views.md) |
| `<table>` and friends | Table layout |
| `<dialog>`, `[popover]` | The top layer: sheets, alerts and popovers (see [Tern UI on native](ui.md#the-top-layer)) |
| `<svelte:head>` | Not drawn; its `<title>` names the screen (see [Pages and navigation](navigation.md)) |

Every element that is laid out as a box (a block, a flex or grid item, a table cell, a button, an input) gets a native view. Inline elements such as `<span>` don't: their text, underlines and backgrounds are drawn inside the view of the box that contains them.

## Layout

### Block, inline and tables

Block and inline layout, line breaking, `text-align` (including `justify`), `text-indent`, `vertical-align`, `white-space` (`normal`, `nowrap`, `pre`, `pre-wrap`, `pre-line`, `break-spaces`), `letter-spacing`, `text-transform`, `text-decoration`, `overflow-wrap` and `word-break`, lists (`list-style-type`, `list-style-position`, `<ol>` numbering), and table layout with `border-collapse` and `border-spacing`.

Long words: a word wider than its line breaks between letters (between grapheme clusters: an accented letter or an emoji stays whole), whatever `overflow-wrap` says, so text never runs out of its box. `overflow-wrap: anywhere` and `word-break: break-all` (or `break-word`) also make a word as narrow as a letter for sizing, as in a browser: a flex item with a long link (a chat bubble) shrinks to its row instead of widening it, and a scroll view doesn't scroll sideways. With `overflow-wrap: break-word` or `normal`, the word's width stays the item's smallest, so give the item `min-width: 0`. `word-break: break-all` doesn't yet fill lines letter by letter, and `keep-all` is `normal`.

Truncating text: `text-overflow: ellipsis` on a block whose `overflow` isn't `visible` ends a line that doesn't fit with "…" (with `white-space: nowrap`, the one line). `-webkit-line-clamp` (or `line-clamp`) with `display: -webkit-box` keeps that many lines and ends the last with "…". Go does this in layout, so both platforms truncate at the same character.

`display` takes `block`, `inline`, `inline-block`, `flow-root` (as `block`), `list-item`, `flex`, `inline-flex`, `grid`, `inline-grid`, the `table-*` values, `contents` and `none`. Other values starting with `inline` are `inline`.

`display: contents` gives an element no box: its children are laid out as its parent's. A `<dl>` grid with a `<div>` around each term and description works this way.

### Flexbox

`flex-direction` (`row-reverse` and `column-reverse` included), `flex-wrap`, `flex-flow`, `flex` (with `none`, `auto` and `initial`), `flex-grow`, `flex-shrink`, `flex-basis`, `justify-content`, `align-items`, `align-self`, `align-content`, `gap`, `row-gap` and `column-gap`. `order` is not supported: items are laid out in document order. `row-reverse` places the first item at the end of the row: the right, or the left in a right-to-left row.

In a column of a definite height (a `height`, or one the column gets as a flex item), items grow and shrink as in a browser. `flex-basis` wins over `height` on the main axis: a `flex: 1` item with `height: 28rem` takes the room that's left, more or less than 28rem. An item shrinks no further than its content unless it has `min-height: 0` or is a scroll container (`overflow: auto`, `hidden`).

A flex item's size after flexing is definite, as in CSS Flexbox 9.8: a child's `height: 100%` resolves against a `flex: 1` item's flexed height, and against a stretched item's height in a row of a definite height. The item's own flex items flex within that size too.

`align-items: baseline` (and `align-self: baseline`) in a row lines up the items' first baselines, so text of different sizes side by side shares a baseline. An item without text uses its bottom margin edge.

A column with a `min-height` and no `height` is as tall as its items, but at least its `min-height`, and the room its items leave goes to `flex-grow` and `justify-content`, as in a browser: `min-height: 100vh; justify-content: center` centers a short page's content on the screen, and a `flex: 1` item takes the rest of a `min-height: 100vh` column. The same holds for a column that is itself a growing flex item or a stretched one. Content taller than the `min-height` makes the column taller.

### Grid

`display: grid` and `inline-grid`, the same grid as [PDF documents](../pdf.md#grid):

- Track lists with lengths, percentages, `fr`, `auto`, `min-content`, `max-content`, `minmax()`, `fit-content()`, and `repeat()` with a count, `auto-fill` or `auto-fit`.
- Implicit tracks (`grid-auto-rows`, `grid-auto-columns`) and auto-placement (`grid-auto-flow` with `row`, `column` and `dense`).
- Placement by line numbers, `span` and negative lines (`grid-row`, `grid-column`, their `-start` and `-end` longhands, `grid-area`), and `grid-template-areas` with `grid-area: name`. The `grid` and `grid-template` shorthands.
- Gaps, and the `justify-*`, `align-*` and `place-*` alignment of items and tracks.

Not supported: subgrid, masonry and named lines (a `[name]` in a track list is skipped, and a line named in placement is `auto`).

```css
.cards {
	display: grid;
	grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
	gap: 12px;
}
```

### Positioning

- **`relative`** lays the element out in the flow, then moves its view by `top`/`left` (or `bottom`/`right`). The flow stays as it was.
- **`absolute`** takes the element out of the flow and places it against the padding box of its nearest positioned ancestor, or the screen. `top`, `right`, `bottom`, `left` and `inset` take lengths, percentages and `calc()` sums such as `calc(100% + 6px)`. Without a width the element shrinks to its content; with both `left` and `right` it stretches. Without offsets on an axis it stays where it would have been in the flow; in a flex container, that is aligned as the container's only item would be (an icon inside a search field).
- **`fixed`** is laid out against the screen and stays on screen while the page scrolls, as a layer above it (a toaster, a floating button). On iOS, where the page runs under the bars, it keeps its distance to the nearer edge of the area between them.
- **`sticky`** with `top` stays in the flow and sticks: as its scroll view (or the page) scrolls, the host moves its view down to stay `top` below the visible area's top, until its parent's content box ends, which pushes a section's header out as the next section's arrives. The host moves it as it scrolls, without a round trip to Go. `bottom`, `left` and `right` don't stick.
- **`z-index`** orders siblings: negative values, then the flow, then positioned elements, then positive values. A positive `z-index` lifts its ancestors that aren't stacking contexts, so a dropdown with `z-index: 50` shows over what follows its field, and gets its taps.
- **`pointer-events: none`** lets taps through to what is below, such as a full-screen wrapper over the page. It is inherited, as in a browser; inside the page a descendant with `pointer-events: auto` takes taps again (in a top-layer element, such as a fixed wrapper, nothing inside it does).

Limits: an absolute element whose containing block is a further ancestor of unknown height can't use that height (`bottom`, a percentage `top`), and such subtrees are laid out again on every change. Inline elements have no view of their own, so an absolute element inside one belongs to the nearest block.

### Transforms

`transform` (`translate()`, `scale()`, `rotate()`, `skew()`, `matrix()` and their X/Y forms; the 3D functions' 2D part) and the `translate`, `rotate` and `scale` properties, about `transform-origin`, as on the web: layout ignores them, the view is moved by the translation and turned and scaled by the host. What a turned view covers counts for scrolling. Android has no skew for views: a skew is left out there.

### Right to left

`dir="rtl"` on an element, or `direction: rtl` in CSS, lays it out right to left, as in a browser: its lines start at the right, flex rows and grid columns run from the right, a block narrower than its container sits at the right, and list markers are on the right. `text-align: start` (the default) and `end` follow the direction; `left` and `right` don't. The logical properties follow the direction too: `margin-inline`, `padding-inline`, `inset-inline`, `border-inline` with their `-start` and `-end` forms, the `-block` forms (top and bottom), `inline-size`, `block-size` and the `border-start-start-radius` corners.

Text in one run keeps its order, and the host's text engine lays out each run's characters, so Arabic and Hebrew are shaped and ordered by the platform. A line with several runs (a bold word) has its runs in right-to-left order. Left-to-right words in a right-to-left line (an English phrase or a code span in a Hebrew sentence, numbers) stay in their order: each stretch of them, with the spaces and punctuation between, is placed as one block. This is the part of the Unicode bidirectional algorithm a line of runs needs; a Hebrew phrase inside an English paragraph is ordered by the platform within its run, and nested embeddings (`<bdi>`, `unicode-bidi`) aren't supported.

The whole app is right to left when its `<html>` is: with tern.json's `mobile.dir` (`rtl`, or `auto` from the phone's language, see [App configuration](app-config.md)), or with `document.documentElement.dir = 'rtl'` from script. The host then mirrors its own chrome: on iOS the navigation and tab bars are laid out right to left, screens push from the left and the back swipe starts at the right edge; on Android the toolbar and tab bar are mirrored and screens slide in from the left. A `dir` on `<body>` does the same.

### Scrolling

An element with `overflow: auto` or `scroll` (or `overflow-x`, `overflow-y`) becomes a native scroll view. In a flex column it shrinks to the space that is left, so `flex: 1; overflow-y: auto` makes a list that scrolls under a fixed header. `overflow: hidden` clips the children. The page itself scrolls when it is taller than the screen.

The page and the scroll views only scroll, and bounce at their ends, when their content is taller than they are: a screen whose content fits stays put when it is dragged, as a native screen does (on iOS, `alwaysBounceVertical` is off; on Android, no stretch). A page with [pull to refresh](gestures.md#pull-to-refresh) still bounces, so that it can be pulled. As in a browser:

- `overscroll-behavior: none` (or `overscroll-behavior-y: none`) on `<html>` or `<body>` stops the page's bounce and stretch at its ends, even when it is long. On a scroll view's element, it does the same for that view.
- `contain` keeps the bounce; a scroll view's scroll never passes to the page anyway. `auto` is the default.
- `overflow: hidden` (or `overflow-y: hidden`, `clip`) on `<html>` or `<body>` keeps the page from scrolling at all.

Scroll views make views only for what is on screen and a screen's height around it: see [Long lists](lists.md).

Script scrolls as in a browser: `scrollTo()`, `scrollBy()` and setting `scrollTop` or `scrollLeft` on a scroll view, `window.scrollTo()` and `scrollBy()` for the page, and `element.scrollIntoView()` with `block` and `inline` (`start`, `center`, `end`, `nearest`). `behavior: 'smooth'` animates. `scrollTop`, `scrollHeight` and `clientHeight` read Go's layout, and a scroll from script fires `scroll` as a user's does. The page is laid out above the keyboard, and the focused field scrolls into view when the keyboard opens.

## Units and values

- Lengths: `px`, `pt`, `pc`, `in`, `cm`, `mm`, `q`, `em`, `rem`, `ex`, `ch` and percentages. A CSS pixel is a point on iOS and a dp on Android.
- `vw`, `vh`, `vmin` and `vmax` are percentages of the page's visible area: from the top of the page (below the navigation bar, or the top of the display on a [transparent or hidden](navigation.md#the-navigation-bar) screen) to the top of the tab bar, or to the home indicator or the system's navigation bar on a screen without tabs. A `height: 100vh` page fills the screen exactly and doesn't scroll. `dvh`, `svh` and `lvh` (and the `w`, `min` and `max` ones) are the same as `vh`: the app's bars don't come and go as a browser's do. The units follow the screen on top: a screen underneath that is shown again takes its own.
- `rem`, `em` and percentage font sizes follow the phone's text size setting, between 0.8 and 2 times the default; `px` sizes don't. A change while the app runs lays every screen out again (see [Accessibility](accessibility.md#text-size)).
- `calc()` in every length property: any number of terms added and subtracted, multiplied or divided by numbers, with parentheses and nested `calc()`, `min()`, `max()` and `clamp()`, `vh` and `env()` included, as `calc(100vh - env(safe-area-inset-top, 0px) - 80px)`. Percentages can be mixed with lengths (`calc(100% - 2rem)`).
- `min()`, `max()` and `clamp()` of lengths, or of percentages (`min(16rem, 100%)` in grid tracks); `var()` with fallbacks, also holding a shorthand's value; `inherit`, `initial` and `unset`. Both work in `border-radius` too, in the shorthand with one to four corners and in the corner longhands: `border-radius: calc(var(--tern-radius) + 2px)`.
- `env(safe-area-inset-top)`, `-right`, `-bottom` and `-left`, also inside `calc()`: how far the status bar and a transparent navigation bar reach into the page, on a hidden bar's screen the status bar's height (see [The navigation bar](navigation.md#the-navigation-bar)). Other `env()` names take their fallback.
- `width: fit-content`, `min-content` and `max-content` are treated as `auto`.

## Boxes

- `margin`, `padding`, `border` (with per-side widths, styles and colors), `box-sizing`, `width`, `height` and their `min-`/`max-` limits. Percentage heights resolve against a definite height: the parent's `height`, or the size a flex container gave the parent (see [Flexbox](#flexbox)).
- `border-radius` per corner, in lengths or percentages.
- `background-color`, and `background` or `background-image` with one `linear-gradient()` or `radial-gradient()` (angles, `to` sides and corners, color stops with positions, `circle`/`ellipse` with sizes and `at` positions), drawn over the color. A linear gradient's angle is measured as in a browser, whatever the box's shape: `135deg` on a wide, flat pill runs from the left end to the right one. A repeating gradient or one with a `background-size` (a pattern, such as hairline grid lines) isn't drawn; with several layers, the first gradient is. Background images (`url()`) are not supported.
- `outline`, `outline-width`, `outline-style`, `outline-color` and `outline-offset`: a solid line outside the border that follows its corners, whatever the style.
- `aspect-ratio` sizes boxes and images whose height (or width) is `auto`; flex and grid content aligns in that height. A box grows taller than its ratio when its content needs it and it doesn't clip.
- `opacity` and `visibility: hidden`.
- `box-shadow` draws every outer shadow of the list, with blur and spread (`inset` shadows are skipped). A view that clips its children (`overflow: hidden`) shows none.
- `::before` and `::after` with `content`.
- `appearance: none` on a `<select>` drops its chevron.

## Colors

Hex (3, 4, 6 and 8 digits), `rgb()`, `rgba()`, `hsl()`, `hsla()`, color names, `transparent`, `currentColor`, `oklch()`, `oklab()` and `color-mix()`. Tern UI's theme uses all of them, and they resolve natively.

## Selectors

Type, class, ID and attribute selectors (`=`, `~=`, `|=`, `^=`, `$=`, `*=`), the descendant, child, `+` and `~` combinators, `:is()`, `:where()`, `:not()`, and the structural pseudo-classes `:first-child`, `:last-child`, `:only-child`, `:nth-child()`, `:nth-last-child()`, the `-of-type` variants, `:root` and `:empty`.

State pseudo-classes that match from the elements' attributes: `:checked`, `:disabled`, `:enabled`, `:open` (an open `<details>` or `<dialog>`), `:modal` (a dialog opened with `showModal()`), `:popover-open` and `:user-invalid` (a field a blocked submit found invalid, see [Validation](controls.md#validation)). `:link` and `:any-link` match links.

Interactive pseudo-classes:

- `:active` matches a tappable element (a link, a button, an element with a click listener) while a finger is down on it. Only that element matches, not its ancestors.
- `:focus` matches the focused element: a text field being edited, or an element script focused.
- `:focus-visible` matches a focused text field, and an element focused from script. A tapped button doesn't match, as in a browser.
- `:focus-within` matches the focused element and its ancestors.
- `:hover` and `:visited` parse but never match.

Go restyles only when the app's CSS uses these, so an app without them pays nothing for them.

`@supports`, `@layer` and `@container` blocks are read without checking their condition: their rules always apply.

## Media queries

`@media` matches the phone's screen as a phone's browser would:

| Query | Matches |
|---|---|
| `screen`, `all` | Always (`print` never) |
| `min-width`, `max-width`, `width`, and the same for `height` | The area between the bars, in CSS pixels; `em` and `rem` here are 16px |
| `orientation` | `portrait` or `landscape` |
| `pointer: coarse`, `hover: none` | Always: a touch screen without hover |
| `prefers-color-scheme` | The phone's appearance (see [Dark mode](#dark-mode)) |
| `prefers-reduced-motion` | Reduce Motion on iOS, animations turned off on Android |
| `prefers-contrast: more` | Increase Contrast on iOS, Android 14's contrast setting |
| `display-mode: standalone` | Always |
| `display-mode: native` | Only in a Tern Native app |

Other media features never match. `matchMedia(query)` answers the same queries, with `change` events.

### display-mode: native

Browsers never match `display-mode: native`, since `native` isn't a display mode they know, so rules in it change only the app. Use it for what the native app shows differently: an app with pages has a navigation bar, a tab bar and bar items, so the site's own header would repeat them.

```css
@media (display-mode: native) {
	header.site {
		display: none;
	}
	main {
		margin-top: 1rem;
	}
}
```

A component that differs a lot natively can have a `.native.svelte` variant instead (see [iOS and Android](platforms.md)).

## Dark mode

The app follows the phone's appearance. When the phone switches, the host tells Go, `prefers-color-scheme: dark` matches, every screen is styled and laid out again, and the navigation bar, tab bar, status bar and native controls switch with it.

An app whose CSS has no `prefers-color-scheme: dark` rule stays light, bars included, as such a page does in a browser: a dark bar over a page that stays light would show white titles on a light background. With a dark rule, the user agent's styles turn dark too: light text, dark fields and buttons, and dialogs and popovers in a browser's dark Canvas color (`#121212`), which a sheet takes as its background.

Tern UI's theme has dark rules, so an app styled with it follows the phone without more work. Set `data-theme` on `<html>` if the app has its own switch, as on the web.

An app with a design of one appearance sets `mobile.appearance` in `tern.json` to `dark` or `light` (see [App config](app-config.md#keys)). The app then keeps it whatever the phone's setting: `prefers-color-scheme` in its CSS and in `matchMedia` always answers it, the user agent's styles follow it (with `dark`, also in an app without dark rules), and the bars, the status bar, alerts, action sheets, sheets, menus and the system's controls (switches, sliders, date pickers, select menus, fields) take it. On iOS, the keyboard does too; on Android, the keyboard app picks its own colors, usually the phone's. The default, `system`, follows the phone as above.

`mobile.tint` sets the app's accent color, such as `"#8b7cff"`: bar buttons, the back arrow, the selected tab, and the accent of the system's controls and menus. A page's own colors don't change.

## Fonts

- `font-family: system-ui` (also `-apple-system`, `BlinkMacSystemFont`, `SF Pro`, `ui-sans-serif`) is the system font: SF Pro on iOS, Roboto on Android, at every weight, in normal and italic. Go measures its text through the host's text engine (CoreText, Android's `Paint`), so lines break where the platform draws them. It is the default.
- `ui-monospace`, `monospace`, `SF Mono` and `SFMono-Regular` are the monospaced system font: SF Mono on iOS (`UIFont.monospacedSystemFont`), Android's monospace (`Typeface.MONOSPACE`), at every weight, measured through the host as `system-ui` is. `Menlo` is Menlo on iOS (regular and bold) and the monospaced system font on Android. Other monospaced names (`Consolas`, `Monaco`, `Courier`, …) use Go Mono, as does a PDF.
- `@font-face` fonts the app bundles: a TrueType file (`.ttf`, or `.otf` with TrueType outlines) in the app's `static` directory named by a root-relative URL, or one the CSS imports with a relative URL. The native build puts the file into the app; Go measures text with the font's own metrics and the host registers it to draw with, so lines break the same on both. A rule's `font-family`, `font-weight` and `font-style` choose the face, as on the web; a weight range (a variable font) counts as its first weight, and the font's other instances aren't used. A font on another server, and WOFF, WOFF2 or CFF-outline fonts, aren't loaded: the build warns, and the text falls back to the next family. The file adds its size to the app.
- Any other family uses the Go fonts, which the host registers.

```css
@font-face {
	font-family: 'Inter';
	src: url('/fonts/Inter-Regular.ttf') format('truetype');
}
@font-face {
	font-family: 'Inter';
	font-weight: 700;
	src: url('/fonts/Inter-Bold.ttf') format('truetype');
}
```
- `font`, `font-size` (with `smaller` and `larger`), `font-weight` (with `bolder` and `lighter`), `font-style` and `line-height`.

## Inline SVG

An `<svg>` is a view the size of its `width` and `height` (attributes or CSS, else from its `viewBox`), and each shape is a native shape layer: `path` (every command, arcs included), `circle`, `ellipse`, `rect` (with `rx`/`ry`), `line`, `polyline`, `polygon` and `g`, plus text, `<use>` and gradients (below). `viewBox` with `preserveAspectRatio` of `xMidYMid meet` (the default) or `none`, `transform`, and `fill`, `stroke`, `stroke-width`, `stroke-linecap`, `stroke-linejoin`, `fill-rule`, `fill-opacity`, `stroke-opacity` and `opacity`, as attributes or CSS, with `currentColor`. Stroked and filled icons drawn with these shapes, such as Tern UI's, show as on the web.

- **`<text>` and `<tspan>`** are native text views that Go places: `x`, `y`, `dx` and `dy` (the first value of a list), `text-anchor`, `dominant-baseline` (`middle`/`central`, `hanging`, `text-bottom`), `fill`, and the font properties as attributes or CSS (a number `font-size` is in user units). Text is measured as HTML text is, in the same fonts, and scaled with the drawing; a rotated, skewed or unevenly scaled `transform` turns the text view about the start of its baseline. A `<tspan>` with `x` or `y` starts a new chunk, which `text-anchor` aligns. Per-character positions and rotations, `textPath`, `textLength`, `letter-spacing` and stroked text aren't drawn.
- **`<use>`** draws what its `href` (or `xlink:href`) names: a `<symbol>` scaled from its `viewBox` into the use's `width` and `height` (the drawing's size if not set), or any shape or group, moved by `x` and `y`. The referenced element is found in the same `<svg>` first, then anywhere in the document, so an icon sprite in a hidden `<svg>` works. The use's style is inherited, so `currentColor` and `fill` on it color the symbol. A change to a symbol doesn't redraw the drawings that use it until they change themselves.
- **Gradients:** a `fill` of `url(#id)` naming a `<linearGradient>` or `<radialGradient>`, with `x1`/`y1`/`x2`/`y2` or `cx`/`cy`/`r`, `gradientUnits`, and stops with `offset`, `stop-color` and `stop-opacity` (attributes or `style`), also taken through the gradient's `href`. A fallback color after the URL is used if the id isn't found. `gradientTransform`, `fx`/`fy` and `spreadMethod` are ignored, and a gradient `stroke` draws its fallback color.

Not supported: patterns, clip paths, masks, markers, dashes and filters.

## Motion

Svelte's transitions and animations, and CSS transitions, run as native animations: Core Animation on iOS, an animator on Android. Go works out each animation's values once, when it starts; while it plays, neither Go nor JavaScript runs.

- **Svelte's `transition:`, `in:` and `out:`** with `fade`, `fly`, `slide`, `scale`, `blur` (as a fade: there is no blur) and custom transitions that return `css`. The native build runs the transition's `css` for a neutral element (opacity 1, no transform, 100 points square) and sends what it writes at each frame; Go turns opacity, `transform` (translation, scale, rotation) and `height`/`width` into the view's animation for its own size. An intro plays when its element is inserted into a screen that is already shown (not as a screen first renders, as Svelte doesn't play intros on mount); like Svelte's own, transitions are local: an element that comes or goes with an ancestor block doesn't animate. An outro keeps its element in layout, and its view without touches, until it ends; an outro that animates `height` or `width` (`slide`) takes the element out of layout at once, and the view shrinks while what is below it moves up along with it, as on the web. `|global` is ignored, transitions that only use `tick` don't animate, and a transition's `css` sees the neutral element's style, not the element's own.
- **`animate:flip`** (and any `animate:` function, taken as a FLIP with its delay, easing and duration): an element of a keyed `{#each}` that moves when the list changes slides from its old place to its new one.
- **CSS `transition`** of `opacity`, `transform` (and `translate`, `rotate`, `scale`), `background-color` and `all`, with durations, delays and timing functions (`ease` and its variants, `linear`, `cubic-bezier()`, `steps()`). Other properties change at once.
- **Reduce Motion** (iOS) and removed animations (Android): only opacity and colors animate; moves, scaling, turns and slides are skipped.
- `@keyframes` animations of `opacity` and transforms (`transform`'s translation, scale and rotation, and the `translate`, `scale` and `rotate` properties), finite or `infinite`, with `animation-duration`, `-delay`, `-timing-function` (also per keyframe), `-iteration-count`, `-direction` and `-fill-mode`. Go samples the keyframes once for the element's size, with the iterations and directions in the values, and the host plays them (Core Animation, an Android `ValueAnimator`); an infinite animation loops on its own. The animation starts when its element gets it and restarts when it changes (another name, duration or size); the same animation in a later patch keeps running. An infinite animation that only rotates its element is a spin, as before. A finite animation with more than 8 iterations plays 8. With Reduce Motion, only the opacity part runs (Tern UI's components also turn their animations off under `prefers-reduced-motion`).

## Not supported

What the layout engine doesn't do yet in an app. Unsupported properties are skipped without an error.

- **Interaction styles:** `:hover` and `:visited` never match.
- **Motion:** `@keyframes` of properties other than opacity and transforms (colors, sizes, `skew`), `animation-play-state` and the second and later animations in a list; transitions of properties other than opacity, transforms and the background color; `blur` (a fade), and transitions that only use `tick` (see [Motion](#motion)).
- **Positioning:** sticky `bottom`, `left` and `right`.
- **Transforms:** 3D, and skew on Android.
- **Grid:** subgrid, masonry and named lines.
- **Flexbox:** `order`.
- **Boxes:** background images, repeating and conic gradients, more than one gradient, `inset` shadows, outline styles other than solid, `filter`, `backdrop-filter`, `clip-path`, `mask`, `object-position`.
- **Text:** `@font-face` fonts that aren't bundled TrueType files (remote URLs, WOFF, WOFF2, CFF outlines), `unicode-range`, `text-overflow` other than `ellipsis` (a string), `text-shadow`, `font-variant`, `hyphens`, and writing modes. Right to left: tables keep their columns left to right, a horizontal scroll view starts at its left, absolutely positioned elements without `left` or `right` are placed from the left, and `float` is physical (see [Right to left](#right-to-left)).
- **SVG:** patterns, clip paths, masks, markers, dashes, filters, `textPath` and per-character text positions, gradient strokes and `gradientTransform`.
- **Conditions:** `@supports` and `@container` conditions aren't checked (their rules always apply).
- **Measuring from script:** `getComputedStyle()` returns the element's inline style, bindings of the window and media such as `bind:scrollY` are dropped (size bindings such as `bind:clientWidth` work), and `MutationObserver` never calls back. Sizes and positions themselves work: see [Measuring and scrolling](how-it-works.md#measuring-and-scrolling).

Android has a few differences of its own in how it draws, such as shadows: see [iOS and Android](platforms.md).
