# Gestures and haptics

A tap is a click on the element under the finger, which bubbles up through its parents as in a browser: a button inside a box that listens to click gets its own tap, and the box hears it once, after the button. Gestures beyond a tap use each platform's own recognizers, but you write them as ordinary markup and DOM events, so the same component still works in a browser. Haptics are `navigator.vibrate` and a small `haptics` object from `@ternkit/tern/device`.

`examples/native-todo` uses every gesture on this page: swipe to delete or tick a todo, a long-press menu, pull to refresh, and a card you can drag on the form tab. The design is recorded in [ADR 0035](../adr/0035-native-gestures-and-device-apis.md).

## Swipe actions

An element with `data-native-swipe` holds the swipe actions of its **parent** element. Its links and buttons become the actions: at the trailing edge, or at the leading edge with `data-native-swipe="leading"`.

In the app the element itself isn't drawn. A horizontal drag on the parent row reveals the actions behind it. A tap on an action, or a full swipe for the first action, is a click on its element. In a browser the element is ordinary markup, so you decide what the web shows: below, the delete button stays visible on the web, and the leading action is hidden with `hidden`.

```svelte
<script>
  let todos = $state([
    { id: 1, text: 'Buy milk', done: false },
    { id: 2, text: 'Call Sam', done: false },
  ]);

  function toggle(todo) {
    todo.done = !todo.done;
  }
  function remove(todo) {
    todos.splice(todos.indexOf(todo), 1);
  }
</script>

<ul>
  {#each todos as todo (todo.id)}
    <li class:done={todo.done}>
      <button onclick={() => toggle(todo)}>{todo.text}</button>
      <span data-native-swipe>
        <button aria-label="Delete" data-native-icon="trash" data-native-role="destructive" onclick={() => remove(todo)}>×</button>
      </span>
      <span hidden data-native-swipe="leading">
        <button data-native-icon="checkmark" data-native-color="#16a34a" onclick={() => toggle(todo)}>Done</button>
      </span>
    </li>
  {/each}
</ul>
```

What each action takes from its element:

| Markup | Effect |
|---|---|
| `aria-label`, else the text | The action's label. |
| `data-native-icon="name"` | An SF Symbol on iOS, the matching Material icon on Android (see [Icons](platforms.md#icons)). |
| `data-native-role="destructive"` | Red. A destructive action slides the row out before its click. |
| `data-native-color="#16a34a"` | The action's color (any CSS color). |
| `disabled` | A disabled action. |

On iOS a row lower than 56 points shows an action's icon without its label, as UIKit does. Submit buttons submit their forms, so an action can post to a form action: Shelf's list has hidden forms that post to a link's `?/read` and `?/delete` actions.

Open swipe actions close when the list scrolls, when another row is touched, or when the row changes.

## Context menus

An element with `data-native-contextmenu` holds the items of its parent's context menu, which a long press opens. Its links and buttons are the items, labeled and styled like swipe actions (`aria-label`, `data-native-icon`, `data-native-role="destructive"`, `disabled`). Its other text is the menu's title. `<menu hidden data-native-contextmenu>` keeps the items out of the way in a browser:

```svelte
<li>
  <span>{todo.text}</span>
  <menu hidden data-native-contextmenu>
    <button data-native-icon="checkmark.circle" onclick={() => toggle(todo)}>Done</button>
    <button data-native-icon="arrow.up.to.line" onclick={() => toTop(todo)}>Move to top</button>
    <button data-native-icon="trash" data-native-role="destructive" onclick={() => remove(todo)}>Delete</button>
  </menu>
</li>
```

A long press also fires `contextmenu` on an element that listens for it, the event a long press or right click fires in a browser, with `clientX` and `clientY`. An element with an `oncontextmenu` listener and no items gets the event and a haptic tap, so the app can show a menu of its own.

### Sections, palettes and selected items

The items can be grouped. An `<hr>` (or `role="separator"`) starts a new section, and an element with `role="group"` is a section of its own, titled by its `aria-label`. A group with `data-native-palette` is a palette: a row of small items across the menu's top, such as a chat message's quick reactions. A palette item without `data-native-icon` shows its text, such as an emoji. An item with `aria-pressed="true"` or `aria-checked="true"` is selected: it shows as on (a checkmark, or a tinted palette item). `data-native-align="start"` or `"end"` on the menu element says which side of the row a popup menu lines up with (Android; iOS places its menu itself). By default the popup lines up with the side of the screen the row is on.

```svelte
<div class="bubble">
  {message.text}
  <span hidden data-native-contextmenu data-native-align="end">
    <span role="group" aria-label="Reactions" data-native-palette>
      {#each ['👍', '❤️', '😂'] as k}
        <button aria-label="React with {k}" aria-pressed={mine(message, k)} onclick={() => react(message, k)}>{k}</button>
      {/each}
    </span>
    <button data-native-icon="arrowshape.turn.up.left" onclick={() => reply(message)}>Reply</button>
    <button data-native-icon="doc.on.doc" onclick={() => copy(message)}>Copy</button>
    <hr />
    <button data-native-icon="trash" data-native-role="destructive" onclick={() => remove(message)}>Delete</button>
  </span>
</div>
```

On iOS 17 and later a palette is a `UIMenu` with `.displayAsPalette`, with its items' selected state; earlier versions show it as an inline section. The other sections are inline `UIMenu`s, a titled one with its title. On Android a menu with a palette opens a popup card by the row, under it or over it where there is room, with the palette as its top row; a menu without one is a `PopupMenu` with its sections as groups, and selected items checked.

### Submenus

An element with `role="menu"` and an `aria-label` in the menu is a submenu, titled by its label, with the symbol `data-native-icon` names. Its items open from it. It can sit in a section, next to a palette, and hold submenus of its own; the separators and groups inside it don't start sections.

```svelte
<menu hidden data-native-contextmenu>
  <button data-native-icon="pin" onclick={pin}>Pin</button>
  <div role="menu" aria-label="Move" data-native-icon="arrow.up.arrow.down">
    <button onclick={() => move(0)}>To top</button>
    <button onclick={() => move(at - 1)}>Up</button>
    <button onclick={() => move(at + 1)}>Down</button>
  </div>
  <hr />
  <button data-native-role="destructive" onclick={leave}>Leave</button>
</menu>
```

On iOS a submenu is a child `UIMenu` with its title and image, which opens in place of the menu. In Android's `PopupMenu` it is a submenu; in a popup card with a palette it is a row with a chevron that opens a card of its items in the same place. A submenu without items is left out.

`NativeMenu` (in `@ternkit/tern/ui`) writes this markup from a list of `MenuItem`s: a `row` becomes a palette, separators and headings start sections, an item with `items` is a submenu with its `nativeIcon`, a checked item is selected, and `nativeIcon` names an item's SF Symbol. `ContextMenu` and `ChatThread` use it, so their menus are the platform's own.

## Pull to refresh

`onrefresh` on an element gives pull to refresh to the nearest scroll view at or above it (an element with `overflow: auto` or `scroll`), or to the page if there is none. The handler may return a promise, or pass one to `event.waitUntil`; the spinner stops when it settles.

```svelte
<script>
  import { invalidateAll } from '@ternkit/tern';
</script>

<main class="list" onrefresh={() => invalidateAll()}>
  …
</main>
```

Browsers never fire `refresh`, so the same page simply has no pull to refresh on the web. The type of `onrefresh` (for `svelte-check` and the editor) comes with `@ternkit/tern/device`; add `import type {} from '@ternkit/tern/device';` if nothing else in the app imports it.

If two elements ask for pull to refresh on the same scroll view, the first one created wins. A scroll view nested in the page takes a pull that starts at its own top, not the page.

## Drags

`pointerdown`, `pointermove`, `pointerup` and `pointercancel` listeners on an element give it the platform's pan recognizer, which fires them as Pointer Events with `clientX`, `clientY`, `pointerId`, `pointerType: "touch"` and `timeStamp`.

`pan` from `@ternkit/tern/device` is a Svelte action that turns those events into a drag with a translation and a velocity. It works the same in a browser, where it sets `touch-action: none` on the element and captures the pointer.

```svelte
<script>
  import { haptics, pan } from '@ternkit/tern/device';

  let x = $state(0);
  let y = $state(0);
  let speed = $state(0);

  function dragged(e) {
    if (e.phase === 'start' || e.phase === 'move') {
      x = e.dx;
      y = e.dy;
      return;
    }
    // end or cancel: snap back, and remember how fast it was let go.
    speed = Math.round(Math.hypot(e.vx, e.vy));
    x = y = 0;
    haptics.impact('light');
  }
</script>

<div class="card" style="left: {x}px; top: {y}px" use:pan={dragged}>
  Drag me {speed ? `(${speed} px/s)` : ''}
</div>

<style>
  .card { position: relative; width: 160px; padding: 16px; border-radius: 12px; background: #3a4ce0; color: white; }
</style>
```

Each `PanEvent` has:

| Field | Meaning |
|---|---|
| `phase` | `start`, `move`, `end` or `cancel`. |
| `x`, `y` | The pointer's position in the viewport (`clientX`, `clientY`). |
| `dx`, `dy` | The translation since the start. |
| `vx`, `vy` | The velocity in CSS pixels per second, over the last 100 ms. At the end, how fast it was let go. |

`pan` follows one pointer and ignores buttons other than the primary one.

## Haptics

### navigator.vibrate

`navigator.vibrate(pattern)` vibrates in the app as it does in Android's browsers: a number, or a list of milliseconds on, off, on, and so on. Each value is capped at 10 seconds. `navigator.vibrate(0)` or `navigator.vibrate([])` stops it.

- **iOS** plays the pattern with Core Haptics, on an iPhone that has haptics. The Simulator plays nothing.
- **Android** uses `Vibrator`. The build adds the `VIBRATE` permission, which is granted at install.

### haptics

`haptics` from `@ternkit/tern/device` plays the platforms' haptic feedback, which the web has no standard for. In a browser its functions do nothing.

```svelte
<script>
  import { haptics } from '@ternkit/tern/device';
</script>

<button onclick={() => haptics.impact('light')}>Tap</button>
<button onclick={() => haptics.selection()}>Next</button>
<button onclick={() => haptics.notification('error')}>Fail</button>
```

| Call | iOS | Android |
|---|---|---|
| `haptics.impact('light' \| 'medium' \| 'heavy')`, default `medium` | `UIImpactFeedbackGenerator` | `KEYBOARD_TAP`, `VIRTUAL_KEY`, `LONG_PRESS` |
| `haptics.selection()` | `UISelectionFeedbackGenerator` | `CLOCK_TICK` |
| `haptics.notification('success' \| 'warning' \| 'error')`, default `success` | `UINotificationFeedbackGenerator` | `CONFIRM`, `LONG_PRESS`, `REJECT` |

Android plays them through `View.performHapticFeedback`, so they follow the user's touch feedback setting. Swipe actions and context menus play the platforms' own feedback without any call from the app.

### Knowing where you run

`native` from `@ternkit/tern/device` is `true` in the app and `false` in a browser:

```svelte
<script>
  import { native } from '@ternkit/tern/device';
</script>

{#if !native}<p>Long-press a row for more actions in the app.</p>{/if}
```

Prefer markup that works in both places (as the gestures above do) over branching on `native`.

## On each platform

| Gesture | iOS | Android | Browser |
|---|---|---|---|
| Swipe actions | A `UIPanGestureRecognizer` on the row, with buttons behind it in the look of `UIContextualAction` (which exists only for table cells); an impact when a full swipe arms | The row's own touch handling with the system's touch slop; the `GESTURE_THRESHOLD_ACTIVATE` haptic when a full swipe arms (Android 14 and later, `CLOCK_TICK` before) | The element, as markup |
| Context menu | `UIContextMenuInteraction` with a `UIMenu` (SF Symbols, destructive and disabled items, sections, a palette, selected items, submenus); the row lifts out of the dimmed screen | With a palette: a popup card by the row, on its side, with the palette on top and Material icons; otherwise a `PopupMenu` with its sections as groups and its submenus. After `LONG_PRESS` feedback; destructive items in red | `contextmenu` on right click or long press; the items as markup |
| Pull to refresh | `UIRefreshControl` | A Material-style circular indicator drawn by the host (no AndroidX) | Never fired |
| Drag | `UIPanGestureRecognizer`, as Pointer Events | Touch events, as Pointer Events | Pointer Events |

How the hosts read these from the markup is in [`mobile/gestures.go`](../../mobile/gestures.go). Screenshots: `examples/native-todo/screenshots/gestures-ios-*.png` (`swipe`, `swipe-leading`, `contextmenu`, `refresh`, `drag`) and `gestures-android-*.png`.

## Limits

- Swipe actions and context menus attach to the parent of the marked element; there is no way to attach them to an element further up.
- Android's `PopupMenu` (a menu without a palette) shows neither icons nor the menu's title (Android shows titles only in dialog context menus).
- An iOS palette has room for about six items; more scroll sideways. A script can't open a `UIMenu`: the host test step `item:Label` checks the items the last `press:` found, a submenu's and its items too.
- There are no pinch, rotation or multi-finger gestures; `pan` follows one pointer.
- CSS transitions and animations other than a rotating spinner aren't supported (see [Styling and layout](styling.md)), so a drag that snaps back jumps rather than animates.
