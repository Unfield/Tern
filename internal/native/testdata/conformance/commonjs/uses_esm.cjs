const { log } = require('./log.js');
log.push('uses_esm runs');
// An ES module runs when first required, not before.
const dep = require('./esm_dep.js');
exports.dep = dep.value + dep.default;
exports.again = require('./esm_dep.js').value;
exports.kind = typeof require;
