<script lang="ts">
	import { fromAction } from 'svelte/attachments';
	import { untrack } from 'svelte';
	import { native } from '../device/index.js';
	import { tb } from '../runtime/i18n.svelte.js';
	import { announce } from './announce.js';
	import { highlight, type Language } from './code.js';
	import type { Editor, EditorDiagnostic } from './editor/setup.js';
	import { editorLanguage } from './editor/languages.js';
	import { getField } from './field.js';

	type Props = {
		/** The code; bind it. */
		value?: string;
		/** go, js, ts, jsx, tsx, json, yaml, sql, css, html, svelte, markdown, sh, env, toml, dockerfile or text. */
		language?: string;
		/** Names the editor when it isn't in a Field. */
		label?: string;
		/** Posts the code under this name; a Field gives it its own. */
		name?: string;
		/** How many lines it shows before it scrolls. People can drag it taller. */
		rows?: number;
		lineNumbers?: boolean;
		/** Wraps long lines instead of scrolling sideways. */
		wrap?: boolean;
		tabSize?: number;
		readonly?: boolean;
		disabled?: boolean;
		required?: boolean;
		placeholder?: string;
		/** Problems to mark, by line and column from 1, such as a server's validation errors. */
		diagnostics?: EditorDiagnostic[];
		onchange?: (value: string) => void;
		class?: string;
	};
	const field = getField();
	let {
		value = $bindable(field?.value ?? ''),
		language = 'text',
		label,
		name,
		rows = 12,
		lineNumbers = true,
		wrap = false,
		tabSize = 2,
		readonly = false,
		disabled = false,
		required = false,
		placeholder,
		diagnostics = [],
		onchange,
		class: klass = ''
	}: Props = $props();

	const uid = $props.id();
	const id = $derived(field?.id ?? `tern-editor-${uid}`);
	const hint = `tern-editor-${uid}-hint`;
	const off = $derived(disabled || !!field?.disabled);
	const describedBy = $derived([field?.describedBy, hint].filter(Boolean).join(' '));
	const invalid = $derived(!!field?.invalid || diagnostics.some((d) => (d.severity ?? 'error') === 'error'));

	// The code highlighted by Tern's own highlighter, shown until
	// CodeMirror has loaded; it knows fewer languages, which show plain.
	const known: Record<string, Language> = { go: 'go', js: 'js', jsx: 'js', ts: 'ts', tsx: 'ts', json: 'json', yaml: 'yaml', sql: 'sql', css: 'css', html: 'html', svelte: 'svelte', sh: 'sh' };
	const lines = $derived(highlight(value, known[editorLanguage(language)] ?? 'text'));

	let host = $state<HTMLElement>();
	let editor = $state<Editor>();
	// Tern Native has no DOM for CodeMirror: the textarea, a native text
	// view, is the editor there, as when CodeMirror fails to load.
	let failed = $state(native);
	const ready = $derived(!!editor);

	const phrases = (): Record<string, string> => {
		const p = (key: string) => tb(`tern.ui.editor.${key}`);
		return {
			Find: p('find'),
			Replace: p('replace'),
			next: p('next'),
			previous: p('previous'),
			all: p('all'),
			'match case': p('matchCase'),
			regexp: p('regexp'),
			'by word': p('byWord'),
			replace: p('replaceOne'),
			'replace all': p('replaceAll'),
			close: p('close'),
			'current match': p('currentMatch'),
			'on line': p('onLine'),
			'replaced $ matches': p('replacedMatches'),
			'replaced match on line $': p('replacedMatch'),
			'Go to line': p('goToLine'),
			go: p('go'),
			'Selection deleted': p('selectionDeleted'),
			'Folded lines': p('folded'),
			'Unfolded lines': p('unfolded'),
			'Fold line': p('foldLine'),
			'Unfold line': p('unfoldLine'),
			'folded code': p('foldedCode'),
			unfold: p('unfold'),
			to: p('to'),
			'Control character': p('controlCharacter'),
			Diagnostics: p('diagnostics'),
			'No diagnostics': p('noDiagnostics'),
			Completions: p('completions')
		};
	};

	$effect(() => {
		if (import.meta.env.SSR || !host || native) return;
		const parent = host;
		let cancelled = false;
		let made: Editor | undefined;
		const o = untrack(() => ({
			value,
			language,
			readonly: readonly || off,
			attributes: {
				id,
				'aria-label': label ?? '',
				'aria-labelledby': field && !label ? field.labelId : '',
				'aria-describedby': describedBy,
				'aria-required': String(required || !!field?.required)
			}
		}));
		for (const [k, v] of Object.entries(o.attributes)) if (!v) delete o.attributes[k as keyof typeof o.attributes];
		import('./editor/setup.js')
			.then((m) =>
				m.createEditor({
					parent,
					value: o.value,
					language: o.language,
					readonly: o.readonly,
					lineNumbers,
					wrap,
					tabSize,
					placeholder,
					attributes: o.attributes,
					phrases: phrases(),
					onchange(next) {
						value = next;
						onchange?.(next);
					},
					onblur() {}
				})
			)
			.then((e) => {
				if (cancelled) return e.destroy();
				made = e;
				editor = e;
				// The label now focuses CodeMirror's editable element, which has the id.
				field?.custom();
			})
			.catch(() => {
				if (!cancelled) failed = true;
			});
		return () => {
			cancelled = true;
			made?.destroy();
			editor = undefined;
		};
	});

	$effect(() => editor?.setValue(value));
	$effect(() => editor?.setLanguage(language));
	$effect(() => editor?.setReadonly(readonly || off));
	$effect(() => editor?.setDiagnostics(diagnostics));
</script>

<div class={['tern-code-editor', klass, { ready, failed, off, invalid }]} style:--rows={rows}>
	<!-- Posts the code, and is the editor itself until CodeMirror loads, or without JavaScript. -->
	<textarea
		id={ready ? undefined : id}
		name={name ?? field?.name}
		aria-label={field ? undefined : label}
		aria-describedby={field?.describedBy}
		aria-invalid={invalid || undefined}
		required={!ready && (required || field?.required)}
		disabled={off}
		{readonly}
		{placeholder}
		spellcheck="false"
		autocomplete="off"
		autocapitalize="off"
		wrap={wrap ? 'soft' : 'off'}
		hidden={ready}
		bind:value
		{@attach fromAction(announce, () => value)}
	></textarea>
	{#if !ready}
		<pre class="static" aria-hidden="true"><code
				>{#each lines as line, i (i)}<span class="line"
						>{#if lineNumbers}<span class="n">{i + 1}</span>{/if}<span class="text"
							>{#each line as t, j (j)}{#if t.kind === 'plain'}{t.text}{:else}<span class="t-{t.kind}">{t.text}</span>{/if}{/each}{'\n'}</span
						></span
					>{/each}</code
			></pre>
	{/if}
	<div class="cm" bind:this={host}></div>
	<span id={hint} class="tern-sr-only">{tb('tern.ui.editor.tabHint')}</span>
	{#if diagnostics.length}
		<ul class="tern-sr-only">
			{#each diagnostics as d, i (i)}<li>{tb('tern.ui.editor.problem', { line: d.line, message: d.message })}</li>{/each}
		</ul>
	{/if}
</div>

<style>
	.tern-code-editor {
		position: relative;
		display: grid;
		height: calc(var(--rows) * 1.6 * 0.8125rem + 1.25rem + 2px);
		min-height: 5rem;
		box-sizing: border-box;
		overflow: hidden;
		resize: vertical;
		background: var(--tern-code-bg);
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-radius-sm);
		transition:
			border-color var(--tern-duration),
			box-shadow var(--tern-duration);
	}
	.tern-code-editor:focus-within {
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	.tern-code-editor.invalid {
		border-color: var(--tern-danger);
	}
	.tern-code-editor.off {
		opacity: 0.6;
	}
	textarea,
	.static,
	.cm {
		grid-area: 1 / 1;
		min-height: 0;
	}
	textarea {
		width: 100%;
		height: 100%;
		box-sizing: border-box;
		margin: 0;
		padding: 0.625rem 0.75rem;
		border: 0;
		background: transparent;
		color: var(--tern-fg);
		font-family: var(--tern-font-mono);
		font-size: 0.8125rem;
		line-height: 1.6;
		tab-size: 2;
		resize: none;
		outline: none;
	}
	textarea[hidden],
	.static,
	.cm {
		display: none;
	}
	.ready .cm {
		display: block;
		overflow: hidden;
	}
	.cm > :global(.cm-editor) {
		height: 100%;
	}
	/* With scripting on, the highlighted code shows until CodeMirror takes
	   over; without it, or if CodeMirror fails to load, the textarea edits. */
	@media (scripting: enabled) {
		.tern-code-editor:not(.ready, .failed) textarea {
			display: none;
		}
		.tern-code-editor:not(.ready, .failed) .static {
			display: block;
		}
	}
	.static {
		margin: 0;
		padding: 0.625rem 0;
		overflow: auto;
		color: var(--tern-fg);
		font-family: var(--tern-font-mono);
		font-size: 0.8125rem;
		line-height: 1.6;
		position: relative;
	}
	.line {
		display: flex;
	}
	.n {
		flex: none;
		min-width: 2ch;
		padding: 0 0.5rem 0 0.75rem;
		margin-right: calc(0.25rem + 1.3em);
		color: var(--tern-muted);
		text-align: right;
		user-select: none;
	}
	.text {
		padding: 0 0.75rem;
		white-space: pre;
	}
	.t-comment {
		color: var(--tern-code-comment);
		font-style: italic;
	}
	.t-string {
		color: var(--tern-code-string);
	}
	.t-number,
	.t-literal {
		color: var(--tern-code-number);
	}
	.t-keyword {
		color: var(--tern-code-keyword);
	}
	.t-function {
		color: var(--tern-code-function);
	}
	.t-type,
	.t-tag {
		color: var(--tern-code-type);
	}
	.t-attr,
	.t-property,
	.t-variable {
		color: var(--tern-code-property);
	}
	.t-punct {
		color: var(--tern-muted);
	}
	/* iOS zooms into a field under 16px on focus, and stays zoomed. */
	@media (pointer: coarse) {
		textarea,
		.cm > :global(.cm-editor) {
			font-size: max(16px, 1rem);
		}
	}
</style>
