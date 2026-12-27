<script lang="ts">
	import { tb } from '../runtime/i18n.svelte.js';
	import Empty from './Empty.svelte';
	import Popover from './Popover.svelte';
	import RelativeTime from './RelativeTime.svelte';
	import { byDay, relativeDay } from './chat.js';
	import { format } from './dates.js';
	import { sizeClass, type ControlSize } from './size.js';

	export type InboxNotification = {
		id: string | number;
		title: string;
		body?: string;
		/** When it happened: a Date, a timestamp in milliseconds or an ISO string. */
		at: Date | number | string;
		read?: boolean;
		/** Where it leads; selecting it marks it read. */
		href?: string;
		/** The color of its icon, for what kind of thing it is. */
		tone?: 'neutral' | 'accent' | 'success' | 'warning' | 'danger';
	};

	type Props = {
		/** The notifications, newest first; bind it, and read flags change as they are read. */
		notifications: InboxNotification[];
		/** popover: a bell button with the unread count that opens the list. inline: the list itself. */
		variant?: 'popover' | 'inline';
		/** Headings for Today, Yesterday and older days. */
		groupByDay?: boolean;
		/** The list's heading, and the bell's name. */
		title?: string;
		/** The heading level, to fit the page's outline (inline). */
		level?: 2 | 3 | 4;
		/** The bell's size (popover). */
		size?: ControlSize;
		/** What the empty list says. */
		emptyTitle?: string;
		emptyDescription?: string;
		locale?: string;
		/** Runs when one is marked read, by its button or by selecting it. */
		onread?: (id: InboxNotification['id']) => void;
		/** Runs for Mark all as read. */
		onreadall?: () => void;
		/** Runs when one is selected. */
		onselect?: (notification: InboxNotification) => void;
		class?: string;
	};
	let {
		notifications = $bindable(),
		variant = 'popover',
		groupByDay = true,
		title,
		level = 2,
		size,
		emptyTitle,
		emptyDescription,
		locale,
		onread,
		onreadall,
		onselect,
		class: klass = ''
	}: Props = $props();

	const uid = $props.id();
	let open = $state(false);
	const heading = $derived(title ?? tb('tern.ui.inbox.title'));
	const unread = $derived(notifications.filter((n) => !n.read).length);
	const groups = $derived(groupByDay ? byDay(notifications, (n) => n.at) : [{ day: '', items: notifications }]);
	const dayText = (day: string) => {
		const r = relativeDay(day, Date.now());
		return r ? tb(`tern.ui.chat.${r}`) : format(day, locale, { weekday: 'long', month: 'long', day: 'numeric' });
	};

	function markRead(n: InboxNotification) {
		if (n.read) return;
		notifications = notifications.map((x) => (x.id === n.id ? { ...x, read: true } : x));
		onread?.(n.id);
	}
	function markAll() {
		if (!unread) return;
		notifications = notifications.map((x) => (x.read ? x : { ...x, read: true }));
		onreadall?.();
	}
	function select(n: InboxNotification) {
		markRead(n);
		onselect?.(n);
		if (n.href) open = false;
	}
</script>

{#snippet bellIcon(w: number)}
	<svg aria-hidden="true" viewBox="0 0 16 16" width={w} height={w} fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6.5a4 4 0 0 1 8 0c0 3.5 1.5 4.5 1.5 4.5h-11S4 10 4 6.5zM6.75 13.5a1.4 1.4 0 0 0 2.5 0" /></svg>
{/snippet}

{#snippet list(hlevel: number)}
	<div class={['tern-inbox', variant === 'inline' ? klass : '', { inline: variant === 'inline' }]}>
		<div class="head">
			<svelte:element this={`h${hlevel}`} class="title" id="tern-inbox-{uid}-title">{heading}</svelte:element>
			{#if unread}<span class="unread-count">{tb('tern.ui.inbox.unread', { n: unread })}</span>{/if}
			<button type="button" class="all" disabled={!unread} onclick={markAll}>{tb('tern.ui.inbox.markAll')}</button>
		</div>
		{#if notifications.length === 0}
			<Empty title={emptyTitle ?? tb('tern.ui.inbox.emptyTitle')} description={emptyDescription ?? tb('tern.ui.inbox.emptyDescription')} level={hlevel === 4 ? 4 : ((hlevel + 1) as 3 | 4)} class="empty">
				{#snippet icon()}{@render bellIcon(20)}{/snippet}
			</Empty>
		{:else}
			<div class="scroll">
				{#each groups as g (g.day)}
					<section aria-labelledby={g.day ? `tern-inbox-${uid}-${g.day}` : undefined} aria-label={g.day ? undefined : heading}>
						{#if g.day}<svelte:element this={`h${Math.min(6, hlevel + 1)}`} class="day" id="tern-inbox-{uid}-{g.day}">{dayText(g.day)}</svelte:element>{/if}
						<ul>
							{#each g.items as n (n.id)}
								<li class={['item', { unread: !n.read }]}>
									<span class="icon {n.tone ?? 'neutral'}" aria-hidden="true">{@render bellIcon(14)}</span>
									{#snippet content()}
										{#if !n.read}<span class="tern-sr-only">{tb('tern.ui.inbox.unreadItem')}:</span>{/if}
										<span class="text">{n.title}</span>
										{#if n.body}<span class="body">{n.body}</span>{/if}
									{/snippet}
									<div class="main">
										{#if n.href}
											<a href={n.href} class="target" onclick={() => select(n)}>{@render content()}</a>
										{:else if onselect}
											<button type="button" class="target" onclick={() => select(n)}>{@render content()}</button>
										{:else}
											<span class="target">{@render content()}</span>
										{/if}
										<span class="when"><RelativeTime date={n.at} {locale} /></span>
									</div>
									{#if !n.read}
										<button type="button" class="mark" aria-label={tb('tern.ui.inbox.markRead', { title: n.title })} onclick={() => markRead(n)}>
											<span class="dot" aria-hidden="true"></span>
										</button>
									{/if}
								</li>
							{/each}
						</ul>
					</section>
				{/each}
			</div>
		{/if}
	</div>
{/snippet}

{#if variant === 'inline'}
	{@render list(level)}
{:else}
	<Popover bind:open label={heading} align="end" class="tern-inbox-popover">
		{#snippet trigger(props)}
			<button type="button" class="bell {sizeClass(size)} {klass}" {...props} aria-label={unread ? tb('tern.ui.inbox.triggerUnread', { title: heading, n: unread }) : heading}>
				{@render bellIcon(18)}
				{#if unread}<span class="badge" aria-hidden="true">{unread > 99 ? '99+' : unread}</span>{/if}
			</button>
		{/snippet}
		{@render list(2)}
	</Popover>
{/if}

<style>
	.bell {
		position: relative;
		display: inline-grid;
		place-items: center;
		width: var(--tern-control-height);
		height: var(--tern-control-height);
		padding: 0;
		color: var(--tern-fg);
		background: transparent;
		border: 1px solid transparent;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.bell:hover {
		background: var(--tern-surface-2);
	}
	.bell:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 1px;
	}
	.badge {
		position: absolute;
		top: 1px;
		right: 0;
		min-width: 1rem;
		height: 1rem;
		padding: 0 0.25rem;
		box-sizing: border-box;
		font-size: 0.625rem;
		font-weight: 700;
		line-height: 1rem;
		text-align: center;
		color: var(--tern-danger-fg);
		background: var(--tern-danger);
		border-radius: 999px;
	}
	.tern-inbox {
		display: flex;
		flex-direction: column;
		/* The popover's widest, less its 1px borders: the list runs out over
		   its padding (the margins) and would overflow it by 2px. */
		width: min(calc(22rem - 2px), calc(100vw - 3rem));
		margin: -1rem;
		color: var(--tern-fg);
	}
	.tern-inbox.inline {
		width: auto;
		margin: 0;
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
	}
	.head {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0.75rem 1rem;
		border-bottom: 1px solid var(--tern-border);
	}
	.title {
		margin: 0;
		font-size: 0.9375rem;
		font-weight: 600;
	}
	.unread-count {
		font-size: 0.75rem;
		color: var(--tern-muted);
	}
	.all {
		margin-left: auto;
		padding: 0.25rem 0.5rem;
		font: inherit;
		font-size: 0.8125rem;
		font-weight: 550;
		color: var(--tern-accent);
		background: transparent;
		border: 0;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.all:hover:not(:disabled) {
		background: var(--tern-accent-soft);
	}
	.all:disabled {
		color: var(--tern-muted);
		cursor: default;
	}
	.all:focus-visible {
		outline: 2px solid var(--tern-ring);
	}
	.scroll {
		max-height: 26rem;
		overflow-y: auto;
	}
	.inline .scroll {
		max-height: none;
	}
	.tern-inbox :global(.empty) {
		margin: 1rem;
	}
	.day {
		margin: 0;
		padding: 0.625rem 1rem 0.25rem;
		font-size: 0.75rem;
		font-weight: 600;
		color: var(--tern-muted);
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.item {
		position: relative;
		display: flex;
		align-items: flex-start;
		gap: 0.75rem;
		padding: 0.625rem 1rem;
	}
	.item + .item {
		border-top: 1px solid var(--tern-border);
	}
	.item.unread {
		background: color-mix(in oklch, var(--tern-accent-soft) 45%, transparent);
	}
	.icon {
		flex: none;
		display: grid;
		place-items: center;
		width: 1.75rem;
		height: 1.75rem;
		border-radius: 50%;
		color: var(--tern-muted);
		background: var(--tern-surface-2);
	}
	.icon.accent {
		color: var(--tern-accent);
		background: var(--tern-accent-soft);
	}
	.icon.success {
		color: var(--tern-success);
		background: var(--tern-success-soft);
	}
	.icon.warning {
		color: var(--tern-warning);
		background: var(--tern-warning-soft);
	}
	.icon.danger {
		color: var(--tern-danger);
		background: var(--tern-danger-soft);
	}
	.main {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 0.125rem;
	}
	.target {
		display: flex;
		flex-direction: column;
		gap: 0.125rem;
		padding: 0;
		font: inherit;
		font-size: 0.875rem;
		text-align: start;
		color: inherit;
		text-decoration: none;
		background: none;
		border: 0;
	}
	a.target,
	button.target {
		cursor: pointer;
	}
	a.target::after,
	button.target::after {
		content: '';
		position: absolute;
		inset: 0;
	}
	a.target:focus-visible,
	button.target:focus-visible {
		outline: none;
	}
	.item:has(.target:focus-visible) {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.text {
		font-weight: 500;
	}
	.unread .text {
		font-weight: 650;
	}
	.body {
		font-size: 0.8125rem;
		color: var(--tern-muted);
		overflow-wrap: anywhere;
	}
	.when {
		font-size: 0.75rem;
		color: var(--tern-muted);
	}
	.when :global(*) {
		position: relative;
		z-index: 1;
	}
	.mark {
		position: relative;
		z-index: 1;
		flex: none;
		display: grid;
		place-items: center;
		width: 1.5rem;
		height: 1.5rem;
		margin-top: 0.125rem;
		padding: 0;
		background: transparent;
		border: 0;
		border-radius: 50%;
		cursor: pointer;
	}
	.mark:hover {
		background: var(--tern-surface-2);
	}
	.mark:focus-visible {
		outline: 2px solid var(--tern-ring);
	}
	.dot {
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
		background: var(--tern-accent);
	}
</style>
