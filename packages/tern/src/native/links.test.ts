import { describe, expect, it, vi } from 'vitest';
import { linkTab, onOpenURL, opened, setLinkNavigator, type OpenURLEvent } from './links.js';

const body = (path: string) => JSON.stringify({ url: 'shelf:/' + path, path });

describe('deep links', () => {
	it('keeps a link until the first listener, then tells listeners before the router', async () => {
		vi.useFakeTimers();
		try {
			opened(body('/books/1'));
			const heard: OpenURLEvent[] = [];
			const stop = onOpenURL((l) => void heard.push(l));
			vi.runAllTimers();
			expect(heard.map((l) => l.path)).toEqual(['/books/1']);

			const went: string[] = [];
			setLinkNavigator((p) => went.push(p));
			opened(body('/books/2'));
			expect(heard.map((l) => l.path)).toEqual(['/books/1', '/books/2']);
			expect(went).toEqual(['/books/2']);

			// A listener that handles the link stops the navigation.
			const own = onOpenURL((l) => l.path.startsWith('/own'));
			opened(body('/own/3'));
			expect(went).toEqual(['/books/2']);
			own();
			stop();
			opened(body('/books/4'));
			expect(went).toEqual(['/books/2', '/books/4']);
		} finally {
			vi.useRealTimers();
		}
	});
});

describe('the tab a deep link opens in', () => {
	const tabs = ['/', '/search', '/search/saved', '/account?tab=me'];
	const at = (p: string) => linkTab(tabs, new URL(p, 'https://shelf.example.com/'));
	it('takes the tab with the path, else the longest prefix but /', () => {
		expect(at('/')).toBe(0);
		expect(at('/search')).toBe(1);
		expect(at('/search/')).toBe(1);
		expect(at('/search/books?q=go')).toBe(1);
		expect(at('/search/saved/3')).toBe(2);
		expect(at('/searching')).toBe(-1);
		expect(at('/books/3')).toBe(-1);
		expect(at('/account?tab=me')).toBe(3);
		expect(at('/account/devices')).toBe(-1);
		expect(linkTab([], new URL('https://x/a'))).toBe(-1);
	});
	it("opens an invite link's query in the tab at its path", () => {
		// The router then loads the tab's page with the link's query
		// (page.url.searchParams, the load functions' url).
		expect(at('/?server=matrix.example.org')).toBe(0);
		expect(at('/search?server=x')).toBe(1);
	});
});
