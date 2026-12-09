import { parse } from 'acorn';
import { describe, expect, it } from 'vitest';
import { parseModule, requireSpecifiers } from './native.js';

const script = (code: string) => parse(code, { ecmaVersion: 'latest', sourceType: 'script', allowReturnOutsideFunction: true });

describe('native rendering: CommonJS', () => {
	it('takes a module naming module or exports as CommonJS', () => {
		expect(parseModule('module.exports = 1', 'a.js').cjs).toBe(true);
		expect(parseModule('exports.a = 1', 'a.js').cjs).toBe(true);
		expect(parseModule('function f() { return exports }', 'a.js').cjs).toBe(true);
		expect(parseModule('const x = 1', 'a.cjs').cjs).toBe(true);
	});

	it('not when the names are its own or only property names', () => {
		expect(parseModule('const exports = {}; exports.a = 1', 'a.js').cjs).toBe(false);
		expect(parseModule('var module = { exports: 1 }; module.exports', 'a.js').cjs).toBe(false);
		expect(parseModule('function f(module) { return module.exports }', 'a.js').cjs).toBe(false);
		expect(parseModule('try {} catch (exports) { exports.x }', 'a.js').cjs).toBe(false);
		expect(parseModule('x.module = y.exports; ({ exports: 1, module() {} })', 'a.js').cjs).toBe(false);
		expect(parseModule('class A { exports = 1 }', 'a.js').cjs).toBe(false);
		expect(parseModule('export const a = 1; exports.b = 2', 'a.js').cjs).toBe(false);
	});

	it('finds what the module system require()s, not a require of the code', () => {
		const code = `
const a = require('a');
function f(require) { require('b') }
{ const require = () => {}; require('c') }
const g = () => require('d');
require(name);`;
		expect(requireSpecifiers(script(code), code)).toEqual(['a', 'd']);
		const own = `var require = x; require('e')`;
		expect(requireSpecifiers(script(own), own)).toEqual([]);
	});
});
