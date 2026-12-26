export function direct(a, b) {
	return [a, b === undefined ? 'none' : b];
}
export const join = (...parts) => parts.join('-');
export const nested = { a: [1, { b: 2 }] };
export default { name: 'lib' };
