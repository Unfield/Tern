# Long lists

A list of a thousand rows needs no special component in Tern Native: write an ordinary `{#each}` inside an element that scrolls. Three things keep it fast: only rows near the visible area get native views, a long `{#each}` renders its first rows at once and the rest over the next frames, and a change lays out only what changed.

## Writing a long list

Put the rows in an element with `overflow: auto` or `overflow-y: auto`. In a flex column with `height: 100vh` it takes the space the rest of the screen leaves:

```svelte
<script>
	let rows = $state(Array.from({ length: 1000 }, (_, i) => ({ id: i + 1, title: `Row ${i + 1}`, done: false })));
	let note = $state('');
	const ticked = $derived(rows.filter((r) => r.done).length);
</script>

<div class="screen">
	<div class="bar">
		<input placeholder="Note" bind:value={note} />
		<span>{note.length} characters · {ticked} ticked</span>
	</div>
	<main class="rows">
		{#each rows as row (row.id)}
			<div class="row">
				<input type="checkbox" bind:checked={row.done} />
				<span class="title">{row.title}</span>
			</div>
		{/each}
	</main>
</div>

<style>
	.screen {
		display: flex;
		flex-direction: column;
		height: 100vh;
	}
	.bar {
		display: flex;
		gap: 12px;
		align-items: center;
		padding: 8px 16px;
	}
	.rows {
		flex: 1;
		overflow-y: auto;
		padding: 0 16px 32px;
	}
	.row {
		display: flex;
		gap: 12px;
		align-items: center;
		padding: 10px 0;
		border-bottom: 1px solid #e5e7eb;
	}
	.title {
		flex: 1;
	}
</style>
```

This is the "1000 Zeilen" screen of [examples/native-todo](../../examples/native-todo), shortened. No attribute, wrapper component or fixed row height is needed. A page that is taller than the screen scrolls the same way, without an `overflow` of its own.

On iOS a drag down on any scroll view, the page's or one of its own, closes the keyboard and the keyboard follows the finger, as in Messages; a chat's message list needs nothing extra. On Android, Back closes the keyboard.

## Only visible rows get views

Inside a scroll view (and the page), only the rows that are on screen, plus a margin of one screen height above and below, get native views. While the user scrolls, the host tells Go the scroll offset each time it has moved by a quarter of the screen (at least 40 points), and once more when scrolling comes to rest. Go then adds views for the rows that come into the margin and removes those that left it, and the host keeps removed views for reuse. A list of 1000 rows has about 210 views at rest and at most about 350 while scrolling.

When a scroll view appears (or the page, when a screen opens), its first frame gets views only for what is on screen; the margin follows on the next update, after that frame is committed. Opening a screen costs what it shows.

Go still holds every row in its element tree and lays all of them out: windowing saves the platform's views, not the layout. A row's height can change freely (text that wraps, a row that expands), since Go knows every row's size.

## Long arrays render progressively

An `{#each}` block over an array of more than 40 items renders its first 20 items in the update that creates it, and the rest after it, 40 at a time, one host timer apart, until it has them all. From then on the block is Svelte's own: an array that grows or changes later renders its new items at once. React Native's `FlatList` does the same with its first rows and its batches.

Keys, indices, bindings and `{:else}` work unchanged, since the block sees a prefix of the array. What to know:

- Code that counts the rendered rows right after the block appears (with `bind:this` or `querySelectorAll`) sees only the first 20.
- Only arrays are spread out. An `{#each}` over another iterable (a `Map`, a `Set`, a generator) renders everything at once.
- Blocks with `animate:`, and blocks inside a `<select>`, `<optgroup>` or `<datalist>`, render everything at once.
- The numbers are `FIRST` and `BATCH` in [packages/tern/src/native/each.ts](../../packages/tern/src/native/each.ts). The native build resolves Svelte's client runtime to that module, which wraps Svelte's `each`; nothing changes on the web.

## When work runs

A tap, a keystroke or a scroll runs the Svelte update, the layout and the view patches in one pass, inside the event, so the change shows in the next frame. Work queued for later, such as the rest of a long list, `setTimeout(fn, 0)`, a finished `fetch` or a timer, runs after the frame:

- **iOS:** the host runs queued work when the main run loop is about to sleep, after Core Animation has committed the frame. A timer set in an update never delays that update's frame.
- **Android:** queued work is a message on the main looper, where drawing a frame goes first anyway.

## Only what changed is laid out again

Layout keeps each element's box between updates. When an element's attributes, text or children change, Go lays out again only that element and its ancestors; a subtree that didn't change is reused, and the rows below a changed one are moved, not laid out again. When a row is deleted from a list of 500, the rows below it move with one patch, not one each. Typing in a field above a list of 1000 rows lays out a few hundredths of a millisecond of work, not the whole list.

What a change lays out besides the changed element:

- Rows with the same tag, attributes and position-dependent matches (`:last-child`, `:nth-child`, `.row + .row`) share one computed style. When rows come, go or change, only the siblings for which such a selector starts or stops matching are laid out again; an `<ol>`'s children all are, for their numbers.
- A change of the screen's size (rotation) lays out everything again.

## Tips

- **Key your rows** (`{#each rows as row (row.id)}`), as on the web: a keyed block moves rows when the array is reordered instead of rewriting them.
- **Mind `:nth-child` on long lists.** After an insert at the top, `.row:nth-child(odd)` matches other rows than before, so all of them are laid out again. `:first-child`, `:last-child` and `.row + .row` cost only the rows at the change.
- **Keep per-row work small.** Most of the time when a long list is created or changed is Svelte's own work for each row (creating its elements and its reactive state), which runs as compiled Go in a release build. A derived value that filters all rows (`rows.filter(...)`) runs over all of them on every change it depends on.
- **Deleting from a long `$state` array** costs a reactive update for each item after it, since `splice` moves them through Svelte's proxy. For lists where items are replaced rather than edited in place, `$state.raw` avoids the per-item proxies.
- **Give images a size**, so rows don't depend on an image's load (see [Images](images.md)).
- **Measure in a release build.** `tern native dev` runs the bundle in QuickJS, several times slower than the compiled bundle of a release build (see [Performance](performance.md)).

## Limits

- Every row stays in Go's element tree and layout, so memory grows with the number of rows even though views don't: the 1000-row screen of native-todo takes about 25 MB of Go heap.
- A `position: sticky` section header keeps its view while its section is in the window, though its own place scrolled away (see [Styling and layout](styling.md#positioning)).
