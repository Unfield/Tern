<script lang="ts" module>
	// Recents and the skin tone of the pickers whose app doesn't bind them,
	// shared by every picker on the page and kept in localStorage.
	const own = $state<{ recent: string[]; tone: 0 | 1 | 2 | 3 | 4 | 5; read: boolean }>({ recent: [], tone: 0, read: false });
</script>

<script lang="ts">
	import { tick, untrack, type Snippet } from 'svelte';
	import { i18n, tb } from '../runtime/i18n.svelte.js';
	import { native } from '../device/index.js';
	import Popover, { type PopoverTrigger } from './Popover.svelte';
	import Sheet from './Sheet.svelte';
	import type { Align, Side } from './floating.js';
	import {
		baseEmoji,
		emojiCategories,
		emojiLocale,
		emojiVersionByWidth,
		loadEmojiData,
		missingGlyph,
		pushRecent,
		readRecent,
		readTone,
		searchEmoji,
		setSupportedEmojiVersion,
		supportedEmojiVersion,
		withSkinTone,
		writeRecent,
		writeTone,
		type Emoji,
		type EmojiCategory,
		type EmojiData,
		type EmojiPick,
		type SkinTone
	} from './emoji.js';

	type Props = {
		/** Called with the emoji picked, in the chosen skin tone, and its entry. */
		onpick?: (emoji: string, pick: EmojiPick) => void;
		/** Recently used emoji, newest first; bind it to store them yourself. Unset, they are kept in localStorage. */
		recent?: string[];
		/** Called with the new recents after each pick. */
		onrecent?: (recent: string[]) => void;
		/** How many recents to keep. */
		recentLimit?: number;
		/** Shows the skin tone choice. */
		skinTones?: boolean;
		/** The skin tone, 0 (default) to 5; bind it to store it yourself. Unset, it is kept in localStorage. */
		skinTone?: SkinTone;
		/** Called when the user picks another skin tone. */
		onskintone?: (tone: SkinTone) => void;
		/** Keep recents and the skin tone in localStorage when the app doesn't bind them; false keeps them for the page only. */
		storage?: boolean;
		/** The language of names and search: German for de locales, else English. The page's locale by default. English words always match. */
		locale?: string;
		/** Emoji per row. */
		columns?: number;
		/** Names the picker for screen readers. */
		label?: string;
		/** Whether the popover or sheet is open; bind it. */
		open?: boolean;
		/** The button that opens it as a popover (a sheet on phones). Spread the props onto it. */
		trigger?: Snippet<[PopoverTrigger]>;
		/** What it opens next to, instead of a trigger, with open bound: an element, or a point such as where a context menu was. */
		anchor?: Element | { x: number; y: number };
		side?: Side;
		align?: Align;
		/** A bottom sheet instead of a popover: 'auto' on narrow screens. */
		sheet?: boolean | 'auto';
		/** Close the popover or sheet after a pick. */
		closeOnPick?: boolean;
		onclose?: () => void;
		class?: string;
	};
	let {
		onpick,
		recent = $bindable(),
		onrecent,
		recentLimit = 24,
		skinTones = false,
		skinTone = $bindable(),
		onskintone,
		storage = true,
		locale,
		columns = 8,
		label,
		open = $bindable(false),
		trigger,
		anchor,
		side = 'bottom',
		align = 'start',
		sheet = 'auto',
		closeOnPick = true,
		onclose,
		class: klass = ''
	}: Props = $props();

	const uid = $props.id();
	const id = `tern-emoji-${uid}`;
	const floating = $derived(!!trigger || anchor !== undefined);

	// Phones get a bottom sheet.
	let narrow = $state(false);
	$effect(() => {
		if (sheet !== 'auto' || typeof matchMedia !== 'function') return;
		const mq = matchMedia('(max-width: 40rem)');
		narrow = mq.matches;
		const on = () => (narrow = mq.matches);
		mq.addEventListener?.('change', on);
		return () => mq.removeEventListener?.('change', on);
	});
	const asSheet = $derived(sheet === true || (sheet === 'auto' && narrow));
	// Touch and narrow screens leave out the footer's preview of the emoji under the pointer or focus.
	let compact = $state(native);
	$effect(() => {
		if (native || typeof matchMedia !== 'function') return;
		const mq = matchMedia('(hover: none), (max-width: 40rem)');
		compact = mq.matches;
		const on = () => (compact = mq.matches);
		mq.addEventListener?.('change', on);
		return () => mq.removeEventListener?.('change', on);
	});

	// The data, loaded when the picker opens or an embedded one comes into view.
	let data = $state.raw<EmojiData | null>(null);
	let failed = $state(false);
	let wanted = $state(false);
	let max = $state(Infinity);
	const lang = $derived(emojiLocale(locale ?? (i18n.locale || (typeof document !== 'undefined' ? document.documentElement.lang : ''))));
	$effect(() => {
		if (!wanted) return;
		const l = lang;
		if (data?.locale === l) return;
		failed = false;
		loadEmojiData(l).then(
			(d) => {
				if (untrack(() => lang) !== l) return;
				max = supportedEmojiVersion(d.probes);
				// Tern Native has no canvas: its layout measures the probes instead, once.
				if (max === Infinity && native) probing = d.probes;
				// The first time: start at the recents, if there are any.
				if (!data && !open) tab = untrack(() => (recents.length ? 'recent' : 'smileys'));
				data = d;
			},
			() => (failed = true)
		);
	});

	// The probes of each Emoji version, laid out unseen to measure their widths.
	let probing = $state.raw<Record<string, string> | null>(null);
	const probeTexts = $derived(probing ? ['😀', missingGlyph, ...Object.values(probing)] : []);
	let probeBox = $state<HTMLDivElement>();
	$effect(() => {
		const p = probing;
		const box = probeBox;
		if (!p || !box) return;
		let tries = 0;
		let timer: ReturnType<typeof setTimeout> | undefined;
		const measure = () => {
			const widths = new Map<string, number>();
			try {
				Array.from(box.children).forEach((el, i) => widths.set(probeTexts[i]!, el.getBoundingClientRect().width));
			} catch {
				// Not in the layout yet.
			}
			// Not laid out yet, such as in a sheet that is still opening: again in a moment.
			if (!widths.get('😀') && ++tries < 10) {
				timer = setTimeout(measure, 100);
				return;
			}
			const v = emojiVersionByWidth(p, (t) => widths.get(t) ?? 0);
			if (v !== Infinity) setSupportedEmojiVersion(v);
			max = v;
			probing = null;
		};
		// After the effects that put the picker on screen.
		timer = setTimeout(measure);
		return () => clearTimeout(timer);
	});

	let root = $state<HTMLDivElement>();
	$effect(() => {
		if (floating) {
			if (open) wanted = true;
			return;
		}
		if (!root || wanted) return;
		if (typeof IntersectionObserver !== 'function') {
			wanted = true;
			return;
		}
		const io = new IntersectionObserver((es) => {
			if (es.some((e) => e.isIntersecting)) wanted = true;
		}, { rootMargin: '200px' });
		io.observe(root);
		return () => io.disconnect();
	});

	// Recents and skin tone: the app's when it binds them, else the page's,
	// from localStorage (storage={false}: this picker's own, for the page).
	let mine = $state<{ recent: string[]; tone: SkinTone }>({ recent: [], tone: 0 });
	const local = $derived(storage ? own : mine);
	$effect(() => {
		if (!storage || own.read) return;
		own.read = true;
		own.recent = readRecent();
		own.tone = readTone();
	});
	const recents = $derived(recent ?? local.recent);
	const tone = $derived<SkinTone>(skinTones ? (skinTone ?? local.tone) : 0);

	function setTone(t: SkinTone) {
		if (skinTone !== undefined) skinTone = t;
		else {
			local.tone = t;
			if (storage) writeTone(t);
		}
		onskintone?.(t);
	}

	// What's shown: a category, or the search results.
	let query = $state('');
	let tab = $state<'recent' | EmojiCategory>('smileys');
	const tabs = $derived<('recent' | EmojiCategory)[]>(recents.length ? ['recent', ...emojiCategories] : [...emojiCategories]);
	const shown = (e: Emoji) => e.version <= max;
	const byCategory = $derived.by(() => {
		const m = new Map<EmojiCategory, Emoji[]>(emojiCategories.map((c) => [c, []]));
		for (const e of data?.emoji ?? []) if (shown(e)) m.get(e.category)!.push(e);
		return m;
	});
	type Cell = { emoji: string; name: string; entry?: Emoji };
	const cell = (e: Emoji): Cell => ({ emoji: withSkinTone(e, tone, max), name: e.name, entry: e });
	const cells = $derived.by<Cell[]>(() => {
		if (!data) return [];
		if (query.trim()) return searchEmoji(data, query).filter(shown).map(cell);
		if (tab === 'recent')
			return recents.map((r) => {
				const e = data!.byChar.get(r);
				return e ? cell(e) : { emoji: r, name: r };
			});
		return (byCategory.get(tab) ?? []).map(cell);
	});
	const rows = $derived.by(() => {
		const out: Cell[][] = [];
		for (let i = 0; i < cells.length; i += columns) out.push(cells.slice(i, i + columns));
		return out;
	});

	// Roving focus in the grid, the tabs and the skin tones.
	let active = $state(0);
	let hover = $state<number | null>(null);
	$effect.pre(() => {
		void query;
		void tab;
		active = 0;
		hover = null;
	});
	let grid = $state<HTMLDivElement>();
	let search = $state<HTMLInputElement>();
	let tablist = $state<HTMLDivElement>();
	const preview = $derived(cells[hover ?? active]);

	async function focusCell(i: number) {
		if (!cells.length) return;
		active = Math.max(0, Math.min(i, cells.length - 1));
		await tick();
		const el = grid?.querySelector<HTMLElement>(`[data-i="${active}"]`);
		el?.focus();
		el?.scrollIntoView?.({ block: 'nearest' });
	}

	function gridKey(e: KeyboardEvent) {
		const n = cells.length;
		const col = active % columns;
		let to: number | null = null;
		switch (e.key) {
			case 'ArrowRight':
				to = Math.min(active + 1, n - 1);
				break;
			case 'ArrowLeft':
				to = Math.max(active - 1, 0);
				break;
			case 'ArrowDown':
				if (active + columns < n) to = active + columns;
				else if (Math.floor(active / columns) < Math.floor((n - 1) / columns)) to = n - 1;
				else to = active;
				break;
			case 'ArrowUp':
				if (active - columns >= 0) to = active - columns;
				else {
					e.preventDefault();
					(query ? search : tablist?.querySelector<HTMLElement>('[aria-selected="true"]'))?.focus();
					return;
				}
				break;
			case 'Home':
				to = e.ctrlKey ? 0 : active - col;
				break;
			case 'End':
				to = e.ctrlKey ? n - 1 : Math.min(active - col + columns - 1, n - 1);
				break;
			case 'PageDown':
				to = Math.min(active + columns * 4, n - 1);
				break;
			case 'PageUp':
				to = Math.max(active - columns * 4, 0);
				break;
			default:
				// Typing searches.
				if (e.key.length === 1 && e.key !== ' ' && !e.ctrlKey && !e.metaKey && !e.altKey) {
					e.preventDefault();
					query += e.key;
					search?.focus();
				}
				return;
		}
		e.preventDefault();
		focusCell(to);
	}

	async function selectTab(t: 'recent' | EmojiCategory, focus = true) {
		tab = t;
		if (!focus) return;
		await tick();
		document.getElementById(`${id}-tab-${t}`)?.focus();
	}

	function tabKey(e: KeyboardEvent) {
		const i = tabs.indexOf(tab);
		const go = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: tabs.length - 1 }[e.key];
		if (go !== undefined) {
			e.preventDefault();
			selectTab(tabs[(go + tabs.length) % tabs.length]!);
		} else if (e.key === 'ArrowDown') {
			e.preventDefault();
			focusCell(active);
		}
	}

	function searchKey(e: KeyboardEvent) {
		if (e.key === 'ArrowDown' && cells.length) {
			e.preventDefault();
			focusCell(0);
		} else if (e.key === 'Enter' && query.trim() && cells.length) {
			e.preventDefault();
			pick(cells[0]!);
		} else if (e.key === 'Escape' && query) {
			e.preventDefault();
			e.stopPropagation();
			query = '';
		}
	}

	const tones: SkinTone[] = [0, 1, 2, 3, 4, 5];
	const hands = ['✋', '✋🏻', '✋🏼', '✋🏽', '✋🏾', '✋🏿'];
	function toneKey(e: KeyboardEvent) {
		const go = { ArrowRight: tone + 1, ArrowDown: tone + 1, ArrowLeft: tone - 1, ArrowUp: tone - 1, Home: 0, End: 5 }[e.key];
		if (go === undefined) return;
		e.preventDefault();
		const t = ((go + 6) % 6) as SkinTone;
		setTone(t);
		tick().then(() => document.getElementById(`${id}-tone-${t}`)?.focus());
	}

	function pick(c: Cell) {
		const base = data ? baseEmoji(c.emoji, data) : c.emoji;
		const next = pushRecent(recents, base, recentLimit);
		if (recent !== undefined) recent = next;
		else {
			local.recent = next;
			if (storage) writeRecent(next);
		}
		onrecent?.(next);
		onpick?.(c.emoji, { emoji: c.emoji, name: c.name, tone, entry: c.entry });
		if (floating && closeOnPick) close();
	}

	function close() {
		// Back to what opened it, as Escape does. Read before closing: an
		// app may drop the anchor with open.
		const inside = !asSheet && root?.contains(document.activeElement);
		const back = anchor instanceof HTMLElement ? anchor : trigger ? document.getElementById(`${id}-trigger`) : null;
		open = false;
		onclose?.();
		if (inside) back?.focus();
	}

	// Each opening starts at the recents, or the smileys, with no search.
	$effect.pre(() => {
		if (!open) return;
		untrack(() => {
			query = '';
			tab = recents.length ? 'recent' : 'smileys';
		});
	});
	$effect.pre(() => {
		if (!tabs.includes(tab)) tab = 'smileys';
	});

	const names: Record<'recent' | EmojiCategory, string> = {
		recent: 'tern.ui.emoji.recent',
		smileys: 'tern.ui.emoji.smileys',
		people: 'tern.ui.emoji.people',
		animals: 'tern.ui.emoji.animals',
		food: 'tern.ui.emoji.food',
		travel: 'tern.ui.emoji.travel',
		activities: 'tern.ui.emoji.activities',
		objects: 'tern.ui.emoji.objects',
		symbols: 'tern.ui.emoji.symbols',
		flags: 'tern.ui.emoji.flags'
	};
	const icons: Record<'recent' | EmojiCategory, string> = {
		recent: 'M8 4.5V8l2.5 1.5M14 8A6 6 0 1 1 2 8a6 6 0 0 1 12 0Z',
		smileys: 'M5.5 9.5c1.2 1.4 3.8 1.4 5 0M6 6.2h0M10 6.2h0M14 8A6 6 0 1 1 2 8a6 6 0 0 1 12 0Z',
		people: 'M8 7.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5ZM3 14c.6-2.6 2.6-4 5-4s4.4 1.4 5 4',
		animals: 'M4 6.5a1.3 1.3 0 1 0 0-2.6 1.3 1.3 0 0 0 0 2.6ZM12 6.5a1.3 1.3 0 1 0 0-2.6 1.3 1.3 0 0 0 0 2.6ZM6.3 4.2a1.3 1.3 0 1 0 0-2.6 1.3 1.3 0 0 0 0 2.6ZM9.7 4.2a1.3 1.3 0 1 0 0-2.6 1.3 1.3 0 0 0 0 2.6ZM8 7.5c-2.2 0-4 2.6-4 4.5 0 1.3 1 2 2 2 .8 0 1.3-.5 2-.5s1.2.5 2 .5c1 0 2-.7 2-2 0-1.9-1.8-4.5-4-4.5Z',
		food: 'M3 7h10a5 5 0 0 1-10 0ZM2 7h12M6 4.5c0-1 1-1 1-2M9 4.5c0-1 1-1 1-2',
		travel: 'M3 11V7.5L4.5 4h7L13 7.5V11M3 11h10M3 11v1.5M13 11v1.5M3 7.5h10M5 9.3h0M11 9.3h0',
		activities: 'M14 8A6 6 0 1 1 2 8a6 6 0 0 1 12 0ZM2.5 6c2.5 1 4 3.5 3.5 7.5M13.5 10c-2.5-1-4-3.5-3.5-7.5',
		objects: 'M6 12.5h4M6.5 14.5h3M8 1.5a4.5 4.5 0 0 0-2.5 8.2c.3.3.5.7.5 1.1v1.7h4v-1.7c0-.4.2-.8.5-1.1A4.5 4.5 0 0 0 8 1.5Z',
		symbols: 'M8 13.5S2 10 2 6a3 3 0 0 1 6-1 3 3 0 0 1 6 1c0 4-6 7.5-6 7.5Z',
		flags: 'M3.5 14.5V2M3.5 2.5h8l-1.5 3 1.5 3h-8'
	};
	const status = $derived(data && query.trim() ? tb('tern.ui.emoji.count', { n: cells.length }) : '');
	const title = $derived(label ?? tb('tern.ui.emoji.label'));
	const initialFocus = () => (typeof matchMedia === 'function' && matchMedia('(pointer: fine)').matches ? search : undefined);
</script>

{#snippet panel()}
	<div bind:this={root} class={['tern-emoji', floating ? '' : klass, { embedded: !floating }]} role={floating ? undefined : 'group'} aria-label={floating ? undefined : title} style:--tern-emoji-columns={columns}>
		<div class="search">
			<svg aria-hidden="true" viewBox="0 0 16 16" width="14" height="14"><path d="M7 12A5 5 0 1 0 7 2a5 5 0 0 0 0 10Zm3.6-1.4L14 14" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" /></svg>
			<input bind:this={search} bind:value={query} type="search" id="{id}-search" aria-label={tb('tern.ui.emoji.search')} placeholder={tb('tern.ui.emoji.search')} aria-controls="{id}-panel" autocomplete="off" spellcheck="false" onkeydown={searchKey} />
		</div>
		{#if !query.trim()}
			<div bind:this={tablist} class="tabs" role="tablist" aria-label={tb('tern.ui.emoji.categories')} tabindex="-1" onkeydown={tabKey}>
				{#each tabs as t (t)}
					<button
						type="button"
						role="tab"
						id="{id}-tab-{t}"
						aria-selected={t === tab}
						aria-controls="{id}-panel"
						aria-label={tb(names[t])}
						title={tb(names[t])}
						tabindex={t === tab ? 0 : -1}
						onclick={() => selectTab(t, false)}
					>
						<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16"><path d={icons[t]} fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round" /></svg>
					</button>
				{/each}
			</div>
		{/if}
		<div class="body" id="{id}-panel" role={query.trim() ? 'region' : 'tabpanel'} aria-labelledby={query.trim() ? undefined : `${id}-tab-${tab}`} aria-label={query.trim() ? tb('tern.ui.emoji.results') : undefined}>
			{#if failed}
				<p class="note">{tb('tern.ui.emoji.failed')}</p>
			{:else if !data}
				<p class="note" aria-busy="true">{tb('tern.ui.emoji.loading')}</p>
			{:else if !cells.length}
				<p class="note">{tb('tern.ui.emoji.empty')}</p>
			{:else}
				{#if !query.trim()}<p class="heading" aria-hidden="true">{tb(names[tab])}</p>{/if}
				<!-- svelte-ignore a11y_interactive_supports_focus (the cells' buttons take focus, one at a time) -->
				<div bind:this={grid} class="grid" role="grid" aria-label={query.trim() ? tb('tern.ui.emoji.results') : tb(names[tab])} onkeydown={gridKey} onpointerleave={() => (hover = null)}>
					{#each rows as row, r (r)}
						<div class="row" role="row">
							{#each row as c, j (j)}
								{const i = $derived(r * columns + j)}
								<div role="gridcell">
									<button
										type="button"
										data-i={i}
										tabindex={i === active ? 0 : -1}
										aria-label={c.name}
										onclick={() => {
											active = i;
											pick(c);
										}}
										onfocus={() => (active = i)}
										onpointerenter={() => (hover = i)}>{c.emoji}</button
									>
								</div>
							{/each}
						</div>
					{/each}
				</div>
			{/if}
		</div>
		{#if skinTones || (preview && !compact)}
			<div class="footer">
				<span class="preview" aria-hidden="true">
					{#if preview && data && !compact}
						<span class="big">{preview.emoji}</span>
						<span class="name"><span>{preview.name}</span>{#if preview.entry?.shortcodes[0]}<span class="code">:{preview.entry.shortcodes[0]}:</span>{/if}</span>
					{/if}
				</span>
				{#if skinTones}
					<div class="tones" role="radiogroup" aria-label={tb('tern.ui.emoji.skinTone')} tabindex="-1" onkeydown={toneKey}>
						{#each tones as t (t)}
							<button type="button" role="radio" id="{id}-tone-{t}" aria-checked={t === tone} aria-label={tb(`tern.ui.emoji.tone${t}`)} title={tb(`tern.ui.emoji.tone${t}`)} tabindex={t === tone ? 0 : -1} onclick={() => setTone(t)}>{hands[t]}</button>
						{/each}
					</div>
				{/if}
			</div>
		{/if}
		<span class="tern-sr-only" role="status">{status}</span>
		{#if probing}
			<div bind:this={probeBox} class="probes" aria-hidden="true">
				{#each probeTexts as t, i (i)}<span>{t}</span>{/each}
			</div>
		{/if}
	</div>
{/snippet}

{#if !floating}
	{@render panel()}
{:else if asSheet}
	{@render trigger?.({
		id: `${id}-trigger`,
		'aria-haspopup': 'dialog',
		'aria-expanded': open,
		'aria-controls': `${id}-sheet`,
		onclick: () => (open = !open)
	})}
	<Sheet bind:open title={title} side="bottom" draggable dismissable="always" {initialFocus} class="tern-emoji-sheet {klass}" {onclose}>
		{#if open}{@render panel()}{/if}
	</Sheet>
{:else}
	<Popover bind:open {trigger} {anchor} label={title} {side} {align} triggerId="{id}-trigger" class="tern-emoji-popover {klass}" {onclose}>
		{@render panel()}
	</Popover>
{/if}

<style>
	.tern-emoji {
		position: relative;
		--cell: 2.25rem;
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		width: calc(var(--cell) * var(--tern-emoji-columns) + 1rem);
		max-width: 100%;
		box-sizing: border-box;
		padding: 0.5rem;
		color: var(--tern-fg);
		font-size: 0.875rem;
	}
	.tern-emoji.embedded {
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
	}
	:global(.tern-popover.tern-emoji-popover) {
		max-width: calc(100vw - 1rem);
		padding: 0;
	}
	:global(.tern-emoji-sheet) .tern-emoji {
		width: 100%;
		padding: 0;
	}
	:global(.tern-emoji-sheet) .tern-emoji .body {
		height: min(18rem, 45dvh);
	}
	.search {
		position: relative;
		display: flex;
		align-items: center;
	}
	.search svg {
		position: absolute;
		left: 0.625rem;
		color: var(--tern-muted);
		pointer-events: none;
	}
	.search input {
		flex: 1;
		min-width: 0;
		height: var(--tern-control-height-sm, 2rem);
		box-sizing: border-box;
		margin: 0;
		padding: 0 0.625rem 0 2rem;
		font: inherit;
		font-size: 0.875rem;
		color: var(--tern-fg);
		background: var(--tern-bg);
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
	}
	.search input::placeholder {
		color: var(--tern-muted);
		opacity: 1;
	}
	.search input:focus {
		outline: none;
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.tabs {
		display: flex;
		justify-content: space-between;
		gap: 0.125rem;
		border-bottom: 1px solid var(--tern-border);
		padding-bottom: 0.25rem;
		outline: none;
	}
	.tabs button {
		flex: 1 1 0;
		display: grid;
		place-items: center;
		min-width: 0;
		height: 1.875rem;
		padding: 0;
		color: var(--tern-muted);
		background: transparent;
		border: 0;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.tabs button:hover {
		color: var(--tern-fg);
		background: var(--tern-surface-2);
	}
	.tabs button[aria-selected='true'] {
		color: var(--tern-accent);
		background: var(--tern-accent-soft);
	}
	.body {
		height: 13rem;
		overflow-y: auto;
		overscroll-behavior: contain;
		scrollbar-width: thin;
	}
	.heading {
		position: sticky;
		top: 0;
		z-index: 1;
		margin: 0;
		padding: 0.125rem 0.25rem 0.25rem;
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--tern-muted);
		background: var(--tern-surface);
	}
	.note {
		margin: 0;
		padding: 2rem 0.5rem;
		text-align: center;
		color: var(--tern-muted);
	}
	.grid {
		display: flex;
		flex-direction: column;
	}
	.row {
		display: grid;
		grid-template-columns: repeat(var(--tern-emoji-columns), minmax(0, 1fr));
	}
	.grid button {
		display: grid;
		place-items: center;
		width: 100%;
		height: var(--cell);
		padding: 0;
		font-family: 'Apple Color Emoji', 'Segoe UI Emoji', 'Noto Color Emoji', 'Twemoji Mozilla', var(--tern-font);
		font-size: 1.375rem;
		line-height: 1;
		background: transparent;
		border: 0;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.grid button:hover {
		background: var(--tern-surface-2);
	}
	.grid button:focus-visible,
	.tabs button:focus-visible,
	.tones button:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.footer {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		min-height: 2rem;
		padding-top: 0.375rem;
		border-top: 1px solid var(--tern-border);
	}
	.preview {
		flex: 1;
		min-width: 0;
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}
	.big {
		font-size: 1.5rem;
		line-height: 1;
	}
	.name {
		flex: 1;
		min-width: 0;
		font-size: 0.75rem;
		line-height: 1.3;
	}
	.name > span {
		display: block;
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}
	.code {
		color: var(--tern-muted);
	}
	.probes {
		position: absolute;
		top: 0;
		left: 0;
		display: flex;
		align-items: flex-start;
		font-family: 'Apple Color Emoji', 'Segoe UI Emoji', 'Noto Color Emoji', 'Twemoji Mozilla', var(--tern-font);
		font-size: 2rem;
		line-height: 1;
		white-space: nowrap;
		opacity: 0;
		pointer-events: none;
	}
	.probes span {
		flex: none;
	}
	.tones {
		flex: none;
		display: flex;
		outline: none;
	}
	.tones button {
		display: grid;
		place-items: center;
		width: 1.375rem;
		height: 1.375rem;
		padding: 0;
		font-size: 0.8125rem;
		line-height: 1;
		background: transparent;
		border: 1px solid transparent;
		border-radius: 50%;
		cursor: pointer;
	}
	.tones button:hover {
		background: var(--tern-surface-2);
	}
	.tones button[aria-checked='true'] {
		background: var(--tern-accent-soft);
		border-color: var(--tern-accent);
	}
</style>
