<script lang="ts">
	import { ContextMenu, toast, type MenuItem } from '@ternkit/tern/ui';

	const items: MenuItem[] = [
		{ label: 'Open deployment', onselect: () => toast('Opening deployment') },
		{ label: 'Copy URL', shortcut: '⌘C', onselect: () => toast('URL copied') },
		{ label: 'Redeploy', onselect: () => toast('Redeploy started') },
		{ separator: true },
		{ label: 'Delete', danger: true, onselect: () => toast.error('Deployment deleted') }
	];
</script>

<ContextMenu label="Deployment actions" {items}>
	<button type="button" class="area">Right-click or long-press here</button>
</ContextMenu>

<style>
	.area {
		display: grid;
		place-items: center;
		width: 100%;
		height: 7rem;
		font: inherit;
		color: var(--tern-muted);
		background: var(--tern-surface);
		border: 1px dashed var(--tern-border-strong);
		border-radius: var(--tern-radius);
	}
	.area:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
</style>
