import { even } from './circle_a.js';
export function odd(n) {
	return n === 0 ? false : even(n - 1);
}
