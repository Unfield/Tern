<script lang="ts">
	import { fromAction } from 'svelte/attachments';
	import { tb } from '../runtime/i18n.svelte.js';
	import { announce } from './announce.js';
	import { getField } from './field.js';
	import type { ControlSize } from './size.js';

	type Props = {
		/** The rating, 0 for none; bind it. With half, it can be 3.5. */
		value?: number;
		/** How many stars. */
		max?: number;
		/** Half stars: a value can end in .5. A tap on the star already chosen takes half a star off; arrow keys step by halves. */
		half?: boolean;
		/** Shows the value without letting it change, read as "Rated 4 out of 5". */
		readonly?: boolean;
		/** Names the group of stars for screen readers when it isn't in a Field. */
		label?: string;
		/** Posts the rating under this name: an integer, or with half a number such as 3.5. */
		name?: string;
		required?: boolean;
		disabled?: boolean;
		/** The stars' size: 16, 20 or 28 pixels. */
		size?: ControlSize;
		class?: string;
		onchange?: (value: number) => void;
	};
	const field = getField();
	let { value = $bindable(0), max = 5, half = false, readonly = false, label, name: nameProp, required = false, disabled = false, size = 'md', class: klass = '', onchange }: Props = $props();

	const uid = $props.id();
	const name = $derived(nameProp ?? field?.name ?? `tern-rating-${uid}`);
	const off = $derived(disabled || !!field?.disabled);
	let hover = $state<number | null>(null);
	const shown = $derived(hover ?? value ?? 0);
	const stars = $derived(Array.from({ length: Math.max(1, Math.round(max)) }, (_, i) => i + 1));
	const fill = (n: number) => Math.min(1, Math.max(0, shown - (n - 1)));
	const words = (v: number) => tb('tern.ui.rating.stars', { n: v });
	const read = $derived(tb('tern.ui.rating.rated', { n: Math.round((value ?? 0) * 10) / 10, max: stars.length }));

	function pick(v: number) {
		if (off || readonly || v === value) return;
		value = v;
		hover = null;
		onchange?.(v);
	}
	// What a tap on star n picks: n, or with half stars n - 0.5 once n is chosen.
	const next = (n: number) => (half && value === n ? n - 0.5 : n);
</script>

{#snippet star(n: number)}
	<span class="art">
		<svg class="empty" aria-hidden="true" viewBox="0 0 24 24"><path d="M12 2.8l2.83 5.73 6.32.92-4.57 4.46 1.08 6.3L12 17.23l-5.66 2.98 1.08-6.3L2.85 9.45l6.32-.92z" /></svg>
		<span class="full" style:width="{fill(n) * 100}%" aria-hidden="true">
			<svg viewBox="0 0 24 24"><path d="M12 2.8l2.83 5.73 6.32.92-4.57 4.46 1.08 6.3L12 17.23l-5.66 2.98 1.08-6.3L2.85 9.45l6.32-.92z" /></svg>
		</span>
	</span>
{/snippet}

{#if readonly}
	<span class="tern-rating readonly size-{size} {klass}" role="img" aria-label={read}>
		{#each stars as n (n)}<span class="star">{@render star(n)}</span>{/each}
	</span>
{:else}
	<!-- svelte-ignore a11y_interactive_supports_focus (the radios inside take focus) -->
	<div
		class={['tern-rating', `size-${size}`, klass, { disabled: off }]}
		role="radiogroup"
		aria-label={field ? undefined : (label ?? tb('tern.ui.rating.label'))}
		aria-labelledby={field?.labelId}
		aria-describedby={field?.describedBy}
		aria-required={required || field?.required || undefined}
		id={field?.id}
		onpointerleave={() => (hover = null)}
		{@attach fromAction(announce, () => value)}
	>
		{#each stars as n (n)}
			<span class="star">
				{@render star(n)}
				<!-- One target per star, at least 24px: the radio a tap picks is on top. -->
				<label class="hit" onpointerenter={() => !off && (hover = next(n))}>
					{#each half ? [n - 0.5, n] : [n] as v (v)}
						<input
							type="radio"
							class={{ top: v === next(n) }}
							{name}
							value={v}
							checked={value === v}
							disabled={off}
							required={required || field?.required}
							aria-label={words(v)}
							onchange={() => pick(v)}
						/>
					{/each}
				</label>
			</span>
		{/each}
	</div>
{/if}

<style>
	.tern-rating {
		--star: 20px;
		display: inline-flex;
		gap: 0;
		vertical-align: middle;
		color: var(--tern-warning);
	}
	.size-sm {
		--star: 16px;
	}
	.size-lg {
		--star: 28px;
		gap: 4px;
	}
	/* A star's cell is at least 24px, a target a finger can hit; the star sits in its middle. */
	.star {
		position: relative;
		display: grid;
		place-items: center;
		width: max(24px, var(--star));
		height: max(24px, var(--star));
	}
	.art {
		position: relative;
		display: block;
		width: var(--star);
		height: var(--star);
	}
	.readonly .star {
		width: var(--star);
		height: var(--star);
	}
	.readonly {
		gap: 2px;
	}
	svg {
		display: block;
		width: var(--star);
		height: var(--star);
	}
	.empty path {
		fill: transparent;
		stroke: var(--tern-border-strong);
		stroke-width: 1.5;
		stroke-linejoin: round;
	}
	.full {
		position: absolute;
		top: 0;
		left: 0;
		height: var(--star);
		overflow: hidden;
	}
	.full path {
		fill: currentColor;
		stroke: currentColor;
		stroke-width: 1.5;
		stroke-linejoin: round;
	}
	.hit {
		position: absolute;
		top: 0;
		bottom: 0;
		left: 0;
		right: 0;
		cursor: pointer;
	}
	input {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		margin: 0;
		opacity: 0;
		cursor: inherit;
		pointer-events: none;
		/* The star around it shows the focus. */
		outline: none;
	}
	input.top {
		z-index: 1;
		pointer-events: auto;
	}
	.star:has(input:focus-visible) {
		border-radius: 4px;
		outline: 2px solid var(--tern-ring);
		outline-offset: 1px;
	}
	.disabled {
		opacity: 0.5;
	}
	.disabled .hit {
		cursor: not-allowed;
	}
</style>
