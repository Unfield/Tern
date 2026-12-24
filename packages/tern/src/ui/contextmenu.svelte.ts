import { mount, unmount, untrack } from 'svelte';
import type { Attachment } from 'svelte/attachments';
import { native } from '../device/index.js';
import { tb } from '../runtime/i18n.svelte.js';
import MenuList from './MenuList.svelte';
import NativeMenu from './NativeMenu.svelte';
import { LONG_PRESS, onPressTaken, type MenuClose, type MenuItem } from './menu.js';

const EDITABLE = 'input, textarea, select, [contenteditable]:not([contenteditable="false"])';

/**
 * Whether a right-click or long press should get the browser's own menu
 * rather than the app's: in a text field, on a link (to open it in a new
 * tab or copy it; links: true gives links the app's menu), on selected
 * text (to copy it), and with Shift held, the usual way to ask for the
 * browser's menu.
 */
export function wantsBrowserMenu(e: MouseEvent | PointerEvent, links = false): boolean {
	if (e.shiftKey) return true;
	const t = e.target as Element | null;
	if (t?.closest?.(EDITABLE)) return true;
	const sel = typeof getSelection === 'function' ? getSelection() : null;
	if (!links && t?.closest?.('a[href]')) return true;
	return !!sel && !sel.isCollapsed && sel.toString().trim() !== '' && !!t && sel.containsNode(t, true);
}

let seq = 0;

export type ContextMenuOptions = {
	/** Names the menu for screen readers, such as "Actions for invoice.pdf". */
	label?: string;
	/** Opens this menu on links inside the element too, instead of the browser's (open in a new tab, copy the link). Fields, selected text and Shift still get the browser's. */
	links?: boolean;
};

/** The items, or a function that returns them, read when the menu opens and followed while it is open. */
export type ContextMenuItems = MenuItem[] | (() => MenuItem[]);

type Controller = { attached: number; set: (items: ContextMenuItems, options: ContextMenuOptions) => void; destroy: () => void };
const controllers = new WeakMap<HTMLElement, Controller>();

/**
 * A context menu on the element it's attached to, with the items a Menu
 * takes: `<tr {@attach contextMenu(items)}>`. It adds no element around it,
 * so it fits table rows and list items. Right-click, a long press,
 * Shift+F10 or the menu key opens it; the browser's own menu stays in text
 * fields, on links (unless links: true), on selected text and with Shift.
 * In Tern Native the platform's menu shows the items (NativeMenu's markup,
 * added inside the element).
 *
 * Changed items never close an open menu: it updates in place. Svelte runs
 * an attachment again when what its expression reads changes; this one
 * keeps its listeners and its open menu across that, per element. Pass a
 * function, `contextMenu(() => items)`, for a live list (a chat, logs):
 * the attachment then doesn't run again at all, and the open menu follows
 * the items.
 */
export function contextMenu(items: ContextMenuItems, options: ContextMenuOptions = {}): Attachment<HTMLElement> {
	return (el) => {
		let c = controllers.get(el);
		if (!c) {
			c = control(el);
			controllers.set(el, c);
		}
		const ctl = c;
		ctl.attached++;
		ctl.set(items, options);
		return () => {
			ctl.attached--;
			// Svelte runs the attachment again right after this when only its
			// arguments changed: wait for that before closing anything.
			queueMicrotask(() => {
				if (ctl.attached > 0 || controllers.get(el) !== ctl) return;
				controllers.delete(el);
				ctl.destroy();
			});
		};
	};
}

function control(el: HTMLElement): Controller {
	let source = $state.raw<ContextMenuItems>([]);
	let options = $state.raw<ContextMenuOptions>({});
	const read = () => (typeof source === 'function' ? source() : source);

	if (native) {
		const m = mount(NativeMenu, {
			target: el,
			props: {
				get items() {
					return read();
				}
			}
		});
		return {
			attached: 0,
			set: (i, o) => ((source = i), (options = o)),
			destroy: () => void unmount(m)
		};
	}

	let menu: Record<string, unknown> | null = null;
	let returnTo: HTMLElement | null = null;
	let press: { timer: ReturnType<typeof setTimeout>; x: number; y: number; id: number } | null = null;
	let openedBy: number | null = null;
	const id = `tern-context-a${++seq}`;

	const close = (how: MenuClose) => {
		if (!menu) return;
		const m = menu;
		menu = null;
		openedBy = null;
		// It plays its exit (out:floatOut) and is removed after.
		void unmount(m, { outro: true });
		if (how.returnFocus) returnTo?.focus();
	};
	const openAt = (x: number, y: number, by: number | null = null) => {
		close({ all: true, returnFocus: false });
		returnTo = document.activeElement as HTMLElement | null;
		openedBy = by;
		// A menu still playing its exit closes only itself, not the one
		// open now. Its items follow the attachment's.
		const m: Record<string, unknown> = mount(MenuList, {
			target: document.body,
			props: {
				get items() {
					return read();
				},
				id,
				get label() {
					return options.label ?? tb('tern.ui.contextMenu.label');
				},
				anchor: { x, y },
				onclose: (how: MenuClose) => menu === m && close(how)
			}
		});
		menu = m;
	};
	const cancelPress = () => {
		if (press) clearTimeout(press.timer);
		press = null;
	};
	// No items: the browser's menu.
	const empty = () => untrack(read).length === 0;

	const oncontextmenu = (e: MouseEvent) => {
		if (empty() || wantsBrowserMenu(e, options.links)) return cancelPress();
		e.preventDefault();
		const by = press?.id ?? null;
		cancelPress();
		openAt(e.clientX, e.clientY, by);
	};
	const onpointerdown = (e: PointerEvent) => {
		if (e.pointerType !== 'touch' || empty() || wantsBrowserMenu(e, options.links)) return;
		cancelPress();
		const { clientX: x, clientY: y, pointerId: pid } = e;
		press = { x, y, id: pid, timer: setTimeout(() => ((press = null), openAt(x, y, pid)), LONG_PRESS) };
	};
	const onpointermove = (e: PointerEvent) => {
		if (press && press.id === e.pointerId && Math.hypot(e.clientX - press.x, e.clientY - press.y) > 8) cancelPress();
	};
	const release = (e: PointerEvent) => {
		cancelPress();
		if (openedBy === e.pointerId) openedBy = null;
	};
	const onkeydown = (e: KeyboardEvent) => {
		if (!((e.key === 'F10' && e.shiftKey) || e.key === 'ContextMenu')) return;
		if (empty() || (e.target as Element | null)?.closest?.(EDITABLE)) return;
		e.preventDefault();
		const r = (e.target as HTMLElement).getBoundingClientRect();
		openAt(r.left + 8, r.bottom);
	};
	const stopTaken = onPressTaken((pid) => {
		if (press?.id === pid) cancelPress();
		if (openedBy === pid) close({ all: true, returnFocus: false });
	});

	const on = [
		['contextmenu', oncontextmenu],
		['pointerdown', onpointerdown],
		['pointermove', onpointermove],
		['pointerup', release],
		['pointercancel', release],
		['keydown', onkeydown]
	] as const;
	for (const [type, fn] of on) el.addEventListener(type, fn as EventListener);
	el.style.setProperty('-webkit-touch-callout', 'none');
	return {
		attached: 0,
		set: (i, o) => ((source = i), (options = o)),
		destroy: () => {
			for (const [type, fn] of on) el.removeEventListener(type, fn as EventListener);
			stopTaken();
			cancelPress();
			close({ all: true, returnFocus: false });
		}
	};
}
