<script lang="ts">
	import { Button, Field, Input, Textarea } from '@ternkit/tern/ui';

	// Fields whose surroundings change with the first letter, as a
	// composer's do when its send button shows. In Tern Native each change
	// moves the field's view or an ancestor's, and the field keeps the
	// keyboard (tests/native/18-typing.txt).
	let order = $state('');
	let parent = $state('');
	let kind = $state('');
	let taps = $state(0);
</script>

<svelte:head><title>Typing</title></svelte:head>

<h1>Typing</h1>
<p class="lead">The first letter changes what is around each field, and typing goes on.</p>

<div class="stack">
	<!-- Drawn after its sibling once it has text (z-index). -->
	<div class="order">
		<div class={{ raised: order !== '' }}>
			<Field label="Drawn on top"><Textarea bind:value={order} rows={2} /></Field>
		</div>
		<p class="note">Order: {order || 'empty'}</p>
		<!-- A tap on this keeps the keyboard; one on the text above closes it. -->
		<Button onclick={() => taps++}>Tapped {taps}</Button>
	</div>
	<!-- A box without a look of its own gets one. -->
	<div class={{ filled: parent !== '' }}>
		<Field label="In a new box"><Input bind:value={parent} /></Field>
		<p>Parent: {parent || 'empty'}</p>
	</div>
	<!-- A box turns into a scroll container. -->
	<div class={['box', { scrolls: kind !== '' }]}>
		<Field label="In a scroll container"><Input bind:value={kind} /></Field>
		<p>Kind: {kind || 'empty'}</p>
	</div>
</div>

<style>
	.stack {
		display: grid;
		gap: 1.5rem;
		max-width: 32rem;
	}
	.note {
		position: relative;
	}
	.raised {
		position: relative;
		z-index: 1;
	}
	.filled {
		background: var(--tern-surface-2);
	}
	.box {
		height: 9rem;
		background: var(--tern-surface-2);
	}
	.scrolls {
		overflow-y: auto;
	}
</style>
