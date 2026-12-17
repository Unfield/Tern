<script lang="ts">
	import { untrack, type Snippet } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import Avatar from './Avatar.svelte';
	import Textarea from './Textarea.svelte';
	import { chatItems, relativeDay, type ChatID, type ChatMessage } from './chat.js';
	import { formatTime } from './clock.js';
	import { format } from './dates.js';
	import { toTime } from './time.js';

	type Props = {
		/** The messages, oldest first. Add new ones at the end, from a socket or a stream. */
		messages: ChatMessage[];
		/** The id of the user reading: their messages are on the end side. */
		me?: ChatID;
		/** Names the conversation for screen readers. */
		label?: string;
		/** Sends what was typed. The composer is shown when it is set; a rejected Promise puts the text back. */
		onsend?: (text: string) => unknown;
		placeholder?: string;
		/** Turns the composer off, such as while offline. */
		disabled?: boolean;
		/** A line under the messages, such as "Ada is typing…". */
		typing?: string;
		/** A message's content; its text by default. */
		message?: Snippet<[ChatMessage]>;
		/** Minutes between messages of one author that start a new group. */
		gap?: number;
		locale?: string;
		/** A 12-hour clock for the times; the locale's by default. */
		hour12?: boolean;
		class?: string;
	};
	let { messages, me, label, onsend, placeholder, disabled = false, typing, message: messageSnippet, gap = 5, locale, hour12, class: klass = '' }: Props = $props();

	const uid = $props.id();
	const items = $derived(chatItems(messages, me, gap));
	let scroller = $state<HTMLDivElement>();
	let draft = $state('');
	// Whether the reader is at the newest message; new ones scroll into view only then.
	let stuck = true;
	let unseen = $state(0);
	let lastKey = '';

	const timeOf = (m: ChatMessage) => {
		const d = new Date(toTime(m.at));
		return formatTime(d.getHours() * 60 + d.getMinutes(), locale, hour12);
	};
	const dayText = (day: string) => {
		const r = relativeDay(day, Date.now());
		return r ? tb(`tern.ui.chat.${r}`) : format(day, locale, { weekday: 'long', month: 'long', day: 'numeric' });
	};

	function toEnd() {
		if (scroller) scroller.scrollTop = scroller.scrollHeight;
		unseen = 0;
		stuck = true;
	}

	$effect(() => {
		const last = messages[messages.length - 1];
		const key = last ? String(last.id) : '';
		untrack(() => {
			if (!scroller || key === lastKey) return;
			const first = lastKey === '';
			lastKey = key;
			const own = !!last && me !== undefined && last.author.id === me;
			if (first || stuck || own) toEnd();
			else unseen += 1;
		});
	});

	// When the thread's box changes size (the typing line comes and goes,
	// the window resizes), it keeps to the newest message if it was there.
	$effect(() => {
		const el = scroller;
		if (!el || typeof ResizeObserver === 'undefined') return;
		const ro = new ResizeObserver(() => {
			if (stuck) el.scrollTop = el.scrollHeight;
		});
		ro.observe(el);
		return () => ro.disconnect();
	});

	async function send() {
		const text = draft.trim();
		if (!text || disabled || !onsend) return;
		draft = '';
		stuck = true;
		try {
			await onsend(text);
		} catch {
			if (!draft) draft = text;
		}
	}
</script>

<div class="tern-chat {klass}">
	<!-- svelte-ignore a11y_no_noninteractive_tabindex (a scrolling region the keyboard can scroll) -->
	<div
		class="scroller"
		bind:this={scroller}
		role="log"
		aria-label={label ?? tb('tern.ui.chat.label')}
		tabindex="0"
		onscroll={() => {
			if (!scroller) return;
			stuck = scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight < 48;
			if (stuck) unseen = 0;
		}}
	>
		<ol class="messages">
			{#each items as it (it.key)}
				{#if it.kind === 'day'}
					<li class="day"><span>{dayText(it.day)}</span></li>
				{:else}
					{@const m = it.message}
					<li class="message" class:own={it.own} class:first={it.first} class:last={it.last}>
						{#if !it.own}
							<span class="avatar" aria-hidden="true">
								{#if it.last}<Avatar name={m.author.name} src={m.author.avatar} size="1.75rem" />{/if}
							</span>
						{/if}
						<div class="stack">
							{#if it.first && !it.own}<span class="author" aria-hidden="true">{m.author.name}</span>{/if}
							<div class="bubble" class:failed={m.status === 'failed'}>
								<span class="tern-sr-only">{it.own ? tb('tern.ui.chat.you') : m.author.name}, {timeOf(m)}: </span>{#if messageSnippet}{@render messageSnippet(m)}{:else}<span class="text">{m.text}</span>{/if}
							</div>
							{#if it.last || m.status === 'sending' || m.status === 'failed'}
								<span class="meta" aria-hidden={m.status === 'sending' || m.status === 'failed' ? undefined : 'true'}>
									<time datetime={new Date(toTime(m.at)).toISOString()}>{timeOf(m)}</time>
									{#if m.status === 'sending'}· {tb('tern.ui.chat.sending')}{:else if m.status === 'failed'}<span class="error">· {tb('tern.ui.chat.failed')}</span>{/if}
								</span>
							{/if}
						</div>
					</li>
				{/if}
			{/each}
		</ol>
	</div>
	{#if unseen > 0}
		<button type="button" class="jump" onclick={toEnd}>
			<svg aria-hidden="true" viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M8 3v10M4 9l4 4 4-4" /></svg>
			{tb('tern.ui.chat.newMessages', { n: unseen })}
		</button>
	{/if}
	{#if typing}<p class="typing" role="status">{typing}</p>{/if}
	{#if onsend}
		<form
			class="composer"
			onsubmit={(e) => {
				e.preventDefault();
				send();
			}}
		>
			<Textarea
				bind:value={draft}
				rows={1}
				class="tern-chat-input"
				aria-label={tb('tern.ui.chat.message')}
				aria-describedby="tern-chat-{uid}-hint"
				placeholder={placeholder ?? tb('tern.ui.chat.placeholder')}
				{disabled}
				onkeydown={(e: KeyboardEvent) => {
					if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
						e.preventDefault();
						send();
					}
				}}
			/>
			<span class="tern-sr-only" id="tern-chat-{uid}-hint">{tb('tern.ui.chat.hint')}</span>
			<button type="submit" class="send" aria-label={tb('tern.ui.chat.send')} disabled={disabled || !draft.trim()}>
				<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="currentColor"><path d="M2.2 2.3a.6.6 0 0 1 .66-.1l11 5.3a.6.6 0 0 1 0 1.08l-11 5.3a.6.6 0 0 1-.83-.71L3.4 8.6h5.1a.6.6 0 0 0 0-1.2H3.4L2.03 2.83a.6.6 0 0 1 .17-.53z" /></svg>
			</button>
		</form>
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
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		overflow: hidden;
	}
	.scroller {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		overscroll-behavior: contain;
		padding: 0.75rem;
	}
	.scroller:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.messages {
		display: flex;
		flex-direction: column;
		gap: 2px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.day {
		display: flex;
		justify-content: center;
		margin: 0.75rem 0 0.5rem;
	}
	.day:first-child {
		margin-top: 0;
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
		display: flex;
		align-items: flex-end;
		gap: 0.5rem;
		max-width: 85%;
	}
	.message.first {
		margin-top: 0.5rem;
	}
	.message.own {
		align-self: flex-end;
		flex-direction: row-reverse;
	}
	.avatar {
		flex: none;
		width: 1.75rem;
		margin-bottom: 1.25rem;
	}
	.message:not(.last) .avatar {
		margin-bottom: 0;
	}
	.stack {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 2px;
		min-width: 0;
	}
	.own .stack {
		align-items: flex-end;
	}
	.author {
		padding: 0 0.75rem;
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--tern-muted);
	}
	.bubble {
		position: relative;
		padding: 0.4375rem 0.75rem;
		font-size: 0.875rem;
		line-height: 1.4;
		overflow-wrap: anywhere;
		color: var(--tern-fg);
		background: var(--tern-surface-2);
		border-radius: 1rem;
	}
	.message:not(.first):not(.own) .bubble {
		border-top-left-radius: 0.375rem;
	}
	.message:not(.last):not(.own) .bubble {
		border-bottom-left-radius: 0.375rem;
	}
	.own .bubble {
		color: var(--tern-accent-fg);
		background: var(--tern-accent);
	}
	.own:not(.first) .bubble {
		border-top-right-radius: 0.375rem;
	}
	.own:not(.last) .bubble {
		border-bottom-right-radius: 0.375rem;
	}
	.text {
		white-space: pre-wrap;
	}
	.bubble.failed {
		opacity: 0.6;
	}
	.meta {
		padding: 0 0.5rem;
		font-size: 0.6875rem;
		color: var(--tern-muted);
	}
	.error {
		color: var(--tern-danger);
	}
	.jump {
		position: absolute;
		left: 50%;
		bottom: 4.25rem;
		translate: -50% 0;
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
		box-shadow: var(--tern-shadow-lg);
		cursor: pointer;
	}
	.jump:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.typing {
		margin: 0;
		padding: 0 1rem 0.25rem;
		font-size: 0.75rem;
		color: var(--tern-muted);
	}
	.composer {
		display: flex;
		align-items: flex-end;
		gap: 0.5rem;
		padding: 0.625rem;
		border-top: 1px solid var(--tern-border);
	}
	.composer :global(.tern-chat-input) {
		flex: 1;
		min-height: 2.25rem;
		max-height: 8rem;
		resize: none;
		field-sizing: content;
		border-radius: 1.125rem;
		padding: 0.4375rem 0.875rem;
	}
	.send {
		flex: none;
		display: grid;
		place-items: center;
		width: 2.25rem;
		height: 2.25rem;
		padding: 0;
		color: var(--tern-accent-fg);
		background: var(--tern-accent);
		border: 0;
		border-radius: 50%;
		cursor: pointer;
	}
	.send:hover:not(:disabled) {
		background: var(--tern-accent-hover);
	}
	.send:disabled {
		opacity: 0.45;
		cursor: not-allowed;
	}
	.send:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
</style>
