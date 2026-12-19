<script lang="ts">
	import { Composer, type ComposerQuote, type ComposerTrigger } from '@ternkit/tern/ui';

	const people = ['Ada Lovelace', 'Grace Hopper', 'Linus Torvalds', 'Margaret Hamilton'];
	const triggers: ComposerTrigger[] = [
		{ char: '@', search: (q: string) => people.filter((p) => p.toLowerCase().includes(q.toLowerCase())), insert: (p: string) => `@${p.split(' ')[0]}` },
		{ char: '#', search: (q: string) => ['deploys', 'design', 'general'].filter((c) => c.startsWith(q)), label: (c: string) => `#${c}`, insert: (c: string) => `#${c}` }
	];
	let replying = $state<ComposerQuote | null>({ author: 'Grace Hopper', text: 'The canary looks healthy. Ship it?' });
	let sent = $state('Type @ or #, and Enter to send.');
</script>

<div class="composer">
	<Composer
		{triggers}
		bind:replying
		onattach={() => {}}
		onsend={(text, { files }) => (sent = `Sent: ${text}${files.length ? ` with ${files.length} files` : ''}`)}
	/>
	<p aria-live="polite">{sent}</p>
</div>

<style>
	.composer {
		width: 100%;
		max-width: 32rem;
	}
	.composer > :global(.tern-composer) {
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
	}
	p {
		margin: 0.5rem 0 0;
		font-size: 0.8125rem;
		color: var(--tern-muted);
	}
</style>
