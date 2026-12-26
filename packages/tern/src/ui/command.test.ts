import { describe, expect, it } from 'vitest';
import { indexCommands, searchCommands } from './command.js';

type Item = { label: string; hint?: string; group?: string; keywords?: string[]; searchOnly?: boolean };
const search = (items: Item[], query: string, limit?: number) => {
	const r = searchCommands(indexCommands(items), query, limit);
	return { labels: r.items.map((i) => i.label), total: r.total };
};

describe('searchCommands', () => {
	it('ranks the start of the label, then its words, then inside it, then other text', () => {
		const items = [
			{ label: 'Billing', keywords: ['shop'] },
			{ label: 'Workshops' },
			{ label: 'api', hint: 'Shop · production' },
			{ label: 'Open shop' },
			{ label: 'Shop' }
		];
		expect(search(items, 'shop').labels).toEqual(['Shop', 'Open shop', 'Workshops', 'Billing', 'api']);
	});
	it('keeps the order of equal matches', () => {
		expect(search([{ label: 'web b' }, { label: 'web a' }], 'web').labels).toEqual(['web b', 'web a']);
	});
	it('matches words across the label and the hint, ignoring case and accents', () => {
		const items = [
			{ label: 'web', hint: 'Café · production' },
			{ label: 'web', hint: 'Shop · staging' }
		];
		expect(search(items, 'WEB cafe').total).toBe(1);
		expect(search(items, 'prod web').total).toBe(1);
	});
	it('shows searchOnly items only for a query', () => {
		const items = [{ label: 'Settings' }, { label: 'web', searchOnly: true }];
		expect(search(items, '')).toEqual({ labels: ['Settings'], total: 1 });
		expect(search(items, '  ').labels).toEqual(['Settings']);
		expect(search(items, 'we').labels).toEqual(['web']);
	});
	it('limits after ranking and counts every match', () => {
		const items = [...Array.from({ length: 3000 }, (_, i) => ({ label: `my web ${i}` })), { label: 'web' }];
		const r = search(items, 'web', 2);
		expect(r).toEqual({ labels: ['web', 'my web 0'], total: 3001 });
		expect(search(items, '', 5).labels).toHaveLength(5);
	});
});
