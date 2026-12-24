<!--
	Fields and buttons in one row, such as an email field, a role picker and
	an Invite button. The labels sit above their controls, every control is
	the same height and lines up with the others, and a button lines up with
	the controls rather than with the labels. A description or an error under
	one field doesn't move the others. On phones each field takes the whole
	width and the buttons share the last line.
-->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';

	type Props = HTMLAttributes<HTMLDivElement> & {
		/** Fields (each a Field with its control) and buttons, in order. */
		children: Snippet;
	};
	let { class: klass = '', children, ...rest }: Props = $props();
</script>

<div class="tern-field-row {klass}" {...rest}>
	{@render children()}
</div>

<style>
	/* The labels get one line of a fixed height, so anything that isn't a
	   Field (a button, a menu) moves down by that and the field gap to meet
	   the controls' top edge. Aligning the tops rather than the bottoms keeps
	   them lined up when a field shows an error under its control. */
	.tern-field-row {
		--label-height: 1.3125rem;
		--label-gap: 0.375rem;
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		gap: 0.75rem;
		min-width: 0;
	}
	.tern-field-row > :global(.tern-field) {
		flex: 1 1 12rem;
		gap: var(--label-gap);
	}
	.tern-field-row > :global(.tern-field > label) {
		line-height: var(--label-height);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.tern-field-row > :global(:not(.tern-field)) {
		flex: none;
		margin-top: calc(var(--label-height) + var(--label-gap));
	}
	@media (max-width: 40rem) {
		.tern-field-row > :global(.tern-field) {
			flex-basis: 100%;
		}
		.tern-field-row > :global(:not(.tern-field)) {
			flex: 1 1 0;
			margin-top: 0;
		}
	}
</style>
