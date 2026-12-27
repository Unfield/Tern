<script lang="ts">
	import { untrack } from 'svelte';
	import { AppBar, Sidebar, type SidebarGroup } from '@ternkit/tern/ui';
	import type { LayoutProps } from './$types';

	// Groups that fold, as an app with many pages wants them. The ids of the
	// folded ones are in a cookie the layout's load reads.
	let { data, children }: LayoutProps = $props();

	const at = '/shell/groups';
	const groups: SidebarGroup[] = [
		{ items: [{ label: 'Overview', href: at }] },
		{ label: 'Services', id: 'services', collapsible: true, items: [{ label: 'Email', href: `${at}/email` }, { label: 'Calendar', href: `${at}/calendar`, badge: '3' }, { label: 'Chat', href: `${at}/chat` }] },
		{ label: 'Access', id: 'access', collapsible: true, items: [{ label: 'Team', href: `${at}/team` }, { label: 'API keys', href: `${at}/keys` }] },
		{ label: 'Help', items: [{ label: 'Support', href: `${at}/support` }] }
	];
	let menuOpen = $state(false);
	let closed = $state(untrack(() => data.closed));
	$effect(() => {
		document.cookie = `closed_groups=${encodeURIComponent(closed.join(','))}; path=/; max-age=31536000; samesite=lax`;
	});
</script>

<AppBar home={at} menu bind:menuOpen>
	{#snippet brand()}Tern Cloud{/snippet}
</AppBar>
<Sidebar {groups} belowAppBar bind:open={menuOpen} bind:closedGroups={closed}>
	<main id="main" tabindex="-1">{@render children()}</main>
</Sidebar>

<style>
	main {
		padding: 1.5rem;
	}
	main:focus {
		outline: none;
	}
</style>
