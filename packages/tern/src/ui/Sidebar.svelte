<script lang="ts">
	import { tb } from '../runtime/i18n.svelte.js';
	import { untrack, type Snippet } from 'svelte';
	import { page } from '../runtime/state.svelte.js';
	import Avatar from './Avatar.svelte';
	import Dialog from './Dialog.svelte';
	import { sameHref, sidebarCurrent, sidebarFolds, sidebarGroupId, sidebarHere, sidebarMatch } from './sidebar.js';

	export type SidebarLink = {
		label: string;
		href: string;
		/** An icon, shown alone when the sidebar is collapsed. */
		icon?: Snippet;
		/** A count or label after the link, such as "3". */
		badge?: string;
		/** Links under this one, shown while it or one of them is current. */
		items?: { label: string; href: string }[];
	};
	export type SidebarGroup = {
		label?: string;
		items: SidebarLink[];
		/** Make the label a button that folds the group. A group without a label can't be folded. */
		collapsible?: boolean;
		/** Names the group in closedGroups; the label by default. Set it when the label is translated. */
		id?: string;
	};

	type Props = {
		groups: SidebarGroup[];
		/** The app's name or logo, at the top. */
		header?: Snippet;
		/** Things at the bottom, above the signed-in user. */
		footer?: Snippet;
		/** The signed-in user, at the bottom: avatar, name, email and a sign-out button. */
		user?: { name?: string | null; email: string; image?: string | null } | null;
		/** Where the sign-out button posts; false leaves it out. */
		signOut?: string | false;
		/** Show icons only on wide screens; bind it. */
		collapsed?: boolean;
		/** Whether the navigation is open as a drawer on a phone; bind it to open it from outside, such as from an AppBar's menu button. */
		open?: boolean;
		/**
		 * The ids of the folded groups, of those that are collapsible; bind it to keep it, such as in a
		 * cookie, which lets the server render them folded. Arriving on a page opens the group with its
		 * link and takes it out of the list.
		 */
		closedGroups?: string[];
		/**
		 * Under an AppBar: the sidebar starts below the bar (var(--tern-appbar-height)) and shows no header,
		 * and on phones it has no bar of its own: the AppBar's menu button opens it (bind open to both).
		 * In Tern Native, where the AppBar is hidden, it keeps its own bar on phones.
		 */
		belowAppBar?: boolean;
		/** Names the navigation. */
		label?: string;
		/**
		 * The href to treat as where the user is, for pages whose URL sits
		 * under no link, such as a project's service at /services/svc_1 under
		 * the project's /projects/prj_1. The current URL by default.
		 */
		current?: string;
		/** The page's content, next to the sidebar. */
		children: Snippet;
		class?: string;
	};
	let { groups, header, footer, user = null, signOut = '/logout', collapsed = $bindable(false), open = $bindable(false), closedGroups = $bindable([]), belowAppBar = false, label: labelProp, current, children, class: klass = '' }: Props = $props();
	const uid = $props.id();
	const label = $derived(labelProp ?? tb('tern.ui.sidebar.label'));

	const path = $derived(page.url?.pathname ?? '');
	// The one link where the user is; current overrides the URL.
	const match = $derived(sidebarMatch(groups.flatMap((g) => g.items.flatMap((l) => [l.href, ...(l.items?.map((s) => s.href) ?? [])])), current ?? path));
	const currentOf = (href: string) => sidebarCurrent(href, match, path);
	const inSection = (l: SidebarLink) => !!match && (sameHref(l.href, match) || !!l.items?.some((s) => sameHref(s.href, match)));

	// The groups where the user is are open whatever closedGroups says, on the
	// server too, until the user folds one of them.
	const here = $derived(sidebarHere(groups, match));
	let folded = $state<string[]>([]);
	const isOpen = (g: SidebarGroup) => {
		const id = sidebarGroupId(g);
		return !sidebarFolds(g) || !closedGroups.includes(id) || (here.includes(id) && !folded.includes(id));
	};
	function toggle(g: SidebarGroup) {
		const id = sidebarGroupId(g);
		const close = isOpen(g);
		closedGroups = closedGroups.filter((x) => x !== id);
		folded = folded.filter((x) => x !== id);
		if (close) {
			closedGroups = [...closedGroups, id];
			folded = [...folded, id];
		}
	}
	// Arriving somewhere else opens its group for good.
	$effect(() => {
		void match;
		untrack(() => {
			folded = [];
			if (closedGroups.some((id) => here.includes(id))) closedGroups = closedGroups.filter((id) => !here.includes(id));
		});
	});

	// Close the mobile sheet after navigating.
	$effect(() => {
		void path;
		open = false;
	});
</script>

{#snippet links(items: SidebarLink[], compact: boolean, labelledby: string | undefined)}
	<ul aria-labelledby={labelledby}>
		{#each items as link (link.href)}
			<li>
				<a href={link.href} class="link" aria-current={currentOf(link.href)} aria-label={compact ? link.label : undefined} title={compact ? link.label : undefined}>
					{#if link.icon}<span class="icon" aria-hidden="true">{@render link.icon()}</span>{/if}
					{#if !compact}
						<span class="label">{link.label}</span>
						{#if link.badge}<span class="badge">{link.badge}</span>{/if}
					{/if}
				</a>
				{#if link.items && !compact && inSection(link)}
					<ul class="sub">
						{#each link.items as sub (sub.href)}
							<li><a href={sub.href} class="link" aria-current={currentOf(sub.href)}>{sub.label}</a></li>
						{/each}
					</ul>
				{/if}
			</li>
		{/each}
	</ul>
{/snippet}

<!-- The sidebar and the drawer each render it, so where keeps their ids apart. -->
{#snippet nav(compact: boolean, where: string)}
	<nav aria-label={label} class={['nav', { compact, folds: !compact && groups.some(sidebarFolds) }]}>
		{#each groups as group, gi (gi)}
			{const id = $derived(`tern-sidebar-${uid}-${where}-${gi}`)}
			<div class="group">
				{#if !compact && sidebarFolds(group)}
					{const expanded = $derived(isOpen(group))}
					<!-- Folded with the current page inside, the button is marked as the link would be. -->
					<button type="button" class="group-toggle" {id} aria-expanded={expanded} aria-controls="{id}-links" aria-current={!expanded && here.includes(sidebarGroupId(group)) ? 'true' : undefined} onclick={() => toggle(group)}>
						<span class="label">{group.label}</span>
						<svg class="chevron" aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M6 4l4 4-4 4" /></svg>
					</button>
					<div class={['fold', { closed: !expanded }]} id="{id}-links"><div class="fold-inner">{@render links(group.items, compact, id)}</div></div>
				{:else}
					{#if group.label && !compact}<div class="group-label" {id}>{group.label}</div>{/if}
					{@render links(group.items, compact, group.label && !compact ? id : undefined)}
				{/if}
			</div>
		{/each}
	</nav>
{/snippet}

{#snippet account(compact: boolean)}
	{#if user}
		{const name = $derived(user.name || user.email)}
		<div class={['account', { compact }]} title={compact ? name : undefined}>
			<Avatar {name} src={user.image} size="2rem" />
			{#if !compact}
				<div class="who">
					<span class="name">{name}</span>
					{#if user.name}<span class="email">{user.email}</span>{/if}
				</div>
				{#if signOut !== false}
					<form method="POST" action={signOut}>
						<button type="submit" class="signout" aria-label={tb('tern.ui.sidebar.signOut')} title={tb('tern.ui.sidebar.signOut')}>
							<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M6 2.5H4a1.5 1.5 0 0 0-1.5 1.5v8A1.5 1.5 0 0 0 4 13.5h2M10.5 11 13.5 8l-3-3M13.5 8H6" /></svg>
						</button>
					</form>
				{/if}
			{/if}
		</div>
	{/if}
{/snippet}

<div class={['tern-sidebar-layout', klass, { collapsed, below: belowAppBar }]}>
	<aside class="sidebar">
		{#snippet collapseButton()}
			<button type="button" class="collapse" aria-label={tb(collapsed ? 'tern.ui.sidebar.expand' : 'tern.ui.sidebar.collapse')} aria-pressed={collapsed} onclick={() => (collapsed = !collapsed)}>
				<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4"><rect x="2" y="2.5" width="12" height="11" rx="2" /><path d="M6 2.5v11" /></svg>
			</button>
		{/snippet}
		{#if belowAppBar}
			{@render nav(collapsed, 'side')}
			<!-- Under an AppBar there is no header row: the button sits at the bottom, above the footer. -->
			<div class="bottom">{@render collapseButton()}</div>
		{:else}
			<div class="top">
				{#if header && !collapsed}<div class="header">{@render header()}</div>{/if}
				{@render collapseButton()}
			</div>
			{@render nav(collapsed, 'side')}
		{/if}
		{#if (footer && !collapsed) || user}
			<div class="footer">
				{#if footer && !collapsed}{@render footer()}{/if}
				{@render account(collapsed)}
			</div>
		{/if}
	</aside>
	<div class="mobilebar">
		<button type="button" class="collapse" aria-label={tb('tern.ui.sidebar.open')} aria-expanded={open} onclick={() => (open = true)}>
			<svg aria-hidden="true" viewBox="0 0 16 16" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M2.5 4h11M2.5 8h11M2.5 12h11" /></svg>
		</button>
		{#if header}<div class="header">{@render header()}</div>{/if}
	</div>
	<div class="main">{@render children()}</div>
</div>

<!-- Navigation, not a form: a tap outside always closes it. -->
<Dialog bind:open={open} title={tb('tern.ui.sidebar.title')} side="left" dismissable="always" class="tern-sidebar-sheet">
	{@render nav(false, 'sheet')}
	{#if footer || user}
		<div class="footer">
			{#if footer}{@render footer()}{/if}
			{@render account(false)}
		</div>
	{/if}
</Dialog>

<style>
	.tern-sidebar-layout {
		display: grid;
		grid-template-columns: 15rem 1fr;
		min-height: 100vh;
		min-height: 100dvh; /* phones: without the browser's toolbars */
	}
	.collapsed {
		grid-template-columns: 3.75rem 1fr;
	}
	.sidebar {
		position: sticky;
		top: 0;
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
		height: 100vh;
		height: 100dvh;
		box-sizing: border-box;
		padding: 0.75rem;
		overflow-y: auto;
		background: var(--tern-surface);
		border-right: 1px solid var(--tern-border);
	}
	.top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		min-height: 2.25rem;
	}
	.collapsed .top {
		justify-content: center;
	}
	.header {
		font-weight: 700;
		letter-spacing: -0.01em;
		min-width: 0;
	}
	.collapse {
		display: grid;
		place-items: center;
		width: 2rem;
		height: 2rem;
		flex: none;
		color: var(--tern-muted);
		background: transparent;
		border: 0;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.collapse:hover {
		color: var(--tern-fg);
		background: var(--tern-surface-2);
	}
	.collapse:focus-visible,
	.group-toggle:focus-visible,
	.link:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.nav {
		display: grid;
		gap: 1rem;
		align-content: start;
		flex: 1;
	}
	.nav.folds {
		gap: 0.375rem;
	}
	/* Whole pixels: the sidebar is sticky. */
	.group-label {
		padding: 0 0.6rem 0.3125rem;
		font-size: 0.75rem;
		line-height: 1.125rem;
		font-weight: 600;
		color: var(--tern-muted);
	}
	/* Between folding groups, a plain label needs its own space above. */
	.folds .group-label {
		padding-top: 0.5rem;
	}
	.group-toggle {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		width: 100%;
		height: 2.125rem;
		padding: 0 0.6rem;
		font: inherit;
		font-size: 0.875rem;
		font-weight: 600;
		line-height: 1.25rem;
		color: var(--tern-fg);
		text-align: start;
		background: transparent;
		border: 0;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.group-toggle:hover {
		background: var(--tern-surface-2);
	}
	.group-toggle[aria-current] {
		background: var(--tern-accent-soft);
	}
	.group-toggle .label {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.chevron {
		flex: none;
		color: var(--tern-muted);
		transition: rotate var(--tern-duration) var(--tern-ease-out);
	}
	[aria-expanded='true'] .chevron {
		rotate: 90deg;
	}
	/* A row from 0fr to 1fr animates to the links' own height. Hidden, they take
	   no focus and no reader sees them. --tern-duration is 0 for reduced motion. */
	.fold {
		display: grid;
		grid-template-rows: 1fr;
		transition:
			grid-template-rows var(--tern-duration) var(--tern-ease-out),
			visibility var(--tern-duration);
	}
	.fold.closed {
		grid-template-rows: 0fr;
		visibility: hidden;
	}
	.fold-inner {
		min-width: 0;
		min-height: 0;
		overflow: hidden;
	}
	@media (display-mode: native) {
		.fold.closed {
			display: none;
		}
	}
	ul {
		display: grid;
		gap: 0.125rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.link {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		min-height: 2.125rem;
		padding: 0 0.6rem;
		font-size: 0.875rem;
		font-weight: 500;
		color: var(--tern-muted);
		text-decoration: none;
		border-radius: var(--tern-radius-sm);
	}
	.compact .link {
		justify-content: center;
		padding: 0;
	}
	.link:hover {
		color: var(--tern-fg);
		background: var(--tern-surface-2);
	}
	.link[aria-current] {
		color: var(--tern-fg);
		background: var(--tern-accent-soft);
		font-weight: 600;
	}
	.icon {
		display: inline-flex;
		width: 1.125rem;
		justify-content: center;
		flex: none;
	}
	.label {
		flex: 1;
	}
	.badge {
		min-width: 1.25rem;
		padding: 0 0.35rem;
		font-size: 0.75rem;
		font-weight: 600;
		text-align: center;
		color: var(--tern-fg);
		background: var(--tern-surface-2);
		border-radius: 1rem;
	}
	.sub {
		margin: 0.125rem 0 0.25rem 1.45rem;
		padding-left: 0.6rem;
		border-left: 1px solid var(--tern-border);
	}
	.sub .link {
		min-height: 1.875rem;
	}
	.footer {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		padding-top: 0.75rem;
		border-top: 1px solid var(--tern-border);
	}
	.account {
		display: flex;
		align-items: center;
		gap: 0.625rem;
		min-width: 0;
		padding: 0.25rem 0.25rem 0.25rem 0.375rem;
	}
	.account.compact {
		justify-content: center;
		padding: 0.25rem 0;
	}
	.who {
		display: flex;
		flex: 1;
		flex-direction: column;
		min-width: 0;
		line-height: 1.25rem;
	}
	.who .name,
	.who .email {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.who .name {
		font-size: 0.875rem;
		font-weight: 600;
		color: var(--tern-fg);
	}
	.who .email {
		font-size: 0.8125rem;
		color: var(--tern-muted);
	}
	.account form {
		display: contents;
	}
	.signout {
		display: grid;
		flex: none;
		place-items: center;
		width: 2rem;
		height: 2rem;
		border: 0;
		border-radius: var(--tern-radius-sm);
		background: transparent;
		color: var(--tern-muted);
		cursor: pointer;
	}
	.signout:hover {
		background: var(--tern-surface-2);
		color: var(--tern-fg);
	}
	.signout:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.main {
		min-width: 0;
	}
	.mobilebar {
		display: none;
	}
	/* Under an AppBar: below the bar, which stays on top as the page scrolls. */
	.below {
		min-height: calc(100vh - var(--tern-appbar-height, 56px));
		min-height: calc(100dvh - var(--tern-appbar-height, 56px));
	}
	.below .sidebar {
		top: var(--tern-appbar-height, 56px);
		height: calc(100vh - var(--tern-appbar-height, 56px));
		height: calc(100dvh - var(--tern-appbar-height, 56px));
	}
	.bottom {
		display: flex;
		justify-content: flex-end;
		margin-top: auto;
	}
	.collapsed .bottom {
		justify-content: center;
	}
	@media (max-width: 48rem) {
		.tern-sidebar-layout,
		.collapsed {
			grid-template-columns: 1fr;
			/* The bar keeps its height, and the page takes the rest of the
			   screen; otherwise a short page stretches both. */
			grid-template-rows: auto 1fr;
		}
		.sidebar {
			display: none;
		}
		.below {
			grid-template-rows: 1fr;
		}
		.below .mobilebar {
			display: none;
		}
		.mobilebar {
			position: sticky;
			top: 0;
			z-index: 10;
			display: flex;
			align-items: center;
			gap: 0.5rem;
			padding: 0.5rem 0.75rem;
			background: var(--tern-surface);
			border-bottom: 1px solid var(--tern-border);
		}
	}
	/* Tern Native hides the AppBar, so a sidebar under one keeps its own bar. */
	@media (display-mode: native) and (max-width: 48rem) {
		.below {
			grid-template-rows: auto 1fr;
		}
		.below .mobilebar {
			display: flex;
		}
	}
	:global(.tern-sidebar-sheet.left) {
		width: min(18rem, 100% - 3rem);
	}
	/* In the sheet, as in the sidebar, the user sits at the bottom. */
	:global(.tern-sidebar-sheet .body) {
		display: flex;
		flex: 1;
		flex-direction: column;
	}
	:global(.tern-sidebar-sheet .body) > .footer {
		margin-top: auto;
	}
</style>
