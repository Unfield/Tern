<script lang="ts">
	import { CopyButton } from '@ternkit/tern/ui';
</script>

<div class="row">
	<code>tern_live_4f2a9c</code>
	<CopyButton text="tern_live_4f2a9c" label="Copy the token" />
	<CopyButton text="https://example.com" label="Copy URL" showLabel />
</div>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem;
	}
	code {
		padding: 0.2rem 0.45rem;
		border-radius: 6px;
		background: var(--tern-surface-2);
		font-family: var(--tern-font-mono);
		font-size: 0.8125rem;
	}
</style>
