import { getContext, setContext } from 'svelte';

/** The colors of dark mode, for clients that support prefers-color-scheme. */
export interface DarkColors {
	/** Behind the email. */
	background: string;
	/** Of sections. */
	surface: string;
	/** Of text and headings. */
	color: string;
	/** Of muted text. */
	muted: string;
	/** Of links, and the background of buttons. */
	accent: string;
	/** Of the text on buttons. */
	accentText: string;
	/** Of dividers. */
	border: string;
	/** Behind code. */
	code: string;
}

export const defaultDark: DarkColors = {
	background: '#111113',
	surface: '#1c1c1f',
	color: '#f4f4f5',
	muted: '#a1a1aa',
	accent: '#fafafa',
	accentText: '#18181b',
	border: '#3f3f46',
	code: '#27272a'
};

/** The light colors that aren't props of Email. */
export const light = {
	surface: '#ffffff',
	muted: '#71717a',
	accentText: '#ffffff',
	border: '#e4e4e7',
	code: '#f4f4f5'
};

export const mono = "ui-monospace,SFMono-Regular,Menlo,Consolas,'Liberation Mono',monospace";

/** What Email passes to the components inside it. */
export interface Theme {
	/** The width the content has, in pixels. */
	width: number;
	color: string;
	accent: string;
	/**
	 * Whether components add the classes that dark mode styles: not
	 * without dark mode, nor inside a Section with a background of its own.
	 */
	dark: boolean;
}

const key = Symbol('tern.email.theme');

export function theme(): Theme {
	return getContext<Theme | undefined>(key) ?? { width: 600, color: '#18181b', accent: '#18181b', dark: false };
}

export function setTheme(t: Theme): void {
	setContext(key, t);
}

/** The class hook for dark mode, when the component uses a theme color. */
export function hook(t: Theme, name: string, themed: boolean): string | undefined {
	return t.dark && themed ? name : undefined;
}

/** Joins style declarations, leaving out empty ones; undefined for none. */
export function css(...parts: (string | false | undefined | null)[]): string | undefined {
	return parts.filter(Boolean).join(';') || undefined;
}

/** A number of pixels as CSS; strings pass through. */
export function px(v: number | string): string {
	return typeof v === 'number' ? `${v}px` : v;
}

/** The left and right padding of a CSS padding value, in pixels. */
export function sides(padding: number | string): number {
	if (typeof padding === 'number') return 2 * padding;
	const n = padding
		.trim()
		.split(/\s+/)
		.map((v) => parseFloat(v) || 0);
	const right = n[1] ?? n[0] ?? 0;
	const left = n[3] ?? right;
	return left + right;
}

/** What Row passes to its columns. */
export interface RowContext {
	columns: number;
	gap: number;
	/** The width of the row, in pixels. */
	width: number;
	/** Gives the next column its place: the index of its first column. */
	take(span: number): number;
}

const rowKey = Symbol('tern.email.row');

export function row(): RowContext {
	return getContext<RowContext | undefined>(rowKey) ?? { columns: 1, gap: 0, width: theme().width, take: () => 0 };
}

export function setRow(r: RowContext): void {
	setContext(rowKey, r);
}

/**
 * Attributes for a cell with a background: bgcolor, which Outlook on
 * Windows reads, isn't among Svelte's attributes of <td>. Unset ones are
 * left out, since a spread writes class="" for an unset class.
 */
export function cell(a: { bgcolor: string; class?: string; style?: string }): Record<string, string> {
	return Object.fromEntries(Object.entries(a).filter(([, v]) => v !== undefined)) as Record<string, string>;
}
