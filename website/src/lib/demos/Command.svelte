<script lang="ts">
	import { Command, type CommandItem } from '@ternkit/tern/ui';

	let ran = $state('');
	const run = (label: string) => () => (ran = label);

	const items: CommandItem[] = [
		{ label: 'New project', group: 'Projects', shortcut: '⌘N', onselect: run('New project') },
		{ label: 'Redeploy production', group: 'Projects', keywords: ['release'], onselect: run('Redeploy production') },
		{ label: 'Add domain', group: 'Projects', onselect: run('Add domain') },
		{ label: 'Invite member', group: 'Team', keywords: ['people', 'user'], onselect: run('Invite member') },
		{ label: 'Settings', group: 'Team', keywords: ['preferences'], shortcut: '⌘,', onselect: run('Settings') }
	];
</script>

<div class="stack">
	<Command {items} label="Commands" placeholder="Type a command" />
	<p>Ran: {ran || 'nothing yet'}</p>
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 28rem;
		width: 100%;
	}
	p {
		margin: 0;
		color: var(--tern-muted);
	}
</style>
