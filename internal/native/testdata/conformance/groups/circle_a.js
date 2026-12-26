import { odd } from './circle_b.js';
import { join } from './lib.js';
export let count = 0;
export function bump() {
	count++;
}
export function even(n) {
	return n === 0 ? true : odd(n - 1);
}
export const names = () => join('a', count);
