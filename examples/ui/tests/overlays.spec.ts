import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

test.use({ reducedMotion: 'reduce' });

async function audit(page: Page) {
	const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice']).analyze();
	expect(violations.map((v) => `${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(' ')).join(', ')})`)).toEqual([]);
}

for (const theme of ['light', 'dark'] as const) {
	test(`overlays pass axe in ${theme} mode, open and closed`, async ({ page }) => {
		const problems: string[] = [];
		page.on('console', (m) => (m.type() === 'error' || m.type() === 'warning') && problems.push(m.text()));
		page.on('pageerror', (e) => problems.push(e.message));
		await page.emulateMedia({ colorScheme: theme });
		await page.goto('/overlays');
		if (theme === 'dark') await page.getByTestId('theme').click();
		await audit(page);
		await page.getByRole('menuitem', { name: 'File' }).click();
		await page.getByRole('menuitem', { name: 'Open recent' }).press('ArrowRight');
		await expect(page.getByRole('menuitem', { name: 'budget.csv' })).toBeFocused();
		await audit(page);
		await page.keyboard.press('Escape');
		await page.keyboard.press('Escape');
		await page.getByTestId('popover-trigger').click();
		await audit(page);
		await page.keyboard.press('Escape');
		await page.getByTestId('open-sheet').click();
		await audit(page);
		expect(problems).toEqual([]);
	});
}

test('the menubar follows the ARIA pattern', async ({ page }) => {
	await page.goto('/overlays');
	const file = page.getByRole('menuitem', { name: 'File' });
	await file.focus();
	// Arrow keys move along the bar; only one item is in the tab order.
	await page.keyboard.press('ArrowRight');
	await expect(page.getByRole('menuitem', { name: 'Edit' })).toBeFocused();
	await expect(file).toHaveAttribute('tabindex', '-1');
	await page.keyboard.press('ArrowLeft');
	await page.keyboard.press('Enter');
	await expect(page.getByRole('menuitem', { name: /New file/ })).toBeFocused();
	// Disabled items are skipped.
	await page.keyboard.press('End');
	await expect(page.getByRole('menuitem', { name: 'Close window' })).toBeFocused();
	await page.keyboard.press('ArrowUp');
	await expect(page.getByRole('menuitem', { name: /Open recent/ })).toBeFocused();
	// Submenus open with ArrowRight and close with ArrowLeft.
	await page.keyboard.press('ArrowRight');
	await expect(page.getByRole('menuitem', { name: 'budget.csv' })).toBeFocused();
	await page.keyboard.press('ArrowLeft');
	await expect(page.getByRole('menuitem', { name: /Open recent/ })).toBeFocused();
	await expect(page.getByRole('menu', { name: 'Open recent' })).toHaveCount(0);
	// From a plain item, ArrowRight opens the next menu.
	await page.keyboard.press('Home');
	await page.keyboard.press('ArrowRight');
	await expect(page.getByRole('menuitem', { name: /Undo/ })).toBeFocused();
	await page.keyboard.press('ArrowRight');
	const wrap = page.getByRole('menuitemcheckbox', { name: 'Word wrap' });
	await expect(wrap).toBeFocused();
	await expect(wrap).toHaveAttribute('aria-checked', 'true');
	await expect(page.getByRole('group', { name: 'Zoom' }).getByRole('menuitemradio')).toHaveCount(3);
	await page.keyboard.press('Enter');
	await expect(page.getByRole('menuitem', { name: 'View' })).toBeFocused();
	await expect(page.getByTestId('last')).toContainText('wrap off');
	// Typing jumps to an item.
	await page.keyboard.press('ArrowLeft');
	await page.keyboard.press('ArrowLeft');
	await page.keyboard.press('Enter');
	await page.keyboard.type('c');
	await expect(page.getByRole('menuitem', { name: 'Close window' })).toBeFocused();
	await page.keyboard.press('Enter');
	await expect(page.getByTestId('last')).toContainText('Close window');
});

test('menus close on outside clicks and Tab', async ({ page }) => {
	await page.goto('/overlays');
	await page.getByRole('button', { name: 'View options' }).click();
	await expect(page.getByRole('menu')).toBeVisible();
	await page.getByRole('heading', { name: 'Overlays' }).click();
	await expect(page.getByRole('menu')).toHaveCount(0);
	await page.getByRole('button', { name: 'View options' }).press('Enter');
	await page.keyboard.press('Tab');
	await expect(page.getByRole('menu')).toHaveCount(0);
});

test('the context menu opens with the keyboard and returns focus', async ({ page }) => {
	await page.goto('/overlays');
	const area = page.getByTestId('context-area');
	await area.focus();
	await page.keyboard.press('Shift+F10');
	const menu = page.getByRole('menu', { name: 'Card actions' });
	await expect(menu).toBeVisible();
	await expect(page.getByRole('menuitem', { name: /Copy link/ })).toBeFocused();
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('Enter');
	await expect(area).toBeFocused();
	await expect(page.getByTestId('last')).toContainText('Duplicate');
	await area.click({ button: 'right' });
	await expect(menu).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(menu).toHaveCount(0);
});

test('the popover moves focus in and back out', async ({ page }) => {
	await page.goto('/overlays');
	const trigger = page.getByTestId('popover-trigger');
	await trigger.click();
	await expect(trigger).toHaveAttribute('aria-expanded', 'true');
	const popover = page.getByRole('dialog', { name: 'Dimensions' });
	await expect(popover).toBeVisible();
	await expect(page.getByTestId('popover-width')).toBeFocused();
	await page.getByTestId('popover-width').fill('480');
	await expect(page.getByTestId('width')).toHaveText('Width: 480px');
	await page.keyboard.press('Escape');
	await expect(popover).toHaveCount(0);
	await expect(trigger).toBeFocused();
	// The trigger toggles it.
	await trigger.click();
	await trigger.click();
	await expect(popover).toHaveCount(0);
});

test('the hover card opens on focus and closes on Escape', async ({ page }) => {
	await page.goto('/overlays');
	const link = page.getByRole('link', { name: '@ternkit' });
	await link.focus();
	await expect(page.getByText('Svelte on the client, Go on the server.')).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(page.getByText('Svelte on the client, Go on the server.')).toBeHidden();
});

test('the alert dialog starts on Cancel and waits for the action', async ({ page }) => {
	await page.goto('/overlays');
	const opener = page.getByTestId('open-alert');
	await opener.click();
	const alert = page.getByRole('alertdialog', { name: 'Remove Ada from the team?' });
	await expect(alert).toBeVisible();
	await expect(alert.getByRole('button', { name: 'Cancel' })).toBeFocused();
	await page.keyboard.press('Escape');
	await expect(alert).toBeHidden();
	await expect(opener).toBeFocused();
	await opener.click();
	await alert.getByRole('button', { name: 'Remove' }).click();
	await expect(alert).toBeHidden();
	await expect(page.getByTestId('removed')).toBeVisible();
	await expect(opener).toBeFocused();
});

test('Enter in the alert dialog\'s field confirms once the name matches', async ({ page }) => {
	await page.goto('/overlays');
	await page.getByTestId('open-delete').click();
	const alert = page.getByRole('alertdialog', { name: 'Delete the project acme?' });
	const field = alert.getByLabel('Type acme to confirm');
	await field.fill('acm');
	await field.press('Enter');
	await expect(alert).toBeVisible(); // not yet: the button is disabled
	await field.fill('acme');
	await field.press('Enter');
	await expect(alert).toBeHidden();
	await expect(page.getByTestId('deleted')).toBeVisible();
});

test('sheets and drawers are modal and close by dragging', async ({ page }) => {
	await page.goto('/overlays');
	await page.getByTestId('open-sheet').click();
	const sheet = page.getByRole('dialog', { name: 'Filters' });
	await expect(sheet).toBeVisible();
	const box = await sheet.boundingBox();
	const width = page.viewportSize()!.width;
	expect(Math.round(box!.x + box!.width)).toBe(width); // against the right edge
	for (let i = 0; i < 5; i++) {
		await page.keyboard.press('Tab');
		expect(await sheet.evaluate((d) => d.contains(document.activeElement))).toBe(true);
	}
	await page.keyboard.press('Escape');
	await page.getByTestId('open-drawer').click();
	const drawer = page.getByRole('dialog', { name: 'Share' });
	await expect(drawer).toBeVisible();
	const handle = drawer.locator('.handle');
	const h = (await handle.boundingBox())!;
	await page.mouse.move(h.x + h.width / 2, h.y + h.height / 2);
	await page.mouse.down();
	await page.mouse.move(h.x + h.width / 2, h.y + 300, { steps: 6 });
	await page.mouse.up();
	await expect(drawer).toBeHidden();
	await expect(page.getByTestId('open-drawer')).toBeFocused();
});

test('a backdrop click closes a dialog until something in it is edited', async ({ page }) => {
	await page.goto('/overlays');
	const dialog = page.getByRole('dialog', { name: 'Rename the project' });
	const field = dialog.getByLabel('New name');
	const outside = () => page.mouse.click(5, 5);
	// Untouched: a click outside closes it.
	await page.getByTestId('open-edit').click();
	await expect(dialog).toBeVisible();
	await outside();
	await expect(dialog).toBeHidden();
	// After typing, it stays open with what was typed.
	await page.getByTestId('open-edit').click();
	await field.fill('acme-two');
	await outside();
	await expect(dialog).toBeVisible();
	await expect(field).toHaveValue('acme-two');
	// Escape still closes it.
	await page.keyboard.press('Escape');
	await expect(dialog).toBeHidden();
	// Opening it again starts untouched.
	await page.getByTestId('open-edit').click();
	await expect(dialog).toBeVisible();
	await outside();
	await expect(dialog).toBeHidden();
	// The close button closes an edited dialog.
	await page.getByTestId('open-edit').click();
	await field.fill('x');
	await dialog.getByRole('button', { name: 'Close' }).click();
	await expect(dialog).toBeHidden();
});

test('a press that starts inside the dialog and ends outside does not close it', async ({ page }) => {
	await page.goto('/overlays');
	await page.getByTestId('open-edit').click();
	const dialog = page.getByRole('dialog', { name: 'Rename the project' });
	const f = (await dialog.getByLabel('New name').boundingBox())!;
	await page.mouse.move(f.x + 10, f.y + f.height / 2);
	await page.mouse.down();
	await page.mouse.move(5, 5, { steps: 4 });
	await page.mouse.up();
	await expect(dialog).toBeVisible();
});

test("dismissable 'always' closes an edited dialog, false never closes on the backdrop", async ({ page }) => {
	await page.goto('/overlays');
	const dialog = page.getByRole('dialog', { name: 'Rename the project' });
	const field = dialog.getByLabel('New name');
	await page.getByTestId('open-edit-always').click();
	await field.fill('acme-two');
	await page.mouse.click(5, 5);
	await expect(dialog).toBeHidden();
	await page.getByTestId('open-edit-never').click();
	await expect(dialog).toBeVisible();
	await page.mouse.click(5, 5);
	await expect(dialog).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(dialog).toBeHidden();
});

test('an open menu does not take the text styles of the cell its button sits in', async ({ page }) => {
	await page.goto('/overlays');
	await page.getByRole('button', { name: 'Actions for logs/2026-12-09.txt' }).click();
	const item = page.getByRole('menuitem', { name: /Copy key/ });
	await expect(item).toBeVisible();
	const style = await item.evaluate((el) => {
		const s = getComputedStyle(el.closest('[role=menu]')!);
		const label = el.querySelector('.label') ?? el;
		const l = getComputedStyle(label);
		return { align: l.textAlign, transform: s.textTransform, space: s.whiteSpace, spacing: s.letterSpacing, weight: s.fontWeight };
	});
	expect(style).toEqual({ align: 'start', transform: 'none', space: 'normal', spacing: 'normal', weight: '400' });
	await page.keyboard.press('Escape');
});

test('menus keep a check column only when something in them can be checked', async ({ page }) => {
	await page.goto('/overlays');
	await page.getByRole('button', { name: 'View options' }).click();
	const checkable = page.getByRole('menu');
	await expect(checkable.locator('.check').first()).toBeAttached();
	await page.keyboard.press('Escape');

	await page.getByRole('button', { name: 'Actions for logs/2026-12-09.txt' }).click();
	const plain = page.getByRole('menu');
	await expect(plain.getByRole('menuitem').first()).toBeVisible();
	await expect(plain.locator('.check')).toHaveCount(0);
	const [item, label] = [await plain.getByRole('menuitem').first().boundingBox(), await plain.locator('.label').first().boundingBox()];
	expect(label!.x - item!.x).toBeLessThan(14);
});

test('a menu with icon is a square button without a chevron, as tall as the buttons beside it', async ({ page }) => {
	await page.goto('/overlays/extras');
	for (const size of ['sm', 'md', 'lg']) {
		const row = page.getByTestId(`icons-${size}`);
		const menu = row.getByRole('button', { name: `More actions, ${size}` });
		const reply = await row.getByRole('button', { name: 'Reply' }).boundingBox();
		const box = (await menu.boundingBox())!;
		expect(Math.abs(box.height - reply!.height)).toBeLessThan(0.5);
		expect(Math.abs(box.width - box.height)).toBeLessThan(0.5);
		await expect(menu.locator('svg')).toHaveCount(0);
	}
	const menu = page.getByRole('button', { name: 'More actions, md' });
	await menu.click();
	await expect(page.getByRole('menuitem', { name: 'Edit' })).toBeVisible();
});

test('an alert dialog stacks what is inside it with a gap', async ({ page }) => {
	await page.goto('/overlays/extras');
	await page.getByRole('button', { name: 'Delete the project' }).click();
	const dialog = page.getByRole('alertdialog');
	await expect(dialog).toBeVisible();
	const field = (await dialog.getByLabel('Type acme to confirm').boundingBox())!;
	const alert = (await dialog.locator('.tern-alert').boundingBox())!;
	expect(alert.y - (field.y + field.height)).toBeGreaterThanOrEqual(15);
});

test('an alert dialog wraps buttons too wide for one line inside it', async ({ page }) => {
	await page.setViewportSize({ width: 1024, height: 768 });
	await page.goto('/overlays/extras');
	await page.getByRole('button', { name: 'Turn on encryption' }).click();
	const dialog = page.getByRole('alertdialog');
	await expect(dialog).toBeVisible();
	const panel = (await dialog.boundingBox())!;
	for (const name of ['Abbrechen', 'Verschlüsselung einschalten']) {
		const b = (await dialog.getByRole('button', { name }).boundingBox())!;
		expect(b.x).toBeGreaterThanOrEqual(panel.x);
		expect(b.x + b.width).toBeLessThanOrEqual(panel.x + panel.width + 0.5);
	}
});

test('an Empty with an illustration shows the drawing at its own width, without the badge', async ({ page }) => {
	await page.goto('/overlays/extras');
	const empty = page.locator('.tern-empty').filter({ hasText: 'No deploys yet' });
	const drawing = empty.getByTestId('drawing');
	await expect(drawing).toBeVisible();
	await expect(empty.getByTestId('badge')).toHaveCount(0);
	const box = (await drawing.boundingBox())!;
	expect(Math.round(box.width)).toBe(200);
	const wrap = empty.locator('.illustration');
	await expect(wrap).toHaveAttribute('aria-hidden', 'true');
	expect(await wrap.evaluate((el) => getComputedStyle(el).backgroundColor)).toBe('rgba(0, 0, 0, 0)');
	const title = (await empty.getByRole('heading', { name: 'No deploys yet' }).boundingBox())!;
	const gap = title.y - (box.y + box.height);
	expect(gap).toBeGreaterThan(10);
	expect(gap).toBeLessThan(14);
	// Without one, the icon keeps its round badge.
	const other = page.locator('.tern-empty').filter({ hasText: 'No members' }).locator('.icon');
	expect(await other.evaluate((el) => getComputedStyle(el).borderRadius)).toBe('50%');
});

// Closes the dialog and opens it again before the browser fires the first
// close event, which it does in a task of its own: only microtasks run between.
async function reopen(page: Page, dialog: string, close: { button: string } | 'hotkey', opener: string) {
	await page.getByTestId(opener).click();
	await expect(page.getByRole('dialog', { name: dialog }).or(page.getByRole('alertdialog', { name: dialog }))).toBeVisible();
	return async () => {
		await page.evaluate(
			async ({ close, opener }) => {
				const d = document.querySelector<HTMLDialogElement>('dialog:modal')!;
				const until = async (open: boolean) => {
					for (let i = 0; i < 1000 && d.open !== open; i++) await Promise.resolve();
					if (d.open !== open) throw new Error(`the dialog is not ${open ? 'open' : 'closed'}`);
				};
				const closed = new Promise((done) => d.addEventListener('close', done, { once: true }));
				if (close === 'hotkey') document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', code: 'KeyK', metaKey: true, bubbles: true, cancelable: true }));
				else [...d.querySelectorAll('button')].find((b) => b.textContent!.trim() === close.button)!.click();
				await until(false);
				document.querySelector<HTMLElement>(`[data-testid="${opener}"]`)!.click();
				await until(true);
				await closed;
				await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
			},
			{ close, opener }
		);
	};
}

test('a dialog opened again right after it closed stays open', async ({ page }) => {
	await page.goto('/overlays');
	await (await reopen(page, 'Rename the project', { button: 'Cancel' }, 'open-edit'))();
	const dialog = page.getByRole('dialog', { name: 'Rename the project' });
	await expect(dialog).toBeVisible();
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect(dialog).toBeHidden();
	// The state followed: it opens again.
	await page.getByTestId('open-edit').click();
	await expect(dialog).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(dialog).toBeHidden();
});

test('an alert dialog opened again right after it was confirmed still reports Cancel', async ({ page }) => {
	await page.goto('/overlays');
	const again = await reopen(page, 'Delete the project acme?', { button: 'Delete' }, 'open-delete');
	const dialog = page.getByRole('alertdialog', { name: 'Delete the project acme?' });
	await dialog.getByRole('textbox').fill('acme');
	await again();
	await expect(dialog).toBeVisible();
	await expect(page.getByTestId('last')).toContainText('nothing yet');
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect(dialog).toBeHidden();
	await expect(page.getByTestId('last')).toContainText('Keep the project');
});

test('the command palette opened again right after it closed stays open, with an empty search', async ({ page }) => {
	await page.goto('/inputs');
	const again = await reopen(page, 'Command palette', 'hotkey', 'open-palette');
	const palette = page.getByRole('dialog', { name: 'Command palette' });
	await palette.getByRole('combobox').fill('worker');
	await again();
	await expect(palette).toBeVisible();
	await expect(palette.getByRole('combobox')).toHaveValue('');
});
