<script lang="ts">
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<!-- A note's page has the whole screen in the app: the tab bar slides
     away while it is shown. Browsers ignore the attribute. -->
<div data-native-tabs="hidden">
	{@render children()}
</div>
