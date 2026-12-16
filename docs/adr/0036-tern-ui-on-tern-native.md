# 0036. Tern UI on Tern Native: the top layer and native mappings

- Status: Proposed
- Date: 2026-12-16

## Context

Tern UI (`@ternkit/tern/ui`, [ADR 0032](0032-tern-ui-for-platforms.md)) is 121 Svelte components built on the web platform: `<dialog>` and `showModal()` for dialogs, the Popover API and a `float()` helper for menus, listboxes and popovers, `position: fixed` for the toaster, CSS custom properties for the theme, `::after` underlines, state pseudo-classes such as `:checked`, gradients, `translate`, percentage corner radii, `box-shadow` and a rotating spinner. Tern Native ([ADR 0034](0034-tern-native.md)) runs the same Svelte code as native views, but before this work it had none of the top layer and only part of that CSS, so the components rendered without overlays and many looked wrong.

A real app built natively needs these components to work with the same API as on the web, and in places it should feel like the platform: a confirmation is the system's alert on iOS and Android, a dialog is a bottom sheet.

The choice was between mapping components by name (the host recognizes `Dialog`, `Menu`, `Toast`) and implementing the web platform features the components use, then mapping those features to native presentations.

## Decision

**Implement the web platform, not the components.** The renderer implements the DOM APIs the components call (`showModal`, `close`, `requestClose`, `showPopover`, `hidePopover`, `togglePopover`, `classList`, `dataset`, `document` listeners, `window` as the global object, constraint validation), and the native layout implements the CSS they use. Any component written the same way, Tern UI's or an app's, gets the same behavior. No host code knows a component's name.

**One generic top layer.** The renderer marks top-layer elements with attributes, which the native layout also matches as `:modal` and `:popover-open`: `tern-modal` (a modal dialog), `tern-popover-open` (an open popover) and `tern-anchor` (what `float()` asked for: an element or a point, a side, an alignment, an offset, and whether to match the anchor's width). Go finds these elements after layout and sends `layer` and `unlayer` patches. There are four kinds, decided from the markup:

- **alert**: a modal `role="alertdialog"` without fields. The title comes from `aria-labelledby`, the message from `aria-describedby`, the actions from its buttons; a button with `data-native-role="cancel"` is the cancel action, one with `data-native-role="destructive"` or class `danger` is destructive. iOS shows a `UIAlertController`, Android an `AlertDialog`. A tap clicks the button's element, so the component's handlers run as on the web.
- **sheet**: any other modal dialog. iOS presents a page sheet (`UISheetPresentationController`, a detent of the content's height plus large, with the grabber); Android a `Dialog` at the bottom with rounded top corners and a grabber (no AndroidX). The dialog's own views are inside; swiping it down sends `dismiss`.
- **popover**: an open popover with an anchor. Go places it as `float()` does in a browser (side, alignment, flip when it doesn't fit, shift to stay on screen) and the host shows its views over the page. A tap outside dismisses it unless it is a tooltip, whose taps pass through.
- **fixed**: any `position: fixed` element, such as the toaster. It stays on screen above the page instead of scrolling with it.

Closing from the platform (the sheet swiped down, a tap outside a popover) sends a `dismiss` event to the element. The renderer turns it into what the web would do: a dialog gets `cancel` then `close` (as Escape does), a popover gets a `pointerdown` on the document and Escape, then hides. Components that close on those, as Tern UI's do, need nothing native.

**Mappings that are the components' own markup.** Where a component should look native, it says so in markup that also makes sense on the web: AlertDialog marks its buttons with `data-native-role`, Dialog has a `@media (display-mode: native)` block that drops its card frame inside a sheet. CodeEditor keeps its textarea natively, as it does when CodeMirror fails to load in a browser.

**Not mapped.** Menus stay Tern UI's own popover rather than `UIMenu` / `PopupMenu`: the menu's items are Svelte markup with checkboxes, radio items, separators, shortcuts and submenus, which a platform menu can't render and whose state lives in the component. Tabs stay the component's segmented control rather than `UISegmentedControl`: the panels and keyboard behavior are the component's, and the control already looks like a segmented control. Tooltip and HoverCard open on hover, which phones don't have; they stay web-only, and their text stays in the accessible name and description for the next milestone. Toasts are the component's toast, fixed above the tab bar, rather than a system banner: neither platform has an in-app banner API, and the toast's actions are buttons in its markup.

**CSS the components need, live layout only.** `::before` and `::after` with `content`, `:checked`, `:disabled`, `:enabled`, `:popover-open`, `:modal` and `:open`, percentage `border-radius` and heights, `translate` and `transform: translate*()`, the first color of a gradient, `min()`, `max()` and `clamp()`, `box-shadow` (the largest outer shadow), `appearance: none` on a select (no native chevron), and an infinite animation whose keyframes rotate the element, which the host spins natively. These are parsed only for live layout, so PDF output is unchanged. Other animations and transitions don't run.

## Consequences

- An app gets dialogs, sheets, alerts, menus, listboxes, date pickers, popovers and toasts natively with the same components and code as on the web, and the gallery (`examples/ui`) runs natively as a Tern app with a native target: 5 tabs from tern.json, the other pages under More.
- A component library that uses the web platform the same way works too; one that positions overlays with JavaScript measurements (`getBoundingClientRect`) doesn't, because layout happens in Go after the script runs.
- The alert mapping depends on ARIA (`alertdialog`, `aria-labelledby`, `aria-describedby`). That is the same information assistive technology needs, so getting it right on the web gets it right natively.
- Elements in the top layer are laid out in the page and then lifted; a popover whose CSS depends on its containing block (percentages of a scrolling parent) can lay out differently from a browser's top layer.
- Animations other than rotation don't run: the indeterminate progress bar stands still, sheets and alerts animate with the platform's own transitions.
- Accessibility is the next milestone: `role` and `aria-*` already flow into the views (`View.Role`, `View.ARIA`), so VoiceOver and TalkBack can be mapped from them without changes to the components.
