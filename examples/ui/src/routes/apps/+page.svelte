<script lang="ts">
	import {
		Button,
		ChatThread,
		Kanban,
		NotificationInbox,
		PullToRefresh,
		SwipeRow,
		toast,
		type ChatMessage,
		type InboxNotification,
		type KanbanColumn
	} from '@ternkit/tern/ui';

	// Kanban
	let columns = $state<KanbanColumn[]>([
		{
			id: 'backlog',
			title: 'Backlog',
			cards: [
				{ id: 'k1', title: 'Rate limit the login endpoint', description: 'kit.RateLimit on /login' },
				{ id: 'k2', title: 'Dark mode for the status page' },
				{ id: 'k3', title: 'Export invoices as PDF', description: 'pdf package, A4' }
			]
		},
		{
			id: 'doing',
			title: 'In progress',
			limit: 2,
			cards: [
				{ id: 'k4', title: 'Passkeys on Android', description: 'Credential Manager' },
				{ id: 'k5', title: 'Search the audit log' }
			]
		},
		{ id: 'review', title: 'Review', cards: [{ id: 'k6', title: 'Pull to refresh in the gallery' }] },
		{ id: 'done', title: 'Done', cards: [] }
	]);
	let lastMove = $state('none yet');

	// Chat: the other side answers after a moment. In an app, new messages
	// come from socket() or stream() and are pushed onto the list.
	const me = { id: 'me', name: 'You' };
	const ada = { id: 'ada', name: 'Ada Lovelace' };
	const grace = { id: 'grace', name: 'Grace Hopper' };
	const ago = (min: number) => Date.now() - min * 60_000;
	let messages = $state<ChatMessage[]>([
		{ id: 1, author: ada, text: 'Is the deploy for the status page still on for tomorrow?', at: ago(26 * 60) },
		{ id: 2, author: me, text: 'Yes, after the release freeze ends.', at: ago(26 * 60 - 3) },
		{ id: 3, author: grace, text: 'Morning! The canary looks healthy.', at: ago(52) },
		{ id: 4, author: grace, text: 'p99 is down to 41 ms after the cache change.', at: ago(51) },
		{ id: 5, author: ada, text: 'Nice. Ship it?', at: ago(12) },
		{ id: 6, author: me, text: 'Shipping now 🚀', at: ago(10) },
		{ id: 7, author: me, text: 'I’ll keep an eye on the error rate.', at: ago(9) }
	]);
	let typing = $state('');
	let next = 100;
	const replies = ['Sounds good.', 'On it.', 'Can you share the trace?', 'Thanks!', 'Let’s talk about it at standup.'];
	function send(text: string) {
		const id = next++;
		messages.push({ id, author: me, text, at: Date.now(), status: 'sending' });
		setTimeout(() => {
			const m = messages.find((x) => x.id === id);
			if (m) m.status = 'sent';
			typing = 'Ada is typing…';
		}, 400);
		setTimeout(() => {
			typing = '';
			messages.push({ id: next++, author: ada, text: replies[id % replies.length]!, at: Date.now() });
		}, 1800);
	}

	// Notifications
	let notifications = $state<InboxNotification[]>([
		{ id: 'n1', title: 'Deploy succeeded', body: 'status-page is live in fra and hel.', at: ago(4), tone: 'success' },
		{ id: 'n2', title: 'Ada mentioned you', body: '“Can you look at the flaky test?”', at: ago(40), tone: 'accent' },
		{ id: 'n3', title: 'Usage at 82%', body: 'Bandwidth for this month.', at: ago(26 * 60), tone: 'warning', read: true },
		{ id: 'n4', title: 'Certificate renewed', body: 'tern.example, valid for 90 days.', at: ago(3 * 24 * 60), read: true },
		{ id: 'n5', title: 'Build failed', body: 'main · go vet found 2 problems.', at: ago(3 * 24 * 60 + 30), tone: 'danger', read: true }
	]);
	let added = 0;
	function notify() {
		added++;
		notifications.unshift({ id: `new${added}`, title: `New comment ${added}`, body: 'Grace replied in #deploys.', at: Date.now(), tone: 'accent' });
	}

	// A mailbox: swipe a row, or use its menu; pull the list to refresh it.
	type Mail = { id: number; from: string; subject: string; unread: boolean };
	let mails = $state<Mail[]>([
		{ id: 1, from: 'Stripe', subject: 'Your invoice for December', unread: true },
		{ id: 2, from: 'Grace Hopper', subject: 'Re: cache change', unread: true },
		{ id: 3, from: 'GitHub', subject: '[tern] CI passed on main', unread: false },
		{ id: 4, from: 'Ada Lovelace', subject: 'Notes from the design review', unread: false },
		{ id: 5, from: 'Hetzner', subject: 'Scheduled maintenance in fsn1', unread: false },
		{ id: 6, from: 'Linus', subject: 'Release notes for v2', unread: false },
		{ id: 7, from: 'Margaret Hamilton', subject: 'Retro on Friday', unread: false },
		{ id: 8, from: 'npm', subject: 'Security advisory for a dependency', unread: false }
	]);
	let mailId = 10;
	let refreshed = $state(0);
	async function refresh() {
		await new Promise((r) => setTimeout(r, 1200));
		mails.unshift({ id: mailId++, from: 'Tern', subject: `Weekly report ${++refreshed}`, unread: true });
	}
	function archive(m: Mail) {
		mails.splice(mails.indexOf(m), 1);
		toast(`Archived “${m.subject}”`);
	}
	function remove(m: Mail) {
		mails.splice(mails.indexOf(m), 1);
		toast.error(`Deleted “${m.subject}”`);
	}
</script>

<svelte:head><title>Apps · Tern UI</title></svelte:head>

<h1>Apps</h1>
<p class="lead">Boards, chat, notifications, an event calendar (on <a href="/time">Time</a>), swipe rows and pull to refresh. Reorderable lists are on <a href="/sortable">Sortable list</a>.</p>

<section aria-labelledby="board">
	<h2 id="board">Kanban</h2>
	<p class="muted">Drag a card by its handle, or focus the handle and press Space, the arrow keys and Space again. Each card's menu moves it too.</p>
	<Kanban
		bind:columns
		label="Sprint 42"
		onmove={(m) => {
			lastMove = `${m.id} from ${m.from} to ${m.to} at ${m.index}`;
			toast(`Moved to ${columns.find((c) => c.id === m.to)?.title}`);
		}}
	/>
	<p class="muted" data-testid="moves">Last move: {lastMove}</p>
</section>

<section aria-labelledby="chat">
	<h2 id="chat">Chat</h2>
	<ChatThread {messages} me="me" label="Deploys" onsend={send} {typing} class="chat" />
</section>

<section aria-labelledby="inbox">
	<h2 id="inbox">Notifications</h2>
	<div class="toolbar tern-size-sm">
		<NotificationInbox bind:notifications />
		<Button variant="secondary" onclick={notify}>Simulate a notification</Button>
		<span class="muted" data-testid="unread">{notifications.filter((n) => !n.read).length} unread</span>
	</div>
	<div class="inline">
		<NotificationInbox bind:notifications variant="inline" level={3} title="Inbox" />
	</div>
</section>

<section aria-labelledby="mail">
	<h2 id="mail">Swipe rows and pull to refresh</h2>
	<p class="muted">Swipe a row left or right, or use its menu. Pull the list down to refresh it.</p>
	<PullToRefresh onrefresh={refresh} label="Mailbox" class="mailbox">
		<ul class="mails">
			{#each mails as m (m.id)}
				<li>
					<SwipeRow
						label={m.subject}
						leading={[{ label: m.unread ? 'Read' : 'Unread', tone: 'accent', icon: m.unread ? 'envelope.open' : 'envelope.badge', onselect: () => (m.unread = !m.unread) }]}
						trailing={[
							{ label: 'Archive', icon: 'archivebox', onselect: () => archive(m) },
							{ label: 'Delete', tone: 'danger', icon: 'trash', onselect: () => remove(m) }
						]}
					>
						<div class={['mail', { unread: m.unread }]}>
							<span class="dot" aria-hidden="true"></span>
							<span class="from">{m.from}{#if m.unread}<span class="tern-sr-only">, unread</span>{/if}</span>
							<span class="subject">{m.subject}</span>
						</div>
					</SwipeRow>
				</li>
			{:else}
				<li class="none">Nothing left. Pull down for more.</li>
			{/each}
		</ul>
	</PullToRefresh>
	<p class="muted" data-testid="mails">{mails.length} messages · refreshed {refreshed} times</p>
</section>

<style>
	.lead,
	.muted {
		color: var(--tern-muted);
	}
	section {
		margin-top: 2.5rem;
	}
	section :global(.chat) {
		max-width: 36rem;
	}
	.toolbar {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}
	.inline {
		max-width: 28rem;
		margin-top: 1rem;
	}
	section :global(.mailbox) {
		max-width: 36rem;
		height: 22rem;
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		overflow: hidden;
	}
	.mails {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.mails li + li {
		border-top: 1px solid var(--tern-border);
	}
	.mail {
		display: grid;
		grid-template-columns: 0.5rem minmax(0, 1fr);
		column-gap: 0.625rem;
		padding: 0.625rem 0 0.625rem 0.875rem;
	}
	.dot {
		grid-row: 1;
		align-self: center;
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
	}
	.unread .dot {
		background: var(--tern-accent);
	}
	.from {
		font-size: 0.875rem;
		font-weight: 500;
	}
	.unread .from {
		font-weight: 650;
	}
	.subject {
		grid-column: 2;
		font-size: 0.8125rem;
		color: var(--tern-muted);
	}
	.none {
		padding: 2rem 1rem;
		text-align: center;
		color: var(--tern-muted);
	}
</style>
