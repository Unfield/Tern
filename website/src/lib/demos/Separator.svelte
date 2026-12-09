<script lang="ts">
	import { Separator } from '@ternkit/tern/ui';
</script>

<div class="stack">
	<div>
		<strong>web-app</strong>
		<p>Production deployment in Frankfurt.</p>
	</div>
	<Separator />
	<div class="row">
		<span>Deployments</span>
		<Separator vertical />
		<span>Domains</span>
		<Separator vertical />
		<span>Settings</span>
	</div>
</div>

<style>
	.stack {
		display: grid;
		gap: 0.75rem;
		width: 100%;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
		height: 1.25rem;
	}
	p {
		margin: 0.25rem 0 0;
		color: var(--tern-muted);
	}
</style>
