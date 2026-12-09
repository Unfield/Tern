// The languages CodeEditor edits, each loaded on first use so an editor
// for YAML doesn't bring the SQL grammar along.
import type { StreamParser } from '@codemirror/language';
import type { Extension } from '@codemirror/state';

export type EditorLanguage = 'go' | 'js' | 'ts' | 'jsx' | 'tsx' | 'json' | 'yaml' | 'sql' | 'css' | 'html' | 'svelte' | 'markdown' | 'sh' | 'env' | 'toml' | 'dockerfile' | 'text';

const loaders: Record<EditorLanguage, () => Promise<Extension>> = {
	go: async () => (await import('@codemirror/lang-go')).go(),
	js: async () => (await import('@codemirror/lang-javascript')).javascript(),
	jsx: async () => (await import('@codemirror/lang-javascript')).javascript({ jsx: true }),
	ts: async () => (await import('@codemirror/lang-javascript')).javascript({ typescript: true }),
	tsx: async () => (await import('@codemirror/lang-javascript')).javascript({ typescript: true, jsx: true }),
	json: async () => (await import('@codemirror/lang-json')).json(),
	yaml: async () => (await import('@codemirror/lang-yaml')).yaml(),
	sql: async () => (await import('@codemirror/lang-sql')).sql(),
	css: async () => (await import('@codemirror/lang-css')).css(),
	html: async () => (await import('@codemirror/lang-html')).html(),
	// Svelte markup is close enough to HTML for editing.
	svelte: async () => (await import('@codemirror/lang-html')).html(),
	markdown: async () => (await import('@codemirror/lang-markdown')).markdown(),
	sh: async () => legacy((await import('@codemirror/legacy-modes/mode/shell')).shell),
	env: async () => legacy((await import('@codemirror/legacy-modes/mode/properties')).properties),
	toml: async () => legacy((await import('@codemirror/legacy-modes/mode/toml')).toml),
	dockerfile: async () => legacy((await import('@codemirror/legacy-modes/mode/dockerfile')).dockerFile),
	text: async () => []
};

async function legacy(mode: StreamParser<unknown>): Promise<Extension> {
	const { StreamLanguage } = await import('@codemirror/language');
	return StreamLanguage.define(mode);
}

const names: Record<string, EditorLanguage> = {
	golang: 'go',
	javascript: 'js',
	mjs: 'js',
	cjs: 'js',
	typescript: 'ts',
	yml: 'yaml',
	bash: 'sh',
	shell: 'sh',
	zsh: 'sh',
	dotenv: 'env',
	properties: 'env',
	ini: 'env',
	md: 'markdown',
	htm: 'html',
	plain: 'text',
	plaintext: 'text'
};

/** The language a name stands for, such as yml for yaml; text for names it doesn't know. */
export function editorLanguage(name: string | undefined): EditorLanguage {
	const n = (name ?? 'text').toLowerCase();
	if (n in loaders) return n as EditorLanguage;
	return names[n] ?? 'text';
}

/** Loads a language's grammar. */
export function loadLanguage(name: string | undefined): Promise<Extension> {
	return loaders[editorLanguage(name)]();
}
