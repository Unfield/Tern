import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Locator, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

const favourites = (page: Page) => page.getByRole('list', { name: 'Favourites' });
const rooms = (page: Page) => page.getByRole('list', { name: 'Rooms' });
const names = (list: Locator) => list.locator(':scope > li .name').allInnerTexts();

/** Drags with the mouse from the middle of one row to the middle of another, in steps. */
async function drag(page: Page, from: Locator, to: Locator, below = true) {
	const a = (await from.boundingBox())!;
	const b = (await to.boundingBox())!;
	await page.mouse.move(a.x + a.width / 2, a.y + a.height / 2);
	await page.mouse.down();
	await page.mouse.move(a.x + a.width / 2, b.y + b.height * (below ? 0.85 : 0.15), { steps: 12 });
	await page.mouse.up();
}

for (const theme of ['light', 'dark'] as const) {
	test(`the sortable lists pass axe in ${theme} mode`, async ({ page }) => {
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/sortable');
		if (theme === 'dark') await page.getByTestId('theme').click();
		const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
		expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
	});
}

test('a row drags with the mouse, and the drop does not follow its link', async ({ page }) => {
	await page.goto('/sortable');
	const list = favourites(page);
	const rows = list.locator(':scope > li');
	await drag(page, rows.nth(0), rows.nth(2));
	await expect.poll(() => names(list)).toEqual(['Releases', 'Support', 'Design', 'Random', 'Ops']);
	await expect(page.getByTestId('favourite-moves')).toHaveText('Last move: design from 1 to 3');
	// The pointerup over the link didn't click it.
	expect(new URL(page.url()).hash).toBe('');
	// The moved room got an order between its new neighbours'.
	const orders = (await list.locator(':scope > li code').allInnerTexts()).map(Number);
	expect(orders[1]! < orders[2]! && orders[2]! < orders[3]!).toBe(true);
	await expect(page.getByText('Dropped Design at position 3 of 5.')).toBeAttached();

	// Upwards, from the last row to the first.
	await drag(page, rows.nth(4), rows.nth(0), false);
	await expect.poll(() => names(list)).toEqual(['Ops', 'Releases', 'Support', 'Design', 'Random']);
});

test('links and buttons in a row stay clickable', async ({ page }) => {
	await page.goto('/sortable');
	await favourites(page).getByRole('link', { name: /Support/ }).click();
	await expect(page).toHaveURL(/#support$/);
	// A press that moves less than the threshold is still a click.
	const link = favourites(page).getByRole('link', { name: /Random/ });
	const box = (await link.boundingBox())!;
	await page.mouse.move(box.x + 20, box.y + 10);
	await page.mouse.down();
	await page.mouse.move(box.x + 22, box.y + 11);
	await page.mouse.up();
	await expect(page).toHaveURL(/#random$/);
	expect(await names(favourites(page))).toEqual(['Design', 'Releases', 'Support', 'Random', 'Ops']);
});

test('the keyboard picks a row up, moves it and drops it, announcing each step', async ({ page }) => {
	await page.goto('/sortable');
	const list = favourites(page);
	const live = page.locator('.tern-sortable [aria-live]').first();
	const handle = list.getByRole('button', { name: 'Move Design, position 1 of 5' });
	await expect(handle).toHaveAttribute('aria-describedby', /help/);
	await handle.focus();
	await page.keyboard.press('Space');
	await expect(handle).toHaveAttribute('aria-pressed', 'true');
	await expect(live).toHaveText('Picked up Design, position 1 of 5. Arrow keys move it, Space drops it, Escape cancels.');
	await page.keyboard.press('ArrowDown');
	await expect(live).toHaveText('Design, position 2 of 5.');
	await page.keyboard.press('ArrowDown');
	await expect(live).toHaveText('Design, position 3 of 5.');
	// Nothing changes until the drop.
	expect(await names(list)).toEqual(['Design', 'Releases', 'Support', 'Random', 'Ops']);
	await page.keyboard.press('Space');
	await expect(live).toHaveText('Dropped Design at position 3 of 5.');
	await expect.poll(() => names(list)).toEqual(['Releases', 'Support', 'Design', 'Random', 'Ops']);
	// Focus stays on the moved row's handle, whose name has its new position.
	await expect(list.getByRole('button', { name: 'Move Design, position 3 of 5' })).toBeFocused();

	// Escape puts it back.
	await page.keyboard.press('Enter');
	await page.keyboard.press('End');
	await expect(live).toHaveText('Design, position 5 of 5.');
	await page.keyboard.press('Escape');
	await expect(live).toHaveText('Move of Design cancelled. Back at position 3 of 5.');
	expect(await names(list)).toEqual(['Releases', 'Support', 'Design', 'Random', 'Ops']);
	await expect(page.getByTestId('favourite-moves')).toHaveText('Last move: design from 1 to 3');
});

test('dragging near the edge of a scrolling list scrolls it', async ({ page }) => {
	await page.goto('/sortable');
	const list = rooms(page);
	const scroller = page.getByTestId('rooms-scroll');
	await scroller.scrollIntoViewIfNeeded();
	const s = (await scroller.boundingBox())!;
	const first = (await list.locator(':scope > li').first().boundingBox())!;
	await page.mouse.move(first.x + first.width / 2, first.y + first.height / 2);
	await page.mouse.down();
	await page.mouse.move(first.x + first.width / 2, s.y + s.height - 6, { steps: 10 });
	await expect.poll(() => scroller.evaluate((el) => el.scrollTop), { timeout: 5000 }).toBeGreaterThan(100);
	await page.mouse.up();
	const after = await names(list);
	expect(after.indexOf('Ada Lovelace')).toBeGreaterThan(4);
});

test('a room’s Move submenu moves it, and its first moves are off at the top', async ({ page }) => {
	await page.goto('/sortable');
	const row = rooms(page).locator(':scope > li', { hasText: 'Platform team' });
	await row.scrollIntoViewIfNeeded();
	await row.locator('.chat').click({ button: 'right' });
	const menu = page.getByRole('menu', { name: 'Actions for Platform team' });
	await expect(menu).toBeVisible();
	await menu.getByRole('menuitem', { name: 'Move' }).click();
	await page.getByRole('menuitem', { name: 'To top' }).click();
	await expect(page.getByTestId('room-moves')).toHaveText('Last move: Platform team (3) from 3 to 1');
	expect((await names(rooms(page)))[0]).toBe('Platform team');
	const top = rooms(page).locator(':scope > li', { hasText: 'Platform team' });
	await top.locator('.chat').click({ button: 'right' });
	await page.getByRole('menu', { name: 'Actions for Platform team' }).getByRole('menuitem', { name: 'Move' }).click();
	await expect(page.getByRole('menuitem', { name: 'Up', exact: true })).toBeDisabled();
	await expect(page.getByRole('menuitem', { name: 'Down', exact: true })).toBeEnabled();
});

test.describe('touch', () => {
	test.use({ hasTouch: true, viewport: { width: 375, height: 740 } });

	/** Touches with a real touch point through Chrome's DevTools protocol, so the page gets touch pointer events. */
	async function finger(page: Page) {
		const cdp = await page.context().newCDPSession(page);
		const at = (type: 'touchStart' | 'touchMove' | 'touchEnd', x: number, y: number) =>
			cdp.send('Input.dispatchTouchEvent', { type, touchPoints: type === 'touchEnd' ? [] : [{ x, y, id: 1 }] });
		return {
			down: (x: number, y: number) => at('touchStart', x, y),
			move: async (x0: number, y0: number, x1: number, y1: number, steps = 10) => {
				for (let i = 1; i <= steps; i++) {
					await at('touchMove', x0 + ((x1 - x0) * i) / steps, y0 + ((y1 - y0) * i) / steps);
					await page.waitForTimeout(16);
				}
			},
			up: () => at('touchEnd', 0, 0)
		};
	}

	async function rowCenter(page: Page, name: string) {
		const row = rooms(page).locator(':scope > li', { hasText: name });
		await row.scrollIntoViewIfNeeded();
		const b = (await row.boundingBox())!;
		return { x: b.x + b.width / 2, y: b.y + b.height / 2, h: b.height };
	}

	test('a long press without moving opens the row’s context menu, and moves nothing', async ({ page }) => {
		await page.goto('/sortable');
		const before = await names(rooms(page));
		const f = await finger(page);
		const c = await rowCenter(page, 'Grace Hopper');
		await f.down(c.x, c.y);
		await page.waitForTimeout(800);
		await f.up();
		await expect(page.getByRole('menu', { name: 'Actions for Grace Hopper' })).toBeVisible();
		expect(await names(rooms(page))).toEqual(before);
		await expect(page.getByTestId('room-moves')).toHaveText('Last move: none yet');
	});

	test('holding and then moving drags the row, and the menu does not open', async ({ page }) => {
		await page.goto('/sortable');
		const f = await finger(page);
		const c = await rowCenter(page, 'Ada Lovelace');
		await f.down(c.x, c.y);
		// Held long enough to drag (the row lifts), not yet for the menu.
		await expect(rooms(page).locator(':scope > li.lifted')).toHaveCount(1);
		await f.move(c.x, c.y, c.x, c.y + c.h * 2.2);
		await page.waitForTimeout(400); // past the menu's long press
		await expect(page.getByRole('menu')).toHaveCount(0);
		await f.up();
		await expect.poll(() => names(rooms(page)).then((n) => n.slice(0, 3))).toEqual(['Grace Hopper', 'Platform team', 'Ada Lovelace']);
		await expect(page.getByRole('menu')).toHaveCount(0);
	});

	test('moving after the menu opened closes it and drags', async ({ page }) => {
		await page.goto('/sortable');
		const f = await finger(page);
		const c = await rowCenter(page, 'Ada Lovelace');
		await f.down(c.x, c.y);
		await page.waitForTimeout(800);
		await expect(page.getByRole('menu', { name: 'Actions for Ada Lovelace' })).toBeVisible();
		await f.move(c.x, c.y, c.x, c.y + c.h * 1.2);
		await expect(page.getByRole('menu')).toHaveCount(0);
		await f.up();
		await expect.poll(() => names(rooms(page)).then((n) => n.slice(0, 2))).toEqual(['Grace Hopper', 'Ada Lovelace']);
	});

	test('a quick swipe scrolls instead of dragging', async ({ page }) => {
		await page.goto('/sortable');
		const before = await names(rooms(page));
		const f = await finger(page);
		const c = await rowCenter(page, 'Platform team');
		await f.down(c.x, c.y);
		await f.move(c.x, c.y, c.x, c.y - 120, 6);
		await f.up();
		await page.waitForTimeout(300);
		expect(await names(rooms(page))).toEqual(before);
		await expect(page.getByRole('menu')).toHaveCount(0);
	});

	test('the handle drags at once', async ({ page }) => {
		await page.goto('/sortable');
		const handle = rooms(page).getByRole('button', { name: 'Move Ada Lovelace, position 1 of 12' });
		await handle.scrollIntoViewIfNeeded();
		const b = (await handle.boundingBox())!;
		const c = await rowCenter(page, 'Ada Lovelace');
		const f = await finger(page);
		await f.down(b.x + b.width / 2, b.y + b.height / 2);
		await f.move(b.x + b.width / 2, b.y + b.height / 2, b.x + b.width / 2, b.y + b.height / 2 + c.h * 1.2);
		await f.up();
		await expect.poll(() => names(rooms(page)).then((n) => n.slice(0, 2))).toEqual(['Grace Hopper', 'Ada Lovelace']);
	});
});

test('a row dragged to the very end is last, from the top and from the middle, also past the list', async ({ page }) => {
	await page.goto('/sortable');
	const list = favourites(page);
	const rows = list.locator(':scope > li');
	// To the last row's bottom edge.
	await drag(page, rows.nth(0), rows.nth(4));
	await expect.poll(() => names(list)).toEqual(['Releases', 'Support', 'Random', 'Ops', 'Design']);
	await expect(page.getByTestId('favourite-moves')).toHaveText('Last move: design from 1 to 5');
	const orders = (await list.locator(':scope > li code').allInnerTexts()).map(Number);
	expect(orders[4]!).toBeGreaterThan(orders[3]!);
	expect(orders[4]!).toBeLessThan(1);
	// From the middle, to well below the list.
	const a = (await rows.nth(2).boundingBox())!;
	const l = (await list.boundingBox())!;
	await page.mouse.move(a.x + a.width / 2, a.y + a.height / 2);
	await page.mouse.down();
	await page.mouse.move(a.x + a.width / 2, l.y + l.height + 120, { steps: 12 });
	await page.mouse.up();
	await expect.poll(() => names(list)).toEqual(['Releases', 'Support', 'Ops', 'Design', 'Random']);
	await expect(page.getByTestId('favourite-moves')).toHaveText('Last move: random from 3 to 5');
	// And to the top, from above the list.
	// Measured again: the page scrolled while the row was held near its edge, further on a slow machine.
	await list.evaluate((el) => el.scrollIntoView({ block: 'center', behavior: 'instant' }));
	const z = (await rows.nth(4).boundingBox())!;
	const top = (await list.boundingBox())!.y;
	await page.mouse.move(z.x + z.width / 2, z.y + z.height / 2);
	await page.mouse.down();
	await page.mouse.move(z.x + z.width / 2, top - 80, { steps: 12 });
	await page.mouse.up();
	await expect.poll(() => names(list)).toEqual(['Random', 'Releases', 'Support', 'Ops', 'Design']);
});

test('without handles the whole row drags, rows have a gap, and the keyboard still moves them', async ({ page }) => {
	await page.goto('/sortable');
	const list = page.getByRole('list', { name: 'Spaces' });
	const rows = list.locator(':scope > li');
	const spaceNames = () => list.locator(':scope > li .name').allInnerTexts();
	await list.scrollIntoViewIfNeeded();
	// No visible handle.
	const handle = list.getByRole('button', { name: 'Move Home, position 1 of 5' });
	expect((await handle.boundingBox())!.width).toBeLessThanOrEqual(1);
	// A gap between rows.
	const r0 = (await rows.nth(0).boundingBox())!;
	const r1 = (await rows.nth(1).boundingBox())!;
	expect(r1.y - (r0.y + r0.height)).toBeGreaterThanOrEqual(7);
	// The row drags, to the end.
	await drag(page, rows.nth(0), rows.nth(4));
	await expect.poll(spaceNames).toEqual(['Work', 'Family', 'Projects', 'Archive', 'Home']);
	await expect(page.getByTestId('space-moves')).toHaveText('Last move: home from 1 to 5');
	// The keyboard: the handle shows while focused.
	const work = list.getByRole('button', { name: 'Move Work, position 1 of 5' });
	await work.focus();
	await page.keyboard.press('Tab');
	await page.keyboard.press('Shift+Tab');
	await expect(work).toBeFocused();
	expect((await work.boundingBox())!.width).toBeGreaterThan(10);
	await page.keyboard.press('Space');
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('Space');
	await expect.poll(spaceNames).toEqual(['Family', 'Work', 'Projects', 'Archive', 'Home']);
});

/** Fires the reorder event Tern Native's host sends a list in reorder mode. */
function nativeMove(list: Locator, from: number, to: number) {
	return list.evaluate((el, d) => el.dispatchEvent(new CustomEvent('reorder', { detail: d })), { from, to });
}

test('editing puts the lists in Tern Native reorder mode, whose moves reach onreorder', async ({ page }) => {
	await page.goto('/sortable');
	const list = rooms(page);
	await expect(list).not.toHaveAttribute('data-native-reorder');
	await expect(list).not.toHaveAttribute('data-native-reorder-labels');
	// Not editing: a move from the host is ignored.
	await nativeMove(list, 0, 2);
	await expect(page.getByTestId('room-moves')).toHaveText('Last move: none yet');

	await page.getByRole('button', { name: 'Reorder' }).click();
	await expect(page.getByRole('button', { name: 'Done' })).toBeVisible();
	for (const l of [favourites(page), list, page.getByRole('list', { name: 'Spaces' })]) {
		await expect(l).toHaveAttribute('data-native-reorder', '');
		await expect(l).toHaveAttribute('data-native-reorder-labels', 'Move up|Move down|Move to top|Move to bottom');
	}
	const before = await names(list);
	await nativeMove(list, 0, 2);
	await expect.poll(() => names(list)).toEqual([before[1], before[2], before[0], ...before.slice(3)]);
	await expect(page.getByTestId('room-moves')).toHaveText(`Last move: ${before[0]} (1) from 1 to 3`);
	await expect(page.getByText(`Dropped ${before[0]} at position 3 of 12.`)).toBeAttached();
	// A move to where the row is, or out of the list, is ignored.
	await nativeMove(list, 3, 3);
	await nativeMove(list, 0, 12);
	await expect(page.getByTestId('room-moves')).toHaveText(`Last move: ${before[0]} (1) from 1 to 3`);

	// In a browser rows still drag with the mouse while editing. The click
	// on Reorder scrolled the page: back to the top, away from the edge
	// where a drag scrolls the window.
	await page.evaluate(() => window.scrollTo(0, 0));
	const favs = favourites(page);
	const rows = favs.locator(':scope > li');
	await drag(page, rows.nth(0), rows.nth(1));
	await expect.poll(() => names(favs)).toEqual(['Releases', 'Design', 'Support', 'Random', 'Ops']);

	await page.getByRole('button', { name: 'Done' }).click();
	await expect(page.getByRole('button', { name: 'Reorder' })).toBeVisible();
	await expect(list).not.toHaveAttribute('data-native-reorder');
	await nativeMove(list, 0, 1);
	await expect(page.getByTestId('room-moves')).toHaveText(`Last move: ${before[0]} (1) from 1 to 3`);
});

test('editing shows the handles of a list without them', async ({ page }) => {
	await page.goto('/sortable');
	const handle = page.getByRole('list', { name: 'Spaces' }).getByRole('button', { name: /^Move Home/ });
	expect((await handle.boundingBox())!.width).toBeLessThanOrEqual(1);
	await page.getByRole('button', { name: 'Reorder' }).click();
	expect((await handle.boundingBox())!.width).toBeGreaterThan(10);
	// The keyboard moves rows as before.
	await handle.focus();
	await page.keyboard.press('Space');
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('Space');
	await expect(page.getByTestId('space-moves')).toHaveText('Last move: home from 1 to 2');
	await page.getByRole('button', { name: 'Done' }).click();
	await expect.poll(async () => (await handle.boundingBox())!.width).toBeLessThanOrEqual(1);
});

test('the bar menu sorts the rooms by name', async ({ page }) => {
	await page.goto('/sortable');
	await page.getByRole('button', { name: 'Sort rooms by name' }).click();
	const sorted = [...(await names(rooms(page)))].sort((a, b) => a.localeCompare(b));
	await expect.poll(() => names(rooms(page))).toEqual(sorted);
});
