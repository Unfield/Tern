<script lang="ts">
	import { fromAction } from 'svelte/attachments';
	import { tick, untrack, type Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import { native } from '../device/index.js';
	import AlertDialog from './AlertDialog.svelte';
	import Avatar from './Avatar.svelte';
	import Composer from './Composer.svelte';
	import Field from './Field.svelte';
	import HoverCard from './HoverCard.svelte';
	import Input from './Input.svelte';
	import { pickerOf, quickReactions as pickerReactions, type ComposerEmoji } from './emoji.js';
	import Menu from './Menu.svelte';
	import MenuList from './MenuList.svelte';
	import NativeMenu from './NativeMenu.svelte';
	import VirtualList from './VirtualList.svelte';
	import { chatItems, lastOwn, manyAuthors, mediaKind, quoteOf, readsByMessage, relativeDay, typingText, type ChatAuthor, type ChatID, type ChatMessage, type ChatRead, type ChatSend, type ChatTimes } from './chat.js';
	import type { ComposerQuote, ComposerTrigger, EnterMode } from './composer.js';
	import { formatTime } from './clock.js';
	import { format } from './dates.js';
	import { LONG_PRESS, onPressTaken, type MenuItem } from './menu.js';
	import { toTime } from './time.js';

	type Props = {
		/** The messages, oldest first. Add new ones at the end, from a socket or a stream; older ones at the start. */
		messages: ChatMessage[];
		/** The id of the user reading: their messages are on the end side. */
		me?: ChatID;
		/** Names the conversation for screen readers. */
		label?: string;
		/** Sends what was typed, with the message it replies to and attached files. The composer is shown when it is set; a rejected Promise puts the text back. */
		onsend?: (text: string, context: ChatSend) => unknown;
		placeholder?: string;
		/** Turns the composer off, such as while offline. */
		disabled?: boolean;
		/** Who is typing: names, or a line of your own such as "Ada is typing…". */
		typing?: string | string[];
		/** A message's content; its text by default. */
		message?: Snippet<[ChatMessage]>;
		/**
		 * A card about a message's author, such as a PersonCard, shown by others' avatars and names: on hover or
		 * focus, and on a tap on touch screens (a bottom sheet on phones). The name becomes a button that opens it.
		 */
		authorCard?: Snippet<[ChatAuthor, ChatMessage]>;
		/** Minutes between messages of one author that start a new group, and of a pause in the conversation. */
		gap?: number;
		/**
		 * Which messages show their time under them. 'pause' (default): the last before the conversation pauses for
		 * more than gap minutes, so a quick exchange shows one time. 'group': the last of each author's group of
		 * messages. 'every': every message. Any message's time shows on hover (a pointer) and on a tap (touch), and
		 * screen readers hear each message's time.
		 */
		times?: ChatTimes;
		/**
		 * Edge to edge, without the outer border and rounded corners, as a phone's chat app: 'phone' (default) on
		 * screens narrower than 40rem, true always, false never. Place it at the screen's edges yourself.
		 */
		flush?: boolean | 'phone';
		/**
		 * The look of a phone's chat app: images as their own bubbles, reactions on the bubble's edge, a sharper
		 * corner on the last bubble of a group, a round button that floats over the thread for the latest messages,
		 * and the composer's send button inside its field. 'auto' (default): in Tern Native and on touch screens
		 * (pointer: coarse). 'phone': everywhere, such as on a desktop too. 'desktop': never.
		 */
		look?: 'auto' | 'phone' | 'desktop';
		/**
		 * The names over others' messages, at the start of each group. 'auto' (default): when more than one other
		 * person wrote, as in a group; a conversation with one other person shows none. 'always' or 'never'.
		 * Screen readers hear each message's author either way.
		 */
		authors?: 'auto' | 'always' | 'never';
		/**
		 * Where my messages show delivered and read (their status). 'last' (default): under my last message only,
		 * as a phone's chat app does. 'every': under each of mine. 'never'.
		 */
		status?: 'last' | 'every' | 'never';
		locale?: string;
		/** A 12-hour clock for the times; the locale's by default. */
		hour12?: boolean;
		/** How far others have read: their avatars show under the last message they read. */
		reads?: ChatRead[];
		/** Toggles my reaction on a message. Shows the reactions as buttons, and the quick reactions in each message's action bar and context menu. */
		onreact?: (message: ChatMessage, key: string) => unknown;
		/** The quick reactions of the action bar, the context menu and the add button: 👍 ❤️ 😂 🎉 😮 🙏 with emoji, else 👍 ❤️ 😂 🎉 😮 😢. */
		quickReactions?: string[];
		/** Replaces the add-reaction button, such as with an emoji picker; call react with the chosen key. */
		addReaction?: Snippet<[ChatMessage, (key: string) => void]>;
		/**
		 * An emoji picker for reactions (the action bar's button, "Add reaction…" in the menus, the add button) and in the composer:
		 * emoji={EmojiPicker}, or { picker: EmojiPicker, skinTones: true } to set its props. Passed in rather than
		 * imported here, so apps without it don't load it.
		 */
		emoji?: ComposerEmoji;
		/** Called when the reader chooses Reply; with a composer, the thread also sets replyingTo. Reply shows with either. */
		onreply?: (message: ChatMessage) => unknown;
		/** Saves an edit of my message. Shows Edit in my messages' menus; the composer then edits. */
		onedit?: (message: ChatMessage, text: string) => unknown;
		/**
		 * Deletes a message. Shows Delete in the menus of the messages canDelete allows, by default my own. Another's
		 * message is confirmed first ("Remove Ada's message?") with an optional reason, passed as reason.
		 */
		ondelete?: (message: ChatMessage, reason?: string) => unknown;
		/** Which messages can be deleted, such as others' for a moderator. By default my own. */
		canDelete?: (message: ChatMessage) => boolean;
		/** Pins or unpins a message (its pinned field says which). Shows Pin or Unpin in the menus of the messages canPin allows. */
		onpin?: (message: ChatMessage) => unknown;
		/** Which messages can be pinned. By default all. */
		canPin?: (message: ChatMessage) => boolean;
		/**
		 * Saves a photo or video message, such as to the photo library with saveToPhotos from
		 * @ternkit/tern/device. Shows Save in the menus of media messages (media set, or a snippet that draws only an
		 * image or a video, or one at the top).
		 */
		onsave?: (message: ChatMessage) => unknown;
		/** Shares a media message, such as its file with navigator.share. Shows Share in the menus of media messages. */
		onshare?: (message: ChatMessage) => unknown;
		/** Replaces each message's action bar. The context menu stays. */
		actions?: Snippet<[ChatMessage]>;
		/** Changes a message's menu items, of the bar's More menu or of the context menu: add to or remove from the ones given. */
		menu?: (message: ChatMessage, items: MenuItem[], where: 'more' | 'context') => MenuItem[];
		/** Loads earlier messages when the reader scrolls near the top; prepend them to messages. Their place on screen stays. */
		onloadolder?: () => unknown;
		/** Whether there are earlier messages to load; true while onloadolder is set. */
		hasOlder?: boolean;
		/** Loads later messages near the bottom, after a jump into the past left newer ones out. */
		onloadnewer?: () => unknown;
		/** Whether later messages are left out, such as after a jump: the thread then doesn't follow new ones. */
		hasNewer?: boolean;
		/** Loads the messages around one that isn't loaded, for scrollToMessage and reply quotes. */
		onjump?: (id: ChatID) => unknown;
		/** Loads the newest messages again, for the "Latest messages" button after a jump. */
		onlatest?: () => unknown;
		/** The message being replied to; bind it. Reply in a message's menu sets it. */
		replyingTo?: ChatMessage | null;
		/** My message being edited; bind it. Edit in its menu sets it. */
		editing?: ChatMessage | null;
		/** The composer's suggestions, such as @ for people (see Composer). */
		triggers?: ComposerTrigger[];
		/** Shows the composer's attach button; return false to refuse the files. */
		onattach?: (files: File[]) => unknown;
		/** File types the attach button offers. */
		accept?: string;
		/** The composer's attach menu, such as a poll or a location: see Composer. */
		attachOptions?: MenuItem[];
		/** What Enter does in the composer. */
		enter?: EnterMode;
		/** The composer's text; bind it to keep a draft or to set it. */
		draft?: string;
		/** Called with the composer's text each time the user changes it, not when the app sets it: to send "is typing". */
		oninput?: (text: string) => void;
		class?: string;
	};
	let {
		messages,
		me,
		label,
		onsend,
		placeholder,
		disabled = false,
		typing,
		message: messageSnippet,
		authorCard,
		gap = 5,
		times = 'pause',
		flush = 'phone',
		look = 'auto',
		authors = 'auto',
		status: receipts = 'last',
		locale,
		hour12,
		reads,
		onreact,
		quickReactions,
		addReaction,
		emoji,
		onreply,
		onedit,
		ondelete,
		canDelete,
		onpin,
		canPin,
		onsave,
		onshare,
		actions,
		menu,
		onloadolder,
		hasOlder,
		onloadnewer,
		hasNewer = false,
		onjump,
		onlatest,
		replyingTo = $bindable(null),
		editing = $bindable(null),
		triggers,
		onattach,
		accept,
		attachOptions,
		enter,
		draft = $bindable(''),
		oninput,
		class: klass = ''
	}: Props = $props();

	const uid = $props.id();
	const items = $derived(chatItems(messages, me, gap));
	const byId = $derived(new Map(messages.map((m) => [m.id, m])));
	const readers = $derived(readsByMessage(reads, me));
	let list = $state<{ scrollToEnd(): void; scrollToKey(key: unknown, align?: 'start' | 'center' | 'end' | 'nearest'): boolean }>();
	let atEnd = $state(true);
	let unseen = $state(0);
	let lastKey = '';
	let loadingOlder = $state(false);
	let loadingNewer = $state(false);
	let flash = $state<ChatID | null>(null);
	let jumping = $state(false);
	let flashTimer: ReturnType<typeof setTimeout> | undefined;
	// New messages from others, for screen readers: the list itself only shows what is in view.
	let heard = $state<{ key: string; text: string }[]>([]);

	const older = $derived(hasOlder ?? !!onloadolder);

	// The phone look (see look): in the app and on touch screens with 'auto'.
	let coarse = $state(false);
	$effect(() => {
		if (typeof matchMedia !== 'function') return;
		const q = matchMedia('(pointer: coarse)');
		coarse = q.matches;
		const on = () => (coarse = q.matches);
		q.addEventListener?.('change', on);
		return () => q.removeEventListener?.('change', on);
	});
	const phone = $derived(look === 'phone' || (look === 'auto' && (native || coarse)));
	const showNames = $derived(authors === 'always' || (authors === 'auto' && manyAuthors(messages, me)));
	const lastMine = $derived(receipts === 'last' ? lastOwn(messages, me)?.id : undefined);
	/** Delivered or Read under my message, where status shows it. */
	const receiptOf = (m: ChatMessage) => {
		if (receipts === 'never' || !mine(m) || m.deleted || (receipts === 'last' && m.id !== lastMine)) return '';
		return m.status === 'read' ? tb('tern.ui.chat.read') : m.status === 'delivered' ? tb('tern.ui.chat.delivered') : '';
	};

	// Messages whose snippet draws only an image or a video, or one at the top: told from the bubble's elements.
	let found = $state<Record<string, 'only' | 'top' | undefined>>({});
	const notContent = (e: Element) => {
		const c = e.classList;
		return !!c && (c.contains('tern-sr-only') || c.contains('edited') || c.contains('stamp') || e.hasAttribute('data-native-contextmenu'));
	};
	function detectMedia(el: HTMLElement, m: ChatMessage | null) {
		const run = () => {
			if (!m) return;
			let r: ReturnType<typeof mediaKind> = null;
			try {
				r = mediaKind(el, notContent);
			} catch {
				r = null;
			}
			if (r?.kind === 'top') {
				// The bubble's child that holds the image goes to the bubble's edges.
				let top: Element = r.lead;
				while (top.parentElement && top.parentElement !== el) top = top.parentElement;
				if (!top.hasAttribute('data-tern-lead')) top.setAttribute('data-tern-lead', '');
			}
			const k = String(m.id);
			if (found[k] !== r?.kind) found[k] = r?.kind;
		};
		run();
		// A snippet that draws its image later, such as after loading it.
		const mo = typeof MutationObserver === 'function' ? new MutationObserver(run) : undefined;
		mo?.observe(el, { childList: true, subtree: true });
		return {
			update(next: ChatMessage | null) {
				m = next;
				run();
				// And once the snippet has drawn the change: Tern Native's
				// MutationObserver doesn't call back, so an image the message
				// now has (its object URL once loaded) is seen there.
				void tick().then(run);
			},
			destroy() {
				mo?.disconnect();
			}
		};
	}
	const mediaOf = (m: ChatMessage): 'only' | 'top' | null => {
		if (m.deleted || m.media === false) return null;
		if (m.media === true) return 'only';
		if (m.media === 'top') return 'top';
		return messageSnippet ? (found[String(m.id)] ?? null) : null;
	};

	// Loading at the ends. The indicator shows once a load takes a moment, and goes when the load settles, when
	// there is nothing more to load, or when the thread shows another conversation: a load of the one before that
	// never settles (an app that drops it on leaving the room) doesn't hold the new one's indicator or its loads.
	let epoch = 0;
	const cuts = new Set<() => void>();
	async function loadEnd(which: 'older' | 'newer', fn: () => unknown) {
		const at = epoch;
		const show = (v: boolean) => {
			if (at !== epoch) return;
			if (which === 'older') loadingOlder = v;
			else loadingNewer = v;
		};
		const timer = setTimeout(() => show(true), 150);
		let cut = () => {};
		const stop = new Promise<void>((r) => (cut = r));
		cuts.add(cut);
		try {
			await Promise.race([fn(), stop]);
		} finally {
			clearTimeout(timer);
			cuts.delete(cut);
			show(false);
		}
	}
	let ends: [string, string] | null = null;
	$effect(() => {
		const f = messages[0];
		const l = messages[messages.length - 1];
		const next: [string, string] | null = f && l ? [String(f.id), String(l.id)] : null;
		untrack(() => {
			// Emptied, or neither end of what was shown is still there: another conversation.
			if (ends && (!next || (!byKey.has(ends[0]) && !byKey.has(ends[1])))) {
				epoch++;
				loadingOlder = loadingNewer = false;
				for (const c of cuts) c();
				cuts.clear();
			}
			ends = next;
		});
	});
	// The message whose time a tap showed (touch screens).
	let tapped = $state<ChatID | null>(null);
	let pointer = '';
	const timed = (it: { message: ChatMessage; last: boolean; pause: boolean }) =>
		times === 'every' || (times === 'group' ? it.last : it.pause) || tapped === it.message.id || it.message.status === 'sending' || it.message.status === 'failed';
	const timeOf = (m: ChatMessage) => {
		const d = new Date(toTime(m.at));
		return formatTime(d.getHours() * 60 + d.getMinutes(), locale, hour12);
	};
	const dayText = (day: string) => {
		const r = relativeDay(day, Date.now());
		return r ? tb(`tern.ui.chat.${r}`) : format(day, locale, { weekday: 'long', month: 'long', day: 'numeric' });
	};
	const mine = (m: ChatMessage) => me !== undefined && m.author.id === me;
	const nameOf = (m: ChatMessage) => (mine(m) ? tb('tern.ui.chat.you') : m.author.name);
	const actionsLabel = (m: ChatMessage) => (mine(m) ? tb('tern.ui.chat.actionsMine') : tb('tern.ui.chat.actions', { name: m.author.name }));
	const typingLine = $derived.by(() => {
		if (!typing) return '';
		if (typeof typing === 'string') return typing;
		const t = typingText(typing);
		return t ? tb(`tern.ui.chat.${t.key}`, t.params) : '';
	});

	/** Scrolls to the newest message. */
	export function scrollToEnd() {
		list?.scrollToEnd();
		unseen = 0;
	}

	/**
	 * Scrolls to a message and highlights it for a moment. One that isn't
	 * loaded is loaded with onjump first. False when it can't be found.
	 */
	export async function scrollToMessage(id: ChatID, options: { highlight?: boolean; focus?: boolean } = {}): Promise<boolean> {
		if (!list) return false;
		let ok = list.scrollToKey(`m-${id}`, 'center');
		if (!ok && onjump) {
			// No loading at the ends while the thread moves to the message.
			jumping = true;
			try {
				await onjump(id);
				await tick();
				ok = !!list?.scrollToKey(`m-${id}`, 'center');
			} finally {
				setTimeout(() => (jumping = false), 700);
			}
		}
		if (!ok) return false;
		if (options.highlight ?? true) {
			flash = id;
			clearTimeout(flashTimer);
			flashTimer = setTimeout(() => (flash = null), 1600);
		}
		if (options.focus) {
			// After the list has rendered and measured the rows around it.
			setTimeout(() => document.getElementById(`${uid}-m-${id}`)?.focus({ preventScroll: true }), 50);
		}
		return true;
	}

	async function latest() {
		if (hasNewer && onlatest) await onlatest();
		await tick();
		scrollToEnd();
	}

	// New messages: mine scroll into view; others' are counted while the
	// reader is up the thread, and read out to screen readers.
	$effect(() => {
		const last = messages[messages.length - 1];
		const key = last ? String(last.id) : '';
		untrack(() => {
			if (key === lastKey) return;
			// Added at the end: the previous last message is still there. Not
			// the first messages, a jump or a reload.
			const added = lastKey !== '' && messages.some((m) => String(m.id) === lastKey);
			lastKey = key;
			if (!added || !last || hasNewer) return;
			const own = me !== undefined && last.author.id === me;
			if (own) return scrollToEnd();
			if (!last.deleted) heard = [...heard.slice(-2), { key, text: `${last.author.name}: ${last.text}` }];
			if (!atEnd) unseen += 1;
		});
	});
	$effect(() => {
		if (atEnd) unseen = 0;
	});

	// The emoji picker for a message's reactions, loaded when first opened:
	// next to an element, or where a context menu was, or as a bottom sheet
	// after a long press.
	const picker = $derived(pickerOf(emoji));
	const quick = $derived(quickReactions ?? (picker ? [...pickerReactions] : ['👍', '❤️', '😂', '🎉', '😮', '😢']));
	type Picking = { m: ChatMessage; anchor: HTMLElement | { x: number; y: number }; sheet: boolean; align: 'start' | 'end'; back: HTMLElement | null; from: 'bar' | 'add' | 'menu' };
	let picking = $state<Picking | null>(null);
	// Where focus goes back to when the picker closes, kept as picking turns null.
	let pickReturn: HTMLElement | null = null;
	// The picker stays mounted for a moment after it closes: unmounted with
	// open still true, its dialog would never be closed, and Tern Native
	// would keep its sheet and buttons on screen.
	let shown = $state<Picking | null>(null);
	let unmount: ReturnType<typeof setTimeout> | undefined;
	function pick(p: Picking | null) {
		if (p) pickReturn = p.back;
		picking = p;
	}
	$effect(() => {
		const p = picking;
		clearTimeout(unmount);
		if (p) shown = p;
		else unmount = setTimeout(() => (shown = null), 600);
		return () => clearTimeout(unmount);
	});
	// The bar and its picker are at the bubble's outer side, as is the add button.
	const barAlign = (m: ChatMessage) => (mine(m) ? 'end' : 'start');
	const authorAlign = (m: ChatMessage) => (mine(m) ? 'end' : 'start');
	const reacted = (m: ChatMessage, key: string) => !!m.reactions?.some((r) => r.key === key && r.mine);
	const canReply = $derived(!!onsend || !!onreply);
	// Runs after a menu has closed and given focus back.
	const later = (fn: () => void) => setTimeout(fn);

	function reply(m: ChatMessage) {
		if (onsend) {
			editing = null;
			replyingTo = m;
		}
		onreply?.(m);
	}

	let copied = $state('');
	async function copy(m: ChatMessage) {
		try {
			await navigator.clipboard.writeText(m.text);
			copied = tb('tern.ui.copy.done');
		} catch {
			copied = tb('tern.ui.copy.failed');
		}
		setTimeout(() => (copied = ''), 1500);
	}

	// A context menu (right-click, a long press, Shift+F10 or the menu key)
	// at a point, or the add button's menu of quick reactions without a picker.
	let open = $state<{ m: ChatMessage; anchor: HTMLElement | { x: number; y: number }; kind: 'context' | 'react'; touch: boolean; back: HTMLElement | null } | null>(null);
	const reactItems = (m: ChatMessage): MenuItem[] => quick.map((k) => ({ label: k, ariaLabel: tb('tern.ui.chat.reactWith', { emoji: k }), onselect: () => onreact?.(m, k) }));

	/**
	 * A message's items: of the action bar's More menu, which leaves out what
	 * the bar shows, or of its context menu, which starts with a row of quick
	 * reactions.
	 */
	function itemsFor(m: ChatMessage, where: 'more' | 'context'): MenuItem[] {
		if (m.deleted) return [];
		const own = mine(m);
		const kind = mediaOf(m);
		const out: MenuItem[] = [];
		if (where === 'context' && onreact && (quick.length || picker)) {
			// Only the reactions I set are checked (selected in Tern Native's palette).
			const row: MenuItem[] = quick.map((k) => ({ label: k, ariaLabel: tb('tern.ui.chat.reactWith', { emoji: k }), type: 'checkbox', checked: reacted(m, k), onselect: () => onreact(m, k) }));
			// The menu as it is now: it has closed by the time the item runs.
			const menuNow = open;
			if (picker && menuNow) row.push({ label: tb('tern.ui.chat.addReactionMore'), icon: smileIcon, onselect: () => pickFromMenu(m, menuNow) });
			out.push({ label: tb('tern.ui.chat.reactions'), row }, { separator: true });
			// Natively the platform's palette has room for six: the picker is the first action under it, and
			// opens as a sheet (the platform's menu has no open).
			if (picker && native) {
				out.push({
					label: tb('tern.ui.chat.addReactionMore'),
					nativeIcon: 'face.smiling',
					onselect: () => later(() => pick({ m, anchor: bubbleOf(m) ?? { x: 0, y: 0 }, sheet: true, align: barAlign(m), back: null, from: 'menu' }))
				});
			}
		}
		if (where === 'context' && canReply) out.push({ label: tb('tern.ui.chat.reply'), nativeIcon: 'arrowshape.turn.up.left', onselect: () => reply(m) });
		if (where === 'more' && onreact && picker) {
			out.push({
				label: tb('tern.ui.chat.addReactionMore'),
				onselect: () => {
					// The bar's picker button: More gave focus back to its button, in the same bar.
					const bar = (document.activeElement as HTMLElement | null)?.closest('[role="toolbar"]');
					later(() => {
						const at = bar?.querySelector<HTMLElement>('[data-tern-pick]');
						if (at?.isConnected) pick({ m, anchor: at, sheet: false, align: barAlign(m), back: at, from: 'bar' });
					});
				}
			});
		}
		// A photo's or a video's text is its file's name or a caption: only a caption is copied, and neither is edited here.
		if (m.text && kind !== 'only') out.push({ label: tb('tern.ui.chat.copy'), nativeIcon: 'doc.on.doc', onselect: () => copy(m) });
		if (onedit && own && !kind) out.push({ label: tb('tern.ui.chat.edit'), nativeIcon: 'pencil', onselect: () => ((replyingTo = null), (editing = m)) });
		if (kind && onsave) out.push({ label: tb('tern.ui.chat.save'), nativeIcon: 'square.and.arrow.down', onselect: () => onsave(m) });
		if (kind && onshare) out.push({ label: tb('tern.ui.chat.share'), nativeIcon: 'square.and.arrow.up', onselect: () => onshare(m) });
		if (onpin && (canPin ? canPin(m) : true)) out.push({ label: tb(m.pinned ? 'tern.ui.chat.unpin' : 'tern.ui.chat.pin'), nativeIcon: m.pinned ? 'pin.slash' : 'pin', onselect: () => onpin(m) });
		if (ondelete && (canDelete ? canDelete(m) : own)) {
			if (own) out.push({ label: tb('tern.ui.chat.delete'), nativeIcon: 'trash', danger: true, onselect: () => ondelete(m) });
			else out.push({ label: tb('tern.ui.chat.remove'), nativeIcon: 'trash', danger: true, onselect: () => askRemove(m) });
		}
		const items = menu ? menu(m, out, where) : out;
		// No separator at either end.
		return items.filter((it, i) => !it.separator || (i > 0 && i < items.length - 1 && !items[i + 1]?.separator));
	}
	/** A message's bubble on screen, if it is rendered. */
	const bubbleOf = (m: ChatMessage) => document.getElementById(`${uid}-m-${m.id}`)?.querySelector<HTMLElement>('.bubble') ?? null;

	// Removing another's message, such as by a moderator, is confirmed first,
	// with an optional reason.
	let removing = $state<ChatMessage | null>(null);
	let removeOpen = $state(false);
	let removeReason = $state('');
	function askRemove(m: ChatMessage) {
		removing = m;
		removeReason = '';
		later(() => (removeOpen = true));
	}

	// "Add reaction…" in a context menu: the picker opens where the menu was,
	// or as a sheet after a long press.
	function pickFromMenu(m: ChatMessage, o: NonNullable<typeof open>) {
		later(() => {
			pick({ m, anchor: o.anchor, sheet: o.touch, align: barAlign(m), back: o.back, from: 'menu' });
		});
	}

	const byKey = $derived(new Map(messages.map((m) => [String(m.id), m])));
	const messageOf = (t: EventTarget | null) => {
		const row = (t as Element | null)?.closest?.<HTMLElement>('[data-tern-chat]');
		return row ? byKey.get(row.dataset.ternChat!) : undefined;
	};
	// The menu opens by the message's bubble, on its side (the end for mine), as a phone's chat app shows it;
	// at the point when the bubble isn't rendered.
	function contextAt(m: ChatMessage, x: number, y: number, touch: boolean) {
		if (!itemsFor(m, 'context').length) return false;
		open = { m, anchor: bubbleOf(m) ?? { x, y }, kind: 'context', touch, back: document.activeElement as HTMLElement | null };
		return true;
	}

	// A long press on a touch screen opens the context menu, as ContextMenu does.
	let press: { timer: ReturnType<typeof setTimeout>; x: number; y: number; id: number } | null = null;
	let openedBy: number | null = null;
	function cancelPress() {
		if (press) clearTimeout(press.timer);
		press = null;
	}
	$effect(() =>
		onPressTaken((id) => {
			if (press?.id === id) cancelPress();
			if (openedBy === id) {
				openedBy = null;
				open = null;
			}
		})
	);
	// A tap on a bubble shows its time, or hides it again, in a browser and in the app: a tap goes to the
	// element under the finger and bubbles up here, so the buttons inside the thread (reactions, links,
	// Latest messages) keep their own taps, and the thread, which holds them, isn't read as one button.
	let threadEl = $state<HTMLDivElement>();
	$effect(() => {
		const el = threadEl;
		if (!el) return;
		el.addEventListener('click', tapTime);
		return () => el.removeEventListener('click', tapTime);
	});
	function tapTime(e: MouseEvent) {
		// A tap in the app that came without a pointerdown before it is a touch too.
		if (!(pointer === 'touch' || (native && pointer === '')) || inMenu(e.target)) return;
		const t = e.target as Element | null;
		if (!t?.closest?.('.bubble') || t.closest('a, button, input, [role="button"]')) return;
		const m = messageOf(t);
		if (m) tapped = tapped === m.id ? null : m.id;
	}
	function release(e: PointerEvent) {
		cancelPress();
		if (openedBy !== e.pointerId) return;
		openedBy = null;
		// The press that opened the menu doesn't also click what it was on.
		const stop = (c: Event) => {
			c.preventDefault();
			c.stopPropagation();
		};
		document.addEventListener('click', stop, { capture: true, once: true });
		setTimeout(() => document.removeEventListener('click', stop, { capture: true }), 400);
	}
	const inMenu = (t: EventTarget | null) => !!(t as Element | null)?.closest?.('[role="menu"], [role="dialog"]');

	// The action bar's buttons are one tab stop: arrow keys, Home and End
	// move between them.
	function roving(bar: HTMLElement) {
		const buttons = () => Array.from(bar.querySelectorAll<HTMLElement>('button')).filter((b) => !inMenu(b));
		const reset = (current?: HTMLElement | null) => {
			const list = buttons();
			const stop = current && list.includes(current) ? current : (list.find((b) => b.tabIndex === 0) ?? list[0]);
			for (const b of list) b.tabIndex = b === stop ? 0 : -1;
		};
		reset();
		const onfocusin = (e: FocusEvent) => reset(e.target as HTMLElement);
		const onkeydown = (e: KeyboardEvent) => {
			if (inMenu(e.target)) return;
			const list = buttons();
			const i = list.indexOf(document.activeElement as HTMLElement);
			if (i < 0) return;
			const rtl = getComputedStyle(bar).direction === 'rtl';
			let j: number;
			if (e.key === 'ArrowRight') j = rtl ? i - 1 : i + 1;
			else if (e.key === 'ArrowLeft') j = rtl ? i + 1 : i - 1;
			else if (e.key === 'Home') j = 0;
			else if (e.key === 'End') j = list.length - 1;
			else return;
			e.preventDefault();
			list[(j + list.length) % list.length]?.focus();
		};
		// Buttons come and go with the props: keep one tab stop.
		const mo = new MutationObserver(() => reset());
		mo.observe(bar, { childList: true, subtree: true });
		bar.addEventListener('focusin', onfocusin);
		bar.addEventListener('keydown', onkeydown);
		return {
			destroy() {
				mo.disconnect();
				bar.removeEventListener('focusin', onfocusin);
				bar.removeEventListener('keydown', onkeydown);
			}
		};
	}

	// The composer's banners: the messages as quotes.
	const quote = (m: ChatMessage | null): ComposerQuote | null => (m ? { id: m.id, author: m.author.name, text: m.text } : null);
	const fromQuote = (q: ComposerQuote | null) => (q && q.id !== undefined ? (byId.get(q.id) ?? null) : null);

	async function send(text: string, ctx: { files: File[]; replying: ComposerQuote | null; editing: ComposerQuote | null }) {
		if (ctx.editing) {
			const m = fromQuote(ctx.editing);
			if (m && onedit) await onedit(m, text);
			return;
		}
		if (!onsend) return;
		list?.scrollToEnd();
		await onsend(text, { replyTo: fromQuote(ctx.replying) ?? undefined, files: ctx.files });
	}
</script>

{#snippet smileIcon()}
	<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><circle cx="7" cy="8.5" r="5" /><path d="M5.2 9.8c.9 1 2.7 1 3.6 0M5.5 7h0M8.5 7h0M13 1.5v4M11 3.5h4" /></svg>
{/snippet}

<div class={['tern-chat', klass, { touch: native, cards: !!authorCard, flush: flush === true, 'flush-phone': flush === 'phone', phone: look === 'phone', 'look-auto': look === 'auto' }]}>
	<!-- The messages' context menu: right-click, a long press, Shift+F10 or the menu key. A tap shows a message's time. -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		bind:this={threadEl}
		class="thread"
		oncontextmenu={native
			? undefined
			: (e) => {
				if (inMenu(e.target)) return;
				const m = messageOf(e.target);
				// Android's browser fires contextmenu on a long press, before the timer below.
				// Tern Native shows the platform's menu (NativeMenu in each bubble) instead.
				const by = press?.id ?? null;
				cancelPress();
				const touch = by !== null || (e as { pointerType?: string }).pointerType === 'touch';
				if (m && contextAt(m, e.clientX, e.clientY, touch)) {
					e.preventDefault();
					openedBy = by;
				}
			}}
		onkeydown={(e) => {
			if (!((e.key === 'F10' && e.shiftKey) || e.key === 'ContextMenu') || inMenu(e.target)) return;
			const m = messageOf(e.target);
			// Under the message's bubble, at its outer edge: the right for mine.
			const t = e.target as HTMLElement;
			const r = (t.closest('[data-tern-chat]')?.querySelector('.bubble') ?? t).getBoundingClientRect();
			if (m && contextAt(m, m && mine(m) ? r.right - 8 : r.left + 8, r.bottom, false)) e.preventDefault();
		}}
		onpointerdown={(e) => {
			pointer = e.pointerType;
			// iOS doesn't fire contextmenu on a long press. Tern Native opens the platform's menu itself.
			if (e.pointerType !== 'touch' || native || inMenu(e.target)) return;
			cancelPress();
			const m = messageOf(e.target);
			if (!m) return;
			const { clientX: x, clientY: y, pointerId: id } = e;
			press = {
				x,
				y,
				id,
				timer: setTimeout(() => {
					press = null;
					if (contextAt(m, x, y, true)) openedBy = id;
				}, LONG_PRESS)
			};
		}}
		onpointermove={(e) => {
			if (press && press.id === e.pointerId && Math.hypot(e.clientX - press.x, e.clientY - press.y) > 8) cancelPress();
		}}
		onpointerup={release}
		onpointercancel={release}
	>
		<VirtualList
			bind:this={list}
			bind:atEnd
			items={items}
			key={(it) => it.key}
			estimatedRowHeight={52}
			height="auto"
			label={label ?? tb('tern.ui.chat.label')}
			follow={!hasNewer}
			overscan={6}
			class="tern-chat-list"
			onreachstart={older && onloadolder && !jumping ? () => loadEnd('older', onloadolder) : undefined}
			onreachend={hasNewer && onloadnewer && !jumping ? () => loadEnd('newer', onloadnewer) : undefined}
		>
			{#snippet row(it, i)}
				<!-- A spinner above the first row while earlier messages load, as part of the thread: it covers no day or message. -->
				{#if i === 0 && loadingOlder && older}<div class="loading top" role="status" aria-label={tb('tern.ui.chat.loadingOlder')}><span class="ring" aria-hidden="true"></span></div>{/if}
				{#if it.kind === 'day'}
					<div class={['item day', { top: i === 0 }]}><span>{dayText(it.day)}</span></div>
				{:else}
					{const m = $derived(it.message)}
					{const q = $derived(quoteOf(m, byId))}
					{const seen = $derived(readers.get(m.id))}
					{const showTime = $derived(timed(it))}
					{const kind = $derived(mediaOf(m))}
					{const receipt = $derived(receiptOf(m))}
					<div
						class={['item message', { own: it.own, tail: it.last && kind !== 'only', first: it.first, last: it.last, timed: showTime, end: i === items.length - 1, flash: flash === m.id }]}
						data-tern-chat={String(m.id)}
					>
						<!-- Room for the avatar, which sits at the bottom edge of the group's last bubble. -->
						{#if !it.own}<span class="gutter" aria-hidden="true"></span>{/if}
						<div class="stack" id="{uid}-m-{m.id}" tabindex="-1">
							{#if it.first && !it.own && authorCard && authors !== 'never'}
								<HoverCard interactive label={m.author.name} align="start">
									{#snippet trigger(props)}
										<button type="button" class="author author-button" data-tern-author={String(m.author.id)} {...props}>{m.author.name}</button>
									{/snippet}
									{@render authorCard(m.author, m)}
								</HoverCard>
							{:else if it.first && !it.own && showNames}<span class="author" aria-hidden="true">{m.author.name}</span>{/if}
							{#if q && !m.deleted}
								{const ownQuote = $derived(!!q.author && me !== undefined && q.author.id === me)}
								{const who = $derived(q.author ? (ownQuote ? tb('tern.ui.chat.you') : q.author.name) : tb('tern.ui.chat.original'))}
								<button type="button" class="quote" aria-describedby="{uid}-show" onclick={() => scrollToMessage(q.id, { focus: true })}>
									<span class="tern-sr-only">{ownQuote ? tb('tern.ui.chat.inReplyToMine') : tb('tern.ui.chat.inReplyTo', { name: who })}: </span>
									<span class="qauthor" aria-hidden="true">{who}</span>
									{#if q.deleted}<span class="qtext">{tb('tern.ui.chat.deleted')}</span>{:else if q.text}<span class="qtext">{q.text}</span>{/if}
								</button>
							{/if}
							<div class="line">
								{#if !it.own && it.last}
									{#if authorCard}
										<span class="avatar">
											<HoverCard interactive label={m.author.name} align="start">
												{#snippet trigger(props)}
													<!-- The name, a button, opens the card for the keyboard; the avatar is for the pointer. -->
													<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
													<span class="face" aria-hidden="true" data-tern-author={String(m.author.id)} {...props} aria-describedby={undefined} aria-haspopup={undefined} aria-expanded={undefined}><Avatar name={m.author.name} src={m.author.avatar} size="1.75rem" /></span>
												{/snippet}
												{@render authorCard(m.author, m)}
											</HoverCard>
										</span>
									{:else}
										<span class="avatar" aria-hidden="true"><Avatar name={m.author.name} src={m.author.avatar} size="1.75rem" /></span>
									{/if}
								{/if}
								<div class={['bubble', { failed: m.status === 'failed', deleted: m.deleted, media: kind === 'only', 'media-top': kind === 'top', reacted: !!m.reactions?.length && !m.deleted }]} {@attach fromAction(detectMedia, () => messageSnippet && !m.deleted && m.media !== false && m.media !== true ? m : null)}>
									<span class="tern-sr-only">{nameOf(m)}, {timeOf(m)}: </span>{#if m.deleted}<span class="text">{tb('tern.ui.chat.deleted')}</span>{:else if messageSnippet}{@render messageSnippet(m)}{:else}<span class="text">{m.text}</span>{/if}{#if m.edited && !m.deleted}<span class={['edited', { 'tern-sr-only': kind === 'only' }]}>({tb('tern.ui.chat.edited')})</span>{/if}<!--
									Tern Native: a long press lifts the bubble with the platform's own menu, the quick reactions on top.
									Right after the text: a space before it would end the text's line, and could wrap its last word.
									-->{#if native && !m.deleted}<NativeMenu items={itemsFor(m, 'context')} align={barAlign(m)} />{/if}
									{#if kind === 'only'}
										<!-- An image's time is on it, over a scrim, as a phone's chat app shows it. -->
										<span class="stamp" aria-hidden="true">{#if m.edited}{tb('tern.ui.chat.edited')} · {/if}{timeOf(m)}</span>
									{/if}
								</div>
								{#if !showTime && kind !== 'only'}
									<!-- Its time, beside the bubble while a pointer hovers it. -->
									<span class="when" aria-hidden="true">{timeOf(m)}</span>
								{/if}
								{#if actions && !m.deleted}
									<div class="tools">{@render actions(m)}</div>
								{/if}
								{#if !actions && !m.deleted}
									{const more = $derived(itemsFor(m, 'more'))}
									{#if (onreact && (quick.length || picker)) || canReply || more.length}
										<div class="bar tern-size-sm" role="toolbar" aria-label={actionsLabel(m)} {@attach fromAction(roving)}>
											{#if onreact}
												{#each quick as k (k)}
													<button type="button" class="act emoji" aria-label={tb('tern.ui.chat.reactWith', { emoji: k })} aria-pressed={reacted(m, k)} onclick={() => onreact(m, k)}><span aria-hidden="true">{k}</span></button>
												{/each}
												{#if picker}
													<button
														type="button"
														class="act"
														data-tern-pick
														aria-label={tb('tern.ui.chat.addReactionMore')}
														title={tb('tern.ui.chat.addReactionMore')}
														aria-haspopup="dialog"
														aria-expanded={picking?.m.id === m.id && picking.from === 'bar'}
														onclick={(e) => pick(picking?.m.id === m.id ? null : { m, anchor: e.currentTarget, sheet: false, align: barAlign(m), back: e.currentTarget, from: 'bar' })}
													>
														{@render smileIcon()}
													</button>
												{/if}
											{/if}
											{#if canReply}
												<button type="button" class="act" aria-label={tb('tern.ui.chat.reply')} title={tb('tern.ui.chat.reply')} onclick={() => reply(m)}>
													<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M6.5 3.5 2.5 7.5l4 4" /><path d="M2.5 7.5h6.5a4.5 4.5 0 0 1 4.5 4.5v.5" /></svg>
												</button>
											{/if}
											{#if more.length}
												<Menu items={more} icon variant="ghost" label={tb('tern.ui.chat.moreActions')} align={it.own ? 'start' : 'end'}>
													<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="currentColor"><circle cx="3.5" cy="8" r="1.3" /><circle cx="8" cy="8" r="1.3" /><circle cx="12.5" cy="8" r="1.3" /></svg>
												</Menu>
											{/if}
										</div>
									{/if}
								{/if}
							</div>
							{#if m.reactions?.length && !m.deleted}
								<div class="reactions">
									{#each m.reactions as r (r.key)}
										{#if onreact}
											<button type="button" class={['chip', { mine: r.mine }]} aria-pressed={!!r.mine} aria-label={tb('tern.ui.chat.reaction', { key: r.key, n: r.count })} title={r.by} onclick={() => onreact(m, r.key)}>
												<span aria-hidden="true">{r.key}</span><span class="count" aria-hidden="true">{r.count}</span>
											</button>
										{:else}
											<span class={['chip', { mine: r.mine }]} role="img" aria-label={tb('tern.ui.chat.reaction', { key: r.key, n: r.count })} title={r.by}>
												<span aria-hidden="true">{r.key}</span><span class="count" aria-hidden="true">{r.count}</span>
											</span>
										{/if}
									{/each}
									{#if onreact}
										{#if addReaction}
											{@render addReaction(m, (k) => onreact(m, k))}
										{:else if picker}
											<button
												type="button"
												class="chip add"
												aria-label={tb('tern.ui.chat.addReaction')}
												aria-haspopup="dialog"
												aria-expanded={picking?.m.id === m.id && picking.from === 'add'}
												onclick={(e) => pick(picking?.m.id === m.id ? null : { m, anchor: e.currentTarget, sheet: false, align: authorAlign(m), back: e.currentTarget, from: 'add' })}
											>
												<svg aria-hidden="true" viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><circle cx="7" cy="8.5" r="5" /><path d="M5.2 9.8c.9 1 2.7 1 3.6 0M5.5 7h0M8.5 7h0M13 1.5v4M11 3.5h4" /></svg>
											</button>
										{:else if quick.length}
											<button
												type="button"
												class="chip add"
												aria-label={tb('tern.ui.chat.addReaction')}
												aria-haspopup="menu"
												aria-expanded={open?.m.id === m.id && open.kind === 'react'}
												onclick={(e) => (open = open?.m.id === m.id && open.kind === 'react' ? null : { m, anchor: e.currentTarget, kind: 'react', touch: false, back: e.currentTarget })}
											>
												<svg aria-hidden="true" viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><circle cx="7" cy="8.5" r="5" /><path d="M5.2 9.8c.9 1 2.7 1 3.6 0M5.5 7h0M8.5 7h0M13 1.5v4M11 3.5h4" /></svg>
											</button>
										{/if}
									{/if}
								</div>
							{/if}
							{#if showTime && (kind !== 'only' || m.status === 'sending' || m.status === 'failed')}
								<span class="meta" aria-hidden={m.status === 'sending' || m.status === 'failed' ? undefined : 'true'}>
									<time datetime={new Date(toTime(m.at)).toISOString()}>{timeOf(m)}</time>
									{#if m.status === 'sending'}· {tb('tern.ui.chat.sending')}{:else if m.status === 'failed'}<span class="error">· {tb('tern.ui.chat.failed')}</span>{/if}
								</span>
							{/if}
							{#if receipt}<span class="receipt">{receipt}</span>{/if}
							{#if seen?.length}
								<span class="reads">
									<span class="faces" aria-hidden="true">
										{#each seen.slice(0, 3) as a (a.id)}<Avatar name={a.name} src={a.avatar} size="1rem" />{/each}
										{#if seen.length > 3}<span class="more-reads">+{seen.length - 3}</span>{/if}
									</span>
									<span class="tern-sr-only">{tb('tern.ui.chat.readBy', { names: seen.map((a) => a.name).join(', ') })}</span>
								</span>
							{/if}
						</div>
					</div>
				{/if}
				{#if i === items.length - 1 && loadingNewer && hasNewer}<div class="loading bottom" role="status" aria-label={tb('tern.ui.chat.loadingNewer')}><span class="ring" aria-hidden="true"></span></div>{/if}
			{/snippet}
		</VirtualList>
		{#if unseen > 0 || hasNewer || !atEnd}
			{#if phone}
				<!-- A round button over the thread's bottom corner, as a phone's chat app has, with the count of new messages. -->
				<button type="button" class="jump float" aria-label={unseen > 0 ? tb('tern.ui.chat.newMessages', { n: unseen }) : tb('tern.ui.chat.latest')} onclick={latest}>
					<svg aria-hidden="true" viewBox="0 0 16 16" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M8 3v10M4 9l4 4 4-4" /></svg>
					{#if unseen > 0}<span class="badge" aria-hidden="true">{unseen > 99 ? '99+' : unseen}</span>{/if}
				</button>
			{:else}
				<!-- A strip across the thread's foot, rather than a button floating over the messages: it covers no sender or bubble in the middle, and the list keeps its size, so nothing moves under the pointer when it shows. -->
				<div class="jumpbar">
					<button type="button" class={['jump', { quiet: unseen === 0 && !hasNewer }]} onclick={latest}>
						<svg aria-hidden="true" viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M8 3v10M4 9l4 4 4-4" /></svg>
						{#if unseen > 0}{tb('tern.ui.chat.newMessages', { n: unseen })}{:else}{tb('tern.ui.chat.latest')}{/if}
					</button>
				</div>
			{/if}
		{/if}
	</div>
	<span class="tern-sr-only" id="{uid}-show">{tb('tern.ui.chat.showOriginal')}</span>
	<div class="tern-sr-only" role="log" aria-label={label ?? tb('tern.ui.chat.label')}>
		{#each heard as h (h.key)}<p>{h.text}</p>{/each}
	</div>
	{#if typingLine}
		<p class="typing" role="status">
			{#if Array.isArray(typing)}<span class="dots" aria-hidden="true"><span></span><span></span><span></span></span>{/if}{typingLine}
		</p>
	{/if}
	{#if onsend}
		<Composer
			bind:value={draft}
			bind:replying={() => quote(replyingTo), (q) => (replyingTo = fromQuote(q))}
			bind:editing={() => quote(editing), (q) => (editing = fromQuote(q))}
			onsend={send}
			{placeholder}
			{disabled}
			{triggers}
			{onattach}
			{accept}
			{enter}
			{oninput}
			{emoji}
			{look}
			{attachOptions}
			class="tern-chat-composer"
		/>
	{/if}
	<span class="tern-sr-only" role="status">{copied}</span>
	{#if picker && shown}
		{const Picker = $derived(picker.component)}
		<Picker
			{...picker.props}
			anchor={shown.anchor}
			sheet={shown.sheet ? true : (picker.props.sheet ?? 'auto')}
			bind:open={() => !!picking, (v) => !v && (picking = null)}
			align={shown.align}
			onpick={(e, pick) => {
				const m = picking?.m;
				if (m) onreact?.(m, e);
				picker.props.onpick?.(e, pick);
			}}
			onclose={() => {
				// Focus goes back to what opened it, also from a point, where the picker has no element.
				const back = pickReturn;
				pickReturn = null;
				setTimeout(() => {
					if (back?.isConnected && (!document.activeElement || document.activeElement === document.body)) back.focus();
				});
			}}
		/>
	{/if}
	{#if open}
		<!-- open is read through ?. as it can turn null while the menu closes. -->
		<MenuList
			items={open?.kind === 'react' ? reactItems(open.m) : open ? itemsFor(open.m, 'context') : []}
			id="{uid}-menu"
			label={open?.kind === 'react' ? tb('tern.ui.chat.addReaction') : open ? actionsLabel(open.m) : ''}
			anchor={open?.anchor ?? { x: 0, y: 0 }}
			align={open && mine(open.m) ? 'end' : 'start'}
			focus={open?.touch ? 'none' : 'first'}
			inside={() => [open?.anchor instanceof Element ? open.anchor : null]}
			onclose={(how) => {
				const back = open?.back;
				open = null;
				if (how.returnFocus && back?.isConnected) back.focus();
			}}
		/>
	{/if}
	{#if removing}
		<AlertDialog
			bind:open={removeOpen}
			title={tb('tern.ui.chat.removeTitle', { name: removing.author.name })}
			description={tb('tern.ui.chat.removeText')}
			confirmLabel={tb('tern.ui.chat.removeConfirm')}
			danger
			onconfirm={async () => {
				const m = removing;
				if (m && ondelete) await ondelete(m, removeReason.trim() || undefined);
			}}
		>
			<Field label={tb('tern.ui.chat.removeReason')}><Input bind:value={removeReason} autocomplete="off" /></Field>
		</AlertDialog>
	{/if}
</div>

<style>
	.tern-chat {
		position: relative;
		display: flex;
		flex-direction: column;
		height: 28rem;
		min-height: 0;
		color: var(--tern-fg);
		background: var(--tern-chat-bg, var(--tern-surface));
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		overflow: hidden;
	}
	/* The phone look (see look): reactions on the bubble's bottom edge, a
	   sharper corner where a group ends. Set these on .tern-chat to tune it. */
	.tern-chat.phone {
		--tern-chat-reaction-overlap: 0.625rem;
		--tern-chat-chip-height: 1.625rem;
		--tern-chat-tail: 0.3125rem;
	}
	@media (pointer: coarse) {
		.tern-chat.look-auto {
			--tern-chat-reaction-overlap: 0.625rem;
			--tern-chat-chip-height: 1.625rem;
			--tern-chat-tail: 0.3125rem;
		}
	}
	.tern-chat.flush {
		border: 0;
		border-radius: 0;
	}
	@media (max-width: 40rem) {
		.tern-chat.flush-phone {
			border: 0;
			border-radius: 0;
		}
	}
	.thread {
		position: relative;
		flex: 1;
		min-height: 0;
	}
	.thread :global(.tern-chat-list) {
		position: absolute;
		inset: 0;
		/* The messages' layers (a bubble, its bar) stay inside the list, under the buttons over it. */
		isolation: isolate;
		/* A message's buttons scrolled into view by focus keep their ring. */
		scroll-padding-block: 0.5rem;
	}
	/* The list's rows are as wide as the list (a VirtualList's rows can be
	   as wide as their content, for tables): a message wraps instead. */
	.thread :global(.tern-chat-list .space),
	.thread :global(.tern-chat-list .rows) {
		min-width: 0;
	}
	.item {
		padding: 0 0.75rem;
	}
	.day {
		display: flex;
		justify-content: center;
		padding-top: 0.75rem;
		padding-bottom: 0.5rem;
	}
	.day.top {
		padding-top: 0.75rem;
	}
	.day span {
		padding: 0.125rem 0.625rem;
		font-size: 0.75rem;
		font-weight: 550;
		color: var(--tern-muted);
		background: var(--tern-surface-2);
		border-radius: 999px;
	}
	.message {
		position: relative;
		display: flex;
		align-items: flex-end;
		gap: 0.5rem;
		padding-top: 1px;
		padding-bottom: 1px;
	}
	.message.first {
		padding-top: 0.5rem;
	}
	.message.end {
		padding-bottom: 0.75rem;
	}
	.message.own {
		flex-direction: row-reverse;
	}
	.gutter {
		flex: none;
		width: 1.75rem;
	}
	/* The avatar at the bottom edge of the group's last bubble, in the gutter
	   before it: not by its reactions, time or readers under it. */
	.avatar {
		position: absolute;
		bottom: 0;
		inset-inline-end: calc(100% + 0.5rem);
		display: flex;
	}
	.stack {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 2px;
		min-width: 0;
		max-width: 85%;
		border-radius: 1rem;
	}
	.stack:focus {
		outline: none;
	}
	.stack:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.own .stack {
		align-items: flex-end;
	}
	/* Everything in a message wraps or shrinks inside its column: nothing
	   makes the thread wider than its box. */
	.stack > :global(*) {
		min-width: 0;
		max-width: 100%;
	}
	.author {
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
		padding: 0 0.75rem;
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--tern-muted);
	}
	/* With authorCard: the name is a button that looks like the name. */
	/* A 24px target over the name's line, which stays as tall as before. */
	.author-button {
		margin: -3px 0;
		padding-block: 3px;
		font: inherit;
		font-size: 0.75rem;
		font-weight: 600;
		line-height: inherit;
		color: var(--tern-muted);
		text-align: start;
		background: none;
		border: 0;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.author-button:hover {
		color: var(--tern-fg);
		text-decoration: underline;
	}
	.author-button:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 1px;
	}
	.face {
		display: flex;
		cursor: pointer;
	}
	.line {
		position: relative;
		display: flex;
		align-items: center;
		gap: 0.25rem;
		max-width: 100%;
	}
	.own .line {
		flex-direction: row-reverse;
	}
	.bubble {
		position: relative;
		min-width: 0;
		max-width: 100%;
		box-sizing: border-box;
		padding: 0.4375rem 0.75rem;
		font-size: var(--tern-chat-font, 0.875rem);
		line-height: 1.4;
		overflow-wrap: anywhere;
		color: var(--tern-chat-other-fg, var(--tern-fg));
		background: var(--tern-chat-other-bg, var(--tern-surface-2));
		border-radius: var(--tern-chat-radius, 1rem);
		transition: box-shadow 0.3s;
	}
	/* A group's bubbles: the corners where they meet, on the sender's side, are
	   small; the last one's bottom corner there is the group's tail. */
	.message:not(.first):not(.own) .bubble {
		border-top-left-radius: var(--tern-chat-joined, 0.375rem);
	}
	.message:not(.last):not(.own) .bubble {
		border-bottom-left-radius: var(--tern-chat-joined, 0.375rem);
	}
	.message.tail:not(.own) .bubble {
		border-bottom-left-radius: var(--tern-chat-tail, var(--tern-chat-radius, 1rem));
	}
	.own .bubble {
		color: var(--tern-chat-own-fg, var(--tern-accent-fg));
		background: var(--tern-chat-own-bg, var(--tern-accent));
	}
	.own:not(.first) .bubble {
		border-top-right-radius: var(--tern-chat-joined, 0.375rem);
	}
	.own:not(.last) .bubble {
		border-bottom-right-radius: var(--tern-chat-joined, 0.375rem);
	}
	.own.tail .bubble {
		border-bottom-right-radius: var(--tern-chat-tail, var(--tern-chat-radius, 1rem));
	}
	/* Only an image or a video: it is the bubble, with the bubble's corners and
	   no frame, and its time on it. */
	.bubble.media {
		padding: 0;
		background: transparent;
		overflow: hidden;
	}
	/* A hairline over its edge keeps a light image's rounded corners apart
	   from a light thread (--tern-chat-media-ring, the separators' colour by
	   default): over the image, inside it, so it takes no room. */
	.bubble.media::after {
		content: '';
		position: absolute;
		inset: 0;
		border: 0.5px solid var(--tern-chat-media-ring, var(--tern-border));
		border-radius: inherit;
		pointer-events: none;
	}
	.bubble.media :global(:is(img, video, picture, a)) {
		display: block;
	}
	/* Rounded themselves too: Tern Native doesn't clip a view's children to its rounded corners. */
	.bubble.media :global(:is(img, video)) {
		border-radius: var(--tern-chat-radius, 1rem);
	}
	.stamp {
		position: absolute;
		bottom: 0.375rem;
		inset-inline-end: 0.5rem;
		padding: calc(0.0625rem - 0.5px) calc(0.4375rem - 0.5px);
		font-size: 0.6875rem;
		line-height: 1.35;
		white-space: nowrap;
		color: #fff;
		/* At least 4.5:1 for the white text, over a white image too. */
		background: rgb(0 0 0 / 0.56);
		/* Over a dark photo the scrim is as dark as the photo, and the pill
		   would have no edge: a light hairline keeps its shape. */
		border: 0.5px solid rgb(255 255 255 / 0.3);
		border-radius: 999px;
		pointer-events: none;
	}
	/* Reactions on the bubble's bottom edge (the phone look): the time goes above them. */
	.bubble.media.reacted .stamp {
		bottom: calc(0.375rem + var(--tern-chat-reaction-overlap, 0px));
	}
	/* An image with text under it: at the bubble's top, edge to edge. */
	.bubble.media-top {
		overflow: hidden;
	}
	.bubble.media-top > :global([data-tern-lead]) {
		display: block;
		max-width: none;
		margin: -0.4375rem -0.75rem 0.375rem;
	}
	.bubble.media-top > :global([data-tern-lead]),
	.bubble.media-top > :global([data-tern-lead] :is(img, video)) {
		border-top-left-radius: var(--tern-chat-radius, 1rem);
		border-top-right-radius: var(--tern-chat-radius, 1rem);
	}
	/* The text under it wraps at the image's width rather than widening the bubble. */
	.bubble.media-top > :global(:not([data-tern-lead]):not(.tern-sr-only):not(.edited)) {
		display: block;
		width: 0;
		min-width: 100%;
	}
	.flash .bubble {
		box-shadow: 0 0 0 3px var(--tern-ring);
	}
	.text {
		white-space: pre-wrap;
	}
	/* A message's own content, such as code or a file's card, stays in its bubble. */
	.bubble :global(pre) {
		max-width: 100%;
		overflow-x: auto;
	}
	.bubble :global(img),
	.bubble :global(video) {
		max-width: 100%;
		height: auto;
	}
	.bubble.deleted {
		font-style: italic;
		color: var(--tern-muted);
		background: transparent;
		border: 1px dashed var(--tern-border-strong);
	}
	.edited {
		margin-inline-start: 0.375rem;
		font-size: 0.75rem;
		opacity: 0.75;
	}
	.bubble.failed {
		opacity: 0.6;
	}
	.quote {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		max-width: 100%;
		margin: 0;
		padding: 0.25rem 0.625rem;
		font: inherit;
		font-size: 0.75rem;
		text-align: start;
		color: var(--tern-muted);
		background: transparent;
		border: 0;
		border-left: 3px solid var(--tern-border-strong);
		border-radius: 0 var(--tern-radius-sm) var(--tern-radius-sm) 0;
		overflow: hidden;
		cursor: pointer;
	}
	.quote:hover {
		background: var(--tern-surface-2);
	}
	.quote:focus-visible,
	.chip:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.qauthor {
		font-weight: 600;
		color: var(--tern-fg);
	}
	.qtext {
		display: -webkit-box;
		max-width: min(20rem, 100%);
		overflow-wrap: anywhere;
		overflow: hidden;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
	}
	.tools {
		flex: none;
		opacity: 0;
		transition: opacity var(--tern-duration);
	}
	.line:hover .tools,
	.message:focus-within .tools,
	.touch .tools {
		opacity: 1;
	}
	@media (hover: none) {
		.tools {
			opacity: 1;
		}
	}
	/* The action bar: at the top edge of the message's bubble, on its outer
	   side (the end for mine, the start for others'), while the message is
	   bubble is hovered or the message has focus. */
	.bar {
		position: absolute;
		top: 0;
		inset-inline-start: 0.5rem;
		z-index: 1;
		display: flex;
		gap: 1px;
		padding: 2px;
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: calc(var(--tern-radius-sm) + 3px);
		box-shadow: var(--tern-shadow);
		/* Mostly above the bubble, so it covers little of its text. */
		translate: 0 -80%;
		opacity: 0;
		pointer-events: none;
		transition: opacity var(--tern-duration);
	}
	.own .bar {
		inset-inline-start: auto;
		inset-inline-end: 0.5rem;
	}
	/* With author cards the name is a button: the bar sits above it rather than over it. */
	.cards .message.first:not(.own) .bar {
		translate: 0 calc(-80% - 1.25rem);
	}
	/* Hovering the bubble (or the bar, which overlaps its top edge, so the
	   pointer can move onto it), not the empty side of the row. Also while
	   its menu or picker is open, and with keyboard focus in the message. */
	.line:hover .bar,
	.message:focus-within .bar,
	.bar:has([aria-expanded='true']) {
		opacity: 1;
		pointer-events: auto;
	}
	/* The More menu is inside the bar, and doesn't inherit its pointer-events. */
	.bar :global([role='menu']) {
		pointer-events: auto;
	}
	/* Touch screens open the context menu by a long press instead. The bar
	   stays for screen readers, and shows when a keyboard focuses it. */
	@media (hover: none) {
		.bar:not(:focus-within) {
			position: absolute;
			width: 1px;
			height: 1px;
			padding: 0;
			margin: -1px;
			overflow: hidden;
			clip-path: inset(50%);
			white-space: nowrap;
			border: 0;
		}
		.message {
			-webkit-touch-callout: none;
		}
	}
	.touch .bar:not(:focus-within) {
		width: 1px;
		height: 1px;
		padding: 0;
		margin: -1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
		border: 0;
		/* Nor a chip's height, colour and ring: Tern Native doesn't clip it away, and they drew a white line. */
		min-height: 0;
		background: none;
		box-shadow: none;
	}
	.act {
		display: grid;
		place-items: center;
		width: var(--tern-control-height);
		height: var(--tern-control-height);
		margin: 0;
		padding: 0;
		font: inherit;
		color: var(--tern-fg);
		background: transparent;
		border: 1px solid transparent;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.act.emoji {
		font-size: 1rem;
		line-height: 1;
	}
	.act:hover,
	.act[aria-expanded='true'] {
		background: var(--tern-surface-2);
	}
	.act[aria-pressed='true'] {
		background: var(--tern-accent-soft);
		border-color: var(--tern-accent);
	}
	.act:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 0;
	}
	.reactions {
		position: relative;
		z-index: 1;
		display: flex;
		flex-wrap: wrap;
		min-width: 0;
		max-width: 100%;
		gap: 0.25rem;
		padding: 0 0.25rem;
		/* The phone look: over the bubble's bottom edge, a little in from its outer corner. */
		margin-top: calc(-1 * var(--tern-chat-reaction-overlap, 0px));
		padding-inline: calc(0.25rem + var(--tern-chat-reaction-overlap, 0px) / 2);
	}
	.own .reactions {
		justify-content: flex-end;
	}
	.chip {
		display: inline-flex;
		align-items: center;
		gap: 0.25rem;
		min-height: var(--tern-chat-chip-height, 1.5rem);
		margin: 0;
		padding: 0 0.5rem;
		font: inherit;
		font-size: 0.75rem;
		line-height: 1;
		color: var(--tern-fg);
		background: var(--tern-chat-reaction-bg, var(--tern-surface));
		border: 1px solid var(--tern-border);
		border-radius: 999px;
		/* A ring in the thread's colour keeps a chip apart from the bubble it overlaps. */
		box-shadow: 0 0 0 calc(var(--tern-chat-reaction-overlap, 0px) / 5) var(--tern-chat-bg, var(--tern-surface));
	}
	button.chip {
		cursor: pointer;
	}
	button.chip:hover {
		border-color: var(--tern-border-strong);
	}
	.chip.mine {
		color: var(--tern-fg);
		background: var(--tern-accent-soft);
		border-color: var(--tern-accent);
	}
	/* The emoji's glyph is taller than its font size: a line box of 1 would
	   cut its top where text is drawn in a box of the line's height (Tern
	   Native's labels). */
	.chip > span:first-child {
		line-height: 1.3;
	}
	.chip .count {
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}
	.chip.add {
		padding: 0 0.375rem;
		color: var(--tern-muted);
	}
	/* Touch screens: the system's body text in bubbles (17pt; set
	   --tern-chat-font to choose), and reaction chips a finger hits: 32pt
	   tall, with the gap above and below them counting as theirs. */
	@media (pointer: coarse) {
		.tern-chat {
			--tern-chat-font: 1.0625rem;
		}
		.reactions {
			gap: 0.375rem;
			/* Room for a finger above and below; none above where the chips overlap the bubble. */
			padding-top: max(0px, calc(0.375rem - var(--tern-chat-reaction-overlap, 0px)));
			padding-bottom: 0.375rem;
		}
		.chip {
			position: relative;
			min-height: var(--tern-chat-chip-height, 2rem);
			padding: 0 0.5rem;
			font-size: 0.8125rem;
		}
		button.chip::before {
			content: '';
			position: absolute;
			inset: -0.375rem -0.1875rem;
		}
	}
	/* A message's time beside its bubble, at the inner side, while a pointer
	   hovers the bubble; under it when shown (see times). */
	.when {
		position: absolute;
		top: 50%;
		inset-inline-start: 100%;
		padding-inline: 0.5rem;
		font-size: 0.6875rem;
		white-space: nowrap;
		color: var(--tern-muted);
		translate: 0 -50%;
		/* Out of the layout until shown: beside a wide bubble it would make the list wider. */
		display: none;
		pointer-events: none;
	}
	.own .when {
		inset-inline-start: auto;
		inset-inline-end: 100%;
	}
	@media (hover: hover) {
		.line:hover .when {
			display: block;
		}
	}
	.touch .when {
		display: none;
	}
	/* Touch screens add a reaction from the long-press menu: the add button
	   stays for screen readers, and shows when a keyboard focuses it. */
	@media (hover: none) {
		.chip.add:not(:focus) {
			position: absolute;
			width: 1px;
			height: 1px;
			padding: 0;
			margin: -1px;
			overflow: hidden;
			clip-path: inset(50%);
			white-space: nowrap;
			border: 0;
		}
	}
	.touch .chip.add:not(:focus) {
		position: absolute;
		width: 1px;
		height: 1px;
		padding: 0;
		margin: -1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
		border: 0;
		/* Nor a chip's height, colour and ring: Tern Native doesn't clip it away, and they drew a white line. */
		min-height: 0;
		background: none;
		box-shadow: none;
	}
	.meta,
	.receipt {
		padding: 0 0.5rem;
		font-size: 0.6875rem;
		color: var(--tern-muted);
	}
	.receipt {
		font-weight: 550;
	}
	.error {
		color: var(--tern-danger);
	}
	.reads {
		display: flex;
		padding: 0 0.25rem;
	}
	.faces {
		display: inline-flex;
		align-items: center;
	}
	.faces > :global(*) {
		box-shadow: 0 0 0 1.5px var(--tern-surface);
		border-radius: 50%;
	}
	.faces > :global(* + *) {
		margin-left: -0.25rem;
	}
	.more-reads {
		margin-left: 0.25rem;
		font-size: 0.625rem;
		color: var(--tern-muted);
		box-shadow: none;
	}
	/* A small spinner, centred above the first row (or below the last). */
	.loading {
		display: flex;
		justify-content: center;
		padding: 0.625rem 0 0.25rem;
	}
	.loading.bottom {
		padding: 0.25rem 0 0.625rem;
	}
	.loading .ring {
		box-sizing: border-box;
		width: 1.375rem;
		height: 1.375rem;
		border: 2px solid color-mix(in oklch, var(--tern-muted) 25%, transparent);
		border-top-color: var(--tern-muted);
		border-radius: 50%;
		animation: tern-chat-spin 0.8s linear infinite;
	}
	@keyframes tern-chat-spin {
		to {
			transform: rotate(1turn);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.loading .ring {
			animation-duration: 2s;
		}
	}

	.jumpbar {
		position: absolute;
		inset: auto 0 0;
		z-index: 3;
		display: flex;
		justify-content: center;
		padding: 0.375rem 0.75rem;
		background: var(--tern-surface);
		border-top: 1px solid var(--tern-border);
	}
	.jump {
		display: inline-flex;
		align-items: center;
		gap: 0.375rem;
		padding: 0.3125rem 0.75rem;
		font: inherit;
		font-size: 0.8125rem;
		font-weight: 550;
		color: var(--tern-accent-fg);
		background: var(--tern-accent);
		border: 0;
		border-radius: 999px;
		cursor: pointer;
	}
	.jump.quiet {
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
	}
	/* The phone look's button: round, over the thread's bottom end corner. */
	.jump.float {
		position: absolute;
		bottom: 0.75rem;
		inset-inline-end: 0.75rem;
		z-index: 3;
		justify-content: center;
		width: 2.5rem;
		height: 2.5rem;
		padding: 0;
		color: var(--tern-fg);
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: 50%;
		box-shadow: var(--tern-shadow-lg);
	}
	.badge {
		position: absolute;
		top: -0.375rem;
		inset-inline-end: -0.25rem;
		box-sizing: border-box;
		min-width: 1.25rem;
		height: 1.25rem;
		padding: 0 0.3125rem;
		font-size: 0.6875rem;
		font-weight: 650;
		line-height: 1.25rem;
		text-align: center;
		font-variant-numeric: tabular-nums;
		color: var(--tern-accent-fg);
		background: var(--tern-accent);
		border-radius: 999px;
	}
	.jump:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.typing {
		display: flex;
		align-items: center;
		gap: 0.375rem;
		margin: 0;
		padding: 0.25rem 1rem;
		font-size: 0.75rem;
		color: var(--tern-muted);
	}
	.dots {
		display: inline-flex;
		gap: 2px;
	}
	.dots span {
		width: 4px;
		height: 4px;
		background: currentColor;
		border-radius: 50%;
		animation: tern-chat-dot 1.2s infinite ease-in-out;
	}
	.dots span:nth-child(2) {
		animation-delay: 0.15s;
	}
	.dots span:nth-child(3) {
		animation-delay: 0.3s;
	}
	@keyframes tern-chat-dot {
		0%,
		60%,
		100% {
			opacity: 0.3;
		}
		30% {
			opacity: 1;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.dots span {
			animation: none;
			opacity: 0.6;
		}
	}
	.tern-chat :global(.tern-chat-composer) {
		border-top: 1px solid var(--tern-border);
	}
</style>
