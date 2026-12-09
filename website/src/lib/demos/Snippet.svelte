<script lang="ts">
	import { Snippet } from '@ternkit/tern/ui';

	// Both follow the tab chosen in either, on this page and on the next visit.
	const add = [
		{ label: 'pnpm', code: 'pnpm add @ternkit/tern' },
		{ label: 'npm', code: 'npm install @ternkit/tern' },
		{ label: 'bun', code: 'bun add @ternkit/tern' }
	];
	const test = [
		{ label: 'pnpm', code: 'pnpm exec playwright test' },
		{ label: 'npm', code: 'npx playwright test' },
		{ label: 'bun', code: 'bunx playwright test' }
	];
</script>

<div class="stack">
	<Snippet variants={add} label="Package manager" />
	<Snippet variants={test} label="Package manager" />
	<Snippet code="go tool tern build -o build/app" />
</div>

<style>
	.stack {
		display: grid;
		gap: 0.75rem;
	}
</style>
