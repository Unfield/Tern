// CommonJS modules run once, when first imported or required, as a
// function's body with module, exports, require and this; an ES module
// that imports one gets module.exports as its default export and
// module.exports's properties as named exports.
import { log } from './log.js';
import babel, { roles, aria } from './babel.cjs';
import greet, { extra } from './replaced.cjs';
import resolve from './umd.cjs';
import early from './early.cjs';
import cycle, { fromB } from './cycle_a.cjs';
import * as ns from './babel.cjs';
import uses from './uses_esm.cjs';
import wrapper from './wrapper.cjs';
import bare from './bare_return.cjs';
import { reRoles, reGreet } from './reexport.js';

log.push('main');
log.push('babel ' + (babel.roles === roles) + ' ' + roles.get('button') + ' ' + aria + ' ' + babel.__esModule);
log.push('ns ' + (ns.default === babel) + ' ' + ns.roles.get('link'));
log.push(greet('you') + ' ' + extra + ' ' + typeof greet);
log.push('umd ' + resolve('a', 'b') + ' ' + typeof globalThis.resolveURI);
log.push('early ' + JSON.stringify(early));
log.push('cycle ' + fromB + ' ' + cycle.a2);
log.push('uses ' + uses.dep + ' ' + uses.again + ' ' + uses.kind);
log.push('wrapper ' + JSON.stringify(wrapper));
log.push('bare ' + JSON.stringify(bare));
log.push('reexport ' + (reRoles === roles) + ' ' + (reGreet === greet));
import('./lazy.cjs')
	.then((m) => log.push('lazy ' + m.default.v + ' ' + m.v))
	.then(() => import('./replaced.cjs'))
	.then((m) => log.push('again ' + (m.default === greet)));
globalThis.out = log;
