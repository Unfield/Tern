<script lang="ts">
	import { untrack } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import { parseAnsi } from './ansi.js';
	import { History, isAsyncIterable, isPromise, summarize, toLines, type CommandResult } from './terminal.js';

	type Props = {
		/** Runs a command. Return nothing, lines, or a Promise or async iterable of lines that stream in. */
		oncommand?: (command: string) => CommandResult;
		/** Called on Ctrl+C while a command runs. */
		oncancel?: () => void;
		/** Shown before the input and before each command run; not read out. */
		prompt?: string;
		/** Names the output for screen readers. */
		label?: string;
		/** Shown at the start, such as a greeting. ANSI colors work. */
		lines?: string[];
		/** Earlier commands, for ArrowUp. */
		history?: string[];
		/** The lines kept; older ones are dropped. */
		max?: number;
		height?: string;
		placeholder?: string;
		class?: string;
	};
	let { oncommand, oncancel, prompt = '$', label, lines = [], history = [], max = 5000, height = '20rem', placeholder, class: klass = '' }: Props = $props();

	type Line = { id: number; text: string; cmd?: boolean };
	let next = 0;
	let output = $state<Line[]>(untrack(() => toLines(lines).map((text) => ({ id: next++, text }))));
	let value = $state('');
	let running = $state(false);
	let said = $state('');
	let scroller = $state<HTMLDivElement>();
	let input = $state<HTMLInputElement>();
	let stick = true;
	const past = untrack(() => new History([...history]));

	type Run = { cancelled: boolean; it?: AsyncIterator<string> };
	let run: Run | null = null;

	/** Adds output: a line, several, or text with newlines. */
	export function write(text: string | string[]) {
		const add = toLines(text);
		push(add.map((t) => ({ id: next++, text: t })));
		announce(add);
	}

	/** Empties the output, as Ctrl+L does. */
	export function clear() {
		output = [];
	}

	function push(add: Line[]) {
		const all = [...output, ...add];
		output = all.length > max ? all.slice(all.length - max) : all;
	}

	// New output is read out in batches: once it pauses, or every two
	// seconds while it streams, as its first lines and a count of the rest.
	let pending: string[] = [];
	let timer: ReturnType<typeof setTimeout> | undefined;
	let since = 0;
	let flip = false;
	function announce(add: string[]) {
		if (!pending.length) since = Date.now();
		pending.push(...add);
		clearTimeout(timer);
		timer = setTimeout(flush, Date.now() - since > 2000 ? 0 : 400);
	}
	function flush() {
		const text = summarize(pending, 5, (n) => tb('tern.ui.terminal.more', { n }));
		pending = [];
		if (!text) return;
		// A changed text, so the same output twice is read twice.
		flip = !flip;
		said = flip ? text : `${text} `;
	}

	// Follow new lines unless the user scrolled up.
	$effect(() => {
		void output;
		if (stick && scroller) scroller.scrollTop = scroller.scrollHeight;
	});
	$effect(() => () => clearTimeout(timer));

	async function exec(cmd: string) {
		push([{ id: next++, text: cmd, cmd: true }]);
		past.push(cmd);
		value = '';
		stick = true;
		if (!cmd.trim() || !oncommand) return;
		const token: Run = { cancelled: false };
		try {
			let r: unknown = oncommand(cmd);
			if (isPromise(r)) {
				begin(token);
				r = await r;
				if (token.cancelled) return;
			}
			if (typeof r === 'string' || Array.isArray(r)) write(r as string | string[]);
			else if (isAsyncIterable(r)) {
				begin(token);
				const it = r[Symbol.asyncIterator]();
				token.it = it;
				for (;;) {
					const step = await it.next();
					if (token.cancelled || step.done) break;
					write(String(step.value));
				}
			} else if (r != null && typeof (r as Iterable<string>)[Symbol.iterator] === 'function') write([...(r as Iterable<string>)]);
		} catch (err) {
			if (!token.cancelled) write(`\x1b[31m${err instanceof Error ? err.message : String(err)}\x1b[0m`);
		} finally {
			if (run === token) {
				run = null;
				running = false;
			}
		}
	}

	function begin(token: Run) {
		run = token;
		running = true;
	}

	function cancel() {
		const r = run;
		if (!r) return;
		r.cancelled = true;
		run = null;
		running = false;
		void r.it?.return?.();
		oncancel?.();
		write('^C');
	}

	function onkeydown(e: KeyboardEvent) {
		const el = e.currentTarget as HTMLInputElement;
		if (e.ctrlKey && !e.metaKey && !e.altKey && e.key.toLowerCase() === 'l') {
			clear();
		} else if (e.ctrlKey && !e.metaKey && !e.altKey && e.key.toLowerCase() === 'c') {
			// With text selected, Ctrl+C copies it, as in a shell.
			if (el.selectionStart !== el.selectionEnd) return;
			if (run) cancel();
			else {
				push([{ id: next++, text: `${value}^C`, cmd: true }]);
				value = '';
			}
		} else if (e.key === 'Enter') {
			if (!running && !e.isComposing) void exec(value);
		} else if (e.key === 'ArrowUp' && !running) {
			const prev = past.up(value);
			if (prev === null) return;
			value = prev;
			queueMicrotask(() => el.setSelectionRange(prev.length, prev.length));
		} else if (e.key === 'ArrowDown' && !running) {
			const later = past.down();
			if (later === null) return;
			value = later;
		} else return;
		e.preventDefault();
	}
</script>

<!-- A click anywhere in it, not selecting text, puts the cursor in the input. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div
	class={['tern-terminal', klass, { running }]}
	style:height
	onclick={() => {
		if (window.getSelection()?.isCollapsed !== false) input?.focus();
	}}
>
	<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
	<div
		bind:this={scroller}
		class="out"
		role="log"
		aria-live="off"
		aria-label={label ?? tb('tern.ui.terminal.label')}
		tabindex="0"
		onscroll={() => {
			if (scroller) stick = scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight < 24;
		}}
	>
		{#each output as l (l.id)}
			<div class={['ln', { cmd: l.cmd }]}>
				{#if l.cmd}<span class="p" aria-hidden="true">{prompt}</span>{/if}<span class="text"
					>{#each parseAnsi(l.text) as s, i (i)}{#if s.classes || s.style}<span class={s.classes} style={s.style || undefined}>{s.text}</span
						>{:else}{s.text}{/if}{/each}</span
				>
			</div>
		{/each}
	</div>
	<div class="input">
		<span class="state" role="status">
			{#if running}
				<svg class="spin" viewBox="0 0 16 16" aria-hidden="true"><path d="M8 2.25a5.75 5.75 0 1 0 5.75 5.75" /></svg>
				<span class="tern-sr-only">{tb('tern.ui.terminal.running')}</span>
			{/if}
		</span>
		{#if !running}<span class="p" aria-hidden="true">{prompt}</span>{/if}
		<input
			bind:this={input}
			bind:value
			type="text"
			aria-label={tb('tern.ui.terminal.command')}
			aria-busy={running || undefined}
			readonly={running}
			{placeholder}
			autocomplete="off"
			autocapitalize="off"
			spellcheck="false"
			{onkeydown}
		/>
	</div>
	<div class="tern-sr-only" aria-live="polite" aria-atomic="true">{said}</div>
</div>

<style>
	.tern-terminal {
		display: flex;
		flex-direction: column;
		box-sizing: border-box;
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		background: var(--tern-code-bg);
		font-family: var(--tern-font-mono);
		font-size: 0.8125rem;
		line-height: 1.55;
		color: var(--tern-fg);
		overflow: hidden;
		cursor: text;
	}
	.out {
		flex: 1;
		min-height: 0;
		padding: 0.625rem 0.875rem 0;
		overflow: auto;
		overscroll-behavior: contain;
		position: relative;
	}
	.out:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
		border-radius: var(--tern-radius) var(--tern-radius) 0 0;
	}
	.ln {
		min-height: 1.55em;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}
	.p {
		margin-right: 0.625rem;
		color: var(--tern-muted);
		user-select: none;
	}
	.cmd .text {
		font-weight: 600;
	}
	.input {
		display: flex;
		align-items: center;
		padding: 0.125rem 0.875rem 0.5rem;
	}
	.state {
		display: inline-flex;
		align-items: center;
	}
	.spin {
		flex: none;
		width: 0.875rem;
		height: 0.875rem;
		margin-right: 0.625rem;
		fill: none;
		stroke: var(--tern-accent);
		stroke-width: 1.8;
		stroke-linecap: round;
		animation: tern-terminal-spin 0.8s linear infinite;
	}
	@keyframes tern-terminal-spin {
		to {
			rotate: 360deg;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.spin {
			animation-duration: 2.4s;
		}
	}
	input {
		flex: 1;
		min-width: 0;
		height: 1.75rem;
		padding: 0 0.25rem;
		margin-left: -0.25rem;
		border: 0;
		border-radius: var(--tern-radius-sm);
		background: transparent;
		color: var(--tern-fg);
		font: inherit;
		caret-color: var(--tern-accent);
	}
	input::placeholder {
		color: var(--tern-muted);
	}
	/* The whole terminal shows the input's focus, as a field would. */
	input:focus-visible {
		outline: none;
	}
	.tern-terminal:has(input:focus-visible) {
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.running input {
		color: var(--tern-muted);
	}
	/* ANSI colors, from the theme's code colors so they hold up in both modes. */
	.text :global(.f0),
	.text :global(.f8) {
		color: var(--tern-muted);
	}
	.text :global(.f1),
	.text :global(.f9) {
		color: color-mix(in oklab, var(--tern-danger) 85%, var(--tern-fg));
	}
	.text :global(.f2),
	.text :global(.f10) {
		color: var(--tern-code-string);
	}
	.text :global(.f3),
	.text :global(.f11) {
		color: var(--tern-code-number);
	}
	.text :global(.f4),
	.text :global(.f12) {
		color: var(--tern-code-function);
	}
	.text :global(.f5),
	.text :global(.f13) {
		color: var(--tern-code-keyword);
	}
	.text :global(.f6),
	.text :global(.f14) {
		color: var(--tern-code-type);
	}
	.text :global(.f7),
	.text :global(.f15) {
		color: var(--tern-fg);
	}
	.text :global(.b1),
	.text :global(.b9) {
		background: var(--tern-danger-soft);
	}
	.text :global(.b2),
	.text :global(.b10) {
		background: var(--tern-success-soft);
	}
	.text :global(.b3),
	.text :global(.b11) {
		background: var(--tern-warning-soft);
	}
	.text :global(.b4),
	.text :global(.b6),
	.text :global(.b12),
	.text :global(.b14) {
		background: var(--tern-accent-soft);
	}
	.text :global(.bold) {
		font-weight: 700;
	}
	.text :global(.dim) {
		opacity: 0.7;
	}
	.text :global(.italic) {
		font-style: italic;
	}
	.text :global(.underline) {
		text-decoration: underline;
	}
</style>
