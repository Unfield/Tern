<script lang="ts">
	import { Command, type CommandItem } from '@ternkit/tern/ui';

	let ran = $state('');
	const run = (label: string) => () => (ran = label);

	const items: CommandItem[] = [
		{ label: 'New project', group: 'Projects', shortcut: '⌘N', onselect: run('New project') },
		{ label: 'Redeploy production', group: 'Projects', keywords: ['release'], onselect: run('Redeploy production') },
		{ label: 'Add domain', group: 'Projects', onselect: run('Add domain') },
		{ label: 'Invite member', group: 'Team', keywords: ['people', 'user'], onselect: run('Invite member') },
		{ label: 'Settings', group: 'Team', keywords: ['preferences'], shortcut: '⌘,', onselect: run('Settings') },
		// Found by typing "shop" or "web".
		{ label: 'web', hint: 'Shop · production', icon: box, group: 'Services', searchOnly: true, onselect: run('web') },
		{ label: 'api', hint: 'Shop · staging', icon: box, group: 'Services', searchOnly: true, onselect: run('api') }
	];
</script>

{#snippet box()}
	<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"><path d="M8 1.75l5.5 3v6.5L8 14.25l-5.5-3v-6.5zM2.5 4.75L8 7.75l5.5-3M8 7.75v6.5" /></svg>
{/snippet}

<div class="stack">
	<Command {items} label="Commands" placeholder="Type a command or a service" />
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
