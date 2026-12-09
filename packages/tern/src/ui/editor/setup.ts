// CodeMirror for CodeEditor: loaded in the browser only, when an editor
// mounts, so pages without one load none of it.
import { autocompletion, closeBrackets, closeBracketsKeymap, completionKeymap } from '@codemirror/autocomplete';
import { defaultKeymap, history, historyKeymap, indentWithTab, toggleComment } from '@codemirror/commands';
import { bracketMatching, foldGutter, foldKeymap, HighlightStyle, indentOnInput, indentUnit, syntaxHighlighting } from '@codemirror/language';
import { lintGutter, setDiagnostics, type Diagnostic } from '@codemirror/lint';
import { highlightSelectionMatches, search, searchKeymap } from '@codemirror/search';
import { Compartment, EditorState, type Extension } from '@codemirror/state';
import { drawSelection, EditorView, highlightActiveLine, highlightActiveLineGutter, highlightSpecialChars, keymap, lineNumbers, placeholder as placeholderText } from '@codemirror/view';
import { tags as t } from '@lezer/highlight';
import { loadLanguage } from './languages.js';

/** A problem in the code, by line (from 1) and column (from 1). */
export interface EditorDiagnostic {
	line: number;
	column?: number;
	endLine?: number;
	endColumn?: number;
	message: string;
	severity?: 'error' | 'warning' | 'info';
}

export interface EditorOptions {
	parent: HTMLElement;
	value: string;
	language: string | undefined;
	readonly: boolean;
	lineNumbers: boolean;
	wrap: boolean;
	tabSize: number;
	placeholder: string | undefined;
	/** Attributes for the editable element: its id, label and description. */
	attributes: Record<string, string>;
	phrases: Record<string, string>;
	onchange(value: string): void;
	onblur(): void;
}

// Colors come from the theme's variables, so the editor follows light and
// dark mode, and a theme's own colors, without being rebuilt.
const style = HighlightStyle.define([
	{ tag: [t.comment, t.lineComment, t.blockComment, t.docComment], color: 'var(--tern-code-comment)', fontStyle: 'italic' },
	{ tag: [t.keyword, t.controlKeyword, t.operatorKeyword, t.definitionKeyword, t.moduleKeyword, t.modifier], color: 'var(--tern-code-keyword)' },
	{ tag: [t.string, t.special(t.string), t.regexp, t.character, t.docString], color: 'var(--tern-code-string)' },
	{ tag: [t.number, t.bool, t.null, t.atom, t.unit, t.constant(t.name)], color: 'var(--tern-code-number)' },
	{ tag: [t.function(t.variableName), t.function(t.propertyName), t.macroName], color: 'var(--tern-code-function)' },
	{ tag: [t.typeName, t.className, t.namespace, t.tagName, t.heading], color: 'var(--tern-code-type)' },
	{ tag: [t.propertyName, t.attributeName, t.labelName, t.special(t.variableName)], color: 'var(--tern-code-property)' },
	{ tag: [t.punctuation, t.bracket, t.separator, t.operator, t.meta], color: 'var(--tern-muted)' },
	{ tag: t.heading, fontWeight: '600' },
	{ tag: t.strong, fontWeight: '600' },
	{ tag: t.emphasis, fontStyle: 'italic' },
	{ tag: t.link, textDecoration: 'underline' },
	{ tag: t.invalid, color: 'var(--tern-danger)' }
]);

const theme = EditorView.theme({
	'&': {
		color: 'var(--tern-fg)',
		backgroundColor: 'var(--tern-code-bg)',
		fontSize: '0.8125rem',
		height: '100%'
	},
	'&.cm-focused': { outline: 'none' },
	'.cm-scroller': { fontFamily: 'var(--tern-font-mono)', lineHeight: '1.6' },
	'.cm-content': { padding: '0.625rem 0', caretColor: 'var(--tern-fg)' },
	'.cm-line': { padding: '0 0.75rem' },
	'.cm-cursor, .cm-dropCursor': { borderLeftColor: 'var(--tern-fg)', borderLeftWidth: '2px' },
	'&.cm-focused .cm-selectionBackground, .cm-selectionBackground, .cm-content ::selection': {
		backgroundColor: 'color-mix(in oklch, var(--tern-accent) 28%, transparent)'
	},
	// The line with the cursor stands out only while the editor has focus.
	'.cm-activeLine': { backgroundColor: 'transparent' },
	'&.cm-focused .cm-activeLine': { backgroundColor: 'color-mix(in oklch, var(--tern-fg) 4%, transparent)' },
	'.cm-gutters': {
		backgroundColor: 'var(--tern-code-bg)',
		color: 'var(--tern-muted)',
		border: 'none',
		borderRight: '1px solid var(--tern-border)'
	},
	'.cm-lineNumbers .cm-gutterElement': { padding: '0 0.5rem 0 0.75rem', minWidth: '2ch' },
	'.cm-activeLineGutter': { backgroundColor: 'transparent' },
	'&.cm-focused .cm-activeLineGutter': { color: 'var(--tern-fg)' },
	'.cm-gutter-lint': { width: '0.875rem' },
	'.cm-gutter-lint .cm-gutterElement': { padding: '0 0 0 0.25rem' },
	'.cm-foldGutter .cm-gutterElement': { padding: '0 0.25rem', cursor: 'pointer' },
	'.cm-foldPlaceholder': {
		backgroundColor: 'var(--tern-surface-2)',
		border: '1px solid var(--tern-border)',
		color: 'var(--tern-muted)',
		borderRadius: '4px',
		padding: '0 0.375rem'
	},
	'&.cm-focused .cm-matchingBracket': { backgroundColor: 'color-mix(in oklch, var(--tern-accent) 22%, transparent)', outline: '1px solid var(--tern-border-strong)' },
	'.cm-selectionMatch': { backgroundColor: 'color-mix(in oklch, var(--tern-accent) 14%, transparent)' },
	'.cm-searchMatch': { backgroundColor: 'var(--tern-code-mark)', outline: '1px solid var(--tern-border-strong)' },
	'.cm-searchMatch.cm-searchMatch-selected': { backgroundColor: 'color-mix(in oklch, var(--tern-accent) 35%, transparent)' },
	'.cm-placeholder': { color: 'var(--tern-muted)' },
	'.cm-panels': { backgroundColor: 'var(--tern-surface)', color: 'var(--tern-fg)', fontFamily: 'var(--tern-font)' },
	'.cm-panels.cm-panels-top': { borderBottom: '1px solid var(--tern-border)' },
	'.cm-panels.cm-panels-bottom': { borderTop: '1px solid var(--tern-border)' },
	'.cm-panel.cm-search': { padding: '0.5rem 0.75rem', display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: '0.375rem', fontSize: '0.8125rem' },
	'.cm-panel.cm-search br': { display: 'none' },
	'.cm-panel.cm-search label': { display: 'inline-flex', alignItems: 'center', gap: '0.25rem', fontSize: '0.8125rem', color: 'var(--tern-fg)' },
	'.cm-panel.cm-search [name=close]': { position: 'static', order: 99, marginLeft: 'auto', fontSize: '1rem', color: 'var(--tern-muted)', background: 'none', border: 0, cursor: 'pointer' },
	'.cm-textfield': {
		height: '1.875rem',
		padding: '0 0.5rem',
		font: 'inherit',
		fontSize: '0.8125rem',
		color: 'var(--tern-fg)',
		backgroundColor: 'var(--tern-bg)',
		border: '1px solid var(--tern-border-strong)',
		borderRadius: 'var(--tern-radius-sm)'
	},
	'.cm-textfield:focus-visible': { outline: '2px solid var(--tern-ring)', outlineOffset: '0' },
	'.cm-button': {
		height: '1.875rem',
		padding: '0 0.625rem',
		font: 'inherit',
		fontSize: '0.8125rem',
		color: 'var(--tern-fg)',
		backgroundImage: 'none',
		backgroundColor: 'var(--tern-surface)',
		border: '1px solid var(--tern-border-strong)',
		borderRadius: 'var(--tern-radius-sm)',
		cursor: 'pointer'
	},
	'.cm-button:hover': { backgroundColor: 'var(--tern-surface-2)' },
	'.cm-button:focus-visible, .cm-panel button:focus-visible, .cm-panel input[type=checkbox]:focus-visible': { outline: '2px solid var(--tern-ring)', outlineOffset: '1px' },
	'.cm-tooltip': {
		color: 'var(--tern-fg)',
		backgroundColor: 'var(--tern-surface)',
		border: '1px solid var(--tern-border)',
		borderRadius: 'var(--tern-radius-sm)',
		boxShadow: 'var(--tern-shadow-lg)',
		fontFamily: 'var(--tern-font)'
	},
	'.cm-tooltip-autocomplete > ul > li[aria-selected]': { backgroundColor: 'var(--tern-accent-soft)', color: 'var(--tern-fg)' },
	'.cm-diagnostic': { padding: '0.375rem 0.625rem', fontSize: '0.8125rem' },
	'.cm-diagnostic-error': { borderLeft: '3px solid var(--tern-danger)' },
	'.cm-diagnostic-warning': { borderLeft: '3px solid var(--tern-warning)' },
	'.cm-diagnostic-info': { borderLeft: '3px solid var(--tern-accent)' },
	'.cm-lintRange-error': { backgroundImage: 'none', textDecoration: 'underline wavy var(--tern-danger)', textUnderlineOffset: '3px' },
	'.cm-lintRange-warning': { backgroundImage: 'none', textDecoration: 'underline wavy var(--tern-warning)', textUnderlineOffset: '3px' },
	'.cm-lintRange-info': { backgroundImage: 'none', textDecoration: 'underline dotted var(--tern-accent)', textUnderlineOffset: '3px' },
	'.cm-lint-marker': { width: '0.8em', height: '0.8em' }
});

export interface Editor {
	setValue(value: string): void;
	setLanguage(language: string | undefined): void;
	setReadonly(readonly: boolean): void;
	setDiagnostics(diagnostics: EditorDiagnostic[]): void;
	focus(): void;
	destroy(): void;
}

export async function createEditor(o: EditorOptions): Promise<Editor> {
	const language = new Compartment();
	const editable = new Compartment();
	let lang = o.language;
	let silent = false;

	const extensions: Extension[] = [
		o.lineNumbers ? [lineNumbers(), highlightActiveLineGutter(), foldGutter()] : [],
		lintGutter(),
		highlightSpecialChars(),
		history(),
		drawSelection(),
		indentOnInput(),
		bracketMatching(),
		closeBrackets(),
		autocompletion({ activateOnTyping: false }),
		highlightActiveLine(),
		highlightSelectionMatches(),
		search({ top: true }),
		syntaxHighlighting(style),
		theme,
		o.wrap ? EditorView.lineWrapping : [],
		EditorState.tabSize.of(o.tabSize),
		indentUnit.of(' '.repeat(o.tabSize)),
		EditorState.phrases.of(o.phrases),
		EditorView.contentAttributes.of(o.attributes),
		o.placeholder ? placeholderText(o.placeholder) : [],
		// Tab indents; Escape then Tab, or Ctrl+M (Shift+Alt+M on macOS),
		// moves focus on, so the keyboard isn't trapped (WCAG 2.1.2).
		keymap.of([
			...closeBracketsKeymap,
			...defaultKeymap,
			...searchKeymap,
			...historyKeymap,
			...foldKeymap,
			...completionKeymap,
			{ key: 'Mod-/', run: toggleComment },
			indentWithTab
		]),
		editable.of([EditorState.readOnly.of(o.readonly), EditorView.editable.of(!o.readonly)]),
		language.of(await loadLanguage(lang)),
		EditorView.updateListener.of((u) => {
			if (u.docChanged && !silent) o.onchange(u.state.doc.toString());
		}),
		EditorView.domEventHandlers({ blur: () => o.onblur() })
	];

	const view = new EditorView({ parent: o.parent, state: EditorState.create({ doc: o.value, extensions }) });

	return {
		setValue(value) {
			if (value === view.state.doc.toString()) return;
			silent = true;
			view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: value } });
			silent = false;
		},
		setLanguage(next) {
			if (next === lang) return;
			lang = next;
			void loadLanguage(next).then((ext) => {
				if (lang === next) view.dispatch({ effects: language.reconfigure(ext) });
			});
		},
		setReadonly(readonly) {
			view.dispatch({ effects: editable.reconfigure([EditorState.readOnly.of(readonly), EditorView.editable.of(!readonly)]) });
		},
		setDiagnostics(list) {
			const doc = view.state.doc;
			const pos = (line: number, column: number | undefined, end: boolean) => {
				const l = doc.line(Math.min(Math.max(1, line), doc.lines));
				if (column === undefined) return end ? l.to : l.from;
				return Math.min(l.from + Math.max(0, column - 1), l.to);
			};
			const diagnostics: Diagnostic[] = list.map((d) => {
				const from = pos(d.line, d.column, false);
				let to = pos(d.endLine ?? d.line, d.endColumn, d.endColumn === undefined);
				if (d.column !== undefined && d.endColumn === undefined && d.endLine === undefined) to = Math.min(from + 1, doc.lineAt(from).to);
				return { from, to: Math.max(from, to), message: d.message, severity: d.severity ?? 'error' };
			});
			view.dispatch(setDiagnostics(view.state, diagnostics));
		},
		focus() {
			view.focus();
		},
		destroy() {
			view.destroy();
		}
	};
}
