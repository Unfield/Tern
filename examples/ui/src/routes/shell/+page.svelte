<script lang="ts">
	import { AppBar, Badge, Input, Menu, Page, Section, Sidebar, contextMenu, type AppBarApp, type AppBarTheme, type MenuItem, type SidebarGroup } from '@ternkit/tern/ui';

	// An app among several: the AppBar's switcher, a workspace picker, search
	// and the account menu, and a Sidebar under the bar that the bar's menu
	// button opens as a drawer on phones.
	const apps: AppBarApp[] = [
		{ id: 'dashboard', label: 'Dashboard', href: '/shell', icon: chart },
		{ id: 'office', label: 'Office', href: '/shell#office', icon: file },
		{ id: 'mail', label: 'Mail', href: '/shell#mail', icon: mail },
		{ id: 'calendar', label: 'Calendar', href: '/shell#calendar', icon: calendar },
		{ id: 'chat', label: 'Chat', href: '/shell#chat', icon: chat }
	];
	const groups: SidebarGroup[] = [
		{ items: [{ label: 'Overview', href: '/shell', icon: chart }, { label: 'Projects', href: '/shell/projects', icon: file, badge: '3' }] },
		{ label: 'Services', items: [{ label: 'Email', href: '/shell/email', icon: mail }, { label: 'Calendar', href: '/shell/calendar', icon: calendar }] },
		{ label: 'Access', items: [{ label: 'Team', href: '/shell/team', icon: chat }] }
	];
	let theme = $state<AppBarTheme>('system');
	let locale = $state('en');
	let menuOpen = $state(false);
	let collapsed = $state(false);
	let workspace = $state('Acme GmbH');
	let last = $state('');
	// Sign out as a function: the first try fails, as a lost connection would, the next one works.
	let signOuts = 0;
	const signOut = () =>
		new Promise<void>((resolve, reject) =>
			setTimeout(() => {
				if (signOuts++ === 0) {
					last = 'Sign-out failed';
					reject(new Error('offline'));
				} else {
					last = 'Signed out';
					resolve();
				}
			}, 600)
		);

	function setTheme(v: AppBarTheme) {
		theme = v;
		if (v === 'system') delete document.documentElement.dataset.theme;
		else document.documentElement.dataset.theme = v;
	}

	const projects = $state([
		{ name: 'shop-web', branch: 'main', status: 'Ready' },
		{ name: 'billing-api', branch: 'main', status: 'Building' },
		{ name: 'invoice-worker', branch: 'release', status: 'Failed' }
	]);
	// /shell?live: a live list, as a deployments feed is. A row and a menu
	// item arrive every half second; open menus stay open meanwhile.
	let ticks = $state(0);
	$effect(() => {
		if (!new URLSearchParams(location.search).has('live')) return;
		const t = setInterval(() => {
			ticks++;
			projects.push({ name: `job-${ticks}`, branch: 'main', status: 'Building' });
		}, 500);
		return () => clearInterval(t);
	});
	// The same items for the row's ⋯ button and its context menu.
	const actionsFor = (name: string): MenuItem[] => [
		...(ticks ? [{ label: `Latest: job-${ticks}`, href: `/shell#job-${ticks}` }] : []),
		{ label: 'Open', icon: open, href: `/shell#${name}` },
		{ label: 'Open in a new tab', href: `/shell#${name}`, target: '_blank' },
		{ label: 'Rename', icon: pencil, onselect: () => (last = `Rename ${name}`) },
		{ separator: true },
		{ label: 'Delete', icon: trash, danger: true, onselect: () => (last = `Delete ${name}`) }
	];
</script>

<svelte:head><title>App shell · Tern UI</title></svelte:head>

{#snippet chart()}<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M2.5 13.5h11M4 11l3-4 2.5 2.5L13 4.5" /></svg>{/snippet}
{#snippet file()}<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><path d="M4 1.75h5L12.5 5v9.25h-8.5Z M9 1.75V5h3.5" /></svg>{/snippet}
{#snippet mail()}<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><rect x="2" y="3.5" width="12" height="9" rx="1.5" /><path d="m2.5 4.5 5.5 4 5.5-4" /></svg>{/snippet}
{#snippet calendar()}<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4"><rect x="2.25" y="3" width="11.5" height="10.75" rx="1.5" /><path d="M2.25 6.5h11.5M5.5 1.75V4M10.5 1.75V4" stroke-linecap="round" /></svg>{/snippet}
{#snippet chat()}<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><path d="M2.5 3.5h11v7.5H7l-3 2.5V11H2.5Z" /></svg>{/snippet}
{#snippet open()}<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M9 2.5h4.5V7M13.5 2.5 7.5 8.5M11.5 9.5v4h-9v-9h4" /></svg>{/snippet}
{#snippet pencil()}<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><path d="M10.5 2.5l3 3-8 8h-3v-3Z" /></svg>{/snippet}
{#snippet trash()}<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M2.5 4.5h11M6 4.5V2.75h4V4.5M4 4.5l.75 9h6.5l.75-9" /></svg>{/snippet}

<AppBar
	{apps}
	current="dashboard"
	home="/shell"
	user={{ name: 'Ada Lovelace', email: 'ada@example.com' }}
	account={[
		{ heading: 'Workspace' },
		...['Acme GmbH', 'Ada (personal)'].map((w) => ({ label: w, type: 'radio' as const, checked: w === workspace, onselect: () => (workspace = w) })),
		{ separator: true },
		{ label: 'Account settings', icon: pencil, href: '/shell#account' },
		{ label: 'Help and support', icon: open, href: 'https://example.com/help', target: '_blank' }
	]}
	{signOut}
	theme={{ value: theme, onchange: setTheme }}
	locale={{ value: locale, options: [{ value: 'en', label: 'English' }, { value: 'de', label: 'Deutsch' }], onchange: (v) => (locale = v) }}
	menu
	bind:menuOpen
>
	{#snippet brand()}
		<svg aria-hidden="true" viewBox="0 0 20 20" width="22" height="22"><path d="M3 4h14l-7 12Z" fill="var(--tern-accent)" /></svg>
		Tern Cloud
	{/snippet}
	{#snippet start()}
		<Menu variant="ghost" size="sm" label="Workspace: {workspace}" items={['Acme GmbH', 'Ada (personal)'].map((w) => ({ label: w, type: 'radio', checked: w === workspace, onselect: () => (workspace = w) }))}>{workspace}</Menu>
	{/snippet}
	{#snippet search()}
		<Input type="search" size="sm" placeholder="Search projects…" aria-label="Search projects" />
	{/snippet}
</AppBar>

<Sidebar {groups} belowAppBar bind:open={menuOpen} bind:collapsed current="/shell/projects">
	{#snippet footer()}
		<p class="usage">Builds this month: 42 of 100</p>
	{/snippet}
	<main id="main" tabindex="-1">
		<Page title="Projects" lead="Right-click a row, or press Shift+F10 on it, for the same menu as its ⋯ button.">
			<Section title="Projects" flush>
				<table class="tern-table" data-testid="projects">
					<caption class="tern-sr-only">Projects</caption>
					<thead><tr><th scope="col">Name</th><th scope="col">Branch</th><th scope="col">Status</th><th scope="col">Note</th><th scope="col"><span class="tern-sr-only">Actions</span></th></tr></thead>
					<tbody>
						{#each projects as p (p.name)}
							<tr {@attach contextMenu(actionsFor(p.name), { label: `Actions for ${p.name}`, links: true })}>
								<td class="name"><a href="/shell#{p.name}">{p.name}</a></td>
								<td>{p.branch}</td>
								<td><Badge tone={p.status === 'Ready' ? 'success' : p.status === 'Failed' ? 'danger' : 'warning'}>{p.status}</Badge></td>
								<td><Input size="sm" aria-label="Note for {p.name}" placeholder="Add a note" /></td>
								<td class="end"><Menu icon variant="ghost" size="sm" align="end" label="Actions for {p.name}" items={actionsFor(p.name)}>⋯</Menu></td>
							</tr>
						{/each}
					</tbody>
				</table>
			</Section>
			<Section title="Recent">
				<ul class="recent">
					{#each projects as p (p.name)}
						<!-- A function: the attachment reads the items as the menu opens and follows them. -->
						<li tabindex="-1" {@attach contextMenu(() => actionsFor(p.name), { label: `Actions for ${p.name}` })}><a href="/shell#{p.name}">{p.name}</a> deployed from {p.branch}</li>
					{/each}
				</ul>
				<p role="status" data-testid="last">{last}</p>
			</Section>
		</Page>
	</main>
</Sidebar>

<style>
	.name a,
	.recent a {
		color: var(--tern-accent);
		text-underline-offset: 2px;
	}
	.usage {
		margin: 0;
		font-size: 0.8125rem;
		color: var(--tern-muted);
	}
	.end {
		text-align: end;
	}
	.name {
		font-weight: 600;
	}
	[data-testid='projects'] :global(.tern-input) {
		min-width: 8rem;
	}
	.recent {
		margin: 0;
		padding-left: 1.25rem;
	}
	main:focus {
		outline: none;
	}
</style>
