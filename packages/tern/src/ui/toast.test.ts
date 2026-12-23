import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { dismiss, expire, toast, toasts } from './toast.svelte.js';

describe('toast', () => {
	beforeEach(() => vi.useFakeTimers());
	afterEach(() => {
		vi.useFakeTimers();
		dismiss();
		vi.runAllTimers();
		vi.useRealTimers();
	});

	it('keeps the old API: an id, a tone and a default duration', () => {
		const id = toast('Saved');
		expect(typeof id).toBe('number');
		expect(toasts.at(-1)).toMatchObject({ id, message: 'Saved', tone: 'neutral', duration: 5000 });
		toast.error('Failed');
		expect(toasts.at(-1)).toMatchObject({ tone: 'danger', duration: 8000 });
		toast.success('Done', { duration: 1000 });
		expect(toasts.at(-1)).toMatchObject({ tone: 'success', duration: 1000, defaultDuration: false });
	});

	it('updates a toast in place by its id', () => {
		const id = toast.loading('Uploading…', { id: 'up' });
		expect(id).toBe('up');
		toast.success('Uploaded', { id });
		const shown = toasts.filter((t) => t.id === 'up');
		expect(shown).toHaveLength(1);
		expect(shown[0]).toMatchObject({ message: 'Uploaded', tone: 'success', version: 1, duration: 5000 });
	});

	it('dismisses one toast or all of them, after their exit', () => {
		const a = toast('A', { onDismiss: vi.fn() });
		toast('B');
		dismiss(a);
		expect(toasts.find((t) => t.id === a)?.removing).toBe(true);
		vi.advanceTimersByTime(250);
		expect(toasts.some((t) => t.id === a)).toBe(false);
		toast.dismiss();
		vi.advanceTimersByTime(250);
		expect(toasts).toHaveLength(0);
	});

	it('calls onDismiss or onAutoClose', () => {
		const onDismiss = vi.fn();
		const onAutoClose = vi.fn();
		const a = toast('A', { onDismiss, onAutoClose });
		expire(a);
		expect(onAutoClose).toHaveBeenCalledOnce();
		expect(onDismiss).not.toHaveBeenCalled();
		const b = toast('B', { onDismiss, onAutoClose });
		dismiss(b);
		expect(onDismiss).toHaveBeenCalledOnce();
	});

	it('turns a promise into a loading, then a success or an error toast', async () => {
		vi.useRealTimers();
		const id = toast.promise(Promise.resolve(3), { loading: 'Counting…', success: (n) => `${n} found` });
		expect(toasts.find((t) => t.id === id)).toMatchObject({ tone: 'loading', message: 'Counting…' });
		await new Promise((r) => setTimeout(r, 0));
		expect(toasts.find((t) => t.id === id)).toMatchObject({ tone: 'success', message: '3 found' });
		const bad = toast.promise(Promise.reject(new Error('nope')), { loading: 'Counting…', success: 'ok', error: (e) => `Failed: ${(e as Error).message}` });
		await new Promise((r) => setTimeout(r, 0));
		expect(toasts.find((t) => t.id === bad)).toMatchObject({ tone: 'danger', message: 'Failed: nope' });
		const quiet = toast.promise(Promise.reject(new Error('nope')), { loading: 'Counting…', success: 'ok' });
		await new Promise((r) => setTimeout(r, 0));
		expect(toasts.find((t) => t.id === quiet)?.removing).toBe(true);
		await new Promise((r) => setTimeout(r, 250));
	});
});
