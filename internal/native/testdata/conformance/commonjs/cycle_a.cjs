const { log } = require('./log.js');
log.push('a starts');
exports.a1 = 1;
const b = require('./cycle_b.cjs');
exports.fromB = b.b;
exports.a2 = 2;
log.push('a ends');
