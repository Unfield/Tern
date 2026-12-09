<script lang="ts">
	import { Checklist, type ChecklistItem } from '@ternkit/tern/ui';

	let items = $state<ChecklistItem[]>([
		{ id: 'account', title: 'Create your account', done: true },
		{ id: 'project', title: 'Create a project', done: true },
		{ id: 'domain', title: 'Add a domain', description: 'Point a domain you own at your app.', done: false, action: { label: 'Add domain', onclick: () => finish('domain') } },
		{ id: 'deploy', title: 'Deploy your first app', description: 'Push to main, or deploy from here.', done: false, action: { label: 'Deploy', onclick: () => finish('deploy') } },
		{ id: 'invite', title: 'Invite your team', done: false, action: { label: 'Invite', onclick: () => finish('invite') } }
	]);
	let dismissed = $state(false);

	function finish(id: string) {
		const it = items.find((i) => i.id === id);
		if (it) it.done = true;
	}
</script>

<div class="demo">
	{#if dismissed}
		<p>The checklist is dismissed.</p>
	{:else}
		<Checklist level={2} {items} description="A few steps to your first deployment." ondismiss={() => (dismissed = true)} />
	{/if}
</div>

<style>
	.demo {
		width: 100%;
		max-width: 32rem;
	}
	p {
		margin: 0;
	}
</style>
