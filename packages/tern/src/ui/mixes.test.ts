import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const dir = fileURLToPath(new URL('.', import.meta.url));

/** The color-mix() calls in a source text, with their nested parentheses. */
function mixes(source: string): string[] {
	const found: string[] = [];
	for (const match of source.matchAll(/color-mix\(/g)) {
		let depth = 0;
		let end = match.index + match[0].length - 1;
		do {
			if (source[end] === '(') depth++;
			if (source[end] === ')') depth--;
			end++;
		} while (depth > 0 && end < source.length);
		found.push(source.slice(match.index, end));
	}
	return found;
}

describe('color-mix() in the components', () => {
	it('mixes two colors in OKLab, not OKLCH', () => {
		// OKLCH also mixes the hues: amber with the blue-gray text color comes
		// out green. Mixing with transparent keeps the hue, so that may stay.
		const all = readdirSync(dir, { recursive: true, encoding: 'utf8' })
			.filter((file) => /\.(svelte|css|ts)$/.test(file) && !file.endsWith('.test.ts'))
			.flatMap((file) => mixes(readFileSync(join(dir, file), 'utf8')).map((mix) => `${file}: ${mix}`));
		expect(all.length).toBeGreaterThan(50);
		expect(all.filter((mix) => /in oklch/.test(mix) && !/transparent/.test(mix))).toEqual([]);
	});
});
