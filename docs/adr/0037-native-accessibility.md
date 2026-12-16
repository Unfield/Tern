# 0037. Tern Native accessibility: one mapping in Go, thin hosts

- Status: Proposed
- Date: 2026-12-16

## Context

Tern Native ([ADR 0034](0034-tern-native.md)) draws a Svelte app as native views, and since [ADR 0036](0036-tern-ui-on-tern-native.md) Tern UI runs on it unchanged. The views carried `role` and `aria-*`, but the hosts read only labels: VoiceOver and TalkBack read every span of a button separately, didn't know a checkbox was checked, a tab selected or a slider's value, couldn't adjust sliders, weren't kept inside open dialogs, and missed toasts. Text ignored the phone's text size.

The web already says what a screen reader needs: roles, names, states and live regions, computed by the browser from the DOM. Tern UI's components write correct ARIA for the web. The question was where to compute what the platforms need, and how much each host should know.

## Decision

**Go computes accessibility; the hosts map it.** For every element view, package `mobile` (`a11y.go`) computes a small, platform-neutral description, sent with the view's other fields:

- `role`: the ARIA role, explicit or implicit (`button`, `a[href]` is `link`, `h1`–`h6` `heading`, `input type=checkbox` `checkbox`, `progress` `progressbar`, `ul` `list`, `dialog` `dialog`, and so on). A box that listens to `click` without a role is a `button`. A block of plain text gets `text`.
- `a11y`: the accessible name, computed as browsers do in the cases real apps use: `aria-labelledby`, `aria-label`, `<label for>` and a wrapping `<label>`, `alt`, a `legend`, `figcaption` or `caption`, the text content for roles named by their content (button, link, tab, option, menuitem, heading...), then `title`. Text inside `aria-hidden`, unrendered elements and form fields is skipped.
- `ax`: flags. Element (read as one), hidden, modal, checked, mixed, selected, expanded, collapsed, pressed, toggle, disabled, invalid, required, current, adjustable, vertical.
- `lv` (a heading's level), `av` (a value: a slider's `aria-valuetext` or value, a combobox's shown choice), `ad` (a hint: `aria-describedby`, plus `aria-errormessage` when invalid), `ar` (a range: "min max now") and `as` (an item's "position size", or "0 size" for a list).

**Grouping is decided in Go.** An element with a leaf role (button, link, checkbox, tab, option, heading, image...) or a run of text without anything interactive inside is one element: the host hides its children, so "Save" and "→" are read as one button. A checkbox or radio button inside its `<label>` (Tern UI hides the input and draws its own) is read as the label, with the control's role and state, and a tap or VoiceOver's activation of the label toggles it as a browser does. A `<label for>`, text named by a control's `aria-labelledby` and a control's own text named that way are not read again. `aria-hidden`, `inert`, decorative images (`alt=""`) and the backdrop are hidden.

**Live regions are diffed in Go.** `aria-live`, `role="alert"`, `status` and `log` regions are watched; after each update Go compares their text with what it was and sends an `announce` patch with what was added or changed (the whole text for `aria-atomic`), polite or assertive. A region's first appearance is silent, except an alert's. Buttons and links in a region (a toast's "Dismiss") are not announced. The hosts post it (`UIAccessibility.post(.announcement)`, `announceForAccessibility`).

**Focus follows the web.** `element.focus()` and `autofocus` move the accessibility focus (a `focus` patch, type `a11y` for non-fields); a popover or dialog that opens takes it, and closing one gives it back to the element whose tap opened it. Sheets and alerts are platform presentations, which keep the screen reader inside them; for modal views over the page the iOS host marks the layer and its overlay `accessibilityViewIsModal` and hides the bars.

**Text size and motion are media.** The layout's root font size is scaled by the phone's text size (iOS Dynamic Type through `UIFontMetrics`, Android's `fontScale`), clamped to 0.8–2.0, so `rem` and `em` sizes scale and `px` sizes don't, as in a browser that zooms text only. A change at runtime lays every screen out again. `prefers-reduced-motion` and `prefers-contrast: more` follow the phone's settings. The hosts call one function, `SetPreferences(textScale, reducedMotion, moreContrast)`.

**Hosts stay generic.** iOS maps roles and flags to `UIAccessibilityTraits`, `accessibilityValue`, `accessibilityHint`, `.adjustable` with increment and decrement that send the same arrow keys a keyboard would, container types, and the expanded status on iOS 18. Android maps them in a `View.AccessibilityDelegate`: class names (`Button`, `CheckBox`, `Switch`, `RadioButton`, `SeekBar`, `ProgressBar`, `Spinner`, `ActionBar$Tab`...), checkable and checked, selected, enabled, heading, hint text, state description (mixed, expanded, current, required, value), `RangeInfo`, `CollectionInfo` and `CollectionItemInfo`, scroll actions for sliders, expand and collapse; an element box drops its children from the tree. Neither host knows a component.

## Consequences

- Any Svelte code with correct ARIA is accessible natively. Tern UI's components needed no change; the renderer now toggles a label's checkbox or radio button on click, as browsers do.
- The accessibility fields are part of the view diff: a change of name or state updates only that view. A name that comes from another element (`aria-labelledby`, `<label for>`) updates when the named element's own view changes.
- Computing names walks the element's subtree: mounting 500 rows and toggling them cost about 2–4 % more in the native-todo benchmarks.
- Neither platform has an API for a heading's level; Go sends it, and the hosts don't use it yet. iOS has no "required" state.
- What VoiceOver and TalkBack actually say was checked through the accessibility tree (XCUITest, `uiautomator dump`) and the hosts' scripted actions, not by listening.
