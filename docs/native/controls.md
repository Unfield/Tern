# Controls and forms

Form fields are written as ordinary HTML and become the platform's own controls: a text field is a `UITextField` on iOS and an `EditText` on Android, a switch is a `UISwitch` or a `Switch`. The page's CSS still sizes and styles each control's box. This page lists the controls, their events and bindings, and what forms do natively.

## The controls

| Element | iOS | Android | Events | Binding |
|---|---|---|---|---|
| `<input>` (text and the types below) | `UITextField` | `EditText` | `input` per change, `change` and `blur` when editing ends, `focus`, `keydown` with `key: "Enter"` for the return key | `bind:value` |
| `<textarea>` | `UITextView` that grows with its text from its `min-height` (about two lines by default), with the placeholder, which stays while the empty field has focus. Its lines are drawn at the CSS `line-height`, each centered in its line as in a browser; `overflow: auto` on it changes nothing, the text view scrolls its own text | A multi-line `EditText` that grows with its text | `input`, `change` and `blur` when editing ends, `focus` | `bind:value` |
| `<select>` | A button that shows the selected option and opens a menu of the options (`UIMenu`) | A view with the value and a chevron; a tap opens a `PopupMenu` with radio items | `input` and `change` | `bind:value` |
| `<select multiple>` | A button that shows the selected options' labels; a tap opens a menu that stays open while options are toggled, with a checkmark on each selected one (`UIMenu`) | A view with the labels and a chevron; a tap opens a dialog with a checkbox per option | `input` and `change` after each toggle | `bind:value` (an array of values) |
| `<input type="color">` | A swatch of the value; a tap opens `UIColorPickerViewController` | A swatch; a tap opens the host's color dialog: a palette of 60 colors and a field for any `#rrggbb` (Android has no color picker of its own) | `input` while the color changes, `change` when the picker closes with another color (iOS); `input` and `change` for the chosen color (Android) | `bind:value` (`#rrggbb`) |
| `<input type="checkbox" switch>` or `role="switch"` | `UISwitch` | `Switch`, at its own size, centered in its box | `change` | `bind:checked` |
| `<input type="checkbox">`, `type="radio"` | Drawn by the host as a box or a circle, from the page's CSS | The same | `change` | `bind:checked`, `bind:group` |
| `<input type="range">` with `min`, `max`, `step` | `UISlider` | `SeekBar`, the width of its box | `input` while sliding, `change` at the end | `bind:value` (a number) |
| `<input type="date">`, `time`, `datetime-local` with `min`, `max` | A compact `UIDatePicker` | A pill with the value; a tap opens `DatePickerDialog` and `TimePickerDialog` | `input` and `change` | `bind:value` |
| `<input type="file">` | A button with the chosen file's name, "{count} files" for several, or "Choose File", in the app's or the phone's language; a tap opens a menu of Photo Library, Take Photo and Choose File at the button for images or any file, the document picker for other types | A button; a tap opens a menu at the button with Photo Library, Take Photo and Choose File for images or any file, the file picker for other types | `input`, `change`, `cancel` | `bind:files` |
| `<button>` | A view with the button's content | The same | `click` | |

Values are strings, as on the web: a color is `#rrggbb` in lower case (`#000000` when the value isn't one), dates are `YYYY-MM-DD`, times `HH:MM` and `datetime-local` values `YYYY-MM-DDTHH:MM`. A range without a value starts in the middle of its range, as in browsers; `step="any"` slides freely. `<optgroup>`s are flattened into one list of options. A `<select multiple>`'s selection is its options' `selected` attributes, or the array `bind:value` sets; `selectedOptions`, `options` and `selectedIndex` work on selects.

The file input and the pickers it opens, `accept` and `capture`, are covered in [Device APIs](device-apis.md#files-and-the-camera).

### Text field types

`type` picks the keyboard and what the system offers to fill in:

| `type` | iOS | Android |
|---|---|---|
| `text`, `search` and others | Default keyboard, autocorrection | Text, autocorrection |
| `number` | Decimal pad | Numbers, signed and decimal |
| `email` | Email keyboard, no autocapitalization or autocorrection, offered as the user name for password autofill | Email address, autofill hint "username" |
| `url` | URL keyboard, no autocapitalization or autocorrection | URI |
| `password` | Secure entry, no autocapitalization or autocorrection, password autofill | Hidden text, autofill hint "password" |
| `tel` | Default keyboard | Phone keypad |

`placeholder` and `disabled` work on every control. These attributes refine what `type` picks, on `<input>` and `<textarea>`:

| Attribute | What it does |
|---|---|
| `inputmode` | The keyboard, over the one `type` picks: `numeric` (a number pad), `decimal`, `tel`, `email`, `url`, `search`, `text`, or `none`. On iOS, `numeric`, `decimal` and `tel` also turn off autocapitalization and autocorrection. |
| `enterkeyhint` | The return key's label: `enter`, `done`, `go`, `next`, `previous` (Android only; iOS shows its default), `search` or `send`. Without it a single-line field shows "Done" (`search` fields show "Search"). |
| `autocomplete` | What autofill offers: the field name (the last token, such as `current-password` in `section-login current-password`) becomes iOS's text content type and Android's autofill hint, for the common names (`username`, `current-password`, `new-password`, `one-time-code`, `email`, `name` and its parts, addresses, `postal-code`, `tel`, `url`, card fields, `bday`). `off` turns autocorrection off and, on Android, autofill. Names a platform has no type for are ignored. |
| `autocapitalize` | Capital letters as the user types: `off` or `none`, `on` or `sentences`, `words`, `characters`. On a field, or on its `<form>` for all its fields. Without it, text fields and text areas capitalize sentences on iOS and Android capitalizes only in text areas; `email`, `url` and `password` fields, and number, phone, email and URL keyboards, don't capitalize. iOS's `UITextAutocapitalizationType`, Android's `TYPE_TEXT_FLAG_CAP_*`. |
| `autocorrect` | `off` turns autocorrection off, `on` turns it on even where the type turns it off. |
| `spellcheck` | `false` turns spell checking off (on Android, the keyboard's suggestions too), `true` turns it on. Inherited from the field's ancestors, as in HTML. |
| `readonly` | The field shows its text and doesn't edit: no keyboard comes up. Its value is still posted. |

Script can select a field's text: `setSelectionRange(start, end)` and `select()` (which also focuses it) select on the platform's field. `selectionStart` and `selectionEnd` read the field's selection, or its caret, as the user left it or script set it last, in UTF-16 offsets as in browsers. The hosts tell Go about every move of the selection; Go keeps it and answers when script asks, so moving the caret doesn't run the app's JavaScript. A value set by script puts them at the end of the new text. A field Go fills shows the start of its text when it isn't being edited.

Hidden inputs (`type="hidden"`) take no space and are posted with their form.

## Bindings

`bind:value`, `bind:checked`, `bind:group` and `bind:files` work on `<input>`, `<textarea>` and `<select>`. Svelte doesn't allow `bind:` on elements when it compiles for a custom renderer, so the native build rewrites them before Svelte sees them; the web build keeps Svelte's own bindings, so one component serves both.

| Binding | Native rewrite |
|---|---|
| `bind:value={x}` | `value={x}` and an `oninput` that sets `x` (`onchange` on a `<select>`). For `type="number"` and `type="range"`, `x` is a number, or `null` when the field is empty. On a `<select multiple>`, `x` is an array of the selected options' values. |
| `bind:checked={x}` | `checked={x}` and an `onchange` that sets `x`. |
| `bind:group={g}` | A radio: `checked={g === value}`, set on change. A checkbox: `checked={g.includes(value)}`, and the value added to or removed from `g`. |
| `bind:files={f}` | An `onchange` that sets `f` to the picked files. |

A handler the element already has (`oninput`, `onchange`) runs after the assignment. `bind:this` works as on the web. The native build fails with the file, line and column for a binding it can't rewrite: `bind:group` without a static `type` of radio or checkbox or without a `value`. Size bindings (`bind:clientWidth`, `bind:contentRect` and the like) become a `tern-measure` attribute that the renderer fills from Go's layout after each layout that changes the size. Bindings that read the window or media (`bind:scrollY`, `bind:currentTime`, …) are dropped; [iOS and Android](platforms.md) lists them.

## Forms

Forms work as they do with `enhance` on the web: a post goes to the page's action in the background, and the result updates `form` (see [Form actions](data.md#form-actions)).

- **Submitting.** A tap on a submit button (`<button>` without a type or with `type="submit"`, `<input type="submit">`), the return key in a single-line field of the form (with the form's first enabled submit button), or `form.requestSubmit()`. The `submit` event fires first, with `event.submitter`; `preventDefault()` stops it. The return key in a `<textarea>` adds a line.
- **The `form` attribute.** A control outside its form joins it with `form="id"`, as in a browser: a submit or reset button in a `Dialog`'s footer, for one, submits or resets the form with that id in the dialog's body. `button.form` is that form, `form.elements` and `new FormData(form)` include such controls, and the return key in a field with `form="id"` submits that form. A `form` attribute that names no form leaves the control without one.
- **What is posted.** Every named, enabled field of the form, as in a browser: checked checkboxes and radios (`on` without a `value`), the selected option, picked files, and the submit button that was used. Fields inside a disabled `<fieldset>` are left out. Fields outside the `<form>` element (with a `form` attribute) are not collected.
- **Reset.** `form.reset()`, which a successful action runs, sets text fields, text areas and selects back to their first values. Checkboxes and radio buttons keep their state.
- **Focus.** `element.focus()` gives a text field the keyboard, and `blur()` takes it away, as in a browser: the keyboard closes, `blur` and `focusout` fire, and `document.activeElement` is `document.body` again. `autofocus` works in a dialog opened with `showModal()`. A focused field scrolls above the keyboard. A tap beside the field closes the keyboard; a tap on a button, a link or another control works at once and leaves it open (a chat's send button).
- **Labels.** A tap on a `<label>` toggles its checkbox or radio button, or opens its file input's picker, as a click on a label does in a browser.

### Validation

Forms check their fields before they submit, as in a browser. The built-in constraints are `required` (on text fields, selects, checkboxes, and radio groups: one of the group's radios checked), `minlength` and `maxlength`, `pattern` (the whole value has to match), `type="email"` (with `multiple`, a comma-separated list) and `type="url"`, and `min` and `max` on `type="number"` and `type="range"`. Empty fields are only checked for `required`. Disabled and read-only fields, fields in a disabled `<fieldset>`, and hidden inputs aren't checked.

When a submit button is tapped, the return key is pressed in a field, or `form.requestSubmit()` is called, and a field fails:

- the form doesn't submit, and no `submit` event fires;
- each invalid field gets an `invalid` event;
- the first invalid field gets the keyboard (unless its `invalid` handler calls `preventDefault()`);
- the invalid fields match `:user-invalid` in CSS, and VoiceOver and TalkBack read them as invalid, until the user changes them into valid values.

```css
input:user-invalid { border-color: #d33; }
```

There are no browser bubbles with the message. `novalidate` on the form, or `formnovalidate` on the submit button, skips the checks. [Tern UI](ui.md)'s `Form` sets `novalidate` when it has rules, and shows its own messages as the user types.

The constraint validation API works for an app's own checks too: `setCustomValidity`, `validity` (`valid`, `customError`, `valueMissing`, `typeMismatch`, `patternMismatch`, `tooShort`, `tooLong`, `rangeUnderflow`, `rangeOverflow`), `validationMessage`, `willValidate`, `checkValidity()` and `reportValidity()`. Check on the server as well (a `kit.FormAction`'s `validate` tags do).

## A complete form

This is the form tab of `examples/native-todo`, reduced to one of each control. It is a component of its own and runs unchanged in a browser.

```svelte
<script lang="ts">
	let prio = $state('normal');
	let text = $state('');
	let level = $state(40);
	let alerts = $state(true);
	let done = $state(false);
	let due = $state('2026-12-24');
	let colors = $state<string[]>(['red']);
	let size = $state('m');
	let saved = $state('');

	function save(e: SubmitEvent) {
		e.preventDefault();
		saved = JSON.stringify({ prio, text, level, alerts, done, due, colors, size });
	}
</script>

<form class="form" onsubmit={save}>
	<label class="line">Priority
		<select bind:value={prio}>
			<option value="low">Low</option>
			<option value="normal">Normal</option>
			<option value="high">High</option>
		</select>
	</label>

	<textarea placeholder="Several lines …" bind:value={text}></textarea>

	<label class="line">Level {level}
		<input type="range" min="0" max="100" step="5" bind:value={level} />
	</label>

	<label class="line">Reminders <input type="checkbox" switch bind:checked={alerts} /></label>
	<label class="line">Done <input type="checkbox" bind:checked={done} /></label>
	<label class="line">Due <input type="date" bind:value={due} /></label>

	<fieldset>
		<legend>Colors</legend>
		<label><input type="checkbox" value="red" bind:group={colors} /> Red</label>
		<label><input type="checkbox" value="blue" bind:group={colors} /> Blue</label>
	</fieldset>

	<fieldset>
		<legend>Size</legend>
		<label><input type="radio" value="s" bind:group={size} /> Small</label>
		<label><input type="radio" value="m" bind:group={size} /> Medium</label>
	</fieldset>

	<button type="submit">Save</button>
	{#if saved}<p>{saved}</p>{/if}
</form>

<style>
	.form { display: flex; flex-direction: column; gap: 12px; padding: 16px; font-family: system-ui; }
	.line { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
	select, textarea { padding: 8px; border: 1px solid #ccc; border-radius: 8px; font: inherit; }
	input[type='range'] { flex: 1; }
	fieldset { display: flex; gap: 16px; border: 0; padding: 0; }
	button { padding: 10px; border: 0; border-radius: 8px; background: #3a4ce0; color: white; font: inherit; }
</style>
```

Screenshots of the full form tab, light and dark: `examples/native-todo/screenshots/native-p2m2-form*.png` (iOS) and `native-p2m3-android-form*.png` (Android).

## Styling controls

The page's CSS styles the control's box: size, margin, padding, border, `border-radius`, background, font and text color. The native control draws inside it. The user agent's defaults are a browser's (a 2px gray border and a white background for fields; dark fields and buttons when the phone is in dark mode and the app's CSS has a `prefers-color-scheme: dark` rule); `appearance: none` on a `<select>` drops its chevron so a custom one can be drawn. See [Styling and layout](styling.md).

## Not supported yet

- `<input type="color">`'s `list` (suggested colors) and `alpha`; Android's color dialog is the host's own palette, not a full color picker.
- `<select multiple>` with `size` (a list box drawn in the page): it is always a button with a menu.
- Validation bubbles, `:invalid` and `:valid` (only `:user-invalid` matches), `step`, and `min` and `max` on dates.
- `setSelectionRange()`'s `direction` is ignored, and `selectionDirection` isn't there; no `selectionchange` event fires.
