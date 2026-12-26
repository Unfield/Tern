// References between modules that compile to packages of their own, and
// the names the compiler uses for them in strings, which must stay.
import { even, bump, count, names } from './circle_a.js';
import * as lib from './lib.js';
import def, { direct as d } from './lib.js';
import messages, { big } from './messages.js';

const strings = ['js.Get r.M1.V_x', `r.Load2() &ics[0] "js.Obj" \` '`, 'func (r *Realm) Load1()', "// js.Get('", '`js.New`'];
bump();
bump();
import('./lazy.js').then((lazy) => (globalThis.out = [
	even(10), even(7), count, names(),
	lib.direct(1, 2), d(3), def.name, Object.keys(lib), lib.nested.a[1],
	lazy.value, lazy.default(2),
	strings, /"js.Get" r\.M1/.test('"js.Get" r.M1'),
	Object.keys(messages.en), messages.en['10'], messages.en.b, Object.is(messages.numbers[2], -0), messages.numbers,
	messages.en.surrogate, messages.en.emoji, messages.odd, big.length, messages.en === messages.en,
	Object.getPrototypeOf(messages.proto) === lib.nested, messages.proto.a, messages.quoted,
]));
