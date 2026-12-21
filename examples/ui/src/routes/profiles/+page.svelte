<script lang="ts">
	import { AvatarGroup, Button, ChatThread, HoverCard, PersonCard, presences, type ChatMessage, type PersonCardData } from '@ternkit/tern/ui';

	// A small company: who reports to whom, and how to reach them.
	const grace: PersonCardData = {
		id: 'grace',
		name: 'Grace Hopper',
		presence: 'available',
		title: 'Engineering Manager',
		department: 'Platform',
		company: 'Analytical Engines',
		email: 'grace@example.com',
		phone: '+49 30 1234-200',
		office: 'Berlin, 4th floor'
	};
	const ada: PersonCardData = {
		id: 'ada',
		name: 'Ada Lovelace',
		presence: 'busy',
		title: 'Staff Engineer',
		department: 'Platform',
		company: 'Analytical Engines',
		status: 'In a meeting until 14:00',
		email: 'ada@example.com',
		phone: '+49 30 1234-567',
		mobile: '+49 170 555 0101',
		office: 'Berlin, 3rd floor',
		manager: grace
	};
	const linus: PersonCardData = {
		id: 'linus',
		name: 'Linus Torvalds',
		presence: 'do-not-disturb',
		title: 'Kernel Engineer',
		status: 'Focusing until 16:00',
		email: 'linus@example.com',
		manager: grace
	};
	const people: Record<string, PersonCardData> = { ada, grace, linus };

	// The first card follows the manager row: a click shows the manager.
	let shown = $state<PersonCardData>(ada);
	let opened = $state('nobody yet');
	const open = (p: PersonCardData) => {
		shown = people[String(p.id)] ?? p;
		opened = p.name;
	};

	let loading = $state(true);
	let said = $state('');

	// A short chat whose authors have cards.
	const at = (h: number, m: number) => new Date(2026, 10, 10, h, m).getTime();
	const messages: ChatMessage[] = [
		{ id: 1, author: { id: 'ada', name: 'Ada Lovelace' }, text: 'The canary looks healthy.', at: at(9, 2) },
		{ id: 2, author: { id: 'ada', name: 'Ada Lovelace' }, text: 'p99 is down to 41 ms.', at: at(9, 3) },
		{ id: 3, author: { id: 'me', name: 'You' }, text: 'Nice. Ship it?', at: at(9, 5) },
		{ id: 4, author: { id: 'linus', name: 'Linus Torvalds' }, text: 'Not before the trace is in.', at: at(9, 7) },
		{ id: 5, author: { id: 'grace', name: 'Grace Hopper' }, text: 'Let’s talk about it at standup.', at: at(9, 9) }
	];

	// Group chats, each with its group picture.
	const face = (bg: string) => `data:image/svg+xml,${encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"><rect width="8" height="8" fill="${bg}"/><circle cx="4" cy="3" r="1.6" fill="#fff"/><path d="M1 8a3 3 0 0 1 6 0" fill="#fff"/></svg>`)}`;
	const groups = [
		{ name: 'Platform team', people: [{ name: 'Ada Lovelace', src: face('#0f766e') }, { name: 'Grace Hopper' }, { name: 'Linus Torvalds' }] },
		{ name: 'Release', people: [{ name: 'Grace Hopper' }, { name: 'Linus Torvalds', src: '/missing-face.png' }] },
		{ name: 'Everyone', people: ['Ada Lovelace', 'Grace Hopper', 'Linus Torvalds', 'Margaret Hamilton', 'Alan Turing', 'Barbara Liskov'].map((name) => ({ name })) }
	];
</script>

<svelte:head><title>People · Tern UI</title></svelte:head>

<h1>People</h1>
<p class="lead">Profile cards: a person's presence, role, contact rows and manager, on their own, in a hover card and on a chat's avatars and names.</p>

<section aria-labelledby="card">
	<h2 id="card">Profile card</h2>
	<p class="muted">The email, phone and mobile rows are links. The manager row opens the manager's card.</p>
	<PersonCard person={shown} onperson={open}>
		{#snippet actions(p)}
			<Button size="sm" onclick={() => (said = `Message to ${p.name}`)}>Send message</Button>
			<Button size="sm" variant="secondary" onclick={() => (said = `Calling ${p.name}`)}>Call</Button>
		{/snippet}
	</PersonCard>
	<p class="muted" data-testid="opened">Opened: {opened}</p>
	<p class="muted" role="status" data-testid="said">{said}</p>
	{#if shown.id !== ada.id}<Button size="sm" variant="ghost" onclick={() => (shown = ada)}>Back to Ada</Button>{/if}
</section>

<section aria-labelledby="missing">
	<h2 id="missing">Missing fields</h2>
	<p class="muted">A field a person doesn't have leaves its row out.</p>
	<div class="grid">
		<div data-testid="name-only"><PersonCard person={{ id: 'k', name: 'Katherine Johnson' }} /></div>
		<div data-testid="some"><PersonCard person={{ id: 'b', name: 'Barbara Liskov', presence: 'away', company: 'Abstraction Labs', email: 'barbara@example.com' }} /></div>
	</div>
</section>

<section aria-labelledby="presence">
	<h2 id="presence">Presence</h2>
	<div class="grid">
		{#each presences as p (p)}
			<PersonCard person={{ id: p, name: 'Margaret Hamilton', presence: p }} />
		{/each}
	</div>
</section>

<section aria-labelledby="loading">
	<h2 id="loading">Loading</h2>
	<div data-testid="loading-card"><PersonCard {loading} person={loading ? null : linus} /></div>
	<Button size="sm" variant="secondary" onclick={() => (loading = !loading)}>{loading ? 'Load' : 'Show loading'}</Button>
</section>

<section aria-labelledby="hover">
	<h2 id="hover">In a hover card</h2>
	<p class="muted">Hover or focus a name; on a touch screen, tap it. Tab moves into the card, Escape closes it.</p>
	<!-- A div, not a p: the cards are divs. -->
	<div class="sentence">
		Reviewed by
		<HoverCard interactive label="Ada Lovelace">
			{#snippet trigger(props)}<a href="#ada" {...props} data-testid="ada-link">Ada Lovelace</a>{/snippet}
			<PersonCard person={ada} onperson={open}>
				{#snippet actions(p)}<Button size="sm" onclick={() => (said = `Message to ${p.name}`)}>Send message</Button>{/snippet}
			</PersonCard>
		</HoverCard>
		and
		<HoverCard interactive label="Linus Torvalds" side="top">
			{#snippet trigger(props)}<button type="button" class="name" {...props} data-testid="linus-button">Linus Torvalds</button>{/snippet}
			<PersonCard person={linus} />
		</HoverCard>.
	</div>
</section>

<section aria-labelledby="groups">
	<h2 id="groups">Group pictures</h2>
	<p class="muted">AvatarGroup draws a group chat's picture from its people: two or three faces in one circle, or "+N" for the rest.</p>
	<ul class="groups">
		{#each groups as g (g.name)}
			<li><AvatarGroup people={g.people} size="2.75rem" /><span>{g.name}</span></li>
		{/each}
		<li><AvatarGroup people={groups[2]!.people} size="2.75rem" max={3} /><span>Everyone, three faces</span></li>
		<li><AvatarGroup people={groups[2]!.people} size="2.75rem" max={3} more /><span>Everyone, with +N</span></li>
		<li><AvatarGroup people={groups[2]!.people} size="2.75rem" max={4} more label="Everyone in the company" /><span>Four circles</span></li>
	</ul>
</section>

<section aria-labelledby="chat">
	<h2 id="chat">In a chat</h2>
	<p class="muted">Hover an avatar or a name, or tap it on a phone. A long press on a message still opens its menu.</p>
	<ChatThread {messages} me="me" label="Release chat" onreply={() => {}} class="people-chat">
		{#snippet authorCard(author)}
			<PersonCard person={people[String(author.id)] ?? { id: author.id, name: author.name }} onperson={open}>
				{#snippet actions(p)}<Button size="sm" onclick={() => (said = `Message to ${p.name}`)}>Send message</Button>{/snippet}
			</PersonCard>
		{/snippet}
	</ChatThread>
</section>

<style>
	.lead,
	.muted {
		color: var(--tern-muted);
	}
	section {
		margin-top: 2.5rem;
		max-width: 48rem;
	}
	.grid {
		display: flex;
		flex-wrap: wrap;
		gap: 1rem;
		align-items: flex-start;
	}
	.grid > :global(*) {
		min-width: 0;
		max-width: 100%;
	}
	.sentence a {
		color: var(--tern-accent);
	}
	.name {
		padding: 0;
		font: inherit;
		color: var(--tern-accent);
		background: none;
		border: 0;
		cursor: pointer;
	}
	.name:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	.groups {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
		padding: 0;
		margin: 0;
		list-style: none;
	}
	.groups li {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}
	/* Shorter than the thread, so it scrolls on every platform. */
	section :global(.tern-chat.people-chat) {
		height: 16rem;
	}
</style>
