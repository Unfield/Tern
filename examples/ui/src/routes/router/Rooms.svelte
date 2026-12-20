<script lang="ts">
	import { goto } from '@ternkit/tern';
	import { onMount } from 'svelte';

	// One component on two routes, as a list-and-detail app has it. A click
	// on a room navigates twice: from a capturing listener and the link's
	// own handler.
	let { room }: { room?: string } = $props();
	let query = '';
	const rooms = ['!team:dev', '!ops:dev'];
	const target = (href: string) => `/router${href}${query}`;

	onMount(() => {
		query = location.search;
		const capture = (e: MouseEvent) => {
			const a = (e.target as Element).closest('a[data-room]');
			if (!a) return;
			e.preventDefault();
			void goto(target(a.getAttribute('href')!));
		};
		document.addEventListener('click', capture, true);
		return () => document.removeEventListener('click', capture, true);
	});
</script>

<ul>
	{#each rooms as id (id)}
		<li>
			<a
				href="/r/{encodeURIComponent(id)}"
				data-room
				onclick={(e) => {
					e.preventDefault();
					void goto(target(`/r/${encodeURIComponent(id)}`));
				}}>Room {id}</a
			>
		</li>
	{/each}
</ul>
<p data-testid="room">{room ?? 'No room'}</p>
