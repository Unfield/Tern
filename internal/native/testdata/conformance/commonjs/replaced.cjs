const { log } = require('./log.js');
log.push('replaced runs');
exports.lost = true;
function greet(name) {
	return 'hi ' + name;
}
module.exports = greet;
module.exports.extra = 'extra ' + (exports === module.exports) + ' ' + exports.lost;
