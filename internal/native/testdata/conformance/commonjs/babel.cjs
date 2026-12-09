"use strict";

// As Babel writes ES modules as CommonJS, as aria-query's are.
Object.defineProperty(exports, "__esModule", {
  value: true
});
exports.roles = exports.aria = void 0;
var _map = _interopRequireDefault(require("./map.cjs"));
function _interopRequireDefault(e) { return e && e.__esModule ? e : { default: e }; }
var roles = exports.roles = _map.default;
var aria = exports.aria = 'aria-' + roles.size;
