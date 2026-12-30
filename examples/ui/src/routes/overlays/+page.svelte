<script lang="ts">
	import { AlertDialog, Avatar, Button, ContextMenu, Dialog, Drawer, Field, HoverCard, Input, Menu, Menubar, Popover, Sheet, Switch, toast, type MenuItem } from '@ternkit/tern/ui';

	let sheetOpen = $state(false);
	let drawerOpen = $state(false);
	let alertOpen = $state(false);
	let popoverOpen = $state(false);
	let width = $state('320');
	let wrap = $state(true);
	let grid = $state(true);
	let zoom = $state('100');
	let last = $state('');
	let removed = $state(false);
	let deleteOpen = $state(false);
	let typed = $state('');
	let deleted = $state(false);
	let editOpen = $state(false);
	let editDismissable = $state<boolean | 'always'>(true);
	let editName = $state('');
	function openEdit(mode: boolean | 'always') {
		editDismissable = mode;
		editName = '';
		editOpen = true;
	}

	const viewItems: MenuItem[] = $derived([
		{ heading: 'Show' },
		{ label: 'Word wrap', type: 'checkbox', checked: wrap, onselect: () => (wrap = !wrap) },
		{ label: 'Grid', type: 'checkbox', checked: grid, onselect: () => (grid = !grid) },
		{ separator: true },
		{ heading: 'Zoom' },
		...['75', '100', '150'].map((z): MenuItem => ({ label: `${z}%`, type: 'radio', checked: zoom === z, onselect: () => (zoom = z) }))
	]);
	const fileItems: MenuItem[] = [
		{ label: 'New file', shortcut: '⌘N', onselect: () => (last = 'New file') },
		{ label: 'Open…', shortcut: '⌘O', onselect: () => (last = 'Open') },
		{
			label: 'Open recent',
			items: [
				{ label: 'budget.csv', onselect: () => (last = 'budget.csv') },
				{ label: 'notes.md', onselect: () => (last = 'notes.md') },
				{ label: 'More', items: [{ label: 'archive.zip', onselect: () => (last = 'archive.zip') }] }
			]
		},
		{ separator: true },
		{ label: 'Print', shortcut: '⌘P', disabled: true },
		{ label: 'Close window', danger: true, onselect: () => (last = 'Close window') }
	];
	const editItems: MenuItem[] = [
		{ label: 'Undo', shortcut: '⌘Z', onselect: () => (last = 'Undo') },
		{ label: 'Redo', shortcut: '⇧⌘Z', onselect: () => (last = 'Redo') },
		{ separator: true },
		{ label: 'Find', items: [{ label: 'Find…', onselect: () => (last = 'Find') }, { label: 'Replace…', onselect: () => (last = 'Replace') }] }
	];
</script>

<svelte:head><title>Overlays · Tern UI</title></svelte:head>

<h1>Overlays</h1>
<p class="lead">Popovers, menus and sheets open in the browser's top layer, so a scrolling container or a z-index never clips them. They flip and shift to stay on screen.</p>

<section aria-labelledby="popover">
	<h2 id="popover">Popover and hover card</h2>
	<div class="row">
		<Popover title="Dimensions" bind:open={popoverOpen}>
			{#snippet trigger(props)}<Button variant="secondary" {...props} data-testid="popover-trigger">Set width</Button>{/snippet}
			<Field label="Width in pixels">
				<Input bind:value={width} inputmode="numeric" data-testid="popover-width" />
			</Field>
			<Button size="sm" onclick={() => (popoverOpen = false)}>Done</Button>
		</Popover>
		<span data-testid="width">Width: {width}px</span>

		<HoverCard>
			{#snippet trigger(props)}<a href="https://github.com/Unfield/Tern" {...props}>@ternkit</a>{/snippet}
			<div class="profile">
				<Avatar name="Tern Kit" />
				<div>
					<strong>Tern</strong>
					<p>Svelte on the client, Go on the server.</p>
				</div>
			</div>
		</HoverCard>
	</div>
</section>

<section aria-labelledby="menus">
	<h2 id="menus">Menus</h2>
	<div class="row">
		<Menubar
			label="Editor"
			menus={[
				{ label: 'File', items: fileItems },
				{ label: 'Edit', items: editItems },
				{ label: 'View', items: viewItems }
			]}
		/>
		<Menu items={viewItems}>View options</Menu>
	</div>
	<table class="cell-menu">
		<caption>Files</caption>
		<thead><tr><th scope="col">Key</th><th scope="col">Actions</th></tr></thead>
		<tbody>
			<tr>
				<td>logs/2026-12-09.txt</td>
				<!-- A cell whose text styles an open menu must not inherit. -->
				<td class="end">
					<Menu
						label="Actions for logs/2026-12-09.txt"
						items={[
							{ label: 'Copy key, then show where it was copied to', onselect: () => (last = 'Copy key') },
							{ label: 'Delete', danger: true, onselect: () => (last = 'Delete') }
						]}>⋮</Menu
					>
				</td>
			</tr>
		</tbody>
	</table>
	<ContextMenu
		label="Card actions"
		items={[
			{ label: 'Copy link', shortcut: '⌘C', onselect: () => (last = 'Copy link') },
			{ label: 'Duplicate', onselect: () => (last = 'Duplicate') },
			{ separator: true },
			{ label: 'Remove', danger: true, onselect: () => (last = 'Remove') }
		]}
	>
		<button type="button" class="context" data-testid="context-area">Right-click, long-press or press Shift+F10 here</button>
	</ContextMenu>
	<!-- links: the app's menu on the link, not the browser's. -->
	<ContextMenu label="Link actions" links items={[{ label: 'Open in a new tab', href: '/overlays', target: '_blank' }, { label: 'Copy link', onselect: () => (last = 'Copy link') }]}>
		<a href="/overlays" class="context-link" data-testid="context-link">Release notes</a>
	</ContextMenu>
	<p data-testid="last">Last chosen: {last || 'nothing yet'} · wrap {wrap ? 'on' : 'off'} · zoom {zoom}%</p>
</section>

<section aria-labelledby="sheets">
	<h2 id="sheets">Sheets, drawers and alert dialogs</h2>
	<div class="row">
		<Button variant="secondary" onclick={() => (sheetOpen = true)} data-testid="open-sheet">Open filters</Button>
		<Button variant="secondary" onclick={() => (drawerOpen = true)} data-testid="open-drawer">Open drawer</Button>
		<Button variant="danger" onclick={() => (alertOpen = true)} data-testid="open-alert">Remove member</Button>
		{#if removed}<span data-testid="removed">Member removed.</span>{/if}
		<Button variant="danger" onclick={() => (deleteOpen = true)} data-testid="open-delete">Delete project</Button>
		{#if deleted}<span data-testid="deleted">Project deleted.</span>{/if}
	</div>
	<div class="row">
		<Button variant="secondary" onclick={() => openEdit(true)} data-testid="open-edit">Rename project</Button>
		<Button variant="secondary" onclick={() => openEdit('always')} data-testid="open-edit-always">Rename (closes on any outside click)</Button>
		<Button variant="secondary" onclick={() => openEdit(false)} data-testid="open-edit-never">Rename (never closes on outside clicks)</Button>
	</div>
</section>

<Dialog bind:open={editOpen} title="Rename the project" dismissable={editDismissable}>
	<Field label="New name"><Input bind:value={editName} autocomplete="off" /></Field>
	{#snippet footer()}
		<Button variant="secondary" onclick={() => (editOpen = false)}>Cancel</Button>
		<Button onclick={() => (editOpen = false)}>Save</Button>
	{/snippet}
</Dialog>

<Sheet bind:open={sheetOpen} title="Filters" description="Narrow down what the list shows.">
	<Switch checked>Only active projects</Switch>
	<Field label="Owner"><Input placeholder="Anyone" /></Field>
	{#snippet footer()}
		<Button variant="secondary" onclick={() => (sheetOpen = false)}>Reset</Button>
		<Button onclick={() => (sheetOpen = false)}>Apply</Button>
	{/snippet}
</Sheet>

<Drawer bind:open={drawerOpen} title="Share" description="Anyone with the link can view.">
	<Field label="Link"><Input value="https://example.com/p/acme" readonly /></Field>
	{#snippet footer()}<Button onclick={() => (drawerOpen = false)}>Done</Button>{/snippet}
</Drawer>

<AlertDialog
	bind:open={alertOpen}
	title="Remove Ada from the team?"
	description="She loses access to every project right away."
	confirmLabel="Remove"
	danger
	onconfirm={async () => {
		await new Promise((r) => setTimeout(r, 300));
		removed = true;
		toast.success('Ada was removed');
	}}
/>

<AlertDialog
	bind:open={deleteOpen}
	title="Delete the project acme?"
	description="Its services and data are deleted. This can't be undone."
	confirmLabel="Delete"
	danger
	confirmDisabled={typed !== 'acme'}
	oncancel={() => (last = 'Keep the project')}
	onconfirm={() => {
		deleted = true;
		typed = '';
	}}
>
	<Field label="Type acme to confirm"><Input bind:value={typed} autocomplete="off" /></Field>
</AlertDialog>

<style>
	.lead {
		color: var(--tern-muted);
	}
	section {
		margin-top: 2.5rem;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.75rem;
	}
	.profile {
		display: flex;
		gap: 0.75rem;
	}
	.profile p {
		margin: 0.15rem 0 0;
		color: var(--tern-muted);
	}
	/* A tap target of 24px or more, apart from the area above. */
	.context-link {
		display: inline-block;
		margin-top: 0.75rem;
		padding-block: 0.25rem;
	}
	.context {
		display: grid;
		place-items: center;
		width: 100%;
		margin-top: 1rem;
		height: 7rem;
		font: inherit;
		color: var(--tern-muted);
		background: var(--tern-surface);
		border: 1px dashed var(--tern-border-strong);
		border-radius: var(--tern-radius);
	}
	.context:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: 2px;
	}
	a {
		color: var(--tern-accent);
	}
	.cell-menu {
		margin-top: 1rem;
		border-collapse: collapse;
	}
	.cell-menu caption {
		text-align: start;
		font-weight: 600;
	}
	.cell-menu th,
	.cell-menu td {
		padding: 0.25rem 0.75rem;
		text-align: start;
	}
	.cell-menu .end {
		width: 16rem;
		text-align: right;
		text-transform: uppercase;
		white-space: nowrap;
		letter-spacing: 0.1em;
		font-weight: 700;
	}
	/* In the app the column takes only what its menu button needs. */
	@media (display-mode: native) {
		.cell-menu .end {
			width: auto;
		}
	}
</style>
