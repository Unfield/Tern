<script lang="ts">
	import { Avatar, Badge, ContextMenu, SortableList, evenOrders, moveOrder, reorder, toast, type MenuItem, type SortableMove } from '@ternkit/tern/ui';

	// Favourites, ordered the way Matrix keeps them: each room's m.tag
	// order is a number from 0 to 1, and a move writes one room's order.
	type Room = { id: string; name: string; topic: string; order: number };
	const names = [
		['design', 'Design', 'Reviews and the design system'],
		['releases', 'Releases', 'What ships on Thursday'],
		['support', 'Support', 'Customers who need a hand'],
		['random', 'Random', 'Everything else'],
		['ops', 'Ops', 'Pages, incidents and on-call']
	];
	let favourites = $state<Room[]>(names.map(([id, name, topic], i) => ({ id: id!, name: name!, topic: topic!, order: evenOrders(names.length)[i]! })));
	let lastMove = $state('none yet');

	function moveFavourite({ key, from, to }: SortableMove) {
		let rooms = reorder(favourites, from, to);
		try {
			rooms[to] = { ...rooms[to]!, order: moveOrder(favourites.map((r) => r.order), from, to) };
		} catch {
			// No number left between the neighbours: renumber the whole list.
			const fresh = evenOrders(rooms.length);
			rooms = rooms.map((r, i) => ({ ...r, order: fresh[i]! }));
		}
		favourites = rooms;
		lastMove = `${key} from ${from + 1} to ${to + 1}`;
	}

	// Rooms with a menu each: a long press opens it on a phone, and holding
	// then moving drags the row instead.
	type Chat = { id: number; name: string; unread: number; muted: boolean; starred: boolean; pinned: boolean };
	let rooms = $state<Chat[]>(
		['Ada Lovelace', 'Grace Hopper', 'Platform team', 'Alan Turing', 'Book club', 'Katherine Johnson', 'Hiking', 'Edsger Dijkstra', 'Frontend guild', 'Barbara Liskov', 'Margaret Hamilton', 'Infra alerts'].map((name, i) => ({
			id: i + 1,
			name,
			unread: [3, 0, 12, 0, 1, 0, 0, 5, 0, 0, 2, 40][i]!,
			muted: false,
			starred: false,
			pinned: false
		}))
	);
	let lastChatMove = $state('none yet');

	// Edit mode, as in a chat app's list: "Reorder" in the bar's menu turns
	// it on and Done off. On a phone it is the platform's reorder mode: a
	// grip on each row, and no taps or menus on the rows meanwhile.
	let editing = $state(false);

	function sortRooms() {
		rooms = [...rooms].sort((a, b) => a.name.localeCompare(b.name));
		lastChatMove = 'sorted by name';
	}

	// Without handles: the whole row drags; the keyboard still has a handle.
	let spaces = $state(['Home', 'Work', 'Family', 'Projects', 'Archive'].map((name) => ({ id: name.toLowerCase(), name })));
	let lastSpaceMove = $state('none yet');

	// moveRoom moves a room from the menu's Move submenu, as a drag does.
	function moveRoom(room: Chat, to: number) {
		const from = rooms.indexOf(room);
		to = Math.max(0, Math.min(rooms.length - 1, to));
		if (from < 0 || from === to) return;
		rooms = reorder(rooms, from, to);
		lastChatMove = `${room.name} (${room.id}) from ${from + 1} to ${to + 1}`;
	}

	function menu(room: Chat): MenuItem[] {
		const at = rooms.indexOf(room);
		const last = rooms.length - 1;
		return [
			// Quick actions side by side: a palette on a phone, the submenu
			// beside it.
			{
				label: 'Quick actions',
				row: [
					{ label: room.starred ? 'Unstar' : 'Star', nativeIcon: 'star', type: 'checkbox', checked: room.starred, onselect: () => (room.starred = !room.starred) },
					{ label: room.pinned ? 'Unpin' : 'Pin', nativeIcon: 'pin', type: 'checkbox', checked: room.pinned, onselect: () => (room.pinned = !room.pinned) }
				]
			},
			{ label: 'Mark as read', disabled: room.unread === 0, onselect: () => (room.unread = 0) },
			{ label: room.muted ? 'Unmute' : 'Mute', onselect: () => (room.muted = !room.muted) },
			// A submenu: on a phone the platform's own (a child UIMenu on
			// iOS, a submenu on Android).
			{
				label: 'Move',
				nativeIcon: 'arrow.up.arrow.down',
				items: [
					{ label: 'To top', nativeIcon: 'arrow.up.to.line', disabled: at === 0, onselect: () => moveRoom(room, 0) },
					{ label: 'Up', nativeIcon: 'arrow.up', disabled: at === 0, onselect: () => moveRoom(room, at - 1) },
					{ label: 'Down', nativeIcon: 'arrow.down', disabled: at === last, onselect: () => moveRoom(room, at + 1) },
					{ label: 'To bottom', nativeIcon: 'arrow.down.to.line', disabled: at === last, onselect: () => moveRoom(room, last) }
				]
			},
			{ separator: true },
			{ label: 'Leave room', danger: true, onselect: () => toast(`Left ${room.name}`) }
		];
	}
</script>

<svelte:head><title>Sortable list · Tern UI</title></svelte:head>

<h1>Sortable list</h1>
<p class="lead">Rows you reorder by dragging, with the keyboard, or on a phone by holding a row and then moving it.</p>

<section aria-labelledby="favourites">
	<h2 id="favourites">Favourites</h2>
	<p class="muted">Drag a row with the mouse, or focus its handle and press Space, the arrow keys and Space again. The rooms are links. Each move gives the room a new Matrix order between its neighbours.</p>
	<div class="card">
		<SortableList items={favourites} key="id" label="Favourites" itemLabel={(r) => r.name} onreorder={moveFavourite} bind:editing>
			{#snippet row(room)}
				<a class="room" href="#{room.id}">
					<span class="name">{room.name}</span>
					<span class="topic">{room.topic}</span>
				</a>
				<code class="order" title="m.tag order">{room.order.toFixed(4)}</code>
			{/snippet}
		</SortableList>
	</div>
	<p class="muted" data-testid="favourite-moves">Last move: {lastMove}</p>
</section>

<section aria-labelledby="rooms">
	<h2 id="rooms">Rooms with a menu</h2>
	<p class="muted">Right-click a room, or on a phone hold it, for its menu, whose Move submenu moves it. Hold and then move to drag it. The list scrolls by itself when a row is dragged near its edge. In the app, Reorder in the bar's menu gives each row a grip that drags it, as a chat app's edit mode does, until Done.</p>
	<!-- In the app these are the navigation bar's: a menu with Reorder, and Done while editing. -->
	<div class="toolbar">
		{#if editing}
			<button type="button" data-native-bar onclick={() => (editing = false)}>Done</button>
		{:else}
			<div class="toolbar" data-native-bar="menu" data-native-icon="ellipsis.circle">
				<button type="button" data-native-icon="arrow.up.arrow.down" onclick={() => (editing = true)}>Reorder</button>
				<button type="button" data-native-icon="textformat.abc" onclick={sortRooms}>Sort rooms by name</button>
			</div>
		{/if}
	</div>
	<div class="card scroll" data-testid="rooms-scroll">
		<SortableList
			items={rooms}
			key={(r) => r.id}
			label="Rooms"
			itemLabel={(r) => r.name}
			bind:editing
			onreorder={({ key, from, to }) => {
				rooms = reorder(rooms, from, to);
				lastChatMove = `${rooms[to]?.name} (${key}) from ${from + 1} to ${to + 1}`;
			}}
		>
			{#snippet row(room)}
				<ContextMenu items={menu(room)} label="Actions for {room.name}">
					<div class="chat" data-testid="chat-{room.id}">
						<Avatar name={room.name} size="2rem" />
						<span class="name">{room.name}</span>
						{#if room.muted}<Badge tone="neutral">Muted</Badge>{/if}
						{#if room.starred}<Badge tone="neutral">Starred</Badge>{/if}
						{#if room.pinned}<Badge tone="neutral">Pinned</Badge>{/if}
						{#if room.unread}<Badge tone="accent">{room.unread}<span class="tern-sr-only">{' unread'}</span></Badge>{/if}
					</div>
				</ContextMenu>
			{/snippet}
		</SortableList>
	</div>
	<p class="muted" data-testid="room-moves">Last move: {lastChatMove}</p>
</section>

<section aria-labelledby="spaces">
	<h2 id="spaces">Without handles</h2>
	<p class="muted">The whole row drags, with a wider gap between rows. Tab to a row to move it with the keyboard.</p>
	<div class="card">
		<SortableList
			items={spaces}
			key="id"
			label="Spaces"
			itemLabel={(s) => s.name}
			handle={false}
			gap="0.5rem"
			bind:editing
			onreorder={({ key, from, to }) => {
				spaces = reorder(spaces, from, to);
				lastSpaceMove = `${key} from ${from + 1} to ${to + 1}`;
			}}
		>
			{#snippet row(space)}<span class="name space">{space.name}</span>{/snippet}
		</SortableList>
	</div>
	<p class="muted" data-testid="space-moves">Last move: {lastSpaceMove}</p>
</section>

<style>
	.toolbar {
		display: flex;
		gap: 0.5rem;
		margin-bottom: 0.75rem;
	}
	.toolbar .toolbar {
		margin-bottom: 0;
	}
	.space {
		display: block;
		box-sizing: border-box;
		width: 100%;
		padding: 0.5rem 0.75rem;
		background: var(--tern-surface-2);
		border-radius: var(--tern-radius-sm);
	}
	.lead,
	.muted {
		color: var(--tern-muted);
	}
	section {
		margin-top: 2.5rem;
		max-width: 36rem;
	}
	.card {
		background: var(--tern-surface);
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		padding: 0.25rem;
	}
	.scroll {
		max-height: 18rem;
		overflow-y: auto;
	}
	.room {
		display: flex;
		flex-direction: column;
		min-width: 0;
		padding: 0.5rem 0.25rem;
		color: inherit;
		text-decoration: none;
		border-radius: var(--tern-radius-sm);
	}
	.room:hover .name {
		text-decoration: underline;
	}
	.room:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.name {
		font-weight: 550;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.topic {
		font-size: 0.8125rem;
		color: var(--tern-muted);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.order {
		flex: none;
		margin-inline-start: auto;
		padding-inline-end: 0.5rem;
		font-size: 0.75rem;
		color: var(--tern-muted);
	}
	/* The link takes the row's width, the order sits at the end. */
	.card :global(.tern-sortable .body) {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}
	.room {
		flex: 1;
	}
	.chat {
		display: flex;
		align-items: center;
		gap: 0.625rem;
		padding: 0.5rem 0.5rem 0.5rem 0.25rem;
	}
	.chat .name {
		flex: 1;
	}
</style>
