<script lang="ts">
	import { Input, Label } from '@ternkit/tern/ui';
</script>

<div class="stack">
	<div>
		<Label for="branch" required>Production branch</Label>
		<Input id="branch" value="main" required />
	</div>
	<div>
		<Label for="root">Root directory</Label>
		<Input id="root" placeholder="./" />
	</div>
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 22rem;
		width: 100%;
	}
	.stack div {
		display: grid;
		gap: 0.375rem;
	}
</style>
