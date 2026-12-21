<script lang="ts">
	import type { Snippet } from 'svelte';
	import Dialog from './Dialog.svelte';

	type Props = {
		/** Whether it's open; bind it. */
		open?: boolean;
		title: string;
		description?: string;
		/** The edge it slides in from. */
		side?: 'left' | 'right' | 'top' | 'bottom';
		/** Close on a backdrop click: true until something in it is edited, false never, 'always' even after an edit. */
		dismissable?: boolean | 'always';
		/** Drag the panel down to close it, with a handle at the top; for a bottom sheet. */
		draggable?: boolean;
		/** The element to focus when it opens, instead of the first focusable one. */
		initialFocus?: () => HTMLElement | null | undefined;
		class?: string;
		children?: Snippet;
		footer?: Snippet;
		onclose?: () => void;
	};
	let { open = $bindable(false), side = 'right', ...rest }: Props = $props();
</script>

<!-- A modal panel against an edge of the screen, for navigation, filters or details. -->
<Dialog bind:open {side} {...rest} />
