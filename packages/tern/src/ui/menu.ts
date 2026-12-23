import type { Snippet } from "svelte";

/** An entry in a Menu, ContextMenu or Menubar. */
export type MenuItem = {
  /** The text; also what typing a letter jumps to. */
  label?: string;
  /** Names the item for screen readers when its label says too little, such as an emoji: "React with 👍". */
  ariaLabel?: string;
  /** An icon before the label. In a row, the icon alone, named by the label. */
  icon?: Snippet;
  /**
   * The icon of the item in Tern Native's context menus: an SF Symbol's name, such as "trash", which Android
   * shows as its Material icon (see docs/native/platforms.md). In a row, an item without one shows its label.
   */
  nativeIcon?: string;
  onselect?: () => void;
  /** Makes the item a link. */
  href?: string;
  /** For a link: where it opens, such as "_blank" for a new tab, which also gets rel="noopener noreferrer". */
  target?: string;
  /** For a link: the page or app the user is on. It gets aria-current="page" and a check at the end, as the current app in an app switcher. */
  current?: boolean;
  /** Short text at the end of the item, such as the language chosen in a Language submenu. */
  detail?: string;
  danger?: boolean;
  disabled?: boolean;
  /** A keyboard shortcut to show, such as "⌘K". It's only shown: bind the key yourself. */
  shortcut?: string;
  /** For type "checkbox" or "radio": whether it's checked. Flip it in onselect. */
  checked?: boolean;
  type?: "checkbox" | "radio";
  /** Items of a submenu, opened with ArrowRight, Enter or by hovering. In Tern Native's context menu (NativeMenu) a submenu with its nativeIcon. */
  items?: MenuItem[];
  /**
   * Items side by side on one line, such as quick reactions, named by label. Each shows its
   * icon, or its label when it has none. ArrowLeft and ArrowRight move along the row, and
   * ArrowUp and ArrowDown leave it. Its items have no submenus.
   */
  row?: MenuItem[];
  /** Draws a line instead of an item. */
  separator?: boolean;
  /** Starts a labelled group of the items after it. */
  heading?: string;
};

export type MenuClose = { all: boolean; returnFocus: boolean };

// One menu open at a time: a Menu or ContextMenu that opens closes the one
// that was open, whether it opened by the keyboard or the pointer.
let openMenu: (() => void) | null = null;

/** Called by a menu as it opens, with how to close it; returns the function to call as it closes. */
export function claimMenu(close: () => void): () => void {
  if (openMenu && openMenu !== close) openMenu();
  openMenu = close;
  return () => {
    if (openMenu === close) openMenu = null;
  };
}

// A touch that a drag took over. ContextMenu opens on a long press, and a
// SortableList starts a drag when a long press then moves: the list says
// which pointer it took, and a ContextMenu waiting on that pointer stops
// waiting, or closes the menu that pointer opened.
const takers = new Set<(pointerId: number) => void>();

/** Tells the context menus that a drag took the pointer pointerId: one that pointer was opening doesn't open, or closes. */
export function takePress(pointerId: number) {
  for (const fn of takers) fn(pointerId);
}

/** Calls fn with each pointer a drag takes; returns the function that stops it. */
export function onPressTaken(fn: (pointerId: number) => void): () => void {
  takers.add(fn);
  return () => takers.delete(fn);
}

/** How long a touch is held, in milliseconds, before a ContextMenu opens. */
export const LONG_PRESS = 550;
