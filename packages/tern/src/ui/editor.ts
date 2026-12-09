// @ternkit/tern/ui/editor: CodeEditor, apart from the rest of Tern UI so
// that only apps that edit code bundle CodeMirror (ADR 0032).
export { default as CodeEditor } from './CodeEditor.svelte';
export type { EditorDiagnostic } from './editor/setup.js';
export { editorLanguage, type EditorLanguage } from './editor/languages.js';
