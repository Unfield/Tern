<script lang="ts">
	import { sizeClass, type ControlSize } from './size.js';
	import { announce } from './announce.js';
	import { tb } from '../runtime/i18n.svelte.js';
	import Popover from './Popover.svelte';
	import { contrastText, hexToHsv, hsvToHex, normalizeHex, type HSV } from './color.js';
	import { getField } from './field.js';
	import { pan, type PanEvent } from '../device/index.js';

	export type Swatch = string | { value: string; label: string };

	type Props = {
		/** Without one, it takes the size of the toolbar or form it is in. */
		size?: ControlSize;
		/** The chosen color as "#rrggbb", or null; bind it. */
		value?: string | null;
		placeholder?: string;
		/** Labels it when it isn't in a Field. */
		label?: string;
		/** Posts the color as #rrggbb under this name. */
		name?: string;
		/** Colors to pick with one tap; a label names one for screen readers. */
		swatches?: Swatch[];
		/** The saturation and brightness area and the hue slider, for any color. */
		area?: boolean;
		disabled?: boolean;
		class?: string;
		onchange?: (value: string) => void;
	};
	const field = getField();
	const defaults = ['#475569', '#dc2626', '#ea580c', '#d97706', '#ca8a04', '#65a30d', '#16a34a', '#0f766e', '#0891b2', '#2563eb', '#7c3aed', '#db2777'];
	let {
		value = $bindable(null),
		placeholder: placeholderProp,
		label,
		name: nameProp,
		swatches = defaults,
		area = true,
		disabled = false,
		size,
		class: klass = '',
		onchange
	}: Props = $props();
	const placeholder = $derived(placeholderProp ?? tb('tern.ui.colorPicker.placeholder'));
	const name = $derived(nameProp ?? field?.name);

	const uid = $props.id();
	field?.custom();
	let open = $state(false);
	const triggerId = field?.id ?? `tern-colorpicker-${uid}-trigger`;

	// The area and slider's sizes in CSS pixels. Natively, where elements
	// can't be measured from script, drags move by these.
	const W = 224;
	const H = 144;

	const color = $derived(normalizeHex(value));
	// Hue and saturation survive a gray or black, where the hex has none.
	let hsv = $state<HSV>({ h: 174, s: 0.85, v: 0.46 });
	$effect.pre(() => {
		const c = color;
		if (c && hsvToHex(hsv) !== c) {
			const next = hexToHsv(c)!;
			hsv = { h: next.s && next.v ? next.h : hsv.h, s: next.v ? next.s : hsv.s, v: next.v };
		}
	});
	let draft = $state('');
	$effect.pre(() => {
		draft = color ?? '';
	});

	const items = $derived(swatches.map((s) => (typeof s === 'string' ? { value: normalizeHex(s) ?? s, label: '' } : { value: normalizeHex(s.value) ?? s.value, label: s.label })));
	const hueHex = $derived(hsvToHex({ h: hsv.h, s: 1, v: 1 }));
	const pct = (n: number) => Math.round(n * 100);

	function set(next: string) {
		if (next === value) return;
		value = next;
		onchange?.(next);
	}
	function setHsv(next: HSV) {
		hsv = { h: Math.min(360, Math.max(0, next.h)), s: Math.min(1, Math.max(0, next.s)), v: Math.min(1, Math.max(0, next.v)) };
		set(hsvToHex(hsv));
	}

	// A drag over the area or the hue slider: where the pointer is in a
	// browser; natively, by how far it moved from where it started.
	// A press on the area or the slider focuses its thumb, not the popover.
	function holdFocus(node: HTMLElement) {
		const down = (e: Event) => e.preventDefault();
		node.addEventListener('pointerdown', down);
		return { destroy: () => node.removeEventListener('pointerdown', down) };
	}
	let areaEl = $state<HTMLDivElement>();
	let hueEl = $state<HTMLDivElement>();
	let start = { s: 0, v: 0, h: 0, x: 0, y: 0, w: 0, h2: 0, rel: false };
	function dragArea(e: PanEvent) {
		if (!areaEl) return;
		if (e.phase === 'start') {
			const r = areaEl.getBoundingClientRect();
			areaEl.querySelector<HTMLElement>('[role="slider"]')?.focus();
			start = { s: hsv.s, v: hsv.v, h: hsv.h, x: r.left, y: r.top, w: r.width, h2: r.height, rel: r.width === 0 };
		}
		if (e.phase === 'cancel') return;
		if (start.rel) setHsv({ ...hsv, s: start.s + e.dx / W, v: start.v - e.dy / H });
		else setHsv({ ...hsv, s: (e.x - start.x) / start.w, v: 1 - (e.y - start.y) / start.h2 });
	}
	function dragHue(e: PanEvent) {
		if (!hueEl) return;
		if (e.phase === 'start') {
			const r = hueEl.getBoundingClientRect();
			hueEl.querySelector<HTMLElement>('[role="slider"]')?.focus();
			start = { ...start, h: hsv.h, x: r.left, w: r.width, rel: r.width === 0 };
		}
		if (e.phase === 'cancel') return;
		if (start.rel) setHsv({ ...hsv, h: start.h + (e.dx / W) * 360 });
		else setHsv({ ...hsv, h: ((e.x - start.x) / start.w) * 360 });
	}

	function areaKey(e: KeyboardEvent) {
		const d = e.shiftKey ? 0.1 : 0.01;
		const moves: Record<string, Partial<HSV>> = {
			ArrowRight: { s: hsv.s + d },
			ArrowLeft: { s: hsv.s - d },
			ArrowUp: { v: hsv.v + d },
			ArrowDown: { v: hsv.v - d },
			Home: { s: 0 },
			End: { s: 1 },
			PageUp: { v: hsv.v + 0.1 },
			PageDown: { v: hsv.v - 0.1 }
		};
		if (!(e.key in moves)) return;
		e.preventDefault();
		setHsv({ ...hsv, ...moves[e.key] });
	}
	function hueKey(e: KeyboardEvent) {
		const d = e.shiftKey ? 10 : 1;
		const moves: Record<string, number> = { ArrowRight: hsv.h + d, ArrowUp: hsv.h + d, ArrowLeft: hsv.h - d, ArrowDown: hsv.h - d, PageUp: hsv.h + 30, PageDown: hsv.h - 30, Home: 0, End: 360 };
		if (!(e.key in moves)) return;
		e.preventDefault();
		setHsv({ ...hsv, h: moves[e.key]! });
	}

	function commitDraft() {
		const c = normalizeHex(draft);
		if (c) set(c);
		else draft = color ?? '';
	}

	// The area's colors as cells, for Tern Native, which draws a gradient as its first color.
	const COLS = 8;
	const ROWS = 5;
	const cells = $derived(Array.from({ length: COLS * ROWS }, (_, i) => hsvToHex({ h: hsv.h, s: (i % COLS) / (COLS - 1), v: 1 - Math.floor(i / COLS) / (ROWS - 1) })));
	const hues = Array.from({ length: 12 }, (_, i) => hsvToHex({ h: i * 30 + 15, s: 1, v: 1 }));
</script>

<Popover bind:open label={label ?? tb('tern.ui.colorPicker.label')} align="start" {triggerId}>
	{#snippet trigger(props)}
		<button
			type="button"
			class="tern-colorpicker {sizeClass(size)} {klass}"
			{...props}
			aria-labelledby="{field?.labelId ?? `tern-colorpicker-${uid}-label`} tern-colorpicker-{uid}-value"
			aria-describedby={field?.describedBy}
			disabled={disabled || field?.disabled}
		>
			<span class="chip" class:none={!color} style:background-color={color ?? 'transparent'} aria-hidden="true"></span>
			<span class:placeholder={!color} id="tern-colorpicker-{uid}-value">{color ?? placeholder}</span>
		</button>
		{#if !field}<span class="tern-sr-only" id="tern-colorpicker-{uid}-label">{label ?? tb('tern.ui.colorPicker.label')}</span>{/if}
	{/snippet}
	<div class="tern-colorpicker-panel">
		{#if area}
			<div class="area" style:background-color={hueHex} bind:this={areaEl} use:pan={dragArea} use:holdFocus>
				<div class="shade" aria-hidden="true"></div>
				<div class="cells" aria-hidden="true">
					{#each cells as c, i (i)}<span style:background-color={c}></span>{/each}
				</div>
				<span
					class="thumb"
					role="slider"
					tabindex="0"
					aria-label={tb('tern.ui.colorPicker.area')}
					aria-valuemin={0}
					aria-valuemax={100}
					aria-valuenow={pct(hsv.s)}
					aria-valuetext={tb('tern.ui.colorPicker.areaValue', { saturation: pct(hsv.s), brightness: pct(hsv.v) })}
					style:left="{hsv.s * 100}%"
					style:top="{(1 - hsv.v) * 100}%"
					style:background-color={color ?? hsvToHex(hsv)}
					onkeydown={areaKey}
				></span>
			</div>
			<div class="hue" bind:this={hueEl} use:pan={dragHue} use:holdFocus>
				<div class="spectrum" aria-hidden="true"></div>
				<div class="segments" aria-hidden="true">
					{#each hues as c (c)}<span style:background-color={c}></span>{/each}
				</div>
				<span
					class="thumb"
					role="slider"
					tabindex="0"
					aria-label={tb('tern.ui.colorPicker.hue')}
					aria-valuemin={0}
					aria-valuemax={360}
					aria-valuenow={Math.round(hsv.h)}
					aria-valuetext="{Math.round(hsv.h)}°"
					style:left="{(hsv.h / 360) * 100}%"
					style:background-color={hueHex}
					onkeydown={hueKey}
				></span>
			</div>
		{/if}
		{#if items.length}
			<div class="swatches" role="group" aria-label={tb('tern.ui.colorPicker.swatches')}>
				{#each items as s (s.value)}
					<button type="button" class="swatch" style:background-color={s.value} aria-label={s.label || s.value} aria-pressed={color === s.value} onclick={() => set(s.value)}>
						{#if color === s.value}
							<svg aria-hidden="true" viewBox="0 0 16 16" width="14" height="14" fill="none" stroke={contrastText(s.value)} stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 8.5l3 3 6-7" /></svg>
						{/if}
					</button>
				{/each}
			</div>
		{/if}
		<label class="hex">
			<span>{tb('tern.ui.colorPicker.hex')}</span>
			<input
				type="text"
				bind:value={draft}
				spellcheck="false"
				autocomplete="off"
				autocapitalize="off"
				maxlength={7}
				aria-invalid={draft !== '' && !normalizeHex(draft) ? true : undefined}
				oninput={() => {
					const c = normalizeHex(draft);
					if (c && draft.replace('#', '').length === 6) set(c);
				}}
				onchange={commitDraft}
				onkeydown={(e) => {
					if (e.key === 'Enter') {
						e.preventDefault();
						commitDraft();
					}
				}}
			/>
		</label>
	</div>
</Popover>
{#if name}
	<input type="hidden" {name} value={color ?? ''} use:announce={value} />
{/if}

<style>
	.tern-colorpicker {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
		width: 100%;
		height: var(--tern-control-height);
		padding: 0 var(--tern-field-pad);
		font: inherit;
		font-size: var(--tern-control-font);
		font-family: var(--tern-font-mono);
		color: var(--tern-fg);
		text-align: start;
		background: var(--tern-surface);
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.tern-colorpicker:hover:not(:disabled) {
		border-color: var(--tern-muted);
	}
	.tern-colorpicker:focus-visible {
		outline: none;
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.tern-colorpicker[aria-invalid='true'] {
		border-color: var(--tern-danger);
	}
	.tern-colorpicker:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
	.placeholder {
		font-family: var(--tern-font);
		color: var(--tern-muted);
	}
	.chip {
		flex: none;
		width: 1.125rem;
		height: 1.125rem;
		box-sizing: border-box;
		border-radius: 4px;
		border: 1px solid color-mix(in oklch, var(--tern-fg) 20%, transparent);
	}
	.chip.none {
		border-style: dashed;
		border-color: var(--tern-border-strong);
	}
	.tern-colorpicker-panel {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
		width: 224px;
	}
	.area {
		position: relative;
		width: 224px;
		height: 144px;
		border-radius: var(--tern-radius-sm);
		cursor: crosshair;
		touch-action: none;
	}
	.shade {
		position: absolute;
		inset: 0;
		border-radius: inherit;
		background:
			linear-gradient(to top, #000, transparent),
			linear-gradient(to right, #fff, transparent);
	}
	.cells {
		display: none;
		position: absolute;
		inset: 0;
		grid-template-columns: repeat(8, 1fr);
		grid-template-rows: repeat(5, 1fr);
		overflow: hidden;
		border-radius: inherit;
	}
	.hue {
		position: relative;
		width: 224px;
		height: 14px;
		border-radius: 7px;
		cursor: pointer;
		touch-action: none;
	}
	.spectrum {
		position: absolute;
		inset: 0;
		border-radius: inherit;
		background: linear-gradient(to right, #f00, #ff0 17%, #0f0 33%, #0ff 50%, #00f 67%, #f0f 83%, #f00);
	}
	.segments {
		display: none;
		position: absolute;
		inset: 0;
		grid-template-columns: repeat(12, 1fr);
		overflow: hidden;
		border-radius: inherit;
	}
	/* Tern Native draws a gradient as its first color: cells of color instead. */
	@media (display-mode: native) {
		.shade,
		.spectrum {
			display: none;
		}
		.cells,
		.segments {
			display: grid;
		}
	}
	.thumb {
		position: absolute;
		width: 16px;
		height: 16px;
		margin: -8px 0 0 -8px;
		box-sizing: border-box;
		border-radius: 50%;
		border: 2px solid #fff;
		box-shadow:
			0 0 0 1px rgb(0 0 0 / 0.35),
			0 1px 3px rgb(0 0 0 / 0.3);
		outline: none;
	}
	.hue .thumb {
		top: 50%;
	}
	.thumb:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.swatches {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(28px, 1fr));
		gap: 6px;
	}
	.swatch {
		display: grid;
		place-items: center;
		height: 28px;
		padding: 0;
		border: 1px solid color-mix(in oklch, var(--tern-fg) 15%, transparent);
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.swatch[aria-pressed='true'] {
		box-shadow:
			0 0 0 2px var(--tern-surface),
			0 0 0 4px var(--tern-fg);
	}
	.swatch:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.hex {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		font-size: 0.8125rem;
		color: var(--tern-muted);
	}
	.hex input {
		flex: 1;
		min-width: 0;
		height: 2rem;
		padding: 0 0.5rem;
		font: inherit;
		font-family: var(--tern-font-mono);
		font-size: 0.8125rem;
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
	}
	.hex input:focus-visible {
		outline: none;
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.hex input[aria-invalid='true'] {
		border-color: var(--tern-danger);
	}
</style>
