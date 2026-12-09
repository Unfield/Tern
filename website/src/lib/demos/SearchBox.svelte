<script lang="ts">
	import { SearchBox, type SearchItem } from '@ternkit/tern/ui';

	const projects = [
		{ name: 'billing-api', region: 'Frankfurt' },
		{ name: 'dashboard', region: 'Ashburn' },
		{ name: 'docs-site', region: 'Static' },
		{ name: 'image-resizer', region: 'Singapore' },
		{ name: 'status-page', region: 'Helsinki' }
	];

	async function search(query: string): Promise<SearchItem[]> {
		const q = query.toLowerCase();
		return projects.filter((p) => p.name.includes(q)).map((p) => ({ href: `#${p.name}`, title: p.name, meta: p.region }));
	}

	let opened = $state('');
	function onselect(item: SearchItem) {
		opened = item.href.slice(1);
		return false;
	}
</script>

<div class="stack">
	<SearchBox label="Search projects" placeholder="Search projects" {search} {onselect} minLength={1} />
	{#if opened}<p>Opened {opened}</p>{/if}
</div>

<style>
	.stack {
		display: grid;
		gap: 1rem;
		max-width: 22rem;
		width: 100%;
	}
	p {
		margin: 0;
		color: var(--tern-muted);
	}
</style>
