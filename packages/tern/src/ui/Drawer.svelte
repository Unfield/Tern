<script lang="ts">
	import type { Snippet } from 'svelte';
	import Dialog from './Dialog.svelte';

	type Props = {
		/** Whether it's open; bind it. */
		open?: boolean;
		title: string;
		description?: string;
		/** Close on a backdrop click: true until something in it is edited, false never, 'always' even after an edit. */
		dismissable?: boolean | 'always';
		class?: string;
		children?: Snippet;
		footer?: Snippet;
		onclose?: () => void;
	};
	let { open = $bindable(false), ...rest }: Props = $props();
</script>

<!-- A bottom sheet: slides up, and closes when dragged down, on Escape, or when tapped outside before anything in it is edited. -->
<Dialog bind:open side="bottom" draggable {...rest} />
