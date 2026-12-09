<script lang="ts">
	import { RadioGroup } from '@ternkit/tern/ui';

	let plan = $state('pro');
	let runtime = $state('go');
</script>

<div class="stack">
	<RadioGroup
		label="Plan"
		name="plan"
		bind:value={plan}
		options={[
			{ value: 'hobby', label: 'Hobby', description: 'One project, shared CPU.' },
			{ value: 'pro', label: 'Pro', description: 'Unlimited projects, dedicated CPU.' },
			{ value: 'enterprise', label: 'Enterprise', description: 'Talk to sales.', disabled: true }
		]}
	/>
	<RadioGroup
		label="Runtime"
		name="runtime"
		inline
		bind:value={runtime}
		options={[
			{ value: 'go', label: 'Go' },
			{ value: 'node', label: 'Node' },
			{ value: 'static', label: 'Static' }
		]}
	/>
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 22rem;
		width: 100%;
	}
</style>
