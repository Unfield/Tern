import { describe, expect, it } from 'vitest';
import { highlight, type Token } from './code.js';

const kinds = (line: Token[] | undefined = []) => line.filter((t) => t.text.trim()).map((t) => `${t.kind}:${t.text.trim()}`);

describe('highlight', () => {
	it('marks Go', () => {
		const lines = highlight('package main\n\n// Hi says hello.\nfunc Hi(n int) string {\n\treturn fmt.Sprintf("hi %d", n) + `raw\nline`\n}', 'go');
		expect(lines).toHaveLength(7);
		expect(kinds(lines[0])).toEqual(['keyword:package', 'plain:main']);
		expect(lines[1]).toEqual([]);
		expect(kinds(lines[2])).toEqual(['comment:// Hi says hello.']);
		expect(kinds(lines[3])).toContain('function:Hi');
		expect(kinds(lines[4])).toContain('string:"hi %d"');
		expect(kinds(lines[4])).toContain('function:Sprintf');
		expect(kinds(lines[4])).toContain('string:`raw');
		expect(kinds(lines[5])).toEqual(['string:line`']);
	});

	it('marks TypeScript types, literals and numbers', () => {
		const [line] = highlight('const x: Map<string, number> = null ?? 1.5e3;', 'ts');
		expect(kinds(line)).toEqual(expect.arrayContaining(['keyword:const', 'type:Map', 'literal:null', 'number:1.5e3']));
	});

	it('marks keys in JSON and YAML', () => {
		expect(kinds(highlight('{"name": "tern", "ok": true}', 'json')[0])).toEqual(expect.arrayContaining(['property:"name"', 'string:"tern"', 'literal:true']));
		const yaml = highlight('services:\n  - name: web # the app\n    port: 8080', 'yml');
		expect(kinds(yaml[0])).toContain('property:services');
		expect(kinds(yaml[1])).toEqual(expect.arrayContaining(['property:name', 'comment:# the app']));
		expect(kinds(yaml[2])).toEqual(expect.arrayContaining(['property:port', 'number:8080']));
	});

	it('marks shell variables and comments, not a # inside a word', () => {
		const [line] = highlight('echo "$HOME" ${PORT} a#b # done', 'bash');
		expect(kinds(line)).toEqual(expect.arrayContaining(['plain:echo', 'variable:${PORT}', 'comment:# done']));
		expect(kinds(line)).not.toContain('comment:#b # done');
	});

	it('matches SQL keywords in any case', () => {
		expect(kinds(highlight('SELECT id FROM users -- all', 'sql')[0])).toEqual(['keyword:SELECT', 'plain:id', 'keyword:FROM', 'plain:users', 'comment:-- all']);
	});

	it('marks tags, attributes and Svelte blocks', () => {
		const lines = highlight('<script>\n\tlet n = 1;\n</script>\n{#if n > 0}<a href="/x" {...rest}>Hi</a>{/if}', 'svelte');
		expect(kinds(lines[0])).toEqual(['punct:<', 'tag:script', 'punct:>']);
		expect(kinds(lines[1])).toEqual(expect.arrayContaining(['keyword:let', 'number:1']));
		expect(kinds(lines[3])).toEqual(expect.arrayContaining(['keyword:#if', 'tag:a', 'attr:href', 'string:"/x"', 'plain:Hi', 'keyword:/if']));
	});

	it('keeps unknown languages as plain lines', () => {
		expect(highlight('a\nb', 'brainfuck')).toEqual([[{ kind: 'plain', text: 'a' }], [{ kind: 'plain', text: 'b' }]]);
	});

	it('loses no text', () => {
		const src = 'func f() {\n\ts := "a\\"b" /* c */\n}\r\n';
		const text = highlight(src, 'go')
			.map((l) => l.map((t) => t.text).join(''))
			.join('\n');
		expect(text).toBe(src.replace('\r', '').trimEnd());
	});
});
