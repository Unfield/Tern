<script lang="ts">
	import { tick, type Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import { native } from '../device/index.js';
	import { pickerOf } from './emoji.js';
	import { applyTrigger, filesOf, findTrigger, sends, type ComposerQuote, type ComposerSend, type ComposerTrigger, type EnterMode, type TriggerMatch } from './composer.js';
	import { formatBytes } from './FileUpload.svelte';
	import Spinner from './Spinner.svelte';
	import MenuList from './MenuList.svelte';
	import type { ComposerEmoji } from './emoji.js';
	import type { MenuItem } from './menu.js';

	type Props = {
		/** The text; bind it to keep a draft. */
		value?: string;
		/** Called with the text each time the user changes it (typing, a picked suggestion), not when the app sets it: for a typing indicator. */
		oninput?: (text: string) => void;
		/** Sends the text with the attachments. The text and files clear at once; a rejected Promise puts them back. */
		onsend?: (text: string, context: ComposerSend) => unknown;
		/** Labels the text field; "Message" by default. */
		label?: string;
		placeholder?: string;
		disabled?: boolean;
		/** Shows a spinner on the send button and holds sending, such as while a slow upload runs. */
		sending?: boolean;
		/** 'send': Enter sends and Shift+Enter starts a line. 'newline': Enter starts a line and Ctrl or Cmd+Enter sends. */
		enter?: EnterMode;
		/** How tall the field grows before it scrolls: about six lines by default. */
		maxHeight?: string;
		/** Suggestions after characters such as @, # or :. */
		triggers?: ComposerTrigger[];
		/** Called with files picked, dropped or pasted; return false to refuse them. Shows the attach button. */
		onattach?: (files: File[]) => unknown;
		/** The pending attachments; bind them. */
		files?: File[];
		/** File types the picker offers, as the input's accept. */
		accept?: string;
		/** Draws a pending attachment, with a function that removes it. */
		attachment?: Snippet<[File, () => void]>;
		/** The message being answered: a banner above the field; bind it. Escape or × clears it. */
		replying?: ComposerQuote | null;
		/** The message being changed: its text fills the field and send becomes save; bind it. */
		editing?: ComposerQuote | null;
		/** Called when the reply or edit is cancelled. */
		oncancel?: (mode: 'reply' | 'edit') => void;
		/**
		 * Shows an emoji button that opens this picker and inserts the pick at the caret: emoji={EmojiPicker}, or
		 * { picker: EmojiPicker, skinTones: true } to set its props. Passed in rather than imported here, so apps
		 * without it don't load it; its data loads when it first opens.
		 */
		emoji?: ComposerEmoji;
		/** Controls before the field, such as an emoji button. */
		before?: Snippet;
		/** Controls between the field and the send button. */
		after?: Snippet;
		/**
		 * The look of a phone's chat app: a + button for attachments, and the send button inside the field, shown
		 * once there is something to send. 'auto' (default): in Tern Native and on touch screens (pointer: coarse).
		 * 'phone': everywhere. 'desktop': never.
		 */
		look?: 'auto' | 'phone' | 'desktop';
		/**
		 * What the + button offers, such as a poll or a location: a menu of these items. With onattach it starts
		 * with "Photo or file…", which opens the system's picker. Without attachOptions, the button is the picker.
		 */
		attachOptions?: MenuItem[];
		class?: string;
	};
	let {
		value = $bindable(''),
		oninput,
		onsend,
		label,
		placeholder,
		disabled = false,
		sending = false,
		enter = 'send',
		maxHeight = '9rem',
		triggers = [],
		onattach,
		files = $bindable([]),
		accept,
		attachment,
		replying = $bindable(null),
		editing = $bindable(null),
		oncancel,
		emoji,
		before,
		after,
		look = 'auto',
		attachOptions,
		class: klass = ''
	}: Props = $props();

	// The + button's menu, when the app gives attachOptions.
	let fileInput = $state<HTMLInputElement>();
	let plus = $state<HTMLButtonElement>();
	let menuOpen = $state(false);
	const attachMenu = $derived.by((): MenuItem[] => {
		if (!attachOptions?.length) return [];
		const file: MenuItem[] = onattach ? [{ label: tb('tern.ui.composer.attachFile'), onselect: () => setTimeout(() => fileInput?.click()) }] : [];
		return [...file, ...attachOptions];
	});

	const uid = $props.id();
	const id = `tern-composer-${uid}`;
	let field = $state<HTMLTextAreaElement>();
	let list = $state<HTMLDivElement>();

	// Editing: the field shows the message's text, and gets the draft back after.
	let shownEditing: ComposerQuote | null = null;
	let draft = '';
	$effect.pre(() => {
		const e = editing;
		if (e === shownEditing) return;
		// The same message again, as a new object: keep what is being typed.
		if (e && shownEditing && e.id !== undefined && e.id === shownEditing.id) {
			shownEditing = e;
			return;
		}
		if (e && !shownEditing) draft = value;
		shownEditing = e;
		value = e ? e.text : draft;
		if (!e) draft = '';
		if (e) tick().then(() => focusEnd());
	});
	$effect.pre(() => {
		if (replying) tick().then(() => field?.focus());
	});

	function focusEnd() {
		if (!field) return;
		field.focus();
		const n = field.value.length;
		field.setSelectionRange?.(n, n);
	}

	/** Puts the caret in the field. */
	export function focus() {
		focusEnd();
	}

	/** Inserts text at the caret, such as an emoji from a picker. */
	export function insert(text: string) {
		const el = field;
		const at = el ? el.selectionStart : value.length;
		const end = el ? el.selectionEnd : value.length;
		value = value.slice(0, at) + text + value.slice(end);
		tick().then(() => {
			el?.focus();
			el?.setSelectionRange?.(at + text.length, at + text.length);
			grow();
		});
	}

	// The emoji picker, shown while it's open.
	let emojiButton = $state<HTMLButtonElement>();
	let emojiOpen = $state(false);
	// Mounted from the first opening on: unmounted together with open turning false, the picker's dialog would
	// never be closed, and Tern Native would keep its sheet and buttons on screen.
	let emojiUsed = $state(false);
	$effect(() => {
		if (emojiOpen) emojiUsed = true;
	});
	const picker = $derived(pickerOf(emoji));

	// Suggestions.
	let match = $state<TriggerMatch | null>(null);
	let trigger = $state<ComposerTrigger | null>(null);
	let results = $state<unknown[]>([]);
	let active = $state(0);
	let searching = $state(false);
	let seq = 0;
	// Escape closes the suggestions until the caret leaves that trigger.
	let dismissed = -1;
	const open = $derived(!!match && !!trigger && (results.length > 0 || searching));
	const chars = $derived(triggers.map((t) => t.char));
	const labelOf = (t: ComposerTrigger, item: unknown) => (t.label ? t.label(item) : String(item));

	function close() {
		match = null;
		trigger = null;
		results = [];
		searching = false;
		seq++;
	}

	function suggest() {
		if (!field || !triggers.length) return;
		const m = findTrigger(value, field.selectionStart ?? value.length, chars);
		const t = m ? (triggers.find((x) => x.char === m.char) ?? null) : null;
		if (!m || !t || m.query.length < (t.minLength ?? 0) || m.start === dismissed) {
			if (!m || m.start !== dismissed) dismissed = -1;
			if (match) close();
			return;
		}
		const same = match && trigger === t && match.start === m.start && match.query === m.query;
		match = m;
		trigger = t;
		if (same) return;
		const n = ++seq;
		let r: unknown[] | Promise<unknown[]>;
		try {
			r = t.search(m.query);
		} catch {
			r = [];
		}
		if (Array.isArray(r)) {
			results = r;
			active = 0;
			searching = false;
			return;
		}
		searching = true;
		r.then(
			(list) => {
				if (n !== seq) return;
				results = list ?? [];
				active = 0;
				searching = false;
			},
			() => {
				if (n !== seq) return;
				results = [];
				searching = false;
			}
		);
	}

	async function choose(i: number) {
		if (!match || !trigger) return;
		const item = results[i];
		if (item === undefined) return;
		const t = trigger;
		const r = applyTrigger(value, match, t.insert(item));
		value = r.text;
		oninput?.(value);
		close();
		t.onselect?.(item);
		await tick();
		field?.focus();
		field?.setSelectionRange?.(r.caret, r.caret);
		grow();
	}

	function move(by: number) {
		const n = results.length;
		if (!n) return;
		active = (active + by + n) % n;
		document.getElementById(`${id}-opt-${active}`)?.scrollIntoView?.({ block: 'nearest' });
	}

	// The field grows with its text: CSS field-sizing where the browser has
	// it, else its scroll height. A native text view grows by itself.
	const sizes = typeof CSS !== 'undefined' && typeof CSS.supports === 'function' && CSS.supports('field-sizing', 'content');
	function grow() {
		if (native || sizes || !field) return;
		field.style.height = 'auto';
		field.style.height = `${field.scrollHeight + 2}px`;
	}
	$effect(() => {
		void value;
		grow();
	});

	// Attachments.
	let over = $state(false);
	let message = $state('');
	function add(list: File[]) {
		if (!list.length || !onattach || disabled) return;
		if (onattach(list) === false) return;
		files = [...files, ...list];
	}
	function remove(f: File) {
		files = files.filter((x) => x !== f);
		const url = previews.get(f);
		if (url) URL.revokeObjectURL(url);
		previews.delete(f);
		message = tb('tern.ui.upload.removed', { name: f.name });
		field?.focus();
	}
	const previews = new Map<File, string>();
	function preview(f: File): string | null {
		if (!f.type?.startsWith('image/') || typeof URL.createObjectURL !== 'function') return null;
		let url = previews.get(f);
		if (!url) {
			url = URL.createObjectURL(f);
			previews.set(f, url);
		}
		return url;
	}
	$effect(() => () => {
		for (const url of previews.values()) URL.revokeObjectURL(url);
	});
	const hasFiles = (e: DragEvent) => Array.from(e.dataTransfer?.types ?? []).includes('Files');

	function picked(e: Event & { currentTarget: HTMLInputElement }) {
		const input = e.currentTarget;
		add(Array.from(input.files ?? []));
		input.value = '';
	}

	function cancel(mode: 'reply' | 'edit') {
		if (mode === 'edit') editing = null;
		else replying = null;
		oncancel?.(mode);
		field?.focus();
	}

	const canSend = $derived(!disabled && !sending && !!onsend && (value.trim() !== '' || (!editing && files.length > 0)));

	async function send() {
		if (!canSend || !onsend) return;
		const text = value.trim();
		const ctx: ComposerSend = { files, replying, editing };
		close();
		files = [];
		replying = null;
		if (editing) {
			// The field gets the draft back once the edit is saved.
			editing = null;
		} else {
			value = '';
		}
		try {
			await onsend(text, ctx);
		} catch {
			// Back as it was, unless something new was typed meanwhile.
			if (ctx.editing) {
				if (!editing) {
					draft = value;
					shownEditing = editing = ctx.editing;
					value = text;
				}
			} else if (!value) value = text;
			if (!files.length) files = ctx.files;
			if (!replying) replying = ctx.replying;
		}
	}

	function onkeydown(e: KeyboardEvent) {
		if (open) {
			switch (e.key) {
				case 'ArrowDown':
					e.preventDefault();
					return move(1);
				case 'ArrowUp':
					e.preventDefault();
					return move(-1);
				case 'Enter':
				case 'Tab':
					if (results.length && !e.shiftKey && !e.isComposing) {
						e.preventDefault();
						choose(active);
					}
					return;
				case 'Escape':
					e.preventDefault();
					e.stopPropagation();
					dismissed = match?.start ?? -1;
					close();
					return;
			}
		}
		if (e.key === 'Escape' && (editing || replying)) {
			e.preventDefault();
			e.stopPropagation();
			cancel(editing ? 'edit' : 'reply');
			return;
		}
		if (sends(e, enter)) {
			e.preventDefault();
			send();
		}
	}

	const shownPlaceholder = $derived(placeholder ?? tb('tern.ui.chat.placeholder'));
	const hint = $derived(enter === 'send' ? tb('tern.ui.chat.hint') : tb('tern.ui.composer.hintNewline'));
	const status = $derived(match && trigger && !searching ? tb('tern.ui.composer.suggestions', { n: results.length }) : '');
</script>

{#snippet plusIcon()}
	<svg class="plus-icon" aria-hidden="true" viewBox="0 0 16 16" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M8 2.5v11M2.5 8h11" /></svg>
{/snippet}

<!-- svelte-ignore a11y_no_static_element_interactions (drops of files: the attach button does the same for the keyboard) -->
<div
	class={['tern-composer', klass, { phone: look === 'phone', 'look-auto': look === 'auto', 'has-after': !!after, native, over, disabled }]}
	ondragover={(e) => {
		if (!onattach || disabled || !hasFiles(e)) return;
		e.preventDefault();
		over = true;
	}}
	ondragleave={(e) => {
		if (!(e.currentTarget as HTMLElement).contains(e.relatedTarget as Node)) over = false;
	}}
	ondrop={(e) => {
		if (!onattach || disabled) return;
		const list = filesOf(e.dataTransfer);
		over = false;
		if (!list.length) return;
		e.preventDefault();
		add(list);
	}}
>
	{#if editing || replying}
		{const q = $derived((editing ?? replying)!)}
		<div class="banner">
			<span class="icon" aria-hidden="true">
				{#if editing}
					<svg viewBox="0 0 16 16" width="14" height="14"><path d="M10.5 2.5l3 3L6 13H3v-3z" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round" /></svg>
				{:else}
					<svg viewBox="0 0 16 16" width="14" height="14"><path d="M6.5 4L2.5 8l4 4M3 8h6.5a4 4 0 0 1 4 4v1" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" /></svg>
				{/if}
			</span>
			<span class="what" id="{id}-banner">
				<strong>{editing ? tb('tern.ui.composer.editing') : tb('tern.ui.composer.replying', { name: q.author ?? '' })}</strong>
				{#if q.text && !editing}<span class="quote">{q.text}</span>{/if}
			</span>
			<button type="button" class="close" aria-label="{tb('tern.ui.composer.cancel')}: {editing ? tb('tern.ui.composer.editing') : tb('tern.ui.composer.replying', { name: q.author ?? '' })}" onclick={() => cancel(editing ? 'edit' : 'reply')}>
				<svg aria-hidden="true" viewBox="0 0 16 16" width="14" height="14"><path d="M4.5 4.5l7 7m0-7l-7 7" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" /></svg>
			</button>
		</div>
	{/if}
	{#if files.length}
		<ul class="files" aria-label={tb('tern.ui.composer.attachments')}>
			{#each files as f (f)}
				<li>
					{#if attachment}
						{@render attachment(f, () => remove(f))}
					{:else}
						{const url = $derived(preview(f))}
						<span class="file">
							{#if url}
								<img src={url} alt="" />
							{:else}
								<svg class="doc" viewBox="0 0 24 24" aria-hidden="true"><path d="M14 3.5H7.5a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h9a2 2 0 0 0 2-2V8M14 3.5 18.5 8M14 3.5V8h4.5" /></svg>
							{/if}
							<span class="name">{f.name}</span>
							<span class="size">{formatBytes(f.size)}</span>
							<button type="button" aria-label={tb('tern.ui.upload.remove', { name: f.name })} onclick={() => remove(f)}>
								<svg aria-hidden="true" viewBox="0 0 16 16" width="12" height="12"><path d="M4.5 4.5l7 7m0-7l-7 7" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" /></svg>
							</button>
						</span>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
	<div class="row">
		{#if attachMenu.length}
			<button
				bind:this={plus}
				type="button"
				class="attach plus"
				aria-label={tb('tern.ui.composer.attachMenu')}
				title={tb('tern.ui.composer.attachMenu')}
				aria-haspopup="menu"
				aria-expanded={menuOpen}
				{disabled}
				onclick={() => (menuOpen = !menuOpen)}
			>
				{@render plusIcon()}
			</button>
			{#if menuOpen && plus}
				<MenuList items={attachMenu} id="{id}-attach" label={tb('tern.ui.composer.attachMenu')} anchor={plus} side="top" align="start" inside={() => [plus ?? null]} onclose={(how) => ((menuOpen = false), how.returnFocus && plus?.focus())} />
			{/if}
			{#if onattach}
				<input bind:this={fileInput} class="picker" type="file" multiple {accept} {disabled} tabindex="-1" aria-hidden="true" onchange={picked} />
			{/if}
		{:else if onattach}
			<span class={['attach', { off: disabled }]}>
				<svg class="clip" aria-hidden="true" viewBox="0 0 16 16" width="18" height="18"><path d="M13.5 7.5l-5.6 5.6a3.3 3.3 0 0 1-4.7-4.7l5.8-5.8a2.2 2.2 0 0 1 3.1 3.1L6.3 11.5a1.1 1.1 0 0 1-1.6-1.6l5.3-5.3" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" /></svg>
				{@render plusIcon()}
				<!-- The real input covers the button, so a tap opens the system's picker on the web and in Tern Native. -->
				<input type="file" multiple {accept} {disabled} aria-label={tb('tern.ui.composer.attach')} title={tb('tern.ui.composer.attach')} onchange={picked} />
			</span>
		{/if}
		{#if picker}
			<button
				bind:this={emojiButton}
				type="button"
				class="emoji"
				aria-label={tb('tern.ui.emoji.open')}
				title={tb('tern.ui.emoji.open')}
				aria-haspopup="dialog"
				aria-expanded={emojiOpen}
				{disabled}
				onclick={() => (emojiOpen = !emojiOpen)}
			>
				<svg aria-hidden="true" viewBox="0 0 16 16" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><circle cx="8" cy="8" r="6" /><path d="M5.6 9.6c1.2 1.3 3.6 1.3 4.8 0M6 6.4h0M10 6.4h0" /></svg>
			</button>
			{#if emojiUsed && emojiButton}
				{const Picker = $derived(picker.component)}
				<Picker
					{...picker.props}
					anchor={emojiButton}
					bind:open={emojiOpen}
					side="top"
					onpick={(e, pick) => {
						insert(e);
						oninput?.(value);
						picker.props.onpick?.(e, pick);
					}}
				/>
			{/if}
		{/if}
		{@render before?.()}
		<div class="field">
			<!-- The placeholder is drawn over the field rather than by it: one line, cut off with an ellipsis, so it
			     never makes the field taller, on the web and in Tern Native alike. -->
			<span class="box">
				<textarea
					bind:this={field}
					bind:value
					id="{id}-field"
					rows="1"
					style:max-height={maxHeight}
					aria-label={label ?? tb('tern.ui.chat.message')}
					aria-describedby="{id}-hint{editing || replying ? ` ${id}-banner` : ''}"
					aria-autocomplete={triggers.length ? 'list' : undefined}
					aria-controls={triggers.length ? `${id}-list` : undefined}
					aria-activedescendant={open && results.length ? `${id}-opt-${active}` : undefined}
					aria-placeholder={shownPlaceholder || undefined}
					{disabled}
					enterkeyhint={enter === 'send' ? 'send' : 'enter'}
					oninput={(e) => {
						oninput?.(e.currentTarget.value);
						suggest();
					}}
					onclick={suggest}
					onkeyup={(e) => {
						if (e.key === 'ArrowLeft' || e.key === 'ArrowRight' || e.key === 'Home' || e.key === 'End') suggest();
					}}
					onblur={(e) => {
						if (!(e.relatedTarget instanceof Node && list?.contains(e.relatedTarget))) close();
					}}
					{onkeydown}
					onpaste={(e) => {
						if (!onattach) return;
						const list = filesOf(e.clipboardData);
						if (!list.length) return;
						e.preventDefault();
						add(list);
					}}
				></textarea>
				{#if !value}<span class="placeholder" aria-hidden="true">{shownPlaceholder}</span>{/if}
			</span>
			<div bind:this={list} class={['suggestions', { open }]} id="{id}-list" role="listbox" aria-label={tb('tern.ui.composer.list')} aria-busy={searching || undefined}>
				{#if open && trigger}
					{const t = $derived(trigger)}
					{#each results as item, i (i)}
						<!-- svelte-ignore a11y_click_events_have_key_events (the field's arrow keys and Enter choose) -->
						<div
							id="{id}-opt-{i}"
							class={['option', { active: i === active }]}
							role="option"
							tabindex="-1"
							aria-selected={i === active}
							onpointerdown={(e) => e.preventDefault()}
							onpointermove={() => (active = i)}
							onclick={() => choose(i)}
						>
							{#if t.item}{@render t.item(item)}{:else}{labelOf(t, item)}{/if}
						</div>
					{/each}
					{#if searching && !results.length}
						<div class="searching"><Spinner size="0.875rem" label={tb('tern.ui.composer.searching')} />{tb('tern.ui.composer.searching')}</div>
					{/if}
				{/if}
			</div>
		</div>
		{@render after?.()}
		<button type="button" class={['send', { idle: !sending && value.trim() === '' && !(files.length && !editing) }]} aria-label={editing ? tb('tern.ui.composer.save') : tb('tern.ui.chat.send')} disabled={!canSend} aria-busy={sending || undefined} onclick={send}>
			{#if sending}
				<Spinner size="1rem" label={tb('tern.ui.chat.sending')} />
			{:else if editing}
				<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16"><path d="M3.5 8.5l3 3 6-7" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
			{:else}
				<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="currentColor"><path d="M2.2 2.3a.6.6 0 0 1 .66-.1l11 5.3a.6.6 0 0 1 0 1.08l-11 5.3a.6.6 0 0 1-.83-.71L3.4 8.6h5.1a.6.6 0 0 0 0-1.2H3.4L2.03 2.83a.6.6 0 0 1 .17-.53z" /></svg>
			{/if}
		</button>
	</div>
	<span class="tern-sr-only" id="{id}-hint">{hint}</span>
	<span class="tern-sr-only" role="status">{status || message}</span>
	{#if over}<div class="drop" aria-hidden="true">{tb('tern.ui.composer.drop')}</div>{/if}
</div>

<style>
	.tern-composer {
		/* The height of the buttons and of a one-line field, and the size of its text. */
		--tern-composer-height: 2.25rem;
		--tern-composer-font: 0.875rem;
		--tern-composer-icon: 18px;
		--tern-composer-radius: 1.125rem;
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		padding: 0.625rem;
		color: var(--tern-fg);
		background: var(--tern-surface);
	}
	.row {
		display: flex;
		align-items: flex-end;
		gap: 0.5rem;
	}
	.field,
	.box {
		flex: 1;
		min-width: 0;
		display: flex;
	}
	.box {
		position: relative;
	}
	/* One line of text in a field as tall as the buttons beside it: their
	   height less the border, less a line of 1.5 times the font, halved. */
	textarea {
		flex: 1;
		min-width: 0;
		box-sizing: border-box;
		min-height: var(--tern-composer-height);
		margin: 0;
		padding: calc((var(--tern-composer-height) - 2px - var(--tern-composer-font) * 1.5) / 2) 0.875rem;
		font: inherit;
		font-size: var(--tern-composer-font);
		line-height: 1.5;
		color: var(--tern-fg);
		background: var(--tern-bg);
		border: 1px solid var(--tern-border-strong);
		border-radius: var(--tern-composer-radius);
		resize: none;
		field-sizing: content;
		transition:
			border-color var(--tern-duration),
			box-shadow var(--tern-duration);
	}
	.placeholder {
		position: absolute;
		top: calc((var(--tern-composer-height) - 2px - var(--tern-composer-font) * 1.5) / 2 + 1px);
		left: calc(0.875rem + 1px);
		right: calc(0.875rem + 1px);
		overflow: hidden;
		font-size: var(--tern-composer-font);
		line-height: 1.5;
		white-space: nowrap;
		text-overflow: ellipsis;
		color: var(--tern-muted);
		pointer-events: none;
	}
	/* UIKit's text view draws its lines at the font's own height, about 1.2
	   times its size, whatever line-height says: the layout measures them so. */
	.native textarea {
		padding-block: calc((var(--tern-composer-height) - 2px - var(--tern-composer-font) * 1.2) / 2);
		line-height: 1.2;
		/* The text view keeps its text inside its box past maxHeight. */
		overflow: hidden;
	}
	.native .placeholder {
		top: calc((var(--tern-composer-height) - 2px - var(--tern-composer-font) * 1.2) / 2 + 1px);
		line-height: 1.2;
	}
	.disabled .placeholder {
		opacity: 0.6;
	}
	textarea:focus-visible,
	textarea:focus {
		outline: none;
		border-color: var(--tern-accent);
		box-shadow: 0 0 0 3px color-mix(in oklch, var(--tern-ring) 30%, transparent);
	}
	textarea:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
	.send,
	.attach,
	.emoji {
		position: relative;
		flex: none;
		display: grid;
		place-items: center;
		width: var(--tern-composer-height);
		height: var(--tern-composer-height);
		padding: 0;
		border: 0;
		border-radius: 50%;
	}
	.attach > svg,
	.emoji > svg {
		width: var(--tern-composer-icon);
		height: var(--tern-composer-icon);
	}
	.send > svg {
		width: calc(var(--tern-composer-icon) - 2px);
		height: calc(var(--tern-composer-icon) - 2px);
	}
	/* Touch screens: buttons a finger hits (44pt), the system's body text
	   (17pt; 16px or more also keeps iOS from zooming into the field). */
	@media (pointer: coarse) {
		.tern-composer {
			--tern-composer-height: 2.75rem;
			--tern-composer-font: 1.0625rem;
			--tern-composer-icon: 24px;
			--tern-composer-radius: 1.375rem;
		}
	}
	.send {
		color: var(--tern-accent-fg);
		background: var(--tern-accent);
		cursor: pointer;
	}
	.attach .plus-icon {
		display: none;
	}
	.attach.plus .plus-icon {
		display: block;
	}
	.attach.plus {
		cursor: pointer;
	}
	.attach.plus:disabled {
		opacity: 0.45;
		cursor: not-allowed;
	}
	.attach.plus[aria-expanded='true'] {
		color: var(--tern-fg);
		background: var(--tern-surface-2);
	}
	.attach.plus:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.picker {
		display: none;
	}
	/* The phone look (see look): a + for attachments, and the send button
	   inside the field, shown once there is something to send. */
	.tern-composer.phone .send {
		/* Inside the field, at its end: over the field's padding there. */
		width: calc(var(--tern-composer-height) - 0.5rem);
		height: calc(var(--tern-composer-height) - 0.5rem);
		margin-block-end: 0.25rem;
		margin-inline-start: calc(-1 * var(--tern-composer-height));
		inset-inline-end: 0.25rem;
		z-index: 1;
	}
	.tern-composer.phone .send.idle {
		display: none;
	}
	.tern-composer.phone textarea {
		padding-inline-end: var(--tern-composer-height);
	}
	.tern-composer.phone .placeholder {
		right: calc(var(--tern-composer-height) + 1px);
	}
	.tern-composer.phone.has-after .send {
		margin-inline-start: 0;
		inset-inline-end: 0;
	}
	.tern-composer.phone .clip {
		display: none;
	}
	.tern-composer.phone .plus-icon {
		display: block;
	}
	@media (pointer: coarse) {
		.tern-composer.look-auto .send {
			/* Inside the field, at its end: over the field's padding there. */
			width: calc(var(--tern-composer-height) - 0.5rem);
			height: calc(var(--tern-composer-height) - 0.5rem);
			margin-block-end: 0.25rem;
			margin-inline-start: calc(-1 * var(--tern-composer-height));
			inset-inline-end: 0.25rem;
			z-index: 1;
		}
		.tern-composer.look-auto .send.idle {
			display: none;
		}
		.tern-composer.look-auto textarea {
			padding-inline-end: var(--tern-composer-height);
		}
		.tern-composer.look-auto .placeholder {
			right: calc(var(--tern-composer-height) + 1px);
		}
		.tern-composer.look-auto.has-after .send {
			margin-inline-start: 0;
			inset-inline-end: 0;
		}
		.tern-composer.look-auto .clip {
			display: none;
		}
		.tern-composer.look-auto .plus-icon {
			display: block;
		}
	}
	.send:hover:not(:disabled) {
		background: var(--tern-accent-hover);
	}
	.send:disabled {
		opacity: 0.45;
		cursor: not-allowed;
	}
	.send:focus-visible,
	.close:focus-visible,
	.files button:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.attach,
	.emoji {
		color: var(--tern-muted);
		background: transparent;
	}
	.emoji {
		cursor: pointer;
	}
	.emoji:hover:not(:disabled),
	.emoji[aria-expanded='true'] {
		color: var(--tern-fg);
		background: var(--tern-surface-2);
	}
	.emoji:disabled {
		opacity: 0.45;
		cursor: not-allowed;
	}
	.emoji:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.attach:hover:not(.off):not(:disabled) {
		color: var(--tern-fg);
		background: var(--tern-surface-2);
	}
	.attach:focus-within {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.attach.off {
		opacity: 0.45;
	}
	.attach input {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		margin: 0;
		opacity: 0;
		cursor: pointer;
	}
	.attach input:disabled {
		cursor: not-allowed;
	}
	.banner {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0.375rem 0.375rem 0.375rem 0.625rem;
		font-size: 0.8125rem;
		background: var(--tern-surface-2);
		border-left: 3px solid var(--tern-accent);
		border-radius: var(--tern-radius-sm);
	}
	.banner .icon {
		display: grid;
		color: var(--tern-accent);
	}
	.what {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
	}
	.what strong {
		font-weight: 600;
	}
	.quote {
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
		color: var(--tern-muted);
	}
	.close {
		flex: none;
		display: grid;
		place-items: center;
		width: 1.75rem;
		height: 1.75rem;
		padding: 0;
		color: var(--tern-muted);
		background: transparent;
		border: 0;
		border-radius: 50%;
		cursor: pointer;
	}
	.close:hover {
		color: var(--tern-fg);
		background: var(--tern-surface);
	}
	.files {
		display: flex;
		flex-wrap: wrap;
		gap: 0.375rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.file {
		display: inline-flex;
		align-items: center;
		gap: 0.375rem;
		max-width: 16rem;
		padding: 0.25rem 0.25rem 0.25rem 0.375rem;
		font-size: 0.75rem;
		background: var(--tern-surface-2);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius-sm);
	}
	.file img,
	.file .doc {
		flex: none;
		width: 1.5rem;
		height: 1.5rem;
		border-radius: 3px;
		object-fit: cover;
	}
	.file .doc {
		fill: none;
		stroke: var(--tern-muted);
		stroke-width: 1.5;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.name {
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}
	.size {
		flex: none;
		color: var(--tern-muted);
	}
	.files button {
		flex: none;
		display: grid;
		place-items: center;
		width: 1.5rem;
		height: 1.5rem;
		padding: 0;
		color: var(--tern-muted);
		background: transparent;
		border: 0;
		border-radius: 50%;
		cursor: pointer;
	}
	.files button:hover {
		color: var(--tern-fg);
		background: var(--tern-surface);
	}
	.suggestions {
		display: none;
	}
	.suggestions.open {
		position: absolute;
		left: 0.625rem;
		right: 0.625rem;
		bottom: calc(100% - 0.25rem);
		z-index: 10;
		display: block;
		max-height: 14rem;
		overflow-y: auto;
		padding: 0.25rem;
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		box-shadow: var(--tern-shadow-lg);
	}
	.option {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		min-height: 2rem;
		padding: 0.25rem 0.5rem;
		font-size: 0.875rem;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.option.active {
		color: var(--tern-fg);
		background: var(--tern-accent-soft);
	}
	.searching {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0.375rem 0.5rem;
		font-size: 0.8125rem;
		color: var(--tern-muted);
	}
	.drop {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		font-size: 0.875rem;
		font-weight: 600;
		color: var(--tern-accent);
		background: color-mix(in oklch, var(--tern-accent-soft) 90%, transparent);
		border: 2px dashed var(--tern-accent);
		border-radius: inherit;
		pointer-events: none;
	}
</style>
