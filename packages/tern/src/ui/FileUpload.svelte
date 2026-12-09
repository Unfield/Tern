<script lang="ts" module>
	/** A size in bytes for people: 830 B, 12 KB, 4.2 MB. */
	export function formatBytes(n: number): string {
		if (n < 1024) return `${n} B`;
		const units = ['KB', 'MB', 'GB', 'TB'];
		let v = n / 1024;
		let u = 0;
		while (v >= 1024 && u < units.length - 1) {
			v /= 1024;
			u++;
		}
		return `${v < 10 ? v.toFixed(1).replace(/\.0$/, '') : Math.round(v)} ${units[u]}`;
	}
</script>

<script lang="ts">
	import { tb } from '../runtime/i18n.svelte.js';
	import { getField } from './field.js';

	type Props = {
		/** Posts the files under this name, for storage.Receive in Go. */
		name?: string;
		/** Labels it when it isn't in a Field. */
		label?: string;
		/** File types, as the input's accept: 'image/*,.pdf'. */
		accept?: string;
		multiple?: boolean;
		/** The largest file it takes, in bytes. Check it in Go as well. */
		maxSize?: number;
		/** The most files it takes, with multiple. */
		maxFiles?: number;
		/** The text in the drop zone. */
		prompt?: string;
		/** A line under it, such as the types and size it takes. */
		hint?: string;
		/** The chosen files; bind it. */
		files?: File[];
		disabled?: boolean;
		class?: string;
		onchange?: (files: File[]) => void;
	};
	const field = getField();
	let {
		name: nameProp,
		label,
		accept,
		multiple = false,
		maxSize,
		maxFiles,
		prompt,
		hint,
		files = $bindable([]),
		disabled = false,
		class: klass = '',
		onchange
	}: Props = $props();
	const name = $derived(nameProp ?? field?.name);
	const off = $derived(disabled || (field?.disabled ?? false));
	const uid = $props.id();

	let input = $state<HTMLInputElement>();
	let over = $state(false);
	let errors = $state<string[]>([]);
	let message = $state('');
	const previews = new Map<File, string>();

	function accepts(f: File): boolean {
		if (!accept) return true;
		return accept.split(',').some((a) => {
			a = a.trim().toLowerCase();
			if (a.startsWith('.')) return f.name.toLowerCase().endsWith(a);
			if (a.endsWith('/*')) return f.type.startsWith(a.slice(0, -1));
			return f.type === a;
		});
	}

	function sync(next: File[]) {
		if (input) {
			const dt = new DataTransfer();
			for (const f of next) dt.items.add(f);
			input.files = dt.files;
		}
		for (const [f, url] of previews) {
			if (!next.includes(f)) {
				URL.revokeObjectURL(url);
				previews.delete(f);
			}
		}
		files = next;
		onchange?.(next);
	}

	function take(chosen: File[]) {
		const problems: string[] = [];
		let next = multiple ? [...files] : [];
		for (const f of chosen) {
			if (!accepts(f)) problems.push(tb('tern.ui.upload.wrongType', { name: f.name }));
			else if (maxSize !== undefined && f.size > maxSize) problems.push(tb('tern.ui.upload.tooLarge', { name: f.name, size: formatBytes(maxSize) }));
			else if (next.some((g) => g.name === f.name && g.size === f.size)) continue;
			else next.push(f);
		}
		if (!multiple) next = next.slice(-1);
		if (maxFiles !== undefined && next.length > maxFiles) {
			problems.push(tb('tern.ui.upload.tooMany', { count: maxFiles }));
			next = next.slice(0, maxFiles);
		}
		errors = problems;
		message = problems.length ? problems.join(' ') : tb('tern.ui.upload.chosen', { count: next.length });
		sync(next);
	}

	function remove(f: File) {
		sync(files.filter((g) => g !== f));
		errors = [];
		message = tb('tern.ui.upload.removed', { name: f.name });
		input?.focus();
	}

	function preview(f: File): string | undefined {
		if (!f.type.startsWith('image/')) return undefined;
		let url = previews.get(f);
		if (!url) {
			url = URL.createObjectURL(f);
			previews.set(f, url);
		}
		return url;
	}

	$effect(() => () => {
		for (const url of previews.values()) URL.revokeObjectURL(url);
	});

	const describedBy = $derived([field?.describedBy, `tern-upload-${uid}-hint`, errors.length ? `tern-upload-${uid}-errors` : ''].filter(Boolean).join(' '));
</script>

<div class="tern-upload {klass}">
	<div class="zone" class:over class:disabled={off} class:invalid={field?.invalid || errors.length > 0}>
		<!-- The real input covers the zone: clicks and drops reach it without JavaScript too. -->
		<input
			bind:this={input}
			type="file"
			id={field?.id}
			{name}
			{accept}
			{multiple}
			disabled={off}
			required={field?.required && files.length === 0}
			aria-label={field ? undefined : (label ?? prompt ?? tb(multiple ? 'tern.ui.upload.promptMany' : 'tern.ui.upload.prompt'))}
			aria-describedby={describedBy}
			aria-invalid={field?.invalid || errors.length > 0 || undefined}
			onchange={(e) => {
				// The input holds what was just picked; keep the earlier files too.
				const picked = Array.from(e.currentTarget.files ?? []);
				if (picked.length) take(picked);
				else sync(files);
			}}
			ondragenter={() => (over = true)}
			ondragleave={() => (over = false)}
			ondrop={(e) => {
				over = false;
				const dropped = Array.from(e.dataTransfer?.files ?? []);
				if (!dropped.length) return;
				e.preventDefault();
				take(dropped);
			}}
		/>
		<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 15V4m0 0L7.5 8.5M12 4l4.5 4.5M5 14v3.5A2.5 2.5 0 0 0 7.5 20h9a2.5 2.5 0 0 0 2.5-2.5V14" /></svg>
		<span class="prompt" aria-hidden="true">{prompt ?? tb(multiple ? 'tern.ui.upload.promptMany' : 'tern.ui.upload.prompt')}</span>
		<span class="hint" id="tern-upload-{uid}-hint">{hint ?? ''}</span>
	</div>
	{#if errors.length}
		<ul class="errors" id="tern-upload-{uid}-errors">
			{#each errors as e, i (i)}<li>{e}</li>{/each}
		</ul>
	{/if}
	{#if files.length}
		<ul class="files" aria-label={tb('tern.ui.upload.list')}>
			{#each files as f (f)}
				{@const url = preview(f)}
				<li>
					{#if url}
						<img src={url} alt="" />
					{:else}
						<svg class="doc" viewBox="0 0 24 24" aria-hidden="true"><path d="M14 3.5H7.5a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h9a2 2 0 0 0 2-2V8M14 3.5 18.5 8M14 3.5V8h4.5" /></svg>
					{/if}
					<span class="name">{f.name}</span>
					<span class="size">{formatBytes(f.size)}</span>
					{#if !off}
						<button type="button" aria-label={tb('tern.ui.upload.remove', { name: f.name })} onclick={() => remove(f)}>
							<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M4.5 4.5l7 7m0-7l-7 7" /></svg>
						</button>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
	<span class="tern-sr-only" role="status">{message}</span>
</div>

<style>
	.tern-upload {
		display: grid;
		gap: 0.5rem;
	}
	.zone {
		position: relative;
		display: grid;
		justify-items: center;
		gap: 0.25rem;
		padding: 1.5rem 1rem;
		border: 1.5px dashed var(--tern-border-strong);
		border-radius: var(--tern-radius);
		background: var(--tern-surface);
		text-align: center;
		transition:
			border-color var(--tern-duration),
			background-color var(--tern-duration),
			box-shadow var(--tern-duration);
	}
	.zone:hover:not(.disabled),
	.over {
		border-color: var(--tern-accent);
		background: var(--tern-accent-soft);
	}
	.zone:focus-within {
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.invalid {
		border-color: var(--tern-danger);
	}
	.disabled {
		opacity: 0.6;
		background: var(--tern-surface-2);
	}
	input {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		opacity: 0;
		cursor: pointer;
	}
	input:disabled {
		cursor: not-allowed;
	}
	.zone > svg {
		width: 1.75rem;
		height: 1.75rem;
		margin-bottom: 0.25rem;
		fill: none;
		stroke: var(--tern-accent);
		stroke-width: 1.5;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.prompt {
		font-size: 0.875rem;
		font-weight: 600;
	}
	.hint {
		font-size: 0.8125rem;
		color: var(--tern-muted);
	}
	.hint:empty {
		display: none;
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.errors {
		font-size: 0.8125rem;
		color: color-mix(in oklch, var(--tern-danger) 85%, var(--tern-fg));
	}
	.files {
		display: grid;
		gap: 0.375rem;
	}
	.files li {
		display: flex;
		align-items: center;
		gap: 0.625rem;
		padding: 0.375rem 0.375rem 0.375rem 0.5rem;
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius-sm);
		background: var(--tern-surface);
		font-size: 0.875rem;
	}
	img,
	.doc {
		flex: none;
		width: 2rem;
		height: 2rem;
		border-radius: 5px;
		object-fit: cover;
		background: var(--tern-surface-2);
	}
	.doc {
		padding: 0.3rem;
		box-sizing: border-box;
		fill: none;
		stroke: var(--tern-muted);
		stroke-width: 1.5;
		stroke-linejoin: round;
	}
	.name {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: 550;
	}
	.size {
		color: var(--tern-muted);
		font-size: 0.8125rem;
		font-variant-numeric: tabular-nums;
	}
	.files button {
		display: grid;
		place-items: center;
		width: 1.75rem;
		height: 1.75rem;
		padding: 0;
		border: 0;
		border-radius: var(--tern-radius-sm);
		background: transparent;
		color: var(--tern-muted);
		cursor: pointer;
	}
	.files button:hover {
		background: var(--tern-surface-2);
		color: var(--tern-fg);
	}
	.files button:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 1px;
	}
	.files button svg {
		width: 0.875rem;
		height: 0.875rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.6;
		stroke-linecap: round;
	}
</style>
