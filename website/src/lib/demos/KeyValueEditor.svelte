<script lang="ts">
	import { KeyValueEditor, type KeyValue } from '@ternkit/tern/ui';

	let env = $state<KeyValue[]>([
		{ key: 'DATABASE_URL', value: 'postgres://app:secret@db.internal:5432/app' },
		{ key: 'LOG_LEVEL', value: 'info' },
		{ key: 'REGION', value: 'eu-central' }
	]);
</script>

<div class="stack">
	<KeyValueEditor label="Environment variables" masked bind:value={env} />
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 32rem;
		width: 100%;
	}
</style>
