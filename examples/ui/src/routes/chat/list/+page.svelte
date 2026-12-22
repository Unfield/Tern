<script lang="ts">
	import { page } from '@ternkit/tern';
	import { Avatar, ContextMenu, SwipeRow } from '@ternkit/tern/ui';

	// A chat app's list of chats: in the app, the search field, the
	// account's picture and the compose button are in the navigation bar,
	// with a small title (with ?large, a large one where it's the first
	// screen of its stack); in a browser they are the page's own header.
	const large = page.url.searchParams.has('large');
	let chats = $state([
		{ id: 1, name: 'Deploys', last: 'Rolled back 1.4.2, looking into it', time: '09:41', unread: 3 },
		{ id: 2, name: 'Grace Hopper', last: 'The compiler finally builds itself', time: '09:12', unread: 0 },
		{ id: 3, name: 'Design review', last: 'Moved the settings into groups', time: 'Yesterday', unread: 1 },
		{ id: 4, name: 'Alan Turing', last: 'Lunch on Thursday?', time: 'Yesterday', unread: 0 },
		{ id: 5, name: 'On call', last: 'Pager is quiet tonight', time: 'Monday', unread: 0 },
		{ id: 6, name: 'Katherine Johnson', last: 'Checked the numbers twice', time: 'Sunday', unread: 0 }
	]);
	let query = $state('');
	// What the last context menu item or swipe action did: a long press
	// on a row (a right click in a browser) opens the menu, a swipe shows
	// the actions, a tap opens the chat.
	let did = $state('');
	let searched = $state('');
	let field = $state<HTMLInputElement>();
	const shown = $derived(chats.filter((c) => !query.trim() || `${c.name} ${c.last}`.toLowerCase().includes(query.trim().toLowerCase())));
	// The search event: Return, or the field's clear button.
	$effect(() => {
		const f = field;
		if (!f) return;
		const onsearch = () => (searched = f.value);
		f.addEventListener('search', onsearch);
		return () => f.removeEventListener('search', onsearch);
	});
</script>

<svelte:head><title>Chats</title></svelte:head>

<div class="chats" data-native-navbar={large ? 'visible' : 'inline'}>
	<header>
		<div class="lead" data-native-bar="leading">
			<a href="/settings" aria-label="Ada Lovelace" data-native-avatar="AL"><Avatar name="Ada Lovelace" src="/avatar.png" size="2rem" /></a>
		</div>
		<h1>Chats</h1>
		<div data-native-bar>
			<a class="compose" href="/chat/room" aria-label="New chat" data-native-icon="square.and.pencil">
				<svg viewBox="0 0 16 16" width="18" height="18" aria-hidden="true"><path d="M11 2.5l2.5 2.5L7 11.5H4.5V9Z M3 14h10" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round" stroke-linecap="round" /></svg>
			</a>
		</div>
	</header>
	<input class="search" type="search" bind:this={field} bind:value={query} placeholder="Search" aria-label="Search chats" data-native-search />
	{#if did}<p class="status" role="status">{did}</p>{/if}
	{#if searched}<p class="status" role="status">Searched for “{searched}”</p>{/if}
	<ul class="list" aria-label="Chats">
		{#each shown as c (c.id)}
			<li>
				<SwipeRow
					label={c.name}
					menu={false}
					leading={[{ label: 'Pin', tone: 'accent', icon: 'pin', onselect: () => (did = `Pinned ${c.name}`) }]}
					trailing={[
						{ label: 'Delete', tone: 'danger', icon: 'trash', onselect: () => ((chats = chats.filter((x) => x.id !== c.id)), (did = `Deleted ${c.name}`)) },
						{ label: 'Archive', icon: 'archivebox', onselect: () => (did = `Archived ${c.name}`) }
					]}
				>
					<ContextMenu
						label="{c.name} actions"
						items={[
							{ label: 'Pin', onselect: () => (did = `Pinned ${c.name}`) },
							{ label: 'Mark as read', disabled: !c.unread, onselect: () => (did = `Marked ${c.name} as read`) },
							{ label: 'Delete', danger: true, onselect: () => ((chats = chats.filter((x) => x.id !== c.id)), (did = `Deleted ${c.name}`)) }
						]}
					>
						<a href={c.id === 5 ? '/chat/info' : c.id % 2 ? '/chat/room' : '/chat/room?flow'}>
							<Avatar name={c.name} size="2.75rem" />
							<span class="text">
								<span class="top"><strong>{c.name}</strong><time>{c.time}</time></span>
								<span class="last">{c.last}</span>
							</span>
							{#if c.unread}<span class="unread" aria-label="{c.unread} unread">{c.unread}</span>{/if}
						</a>
					</ContextMenu>
				</SwipeRow>
			</li>
		{/each}
	</ul>
	{#if shown.length === 0}<p class="status">No chats match “{query}”</p>{/if}
</div>

<style>
	.chats {
		max-width: 40rem;
		margin: 0 auto;
	}
	header {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		margin-bottom: 0.75rem;
	}
	h1 {
		flex: 1;
		margin: 0;
		font-size: 1.5rem;
	}
	.lead a {
		display: flex;
		border-radius: 50%;
	}
	.compose {
		display: grid;
		place-items: center;
		width: 2.25rem;
		height: 2.25rem;
		border-radius: 50%;
		color: var(--tern-accent);
		background: var(--tern-accent-soft);
	}
	/* In the app the navigation bar has all of it. */
	@media (display-mode: native) {
		header {
			display: none;
		}
	}
	.search {
		box-sizing: border-box;
		width: 100%;
		padding: 0.55rem 0.85rem;
		border: 0;
		border-radius: 10px;
		background: var(--tern-surface-2);
		color: var(--tern-fg);
		font: inherit;
	}
	.status {
		margin: 0.75rem 0 0;
		color: var(--tern-muted);
	}
	.list {
		margin: 0.5rem 0 0;
		padding: 0;
		list-style: none;
	}
	.list a {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding: 0.6rem 0;
		color: var(--tern-fg);
		text-decoration: none;
	}
	.list li + li a {
		border-top: 1px solid var(--tern-border);
	}
	.text {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
	}
	.top {
		display: flex;
		gap: 0.5rem;
	}
	.top strong {
		flex: 1;
	}
	time,
	.last {
		color: var(--tern-muted);
		font-size: 0.875rem;
	}
	.last {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.unread {
		display: grid;
		place-items: center;
		min-width: 1.4rem;
		height: 1.4rem;
		padding: 0 0.35rem;
		box-sizing: border-box;
		border-radius: 999px;
		background: var(--tern-accent);
		color: var(--tern-accent-fg);
		font-size: 0.75rem;
		font-weight: 650;
	}
</style>
