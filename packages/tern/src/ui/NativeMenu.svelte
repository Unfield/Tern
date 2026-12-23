<script lang="ts">
	import type { MenuItem } from './menu.js';

	// A menu's items as Tern Native's context menu markup (see
	// docs/native/gestures.md): the platform's own menu shows them on a
	// long press on the element this is in. Separators and headings part
	// the items into sections, a heading titles its section, a row (such
	// as quick reactions) is a palette, an item with items is a submenu
	// (role="menu", titled by its label, with its nativeIcon) in its
	// section, and a checked item is selected. Not drawn: it is hidden
	// markup in a browser, and natively the menu's data.
	type Props = {
		items: MenuItem[];
		/** The menu's title, shown over its items on iOS. */
		title?: string;
		/** The side of the element a popup menu lines up with (Android; iOS
		 * places its own); by default the side the element is on. */
		align?: 'start' | 'end';
	};
	let { items, title, align }: Props = $props();

	type Section = { head?: string; palette?: boolean; items: MenuItem[] };
	const sections = $derived.by(() => {
		const out: Section[] = [];
		let cur: Section = { items: [] };
		const close = () => {
			if (cur.items.length) out.push(cur);
			cur = { items: [] };
		};
		for (const it of items) {
			if (it.separator) close();
			else if (it.heading !== undefined) {
				close();
				cur.head = it.heading;
			} else if (it.row) {
				close();
				out.push({ palette: true, items: it.row.filter((x) => !x.separator && x.heading === undefined) });
			} else cur.items.push(it);
		}
		close();
		return out;
	});
</script>

<span hidden data-native-contextmenu data-native-align={align}>
	{#if title}{title}{/if}
	{#each sections as s, i (i)}
		<span role="group" aria-label={s.palette ? undefined : s.head} data-native-palette={s.palette ? '' : undefined}>
			{#each s.items as it, j (j)}
				{@render item(it)}
			{/each}
		</span>
	{/each}
</span>

{#snippet item(it: MenuItem)}
	{#if it.items}
		<!-- A submenu: its items open from it; a row in it is part of it. -->
		<span role="menu" aria-label={it.label} data-native-icon={it.nativeIcon}>
			{#each it.items.flatMap((x) => x.row ?? [x]).filter((x) => !x.separator && x.heading === undefined) as sub, k (k)}
				{@render item(sub)}
			{/each}
		</span>
	{:else if it.href && !it.disabled}
		<a href={it.href} tabindex="-1" aria-label={it.ariaLabel} data-native-icon={it.nativeIcon} data-native-role={it.danger ? 'destructive' : undefined} onclick={() => it.onselect?.()}>{it.label}</a>
	{:else}
		<button
			type="button"
			tabindex="-1"
			aria-label={it.ariaLabel}
			aria-pressed={it.type ? !!it.checked : undefined}
			disabled={it.disabled}
			data-native-icon={it.nativeIcon}
			data-native-role={it.danger ? 'destructive' : undefined}
			onclick={() => it.onselect?.()}>{it.label}</button
		>
	{/if}
{/snippet}
