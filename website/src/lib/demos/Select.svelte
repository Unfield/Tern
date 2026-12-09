<script lang="ts">
	import { Field, Select } from '@ternkit/tern/ui';

	let region = $state('');
</script>

<div class="stack">
	<Field label="Region">
		<Select
			bind:value={region}
			placeholder="Choose a region"
			options={[
				{ value: 'fra', label: 'Frankfurt' },
				{ value: 'iad', label: 'Ashburn' },
				{ value: 'sin', label: 'Singapore' },
				{ value: 'syd', label: 'Sydney', disabled: true }
			]}
		/>
	</Field>
	<Field label="Node version">
		<Select>
			<option>22</option>
			<option selected>24</option>
		</Select>
	</Field>
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 22rem;
		width: 100%;
	}
</style>
