<script lang="ts">
	import { UsageMeter } from '@ternkit/tern/ui';
</script>

<div class="stack">
	<UsageMeter label="Bandwidth" value={40} max={100} unit="GB" />
	<UsageMeter label="Storage" value={82} max={100} unit="GB" />
	<UsageMeter label="Seats" value={12} max={10} unit="seats" />
	<UsageMeter
		label="Database"
		value={74}
		max={100}
		format={(v) => `${v} GB`}
		segments={[
			{ label: 'Tables', value: 48 },
			{ label: 'Indexes', value: 18 },
			{ label: 'Backups', value: 8 }
		]}
	/>
	<UsageMeter compact label="Build minutes" value={980} max={1000} />
</div>

<style>
	.stack {
		display: grid;
		gap: 1.25rem;
		max-width: 24rem;
		width: 100%;
	}
</style>
