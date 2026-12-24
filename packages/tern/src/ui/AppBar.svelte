<!--
	The bar across the top of an app that is one of several: a menu button
	for the sidebar on phones, a switcher between the apps, the app's logo and
	name, a place for a workspace picker, and on the right search, buttons and
	the account menu (the user, the app's own items, appearance, language and
	sign out). It is laid out by its own width (container queries), so it
	fits beside a panel as well as across the window. Tern Native draws the
	platform's bars instead and hides it.
-->
<script lang="ts" module>
	import type { Snippet } from 'svelte';

	/** An app in the AppBar's switcher. */
	export type AppBarApp = { id: string; label: string; href: string; icon?: Snippet };
	export type AppBarTheme = 'light' | 'dark' | 'system';
</script>

<script lang="ts">
	import { tick } from 'svelte';
	import { tb } from '../runtime/i18n.svelte.js';
	import Avatar from './Avatar.svelte';
	import Menu from './Menu.svelte';
	import type { MenuItem } from './menu.js';

	type Props = {
		/** The apps the user can switch between. With fewer than two, there is no switcher. */
		apps?: AppBarApp[];
		/** The id of the app this is, checked in the switcher. */
		current?: string;
		/** The logo and the app's name, inside the link home. */
		brand?: Snippet;
		/** Where the logo links to. */
		home?: string;
		/** After the name, such as a workspace picker. Left out in a bar of a phone's width (30rem): offer the same choice in account too. */
		start?: Snippet;
		/** A search field. In a narrow bar it hides behind a search button, which opens it across the bar. */
		search?: Snippet;
		/** Buttons before the account menu, such as settings or notifications. */
		actions?: Snippet;
		/** The signed-in user: the account menu's button and the name and email at its top. */
		user?: { name?: string | null; email: string; image?: string | null } | null;
		/** The app's items in the account menu, such as Account settings and Help; Appearance, Language and Sign out follow them. */
		account?: MenuItem[];
		/** Sign out, the account menu's last item (only with a user): a URL it posts to, or a function it calls, whose item is disabled while its promise is pending (show your own error if it rejects); false leaves it out. */
		signOut?: string | false | (() => void | Promise<void>);
		/** Appearance in the account menu: light, dark or system. Left out without it. */
		theme?: { value: AppBarTheme; onchange: (value: AppBarTheme) => void };
		/** Language in the account menu, a submenu of the options. Left out without it. */
		locale?: { value: string; options: { value: string; label: string }[]; onchange: (value: string) => void };
		/** A menu button at the start for the sidebar: true in a narrow bar only (when a Sidebar becomes a drawer), always on every width. */
		menu?: boolean | 'always';
		/** Whether the sidebar's drawer is open; bind it, and the Sidebar's open, to the same state. */
		menuOpen?: boolean;
		/** Runs when the menu button is pressed, after menuOpen flips. */
		onmenu?: () => void;
		class?: string;
	};
	let {
		apps = [],
		current,
		brand,
		home = '/',
		start,
		search,
		actions,
		user = null,
		account = [],
		signOut = '/logout',
		theme,
		locale,
		menu = false,
		menuOpen = $bindable(false),
		onmenu,
		class: klass = ''
	}: Props = $props();

	let searching = $state(false);
	let searchEl = $state<HTMLDivElement>();
	let signOutForm = $state<HTMLFormElement>();
	// A sign-out function's promise is pending: the item is disabled meanwhile.
	let signingOut = $state(false);
	async function runSignOut(fn: () => void | Promise<void>) {
		if (signingOut) return;
		signingOut = true;
		try {
			await fn();
		} catch {
			// The app shows its own error; the bar does nothing more.
		} finally {
			signingOut = false;
		}
	}

	const appItems = $derived<MenuItem[]>(apps.map((a) => ({ label: a.label, href: a.href, icon: a.icon, current: a.id === current })));

	const themes: { value: AppBarTheme; key: string; icon: Snippet }[] = [
		{ value: 'light', key: 'tern.ui.appBar.light', icon: sun },
		{ value: 'dark', key: 'tern.ui.appBar.dark', icon: moon },
		{ value: 'system', key: 'tern.ui.appBar.system', icon: monitor }
	];

	const accountItems = $derived.by<MenuItem[]>(() => {
		const out: MenuItem[] = [...account];
		const settings: MenuItem[] = [];
		if (theme)
			settings.push({
				label: tb('tern.ui.appBar.appearance'),
				icon: palette,
				row: themes.map((t) => ({ label: tb(t.key), icon: t.icon, type: 'radio', checked: theme.value === t.value, onselect: () => theme.onchange(t.value) }))
			});
		if (locale)
			settings.push({
				label: tb('tern.ui.appBar.language'),
				icon: globe,
				detail: locale.options.find((o) => o.value === locale.value)?.label,
				items: locale.options.map((o) => ({ label: o.label, type: 'radio', checked: o.value === locale.value, onselect: () => locale.onchange(o.value) }))
			});
		if (settings.length) {
			if (out.length) out.push({ separator: true });
			out.push(...settings);
		}
		if (user && signOut !== false) {
			if (out.length) out.push({ separator: true });
			const so = signOut;
			out.push({
				label: tb('tern.ui.appBar.signOut'),
				icon: exit,
				disabled: signingOut,
				onselect: () => (typeof so === 'function' ? void runSignOut(so) : signOutForm?.requestSubmit())
			});
		}
		return out;
	});
	const name = $derived(user ? user.name || user.email : '');

	function closeSearchOnEscape(e: KeyboardEvent) {
		if (e.key !== 'Escape' || !searching) return;
		searching = false;
		searchEl?.parentElement?.querySelector<HTMLElement>('.search-open')?.focus();
	}

	function openSearch() {
		searching = true;
		void tick().then(() => (searchEl?.querySelector<HTMLElement>('input, textarea') ?? searchEl?.querySelector<HTMLElement>('[tabindex]:not(.close), button:not(.close)'))?.focus());
	}
</script>

{#snippet sun()}
	<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><circle cx="8" cy="8" r="2.75" /><path d="M8 1.5v1.5M8 13v1.5M1.5 8H3M13 8h1.5M3.4 3.4l1.06 1.06M11.54 11.54l1.06 1.06M3.4 12.6l1.06-1.06M11.54 4.46l1.06-1.06" /></svg>
{/snippet}
{#snippet moon()}
	<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><path d="M13 9.5A5.5 5.5 0 0 1 6.5 3a5.5 5.5 0 1 0 6.5 6.5Z" /></svg>
{/snippet}
{#snippet monitor()}
	<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="2.5" width="12" height="8.5" rx="1.5" /><path d="M6 14h4M8 11v3" /></svg>
{/snippet}
{#snippet palette()}
	<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round"><circle cx="8" cy="8" r="2.75" /><path d="M8 1.5v1.5M8 13v1.5M1.5 8H3M13 8h1.5" /></svg>
{/snippet}
{#snippet globe()}
	<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4"><circle cx="8" cy="8" r="6.25" /><path d="M1.75 8h12.5M8 1.75c1.8 1.7 2.6 3.8 2.6 6.25S9.8 12.55 8 14.25C6.2 12.55 5.4 10.45 5.4 8S6.2 3.45 8 1.75Z" /></svg>
{/snippet}
{#snippet exit()}
	<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M6 2.5H4a1.5 1.5 0 0 0-1.5 1.5v8A1.5 1.5 0 0 0 4 13.5h2M10.5 11 13.5 8l-3-3M13.5 8H6" /></svg>
{/snippet}
{#snippet who()}
	{#if user}
		<div class="who">
			<Avatar {name} src={user.image} size="2.25rem" decorative />
			<div class="who-text">
				<span class="who-name">{name}</span>
				{#if user.name}<span class="who-email">{user.email}</span>{/if}
			</div>
		</div>
	{/if}
{/snippet}

<header class="tern-appbar {klass}" class:searching class:menu-always={menu === 'always'}>
	<div class="row">
		{#if menu}
			<button type="button" class="tool menu" aria-label={tb('tern.ui.appBar.menu')} aria-expanded={menuOpen} onclick={() => ((menuOpen = !menuOpen), onmenu?.())}>
				<svg aria-hidden="true" viewBox="0 0 16 16" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M2.5 4h11M2.5 8h11M2.5 12h11" /></svg>
			</button>
		{/if}
		{#if apps.length > 1}
			<Menu items={appItems} icon variant="ghost" label={tb('tern.ui.appBar.apps')} class="switcher">
				<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="currentColor">
					{#each [3, 8, 13] as y (y)}{#each [3, 8, 13] as x (x)}<circle cx={x} cy={y} r="1.4" />{/each}{/each}
				</svg>
			</Menu>
		{/if}
		{#if brand}<a class="brand" href={home}>{@render brand()}</a>{/if}
		{#if start}<div class="start">{@render start()}</div>{/if}
		<div class="end">
			{#if search}
				<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
				<div class="search" bind:this={searchEl} onkeydown={closeSearchOnEscape} role="search">
					{#if searching}
						<button type="button" class="tool close" aria-label={tb('tern.ui.appBar.closeSearch')} onclick={() => (searching = false)}>
							<svg aria-hidden="true" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M10 3.5 5.5 8l4.5 4.5" /></svg>
						</button>
					{/if}
					{@render search()}
				</div>
				<button type="button" class="tool search-open" aria-label={tb('tern.ui.appBar.search')} aria-expanded={searching} onclick={openSearch}>
					<svg aria-hidden="true" viewBox="0 0 16 16" width="17" height="17" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><circle cx="7" cy="7" r="4.5" /><path d="m10.5 10.5 3 3" /></svg>
				</button>
			{/if}
			{#if actions}<div class="actions">{@render actions()}</div>{/if}
			{#if accountItems.length || user}
				<Menu items={accountItems} icon variant="ghost" align="end" label={user ? `${tb('tern.ui.appBar.account')}: ${name}` : tb('tern.ui.appBar.account')} header={user ? who : undefined} class="account">
					{#if user}
						<Avatar {name} src={user.image} size="2rem" decorative />
					{:else}
						<svg aria-hidden="true" viewBox="0 0 16 16" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.4"><circle cx="8" cy="5.5" r="2.75" /><path d="M2.75 14c.6-2.6 2.7-4.25 5.25-4.25S12.65 11.4 13.25 14" stroke-linecap="round" /></svg>
					{/if}
				</Menu>
			{/if}
		</div>
	</div>
	{#if user && typeof signOut === 'string'}<form method="POST" action={signOut} bind:this={signOutForm} hidden></form>{/if}
</header>

<style>
	/* Whole pixels, sticky rather than fixed, and no blur: a bar on
	   fractional pixels or with a backdrop filter twitches in Safari as the
	   page scrolls. Its height, with the iPhone's status bar area, is
	   --tern-appbar-height, for sticky things under it. */
	.tern-appbar {
		container: tern-appbar / inline-size;
		position: sticky;
		top: 0;
		z-index: 30;
		box-sizing: border-box;
		height: var(--tern-appbar-height, 56px);
		padding-top: env(safe-area-inset-top, 0px);
		background: var(--tern-surface);
		border-bottom: 1px solid var(--tern-border);
		color: var(--tern-fg);
		font-size: 14px;
		line-height: 20px;
	}
	@media (display-mode: native) {
		.tern-appbar {
			display: none;
		}
	}
	.row {
		position: relative;
		display: flex;
		align-items: center;
		gap: 4px;
		box-sizing: border-box;
		height: 55px;
		padding: 0 12px;
	}
	:global(.tern-appbar :where([popover])) {
		line-height: 1.5;
	}
	.tool {
		display: grid;
		flex: none;
		place-items: center;
		width: 36px;
		height: 36px;
		padding: 0;
		color: var(--tern-muted);
		background: transparent;
		border: 0;
		border-radius: var(--tern-radius-sm);
		cursor: pointer;
	}
	.tool:hover {
		color: var(--tern-fg);
		background: var(--tern-surface-2);
	}
	.tool:focus-visible,
	.brand:focus-visible {
		outline: 2px solid var(--tern-ring);
		outline-offset: -2px;
	}
	.row > :global(.switcher .trigger),
	.end > :global(.account .trigger) {
		width: 36px;
		height: 36px;
		color: var(--tern-muted);
	}
	.end > :global(.account .trigger) {
		border-radius: 50%;
	}
	.brand {
		display: inline-flex;
		flex: none;
		align-items: center;
		gap: 8px;
		min-width: 0;
		height: 36px;
		padding: 0 6px;
		margin-inline-start: 2px;
		border-radius: var(--tern-radius-sm);
		color: inherit;
		font-size: 16px;
		line-height: 24px;
		font-weight: 650;
		text-decoration: none;
		white-space: nowrap;
	}
	.start {
		display: flex;
		align-items: center;
		min-width: 0;
		margin-inline-start: 8px;
		padding-inline-start: 12px;
		border-inline-start: 1px solid var(--tern-border);
	}
	.end {
		display: flex;
		flex: 1;
		align-items: center;
		justify-content: flex-end;
		gap: 8px;
		min-width: 0;
	}
	.search {
		display: flex;
		align-items: center;
		gap: 4px;
		flex: 0 1 22rem;
		min-width: 0;
	}
	.search > :global(*) {
		flex: 1;
		min-width: 0;
	}
	.search > .close {
		flex: none;
	}
	.search-open {
		display: none;
	}
	.actions {
		display: flex;
		align-items: center;
		gap: 4px;
	}
	.who {
		display: flex;
		align-items: center;
		gap: 10px;
		min-width: 14rem;
	}
	.who-text {
		display: flex;
		flex-direction: column;
		min-width: 0;
		line-height: 1.25rem;
	}
	.who-name {
		font-weight: 600;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.who-email {
		color: var(--tern-muted);
		font-size: 0.8125rem;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	/* The menu button shows where a Sidebar is a drawer (48rem). */
	.menu {
		display: none;
	}
	.menu-always .menu {
		display: grid;
	}
	@container tern-appbar (max-width: 48rem) {
		.menu {
			display: grid;
		}
	}
	/* A narrow bar: the search field hides behind a button, and opens across
	   the bar; the workspace picker and the buttons stay. */
	@container tern-appbar (max-width: 40rem) {
		.row {
			padding: 0 8px;
		}
		.search {
			display: none;
		}
		.search-open {
			display: grid;
		}
		.searching .search {
			position: absolute;
			inset: 0;
			z-index: 1;
			display: flex;
			padding: 0 8px;
			background: var(--tern-surface);
		}
		.start {
			margin-inline-start: 4px;
			padding-inline-start: 8px;
		}
	}
	/* A phone's width: the workspace picker and other start content give
	   way to the name, search and the account menu. Offer the same choice
	   in the account items. */
	@container tern-appbar (max-width: 30rem) {
		.start {
			display: none;
		}
	}
</style>
