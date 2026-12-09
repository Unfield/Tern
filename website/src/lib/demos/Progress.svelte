<script lang="ts">
	import { Progress } from '@ternkit/tern/ui';
</script>

<div class="stack">
	<Progress value={64} label="Uploading build artifacts" showLabel />
	<Progress value={3.2} max={10} label="Bandwidth used, in TB" showLabel />
	<Progress label="Provisioning certificate" showLabel />
</div>

<style>
	.stack {
		display: grid;
		gap: 0.75rem;
		width: 100%;
	}
</style>
