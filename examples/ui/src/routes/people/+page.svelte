<script lang="ts">
	import { api } from '$api';
	import { Button, Field, Input, Kbd, MultiCombobox, Sheet, hotkey, type Option } from '@ternkit/tern/ui';

	// People from the Go endpoint, with an address under the name and their initials as avatars.
	type Person = { id: string; name: string };
	const toOption = (p: Person): Option => ({ value: p.id, label: p.name, description: `@${p.id}:example.org`, avatar: '' });

	// New chat: searches the endpoint as you type, and starts with Grace.
	let found = $state<Option[]>([]);
	let to = $state<string[]>(['grace']);
	// The chosen people's options, for chips of people the search hasn't shown yet.
	let given = $state<Option[]>([toOption({ id: 'grace', name: 'Grace Hopper' })]);
	function setTo(people: Person[]) {
		given = people.map(toOption);
		to = people.map((p) => p.id);
	}
	async function search(q: string) {
		const people = await api('GET /api/people', { query: { q } });
		found = (people ?? []).map(toOption);
	}

	// Reviewers: filtered here, at most two.
	const team: Option[] = [
		{ value: 'ada', label: 'Ada Lovelace', description: 'Engineering' },
		{ value: 'alan', label: 'Alan Turing', description: 'Research' },
		{ value: 'barbara', label: 'Barbara Liskov', description: 'Research' },
		{ value: 'ken', label: 'Ken Thompson', description: 'Operations' },
		{ value: 'linus', label: 'Linus Torvalds', description: 'Engineering' }
	];
	let reviewers = $state<string[]>([]);

	// The same picker in a bottom sheet, its list in the flow under the field.
	let sheetOpen = $state(false);
	let sheetFound = $state<Option[]>([]);
	let members = $state<string[]>([]);
	let started = $state('');
	async function sheetSearch(q: string) {
		const people = await api('GET /api/people', { query: { q } });
		sheetFound = (people ?? []).map(toOption);
	}
	function newChat() {
		if (sheetOpen) return;
		members = [];
		sheetOpen = true;
		void sheetSearch('');
	}

	// Shortcuts: C (not while typing) and ⌘⌥N or Ctrl+Alt+N (anywhere) open the sheet.
	let shortcuts = $state(0);
	$effect(() => {
		const stops = [
			hotkey('c', () => {
				shortcuts++;
				newChat();
			}),
			hotkey('mod+alt+n', () => {
				shortcuts++;
				newChat();
			})
		];
		return () => stops.forEach((stop) => stop());
	});
	let notes = $state('');
</script>

<svelte:head><title>People picker · Tern UI</title></svelte:head>

<h1>People picker</h1>
<p class="lead">MultiCombobox picks several people, as chips in the field, and the hotkey helper opens a new chat from the keyboard.</p>

<section aria-labelledby="new-chat">
	<h2 id="new-chat">New chat</h2>
	<div class="grid">
		<Field label="To" description="Searches a Go endpoint. Backspace in the empty field reaches the last person; a second Backspace removes them.">
			<MultiCombobox options={found} bind:value={to} selected={given} onsearch={search} placeholder="Search people" empty="Nobody found" name="to" />
		</Field>
		<Field label="Reviewers" description="At most two.">
			<MultiCombobox options={team} bind:value={reviewers} max={2} placeholder="Add reviewers" />
		</Field>
	</div>
	<p data-testid="to">To: {to.join(', ') || 'nobody'}</p>
	<p data-testid="reviewers">Reviewers: {reviewers.join(', ') || 'none'}</p>
	<div class="row">
		<Button variant="secondary" onclick={() =>
				setTo([
					{ id: 'ada', name: 'Ada Lovelace' },
					{ id: 'linus', name: 'Linus Torvalds' }
				])} data-testid="set-to">Set to Ada and Linus</Button>
		<Button variant="secondary" onclick={() => (to = [])} data-testid="clear-to">Clear</Button>
	</div>
</section>

<section aria-labelledby="in-a-sheet">
	<h2 id="in-a-sheet">In a sheet</h2>
	<p>On a phone, the list fills the sheet under the field instead of floating over it.</p>
	<div class="row">
		<Button onclick={newChat} data-testid="open-new-chat">New chat</Button>
		{#if started}<span data-testid="started">{started}</span>{/if}
	</div>
</section>

<section aria-labelledby="shortcuts">
	<h2 id="shortcuts">Shortcuts</h2>
	<p>Press <Kbd>C</Kbd> anywhere outside a field, or <Kbd>⌘⌥N</Kbd> / <Kbd>Ctrl+Alt+N</Kbd> anywhere, to start a new chat. Typing C into the field below does nothing else.</p>
	<div class="grid">
		<Field label="Notes">
			<Input bind:value={notes} data-testid="notes" />
		</Field>
	</div>
	<p data-testid="shortcuts">Shortcut used {shortcuts} {shortcuts === 1 ? 'time' : 'times'}</p>
</section>

<Sheet bind:open={sheetOpen} side="bottom" title="New chat" initialFocus={() => document.getElementById('new-chat-people')}>
	<MultiCombobox id="new-chat-people" options={sheetFound} bind:value={members} onsearch={sheetSearch} inline label="People" placeholder="Search people" empty="Nobody found" />
	{#snippet footer()}
		<Button variant="secondary" onclick={() => (sheetOpen = false)}>Cancel</Button>
		<Button
			disabled={members.length === 0}
			onclick={() => {
				started = `Chat started with ${members.length} ${members.length === 1 ? 'person' : 'people'}.`;
				sheetOpen = false;
			}}>Start chat</Button
		>
	{/snippet}
</Sheet>

<style>
	.lead {
		color: var(--tern-muted);
	}
	section {
		margin-top: 2.5rem;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(18rem, 100%), 1fr));
		gap: 1.25rem;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem;
		margin-top: 1rem;
	}
</style>
