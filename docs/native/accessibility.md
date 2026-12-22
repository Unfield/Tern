# Accessibility

VoiceOver on iOS and TalkBack on Android read a Tern Native app from its markup. Go works out what a screen reader needs from the elements, as a browser builds its accessibility tree from the DOM, and the hosts map it to each platform's accessibility API. Code with correct HTML and ARIA for the web is accessible natively; there is nothing native-specific to write. [ADR 0037](../adr/0037-native-accessibility.md) records the design.

## Write it as for the web

The rules are the web's: use the right element, name what has no visible text, and keep state in ARIA where the element has none of its own.

```svelte
<script>
	let items = $state([
		{ id: 1, name: 'Milk', done: true },
		{ id: 2, name: 'Bread', done: false }
	]);
	let open = $state(false);
	let volume = $state(40);
</script>

<h1>Shopping</h1>

<button aria-expanded={open} onclick={() => (open = !open)}>Filters</button>

<ul>
	{#each items as item (item.id)}
		<li>
			<label><input type="checkbox" bind:checked={item.done} /> {item.name}</label>
			<button aria-label="Delete {item.name}" onclick={() => (items = items.filter((i) => i !== item))}>
				<svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18" stroke="currentColor" /></svg>
			</button>
		</li>
	{/each}
</ul>

<label for="vol">Volume</label>
<input id="vol" type="range" min="0" max="100" bind:value={volume} aria-valuetext="{volume} percent" />

<p role="status">{items.filter((i) => !i.done).length} left</p>
```

Natively, VoiceOver and TalkBack read the heading as a heading, the Filters button with its expanded state, each row's checkbox as its label ("Milk, checkbox, checked"), the delete buttons by their `aria-label` (the icon is hidden), the slider as "Volume, 40 percent", adjustable by swiping up and down, and the status line when its count changes.

## Roles

An element's role is its `role` attribute (the first role Tern knows), or the role its element implies:

- `button` and `summary`, and inputs of type `button`, `submit`, `reset`, `image` and `file`: button.
- `a[href]`: link. `h1` to `h6`: heading, with its level (or `aria-level`).
- `img`: image; with `alt=""` and no `aria-label`, decorative and not read.
- Checkboxes, radio buttons, `<input type="checkbox" switch>` (switch), range inputs (slider), `<progress>`, text fields and search fields, `<select>` (combobox), lists and list items, `<dialog>`.
- From ARIA: tabs and tab lists, menus and menu items, listboxes and options, `alert`, `status`, `log`, grids and cells, trees, landmarks and the rest of the common roles.
- Landmarks: `<header>` and `<footer>` of the page (not of an `<article>`, `<aside>`, `<main>`, `<nav>` or `<section>`) are `banner` and `contentinfo`; `<nav>`, `<main>`, `<aside>` and `<search>` are `navigation`, `main`, `complementary` and `search`; a `<section>` or `<form>` is `region` or `form` when it has a name, as in browsers. See [Landmarks](#landmarks). `meter` reads as a progress bar, `spinbutton` and `scrollbar` as sliders, `presentation` as none.
- A box with a `click` listener and no role is a button, so a tappable `<div>` is still announced as one. Prefer a `<button>`. A box that holds buttons, links or fields of its own (a card whose listener hears their clicks bubble up) isn't: its controls are read and activated each.

## Names and hints

A view's name is, in order: `aria-labelledby`, `aria-label`, a field's `<label for>` or wrapping `<label>`, an image's `alt`, a `<legend>`, `<figcaption>` or `<caption>`, the text of a button, link, tab, option, menu item or heading, then `title`.

A name or hint from other elements follows them: when the text of an element that `aria-labelledby`, `aria-describedby` or `aria-errormessage` names changes, or what is inside it, the element it names reads the new text.

A control named by its label and itself (`aria-labelledby="label self"`, as a date picker's button does) reads the label as its name and what it shows as its value.

`aria-describedby` is the hint, read after the name. When the element is invalid (`aria-invalid`), `aria-errormessage`'s text is read too, so a form field's error from a Go action is read with the field.

## States and values

- **States:** `aria-checked` (with `mixed`), `checked`, `aria-selected` (also on a grid cell around a button), `aria-expanded`, `aria-pressed` (a toggle button), `disabled` and `aria-disabled` (also from a disabled `<fieldset>`), `aria-invalid` (and a field a blocked submit found invalid, see [Validation](controls.md#validation)), `required` and `aria-required`, and `aria-current`.
- **Values:** sliders and progress bars read `aria-valuetext`, or their value (a progress bar as a percentage), with their range. A combobox reads the choice it shows.
- **Adjusting:** a slider (a range input, or `role="slider"`) is adjustable. VoiceOver's swipe up and down and TalkBack's scroll actions send the arrow keys a keyboard would (`ArrowRight`/`ArrowLeft`, or `ArrowUp`/`ArrowDown` with `aria-orientation="vertical"`), so a custom slider's own key handler moves it. On Android, a slider without a native seek bar (Tern UI's range slider) also takes TalkBack's set-progress action, by stepping with arrow keys, and reports its new value.
- **Position in a set:** list items, tabs, options, menu items and radio buttons are read with their position ("3 of 7"), and lists, tab lists, listboxes, menus and radio groups with their size.

## Grouping and hiding

- A button, a link, a heading, a list item without controls, or a block of text is read as one element, not span by span.
- A checkbox or radio button inside its `<label>` is read as the label, and activating the label toggles it, as a click on a label does in a browser. Tern UI hides the input and draws its own, and this keeps it readable.
- Not read on their own: `aria-hidden` and `inert` content, decorative images (`alt=""`), a `<label for>` (it is read as its field's name), and text that names a control through `aria-labelledby`.

The reading order is the layout's: top to bottom, then left to right, as the platforms sort views. Keep the visual order and the reading order the same, as on the web.

## Dialogs and focus

- Sheets and alerts are the platforms' own presentations, which keep the screen reader inside them (see [Tern UI on native](ui.md#the-top-layer)).
- A dialog or popover over the page takes the focus when it opens. On iOS a modal one also hides the page and the bars from VoiceOver. An element with `aria-modal="true"` and `position: fixed` that isn't a sheet hides the page, the bars and the other layers from VoiceOver and TalkBack too.
- Closing a dialog or popover gives the focus back to the element whose tap opened it.
- VoiceOver's escape gesture (a two-finger scrub) closes sheets and dismissable popovers.
- `element.focus()` and `autofocus` (also in a dialog opened with `showModal()`) move VoiceOver's or TalkBack's focus; a text field also gets the keyboard.
- Switching tabs and pushing a screen are announced as a screen change (`.screenChanged` on iOS, the screen's pane title on Android).

## Live regions

`aria-live="polite"` or `"assertive"`, and `role="alert"`, `"status"` and `"log"`, are announced when their text changes:

- The region says what was added: the text of its new children (a toast in a toaster's list), else its whole text. With `aria-atomic="true"` it always says its whole text.
- A region that is there when its screen opens says nothing, nor does one that appears later, except an alert, which says its text when it appears.
- `aria-live="off"`, `aria-busy="true"` and an empty text say nothing. Buttons and links in a region (a toast's "Dismiss") aren't read.
- A region inside another region is the outer one's.

Tern UI's toasts and its `announce()` are read this way.

```svelte
<script>
	let saved = $state('');
	async function save() {
		// …
		saved = 'Saved';
	}
</script>

<button onclick={save}>Save</button>
<p aria-live="polite">{saved}</p>
```

## Landmarks

On iOS each landmark is a landmark container, so VoiceOver's rotor has a Landmarks entry that moves between them, as it does on a web page in Safari. A landmark is read by its name (`aria-label`, `aria-labelledby`), else by its role ("navigation", "main", "content information"; these role names are English). Name landmarks when a page has more than one of a kind:

```svelte
<nav aria-label="Sections">…</nav>
<main>…</main>
<aside aria-label="Related">…</aside>
```

TalkBack has no landmark navigation for native views. On Android 14 and later each landmark's name is its container title, which TalkBack says when its focus moves into the landmark; older versions don't say it. Headings are the way to move through a page on both platforms (VoiceOver's headings rotor, TalkBack's heading navigation).

## Text size

The root font size follows the phone's text size: iOS Dynamic Type and Android's font scale, between 0.8 and 2 times the default. Sizes in `rem` and `em` (and percentages) scale with it, `px` sizes don't. A change while the app runs lays every screen out again.

Size text in `rem` so it follows the setting, and let boxes grow with their text (`min-height` rather than a fixed `height`). Tern UI's theme does this. Screenshots of the gallery at the largest size are in `examples/ui/screenshots/native-a11y-*.png`.

## Motion and contrast

- `prefers-reduced-motion` matches when Reduce Motion is on (iOS) or animations are turned off (Android's animator duration scale). Sheets present without animation on iOS then.
- `prefers-contrast: more` matches with Increase Contrast on iOS (Darker Colors) and with Android 14's contrast setting.

Both update while the app runs, and `matchMedia` fires `change`.

## Platform differences

- **Heading levels.** iOS has the header trait (VoiceOver's headings rotor), with the level as the value ("level 2") and as `accessibilityTextHeadingLevel`. Android's accessibility API has no heading level, so the level is in the state description.
- **Required, invalid.** iOS has no "required" or "invalid" state: "Required" starts the hint, and "Invalid" before it. Android marks an invalid field's content invalid, and reads `aria-errormessage`'s text as its error.
- **Editing a text area.** A `<textarea>` is a `UITextView`, whose accessibility traits are UIKit's own, as an `<input>`'s `UITextField`'s are: the host sets only their name and hint. Testing tools that look for an "is editing" state may not find it on a `UITextView` that has the keyboard.
- **Expanded.** iOS 18 and newer use the expanded status; Android reads expanded or collapsed in the state description and offers the expand and collapse actions.
- On Android, a view TalkBack's focus is on isn't reused for another row while the list scrolls.

## Checking without a screen reader

The hosts' test scripts (`-TernScript` on iOS, `--es TernScript` on Android; see [Internals](internals.md)) have accessibility steps:

- `ax` logs what VoiceOver or TalkBack would read on screen, in order.
- `activate:Label`, `increment:Label` and `decrement:Label` do what the screen reader's activate and adjust actions do on the element named Label.

In Go, `TestAccessibility` and its neighbours in [mobile/a11y_test.go](../../mobile/a11y_test.go) show what the views carry for a piece of markup.

## Not done yet

- TalkBack has no landmark navigation for native views (see [Landmarks](#landmarks)).

## How it is sent

Each view carries its accessibility in the patches: `role`, `a11y` (the name), `ax` (flags for one element, hidden, modal, landmark and the states), `lv` (a heading's level), `av` (the value), `ad` (the hint), `ar` (a range: min, max and now) and `as` (a position in a set). `announce` patches carry a live region's text, and `focus` patches with type `a11y` move only the screen reader's focus. iOS maps them to `UIAccessibilityTraits`, `accessibilityValue`, `accessibilityHint` and container types; Android to an `AccessibilityDelegate` with class names, states, `RangeInfo`, `CollectionInfo` and `CollectionItemInfo`. The flag values are in [Internals](internals.md) and [mobile/a11y.go](../../mobile/a11y.go).
