<script lang="ts">
	import { page } from '@ternkit/tern';
	import { Button, Card, FilterBar, Heatmap, UsageMeter, filtersFromQuery, type Filter, type FilterValue } from '@ternkit/tern/ui';

	const filters: Filter[] = [
		{
			key: 'status',
			label: 'Status',
			multiple: true,
			options: [
				{ value: 'ready', label: 'Ready' },
				{ value: 'building', label: 'Building' },
				{ value: 'failed', label: 'Failed' },
				{ value: 'error', label: 'Error' }
			]
		},
		{
			key: 'region',
			label: 'Region',
			options: [
				{ value: 'fra', label: 'Frankfurt' },
				{ value: 'hel', label: 'Helsinki' },
				{ value: 'ash', label: 'Ashburn' }
			]
		},
		{
			key: 'branch',
			label: 'Branch',
			multiple: true,
			options: [
				{ value: 'main', label: 'main' },
				{ value: 'preview', label: 'preview' }
			]
		}
	];

	const deployments = [
		{ id: 'dpl_81', status: 'ready', region: 'fra', branch: 'main' },
		{ id: 'dpl_80', status: 'failed', region: 'fra', branch: 'preview' },
		{ id: 'dpl_79', status: 'error', region: 'hel', branch: 'main' },
		{ id: 'dpl_78', status: 'building', region: 'ash', branch: 'preview' },
		{ id: 'dpl_77', status: 'ready', region: 'hel', branch: 'main' },
		{ id: 'dpl_76', status: 'failed', region: 'ash', branch: 'main' }
	];

	let value = $state<FilterValue>(filtersFromQuery(page.url.searchParams, filters));
	let query = $state(page.url.searchParams.get('q') ?? '');
	const shown = $derived(
		deployments.filter((d) => {
			const row: Record<string, string> = d;
			return filters.every((f) => !value[f.key] || value[f.key]!.includes(row[f.key]!)) && d.id.includes(query.trim());
		})
	);

	// A year of deploys, the same on every load.
	const end = '2026-11-28';
	const activity: Record<string, number> = {};
	let seed = 7;
	for (let i = 0; i < 371; i++) {
		const d = new Date(Date.UTC(2026, 10, 28 - i));
		seed = (seed * 16807) % 2147483647;
		const weekend = d.getUTCDay() === 0 || d.getUTCDay() === 6;
		const r = (seed % 1000) / 1000;
		const n = Math.floor(r * r * (weekend ? 4 : 13));
		if (n > 0) activity[d.toISOString().slice(0, 10)] = Math.min(n, 11);
	}
	activity['2026-03-03'] = 12;
	const deploys = (n: number) => `${n} ${n === 1 ? 'deploy' : 'deploys'}`;
	const gb = (n: number) => `${n} GB`;
</script>

<svelte:head><title>Dashboards · Tern UI</title></svelte:head>

<h1>Dashboards</h1>
<p class="lead">Components for the overview pages of a hosting or SaaS dashboard: filters, quotas and activity.</p>

<section aria-labelledby="filters">
	<h2 id="filters">Filters</h2>
	<form method="get" action="/dashboards" class="filters">
		<FilterBar {filters} bind:value bind:query search searchPlaceholder="Search deployments" />
		<Button type="submit" variant="secondary" size="sm">Apply</Button>
	</form>
	<ul class="list" aria-label="Deployments">
		{#each shown as d (d.id)}
			<li><code>{d.id}</code> <span>{d.status}</span> <span>{d.region}</span> <span>{d.branch}</span></li>
		{:else}
			<li>No deployments match.</li>
		{/each}
	</ul>
	<p class="muted" data-testid="filter-value">{JSON.stringify(value)}</p>
</section>

<section aria-labelledby="usage">
	<h2 id="usage">Usage</h2>
	<div class="grid">
		<Card>
			<div class="stack">
				<UsageMeter label="Bandwidth" value={40} max={100} unit="GB" />
				<UsageMeter label="Storage" value={82} max={100} unit="GB" />
				<UsageMeter label="Build minutes" value={980} max={1000} />
				<UsageMeter label="Seats" value={12} max={10} unit="seats" />
			</div>
		</Card>
		<Card>
			<UsageMeter
				label="Database"
				value={74}
				max={100}
				format={gb}
				segments={[
					{ label: 'Tables', value: 48 },
					{ label: 'Indexes', value: 18 },
					{ label: 'Backups', value: 8 }
				]}
			/>
		</Card>
	</div>
	<table class="tern-table projects">
		<caption class="tern-sr-only">Projects</caption>
		<thead><tr><th scope="col">Project</th><th scope="col">Requests this month</th></tr></thead>
		<tbody>
			<tr><th scope="row">web</th><td><UsageMeter compact label="web requests" value={2.1} max={10} unit="M" /></td></tr>
			<tr><th scope="row">api</th><td><UsageMeter compact label="api requests" value={9.7} max={10} unit="M" /></td></tr>
		</tbody>
	</table>
</section>

<section aria-labelledby="activity">
	<h2 id="activity">Activity</h2>
	<Card>
		<Heatmap label="Deploys" level={3} data={activity} {end} format={deploys} />
	</Card>
</section>

<style>
	.lead,
	.muted {
		color: var(--tern-muted);
	}
	section {
		margin-top: 2.5rem;
	}
	.filters {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		gap: 0.75rem;
	}
	.filters :global(.tern-filterbar) {
		flex: 1;
	}
	.list {
		display: grid;
		gap: 0.25rem;
		margin: 1rem 0 0;
		padding: 0;
		list-style: none;
		font-size: 0.875rem;
	}
	.list li {
		display: flex;
		gap: 1rem;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(16rem, 100%), 1fr));
		gap: 1.25rem;
	}
	.stack {
		display: grid;
		gap: 1.25rem;
	}
	.projects {
		margin-top: 1.25rem;
	}
	.projects td {
		width: 60%;
	}
	.projects th[scope='row'] {
		text-transform: none;
		letter-spacing: 0;
		font-size: 0.875rem;
		color: var(--tern-fg);
	}
</style>
