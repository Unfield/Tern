import { beforeEach, describe, expect, it, vi } from 'vitest';

// Svelte's renderer needs the svelte-custom-renderer condition, which a
// test of the nodes doesn't: the renderer is its options here.
vi.mock('svelte/renderer', () => ({ createRenderer: (o: unknown) => o }));
import renderer, { dispatch, drain, NativeNode, nodes } from './renderer.js';
import { haptics, native } from './device.js';
import { haptics as webHaptics, native as webNative } from '../device/index.js';
import { pan, type PanEvent } from '../device/pan.js';
import './web.js';
import { fade, fly, slide } from 'svelte/transition';
import { flip } from 'svelte/animate';

// settle lets promise callbacks run (web.js replaced the timers with the host's).
async function settle() {
	for (let i = 0; i < 10; i++) await Promise.resolve();
}

function element(tag: string): NativeNode {
	const n = new NativeNode('element', tag);
	nodes.set(n.id, n);
	return n;
}

// Operations as [kind, ...args] lists, from the flat array drain returns.
const ARGS = [2, 2, 1, 1, 3, 1, 2, 3, 2, 2, 2, 3, 1, 2, 1, 2, 2, 2, 1, 2, 1, 3, 2, 3, 3, 2, 1, 3, 1];
function ops(): (string | number)[][] {
	const flat = drain();
	const out: (string | number)[][] = [];
	for (let i = 0; i < flat.length; ) {
		const k = flat[i] as number;
		out.push(flat.slice(i, i + 1 + ARGS[k]!));
		i += 1 + ARGS[k]!;
	}
	return out;
}

describe('native renderer: attributes', () => {
	it("removes a boolean attribute Svelte sets to false, as a browser's property does", () => {
		drain();
		const r = renderer as unknown as { setAttribute(e: NativeNode, k: string, v: unknown): void };
		const b = element('button');
		r.setAttribute(b, 'disabled', true);
		r.setAttribute(b, 'disabled', false);
		r.setAttribute(b, 'hidden', false);
		r.setAttribute(b, 'aria-hidden', false);
		expect(ops()).toEqual([
			[7, b.id, 'disabled', ''],
			[8, b.id, 'disabled'],
			[7, b.id, 'aria-hidden', 'false'],
		]);
		expect(b.disabled).toBe(false);
		expect(b.hasAttribute('hidden')).toBe(false);
	});

	it('sends img.src and img.alt set as properties, as attributes', async () => {
		drain();
		const img = element('img');
		const { Blob, createObjectURL } = await import('./blob.js');
		// Every byte value, and lengths of each remainder mod 3.
		for (const n of [256, 257, 258]) {
			const bytes = new Uint8Array(n).map((_, i) => (i * 7 + 0x89) & 255);
			const url = createObjectURL(new Blob([bytes], { type: 'image/png' }));
			(img as unknown as { src: string }).src = url;
			expect(url).toBe('data:image/png;base64,' + Buffer.from(bytes).toString('base64'));
			expect((img as unknown as { src: string }).src).toBe(url);
			expect(ops()).toEqual([[7, img.id, 'src', url]]);
		}
		dispatch(img.id, 'load', { naturalWidth: 160, naturalHeight: 120 });
		expect([img.naturalWidth, img.naturalHeight]).toEqual([160, 120]);
		(img as unknown as { alt: string }).alt = 'A picture';
		expect(img.getAttribute('alt')).toBe('A picture');
		expect(ops()).toEqual([[7, img.id, 'alt', 'A picture']]);
	});
});

describe('native renderer: selects', () => {
	const r = renderer as unknown as { setAttribute(e: NativeNode, k: string, v: unknown): void };
	function select(multiple: boolean) {
		const sel = element('select');
		if (multiple) sel.setAttribute('multiple', '');
		for (const [v, t] of [['r', 'Red'], ['g', 'Green'], [null, 'Blue']]) {
			const o = element('option');
			if (v) o.setAttribute('value', v);
			const tx = new NativeNode('text');
			tx.text = t!;
			o.appendChild(tx);
			sel.appendChild(o);
		}
		return sel;
	}

	it('sends a multiple select\'s values as JSON and reads the host\'s change', () => {
		const sel = select(true);
		drain();
		r.setAttribute(sel, 'value', ['r', 'Blue']);
		expect(ops()).toEqual([[7, sel.id, 'value', '["r","Blue"]']]);
		expect(sel.selectedOptions.map((o) => o.value)).toEqual(['r', 'Blue']);
		expect(sel.value).toBe('r');
		let got: string[] = [];
		sel.addEventListener('change', (e) => (got = Array.from((e.target as unknown as NativeNode).selectedOptions, (o) => o.value)));
		dispatch(sel.id, 'change', { value: '["g"]' });
		expect(got).toEqual(['g']);
		expect(sel.selectedIndex).toBe(1);
	});

	it('posts each selected option of a multiple select', async () => {
		const { FormData } = await import('./web.js');
		const form = element('form');
		const sel = select(true);
		sel.setAttribute('name', 'colors');
		form.appendChild(sel);
		r.setAttribute(sel, 'value', ['r', 'Blue']);
		expect(new FormData(form).getAll('colors')).toEqual(['r', 'Blue']);
	});

	it('answers options, selectedIndex and selectedOptions for a single select', () => {
		const sel = select(false);
		expect(sel.options).toHaveLength(3);
		expect(sel.selectedIndex).toBe(0);
		dispatch(sel.id, 'change', { value: 'Blue' });
		expect(sel.selectedIndex).toBe(2);
		expect(sel.selectedOptions.map((o) => o.value)).toEqual(['Blue']);
	});
});

describe('native renderer: transitions', () => {
	const r = renderer as unknown as { setAttribute(e: NativeNode, k: string, v: unknown): void };

	it("sends a transition's frames once, then by number, and not as attributes", () => {
		drain();
		const a = element('p');
		const b = element('p');
		r.setAttribute(a, 'tern-transition', [fade, { duration: 100 }]);
		r.setAttribute(b, 'tern-in', [fade, { duration: 100 }]);
		const got = ops();
		expect(got.map((o) => o.slice(0, 3))).toEqual([
			[24, a.id, 'in'],
			[24, a.id, 'out'],
			[24, b.id, 'in'],
		]);
		const spec = JSON.parse(got[0]![3] as string) as { d: number; l: number; f: string[] };
		expect(spec.d).toBe(100);
		expect(spec.f.length).toBe(7);
		expect(spec.f[0]).toBe('opacity: 0');
		expect(spec.f[6]).toBe('opacity: 1');
		const out = JSON.parse(got[1]![3] as string) as { f: string[] };
		expect(out.f[0]).toBe('opacity: 1');
		expect(got[2]![3]).toBe('#0');
		expect(a.hasAttribute('tern-transition')).toBe(false);
	});

	it('samples fly and slide against a neutral element, and flip as distances', () => {
		drain();
		const a = element('li');
		r.setAttribute(a, 'tern-in', [fly, { y: 20, duration: 50 }]);
		r.setAttribute(a, 'tern-out', [slide, { duration: 50 }]);
		r.setAttribute(a, 'tern-animate', [flip, {}]);
		const [inOp, outOp, flipOp] = ops();
		const fl = JSON.parse(inOp![3] as string) as { f: string[] };
		expect(fl.f[0]).toMatch(/translate\(0px, 20px\)/);
		expect(fl.f[0]).toMatch(/opacity: 0/);
		const sl = JSON.parse(outOp![3] as string) as { f: string[] };
		expect(sl.f[0]).toContain('height: 100px');
		expect(sl.f[sl.f.length - 1]).toContain('height: 0px');
		const fp = JSON.parse(flipOp![3] as string) as { e: number[]; ds: [number, number][] };
		expect(fp.e[0]).toBe(0);
		expect(fp.e[fp.e.length - 1]).toBe(1);
		expect(fp.ds).toContainEqual([100, 1200]);
	});
});

describe('native renderer: removed nodes', () => {
	type Tree = { createElement(t: string): NativeNode; createText(d: string): NativeNode; insert(p: NativeNode, n: NativeNode, a: NativeNode | null): void; remove(n: NativeNode): void };
	const r = renderer as unknown as Tree;

	it('forgets a removed subtree and makes it again when it is inserted', () => {
		const root = r.createElement('div');
		const list = r.createElement('ul');
		const item = r.createElement('li');
		const text = r.createText('one');
		r.insert(root, list, null);
		r.insert(list, item, null);
		r.insert(item, text, null);
		drain();
		r.remove(list);
		expect(nodes.has(list.id)).toBe(false);
		expect(nodes.has(item.id)).toBe(false);
		expect(ops()).toEqual([[5, list.id]]);
		// A node of the removed subtree, inserted elsewhere, is made again
		// with its own subtree.
		r.insert(root, item, null);
		expect(ops()).toEqual([
			[0, item.id, 'li'],
			[1, text.id, 'one'],
			[4, item.id, text.id, 0],
			[4, root.id, item.id, 0],
		]);
		expect(nodes.get(item.id)).toBe(item);
		// The removed node itself, inserted again, is made again without
		// the child that left it.
		r.insert(root, list, item);
		expect(ops()).toEqual([
			[0, list.id, 'ul'],
			[4, root.id, list.id, item.id],
		]);
		expect(nodes.get(list.id)).toBe(list);
		// Moving a node that is in place makes nothing.
		r.insert(root, item, list);
		expect(ops()).toEqual([[4, root.id, item.id, list.id]]);
	});
});

describe('native renderer: gestures and feedback', () => {
	beforeEach(() => {
		drain();
	});

	it('ends a refresh when the promises of its handlers settle', async () => {
		const list = element('main');
		const item = element('div');
		item.parent = list;
		let resolve!: () => void;
		list.addEventListener('refresh', () => new Promise<void>((r) => (resolve = r)));
		expect(ops()).toEqual([[9, list.id, 'refresh']]);
		dispatch(item.id, 'refresh');
		await Promise.resolve();
		expect(ops()).toEqual([]);
		resolve();
		await settle();
		expect(ops()).toEqual([[20, item.id]]);
	});

	it('waits for event.waitUntil, and ends at once without a promise', async () => {
		const list = element('main');
		let resolve!: () => void;
		const fn = (e: { waitUntil(p: PromiseLike<unknown>): void }) => e.waitUntil(new Promise<void>((r) => (resolve = r)));
		list.addEventListener('refresh', fn as never);
		drain();
		dispatch(list.id, 'refresh');
		expect(ops()).toEqual([]);
		resolve();
		await settle();
		expect(ops()).toEqual([[20, list.id]]);

		list.removeEventListener('refresh', fn as never);
		expect(ops()).toEqual([[10, list.id, 'refresh']]);
		list.addEventListener('refresh', () => undefined);
		drain();
		dispatch(list.id, 'refresh');
		expect(ops()).toEqual([[20, list.id]]);
	});

	it('tells the host about listeners an action adds, once per type', () => {
		const card = element('div');
		const a = () => {};
		const b = () => {};
		card.addEventListener('pointermove', a);
		card.addEventListener('pointermove', b);
		card.removeEventListener('pointermove', a);
		expect(ops()).toEqual([[9, card.id, 'pointermove']]);
		card.removeEventListener('pointermove', b);
		expect(ops()).toEqual([[10, card.id, 'pointermove']]);
	});

	it('plays haptics and vibrations through the host', () => {
		expect(native).toBe(true);
		haptics.impact('light');
		haptics.impact();
		haptics.selection();
		haptics.notification('error');
		(navigator as unknown as { vibrate(p: number | number[]): boolean }).vibrate([200, 100.6, -5]);
		(navigator as unknown as { vibrate(p: number | number[]): boolean }).vibrate(0);
		expect(ops()).toEqual([
			[19, 0, 'light'],
			[19, 0, 'medium'],
			[19, 0, 'selection'],
			[19, 0, 'error'],
			[19, 0, 'vibrate:200,100,0'],
			[19, 0, 'vibrate:'],
		]);
	});

	it('does nothing for haptics on the web', () => {
		expect(webNative).toBe(false);
		webHaptics.impact('heavy');
		webHaptics.selection();
		webHaptics.notification();
		expect(ops()).toEqual([]);
	});

	it('pan reports translation and velocity from pointer events', () => {
		const card = element('div');
		const seen: PanEvent[] = [];
		const action = pan(card, (e) => seen.push(e));
		const ptr = (type: string, x: number, y: number, t: number) =>
			dispatch(card.id, type, { clientX: x, clientY: y, pointerId: 1, button: 0, timeStamp: t });
		ptr('pointerdown', 10, 10, 0);
		ptr('pointermove', 20, 10, 50);
		ptr('pointermove', 60, 30, 100);
		ptr('pointerup', 60, 30, 100);
		expect(seen.map((e) => e.phase)).toEqual(['start', 'move', 'move', 'end']);
		expect(seen[2]).toMatchObject({ x: 60, y: 30, dx: 50, dy: 20, vx: 500, vy: 200 });
		action.destroy();
		ptr('pointerdown', 0, 0, 200);
		expect(seen.length).toBe(4);
	});
});

describe('native renderer: top layer and DOM helpers', () => {
	it('opens and closes popovers with attributes Go shows them by, and fires toggle', () => {
		drain();
		const p = element('div');
		const states: string[] = [];
		p.addEventListener('toggle', (e) => states.push(String((e as unknown as { newState: string }).newState)));
		p.showPopover();
		p.showPopover();
		expect(p.matches(':popover-open')).toBe(true);
		expect(p.togglePopover()).toBe(false);
		expect(states).toEqual(['open', 'closed']);
		expect(ops().filter((o) => o[0] === 7 || o[0] === 8)).toEqual([
			[7, p.id, 'tern-popover-open', ''],
			[8, p.id, 'tern-popover-open'],
		]);
	});

	it('shows a modal dialog, and closes it with cancel then close when the host dismisses it', () => {
		const d = element('dialog');
		const seen: string[] = [];
		d.addEventListener('cancel', () => seen.push('cancel'));
		d.addEventListener('close', () => seen.push('close'));
		d.showModal();
		expect(d.open).toBe(true);
		expect(d.hasAttribute('tern-modal')).toBe(true);
		dispatch(d.id, 'dismiss');
		expect(seen).toEqual(['cancel', 'close']);
		expect(d.open).toBe(false);
		expect(d.hasAttribute('tern-modal')).toBe(false);
	});

	it('focuses what has autofocus when a dialog opens modally', () => {
		const d = element('dialog');
		const f = element('input');
		f.setAttribute('autofocus', '');
		d.appendChild(f);
		drain();
		d.showModal();
		expect(ops().filter((o) => o[0] === 14)).toEqual([[14, f.id]]);
	});

	it('reports the focused element as document.activeElement, else document.body', () => {
		const f = element('input');
		// What an earlier test focused lets go.
		f.focus();
		f.blur();
		drain();
		expect(document.activeElement).toBe(document.body);
		f.focus();
		expect(document.activeElement).toBe(f);
		expect(ops().filter((o) => o[0] === 14)).toEqual([[14, f.id]]);
		// The user tapped elsewhere: the host's blur.
		dispatch(f.id, 'blur');
		expect(document.activeElement).toBe(document.body);
		// The user tapped the field: the host's focus.
		dispatch(f.id, 'focus');
		expect(document.activeElement).toBe(f);
		f.blur();
		// document.body takes no focus.
		(document.body as unknown as NativeNode).focus();
		expect(document.activeElement).toBe(document.body);
		expect(ops().filter((o) => o[0] === 14)).toEqual([]);
	});

	it('blurs the focused field as a browser does: the keyboard closes, blur and focusout fire once', () => {
		const box = element('div');
		const f = element('textarea');
		box.appendChild(f);
		const seen: string[] = [];
		f.addEventListener('blur', () => seen.push(`blur ${document.activeElement === document.body}`));
		box.addEventListener('focusout', () => seen.push('focusout'));
		f.focus();
		drain();
		// Not focused: nothing happens.
		element('input').blur();
		expect(ops()).toEqual([]);
		(document.activeElement as unknown as NativeNode).blur();
		expect(document.activeElement).toBe(document.body);
		expect(seen).toEqual(['blur true', 'focusout']);
		expect(ops()).toEqual([[28, f.id]]);
		// The host's blur and focusout, once the field gave up the
		// keyboard, were heard already.
		dispatch(f.id, 'blur');
		dispatch(f.id, 'focusout');
		expect(seen).toEqual(['blur true', 'focusout']);
		// A second blur() does nothing.
		f.blur();
		expect(ops()).toEqual([]);
		// Focus works again, and so does the host's blur after it.
		f.focus();
		expect(document.activeElement).toBe(f);
		expect(ops()).toEqual([[14, f.id]]);
		dispatch(f.id, 'focus');
		dispatch(f.id, 'blur');
		dispatch(f.id, 'focusout');
		expect(seen).toEqual(['blur true', 'focusout', 'blur true', 'focusout']);
		expect(document.activeElement).toBe(document.body);
	});

	it("toggles a label's checkbox when the label is clicked", () => {
		const label = element('label');
		const box = element('input');
		box.setAttribute('type', 'checkbox');
		label.appendChild(box);
		const seen: string[] = [];
		box.addEventListener('change', (e) => seen.push(`change ${(e.target as unknown as NativeNode).checked}`));
		drain();
		dispatch(label.id, 'click');
		expect(box.checked).toBe(true);
		expect(seen).toEqual(['change true']);
		expect(ops().filter((o) => o[0] === 7)).toEqual([[7, box.id, 'checked', 'true']]);
		dispatch(label.id, 'click');
		expect(box.checked).toBe(false);
	});

	it("focuses a label's text field when the label is clicked", () => {
		const label = element('label');
		const text = element('span');
		const field = element('input');
		label.appendChild(text);
		label.appendChild(field);
		drain();
		dispatch(text.id, 'click');
		expect(ops().filter((o) => o[0] === 14)).toEqual([[14, field.id]]);
		field.setAttribute('disabled', '');
		drain();
		dispatch(text.id, 'click');
		expect(ops().filter((o) => o[0] === 14)).toEqual([]);
	});

	it('keeps a dialog open when cancel is prevented', () => {
		const d = element('dialog');
		d.addEventListener('cancel', (e) => e.preventDefault());
		d.showModal();
		d.requestClose();
		expect(d.open).toBe(true);
		d.close('done');
		expect(d.open).toBe(false);
		expect(d.returnValue).toBe('done');
	});

	it('dismisses a popover as a press outside it and Escape do', () => {
		const p = element('div');
		const heard: string[] = [];
		const down = (e: { target: unknown }) => heard.push(e.target === document.documentElement ? 'outside' : 'inside');
		document.addEventListener('pointerdown', down as never, true);
		p.addEventListener('keydown', (e) => heard.push(String((e as unknown as { key: string }).key)));
		p.showPopover();
		dispatch(p.id, 'dismiss');
		document.removeEventListener('pointerdown', down as never, true);
		expect(heard).toEqual(['outside', 'Escape']);
		expect(p.matches(':popover-open')).toBe(false);
	});

	it('anchors an element to another or to a point', () => {
		drain();
		const a = element('button');
		const p = element('div');
		p.anchorTo(a, { side: 'bottom', align: 'end', offset: 4, matchWidth: true });
		p.anchorTo({ x: 10.4, y: 20.6 });
		p.anchorTo(null);
		expect(ops().filter((o) => o[0] === 7 || o[0] === 8)).toEqual([
			[7, p.id, 'tern-anchor', `${a.id} bottom end 4 1`],
			[7, p.id, 'tern-anchor', '@10,21 bottom start 6 0'],
			[8, p.id, 'tern-anchor'],
		]);
	});

	it('has classList, className and dataset over the attributes', () => {
		const e = element('div');
		e.classList.add('a', 'b');
		e.classList.toggle('a');
		e.classList.remove('missing');
		expect(e.className).toBe('b');
		expect(e.classList.contains('b')).toBe(true);
		e.dataset.sideOffset = '4';
		expect(e.getAttribute('data-side-offset')).toBe('4');
		expect(e.dataset.sideOffset).toBe('4');
		delete e.dataset.sideOffset;
		expect(e.hasAttribute('data-side-offset')).toBe(false);
	});

	it('answers instanceof for the DOM classes by tag', () => {
		const i = element('input');
		const d = element('dialog');
		expect(i instanceof HTMLInputElement).toBe(true);
		expect(i instanceof HTMLElement).toBe(true);
		expect(d instanceof HTMLDialogElement).toBe(true);
		expect(d instanceof HTMLInputElement).toBe(false);
	});

	it('records scrolls for Go to resolve', () => {
		const e = element('div');
		drain();
		e.scrollTo({ left: 10, behavior: 'smooth' });
		e.scrollBy(0, 10);
		e.scrollIntoView();
		e.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
		e.scrollTop = 40;
		expect(ops()).toEqual([
			[22, e.id, '{"k":"to","x":10,"smooth":true}'],
			[22, e.id, '{"k":"by","x":0,"y":10,"smooth":false}'],
			[22, e.id, '{"k":"into","block":"start","inline":"nearest","smooth":false}'],
			[22, e.id, '{"k":"into","block":"nearest","inline":"nearest","smooth":true}'],
			[22, e.id, '{"k":"to","y":40,"smooth":false}'],
		]);
	});

	it('measures in Go, after giving it the operations so far', () => {
		const g = globalThis as Record<string, unknown>;
		const old = g.__tern_host;
		const calls: unknown[][] = [];
		g.__tern_host = (...args: unknown[]) => {
			calls.push(args);
			return args[0] === 'measure' ? JSON.stringify({ x: 10, y: 20, w: 100, h: 50, sl: 0, st: 30, sw: 100, sh: 400, cw: 98, ch: 48, ol: 10, ot: 120 }) : undefined;
		};
		try {
			const e = element('div');
			drain();
			e.setAttribute('class', 'big');
			const r = e.getBoundingClientRect();
			expect(r).toMatchObject({ x: 10, y: 20, top: 20, left: 10, right: 110, bottom: 70, width: 100, height: 50 });
			expect(calls[0]).toEqual(['measure', e.id, JSON.stringify([7, e.id, 'class', 'big'])]);
			expect(drain()).toEqual([]);
			expect([e.scrollTop, e.scrollHeight, e.clientHeight, e.offsetTop]).toEqual([30, 400, 48, 120]);
		} finally {
			g.__tern_host = old;
		}
	});

	it("reads the user's selection from Go, else script's, else the end", () => {
		const g = globalThis as Record<string, unknown>;
		const old = g.__tern_host;
		let sel = '';
		g.__tern_host = (...args: unknown[]) => (args[0] === 'selection' ? sel : undefined);
		try {
			const i = element('input');
			i.setAttribute('value', 'Hallo Welt');
			expect([i.selectionStart, i.selectionEnd]).toEqual([10, 10]);
			i.setSelectionRange(1, 3);
			expect([i.selectionStart, i.selectionEnd]).toEqual([1, 3]);
			sel = '6 10';
			expect([i.selectionStart, i.selectionEnd]).toEqual([6, 10]);
			sel = '6 99';
			expect(i.selectionEnd).toBe(10);
		} finally {
			g.__tern_host = old;
		}
	});

	it('validates as the DOM does: a custom error, required, a form', () => {
		const f = element('form');
		const i = element('input');
		f.appendChild(i);
		i.setAttribute('required', '');
		let invalid = 0;
		i.addEventListener('invalid', () => invalid++);
		expect(i.validity.valueMissing).toBe(true);
		expect(f.checkValidity()).toBe(false);
		i.value = 'x';
		expect(i.checkValidity()).toBe(true);
		i.setCustomValidity('Taken');
		expect(i.validationMessage).toBe('Taken');
		expect(i.reportValidity()).toBe(false);
		i.setCustomValidity('');
		expect(f.checkValidity()).toBe(true);
		expect(invalid).toBe(2);
	});

	it('checks minlength, maxlength, pattern, email, url and a number range', () => {
		const i = element('input');
		const check = (attrs: Record<string, string>, value: string) => {
			for (const k of Object.keys(i.attrs)) i.removeAttribute(k);
			for (const [k, v] of Object.entries(attrs)) i.setAttribute(k, v);
			i.value = value;
			return i.validity;
		};
		expect(check({ minlength: '3' }, 'ab').tooShort).toBe(true);
		expect(check({ minlength: '3' }, '').valid).toBe(true);
		expect(check({ maxlength: '3' }, 'abcd').tooLong).toBe(true);
		expect(check({ pattern: '[a-z]+' }, 'abc').valid).toBe(true);
		expect(check({ pattern: '[a-z]+' }, 'abc1').patternMismatch).toBe(true);
		expect(check({ pattern: '[' }, 'x').valid).toBe(true);
		expect(check({ type: 'email' }, 'ada@example.org').valid).toBe(true);
		expect(check({ type: 'email' }, 'ada').typeMismatch).toBe(true);
		expect(check({ type: 'email', multiple: '' }, 'a@b.c, d@e.f').valid).toBe(true);
		expect(check({ type: 'url' }, 'https://tern.land').valid).toBe(true);
		expect(check({ type: 'url' }, 'tern.land').typeMismatch).toBe(true);
		expect(check({ type: 'number', min: '1', max: '5' }, '0').rangeUnderflow).toBe(true);
		expect(check({ type: 'number', min: '1', max: '5' }, '6').rangeOverflow).toBe(true);
		expect(check({ type: 'number', min: '1', max: '5' }, '3').valid).toBe(true);
		// Read-only and hidden fields aren't checked.
		expect(check({ required: '', readonly: '' }, '').valid).toBe(true);
		expect(check({ required: '', type: 'hidden' }, '').valid).toBe(true);
	});

	it('a required radio group is missing until one is checked', () => {
		const f = element('form');
		const a = element('input');
		const b = element('input');
		for (const r of [a, b]) {
			r.setAttribute('type', 'radio');
			r.setAttribute('name', 'size');
			f.appendChild(r);
		}
		a.setAttribute('required', '');
		expect(a.validity.valueMissing).toBe(true);
		b.checked = true;
		expect(a.validity.valid).toBe(true);
	});

	it('a submit button does not submit a form with an empty required field', () => {
		const f = element('form');
		const i = element('input');
		const b = element('button');
		i.setAttribute('required', '');
		f.appendChild(i);
		f.appendChild(b);
		let submits = 0;
		let invalid = 0;
		f.addEventListener('submit', (e) => {
			submits++;
			e.preventDefault();
		});
		i.addEventListener('invalid', () => invalid++);
		drain();
		dispatch(b.id, 'click');
		expect(submits).toBe(0);
		expect(invalid).toBe(1);
		// The field gets the keyboard and :user-invalid.
		const sent = ops();
		expect(sent).toContainEqual([7, i.id, 'tern-user-invalid', '']);
		expect(sent).toContainEqual([14, i.id]);
		// The return key in the field doesn't submit either.
		dispatch(i.id, 'keydown', { key: 'Enter' });
		expect(submits).toBe(0);
		// Typing makes it valid: the mark goes, and the form submits.
		drain();
		dispatch(i.id, 'input', { value: 'Ada' });
		expect(ops()).toContainEqual([8, i.id, 'tern-user-invalid']);
		dispatch(b.id, 'click');
		expect(submits).toBe(1);
	});

	it('novalidate and formnovalidate skip the checks', () => {
		const f = element('form');
		const i = element('input');
		const b = element('button');
		i.setAttribute('required', '');
		f.appendChild(i);
		f.appendChild(b);
		let submits = 0;
		f.addEventListener('submit', (e) => {
			submits++;
			e.preventDefault();
		});
		b.setAttribute('formnovalidate', '');
		dispatch(b.id, 'click');
		expect(submits).toBe(1);
		b.removeAttribute('formnovalidate');
		f.setAttribute('novalidate', true);
		dispatch(b.id, 'click');
		expect(submits).toBe(2);
		// requestSubmit checks too.
		f.removeAttribute('novalidate');
		f.requestSubmit();
		expect(submits).toBe(2);
	});

	it('honours the form attribute: a button outside its form submits and resets it', () => {
		// A dialog: the form in its body, the buttons in its footer.
		const dialog = element('div');
		const body = element('div');
		const footer = element('div');
		const f = element('form');
		f.setAttribute('id', 'group');
		const name = element('input');
		name.setAttribute('name', 'name');
		const topic = element('input');
		topic.setAttribute('name', 'topic');
		topic.setAttribute('form', 'group');
		const save = element('button');
		save.setAttribute('type', 'submit');
		save.setAttribute('form', 'group');
		save.setAttribute('name', 'action');
		save.setAttribute('value', 'save');
		const clear = element('button');
		clear.setAttribute('type', 'reset');
		clear.setAttribute('form', 'group');
		const other = element('input');
		other.setAttribute('name', 'other');
		other.setAttribute('form', 'elsewhere');
		f.appendChild(name);
		f.appendChild(other);
		body.appendChild(f);
		footer.appendChild(topic);
		footer.appendChild(save);
		footer.appendChild(clear);
		dialog.appendChild(body);
		dialog.appendChild(footer);
		expect(save.form).toBe(f);
		expect(topic.form).toBe(f);
		// A form attribute naming no form: no form, even inside one.
		expect(other.form).toBe(null);
		expect(f.elements).toEqual([name, topic, save, clear]);
		let sent: [string, unknown][] = [];
		let submitter: unknown = null;
		f.addEventListener('submit', (e) => {
			e.preventDefault();
			submitter = (e as unknown as { submitter: unknown }).submitter;
			sent = [...new FormData(f as never)];
		});
		dispatch(name.id, 'input', { value: 'Rust' });
		dispatch(topic.id, 'input', { value: 'Crabs' });
		dispatch(save.id, 'click');
		expect(submitter).toBe(save);
		expect(sent).toEqual([
			['name', 'Rust'],
			['topic', 'Crabs'],
		]);
		const withSubmitter = [...new FormData(f as never, save as never)];
		expect(withSubmitter).toContainEqual(['action', 'save']);
		// The return key in a field outside the form submits it too.
		submitter = null;
		dispatch(topic.id, 'keydown', { key: 'Enter' });
		expect(submitter).toBe(save);
		// Reset empties the fields inside and outside it.
		let resets = 0;
		f.addEventListener('reset', () => resets++);
		dispatch(clear.id, 'click');
		expect(resets).toBe(1);
		expect(name.value).toBe('');
		expect(topic.value).toBe('');
	});
});

describe('handler errors', () => {
	it('logs an async handler that rejects', async () => {
		const err = vi.spyOn(console, 'error').mockImplementation(() => {});
		const b = element('button');
		renderer.addEventListener(b, 'click', (async () => {
			throw new TypeError('async nope');
		}) as never);
		dispatch(b.id, 'click');
		await settle();
		expect(err).toHaveBeenCalledWith('Uncaught (in promise) in a click handler:', expect.objectContaining({ message: 'async nope' }));
		err.mockRestore();
	});
});

describe('native renderer: the pointer and the keyboard (a Mac)', () => {
	it('fires what a browser does when the hovered element changes', () => {
		const list = element('ul');
		const a = element('li');
		const b = element('li');
		const span = element('span');
		renderer.insert(list, a, null);
		renderer.insert(list, b, null);
		renderer.insert(b, span, null);
		const heard: string[] = [];
		for (const [n, name] of [
			[list, 'ul'],
			[a, 'a'],
			[b, 'b'],
			[span, 'span'],
		] as const) {
			for (const type of ['pointerenter', 'pointerleave', 'pointerover', 'pointerout', 'mouseenter', 'mouseleave']) {
				n.addEventListener(type, (e) => heard.push(`${type} ${name}${e.target === n ? '' : ' (bubbled)'}`));
			}
		}
		dispatch(a.id, 'tern:hover', { from: 0, to: a.id, x: 1, y: 2 });
		expect(heard).toEqual(['pointerover a', 'pointerover ul (bubbled)', 'pointerenter ul', 'pointerenter a', 'mouseenter ul', 'mouseenter a']);
		heard.length = 0;
		dispatch(span.id, 'tern:hover', { from: a.id, to: span.id });
		expect(heard).toEqual([
			'pointerout a',
			'pointerout ul (bubbled)',
			'pointerleave a',
			'mouseleave a',
			'pointerover span',
			'pointerover b (bubbled)',
			'pointerover ul (bubbled)',
			'pointerenter b',
			'pointerenter span',
			'mouseenter b',
			'mouseenter span',
		]);
	});
});
