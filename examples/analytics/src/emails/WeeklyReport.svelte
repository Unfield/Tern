<script module lang="ts">
	// Props for the preview at /__tern/emails/WeeklyReport under tern dev.
	export const preview = {
		name: 'Ada',
		url: 'https://analytics.example.com',
		sites: [
			{ name: 'Acme', domain: 'acme.example', visitors: 1284, pageviews: 3920, change: 12.5 },
			{ name: 'Docs', domain: 'docs.acme.example', visitors: 802, pageviews: 2410, change: -4 }
		]
	};
</script>

<script lang="ts">
	import { Button, Column, Email, Heading, Link, Row, Section, Text } from '@ternkit/tern/email';

	type Site = { name: string; domain: string; visitors: number; pageviews: number; change: number };
	let { name, url, sites }: { name: string; url: string; sites: Site[] } = $props();
	const fmt = (n: number) => n.toLocaleString('en-US');
	const total = $derived(sites.reduce((n, s) => n + s.visitors, 0));
	const views = $derived(sites.reduce((n, s) => n + s.pageviews, 0));
	// The tern-muted and tern-border classes give the table dark mode colors.
	const cell = 'padding:8px 0;border-top:1px solid #e4e4e7';
</script>

<Email subject="Your week in visits" preview="{fmt(total)} visitors across {sites.length} sites" accent="#0b6f86" dark={{ accent: '#5cc8dd' }}>
	<Section>
		<Heading size={20}>Hi {name}, here's your week</Heading>
		<!-- Side by side, stacked on phones. -->
		<Row>
			<Column>
				<Text muted size={13} margin="0">Visitors</Text>
				<Text size={28} weight={700}>{fmt(total)}</Text>
			</Column>
			<Column>
				<Text muted size={13} margin="0">Page views</Text>
				<Text size={28} weight={700}>{fmt(views)}</Text>
			</Column>
		</Row>
		<table width="100%" cellpadding="0" cellspacing="0" border="0" style="font-size:14px;line-height:20px;margin:0 0 16px">
			<thead>
				<tr>
					<th class="tern-muted" align="left" style="padding:8px 0;color:#71717a;font-weight:600">Site</th>
					<th class="tern-muted" align="right" style="padding:8px 0;color:#71717a;font-weight:600">Visitors</th>
					<th class="tern-muted" align="right" style="padding:8px 0;color:#71717a;font-weight:600">Views</th>
				</tr>
			</thead>
			<tbody>
				{#each sites as s (s.domain)}
					<tr>
						<td class="tern-border" style={cell}><Link href="{url}/sites/{s.domain}">{s.name}</Link></td>
						<td class="tern-border" align="right" style={cell}>
							{fmt(s.visitors)}
							<span style="color:{s.change >= 0 ? '#16a34a' : '#dc2626'}">({s.change >= 0 ? '+' : ''}{Math.round(s.change)}%)</span>
						</td>
						<td class="tern-border" align="right" style={cell}>{fmt(s.pageviews)}</td>
					</tr>
				{/each}
			</tbody>
		</table>
		<Button href={url}>Open the dashboard</Button>
		<Text muted size={13} margin="0">Change is against the week before. Turn these emails off in your settings.</Text>
	</Section>
</Email>
