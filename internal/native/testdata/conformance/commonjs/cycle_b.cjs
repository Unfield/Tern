const { log } = require('./log.js');
log.push('b starts');
const a = require('./cycle_a.cjs');
exports.b = 'b saw a1=' + a.a1 + ' a2=' + a.a2;
log.push('b ends');
