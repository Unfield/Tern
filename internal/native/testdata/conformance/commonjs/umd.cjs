// A UMD build, as @jridgewell/resolve-uri's: this is module.exports.
(function (global, factory) {
	typeof exports === 'object' && typeof module !== 'undefined' ? module.exports = factory(global === exports) :
	typeof define === 'function' && define.amd ? define(factory) :
	(global = typeof globalThis !== 'undefined' ? globalThis : global || self, global.resolveURI = factory());
})(this, (function (thisIsExports) { 'use strict';
	function resolve(input, base) {
		return base + '/' + input + ' ' + thisIsExports;
	}
	return resolve;
}));
