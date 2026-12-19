import { expect, test } from '@playwright/test';

// Controls side by side in one row must be the same height and share a
// center line: a small button next to a default one looks like a mistake.
// A row that shows sizes on purpose carries data-mixed-sizes.
const pages = ['/', '/inputs', '/sizes', '/layout', '/data', '/overlays', '/devtools', '/flows', '/dashboards', '/inspect', '/time', '/apps', '/chat', '/pages', '/account', '/auth/signin', '/form', '/editor'];

function mismatches() {
	const control =
		'button:not([role=tab],[role=switch],[role=checkbox],[role=radio],[role=menuitem],[role=option],[role=gridcell]), a.tern-btn, input:not([type=checkbox],[type=radio],[type=hidden],[type=range],[type=color]), select, [role=combobox], [role=radiogroup], [role=group]';
	// What people see of a control: the outermost frame around it, such as an
	// InputGroup's border around its input, up to the row's child.
	const frame = (el: Element, child: Element) => {
		let seen = el;
		for (let n: Element | null = el; n && n !== child.parentElement; n = n.parentElement) if (parseFloat(getComputedStyle(n).borderTopWidth) > 0) seen = n;
		return seen;
	};
	const shown = (e: Element) => {
		const r = e.getBoundingClientRect();
		return r.width > 4 && r.height > 4 && getComputedStyle(e).visibility !== 'hidden' && !e.closest('[hidden], .tern-sr-only');
	};
	const name = (e: Element) => (e.getAttribute('aria-label') || (e as HTMLElement).innerText || (e as HTMLInputElement).placeholder || e.tagName).trim().replace(/\s+/g, ' ').slice(0, 30);
	const found: string[] = [];
	for (const row of document.querySelectorAll('*')) {
		const s = getComputedStyle(row);
		if (!/flex|grid/.test(s.display) || s.flexDirection.startsWith('column') || row.closest('[data-mixed-sizes]')) continue;
		// A row inside a field's frame holds buttons set into the field, smaller on purpose.
		if (parseFloat(s.borderTopWidth) > 0 && row.querySelector('input')) continue;
		const items: { el: Element; r: DOMRect }[] = [];
		for (const child of row.children) {
			if (!shown(child)) continue;
			const found = child.matches(control) ? child : child.querySelectorAll(control).length === 1 ? child.querySelector(control)! : null;
			if (!found || !shown(found)) continue;
			const el = frame(found, child);
			const r = el.getBoundingClientRect();
			// Only the control itself or a thin wrapper (a tooltip, a menu), not a card holding one.
			if (r.height > 64 || child.getBoundingClientRect().height > r.height + 4) continue;
			items.push({ el, r });
		}
		for (let i = 0; i < items.length; i++)
			for (let j = i + 1; j < items.length; j++) {
				const a = items[i].r;
				const b = items[j].r;
				if (a.bottom <= b.top || b.bottom <= a.top) continue; // wrapped onto another line
				if (a.left < b.right && b.left < a.right) continue; // one sits inside the other, such as a reveal button
				const dh = Math.abs(a.height - b.height);
				const dc = Math.abs(a.top + a.height / 2 - (b.top + b.height / 2));
				if (dh > 1 || dc > 1) found.push(`"${name(items[i].el)}" ${a.height}px and "${name(items[j].el)}" ${b.height}px, centers ${dc.toFixed(1)}px apart`);
			}
	}
	return [...new Set(found)];
}

for (const width of [1280, 375])
	test(`controls in a row match at ${width}px`, async ({ page }) => {
		await page.setViewportSize({ width, height: 900 });
		const found: string[] = [];
		for (const path of pages) {
			await page.goto(path);
			for (const m of await page.evaluate(mismatches)) found.push(`${path}: ${m}`);
		}
		expect(found).toEqual([]);
	});
