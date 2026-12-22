<script lang="ts">
	import { ListGroup, ListRow } from '@ternkit/tern/ui';

	// A short grouped page pushed from the chat list, whose search field
	// is in the navigation bar: the page fills the screen down to the
	// home indicator, in its own background.
	function grouped(el: HTMLElement) {
		const body = el.closest('body');
		if (!body) return;
		const was = body.getAttribute('style');
		body.setAttribute('style', 'background: var(--tern-grouped-bg)');
		return {
			destroy() {
				if (was === null) body.removeAttribute('style');
				else body.setAttribute('style', was);
			}
		};
	}
</script>

<svelte:head><title>On call</title></svelte:head>

<div class="info" use:grouped>
	<ListGroup header="Chat">
		<ListRow label="Members" value="4" />
		<ListRow label="Created" value="Monday" />
	</ListGroup>
</div>

<style>
	.info {
		padding: 1rem 0;
	}
</style>
