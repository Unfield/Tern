<script lang="ts" module>
	export interface KeyValue {
		key: string;
		value: string;
	}

	/** Reads KEY=value lines, as in a .env file: comments, export and quotes are handled. */
	export function parseEnv(text: string): KeyValue[] {
		const out: KeyValue[] = [];
		for (let line of text.split(/\r?\n/)) {
			line = line.trim();
			if (!line || line.startsWith('#')) continue;
			if (line.startsWith('export ')) line = line.slice(7).trimStart();
			const eq = line.indexOf('=');
			if (eq <= 0) continue;
			const key = line.slice(0, eq).trim();
			let value = line.slice(eq + 1).trim();
			const q = value[0];
			if ((q === '"' || q === "'") && value.endsWith(q) && value.length >= 2) {
				value = value.slice(1, -1);
				if (q === '"') value = value.replace(/\\n/g, '\n').replace(/\\"/g, '"');
			} else {
				const hash = value.search(/\s#/);
				if (hash >= 0) value = value.slice(0, hash).trimEnd();
			}
			out.push({ key, value });
		}
		return out;
	}
</script>

<script lang="ts">
	import { fromAction } from 'svelte/attachments';
	import { untrack } from 'svelte';
	import { announce } from './announce.js';
	import { tb } from '../runtime/i18n.svelte.js';
	import Button from './Button.svelte';

	type Props = {
		/** The pairs; bind it. */
		value?: KeyValue[];
		/** Posts keys as name_key and values as name_value, which Go reads as two []string in the same order. */
		name?: string;
		/** Labels the group. */
		label: string;
		/** Hides values, with a button to show each one. */
		masked?: boolean;
		/** What a key must look like; environment variable names by default. */
		keyPattern?: RegExp;
		keyPlaceholder?: string;
		valuePlaceholder?: string;
		/** The text of the add button. */
		addLabel?: string;
		disabled?: boolean;
		class?: string;
		onchange?: (value: KeyValue[]) => void;
	};
	let {
		value = $bindable([]),
		name,
		label,
		masked = false,
		keyPattern = /^[A-Za-z_][A-Za-z0-9_]*$/,
		keyPlaceholder = 'KEY',
		valuePlaceholder,
		addLabel,
		disabled = false,
		class: klass = '',
		onchange
	}: Props = $props();
	const uid = $props.id();

	// Rows keep an id so focus and shown values stay with a row when others go.
	let seq = 0;
	type Row = { id: number; key: string; value: string; shown: boolean };
	const toRows = (pairs: KeyValue[]): Row[] => (pairs.length ? pairs : [{ key: '', value: '' }]).map((p) => ({ id: seq++, key: p.key, value: p.value, shown: false }));
	// Set here too, not only in the effect: effects don't run in a server render.
	let rows = $state<Row[]>(untrack(() => toRows(value)));
	let message = $state('');
	let list = $state<HTMLElement>();

	// The value this editor published last, so only a value set from outside replaces the rows.
	// Compared as text: a bound $state hands back a proxy, not the array this assigned.
	let last: string | undefined = untrack(() => JSON.stringify(value));
	$effect.pre(() => {
		const sig = JSON.stringify(value);
		if (sig === last) return;
		last = sig;
		const next = toRows(value);
		untrack(() => (rows = next));
	});

	function publish() {
		const next = rows.filter((r) => r.key !== '' || r.value !== '').map((r) => ({ key: r.key, value: r.value }));
		last = JSON.stringify(next);
		value = next;
		onchange?.(value);
	}

	const counts = $derived(rows.reduce((m, r) => (r.key ? m.set(r.key, (m.get(r.key) ?? 0) + 1) : m), new Map<string, number>()));
	function problem(key: string): string | undefined {
		if (!key) return undefined;
		if (!keyPattern.test(key)) return tb('tern.ui.keyvalue.badKey');
		if ((counts.get(key) ?? 0) > 1) return tb('tern.ui.keyvalue.duplicate');
		return undefined;
	}

	function focusRow(i: number, part: 'key' | 'value' = 'key') {
		queueMicrotask(() => list?.querySelectorAll<HTMLInputElement>(`input[data-part=${part}]`)[i]?.focus());
	}

	function add() {
		rows.push({ id: seq++, key: '', value: '', shown: false });
		focusRow(rows.length - 1);
	}

	function remove(i: number) {
		const key = rows[i]!.key;
		rows.splice(i, 1);
		if (rows.length === 0) rows.push({ id: seq++, key: '', value: '', shown: false });
		message = key ? tb('tern.ui.keyvalue.removed', { key }) : '';
		publish();
		focusRow(Math.min(i, rows.length - 1));
	}

	function onpaste(e: ClipboardEvent, i: number) {
		const text = e.clipboardData?.getData('text') ?? '';
		if (!text.includes('=')) return;
		const pairs = parseEnv(text);
		if (!pairs.length) return;
		e.preventDefault();
		const blank = rows[i]!.key === '' && rows[i]!.value === '';
		const added = pairs.map((p) => ({ id: seq++, key: p.key, value: p.value, shown: false }));
		rows.splice(blank ? i : i + 1, blank ? 1 : 0, ...added);
		message = tb('tern.ui.keyvalue.pasted', { count: pairs.length });
		publish();
	}
</script>

<div class="tern-kv {klass}" role="group" aria-labelledby="tern-kv-{uid}" {@attach fromAction(announce, () => value)}>
	<span id="tern-kv-{uid}" class="label">{label}</span>
	<div class="cols" aria-hidden="true"><span>{tb('tern.ui.keyvalue.key')}</span><span>{tb('tern.ui.keyvalue.value')}</span></div>
	<ul bind:this={list}>
		{#each rows as row, i (row.id)}
			{const err = $derived(problem(row.key))}
			<li>
				<div class="cell">
					<input
						data-part="key"
						class="key"
						aria-label={tb('tern.ui.keyvalue.keyN', { n: i + 1 })}
						aria-invalid={err ? true : undefined}
						aria-describedby={err ? `tern-kv-${uid}-e${row.id}` : undefined}
						placeholder={i === 0 ? keyPlaceholder : undefined}
						autocomplete="off"
						autocapitalize="off"
						spellcheck="false"
						name={name ? `${name}_key` : undefined}
						{disabled}
						bind:value={row.key}
						oninput={publish}
						onpaste={(e) => onpaste(e, i)}
					/>
					{#if err}<span class="err" id="tern-kv-{uid}-e{row.id}">{err}</span>{/if}
				</div>
				<div class="cell value">
					<input
						data-part="value"
						type={masked && !row.shown ? 'password' : 'text'}
						aria-label={tb('tern.ui.keyvalue.valueN', { n: i + 1, key: row.key || i + 1 })}
						placeholder={i === 0 ? valuePlaceholder : undefined}
						autocomplete="off"
						spellcheck="false"
						name={name ? `${name}_value` : undefined}
						{disabled}
						bind:value={row.value}
						oninput={publish}
						onpaste={(e) => onpaste(e, i)}
						onkeydown={(e) => {
							if (e.key === 'Enter') {
								e.preventDefault();
								if (i === rows.length - 1) add();
								else focusRow(i + 1);
							}
						}}
					/>
					{#if masked}
						<button type="button" class="icon" aria-label={tb('tern.ui.keyvalue.show', { n: i + 1 })} aria-pressed={row.shown} {disabled} onclick={() => (row.shown = !row.shown)}>
							<svg viewBox="0 0 16 16" aria-hidden="true">
								<path d="M1.5 8S4 3.5 8 3.5 14.5 8 14.5 8 12 12.5 8 12.5 1.5 8 1.5 8z" /><circle cx="8" cy="8" r="2" />
								{#if row.shown}<path d="M2.5 2.5l11 11" />{/if}
							</svg>
						</button>
					{/if}
				</div>
				<button type="button" class="icon remove" aria-label={tb('tern.ui.keyvalue.remove', { n: i + 1 })} {disabled} onclick={() => remove(i)}>
					<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 4.5h10M6.5 4.5V3h3v1.5M4.5 4.5l.6 8.1a1 1 0 0 0 1 .9h3.8a1 1 0 0 0 1-.9l.6-8.1" /></svg>
				</button>
			</li>
		{/each}
	</ul>
	<div class="foot">
		<Button variant="secondary" size="sm" {disabled} onclick={add}>
			<svg class="plus" viewBox="0 0 16 16" aria-hidden="true"><path d="M8 3.5v9M3.5 8h9" /></svg>
			{addLabel ?? tb('tern.ui.keyvalue.add')}
		</Button>
		<span class="tip">{tb('tern.ui.keyvalue.tip')}</span>
	</div>
	<span class="tern-sr-only" role="status">{message}</span>
</div>

<style>
	.tern-kv {
		display: grid;
		gap: 0.375rem;
	}
	.label {
		font-size: 0.875rem;
		font-weight: 550;
	}
	.cols,
	li {
		display: grid;
		grid-template-columns: minmax(0, 2fr) minmax(0, 3fr) 2rem;
		gap: 0.5rem;
		align-items: start;
	}
	.cols {
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--tern-muted);
		text-transform: uppercase;
		letter-spacing: 0.04em;
	}
	ul {
		display: grid;
		gap: 0.375rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.cell {
		position: relative;
		display: grid;
		gap: 0.2rem;
	}
	input {
		width: 100%;
		box-sizing: border-box;
		height: var(--tern-control-height);
		padding: 0 0.75rem;
		font-family: var(--tern-font-mono);
		font-size: 0.8125rem;
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
		transition:
			border-color var(--tern-duration),
			box-shadow var(--tern-duration);
	}
	.value input {
		padding-right: 2.5rem;
	}
	input::placeholder {
		color: var(--tern-muted);
		opacity: 0.8;
	}
	input:focus-visible {
		outline: none;
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	input[aria-invalid='true'] {
		border-color: var(--tern-danger);
	}
	input:disabled {
		opacity: 0.6;
		background: var(--tern-surface-2);
	}
	.err {
		font-size: 0.75rem;
		color: color-mix(in oklab, var(--tern-danger) 85%, var(--tern-fg));
	}
	.icon {
		display: grid;
		place-items: center;
		width: 2rem;
		height: var(--tern-control-height);
		padding: 0;
		border: 0;
		border-radius: var(--tern-radius-sm);
		background: transparent;
		color: var(--tern-muted);
		cursor: pointer;
	}
	/* Flush inside the field's border: its hover fill neither covers the
	   border nor leaves a strip of the field showing. */
	.value .icon {
		position: absolute;
		top: 1px;
		right: 1px;
		width: 2.25rem;
		height: calc(var(--tern-control-height) - 2px);
		border-radius: 0 calc(var(--tern-radius-sm) - 1px) calc(var(--tern-radius-sm) - 1px) 0;
	}
	.value .icon:focus-visible {
		outline-offset: -2px;
	}
	.icon:hover:not(:disabled) {
		color: var(--tern-fg);
		background: var(--tern-surface-2);
	}
	.remove:hover:not(:disabled) {
		color: color-mix(in oklab, var(--tern-danger) 85%, var(--tern-fg));
	}
	.icon:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 1px;
	}
	.icon svg,
	.plus {
		width: 0.95rem;
		height: 0.95rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.4;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.foot {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem;
		margin-top: 0.25rem;
	}
	.tip {
		font-size: 0.8125rem;
		color: var(--tern-muted);
	}
	@media (pointer: coarse) {
		input {
			font-size: max(16px, 1rem);
		}
	}
</style>
