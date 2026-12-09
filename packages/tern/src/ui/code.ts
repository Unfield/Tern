// Highlighting for CodeBlock: a small scanner per language that marks
// comments, strings, numbers, keywords and names (ADR 0031). It reads the
// text once, character by character, so it is cheap in a server render.

export type TokenKind = 'comment' | 'string' | 'number' | 'keyword' | 'literal' | 'function' | 'type' | 'tag' | 'attr' | 'property' | 'variable' | 'punct' | 'plain';

export interface Token {
	kind: TokenKind;
	text: string;
}

export type Language = 'go' | 'js' | 'ts' | 'json' | 'yaml' | 'sh' | 'sql' | 'html' | 'svelte' | 'css' | 'text';

interface Grammar {
	line?: string[];
	block?: [string, string][];
	quotes: string;
	/** Quotes whose strings may span lines. */
	multiline?: string;
	keywords: Set<string>;
	literals: Set<string>;
	/** Words are matched without regard to case. */
	nocase?: boolean;
	/** Capitalized names are types. */
	types?: boolean;
	/** $NAME and ${NAME} are variables. */
	vars?: boolean;
	/** A name or string before a colon is a property. */
	keys?: boolean;
	/** Characters that may appear in a name, after the first. */
	nameChars?: string;
}

const words = (s: string) => new Set(s.split(' '));

const jsKeywords =
	'abstract as async await break case catch class const continue debugger declare default delete do else enum export extends finally for from function get if implements import in infer instanceof interface keyof let namespace new of private protected public readonly return satisfies set static super switch this throw try type typeof var void while with yield';

const js: Grammar = {
	line: ['//'],
	block: [['/*', '*/']],
	quotes: '"\'`',
	multiline: '`',
	keywords: words(jsKeywords),
	literals: words('true false null undefined NaN Infinity'),
	types: true,
	nameChars: '$'
};
const css: Grammar = { block: [['/*', '*/']], quotes: '"\'', keywords: new Set(), literals: new Set(), keys: true, nameChars: '-' };
const yaml: Grammar = { line: ['#'], quotes: '"\'', keywords: new Set(), literals: words('true false null yes no on off ~'), keys: true, nameChars: '-.' };

const grammars: Record<string, Grammar | undefined> = {
	go: {
		line: ['//'],
		block: [['/*', '*/']],
		quotes: '"\'`',
		multiline: '`',
		keywords: words('break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var'),
		literals: words('true false nil iota'),
		types: true
	},
	js,
	ts: js,
	json: { quotes: '"', keywords: new Set(), literals: words('true false null'), keys: true },
	yaml,
	sh: {
		line: ['#'],
		quotes: '"\'',
		multiline: '"\'',
		keywords: words('if then else elif fi for while until do done case esac in function return export local set unset source exit'),
		literals: words('true false'),
		vars: true,
		nameChars: '-.'
	},
	sql: {
		line: ['--'],
		block: [['/*', '*/']],
		quotes: "'\"",
		keywords: words(
			'add all alter and as asc begin between by case check column commit constraint create cross default delete desc distinct drop else end exists foreign from full group having if in index inner insert into is join key left like limit not null offset on or order outer primary references returning right rollback select set table then union unique update using values view when where with'
		),
		literals: words('true false null'),
		nocase: true
	},
	css
};
const aliases: Record<string, string> = {
	golang: 'go',
	javascript: 'js',
	jsx: 'js',
	mjs: 'js',
	typescript: 'ts',
	tsx: 'ts',
	yml: 'yaml',
	bash: 'sh',
	shell: 'sh',
	zsh: 'sh',
	console: 'sh',
	env: 'sh',
	postgres: 'sql',
	sqlite: 'sql',
	xml: 'html',
	svg: 'html'
};

const isDigit = (c: string) => c >= '0' && c <= '9';
const isNameStart = (c: string) => (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c === '_' || c > '\x7f';

/** Splits code into lines of tokens. Unknown languages come back as plain lines. */
export function highlight(code: string, language: string = 'text'): Token[][] {
	const lang = aliases[language.toLowerCase()] ?? language.toLowerCase();
	let tokens: Token[];
	if (lang === 'html' || lang === 'svelte') tokens = scanMarkup(code);
	else if (grammars[lang]) tokens = scan(code, grammars[lang]!);
	else tokens = [{ kind: 'plain', text: code }];
	return lines(tokens);
}

function scan(src: string, g: Grammar): Token[] {
	const out: Token[] = [];
	const push = (kind: TokenKind, text: string) => {
		const last = out[out.length - 1];
		if (last && last.kind === kind) last.text += text;
		else out.push({ kind, text });
	};
	const n = src.length;
	let i = 0;
	// Whether the last thing on the line that wasn't space started it, for YAML and CSS keys.
	while (i < n) {
		const c = src.charAt(i);
		const line = g.line?.find((p) => src.startsWith(p, i) && (p !== '#' || i === 0 || /\s/.test(src.charAt(i - 1))));
		if (line) {
			let j = src.indexOf('\n', i);
			if (j < 0) j = n;
			push('comment', src.slice(i, j));
			i = j;
			continue;
		}
		const block = g.block?.find(([open]) => src.startsWith(open, i));
		if (block) {
			let j = src.indexOf(block[1], i + block[0].length);
			j = j < 0 ? n : j + block[1].length;
			push('comment', src.slice(i, j));
			i = j;
			continue;
		}
		if (g.quotes.includes(c)) {
			let j = i + 1;
			const multi = g.multiline?.includes(c);
			while (j < n && src.charAt(j) !== c) {
				if (src.charAt(j) === '\\' && c !== '`') j++;
				else if (src.charAt(j) === '\n' && !multi) break;
				j++;
			}
			if (j < n && src.charAt(j) === c) j++;
			const text = src.slice(i, j);
			push(g.keys && followedByColon(src, j) ? 'property' : 'string', text);
			i = j;
			continue;
		}
		if (g.vars && c === '$') {
			let j = i + 1;
			if (src.charAt(j) === '{') {
				const end = src.indexOf('}', j);
				j = end < 0 ? n : end + 1;
			} else while (j < n && (isNameStart(src.charAt(j)) || isDigit(src.charAt(j)) || '?#@*!'.includes(src.charAt(j)))) j++;
			push('variable', src.slice(i, j));
			i = j;
			continue;
		}
		if (isDigit(c) || (c === '.' && isDigit(src.charAt(i + 1) ?? '') && !isNameStart(src.charAt(i - 1) ?? ' '))) {
			let j = i + 1;
			while (j < n && (isDigit(src.charAt(j)) || isNameStart(src.charAt(j)) || src.charAt(j) === '.')) j++;
			push('number', src.slice(i, j));
			i = j;
			continue;
		}
		if (isNameStart(c) || (g.nameChars?.includes(c) && c !== '.' && c !== '-')) {
			let j = i + 1;
			while (j < n && (isNameStart(src.charAt(j)) || isDigit(src.charAt(j)) || (g.nameChars?.includes(src.charAt(j)) ?? false))) j++;
			const word = src.slice(i, j);
			const key = g.nocase ? word.toLowerCase() : word;
			let kind: TokenKind = 'plain';
			if (g.keys && followedByColon(src, j) && (g === yaml ? startsLine(src, i) : true)) kind = 'property';
			else if (g.keywords.has(key)) kind = 'keyword';
			else if (g.literals.has(key)) kind = 'literal';
			else if (src.charAt(j) === '(') kind = 'function';
			else if (g.types && c >= 'A' && c <= 'Z') kind = 'type';
			push(kind, word);
			i = j;
			continue;
		}
		if (c === ' ' || c === '\t' || c === '\n' || c === '\r') {
			let j = i + 1;
			while (j < n && (src.charAt(j) === ' ' || src.charAt(j) === '\t' || src.charAt(j) === '\n' || src.charAt(j) === '\r')) j++;
			push('plain', src.slice(i, j));
			i = j;
			continue;
		}
		push('{}[]()<>=+-*/%!&|^~?:;,.@#'.includes(c) ? 'punct' : 'plain', c);
		i++;
	}
	return out;
}

function followedByColon(src: string, j: number): boolean {
	while (src.charAt(j) === ' ' || src.charAt(j) === '\t') j++;
	return src.charAt(j) === ':' && src.charAt(j + 1) !== ':' && src.charAt(j + 1) !== '=';
}

function startsLine(src: string, i: number): boolean {
	let k = i - 1;
	while (k >= 0 && (src.charAt(k) === ' ' || src.charAt(k) === '\t' || src.charAt(k) === '-')) k--;
	return k < 0 || src.charAt(k) === '\n';
}

// HTML and Svelte: tags, attributes and their values, comments. Scripts and
// styles inside are highlighted as JavaScript and CSS.
function scanMarkup(src: string): Token[] {
	const out: Token[] = [];
	const push = (kind: TokenKind, text: string) => {
		if (!text) return;
		const last = out[out.length - 1];
		if (last && last.kind === kind) last.text += text;
		else out.push({ kind, text });
	};
	const n = src.length;
	let i = 0;
	while (i < n) {
		if (src.startsWith('<!--', i)) {
			let j = src.indexOf('-->', i + 4);
			j = j < 0 ? n : j + 3;
			push('comment', src.slice(i, j));
			i = j;
			continue;
		}
		if (src.charAt(i) === '<' && /[a-zA-Z/!]/.test(src.charAt(i + 1) ?? '')) {
			push('punct', src.charAt(i) + (src.charAt(i + 1) === '/' ? '/' : ''));
			let j = i + (src.charAt(i + 1) === '/' ? 2 : 1);
			let k = j;
			while (k < n && /[\w:.!-]/.test(src.charAt(k))) k++;
			const tag = src.slice(j, k).toLowerCase();
			push('tag', src.slice(j, k));
			j = k;
			// Attributes, to the end of the tag.
			while (j < n && src.charAt(j) !== '>') {
				const c = src.charAt(j);
				if (c === '"' || c === "'") {
					let e = src.indexOf(c, j + 1);
					e = e < 0 ? n : e + 1;
					push('string', src.slice(j, e));
					j = e;
				} else if (c === '{') {
					const e = closing(src, j);
					push('punct', '{');
					out.push(...scan(src.slice(j + 1, e - 1), js));
					push('punct', '}');
					j = e;
				} else if (/[\w:@$-]/.test(c)) {
					let e = j + 1;
					while (e < n && /[\w:.|@$-]/.test(src.charAt(e))) e++;
					push('attr', src.slice(j, e));
					j = e;
				} else {
					push(c === ' ' || c === '\n' || c === '\t' ? 'plain' : 'punct', c);
					j++;
				}
			}
			if (j < n) push('punct', '>');
			i = j + 1;
			if ((tag === 'script' || tag === 'style') && src.charAt(k - tag.length - 1) !== '/') {
				let end = src.toLowerCase().indexOf(`</${tag}`, i);
				if (end < 0) end = n;
				out.push(...scan(src.slice(i, end), tag === 'script' ? js : css));
				i = end;
			}
			continue;
		}
		if (src.charAt(i) === '{') {
			const e = closing(src, i);
			const inner = src.slice(i + 1, e - 1);
			const m = /^([#:/@])(\w*)/.exec(inner);
			push('punct', '{');
			if (m) {
				push('keyword', m[0]);
				out.push(...scan(inner.slice(m[0].length), js));
			} else out.push(...scan(inner, js));
			push('punct', e > i + 1 && src.charAt(e - 1) === '}' ? '}' : '');
			i = e;
			continue;
		}
		let j = i + 1;
		while (j < n && src.charAt(j) !== '<' && src.charAt(j) !== '{') j++;
		push('plain', src.slice(i, j));
		i = j;
	}
	return out;
}

/** The index after the brace that closes the one at i. */
function closing(src: string, i: number): number {
	let depth = 0;
	for (let j = i; j < src.length; j++) {
		const c = src.charAt(j);
		if (c === '{') depth++;
		else if (c === '}' && --depth === 0) return j + 1;
		else if (c === '"' || c === "'" || c === '`') {
			const e = src.indexOf(c, j + 1);
			if (e < 0) return src.length;
			j = e;
		}
	}
	return src.length;
}

function lines(tokens: Token[]): Token[][] {
	let line: Token[] = [];
	const out: Token[][] = [line];
	for (const t of tokens) {
		const parts = t.text.split('\n');
		parts.forEach((p, k) => {
			if (k > 0) out.push((line = []));
			if (p) line.push({ kind: t.kind, text: p.endsWith('\r') ? p.slice(0, -1) : p });
		});
	}
	if (out.length > 1 && line.length === 0) out.pop();
	return out;
}
