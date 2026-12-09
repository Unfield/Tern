exports.before = true;
try {
	if (exports.before) return;
} finally {
	exports.finally = true;
}
exports.after = true;
