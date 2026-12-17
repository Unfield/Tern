import { describe, expect, it, vi } from 'vitest';
import { onOpenURL, opened, setLinkNavigator, type OpenURLEvent } from './links.js';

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
