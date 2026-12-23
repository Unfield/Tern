import { expect, test, type Page } from '@playwright/test';

// Layout quality across every demo page: nothing wider than a phone, targets
// big enough to tap, a visible focus ring on everything the keyboard reaches,
// and no text spilling out of its box.
const pages = ['/', '/inputs', '/layout', '/data', '/overlays', '/devtools', '/flows', '/dashboards', '/inspect', '/time', '/apps', '/sortable', '/people', '/profiles', '/chat', '/sizes', '/pages', '/account', '/auth/signin', '/auth/signup', '/auth/consent', '/form', '/editor', '/toasts', '/more'];

// Each check runs inside the page, so its helpers live inside it too.

function overflowing() {
	const vw = document.documentElement.clientWidth;
	if (document.documentElement.scrollWidth <= vw) return [];
	const name = (e: Element) => {
		const text = ((e as HTMLElement).innerText || '').trim().replace(/\s+/g, ' ').slice(0, 30);
		return `<${e.tagName.toLowerCase()}${e.className && typeof e.className === 'string' ? ' class="' + e.className.trim().split(/\s+/).filter((c) => !c.startsWith('s-')).join(' ') + '"' : ''}>${text ? ' "' + text + '"' : ''}`;
	};
	// Past the right edge, and not inside something that clips or scrolls it, or that is fixed to the screen.
	const offends = (e: Element) => {
		const r = e.getBoundingClientRect();
		if (r.width === 0 || r.height === 0 || r.right <= vw + 1) return false;
		for (let a: Element | null = e; a && a !== document.body; a = a.parentElement) {
			const s = getComputedStyle(a);
			if (s.position === 'fixed') return false;
			if (a !== e && s.overflowX !== 'visible') return false;
		}
		return true;
	};
	const found: string[] = [];
	for (const e of document.body.querySelectorAll('*')) {
		if (!offends(e) || (e.parentElement && e.parentElement !== document.body && offends(e.parentElement))) continue;
		const r = e.getBoundingClientRect();
		found.push(`${name(e)} is ${Math.round(r.width)}px wide, right edge at ${Math.round(r.right)}px`);
	}
	return [`page is ${document.documentElement.scrollWidth}px wide`, ...found.slice(0, 5)];
}

function smallTargets() {
	const sel = 'a[href], button, input:not([type=hidden]), select, textarea, [role=button], [role=tab], [tabindex="0"], summary';
	const name = (e: Element) => (e.getAttribute('aria-label') || (e as HTMLElement).innerText || (e as HTMLInputElement).placeholder || e.getAttribute('title') || e.tagName).trim().replace(/\s+/g, ' ').slice(0, 30);
	const shown = (e: Element) => {
		if (e.closest('[hidden], [inert], [aria-hidden=true]') || (e as HTMLButtonElement).disabled) return false;
		const s = getComputedStyle(e);
		const r = e.getBoundingClientRect();
		if (s.visibility === 'hidden' || r.width <= 2 || r.height <= 2) return false;
		// Not when a scrolling ancestor clips it away, such as a list's rows scrolled out of view.
		for (let p = e.parentElement; p && p !== document.body; p = p.parentElement) {
			if (getComputedStyle(p).overflow === 'visible') continue;
			const q = p.getBoundingClientRect();
			if (r.bottom <= q.top || r.top >= q.bottom || r.right <= q.left || r.left >= q.right) return false;
		}
		return true;
	};
	// A control's target is the larger of itself and its label: a styled
	// checkbox hides the native input and lets the label take the click.
	const area = (e: Element) => {
		let best = e.getBoundingClientRect();
		for (const l of (e as HTMLInputElement).labels ?? []) {
			const r = l.getBoundingClientRect();
			if (r.width * r.height > best.width * best.height) best = r;
		}
		return best;
	};
	// WCAG 2.5.8 exempts a link inside a sentence.
	const inline = (e: Element) => {
		if (getComputedStyle(e).display !== 'inline') return false;
		let block = e.parentElement;
		while (block && getComputedStyle(block).display === 'inline') block = block.parentElement;
		return !!block && (block.textContent || '').trim().length > (e.textContent || '').trim().length + 2;
	};
	const targets = [...document.querySelectorAll(sel)].filter((e) => shown(e) && (getComputedStyle(e).opacity !== '0' || ((e as HTMLInputElement).labels?.length ?? 0) > 0));
	const rects = new Map(targets.map((e) => [e, area(e)]));
	const small = targets.filter((e) => {
		const r = rects.get(e)!;
		return (r.width < 23.5 || r.height < 23.5) && !inline(e);
	});
	// The spacing exception: a 24px circle on an undersized target touches no other target or circle.
	const center = (r: DOMRect) => [r.left + r.width / 2, r.top + r.height / 2];
	const found: string[] = [];
	for (const e of small) {
		const r = rects.get(e)!;
		const [cx, cy] = center(r);
		const crowded = targets.some((o) => {
			if (o === e || o.contains(e) || e.contains(o)) return false;
			const q = rects.get(o)!;
			// One target inside the other, such as a link in a checkbox's label.
			const inside = (a: DOMRect, b: DOMRect) => a.left >= b.left - 0.5 && a.right <= b.right + 0.5 && a.top >= b.top - 0.5 && a.bottom <= b.bottom + 0.5;
			if (inside(q, r) || inside(r, q)) return false;
			const dx = Math.max(q.left - cx, 0, cx - q.right);
			const dy = Math.max(q.top - cy, 0, cy - q.bottom);
			if (Math.hypot(dx, dy) < 12) return true;
			if (small.includes(o)) {
				const [ox, oy] = center(q);
				return Math.hypot(ox - cx, oy - cy) < 24;
			}
			return false;
		});
		if (crowded) found.push(`"${name(e)}" is ${Math.round(r.width)}x${Math.round(r.height)}px with another target within 12px`);
	}
	return [...new Set(found)];
}

// Records how every element looks before anything has focus, so a ring
// that appears on focus can be told from a resting shadow or border.
function snapshot() {
	const w = window as unknown as { __rest: WeakMap<Element, string[]> };
	w.__rest = new WeakMap();
	for (const e of document.querySelectorAll('*')) {
		const s = getComputedStyle(e);
		w.__rest.set(e, [`${s.outlineStyle} ${s.outlineWidth} ${s.outlineColor}`, s.boxShadow, s.borderColor]);
	}
}

function focusRing() {
	const el = document.activeElement;
	if (!el || el === document.body || el === document.documentElement) return { key: '', finding: '' };
	const key = (() => {
		const parts: string[] = [];
		for (let e: Element | null = el; e && e !== document.body; e = e.parentElement) parts.unshift(`${e.tagName}${e.parentElement ? [...e.parentElement.children].indexOf(e) : ''}`);
		return parts.join('/');
	})();
	const name = (e: Element) => (e.getAttribute('aria-label') || (e as HTMLElement).innerText || (e as HTMLInputElement).placeholder || (e as HTMLInputElement).value || e.getAttribute('title') || e.tagName).trim().replace(/\s+/g, ' ').slice(0, 30);
	const r0 = el.getBoundingClientRect();
	if (r0.width === 0 && r0.height === 0) return { key, finding: '' };
	const rest = (window as unknown as { __rest: WeakMap<Element, string[]> }).__rest;
	const canvas = document.createElement('canvas').getContext('2d', { willReadFrequently: true })!;
	const rgba = (c: string) => {
		canvas.clearRect(0, 0, 1, 1);
		canvas.fillStyle = '#000';
		canvas.fillStyle = c;
		canvas.fillRect(0, 0, 1, 1);
		const d = canvas.getImageData(0, 0, 1, 1).data;
		return [d[0], d[1], d[2], d[3] / 255];
	};
	const lum = ([r, g, b]: number[]) => {
		const f = (v: number) => ((v /= 255) <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4);
		return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b);
	};
	const backdrop = (e: Element | null) => {
		for (; e; e = e.parentElement) {
			const c = rgba(getComputedStyle(e).backgroundColor);
			if (c[3] > 0.5) return c;
		}
		return rgba(getComputedStyle(document.body).backgroundColor);
	};
	const over = (fg: number[], bg: number[]) => fg.slice(0, 3).map((v, i) => v * fg[3] + bg[i] * (1 - fg[3]));
	const contrast = (a: number[], b: number[]) => {
		const [x, y] = [lum(a), lum(b)];
		return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05);
	};

	// The ring may sit on the control, a row inside it, a sibling it styles
	// (a custom checkbox box), or a wrapper lit by :focus-within (a field frame).
	const candidates: Element[] = [el];
	if (el.firstElementChild) candidates.push(el.firstElementChild);
	if (el.nextElementSibling) candidates.push(el.nextElementSibling);
	for (let a = el.parentElement, i = 0; a && a !== document.body && i < 4; a = a.parentElement, i++) candidates.push(a);
	// Each colored part of the indicator, and whether it sits on the element's
	// own background or on its surroundings; out is how far it reaches outside.
	type Ring = { e: Element; parts: { color: string; self: boolean }[]; out: number };
	const ringOf = (e: Element): Ring | null => {
		const s = getComputedStyle(e);
		const before = rest.get(e);
		const ring: Ring = { e, parts: [], out: 0 };
		if (s.outlineStyle !== 'none' && parseFloat(s.outlineWidth) > 0 && rgba(s.outlineColor)[3] > 0 && before?.[0] !== `${s.outlineStyle} ${s.outlineWidth} ${s.outlineColor}`) {
			const out = (parseFloat(s.outlineOffset) || 0) + parseFloat(s.outlineWidth);
			ring.parts.push({ color: s.outlineColor, self: out <= 0 });
			ring.out = Math.max(ring.out, out);
		}
		if (s.boxShadow !== 'none' && before?.[1] !== s.boxShadow) {
			// Each shadow: a color, then offsets, blur and spread in px.
			for (const part of s.boxShadow.split(/,(?![^()]*\))/)) {
				const c = part.match(/(rgba?|oklch|oklab|lab|lch|color|hsla?)\([^)]*\)/)?.[0] ?? '';
				if (!c || rgba(c)[3] === 0) continue;
				const [x = 0, y = 0, blur = 0, spread = 0] = (part.replace(c, '').match(/-?[\d.]+px/g) ?? []).map(parseFloat);
				if (spread <= 0 && blur <= 0 && !x && !y) continue;
				const inset = /inset/.test(part);
				ring.parts.push({ color: c, self: inset });
				if (!inset) ring.out = Math.max(ring.out, spread + blur / 2 + Math.max(Math.abs(x), Math.abs(y)));
			}
		}
		// A border that changes color on focus counts too, as a field's does.
		if (before && before[2] !== s.borderColor)
			for (const side of ['Top', 'Right', 'Bottom', 'Left'] as const)
				if (parseFloat(s[`border${side}Width`]) >= 1) ring.parts.push({ color: s[`border${side}Color`], self: false });
		return ring.parts.length ? ring : null;
	};
	let ring: Ring | null = null;
	for (const c of candidates) if ((ring = ringOf(c))) break;
	if (!ring) {
		// A pseudo-element drawn on focus (a link's underline block, say).
		for (const p of ['::before', '::after']) {
			const s = getComputedStyle(el, p);
			if (s.content !== 'none' && ((s.outlineStyle !== 'none' && parseFloat(s.outlineWidth) > 0) || s.boxShadow !== 'none')) return { key, finding: '' };
		}
		return { key, finding: `"${name(el)}" <${el.tagName.toLowerCase()}> shows no focus ring` };
	}

	// The strongest part of the indicator against what it sits on; WCAG 1.4.11 asks 3:1.
	const lit = ring;
	const ratio = Math.max(
		...lit.parts.map((p) => {
			const bg = backdrop(p.self ? lit.e : lit.e.parentElement);
			return contrast(over(rgba(p.color), bg), bg);
		})
	);
	if (ratio < 3) return { key, finding: `"${name(el)}" focus ring contrast ${ratio.toFixed(2)}:1 against its background` };

	// Clipped by an ancestor that hides overflow.
	if (ring.out > 0) {
		const r = ring.e.getBoundingClientRect();
		const ext = { l: r.left - ring.out, t: r.top - ring.out, r: r.right + ring.out, b: r.bottom + ring.out };
		for (let a = ring.e.parentElement; a && a !== document.body && a !== document.documentElement; a = a.parentElement) {
			const s = getComputedStyle(a);
			if (s.overflowX === 'visible' && s.overflowY === 'visible') continue;
			const q = a.getBoundingClientRect();
			const clip = { l: q.left + parseFloat(s.borderLeftWidth), t: q.top + parseFloat(s.borderTopWidth), r: q.right - parseFloat(s.borderRightWidth), b: q.bottom - parseFloat(s.borderBottomWidth) };
			// Scrolled partly out of view: the browser scrolls it in, nothing to judge.
			if (r.left < clip.l - 0.5 || r.top < clip.t - 0.5 || r.right > clip.r + 0.5 || r.bottom > clip.b + 0.5) break;
			const cut = Math.max(clip.l - ext.l, clip.t - ext.t, ext.r - clip.r, ext.b - clip.b);
			if (cut > 1) return { key, finding: `"${name(el)}" focus ring is cut off by <${a.tagName.toLowerCase()} class="${(a.className || '').toString().trim()}">` };
		}
	}
	return { key, finding: '' };
}

function spilling() {
	const name = (e: Element) => {
		const text = ((e as HTMLElement).innerText || '').trim().replace(/\s+/g, ' ').slice(0, 30);
		return `<${e.tagName.toLowerCase()}${e.className && typeof e.className === 'string' ? ' class="' + e.className.trim().split(/\s+/).filter((c) => !c.startsWith('s-')).join(' ') + '"' : ''}>${text ? ' "' + text + '"' : ''}`;
	};
	// What flows inside a box: its own text and its children that are not
	// positioned out of the flow. A tooltip or badge placed absolutely
	// outside its anchor is a design, not a spill.
	// A negative margin pulls a child outward on purpose, such as a scroll box
	// that makes room for focus rings; it may stick out that far.
	const inFlow = (e: Element) => {
		const parts: { what: string; l: number; r: number }[] = [];
		for (const n of e.childNodes) {
			if (n.nodeType === Node.TEXT_NODE && n.textContent!.trim()) {
				const range = document.createRange();
				range.selectNodeContents(n);
				for (const q of range.getClientRects()) if (q.width > 0) parts.push({ what: `"${n.textContent!.trim().slice(0, 30)}"`, l: q.left, r: q.right });
			} else if (n instanceof Element) {
				const s = getComputedStyle(n);
				if (s.position === 'absolute' || s.position === 'fixed' || s.display === 'none' || s.visibility === 'hidden') continue;
				const q = n.getBoundingClientRect();
				if (q.width > 0 && q.height > 0) parts.push({ what: name(n), l: q.left + Math.max(0, -parseFloat(s.marginLeft)), r: q.right - Math.max(0, -parseFloat(s.marginRight)) });
			}
		}
		return parts;
	};
	// Content inside a scrolling box is meant to scroll, however wide.
	const scrolls = (e: Element) => {
		for (let a = e.parentElement; a && a !== document.body; a = a.parentElement) if (/auto|scroll/.test(getComputedStyle(a).overflowX)) return true;
		return false;
	};
	const hit: { e: Element; msg: string }[] = [];
	for (const e of document.body.querySelectorAll('*')) {
		const s = getComputedStyle(e);
		if (s.display === 'inline' || s.display === 'contents' || s.display === 'none' || s.visibility === 'hidden' || e.closest('[hidden]')) continue;
		// A box that clips or scrolls its content means to; so does one that ends text in an ellipsis.
		if (s.overflowX !== 'visible' || s.textOverflow === 'ellipsis' || scrolls(e)) continue;
		const q = e.getBoundingClientRect();
		if (q.width === 0 || q.height === 0) continue;
		const left = q.left + parseFloat(s.borderLeftWidth);
		const right = q.right - parseFloat(s.borderRightWidth);
		for (const p of inFlow(e)) {
			const out = Math.max(p.r - right, left - p.l);
			if (out > 1) {
				hit.push({ e, msg: `${p.what} sticks ${Math.round(out)}px out of ${name(e)}` });
				break;
			}
		}
	}
	// The innermost box that spills is the culprit; its ancestors only carry it along.
	return hit.filter((h) => !hit.some((o) => o !== h && h.e.contains(o.e))).map((h) => h.msg);
}

async function open(page: Page, path: string, theme: 'light' | 'dark' = 'light') {
	await page.emulateMedia({ colorScheme: theme });
	await page.goto(path);
	await page.waitForLoadState('networkidle');
	if (theme === 'dark') await page.getByTestId('theme').click();
	// Transitions would show a ring halfway in.
	await page.addStyleTag({ content: '*, *::before, *::after { transition: none !important; animation: none !important; }' });
}

test('no page is wider than a phone', async ({ page }) => {
	// Every page in turn: more than the default 30 s when the whole suite runs in parallel.
	test.setTimeout(90_000);
	await page.setViewportSize({ width: 375, height: 800 });
	const found: string[] = [];
	for (const path of pages) {
		await open(page, path);
		for (const m of await page.evaluate(overflowing)) found.push(`${path}: ${m}`);
	}
	expect(found).toEqual([]);
});

test('tap targets are at least 24px on a phone', async ({ page }) => {
	// Every page in turn: more than the default 30 s when the whole suite runs in parallel.
	test.setTimeout(90_000);
	await page.setViewportSize({ width: 375, height: 800 });
	const found: string[] = [];
	for (const path of pages) {
		await open(page, path);
		for (const m of await page.evaluate(smallTargets)) found.push(`${path}: ${m}`);
	}
	expect(found).toEqual([]);
});

// One test per page and theme: tabbing through a page takes a while, and these run in parallel.
for (const theme of ['light', 'dark'] as const)
	for (const path of pages)
		test(`everything the keyboard reaches on ${path} shows a focus ring in ${theme} mode`, async ({ page }) => {
			await page.setViewportSize({ width: 1280, height: 900 });
			await open(page, path, theme);
			// Clicking the theme toggle left focus on it; start from the top.
			await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
			await page.evaluate(snapshot);
			const found: string[] = [];
			const seen = new Set<string>();
			let last = '';
			for (let i = 0; i < 200; i++) {
				await page.keyboard.press('Tab');
				let { key, finding } = await page.evaluate(focusRing);
				// A code editor keeps Tab for indenting; Escape lets the next Tab leave.
				if (key && key === last) {
					await page.keyboard.press('Escape');
					await page.keyboard.press('Tab');
					({ key, finding } = await page.evaluate(focusRing));
				}
				last = key;
				if (key && seen.has(key)) break;
				seen.add(key);
				if (finding) found.push(`${path}: ${finding}`);
			}
			expect([...new Set(found)]).toEqual([]);
		});

for (const width of [1280, 375])
	test(`no text spills out of its box at ${width}px`, async ({ page }) => {
		test.setTimeout(90_000);
		await page.setViewportSize({ width, height: 900 });
		const found: string[] = [];
		for (const path of pages) {
			await open(page, path);
			for (const m of await page.evaluate(spilling)) found.push(`${path}: ${m}`);
		}
		expect(found).toEqual([]);
	});

test("a menu in the header's brand keeps its own link and text styles", async ({ page }) => {
	await page.goto('/layout');
	const header = page.locator('.header-demo .tern-header');
	// A menu opens in the top layer but stays a DOM descendant of the brand,
	// so the brand's styles for its own link must not reach the menu's links.
	const styles = await header.evaluate((h) => {
		const brand = h.querySelector('.brand')!;
		const menu = document.createElement('div');
		menu.setAttribute('popover', 'manual');
		menu.innerHTML = '<a href="/data">Data</a><a href="/form">Form</a>';
		brand.append(menu);
		menu.showPopover();
		const link = menu.querySelector('a')!;
		const own = brand.querySelector(':scope > a')!;
		const pick = (el: Element) => {
			const s = getComputedStyle(el);
			return { display: s.display, alignItems: s.alignItems, fontWeight: s.fontWeight, lineHeight: s.lineHeight, decoration: s.textDecorationLine };
		};
		const out = { menu: pick(menu), link: pick(link), own: pick(own) };
		menu.remove();
		return out;
	});
	// The brand's own link: a flex row of logo and name, not underlined.
	expect(styles.own.alignItems).toBe('center');
	expect(styles.own.decoration).toBe('none');
	expect(styles.link.display).toBe('inline');
	expect(styles.link.alignItems).toBe('normal');
	expect(styles.link.decoration).toBe('underline');
	expect(styles.menu.fontWeight).toBe('400');
	expect(styles.link.fontWeight).toBe('400');
});
