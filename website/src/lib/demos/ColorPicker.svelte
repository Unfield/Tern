<script lang="ts">
	import { ColorPicker, Field } from '@ternkit/tern/ui';

	let brand = $state('#0f766e');
	let label = $state<string | null>(null);
</script>

<div class="stack">
	<Field label="Brand color" description="Used for buttons and links on your status page.">
		<ColorPicker bind:value={brand} name="brand" />
	</Field>
	<Field label="Label color">
		<ColorPicker
			bind:value={label}
			area={false}
			swatches={[
				{ value: '#dc2626', label: 'Red' },
				{ value: '#d97706', label: 'Amber' },
				{ value: '#16a34a', label: 'Green' },
				{ value: '#2563eb', label: 'Blue' },
				{ value: '#7c3aed', label: 'Violet' }
			]}
			placeholder="No color"
		/>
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
