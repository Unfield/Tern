<script lang="ts">
	import { SwipeRow } from '@ternkit/tern/ui';

	let mails = $state([
		{ id: 1, from: 'Grace', subject: 'Re: cache change' },
		{ id: 2, from: 'GitHub', subject: 'CI passed on main' },
		{ id: 3, from: 'Hetzner', subject: 'Scheduled maintenance' }
	]);
	const remove = (id: number) => (mails = mails.filter((m) => m.id !== id));
</script>

<ul>
	{#each mails as m (m.id)}
		<li>
			<SwipeRow
				label={m.subject}
				trailing={[
					{ label: 'Delete', tone: 'danger', onselect: () => remove(m.id) },
					{ label: 'Archive', onselect: () => remove(m.id) }
				]}
			>
				<div class="mail">
					<strong>{m.from}</strong>
					<span>{m.subject}</span>
				</div>
			</SwipeRow>
		</li>
	{/each}
</ul>

<style>
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		width: 100%;
		max-width: 28rem;
		border: 1px solid var(--tern-border);
		border-radius: var(--tern-radius);
		overflow: hidden;
	}
	li + li {
		border-top: 1px solid var(--tern-border);
	}
	.mail {
		padding: 0.625rem 1rem;
	}
	strong,
	span {
		display: block;
	}
	span {
		color: var(--tern-muted);
	}
</style>
