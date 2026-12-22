<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLInputAttributes } from 'svelte/elements';
	import { listLook } from './list.js';

	type Props = {
		/** What the row is: "Wi-Fi", "Display name", "Sign out". */
		label: string;
		/** A second line under the label. */
		description?: string;
		/** Text at the end: the setting's current value, such as "On" or "English". */
		value?: string;
		/** A link row: it goes there, with a chevron. */
		href?: string;
		/** A button row: runs on a tap, with a chevron unless it is destructive. */
		onclick?: (e: MouseEvent) => void;
		/** A switch row, when bound or set: the row is the switch. */
		checked?: boolean;
		/** Runs when the switch changes. */
		onchange?: (checked: boolean) => void;
		/** A field row, when bound or set: an inline text field after the label. */
		text?: string;
		placeholder?: string;
		/** The field's type, such as "email". */
		type?: HTMLInputAttributes['type'];
		inputmode?: HTMLInputAttributes['inputmode'];
		autocomplete?: HTMLInputAttributes['autocomplete'];
		/** The field's or switch's name in a form. */
		name?: string;
		/** Show the chevron or not; by default links and buttons that aren't destructive have one. */
		chevron?: boolean;
		/** Red, for what deletes or signs out. */
		destructive?: boolean;
		disabled?: boolean;
		/** An icon in a rounded tile before the label, as in iOS Settings; iconColor is the tile's. */
		icon?: Snippet;
		iconColor?: string;
		/** Anything else before the label, such as an Avatar. */
		leading?: Snippet;
		/** Anything at the end, before the chevron, such as a Badge. */
		trailing?: Snippet;
		class?: string;
	};
	let {
		label,
		description,
		value,
		href,
		onclick,
		checked = $bindable(),
		onchange,
		text = $bindable(),
		placeholder,
		type = 'text',
		inputmode,
		autocomplete,
		name,
		chevron,
		destructive = false,
		disabled = false,
		icon,
		iconColor = 'var(--tern-accent)',
		leading,
		trailing,
		class: klass = ''
	}: Props = $props();
	const look = listLook();
	// The switch attribute (Safari's native switch, and Tern Native's): not in Svelte's types yet.
	const switchAttr: Record<string, unknown> = { switch: true };
	const kind = $derived(checked !== undefined ? 'switch' : text !== undefined ? 'field' : href !== undefined ? 'link' : onclick ? 'button' : 'static');
	const showChevron = $derived(look !== 'android' && (chevron ?? ((kind === 'link' || kind === 'button') && !destructive)));
</script>

{#snippet start()}
	{#if icon}<span class="icon" style:background={iconColor} aria-hidden="true">{@render icon()}</span>{/if}
	{#if leading}<span class="leading" aria-hidden="true">{@render leading()}</span>{/if}
{/snippet}

{#snippet end()}
	{#if value}<span class="value">{value}</span>{/if}
	{#if trailing}<span class="trailing">{@render trailing()}</span>{/if}
	{#if showChevron}
		<svg class="chevron" viewBox="0 0 8 14" width="8" height="14" aria-hidden="true"><path d="M1.5 1.5 6.5 7l-5 5.5" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" /></svg>
	{/if}
{/snippet}

{#snippet labels()}
	<span class="labels">
		<span class="label">{label}</span>
		{#if description}<span class="description">{description}</span>{/if}
	</span>
{/snippet}

<li class="tern-list-row {look} {klass}" class:destructive class:disabled>
	{#if kind === 'switch'}
		<label class="row">
			{@render start()}
			<span class="body">
				{@render labels()}
				{@render end()}
				<span class="switch">
					<input type="checkbox" role="switch" {...switchAttr} {name} {disabled} bind:checked onchange={() => onchange?.(!!checked)} />
					<span class="track" aria-hidden="true"><span class="thumb"></span></span>
				</span>
			</span>
		</label>
	{:else if kind === 'field'}
		<label class="row">
			{@render start()}
			<span class="body">
				{@render labels()}
				<input class="field" {type} {name} {placeholder} {inputmode} {autocomplete} {disabled} bind:value={text} />
				{@render end()}
			</span>
		</label>
	{:else if kind === 'link' && !disabled}
		<a class="row" {href}>
			{@render start()}
			<span class="body">{@render labels()}{@render end()}</span>
		</a>
	{:else if kind === 'button' || kind === 'link'}
		<button class="row" type="button" {disabled} aria-disabled={kind === 'link' || undefined} onclick={kind === 'button' ? onclick : undefined}>
			{@render start()}
			<span class="body">{@render labels()}{@render end()}</span>
		</button>
	{:else}
		<div class="row">
			{@render start()}
			<span class="body">{@render labels()}{@render end()}</span>
		</div>
	{/if}
</li>

<style>
	.tern-list-row {
		margin: 0;
		padding: 0;
	}
	.row {
		box-sizing: border-box;
		display: flex;
		align-items: center;
		gap: 0.75rem;
		width: 100%;
		margin: 0;
		padding: 0 0 0 1rem;
		border: 0;
		border-radius: 0;
		background: transparent;
		color: var(--tern-fg);
		font: inherit;
		text-align: start;
		text-decoration: none;
		cursor: default;
	}
	a.row,
	button.row,
	label.row {
		cursor: pointer;
	}
	a.row:active,
	button.row:active:not(:disabled) {
		background: var(--tern-grouped-pressed);
	}
	a.row:focus-visible,
	button.row:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.body {
		display: flex;
		flex: 1;
		align-items: center;
		gap: 0.5rem;
		min-width: 0;
		min-height: 2.75rem;
		padding: 0.5rem 1rem 0.5rem 0;
		box-sizing: border-box;
	}
	/* The hairline between rows starts at the label, past the icon, as on iOS. */
	.tern-list-row:not(:first-child) .body {
		border-top: 0.5px solid var(--tern-grouped-separator);
	}
	.labels {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
	}
	.label {
		line-height: 1.3;
		overflow-wrap: anywhere;
	}
	.description {
		font-size: 0.8125rem;
		line-height: 1.3;
		color: var(--tern-grouped-muted);
	}
	.value {
		flex: none;
		max-width: 55%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--tern-grouped-muted);
	}
	.trailing {
		display: flex;
		flex: none;
		align-items: center;
	}
	.chevron {
		flex: none;
		margin-left: 0.25rem;
		color: var(--tern-grouped-chevron);
	}
	.icon {
		display: inline-grid;
		flex: none;
		place-items: center;
		width: 1.8rem;
		height: 1.8rem;
		border-radius: 0.45rem;
		color: #fff;
	}
	.icon :global(svg) {
		width: 1.15rem;
		height: 1.15rem;
	}
	.leading {
		display: flex;
		flex: none;
		align-items: center;
		padding: 0.5rem 0;
	}
	/* The field fills the row's height, over the row's padding, so that a
	   tap anywhere beside the label lands in it, empty or not. */
	.field {
		flex: 1.4;
		align-self: stretch;
		min-width: 0;
		margin: -0.5rem 0;
		padding: 0.75rem 0;
		border: 0;
		background: transparent;
		color: var(--tern-fg);
		font: inherit;
		text-align: end;
		outline: none;
	}
	.field::placeholder {
		color: var(--tern-grouped-chevron);
	}
	/* A switch drawn as iOS's in a browser, over the real checkbox;
	   natively the checkbox is the platform's own (UISwitch, Switch). */
	.switch {
		position: relative;
		display: inline-flex;
		flex: none;
	}
	.switch input {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		margin: 0;
		opacity: 0;
		cursor: pointer;
	}
	.track {
		display: block;
		width: 3.2rem;
		height: 1.95rem;
		border-radius: 999px;
		background: var(--tern-grouped-separator);
		transition: background-color var(--tern-duration);
	}
	.thumb {
		display: block;
		width: 1.7rem;
		height: 1.7rem;
		margin: 0.125rem;
		border-radius: 50%;
		background: #fff;
		box-shadow: 0 2px 4px oklch(0 0 0 / 0.2);
		transition: transform var(--tern-duration);
	}
	.switch input:checked + .track {
		background: var(--tern-success);
	}
	.switch input:checked + .track .thumb {
		transform: translateX(1.25rem);
	}
	.switch input:focus-visible + .track {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.switch input:disabled {
		cursor: default;
	}
	@media (display-mode: native) {
		.switch input {
			position: static;
			width: 51px;
			height: 31px;
			opacity: 1;
		}
		.track {
			display: none;
		}
	}
	.destructive .label {
		color: var(--tern-grouped-destructive);
	}
	.disabled .labels,
	.disabled .value,
	.disabled .icon,
	.disabled .leading {
		opacity: 0.45;
	}
	.disabled .row {
		cursor: default;
	}
	/* Android: taller rows without lines or chevrons, as Material's lists. */
	.android .body {
		min-height: 3.5rem;
	}
	.android.tern-list-row:not(:first-child) .body {
		border-top: 0;
	}
	.android .icon {
		border-radius: 50%;
	}
</style>
