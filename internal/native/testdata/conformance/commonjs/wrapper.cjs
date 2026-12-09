// Top-level declarations are the module's own.
var exports2 = exports;
var count = 0;
function bump() {
	return ++count;
}
bump();
module.exports = { count: bump(), same: exports2 === exports, self: this === exports2 };
