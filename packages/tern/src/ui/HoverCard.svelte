<script lang="ts">
	import { setContext, type Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import { native } from '../device/index.js';
	import { float, type Align, type Side } from './floating.js';
	import { cardRoom, hoverCardKey, opensOnTap } from './person.js';
	import Popover from './Popover.svelte';
	import Sheet from './Sheet.svelte';

	export type HoverCardTrigger = {
		'aria-describedby'?: string;
		'aria-haspopup'?: 'dialog';
		'aria-expanded'?: boolean;
		onpointerenter: (e: PointerEvent) => void;
		onpointerleave: (e: PointerEvent) => void;
		onpointerdown: (e: PointerEvent) => void;
		onclick: (e: MouseEvent) => void;
		onfocus: (e: FocusEvent) => void;
		onblur: (e: FocusEvent) => void;
		onkeydown: (e: KeyboardEvent) => void;
	};

	type Props = {
		/** The link or button it previews. Spread the props onto it, last, so its own handlers don't replace them. */
		trigger: Snippet<[HoverCardTrigger]>;
		/**
		 * The preview. Without interactive it is linked as the trigger's description, so keep it short or make sure
		 * what it shows is reachable elsewhere.
		 */
		children: Snippet;
		/**
		 * The card holds links or buttons, such as a PersonCard: it stays open while the pointer moves from the
		 * trigger to it, the keyboard reaches it with Tab from the trigger, and Escape closes it and puts focus back
		 * on the trigger. The trigger is then marked as opening a dialog rather than described by the card.
		 */
		interactive?: boolean;
		/** Whether it's open; bind it. */
		open?: boolean;
		/** Names the card when it is a dialog (interactive, or opened by a tap), and titles the sheet. */
		label?: string;
		/** On a touch screen a tap opens it as a popover; as a bottom sheet instead on narrow screens ('auto'), always (true) or never (false). */
		sheet?: boolean | 'auto';
		side?: Side;
		align?: Align;
		/** Milliseconds before it opens. */
		openDelay?: number;
		/** Milliseconds before it closes once the pointer leaves. */
		closeDelay?: number;
		class?: string;
	};
	let {
		trigger,
		children,
		interactive = false,
		open = $bindable(false),
		label,
		sheet = 'auto',
		side = 'bottom',
		align = 'center',
		openDelay = 500,
		closeDelay = 200,
		class: klass = ''
	}: Props = $props();

	// What it shows drops its own frame, such as a PersonCard's.
	setContext(hoverCardKey, true);

	const uid = $props.id();
	const id = `tern-hovercard-${uid}`;
	const title = $derived(label ?? tb('tern.ui.hovercard.label'));
	// hover: next to the trigger, opened by the pointer or focus. tap: a
	// popover or sheet, opened by a tap on a touch screen or natively.
	let mode = $state<'hover' | 'tap'>('hover');
	let card = $state<HTMLDivElement>();
	let anchorEl = $state<Element | null>(null);
	let timer: ReturnType<typeof setTimeout> | undefined;
	// The last press on the trigger: its pointer type, and when.
	let press = { type: '', at: -Infinity };
	// Focus that comes back to the trigger as the card closes doesn't open it again.
	let quiet = false;
	let quietUntil = -Infinity;
	// The tap popover's side, which fit() may flip.
	let tapSide = $state<Side>('bottom');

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

	const now = () => (typeof performance !== 'undefined' ? performance.now() : Date.now());
	const touchedRecently = () => press.type === 'touch' && now() - press.at < 1000;
	const at = (e: Event) => {
		if (e.currentTarget instanceof Element) anchorEl = e.currentTarget;
		else anchorEl ??= document.querySelector(`[aria-describedby~="${id}"]`);
	};

	function later(fn: () => void, ms: number) {
		clearTimeout(timer);
		timer = setTimeout(fn, ms);
	}
	function setOpen(v: boolean) {
		// A popover or sheet gives focus back to the trigger as it closes.
		if (open && !v && mode === 'tap') quietUntil = now() + 400;
		open = v;
	}
	const show = (immediately = false) => {
		if (open && mode === 'tap') return;
		mode = 'hover';
		if (immediately) {
			clearTimeout(timer);
			open = true;
		} else later(() => (open = true), openDelay);
	};
	const hide = (immediately = false) => {
		if (mode === 'tap') return;
		if (immediately) {
			clearTimeout(timer);
			setOpen(false);
		} else later(() => setOpen(false), closeDelay);
	};
	const within = (n: EventTarget | null) => n instanceof Node && (!!card?.contains(n) || !!anchorEl?.contains(n));

	function closeAndReturn() {
		hide(true);
		quiet = true;
		if (anchorEl instanceof HTMLElement) anchorEl.focus();
		quiet = false;
	}

	/**
	 * Above or below the trigger, whichever the card fits on, with a height
	 * that leaves the trigger uncovered: a tall card scrolls instead. chrome
	 * is the padding and border around body.
	 */
	function fit(body: HTMLElement | null | undefined, chrome: number): Side {
		if (!body || !anchorEl || (side !== 'top' && side !== 'bottom') || typeof innerHeight !== 'number') return side;
		const r = anchorEl.getBoundingClientRect();
		if (!r || !Number.isFinite(r.top) || !innerHeight) return side;
		body.style.maxHeight = '';
		const room = cardRoom(r, innerHeight, side, body.scrollHeight, chrome);
		body.style.maxHeight = `${room.maxHeight}px`;
		return room.side;
	}

	$effect(() => {
		if (!open || mode !== 'hover' || !card || !anchorEl) return;
		card.showPopover?.();
		const s = fit(card.querySelector<HTMLElement>('.tern-hovercard-body'), 2);
		return float(card, anchorEl, { side: s, align, offset: 8 });
	});
	$effect(() => {
		if (!open || mode !== 'tap' || asSheet) return;
		tapSide = fit(document.getElementById(`${id}-body`), 34);
	});
</script>

{@render trigger({
	'aria-describedby': interactive ? undefined : id,
	'aria-haspopup': interactive ? 'dialog' : undefined,
	'aria-expanded': interactive ? open : undefined,
	onpointerenter: (e) => {
		if (e.pointerType === 'touch') return;
		at(e);
		show();
	},
	onpointerleave: (e) => {
		if (e.pointerType === 'touch') return;
		hide();
	},
	onpointerdown: (e) => {
		press = { type: e.pointerType, at: now() };
	},
	onclick: (e) => {
		const type = now() - press.at < 1000 ? press.type : (e as PointerEvent).pointerType;
		const hoverNone = typeof matchMedia === 'function' && matchMedia('(hover: none)').matches;
		if (!opensOnTap(type, hoverNone, native)) {
			// A click on an interactive card's button (not a link, which goes where it goes) opens it at once.
			const t = e.currentTarget as Element | null;
			if (interactive && t && !t.closest?.('a[href]')) {
				at(e);
				show(true);
			}
			return;
		}
		// The tap opens the card instead of following the trigger's link.
		e.preventDefault();
		at(e);
		clearTimeout(timer);
		if (open && mode === 'tap') setOpen(false);
		else {
			mode = 'tap';
			tapSide = side;
			open = true;
		}
	},
	onfocus: (e) => {
		if (quiet || now() < quietUntil || touchedRecently() || (open && mode === 'tap')) return;
		at(e);
		show(true);
	},
	onblur: (e) => {
		if (interactive && within(e.relatedTarget)) return;
		hide(true);
	},
	onkeydown: (e) => {
		if (e.key === 'Escape' && open && mode === 'hover') hide(true);
	}
})}
<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
	bind:this={card}
	{id}
	class="tern-hovercard {klass}"
	class:open={open && mode === 'hover'}
	class:interactive
	popover="manual"
	role={interactive ? 'dialog' : 'none'}
	aria-label={interactive ? title : undefined}
	onpointerenter={() => mode === 'hover' && clearTimeout(timer)}
	onpointerleave={(e) => e.pointerType !== 'touch' && hide()}
	onfocusout={(e) => {
		if (!within(e.relatedTarget)) hide(true);
	}}
	onkeydown={(e) => {
		if (e.key === 'Escape') {
			e.stopPropagation();
			closeAndReturn();
		}
	}}
>
	{#if open && mode === 'hover'}<div class="tern-hovercard-body">{@render children()}</div>{/if}
</div>
{#if mode === 'tap' && asSheet}
	<Sheet bind:open={() => open, setOpen} title={title} side="bottom" draggable dismissable="always" class="tern-hovercard-sheet {klass}">
		{@render children()}
	</Sheet>
{:else if mode === 'tap' && anchorEl}
	<Popover bind:open={() => open, setOpen} anchor={anchorEl} label={title} side={tapSide} {align} class="tern-hovercard-popover {klass}">
		<div class="tern-hovercard-body" id="{id}-body">{@render children()}</div>
	</Popover>
{/if}

<style>
	.tern-hovercard {
		width: max-content;
		max-width: min(20rem, calc(100vw - 1rem));
		padding: 0;
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		box-shadow: var(--tern-shadow-lg);
		font-size: 0.875rem;
	}
	.tern-hovercard-body {
		box-sizing: border-box;
		padding: 1rem;
		overflow-y: auto;
		overscroll-behavior: contain;
	}
	:global(.tern-hovercard-popover) .tern-hovercard-body {
		padding: 0;
	}
	.tern-hovercard.interactive {
		max-width: min(22rem, calc(100vw - 1rem));
	}
	/* A bridge over the gap to the trigger: the pointer on its way to the card stays over it. */
	.tern-hovercard.interactive::before {
		content: '';
		position: absolute;
		inset: -9px;
		z-index: -1;
	}
	.tern-hovercard:not(.open) {
		display: none;
	}
	.open {
		animation: tern-hover-in var(--tern-duration) ease-out;
	}
	@keyframes tern-hover-in {
		from {
			opacity: 0;
			transform: translateY(2px);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.open {
			animation: none;
		}
	}
</style>
