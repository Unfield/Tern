<script lang="ts">
	import { fromAction } from 'svelte/attachments';
	import { onDestroy } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import { native } from '../device/index.js';
	import { hotkey as listen } from './hotkey.js';
	import { dismiss, expire, toasts, type Toast, type ToastId } from './toast.svelte.js';

	type Position = 'top-left' | 'top-center' | 'top-right' | 'bottom-left' | 'bottom-center' | 'bottom-right';
	type Props = {
		/** Where the toasts show. */
		position?: Position;
		/** Always show the toasts as a list, rather than a stack that opens on hover, focus or a tap. */
		expand?: boolean;
		/** Tinted backgrounds by tone, rather than a neutral surface with a coloured icon. */
		richColors?: boolean;
		/** Show a close button on each toast. */
		closeButton?: boolean;
		/** How many toasts show at once; the rest wait their turn. */
		visibleToasts?: number;
		/** How long toasts without a duration of their own stay, in milliseconds. */
		duration?: number;
		/** The space between toasts in the opened list, in pixels. */
		gap?: number;
		/** The distance from the screen's edges: a number of pixels or a CSS length. */
		offset?: number | string;
		/** The keys that move the focus to the toasts, or false for none. */
		hotkey?: string | false;
		class?: string;
	};
	let {
		position = 'bottom-right',
		expand = false,
		richColors = false,
		closeButton = true,
		visibleToasts = 3,
		duration,
		gap = 14,
		offset,
		hotkey = 'alt+t',
		class: klass = ''
	}: Props = $props();

	// How far each toast behind the front one peeks out, and how much smaller it is.
	const PEEK = 14;
	const SHRINK = 0.05;
	// A swipe this far, or a fling this fast toward the edge, dismisses.
	const SWIPE = 45;
	const FLING = 400;

	const top = $derived(position.startsWith('top'));
	// -1: the stack grows up from the bottom edge; 1: down from the top.
	const sign = $derived(top ? 1 : -1);
	const xSide = $derived(position.endsWith('left') ? -1 : position.endsWith('right') ? 1 : 0);

	let region = $state<HTMLElement>();
	let hovered = $state(false);
	let focused = $state(false);
	let tapped = $state(false);
	let hidden = $state(false);
	let dragging = $state<ToastId | null>(null);
	let drag = $state({ x: 0, y: 0 });
	let mounted = $state<Record<string, boolean>>({});
	let heights = $state<Record<string, number>>({});
	let flung = $state<Record<string, { x: number; y: number }>>({});

	const key = (id: ToastId) => String(id);
	const stack = $derived(toasts.filter((t) => !t.removing).reverse());
	const shown = $derived(stack.slice(0, Math.max(1, visibleToasts)));
	const expanded = $derived(expand || hovered || focused || tapped);
	const paused = $derived(hovered || focused || tapped || hidden || dragging !== null);
	const front = $derived(heights[key(shown[0]?.id ?? '')] ?? 0);
	const extent = $derived.by(() => {
		if (!shown.length) return 0;
		if (!expanded) return front + PEEK * (shown.length - 1);
		return shown.reduce((sum, t) => sum + (heights[key(t.id)] ?? 0), 0) + gap * (shown.length - 1);
	});
	const offsetCSS = $derived(typeof offset === 'number' ? `${offset}px` : offset);

	// Where each toast sits: a pixel offset from the edge and a scale. A
	// toast that animates out keeps the place it had.
	type Place = { y: number; scale: number; z: number; index: number };
	const places = new Map<string, Place>();
	function place(t: Toast): Place {
		const i = stack.indexOf(t);
		if (i < 0) return places.get(key(t.id)) ?? { y: 0, scale: 1, z: 0, index: 0 };
		const slot = Math.min(i, shown.length);
		let y = 0;
		if (expanded) for (let j = 0; j < slot; j++) y += (heights[key(stack[j]!.id)] ?? 0) + gap;
		else y = PEEK * slot;
		const p = { y: sign * y, scale: expanded ? 1 : 1 - SHRINK * slot, z: stack.length - i, index: i };
		places.set(key(t.id), p);
		return p;
	}

	function style(t: Toast): string {
		const k = key(t.id);
		const p = place(t);
		const behind = p.index > 0 && !expanded && !t.removing;
		const out = [`z-index: ${p.z}`];
		let transform: string;
		let opacity = p.index < shown.length ? 1 : 0;
		if (!mounted[k]) {
			// New toasts come in from their edge.
			transform = `translateY(${-sign * 100}%)`;
			opacity = 0;
		} else if (t.removing) {
			const f = flung[k];
			if (f) transform = `translate(${f.x}px, ${p.y + f.y}px)`;
			else if (p.index === 0) transform = `translateY(${-sign * 100}%)`;
			else transform = `translateY(${p.y}px) scale(${p.scale * 0.95})`;
			opacity = 0;
		} else if (dragging === t.id) {
			transform = `translate(${drag.x}px, ${p.y + drag.y}px)`;
		} else {
			transform = p.scale === 1 ? `translateY(${p.y}px)` : `translateY(${p.y}px) scale(${p.scale})`;
		}
		out.push(`transform: ${transform}`, `opacity: ${opacity}`);
		// The cards behind the front one are its height, so they peek out evenly.
		if (behind && front) out.push(`height: ${front}px`);
		return out.join('; ');
	}

	// The toasts come in once they have been drawn where they start.
	function enter(_node: HTMLElement, id: ToastId) {
		const k = key(id);
		// Two frames, or a timer where frames don't run (a hidden tab).
		const go = () => (mounted[k] = true);
		const timer = setTimeout(go, 100);
		requestAnimationFrame(() => requestAnimationFrame(() => (clearTimeout(timer), go())));
		return {
			destroy() {
				delete mounted[k];
				delete heights[k];
				delete flung[k];
				places.delete(k);
			}
		};
	}

	// Each toast's natural height, for the opened list.
	function measure(node: HTMLElement, id: ToastId) {
		const k = key(id);
		const read = () => {
			const h = node.offsetHeight;
			if (h && heights[k] !== h) heights[k] = h;
		};
		read();
		const ro = typeof ResizeObserver === 'undefined' ? undefined : new ResizeObserver(read);
		ro?.observe(node);
		return { destroy: () => ro?.disconnect() };
	}

	// Timers: only the toasts that show count down, and none while the
	// stack is open, focused, dragged or the page is hidden.
	type Timer = { left: number; at: number; handle?: ReturnType<typeof setTimeout>; version: number; ms: number };
	const timers = new Map<ToastId, Timer>();
	function stop(tm: Timer) {
		if (tm.handle === undefined) return;
		clearTimeout(tm.handle);
		tm.handle = undefined;
		tm.left -= Date.now() - tm.at;
	}
	$effect(() => {
		const live = new Set<ToastId>();
		for (const t of shown) {
			const ms = t.tone === 'loading' ? 0 : t.defaultDuration && duration !== undefined ? duration : t.duration;
			live.add(t.id);
			let tm = timers.get(t.id);
			if (!tm || tm.version !== t.version || tm.ms !== ms) {
				if (tm) stop(tm);
				tm = { left: ms, at: 0, version: t.version, ms };
				timers.set(t.id, tm);
			}
			if (!ms || !Number.isFinite(ms)) continue;
			if (paused) stop(tm);
			else if (tm.handle === undefined) {
				const id = t.id;
				tm.at = Date.now();
				tm.handle = setTimeout(() => expire(id), tm.left === ms ? ms : Math.max(tm.left, 1000));
			}
		}
		for (const [id, tm] of timers) {
			if (live.has(id)) continue;
			stop(tm);
			if (!toasts.some((t) => t.id === id && !t.removing)) timers.delete(id);
		}
	});
	onDestroy(() => {
		for (const tm of timers.values()) if (tm.handle !== undefined) clearTimeout(tm.handle);
	});

	$effect(() => {
		if (typeof document === 'undefined' || native) return;
		const seen = () => (hidden = document.visibilityState === 'hidden');
		document.addEventListener('visibilitychange', seen);
		return () => document.removeEventListener('visibilitychange', seen);
	});

	// A tap opens the stack on a touch screen; a press outside it closes it.
	let touch = false;
	function pressed(e: PointerEvent) {
		touch = e.pointerType === 'touch' || e.pointerType === 'pen';
	}
	function clicked(e: MouseEvent) {
		const el = e.target as HTMLElement | null;
		if (el?.closest?.('button, a')) return;
		if (swiped) {
			swiped = false;
			return;
		}
		if (native || touch) tapped = !tapped;
	}
	$effect(() => {
		if (!tapped || typeof document === 'undefined') return;
		const away = (e: Event) => {
			const el = e.target as Node | null;
			if (!el || !region?.contains(el)) tapped = false;
		};
		document.addEventListener('pointerdown', away, true);
		return () => document.removeEventListener('pointerdown', away, true);
	});
	$effect(() => {
		if (!stack.length) {
			tapped = false;
			hovered = false;
		}
	});

	// Alt+T moves the focus to the newest toast, which opens the stack.
	let before: HTMLElement | null = null;
	$effect(() => {
		if (!hotkey || native) return;
		return listen(hotkey, () => {
			const li = region?.querySelector<HTMLElement>(`[data-toast="${key(stack[0]?.id ?? '')}"]`);
			if (!li) return;
			const active = document.activeElement as HTMLElement | null;
			if (active && !region?.contains(active)) before = active;
			li.focus();
		});
	});

	function close(t: Toast) {
		dismiss(t.id);
	}
	function keydown(e: KeyboardEvent, t: Toast) {
		if (e.key !== 'Escape' || t.dismissible === false) return;
		e.preventDefault();
		e.stopPropagation();
		const next = stack.find((s) => s !== t);
		close(t);
		const li = next && region?.querySelector<HTMLElement>(`[data-toast="${key(next.id)}"]`);
		if (li) li.focus();
		else {
			before?.focus?.();
			before = null;
		}
	}
	function focusout(e: FocusEvent) {
		const to = e.relatedTarget as Node | null;
		if (!to || !region?.contains(to)) focused = false;
	}
	function run(e: MouseEvent, t: Toast, button: 'action' | 'cancel') {
		t[button]?.onClick?.(e);
		if (!e.defaultPrevented) close(t);
	}

	// Swipe toward the edge to dismiss: the toast follows the finger, and
	// a swipe far or fast enough throws it off; otherwise it snaps back.
	let swiped = false;
	function swipe(node: HTMLElement, t: Toast) {
		let cur = t;
		let id: number | undefined;
		let x0 = 0;
		let y0 = 0;
		let axis: 'x' | 'y' | null = null;
		let samples: [number, number][] = [];
		const allowed = (a: 'x' | 'y') => (a === 'y' ? -sign : xSide);
		const amount = (a: 'x' | 'y', v: number) => {
			const dir = allowed(a);
			if (dir && Math.sign(v) === dir) return v;
			// Against the edge it barely moves.
			return v / (1 + Math.abs(v) / 20) / 2;
		};
		type P = { pointerId?: number; button?: number; clientX: number; clientY: number; timeStamp: number; target?: EventTarget | null };
		const down = (e: P) => {
			if (id !== undefined || cur.dismissible === false || (e.button !== undefined && e.button !== 0)) return;
			if ((e.target as HTMLElement | null)?.closest?.('button, a, input, textarea, select')) return;
			id = e.pointerId ?? 1;
			x0 = e.clientX;
			y0 = e.clientY;
			axis = null;
			samples = [[e.timeStamp, 0]];
		};
		const move = (e: P) => {
			if (id === undefined || (e.pointerId ?? 1) !== id) return;
			const dx = e.clientX - x0;
			const dy = e.clientY - y0;
			if (!axis) {
				if (Math.max(Math.abs(dx), Math.abs(dy)) < 4) return;
				axis = Math.abs(dx) > Math.abs(dy) ? 'x' : 'y';
				(node as Partial<HTMLElement>).setPointerCapture?.(id);
				dragging = cur.id;
			}
			const v = axis === 'x' ? dx : dy;
			samples.push([e.timeStamp, v]);
			if (samples.length > 8) samples = samples.slice(-8);
			const m = amount(axis, v);
			drag = axis === 'x' ? { x: m, y: 0 } : { x: 0, y: m };
		};
		const end = (e: P, cancel: boolean) => {
			if (id === undefined || (e.pointerId ?? 1) !== id) return;
			id = undefined;
			if (!axis) return;
			swiped = true;
			setTimeout(() => (swiped = false), 0);
			const a = axis;
			const dir = allowed(a);
			const moved = a === 'x' ? drag.x : drag.y;
			// The speed over the last 100 ms, in pixels a second.
			const last = samples[samples.length - 1]!;
			let first = last;
			for (let i = samples.length - 1; i >= 0 && last[0] - samples[i]![0] <= 100; i--) first = samples[i]!;
			const dt = (last[0] - first[0]) / 1000;
			const speed = dt > 0 ? (last[1] - first[1]) / dt : 0;
			if (!cancel && dir && (moved * dir >= SWIPE || (speed * dir >= FLING && moved * dir > 8))) {
				const far = a === 'x' ? (node.offsetWidth || 360) + 40 : (heights[key(cur.id)] ?? 80) + 60;
				flung[key(cur.id)] = a === 'x' ? { x: dir * far, y: 0 } : { x: 0, y: dir * far };
				close(cur);
			}
			drag = { x: 0, y: 0 };
			dragging = null;
		};
		const up = (e: P) => end(e, false);
		const cancel = (e: P) => end(e, true);
		node.addEventListener('pointerdown', down as never);
		node.addEventListener('pointermove', move as never);
		node.addEventListener('pointerup', up as never);
		node.addEventListener('pointercancel', cancel as never);
		return {
			update(next: Toast) {
				cur = next;
			},
			destroy() {
				node.removeEventListener('pointerdown', down as never);
				node.removeEventListener('pointermove', move as never);
				node.removeEventListener('pointerup', up as never);
				node.removeEventListener('pointercancel', cancel as never);
			}
		};
	}

	const urgent = $derived(toasts.filter((t) => t.tone === 'danger' || t.important));
	const polite = $derived(toasts.filter((t) => t.tone !== 'danger' && !t.important));

	// Solid icons with the glyph cut out (fill-rule evenodd), 20 by 20.
	const circle = 'M10 2a8 8 0 1 0 0 16a8 8 0 1 0 0-16z';
	const icons: Partial<Record<Toast['tone'], string>> = {
		success: `${circle}M5.7 10.3l1.3-1.3 1.9 1.9 4.2-4.3 1.3 1.3-5.5 5.6z`,
		danger: `${circle}M9.1 5.5h1.8v6h-1.8zM9.1 12.8h1.8v1.8h-1.8z`,
		warning: 'M8.6 3.1a1.6 1.6 0 0 1 2.8 0l7 12.3a1.6 1.6 0 0 1-1.4 2.4H3a1.6 1.6 0 0 1-1.4-2.4zM9.1 7h1.8v5h-1.8zM9.1 13.4h1.8v1.8h-1.8z',
		info: `${circle}M9.1 5.4h1.8v1.8h-1.8zM9.1 8.6h1.8v6h-1.8z`
	};
</script>

{#snippet list(items: Toast[])}
	{#each items as t (t.id)}
		{const k = $derived(key(t.id))}
		{const p = $derived(place(t))}
		{const rich = $derived(t.richColors ?? richColors)}
		{const closable = $derived((t.closeButton ?? closeButton) && t.dismissible !== false)}
		<!-- A toast takes the focus, so Escape can close it and Alt+T reach it. -->
		<!-- A tap on a toast opens the stack on a touch screen; the keyboard opens it by focus. -->
		<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
		<li
			class={['toast', t.tone, { rich, custom: !!t.custom, behind: p.index > 0 && !expanded, dragging: dragging === t.id, gone: p.index >= shown.length || t.removing }]}
			data-toast={k}
			data-tone={t.tone}
			data-front={p.index === 0 && !t.removing ? '' : undefined}
			aria-hidden={t.removing ? 'true' : undefined}
			tabindex={t.removing || p.index >= shown.length ? -1 : 0}
			style={style(t)}
			{@attach fromAction(enter, () => t.id)}
			{@attach fromAction(swipe, () => t)}
			onkeydown={(e) => keydown(e, t)}
			onclick={clicked}
		>
			<div class="body" {@attach fromAction(measure, () => t.id)}>
				{#if t.custom}
					{@render t.custom({ id: t.id, dismiss: () => close(t) })}
				{:else}
					{#if t.icon !== null && (t.icon || t.tone !== 'neutral')}
						<span class="icon" aria-hidden="true">
							{#if typeof t.icon === 'string'}{t.icon}
							{:else if t.icon}{@render t.icon()}
							{:else if t.tone === 'loading'}<span class="spinner"></span>
							{:else}<svg viewBox="0 0 20 20" width="18" height="18"><path d={icons[t.tone]} fill="currentColor" fill-rule="evenodd" /></svg>{/if}
						</span>
					{/if}
					<div class="text">
						<p class="message">{t.message}</p>
						{#if t.description}<p class="description">{t.description}</p>{/if}
					</div>
					{#if t.cancel || t.action}
						<div class="buttons">
							{#if t.cancel}<button type="button" class="cancel" onclick={(e) => run(e, t, 'cancel')}>{t.cancel.label}</button>{/if}
							{#if t.action}<button type="button" class="action" onclick={(e) => run(e, t, 'action')}>{t.action.label}</button>{/if}
						</div>
					{/if}
				{/if}
				{#if closable}
					<button type="button" class="close" aria-label={tb('tern.ui.toaster.dismiss')} onclick={() => close(t)}>
						<svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="M4 4l8 8M12 4l-8 8" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" /></svg>
					</button>
				{/if}
			</div>
		</li>
	{/each}
{/snippet}

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<section
	bind:this={region}
	class={['tern-toaster', position, klass, { expanded, empty: !stack.length }]}
	aria-label={tb('tern.ui.toaster.label')}
	aria-keyshortcuts={hotkey && !native ? hotkey.replace(/\b\w/g, (c) => c.toUpperCase()) : undefined}
	data-expanded={expanded ? 'true' : 'false'}
	style:height="{extent}px"
	style:--tern-toast-gap="{gap}px"
	style:--tern-toast-offset={offsetCSS}
	onpointerenter={(e) => {
		if (e.pointerType === 'mouse') hovered = true;
	}}
	onpointerleave={(e) => {
		if (e.pointerType === 'mouse' && dragging === null) hovered = false;
	}}
	onpointerdown={pressed}
	onfocusin={() => (focused = true)}
	onfocusout={focusout}
>
	<!-- Errors and important toasts are announced at once; the rest when the reader is idle. -->
	<ol aria-live="assertive" aria-relevant="additions">{@render list(urgent)}</ol>
	<ol aria-live="polite" aria-relevant="additions">{@render list(polite)}</ol>
</section>

<style>
	.tern-toaster {
		--width: var(--tern-toast-width, 356px);
		--edge: var(--tern-toast-offset, 1.5rem);
		position: fixed;
		z-index: 100;
		width: min(var(--width), calc(100vw - 2 * var(--edge)));
		margin: 0;
		padding: 0;
	}
	.empty {
		pointer-events: none;
	}
	.bottom-right,
	.bottom-left,
	.bottom-center {
		bottom: var(--edge);
	}
	.top-right,
	.top-left,
	.top-center {
		top: var(--edge);
	}
	.bottom-right,
	.top-right {
		right: var(--edge);
	}
	.bottom-left,
	.top-left {
		left: var(--edge);
	}
	.bottom-center,
	.top-center {
		left: 50%;
		transform: translateX(-50%);
	}
	/* On a phone the toasts span the screen. */
	@media (max-width: 600px) {
		.tern-toaster {
			--edge: var(--tern-toast-offset-mobile, 1rem);
			left: var(--edge);
			right: var(--edge);
			width: auto;
			transform: none;
		}
	}
	ol {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.toast {
		position: absolute;
		left: 0;
		right: 0;
		box-sizing: border-box;
		margin: 0;
		color: var(--tern-toast-fg, var(--tern-fg));
		background: var(--tern-toast-bg, var(--tern-surface));
		border: 1px solid var(--tern-toast-border, var(--tern-border));
		border-radius: var(--tern-toast-radius, var(--tern-radius));
		box-shadow: var(--tern-toast-shadow, var(--tern-shadow-lg));
		overflow: hidden;
		outline: none;
		touch-action: none;
		user-select: none;
		-webkit-user-select: none;
		transition:
			transform 400ms cubic-bezier(0.21, 1.02, 0.73, 1),
			opacity 400ms ease;
	}
	.bottom-right .toast,
	.bottom-left .toast,
	.bottom-center .toast {
		bottom: 0;
		transform-origin: top center;
	}
	.top-right .toast,
	.top-left .toast,
	.top-center .toast {
		top: 0;
		transform-origin: bottom center;
	}
	.toast:focus-visible {
		box-shadow:
			0 0 0 2px var(--tern-ring),
			var(--tern-toast-shadow, var(--tern-shadow-lg));
	}
	.gone {
		pointer-events: none;
	}
	.dragging {
		transition: none;
		cursor: grabbing;
	}
	.custom {
		background: transparent;
		border: 0;
		box-shadow: none;
	}
	.body {
		display: flex;
		align-items: center;
		gap: 0.625rem;
		padding: 0.875rem 1rem;
		transition: opacity 400ms ease;
	}
	.custom .body {
		display: block;
		padding: 0;
	}
	/* The cards behind the front one show only their edge. */
	.behind .body {
		opacity: 0;
	}
	.icon {
		display: inline-flex;
		flex: none;
		align-items: center;
		justify-content: center;
		width: 18px;
		height: 18px;
		align-self: flex-start;
		margin-top: 1px;
		font-size: 1rem;
		line-height: 18px;
	}
	.success .icon {
		color: var(--tern-toast-success, var(--tern-success));
	}
	.danger .icon {
		color: var(--tern-toast-danger, var(--tern-danger));
	}
	.warning .icon {
		color: var(--tern-toast-warning, var(--tern-warning));
	}
	.info .icon {
		color: var(--tern-toast-info, var(--tern-info));
	}
	.loading .icon {
		color: var(--tern-toast-muted, var(--tern-muted));
	}
	.spinner {
		box-sizing: border-box;
		width: 16px;
		height: 16px;
		border-radius: 50%;
		border: 2px solid color-mix(in oklch, currentColor 25%, transparent);
		border-top-color: currentColor;
		animation: spin 0.75s linear infinite;
	}
	/* As tall as the row, so screen readers read the text before the buttons beside it. */
	.text {
		display: flex;
		flex: 1;
		flex-direction: column;
		justify-content: center;
		align-self: stretch;
		min-width: 0;
	}
	p {
		margin: 0;
	}
	.message {
		font-size: 0.875rem;
		font-weight: 550;
		line-height: 1.25rem;
		overflow-wrap: anywhere;
	}
	.description {
		margin-top: 0.125rem;
		font-size: 0.8125rem;
		line-height: 1.125rem;
		color: var(--tern-toast-muted, var(--tern-muted));
		overflow-wrap: anywhere;
	}
	.buttons {
		display: flex;
		flex: none;
		gap: 0.375rem;
	}
	.buttons button {
		height: 1.75rem;
		padding: 0 0.625rem;
		border: 0;
		border-radius: var(--tern-radius-sm);
		font: inherit;
		font-size: 0.8125rem;
		font-weight: 550;
		white-space: nowrap;
		cursor: pointer;
	}
	.action {
		color: var(--tern-toast-action-fg, var(--tern-surface));
		background: var(--tern-toast-action-bg, var(--tern-fg));
	}
	.cancel {
		color: var(--tern-toast-fg, var(--tern-fg));
		background: var(--tern-toast-cancel-bg, color-mix(in oklch, currentColor 9%, transparent));
	}
	.close {
		display: grid;
		flex: none;
		place-items: center;
		align-self: flex-start;
		width: 1.5rem;
		height: 1.5rem;
		margin: -0.125rem -0.375rem -0.125rem 0;
		padding: 0;
		border: 0;
		border-radius: var(--tern-radius-sm);
		background: transparent;
		color: var(--tern-toast-muted, var(--tern-muted));
		cursor: pointer;
	}
	.close:hover {
		background: color-mix(in oklch, currentColor 10%, transparent);
	}
	.buttons button:hover {
		filter: brightness(1.1);
	}
	.buttons button:focus-visible,
	.close:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 1px;
	}
	/* Rich colours: the toast tinted in its tone. */
	.rich.success {
		--tern-toast-bg: var(--tern-toast-success-bg, var(--tern-success-soft));
		--tern-toast-border: color-mix(in oklab, var(--tern-success) 35%, var(--tern-success-soft));
		--tern-toast-fg: var(--tern-toast-success-fg, color-mix(in oklab, var(--tern-success) 70%, var(--tern-fg)));
	}
	.rich.danger {
		--tern-toast-bg: var(--tern-toast-danger-bg, var(--tern-danger-soft));
		--tern-toast-border: color-mix(in oklab, var(--tern-danger) 35%, var(--tern-danger-soft));
		--tern-toast-fg: var(--tern-toast-danger-fg, color-mix(in oklab, var(--tern-danger) 70%, var(--tern-fg)));
	}
	.rich.warning {
		--tern-toast-bg: var(--tern-toast-warning-bg, var(--tern-warning-soft));
		--tern-toast-border: color-mix(in oklab, var(--tern-warning) 40%, var(--tern-warning-soft));
		--tern-toast-fg: var(--tern-toast-warning-fg, color-mix(in oklab, var(--tern-warning) 60%, var(--tern-fg)));
	}
	.rich.info {
		--tern-toast-bg: var(--tern-toast-info-bg, var(--tern-info-soft));
		--tern-toast-border: color-mix(in oklab, var(--tern-info) 35%, var(--tern-info-soft));
		--tern-toast-fg: var(--tern-toast-info-fg, color-mix(in oklab, var(--tern-info) 70%, var(--tern-fg)));
	}
	.rich .description {
		color: inherit;
		opacity: 0.85;
	}
	.rich .icon {
		color: inherit;
	}
	/* Natively buttons get a touch-sized target. */
	@media (display-mode: native) {
		.buttons button {
			height: 2rem;
		}
		.close {
			width: 2rem;
			height: 2rem;
			/* Not above the text's top, which screen readers read first. */
			margin: -0.125rem -0.5rem -0.625rem 0;
		}
	}
	@keyframes spin {
		to {
			transform: rotate(1turn);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.toast {
			transition: opacity 200ms ease;
		}
		.spinner {
			animation-duration: 2s;
		}
	}
</style>
