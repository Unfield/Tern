<script lang="ts">
	import { Avatar, ListGroup, ListRow } from '@ternkit/tern/ui';

	// A short grouped page pushed from the chat list, whose search field
	// is in the navigation bar: the page fills the screen down to the
	// home indicator, in its own background. The chat's picture, its
	// initials, is a bar item in the page's avatar colors.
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
	<a class="pic" href="/chat/room" aria-label="On call members" data-native-bar="trailing" data-native-avatar><Avatar name="On call" size="2rem" /></a>
	<ListGroup header="Chat">
		<ListRow label="Members" value="4" />
		<ListRow label="Created" value="Monday" />
		<ListRow label="Details" href="/chat/details" />
	</ListGroup>
</div>

<style>
	.info {
		padding: 1rem 0;
	}
	.pic {
		display: inline-flex;
		margin-bottom: 0.5rem;
	}
</style>
